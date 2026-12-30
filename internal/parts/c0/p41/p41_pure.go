//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p40"
	"unsafe"
)

func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn348(m, a+41, l0, l1, l2)
	return b
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 62185
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 30796
	jy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	ej = aB + 6360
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
	jB = m.Env.PyErr_Format(m, jA, aB+124823, b)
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
	Fn389(m, jj+62174, 5807, jj+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF + 62185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cF + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF + 30796
	l9 = m.G10
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_Format(m, ma, cF+124823, b+32)
	a = m.M
	goto s
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	cU = Fn395(m, jC, g, cT)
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
	Fn389(m, iT+62174, d7, iT+2451)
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
	jt = Fn526(m, l3, l1+l2<<2, b+80, cO, b+64, l2, cK, js+62185, cO)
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
	ej = aB + 7330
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
	eo = Fn600(m, bm, e)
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
	R = Fn628(m, e, c, bn)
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
	ae = Fn400(m, aZ, hr, hs)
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
	af = Fn592(m, g, ae, 0)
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
	h = Fn574(m, g, d, aE)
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
	eA = Fn677(m, c, e)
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
	jJ = Fn598(m, d)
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
	ex = Fn576(m, S, g)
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
	jO = Fn598(m, d)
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
	jZ = Fn422(m, c, e, 0)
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
	eO = Fn576(m, T, g)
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
	eU = Fn411(m, cZ)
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
	ky = Fn709(m, b+108)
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
	kH = Fn400(m, aI, fy, fx)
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
	kP = Fn400(m, aK, fN, fM)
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
	fs = Fn411(m, c3)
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
	fH = Fn411(m, c6)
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
	ly = Fn441(m, gV, lx)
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
	le = Fn709(m, b+108)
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
	ln = Fn400(m, aM, gp, gn)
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
	aO = Fn574(m, n, B, gy)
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
	gi = Fn411(m, de)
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
	gx = Fn411(m, dh)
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
	aa = Fn400(m, aP, gE, gD)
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
	dk = Fn395(m, bt, aa, gL)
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
	u = Fn383(m, lA)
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
	ac = Fn574(m, H, d, gY)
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
	g5 = Fn400(m, aQ, g4, g3)
	a = m.M
	Fn369(m, dp)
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
	hi = Fn411(m, dt)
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
	hm = Fn411(m, du)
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
	a2 = Fn574(m, g, af, hz)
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
	ah = Fn400(m, a4, hH, hG)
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
	dA = Fn592(m, g, ah, hO)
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
	by = Fn400(m, a5, hW, hV)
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
	ii = Fn600(m, a6, e)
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
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 34367
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + 125401
	k5 = m.G10
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, cm+124823, b)
	a = m.M
