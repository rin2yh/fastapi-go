//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p39"
	"unsafe"
)

func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, jr, b, d9, cK, cL, ea, cM, eb, cN, ec, cO, js, jt, ed, ju int32
	var bi, ee, bj, jv, cP, jw, bk, ef, cQ, cR, eg, cS, eh, jx, bl, ei int32
	var aB, jy, ej, ek, jz, jA, jB, e, g, jC, cT, cU, jD, cV, el, jE int32
	var jF, bm, em, en, eo, w, c, ep, d, jG, jH, jI, eq, jJ, jK, cW int32
	var x, bn, er, R, S, es, et, eu, ev, ew, ex, ey, ez, cX, eA, jL int32
	var jM, jN, eB, jO, jP, cY, y, jQ, jR, jS, eC, eD, jT, eE, eF, jU int32
	var jV, jW, eG, jX, eH, eI, jY, jZ, j0, j1, j, T, aC, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, j2, cZ, j3, aD, eS, eT, j4, j5, j6, eU int32
	var i, eV, aE, h, j7, j8, j9, eW, c0, eX, eY, eZ, e0, ka, kb, kc int32
	var kd, e1, aF, ke, kf, kg, kh, e2, e3, ki, C, e4, e5, e6, D, e7 int32
	var kj, kk, e8, c1, e9, fa, fb, kl, km, kn, ko, kp, kq, kr, ks, aG int32
	var E, k, fc, fd, fe, ff, kt, ku, fg, fh, fi, kv, bo, c2, fj, z int32
	var fk, bp, fl, fm, kw, kx, fn, ky, kz, f, fo, fp, kA, c3, kB, aH int32
	var fq, fr, kC, kD, kE, fs, r, kF, kG, c4, c5, ft, fu, fv, fw, aI int32
	var U, fx, fy, kH, fz, fA, fB, fC, n, fD, fE, kI, c6, kJ, aJ, fF int32
	var fG, kK, kL, kM, fH, s, kN, kO, c7, c8, fI, fJ, fK, fL, aK, V int32
	var fM, fN, kP, fO, fP, fQ, fR, W, fS, kQ, kR, fT, c9, kS, fU, fV int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, fW, fX, k1, o, fY, fZ, f0, f1 int32
	var k2, k3, da, k4, k5, f2, k6, f3, k7, k8, k9, la, F, f4, f5, f6 int32
	var A, db, lb, dc, bq, f7, f8, dd, br, X, B, f9, lc, ld, ga, le int32
	var gb, lf, G, gc, gd, ge, gf, lg, de, lh, aL, gg, gh, li, lj, lk int32
	var gi, t, ll, lm, df, dg, gj, gk, gl, gm, aM, Y, gn, gp, ln, gq int32
	var gr, gs, gt, bs, lo, gu, lp, dh, lq, aN, gv, gw, lr, ls, lt, gx int32
	var p, gy, aO, lu, lv, di, dj, gz, gA, gB, gC, Z, aP, gD, gE, aa int32
	var gF, gG, gH, gI, gJ, gK, gL, bt, dk, gM, gN, gO, gP, gQ, gR, dl int32
	var bu, gS, gT, gU, ab, H, gV, lw, lx, ly, dm, gW, gX, lz, lA, u int32
	var gY, ac, lB, lC, dn, do, gZ, g0, g1, g2, g3, aQ, dp, g4, g5, g6 int32
	var g7, g8, g9, ha, aR, aS, aT, aU, aV, aW, dq, hb, hc, aX, dr, lD int32
	var bv, ds, hd, l, he, lE, dt, lF, bw, hf, hg, lG, lH, lI, hh, hi int32
	var hj, lJ, du, lK, aY, hk, hl, lL, lM, lN, hm, v, lO, lP, dv, dw int32
	var hn, ho, hp, hq, aZ, ad, hr, hs, ae, ht, hu, hv, hw, a0, dx, af int32
	var a1, hx, hy, hz, a2, a3, hA, hB, I, lQ, lR, bx, dy, hC, hD, hE int32
	var hF, hG, ag, hH, a4, ah, hI, hJ, hK, hL, hM, hN, dz, hO, dA, dB int32
	var hP, hQ, lS, lT, dC, dD, hR, hS, hT, hU, a5, ai, hV, hW, by, hX int32
	var hY, hZ, h0, dE, h1, h2, h3, h4, h5, h6, h7, h8, lU, lV, aj, dF int32
	var h9, ia, ib, lW, lX, lY, lZ, l4, l5, l6, l7, ic, id, l8, ak, a6 int32
	var ie, ig, ih, ii, bz, bA, bB, bC, bD, bE, bF, ij, ik, il, im, in int32
	var io, ip, dG, dH, dI, dJ, dK, dL, dM, dN, iq, a7, bG, bH, bI, dO int32
	var dP, dQ, ir, is, it, iu, iv, iw, ix, iy, iz, bJ, dR, dS, dT, dU int32
	var dV, dW, bK, dX, dY, iA, iB, bL, bM, bN, bO, bP, bQ, bR, bS, iC int32
	var iD, a8, a9, ba, bb, bc, bd, be, al, am, J, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, iE, iF, iG, iH, dZ, d0, d1, d2, d3, d4, d5, d6, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, iI, iJ, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, iK, iL, iM, an, ao, ap, aq, cm, ar, as int32
	var at, au, av, aw, ax, ay, cn, az, bf, co, cp, d7, cq, cr, aA, cs int32
	var ct, iN, iO, iP, iQ, iR, iS, iT, d8, cu, cv, cw, cx, cy, cz, cA int32
	var cB, iU, iV, K, q, L, N, O, P, Q, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, cC, i6, i7, cD, i8, i9, cE, ja, jb, jc, cF, l9 int32
	var ma, mb, cG, jd, je, cH, jf, jg, cI, jh, ji, jj, bg, bh int32
	var mc, md, me, mf, jk, jl, jm, mg, mh, jn, jo, mi, mj, mk, jp, jq int64
	var ml, mm, mn float64
	_, _, _ = jy, jB, mb
	cJ = 0
	jr = m.G0
	b = jr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d9 = m.G1
	mc = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = md
	if l3 == cJ {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cK < 0 {
		goto s
	}
	if cK == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 61432
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 30434
	jy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	ej = aB + 6331
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	if l2 < 2 {
		goto bE
	}
	ek = 3
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	jz = m.G10
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, aB+123345, b)
	a = m.M
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cH == 0 {
		goto t
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jf {
		goto t
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jg
	if jg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
t:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cI == 0 {
		goto u
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jh {
		goto u
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ji
	if ji != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
u:
	jj = m.G1
	Fn388(m, jj+61421, 5807, jj+2422)
	a = m.M
	bg = 0
	bh = b
h:
	m.G0 = bh + 112
	return bg
s:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cG == 0 {
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jd {
		goto g
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = je
	if je != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF + 61432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cF + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF + 30434
	l9 = m.G10
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_Format(m, ma, cF+123345, b+32)
	a = m.M
	goto s
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	cU = Fn394(m, jC, g, cT)
	a = m.M
	if cU != 0 {
		goto bG
	}
	bG = cT
	bH = 0
	bI = 5837
v:
	an = bG
	ao = bH
	ap = bI
	aq = 0
c:
	cm = 0
	ar = an
	as = cm
	at = ao
	au = ap
	av = aq
	aw = cm
	ax = cm
	ay = cm
d:
	cn = ar
	az = 0
	bf = b
	co = as
	cp = at
	d7 = au
	cq = av
	cr = aw
	aA = ax
	cs = ay
af:
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+108))
	if ct == 0 {
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iP {
		goto x
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iQ
	if iQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if az == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	iT = m.G1
	Fn388(m, iT+61421, d7, iT+2422)
	a = m.M
	d8 = 0
	if cn == d8 {
		K = d8
		q = bf
		L = co
		N = cp
		O = cq
		P = cr
		Q = cs
		goto z
	}
	cu = d8
	cv = cn
	cw = bf
	cx = co
	cy = cp
	cz = cq
	cA = cr
	cB = cs
bH:
	iU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iU {
		K = cu
		q = cw
		L = cx
		N = cy
		O = cz
		P = cA
		Q = cB
		goto z
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iV
	if iV != 0 {
		K = cu
		q = cw
		L = cx
		N = cy
		O = cz
		P = cA
		Q = cB
		goto z
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	K = cu
	q = cw
	L = cx
	N = cy
	O = cz
	P = cA
	Q = cB
z:
	if N == 0 {
		goto A
	}
	iW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iW {
		goto A
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iX
	if iX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	iY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iY {
		goto B
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iZ
	if iZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i0 {
		goto C
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i1
	if i1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if Q == 0 {
		goto D
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i2 {
		goto D
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3
	if i3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if L == 0 {
		goto E
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto E
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if cC == 0 {
		goto F
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i6 {
		goto F
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i7
	if i7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if cD == 0 {
		goto G
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i8 {
		goto G
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i9
	if i9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
G:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if cE == 0 {
		bg = K
		bh = q
		goto h
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ja {
		bg = K
		bh = q
		goto h
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jb
	if jb != 0 {
		bg = K
		bh = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bg = K
	bh = q
	goto h
aa:
	switch l2 + -2 {
	case 0:
		cQ = cJ
		goto ag
	case 1:
		goto bI
	default:
		goto bB
	}
ab:
	cO = 0
	js = m.G1
	jt = Fn524(m, l3, l1+l2<<2, b+80, cO, b+64, l2, cK, js+61432, cO)
	a = m.M
	if jt < cO {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ed != 0 {
		bj = ed
		goto bJ
	}
	ju = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[2])))
	ee = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ee {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ee + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = bi
bJ:
	if 1 < uint32(l2) {
		e = bj
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if jv == 0 {
		jc = l2
		goto ae
	}
	cP = l2 + 1
	if cP == 2 {
		e = bj
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b+64+cP<<2)))
	if jw == 0 {
		jc = cP
		goto ae
	}
	e = bj
	goto b
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ec {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ec + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	goto ab
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eb {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eb + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	goto ac
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ea {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ea + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	goto ad
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eg + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eh + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	if cQ != 0 {
		e = cQ
		goto b
	}
	jx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[2])))
	ei = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ei {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ei + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	e = bl
	goto b
bI:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ef {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ef + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	cQ = bk
	goto ag
bC:
	ej = aB + 7301
	goto bD
bE:
	ek = 2
	goto bF
ah:
	an = iL
	ao = iK
	ap = en
	aq = iM
	goto c
i:
	cn = cc
	az = cd
	bf = ce
	co = cf
	cp = cg
	d7 = ck
	cq = ch
	cr = ci
	aA = cj
	cs = cl
	goto af
ai:
	iI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iI {
		cc = b1
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b7
		ci = b8
		cj = b9
		ck = ca
		cl = cb
		goto i
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iJ
	if iJ != 0 {
		cc = b1
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b7
		ci = b8
		cj = b9
		ck = ca
		cl = cb
		goto i
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	goto i
aj:
	if d1 == 0 {
		cc = d
		cd = dZ
		ce = b
		cf = d0
		cg = c
		ch = d2
		ci = d3
		cj = d4
		ck = d5
		cl = d6
		goto i
	}
	b1 = d
	b2 = dZ
	b3 = b
	b4 = d0
	b5 = c
	b6 = d1
	b7 = d2
	b8 = d3
	b9 = d4
	ca = d5
	cb = d6
	goto ai
j:
	iE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iE {
		goto ak
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iF
	if iF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ak:
	if J == 0 {
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iG {
		goto H
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iH
	if iH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dZ = bW
	d0 = bT
	d1 = bU
	d2 = bV
	d3 = bX
	d4 = bY
	d5 = bZ
	d6 = b0
	goto aj
k:
	al = 0
	if a8 == al {
		dZ = al
		d0 = a9
		d1 = ba
		d2 = bb
		d3 = bc
		d4 = al
		d5 = bd
		d6 = be
		goto aj
	}
	am = a8
	J = al
	bT = a9
	bU = ba
	bV = bb
	bW = al
	bX = bc
	bY = al
	bZ = bd
	b0 = be
	goto j
al:
	iC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iC {
		a8 = bL
		a9 = bN
		ba = bO
		bb = bP
		bc = bQ
		bd = bR
		be = bS
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iD
	if iD != 0 {
		a8 = bL
		a9 = bN
		ba = bO
		bb = bP
		bc = bQ
		bd = bR
		be = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	a8 = bL
	a9 = bN
	ba = bO
	bb = bP
	bc = bQ
	bd = bR
	be = bS
	goto k
am:
	iA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	if dS == 0 {
		a8 = dR
		a9 = dT
		ba = dU
		bb = dV
		bc = dW
		bd = dX
		be = dY
		goto k
	}
	bL = dR
	bM = dS
	bN = dT
	bO = dU
	bP = dV
	bQ = dW
	bR = dX
	bS = dY
	goto al
ao:
	bJ = 0
	dR = iv
	dS = iw
	dT = bJ
	dU = ix
	dV = bJ
	dW = bJ
	bK = iy
	dX = iz
	dY = bJ
	goto am
ap:
	iv = ir
	iw = 0
	ix = is
	iy = it
	iz = iu
	goto ao
I:
	ir = 0
	is = dO
	it = dP
	iu = dQ
	goto ap
bG:
	jD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[3])))
	el = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < el {
		bm = cV
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = el + 1
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[3])))
	bm = jF
bS:
	em = 0
	en = 5840
	eo = Fn598(m, bm, e)
	a = m.M
	if eo < em {
		iK = bm
		iL = cU
		iM = em
		goto ah
	}
	w = b + 84
	c = bm
	ep = eo
	d = cU
bT:
	if ep == 0 {
		goto aq
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jH = m.G36
	if jG != jH {
		goto bU
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if jI&2 != 0 {
		goto bV
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		x = d
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
	x = d
ar:
	bn = 0
	er = 5840
	R = Fn626(m, e, c, bn)
	a = m.M
	if R == bn {
		dO = bn
		dP = x
		dQ = er
		goto I
	}
	S = m.Env.PyNumber_Lshift(m, x, R)
	a = m.M
	if S != 0 {
		goto bW
	}
	iv = 0
	iw = R
	ix = bn
	iy = x
	iz = er
	goto ao
as:
	a7 = 0
	cn = d
	az = a7
	bf = b
	co = a7
	cp = c
	d7 = 5841
	cq = cX
	cr = a7
	aA = a7
	cs = a7
	goto af
at:
	bG = d
	bH = c
	bI = 5842
	goto v
J:
	iq = 0
	am = dG
	J = dH
	bT = dI
	bU = dJ
	bV = dK
	bW = iq
	bX = dL
	bY = iq
	bZ = dM
	b0 = dN
	goto j
au:
	dG = ij
	dH = ik
	dI = il
	dJ = 0
	dK = im
	dL = in
	dM = io
	dN = ip
	goto J
l:
	bF = 0
	ij = bC
	ik = bF
	il = bF
	im = bD
	in = bF
	io = bE
	ip = bF
	goto au
m:
	bB = 0
	dG = i
	dH = bB
	dI = bB
	dJ = l
	dK = bz
	dL = bB
	dM = bA
	dN = bB
	goto J
bX:
	bz = aE
	bA = 5843
	goto m
n:
	he = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[4])))
	dt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[5])))
	lF = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, lE, dt, lF)
	a = m.M
	if bw == 0 {
		goto bY
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hf {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
b0:
	hj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[4])))
	du = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[6])))
	lK = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, du, lK)
	a = m.M
	if aY == 0 {
		goto b1
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hk {
		v = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hk + 1
	v = aY
av:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G43
	if lO == lP {
		goto b2
	}
	aZ = v
	ad = 0
	hr = w
	hs = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn399(m, aZ, hr, hs)
	a = m.M
	if ad == 0 {
		goto K
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ht {
		goto K
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hu
	if hu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
K:
	hv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hv {
		goto aw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hw
	if hw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aw:
	a0 = 5843
	dx = 0
	if ae == dx {
		bz = dx
		bA = a0
		goto m
	}
	af = Fn590(m, g, ae, 0)
	a = m.M
	if af != 0 {
		goto b4
	}
	a1 = 0
	am = i
	J = a1
	bT = a1
	bU = l
	bV = dx
	bW = a1
	bX = a1
	bY = ae
	bZ = a0
	b0 = a1
	goto j
ax:
	if 1073741823 < ds {
		l = bv
		goto n
	}
	hd = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hd
	if hd != 0 {
		l = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = bv
	goto n
o:
	if aX != 0 {
		goto b5
	}
	dr = 0
	ij = i
	ik = h
	il = dr
	im = aE
	in = dr
	io = eV
	ip = dr
	goto au
ay:
	dO = 0
	dP = hc
	dQ = 5847
	goto I
az:
	an = d
	ao = c
	ap = 5847
	aq = hb
	goto c
L:
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if e4 == -1 {
		hc = C
		goto ay
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	D = m.Env.PyLong_FromSsize_t(m, e4*-10)
	a = m.M
	if D == 0 {
		goto aB
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kj = m.G36
	kk = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[7])))
	if e7 != kj {
		goto b6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1&1 == 0 {
		goto b7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		E = e
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e9 + 1
	E = e
aC:
	k = m.Env.PyNumber_FloorDivide(m, D, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto b8
	}
	ir = E
	is = 0
	it = D
	iu = 5847
	goto ap
b9:
	ki = m.Env.PyLong_FromLong(m, aF<<1)
	a = m.M
	aX = ki
	goto o
aD:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kh = m.G17
	if kg != kh {
		goto ca
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		C = g
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e2 + 1
	C = g
	goto L
aE:
	eR = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[4])))
	cZ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[8])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cZ, j3)
	a = m.M
	if aD == 0 {
		goto cb
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eS {
		i = aD
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eS + 1
	i = aD
aF:
	eV = 5842
	aE = 0
	h = Fn572(m, g, d, aE)
	a = m.M
	if h == aE {
		bC = i
		bD = aE
		bE = eV
		goto l
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[9])))
	if j7 != j8 {
		goto aG
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c0&1 == 0 {
		goto cc
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if eX <= 1073741823 {
		goto cd
	}
	l = h
	goto n
aq:
	cX = 0
	eA = Fn675(m, c, e)
	a = m.M
	if eA < cX {
		goto as
	}
	if eA == 0 {
		goto aD
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jM = m.G36
	if jL != jM {
		goto ce
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if jN&2 != 0 {
		goto cf
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		y = d
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
	y = d
aH:
	jQ = m.G5
	if c == jQ {
		goto cg
	}
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = m.G36
	if jR != jS {
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eC) {
		goto ch
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto aI
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eE = jT * (1 - eD&3)
	if eE != 0 {
		goto ci
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eF + 1
	j = c
a:
	if j != 0 {
		goto cj
	}
	bC = y
	bD = 0
	bE = 5841
	goto l
aJ:
	if cW == 0 {
		bG = d
		bH = c
		bI = en
		goto v
	}
	x = cW
	goto ar
bU:
	jK = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cW = jK
	goto aJ
bV:
	jJ = Fn596(m, d)
	a = m.M
	cW = jJ
	goto aJ
bW:
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	ew = 0
	ex = Fn574(m, S, g)
	a = m.M
	if !(ew <= ex) {
		bC = S
		bD = ew
		bE = 5840
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	if ex != 0 {
		goto aE
	}
	goto aq
aN:
	if cY == 0 {
		goto as
	}
	y = cY
	goto aH
ce:
	jP = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cY = jP
	goto aN
cf:
	jO = Fn596(m, d)
	a = m.M
	cY = jO
	goto aN
cg:
	j0 = m.G5
	j1 = m.Env.PyNumber_Subtract(m, j0, e)
	a = m.M
	j = j1
	goto a
M:
	jZ = Fn421(m, c, e, 0)
	a = m.M
	j = jZ
	goto a
aI:
	jX = m.G36
	eH = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if eH == 0 {
		goto M
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto M
	}
	jY = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = jY
	goto a
ch:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if jW&1 == 0 {
		goto aI
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
	j = c
	goto a
ci:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jV = m.Env.PyLong_FromSsize_t(m, jU*(1-eC&3)-eE)
	a = m.M
	j = jV
	goto a
cj:
	T = m.Env.PyNumber_Rshift(m, y, j)
	a = m.M
	if T == 0 {
		aC = 0
		bL = y
		bM = j
		bN = aC
		bO = aC
		bP = aC
		bQ = aC
		bR = 5841
		bS = aC
		goto al
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aP
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	eN = 0
	eO = Fn574(m, T, g)
	a = m.M
	if !(eN <= eO) {
		dO = eN
		dP = T
		dQ = 5841
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	if eO == 0 {
		goto aD
	}
	goto aE
cb:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ck
	}
	j4 = m.G11
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, eT, j5)
	a = m.M
	if j6 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eU = Fn410(m, cZ)
	a = m.M
	if eU == 0 {
		goto at
	}
	i = eU
	goto aF
aG:
	kf = m.Env.PyNumber_Lshift(m, h, eW)
	a = m.M
	aX = kf
	goto o
cc:
	eZ = c0 & 2
	e0 = int32(uint32(c0) >> 3)
	if e0 == 1 {
		goto cl
	}
	if e0 != 2 {
		goto cm
	}
	me = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	mf = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	jk = me<<30 | mf
	if eZ != 0 {
		goto cn
	}
	jl = jk
co:
	jm = jl
cp:
	ke = m.Env.PyLong_FromLongLong(m, jm<<1)
	a = m.M
	aX = ke
	goto o
cd:
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	bv = h
	ds = eY
	goto ax
cl:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eZ != 0 {
		goto cq
	}
	aF = e1
cr:
	if aF < 0 {
		goto aG
	}
	if uint32(aF) < 1073741824 {
		goto b9
	}
	jm = base.I64_extend_i32_u(aF)
	goto cp
cm:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+44))
	kd = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, eW)
	a = m.M
	aX = kd
	goto o
cn:
	jl = 0 - jk
	goto co
cq:
	aF = 0 - e1
	goto cr
ca:
	e3 = m.Env.PyObject_Str(m, g)
	a = m.M
	if e3 != 0 {
		C = e3
		goto L
	}
	hb = cX
	goto az
aB:
	bG = d
	bH = c
	bI = 5847
	goto v
p:
	if aG == 0 {
		hc = D
		goto ay
	}
	E = aG
	goto aC
b6:
	kq = m.G35
	if e7 != kq {
		goto cs
	}
	ml = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kr = m.Env.PyFloat_FromDouble(m, base.F64_mul(ml, float64(3)))
	a = m.M
	aG = kr
	goto p
b7:
	if c1&-8 != 8 {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1&2 != 0 {
		goto cu
	}
	fb = fa
cv:
	kl = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fb)*3)
	a = m.M
	aG = kl
	goto p
ct:
	km = m.G36
	kn = *(*int32)(unsafe.Add(a, uint32(km)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	kp = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, e8, e)
	a = m.M
	aG = kp
	goto p
cu:
	fb = 0 - fa
	goto cv
cs:
	ks = m.Env.PyNumber_Multiply(m, e8, e)
	a = m.M
	aG = ks
	goto p
b8:
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto aR
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto aS
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	if fg <= 1073741823 {
		goto cx
	}
	z = k
N:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fk
	bp = m.Env.PyNumber_Negative(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		goto cy
	}
	bC = z
	bD = fk
	bE = 5847
	goto l
aT:
	if 1073741823 < c2 {
		z = bo
		goto N
	}
	fj = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		z = bo
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = bo
	goto N
cw:
	fi = m.Env.PyNumber_Long(m, k)
	a = m.M
	if fi == 0 {
		goto aB
	}
	kv = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = fi
	c2 = kv
	goto aT
cx:
	fh = fg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fh
	bo = k
	c2 = fh
	goto aT
cy:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	kw = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kx = m.G36
	if kw == kx {
		f = bp
		goto cz
	}
	fn = 0
	ky = Fn707(m, b+108)
	a = m.M
	if ky < fn {
		hb = fn
		goto az
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = kz
cz:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fo
	fp = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[4])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[6])))
	kB = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, kA, c3, kB)
	a = m.M
	if aH == fo {
		goto cA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fq {
		r = aH
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fq + 1
	r = aH
aV:
	kF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kG = m.G43
	if kF == kG {
		goto cB
	}
	aI = r
	U = 0
	fx = -2147483646
	fy = w
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	kH = Fn399(m, aI, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kH
	if U == 0 {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fz {
		goto O
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fA
	if fA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fB {
		goto aW
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC
	if fC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto P
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fD
	fE = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[4])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[8])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, kI, c6, kJ)
	a = m.M
	if aJ == fD {
		goto cD
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fF {
		s = aJ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fF + 1
	s = aJ
aX:
	kN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kO = m.G43
	if kN == kO {
		goto cE
	}
	aK = s
	V = 0
	fM = -2147483646
	fN = w
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	kP = Fn399(m, aK, fN, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kP
	if V == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto Q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	fQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aY:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kQ = m.G36
	kR = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[9])))
	if fS != kQ {
		goto cG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c9&1 == 0 {
		goto cH
	}
	kS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = kS
e:
	fY = 5850
	if o != 0 {
		goto cI
	}
	fZ = 0
	ar = d
	as = fZ
	at = c
	au = fY
	av = f
	aw = n
	ax = fZ
	ay = W
	goto d
P:
	an = d
	ao = c
	ap = 5848
	aq = f
	goto c
cA:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cJ
	}
	kC = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, fr, kD)
	a = m.M
	if kE == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fs = Fn410(m, c3)
	a = m.M
	if fs == 0 {
		goto P
	}
	r = fs
	goto aV
cB:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ft {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ft + 1
cK:
	fu = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fu {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fu + 1
cL:
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto aZ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	aI = c4
	U = c5
	fx = 3
	fy = b + 80
	goto cC
R:
	dq = 0
	ar = d
	as = dq
	at = c
	au = 5849
	av = f
	aw = n
	ax = dq
	ay = dq
	goto d
cD:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cM
	}
	kK = m.G11
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, fG, kL)
	a = m.M
	if kM == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fH = Fn410(m, c6)
	a = m.M
	if fH == 0 {
		goto R
	}
	s = fH
	goto aX
cE:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fI {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fI + 1
cN:
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fJ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fJ + 1
cO:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	aK = c7
	V = c8
	fM = 3
	fN = b + 80
	goto cF
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fU != 0 {
		goto cQ
	}
	fX = fW
cR:
	k1 = m.Env.PyLong_FromLong(m, fX+-1)
	a = m.M
	o = k1
	goto e
cG:
	kY = m.G35
	if fS != kY {
		goto cS
	}
	mm = *(*float64)(unsafe.Add(a, uint32(f)+8))
	kZ = m.Env.PyFloat_FromDouble(m, base.F64_add(mm, float64(-1)))
	a = m.M
	o = kZ
	goto e
cH:
	fU = c9 & 2
	fV = int32(uint32(c9) >> 3)
	if fV == 1 {
		goto cP
	}
	if fV != 2 {
		goto cT
	}
	mg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mh = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	jn = mg<<30 | mh
	if fU != 0 {
		goto cU
	}
	jo = jn
cV:
	kT = m.Env.PyLong_FromLongLong(m, jo+-1)
	a = m.M
	o = kT
	goto e
cT:
	kU = m.G36
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	kX = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, f, fT)
	a = m.M
	o = kX
	goto e
cU:
	jo = 0 - jn
	goto cV
cS:
	k0 = m.Env.PyNumber_Subtract(m, f, fT)
	a = m.M
	o = k0
	goto e
cQ:
	fX = 0 - fW
	goto cR
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	f0 = m.G1
	mi = *(*int64)(unsafe.Add(a, uint32(f0)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mi
	f1 = b + 80 | 4
	k2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[10])))
	k3 = m.G53
	da = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if k2 != da {
		goto cW
	}
	f2 = 24
cX:
	k6 = m.G53
	f3 = *(*int32)(unsafe.Add(a, uint32(k6+f2)))
	if f3 == 0 {
		goto a1
	}
	k7 = m.G53
	k8 = m.T0[f3].(func(*base.Module, int32, int32, int32, int32) int32)(m, k7, f1, -2147483645, 0)
	a = m.M
	F = k8
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto a2
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	f6 = 0
	if F == f6 {
		goto a3
	}
	A = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if A == 0 {
		goto a3
	}
	db = 5850
	lb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(lb)+112))
	if dc != 0 {
		goto cZ
	}
	bq = 0
	aR = bq
	aS = bq
	aT = bq
	aU = bq
	aV = db
	aW = W
q:
	dR = aR
	dS = aS
	dT = aT
	dU = aU
	dV = f
	dW = n
	bK = A
	dX = aV
	dY = aW
	goto am
a1:
	k9 = m.G53
	la = m.Env.PyObject_VectorcallDict(m, k9, f1, int32(-2147483645), int32(0))
	a = m.M
	F = la
	goto cY
cW:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+85)))
	if k4&8 == 0 {
		goto a1
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(da)+28))
	f2 = k5
	goto cX
a3:
	ar = d
	as = f6
	at = c
	au = fY
	av = f
	aw = n
	ax = 0
	ay = W
	goto d
cZ:
	f7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f7 {
		goto a4
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f8
	if f8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	dd = m.T0[dc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if dd != 0 {
		goto c0
	}
	ab = 0
	H = W
c1:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto a5
	}
	lw = m.G22
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = Fn440(m, gV, lx)
	a = m.M
	if ly != 0 {
		goto c2
	}
	dm = 0
	aR = dm
	aS = dm
	aT = ab
	aU = dm
	aV = db
	aW = H
	goto q
c0:
	br = dd
	X = 0
	B = W
c3:
	f9 = m.G5
	if br == f9 {
		G = f9
		goto S
	}
	lc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ld = m.G36
	if lc == ld {
		G = br
		goto S
	}
	ga = 0
	le = Fn707(m, b+108)
	a = m.M
	if ga <= le {
		goto c4
	}
	gb = 0
	aR = gb
	aS = gb
	aT = X
	aU = ga
	aV = db
	aW = B
	goto q
a6:
	aR = gS
	aS = 0
	aT = G
	aU = gT
	aV = gU
	aW = B
	goto q
r:
	gS = 0
	gT = bu
	gU = 5851
	goto a6
c5:
	bu = 0
	goto r
S:
	if X == 0 {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	gf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[4])))
	de = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[8])))
	lh = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lg, de, lh)
	a = m.M
	if aL == ge {
		goto c6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gg {
		t = aL
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg + 1
	t = aL
a7:
	ll = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G43
	if ll == lm {
		goto c7
	}
	aM = t
	Y = 0
	gn = -2147483646
	gp = w
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	ln = Fn399(m, aM, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ln
	if Y == 0 {
		goto U
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	gs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gs {
		goto a8
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gt
	if gt != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a8:
	bs = 0
	lo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lo == bs {
		bu = bs
		goto r
	}
	gu = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[8])))
	lq = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dh, lq)
	a = m.M
	if aN == 0 {
		goto c9
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		p = aN
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gv + 1
	p = aN
a9:
	gy = 0
	aO = Fn572(m, n, B, gy)
	a = m.M
	if aO != 0 {
		goto da
	}
	aR = 0
	aS = p
	aT = G
	aU = gy
	aV = 5851
	aW = B
	goto q
c4:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = lf
	goto S
V:
	goto c5
c6:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto db
	}
	li = m.G11
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, gh, lj)
	a = m.M
	if lk == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	gi = Fn410(m, de)
	a = m.M
	if gi == 0 {
		goto V
	}
	t = gi
	goto a7
c7:
	df = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gj {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gj + 1
dc:
	gk = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gk {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gk + 1
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gl {
		goto ba
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gm
	if gm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	aM = df
	Y = dg
	gn = 3
	gp = b + 80
	goto c8
c9:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto de
	}
	lr = m.G11
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, gw, ls)
	a = m.M
	if lt == 0 {
		bu = bs
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gx = Fn410(m, dh)
	a = m.M
	if gx == 0 {
		bu = bs
		goto r
	}
	p = gx
	goto a9
da:
	lu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lv = m.G43
	if lu == lv {
		goto df
	}
	Z = 0
	aP = p
	gD = -2147483646
	gE = w
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = Fn399(m, aP, gE, gD)
	a = m.M
	if Z == 0 {
		goto W
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	gH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bb:
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	if aa == 0 {
		goto V
	}
	gL = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dk = Fn394(m, bt, aa, gL)
	a = m.M
	if dk != 0 {
		goto dh
	}
	gS = gL
	gT = aa
	gU = 5851
	goto a6
df:
	di = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gz {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gz + 1
di:
	gA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gA + 1
dj:
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gB {
		goto bd
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gC
	if gC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	Z = dj
	aP = di
	gD = 3
	gE = b + 80
	goto dg
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gM {
		goto be
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gN
	if gN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
be:
	gO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gO {
		goto bf
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gP
	if gP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	dl = m.T0[dc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	if dl == 0 {
		ab = G
		H = dk
		goto c1
	}
	br = dl
	X = G
	B = dk
	goto c3
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto bh
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bh:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[8])))
	u = Fn382(m, lA)
	a = m.M
	if u != 0 {
		goto dk
	}
	ar = d
	as = ab
	at = c
	au = 5853
	av = f
	aw = n
	ax = 0
	ay = H
	goto d
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
dk:
	gY = 0
	ac = Fn572(m, H, d, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	if ac == 0 {
		b1 = d
		b2 = 0
		b3 = b
		b4 = ab
		b5 = c
		b6 = u
		b7 = f
		b8 = n
		b9 = gY
		ca = 5853
		cb = H
		goto ai
	}
	lB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lC = m.G43
	if lB == lC {
		goto dl
	}
	g3 = -2147483646
	aQ = u
	dp = 0
	g4 = w
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	g5 = Fn399(m, aQ, g4, g3)
	a = m.M
	Fn368(m, dp)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	if g5 != 0 {
		cu = g5
		cv = d
		cw = b
		cx = ab
		cy = c
		cz = f
		cA = n
		cB = H
		goto bH
	}
	ar = d
	as = ab
	at = c
	au = 5853
	av = f
	aw = n
	ax = g8
	ay = H
	goto d
dl:
	dn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	do = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gZ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gZ + 1
dn:
	g0 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g0 + 1
do:
	g1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g1 {
		goto bk
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g2
	if g2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bk:
	g3 = 3
	aQ = dn
	dp = do
	g4 = b + 80
	goto dm
b5:
	lD = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = aX
	ds = lD
	goto ax
X:
	goto bX
bY:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto bl
	}
	lG = m.G11
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hg, lH)
	a = m.M
	if lI != 0 {
		goto dp
	}
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hh
	bz = hh
	bA = 5843
	goto m
bl:
	hi = Fn410(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hi
	if hi == 0 {
		goto X
	}
	goto b0
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
b1:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dq
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, hl, lM)
	a = m.M
	if lN == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hm = Fn410(m, du)
	a = m.M
	if hm == 0 {
		goto X
	}
	v = hm
	goto av
b2:
	dv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hn {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hn + 1
dr:
	ho = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ho {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = ho + 1
ds:
	hp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hp {
		goto bm
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hq
	if hq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bm:
	aZ = dv
	ad = dw
	hr = b + 80
	hs = 3
	goto b3
b4:
	hx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hx {
		goto bn
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hy
	if hy != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bn:
	hz = 0
	a2 = Fn572(m, g, af, hz)
	a = m.M
	if a2 == 0 {
		a3 = 0
		am = i
		J = a3
		bT = a3
		bU = l
		bV = hz
		bW = af
		bX = a3
		bY = a3
		bZ = a0
		b0 = a3
		goto j
	}
	hA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hA {
		goto bo
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hB
	if hB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lR = m.G43
	if lQ == lR {
		goto dt
	}
	hG = -2147483646
	ag = 0
	hH = w
	a4 = I
du:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = Fn399(m, a4, hH, hG)
	a = m.M
	if ag == 0 {
		goto Y
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hI {
		goto Y
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hJ
	if hJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	hK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hK {
		goto bp
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hL
	if hL != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	hM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hM {
		goto bq
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hN
	if hN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	if ah == dz {
		bz = dz
		bA = a0
		goto m
	}
	hO = 0
	dA = Fn590(m, g, ah, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	if dA != 0 {
		goto dv
	}
	dB = 0
	dG = i
	dH = ah
	dI = dB
	dJ = l
	dK = hO
	dL = dB
	dM = a0
	dN = dB
	goto J
dt:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hC {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hC + 1
dw:
	hD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	hE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
br:
	hG = 3
	ag = dy
	hH = b + 80
	a4 = bx
	goto du
dv:
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto bs
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bs:
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = m.G43
	if lS == lT {
		goto dy
	}
	a5 = i
	ai = 0
	hV = -2147483646
	hW = w
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	by = Fn399(m, a5, hW, hV)
	a = m.M
	if ai == 0 {
		goto Z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hX {
		goto Z
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hY
	if hY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hZ {
		goto bt
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h0
	if h0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bt:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < h1 {
		goto bu
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = h2
	if h2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h3 {
		goto bv
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h4
	if h4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bv:
	h5 = 0
	if by != 0 {
		goto dA
	}
	an = d
	ao = c
	ap = 5842
	aq = h5
	goto c
dy:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hR + 1
dB:
	hS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hS {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hS + 1
dC:
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bw:
	a5 = dC
	ai = dD
	hV = 3
	hW = b + 80
	goto dz
dA:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h6 {
		goto bx
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h7
	if h7 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lU = m.G36
	lV = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[9])))
	if h8 != lU {
		goto dD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF&1 == 0 {
		goto dE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h9 {
		a6 = aj
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = h9 + 1
	a6 = aj
by:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto bz
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ig
	if ig != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bz:
	ih = 0
	ii = Fn598(m, a6, e)
	a = m.M
	if ii < ih {
		iK = a6
		iL = by
		iM = ih
		goto ah
	}
	c = a6
	ep = ii
	d = by
	goto bT
f:
	if ak != 0 {
		a6 = ak
		goto by
	}
	an = by
	ao = c
	ap = 5844
	aq = h5
	goto c
dF:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ia != 0 {
		goto dG
	}
	id = ic
dH:
	l8 = m.Env.PyLong_FromLong(m, id+1)
	a = m.M
	ak = l8
	goto f
dD:
	l5 = m.G35
	if h8 != l5 {
		goto dI
	}
	mn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(mn, float64(1)))
	a = m.M
	ak = l6
	goto f
dE:
	ia = dF & 2
	ib = int32(uint32(dF) >> 3)
	if ib == 1 {
		goto dF
	}
	if ib != 2 {
		goto dJ
	}
	mj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	jp = mj<<30 | mk
	if ia != 0 {
		goto dK
	}
	jq = jp
dL:
	lW = m.Env.PyLong_FromLongLong(m, jq+1)
	a = m.M
	ak = lW
	goto f
dJ:
	lX = m.G36
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	ak = l4
	goto f
dK:
	jq = 0 - jp
	goto dL
dI:
	l7 = m.Env.PyNumber_InPlaceAdd(m, c, aj)
	a = m.M
	ak = l7
	goto f
dG:
	id = 0 - ic
	goto dH
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eT, kY, b, kZ, dp, dq, eU, dr, k0, k1, K, ck, k2, k3, k4, cl int32
	var eV, L, h, e, cm, k5, k6, k7, eW, eX, eY, k8, k9, eZ, e0, cn int32
	var la, e1, ds, f, dt, e2, H, e3, j, t, d, lb, lc, e4, ld, du int32
	var e5, dv, e6, dw, e7, dx, e8, e9, le, lf, lg, fa, fb, fc, lh, dy int32
	var li, bf, fd, fe, lj, lk, ll, ff, u, lm, fg, ln, fh, lo, lp, l int32
	var fi, fj, fk, fl, lq, dz, lr, bg, fm, fn, ls, lt, lu, fo, v, lv int32
	var fp, lw, fq, lx, ly, w, fr, fs, ft, lz, lA, dA, dB, fu, fv, fw int32
	var fx, a3, fy, N, fz, fA, lB, O, fB, P, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, Q, fL, a4, fM, fN, fO, fP, I, lC, lD, dC, dD, fQ int32
	var fR, fS, fT, fU, R, fV, a5, lE, S, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, co, f8, f9, ga, gb, J, gc, gd, ge, gf, T int32
	var c, cp, gg, gh, bh, dE, lF, lG, dF, lH, dG, cq, U, gi, lI, cr int32
	var lJ, o, gj, gk, lK, lL, lM, gl, x, lN, gm, lO, gn, lP, lQ, y int32
	var dH, gp, gq, lR, lS, dI, dJ, gr, gs, gt, gu, gv, gw, V, a6, lT int32
	var W, gx, z, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, cs, gJ int32
	var lU, lV, gK, gL, lW, lX, lY, gM, A, lZ, gN, l4, gO, l5, l6, g int32
	var gP, gQ, gR, l7, dK, l8, bi, gS, gT, l9, ma, mb, gU, B, mc, gV int32
	var md, gW, me, mf, C, gX, ct, gY, gZ, mg, mh, dL, dM, g0, g1, g2 int32
	var g3, X, g4, g5, a7, g6, mi, Y, g7, i, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, mj, dN, mk, bj, hj, hk, ml, mm, mn, hl, D int32
	var mo, hm, mp, hn, mq, mr, p, dO, ho, hp, hq, ms, hr, mt, hs, mu int32
	var mv, Z, bk, mw, mx, dP, dQ, ht, hu, hv, hw, aa, hx, a8, hy, my int32
	var ab, hz, k, hA, hB, hC, hD, hE, hF, hG, hH, dR, hI, hJ, hK, dS int32
	var hL, mz, dT, mA, bl, hM, hN, mB, mC, mD, hO, E, mE, hP, mF, hQ int32
	var mG, mH, q, dU, hR, hS, hT, hU, hV, hW, hX, hY, mI, hZ, mJ, h0 int32
	var mK, mL, ac, dV, mM, mN, dW, dX, h1, h2, h3, h4, a9, ad, h5, h6 int32
	var mO, ae, h7, n, h8, h9, ia, ib, ic, id, ie, ig, dY, ih, ii, ij int32
	var dZ, ik, mP, d0, mQ, bm, il, im, mR, mS, mT, in, F, mU, io, mV int32
	var ip, mW, mX, r, d1, d2, iq, ir, mY, is, mZ, it, m0, m1, af, cu int32
	var m2, m3, d3, d4, iu, iv, iw, ix, iy, ag, ba, iz, m4, ah, iA, ai int32
	var iB, iC, iD, iE, iF, iG, iH, iI, d5, iJ, iK, iL, cv, iM, m5, d6 int32
	var m6, bn, iN, iO, m7, m8, m9, iP, G, na, iQ, nb, iR, nc, nd, s int32
	var d7, iS, iT, iU, ne, iV, nf, iW, ng, nh, aj, bo, ni, nj, d8, d9 int32
	var iX, iY, iZ, i0, bb, i1, i2, ak, nk, al, i3, ea, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, eb, jc, jd, je, ec, am, ed, cw, nl, nm, ee, ef int32
	var jf, jg, jh, ji, jj, jk, bc, an, nn, ao, jl, ap, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, cx, jw, jx, jy, jz, aq, jA, jB, jC, cy int32
	var jD, no, np, eg, cz, cA, jE, jF, bd, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, kf, kg, kh, ki, kj, kk, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, kl, bp, bq, br, bs, bt, bu, bv, aH int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, km, kn, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, bH, eL, eM, eN, eO, eP, eQ, eR, eS, ko int32
	var kp, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, kq, kr, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ks, kt, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, aX, aY, aZ, a0, a1, a2 int32
	var kP, be, ce, cf, cg, ch, kQ, kR, kS, kT, kU, kV, do, kW, kX, ci int32
	var cj int32
	var nq int64
	_, _ = k4, k7
	eT = 0
	kY = m.G0
	b = kY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eT
	kZ = m.G1
	nq = *(*int64)(unsafe.Add(a, uint32(kZ)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nq
	if l3 == eT {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dp < 0 {
		goto b
	}
	if dp == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 34005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + 123923
	k5 = m.G10
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, cm+123345, b)
	a = m.M
b:
	kM = m.G1
	Fn1370(m, kM+33991, 623, kM+2819)
	a = m.M
	ci = b
	cj = 0
d:
	m.G0 = ci + 80
	return cj
Q:
	if cf == 0 {
		goto h
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kQ {
		goto h
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kR
	if kR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
h:
	if ch == 0 {
		goto i
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kS {
		goto i
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kT
	if kT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
i:
	if cg == 0 {
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kU {
		goto j
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kV
	if kV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
j:
	do = *(*int32)(unsafe.Add(a, uint32(be)+60))
	if do == 0 {
		ci = be
		cj = ce
		goto d
	}
	kW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < kW {
		ci = be
		cj = ce
		goto d
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kX
	if kX != 0 {
		ci = be
		cj = ce
		goto d
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ci = be
	cj = ce
	goto d
a:
	kP = m.G1
	Fn1370(m, kP+33991, a0, kP+2819)
	a = m.M
	be = aX
	ce = aY
	cf = aZ
	cg = a1
	ch = a2
	goto Q
R:
	kO = 0
	aX = b
	aY = h
	aZ = e
	a0 = kN
	a1 = kO
	a2 = kO
	goto a
bh:
	eY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k8 = m.G20
	if eY == k8 {
		goto bi
	}
	k9 = m.G21
	if eY != k9 {
		goto bj
	}
bi:
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		e0 = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eZ + 1
	e0 = 0
bk:
	f = L
	dt = e0
	e2 = 0
bl:
	H = b + 68
	e3 = 0
	j = e3
	t = e2
	d = e3
k:
	if dt != 0 {
		goto bm
	}
	lb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lc = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lb != lc {
		goto bn
	}
	if e4 <= t {
		goto e
	}
	ld = *(*int32)(unsafe.Add(a, uint32(f)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ld+t<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if e5 < 1073741824 {
		dw = du
		e7 = e5
		goto S
	}
	dx = du
T:
	c = dx
	cp = t + 1
bo:
	if j == 0 {
		goto l
	}
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gg {
		goto l
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gh
	if gh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto bp
	}
	dE = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if bh != 1073741823 {
		goto bq
	}
bp:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+84))
	cq = lG
	U = c + 4
m:
	gi = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[12])))
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[13])))
	lJ = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, lI, cr, lJ)
	a = m.M
	if cq&268435456 == 0 {
		goto br
	}
	if o == 0 {
		goto bs
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gj {
		x = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gj + 1
	x = o
U:
	lN = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[14])))
	lO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if gn == 0 {
		goto bt
	}
	lP = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, x, gm)
	a = m.M
	y = lP
bu:
	dH = 629
	if y == 0 {
		jI = x
		jJ = dH
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gp {
		goto W
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gq
	if gq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	lR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lS = m.G43
	if lR == lS {
		goto bv
	}
	gv = -2147483648
	gw = H
	V = 0
	a6 = y
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	lT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[15])))
	if W == 0 {
		gF = V
		gG = a6
		goto bx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gx + 1
by:
	z = m.Env.PyObject_Vectorcall(m, a6, gw, gv, W)
	a = m.M
	if V == 0 {
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto n
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto X
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		goto Y
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gD
	if gD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Y:
	if z != 0 {
		goto bz
	}
	gE = 0
	gF = gE
	gG = gE
bx:
	gH = 0
	jR = gH
	jS = c
	jT = f
	jU = dH
	jV = c
	jW = d
	jX = gH
	jY = gF
	jZ = gG
bA:
	j0 = jR
	j1 = jS
	j2 = 0
	j3 = jT
	j4 = jU
	j5 = jV
	j6 = jW
	j7 = jX
	j8 = jY
	j9 = jZ
bB:
	ka = j0
	kb = j1
	kc = j2
	kd = 0
	ke = j3
	kf = j4
	kg = j5
	kh = j6
	ki = j7
	kj = j8
	kk = j9
bC:
	cB = ka
	cC = kb
	cD = kc
	cE = b
	cF = kd
	cG = ke
	cH = h
	cI = e
	cJ = kf
	cK = kg
	cL = kh
	cM = ki
	cN = kj
	cO = 0
	cP = kk
o:
	ar = cB
	as = cC
	at = cD
	au = cE
	av = cF
	aw = cG
	ax = cH
	ay = cI
	az = cJ
	aA = cK
	aB = cL
	aC = cM
	aD = cN
	aE = 0
	aF = cO
	aG = cP
c:
	cQ = ar
	cR = as
	cS = at
	cT = au
	cU = av
	cV = 0
	cW = aw
	cX = ax
	cY = ay
	cZ = az
	c0 = aA
	c1 = aB
	c2 = aC
	c3 = aD
	c4 = aE
	c5 = aF
	c6 = aG
p:
	kl = 0
	bp = cQ
	bq = cR
	br = cS
	bs = cT
	bt = cU
	bu = kl
	bv = cV
	aH = cW
	bw = cX
	bx = cY
	by = cZ
	bz = c0
	bA = c1
	bB = c2
	bC = c3
	bD = kl
	bE = c4
	bF = c5
	bG = c6
f:
	km = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < km {
		goto Z
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kn
	if kn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	eC = bp
	eD = br
	eE = bs
	eF = bt
	eG = bu
	eH = bv
	eI = bw
	eJ = bx
	eK = by
	bH = bz
	eL = bA
	eM = bq
	eN = bB
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
	eS = bG
bD:
	if bH == 0 {
		goto q
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ko {
		goto q
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kp
	if kp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	if eN == 0 {
		bI = eC
		bJ = eD
		bK = eE
		bL = eF
		bM = eG
		bN = eH
		bO = eI
		bP = eJ
		bQ = eK
		bR = eL
		bS = eM
		bT = eO
		bU = eP
		bV = eQ
		bW = eR
		bX = eS
		goto r
	}
	c7 = eC
	c8 = eD
	c9 = eE
	da = eF
	db = eG
	dc = eH
	dd = eI
	de = eJ
	df = eK
	dg = eL
	dh = eM
	di = eN
	dj = eO
	dk = eP
	dl = eQ
	dm = eR
	dn = eS
bE:
	kq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kq {
		bI = c7
		bJ = c8
		bK = c9
		bL = da
		bM = db
		bN = dc
		bO = dd
		bP = de
		bQ = df
		bR = dg
		bS = dh
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		goto r
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kr
	if kr != 0 {
		bI = c7
		bJ = c8
		bK = c9
		bL = da
		bM = db
		bN = dc
		bO = dd
		bP = de
		bQ = df
		bR = dg
		bS = dh
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		goto r
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bI = c7
	bJ = c8
	bK = c9
	bL = da
	bM = db
	bN = dc
	bO = dd
	bP = de
	bQ = df
	bR = dg
	bS = dh
	bT = dj
	bU = dk
	bV = dl
	bW = dm
	bX = dn
r:
	if bT == 0 {
		aI = bI
		aJ = bJ
		aK = bK
		aL = bL
		aM = bM
		aN = bN
		aO = bO
		aP = bP
		aQ = bQ
		aR = bR
		aS = bS
		aT = bU
		aU = bV
		aV = bW
		aW = bX
		goto s
	}
	bY = bI
	bZ = bJ
	b0 = bK
	b1 = bL
	b2 = bM
	b3 = bN
	b4 = bO
	b5 = bP
	b6 = bQ
	b7 = bR
	b8 = bS
	b9 = bT
	ca = bU
	cb = bV
	cc = bW
	cd = bX
aa:
	ks = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ks {
		aI = bY
		aJ = bZ
		aK = b0
		aL = b1
		aM = b2
		aN = b3
		aO = b4
		aP = b5
		aQ = b6
		aR = b7
		aS = b8
		aT = ca
		aU = cb
		aV = cc
		aW = cd
		goto s
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kt
	if kt != 0 {
		aI = bY
		aJ = bZ
		aK = b0
		aL = b1
		aM = b2
		aN = b3
		aO = b4
		aP = b5
		aQ = b6
		aR = b7
		aS = b8
		aT = ca
		aU = cb
		aV = cc
		aW = cd
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	aI = bY
	aJ = bZ
	aK = b0
	aL = b1
	aM = b2
	aN = b3
	aO = b4
	aP = b5
	aQ = b6
	aR = b7
	aS = b8
	aT = ca
	aU = cb
	aV = cc
	aW = cd
s:
	if aI == 0 {
		goto t
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ku {
		goto t
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kv
	if kv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	if aW == 0 {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kw {
		goto u
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kx
	if kx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	if aJ == 0 {
		goto v
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ky {
		goto v
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kz
	if kz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
v:
	if aL == 0 {
		goto w
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kA {
		goto w
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB
	if kB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	if aV == 0 {
		goto x
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kC {
		goto x
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kD
	if kD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if aU == 0 {
		goto y
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kE {
		goto y
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kF
	if kF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	if aN == 0 {
		goto z
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kG {
		goto z
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kH
	if kH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kI {
		goto A
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kJ
	if kJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if aT == 0 {
		aX = aK
		aY = aO
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = aS
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kK {
		aX = aK
		aY = aO
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = aS
		goto a
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kL
	if kL != 0 {
		aX = aK
		aY = aO
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aX = aK
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	goto a
bF:
	if K == 0 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eW {
		goto b
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eX
	if eX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
B:
	h = 0
	e = m.Env.PyList_New(m, h)
	a = m.M
	if e != 0 {
		goto bh
	}
	kN = 625
	goto R
O:
	if l2 != 1 {
		goto bg
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	L = cl
	goto B
P:
	dr = 0
	k0 = m.G1
	k1 = Fn1495(m, l3, l1+l2<<2, b+64, dr, b+60, l2, dp, k0+34005, dr)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k1 < dr {
		goto bF
	}
	if l2 != 0 {
		L = K
		goto B
	}
	if K != 0 {
		L = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck + 34005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck + 123923
	k2 = m.G10
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, ck+123345, b+32)
	a = m.M
	goto b
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < eU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = eU + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	goto P
C:
	jR = eu
	jS = ev
	jT = ew
	jU = ex
	jV = ey
	jW = ez
	jX = eA
	jY = eB
	jZ = 0
	goto bA
D:
	eu = 0
	ev = en
	ew = eo
	ex = ep
	ey = eq
	ez = er
	eA = es
	eB = et
	goto C
E:
	en = eh
	eo = ei
	ep = ej
	eq = ek
	er = el
	es = em
	et = 0
	goto D
ab:
	eh = jM
	ei = jN
	ej = jO
	ek = jP
	el = jQ
	em = 0
	goto E
bj:
	cn = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if cn == 0 {
		kN = 626
		goto R
	}
	la = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(la)+112))
	if e1 != 0 {
		f = cn
		dt = e1
		e2 = -1
		goto bl
	}
	ds = 0
	jM = ds
	jN = cn
	jO = 626
	jP = ds
	jQ = ds
	goto ab
ac:
	eh = c
	ei = f
	ej = jL
	ek = c
	el = d
	em = 0
	goto E
ad:
	jL = 629
	goto ac
bI:
	jK = 0
	eu = jI
	ev = c
	ew = f
	ex = jJ
	ey = c
	ez = d
	eA = jK
	eB = jK
	goto C
e:
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	fc = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[13])))
	li = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, lh, dy, li)
	a = m.M
	if bf == 0 {
		goto bJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fd {
		u = bf
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fd + 1
	u = bf
af:
	lm = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[16])))
	ln = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fh == 0 {
		goto bK
	}
	lo = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, u, fg)
	a = m.M
	l = lo
bL:
	if l != 0 {
		goto bM
	}
	fi = 0
	fM = fi
	fN = 641
	fO = u
	fP = fi
bN:
	I = 0
	c7 = fM
	c8 = I
	c9 = b
	da = I
	db = I
	dc = I
	dd = h
	de = e
	df = fN
	dg = d
	dh = j
	di = fO
	dj = fP
	dk = I
	dl = I
	dm = I
	dn = I
	goto bE
bm:
	e8 = m.T0[dt].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if e8 != 0 {
		c = e8
		cp = t
		goto bo
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto e
	}
	le = m.G22
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = Fn1392(m, e9, lf)
	a = m.M
	if lg != 0 {
		goto bO
	}
	jM = j
	jN = f
	jO = 626
	jP = 0
	jQ = d
	goto ab
S:
	*(*int32)(unsafe.Add(a, uint32(dw))) = e7 + 1
	dx = dw
	goto T
bn:
	if e4 <= t {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < e6 {
		dx = dv
		goto T
	}
	dw = dv
	e7 = e6
	goto S
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
bJ:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto ag
	}
	lj = m.G11
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fe, lk)
	a = m.M
	if ll != 0 {
		goto bP
	}
	aX = b
	aY = h
	aZ = e
	a0 = 641
	a1 = d
	a2 = j
	goto a
ag:
	ff = Fn1373(m, dy)
	a = m.M
	if ff != 0 {
		u = ff
		goto af
	}
	aX = b
	aY = h
	aZ = e
	a0 = 641
	a1 = d
	a2 = j
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bK:
	lp = m.Env.PyObject_GetAttr(m, u, fg)
	a = m.M
	l = lp
	goto bL
ah:
	T = 0
	bY = T
	bZ = T
	b0 = b
	b1 = T
	b2 = gd
	b3 = T
	b4 = h
	b5 = e
	b6 = ge
	b7 = d
	b8 = j
	b9 = l
	ca = gf
	cb = T
	cc = T
	cd = T
	goto aa
ai:
	gc = 0
	gd = gc
	ge = 641
	gf = gc
	goto ah
bQ:
	lC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lD = m.G43
	if lC == lD {
		goto bR
	}
	fU = -2147483648
	R = 0
	fV = b + 64 | 4
	a5 = l
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	lE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[17])))
	if S != 0 {
		goto bT
	}
	f8 = a4
	f9 = R
	ga = P
	gb = a5
bU:
	J = 0
	eC = f8
	eD = J
	eE = b
	eF = J
	eG = J
	eH = J
	eI = h
	eJ = e
	eK = 641
	bH = f9
	eL = d
	eM = j
	eN = ga
	eO = gb
	eP = J
	eQ = J
	eR = J
	eS = J
	goto bD
bM:
	fj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fj {
		goto aj
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	fl = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[12])))
	dz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[13])))
	lr = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lq, dz, lr)
	a = m.M
	if bg == 0 {
		goto bV
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fm {
		v = bg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fm + 1
	v = bg
ak:
	lv = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[18])))
	lw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fq == 0 {
		goto bW
	}
	lx = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, v, fp)
	a = m.M
	w = lx
bX:
	fr = 641
	if w != 0 {
		goto bY
	}
	gd = v
	ge = fr
	gf = 0
	goto ah
bV:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto bZ
	}
	ls = m.G11
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fn, lt)
	a = m.M
	if lu == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	fo = Fn1373(m, dz)
	a = m.M
	if fo == 0 {
		goto ai
	}
	v = fo
	goto ak
bW:
	ly = m.Env.PyObject_GetAttr(m, v, fp)
	a = m.M
	w = ly
	goto bX
bY:
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fs {
		goto al
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ft
	if ft != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	lz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lA = m.G43
	if lz == lA {
		goto b0
	}
	a3 = w
	fy = -2147483648
	N = 0
	fz = H
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	fA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lB
	O = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[20])))
	if O == 0 {
		fJ = a3
		fK = N
		goto b2
	}
	fB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fB {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fB + 1
b3:
	P = m.Env.PyObject_Vectorcall(m, a3, fz, fy, O)
	a = m.M
	if N == 0 {
		goto F
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto F
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto am
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	fG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fG {
		goto an
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fH
	if fH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	if P != 0 {
		goto b4
	}
	fI = 0
	fJ = fI
	fK = fI
b2:
	Q = 0
	bY = fJ
	bZ = Q
	b0 = b
	b1 = Q
	b2 = Q
	b3 = fK
	b4 = h
	b5 = e
	b6 = fr
	b7 = d
	b8 = j
	b9 = l
	ca = Q
	cb = Q
	cc = Q
	cd = Q
	goto aa
b0:
	dA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fu + 1
b5:
	fv = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fv + 1
b6:
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	a3 = dA
	fy = 1
	N = dB
	fz = b + 64
	goto b1
b4:
	fL = 0
	a4 = m.Env.PyList_New(m, fL)
	a = m.M
	if a4 != 0 {
		goto bQ
	}
	fM = fL
	fN = 641
	fO = P
	fP = l
	goto bN
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fQ + 1
b7:
	fR = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fR + 1
b8:
	fS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fS {
		goto ap
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fT
	if fT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	fU = 1
	R = dD
	fV = b + 64
	a5 = dC
	goto bS
b9:
	be = b
	ce = fX
	cf = e
	cg = d
	ch = j
	goto Q
bT:
	fW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fW {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fW + 1
ca:
	fX = m.Env.PyObject_Vectorcall(m, a5, fV, fU, S)
	a = m.M
	if R == 0 {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		goto aq
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f2 {
		goto ar
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f3
	if f3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ar:
	f4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f4 {
		goto as
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f5
	if f5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto at
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
at:
	if fX != 0 {
		goto b9
	}
	co = 0
	f8 = co
	f9 = co
	ga = co
	gb = co
	goto bU
bq:
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 2
	dF = c + 4
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	if 1073741821 < bh {
		cq = dG
		U = dF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		cq = dG
		U = dF
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cq = dG
	U = dF
	goto m
V:
	goto bI
g:
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jG {
		j = c
		t = cp
		d = bd
		goto k
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jH
	if jH != 0 {
		j = c
		t = cp
		d = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	t = cp
	d = bd
	goto k
au:
	jE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jE {
		bd = d
		goto g
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jF
	if jF != 0 {
		bd = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bd = d
	goto g
br:
	if o == 0 {
		goto cb
	}
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gK {
		A = o
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gK + 1
	A = o
av:
	lZ = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[16])))
	l4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if gO == 0 {
		goto cc
	}
	l5 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, A, gN)
	a = m.M
	g = l5
cd:
	if g == 0 {
		jI = A
		jJ = 631
		goto V
	}
	gP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gP {
		goto aw
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gQ
	if gQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	gR = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[12])))
	dK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[13])))
	l8 = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, l7, dK, l8)
	a = m.M
	if bi == 0 {
		goto ce
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gS {
		B = bi
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gS + 1
	B = bi
ax:
	mc = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[18])))
	md = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gW == 0 {
		goto cf
	}
	me = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, B, gV)
	a = m.M
	C = me
cg:
	gX = 632
	if C != 0 {
		goto ch
	}
	ct = 0
	ka = ct
	kb = c
	kc = ct
	kd = B
	ke = f
	kf = gX
	kg = c
	kh = d
	ki = ct
	kj = g
	kk = ct
	goto bC
bs:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto ci
	}
	lK = m.G11
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_GivenExceptionMatches(m, gk, lL)
	a = m.M
	if lM == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	gl = Fn1373(m, cr)
	a = m.M
	if gl == 0 {
		goto ad
	}
	x = gl
	goto U
bt:
	lQ = m.Env.PyObject_GetAttr(m, x, gm)
	a = m.M
	y = lQ
	goto bu
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gr + 1
cj:
	gs = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gs {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gs + 1
ck:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gt {
		goto ay
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gu
	if gu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	gv = 1
	gw = b + 64
	V = dJ
	a6 = dI
	goto bw
bz:
	gI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gI <= cs {
		goto az
	}
	if cs <= gI>>1 {
		goto az
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cs + 1
	lU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lU+cs<<2))) = z
	goto au
az:
	lV = m.Env.PyList_Append(m, e, z)
	a = m.M
	if lV != -1 {
		goto au
	}
	en = c
	eo = f
	ep = dH
	eq = c
	er = d
	es = z
	et = 0
	goto D
aA:
	jL = 631
	goto ac
cb:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto cm
	}
	lW = m.G11
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, gL, lX)
	a = m.M
	if lY == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	gM = Fn1373(m, cr)
	a = m.M
	if gM == 0 {
		goto aA
	}
	A = gM
	goto av
cc:
	l6 = m.Env.PyObject_GetAttr(m, A, gN)
	a = m.M
	g = l6
	goto cd
aB:
	en = c
	eo = f
	ep = 632
	eq = c
	er = d
	es = 0
	et = g
	goto D
ce:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto cn
	}
	l9 = m.G11
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, gT, ma)
	a = m.M
	if mb == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	gU = Fn1373(m, dK)
	a = m.M
	if gU == 0 {
		goto aB
	}
	B = gU
	goto ax
cf:
	mf = m.Env.PyObject_GetAttr(m, B, gV)
	a = m.M
	C = mf
	goto cg
ch:
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	mg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mh = m.G43
	if mg == mh {
		goto co
	}
	X = 0
	g4 = -2147483648
	g5 = H
	a7 = C
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	g6 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mi
	Y = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[20])))
	if Y == 0 {
		hf = X
		hg = a7
		goto cq
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7 + 1
cr:
	i = m.Env.PyObject_Vectorcall(m, a7, g5, g4, Y)
	a = m.M
	if X == 0 {
		goto H
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto H
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g9
	if g9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	ha = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ha {
		goto aD
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hb
	if hb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	hc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hc {
		goto aE
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hd
	if hd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	if i != 0 {
		goto cs
	}
	he = 0
	hf = he
	hg = he
cq:
	hh = 0
	hR = hh
	hS = hf
	hT = gX
	hU = hh
	hV = hg
ct:
	hW = 0
	cB = hR
	cC = c
	cD = hS
	cE = b
	cF = hW
	cG = f
	cH = h
	cI = e
	cJ = hT
	cK = c
	cL = d
	cM = hU
	cN = g
	cO = hV
	cP = hW
	goto o
co:
	dL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g0 + 1
cu:
	g1 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < g1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = g1 + 1
cv:
	g2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g2 {
		goto aF
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g3
	if g3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aF:
	X = dM
	g4 = 1
	g5 = b + 64
	a7 = dL
	goto cp
aG:
	eu = i
	ev = c
	ew = f
	ex = 634
	ey = c
	ez = d
	eA = 0
	eB = g
	goto C
aH:
	cA = 0
	cB = i
	cC = c
	cD = cA
	cE = b
	cF = cA
	cG = f
	cH = h
	cI = e
	cJ = 635
	cK = c
	cL = d
	cM = cA
	cN = g
	cO = k
	cP = cA
	goto o
cw:
	hX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hX {
		goto aI
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hY
	if hY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	mI = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[22])))
	mJ = *(*int32)(unsafe.Add(a, uint32(U)))
	h0 = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if h0 == 0 {
		goto cx
	}
	mK = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, hZ)
	a = m.M
	ac = mK
cy:
	if ac != 0 {
		goto cz
	}
	dV = 0
	cB = i
	cC = c
	cD = dV
	cE = b
	cF = q
	cG = f
	cH = h
	cI = e
	cJ = dU
	cK = c
	cL = d
	cM = dV
	cN = g
	cO = k
	cP = dV
	goto o
cs:
	hi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[12])))
	dN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[13])))
	mk = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mj, dN, mk)
	a = m.M
	if bj == 0 {
		goto cA
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hj {
		D = bj
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hj + 1
	D = bj
aJ:
	mo = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[14])))
	mp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if hn == 0 {
		goto cB
	}
	mq = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, D, hm)
	a = m.M
	p = mq
cC:
	dO = 634
	if p != 0 {
		goto cD
	}
	ho = 0
	j0 = i
	j1 = c
	j2 = D
	j3 = f
	j4 = dO
	j5 = c
	j6 = d
	j7 = ho
	j8 = g
	j9 = ho
	goto bB
cA:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto cE
	}
	ml = m.G11
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, hk, mm)
	a = m.M
	if mn == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	hl = Fn1373(m, dN)
	a = m.M
	if hl == 0 {
		goto aG
	}
	D = hl
	goto aJ
cB:
	mr = m.Env.PyObject_GetAttr(m, D, hm)
	a = m.M
	p = mr
	goto cC
cD:
	hp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hp {
		goto aK
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hq
	if hq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	ms = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[23])))
	mt = *(*int32)(unsafe.Add(a, uint32(U)))
	hs = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hs == 0 {
		goto cF
	}
	mu = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	Z = mu
cG:
	if Z != 0 {
		goto cH
	}
	bk = 0
	ar = i
	as = c
	at = bk
	au = b
	av = bk
	aw = f
	ax = h
	ay = e
	az = dO
	aA = c
	aB = d
	aC = bk
	aD = g
	aE = p
	aF = bk
	aG = bk
	goto c
cF:
	mv = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	Z = mv
	goto cG
cH:
	mw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mx = m.G43
	if mw == mx {
		goto cI
	}
	aa = 0
	hx = -2147483648
	a8 = p
	hy = H
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	my = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[15])))
	if ab == 0 {
		hI = Z
		hJ = aa
		hK = a8
		goto cK
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hz {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = hz + 1
cL:
	k = m.Env.PyObject_Vectorcall(m, a8, hy, hx, ab)
	a = m.M
	if aa == 0 {
		goto I
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hA {
		goto I
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hB
	if hB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	hC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hC {
		goto aL
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hD
	if hD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto aM
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	hG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hG {
		goto aN
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hH
	if hH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aN:
	if k != 0 {
		goto cM
	}
	dR = 0
	hI = dR
	hJ = dR
	hK = dR
cK:
	dS = 0
	ar = i
	as = c
	at = hI
	au = b
	av = hJ
	aw = f
	ax = h
	ay = e
	az = dO
	aA = c
	aB = d
	aC = dS
	aD = g
	aE = hK
	aF = dS
	aG = dS
	goto c
cI:
	dP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ht {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ht + 1
cN:
	hu = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hu + 1
cO:
	hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	aa = dQ
	hx = 1
	a8 = dP
	hy = b + 64
	goto cJ
cM:
	hL = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[12])))
	dT = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[13])))
	mA = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mz, dT, mA)
	a = m.M
	if bl == 0 {
		goto cP
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hM {
		E = bl
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hM + 1
	E = bl
aP:
	mE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[14])))
	mF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if hQ == 0 {
		goto cQ
	}
	mG = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, E, hP)
	a = m.M
	q = mG
cR:
	dU = 635
	if q != 0 {
		goto cw
	}
	hR = i
	hS = E
	hT = dU
	hU = 0
	hV = k
	goto ct
cP:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cS
	}
	mB = m.G11
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, hN, mC)
	a = m.M
	if mD == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	hO = Fn1373(m, dT)
	a = m.M
	if hO == 0 {
		goto aH
	}
	E = hO
	goto aP
cQ:
	mH = m.Env.PyObject_GetAttr(m, E, hP)
	a = m.M
	q = mH
	goto cR
cx:
	mL = m.Env.PyObject_GetAttr(m, c, hZ)
	a = m.M
	ac = mL
	goto cy
cz:
	mM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mN = m.G43
	if mM == mN {
		goto cT
	}
	a9 = q
	ad = 0
	h5 = H
	h6 = -2147483648
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	mO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[15])))
	if ae == 0 {
		ih = ac
		ii = a9
		ij = ad
		goto cV
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < h7 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = h7 + 1
cW:
	n = m.Env.PyObject_Vectorcall(m, a9, h5, h6, ae)
	a = m.M
	if ad == 0 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto J
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ia = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ia {
		goto aQ
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ib
	if ib != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	ic = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	ie = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ie {
		goto aS
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ig
	if ig != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aS:
	if n != 0 {
		goto cX
	}
	dY = 0
	ih = dY
	ii = dY
	ij = dY
cV:
	dZ = 0
	cQ = i
	cR = c
	cS = ih
	cT = b
	cU = ii
	cV = ij
	cW = f
	cX = h
	cY = e
	cZ = dU
	c0 = c
	c1 = d
	c2 = dZ
	c3 = g
	c4 = dZ
	c5 = k
	c6 = dZ
	goto p
cT:
	dW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h1 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = h1 + 1
cY:
	h2 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < h2 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = h2 + 1
cZ:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h3 {
		goto aT
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h4
	if h4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	a9 = dW
	ad = dX
	h5 = b + 64
	h6 = 1
	goto cU
cX:
	ik = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[12])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[13])))
	mQ = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mP, d0, mQ)
	a = m.M
	if bm == 0 {
		goto c0
	}
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		F = bm
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = il + 1
	F = bm
aU:
	mU = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[14])))
	mV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if ip == 0 {
		goto c1
	}
	mW = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, F, io)
	a = m.M
	r = mW
c2:
	d1 = 636
	if r != 0 {
		goto c3
	}
	d2 = 0
	ar = i
	as = c
	at = F
	au = b
	av = d2
	aw = f
	ax = h
	ay = e
	az = d1
	aA = c
	aB = d
	aC = d2
	aD = g
	aE = n
	aF = k
	aG = d2
	goto c
aV:
	cz = 0
	ar = i
	as = c
	at = cz
	au = b
	av = cz
	aw = f
	ax = h
	ay = e
	az = 636
	aA = c
	aB = d
	aC = cz
	aD = g
	aE = n
	aF = k
	aG = cz
	goto c
c0:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto c4
	}
	mR = m.G11
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_GivenExceptionMatches(m, im, mS)
	a = m.M
	if mT == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	in = Fn1373(m, d0)
	a = m.M
	if in == 0 {
		goto aV
	}
	F = in
	goto aU
c1:
	mX = m.Env.PyObject_GetAttr(m, F, io)
	a = m.M
	r = mX
	goto c2
c3:
	iq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iq {
		goto aW
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ir
	if ir != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	mY = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[24])))
	mZ = *(*int32)(unsafe.Add(a, uint32(U)))
	it = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if it == 0 {
		goto c5
	}
	m0 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, is)
	a = m.M
	af = m0