b:
	kM = m.G1
	Fn1374(m, kM+34353, 623, kM+2848)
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
	Fn1374(m, kP+34353, a0, kP+2848)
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
	k1 = Fn1500(m, l3, l1+l2<<2, b+64, dr, b+60, l2, dp, k0+34367, dr)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck + 34367
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck + 125401
	k2 = m.G10
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, ck+124823, b+32)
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
	lg = Fn1396(m, e9, lf)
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
	ff = Fn1377(m, dy)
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
	fo = Fn1377(m, dz)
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
	gl = Fn1377(m, cr)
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
	gM = Fn1377(m, cr)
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
	gU = Fn1377(m, dK)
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
	hl = Fn1377(m, dN)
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
	hO = Fn1377(m, dT)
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
	in = Fn1377(m, d0)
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
	iP = Fn1377(m, d6)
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
func Fn3970(m *base.Module) int32 {
	a := m.M
	var cC, b, aZ, c, J, cD, cE, cF, cG, cH, a0, K, cI, cJ, cK, cL int32
	var cM, a1, L, cN, cO, cP, cQ, cR, a2, i, cS, cT, cU, cV, cW, cX int32
	var a3, N, cY, cZ, c0, c1, c2, a4, O, c3, c4, c5, c6, c7, a5, j int32
	var c8, c9, da, db, dc, dd, a6, P, de, df, dg, dh, di, a7, Q, dj int32
	var dk, dl, dm, dn, a8, k, do, dp, dq, dr, ds, dt, a9, R, du, dv int32
	var dw, dx, dy, ba, r, dz, dA, dB, dC, dD, dE, bb, l, dF, dG, dH int32
	var dI, dJ, dK, dL, bc, S, dM, dN, dO, dP, dQ, bd, n, dR, dS, dT int32
	var dU, dV, dW, be, T, dX, dY, dZ, d0, d1, bf, U, d2, d3, d4, d5 int32
	var d6, bg, V, d7, d8, d9, ea, eb, bh, o, ec, ed, ee, ef, eg, eh int32
	var bi, W, ei, ej, ek, el, em, bj, s, en, eo, ep, eq, er, es, bk int32
	var X, et, eu, ev, ew, ex, bl, p, ey, ez, eA, eB, eC, eD, bm, Y int32
	var eE, eF, eG, eH, eI, bn, t, eJ, eK, eL, eM, eN, eO, bo, Z, eP int32
	var eQ, eR, eS, eT, bp, aa, eU, eV, eW, eX, eY, bq, ab, eZ, e0, e1 int32
	var e2, e3, br, ac, e4, e5, e6, e7, e8, bs, ad, e9, fa, fb, fc, fd int32
	var bt, ae, fe, ff, fg, fh, fi, bu, af, fj, fk, fl, fm, fn, bv, ag int32
	var fo, fp, fq, fr, fs, bw, ah, ft, fu, fv, fw, fx, bx, ai, fy, fz int32
	var fA, fB, fC, by, u, fD, fE, fF, fG, fH, fI, bz, aj, fJ, fK, fL int32
	var fM, fN, bA, ak, fO, fP, fQ, fR, fS, bB, al, fT, fU, fV, fW, fX int32
	var bC, am, fY, fZ, f0, f1, f2, bD, v, f3, f4, f5, f6, f7, f8, bE int32
	var w, f9, ga, gb, gc, gd, ge, bF, an, gf, gg, gh, gi, gj, bG, ao int32
	var gk, gl, gm, gn, gp, bH, ap, gq, gr, gs, gt, gu, bI, aq, gv, gw int32
	var gx, gy, gz, bJ, ar, gA, gB, gC, gD, gE, bK, x, gF, gG, gH, gI int32
	var gJ, gK, bL, as, gL, gM, gN, gO, gP, bM, at, gQ, gR, gS, gT, gU int32
	var bN, au, gV, gW, gX, gY, gZ, bO, av, g0, g1, g2, g3, g4, bP, d int32
	var g5, g6, g7, g8, g9, ha, hb, hc, bQ, y, hd, he, hf, hg, hh, hi int32
	var bR, aw, hj, hk, hl, hm, hn, bS, e, ho, hp, hq, hr, hs, ht, hu int32
	var hv, bT, f, hw, hx, hy, hz, hA, hB, hC, hD, bU, ax, hE, hF, hG int32
	var hH, hI, bV, ay, hJ, hK, hL, hM, hN, bW, az, hO, hP, hQ, hR, hS int32
	var bX, aA, hT, hU, hV, hW, hX, bY, aB, hY, hZ, h0, h1, h2, bZ, g int32
	var h3, h4, h5, h6, h7, h8, h9, ia, b0, h, ib, ic, id, ie, ig, ih int32
	var ii, ij, b1, aC, ik, il, im, in, io, b2, aD, ip, iq, ir, is, it int32
	var b3, aE, iu, iv, iw, ix, iy, b4, aF, iz, iA, iB, iC, iD, b5, aG int32
	var iE, iF, iG, iH, iI, b6, aH, iJ, iK, iL, iM, iN, b7, z, iO, iP int32
	var iQ, iR, iS, iT, b8, aI, iU, iV, iW, iX, iY, b9, A, iZ, i0, i1 int32
	var i2, i3, i4, ca, aJ, i5, i6, i7, i8, i9, cb, aK, ja, jb, jc, jd int32
	var je, cc, aL, jf, jg, jh, ji, jj, cd, B, jk, jl, jm, jn, jo, jp int32
	var ce, aM, jq, jr, js, jt, ju, cf, C, jv, jw, jx, jy, jz, jA, cg int32
	var aN, jB, jC, jD, jE, jF, ch, D, jG, jH, jI, jJ, jK, jL, ci, E int32
	var jM, jN, jO, jP, jQ, jR, cj, aO, jS, jT, jU, jV, jW, ck, aP, jX int32
	var jY, jZ, j0, j1, cl, F, j2, j3, j4, j5, j6, j7, cm, aQ, j8, j9 int32
	var ka, kb, kc, cn, aR, kd, ke, kf, kg, kh, co, aS, ki, kj, kk, kl int32
	var km, cp, G, kn, ko, kp, kq, kr, ks, cq, aT, kt, ku, kv, kw, kx int32
	var cr, H, ky, kz, kA, kB, kC, kD, cs, aU, kE, kF, kG, kH, kI, ct int32
	var I, kJ, kK, kL, kM, kN, kO, cu, aV, kP, kQ, kR, kS, kT, cv, q int32
	var kU, kV, kW, kX, kY, kZ, cw, cx, cy, aX, cz, aY, cA, cB, aW int32
	var k0, k1, k2, k3, k4, k5, k6 int64
	cC = m.G0
	b = cC - 400
	m.G0 = b
	aZ = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aW = aZ
		goto b
	}
	J = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[29])))
	cG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	a0 = Fn4010(m, b+380, b+384, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32]))) = a0
	if a0 == 0 {
		goto a
	}
	K = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	cL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	a1 = Fn4010(m, b+376, b+384, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34]))) = a1
	if a1 == 0 {
		goto a
	}
	L = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	a2 = Fn4010(m, b+372, b+384, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38]))) = a2
	if a2 == 0 {
		goto a
	}
	i = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cS
	k0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k0
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	a3 = Fn4010(m, b+368, b+384, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
	a4 = Fn4010(m, b+364, b+384, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48]))) = a4
	if a4 == 0 {
		goto a
	}
	O = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
	a5 = Fn4010(m, b+360, b+384, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50]))) = a5
	if a5 == 0 {
		goto a
	}
	j = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c8
	k1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k1
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	a6 = Fn4010(m, b+356, b+384, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = a6
	if a6 == 0 {
		goto a
	}
	P = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = de
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	di = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	a7 = Fn4010(m, b+352, b+384, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54]))) = a7
	if a7 == 0 {
		goto a
	}
	Q = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36])))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	a8 = Fn4010(m, b+348, b+384, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56]))) = a8
	if a8 == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = do
	k2 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k2
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	a9 = Fn4010(m, b+344, b+384, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))) = a9
	if a9 == 0 {
		goto a
	}
	R = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[29])))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	ba = Fn4010(m, b+340, b+384, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60]))) = ba
	if ba == 0 {
		goto a
	}
	r = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	bb = Fn4010(m, b+336, b+384, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = bb
	if bb == 0 {
		goto a
	}
	l = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	bc = Fn4010(m, b+332, b+384, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))) = bc
	if bc == 0 {
		goto a
	}
	S = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[37])))
	bd = Fn4010(m, b+328, b+384, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71]))) = bd
	if bd == 0 {
		goto a
	}
	n = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dR
	k3 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k3
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	be = Fn4010(m, b+324, b+384, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = be
	if be == 0 {
		goto a
	}
	T = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[46])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	bf = Fn4010(m, b+320, b+384, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[75]))) = bf
	if bf == 0 {
		goto a
	}
	U = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	bg = Fn4010(m, b+316, b+384, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[77]))) = bg
	if bg == 0 {
		goto a
	}
	V = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	bh = Fn4010(m, b+312, b+384, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ec
	k4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k4
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	bi = Fn4010(m, b+308, b+384, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = bi
	if bi == 0 {
		goto a
	}
	W = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	em = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	bj = Fn4010(m, b+304, b+384, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[83]))) = bj
	if bj == 0 {
		goto a
	}
	s = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	er = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	es = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	bk = Fn4010(m, b+300, b+384, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88]))) = bk
	if bk == 0 {
		goto a
	}
	X = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	bl = Fn4010(m, b+296, b+384, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90]))) = bl
	if bl == 0 {
		goto a
	}
	p = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ey
	k5 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k5
	ez = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	bm = Fn4010(m, b+292, b+384, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92]))) = bm
	if bm == 0 {
		goto a
	}
	Y = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	bn = Fn4010(m, b+288, b+384, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94]))) = bn
	if bn == 0 {
		goto a
	}
	t = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	bo = Fn4010(m, b+284, b+384, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96]))) = bo
	if bo == 0 {
		goto a
	}
	Z = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
	eS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	eT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
	bp = Fn4010(m, b+280, b+384, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[101]))) = bp
	if bp == 0 {
		goto a
	}
	aa = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	bq = Fn4010(m, b+276, b+384, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105]))) = bq
	if bq == 0 {
		goto a
	}
	ab = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[108])))
	br = Fn4010(m, b+272, b+384, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109]))) = br
	if br == 0 {
		goto a
	}
	ac = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[111])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	bs = Fn4010(m, b+268, b+384, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[113]))) = bs
	if bs == 0 {
		goto a
	}
	ad = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	fc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	fd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	bt = Fn4010(m, b+264, b+384, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116]))) = bt
	if bt == 0 {
		goto a
	}
	ae = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[29])))
	fh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[118])))
	fi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[119])))
	bu = Fn4010(m, b+260, b+384, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[120]))) = bu
	if bu == 0 {
		goto a
	}
	af = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	fm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[122])))
	fn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[123])))
	bv = Fn4010(m, b+256, b+384, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[124]))) = bv
	if bv == 0 {
		goto a
	}
	ag = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	fr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[103])))
	fs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	bw = Fn4010(m, b+252, b+384, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127]))) = bw
	if bw == 0 {
		goto a
	}
	ah = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[29])))
	fw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[107])))
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[129])))
	bx = Fn4010(m, b+248, b+384, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[130]))) = bx
	if bx == 0 {
		goto a
	}
	ai = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	fB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[111])))
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	by = Fn4010(m, b+244, b+384, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133]))) = by
	if by == 0 {
		goto a
	}
	u = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	fI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	bz = Fn4010(m, b+240, b+384, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	fM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	fN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	bA = Fn4010(m, b+236, b+384, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[141]))) = bA
	if bA == 0 {
		goto a
	}
	ak = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[143])))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	bB = Fn4010(m, b+232, b+384, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145]))) = bB
	if bB == 0 {
		goto a
	}
	al = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	fW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[147])))
	fX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[108])))
	bC = Fn4010(m, b+228, b+384, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[148]))) = bC
	if bC == 0 {
		goto a
	}
	am = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
	f1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[111])))
	f2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	bD = Fn4010(m, b+224, b+384, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151]))) = bD
	if bD == 0 {
		goto a
	}
	v = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	f7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	f8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	bE = Fn4010(m, b+220, b+384, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154]))) = bE
	if bE == 0 {
		goto a
	}
	w = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	gd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	ge = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	bF = Fn4010(m, b+216, b+384, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157]))) = bF
	if bF == 0 {
		goto a
	}
	an = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[29])))
	gi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[159])))
	gj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	bG = Fn4010(m, b+212, b+384, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161]))) = bG
	if bG == 0 {
		goto a
	}
	ao = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	gn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[139])))
	gp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[163])))
	bH = Fn4010(m, b+208, b+384, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[164]))) = bH
	if bH == 0 {
		goto a
	}
	ap = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29])))
	gt = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	gu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
	bI = Fn4010(m, b+204, b+384, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[167]))) = bI
	if bI == 0 {
		goto a
	}
	aq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[29])))
	gy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[147])))
	gz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[169])))
	bJ = Fn4010(m, b+200, b+384, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[170]))) = bJ
	if bJ == 0 {
		goto a
	}
	ar = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	gD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111])))
	gE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[172])))
	bK = Fn4010(m, b+196, b+384, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[173]))) = bK
	if bK == 0 {
		goto a
	}
	x = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	gK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	bL = Fn4010(m, b+192, b+384, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177]))) = bL
	if bL == 0 {
		goto a
	}
	as = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[29])))
	gO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[179])))
	gP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	bM = Fn4010(m, b+188, b+384, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[181]))) = bM
	if bM == 0 {
		goto a
	}
	at = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[29])))
	gT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[139])))
	gU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[163])))
	bN = Fn4010(m, b+184, b+384, gS, gT, gU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[183]))) = bN
	if bN == 0 {
		goto a
	}
	au = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29])))
	gY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[143])))
	gZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[166])))
	bO = Fn4010(m, b+180, b+384, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[185]))) = bO
	if bO == 0 {
		goto a
	}
	av = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[29])))
	g3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[147])))
	g4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[187])))
	bP = Fn4010(m, b+176, b+384, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[188]))) = bP
	if bP == 0 {
		goto a
	}
	d = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	bQ = Fn4010(m, b+172, b+384, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194]))) = bQ
	if bQ == 0 {
		goto a
	}
	y = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	hh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197])))
	bR = Fn4010(m, b+168, b+384, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198]))) = bR
	if bR == 0 {
		goto a
	}
	aw = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
	hm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[111])))
	hn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[200])))
	bS = Fn4010(m, b+164, b+384, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[201]))) = bS
	if bS == 0 {
		goto a
	}
	e = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	bT = Fn4010(m, b+160, b+384, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = bT
	if bT == 0 {
		goto a
	}
	f = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	hC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	bU = Fn4010(m, b+156, b+384, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))) = bU
	if bU == 0 {
		goto a
	}
	ax = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[29])))
	hH = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[139])))
	hI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[140])))
	bV = Fn4010(m, b+152, b+384, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[211]))) = bV
	if bV == 0 {
		goto a
	}
	ay = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[29])))
	hM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
	hN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	bW = Fn4010(m, b+148, b+384, hL, hM, hN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[213]))) = bW
	if bW == 0 {
		goto a
	}
	az = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[29])))
	hR = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[215])))
	hS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[216])))
	bX = Fn4010(m, b+144, b+384, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217]))) = bX
	if bX == 0 {
		goto a
	}
	aA = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	hW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[203])))
	hX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[219])))
	bY = Fn4010(m, b+140, b+384, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[220]))) = bY
	if bY == 0 {
		goto a
	}
	aB = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[29])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[111])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[150])))
	bZ = Fn4010(m, b+136, b+384, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[222]))) = bZ
	if bZ == 0 {
		goto a
	}
	g = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	ia = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	b0 = Fn4010(m, b+132, b+384, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225]))) = b0
	if b0 == 0 {
		goto a
	}
	h = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	ii = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	ij = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	b1 = Fn4010(m, b+128, b+384, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228]))) = b1
	if b1 == 0 {
		goto a
	}
	aC = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29])))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[230])))
	io = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[231])))
	b2 = Fn4010(m, b+124, b+384, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[232]))) = b2
	if b2 == 0 {
		goto a
	}
	aD = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[29])))
	is = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[139])))
	it = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[234])))
	b3 = Fn4010(m, b+120, b+384, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[235]))) = b3
	if b3 == 0 {
		goto a
	}
	aE = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29])))
	ix = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[143])))
	iy = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[237])))
	b4 = Fn4010(m, b+116, b+384, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[238]))) = b4
	if b4 == 0 {
		goto a
	}
	aF = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
	iC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[215])))
	iD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	b5 = Fn4010(m, b+112, b+384, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[241]))) = b5
	if b5 == 0 {
		goto a
	}
	aG = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	iH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[203])))
	iI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[243])))
	b6 = Fn4010(m, b+108, b+384, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[244]))) = b6
	if b6 == 0 {
		goto a
	}
	aH = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[29])))
	iM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[111])))
	iN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[246])))
	b7 = Fn4010(m, b+104, b+384, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[247]))) = b7
	if b7 == 0 {
		goto a
	}
	z = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	iS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	iT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[250])))
	b8 = Fn4010(m, b+100, b+384, iR, iS, iT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251]))) = b8
	if b8 == 0 {
		goto a
	}
	aI = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[29])))
	iX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[248])))
	iY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[253])))
	b9 = Fn4010(m, b+96, b+384, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[254]))) = b9
	if b9 == 0 {
		goto a
	}
	A = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29])))
	i3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248])))
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	ca = Fn4010(m, b+92, b+384, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257]))) = ca
	if ca == 0 {
		goto a
	}
	aJ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[29])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[259])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[260])))
	cb = Fn4010(m, b+88, b+384, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[261]))) = cb
	if cb == 0 {
		goto a
	}
	aK = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29])))
	jd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[263])))
	je = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[264])))
	cc = Fn4010(m, b+84, b+384, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[265]))) = cc
	if cc == 0 {
		goto a
	}
	aL = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	ji = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[139])))
	jj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[267])))
	cd = Fn4010(m, b+80, b+384, jh, ji, jj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[268]))) = cd
	if cd == 0 {
		goto a
	}
	B = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	jo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	jp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	ce = Fn4010(m, b+76, b+384, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272]))) = ce
	if ce == 0 {
		goto a
	}
	aM = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[29])))
	jt = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[143])))
	ju = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[274])))
	cf = Fn4010(m, b+72, b+384, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[275]))) = cf
	if cf == 0 {
		goto a
	}
	C = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	jz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277])))
	jA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	cg = Fn4010(m, b+68, b+384, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[279]))) = cg
	if cg == 0 {
		goto a
	}
	aN = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[29])))
	jE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[111])))
	jF = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[281])))
	ch = Fn4010(m, b+64, b+384, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[282]))) = ch
	if ch == 0 {
		goto a
	}
	D = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	jK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	jL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[284])))
	ci = Fn4010(m, b+60, b+384, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[285]))) = ci
	if ci == 0 {
		goto a
	}
	E = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	jR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
	cj = Fn4010(m, b+56, b+384, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[288]))) = cj
	if cj == 0 {
		goto a
	}
	aO = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[29])))
	jV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[290])))
	jW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[291])))
	ck = Fn4010(m, b+52, b+384, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[292]))) = ck
	if ck == 0 {
		goto a
	}
	aP = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[29])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[248])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[294])))
	cl = Fn4010(m, b+48, b+384, jZ, j0, j1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[295]))) = cl
	if cl == 0 {
		goto a
	}
	F = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	j6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248])))
	j7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[297])))
	cm = Fn4010(m, b+44, b+384, j5, j6, j7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[298]))) = cm
	if cm == 0 {
		goto a
	}
	aQ = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29])))
	kb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[259])))
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[300])))
	cn = Fn4010(m, b+40, b+384, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[301]))) = cn
	if cn == 0 {
		goto a
	}
	aR = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[29])))
	kg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[263])))
	kh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[303])))
	co = Fn4010(m, b+36, b+384, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[304]))) = co
	if co == 0 {
		goto a
	}
	aS = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[29])))
	kl = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[139])))
	km = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[306])))
	cp = Fn4010(m, b+32, b+384, kk, kl, km, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[307]))) = cp
	if cp == 0 {
		goto a
	}
	G = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	kr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[270])))
	ks = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[309])))
	cq = Fn4010(m, b+28, b+384, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[310]))) = cq
	if cq == 0 {
		goto a
	}
	aT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[29])))
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[143])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	cr = Fn4010(m, b+24, b+384, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[313]))) = cr
	if cr == 0 {
		goto a
	}
	H = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	kC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[277])))
	kD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[315])))
	cs = Fn4010(m, b+20, b+384, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[316]))) = cs
	if cs == 0 {
		goto a
	}
	aU = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[29])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[111])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[318])))
	ct = Fn4010(m, b+16, b+384, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[319]))) = ct
	if ct == 0 {
		goto a
	}
	I = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	kN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
	kO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[322])))
	cu = Fn4010(m, b+12, b+384, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[323]))) = cu
	if cu == 0 {
		goto a
	}
	aV = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[325])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[326])))
	cv = Fn4010(m, b+8, b+384, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[327]))) = cv
	if cv == 0 {
		goto a
	}
	q = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kU
	k6 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k6
	kV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	kY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[329])))
	kZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[330])))
	cw = Fn4010(m, b+4, b+384, kX, kY, kZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[331]))) = cw
	if cw == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		aW = 0
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	aX = 0
	if cy == aX {
		cB = aX
		goto c
	}
	aW = aX
b:
	m.G0 = b + 400
	return aW
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aW = cB
	goto b
a:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		aW = aZ
		goto b
	}
	aY = -1
	cA = cz + aY
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		aW = aY
		goto b
	}
	cB = aY
	goto c
}
func Fn7018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6833(m, l0)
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
	Fn6970(m)
	a = m.M
	Fn6820(m, hh+84604, e, hh+1532)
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
	jQ = m.Env.PyErr_Format(m, jP, jN+30653, b)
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
	jA = Fn6993(m, P, y)
	a = m.M
	cD = jA
P:
	if cD == 0 {
		k = bk
		goto d
	}
v:
	cE = m.G1
	Fn6820(m, cE+84588, 366, cE+1532)
	a = m.M
	Fn6972(m, l1, b+56, b+48, b+44)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	jI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI
	jJ = m.G10
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	aQ = Fn6812(m, jK, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	bl = 368
	if aQ == cF {
		k = bl
		goto d
	}
	ga = 0
	jL = m.G5
	Fn6855(m, aQ, ga, ga, jL)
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
	jx = Fn6812(m, jw, bh, bi)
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
	jl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[333])))
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[334])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[335])))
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
	fy = Fn6969(m, l0, aO, b+60)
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
	jd = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[333])))
	cq = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[334])))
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
	cr = Fn6812(m, aM, fi, fj)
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
	hF = Fn6856(m, au, c5)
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
	m.Env.PyErr_SetString(m, ht, hr+79133)
	a = m.M
	d = cV
	goto a
bp:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cW
	cX = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[333])))
	bz = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[336])))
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
	bA = Fn6823(m, bz)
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[337])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[333])))
	bN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[338])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[333])))
	bC = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[339])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[333])))
	bI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[340])))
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
	bE = Fn6823(m, bC)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[333])))
	bL = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[340])))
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
	bK = Fn6823(m, bI)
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
	bM = Fn6823(m, bL)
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
	bO = Fn6823(m, bN)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[333])))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[334])))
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
	cb = Fn6812(m, aJ, er, es)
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
	Fn6794(m, a0)
	a = m.M
	Fn6794(m, aZ)
	a = m.M
	Fn6794(m, a1)
	a = m.M
	goto aq
bT:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iN
	iO = m.G10
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	ac = Fn6812(m, iP, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	Fn6794(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	eg = 393
	if ac == a6 {
		d = eg
		goto a
	}
	b9 = 0
	Fn6855(m, ac, b9, b9, b9)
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
	ic = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[333])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[339])))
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
	in = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[333])))
	bV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[340])))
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[334])))
	Y = Fn6811(m, it)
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
	Fn6794(m, b5)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	Fn6794(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	Fn6794(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	Fn6794(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn6794(m, b3)
	a = m.M
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = Fn6984(m, l1, iB)
	a = m.M
	if iC != 0 {
		goto cf
	}
	Fn6985(m, l1, a0, aZ, a1)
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
	aX = Fn6823(m, bQ)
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
	iH = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[333])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[340])))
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
	Z = Fn7019(m, iu)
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
	bX = Fn6823(m, bV)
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
	b0 = Fn6812(m, G, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	Fn6794(m, aF)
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
	Fn6820(m, b6+84588, 381, b6+1532)
	a = m.M
	Fn6972(m, l1, b+44, b+48, b+52)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	iD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iD
	iE = m.G10
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aG = Fn6812(m, iF, b+36, -2147483647)
	a = m.M
	Fn6794(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	if aG == a5 {
		goto E
	}
	d9 = 0
	iG = m.G5
	Fn6855(m, aG, d9, d9, iG)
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
	Fn6985(m, l1, a0, aZ, a1)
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
	b8 = Fn6823(m, b7)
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
	em = Fn6823(m, ca)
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
	ag = Fn6812(m, J, bd, bc)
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
	e1 = Fn6969(m, l0, ag, b+60)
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
	i9 = Fn6856(m, eQ, i8)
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
	fd = Fn6823(m, cq)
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
	ft = Fn6823(m, cs)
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
	Fn6843(m, l0+16)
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
	an = Fn6812(m, Q, bs, br)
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
	j6 = Fn6856(m, aS, gB)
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
	Fn6794(m, jX)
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
	jV = m.Env.PyErr_Format(m, jU, jS+30588, b+16)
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
	gt = Fn6969(m, l0, aR, b+60)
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
	gK = Fn6969(m, l0, an, b+60)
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
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[342])))
	t = Fn6811(m, kd)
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
	ap = Fn6812(m, aU, gY, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	Fn6794(m, cP)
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
	g4 = Fn6969(m, l0, ap, b+60)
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
	Fn6843(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	R = b
	goto e
}
func Fn9047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, c, bY, et, a7, a8, bZ, a9, b0, ba, eu, ev, b1, ew, b2, ex int32
	var b3, bb, ey, am, ez, eA, eB, an, b4, b5, ao, b6, bc, bd, b7, eC int32
	var b8, eD, b9, d, ca, eE, eF, be, eG, J, cb, eH, D, eI, cc, cd int32
	var ce, eJ, eK, eL, ap, cf, cg, ch, ci, cj, eM, eN, eO, bf, eP, K int32
	var bg, ck, eQ, eR, bh, eS, eT, h, cl, cm, eU, eV, cn, E, co, cp int32
	var cq, cr, eW, eX, eY, aq, cs, ct, g, cu, e, eZ, bi, cv, e0, e1 int32
	var L, cw, e2, bj, e3, N, cx, cy, e4, e5, e6, cz, o, e7, cA, e8 int32
	var cB, e9, fa, p, bk, bl, cC, cD, fb, fc, bm, bn, cE, cF, cG, cH int32
	var O, cI, F, cJ, cK, j, cL, cM, cN, cO, cP, fd, fe, cQ, cR, cS int32
	var ar, ff, cT, cU, fg, bo, as, at, au, cV, av, f, P, cW, aw, cX int32
	var b, v, k, w, q, x, l, y, fh, fi, cY, fj, bp, cZ, bq, c0 int32
	var c1, br, bs, c2, c3, fk, fl, fm, c4, c5, n, ax, c6, c7, c8, c9 int32
	var da, db, fn, fo, G, bt, dc, dd, de, fp, fq, fr, fs, ft, fu, fv int32
	var fw, df, dg, fx, H, i, dh, di, fy, Q, fz, dj, fA, fB, fC, fD int32
	var dk, fE, R, bu, dl, bv, dm, dn, do, dp, S, dq, bw, bx, by, fF int32
	var fG, bz, dr, fH, bA, fI, ds, r, fJ, fK, fL, fM, fN, ay, dt, du int32
	var fO, fP, fQ, dv, fR, fS, dw, fT, az, bB, aA, fU, fV, bC, fW, aB int32
	var dx, fX, aC, bD, aD, fY, dy, fZ, bE, f0, aE, dz, f1, dA, f2, aF int32
	var bF, aG, dB, f3, dC, f4, bG, f5, aH, dD, f6, aI, bH, aJ, dE, f7 int32
	var f8, bI, f9, aK, dF, s, ga, gb, gc, gd, ge, aL, dG, dH, u, dI int32
	var gf, gg, dJ, T, dK, dL, dM, dN, dO, dP, dQ, z, U, V, dR, dS int32
	var dT, bJ, t, aM, aN, aO, dU, aP, dV, gh, gi, dW, dX, dY, aQ, bK int32
	var bL, W, bM, bN, bO, bP, bQ, dZ, d0, X, Y, Z, aa, ab, ac, ad int32
	var ae, aR, aS, aT, aU, aV, aW, aX, aY, d1, d2, aZ, a0, a1, a2, a3 int32
	var A, B, a4, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bR, bS, bT int32
	var bU, bV, bW, bX, ed, af, C, ag, ah, ai, aj, ee, ef, eg, eh, ei int32
	var ej, ek, el, a5, em, en, a6, eo, ep, ak, al int32
	var gj, gk, gl, eq, er int64
	var gm, gn, gp, I float64
	_, _, _ = eB, eI, eL
	es = m.G0
	c = es - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	bY = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = et
	gj = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gj
	if l3 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto o
	}
	if a7 == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 67351
	eI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	cc = D + 6360
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cc
	if l2 < 1 {
		goto au
	}
	cd = 2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	if l2 < 1 {
		goto aw
	}
	ce = D + 30796
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, D+124823, c)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ap == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	ch = m.G1
	Fn8873(m, ch+67347, 355, ch+775)
	a = m.M
	ak = c
	al = 0
h:
	m.G0 = ak + 80
	return al
K:
	if ah == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ee {
		goto q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto r
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if a5 == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+76))
	if a6 == 0 {
		ak = C
		al = ai
		goto h
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eo {
		ak = C
		al = ai
		goto h
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep
	if ep != 0 {
		ak = C
		al = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ak = C
	al = ai
	goto h
v:
	ed = m.G1
	Fn8873(m, ed+67347, bW, ed+775)
	a = m.M
	af = bS
	C = bT
	ag = bU
	ah = bV
	ai = 0
	aj = bX
	goto K
L:
	bR = 0
	bS = bR
	bT = c
	bU = eb
	bV = bR
	bW = ec
	bX = bR
	goto v
M:
	eb = 0
	ec = 361
	goto L
N:
	ea = 0
	bS = ea
	bT = c
	bU = d7
	bV = d8
	bW = d9
	bX = ea
	goto v
i:
	if B == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d5 {
		goto x
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d6
	if d6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bS = a2
	bT = aZ
	bU = a0
	bV = a1
	bW = a3
	bX = a4
	goto v
O:
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		aZ = c
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		A = aW
		B = aX
		a4 = aY
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		aZ = c
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		A = aW
		B = aX
		a4 = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aZ = c
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	A = aW
	B = aX
	a4 = aY
	goto i
j:
	if X == 0 {
		aZ = c
		a0 = Y
		a1 = Z
		a2 = aa
		a3 = ab
		A = ac
		B = ad
		a4 = ae
		goto i
	}
	aR = X
	aS = Y
	aT = Z
	aU = aa
	aV = ab
	aW = ac
	aX = ad
	aY = ae
	goto O
y:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	X = bK
	Y = bM
	Z = bN
	aa = bO
	ab = bP
	ac = bQ
	ad = 0
	ae = bL
	goto j
d:
	cu = 0
	e = m.Env.PyList_New(m, cu)
	a = m.M
	if e != 0 {
		goto ay
	}
	d7 = cu
	d8 = g
	d9 = 366
	goto N
z:
	bh = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[345])))
	h = Fn8862(m, eT, bh, bh)
	a = m.M
	if h != 0 {
		goto az
	}
	eb = bh
	ec = 363
	goto L
Q:
	if 1073741823 < bg {
		goto R
	}
	ck = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	eQ = m.G5
	if K == eQ {
		goto z
	}
	g = 0
	goto d
aA:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto aB
	}
	eM = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cj, eN)
	a = m.M
	if eO == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bf = Fn8880(m, be)
	a = m.M
	if bf == 0 {
		goto M
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = bf
	bg = eP
	goto Q
aC:
	ci = cb + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	K = J
	bg = ci
	goto Q
k:
	ca = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[346])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[347])))
	eG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, eF, be, eG)
	a = m.M
	if J == 0 {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if cb < 1073741824 {
		goto aC
	}
	eH = m.G5
	if J == eH {
		goto z
	}
	g = 0
	goto d
H:
	switch l2 + -1 {
	case 0:
		bc = 0
		goto S
	case 1:
		goto aD
	default:
		goto ar
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b5
	if b5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
I:
	ba = 0
	eu = m.G1
	ev = Fn8992(m, l3, l1+l2<<2, c+56, ba, c+72, l2, a7, eu+67351, ba)
	a = m.M
	if ev < ba {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b1 != 0 {
		bb = b1
		goto aE
	}
	ew = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < b2 {
		goto aF
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = b2 + 1
aF:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b3
	bb = b3
aE:
	if l2 != 0 {
		d = bb
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ey != 0 {
		d = bb
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am + 67351
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am + 7330
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am + 125401
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, am+124823, c+32)
	a = m.M
	goto o
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a9
	goto I
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a8
	goto J
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bd
	if bc != 0 {
		d = bc
		goto k
	}
	eC = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < b8 {
		goto aJ
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = b8 + 1
aJ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b9
	d = b9
	goto k
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	bc = ao
	goto S
as:
	cc = D + 7330
	goto at
au:
	cd = 1
	goto av
aw:
	ce = D + 125401
	goto ax
R:
	eR = m.G5
	if K == eR {
		goto z
	}
	g = 0
	goto d
az:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cl + 1
aL:
	cm = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	cn = 0
	E = m.Env.PyObject_VectorcallMethod(m, eV, c+56, int32(-2147483646), cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if E == 0 {
		d7 = cn
		d8 = h
		d9 = 364
		goto N
	}
	cq = 0
	cr = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[346])))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[347])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, E)
	a = m.M
	if !(cq <= eY) {
		aq = 0
		bK = cq
		bL = aq
		W = E
		bM = aq
		bN = h
		bO = aq
		bP = 364
		bQ = aq
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		g = h
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = h
	goto d
ay:
	eZ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[350])))
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cv {
		L = bi
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cv + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[350])))
	L = e1
aM:
	cw = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[346])))
	bj = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[347])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bj, e3)
	a = m.M
	if N == 0 {
		goto aN
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		o = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cx + 1
	o = N
U:
	e7 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[351])))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cB == 0 {
		goto aO
	}
	e9 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, o, cA)
	a = m.M
	p = e9
aP:
	bk = 367
	if p != 0 {
		goto aQ
	}
	bl = 0
	X = L
	Y = bl
	Z = g
	aa = e
	ab = bk
	ac = bl
	ad = o
	ae = bl
	goto j
V:
	aQ = 0
	X = L
	Y = aQ
	Z = g
	aa = e
	ab = dY
	ac = aQ
	ad = aQ
	ae = aQ
	goto j
W:
	dY = 367
	goto V
aN:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aR
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cy, e5)
	a = m.M
	if e6 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	cz = Fn8880(m, bj)
	a = m.M
	if cz == 0 {
		goto W
	}
	o = cz
	goto U