c6:
	if af != 0 {
		goto c7
	}
	cu = 0
	cQ = i
	cR = c
	cS = cu
	cT = b
	cU = cu
	cV = r
	cW = f
	cX = h
	cY = e
	cZ = d1
	c0 = c
	c1 = d
	c2 = cu
	c3 = g
	c4 = n
	c5 = k
	c6 = cu
	goto p
c5:
	m1 = m.Env.PyObject_GetAttr(m, c, is)
	a = m.M
	af = m1
	goto c6
c7:
	m2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m3 = m.G43
	if m2 == m3 {
		goto c8
	}
	iy = -2147483648
	ag = 0
	ba = r
	iz = H
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	m4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[15])))
	if ah == 0 {
		iJ = af
		iK = ag
		iL = ba
		goto da
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iA {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = iA + 1
db:
	ai = m.Env.PyObject_Vectorcall(m, ba, iz, iy, ah)
	a = m.M
	if ag == 0 {
		goto K
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iB {
		goto K
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iC
	if iC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	iD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iD {
		goto aX
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iE
	if iE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aX:
	iF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iF {
		goto aY
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG
	if iG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	iH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iH {
		goto aZ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iI
	if iI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	if ai != 0 {
		goto dc
	}
	d5 = 0
	iJ = d5
	iK = d5
	iL = d5
da:
	cv = 0
	bp = i
	bq = c
	br = iJ
	bs = b
	bt = cv
	bu = iK
	bv = iL
	aH = f
	bw = h
	bx = e
	by = d1
	bz = c
	bA = d
	bB = cv
	bC = g
	bD = cv
	bE = n
	bF = k
	bG = cv
	goto f
c8:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iu {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iu + 1
dd:
	iv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iv {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iv + 1
de:
	iw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iw {
		goto a0
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ix
	if ix != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	iy = 1
	ag = d4
	ba = d3
	iz = b + 64
	goto c9
dc:
	iM = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[12])))
	d6 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[13])))
	m6 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, m5, d6, m6)
	a = m.M
	if bn == 0 {
		goto df
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iN {
		G = bn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iN + 1
	G = bn
a1:
	na = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[14])))
	nb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if iR == 0 {
		goto dg
	}
	nc = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, G, iQ)
	a = m.M
	s = nc
dh:
	d7 = 637
	if s != 0 {
		goto di
	}
	iS = 0
	ar = i
	as = c
	at = G
	au = b
	av = ai
	aw = f
	ax = h
	ay = e
	az = d7
	aA = c
	aB = d
	aC = iS
	aD = g
	aE = n
	aF = k
	aG = iS
	goto c
a2:
	eg = 0
	ar = i
	as = c
	at = eg
	au = b
	av = ai
	aw = f
	ax = h
	ay = e
	az = 637
	aA = c
	aB = d
	aC = eg
	aD = g
	aE = n
	aF = k
	aG = eg
	goto c
df:
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto dj
	}
	m7 = m.G11
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, iO, m8)
	a = m.M
	if m9 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	iP = Fn1373(m, d6)
	a = m.M
	if iP == 0 {
		goto a2
	}
	G = iP
	goto a1