aO:
	fa = m.Env.PyObject_GetAttr(m, o, cA)
	a = m.M
	p = fa
	goto aP
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fc = m.G43
	if fb == fc {
		goto aS
	}
	O = p
	cI = c + 60
	F = 0
	cJ = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	cK = 0
	j = Fn8871(m, O, cI, cJ, cK)
	a = m.M
	if F == cK {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if j == 0 {
		dY = bk
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fd = m.G20
	if cP == fd {
		goto aU
	}
	fe = m.G21
	if cP != fe {
		goto aV
	}
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cQ <= 1073741823 {
		goto aW
	}
	av = 0
	f = j
	P = 0
B:
	cW = 16
	aw = d + cW
	cX = 0
	v = L
	w = cX
	x = av
	y = cX
	b = v
	k = w
	q = x
	l = y
C:
	if P != 0 {
		goto aX
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G20
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fh != fi {
		goto aY
	}
	if cY <= q {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(fj+q<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cZ < 1073741824 {
		c1 = cZ
		br = bp
		goto Z
	}
	bs = bp
aa:
	n = bs
	ax = q + 1
aZ:
	if k == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c8 + 1
a0:
	if l == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn = m.G36
	fo = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[350])))
	if db != fn {
		goto a1
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt&1 == 0 {
		goto a2
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		i = G
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + 1
	i = G
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	fy = m.G5
	if d == fy {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = m.G35
	if Q != fz {
		goto a3
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = m.G35
	if dj != fA {
		goto a4
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	gp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(gn, gp) == 0 {
		goto a
	}
b:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if dM <= 1073741823 {
		goto a5
	}
	z = i
	U = n
	V = b
m:
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dR {
		goto ad
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dS
	if dS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
a6:
	af = e
	C = c
	ag = U
	ah = g
	ai = e
	aj = V
	goto K
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cE + 1
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cF {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cF + 1
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	O = bm
	cI = c + 56
	F = bn
	cJ = 2
	goto aT
af:
	if 1073741823 < bo {
		av = as
		f = at
		P = au
		goto B
	}
	cV = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		av = as
		f = at
		P = au
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = as
	f = at
	P = au
	goto B
aV:
	ar = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ar != 0 {
		goto a9
	}
	cU = 0
ba:
	bK = L
	bL = 0
	W = j
	bM = 0
	bN = g
	bO = e
	bP = 367
	bQ = cU
	goto y
aW:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	cS = 0
	bo = cR
	as = cS
	at = j
	au = cS
	goto af
bb:
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = fg
	as = -1
	at = ar
	au = cT
	goto af
a9:
	ff = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cT != 0 {
		goto bb
	}
	cU = ar
	goto ba
bc:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dU <= aP {
		goto ag
	}
	if aP <= dU>>1 {
		goto ag
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP + 1
	gh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gh+aP<<2))) = t
be:
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		v = i
		w = n
		x = ax
		y = b
		b = v
		k = w
		q = x
		l = y
		goto C
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		v = i
		w = n
		x = ax
		y = b
		b = v
		k = w
		q = x
		l = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	v = i
	w = n
	x = ax
	y = b
	b = v
	k = w
	q = x
	l = y
	goto C
n:
	aR = aM
	aS = n
	aT = g
	aU = e
	aV = aN
	aW = f
	aX = aO
	aY = b
	goto O
a:
	bJ = 0
	t = Fn9019(m, n, bJ, bJ)
	a = m.M
	if t != 0 {
		goto bc
	}
	aM = i
	aN = 370
	aO = bJ
	goto n
ah:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = dO
	U = dP
	V = dQ
	goto m
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c4 <= 1073741823 {
		goto bf
	}
	z = b
	U = k
	V = l
	goto m
aX:
	c2 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if c2 != 0 {
		n = c2
		ax = q
		goto aZ
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto l
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8895(m, c3, fl)
	a = m.M
	if fm != 0 {
		goto bg
	}
	X = b
	Y = k
	Z = g
	aa = e
	ab = bk
	ac = f
	ad = 0
	ae = l
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
	bs = br
	goto aa
aY:
	if cY <= q {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+cW+q<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c0 {
		bs = bq
		goto aa
	}
	c1 = c0
	br = bq
	goto Z
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bf:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 == 0 {
		dO = b
		dP = k
		dQ = l
		goto ah
	}
	z = b
	U = k
	V = l
	goto m
f:
	if H != 0 {
		i = H
		goto ab
	}
	aM = b
	aN = 367
	aO = 0
	goto n
bh:
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dd != 0 {
		goto bi
	}
	dg = df
bj:
	fx = m.Env.PyLong_FromLong(m, dg+1)
	a = m.M
	H = fx
	goto f
a1:
	fu = m.G35
	if db != fu {
		goto bk
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	fv = m.Env.PyFloat_FromDouble(m, base.F64_add(gm, float64(1)))
	a = m.M
	H = fv
	goto f
a2:
	dd = bt & 2
	de = int32(uint32(bt) >> 3)
	if de == 1 {
		goto bh
	}
	if de != 2 {
		goto bl
	}
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eq = gk<<30 | gl
	if dd != 0 {
		goto bm
	}
	er = eq
bn:
	fp = m.Env.PyLong_FromLongLong(m, er+1)
	a = m.M
	H = fp
	goto f
bl:
	fq = m.G36
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	H = ft
	goto f
bm:
	er = 0 - eq
	goto bn
bk:
	fw = m.Env.PyNumber_Add(m, b, G)
	a = m.M
	H = fw
	goto f
bi:
	dg = 0 - df
	goto bj
ai:
	if dL <= 0 {
		goto a
	}
	goto b
F:
	if T == 0 {
		goto a
	}
	if R&2 != 0 {
		goto bo
	}
	dK = T
bp:
	dL = dK
	goto ai
G:
	aM = i
	aN = 368
	aO = 0
	goto n
aj:
	if dJ == 0 {
		goto a
	}
	goto b
bq:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = gf - gg
	goto F
c:
	dI = 0
	if dI <= u {
		dJ = u
		goto aj
	}
	aM = i
	aN = 368
	aO = dI
	goto n
e:
	s = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if s == 0 {
		goto G
	}
	ga = m.G31
	if s == ga {
		goto ak
	}
	gb = m.G30
	if s == gb {
		goto ak
	}
	gc = m.G5
	if s != gc {
		goto br
	}
ak:
	gd = m.G31
	aL = base.B2i32(s == gd)
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		u = aL
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		u = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = aL
	goto c
a3:
	fD = m.G36
	if Q != fD {
		goto bt
	}
	if b == d {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G36
	if dk != fE {
		goto bu
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R != bu {
		goto bv
	}
	S = int32(uint32(R) >> 3)
bw:
	if S == 0 {
		goto a
	}
	if S == 1 {
		goto bq
	}
	dq = S << 2
	bw = S
	bx = d + 8 + dq
	by = b + dq + 8
bx:
	fF = *(*int32)(unsafe.Add(a, uint32(by)))
	fG = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = fF - fG
	if uint32(bw) < 2 {
		T = bz
		goto F
	}
	dr = -4
	if bz == 0 {
		bw = bw + -1
		bx = bx + dr
		by = by + dr
		goto bx
	}
	T = bz
	goto F
a4:
	fB = m.G36
	if dj != fB {
		goto e
	}
	fC = Fn8993(m, b, d)
	a = m.M
	u = fC
	goto c
bt:
	fO = m.G17
	if Q != fO {
		goto by
	}
	if b == d {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G17
	if fP != fQ {
		goto e
	}
	dv = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if dv != -1 {
		goto bz
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR != 0 {
		goto G
	}
bz:
	dJ = base.B2i32(0 < dv)
	goto aj
bu:
	fH = m.G35
	if dk != fH {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bA) {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_lt(I, base.F64_convert_i32_s(fI*(1-bA&3))) == 0 {
		goto a
	}
	goto b
bv:
	dl = 3
	bv = R & dl
	dm = bu & dl
	if !(uint32(bv) <= uint32(dm)) {
		goto a
	}
	if !(uint32(dm) <= uint32(bv)) {
		goto b
	}
	dn = 3
	do = int32(uint32(R) >> (uint(dn) % 32))
	dp = (do - int32(uint32(bu)>>(uint(dn)%32))) * (1 - bv)
	if dp != 0 {
		dL = dp
		goto ai
	}
	S = do
	goto bw
bA:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto bB
	}
	if base.F64_lt(I, float64(0)) == 0 {
		goto a
	}
	goto b
bB:
	ds = bA & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto bC
	}
	if 1 < uint32(ds) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto b
	}
bD:
	r = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if r == 0 {
		goto G
	}
	fJ = m.G31
	if r == fJ {
		goto al
	}
	fK = m.G30
	if r == fK {
		goto al
	}
	fL = m.G5
	if r != fL {
		goto bE
	}
al:
	fM = m.G31
	ay = base.B2i32(r == fM)
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		u = ay
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		u = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = ay
	goto c
bC:
	if ds == 0 {
		goto b
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bD
bE:
	fN = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ay = fN
	goto bF
by:
	fS = m.G37
	if Q != fS {
		goto bG
	}
	if b == d {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G37
	if dw != fT {
		goto bH
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az < bB {
		goto bI
	}
	aA = bB
bJ:
	if aA != 0 {
		goto bK
	}
	if az == 0 {
		goto a
	}
	goto b
bG:
	f1 = m.G38
	if Q != f1 {
		goto e
	}
	if b == d {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G38
	if dA != f2 {
		goto bL
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF < bF {
		goto bM
	}
	aG = bF
bN:
	if aG != 0 {
		goto bO
	}
	if aF == 0 {
		goto a
	}
	goto b
bH:
	fX = m.G38
	if dw != fX {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC < bD {
		goto bP
	}
	aD = bD
bQ:
	if aD != 0 {
		goto bR
	}
	if aC == 0 {
		goto a
	}
	goto b
bK:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bC = fU - fV
	if aA < 2 {
		aB = bC
		goto am
	}
	if bC != 0 {
		aB = bC
		goto am
	}
	fW = m.Env.Memcmp(m, b+16, aw, aA)
	a = m.M
	aB = fW
am:
	if aB != 0 {
		goto bS
	}
	dx = az - bB
bT:
	if dx <= 0 {
		goto a
	}
	goto b
bI:
	aA = az
	goto bJ
bS:
	dx = aB
	goto bT
bR:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	bE = fY - fZ
	if aD < 2 {
		aE = bE
		goto an
	}
	if bE != 0 {
		aE = bE
		goto an
	}
	f0 = m.Env.Memcmp(m, b+16, dy, aD)
	a = m.M
	aE = f0
an:
	if aE != 0 {
		goto bU
	}
	dz = aC - bD
bV:
	if dz <= 0 {
		goto a
	}
	goto b
bP:
	aD = aC
	goto bQ
bU:
	dz = aE
	goto bV
bL:
	f6 = m.G37
	if dA != f6 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI < bH {
		goto bW
	}
	aJ = bH
bX:
	if aJ != 0 {
		goto bY
	}
	if aI == 0 {
		goto a
	}
	goto b
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	bG = f3 - f4
	if aG < 2 {
		aH = bG
		goto ao
	}
	if bG != 0 {
		aH = bG
		goto ao
	}
	f5 = m.Env.Memcmp(m, dB, dC, aG)
	a = m.M
	aH = f5
ao:
	if aH != 0 {
		goto bZ
	}
	dD = aF - bF
b0:
	if dD <= 0 {
		goto a
	}
	goto b
bM:
	aG = aF
	goto bN
bZ:
	dD = aH
	goto b0
bY:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bI = f7 - f8
	if aJ < 2 {
		aK = bI
		goto ap
	}
	if bI != 0 {
		aK = bI
		goto ap
	}
	f9 = m.Env.Memcmp(m, dE, aw, aJ)
	a = m.M
	aK = f9
ap:
	if aK != 0 {
		goto b1
	}
	dF = aI - bH
b2:
	if dF <= 0 {
		goto a
	}
	goto b
bW:
	aJ = aI
	goto bX
b1:
	dF = aK
	goto b2
br:
	ge = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aL = ge
	goto bs
bo:
	dK = 0 - T
	goto bp
a5:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		z = i
		U = n
		V = b
		goto m
	}
	dO = i
	dP = n
	dQ = b
	goto ah
ag:
	gi = m.Env.PyList_Append(m, e, t)
	a = m.M
	if gi != -1 {
		goto be
	}
	bK = i
	bL = b
	W = t
	bM = n
	bN = g
	bO = e
	bP = 370
	bQ = f
	goto y
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, hd, c, he, bc, bB, cr, hf, hg, bC, cs, bD, bE, bF, bG, ct int32
	var bH, cu, bI, hh, cv, cw, cx, bJ, cy, bK, cz, cA, hi, aC, cB, cC int32
	var cD, cE, cF, cG, cH, cI, bd, cJ, be, hj, hk, hl, b, aD, hm, hn int32
	var d, cK, cL, ho, aE, hp, cM, bL, hq, hr, hs, ht, cN, v, hu, hv int32
	var hw, hx, hy, bM, cO, cP, bf, cQ, e, cR, bN, hz, cS, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, bg, hL, aF, hM, hN, bO, hO, hP int32
	var hQ, hR, cT, w, hS, hT, hU, hV, hW, bP, cU, cV, bh, cW, cX, bQ int32
	var hX, cY, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, bi, cZ, h9 int32
	var aG, ia, ib, bR, ic, id, ie, ig, c0, x, ih, ii, ij, ik, il, bS int32
	var c1, c2, bj, c3, c4, im, bT, in, aH, c5, c6, io, ip, iq, c7, y int32
	var ir, c8, is, c9, it, iu, i, bU, da, db, iv, aI, iw, ix, bV, iy int32
	var iz, iA, z, iB, iC, iD, iE, iF, bW, dc, dd, de, iG, aJ, df, dg int32
	var dh, bX, iH, di, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bk int32
	var dj, iT, aK, iU, iV, bY, iW, iX, iY, iZ, dk, A, i0, i1, i2, i3 int32
	var i4, bZ, dl, dm, bl, dn, do, i5, b0, i6, aL, dp, dq, i7, i8, i9 int32
	var dr, B, ja, ds, jb, dt, jc, jd, j, b1, du, dv, dw, je, aM, jf int32
	var jg, b2, jh, ji, jj, C, jk, jl, jm, jn, jo, b3, dx, dy, dz, jp int32
	var aN, dA, dB, dC, b4, jq, dD, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, bm, dE, dF, dG, jC, b5, jD, aO, dH, dI, jE, jF, jG, dJ int32
	var J, jH, dK, bn, jI, jJ, jK, dL, k, dM, dN, jL, dO, bo, jM, jN int32
	var jO, dP, t, b6, jP, jQ, dQ, jR, jS, b7, dR, dS, dT, dU, dV, dW int32
	var dX, b8, jT, s, bp, dY, dZ, jU, d0, d1, d2, b9, as, aP, aQ, ca int32
	var d3, jV, d4, d5, d6, jW, d7, d8, d9, ea, eb, ec, jX, jY, u, ed int32
	var ee, ef, eg, eh, jZ, j0, j1, ei, ej, ek, j2, el, aR, at, em, en int32
	var eo, j3, j4, j5, j6, j7, j8, j9, ka, ep, eq, er, es, et, eu, R int32
	var ev, kb, kc, au, ew, ex, ey, kd, S, ez, ke, kf, bq, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, cb, eL, kg, kh, K, ki, eM, kj int32
	var eN, kk, kl, aS, eO, eP, eQ, eR, eS, T, eT, km, kn, av, eU, eV int32
	var eW, ko, U, eX, kp, kq, br, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, kr, cc, ks, aT, fa, fb, kt, ku, kv, fc, D, kw, fd int32
	var kx, fe, ky, kz, aU, ff, fg, fh, fi, fj, fk, fl, V, fm, kA, kB int32
	var aw, fn, fo, fp, kC, W, fq, kD, kE, bs, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, kF, cd, kG, aV, fD, fE, kH, kI, kJ, fF int32
	var E, kK, fG, kL, fH, kM, kN, l, ce, cf, fI, fJ, kO, aW, kP, kQ int32
	var cg, kR, kS, kT, F, kU, kV, kW, kX, kY, ch, fK, fL, fM, kZ, aX int32
	var fN, fO, k0, fP, k1, ci, k2, aY, fQ, fR, k3, k4, k5, fS, G, k6 int32
	var fT, k7, fU, k8, k9, aZ, fV, fW, fX, fY, la, cj, lb, a0, fZ, f0 int32
	var lc, ld, le, f1, H, lf, f2, lg, f3, lh, li, a1, f4, f5, f6, f7 int32
	var bt, bu, bv, f8, f9, ga, gb, a2, a3, gc, gd, ge, X, ck, lj, lk int32
	var ax, gf, gg, gh, gi, ll, Y, gj, lm, ln, bw, gk, gl, gm, gn, gp int32
	var gq, gr, cl, cm, cn, co, gs, gt, gu, lo, cp, lp, a4, gv, gw, lq int32
	var lr, ls, gx, I, lt, gy, lu, gz, lv, lw, a5, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, n, o, p, q, r, bx, gJ, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, ay, gK, gL, gM, gN, L, N, O, P int32
	var gO, gP, gQ, gR, gS, gT, al, am, an, az, aA, aB, gU, gV, a6, a7 int32
	var a8, a9, gW, gX, gY, gZ, g0, g1, ao, ap, aq, g2, g3, g4, f, g int32
	var h, g5, g6, Q, ar, by, g7, g8, bz, lx, ly, lz, g9, lA, lB, lC int32
	var bA, ha, hb, hc, ba, bb int32
	var lD int64
	_, _, _, _ = hl, j7, lz, lC
	cq = 0
	hd = m.G0
	c = hd - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cq
	he = m.G1
	lD = *(*int64)(unsafe.Add(a, uint32(he)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = lD
	if l3 == cq {
		goto L
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto g
	}
	if bc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be + 106283
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = be + 125401
	hj = m.G10
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, be+124823, c+16)
	a = m.M
j:
	hc = m.G1
	Fn9098(m, hc+106210, 51, hc+2977)
	a = m.M
	ba = c
	bb = 0
k:
	m.G0 = ba + 128
	return bb
g:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bA == 0 {
		goto j
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ha {
		goto j
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hb
	if hb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bG
	g9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g9 + 106283
	lA = m.G10
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, g9+125357, c+80)
	a = m.M
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bz + 106283
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bz + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bz + 125401
	lx = m.G10
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_Format(m, ly, bz+124823, c+48)
	a = m.M
	goto g
l:
	aD = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[353])))
	d = Fn9092(m, hn, aD, aD, aD, aD)
	a = m.M
	if d != 0 {
		goto br
	}
	cK = m.G1
	Fn9098(m, cK+106210, 52, cK+2977)
	a = m.M
	Q = c
	ar = aD
z:
	by = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	if by == 0 {
		ba = Q
		bb = ar
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g7 {
		ba = Q
		bb = ar
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g8
	if g8 != 0 {
		ba = Q
		bb = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	ba = Q
	bb = ar
	goto k
L:
	if l2 != 1 {
		goto bp
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bd
	b = bd
	goto l
M:
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if hg&4 == 0 {
		goto bt
	}
	bC = l2 << 2
	cs = l1 + bC
	bD = c + 112 + bC
	bE = 0
bu:
	bF = bE << 2
	bG = *(*int32)(unsafe.Add(a, uint32(l3+16+bF)))
	ct = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ct == 0 {
		goto bv
	}
	bH = bD + 4
	cu = ct
	bI = c + 100 + bC
bw:
	hh = *(*int32)(unsafe.Add(a, uint32(cu)))
	if hh == bG {
		goto bx
	}
	cv = 4
	cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if cw != 0 {
		bH = bH + cv
		cu = cw
		bI = bI + cv
		goto bw
	}
bv:
	cx = Fn9138(m, bG, c+112, bD, c+104)
	a = m.M
	if cx != 1 {
		goto by
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(cs+bF)))
	cy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cy {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cy + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bJ
bA:
	cA = bE + 1
	if cA != bc {
		bE = cA
		goto bu
	}
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if 0 < l2 {
		b = aC
		goto l
	}
	cB = (1 - l2) & 7
	if cB == 0 {
		cG = l2
		goto bC
	}
	cC = l2
	cD = cB
bD:
	if aC == 0 {
		goto N
	}
	cE = cC + 1
	cF = cD + -1
	if cF != 0 {
		cC = cE
		cD = cF
		goto bD
	}
	cG = cE
bC:
	if uint32(l2+6) < 7 {
		b = aC
		goto l
	}
	cH = cG + -1
bE:
	if aC == 0 {
		goto N
	}
	cI = cH + 8
	if cI != 0 {
		cH = cI
		goto bE
	}
	b = aC
	goto l
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cr + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bB
	goto M
by:
	if cx != -1 {
		goto bq
	}
	goto g
bt:
	hi = Fn9139(m, l3, c+112, c+100, l2, bc)
	a = m.M
	if hi < 0 {
		goto g
	}
	goto bB
bx:
	bK = *(*int32)(unsafe.Add(a, uint32(cs+bF)))
	cz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cz + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	goto bA
br:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cL + 1
bH:
	ho = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[354])))
	hp = m.G5
	if aE != hp {
		goto bI
	}
	cM = m.G5
	if b != cM {
		goto m
	}
	e = cM
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
bK:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hz = m.G17
	if bN != hz {
		goto bL
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		X = e
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
	X = e
O:
	ck = 56
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[355])))
	ax = m.Env.PyUnicode_Concat(m, lk, X)
	a = m.M
	if ax != 0 {
		goto bM
	}
	gf = 0
	ag = gf
	ah = ck
	ai = X
	aj = d
	ak = gf
	ay = e
A:
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gK {
		goto P
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gL
	if gL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	if ak == 0 {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gM {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gN
	if gN != 0 {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = ag
	N = ah
	O = ai
	P = aj
n:
	if P == 0 {
		al = L
		am = N
		an = O
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gO {
		al = L
		am = N
		an = O
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gP
	if gP != 0 {
		al = L
		am = N
		an = O
		goto h
	}
	gQ = L
	gR = N
	gS = O
	gT = P
bN:
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	al = gQ
	am = gR
	an = gS
h:
	if an == 0 {
		a6 = al
		a7 = am
		goto B
	}
	az = al
	aA = am
	aB = an
C:
	gU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gU {
		a6 = az
		a7 = aA
		goto B
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gV
	if gV != 0 {
		a6 = az
		a7 = aA
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	a6 = az
	a7 = aA
B:
	if a6 == 0 {
		ao = c
		ap = a7
		aq = d
		goto d
	}
	a8 = a6
	a9 = a7
Q:
	gW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gW {
		ao = c
		ap = a9
		aq = d
		goto d
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gX
	if gX != 0 {
		ao = c
		ap = a9
		aq = d
		goto d
	}
	gY = a8
	gZ = c
	g0 = a9
	g1 = d
bO:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	ao = gZ
	ap = g0
	aq = g1
d:
	g2 = m.G1
	Fn9098(m, g2+106210, ap, g2+2977)
	a = m.M
	g3 = ao
	g4 = aq
bP:
	f = g3
	g = g4
	h = 0
a:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		Q = f
		ar = h
		goto z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		Q = f
		ar = h
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Q = f
	ar = h
	goto z
e:
	if b == 0 {
		L = ac
		N = ad
		O = ae
		P = af
		goto n
	}
	ag = ac
	ah = ad
	ai = ae
	aj = af
	ak = 0
	ay = b
	goto A
c:
	ac = Z
	ad = aa
	ae = ab
	af = 0
	goto e
o:
	gJ = 0
	Z = gJ
	aa = bx
	ab = gJ
	goto c
b:
	ag = n
	ah = o
	ai = 0
	aj = p
	ak = q
	ay = r
	goto A
R:
	gI = 0
	n = gI
	o = gF
	p = gI
	q = gG
	r = gH
	goto b
bQ:
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto S
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
S:
	gu = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[356])))
	cp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[357])))
	lp = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cp, lp)
	a = m.M
	if a4 == 0 {
		goto bR
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gv {
		I = a4
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gv + 1
	I = a4
T:
	lt = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[358])))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gz == 0 {
		goto bS
	}
	lv = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	a5 = lv
bT:
	if a5 != 0 {
		goto bU
	}
	gA = 0
	n = gA
	o = 57
	p = gA
	q = I
	r = e
	goto b
D:
	n = cl
	o = cm
	p = cn
	q = 0
	r = co
	goto b
U:
	n = 0
	o = gc
	p = d
	q = gd
	r = ge
	goto b
bV:
	hL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[359])))
	hM = m.G5
	if aF != hM {
		goto bW
	}
	hN = m.G5
	if b != hN {
		goto p
	}
E:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bX:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hX = m.G17
	if bQ != hX {
		goto bY
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cY {
		V = b
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 1
	V = b
V:
	fm = 59
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[355])))
	aw = m.Env.PyUnicode_Concat(m, kB, V)
	a = m.M
	if aw != 0 {
		goto bZ
	}
	n = V
	o = fm
	p = 0
	q = d
	r = b
	goto b
F:
	e = b
	goto bJ
W:
	if cQ == 0 {
		goto bV
	}
	goto F
m:
	cN = 55
	v = m.Env.PyObject_RichCompare(m, b, aE, int32(2))
	a = m.M
	if v == 0 {
		bx = cN
		goto o
	}
	hu = m.G31
	if v == hu {
		goto X
	}
	hv = m.G30
	if v == hv {
		goto X
	}
	hw = m.G5
	if v != hw {
		goto b0
	}
X:
	hx = m.G31
	bM = base.B2i32(v == hx)
b1:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	bf = 0
	if bM < bf {
		ac = bf
		ad = cN
		ae = bf
		af = bf
		goto e
	}
	cQ = bM
	goto W
bI:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hq = m.G35
	if bL == hq {
		goto m
	}
	hr = m.G36
	if bL != hr {
		goto b2
	}
	if b == aE {
		goto F
	}
	goto m
b2:
	hs = m.G17
	if bL != hs {
		goto m
	}
	if b == aE {
		goto F
	}
	ht = m.Env.PyUnicode_Equal(m, b, aE)
	a = m.M
	cQ = base.B2i32(ht != 0)
	goto W
b0:
	hy = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bM = hy
	goto b1
bL:
	hA = m.G36
	if bN != hA {
		goto b3
	}
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+44))
	hD = m.T0[hC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bg = hD
Z:
	if bg != 0 {
		X = bg
		goto O
	}
	gc = 56
	gd = 0
	ge = e
	goto U
b3:
	hE = m.G35
	if bN == hE {
		hF = m.G35
		hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
		hH = m.T0[hG].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bg = hH
		goto Z
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[360])))
	hK = m.Env.PyObject_Format(m, e, hJ)
	a = m.M
	bg = hK
	goto Z
i:
	gF = a2
	gG = a3
	gH = b
	goto R
aa:
	a2 = 60
	a3 = 0
	goto i
ab:
	n = f9
	o = ga
	p = 0
	q = gb
	r = b
	goto b
ac:
	a2 = 61
	a3 = 0
	goto i
ad:
	a2 = 62
	a3 = 0
	goto i
q:
	f8 = 0
	ag = f8
	ah = bt
	ai = bu
	aj = f8
	ak = bv
	ay = b
	goto A
b4:
	h9 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[361])))
	ia = m.G5
	if aG != ia {
		goto b5
	}
	ib = m.G5
	if b != ib {
		goto r
	}
G:
	c4 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[356])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[362])))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, im, bT, in)
	a = m.M
	if aH == 0 {
		goto b6
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c5 {
		y = aH
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c5 + 1
	y = aH
ae:
	ir = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[363])))
	is = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if c9 == 0 {
		goto b7
	}
	it = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, y, c8)
	a = m.M
	i = it
b8:
	bU = 64
	if i != 0 {
		goto b9
	}
	Z = y
	aa = bU
	ab = 0
	goto c
af:
	if cW == 0 {
		goto b4
	}
	goto E
p:
	cT = 58
	w = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if w == 0 {
		bx = cT
		goto o
	}
	hS = m.G31
	if w == hS {
		goto ag
	}
	hT = m.G30
	if w == hT {
		goto ag
	}
	hU = m.G5
	if w != hU {
		goto ca
	}
ag:
	hV = m.G31
	bP = base.B2i32(w == hV)
cb:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bh = 0
	if bP < bh {
		ac = bh
		ad = cT
		ae = bh
		af = bh
		goto e
	}
	cW = bP
	goto af
bW:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = m.G35
	if bO == hO {
		goto p
	}
	hP = m.G36
	if bO != hP {
		goto cc
	}
	if b == aF {
		goto E
	}
	goto p
cc:
	hQ = m.G17
	if bO != hQ {
		goto p
	}
	if b == aF {
		goto E
	}
	hR = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	cW = base.B2i32(hR != 0)
	goto af
ca:
	hW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bP = hW
	goto cb
bY:
	hY = m.G36
	if bQ != hY {
		goto cd
	}
	hZ = m.G36
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bi = h1
ai:
	if bi != 0 {
		V = bi
		goto V
	}
	cZ = 0
	n = cZ
	o = 59
	p = cZ
	q = d
	r = b
	goto b