dg:
	nd = m.Env.PyObject_GetAttr(m, G, iQ)
	a = m.M
	s = nd
	goto dh
di:
	iT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iT {
		goto a3
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iU
	if iU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	ne = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[25])))
	nf = *(*int32)(unsafe.Add(a, uint32(U)))
	iW = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if iW == 0 {
		goto dk
	}
	ng = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, c, iV)
	a = m.M
	aj = ng
dl:
	if aj != 0 {
		goto dm
	}
	bo = 0
	bp = i
	bq = c
	br = bo
	bs = b
	bt = ai
	bu = s
	bv = bo
	aH = f
	bw = h
	bx = e
	by = d7
	bz = c
	bA = d
	bB = bo
	bC = g
	bD = bo
	bE = n
	bF = k
	bG = bo
	goto f
dk:
	nh = m.Env.PyObject_GetAttr(m, c, iV)
	a = m.M
	aj = nh
	goto dl
dm:
	ni = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nj = m.G43
	if ni == nj {
		goto dn
	}
	bb = s
	i1 = -2147483648
	i2 = H
	ak = 0
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	nk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[15])))
	if al == 0 {
		jc = aj
		jd = bb
		je = ak
		goto dp
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i3 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = i3 + 1
dq:
	ea = m.Env.PyObject_Vectorcall(m, bb, i2, i1, al)
	a = m.M
	if ak == 0 {
		goto L
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i4 {
		goto L
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i5
	if i5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i6 {
		goto a4
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i7
	if i7 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	i8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i8 {
		goto a5
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i9
	if i9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	ja = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ja {
		goto a6
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jb
	if jb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a6:
	if ea != 0 {
		goto dr
	}
	eb = 0
	jc = eb
	jd = eb
	je = eb
dp:
	ec = 0
	bp = i
	bq = c
	br = jc
	bs = b
	bt = ai
	bu = jd
	bv = ec
	aH = f
	bw = h
	bx = e
	by = d7
	bz = c
	bA = d
	bB = ec
	bC = g
	bD = je
	bE = n
	bF = k
	bG = ec
	goto f
dn:
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iX {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iX + 1
ds:
	iY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iY {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = iY + 1
dt:
	iZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iZ {
		goto a7
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i0
	if i0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	bb = d8
	i1 = 1
	i2 = b + 64
	ak = d9
	goto do
dr:
	am = m.Env.PyList_New(m, int32(4))
	a = m.M
	if am == 0 {
		ed = 0
		cQ = i
		cR = c
		cS = ed
		cT = b
		cU = ai
		cV = ea
		cW = f
		cX = h
		cY = e
		cZ = 633
		c0 = c
		c1 = d
		c2 = ed
		c3 = g
		c4 = n
		c5 = k
		c6 = ed
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(cw))) = k
	nl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nm = m.G43
	if nl == nm {
		goto du
	}
	jj = -2147483648
	jk = H
	bc = g
	an = 0
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	nn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[26])))
	if ao == 0 {
		jw = i
		jx = am
		jy = bc
		jz = an
		goto dw
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jl {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = jl + 1
dx:
	ap = m.Env.PyObject_Vectorcall(m, bc, jk, jj, ao)
	a = m.M
	if an == 0 {
		goto M
	}
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto M
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	jo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jo {
		goto a8
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jp
	if jp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	jq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jq {
		goto a9
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jr
	if jr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	js = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < js {
		goto ba
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jt
	if jt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ba:
	ju = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ju {
		goto bb
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jv
	if jv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	if ap != 0 {
		goto dy
	}
	cx = 0
	jw = cx
	jx = cx
	jy = cx
	jz = cx
dw:
	aq = 0
	bp = jw
	bq = c
	br = aq
	bs = b
	bt = aq
	bu = jx
	bv = aq
	aH = f
	bw = h
	bx = e
	by = 631
	bz = c
	bA = d
	bB = aq
	bC = jy
	bD = aq
	bE = aq
	bF = aq
	bG = jz
	goto f
du:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jf {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = jf + 1
dz:
	jg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jg {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = jg + 1
dA:
	jh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jh {
		goto bc
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ji
	if ji != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bc:
	jj = 1
	jk = b + 64
	bc = ee
	an = ef
	goto dv
dy:
	if d == 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jA {
		goto N
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jB
	if jB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	jC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jC <= cy {
		goto bd
	}
	if cy <= jC>>1 {
		goto bd
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = jD + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cy + 1
	no = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(no+cy<<2))) = ap
be:
	bd = ap
	goto g
dC:
	eh = c
	ei = f
	ej = 640
	ek = c
	el = ap
	em = 0
	goto E
bd:
	np = m.Env.PyList_Append(m, e, ap)
	a = m.M
	if np == -1 {
		goto dC
	}
	goto be
	goto be
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, ho, b, c, cU, hp, hq, cV, hr, hs, ht, cW, cX, hu, bz, hv int32
	var ar, cY, cZ, hw, hx, hy, bA, as, c0, T, hz, U, V, W, C, c1 int32
	var c2, c3, aV, at, c4, au, hA, c5, hB, hC, hD, hE, hF, c6, c7, c8 int32
	var c9, hG, hH, da, av, hI, db, dc, dd, de, D, df, dg, hJ, hK, bB int32
	var dh, di, dj, hL, bC, hM, aw, bD, dk, dl, hN, hO, hP, bE, hQ, ax int32
	var aW, hR, dm, hS, bF, E, hT, dn, bG, do, bH, dp, hU, o, p, q int32
	var dq, dr, hV, bI, hW, ay, ds, dt, hX, hY, hZ, bJ, bK, du, dv, dw int32
	var h0, bL, h1, az, dx, dy, h2, h3, h4, bM, dz, h5, bN, h6, aA, dA int32
	var dB, h7, h8, h9, bO, aB, ia, dC, dD, dE, ib, bP, dF, ic, bQ, id int32
	var aC, bR, dG, dH, ie, ig, ih, aX, ii, aD, aY, ij, dI, ik, bS, F int32
	var il, dJ, bT, dK, bU, dL, im, aZ, a0, a1, dM, dN, in, bV, io, aE int32
	var dO, dP, ip, iq, ir, bW, bX, X, l, dQ, is, it, Y, dR, dS, dT int32
	var iu, Z, dU, iv, iw, aa, ab, dV, dW, bY, bZ, dX, dY, aF, G, a2 int32
	var a3, b0, dZ, d0, d1, d2, d3, d4, ix, iy, iz, d5, d6, d7, d8, b1 int32
	var b2, b3, b4, b5, a4, iA, iB, iC, b6, a5, iD, iE, iF, aG, d9, iG int32
	var ea, eb, ec, ed, iH, b7, iI, aH, ee, ef, iJ, iK, iL, b8, a6, iM int32
	var iN, iO, iP, ac, eg, b9, eh, ei, u, ej, iQ, ca, iR, aI, ek, el int32
	var iS, iT, iU, em, ad, iV, iW, a7, a8, en, eo, ep, eq, aJ, ae, er int32
	var es, iX, cb, et, eu, ev, ew, ex, ey, H, ez, iY, iZ, eA, eB, a9 int32
	var eC, i0, eD, cc, cd, ce, n, eE, eF, ba, eG, I, cf, i1, i2, eH int32
	var i3, cg, eI, ch, eJ, eK, ci, cj, ck, cl, eL, bb, eM, eN, eO, cm int32
	var eP, i4, r, i5, i6, eQ, i7, i8, i9, af, aK, eR, eS, cn, co, eT int32
	var eU, v, bc, J, bd, ja, jb, ag, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, jc, be, e4, e5, cp, e6, e7, e8, e9, w, fa, jd, cq, je, aL int32
	var fb, fc, jf, jg, jh, fd, ah, ji, jj, bf, bg, fe, ff, fg, fh, aM int32
	var ai, fi, fj, jk, cr, fk, fl, fm, fn, fo, fp, K, fq, jl, cs, jm int32
	var aN, fr, fs, jn, jo, jp, ft, aj, ak, fu, fv, jq, jr, aO, fw, fx int32
	var fy, fz, fA, js, x, L, al, N, O, jt, ju, ct, cu, fB, fC, cv int32
	var cw, fD, fE, bh, bi, aP, jv, jw, jx, fF, fG, fH, fI, cx, fJ, fK int32
	var fL, cy, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, f, j, g, h int32
	var i, cz, bj, fW, fX, fY, fZ, f0, f1, f2, f3, f4, jy, bk, P, y int32
	var jz, f5, jA, jB, jC, jD, jE, cA, f6, f7, cB, jF, f8, cC, f9, jG int32
	var jH, cD, cE, cF, jI, jJ, jK, aQ, bl, ga, jL, gb, gc, k, gd, bm int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, jM, jN, jO, jP, jQ, cG int32
	var z, cH, bn, bo, gp, gq, gr, jR, jS, jT, jU, jV, gs, aR, gt, gu int32
	var gv, jW, bp, gw, gx, jX, gy, cI, gz, jY, s, jZ, j0, gA, bq, aS int32
	var j1, gB, j2, j3, j4, j5, j6, am, aT, gC, gD, cJ, cK, gE, gF, A int32
	var Q, br, bs, j7, j8, an, gG, gH, gI, gJ, gK, gL, gM, bt, gN, gO int32
	var j9, cL, gP, gQ, gR, ao, gS, gT, ka, kb, cM, kc, kd, t, cN, ke int32
	var kf, bu, cO, gU, gV, gW, gX, aU, gY, cP, gZ, g0, ap, g1, g2, g3 int32
	var g4, g5, g6, cQ, cR, g7, g8, d, bv, g9, ha, e, bw, hb, hc, bx int32
	var hd, he, by, hf, hg, kg, hh, B, cS, hi, kh, hj, hk, hl, aq, R int32
	var ki, hm, hn int32
	var cT int64
	_, _ = jQ, jV
	S = 0
	ho = m.G0
	b = ho - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	cU = b + 36
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hp {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		goto aZ
	case 4:
		goto a0
	case 5:
		goto a1
	default:
		hm = b
		hn = S
	}
a2:
	m.G0 = hm + 64
	return hn
e:
	ki = *(*int32)(unsafe.Add(a, uint32(R)+60))
	hm = R
	hn = ki
	goto a2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6598(m, l0)
	a = m.M
	R = aq
	goto e
g:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hi = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hi {
		hj = cS
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hi + 1
	kh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hj = kh
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hj
	if B == 0 {
		aq = b
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hk {
		aq = b
		goto f
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hl
	if hl != 0 {
		aq = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aq = b
	goto f
b:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bw == 0 {
		goto n
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hb {
		goto n
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hc
	if hc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bx == 0 {
		goto o
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto o
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if by == 0 {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hf {
		goto p
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hg
	if hg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
p:
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if kg == 0 {
		aq = b
		goto f
	}
	hh = m.G1
	Fn6734(m)
	a = m.M
	Fn6585(m, hh+83618, e, hh+1532)
	a = m.M
	aq = b
	goto f
a:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv == 0 {
		e = d
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g9 {
		e = d
		goto b
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ha
	if ha != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	e = d
	goto b
i:
	ka = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ka == 0 {
		goto a4
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = kb
	goto g
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto i
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto i
q:
	bn = l2
	bo = cH
r:
	switch bo {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bn
	gP = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gP {
		goto O
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gQ
	if gQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gR
	bo = gR
	goto r
h:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+40))
	if gm == 0 {
		goto a7
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if gn != 0 {
		goto a8
	}
a7:
	jM = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jM
	jN = m.G1
	jO = m.G10
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, jN+30297, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 374
	goto a
c:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj == cz {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fW {
		goto s
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fX
	if fX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
s:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fY
	if f == fY {
		goto t
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fZ {
		goto t
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f0
	if f0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	if g == f1 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	jy = m.G63
	bk = 366
	if f4 == 0 {
		k = bk
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	y = *(*int32)(unsafe.Add(a, uint32(jy)))
	if P == y {
		goto v
	}
	jz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(jz)+84))
	if f5&67108864 == 0 {
		goto a9
	}
	jA = Fn6757(m, P, y)
	a = m.M
	cD = jA
P:
	if cD == 0 {
		k = bk
		goto d
	}
v:
	cE = m.G1
	Fn6585(m, cE+83602, 366, cE+1532)
	a = m.M
	Fn6736(m, l1, b+56, b+48, b+44)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	jI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI
	jJ = m.G10
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	aQ = Fn6577(m, jK, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	bl = 368
	if aQ == cF {
		k = bl
		goto d
	}
	ga = 0
	jL = m.G5
	Fn6620(m, aQ, ga, ga, jL)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		k = bl
		goto d
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		k = bl
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	k = bl
d:
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = j
	if bm == 0 {
		goto w
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ge {
		goto w
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gf
	if gf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	gg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gg {
		goto x
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gh
	if gh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		d = k
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gi {
		d = k
		goto a
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gj
	if gj != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = k
	goto a
y:
	jt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ju = m.G43
	if jt == ju {
		goto ba
	}
	bh = b + 36
	bi = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	jv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jx = Fn6577(m, jw, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	if aP == 0 {
		goto A
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fF {
		goto A
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fG
	if fG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fH {
		goto Q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fI
	if fI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fJ {
		goto R
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fK
	if fK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
R:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fM {
		goto S
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fN
	if fN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fO != 0 {
		goto bb
	}
	f = fL
	j = L
	g = 0
	h = N
	i = O
	goto c
T:
	fq = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[28])))
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[29])))
	jm = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cs, jm)
	a = m.M
	if aN == 0 {
		goto bc
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fr {
		aj = aN
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fr + 1
	aj = aN
U:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fu {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fu + 1
bd:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	aO = m.Env.PyObject_VectorcallMethod(m, jr, b+32, int32(-2147483647), fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fw {
		goto V
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fx
	if fx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	if aO == 0 {
		f = K
		j = o
		g = aj
		h = p
		i = q
		goto c
	}
	fy = Fn6733(m, l0, aO, b+60)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fz {
		goto W
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fA
	if fA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	if fy == 1 {
		goto be
	}
	if fy != 0 {
		f = K
		j = o
		g = aj
		h = p
		i = q
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = js
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	x = K
	L = o
	al = aj
	N = p
	O = q
	goto y
X:
	fa = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[28])))
	cq = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[29])))
	je = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cq, je)
	a = m.M
	if aL == 0 {
		goto bf
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fb {
		ah = aL
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb + 1
	ah = aL
Y:
	ji = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jj = m.G43
	if ji == jj {
		goto bg
	}
	aM = w
	ai = 0
	fi = b + 36
	fj = -2147483646
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	jk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jk
	cr = Fn6577(m, aM, fi, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	if ai == 0 {
		goto B
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto B
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	if fl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	fo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if cr != 0 {
		goto bi
	}
	e = 372
	goto b
ab:
	eG = l2
	I = eE
	cf = eF
ac:
	switch cf {
	case 0:
		goto bj
	default:
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eG
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cf = 0
	goto ac
ae:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	db = m.Env.PyObject_IsInstance(m, hI, av)
	a = m.M
	if db != -1 {
		goto bk
	}
	d = 362
	goto a
af:
	z = c7
	cH = 2
	goto q
a1:
	if l2 != 0 {
		B = 0
		goto g
	}
	d = 398
	goto a
a0:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	if l2 != 0 {
		goto bl
	}
	d = 390
	goto a
aZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c7
	if l2 != 0 {
		goto bm
	}
	d = 375
	goto a
aY:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	if l2 != 0 {
		goto bn
	}
	at = 374
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c4 == 0 {
		d = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if au == 0 {
		d = at
		goto a
	}
	hA = m.G63
	c5 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if au == c5 {
		ao = aV
		goto j
	}
	hB = m.G22
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.G29
	if au == hC {
		d = at
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	if au == hE {
		d = at
		goto a
	}
	hF = Fn6621(m, au, c5)
	a = m.M
	if hF == 0 {
		d = at
		goto a
	}
	ao = aV
	goto j
aX:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c0
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cT
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cT
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	if l2 == c0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c1 {
		x = C
		L = V
		al = W
		N = T
		O = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c1 + 1
	x = C
	L = V
	al = W
	N = T
	O = U
	goto y
aW:
	hq = m.G5
	if l2 == hq {
		goto bp
	}
	cV = 344
	if l2 == 0 {
		d = cV
		goto a
	}
	hr = m.G1
	hs = m.G10
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.Env.PyErr_SetString(m, ht, hr+78268)
	a = m.M
	d = cV
	goto a
bp:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cW
	cX = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[28])))
	bz = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	hv = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bz, hv)
	a = m.M
	if ar == cW {
		goto bq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	av = ar
	goto ae
bq:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto ag
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, cZ, hx)
	a = m.M
	if hy != 0 {
		goto bs
	}
	e = 362
	goto b
ag:
	bA = Fn6588(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	if bA != 0 {
		av = bA
		goto ae
	}
	e = 362
	goto b
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bo:
	if as == 0 {
		f = C
		j = V
		g = W
		h = T
		i = U
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		f = C
		j = V
		g = W
		h = T
		i = U
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	if c3 != 0 {
		f = C
		j = V
		g = W
		h = T
		i = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = C
	j = V
	g = W
	h = T
	i = U
	goto c
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
bt:
	z = aV
	cH = 1
	goto q
bm:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c8 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c8 + 1
	goto af
bl:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < da {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + 1
bu:
	n = c9
	eE = hG
	eF = 1
	ba = hH
	goto ab
bk:
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto ah
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = de
	if db == de {
		goto bv
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = df + 1
bw:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dg
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	bB = m.Env.PyObject_VectorcallMethod(m, hK, b+32, int32(-2147483647), dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if bB != 0 {
		goto bx
	}
	d = 363
	goto a
bv:
	dz = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[28])))
	bN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[33])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bN, h6)
	a = m.M
	if aA == 0 {
		goto by
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = aA
bA:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dC = m.Env.PyObject_IsInstance(m, ia, aB)
	a = m.M
	if dC != -1 {
		goto bB
	}
	d = 377
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	dj = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[28])))
	bC = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[34])))
	hM = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bC, hM)
	a = m.M
	if aw == 0 {
		goto bC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		ax = aw
		aW = bD
		goto aj
	}
	dk = bD + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dk
	ax = aw
	aW = dk
aj:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 1073741823 < aW {
		goto ak
	}
	dm = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if hR != ax {
		goto bD
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bF = hS
bE:
	E = *(*int32)(unsafe.Add(a, uint32(bF)))
	if E == 0 {
		goto bF
	}
	hT = m.G5
	if E != hT {
		goto bG
	}
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dn != 0 {
		bF = dn
		goto bE
	}
	bG = 0
	o = bG
	p = bG
	q = bG
bH:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	dr = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[28])))
	bI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[35])))
	hW = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bI, hW)
	a = m.M
	if ay == dq {
		goto bI
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	K = ay
	goto T
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto al
	}
	hN = m.G11
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dl, hO)
	a = m.M
	if hP != 0 {
		goto bK
	}
	e = 364
	goto b
al:
	bE = Fn6588(m, bC)
	a = m.M
	if bE != 0 {
		goto bL
	}
	e = 364
	goto b
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bL:
	hQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	ax = bE
	aW = hQ
	goto aj
bD:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	dw = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[28])))
	bL = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[35])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bL, h1)
	a = m.M
	if az == dv {
		goto bM
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	w = az
	goto X
bG:
	do = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < do {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = do + 1
bO:
	bH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dp {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dp + 1
bP:
	hU = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	o = E
	p = bH
	q = hU
	goto bH
bI:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto am
	}
	hX = m.G11
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, dt, hY)
	a = m.M
	if hZ != 0 {
		goto bQ
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	f = bJ
	j = o
	g = bJ
	h = p
	i = q
	goto c
am:
	bK = Fn6588(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	if bK != 0 {
		K = bK
		goto T
	}
	du = 0
	f = du
	j = o
	g = du
	h = p
	i = q
	goto c
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bM:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto an
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dy, h3)
	a = m.M
	if h4 != 0 {
		goto bR
	}
	e = 372
	goto b
an:
	bM = Fn6588(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	if bM != 0 {
		w = bM
		goto X
	}
	e = 372
	goto b
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
by:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto ao
	}
	h7 = m.G11
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dB, h8)
	a = m.M
	if h9 != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 377
	goto a
ao:
	bO = Fn6588(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if bO != 0 {
		aB = bO
		goto bA
	}
	d = 377
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bB:
	dD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	if dC == 0 {
		goto bT
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bP = m.Env.PyObject_GetIter(m, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	if bP != 0 {
		goto bU
	}
	d = 378
	goto a
aq:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iY = m.G20
	if ez == iY {
		goto bV
	}
	iZ = m.G21
	if ez != iZ {
		goto bW
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if eA <= 1073741823 {
		goto bX
	}
	cc = H
	cd = 0
	ce = 0
ar:
	n = cc
	eE = cd
	eF = 0
	ba = ce
	goto ab
as:
	ej = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[28])))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[29])))
	iR = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, ca, iR)
	a = m.M
	if aI == 0 {
		goto bY
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ek {
		ad = aI
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek + 1
	ad = aI
at:
	iV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iW = m.G43
	if iV == iW {
		goto bZ
	}
	aJ = u
	ae = 0
	er = b + 36
	es = -2147483646
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	iX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iX
	cb = Fn6577(m, aJ, er, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	if ae == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if cb != 0 {
		goto b1
	}
	d = 387
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn6559(m, a0)
	a = m.M
	Fn6559(m, aZ)
	a = m.M
	Fn6559(m, a1)
	a = m.M
	goto aq
bT:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iN
	iO = m.G10
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	ac = Fn6577(m, iP, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	Fn6559(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	eg = 393
	if ac == a6 {
		d = eg
		goto a
	}
	b9 = 0
	Fn6620(m, ac, b9, b9, b9)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d = eg
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	dF = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[34])))
	id = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ic, bQ, id)
	a = m.M
	if aC == 0 {
		goto b3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bR {
		aD = aC
		aY = bR
		goto ax
	}
	dG = bR + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG
	aD = aC
	aY = dG
ax:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 1073741823 < aY {
		goto ay
	}
	dI = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dI
	if dI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if ij != aD {
		goto b4
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bS = ik
b5:
	F = *(*int32)(unsafe.Add(a, uint32(bS)))
	if F == 0 {
		goto b6
	}
	il = m.G5
	if F != il {
		goto b7
	}
b6:
	dJ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if dJ != 0 {
		bS = dJ
		goto b5
	}
	bT = 0
	aZ = bT
	a0 = bT
	a1 = bT
b8:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[28])))
	bV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[35])))
	io = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, in, bV, io)
	a = m.M
	if aE == dM {
		goto b9
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	l = aE
cb:
	dQ = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[29])))
	Y = Fn6576(m, it)
	a = m.M
	if Y != 0 {
		goto cc
	}
	dR = l
	dS = dQ
cd:
	dT = 0
	d5 = dR
	d6 = dT
	d7 = dS
	d8 = dT
ce:
	b1 = d5
	b2 = d6
	b3 = 0
	b4 = d7
	b5 = d8
az:
	Fn6559(m, b5)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	Fn6559(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	Fn6559(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	Fn6559(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn6559(m, b3)
	a = m.M
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = Fn6748(m, l1, iB)
	a = m.M
	if iC != 0 {
		goto cf
	}
	Fn6749(m, l1, a0, aZ, a1)
	a = m.M
	d = 381
	goto a
b3:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto aA
	}
	ie = m.G11
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dH, ig)
	a = m.M
	if ih != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 379
	goto a
aA:
	aX = Fn6588(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	if aX != 0 {
		goto ch
	}
	d = 379
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
ch:
	ii = *(*int32)(unsafe.Add(a, uint32(aX)))
	aD = aX
	aY = ii
	goto ax
b4:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	ed = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[28])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[35])))
	iI = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, iH, b7, iI)
	a = m.M
	if aH == ec {
		goto ci
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ee {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH
	u = aH
	goto as
b7:
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dK + 1
ck:
	bU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dL + 1
cl:
	im = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aZ = F
	a0 = bU
	a1 = im
	goto b8
cc:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = Fn6783(m, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	if Z != 0 {
		goto cm
	}
	dU = 0
	b1 = l
	b2 = dU
	b3 = Y
	b4 = dQ
	b5 = dU
	goto az
b9:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aB
	}
	ip = m.G11
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dP, iq)
	a = m.M
	if ir != 0 {
		goto cn
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	dR = bW
	dS = bW
	goto cd
aB:
	bX = Fn6588(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	X = 0
	if bX == X {
		b1 = X
		b2 = X
		b3 = X
		b4 = X
		b5 = X
		goto az
	}
	l = bX
	goto cb
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cm:
	iv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iw = m.G43
	if iv == iw {
		goto co
	}
	aF = 0
	G = l
	a2 = b + 36
	a3 = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	b0 = Fn6577(m, G, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	Fn6559(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto aC
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d1 {
		goto aD
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d2
	if d2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aE
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if b0 != 0 {
		goto b2
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d5 = 0
	d6 = iy
	d7 = ix
	d8 = iz
	goto ce
co:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dV {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV + 1
cp:
	dW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dW {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dW + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bY = 3
	bZ = b + 32
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dX {
		aF = aa
		G = ab
		a2 = bZ
		a3 = bY
		goto D
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dY
	if dY != 0 {
		aF = aa
		G = ab
		a2 = bZ
		a3 = bY
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aF = aa
	G = ab
	a2 = bZ
	a3 = bY
	goto D
cf:
	b6 = m.G1
	Fn6585(m, b6+83602, 381, b6+1532)
	a = m.M
	Fn6736(m, l1, b+44, b+48, b+52)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	iD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iD
	iE = m.G10
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aG = Fn6577(m, iF, b+36, -2147483647)
	a = m.M
	Fn6559(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	if aG == a5 {
		goto E
	}
	d9 = 0
	iG = m.G5
	Fn6620(m, aG, d9, d9, iG)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
E:
	Fn6749(m, l1, a0, aZ, a1)
	a = m.M
	d = 383
	goto a
ci:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aF
	}
	iJ = m.G11
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, ef, iK)
	a = m.M
	if iL != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 387
	goto a
aF:
	b8 = Fn6588(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	if b8 != 0 {
		u = b8
		goto as
	}
	d = 387
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bY:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aG
	}
	iS = m.G11
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, el, iT)
	a = m.M
	if iU != 0 {
		goto cs
	}
	d = 387
	goto a
aG:
	em = Fn6588(m, ca)
	a = m.M
	if em != 0 {
		ad = em
		goto at
	}
	d = 387
	goto a
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bZ:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < en {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = en + 1
ct:
	eo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eo {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto aH
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	aJ = a8
	ae = a7
	er = b + 32
	es = 3
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cb
	goto aq
bW:
	a9 = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	eC = 389
	if a9 == 0 {
		d = eC
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	if eD == 0 {
		d = eC
		goto a
	}
	cc = a9
	cd = -1
	ce = eD
	goto ar
bX:
	*(*int32)(unsafe.Add(a, uint32(H))) = eA + 1
	eB = 0
	cc = H
	cd = eB
	ce = eB
	goto ar
cv:
	eG = jc
	I = cl
	cf = 1
	goto ac
k:
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		goto aI
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e9
	if e9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto i
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bj:
	if ba != 0 {
		goto cx
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i2 = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i1 != i2 {
		goto cy
	}
	if eH <= I {
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(i3+I<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eI < 1073741824 {
		eK = eI
		ci = cg
		goto aJ
	}
	cj = cg
aK:
	cl = I + 1
	eL = cj
cz:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eL
	if bb == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eO
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eP {
		r = cm
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eP + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = i4
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i6 = m.G43
	if i5 == i6 {
		goto cB
	}
	v = eO
	bc = -2147483646
	J = r
	bd = cU
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	ja = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jb
	ag = Fn6577(m, J, bd, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	if v == 0 {
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		goto H
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	eX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eX {
		goto aL
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eY
	if eY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aL:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eZ
	e0 = 390
	if ag == eZ {
		d = e0
		goto a
	}
	e1 = Fn6733(m, l0, ag, b+60)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e2 {
		goto aM
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e3
	if e3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if e1 == 1 {
		goto cC
	}
	if e1 != 0 {
		d = e0
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto cv
cB:
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eR + 1
cD:
	eS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eS {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eS + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	cn = 3
	co = b + 32
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		v = aK
		bc = cn
		J = af
		bd = co
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		v = aK
		bc = cn
		J = af
		bd = co
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	v = aK
	bc = cn
	J = af
	bd = co
	goto G
cF:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto k
	}
	i7 = m.G22
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn6621(m, eQ, i8)
	a = m.M
	if i9 != 0 {
		goto cw
	}
	d = 389
	goto a
cx:
	ck = m.T0[ba].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	if ck == 0 {
		goto cF
	}
	cl = I
	eL = ck
	goto cz
aJ:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eK + 1
	cj = ci
	goto aK
cy:
	if eH <= I {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n+I<<2+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eJ {
		cj = ch
		goto aK
	}
	eK = eJ
	ci = ch
	goto aJ
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cl
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e4 {
		goto I
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e5
	if e5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	R = b
	goto e
bf:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto aN
	}
	jf = m.G11
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, fc, jg)
	a = m.M
	if jh != 0 {
		goto cG
	}
	d = 372
	goto a
aN:
	fd = Fn6588(m, cq)
	a = m.M
	if fd != 0 {
		ah = fd
		goto Y
	}
	d = 372
	goto a
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bg:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fe {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fe + 1
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ff {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ff + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	aM = bg
	ai = bf
	fi = b + 32
	fj = 3
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cr
	goto h
bc:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aP
	}
	jn = m.G11
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, fs, jo)
	a = m.M
	if jp != 0 {
		goto cJ
	}
	f = K
	j = o
	g = 0
	h = p
	i = q
	goto c
aP:
	ft = Fn6588(m, cs)
	a = m.M
	if ft != 0 {
		aj = ft
		goto U
	}
	f = K
	j = o
	g = 0
	h = p
	i = q
	goto c
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
be:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	Fn6608(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	R = b
	goto e
ba:
	ct = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fB {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fB + 1
cK:
	fC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fC {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fC + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = 3
	cw = b + 32
	fD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fD {
		bh = cw
		bi = cv
		goto z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fE
	if fE != 0 {
		bh = cw
		bi = cv
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bh = cw
	bi = cv
	goto z
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fO
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	if N == fP {
		goto J
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fQ {
		goto J
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fR
	if fR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if L == 0 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fS {
		goto K
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fT
	if fT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if O == 0 {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto h
a9:
	jB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+84))
	if -1 < jC {
		goto l
	}
	if -1 < f5 {
		goto l
	}
	jD = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if jD&1073741824 == 0 {
		goto l
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if jE&64 == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if cA == 0 {
		goto cM
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if f6 < 1 {
		k = bk
		goto d
	}
	f7 = f6
	cB = cA + 16
cN:
	jF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if jF == y {
		goto v
	}
	f8 = f7 + -1
	if f8 == 0 {
		k = bk
		goto d
	}
	f7 = f8
	cB = cB + 4
	goto cN
l:
	jH = m.Env.PyErr_GivenExceptionMatches(m, P, y)
	a = m.M
	cD = jH
	goto P
cM:
	cC = P
cO:
	if cC == 0 {
		goto cP
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if f9 != y {
		cC = f9
		goto cO
	}
	goto v
cP:
	jG = m.G14
	cD = base.B2i32(y == jG)
	goto P
a8:
	cG = m.T0[gn].(func(*base.Module, int32) int32)(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	if cG == 0 {
		d = 374
		goto a
	}
	z = cG
	cH = 0
	goto q
cQ:
	bn = jW
	bo = 1
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j8
	an = Fn6577(m, Q, bs, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	if A == 0 {
		goto L
	}
	gG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gG {
		goto L
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	gI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gI {
		goto aQ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gJ
	if gJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if an != 0 {
		goto cR
	}
	d = 375
	goto a
cS:
	am = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gC {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gC + 1
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gD + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	cJ = 3
	cK = b + 32
	gE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gE {
		A = aT
		Q = am
		br = cJ
		bs = cK
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gF
	if gF != 0 {
		A = aT
		Q = am
		br = cJ
		bs = cK
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = aT
	Q = am
	br = cJ
	bs = cK
	goto m
cV:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gA == 0 {
		e = gs
		goto b
	}
	bq = 374
	aS = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if aS == 0 {
		d = bq
		goto a
	}
	j1 = m.G63
	gB = *(*int32)(unsafe.Add(a, uint32(j1)))
	if aS == gB {
		ao = z
		goto j
	}
	j2 = m.G22
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.G29
	if aS == j3 {
		d = bq
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if aS == j5 {
		d = bq
		goto a
	}
	j6 = Fn6621(m, aS, gB)
	a = m.M
	if j6 != 0 {
		ao = z
		goto j
	}
	d = bq
	goto a
a6:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	Fn6559(m, jX)
	a = m.M
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gy
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gz {
		s = cI
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gz + 1
	jY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = jY
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	jZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j0 = m.G43
	if jZ == j0 {
		goto cS
	}
	A = gy
	Q = s
	br = -2147483646
	bs = cU
	goto m
a5:
	gp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+40))
	if gq == 0 {
		goto cX
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	if gr != 0 {
		goto cY
	}
cX:
	jR = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jR
	jS = m.G1
	jT = m.G10
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, jS+30232, b+16)
	a = m.M
	e = 374
	goto b
cY:
	gs = 374
	aR = m.T0[gr].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aR == 0 {
		e = gs
		goto b
	}
	gt = Fn6733(m, l0, aR, b+60)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		goto aR
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if gt == 1 {
		goto cZ
	}
	if gt != 0 {
		goto cV
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto cQ
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gw {
		goto M
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gx
	if gx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	R = b
	goto e
cR:
	gK = Fn6733(m, l0, an, b+60)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gL {
		goto aS
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gM
	if gM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if gK == 1 {
		goto c0
	}
	if gK != 0 {
		e = 375
		goto b
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bn = j9
	bo = 2
	goto r
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bt == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gN {
		goto N
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gO
	if gO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	R = b
	goto e
a4:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[37])))
	t = Fn6576(m, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	cN = 398
	if t == cM {
		d = cN
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kf = m.G43
	if ke == kf {
		goto c1
	}
	aU = t
	gY = b + 36
	cP = cM
	gZ = -2147483648
c2:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cP
	ap = Fn6577(m, aU, gY, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	Fn6559(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g3
	if ap == g3 {
		d = cN
		goto a
	}
	g4 = Fn6733(m, l0, ap, b+60)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g5 {
		goto aU
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g6
	if g6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if g4 == 1 {
		goto c3
	}
	if g4 != 0 {
		d = cN
		goto a
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < g7 {
		B = cQ
		goto g
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = g8
	if g8 != 0 {
		B = cQ
		goto g
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	B = cQ
	goto g
c1:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gU {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gU + 1
c4:
	gV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gV {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gV + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	gW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gW {
		goto aV
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gX
	if gX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	aU = bu
	gY = b + 32
	cP = cO
	gZ = 1
	goto c2
c3:
	Fn6608(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	R = b
	goto e
}
func Fn11873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gP, b, at, gQ, bd, be, bT, bf, bU, bg, gR, gS, bV, gT, bW, gU int32
	var bX, au, bY, gV, bZ, gW, b0, av, b1, gX, b2, gY, b3, aw, b4, gZ int32
	var b5, g0, b6, ax, g1, bh, g2, bi, b7, bj, b8, g3, R, g4, b9, g5 int32
	var ca, g6, g7, g8, cb, g9, cc, bk, ay, ha, hb, hc, q, az, y, z int32
	var aA, c, I, J, hd, he, hf, cd, ce, cf, aB, bl, hg, hh, hi, cg int32
	var ch, hj, hk, j, ci, cj, aC, bm, ck, hl, K, cl, hm, hn, ab, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, ho, cv, hp, cw, hq, hr, p, hs int32
	var ht, hu, hv, cx, cy, cz, cA, cB, cC, hw, cD, hx, cE, hy, hz, n int32
	var aD, hA, cF, cG, cH, ac, bn, cI, cJ, aE, hB, cK, cL, cM, cN, hC int32
	var hD, hE, bo, hF, hG, cO, cP, hH, hI, hJ, S, cQ, cR, cS, cT, cU int32
	var hK, bp, hL, ad, cV, cW, hM, hN, hO, cX, v, hP, cY, hQ, cZ, hR int32
	var hS, r, bq, c0, c1, hT, hU, aF, aG, c2, c3, c4, c5, c6, ae, T int32
	var c7, c8, s, c9, da, db, dc, dd, de, hV, hW, hX, hY, br, df, dg int32
	var dh, di, hZ, dj, h0, dk, h1, h2, h3, h4, dl, dm, dn, h5, af, h6 int32
	var h7, h8, bs, h9, do, ia, bt, ib, ag, dp, dq, ic, id, ie, dr, bu int32
	var ig, ih, ds, bv, U, ii, dt, ij, du, ik, il, dv, dw, dx, dy, A int32
	var im, in, aH, bw, dz, dA, dB, dC, dD, V, ah, dE, bx, k, dF, dG int32
	var dH, dI, aI, dJ, by, io, bz, dK, dL, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, ai, dM, iA, aj, bA, dN, dO, iB, iC, L, dP, dQ int32
	var dR, iD, dS, iE, dT, iF, iG, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var iH, d3, iI, iJ, d4, d5, iK, d6, iL, d7, iM, iN, iO, iP, d8, d9 int32
	var iQ, ea, iR, eb, iS, iT, iU, iV, ec, ed, iW, ee, iX, ef, iY, iZ int32
	var eg, i0, bB, aJ, i1, i2, B, i3, eh, i4, ei, i5, i6, t, ej, ek int32
	var i7, i8, aK, aL, el, em, en, eo, ep, eq, bC, ak, bD, N, er, es int32
	var bE, i9, et, ja, eu, jb, jc, ev, bF, ew, ex, jd, je, C, jf, ey int32
	var jg, ez, jh, ji, O, eA, eB, eC, eD, eE, eF, jj, aM, jk, eG, jl int32
	var jm, jn, jo, eH, eI, eJ, jp, eK, bG, jq, eL, jr, js, f, bH, eM int32
	var bI, jt, eN, eO, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, aN int32
	var eP, jF, bJ, aO, eQ, D, eR, jG, jH, W, bK, eS, eT, aP, jI, jJ int32
	var X, eU, eV, eW, aQ, eX, eY, jK, eZ, jL, jM, e0, e1, jN, jO, jP int32
	var jQ, e2, e3, e4, jR, e5, jS, e6, jT, jU, o, e7, e8, e9, jV, jW int32
	var u, fa, bL, fb, fc, fd, aR, jX, jY, jZ, j0, fe, ff, fg, fh, fi int32
	var bM, fj, fk, j1, j2, aS, fl, fm, fn, fo, j3, j4, j5, bN, fp, j6 int32
	var fq, j7, j8, j9, ka, fr, fs, kb, kc, kd, ke, bO, ft, kf, kg, kh int32
	var ki, fu, kj, fv, kk, kl, l, al, fw, km, fx, kn, fy, ko, kp, E int32
	var kq, fz, kr, fA, ks, kt, P, ku, Q, fB, kv, kw, am, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, aT, fM, fN, aU, fO, kx, ky, F, kz int32
	var kA, bP, bQ, fP, fQ, fR, fS, fT, an, fU, bR, fV, ao, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, ap, f4, kB, kC, aq, aV, f5, f6, ar, kD, kE int32
	var Y, f7, f8, f9, aW, ga, gb, G, H, gc, d, e, g, h, i, aX int32
	var gd, ge, Z, w, x, aY, gf, gg, aZ, gh, gi, gj, gk, gl, gm, gn int32
	var aa, a0, gp, gq, a1, gr, gs, a2, gt, gu, a3, gv, gw, a4, gx, gy int32
	var a5, gz, gA, gB, a6, kF, kG, kH, a7, gC, gD, a8, gE, gF, a9, gG int32
	var gH, ba, gI, gJ, bb, gK, gL, bc, gM, gN, gO, as int32
	var bS, kI, kJ, kK int64
	_, _ = hc, kH
	gP = m.G0
	b = gP - 144
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	at = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	kI = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kK
	if l3 == 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto l
	}
	if bd == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 30434
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, ay+123345, b)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 == 0 {
		goto m
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gE {
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gF
	if gF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == 0 {
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		goto n
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba == 0 {
		goto o
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		goto o
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gJ
	if gJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb == 0 {
		goto p
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gK {
		goto p
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gL
	if gL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bc == 0 {
		goto q
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gM {
		goto q
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN
	if gN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
q:
	gO = m.G1
	Fn11698(m, gO+101954, 84, gO+1714)
	a = m.M
	as = 0
h:
	m.G0 = b + 144
	return as
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 == 0 {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gC {
		goto g
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gD
	if gD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 30434
	kF = m.G10
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, a6+123345, b+32)
	a = m.M
	goto l
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto aU
	}
	hd = m.G1
	he = m.G6
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+54851)
	a = m.M
	d = 86
	e = I
a:
	g = d
	h = 0
	i = e
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		Z = g
		w = h
		x = i
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gd {
		Z = g
		w = h
		x = i
		goto e
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge
	if ge != 0 {
		Z = g
		w = h
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	Z = g
	w = h
	x = i
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY == 0 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gf {
		goto r
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gg
	if gg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aZ == 0 {
		goto s
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gh {
		goto s
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gi
	if gi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	gj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gj {
		goto t
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gk
	if gk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	gl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gl {
		goto u
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gm
	if gm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	gn = m.G1
	Fn11698(m, gn+101954, Z, gn+1714)
	a = m.M
	aa = 0
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a0 == 0 {
		goto v
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gp {
		goto v
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq
	if gq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a1 == 0 {
		goto w
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gr {
		goto w
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gs
	if gs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == 0 {
		goto x
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gt {
		goto x
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gu
	if gu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 == 0 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gv {
		goto y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw
	if gw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gx {
		goto z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gy
	if gy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 == 0 {
		as = aa
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gz {
		as = aa
		goto h
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gA
	if gA != 0 {
		as = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	as = aa
	goto h
G:
	if l2 != 2 {
		goto aT
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b7 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	g3 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(g3)))
	if R < 1073741824 {
		goto aX
	}
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
aY:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
L:
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g7
	g8 = m.G30
	cb = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < cb {
		goto aZ
	}
	g9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g9))) = cb + 1
aZ:
	cc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc
	bk = m.G5
	q = bk
	az = bk
	y = bk
	z = cc
	goto i
H:
	bg = 0
	gR = m.G1
	gS = Fn11866(m, l3, l1+l2<<2, b+64, bg, b+96, l2, bd, gR+103078, bg)
	a = m.M
	if gS < bg {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		au = bV
		goto a0
	}
	gT = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < bW {
		goto a1
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = bW + 1
a1:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	au = bX
a0:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		av = bY
		goto a2
	}
	gV = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < bZ {
		goto a3
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = bZ + 1
a3:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	av = b0
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b1 != 0 {
		aw = b1
		goto a4
	}
	gX = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < b2 {
		goto a5
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = b2 + 1
a5:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	aw = b3
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b4 != 0 {
		ax = b4
		goto a6
	}
	gZ = m.G30
	b5 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < b5 {
		goto a7
	}
	g0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g0))) = b5 + 1
a7:
	b6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	ax = b6
a6:
	if 1 < uint32(l2) {
		q = av
		az = au
		y = aw
		z = ax
		goto i
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if g1 == 0 {
		gB = l2
		goto J
	}
	bh = l2 + 1
	if bh == 2 {
		q = av
		az = au
		y = aw
		z = ax
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b+96+bh<<2)))
	if g2 == 0 {
		gB = bh
		goto J
	}
	q = av
	az = au
	y = aw
	z = ax
	goto i
I:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bU + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	goto H
aS:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	goto I
ba:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = R + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if 1073741821 < R {
		goto L
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = R + 3
	goto L
aX:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if R != 1073741823 {
		goto ba
	}
	goto aY
aU:
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cd + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ce = b + 68
	cf = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[42])))
	bl = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[43])))
	if bl != hg {
		goto bc
	}
	cg = 24
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(aB+cg)))
	if ch == 0 {
		goto M
	}
	hj = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, ce, -2147483646, 0)
	a = m.M
	j = hj
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	aC = 0
	bm = 86
	if j == aC {
		d = bm
		e = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ck + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	hl = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[44])))
	if K == 0 {
		d = bm
		e = aC
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cl + 1
bg:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[45])))
	ab = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483647), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto Q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	if ab == cs {
		d = bm
		e = aC
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	ho = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[46])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if cw == 0 {
		goto bh
	}
	hq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	p = hq
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	if p != 0 {
		goto bj
	}
	G = 87
	H = 0
c:
	Z = G
	w = H
	x = 0
	goto e
M:
	hk = m.Env.PyObject_VectorcallDict(m, aB, ce, int32(-2147483646), int32(0))
	a = m.M
	j = hk
	goto be
bc:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+85)))
	if hh&8 == 0 {
		goto M
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	cg = hi
	goto bd
bh:
	hr = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	p = hr
	goto bi
S:
	d = 88
	e = gc
	goto a
T:
	d = 89
	e = 0
	goto a
bj:
	hs = m.G31
	if p == hs {
		goto U
	}
	ht = m.G30
	if p == ht {
		goto U
	}
	hu = m.G5
	if p != hu {
		goto bk
	}
U:
	hv = m.G31
	cz = base.B2i32(p == hv)
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	if cz == cC {
		goto W
	}
	hw = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[46])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if cE == 0 {
		goto bm
	}
	hy = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	n = hy
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto bo
	}
	G = 88
	H = 0
	goto c
bk:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cx <= cy {
		cz = cy
		goto bl
	}
	d = 87
	e = cx
	goto a
W:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	cU = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[47])))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48])))
	hL = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bp, hL)
	a = m.M
	if ad == cT {
		goto bp
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		v = ad
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV + 1
	v = ad
X:
	hP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[49])))
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cZ == 0 {
		goto bq
	}
	hR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, cY)
	a = m.M
	r = hR
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	bq = 89
	if r == 0 {
		d = bq
		e = v
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	hT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hU = m.G43
	if hT == hU {
		goto bs
	}
	c6 = b + 68
	ae = r
	T = 0
	c7 = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	c8 = 0
	s = Fn11686(m, ae, c6, c7, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if T == c8 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto Z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	if s == de {
		d = bq
		e = db
		goto a
	}
	hV = m.G31
	if s == hV {
		goto aa
	}
	hW = m.G30
	if s == hW {
		goto aa
	}
	hX = m.G5
	if s != hX {
		goto bu
	}
aa:
	hY = m.G31
	dg = base.B2i32(s == hY)
bv:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dh {
		goto ab
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = di
	if di != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if dg != 0 {
		goto bw
	}
	hZ = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[50])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(h0)+76))
	if dk == 0 {
		goto bx
	}
	h1 = m.G30
	h2 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, h1)
	a = m.M
	dl = h2
by:
	dm = 0
	if dm <= dl {
		goto bz
	}
	d = 92
	e = dm
	goto a
bm:
	hz = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	n = hz
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	cF = hA & 96
	if cF == 32 {
		goto B
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if cG == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if cH == 0 {
		goto B
	}
	ac = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if ac != 0 {
		goto bA
	}
	d = 88
	e = 0
	goto a
d:
	cQ = 0
	if S < cQ {
		gc = cQ
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto W
B:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	if aE == 0 {
		goto ad
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if hB == 0 {
		goto ad
	}
	cK = -1
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cL == 0 {
		bo = cK
		goto ae
	}
	cM = 0
	cN = m.T0[cL].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cN < cM {
		goto bB
	}
	bo = cN + -1
ae:
	hF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, n, bo, 0)
	a = m.M
	S = hG
	goto d
bA:
	bn = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, n, ac, 0)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		S = bn
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		S = bn
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = bn
	goto d
ad:
	if cF != 32 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if cO == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if cP == 0 {
		goto C
	}
	hH = Fn11874(m, n, cP, -1)
	a = m.M
	S = hH
	goto d
bB:
	hC = m.G44
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_ExceptionMatches(m, hD)
	a = m.M
	if hE == 0 {
		gc = cM
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	bo = cK
	goto ae
C:
	hI = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	hJ = Fn11875(m, n, hI)
	a = m.M
	S = hJ
	goto d
bp:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bC
	}
	hM = m.G11
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, cW, hN)
	a = m.M
	if hO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cX = Fn11701(m, bp)
	a = m.M
	if cX == 0 {
		goto T
	}
	v = cX
	goto X
bq:
	hS = m.Env.PyObject_GetAttr(m, v, cY)
	a = m.M
	r = hS
	goto br
bs:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 + 1
bD:
	c3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	c6 = b + 64
	ae = aG
	T = aF
	c7 = 2
	goto bt
bu:
	br = 0
	df = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if df < br {
		g = bq
		h = br
		i = br
		goto b
	}
	dg = df
	goto bv
bF:
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	kD = m.G10
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	Y = Fn11686(m, kE, b+68, -2147483647, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto ah
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f8
	if f8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	f9 = 0
	if Y == f9 {
		g = f4
		h = f9
		i = ar
		goto b
	}
	aW = 0
	Fn11732(m, Y, aW, aW, aW)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ga {
		goto ai
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gb
	if gb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	G = 93
	H = aW
	goto c
j:
	d = aV
	e = 0
	goto a
aj:
	f4 = 93
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[51])))
	aq = m.Env.PyUnicode_Concat(m, kC, ap)
	a = m.M
	if aq != 0 {
		goto bF
	}
	aV = f4
	goto j
bw:
	h9 = m.G5
	if q != h9 {
		goto bG
	}
	do = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[47])))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[52])))
	ib = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bt, ib)
	a = m.M
	if ag == 0 {
		goto bH
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	A = ag
bJ:
	im = *(*int32)(unsafe.Add(a, uint32(A)+4))
	in = m.G43
	if im == in {
		goto bK
	}
	dD = b + 68
	V = 0
	ah = A
	dE = -2147483648
bL:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	k = Fn11686(m, ah, dD, dE, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if V == bx {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dH {
		goto ak
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI
	if dI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	dJ = 96
	if k == aI {
		d = dJ
		e = aI
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	io = m.G17
	if by != io {
		goto bM
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		dL = bz
		goto bN
	}
	dK = bz + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	dL = dK
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	aj = k
	bA = dL
bO:
	if 1073741823 < bA {
		goto al
	}
	dN = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[53])))
	L = m.Env.PyUnicode_Concat(m, iC, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	if L != 0 {
		goto bP
	}
	G = 96
	H = dO
	goto c
bx:
	h3 = m.G30
	h4 = m.Env.PyObject_SetAttr(m, c, dj, h3)
	a = m.M
	dl = h4
	goto by
bz:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	h5 = m.G1
	af = m.Env.PyObject_Repr(m, aA)
	a = m.M
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
		d = 93
		e = dn
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[54])))
	h7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	h8 = m.G17
	if h7 == h8 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
		ap = af
		goto aj
	}
	bs = Fn11876(m, af, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	if bs != 0 {
		ap = bs
		goto aj
	}
	d = 93
	e = 0
	goto a
f:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[55])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[56])))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if d3 == dZ {
		goto bQ
	}
	iI = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, c, d2, d1)
	a = m.M
	d4 = iI
bR:
	d5 = 0
	if d5 <= d4 {
		goto bS
	}
	d = 100
	e = d5
	goto a
am:
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto f
bG:
	ig = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ih = m.G17
	if ig != ih {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ds + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	U = q
bV:
	ii = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[57])))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if du == 0 {
		goto bW
	}
	ik = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, U)
	a = m.M
	dv = ik
bX:
	dw = 0
	if dw <= dv {
		goto bY
	}
	d = 98
	e = dw
	goto a
bH:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto an
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, dq, id)
	a = m.M
	if ie != 0 {
		goto bZ
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	d = 96
	e = dr
	goto a
an:
	bu = Fn11701(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if bu != 0 {
		A = bu
		goto bJ
	}
	d = 96
	e = 0
	goto a
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bT:
	bv = m.Env.PyObject_Str(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	if bv != 0 {
		U = bv
		goto bV
	}
	G = 98
	H = 0
	goto c
bW:
	il = m.Env.PyObject_SetAttr(m, c, dt, U)
	a = m.M
	dv = il
	goto bX
bY:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto f
	}
	dY = U
	goto am
bK:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dz {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dz + 1
b0:
	dA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	dD = b + 64
	V = bw
	ah = aH
	dE = 1
	goto bL
bM:
	ip = m.G36
	if by != ip {
		goto b2
	}
	iq = m.G36
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+44))
	is = m.T0[ir].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ai = is
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	dM = 0
	if ai == dM {
		g = dJ
		h = dM
		i = aI
		goto b
	}
	iA = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = ai
	bA = iA
	goto bO
b2:
	it = m.G35
	if by == it {
		iu = m.G35
		iv = *(*int32)(unsafe.Add(a, uint32(iu)+44))
		iw = m.T0[iv].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ai = iw
		goto ap
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[54])))
	iz = m.Env.PyObject_Format(m, k, iy)
	a = m.M
	ai = iz
	goto ap
bP:
	dP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dR
	iD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[57])))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iE)+76))
	if dT == dR {
		goto b3
	}
	iF = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, L)
	a = m.M
	dU = iF
b4:
	dV = 0
	if dV <= dU {
		goto b5
	}
	d = 96
	e = dV
	goto a
b3:
	iG = m.Env.PyObject_SetAttr(m, c, dS, L)
	a = m.M
	dU = iG
	goto b4
b5:
	dW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dW {
		goto f
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dX
	if dX != 0 {
		goto f
	}
	dY = L
	goto am
bQ:
	iJ = m.Env.PyObject_SetAttr(m, c, d2, d1)
	a = m.M
	d4 = iJ
	goto bR
bS:
	iK = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[58])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iL)+76))
	if d7 == 0 {
		goto b6
	}
	iM = m.G30
	iN = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, iM)
	a = m.M
	d8 = iN
b7:
	d9 = 0
	if d9 <= d8 {
		goto b8
	}
	d = 101
	e = d9
	goto a
b6:
	iO = m.G30
	iP = m.Env.PyObject_SetAttr(m, c, d6, iO)
	a = m.M
	d8 = iP
	goto b7
b8:
	iQ = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[59])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if eb == 0 {
		goto b9
	}
	iS = m.G5
	iT = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, c, ea, iS)
	a = m.M
	ec = iT
ca:
	ed = 0
	if ed <= ec {
		goto cb
	}
	d = 102
	e = ed
	goto a
b9:
	iU = m.G5
	iV = m.Env.PyObject_SetAttr(m, c, ea, iU)
	a = m.M
	ec = iV
	goto ca
cb:
	iW = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[60])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if ef == 0 {
		goto cc
	}
	iY = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, aA)
	a = m.M
	eg = iY
cd:
	if 0 <= eg {
		goto ce
	}
	d = 103
	e = 0
	goto a
cc:
	iZ = m.Env.PyObject_SetAttr(m, c, ee, aA)
	a = m.M
	eg = iZ
	goto cd
ce:
	i0 = m.G5
	if y != i0 {
		goto cf
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	aJ = 105
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[61])))
	B = Fn11685(m, i2)
	a = m.M
	if B != 0 {
		goto cg
	}
	g = aJ
	h = bB
	i = 0
	goto b
ar:
	jN = m.G31
	if z == jN {
		goto as
	}
	jO = m.G30
	if z == jO {
		goto as
	}
	jP = m.G5
	if z != jP {
		goto ch
	}
as:
	jQ = m.G31
	e4 = base.B2i32(z == jQ)
ci:
	if e4 == 0 {
		goto at
	}
	jR = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[62])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if e6 == 0 {
		goto cj
	}
	jT = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, c, e5)
	a = m.M
	o = jT
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	e7 = 114
	if o != 0 {
		goto cl
	}
	G = e7
	H = 0
	goto c
cf:
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[61])))
	C = Fn11685(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		goto cm
	}
	G = 106
	H = 0
	goto c
cg:
	i3 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[63])))
	i4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ei == 0 {
		goto cn
	}
	i5 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, B, eh)
	a = m.M
	t = i5
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	if t == 0 {
		g = aJ
		h = bB
		i = B
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	i7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i8 = m.G43
	if i7 == i8 {
		goto cp
	}
	ep = -2147483648
	eq = b + 68
	bC = 0
	ak = t
cq:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	N = Fn11686(m, ak, eq, ep, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	Fn11661(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	er = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < er {
		goto av
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = es
	if es != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	if N == bE {
		d = aJ
		e = bE
		goto a
	}
	i9 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[64])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ja)+76))
	if eu == 0 {
		goto cr
	}
	jb = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, N)
	a = m.M
	ev = jb
cs:
	bF = 0
	if ev < bF {
		g = aJ
		h = bF
		i = bF
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto ar
cn:
	i6 = m.Env.PyObject_GetAttr(m, B, eh)
	a = m.M
	t = i6
	goto co
cp:
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	el = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < el {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = el + 1
ct:
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = em + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	ep = 1
	eq = b + 64
	bC = aK
	ak = aL
	goto cq
cr:
	jc = m.Env.PyObject_SetAttr(m, c, et, N)
	a = m.M
	ev = jc
	goto cs
cm:
	jf = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[65])))
	jg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if ez == 0 {
		goto cv
	}
	jh = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, C, ey)
	a = m.M
	O = jh
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O != 0 {
		goto cx
	}
	d = 106
	e = 0
	goto a
cv:
	ji = m.Env.PyObject_GetAttr(m, C, ey)
	a = m.M
	O = ji
	goto cw
cx:
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eC
	eD = m.Env.PyObject_IsInstance(m, y, O)
	a = m.M
	if eD == -1 {
		G = 106
		H = eC
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(jj)+76))
	if eD != 0 {
		goto cy
	}
	jk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[50])))
	if aM == 0 {
		goto cz
	}
	jl = m.G30
	jm = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jl)
	a = m.M
	eH = jm
cA:
	eI = 0
	if eI <= eH {
		goto cB
	}
	d = 108
	e = eI
	goto a
cy:
	jK = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[64])))
	if aM == 0 {
		goto cC
	}
	jL = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, y)
	a = m.M
	e0 = jL
cD:
	e1 = 0
	if e1 <= e0 {
		goto ar
	}
	d = 112
	e = e1
	goto a
cz:
	jn = m.G30
	jo = m.Env.PyObject_SetAttr(m, c, eG, jn)
	a = m.M
	eH = jo
	goto cA
cB:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	jp = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[66])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eL == eJ {
		goto cE
	}
	jr = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bG, eK)
	a = m.M
	f = jr
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	bH = 0
	eM = 110
	if f == bH {
		d = eM
		e = bH
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jt = m.G17
	if bI != jt {
		goto cG
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if eN <= 1073741823 {
		goto cH
	}
	D = f
E:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[67])))
	W = m.Env.PyUnicode_Concat(m, jH, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	bK = 109
	if W != 0 {
		goto cI
	}
	g = bK
	h = eR
	i = D
	goto b
cE:
	js = m.Env.PyObject_GetAttr(m, bG, eK)
	a = m.M
	f = js
	goto cF
aA:
	if 1073741823 < bJ {
		D = aO
		goto E
	}
	eQ = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		D = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = aO
	goto E
cG:
	ju = m.G36
	if bI != ju {
		goto cJ
	}
	jv = m.G36
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+44))
	jx = m.T0[jw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aN = jx
aB:
	eP = 0
	if aN == eP {
		g = eM
		h = eP
		i = bH
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = jF
	aO = aN
	goto aA
cH:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	bJ = eO
	aO = f
	goto aA
cJ:
	jy = m.G35
	if bI == jy {
		jz = m.G35
		jA = *(*int32)(unsafe.Add(a, uint32(jz)+44))
		jB = m.T0[jA].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aN = jB
		goto aB
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[54])))
	jE = m.Env.PyObject_Format(m, f, jD)
	a = m.M
	aN = jE
	goto aB