cd:
	h2 = m.G35
	if bQ == h2 {
		h3 = m.G35
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bi = h5
		goto ai
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[360])))
	h8 = m.Env.PyObject_Format(m, b, h7)
	a = m.M
	bi = h8
	goto ai
aj:
	fl = 0
	Z = fl
	aa = 64
	ab = fl
	goto c
ak:
	Z = 0
	aa = fj
	ab = fk
	goto c
H:
	eT = 65
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[355])))
	av = m.Env.PyUnicode_Concat(m, kn, T)
	a = m.M
	if av != 0 {
		goto ce
	}
	n = d
	o = eT
	p = T
	q = 0
	r = b
	goto b
al:
	eS = 0
	Z = eS
	aa = 69
	ab = eS
	goto c
I:
	ev = 70
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[355])))
	au = m.Env.PyUnicode_Concat(m, kc, R)
	a = m.M
	if au != 0 {
		goto cf
	}
	n = 0
	o = ev
	p = d
	q = R
	r = b
	goto b
J:
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	dG = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[356])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[364])))
	jD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jC, b5, jD)
	a = m.M
	if aO == 0 {
		goto cg
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		J = aO
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH + 1
	J = aO
an:
	jH = m.G1
	dK = 74
	bn = m.Env.PyObject_Repr(m, J)
	a = m.M
	if bn != 0 {
		goto ch
	}
	az = 0
	aA = dK
	aB = J
	goto C
ci:
	iT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[365])))
	iU = m.G5
	if aK != iU {
		goto cj
	}
	iV = m.G5
	if b != iV {
		goto s
	}
K:
	do = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[356])))
	b0 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[362])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i5, b0, i6)
	a = m.M
	if aL == 0 {
		goto ck
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		B = aL
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp + 1
	B = aL
ao:
	ja = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[363])))
	jb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dt == 0 {
		goto cl
	}
	jc = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, B, ds)
	a = m.M
	j = jc
cm:
	b1 = 69
	if j != 0 {
		goto cn
	}
	du = 0
	ac = du
	ad = b1
	ae = du
	af = B
	goto e
ap:
	if c3 == 0 {
		goto ci
	}
	goto G
r:
	c0 = 63
	x = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if x == 0 {
		bx = c0
		goto o
	}
	ih = m.G31
	if x == ih {
		goto aq
	}
	ii = m.G30
	if x == ii {
		goto aq
	}
	ij = m.G5
	if x != ij {
		goto co
	}
aq:
	ik = m.G31
	bS = base.B2i32(x == ik)
cp:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto ar
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	bj = 0
	if bS < bj {
		ac = bj
		ad = c0
		ae = bj
		af = bj
		goto e
	}
	c3 = bS
	goto ap
b5:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ic = m.G35
	if bR == ic {
		goto r
	}
	id = m.G36
	if bR != id {
		goto cq
	}
	if b == aG {
		goto G
	}
	goto r
cq:
	ie = m.G17
	if bR != ie {
		goto r
	}
	if b == aG {
		goto G
	}
	ig = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	c3 = base.B2i32(ig != 0)
	goto ap
co:
	il = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bS = il
	goto cp
b6:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto cr
	}
	io = m.G11
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, c6, ip)
	a = m.M
	if iq == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	c7 = Fn9099(m, bT)
	a = m.M
	if c7 == 0 {
		goto aj
	}
	y = c7
	goto ae
b7:
	iu = m.Env.PyObject_GetAttr(m, y, c8)
	a = m.M
	i = iu
	goto b8
b9:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	iv = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[366])))
	iw = m.G5
	if aI != iw {
		goto cs
	}
	ix = m.G5
	if i != ix {
		goto t
	}
	aJ = 1
u:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if aJ == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
ct:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = m.G17
	if bX != iH {
		goto cu
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < di {
		T = b
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = di + 1
	T = b
	goto H
cv:
	iG = m.Env.PyUnicode_Equal(m, i, aI)
	a = m.M
	aJ = base.B2i32(iG != 0)
	goto u
t:
	z = m.Env.PyObject_RichCompare(m, i, aI, int32(2))
	a = m.M
	if z == 0 {
		fj = bU
		fk = i
		goto ak
	}
	iB = m.G31
	if z == iB {
		goto au
	}
	iC = m.G30
	if z == iC {
		goto au
	}
	iD = m.G5
	if z != iD {
		goto cw
	}
au:
	iE = m.G31
	bW = base.B2i32(z == iE)
cx:
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto av
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	de = 0
	if bW < de {
		Z = de
		aa = bU
		ab = i
		goto c
	}
	aJ = bW
	goto u
cs:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iy = m.G35
	if bV == iy {
		goto t
	}
	iz = m.G36
	if bV != iz {
		goto cy
	}
	if i != aI {
		goto t
	}
	aJ = 1
	goto u
cy:
	iA = m.G17
	if bV != iA {
		goto t
	}
	if i != aI {
		goto cv
	}
	aJ = 1
	goto u
cw:
	iF = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bW = iF
	goto cx
cu:
	iI = m.G36
	if bX != iI {
		goto cz
	}
	iJ = m.G36
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	iL = m.T0[iK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bk = iL
aw:
	if bk != 0 {
		T = bk
		goto H
	}
	dj = 0
	n = d
	o = 65
	p = dj
	q = dj
	r = b
	goto b
cz:
	iM = m.G35
	if bX == iM {
		iN = m.G35
		iO = *(*int32)(unsafe.Add(a, uint32(iN)+44))
		iP = m.T0[iO].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bk = iP
		goto aw
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[360])))
	iS = m.Env.PyObject_Format(m, b, iR)
	a = m.M
	bk = iS
	goto aw
ax:
	if dn == 0 {
		goto J
	}
	goto K
s:
	dk = 68
	A = m.Env.PyObject_RichCompare(m, b, aK, int32(2))
	a = m.M
	if A == 0 {
		bx = dk
		goto o
	}
	i0 = m.G31
	if A == i0 {
		goto ay
	}
	i1 = m.G30
	if A == i1 {
		goto ay
	}
	i2 = m.G5
	if A != i2 {
		goto cA
	}
ay:
	i3 = m.G31
	bZ = base.B2i32(A == i3)
cB:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	bl = 0
	if bZ < bl {
		ac = bl
		ad = dk
		ae = bl
		af = bl
		goto e
	}
	dn = bZ
	goto ax
cj:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G35
	if bY == iW {
		goto s
	}
	iX = m.G36
	if bY != iX {
		goto cC
	}
	if b == aK {
		goto K
	}
	goto s
cC:
	iY = m.G17
	if bY != iY {
		goto s
	}
	if b == aK {
		goto K
	}
	iZ = m.Env.PyUnicode_Equal(m, b, aK)
	a = m.M
	dn = base.B2i32(iZ != 0)
	goto ax
cA:
	i4 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bZ = i4
	goto cB
ck:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto cD
	}
	i7 = m.G11
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dq, i8)
	a = m.M
	if i9 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	dr = Fn9099(m, b0)
	a = m.M
	if dr == 0 {
		goto al
	}
	B = dr
	goto ao
cl:
	jd = m.Env.PyObject_GetAttr(m, B, ds)
	a = m.M
	j = jd
	goto cm
cn:
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dv {
		goto aA
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dw
	if dw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	je = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[366])))
	jf = m.G5
	if aM != jf {
		goto cE
	}
	jg = m.G5
	if j != jg {
		goto v
	}
	aN = 1
w:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	if aN == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
cF:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G17
	if b4 != jq {
		goto cG
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dD {
		R = b
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dD + 1
	R = b
	goto I
cH:
	jp = m.Env.PyUnicode_Equal(m, j, aM)
	a = m.M
	aN = base.B2i32(jp != 0)
	goto w
v:
	C = m.Env.PyObject_RichCompare(m, j, aM, int32(2))
	a = m.M
	if C == 0 {
		fj = b1
		fk = j
		goto ak
	}
	jk = m.G31
	if C == jk {
		goto aC
	}
	jl = m.G30
	if C == jl {
		goto aC
	}
	jm = m.G5
	if C != jm {
		goto cI
	}
aC:
	jn = m.G31
	b3 = base.B2i32(C == jn)
cJ:
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dx {
		goto aD
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dy
	if dy != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	dz = 0
	if b3 < dz {
		Z = dz
		aa = b1
		ab = j
		goto c
	}
	aN = b3
	goto w
cE:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jh = m.G35
	if b2 == jh {
		goto v
	}
	ji = m.G36
	if b2 != ji {
		goto cK
	}
	if j != aM {
		goto v
	}
	aN = 1
	goto w
cK:
	jj = m.G17
	if b2 != jj {
		goto v
	}
	if j != aM {
		goto cH
	}
	aN = 1
	goto w
cI:
	jo = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	b3 = jo
	goto cJ
cG:
	jr = m.G36
	if b4 != jr {
		goto cL
	}
	js = m.G36
	jt = *(*int32)(unsafe.Add(a, uint32(js)+44))
	ju = m.T0[jt].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bm = ju
aE:
	if bm != 0 {
		R = bm
		goto I
	}
	gc = 70
	gd = 0
	ge = b
	goto U
cL:
	jv = m.G35
	if b4 == jv {
		jw = m.G35
		jx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
		jy = m.T0[jx].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bm = jy
		goto aE
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[360])))
	jB = m.Env.PyObject_Format(m, b, jA)
	a = m.M
	bm = jB
	goto aE
aF:
	eu = m.G1
	Fn9098(m, eu+106210, 74, eu+2977)
	a = m.M
	g3 = c
	g4 = d
	goto bP
cg:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cM
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, dI, jF)
	a = m.M
	if jG == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	dJ = Fn9099(m, b5)
	a = m.M
	if dJ == 0 {
		goto aF
	}
	J = dJ
	goto an