cI:
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	jI = m.G10
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	X = Fn11686(m, jJ, b+68, -2147483647, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	if X == eW {
		d = bK
		e = aP
		goto a
	}
	aQ = 0
	Fn11732(m, X, aQ, aQ, aQ)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eX {
		goto aE
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eY
	if eY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = bK
	e = aQ
	goto a
cC:
	jM = m.Env.PyObject_SetAttr(m, c, eZ, y)
	a = m.M
	e0 = jM
	goto cD
aF:
	d = 114
	e = f3
	goto a
ch:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if e3 < e2 {
		f3 = e2
		goto aF
	}
	e4 = e3
	goto ci
k:
	f0 = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < f1 {
		aa = f0
		goto K
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 + 1
	aa = f2
	goto K
at:
	ki = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[62])))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fv == 0 {
		goto cK
	}
	kk = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, c, fu)
	a = m.M
	l = kk
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	al = 121
	if l == 0 {
		aV = al
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fw + 1
cM:
	km = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[68])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fy == 0 {
		goto cN
	}
	ko = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	E = ko
cO:
	if E == 0 {
		aV = al
		goto j
	}
	kq = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[64])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fA == 0 {
		goto cP
	}
	ks = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, c, fz)
	a = m.M
	P = ks
cQ:
	if P == 0 {
		d = al
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ku = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[69])))
	if Q == 0 {
		g = al
		h = P
		i = E
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB + 1
cR:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[70])))
	am = m.Env.PyObject_VectorcallMethod(m, kw, b+64, int32(-2147483646), Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fC {
		goto aG
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fD
	if fD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fE {
		goto aH
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fF
	if fF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	fI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fI {
		goto aJ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fJ
	if fJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aK
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if am == aT {
		g = al
		h = aT
		i = aT
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fM {
		goto aL
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fN
	if fN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	fO = 122
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[71])))
	F = Fn11685(m, ky)
	a = m.M
	if F == aU {
		d = fO
		e = aU
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kA = m.G43
	if kz == kA {
		goto cS
	}
	fT = -2147483647
	an = F
	fU = b + 68
	bR = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	fV = 0
	ao = Fn11686(m, an, fU, fT, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn11661(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aM:
	if ao == 0 {
		aV = fO
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fY {
		goto k
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fZ
	if fZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto k
cj:
	jU = m.Env.PyObject_GetAttr(m, c, e5)
	a = m.M
	o = jU
	goto ck
cl:
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e8 + 1
cU:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	u = m.Env.PyObject_VectorcallMethod(m, jW, b+64, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if fa < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
F:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	if u == aR {
		Z = e7
		w = aR
		x = aR
		goto e
	}
	jX = m.G31
	if u == jX {
		goto aN
	}
	jY = m.G30
	if u == jY {
		goto aN
	}
	jZ = m.G5
	if u != jZ {
		goto cW
	}
aN:
	j0 = m.G31
	fg = base.B2i32(u == j0)
cX:
	fh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aO:
	if fg == 0 {
		goto at
	}
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11694(m, bM, b+128, b+124, b+120)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cY:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fk
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aS = m.Env.PyObject_VectorcallMethod(m, j2, b+64, int32(-2147483647), fk)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aP
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	if aS == 0 {
		goto cZ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fn {
		goto aQ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fo
	if fo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11661(m, j3)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11661(m, j4)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11661(m, j5)
	a = m.M
	goto k
cV:
	bL = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fc = bL
c1:
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fd
	if fd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto F
c0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb
	goto c1
cW:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ff < fe {
		f3 = fe
		goto aF
	}
	fg = ff
	goto cX
cZ:
	bN = m.G1
	Fn11698(m, bN+101954, 116, bN+1714)
	a = m.M
	Fn11877(m, bM, b+132, b+140, b+136)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if fq == 0 {
		goto c2
	}
	j7 = m.G30
	j8 = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, j7)
	a = m.M
	fr = j8
c3:
	fs = 0
	if fs <= fr {
		goto c4
	}
	ft = 118
c5:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11696(m, bM, kf, kg, kh)
	a = m.M
	d = ft
	e = fs
	goto a
c2:
	j9 = m.G30
	ka = m.Env.PyObject_SetAttr(m, c, fp, j9)
	a = m.M
	fr = ka
	goto c3
c4:
	kb = m.Env.PyThreadState_Get(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11708(m, kb, kc, kd, ke)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	ft = 119
	goto c5
cK:
	kl = m.Env.PyObject_GetAttr(m, c, fu)
	a = m.M
	l = kl
	goto cL
cN:
	kp = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	E = kp
	goto cO
cP:
	kt = m.Env.PyObject_GetAttr(m, c, fz)
	a = m.M
	P = kt
	goto cQ
cS:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
c6:
	fQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fQ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fQ + 1
c7:
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fR {
		goto aR
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	if fS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aR:
	fT = 2
	an = bP
	fU = b + 64
	bR = bQ
	goto cT
}
func Fn12078(m *base.Module, l0 int32) int32 {
	a := m.M
	var gm, n, gn, bU, gp, gq, gr, bV, bW, aV, bd, bX, bY, bZ, b0, b1 int32
	var b2, be, gs, gt, gu, gv, bf, b3, bg, b4, gw, b5, bh, gx, b6, gy int32
	var b7, b8, b9, ca, cb, cc, cd, bi, s, ao, ce, cf, bj, gz, gA, ah int32
	var aW, V, gB, gC, cg, ch, gD, ci, cj, bk, ap, gE, gF, bl, aX, bm int32
	var bn, aY, aZ, bo, a0, bp, bq, gG, gH, ck, cl, a1, gI, a2, cm, cn int32
	var gJ, co, cp, gK, x, cq, gL, cr, gM, cs, gN, ct, gO, cu, gP, cv int32
	var gQ, cw, gR, cx, gS, cy, gT, cz, gU, cA, cB, cC, br, cD, cE, gV int32
	var gW, gX, cF, gY, cG, cH, gZ, aq, ar, cI, cJ, cK, cL, cM, g0, cN int32
	var g1, g2, g3, cO, as, cP, cQ, cR, cS, g4, g5, cT, g6, g7, bs, g8 int32
	var cU, cV, cW, cX, cY, g9, ha, hb, bt, hc, hd, he, hf, bu, hg, hh int32
	var cZ, hi, hj, hk, hl, hm, hn, ho, hp, ai, hq, hr, aj, c0, hs, ht int32
	var hu, c1, c2, c3, hv, bv, c4, hw, W, c5, hx, c6, ak, c7, hy, hz int32
	var hA, c8, c9, da, db, bw, hB, bx, hC, hD, X, dc, hE, dd, al, de int32
	var hF, hG, hH, df, dg, dh, di, by, hI, bz, hJ, hK, Y, dj, hL, dk int32
	var am, dl, hM, hN, hO, dm, dn, do, dp, bA, hP, at, hQ, hR, Z, dq int32
	var hS, dr, an, ds, hT, hU, hV, dt, du, dv, dw, bB, hW, hX, hY, hZ int32
	var h0, h1, S, h2, dx, h3, dy, h4, h5, aa, dz, dA, p, dB, dC, dD int32
	var dE, a3, o, dF, dG, q, dH, dI, dJ, dK, dL, h6, dM, l, h7, h8 int32
	var dN, dO, h9, ia, dP, dQ, dR, ib, ic, dS, id, ie, dT, dU, dV, ig int32
	var ih, dW, ii, ij, dX, dY, dZ, ik, il, d0, im, in, d1, d2, d3, io int32
	var ip, d4, iq, ir, d5, d6, d7, is, it, d8, iu, iv, ab, iw, d9, ix int32
	var iy, iz, ea, eb, ec, ed, ee, ef, eg, eh, ei, a4, iA, ej, iB, iC int32
	var b, y, ek, bC, el, iD, iE, iF, em, en, iG, iH, iI, au, iJ, iK int32
	var iL, iM, E, iN, av, iO, iP, iQ, eo, iR, iS, ep, eq, er, bD, F int32
	var es, iT, iU, iV, aw, et, iW, iX, iY, iZ, G, i0, ax, i1, i2, i3 int32
	var eu, i4, i5, ev, ew, ex, ey, z, ez, bE, eA, i6, i7, i8, eB, eC int32
	var i9, ja, jb, ay, jc, jd, je, jf, H, jg, az, jh, ji, jj, eD, jk int32
	var jl, eE, eF, eG, bF, I, eH, jm, jn, jo, aA, eI, jp, jq, jr, js int32
	var J, jt, aB, ju, jv, jw, eJ, jx, jy, eK, eL, eM, eN, K, eO, eP int32
	var eQ, jz, jA, jB, aC, jC, jD, jE, jF, L, jG, aD, jH, jI, jJ, eR int32
	var jK, jL, eS, eT, eU, bG, N, eV, jM, jN, jO, aE, jP, jQ, jR, jS int32
	var O, jT, aF, jU, jV, jW, eW, jX, jY, eX, eY, eZ, e0, r, e1, aG int32
	var e2, jZ, j0, j1, e3, e4, j2, j3, j4, e5, e6, j5, j6, j7, e7, j8 int32
	var j9, ka, aH, kb, kc, kd, ke, P, kf, aI, kg, kh, ki, e8, kj, kk int32
	var e9, fa, fb, bH, Q, fc, kl, km, kn, aJ, fd, ko, kp, kq, kr, R int32
	var ks, aK, kt, ku, kv, fe, kw, kx, ff, fg, fh, fi, A, fj, bI, fk int32
	var ky, kz, kA, bJ, fl, kB, kC, kD, aL, kE, kF, kG, kH, ac, kI, aM int32
	var fm, kJ, kK, ad, fn, fo, kL, kM, kN, fp, kO, kP, fq, fr, fs, ft int32
	var fu, kQ, kR, kS, ae, kT, fv, fw, kU, kV, kW, fx, fy, fz, fA, fB int32
	var B, fC, bK, fD, kX, kY, kZ, fE, fF, k0, k1, k2, bL, aN, k3, k4 int32
	var k5, k6, T, k7, aO, fG, fH, k8, k9, la, fI, fJ, C, fK, bM, fL int32
	var lb, lc, ld, fM, fN, le, lf, lg, fO, aP, lh, li, lj, lk, U, ll int32
	var aQ, fP, fQ, lm, ln, lo, fR, fS, D, fT, bN, fU, lp, lq, lr, fV int32
	var fW, ls, lt, lu, fX, fY, lv, lw, lx, fZ, f0, a5, a6, f1, t, u int32
	var v, w, aR, a7, a8, a9, ba, f2, f3, c, d, e, f, f4, f5, aS int32
	var aT, aU, g, h, i, f6, f7, af, ag, bb, f8, f9, ga, bO, bP, gb int32
	var gc, ly, lz, lA, bQ, bR, gd, ge, gf, gg, j, k, lB, gh, lC, lD int32
	var bS, gi, bc, lE, gj, gk, lF, lG, lH, lI, lJ, lK, gl, bT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, iw, iN, i0, jg, jt, jG, jT, kf, ks, kI, kT, k7, ll
	gm = m.G0
	n = gm - 256
	m.G0 = n
	gn = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[74])))
	if bU == 0 {
		goto an
	}
	if bU != l0 {
		goto ao
	}
	bT = 0
w:
	m.G0 = n + 256
	return bT
an:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
ap:
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[74]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[75]))) = aV
	bd = 0
	if aV != 0 {
		goto aq
	}
	j = bd
	k = 1
a:
	lB = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[74])))
	if gh == 0 {
		goto ar
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[75])))
	if j^1|base.B2i32(lD == 0) != 0 {
		bc = gh
		goto as
	}
	bS = m.G1
	Fn12095(m, bS+20472, k, bS+847)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[74])))
	if gi == 0 {
		goto g
	}
	bc = gi
as:
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[74]))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gj {
		goto g
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gk
	if gk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
g:
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[74])))
	if lK != 0 {
		goto at
	}
	gl = -1
au:
	bT = gl
	goto w
ao:
	gp = m.G1
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+117693)
	a = m.M
	bT = -1
	goto w
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bX + 1
av:
	bY = m.G1
	bZ = m.Env.PyImport_AddModuleRef(m, bY+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[76]))) = bZ
	if bZ == 0 {
		j = bd
		k = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[77]))) = b1
	if b1 == 0 {
		j = bd
		k = 1
		goto a
	}
	b2 = 0
	be = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[74])))
	gt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	gu = m.Env.PyObject_SetAttrString(m, gs, be+104650, gt)
	a = m.M
	if !(b2 <= gu) {
		j = b2
		k = 1
		goto a
	}
	gv = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(gv)))
	if bf&-65536 == 51314688 {
		goto aw
	}
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(bf)>>(uint(b3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg + 20477
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bg + 61061
	b4 = n + 48
	gw = m.Env.PyOS_snprintf(m, b4, int32(200), bg+91543, n+b3)
	a = m.M
	b5 = 1
	bh = 0
	gx = m.Env.PyErr_WarnEx(m, bh, b4, b5)
	a = m.M
	if gx < bh {
		j = bh
		k = b5
		goto a
	}
aw:
	b6 = 0
	gy = m.G1
	b7 = m.Env.PyTuple_New(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[78]))) = b7
	if b7 == 0 {
		j = b6
		k = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+123923, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[79]))) = ca
	if ca == 0 {
		j = b8
		k = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+123923, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[80]))) = cd
	if cd == 0 {
		j = cb
		k = 1
		goto a
	}
	bi = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bi, int32(3068))
	a = m.M
	if s == bi {
		j = bi
		k = 1
		goto a
	}
	ao = s + 16
	ce = 0
	cf = ce
	bj = ce
ax:
	gz = m.G1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+555152+bj))))
	ah = cf
	aW = gA | 65280
	V = bj + 1
ay:
	if aW&1 == 0 {
		goto az
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+555152+V))))
	*(*uint8)(unsafe.Add(a, uint32(ao+ah))) = uint8(gC)
	cg = 1
	aY = ah + cg
	aZ = V + cg
aA:
	if 3068 <= uint32(aY) {
		goto aB
	}
	if aW&512 == 0 {
		cf = aY
		bj = aZ
		goto ax
	}
	ah = aY
	aW = int32(uint32(aW) >> 1)
	V = aZ
	goto ay
aB:
	if aZ != 2049 {
		goto aC
	}
	bo = 0
	a0 = bo
	bp = bo
	bq = bo
aD:
	gG = m.G1
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+554624+a0))))
	ck = gH & 1023
	cl = 0
	a1 = m.Env.PyUnicode_DecodeUTF8(m, ao+bp, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a1
	if a1 == cl {
		a2 = a1
		goto x
	}
	if uint32(bq) < 31 {
		a2 = a1
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(n)+48))
	a2 = gI
x:
	if a2 != 0 {
		goto aE
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	j = 0
	k = 1
	goto a
az:
	ch = V + 2
	gD = m.G1
	ci = gD + 555152 + V
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bk = cj & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aF
	}
	bl = ch
	aX = ap
	bm = bk
z:
	bn = aX + 3
	if bn == 0 {
		goto aG
	}
	base.MemoryCopy(m, ao+ah, ao+(ah-(bm+aX))+-3, bn)
aG:
	aY = bn + ah
	aZ = bl
	goto aA
aF:
	if !(base.I32_extend8_s(ap) < 0) {
		bl = ch
		aX = ap & 31
		bm = ap<<2&384 + bk
		goto z
	}
	gE = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+555152+V+2))))
	bl = V + 3
	aX = gF
	bm = ap<<7&16256 + bk
	goto z
A:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = gf
	k = gg
	goto a
aC:
	ly = m.G1
	lz = m.G6
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+89834)
	a = m.M
	bQ = 0
	bR = 1
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		j = bQ
		k = bR
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		j = bQ
		k = bR
		goto a
	}
	gf = bQ
	gg = bR
	goto A
aH:
	gK = m.G1
	x = ao + co
	cq = m.Env.PyBytes_FromStringAndSize(m, x, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[81]))) = cq
	if cq == 0 {
		goto e
	}
	gL = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, x+70, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[82]))) = cr
	if cr == 0 {
		goto e
	}
	gM = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, x+84, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[83]))) = cs
	if cs == 0 {
		goto e
	}
	gN = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, x+129, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[84]))) = ct
	if ct == 0 {
		goto e
	}
	gO = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, x+148, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[85]))) = cu
	if cu == 0 {
		goto e
	}
	gP = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, x+160, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[86]))) = cv
	if cv == 0 {
		goto e
	}
	gQ = m.G1
	cw = m.Env.PyBytes_FromStringAndSize(m, x+182, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[87]))) = cw
	if cw == 0 {
		goto e
	}
	gR = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, x+271, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[88]))) = cx
	if cx == 0 {
		goto e
	}
	gS = m.G1
	cy = m.Env.PyBytes_FromStringAndSize(m, x+315, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[89]))) = cy
	if cy == 0 {
		goto e
	}
	gT = m.G1
	cz = m.Env.PyBytes_FromStringAndSize(m, x+357, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[90]))) = cz
	if cz == 0 {
		goto e
	}
	gU = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, x+523, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[91]))) = cA
	if cA == 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	br = 148
aI:
	cD = 0
	cE = 1
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV+989060+br)))
	gX = m.Env.PyObject_Hash(m, gW)
	a = m.M
	if gX == -1 {
		j = cD
		k = cE
		goto a
	}
	cF = br + 4
	if cF != 716 {
		br = cF
		goto aI
	}
	gY = m.G1
	cG = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[92]))) = cG
	if cG == 0 {
		j = cD
		k = cE
		goto a
	}
	cH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if cH == 0 {
		goto h
	}
	gZ = m.G1
	aq = m.Env.PyUnicode_FromStringAndSize(m, gZ+112791, int32(9))
	a = m.M
	if aq == 0 {
		goto h
	}
	ar = m.Env.PyObject_GetItem(m, cH, aq)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	if ar == 0 {
		goto h
	}
	cK = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if cK == -1 {
		goto h
	}
	g0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[93]))) = cK
aJ:
	g3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = g3
	cO = 1
	as = m.Env.PyTuple_Pack(m, cO, n)
	a = m.M
	if as == 0 {
		goto aK
	}
	cP = m.G1
	cQ = Fn12079(m, 0, cP+860896, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[94]))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		cT = cQ
		goto aL
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cS
	if cS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[94])))
	cT = g5
aL:
	if cT != 0 {
		goto E
	}
aK:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto E
	}
	j = 1
	k = cO
	goto a
aE:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+989060+a0+148))) = a2
	co = bp + ck
	cp = bq + 1
	if cp != 131 {
		a0 = a0 + 4
		bp = co
		bq = cp
		goto aD
	}
	goto aH
e:
	bO = 0
	bP = 1
	gb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gb {
		j = bO
		k = bP
		goto a
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gc
	if gc == 0 {
		gf = bO
		gg = bP
		goto A
	}
	j = bO
	k = bP
	goto a
h:
	cN = 1
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[93]))) = cN
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto aJ
	}
	j = 1
	k = cN
	goto a
E:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 != 0 {
		goto d
	}
	bs = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	cU = 0
	cV = Fn12079(m, g8, bs+860984, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95]))) = cV
	if cV == cU {
		goto aN
	}
	cW = m.G1
	cX = 0
	cY = Fn12079(m, cX, cW+861004, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[96]))) = cY
	if cY != 0 {
		goto aO
	}
aN:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto d
	}
aO:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[97])))
	if hb == 0 {
		goto aP
	}
	bt = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74])))
	hd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[98])))
	he = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[99])))
	hf = m.Env.PyObject_SetAttr(m, hc, hd, he)
	a = m.M
	if hf < 0 {
		goto d
	}
aP:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto d
	}
	hg = m.G1
	hh = m.Env.PyDict_GetItemString(m, bu, hg+20477)
	a = m.M
	if hh != 0 {
		goto aQ
	}
	cZ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[74])))
	hj = m.Env.PyDict_SetItemString(m, bu, cZ+20477, hi)
	a = m.M
	if hj < 0 {
		goto d
	}
aQ:
	hk = Fn12080(m)
	a = m.M
	if hk < 0 {
		goto d
	}
	hl = Fn12081(m)
	a = m.M
	if hl < 0 {
		goto d
	}
	hm = Fn12082(m)
	a = m.M
	if hm < 0 {
		goto d
	}
	hn = Fn12083(m)
	a = m.M
	if hn < 0 {
		goto d
	}
	ho = Fn12084(m)
	a = m.M
	if ho < 0 {
		goto d
	}
	hp = Fn12085(m)
	a = m.M
	if hp < 0 {
		goto d
	}
	ai = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[100])))
	aj = Fn12086(m, hr, ai, ai, ai, ai)
	a = m.M
	if aj == ai {
		goto d
	}
	c0 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[75])))
	ht = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[100])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, aj)
	a = m.M
	if 0 <= hu {
		goto aR
	}
	t = aj
	u = 1
	v = 0
	w = ai
f:
	aR = t
	a7 = u
	a8 = v
	a9 = w
	ba = 0
F:
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f2 {
		goto G
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f3
	if f3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	if a9 == 0 {
		aS = a7
		aT = a8
		aU = ba
		goto j
	}
	c = a7
	d = a8
	e = a9
	f = ba
b:
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f4 {
		aS = c
		aT = d
		aU = f
		goto j
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f5
	if f5 != 0 {
		aS = c
		aT = d
		aU = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aS = c
	aT = d
	aU = f
j:
	if aT == 0 {
		af = aS
		ag = aU
		goto k
	}
	g = aS
	h = aT
	i = aU
c:
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		af = g
		ag = i
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		af = g
		ag = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	af = g
	ag = i
k:
	bb = 1
	if ag == 0 {
		j = bb
		k = af
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		j = bb
		k = af
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		j = bb
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	j = bb
	k = af
	goto a
d:
	ga = 1
	j = ga
	k = ga
	goto a
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	c3 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hv
	bv = 0
	c4 = 1
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[102])))
	W = Fn12086(m, hw, n+48, c4, bv, bv)
	a = m.M
	if W == 0 {
		j = c4
		k = 3
		goto a
	}
	c5 = 3
	hx = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[101])))
	ak = Fn12087(m, W, c6)
	a = m.M
	if ak == 0 {
		dH = W
		dI = c5
		dJ = bv
		goto I
	}
	c7 = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[75])))
	hA = m.Env.PyDict_SetItem(m, hz, c6, ak)
	a = m.M
	if hA < c7 {
		t = W
		u = c5
		v = c7
		w = ak
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	bw = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hB
	bx = 1
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[104])))
	hD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[105])))
	X = Fn12086(m, hC, n+48, bx, hD, bx)
	a = m.M
	if X != 0 {
		goto aS
	}
	j = bx
	k = 5
	goto a
i:
	f1 = 0
	t = a5
	u = a6
	v = f1
	w = f1
	goto f
aT:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[106])))
	h6 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[107])))
	dM = 0
	l = Fn12091(m, q, o, dL, dL, h6, dM)
	a = m.M
	if l == dM {
		t = p
		u = a3
		v = o
		w = q
		goto f
	}
	if o == p {
		goto aU
	}
	h7 = m.G1
	h8 = m.Env.PyDict_SetItemString(m, l, h7+104743, p)
	a = m.M
	if h8 < 0 {
		aR = p
		a7 = a3
		a8 = o
		a9 = q
		ba = l
		goto F
	}
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dN {
		goto L
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dO
	if dO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ia = m.G9
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[108])))
	dR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[109])))
	if h9 != ia {
		goto aV
	}
	ib = m.Env.PyDict_SetItem(m, l, dR, dQ)
	a = m.M
	dS = ib
aW:
	if 0 <= dS {
		goto aX
	}
	c = 18
	d = o
	e = q
	f = l
	goto b
I:
	t = dH
	u = dI
	v = dJ
	w = 0
	goto f
aS:
	dc = 5
	hE = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[103])))
	al = Fn12087(m, X, dd)
	a = m.M
	if al == 0 {
		a5 = X
		a6 = dc
		goto i
	}
	de = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[75])))
	hH = m.Env.PyDict_SetItem(m, hG, dd, al)
	a = m.M
	if hH < de {
		t = X
		u = dc
		v = de
		w = al
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	dh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dh {
		goto N
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = di
	if di != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	by = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hI
	bz = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[104])))
	hK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[105])))
	Y = Fn12086(m, hJ, n+48, bz, hK, bz)
	a = m.M
	if Y == 0 {
		j = bz
		k = 6
		goto a
	}
	dj = 6
	hL = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[110])))
	am = Fn12087(m, Y, dk)
	a = m.M
	if am == 0 {
		a5 = Y
		a6 = dj
		goto i
	}
	dl = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[75])))
	hO = m.Env.PyDict_SetItem(m, hN, dk, am)
	a = m.M
	if hO < dl {
		t = Y
		u = dj
		v = dl
		w = am
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto O
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < do {
		goto P
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dp
	if dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	bA = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hP
	at = 1
	hQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104])))
	hR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[105])))
	Z = Fn12086(m, hQ, n+48, at, hR, at)
	a = m.M
	if Z == 0 {
		j = at
		k = 7
		goto a
	}
	dq = 7
	hS = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[111])))
	an = Fn12087(m, Z, dr)
	a = m.M
	if an == 0 {
		a5 = Z
		a6 = dq
		goto i
	}
	ds = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[75])))
	hV = m.Env.PyDict_SetItem(m, hU, dr, an)
	a = m.M
	if hV < ds {
		t = Z
		u = dq
		v = ds
		w = an
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto R
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	bB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	hX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[112])))
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[113])))
	hZ = m.Env.PyDict_SetItem(m, hW, hX, hY)
	a = m.M
	if !(0 <= hZ) {
		j = at
		k = 10
		goto a
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[100])))
	S = Fn12088(m, h1)
	a = m.M
	if S == 0 {
		j = at
		k = 17
		goto a
	}
	h2 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[114])))
	h3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dy == 0 {
		goto aY
	}
	h4 = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, S, dx)
	a = m.M
	aa = h4
aZ:
	if aa != 0 {
		goto a0
	}
	a5 = S
	a6 = 17
	goto i
aY:
	h5 = m.Env.PyObject_GetAttr(m, S, dx)
	a = m.M
	aa = h5
	goto aZ
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aa
	p = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if p == 0 {
		dB = 0
		c = 17
		d = dB
		e = aa
		f = dB
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dE + 1
a1:
	a3 = 17
	o = Fn12089(m, p)
	a = m.M
	if o == 0 {
		t = p
		u = a3
		v = 0
		w = p
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto U
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	q = Fn12090(m, o)
	a = m.M
	if q != 0 {
		goto aT
	}
	dH = p
	dI = a3
	dJ = o
	goto I
aV:
	ic = m.Env.PyObject_SetItem(m, l, dR, dQ)
	a = m.M
	dS = ic
	goto aW
aX:
	id = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ie = m.G9
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[115])))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[116])))
	if id != ie {
		goto a2
	}
	ig = m.Env.PyDict_SetItem(m, l, dV, dU)
	a = m.M
	dW = ig
a3:
	if 0 <= dW {
		goto a4
	}
	c = 19
	d = o
	e = q
	f = l
	goto b
a2:
	ih = m.Env.PyObject_SetItem(m, l, dV, dU)
	a = m.M
	dW = ih
	goto a3
a4:
	ii = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ij = m.G9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[117])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[118])))
	if ii != ij {
		goto a5
	}
	ik = m.Env.PyDict_SetItem(m, l, dZ, dY)
	a = m.M
	d0 = ik
a6:
	if 0 <= d0 {
		goto a7
	}
	c = 20
	d = o
	e = q
	f = l
	goto b
a5:
	il = m.Env.PyObject_SetItem(m, l, dZ, dY)
	a = m.M
	d0 = il
	goto a6
a7:
	im = *(*int32)(unsafe.Add(a, uint32(l)+4))
	in = m.G9
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[119])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[120])))
	if im != in {
		goto a8
	}
	io = m.Env.PyDict_SetItem(m, l, d3, d2)
	a = m.M
	d4 = io
a9:
	if 0 <= d4 {
		goto ba
	}
	c = 21
	d = o
	e = q
	f = l
	goto b
a8:
	ip = m.Env.PyObject_SetItem(m, l, d3, d2)
	a = m.M
	d4 = ip
	goto a9
ba:
	iq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ir = m.G9
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[121])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[122])))
	if iq != ir {
		goto bb
	}
	is = m.Env.PyDict_SetItem(m, l, d7, d6)
	a = m.M
	d8 = is
bc:
	if 0 <= d8 {
		goto bd
	}
	c = 22
	d = o
	e = q
	f = l
	goto b
bb:
	it = m.Env.PyObject_SetItem(m, l, d7, d6)
	a = m.M
	d8 = it
	goto bc
bd:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[106])))
	ab = Fn12092(m, q, iv, o, l)
	a = m.M
	if ab == 0 {
		c = 17
		d = o
		e = q
		f = l
		goto b
	}
	iw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	d9 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[75])))
	iy = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[106])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, ab)
	a = m.M
	if !(0 <= iz) {
		aR = ab
		a7 = 17
		a8 = o
		a9 = q
		ba = l
		goto F
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto Y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ei = 0
	a4 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[78])))
	ej = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[123])))
	iB = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
	iC = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[124])))
	b = Fn12091(m, ei, iA, ej, ej, iB, iC)
	a = m.M
	if b == 0 {
		j = 1
		k = 25
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		g = 32
		h = b
		i = ei
		goto c
	}
	ek = 0
	bC = 32
	el = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[125])))
	iE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[126])))
	iF = m.Env.PyDict_SetItem(m, y, iD, iE)
	a = m.M
	if iF < ek {
		c = bC
		d = b
		e = y
		f = ek
		goto b
	}
	em = 0
	en = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[127])))
	iH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[128])))
	iI = m.Env.PyDict_SetItem(m, y, iG, iH)
	a = m.M
	if iI < em {
		c = bC
		d = b
		e = y
		f = em
		goto b
	}
	au = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	iK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	iL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[75])))
	iM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	E = Fn12093(m, au+860720, 0, iJ, iK, iL, iM)
	a = m.M
	if E == 0 {
		c = bC
		d = b
		e = y
		f = 0
		goto b
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = y
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
	if av == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G9
	iQ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[131])))
	if iO != iP {
		goto be
	}
	iR = m.Env.PyDict_SetItem(m, b, eo, E)
	a = m.M
	ep = iR