ch:
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[360])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jK = m.G17
	if jJ == jK {
		k = bn
		goto aG
	}
	dL = Fn9140(m, bn, jI)
	a = m.M
	if dL != 0 {
		k = dL
		goto aG
	}
	az = 0
	aA = dK
	aB = J
	goto C
aG:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto aH
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	jL = m.G1
	dO = 74
	bo = m.Env.PyObject_Repr(m, b)
	a = m.M
	if bo == 0 {
		a8 = k
		a9 = dO
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[360])))
	jN = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jO = m.G17
	if jN == jO {
		t = bo
		goto cN
	}
	dP = Fn9140(m, bo, jM)
	a = m.M
	if dP == 0 {
		a8 = k
		a9 = dO
		goto Q
	}
	t = dP
cN:
	b6 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = t
	jR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = 25
	dR = jR + jS + b7
	dS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dT = 31
	dU = 2
	dV = 7
	dW = dS<<(uint(b7)%32)>>(uint(dT)%32) + int32(uint32(dS)>>(uint(dU)%32))&dV | (dQ<<(uint(b7)%32)>>(uint(dT)%32) + int32(uint32(dQ)>>(uint(dU)%32))&dV)
	dX = 4
	if dW < dX {
		goto cO
	}
	b8 = dX
cP:
	jT = *(*int32)(unsafe.Add(a, uint32(b6+454400+b8<<2)))
	s = m.Env.PyUnicode_New(m, dR, jT)
	a = m.M
	if s == 0 {
		az = k
		aA = 74
		aB = t
		goto C
	}
	bp = b8 >> 1
	dY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dY&32 == 0 {
		goto cQ
	}
	if dY&64 != 0 {
		goto cR
	}
	dZ = 28
cS:
	d0 = s + dZ
cT:
	d1 = int32(base.Ui32(int32(2147483647)) >> (uint(bp) % 32))
	if d1 < dR {
		goto aI
	}
	d2 = 0
	b9 = d2
	as = d2
cU:
	aP = *(*int32)(unsafe.Add(a, uint32(c+112+b9)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == 0 {
		d7 = as
		goto cV
	}
	if d1-aQ < as {
		goto aI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if ca&32 == 0 {
		goto cW
	}
	if ca&64 != 0 {
		goto cX
	}
	d3 = 28
cY:
	d4 = aP + d3
cZ:
	if int32(uint32(ca)>>2)&7 != int32(1)<<(uint(bp)%32) {
		goto c0
	}
	d5 = aQ << (uint(bp) % 32)
	if d5 == 0 {
		goto aJ
	}
	base.MemoryCopy(m, int32(int64(d0)+int64(as<<(uint(bp)%32))), d4, d5)
aJ:
	d7 = aQ + as
cV:
	d8 = b9 + 4
	if d8 != 16 {
		b9 = d8
		as = d7
		goto cU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto aK
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eb {
		goto aL
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ec
	if ec != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	jX = m.G4
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	u = Fn9118(m, jY, c+108)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	ef = 74
	if u == 0 {
		ao = c
		ap = ef
		aq = d
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	if eh&1073741824 == 0 {
		goto c1
	}
	m.Env.PyErr_SetObject(m, eg, u)
	a = m.M
f:
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		ao = c
		ap = ef
		aq = d
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	et = 74
	if es != 0 {
		ao = c
		ap = et
		aq = d
		goto d
	}
	gY = u
	gZ = c
	g0 = et
	g1 = d
	goto bO
cO:
	b8 = dW
	goto cP
cQ:
	jU = *(*int32)(unsafe.Add(a, uint32(s)+28))
	d0 = jU
	goto cT
cR:
	dZ = 20
	goto cS
c1:
	if -1 < eh {
		goto aN
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if j2&64 == 0 {
		goto aN
	}
	el = 0
	aR = m.Env.PyTuple_New(m, el)
	a = m.M
	if aR == el {
		goto f
	}
	at = m.Env.PyObject_Call(m, u, aR, int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if at == 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if j3&64 != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eo
	j4 = m.G1
	j5 = m.G10
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+115525, c)
	a = m.M
c3:
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		al = k
		am = 74
		an = t
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	ek = 74
	if ej != 0 {
		al = k
		am = ek
		an = t
		goto h
	}
	gQ = k
	gR = ek
	gS = t
	gT = s
	goto bN
aI:
	jZ = m.G1
	j0 = m.G44
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+63804)
	a = m.M
	goto aP
cW:
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	d4 = jV
	goto cZ
cX:
	d3 = 20
	goto cY
c0:
	d6 = 0
	jW = m.Env.PyUnicode_CopyCharacters(m, s, as, aP, d6, aQ)
	a = m.M
	if jW < d6 {
		goto aP
	}
	goto aJ
c2:
	m.Env.PyErr_SetObject(m, u, at)
	a = m.M
	goto c3
aN:
	j8 = m.G1
	j9 = m.G10
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+50422)
	a = m.M
	goto f
cf:
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	ey = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kd
	S = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[370])))
	if S != 0 {
		goto c4
	}
	eH = au
	eI = d
c5:
	n = eH
	o = ev
	p = eI
	q = 0
	r = b
	goto b
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eJ {
		goto aR
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eK
	if eK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	cb = 0
	eL = 71
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[371])))
	K = Fn9094(m, kh)
	a = m.M
	if K == cb {
		a2 = eL
		a3 = cb
		goto i
	}
	ki = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[372])))
	kj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eN == 0 {
		goto c7
	}
	kk = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, K, eM)
	a = m.M
	aS = kk
c8:
	if aS == 0 {
		bt = eL
		bu = K
		bv = cb
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto aS
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eP
	if eP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eQ {
		f = c
		g = d
		h = aS
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	if eR != 0 {
		f = c
		g = d
		h = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aS
	goto a
c4:
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
c9:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[373])))
	bq = m.Env.PyObject_VectorcallMethod(m, kf, c+112, int32(-2147483646), S)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aT
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto aU
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	if bq != 0 {
		goto c6
	}
	eG = 0
	eH = eG
	eI = eG
	goto c5
c7:
	kl = m.Env.PyObject_GetAttr(m, K, eM)
	a = m.M
	aS = kl
	goto c8
ce:
	eU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eU {
		goto aW
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eV
	if eV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	eW = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ko
	U = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[370])))
	if U != 0 {
		goto da
	}
	e5 = d
	e6 = av
db:
	n = e5
	o = eT
	p = 0
	q = e6
	r = b
	goto b
dc:
	e7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e7 {
		goto aX
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e8
	if e8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aX:
	e9 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[356])))
	cc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[371])))
	ks = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cc, ks)
	a = m.M
	if aT == 0 {
		goto dd
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fa {
		D = aT
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fa + 1
	D = aT
aY:
	kw = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[374])))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fe == 0 {
		goto de
	}
	ky = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, D, fd)
	a = m.M
	aU = ky
df:
	if aU != 0 {
		goto dg
	}
	bt = 66
	bu = D
	bv = 0
	goto q
da:
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eX + 1
dh:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[373])))
	br = m.Env.PyObject_VectorcallMethod(m, kq, c+112, int32(-2147483646), U)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto a0
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a0:
	e2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	if br != 0 {
		goto dc
	}
	e4 = 0
	e5 = e4
	e6 = e4
	goto db
a2:
	a2 = 66
	a3 = 0
	goto i
dd:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto di
	}
	kt = m.G11
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, fb, ku)
	a = m.M
	if kv == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	fc = Fn9099(m, cc)
	a = m.M
	if fc == 0 {
		goto a2
	}
	D = fc
	goto aY
de:
	kz = m.Env.PyObject_GetAttr(m, D, fd)
	a = m.M
	aU = kz
	goto df
dg:
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ff {
		goto a3
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fg
	if fg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	fh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fh {
		f = c
		g = d
		h = aU
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	if fi != 0 {
		f = c
		g = d
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aU
	goto a
bZ:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto a4
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	fp = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kC
	W = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[370])))
	if W != 0 {
		goto dj
	}
	fy = aw
	fz = d
dk:
	n = 0
	o = fm
	p = fy
	q = fz
	r = b
	goto b
dl:
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fA {
		goto a5
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fB
	if fB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a5:
	fC = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[356])))
	cd = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[362])))
	kG = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cd, kG)
	a = m.M
	if aV == 0 {
		goto dm
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fD {
		E = aV
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fD + 1
	E = aV
a6:
	kK = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[363])))
	kL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fH == 0 {
		goto dn
	}
	kM = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, E, fG)
	a = m.M
	l = kM
do:
	ce = 0
	cf = 60
	if l == ce {
		bt = cf
		bu = E
		bv = ce
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto a7
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	kO = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[366])))
	kP = m.G5
	if aW != kP {
		goto dp
	}
	kQ = m.G5
	if l != kQ {
		goto x
	}
	aX = 1
y:
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto a8
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	k0 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[356])))
	if aX == 0 {
		goto dq
	}
	k1 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[371])))
	k2 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, fP, ci, k2)
	a = m.M
	if aY == 0 {
		goto dr
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fQ {
		G = aY
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fQ + 1
	G = aY
a9:
	k6 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[375])))
	k7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fU == 0 {
		goto ds
	}
	k8 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, G, fT)
	a = m.M
	aZ = k8
dt:
	if aZ != 0 {
		goto du
	}
	f9 = G
	ga = 61
	gb = 0
	goto ab
dj:
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fq + 1
dv:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[373])))
	bs = m.Env.PyObject_VectorcallMethod(m, kE, c+112, int32(-2147483646), W)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto ba
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ba:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto bb
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bb:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto bc
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fw
	if fw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bc:
	if bs != 0 {
		goto dl
	}
	fx = 0
	fy = fx
	fz = fx
	goto dk
dm:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto dw
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fE, kI)
	a = m.M
	if kJ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	fF = Fn9099(m, cd)
	a = m.M
	if fF == 0 {
		goto aa
	}
	E = fF
	goto a6
dn:
	kN = m.Env.PyObject_GetAttr(m, E, fG)
	a = m.M
	l = kN
	goto do
dx:
	kZ = m.Env.PyUnicode_Equal(m, l, aW)
	a = m.M
	aX = base.B2i32(kZ != 0)
	goto y
x:
	F = m.Env.PyObject_RichCompare(m, l, aW, int32(2))
	a = m.M
	if F != 0 {
		goto dy
	}
	f9 = l
	ga = cf
	gb = 0
	goto ab
dp:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kR = m.G35
	if cg == kR {
		goto x
	}
	kS = m.G36
	if cg != kS {
		goto dz
	}
	if l != aW {
		goto x
	}
	aX = 1
	goto y
dz:
	kT = m.G17
	if cg != kT {
		goto x
	}
	if l != aW {
		goto dx
	}
	aX = 1
	goto y
dy:
	kU = m.G31
	if F == kU {
		goto bd
	}
	kV = m.G30
	if F == kV {
		goto bd
	}
	kW = m.G5
	if F != kW {
		goto dA
	}
bd:
	kX = m.G31
	ch = base.B2i32(F == kX)
dB:
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto be
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
be:
	fM = 0
	if fM <= ch {
		aX = ch
		goto y
	}
	cl = l
	cm = cf
	cn = fM
	co = b
	goto D
dA:
	kY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ch = kY
	goto dB
dq:
	la = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[376])))
	lb = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, fP, cj, lb)
	a = m.M
	if a0 == 0 {
		goto dC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fZ {
		H = a0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ + 1
	H = a0
bf:
	lf = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[375])))
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if f3 == 0 {
		goto dD
	}
	lh = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, H, f2)
	a = m.M
	a1 = lh
dE:
	if a1 != 0 {
		goto dF
	}
	bt = 62
	bu = H
	bv = ce
	goto q
dr:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto dG
	}
	k3 = m.G11
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, fR, k4)
	a = m.M
	if k5 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	fS = Fn9099(m, ci)
	a = m.M
	if fS == 0 {
		goto ac
	}
	G = fS
	goto a9
ds:
	k9 = m.Env.PyObject_GetAttr(m, G, fT)
	a = m.M
	aZ = k9
	goto dt