bf:
	if 0 <= ep {
		goto bg
	}
	g = 32
	h = b
	i = E
	goto c
be:
	iS = m.Env.PyObject_SetItem(m, b, eo, E)
	a = m.M
	ep = iS
	goto bf
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	bD = 45
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = bD
		h = b
		i = 0
		goto c
	}
	es = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[127])))
	iU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[126])))
	iV = m.Env.PyDict_SetItem(m, F, iT, iU)
	a = m.M
	if iV < 0 {
		g = bD
		h = b
		i = F
		goto c
	}
	aw = m.G1
	et = 0
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[132])))
	iX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[107])))
	iY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[75])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[133])))
	G = Fn12093(m, aw+860736, et, iW, iX, iY, iZ)
	a = m.M
	if G == et {
		g = bD
		h = b
		i = F
		goto c
	}
	i0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = F
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ax {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ax + 1
	if ax == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G9
	i3 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[125])))
	if i1 != i2 {
		goto bh
	}
	i4 = m.Env.PyDict_SetItem(m, b, eu, G)
	a = m.M
	ev = i4
bi:
	ew = 0
	if ew <= ev {
		goto bj
	}
	c = 45
	d = b
	e = G
	f = ew
	goto b
bh:
	i5 = m.Env.PyObject_SetItem(m, b, eu, G)
	a = m.M
	ev = i5
	goto bi
bj:
	ex = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ex {
		goto aa
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ey
	if ey != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		g = 49
		h = b
		i = 0
		goto c
	}
	ez = 0
	bE = 49
	eA = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[125])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[126])))
	i8 = m.Env.PyDict_SetItem(m, z, i6, i7)
	a = m.M
	if i8 < ez {
		c = bE
		d = b
		e = z
		f = ez
		goto b
	}
	eB = 0
	eC = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[127])))
	ja = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[128])))
	jb = m.Env.PyDict_SetItem(m, z, i9, ja)
	a = m.M
	if jb < eB {
		c = bE
		d = b
		e = z
		f = eB
		goto b
	}
	ay = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[107])))
	je = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	jf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[135])))
	H = Fn12093(m, ay+860752, 0, jc, jd, je, jf)
	a = m.M
	if H == 0 {
		c = bE
		d = b
		e = z
		f = 0
		goto b
	}
	jg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = z
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
	if az == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ji = m.G9
	jj = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[136])))
	if jh != ji {
		goto bk
	}
	jk = m.Env.PyDict_SetItem(m, b, eD, H)
	a = m.M
	eE = jk
bl:
	if 0 <= eE {
		goto bm
	}
	g = 49
	h = b
	i = H
	goto c
bk:
	jl = m.Env.PyObject_SetItem(m, b, eD, H)
	a = m.M
	eE = jl
	goto bl
bm:
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		goto ab
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	bF = 72
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		g = bF
		h = b
		i = 0
		goto c
	}
	eH = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[127])))
	jn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[137])))
	jo = m.Env.PyDict_SetItem(m, I, jm, jn)
	a = m.M
	if jo < 0 {
		g = bF
		h = b
		i = I
		goto c
	}
	aA = m.G1
	eI = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	jq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107])))
	jr = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[75])))
	js = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[139])))
	J = Fn12093(m, aA+860768, eI, jp, jq, jr, js)
	a = m.M
	if J == eI {
		g = bF
		h = b
		i = I
		goto c
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = I
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
	if aB == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jv = m.G9
	jw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[119])))
	if ju != jv {
		goto bn
	}
	jx = m.Env.PyDict_SetItem(m, b, eJ, J)
	a = m.M
	eK = jx
bo:
	eL = 0
	if eL <= eK {
		goto bp
	}
	c = 72
	d = b
	e = J
	f = eL
	goto b
bn:
	jy = m.Env.PyObject_SetItem(m, b, eJ, J)
	a = m.M
	eK = jy
	goto bo
bp:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto ac
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		g = 76
		h = b
		i = 0
		goto c
	}
	eO = 0
	eP = 76
	eQ = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[127])))
	jA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[140])))
	jB = m.Env.PyDict_SetItem(m, K, jz, jA)
	a = m.M
	if jB < eO {
		c = eP
		d = b
		e = K
		f = eO
		goto b
	}
	aC = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[141])))
	jD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[107])))
	jE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[75])))
	jF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[142])))
	L = Fn12093(m, aC+860784, 0, jC, jD, jE, jF)
	a = m.M
	if L == 0 {
		c = eP
		d = b
		e = K
		f = 0
		goto b
	}
	jG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = K
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD + 1
	if aD == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jI = m.G9
	jJ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[143])))
	if jH != jI {
		goto bq
	}
	jK = m.Env.PyDict_SetItem(m, b, eR, L)
	a = m.M
	eS = jK
br:
	if 0 <= eS {
		goto bs
	}
	g = 76
	h = b
	i = L
	goto c
bq:
	jL = m.Env.PyObject_SetItem(m, b, eR, L)
	a = m.M
	eS = jL
	goto br
bs:
	eT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	bG = 84
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		g = bG
		h = b
		i = 0
		goto c
	}
	eV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[127])))
	jN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[144])))
	jO = m.Env.PyDict_SetItem(m, N, jM, jN)
	a = m.M
	if jO < 0 {
		g = bG
		h = b
		i = N
		goto c
	}
	aE = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[145])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[107])))
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[75])))
	jS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[146])))
	O = Fn12093(m, aE+860800, 8, jP, jQ, jR, jS)
	a = m.M
	if O == 0 {
		g = bG
		h = b
		i = N
		goto c
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
	if aF == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G9
	jW = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[147])))
	if jU != jV {
		goto bt
	}
	jX = m.Env.PyDict_SetItem(m, b, eW, O)
	a = m.M
	eX = jX
bu:
	eY = 0
	if eY <= eX {
		goto bv
	}
	c = 84
	d = b
	e = O
	f = eY
	goto b
bt:
	jY = m.Env.PyObject_SetItem(m, b, eW, O)
	a = m.M
	eX = jY
	goto bu
bv:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eZ {
		goto ae
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e0
	if e0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		g = 96
		h = b
		i = 0
		goto c
	}
	e1 = 0
	aG = 96
	e2 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[148])))
	j0 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[149])))
	j1 = m.Env.PyDict_SetItem(m, r, jZ, j0)
	a = m.M
	if j1 < e1 {
		c = aG
		d = b
		e = r
		f = e1
		goto b
	}
	e3 = 0
	e4 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[150])))
	j3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[151])))
	j4 = m.Env.PyDict_SetItem(m, r, j2, j3)
	a = m.M
	if j4 < e3 {
		c = aG
		d = b
		e = r
		f = e3
		goto b
	}
	e5 = 0
	e6 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[152])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[153])))
	j7 = m.Env.PyDict_SetItem(m, r, j5, j6)
	a = m.M
	if j7 < e5 {
		c = aG
		d = b
		e = r
		f = e5
		goto b
	}
	e7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[127])))
	j9 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[154])))
	ka = m.Env.PyDict_SetItem(m, r, j8, j9)
	a = m.M
	if !(0 <= ka) {
		c = aG
		d = b
		e = r
		f = 0
		goto b
	}
	aH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[155])))
	kc = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[107])))
	kd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[75])))
	ke = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[156])))
	P = Fn12093(m, aH+860816, 8, kb, kc, kd, ke)
	a = m.M
	if P == 0 {
		c = aG
		d = b
		e = r
		f = 0
		goto b
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	if aI == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kh = m.G9
	ki = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[157])))
	if kg != kh {
		goto bw
	}
	kj = m.Env.PyDict_SetItem(m, b, e8, P)
	a = m.M
	e9 = kj
bx:
	if 0 <= e9 {
		goto by
	}
	g = 96
	h = b
	i = P
	goto c
bw:
	kk = m.Env.PyObject_SetItem(m, b, e8, P)
	a = m.M
	e9 = kk
	goto bx
by:
	fa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fa {
		goto af
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fb
	if fb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	bH = 126
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		g = bH
		h = b
		i = 0
		goto c
	}
	fc = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[127])))
	km = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[128])))
	kn = m.Env.PyDict_SetItem(m, Q, kl, km)
	a = m.M
	if kn < 0 {
		g = bH
		h = b
		i = Q
		goto c
	}
	aJ = m.G1
	fd = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[158])))
	kp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	kq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[75])))
	kr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	R = Fn12093(m, aJ+860832, fd, ko, kp, kq, kr)
	a = m.M
	if R == fd {
		g = bH
		h = b
		i = Q
		goto c
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
	if aK == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = m.G9
	kv = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[160])))
	if kt != ku {
		goto bz
	}
	kw = m.Env.PyDict_SetItem(m, b, fe, R)
	a = m.M
	ff = kw
bA:
	fg = 0
	if fg <= ff {
		goto bB
	}
	c = 126
	d = b
	e = R
	f = fg
	goto b
bz:
	kx = m.Env.PyObject_SetItem(m, b, fe, R)
	a = m.M
	ff = kx
	goto bA
bB:
	fh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fh {
		goto ag
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fi
	if fi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = 133
		h = b
		i = 0
		goto c
	}
	fj = 0
	bI = 133
	fk = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[150])))
	kz = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[161])))
	kA = m.Env.PyDict_SetItem(m, A, ky, kz)
	a = m.M
	if kA < fj {
		t = A
		u = bI
		v = b
		w = fj
		goto f
	}
	bJ = 0
	fl = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[127])))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[128])))
	kD = m.Env.PyDict_SetItem(m, A, kB, kC)
	a = m.M
	if kD < bJ {
		t = A
		u = bI
		v = b
		w = bJ
		goto f
	}
	aL = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[162])))
	kF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[107])))
	kG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75])))
	kH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[163])))
	ac = Fn12093(m, aL+860848, 1, kE, kF, kG, kH)
	a = m.M
	if ac == 0 {
		t = A
		u = bI
		v = b
		w = bJ
		goto f
	}
	kI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = A
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
	if aM == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = fm
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ac
	ad = Fn12094(m, kK, n+52, -2147483647)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fn {
		goto ah
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fo
	if fo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	if ad == 0 {
		g = 133
		h = b
		i = fm
		goto c
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G9
	kN = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[165])))
	if kL != kM {
		goto bC
	}
	kO = m.Env.PyDict_SetItem(m, b, fp, ad)
	a = m.M
	fq = kO
bD:
	fr = 0
	if fr <= fq {
		goto bE
	}
	c = 133
	d = b
	e = ad
	f = fr
	goto b
bC:
	kP = m.Env.PyObject_SetItem(m, b, fp, ad)
	a = m.M
	fq = kP
	goto bD
bE:
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto ai
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	fu = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[78])))
	kR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[123])))
	kS = m.G8
	ae = Fn12092(m, kS, kR, kQ, b)
	a = m.M
	if ae == 0 {
		g = 25
		h = b
		i = 0
		goto c
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	fv = 0
	fw = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[75])))
	kV = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[123])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, ae)
	a = m.M
	if !(fv <= kW) {
		c = 25
		d = b
		e = ae
		f = fv
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto aj
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	fB = 1
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		j = fB
		k = 144
		goto a
	}
	fC = 0
	bK = 144
	fD = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[166])))
	kY = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[126])))
	kZ = m.Env.PyDict_SetItem(m, B, kX, kY)
	a = m.M
	if kZ < fC {
		g = bK
		h = B
		i = fC
		goto c
	}
	fE = 0
	fF = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[127])))
	k1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[123])))
	k2 = m.Env.PyDict_SetItem(m, B, k0, k1)
	a = m.M
	if k2 < fE {
		g = bK
		h = B
		i = fE
		goto c
	}
	bL = 0
	aN = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[167])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[107])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[75])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[168])))
	T = Fn12093(m, aN+860864, bL, k3, k4, k5, k6)
	a = m.M
	if T == bL {
		g = bK
		h = B
		i = bL
		goto c
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = B
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	if aO == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	fG = 0
	fH = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[75])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[167])))
	la = m.Env.PyDict_SetItem(m, k8, k9, T)
	a = m.M
	if !(fG <= la) {
		c = 144
		d = fG
		e = T
		f = 0
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto al
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		j = fB
		k = 164
		goto a
	}
	fK = 0
	bM = 164
	fL = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[125])))
	lc = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[126])))
	ld = m.Env.PyDict_SetItem(m, C, lb, lc)
	a = m.M
	if !(fK <= ld) {
		c = bM
		d = fK
		e = C
		f = 0
		goto b
	}
	fM = 0
	fN = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[127])))
	lf = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[123])))
	lg = m.Env.PyDict_SetItem(m, C, le, lf)
	a = m.M
	if !(fM <= lg) {
		c = bM
		d = fM
		e = C
		f = 0
		goto b
	}
	fO = 0
	aP = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[169])))
	li = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	lj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[75])))
	lk = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[170])))
	U = Fn12093(m, aP+860880, fO, lh, li, lj, lk)
	a = m.M
	if U == 0 {
		c = bM
		d = 0
		e = C
		f = fO
		goto b
	}
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	if aQ == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	fP = 0
	fQ = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[75])))
	ln = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[169])))
	lo = m.Env.PyDict_SetItem(m, lm, ln, U)
	a = m.M
	if !(fP <= lo) {
		g = 164
		h = U
		i = fP
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		goto d
	}
	fT = 0
	bN = 1
	fU = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[171])))
	lq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[172])))
	lr = m.Env.PyDict_SetItem(m, D, lp, lq)
	a = m.M
	if lr < fT {
		g = bN
		h = D
		i = fT
		goto c
	}
	fV = 0
	fW = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[173])))
	lt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[174])))
	lu = m.Env.PyDict_SetItem(m, D, ls, lt)
	a = m.M
	if lu < fV {
		g = bN
		h = D
		i = fV
		goto c
	}
	fX = 0
	fY = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[75])))
	lw = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[175])))
	lx = m.Env.PyDict_SetItem(m, lv, lw, D)
	a = m.M
	if lx < fX {
		g = bN
		h = D
		i = fX
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
ar:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF != 0 {
		goto g
	}
	lG = m.G1
	lH = m.G3
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	m.Env.PyErr_SetString(m, lI, lG+20472)
	a = m.M
	goto g
at:
	gl = 0
	goto au
}
func Fn12576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cO, b, cP, ao, ap, aK, aq, cQ, cR, s, X, cS, cT, cU, Y int32
	var aL, c, t, cV, cW, cX, Z, cY, cZ, c0, aM, aN, aO, aP, aQ, aa int32
	var ar, c1, c2, c3, aR, aS, c4, c5, g, aT, aU, aV, aW, K, c6, c7 int32
	var ab, aX, as, aY, aZ, a0, a1, a2, a3, c8, at, c9, L, a4, a5, da int32
	var db, dc, a6, n, dd, a7, de, a8, df, dg, o, au, a9, ba, dh, di int32
	var av, aw, bb, bc, bd, be, bf, A, N, bg, ax, l, bh, bi, bj, bk int32
	var ay, dj, dk, dl, dm, bl, bm, bn, bo, bp, dn, ac, do, ad, dp, dq int32
	var f, dr, ds, dt, bq, br, bs, du, az, p, bt, O, h, dv, aA, aB int32
	var P, bu, dw, B, bv, bw, bx, by, dx, dy, ae, bz, bA, bB, bC, bD int32
	var dz, af, bE, bF, dA, dB, i, dC, dD, dE, dF, bG, bH, bI, bJ, bK int32
	var bL, dG, aC, dH, Q, bM, bN, dI, dJ, dK, bO, q, dL, bP, dM, bQ int32
	var dN, dO, j, bR, bS, bT, dP, aD, aE, ag, dQ, dR, dS, bU, r, bV int32
	var dT, dU, dV, bW, C, bX, bY, dW, dX, aF, aG, bZ, b0, b1, b2, u int32
	var D, b3, b4, dY, dZ, d0, v, b5, ah, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, d1, ch, d2, ci, d3, d4, k, cj, ck, aH, d5, d6 int32
	var ai, cl, aI, cm, cn, co, cp, cq, cr, cs, ct, w, cu, cv, cw, cx int32
	var R, E, S, T, U, cy, cz, aj, ak, al, am, cA, cB, x, y, z int32
	var cC, cD, V, cE, cF, F, G, H, cG, cH, d, e, cI, I, J, cJ int32
	var cK, an, cL, cM, cN, W int32
	var d7 int64
	_, _ = cU, c0
	aJ = 0
	cO = m.G0
	b = cO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cP = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	if l3 == aJ {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 123923
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Z+123345, b)
	a = m.M
b:
	cN = m.G1
	Fn12445(m, cN+73841, 70, cN+903)
	a = m.M
	W = 0
d:
	m.G0 = b + 96
	return W
g:
	if I == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		W = J
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cL {
		W = J
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cM
	if cM != 0 {
		W = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = J
	goto d
a:
	cI = m.G1
	Fn12445(m, cI+73841, e, cI+903)
	a = m.M
	I = d
	J = 0
	goto g
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = b + 68
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[177])))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[178])))
	if ar != c1 {
		goto aa
	}
	aR = 24
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(aa+aR)))
	if aS == 0 {
		goto t
	}
	c4 = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, aP, -2147483646, 0)
	a = m.M
	g = c4
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aV = 71
	if g != 0 {
		goto ad
	}
	d = 0
	e = aV
	goto a
ae:
	if s == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto Y
	}
	cV = m.G1
	cW = m.G6
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+54851)
	a = m.M
	d = 0
	e = 71
	goto a
r:
	if l2 != 1 {
		goto X
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto i
s:
	aq = 0
	cQ = m.G1
	cR = Fn12564(m, l3, l1+l2<<2, b+64, aq, b+60, l2, ao, cQ+74106, aq)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cR < aq {
		goto ae
	}
	if l2 != 0 {
		c = s
		goto i
	}
	if s != 0 {
		c = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 123923
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, X+123345, b+32)
	a = m.M
	goto b
W:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto s
t:
	c5 = m.Env.PyObject_VectorcallDict(m, aa, aP, int32(-2147483646), int32(0))
	a = m.M
	g = c5
	goto ac
aa:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+85)))
	if c2&8 == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	aR = c3
	goto ab
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
ah:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483647), K)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto j
	}
	as = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		aZ = as
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if ab == 0 {
		d = K
		e = aV
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	a3 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[180])))
	at = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[181])))
	c9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, c8, at, c9)
	a = m.M
	if L == 0 {
		goto aj
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		n = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a4 + 1
	n = L
w:
	dd = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[182])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a8 == 0 {
		goto ak
	}
	df = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, a7)
	a = m.M
	o = df
al:
	if o != 0 {
		goto am
	}
	au = 0
	R = au
	E = n
	S = au
	T = 72
	U = au
k:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if S == 0 {
		x = R
		y = T
		z = U
		goto l
	}
	aj = R
	ak = S
	al = T
	am = U
an:
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		x = aj
		y = al
		z = am
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		x = aj
		y = al
		z = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = aj
	y = al
	z = am
l:
	if z == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	V = 0
	if x == V {
		d = V
		e = y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		d = V
		e = y
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		d = V
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = V
	e = y
	goto a
aj:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto y
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a5, db)
	a = m.M
	if dc != 0 {
		goto ao
	}
	d = K
	e = 72
	goto a
y:
	a6 = Fn12448(m, at)
	a = m.M
	if a6 != 0 {
		n = a6
		goto w
	}
	d = K
	e = 72
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ak:
	dg = m.Env.PyObject_GetAttr(m, n, a7)
	a = m.M
	o = dg
	goto al
e:
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if cG <= 1073741823 {
		goto ap
	}
	d = G
	e = H
	goto a
z:
	d = 0
	e = 77
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = m.G43
	if dh == di {
		goto aq
	}
	bf = b + 68
	A = 0
	N = o
	bg = -2147483648
ar:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	l = Fn12434(m, N, bf, bg, ax)
	a = m.M
	if A == ax {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	ay = 0
	if l != 0 {
		goto as
	}
	d = ay
	e = 72
	goto a
aq:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
at:
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
au:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bf = b + 64
	A = aw
	N = av
	bg = 1
	goto ar
as:
	dj = m.G31
	if l == dj {
		goto D
	}
	dk = m.G30
	if l == dk {
		goto D
	}
	dl = m.G5
	if l != dl {
		goto av
	}
D:
	dm = m.G31
	bn = base.B2i32(l == dm)
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	dn = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[183])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bn != 0 {
		goto ax
	}
	if ad == 0 {
		goto ay
	}
	dp = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	f = dp
az:
	if f != 0 {
		goto aA
	}
	d = ay
	e = 73
	goto a
av:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aw
	}
	F = l
	G = bl
	H = 72
	goto e
F:
	cx = 0
	R = aE
	E = j
	S = cx
	T = aD
	U = cx
	goto k
aB:
	R = u
	E = D
	S = 0
	T = aD
	U = C
	goto k
c:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv <= 1073741823 {
		goto aC
	}
	I = w
	J = cu
	goto g
G:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	w = cs
	goto c
ax:
	if ad == 0 {
		goto aD
	}
	dA = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	i = dA
aE:
	if i != 0 {
		goto aF
	}
	d = ay
	e = 76
	goto a
ay:
	dq = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	f = dq
	goto az
aA:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = m.G20
	if dr != ds {
		goto H
	}
	dt = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if dt == 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq <= 1073741823 {
		goto aG
	}
	h = f
f:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= dv {
		goto aH
	}
	af = 0
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		w = af
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF == 0 {
		cs = af
		ct = h
		goto G
	}
	w = af
	goto c
I:
	if 1073741823 < az {
		goto J
	}
	bt = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	if O == 1073741823 {
		h = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		h = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = p
	goto f
H:
	bs = m.Env.PySequence_List(m, f)
	a = m.M
	if bs != 0 {
		goto aJ
	}
	F = f
	G = 0
	H = 73
	goto e
aG:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	az = br
	p = f
	goto I
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	az = du
	p = bs
	goto I
aH:
	aA = 0
	aB = aA
	P = aA
	bu = aA
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(dw+aB)))
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bv + 1
aL:
	if P == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if ae != 0 {
		goto aN
	}
	F = h
	G = B
	H = 74
	goto e
aO:
	af = B
	goto aI
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	bD = bu + 1
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bD < dz {
		aB = aB + 4
		P = B
		bu = bD
		goto aK
	}
	goto aO
aD:
	dB = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	i = dB
	goto aE
aF:
	dC = m.G31
	if i == dC {
		goto M
	}
	dD = m.G30
	if i == dD {
		goto M
	}
	dE = m.G5
	if i != dE {
		goto aP
	}
M:
	dF = m.G31
	bI = base.B2i32(i == dF)
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if bI != 0 {
		goto aR
	}
	w = 0
	goto c
aP:
	bG = 0
	bH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bG <= bH {
		bI = bH
		goto aQ
	}
	F = i
	G = bG
	H = 76
	goto e
aR:
	bL = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[180])))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[185])))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aC, dH)
	a = m.M
	if Q == 0 {
		goto aS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM + 1
	q = Q
O:
	dL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[186])))
	dM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bQ == 0 {
		goto aT
	}
	dN = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	j = dN
aU:
	if j != 0 {
		goto aV
	}
	bR = 0
	aj = bR
	ak = q
	al = 77
	am = bR
	goto an
aS:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aW
	}
	dI = m.G11
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bN, dJ)
	a = m.M
	if dK == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bO = Fn12448(m, aC)
	a = m.M
	if bO == 0 {
		goto z
	}
	q = bO
	goto O
aT:
	dO = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	j = dO
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dP = m.G1
	aD = 77
	aE = 0
	ag = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ag == aE {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[187])))
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dS = m.G17
	if dR == dS {
		r = ag
		goto aX
	}
	bU = Fn12577(m, ag, dQ)
	a = m.M
	if bU == 0 {
		goto F
	}
	r = bU
aX:
	bV = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = Fn12578(m, b+84, dV+81, bW<<25>>31+int32(uint32(bW)>>2)&7)
	a = m.M
	if C == 0 {
		R = aE
		E = j
		S = r
		T = aD
		U = 0
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = m.G43
	if dW == dX {
		goto aY
	}
	u = 0
	D = j
	b3 = b + 64 | 4
	b4 = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dY = m.G71
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[190])))
	if v == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + 1
a0:
	ah = m.Env.PyObject_Vectorcall(m, D, b3, b4, v)
	a = m.M
	if u == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	ce = 0
	if ah != 0 {
		goto a1
	}
	d = ce
	e = 77
	goto a
aY:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bZ + 1
a2:
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b0 + 1
a3:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	u = aG
	D = aF
	b3 = b + 64
	b4 = 3
	goto aZ
a1:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	d1 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[183])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if ci == 0 {
		goto a4
	}
	d3 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	k = d3
a5:
	cj = 82
	if k == 0 {
		d = ce
		e = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ck + 1
a6:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ai = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), aH)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto q
	}
	aI = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		cn = aI
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm
a7:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ai == 0 {
		d = aH
		e = cj
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cp <= 1073741823 {
		goto a8
	}
	w = 0
	goto c
a4:
	d4 = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	k = d4
	goto a5
a8:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	cr = 0
	if cq != 0 {
		w = cr
		goto c
	}
	cs = cr
	ct = ai
	goto G
aC:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	I = w
	J = cw
	goto g
ap:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		d = G
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	e = H
	goto a
}
func Fn14116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, hF, b, c, hG, hH, hI, cH, cI, hJ, hK, aH, hL, hM, bv, r int32
	var hN, cJ, af, cK, aI, cL, hO, bw, bx, aJ, cM, hP, by, hQ, ag, cN int32
	var cO, hR, hS, hT, bz, s, hU, cP, bA, hV, cQ, hW, hX, z, P, cR int32
	var cS, cT, cU, cV, cW, cX, cY, bB, cZ, c0, aK, c1, c2, hY, ah, hZ int32
	var h0, h1, h2, h3, h4, h5, bC, bD, bE, c3, c4, c5, c6, c7, c8, aL int32
	var c9, da, h6, bF, h7, db, t, i, h8, dc, h9, ia, ib, ic, id, dd int32
	var bG, de, bH, bI, df, dg, bJ, dh, ie, ai, di, ig, bK, ih, dj, dk int32
	var aM, dl, dm, ii, ij, dn, ik, il, im, in, io, ip, iq, do, dp, ir int32
	var n, is, it, aN, aO, dq, dr, ds, dt, du, aj, Q, dv, dw, bL, dx int32
	var dy, dz, dA, iu, bM, dB, dC, iv, bN, u, iw, dD, ak, dE, aP, dF int32
	var ix, R, al, S, iy, dG, bO, iz, dH, iA, iB, h, dI, iC, iD, iE int32
	var T, dJ, bP, dK, dL, dM, dN, dO, dP, dQ, bQ, dR, dS, aQ, dT, dU int32
	var dV, bR, dW, v, am, w, aR, dX, iF, A, x, iG, dY, iH, iI, iJ int32
	var iK, iL, bS, dZ, bT, d0, iM, d1, bU, d2, iN, iO, bV, d3, B, d4 int32
	var iP, iQ, iR, an, d5, aS, d6, d7, bW, d8, d9, bX, ea, eb, ec, ed int32
	var bY, ee, ef, iS, iT, iU, eg, e, eh, ei, iV, iW, iX, iY, ej, iZ int32
	var i0, bZ, ek, el, b0, em, en, eo, ep, U, i1, aT, eq, b1, er, es int32
	var b2, et, i2, eu, b3, ev, i3, ao, ew, i4, aU, ex, b4, ey, ez, b5 int32
	var eA, i5, eB, b6, eC, i6, ap, eD, aq, i7, eE, eF, i8, eG, eH, b7 int32
	var i9, eI, ja, jb, eJ, jc, jd, eK, je, jf, b8, eL, eM, b9, eN, eO int32
	var eP, eQ, jg, jh, ji, ca, aV, cb, eR, cc, eS, eT, jj, jk, jl, eU int32
	var o, eV, jm, jn, jo, jp, cd, jq, jr, js, jt, eW, ju, jv, ce, eX int32
	var eY, cf, eZ, e0, e1, e2, cg, e3, e4, jw, e5, jx, jy, ch, ci, cj int32
	var jz, jA, e6, ck, cl, e7, e8, aW, cm, cn, e9, co, cp, cq, cr, jB int32
	var jC, jD, jE, jF, jG, V, cs, fa, jH, ct, fb, fc, fd, jI, fe, ff int32
	var fg, fh, aX, fi, fj, fk, fl, fm, fn, ar, fo, fp, fq, aY, fr, fs int32
	var aZ, ft, fu, cu, jJ, jK, jL, jM, as, cv, fv, fw, W, C, a0, fx int32
	var fy, fz, p, at, jN, fA, fB, cw, fC, au, fD, cx, fE, D, E, F int32
	var jO, fF, cy, jP, fG, jQ, jR, f, fH, fI, jS, jT, X, fJ, cz, fK int32
	var fL, fM, fN, fO, fP, fQ, cA, fR, fS, jU, av, aw, fT, fU, ax, fV int32
	var fW, a1, fX, fY, fZ, f0, f1, f2, Y, a2, a3, jV, jW, a4, f3, f4 int32
	var f5, f6, f7, f8, Z, jX, jY, jZ, j0, a5, f9, ga, ay, G, H, a6 int32
	var gb, a7, gc, gd, ge, gf, gg, gh, a8, gi, gj, gk, a9, gl, gm, gn int32
	var ba, gp, gq, bb, j1, gr, gs, gt, gu, j2, j3, j4, j5, az, cB, gv int32
	var gw, aa, gx, q, bc, j6, gy, gz, gA, cC, gB, aA, gC, cD, gD, I int32
	var J, K, j7, gE, cE, j8, gF, j9, ka, g, gG, gH, kb, kc, ab, gI int32
	var cF, gJ, gK, gL, gM, gN, gO, gP, cG, gQ, gR, kd, aB, aC, gS, gT int32
	var aD, gU, gV, bd, gW, gX, gY, gZ, g0, g1, ac, be, bf, ke, kf, bg int32
	var g2, g3, g4, g5, g6, g7, g8, kg, kh, ki, kj, bh, g9, ha, y, L int32
	var N, bi, hb, bj, hc, hd, he, hf, hg, hh, bk, hi, hj, hk, bl, hl int32
	var hm, kk, bm, bn, kl, hn, ho, km, kn, aE, aF, aG, bo, O, ad, ae int32
	var hp, bp, ko, bq, br, hq, hr, hs, ht, hu, hv, j, k, l, bs, hw int32
	var hx, bt, hy, hz, bu, hA, hB, kp, kq, kr, hC int32
	var hD, hE int64
	_, _ = jW, kf
	d = 0
	hF = m.G0
	b = hF - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hG {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	case 3:
		goto bi
	case 4:
		goto bj
	default:
		hC = d
	}
bk:
	m.G0 = b + 64
	return hC
c:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hC = kr
	goto bk
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13817(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bs == 0 {
		goto q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hw {
		goto q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hx
	if hx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bt == 0 {
		goto r
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hy {
		goto r
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hz
	if hz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bu == 0 {
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hA {
		goto s
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hB
	if hB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	kp = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if kp == 0 {
		goto b
	}
	Fn14073(m, 0)
	a = m.M
	kq = m.G1
	Fn13806(m, kq+97798, k, l)
	a = m.M
	goto b
t:
	hp = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(hp)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(hp))) = ko
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		goto u
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hq {
		goto u
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hr
	if hr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
u:
	if br == 0 {
		goto v
	}
	hs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hs {
		goto v
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ht
	if ht != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	if bq == 0 {
		j = O
		k = ad
		l = ae
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hu {
		j = O
		k = ad
		l = ae
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hv
	if hv != 0 {
		j = O
		k = ad
		l = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	j = O
	k = ad
	l = ae
	goto a
d:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	O = aE
	ad = aF
	ae = aG
	goto t
j:
	hb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = bi
	if bj == 0 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hc {
		goto w
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hd
	if hd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < he {
		goto x
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hf
	if hf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if L == 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto y
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	if hh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == 0 {
		goto z
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hi {
		goto z
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hj
	if hj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bl == hk {
		goto A
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hl {
		goto A
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hm
	if hm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	kk = m.G1
	bm = 290
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bn != 0 {
		goto bl
	}
	aE = y
	aF = bm
	aG = kk + 2798
	goto d
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	kg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = kg
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 288
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gr
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gs
	kh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ki
	kj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kj + 2798
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bh == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g9 {
		goto B
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ha
	if ha != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
ap:
	gV = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gU
	if bd == 0 {
		goto C
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gW {
		goto C
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gX
	if gX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gY {
		goto D
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gZ
	if gZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aC == 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g0 {
		goto E
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g1
	if g1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bf == 0 {
		goto aq
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ke == ac {
		goto aq
	}
	kf = m.Env.PyException_SetTraceback(m, bf, ac)
	a = m.M
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = bf
	if bg == 0 {
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g2 {
		goto F
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g3
	if g3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	if be == 0 {
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g4 {
		goto G
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g5
	if g5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	if ac == 0 {
		goto H
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto H
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g8
	aE = aB
	aF = gS
	aG = gT
	goto d
ar:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j3
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	az = Fn13804(m, j5, b+8, -2147483647)
	a = m.M
	if az == gu {
		goto I
	}
	cB = 0
	Fn13839(m, az, cB, cB, cB)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto I
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	q = *(*int32)(unsafe.Add(a, uint32(gx)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(gx))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	if q == bc {
		goto bn
	}
	j6 = m.G5
	if q != j6 {
		goto bo
	}
bn:
	gy = 0
	if q == gy {
		goto J
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gz {
		goto J
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gA
	if gA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	gD = 0
	I = gD
	J = gD
	K = gy
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	Fn14074(m, aa, b+32, b+28, b+24)
	a = m.M
	j7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[193])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gF == 0 {
		goto bq
	}
	j9 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, cE, gE)
	a = m.M
	g = j9
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		y = aa
		L = I
		N = J
		bi = K
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gG + 1
bs:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gH
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, kc, b+4, int32(-2147483647), gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if gI < 1073741824 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
K:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gM
	if ab == gM {
		y = aa
		L = I
		N = J
		bi = K
		goto j
	}
	gN = Fn14083(m, l0, ab, b+60)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto as
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if gN == 1 {
		goto bm
	}
	if gN != 0 {
		y = aa
		L = I
		N = J
		bi = K
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gQ {
		goto at
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gR
	if gR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	kd = m.G1
	aB = aa
	aC = I
	gS = 288
	gT = kd + 2798
	aD = J
	gU = K
	goto ap
k:
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = a6
	if a7 == 0 {
		goto L
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gc {
		goto L
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gd
	if gd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	ge = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	gg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gg {
		goto N
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gh
	if gh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 == 0 {
		goto O
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gi {
		goto O
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gj
	if gj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gk
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 == gk {
		goto P
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
P:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ba == gn {
		goto Q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gp {
		goto Q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gq
	if gq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Q:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	j1 = m.G1
	j = ay
	k = 335
	l = j1 + 2798
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	jX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jZ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 333
	j0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j0 + 2798
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f9 {
		goto R
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga
	if ga != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
au:
	fW = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV
	if a1 == 0 {
		goto S
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fX {
		goto S
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fY
	if fY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
S:
	if ax == 0 {
		goto T
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fZ {
		goto T
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f0
	if f0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	if aw == 0 {
		goto U
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f1 {
		goto U
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f2
	if f2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
U:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 == 0 {
		goto av
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if jV == Y {
		goto av
	}
	jW = m.Env.PyException_SetTraceback(m, a3, Y)
	a = m.M
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a3
	if a4 == 0 {
		goto V
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f3 {
		goto V
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f4
	if f4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	if a2 == 0 {
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto W
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if Y == 0 {
		goto X
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f7 {
		goto X
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f8
	if f8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	j = av
	k = fT
	l = fU
	goto a
aw:
	if ar == 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == fq {
		goto Z
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fr {
		goto Z
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fs
	if fs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto aa
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto aa
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	if fu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aa:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jK
	jL = m.G6
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	as = Fn13804(m, jM, b+8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	if as == cu {
		goto bv
	}
	cv = 0
	Fn13839(m, as, cv, cv, cv)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fv {
		goto ax
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fw
	if fw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
bv:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0 == C {
		goto ab
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto ab
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	fz = *(*int32)(unsafe.Add(a, uint32(W)+92))
	p = *(*int32)(unsafe.Add(a, uint32(fz)))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(fz))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if p == at {
		goto bw
	}
	jN = m.G5
	if p != jN {
		goto bx
	}
bw:
	if p == 0 {
		goto ac
	}
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto ac
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	fE = 0
	D = fE
	E = fE
	F = at
by:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	Fn14074(m, W, b+56, b+52, b+48)
	a = m.M
	jO = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[193])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if fG == 0 {
		goto bz
	}
	jQ = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, cy, fF)
	a = m.M
	f = jQ
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		ay = W
		G = D
		H = E
		a6 = F
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fH + 1
bB:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fI
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	X = m.Env.PyObject_VectorcallMethod(m, jT, b+4, int32(-2147483647), fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if fJ < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
ad:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fN
	if X == fN {
		ay = W
		G = D
		H = E
		a6 = F
		goto k
	}
	fO = Fn14083(m, l0, X, b+60)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fP {
		goto ay
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fQ
	if fQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if fO == 1 {
		goto bu
	}
	if fO != 0 {
		ay = W
		G = D
		H = E
		a6 = F
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fR {
		goto az
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fS
	if fS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jU = m.G1
	av = W
	aw = D
	fT = 333
	fU = jU + 2798
	ax = E
	fV = F
	goto au
aA:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	if aX == fg {
		goto ae
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fi {
		goto ae
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fj
	if fj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ae:
	if v == 0 {
		goto af
	}
	fk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fk {
		goto af
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fl
	if fl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if w == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto b
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
aB:
	jI = m.G30
	fe = fd
	ff = jI
	goto aA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fd = b + 12
	goto aB
aD:
	Fn14086(m, cs, v, am, w)
	a = m.M
	jH = m.G1
	j = cs
	k = fa
	l = jH + 2798
	goto a
aE:
	jB = *(*int32)(unsafe.Add(a, uint32(cr)))
	jC = *(*int32)(unsafe.Add(a, uint32(co)))
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	Fn14086(m, aW, jB, jC, jD)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(cq)))
	jF = *(*int32)(unsafe.Add(a, uint32(cm)))
	jG = *(*int32)(unsafe.Add(a, uint32(cn)))
	Fn13834(m, aW, jE, jF, jG)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(cm))) = V
	*(*int32)(unsafe.Add(a, uint32(cq))) = V
	*(*int32)(unsafe.Add(a, uint32(cn))) = V
	*(*int32)(unsafe.Add(a, uint32(cr))) = V
	*(*int32)(unsafe.Add(a, uint32(co))) = V
	*(*int32)(unsafe.Add(a, uint32(cp))) = V
	cs = aW
	fa = e9
	goto aD
aF:
	ck = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn14111(m, ck, b+24, b+28, b+32)
	a = m.M
	Fn14074(m, ck, b+12, b+16, b+20)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aW = ck
	cm = b + 16
	cn = b + 20
	e9 = e6
	co = b + 28
	cp = b + 32
	cq = b + 12
	cr = b + 24
	goto aE
bj:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e5
	jx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hE
	ch = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e5
	ci = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cj
	jz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	if l2 != 0 {
		av = l1
		aw = ci
		fT = jz
		fU = jA
		ax = ch
		fV = cj
		goto au
	}
	ay = l1
	G = ci
	H = ch
	a6 = cj
	goto k
l:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iF = m.G63
	if dX == aR {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	x = *(*int32)(unsafe.Add(a, uint32(iF)))
	if A == x {
		goto ag
	}
	iG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if dY&67108864 == 0 {
		goto bD
	}
	iH = Fn14108(m, A, x)
	a = m.M
	bV = iH
aH:
	if bV == 0 {
		goto m
	}
ag:
	d3 = m.G1
	Fn13806(m, d3+97130, 297, d3+2798)
	a = m.M
	Fn14074(m, l1, b+44, b+36, b+40)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d4 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	iP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iQ = m.G31
	iR = m.G30
	if B == iP {
		goto bF
	}
	an = iQ
bG:
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d5 + 1
bH:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if aS == 0 {
		goto ah
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d6 {
		goto ah
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d7
	if d7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d8 {
		goto aI
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = d9
	if d9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ea {
		goto aJ
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eb
	if eb != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto aK
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ee {
		goto aL
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ef
	if ef != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fe = b + 32
	ff = an
	goto aA
bi:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	if l2 != 0 {
		ar = bR
		goto aw
	}
	v = bR
	am = dW
	w = dV
	goto l
bI:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iq = m.G5
	if ip != iq {
		goto aM
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dp {
		n = aH
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp + 1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = ir
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	is = *(*int32)(unsafe.Add(a, uint32(n)+4))
	it = m.G43
	if is == it {
		goto bK
	}
	du = b + 8
	aj = n
	Q = do
	dv = -2147483648
bL:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	bL = Fn13804(m, aj, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	if Q == dw {
		goto ai
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dz {
		goto aN
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dA
	if dA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iu = m.G1
	if bL != 0 {
		goto bM
	}
	j = l1
	k = 295
	l = iu + 2798
	goto a
n:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aL == c8 {
		goto aj
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	h6 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	h7 = m.G63
	db = 283
	if bF != 0 {
		goto bN
	}
	O = l1
	ad = db
	ae = h6 + 2798
	goto t
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto n
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	if l2 != 0 {
		gr = c5
		gs = c3
		gt = c4
		goto ar
	}
	goto f
bh:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hD
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2
	bC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	if l2 != 0 {
		aB = l1
		aC = bE
		gS = h4
		gT = h5
		aD = bC
		gU = bD
		goto ap
	}
	y = l1
	L = bE
	N = bC
	bi = bD
	goto j
bf:
	hH = m.G5
	if l2 == hH {
		goto bP
	}
	hI = m.G1
	cH = 280
	if l2 != 0 {
		goto bQ
	}
	j = l1
	k = cH
	l = hI + 2798
	goto a
bP:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = m.G5
	if aH != hL {
		goto bI
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bv = hM
bR:
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	if r == 0 {
		goto bS
	}
	hN = m.G5
	if r != hN {
		goto bT
	}
bS:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cJ != 0 {
		bv = cJ
		goto bR
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bw = af
	bx = af
	aJ = af
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	cM = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[196])))
	by = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[197])))
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hP, by, hQ)
	a = m.M
	if ag == 0 {
		goto bV
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	s = ag
bX:
	hU = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[193])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if cQ == 0 {
		goto bY
	}
	hW = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, bA, cP)
	a = m.M
	z = hW
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	P = Fn13804(m, s, b+8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto aO
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto aP
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aP:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	if P == cV {
		goto f
	}
	cW = Fn14083(m, l0, P, b+60)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto aQ
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	if cW == 1 {
		goto b0
	}
	if cW != 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cZ {
		goto aR
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = c0
	if c0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gr = bw
	gs = bx
	gt = aJ
	goto ar
bQ:
	cI = m.G1
	hJ = m.G10
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, cI+78268)
	a = m.M
	j = l1
	k = cH
	l = cI + 2798
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cK + 1
b1:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	cL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cL {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL + 1
b2:
	hO = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	bw = r
	bx = aI
	aJ = hO
	goto bU
bV:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto aS
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, cO, hS)
	a = m.M
	if hT != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto f
aS:
	bz = Fn13809(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bz
	if bz == 0 {
		goto f
	}
	s = bz
	goto bX
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bY:
	hX = m.Env.PyObject_GetAttr(m, bA, cP)
	a = m.M
	z = hX
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bx
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
bN:
	t = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h7)))
	if t != i {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	aM = bF
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
al:
	ii = m.G30
	ij = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dn = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < dn {
		goto b6
	}
	ik = m.G30
	*(*int32)(unsafe.Add(a, uint32(ik))) = dn + 1
b6:
	il = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = il
	Fn13761(m, ij)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	in = *(*int32)(unsafe.Add(a, uint32(b)+52))
	io = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14086(m, l1, im, in, io)
	a = m.M
	goto b
b4:
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(h8)+84))
	if dc&67108864 == 0 {
		goto b7
	}
	h9 = Fn14108(m, t, i)
	a = m.M
	bK = h9
aT:
	ih = m.G1
	if bK != 0 {
		goto b8
	}
	O = l1
	ad = db
	ae = ih + 2798
	goto t
b7:
	ia = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+84))
	if -1 < ib {
		goto o
	}
	if -1 < dc {
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if ic&1073741824 == 0 {
		goto o
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if id&64 == 0 {
		goto o
	}
	dd = 1
	if t == i {
		ai = dd
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if bG == 0 {
		goto b9
	}
	de = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if 1 <= de {
		goto ca
	}
	di = 0
cb:
	bK = di
	goto aT
o:
	ig = m.Env.PyErr_GivenExceptionMatches(m, t, i)
	a = m.M
	bK = ig
	goto aT
g:
	di = ai
	goto cb
b9:
	bJ = t
cc:
	if bJ == 0 {
		goto cd
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if dh != i {
		bJ = dh
		goto cc
	}
	ai = dd
	goto g
ca:
	bH = bG + 16
	bI = de + -1
ce:
	df = *(*int32)(unsafe.Add(a, uint32(bH)))
	dg = base.B2i32(df == i)
	if df == i {
		ai = dg
		goto g
	}
	if bI != 0 {
		bH = bH + 4
		bI = bI + -1
		goto ce
	}
	ai = dg
	goto g
cd:
	ie = m.G14
	ai = base.B2i32(i == ie)
	goto g
b8:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = dk
	if dj == dk {
		goto al
	}
	aM = dj
	goto b5
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bN = iv
cf:
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	if u == 0 {
		goto cg
	}
	iw = m.G5
	if u != iw {
		goto ch
	}
cg:
	dD = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if dD != 0 {
		bN = dD
		goto cf
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	R = ak
	al = ak
	S = ak
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	iy = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[193])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dH == 0 {
		goto cj
	}
	iA = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bO, dG)
	a = m.M
	h = iA
ck:
	if h == 0 {
		v = R
		am = al
		w = S
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dI + 1
cl:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	T = m.Env.PyObject_VectorcallMethod(m, iE, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if dJ < 1073741824 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
am:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	if T == dN {
		v = R
		am = al
		w = S
		goto l
	}
	dO = Fn14083(m, l0, T, b+60)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dP {
		goto aU
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dQ
	if dQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if dO == 1 {
		goto cn
	}
	if dO != 0 {
		v = R
		am = al
		w = S
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dR {
		goto aV
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dS
	if dS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ar = R
	goto aw
bK:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dq {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dq + 1
co:
	dr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dr {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto aW
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	du = b + 4
	aj = aO
	Q = aN
	dv = 1
	goto bL
bM:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bL
	dB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dB {
		goto aX
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dC
	if dC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aM
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dE + 1
cq:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	dF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dF {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF + 1
cr:
	ix = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	R = aP
	al = u
	S = ix
	goto ci
cj:
	iB = m.Env.PyObject_GetAttr(m, bO, dG)
	a = m.M
	h = iB
	goto ck
cm:
	bP = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dL = bP
ct:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto am
cs:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK
	goto ct
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
m:
	iS = m.G6
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn14107(m, l1, iT)
	a = m.M
	if iU == 0 {
		goto cu
	}
	eg = m.G1
	Fn13806(m, eg+97130, 297, eg+2798)
	a = m.M
	Fn14074(m, l1, b+40, b+36, b+44)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eh + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e != ei {
		goto cw
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iW = Fn14110(m, e, iV)
	a = m.M
	if iW != -1 {
		goto cx
	}
	aV = 306
ao:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eR
	Fn13761(m, eR)
	a = m.M
	Fn14111(m, cb, b+20, b+16, b+12)
	a = m.M
	Fn14074(m, cb, b+32, b+28, b+24)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eS {
		goto aY
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eT
	if eT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aW = cb
	cm = b + 28
	cn = b + 24
	e9 = aV
	co = b + 16
	cp = b + 12
	cq = b + 32
	cr = b + 20
	goto aE
bD:
	iI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+84))
	if -1 < iJ {
		goto p
	}
	if -1 < dY {
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if iK&1073741824 == 0 {
		goto p
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if iL&64 == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if bS == 0 {
		goto cy
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dZ < 1 {
		goto m
	}
	bT = bS + 16
	d0 = dZ
cz:
	iM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if iM == x {
		goto ag
	}
	d1 = d0 + -1
	if d1 == 0 {
		goto m
	}
	bT = bT + 4
	d0 = d1
	goto cz
p:
	iO = m.Env.PyErr_GivenExceptionMatches(m, A, x)
	a = m.M
	bV = iO
	goto aH
cy:
	bU = A
cA:
	if bU == 0 {
		goto cB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if d2 != x {
		bU = d2
		goto cA
	}
	goto ag
cB:
	iN = m.G14
	bV = base.B2i32(x == iN)
	goto aH
bF:
	an = iR
	goto bG
cu:
	jj = m.G70
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = Fn14107(m, l1, jk)
	a = m.M
	if jl != 0 {
		goto cC
	}
	cs = l1
	fa = 297
	goto aD
aZ:
	jg = m.Env.PyThreadState_Get(m)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn13834(m, jg, jh, e, ji)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	aV = 320
	goto ao
a0:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
cw:
	U = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	i1 = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(i1)))
	eq = 1
	if U == aT {
		ao = eq
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if b1 == 0 {
		goto cD
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if es < 1 {
		ao = er
		goto h
	}
	b2 = b1 + 16
	et = es
cE:
	i2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if i2 == aT {
		goto cF
	}
	eu = et + -1
	if eu == 0 {
		ao = er
		goto h
	}
	b2 = b2 + 4
	et = eu
	goto cE
cx:
	iX = m.G30
	iY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ej = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < ej {
		goto cG
	}
	iZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ej + 1
cG:
	i0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i0
	Fn13761(m, iY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ek {
		goto a1
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = el
	if el != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	em = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < em {
		goto a2
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = en
	if en != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		goto e
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep == 0 {
		goto a0
	}
	goto e
a3:
	aq = Fn14112(m, e)
	a = m.M
	if aq != 0 {
		goto cH
	}
	aV = 316
	goto ao
a4:
	if ew != 0 {
		goto a3
	}
	i4 = m.G63
	aU = *(*int32)(unsafe.Add(a, uint32(i4)))
	ex = 1
	if U == aU {
		ap = ex
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if b4 == 0 {
		goto cI
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if ez < 1 {
		ap = ey
		goto i
	}
	b5 = b4 + 16
	eA = ez
cJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if i5 == aU {
		goto cK
	}
	eB = eA + -1
	if eB == 0 {
		ap = ey
		goto i
	}
	b5 = b5 + 4
	eA = eB
	goto cJ
h:
	ew = ao
	goto a4
cD:
	b3 = U
cL:
	if b3 == 0 {
		goto cM
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+128))
	if ev != aT {
		b3 = ev
		goto cL
	}
	ao = eq
	goto h
cF:
	ew = 1
	goto a4
cM:
	i3 = m.G14
	ao = base.B2i32(aT == i3)
	goto h
a5:
	if eD == 0 {
		goto aZ
	}
	goto a3
i:
	eD = ap
	goto a5
cI:
	b6 = U
cN:
	if b6 == 0 {
		goto cO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eC != aU {
		b6 = eC
		goto cN
	}
	ap = ex
	goto i
cK:
	eD = 1
	goto a5
cO:
	i6 = m.G14
	ap = base.B2i32(aU == i6)
	goto i
cH:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto a6
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eF
	if eF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a6:
	if aq != i7 {
		goto aZ
	}
	i8 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[199])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i9)+76))
	if eI == 0 {
		goto cP
	}
	ja = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, b7, eG, eH)
	a = m.M
	eJ = ja
cQ:
	if 0 <= eJ {
		goto cR
	}
	aV = 318
	goto ao
cP:
	jb = m.Env.PyObject_SetAttr(m, b7, eG, eH)
	a = m.M
	eJ = jb
	goto cQ
cR:
	jc = m.G30
	jd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eK = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < eK {
		goto cS
	}
	je = m.G30
	*(*int32)(unsafe.Add(a, uint32(je))) = eK + 1
cS:
	jf = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jf
	Fn13761(m, jd)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eL {
		goto a7
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eM
	if eM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eN {
		goto a8
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eO
	if eO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto e
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		goto e
	}
	goto a0
cC:
	eU = m.G1
	Fn13806(m, eU+97130, 297, eU+2798)
	a = m.M
	Fn14074(m, l1, b+44, b+36, b+40)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	jm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != jm {
		jn = m.Env.PyThreadState_Get(m)
		a = m.M
		jo = *(*int32)(unsafe.Add(a, uint32(b)+44))
		jp = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn13834(m, jn, jo, o, jp)
		a = m.M
		cd = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
		e6 = 329
		goto aF
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jr = Fn14110(m, o, jq)
	a = m.M
	if jr == -1 {
		e6 = 330
		goto aF
	}
	js = m.G30
	jt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < eW {
		goto cU
	}
	ju = m.G30
	*(*int32)(unsafe.Add(a, uint32(ju))) = eW + 1
cU:
	jv = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jv
	Fn13761(m, jt)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eX {
		goto a9
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY
	if eY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eZ {
		goto ba
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = e0
	if e0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e1 {
		goto bb
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e2
	if e2 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < e3 {
		goto bc
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = e4
	if e4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fd = b + 32
	goto aB
bx:
	cw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fC + 1
cV:
	au = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if au != 0 {
		goto cW
	}
	cx = 0
bd:
	D = cx
	E = cw
	F = p
	goto by
cW:
	fD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fD {
		cx = au
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fD + 1
	cx = au
	goto bd
bz:
	jR = m.Env.PyObject_GetAttr(m, cy, fF)
	a = m.M
	f = jR
	goto bA
bC:
	cz = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fL = cz
cY:
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto ad
cX:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fK {
		goto ad
	}
	fL = fK
	goto cY
bo:
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gB + 1
cZ:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aA != 0 {
		goto c0
	}
	cD = 0
be:
	I = cD
	J = cC
	K = q
	goto bp
c0:
	gC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gC {
		cD = aA
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gC + 1
	cD = aA
	goto be
bq:
	ka = m.Env.PyObject_GetAttr(m, cE, gE)
	a = m.M
	g = ka
	goto br
bt:
	cF = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF == 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gK = cF
c2:
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gL
	if gL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto K
c1:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ
	goto c2
bl:
	kl = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if !(hn <= 1073741823) {
		aE = y
		aF = bm
		aG = kl + 2798
		goto d
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ho
	km = m.G1
	if ho != 0 {
		aE = y
		aF = bm
		aG = km + 2798
		goto d
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	kn = m.G1
	aE = y
	aF = bm
	aG = kn + 2798
	goto d
}