du:
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bg:
	fX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fX {
		f = c
		g = d
		h = aZ
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	if fY != 0 {
		f = c
		g = d
		h = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aZ
	goto a
dC:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto dH
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, f0, ld)
	a = m.M
	if le == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	f1 = Fn9099(m, cj)
	a = m.M
	if f1 == 0 {
		goto ad
	}
	H = f1
	goto bf
dD:
	li = m.Env.PyObject_GetAttr(m, H, f2)
	a = m.M
	a1 = li
	goto dE
dF:
	f4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f4 {
		goto bh
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f5
	if f5 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bh:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f6 {
		f = c
		g = d
		h = a1
		goto a
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	if f7 != 0 {
		f = c
		g = d
		h = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = a1
	goto a
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto bi
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	gi = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ll
	Y = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[370])))
	if Y == 0 {
		cl = ax
		cm = ck
		cn = d
		co = e
		goto D
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj + 1
dI:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[373])))
	bw = m.Env.PyObject_VectorcallMethod(m, ln, c+112, int32(-2147483646), Y)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gk {
		goto bj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gl
	if gl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gm {
		goto bk
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gn
	if gn != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bk:
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto bl
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bl:
	if bw != 0 {
		goto bQ
	}
	gr = 0
	cl = gr
	cm = ck
	cn = gr
	co = e
	goto D
bm:
	gF = 57
	gG = 0
	gH = e
	goto R
bR:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dJ
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, gw, lr)
	a = m.M
	if ls == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gx = Fn9099(m, cp)
	a = m.M
	if gx == 0 {
		goto bm
	}
	I = gx
	goto T
bS:
	lw = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	a5 = lw
	goto bT
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gB {
		goto bn
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gC
	if gC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bn:
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gD {
		f = c
		g = d
		h = a5
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gE
	if gE != 0 {
		f = c
		g = d
		h = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = d
	h = a5
	goto a
}
func Fn12334(m *base.Module, l0 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[377])))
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
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[377]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[378]))) = aV
	bd = 0
	if aV != 0 {
		goto aq
	}
	j = bd
	k = 1
a:
	lB = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[377])))
	if gh == 0 {
		goto ar
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[378])))
	if j^1|base.B2i32(lD == 0) != 0 {
		bc = gh
		goto as
	}
	bS = m.G1
	Fn12351(m, bS+20770, k, bS+847)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[377])))
	if gi == 0 {
		goto g
	}
	bc = gi
as:
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[377]))) = 0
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
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[377])))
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
	m.Env.PyErr_SetString(m, gr, gp+119171)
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
	bZ = m.Env.PyImport_AddModuleRef(m, bY+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[379]))) = bZ
	if bZ == 0 {
		j = bd
		k = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[380]))) = b1
	if b1 == 0 {
		j = bd
		k = 1
		goto a
	}
	b2 = 0
	be = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[377])))
	gt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[379])))
	gu = m.Env.PyObject_SetAttrString(m, gs, be+106005, gt)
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
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg + 20775
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bg + 61814
	b4 = n + 48
	gw = m.Env.PyOS_snprintf(m, b4, int32(200), bg+92658, n+b3)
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
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[381]))) = b7
	if b7 == 0 {
		j = b6
		k = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+125401, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[382]))) = ca
	if ca == 0 {
		j = b8
		k = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+125401, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[383]))) = cd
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
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+566272+bj))))
	ah = cf
	aW = gA | 65280
	V = bj + 1
ay:
	if aW&1 == 0 {
		goto az
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+566272+V))))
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
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+565744+a0))))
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
	ci = gD + 566272 + V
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
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+566272+V+2))))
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
	m.Env.PyErr_SetString(m, lA, ly+90949)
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
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[384]))) = cq
	if cq == 0 {
		goto e
	}
	gL = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, x+70, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[385]))) = cr
	if cr == 0 {
		goto e
	}
	gM = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, x+84, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[386]))) = cs
	if cs == 0 {
		goto e
	}
	gN = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, x+129, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[387]))) = ct
	if ct == 0 {
		goto e
	}
	gO = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, x+148, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[388]))) = cu
	if cu == 0 {
		goto e
	}
	gP = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, x+160, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[389]))) = cv
	if cv == 0 {
		goto e
	}
	gQ = m.G1
	cw = m.Env.PyBytes_FromStringAndSize(m, x+182, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[390]))) = cw
	if cw == 0 {
		goto e
	}
	gR = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, x+271, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[391]))) = cx
	if cx == 0 {
		goto e
	}
	gS = m.G1
	cy = m.Env.PyBytes_FromStringAndSize(m, x+315, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[392]))) = cy
	if cy == 0 {
		goto e
	}
	gT = m.G1
	cz = m.Env.PyBytes_FromStringAndSize(m, x+357, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[393]))) = cz
	if cz == 0 {
		goto e
	}
	gU = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, x+523, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[394]))) = cA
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV+1006580+br)))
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
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[395]))) = cG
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
	aq = m.Env.PyUnicode_FromStringAndSize(m, gZ+114226, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[396]))) = cK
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
	cQ = Fn12335(m, 0, cP+876832, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[397]))) = cQ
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
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[397])))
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
	*(*int32)(unsafe.Add(a, uint32(gJ+1006580+a0+148))) = a2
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
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[396]))) = cN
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
	g8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[397])))
	cU = 0
	cV = Fn12335(m, g8, bs+876920, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[398]))) = cV
	if cV == cU {
		goto aN
	}
	cW = m.G1
	cX = 0
	cY = Fn12335(m, cX, cW+876940, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[399]))) = cY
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
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[400])))
	if hb == 0 {
		goto aP
	}
	bt = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[377])))
	hd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[401])))
	he = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[402])))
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
	hh = m.Env.PyDict_GetItemString(m, bu, hg+20775)
	a = m.M
	if hh != 0 {
		goto aQ
	}
	cZ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[377])))
	hj = m.Env.PyDict_SetItemString(m, bu, cZ+20775, hi)
	a = m.M
	if hj < 0 {
		goto d
	}
aQ:
	hk = Fn12336(m)
	a = m.M
	if hk < 0 {
		goto d
	}
	hl = Fn12337(m)
	a = m.M
	if hl < 0 {
		goto d
	}
	hm = Fn12338(m)
	a = m.M
	if hm < 0 {
		goto d
	}
	hn = Fn12339(m)
	a = m.M
	if hn < 0 {
		goto d
	}
	ho = Fn12340(m)
	a = m.M
	if ho < 0 {
		goto d
	}
	hp = Fn12341(m)
	a = m.M
	if hp < 0 {
		goto d
	}
	ai = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[403])))
	aj = Fn12342(m, hr, ai, ai, ai, ai)
	a = m.M
	if aj == ai {
		goto d
	}
	c0 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[378])))
	ht = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[403])))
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
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hv
	bv = 0
	c4 = 1
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[405])))
	W = Fn12342(m, hw, n+48, c4, bv, bv)
	a = m.M
	if W == 0 {
		j = c4
		k = 3
		goto a
	}
	c5 = 3
	hx = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[404])))
	ak = Fn12343(m, W, c6)
	a = m.M
	if ak == 0 {
		dH = W
		dI = c5
		dJ = bv
		goto I
	}
	c7 = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[378])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hB
	bx = 1
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[407])))
	hD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[408])))
	X = Fn12342(m, hC, n+48, bx, hD, bx)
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[409])))
	h6 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[410])))
	dM = 0
	l = Fn12347(m, q, o, dL, dL, h6, dM)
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
	h8 = m.Env.PyDict_SetItemString(m, l, h7+106098, p)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[411])))
	dR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[412])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[406])))
	al = Fn12343(m, X, dd)
	a = m.M
	if al == 0 {
		a5 = X
		a6 = dc
		goto i
	}
	de = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[378])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hI
	bz = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[407])))
	hK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[408])))
	Y = Fn12342(m, hJ, n+48, bz, hK, bz)
	a = m.M
	if Y == 0 {
		j = bz
		k = 6
		goto a
	}
	dj = 6
	hL = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[413])))
	am = Fn12343(m, Y, dk)
	a = m.M
	if am == 0 {
		a5 = Y
		a6 = dj
		goto i
	}
	dl = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[378])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hP
	at = 1
	hQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[407])))
	hR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[408])))
	Z = Fn12342(m, hQ, n+48, at, hR, at)
	a = m.M
	if Z == 0 {
		j = at
		k = 7
		goto a
	}
	dq = 7
	hS = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[414])))
	an = Fn12343(m, Z, dr)
	a = m.M
	if an == 0 {
		a5 = Z
		a6 = dq
		goto i
	}
	ds = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[378])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[378])))
	hX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[415])))
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[416])))
	hZ = m.Env.PyDict_SetItem(m, hW, hX, hY)
	a = m.M
	if !(0 <= hZ) {
		j = at
		k = 10
		goto a
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[403])))
	S = Fn12344(m, h1)
	a = m.M
	if S == 0 {
		j = at
		k = 17
		goto a
	}
	h2 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[417])))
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
	o = Fn12345(m, p)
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
	q = Fn12346(m, o)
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[418])))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[419])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[420])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[421])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[422])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[423])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[424])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[425])))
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
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[409])))
	ab = Fn12348(m, q, iv, o, l)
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
	ix = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[378])))
	iy = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[409])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[381])))
	ej = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[426])))
	iB = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[410])))
	iC = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[427])))
	b = Fn12347(m, ei, iA, ej, ej, iB, iC)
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
	iD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[428])))
	iE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[429])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[430])))
	iH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[431])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[432])))
	iK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[410])))
	iL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[378])))
	iM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[433])))
	E = Fn12349(m, au+876656, 0, iJ, iK, iL, iM)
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
	eo = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[434])))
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
	iT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[430])))
	iU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[429])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[435])))
	iX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[410])))
	iY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[378])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[436])))
	G = Fn12349(m, aw+876672, et, iW, iX, iY, iZ)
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
	eu = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[428])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[428])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[429])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[430])))
	ja = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[431])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[437])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[410])))
	je = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[378])))
	jf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[438])))
	H = Fn12349(m, ay+876688, 0, jc, jd, je, jf)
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
	eD = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[439])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[430])))
	jn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[440])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[441])))
	jq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[410])))
	jr = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[378])))
	js = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[442])))
	J = Fn12349(m, aA+876704, eI, jp, jq, jr, js)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[422])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[430])))
	jA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[443])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[444])))
	jD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[410])))
	jE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[378])))
	jF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[445])))
	L = Fn12349(m, aC+876720, 0, jC, jD, jE, jF)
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
	eR = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[446])))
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
	jM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[430])))
	jN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[447])))
	jO = m.Env.PyDict_SetItem(m, N, jM, jN)
	a = m.M
	if jO < 0 {
		g = bG
		h = b
		i = N
		goto c
	}
	aE = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[448])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[410])))
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[378])))
	jS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[449])))
	O = Fn12349(m, aE+876736, 8, jP, jQ, jR, jS)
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
	eW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[450])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[451])))
	j0 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[452])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[453])))
	j3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[454])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[455])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[456])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[430])))
	j9 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[457])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[458])))
	kc = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[410])))
	kd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[378])))
	ke = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[459])))
	P = Fn12349(m, aH+876752, 8, kb, kc, kd, ke)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[460])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[430])))
	km = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[431])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[461])))
	kp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[410])))
	kq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[378])))
	kr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[462])))
	R = Fn12349(m, aJ+876768, fd, ko, kp, kq, kr)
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
	fe = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[463])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[453])))
	kz = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[464])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[430])))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[431])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[465])))
	kF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[410])))
	kG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[378])))
	kH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[466])))
	ac = Fn12349(m, aL+876784, 1, kE, kF, kG, kH)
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
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ac
	ad = Fn12350(m, kK, n+52, -2147483647)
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
	fp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[468])))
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
	kQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[381])))
	kR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[426])))
	kS = m.G8
	ae = Fn12348(m, kS, kR, kQ, b)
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
	kU = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[378])))
	kV = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[426])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[469])))
	kY = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[429])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[430])))
	k1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[426])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[470])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[410])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[378])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[471])))
	T = Fn12349(m, aN+876800, bL, k3, k4, k5, k6)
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
	k8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[378])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[470])))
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
	lb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[428])))
	lc = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[429])))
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
	le = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[430])))
	lf = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[426])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[472])))
	li = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[410])))
	lj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[378])))
	lk = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[473])))
	U = Fn12349(m, aP+876816, fO, lh, li, lj, lk)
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
	lm = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[378])))
	ln = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[472])))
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
	lp = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[474])))
	lq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[475])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[476])))
	lt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[477])))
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
	lv = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[378])))
	lw = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[478])))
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
	m.Env.PyErr_SetString(m, lI, lG+20770)
	a = m.M
	goto g
at:
	gl = 0
	goto au
}
