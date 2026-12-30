//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p3"
	"unsafe"
)

func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ca, fW, b, cb, fX, h, C, cc, fY, ak, cd, fZ, f0, f1, f2, f3 int32
	var aV, f4, f5, ce, f6, aW, K, cf, aX, cg, f7, ch, f8, f9, ga, aY int32
	var al, ci, gb, cj, r, ck, aZ, gc, gd, cl, ge, cm, cn, am, a0, co int32
	var gf, gg, gh, g, gi, cp, cq, cr, cs, ct, gj, a1, an, gk, ao, cu int32
	var a2, cv, cw, gl, gm, gn, cx, gp, gq, cy, gr, cz, a3, cA, gs, gt int32
	var cB, gu, gv, cC, D, cD, gw, gx, cE, gy, gz, cF, a4, cG, gA, p int32
	var gB, gC, i, gD, cH, gE, cI, cJ, cK, gF, gG, cL, gH, gI, n, ap int32
	var cM, gJ, cN, s, cO, a5, gK, gL, cP, gM, cQ, cR, aq, a6, gN, a7 int32
	var ar, cS, gO, cT, t, cU, a8, gP, gQ, cV, gR, cW, cX, as, a9, cY int32
	var gS, at, gT, gU, gV, ba, au, cZ, gW, c0, u, c1, bb, gX, gY, c2 int32
	var gZ, c3, c4, av, bc, g0, g1, L, c5, g2, bd, c6, g3, be, c7, g4 int32
	var g5, c8, g6, g7, g8, g9, c9, ha, da, hb, hc, db, hd, he, dc, hf int32
	var hg, dd, q, hh, bf, hi, bg, j, hj, hk, hl, hm, hn, ho, de, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, bh, aw int32
	var bi, hE, bj, N, hF, hG, hH, df, hI, hJ, dg, dh, di, dj, hK, dk int32
	var hL, O, dl, hM, dm, hN, dn, do, E, hO, k, hP, hQ, dp, hR, dq int32
	var hS, hT, dr, hU, hV, ds, hW, dt, bk, hX, hY, bl, ax, bm, hZ, bn int32
	var P, h0, h1, h2, du, h3, h4, dv, dw, h5, h6, ay, bo, h7, bp, Q int32
	var h8, h9, ia, dx, ib, ic, dy, dz, dA, id, ie, ig, bq, az, dB, dC int32
	var ih, dD, v, dE, br, ii, ij, dF, ik, dG, dH, aA, bs, dI, il, R int32
	var dJ, im, dK, in, dL, dM, dN, io, dO, ip, iq, ir, bt, aB, dP, is int32
	var dQ, w, dR, bu, it, iu, dS, iv, dT, dU, aC, bv, iw, bw, aD, dV int32
	var ix, dW, x, dX, bx, iy, iz, dY, iA, dZ, d0, aE, by, d1, iB, S int32
	var d2, iC, d3, iD, d4, d5, d6, iE, iF, iG, iH, d7, iI, T, d8, iJ int32
	var d9, iK, ea, eb, iL, iM, iN, d, bz, bA, iO, iP, bB, bC, bD, bE int32
	var iQ, iR, bF, iS, ec, iT, ed, ee, iU, iV, ef, iW, iX, eg, iY, y int32
	var iZ, f, eh, ei, ej, ek, el, i0, i1, i2, bG, em, i3, i4, en, eo int32
	var i5, U, bH, aF, i6, ep, i7, eq, i8, i9, F, ja, V, G, jb, er int32
	var jc, jd, je, jf, jg, es, jh, et, ji, eu, ev, jj, ew, jk, ex, jl int32
	var jm, ey, bI, ez, eA, jn, jo, jp, jq, jr, js, jt, ju, jv, l, aG int32
	var bJ, bK, eB, z, jw, e, aH, bL, jx, eC, eD, jy, jz, jA, jB, jC int32
	var jD, jE, bM, jF, eE, jG, jH, eF, jI, jJ, jK, eG, eH, jL, jM, jN int32
	var jO, eI, jP, jQ, eJ, H, jR, eK, jS, eL, W, jT, jU, jV, bN, eM int32
	var jW, X, Y, eN, eO, eP, jX, bO, bP, eQ, o, jY, Z, jZ, I, j0 int32
	var eR, aI, eS, eT, j1, eU, eV, eW, eX, eY, j2, eZ, bQ, aa, aJ, e0 int32
	var j3, aK, j4, aL, aM, e1, e2, e3, e4, e5, e6, e7, j5, bR, aN, e8 int32
	var e9, j6, fa, A, fb, bS, j7, j8, fc, j9, fd, fe, aO, bT, ff, bU int32
	var fg, ka, kb, kc, kd, fh, ke, bV, bW, fi, kf, kg, kh, fj, ki, fk int32
	var fl, kj, kk, kl, ab, fm, km, kn, J, fn, bX, ko, fo, kp, aP, kq int32
	var aQ, bY, fp, fq, fr, fs, ft, kr, ks, kt, ku, bZ, fu, kv, ac, ad int32
	var fv, fw, fx, kw, kx, fy, b0, ky, kz, kA, b1, fz, kB, ae, af, fA int32
	var fB, fC, kC, kD, fD, b2, kE, kF, kG, fE, kH, ag, fF, ah, fG, fH int32
	var fI, kI, kJ, fJ, b3, kK, kL, aR, b4, kM, b5, ai, kN, kO, kP, fK int32
	var kQ, kR, fL, fM, aS, b6, kS, b7, aj, kT, kU, kV, fN, kW, kX, fO int32
	var fP, kY, kZ, k0, k1, k2, k3, aT, fQ, k4, fR, B, fS, b8, k5, k6 int32
	var fT, k7, fU, fV, aU, b9, c int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int64
	var mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd int64
	var ne, nf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = f2, f6, gC, gV, g9, iR, i9, jY, jZ, j0, j1, j4, kq
	ca = 0
	fW = m.G0
	b = fW - 448
	m.G0 = b
	cb = 16861844
	fX = m.G0
	h = fX - 112
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*int32)(unsafe.Add(a, uint32(C+788)))
	if uint32(cc) <= uint32(h) {
		aV = ca
		goto s
	}
	if uint32(h) < uint32(cc+-16384) {
		aV = ca
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if uint32(h) < uint32(fY) {
		goto T
	}
	ak = C + 44
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cd != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cb
	f0 = base.I32_div_s(fZ-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f0
	f1 = *(*int32)(unsafe.Add(a, _consts[1]))
	f2 = Fn4459(m, C, f1, 16832682, h+16)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = f3 + -1
U:
	aV = base.B2i32(cd == 0)
s:
	m.G0 = h + 112
	if aV != 0 {
		c = -1
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aW
	K = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = K
	cf = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cf
	aX = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aX
	cg = -1
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch f7 + cg {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 18:
		goto an
	case 19:
		goto ao
	case 20:
		goto ap
	case 21:
		goto aq
	case 22:
		goto ar
	case 23:
		goto as
	case 24:
		goto at
	case 25:
		goto au
	case 26:
		goto av
	case 27:
		goto aw
	case 28:
		goto ax
	default:
	}
b:
	c = 0
a:
	m.G0 = b + 448
	return c
T:
	f4 = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cb
	f5 = base.I32_div_s(f4-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	ce = h + 32
	f6 = Fn9512(m, ce, 80, 16832638, h)
	a = m.M
	Fn5245(m, 16868904, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nc
	aT = -1
	fQ = b + 48
	k4 = m.G0
	fR = 16
	B = k4 - fR
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	fS = n + 8
	nd = *(*int64)(unsafe.Add(a, uint32(fS)))
	*(*int64)(unsafe.Add(a, uint32(B))) = nd
	b8 = n + fR
	k5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	k6 = Fn4148(m, B, k5+1)
	a = m.M
	if k6 == aT {
		b9 = aT
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	k7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = k7
	fU = *(*int32)(unsafe.Add(a, uint32(b8)))
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fV
	if fV == 0 {
		b9 = aT
		goto t
	}
	aU = fT + fU*44
	*(*int32)(unsafe.Add(a, uint32(aU))) = 51
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = 5
	ne = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(aU+8))) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	*(*int64)(unsafe.Add(a, uint32(aU+16))) = nf
	b9 = 0
t:
	m.G0 = B + 16
	if b9 == -1 {
		c = aT
		goto a
	}
	goto b
aw:
	k3 = Fn4175(m, l0, l1)
	a = m.M
	c = k3
	goto a
av:
	k2 = Fn4174(m, l0, l1)
	a = m.M
	c = k2
	goto a
au:
	kZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	k0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = na
	k1 = Fn4173(m, l0, b+416, k0, kZ)
	a = m.M
	c = k1
	goto a
ax:
	kY = Fn4172(m, l0, l1)
	a = m.M
	if kY != -1 {
		goto b
	}
	c = cg
	goto a
at:
	kL = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if kL != 2 {
		goto az
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = m6
	aR = b + 384
	b4 = 0
	kM = m.G0
	b5 = kM - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = b4
	ai = Fn3324(m, 16900298, b4)
	a = m.M
	if ai == b4 {
		goto k
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0)))
	kO = *(*int32)(unsafe.Add(a, uint32(aR)))
	kP = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	fK = 1
	kQ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn4522(m, ai, kN, kO, kP+fK, kQ, kR+fK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fL {
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fM
	if fM != 0 {
		goto k
	}
	Fn2323(m, ai)
	a = m.M
k:
	m.G0 = b5 + 16
	c = -1
	goto a
as:
	kK = Fn4171(m, l0, l1)
	a = m.M
	c = kK
	goto a
ar:
	ja = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ja != 1 {
		goto u
	}
	V = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	jb = *(*int32)(unsafe.Add(a, uint32(G)))
	if jb != 17 {
		l = V
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(G+4)))
	jc = *(*int32)(unsafe.Add(a, uint32(er)))
	if jc != 26 {
		l = V
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, uint32(er+4)))
	je = Fn3447(m, jd, 16843226)
	a = m.M
	if je == 0 {
		l = V
		goto d
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	jg = Fn3447(m, jf, 16941146)
	a = m.M
	if jg != 0 {
		l = V
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if es == 0 {
		goto aA
	}
	jh = *(*int32)(unsafe.Add(a, uint32(es)))
	if jh != 0 {
		l = V
		goto d
	}
aA:
	et = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if et != 0 {
		goto aB
	}
	eu = 0
aC:
	ev = 4
	jj = *(*int32)(unsafe.Add(a, uint32(G+ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(jj+ev)))
	jk = Fn4266(m, l0)
	a = m.M
	ex = Fn5557(m, jk, ew)
	a = m.M
	switch ex + 1 {
	case 0:
		l = ex
		goto d
	default:
	case 4:
		goto aD
	}
aE:
	aG = 0
v:
	switch aG + 1 {
	case 0:
		c = aG
		goto a
	case 1:
		goto u
	default:
	}
	bJ = -1
	bK = 4
	eB = l1 + bK
	z = *(*int32)(unsafe.Add(a, uint32(eB)))
	jw = m.G0
	e = jw - 96
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, uint32(z+bK)))
	bL = 32
	jx = *(*int32)(unsafe.Add(a, uint32(aH+bL)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = jx
	eC = 24
	mD = *(*int64)(unsafe.Add(a, uint32(aH+eC)))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = base.I64_rotl(mD, int64(32))
	eD = 20
	jy = *(*int32)(unsafe.Add(a, uint32(aH+eD)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(z+eD)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(z+eC)))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(z+bL)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aH+bK)))
	mE = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = mF
	jE = Fn4173(m, l0, e+bL, jD, 1)
	a = m.M
	if jE == bJ {
		H = bJ
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bM == 0 {
		goto w
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jF != 2 {
		goto w
	}
	eE = -1
	jG = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	jH = Fn4150(m, l0, jG)
	a = m.M
	if jH == eE {
		H = eE
		goto g
	}
	eF = -1
	jI = *(*int32)(unsafe.Add(a, uint32(z+8)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI+12)))
	jK = Fn4150(m, l0, jJ)
	a = m.M
	if jK == eF {
		goto aF
	}
	eG = 0
aG:
	H = eG
g:
	m.G0 = e + 96
	if H == -1 {
		c = bJ
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(eB)))
	eK = *(*int32)(unsafe.Add(a, uint32(jR+8)))
	if eK != 0 {
		goto aH
	}
	W = -3
aI:
	jT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	jV = *(*int32)(unsafe.Add(a, uint32(jT+732)))
	mK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mL
	bN = -1
	eM = b + 320
	jW = m.G0
	X = jW - 16
	m.G0 = X
	Y = Fn4260(m, l0, jU)
	a = m.M
	if Y == 0 {
		bQ = bN
		goto x
	}
	eN = Fn4234(m, jV, Y)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eO {
		goto y
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eP
	if eP != 0 {
		goto y
	}
	Fn2323(m, Y)
	a = m.M
y:
	if eN < 0 {
		bQ = bN
		goto x
	}
	jX = Fn4261(m, l0)
	a = m.M
	mM = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(X))) = mN
	bO = -1
	bP = 95
	eQ = base.B2i32(W == bO)
	if W == bO {
		goto aJ
	}
	o = W
aK:
	jY = base.B2i32(o == -2)
	if o == -2 {
		goto aL
	}
	Z = o
aM:
	jZ = base.B2i32(Z == -3)
	if Z == -3 {
		goto aN
	}
	I = Z
aO:
	j0 = base.B2i32(I == -4)
	if I == -4 {
		goto aP
	}
	eR = I
aQ:
	aI = 2
	if I == -4 {
		goto aR
	}
	eS = eQ | base.B2i32(W == 79)
aS:
	if Z == -3 {
		goto aT
	}
	eT = eS
aU:
	j1 = base.B2i32(o == 95)
	if o == 95 {
		goto aV
	}
	eU = eT
aW:
	if o == -2 {
		goto aX
	}
	eV = eU
aY:
	if o == 95 {
		goto aZ
	}
	eW = eQ
a0:
	if o == -2 {
		goto a1
	}
	eX = eW
a2:
	if I == -4 {
		goto a3
	}
	eY = eX
a4:
	j2 = Fn5004(m, jX, eR, int32(int64(eN<<(uint(eV)%32))|int64(eY)), X)
	a = m.M
	if j2 == -1 {
		goto a5
	}
	eZ = 0
a6:
	bQ = eZ
x:
	m.G0 = X + 16
	if bQ == -1 {
		c = bN
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aW != aa {
		goto a7
	}
	e4 = aW
	e5 = K
	e6 = cf
	e7 = aX
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e4
	j5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bR = *(*int32)(unsafe.Add(a, uint32(j5+28)))
	mO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mP
	aN = -1
	e8 = 0
	e9 = b + 304
	j6 = m.G0
	fa = 16
	A = j6 - fa
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	fb = bR + 8
	mQ = *(*int64)(unsafe.Add(a, uint32(fb)))
	*(*int64)(unsafe.Add(a, uint32(A))) = mQ
	bS = bR + fa
	j7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	j8 = Fn4148(m, A, j7+1)
	a = m.M
	if j8 == aN {
		bT = aN
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	j9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = j9
	fd = *(*int32)(unsafe.Add(a, uint32(bS)))
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fe
	if fe == 0 {
		bT = aN
		goto z
	}
	aO = fc + fd*44
	*(*int32)(unsafe.Add(a, uint32(aO))) = 25
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = e8
	mR = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(aO+8))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(e9)+8))
	*(*int64)(unsafe.Add(a, uint32(aO+16))) = mS
	bT = 0
z:
	m.G0 = A + 16
	if bT == -1 {
		goto a9
	}
	ff = e8
ba:
	c = ff
	goto a
an:
	iZ = m.G0
	f = iZ - 64
	m.G0 = f
	eh = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ei = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ej = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	el = -1
	i0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i1 = Fn4150(m, l0, i0)
	a = m.M
	if i1 == el {
		F = el
		goto h
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ei
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ej
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ek
	bG = -1
	em = Fn4235(m, l0, i2)
	a = m.M
	if em <= bG {
		F = bG
		goto h
	}
	i3 = Fn4261(m, l0)
	a = m.M
	mz = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = mA
	i4 = Fn5004(m, i3, 81, em, f+32)
	a = m.M
	if i4 == -1 {
		F = bG
		goto h
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if en != 0 {
		goto bb
	}
	U = 2
bc:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	switch bH + -97 {
	case 0:
		goto bd
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto A
	case 17:
		goto be
	case 18:
		goto bf
	default:
	}
	if bH != -1 {
		goto A
	}
	aF = U
l:
	i6 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ej
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ek
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ei
	mB = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = mC
	ep = -1
	i7 = Fn5004(m, i6, 43, aF, f+16)
	a = m.M
	if i7 == ep {
		goto bg
	}
	eq = 0
bh:
	F = eq
h:
	m.G0 = f + 64
	c = F
	goto a
am:
	iN = m.G0
	d = iN - 80
	m.G0 = d
	bz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bA = -1
	iO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	iP = Fn4150(m, l0, iO)
	a = m.M
	if iP == bA {
		y = bA
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	switch bz + -97 {
	case 0:
		goto bi
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto bj
	case 17:
		goto bk
	case 18:
		bF = 1
		goto m
	default:
	}
	if bz == -1 {
		goto B
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	iQ = *(*int32)(unsafe.Add(a, _consts[2]))
	iR = Fn4454(m, iQ, 16933602, d)
	a = m.M
	y = bA
f:
	m.G0 = d + 80
	c = y
	goto a
ap:
	iM = Fn4165(m, l0, l1)
	a = m.M
	c = iM
	goto a
ao:
	iL = Fn4164(m, l0, l1)
	a = m.M
	c = iL
	goto a
aq:
	iH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mq
	d7 = b + 288
	iI = m.G0
	T = iI - 16
	m.G0 = T
	d8 = Fn4235(m, l0, iH)
	a = m.M
	if 0 <= d8 {
		goto bl
	}
	eb = -1
bm:
	m.G0 = T + 16
	if eb != -1 {
		goto b
	}
	c = -1
	goto a
al:
	iG = Fn4163(m, l0, l1)
	a = m.M
	c = iG
	goto a
ak:
	iF = Fn4162(m, l0, l1)
	a = m.M
	c = iF
	goto a
ah:
	dO = -1
	ip = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	iq = Fn4150(m, l0, ip)
	a = m.M
	if iq == dO {
		c = dO
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bt = *(*int32)(unsafe.Add(a, uint32(ir+28)))
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ma
	aB = -1
	dP = b + 272
	is = m.G0
	dQ = 16
	w = is - dQ
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	dR = bt + 8
	mb = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(w))) = mb
	bu = bt + dQ
	it = *(*int32)(unsafe.Add(a, uint32(bu)))
	iu = Fn4148(m, w, it+1)
	a = m.M
	if iu == aB {
		bv = aB
		goto C
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	iv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(bt+12))) = iv
	dT = *(*int32)(unsafe.Add(a, uint32(bu)))
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dU
	if dU == 0 {
		bv = aB
		goto C
	}
	aC = dS + dT*44
	*(*int32)(unsafe.Add(a, uint32(aC))) = 69
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = 0
	mc = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(aC+8))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	*(*int64)(unsafe.Add(a, uint32(aC+16))) = md
	bv = 0
C:
	m.G0 = w + 16
	if bv == -1 {
		c = aB
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bw = *(*int32)(unsafe.Add(a, uint32(iw+28)))
	me = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mf
	aD = -1
	dV = b + 256
	ix = m.G0
	dW = 16
	x = ix - dW
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	dX = bw + 8
	mg = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(x))) = mg
	bx = bw + dW
	iy = *(*int32)(unsafe.Add(a, uint32(bx)))
	iz = Fn4148(m, x, iy+1)
	a = m.M
	if iz == aD {
		by = aD
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	iA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(bw+12))) = iA
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d0
	if d0 == 0 {
		by = aD
		goto D
	}
	aE = dY + dZ*44
	*(*int32)(unsafe.Add(a, uint32(aE))) = 31
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = 0
	mh = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(aE+8))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(aE+16))) = mi
	by = 0
D:
	m.G0 = x + 16
	if by == -1 {
		c = aD
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mk
	d1 = b + 240
	iB = m.G0
	S = iB - 16
	m.G0 = S
	d2 = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= d2 {
		goto bn
	}
	d5 = -1
bo:
	m.G0 = S + 16
	if d5 == -1 {
		c = -1
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mo
	d6 = -1
	iE = Fn4161(m, l0, b+224, 1)
	a = m.M
	if iE != d6 {
		goto b
	}
	c = d6
	goto a
aj:
	hX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bl = *(*int32)(unsafe.Add(a, uint32(hY+40)))
	if base.B2i32(uint32(bl) < 7)&int32(base.Ui32(int32(89))>>(uint(bl&255)%32))|base.B2i32(bl == 5) != 0 {
		goto bp
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lT
	ax = b + 144
	bm = 0
	hZ = m.G0
	bn = hZ - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bm
	P = Fn3324(m, 16855676, bm)
	a = m.M
	if P == bm {
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	du = 1
	h3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Fn4522(m, P, h0, h1, h2+du, h3, h4+du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dv {
		goto n
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dw
	if dw != 0 {
		goto n
	}
	Fn2323(m, P)
	a = m.M
n:
	m.G0 = bn + 16
	c = -1
	goto a
ai:
	hC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bh = *(*int32)(unsafe.Add(a, uint32(hD+40)))
	if base.B2i32(uint32(bh) < 7)&int32(base.Ui32(int32(89))>>(uint(bh&255)%32))|base.B2i32(bh == 5) != 0 {
		goto bq
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lF
	aw = b + 96
	bi = 0
	hE = m.G0
	bj = hE - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bi
	N = Fn3324(m, 16855706, bi)
	a = m.M
	if N == bi {
		goto o
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	hG = *(*int32)(unsafe.Add(a, uint32(aw)))
	hH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	df = 1
	hI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn4522(m, N, hF, hG, hH+df, hI, hJ+df)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto o
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto o
	}
	Fn2323(m, N)
	a = m.M
o:
	m.G0 = bj + 16
	c = -1
	goto a
af:
	hy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	hB = Fn4158(m, l0, l1, 3, 19697124, hy, hz, hA)
	a = m.M
	c = hB
	goto a
ae:
	hv = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	hw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hx = Fn4158(m, l0, l1, 2, 19697312, hv, hw, 0)
	a = m.M
	c = hx
	goto a
ad:
	hs = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ht = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hu = Fn4158(m, l0, l1, 1, 19697220, hs, ht, 0)
	a = m.M
	c = hu
	goto a
ag:
	de = 0
	hp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	hq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hr = Fn4158(m, l0, l1, de, 19697156, hp, hq, de)
	a = m.M
	c = hr
	goto a
ac:
	bf = 0
	hi = m.G0
	bg = 32
	j = hi - bg
	m.G0 = j
	hj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hk = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	hl = *(*int32)(unsafe.Add(a, uint32(l1+bg)))
	hm = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	hn = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = hn
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = hm
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = hl
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hk
	lC = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = lD
	ho = Fn4215(m, l0, j, hj, bf, bf, 46, 106, 108, bf)
	a = m.M
	m.G0 = j + bg
	c = ho
	goto a
ab:
	hh = Fn4156(m, l0, l1)
	a = m.M
	c = hh
	goto a
aa:
	g1 = m.G0
	L = g1 - 16
	m.G0 = L
	c5 = -1
	g2 = Fn4261(m, l0)
	a = m.M
	bd = Fn5001(m, g2)
	a = m.M
	if bd == c5 {
		q = c5
		goto e
	}
	c6 = -1
	g3 = Fn4261(m, l0)
	a = m.M
	be = Fn5001(m, g3)
	a = m.M
	if be == c6 {
		q = c6
		goto e
	}
	c7 = -1
	g4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g5 = Fn4197(m, l0, g4, be, 0)
	a = m.M
	if g5 == c7 {
		q = c7
		goto e
	}
	c8 = -1
	g6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g7 = Fn4150(m, l0, g6)
	a = m.M
	if g7 == c8 {
		q = c8
		goto e
	}
	g8 = Fn4261(m, l0)
	a = m.M
	g9 = 0
	lA = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(L))) = lB
	c9 = -1
	ha = Fn5004(m, g8, 260, bd, L)
	a = m.M
	if ha == c9 {
		q = c9
		goto e
	}
	da = -1
	hb = Fn4261(m, l0)
	a = m.M
	hc = Fn5002(m, hb, be)
	a = m.M
	if hc == da {
		q = da
		goto e
	}
	db = -1
	hd = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	he = Fn4150(m, l0, hd)
	a = m.M
	if he == db {
		q = db
		goto e
	}
	dc = -1
	hf = Fn4261(m, l0)
	a = m.M
	hg = Fn5002(m, hf, bd)
	a = m.M
	if hg == dc {
		goto br
	}
	dd = 0
bs:
	q = dd
e:
	m.G0 = L + 16
	c = q
	goto a
Z:
	g0 = Fn4154(m, l0, l1)
	a = m.M
	c = g0
	goto a
Y:
	cK = -1
	gF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	gG = Fn4150(m, l0, gF)
	a = m.M
	if gG == cK {
		c = cK
		goto a
	}
	cL = l1 + 4
	gH = *(*int32)(unsafe.Add(a, uint32(cL)))
	gI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n = *(*int32)(unsafe.Add(a, uint32(gI+28)))
	switch gH + -2 {
	case 0:
		goto bt
	case 1:
		goto ay
	default:
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cL)))
	gS = m.G0
	at = gS - 16
	m.G0 = at
	switch cY + -1 {
	case 0:
		ba = 38
		goto E
	default:
	case 3:
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[2]))
	gV = Fn4454(m, gU, 16902994, at)
	a = m.M
	ba = gT
E:
	m.G0 = at + 16
	lv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lw
	au = -1
	cZ = b + 32
	gW = m.G0
	c0 = 16
	u = gW - c0
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	c1 = n + 8
	lx = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(u))) = lx
	bb = n + c0
	gX = *(*int32)(unsafe.Add(a, uint32(bb)))
	gY = Fn4148(m, u, gX+1)
	a = m.M
	if gY == au {
		bc = au
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = gZ
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c4 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = c4
	if c4 == 0 {
		bc = au
		goto F
	}
	av = c2 + c3*44
	*(*int32)(unsafe.Add(a, uint32(av))) = ba
	*(*int32)(unsafe.Add(a, uint32(av+4))) = 0
	ly = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	*(*int64)(unsafe.Add(a, uint32(av+16))) = lz
	bc = 0
F:
	m.G0 = u + 16
	if bc != -1 {
		goto b
	}
	c = au
	goto a
X:
	cD = -1
	gw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gx = Fn4150(m, l0, gw)
	a = m.M
	if gx == cD {
		c = cD
		goto a
	}
	cE = -1
	gy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	gz = Fn4150(m, l0, gy)
	a = m.M
	if gz == cE {
		c = cE
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = li
	a4 = -1
	cG = b + 16
	gA = m.G0
	p = gA - 32
	m.G0 = p
	switch cF + a4 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	case 5:
		goto bA
	case 6:
		goto bB
	case 7:
		goto bC
	case 8:
		goto bD
	case 9:
		goto bE
	case 10:
		goto bF
	case 11:
		goto bG
	case 12:
		goto bH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(p))) = 16779491
	gB = *(*int32)(unsafe.Add(a, _consts[2]))
	gC = Fn4454(m, gB, 16903029, p)
	a = m.M
	cJ = a4
bI:
	m.G0 = p + 32
	if cJ != -1 {
		goto b
	}
	c = a4
	goto a
V:
	gh = m.G0
	g = gh - 48
	m.G0 = g
	gi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	cq = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	cr = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cs = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ct = -1
	gj = Fn4261(m, l0)
	a = m.M
	a1 = Fn5001(m, gj)
	a = m.M
	if a1 == ct {
		D = ct
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if an == 0 {
		a3 = -1
		goto G
	}
	gk = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = gk + -1
	if ao < 1 {
		a3 = ao
		goto G
	}
	if gi == 1 {
		goto bJ
	}
	cu = 259
bK:
	a2 = an + 8
	cv = ao
bL:
	cw = -1
	gl = *(*int32)(unsafe.Add(a, uint32(a2)))
	gm = Fn4150(m, l0, gl)
	a = m.M
	if gm == cw {
		D = cw
		goto i
	}
	gn = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cs
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cp
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cq
	ld = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = le
	cx = -1
	gp = Fn5004(m, gn, cu, a1, g+16)
	a = m.M
	if gp == cx {
		D = cx
		goto i
	}
	gq = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cs
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cp
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cq
	lf = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = lg
	cy = -1
	gr = Fn5004(m, gq, 29, 0, g)
	a = m.M
	if gr == cy {
		D = cy
		goto i
	}
	cz = cv + -1
	if cz != 0 {
		a2 = a2 + 4
		cv = cz
		goto bL
	}
	a3 = ao
G:
	cA = -1
	gs = *(*int32)(unsafe.Add(a, uint32(an+a3<<2+8)))
	gt = Fn4150(m, l0, gs)
	a = m.M
	if gt == cA {
		D = cA
		goto i
	}
	cB = -1
	gu = Fn4261(m, l0)
	a = m.M
	gv = Fn5002(m, gu, a1)
	a = m.M
	if gv == cB {
		goto bM
	}
	cC = 0
bN:
	D = cC
i:
	m.G0 = g + 48
	c = D
	goto a
W:
	ch = -1
	f8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f9 = Fn4150(m, l0, f8)
	a = m.M
	if f9 == ch {
		c = ch
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = *(*int32)(unsafe.Add(a, uint32(ga+28)))
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = k9
	al = -1
	ci = 1
	gb = m.G0
	cj = 16
	r = gb - cj
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	ck = aY + 8
	la = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(r))) = la
	aZ = aY + cj
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gd = Fn4148(m, r, gc+ci)
	a = m.M
	if gd == al {
		a0 = al
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	ge = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = ge
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cn
	if cn == 0 {
		a0 = al
		goto H
	}
	am = cl + cm*44
	*(*int32)(unsafe.Add(a, uint32(am))) = 57
	*(*int32)(unsafe.Add(a, uint32(am+4))) = ci
	lb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(am+8))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(am+16))) = lc
	a0 = 0
H:
	m.G0 = r + 16
	if a0 == -1 {
		c = al
		goto a
	}
	co = -1
	gf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gg = Fn4150(m, l0, gf)
	a = m.M
	if gg != co {
		goto b
	}
	c = co
	goto a
bJ:
	cu = 258
	goto bK
bM:
	cC = cB
	goto bN
c:
	gD = Fn4261(m, l0)
	a = m.M
	lj = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = lk
	cH = -1
	gE = Fn5004(m, gD, 42, i, p+16)
	a = m.M
	if gE == cH {
		goto bO
	}
	cI = 0
bP:
	cJ = cI
	goto bI
bv:
	i = 0
	goto c
bH:
	i = 2
	goto c
bG:
	i = 1
	goto c
bF:
	i = 12
	goto c
bE:
	i = 7
	goto c
bD:
	i = 9
	goto c
bC:
	i = 3
	goto c
bB:
	i = 8
	goto c
bA:
	i = 6
	goto c
bz:
	i = 11
	goto c
by:
	i = 4
	goto c
bx:
	i = 5
	goto c
bw:
	i = 10
	goto c
bO:
	cI = cH
	goto bP
bt:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lm
	ap = -1
	cM = b + 80
	gJ = m.G0
	cN = 16
	s = gJ - cN
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	cO = n + 8
	ln = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(s))) = ln
	a5 = n + cN
	gK = *(*int32)(unsafe.Add(a, uint32(a5)))
	gL = Fn4148(m, s, gK+1)
	a = m.M
	if gL == ap {
		a6 = ap
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	gM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = gM
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cR
	if cR == 0 {
		a6 = ap
		goto I
	}
	aq = cP + cQ*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 37
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 0
	lo = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = lp
	a6 = 0
I:
	m.G0 = s + 16
	if a6 == -1 {
		c = ap
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a7 = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	lq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lr
	ar = -1
	cS = b + 64
	gO = m.G0
	cT = 16
	t = gO - cT
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	cU = a7 + 8
	ls = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ls
	a8 = a7 + cT
	gP = *(*int32)(unsafe.Add(a, uint32(a8)))
	gQ = Fn4148(m, t, gP+1)
	a = m.M
	if gQ == ar {
		a9 = ar
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	gR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = gR
	cW = *(*int32)(unsafe.Add(a, uint32(a8)))
	cX = cW + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cX
	if cX == 0 {
		a9 = ar
		goto J
	}
	as = cV + cW*44
	*(*int32)(unsafe.Add(a, uint32(as))) = 40
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 0
	lt = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(as+8))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	*(*int64)(unsafe.Add(a, uint32(as+16))) = lu
	a9 = 0
J:
	m.G0 = t + 16
	if a9 != -1 {
		goto b
	}
	c = ar
	goto a
bu:
	ba = 39
	goto E
br:
	dd = dc
	goto bs
bq:
	di = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if di == 0 {
		goto bQ
	}
	dj = -1
	hK = Fn4150(m, l0, di)
	a = m.M
	if hK == dj {
		c = dj
		goto a
	}
bR:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lL
	E = b + 112
	hO = m.G0
	k = hO - 48
	m.G0 = k
	hP = Fn4266(m, l0)
	a = m.M
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP+52))))
	dp = 3
	if hQ&dp != dp {
		goto bS
	}
	hR = Fn4261(m, l0)
	a = m.M
	lM = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = lN
	dq = -1
	hS = Fn5004(m, hR, 51, 4, k+32)
	a = m.M
	if hS == dq {
		bk = dq
		goto K
	}
bS:
	hT = Fn4261(m, l0)
	a = m.M
	lO = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = lP
	dr = -1
	hU = Fn5004(m, hT, 119, 0, k+16)
	a = m.M
	if hU == dr {
		bk = dr
		goto K
	}
	hV = Fn4261(m, l0)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(k))) = lR
	ds = -1
	hW = Fn5004(m, hV, 128, 1, k)
	a = m.M
	if hW == ds {
		goto bT
	}
	dt = 0
bU:
	bk = dt
K:
	m.G0 = k + 48
	if bk != -1 {
		goto b
	}
	c = -1
	goto a
bQ:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lH
	dk = b + 128
	hL = m.G0
	O = hL - 16
	m.G0 = O
	dl = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= dl {
		goto bV
	}
	do = -1
bW:
	m.G0 = O + 16
	if do == -1 {
		c = -1
		goto a
	}
	goto bR
bV:
	hM = Fn4261(m, l0)
	a = m.M
	lI = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(O))) = lJ
	dm = -1
	hN = Fn5004(m, hM, 81, dl, O)
	a = m.M
	if hN == dm {
		goto bX
	}
	dn = 0
bY:
	do = dn
	goto bW
bX:
	dn = dm
	goto bY
bT:
	dt = ds
	goto bU
bp:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+4)))
	if h6 != 3 {
		goto bZ
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lV
	ay = b + 160
	bo = 0
	h7 = m.G0
	bp = h7 - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bo
	Q = Fn3324(m, 16855878, bo)
	a = m.M
	if Q == bo {
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	ia = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dx = 1
	ib = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn4522(m, Q, h8, h9, ia+dx, ib, ic+dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		goto p
	}
	Fn2323(m, Q)
	a = m.M
p:
	m.G0 = bp + 16
	c = -1
	goto a
bZ:
	dA = -1
	id = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ie = Fn4150(m, l0, id)
	a = m.M
	if ie == dA {
		c = dA
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bq = *(*int32)(unsafe.Add(a, uint32(ig+28)))
	lW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lX
	az = -1
	dB = 1
	dC = b + 208
	ih = m.G0
	dD = 16
	v = ih - dD
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	dE = bq + 8
	lY = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(v))) = lY
	br = bq + dD
	ii = *(*int32)(unsafe.Add(a, uint32(br)))
	ij = Fn4148(m, v, ii+dB)
	a = m.M
	if ij == az {
		bs = az
		goto L
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	ik = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(bq+12))) = ik
	dG = *(*int32)(unsafe.Add(a, uint32(br)))
	dH = dG + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = dH
	if dH == 0 {
		bs = az
		goto L
	}
	aA = dF + dG*44
	*(*int32)(unsafe.Add(a, uint32(aA))) = 70
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = dB
	lZ = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(aA+8))) = lZ
	l2 = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	*(*int64)(unsafe.Add(a, uint32(aA+16))) = l2
	bs = 0
L:
	m.G0 = v + 16
	if bs == -1 {
		c = az
		goto a
	}
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l4
	dI = b + 192
	il = m.G0
	R = il - 16
	m.G0 = R
	dJ = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= dJ {
		goto b0
	}
	dM = -1
b1:
	m.G0 = R + 16
	if dM == -1 {
		c = -1
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l8
	dN = -1
	io = Fn4161(m, l0, b+176, 0)
	a = m.M
	if io != dN {
		goto b
	}
	c = dN
	goto a
b0:
	im = Fn4261(m, l0)
	a = m.M
	l5 = *(*int64)(unsafe.Add(a, uint32(dI)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(R))) = l6
	dK = -1
	in = Fn5004(m, im, 81, dJ, R)
	a = m.M
	if in == dK {
		goto b2
	}
	dL = 0
b3:
	dM = dL
	goto b1
b2:
	dL = dK
	goto b3
bn:
	iC = Fn4261(m, l0)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(d1)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(S))) = mm
	d3 = -1
	iD = Fn5004(m, iC, 81, d2, S)
	a = m.M
	if iD == d3 {
		goto b4
	}
	d4 = 0
b5:
	d5 = d4
	goto bo
b4:
	d4 = d3
	goto b5
bl:
	iJ = Fn4261(m, l0)
	a = m.M
	mr = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ms
	d9 = -1
	iK = Fn5004(m, iJ, 81, d8, T)
	a = m.M
	if iK == d9 {
		goto b6
	}
	ea = 0
b7:
	eb = ea
	goto bm
b6:
	ea = d9
	goto b7
B:
	ed = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ed == 0 {
		goto b8
	}
	ee = -1
	iU = Fn4150(m, l0, ed)
	a = m.M
	if iU == ee {
		y = ee
		goto f
	}
	iV = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bC
	mv = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = mw
	ef = -1
	iW = Fn5004(m, iV, 13, 0, d+32)
	a = m.M
	if iW != ef {
		goto M
	}
	y = ef
	goto f
m:
	iS = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bC
	mt = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = mu
	ec = -1
	iT = Fn5004(m, iS, 56, bF, d+48)
	a = m.M
	if iT == ec {
		y = ec
		goto f
	}
	goto B
bk:
	bF = 2
	goto m
bi:
	bF = 3
	goto m
M:
	y = 0
	goto f
b8:
	iX = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bC
	mx = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = my
	eg = -1
	iY = Fn5004(m, iX, 12, 0, d+16)
	a = m.M
	if iY == eg {
		y = eg
		goto f
	}
	goto M
bb:
	eo = -1
	i5 = Fn4150(m, l0, en)
	a = m.M
	if i5 == eo {
		F = eo
		goto h
	}
	U = 3
	goto bc
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	i8 = *(*int32)(unsafe.Add(a, _consts[2]))
	i9 = Fn4454(m, i8, 16933602, f)
	a = m.M
	F = -1
	goto h
bd:
	aF = U | 12
	goto l
be:
	aF = U | 8
	goto l
bf:
	aF = U | 4
	goto l
bg:
	eq = ep
	goto bh
u:
	bU = 0
	fg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ka = *(*int32)(unsafe.Add(a, uint32(fg)))
	if ka != 26 {
		ab = bU
		goto j
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if kb != 2 {
		ab = bU
		goto j
	}
	kc = *(*int32)(unsafe.Add(a, uint32(fg+4)))
	kd = Fn3447(m, kc, 16882162)
	a = m.M
	if kd == 0 {
		ab = bU
		goto j
	}
	fh = l0 + 52
	ke = *(*int32)(unsafe.Add(a, uint32(fh)))
	bV = *(*int32)(unsafe.Add(a, uint32(ke+8)))
	if bV+-1 < 0 {
		goto q
	}
	bW = bV<<2 + -4
	fi = bV
b9:
	kf = *(*int32)(unsafe.Add(a, uint32(fh)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+12)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg+bW)))
	fj = Fn928(m, kh, 16792353)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(fj+4)))
	if ki == 1 {
		goto ca
	}
	fk = fi + -1
	if fk < 1 {
		goto q
	}
	bW = bW + -4
	fi = fk
	goto b9
d:
	aG = l
	goto v
aB:
	ji = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = ji
	goto aC
aD:
	jl = Fn4265(m, l0)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(jl+8)))
	ey = Fn5557(m, jm, ew)
	a = m.M
	switch ey + 1 {
	case 0:
		l = ey
		goto d
	case 1:
	default:
		goto aE
	}
	bI = 0
	switch eu {
	case 0:
	default:
		l = bI
		goto d
	case 2:
		goto cb
	}
	jr = Fn4272(m, l0)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(jr+32)))
	if js != 0 {
		goto cc
	}
	jt = Fn4272(m, l0)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(jt+36)))
	if ju == 0 {
		l = bI
		goto d
	}
cc:
	jv = Fn4248(m, l0, 19699560)
	a = m.M
	l = base.B2i32(jv == 4)
	goto d
cb:
	ez = 8
	eA = *(*int32)(unsafe.Add(a, uint32(G+ez)))
	jn = *(*int32)(unsafe.Add(a, uint32(eA+ez)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if jo == 25 {
		l = bI
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eA+12)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	aG = base.B2i32(jq != 25)
	goto v
w:
	mG = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = mH
	eH = -1
	jL = Fn4173(m, l0, e+16, 19699560, 1)
	a = m.M
	if jL == eH {
		H = eH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	jM = Fn4272(m, l0)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(jM+16)))
	jO = Fn1939(m, jN, e+60, e+56, e+52)
	a = m.M
	if jO != 0 {
		goto cd
	}
	H = -1
	goto g
aF:
	eG = eF
	goto aG
cd:
	mI = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = mJ
	eI = -1
	jP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	jQ = Fn4173(m, l0, e, jP, 1)
	a = m.M
	if jQ == eI {
		goto ce
	}
	eJ = 0
cf:
	H = eJ
	goto g
ce:
	eJ = eI
	goto cf
aH:
	jS = *(*int32)(unsafe.Add(a, uint32(eK)))
	if jS != 0 {
		goto cg
	}
	eL = -3
ch:
	W = eL
	goto aI
cg:
	eL = 95
	goto ch
aJ:
	o = 79
	goto aK
aL:
	Z = bP
	goto aM
aN:
	I = bP
	goto aO
aP:
	eR = bP
	goto aQ
aR:
	eS = aI
	goto aS
aT:
	eT = aI
	goto aU
aV:
	eU = aI
	goto aW
aX:
	eV = aI
	goto aY
aZ:
	eW = 2
	goto a0
a1:
	eX = 3
	goto a2
a3:
	eY = 1
	goto a4
a5:
	eZ = bO
	goto a6
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	e0 = 8
	j3 = *(*int32)(unsafe.Add(a, uint32(l1+e0)))
	aK = *(*int32)(unsafe.Add(a, uint32(j3+e0)))
	j4 = base.B2i32(aJ < aK)
	if aJ < aK {
		goto ci
	}
	aL = aX
cj:
	if aJ < aK {
		goto ck
	}
	aM = aJ - aK
cl:
	if aL < aM {
		goto cm
	}
	e1 = aL
cn:
	if aa < K {
		goto co
	}
	e2 = e1
cp:
	if K < aa {
		goto cq
	}
	e3 = K
cr:
	e4 = aa
	e5 = e3
	e6 = aM
	e7 = e2
	goto a8
ci:
	aL = -1
	goto cj
ck:
	aM = -1
	goto cl
cm:
	e1 = aM
	goto cn
co:
	e2 = aL
	goto cp
cq:
	e3 = aa
	goto cr
a9:
	ff = aN
	goto ba
cs:
	if ab == -1 {
		c = -1
		goto a
	}
	fm = -1
	km = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	kn = Fn4150(m, l0, km)
	a = m.M
	if kn == fm {
		c = fm
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	fn = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if fn != bX {
		goto ct
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	fq = J
	fr = fn
	fs = ko
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fr
	ft = -1
	kr = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	switch kr + ft {
	case 0:
		goto cv
	case 1:
		goto cw
	case 2:
		goto cx
	default:
		goto b
	}
j:
	goto cs
q:
	ab = 0
	goto j
ca:
	fl = -1
	kj = *(*int32)(unsafe.Add(a, uint32(fj+12)))
	kk = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	kl = Fn2690(m, kj, kk)
	a = m.M
	if kl == fl {
		ab = fl
		goto j
	}
	goto q
ct:
	fo = 8
	kp = *(*int32)(unsafe.Add(a, uint32(l1+fo)))
	aP = *(*int32)(unsafe.Add(a, uint32(kp+fo)))
	kq = base.B2i32(J < aP)
	if J < aP {
		goto cy
	}
	aQ = J - aP
cz:
	if J < aP {
		goto cA
	}
	bY = J
cB:
	if bY < aQ {
		goto cC
	}
	fp = bY
cD:
	fq = fp
	fr = bX
	fs = aQ
	goto cu
cy:
	aQ = -1
	goto cz
cA:
	bY = -1
	goto cB
cC:
	fp = aQ
	goto cD
cx:
	kE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	kG = *(*int32)(unsafe.Add(a, uint32(kE+732)))
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = m2
	fE = b + 368
	kH = m.G0
	ag = kH - 16
	m.G0 = ag
	fF = -1
	ah = Fn4260(m, l0, kF)
	a = m.M
	if ah == 0 {
		b3 = fF
		goto N
	}
	fG = Fn4234(m, kG, ah)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto O
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto O
	}
	Fn2323(m, ah)
	a = m.M
O:
	if fG < 0 {
		b3 = fF
		goto N
	}
	kI = Fn4261(m, l0)
	a = m.M
	m3 = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = m4
	kJ = Fn5004(m, kI, 59, fG<<0|0, ag)
	a = m.M
	if kJ == -1 {
		goto cE
	}
	fJ = 0
cF:
	b3 = fJ
N:
	m.G0 = ag + 16
	if b3 != -1 {
		goto b
	}
	c = ft
	goto a
cw:
	ky = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	kA = *(*int32)(unsafe.Add(a, uint32(ky+732)))
	mX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mY
	b1 = -1
	fz = b + 352
	kB = m.G0
	ae = kB - 16
	m.G0 = ae
	af = Fn4260(m, l0, kz)
	a = m.M
	if af == 0 {
		b2 = b1
		goto P
	}
	fA = Fn4234(m, kA, af)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto Q
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto Q
	}
	Fn2323(m, af)
	a = m.M
Q:
	if fA < 0 {
		b2 = b1
		goto P
	}
	kC = Fn4261(m, l0)
	a = m.M
	mZ = *(*int64)(unsafe.Add(a, uint32(fz)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(fz)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = m0
	kD = Fn5004(m, kC, 109, fA<<0|0, ae)
	a = m.M
	if kD == -1 {
		goto cG
	}
	fD = 0
cH:
	b2 = fD
P:
	m.G0 = ae + 16
	if b2 != -1 {
		goto b
	}
	c = b1
	goto a
cv:
	ks = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kt = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ku = *(*int32)(unsafe.Add(a, uint32(ks+732)))
	mT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mU
	bZ = -1
	fu = b + 336
	kv = m.G0
	ac = kv - 16
	m.G0 = ac
	ad = Fn4260(m, l0, kt)
	a = m.M
	if ad == 0 {
		b0 = bZ
		goto R
	}
	fv = Fn4234(m, ku, ad)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fx
	if fx != 0 {
		goto S
	}
	Fn2323(m, ad)
	a = m.M
S:
	if fv < 0 {
		b0 = bZ
		goto R
	}
	kw = Fn4261(m, l0)
	a = m.M
	mV = *(*int64)(unsafe.Add(a, uint32(fu)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(fu)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = mW
	kx = Fn5004(m, kw, 79, fv<<1|0, ac)
	a = m.M
	if kx == -1 {
		goto cI
	}
	fy = 0
cJ:
	b0 = fy
R:
	m.G0 = ac + 16
	if b0 != -1 {
		goto b
	}
	c = bZ
	goto a
cI:
	fy = -1
	goto cJ
cG:
	fD = -1
	goto cH
cE:
	fJ = -1
	goto cF
az:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = m8
	aS = b + 400
	b6 = 0
	kS = m.G0
	b7 = kS - 16
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = b6
	aj = Fn3324(m, 16892725, b6)
	a = m.M
	if aj == b6 {
		goto r
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l0)))
	kU = *(*int32)(unsafe.Add(a, uint32(aS)))
	kV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fN = 1
	kW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn4522(m, aj, kT, kU, kV+fN, kW, kX+fN)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fO {
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fP
	if fP != 0 {
		goto r
	}
	Fn2323(m, aj)
	a = m.M
r:
	m.G0 = b7 + 16
	c = -1
	goto a
}
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, B, b, ah, C, D, E, F, G, ai, aj, H, ak, g, h, al int32
	var i, I, q, J, K, am, an, ao, r, j, s, L, ap, d, N, t int32
	var aq, ar, O, as, P, Q, k, u, at, v, l, au, R, e, S, w int32
	var av, aw, T, ax, U, V, n, x, W, y, X, ay, az, aA, o, aB int32
	var c, Y, p, Z, aC, aa, aD, z, ab, ac, A, ad, aE, aF, ae, af int32
	var f int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	ag = m.G0
	B = 48
	b = ag - B
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	D = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	E = 28
	F = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+E)))
	H = aj + 20
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	g = ak + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	if g == -1 {
		f = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h == 0 {
		y = -1
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	i = al + -1
	if i < 1 {
		y = i
		goto b
	}
	if ah == 1 {
		goto e
	}
	I = 259
f:
	q = h + 8
	J = i
g:
	K = -1
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = Fn4150(m, l0, am)
	a = m.M
	if an == K {
		f = K
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	j = -1
	s = 16
	L = b + s
	ap = m.G0
	d = ap - s
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	N = r + 8
	aI = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aI
	t = r + s
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = Fn4148(m, d, aq+1)
	a = m.M
	if ar == j {
		u = j
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = as
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if Q == 0 {
		u = j
		goto c
	}
	k = O + P*44
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	aJ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = aK
	u = 0
c:
	m.G0 = d + 16
	if u == -1 {
		f = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	v = *(*int32)(unsafe.Add(a, uint32(at+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	l = -1
	au = m.G0
	R = 16
	e = au - R
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	S = v + 8
	aN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aN
	w = v + R
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = Fn4148(m, e, av+1)
	a = m.M
	if aw == l {
		x = l
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ax
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	if V == 0 {
		x = l
		goto d
	}
	n = T + U*44
	*(*int32)(unsafe.Add(a, uint32(n))) = 29
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 0
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = aP
	x = 0
d:
	m.G0 = e + 16
	if x == -1 {
		f = l
		goto a
	}
	W = J + -1
	if W != 0 {
		q = q + 4
		J = W
		goto g
	}
	y = i
b:
	X = -1
	ay = *(*int32)(unsafe.Add(a, uint32(h+y<<2+8)))
	az = Fn4150(m, l0, ay)
	a = m.M
	if az == X {
		f = X
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	aB = m.G0
	c = aB - 16
	m.G0 = c
	Y = o + 28
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	Z = o + 24
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aa = -1
	aD = Fn4148(m, c, g)
	a = m.M
	if aD == aa {
		ae = aa
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ab
	if ab <= p {
		goto i
	}
	ac = p
	A = z + p<<2
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = -111
	ad = ac + 1
	aE = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if ad < aE {
		ac = ad
		A = A + 4
		goto j
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(z+g<<2))) = aF
	ae = 0
h:
	m.G0 = c + 16
	if ae == -1 {
		goto k
	}
	af = 0
l:
	f = af
a:
	m.G0 = b + 48
	return f
e:
	I = 258
	goto f
k:
	af = -1
	goto l
}
func Fn4154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, bm, b, bn, bo, ab, bp, bq, i, s, br, G, ac, ad, bs, bt int32
	var ae, bu, bv, H, af, bw, ag, t, ah, ai, bx, aj, j, ak, I, by int32
	var bz, al, bA, am, an, u, J, p, v, bB, ao, w, bC, d, ap, aq int32
	var ar, x, K, as, at, au, bD, bE, q, av, bF, bG, aw, ax, ay, az int32
	var bH, bI, L, y, aA, bJ, aB, bK, aC, k, aD, aE, N, aF, bL, aG int32
	var aH, bM, aI, aJ, aK, bN, aL, O, l, bO, c, bP, bQ, bR, bS, bT int32
	var aM, bU, bV, aN, bW, bX, P, bY, Q, aO, bZ, b0, b1, b2, b3, z int32
	var aP, e, R, b4, aQ, aR, b5, S, b6, b7, b8, b9, ca, cb, cc, cd int32
	var aS, aT, aU, ce, cf, cg, A, ch, ci, cj, aV, ck, cl, T, B, aW int32
	var U, aX, cm, n, aY, V, cn, co, aZ, cp, a0, a1, C, W, cq, cr int32
	var cs, D, a2, f, X, ct, a3, a4, cu, Y, cv, cw, cx, cy, cz, cA int32
	var cB, cC, a5, a6, a7, a8, r, cD, cE, cF, E, a9, g, Z, cG, ba int32
	var bb, cH, aa, cI, cJ, cK, cL, cM, cN, cO, cP, bc, bd, be, cQ, bf int32
	var bg, bh, bi, h int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, o, bj, c2, bk, c3 int64
	var bl, c4, c5, c6, c7, c8, c9, da, db int64
	F = 0
	bm = m.G0
	b = bm - 144
	m.G0 = b
	bn = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	ab = 24
	bp = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = *(*int32)(unsafe.Add(a, uint32(i+ab)))
	if s == F {
		p = F
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if br < 1 {
		p = F
		goto g
	}
	G = s + 8
	ac = 0
t:
	ad = -1
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	bt = Fn4150(m, l0, bs)
	a = m.M
	if bt == ad {
		h = ad
		goto a
	}
	ae = ac + 1
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae < bu {
		G = G + 4
		ac = ae
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	H = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	af = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if af != 0 {
		goto u
	}
	ag = 0
v:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	t = -1
	ah = 1
	ai = b + 48
	bx = m.G0
	aj = 16
	j = bx - aj
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	ak = H + 8
	cT = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cT
	I = H + aj
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	bz = Fn4148(m, j, by+ah)
	a = m.M
	if bz == t {
		J = t
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = bA
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	if an == 0 {
		J = t
		goto h
	}
	u = al + am*44
	*(*int32)(unsafe.Add(a, uint32(u))) = 49
	*(*int32)(unsafe.Add(a, uint32(u+4))) = ag
	cU = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(u+8))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(u+16))) = cV
	J = 0
h:
	m.G0 = j + 16
	if J == -1 {
		h = t
		goto a
	}
	p = ah
g:
	v = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if v == 0 {
		aE = p
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	ao = 32
	w = b + ao
	bC = m.G0
	d = bC - ao
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1 <= ap {
		goto x
	}
	k = 0
b:
	m.G0 = d + 32
	if k == -1 {
		h = -1
		goto a
	}
	if 0 < k {
		goto y
	}
	aD = p
z:
	aE = aD
w:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	N = 0
	aF = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aF == N {
		aG = N
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bL
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH == 0 {
		aI = N
		goto B
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bM
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aK == aJ {
		aL = aJ
		goto C
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bN
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	O = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bO = m.G0
	c = bO - 80
	m.G0 = c
	bP = Fn4237(m, l0, 19697188, 4, l1, l, 0, b+64)
	a = m.M
	if bP == O {
		Q = O
		goto i
	}
	bQ = Fn4233(m, l0)
	a = m.M
	if bQ < 0 {
		goto c
	}
	bR = Fn4266(m, l0)
	a = m.M
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+52))))
	if bS&3 == 0 {
		goto D
	}
	bT = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	bj = -1
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bj
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c2
	aM = 0
	bU = Fn5004(m, bT, 32, aM, c+48)
	a = m.M
	if bU < aM {
		goto c
	}
	bV = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	bk = -1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bk
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c3
	aN = 0
	bW = Fn5004(m, bV, 29, aN, c+32)
	a = m.M
	if bW < aN {
		goto c
	}
D:
	bX = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bl
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c4
	P = 0
	bY = Fn5004(m, bX, 128, P, c+16)
	a = m.M
	if bY < P {
		goto c
	}
	Q = P
i:
	m.G0 = c + 80
	if Q == -1 {
		h = O
		goto a
	}
	aO = -1
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b0 = Fn4150(m, l0, bZ)
	a = m.M
	if aO < b0 {
		goto E
	}
	b1 = Fn4477(m)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if b2 != 1 {
		e = 0
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		e = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	e = z
j:
	R = l0 + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn4239(m, b4)
	a = m.M
	aQ = l0 + 52
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	S = b5 + -1
	if S < 0 {
		goto F
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+S<<2)))
	b8 = Fn928(m, b7, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ca = Fn515(m, b9, S)
	a = m.M
	if -1 < ca {
		goto G
	}
	Fn4471(m, 16867495, 0)
	a = m.M
G:
	if e == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	cd = Fn5008(m, cc, e)
	a = m.M
	if -1 < cd {
		goto k
	}
	Fn4471(m, 16912141, 0)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	Fn4456(m, b1)
	a = m.M
	h = aO
a:
	m.G0 = b + 144
	return h
u:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bw
	goto v
x:
	aq = 0
	ar = ap
	x = 8
	K = aq
	as = aq
H:
	at = *(*int32)(unsafe.Add(a, uint32(bB+x)))
	if at == 0 {
		L = ar
		y = K
		goto I
	}
	au = -1
	bD = *(*int32)(unsafe.Add(a, uint32(v+x)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	q = Fn4260(m, l0, bE)
	a = m.M
	if q == 0 {
		k = au
		goto b
	}
	av = Fn4235(m, l0, q)
	a = m.M
	if 0 <= av {
		goto J
	}
	aw = 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto l
	}
	Fn2323(m, q)
	a = m.M
l:
	if aw != 0 {
		k = au
		goto b
	}
	az = -1
	bH = Fn4150(m, l0, at)
	a = m.M
	if bH == az {
		k = az
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	L = bI
	y = K + 1
I:
	aA = as + 1
	if aA < L {
		ar = L
		x = x + 4
		K = y
		as = aA
		goto H
	}
	if y != 0 {
		goto L
	}
	k = 0
	goto b
J:
	bF = Fn4261(m, l0)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cZ
	bG = Fn5004(m, bF, 81, av, d+16)
	a = m.M
	aw = base.B2i32(bG == -1)
	goto K
L:
	bJ = Fn4261(m, l0)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(d))) = c1
	aB = -1
	bK = Fn5004(m, bJ, 45, y, d)
	a = m.M
	if bK == aB {
		goto M
	}
	aC = 1
N:
	k = aC
	goto b
M:
	aC = aB
	goto N
y:
	aD = p | 2
	goto z
c:
	Fn4241(m, l0)
	a = m.M
	Q = -1
	goto i
E:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+52))))
	if cg&1 != 0 {
		a8 = 0
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(A+24)))
	ci = *(*int32)(unsafe.Add(a, uint32(A+32)))
	cj = *(*int32)(unsafe.Add(a, uint32(A+20)))
	aV = 28
	ck = *(*int32)(unsafe.Add(a, uint32(A+aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	T = *(*int32)(unsafe.Add(a, uint32(cl+aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	B = -1
	aW = 1
	U = 16
	aX = b + U
	cm = m.G0
	n = cm - U
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	aY = T + 8
	c7 = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(n))) = c7
	V = T + U
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	co = Fn4148(m, n, cn+aW)
	a = m.M
	if co == B {
		W = B
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(T+12))) = cp
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = a1
	if a1 == 0 {
		W = B
		goto n
	}
	C = aZ + a0*44
	*(*int32)(unsafe.Add(a, uint32(C))) = 33
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 0
	c8 = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(C+8))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = c9
	W = 0
n:
	m.G0 = n + 16
	if -1 < W {
		a8 = aW
		goto m
	}
	cq = Fn4477(m)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cr != 1 {
		f = 0
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	D = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		f = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	f = D
o:
	X = l0 + 48
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn4239(m, ct)
	a = m.M
	a3 = l0 + 52
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	cu = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	Y = cu + -1
	if Y < 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+Y<<2)))
	cx = Fn928(m, cw, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	cz = Fn515(m, cy, Y)
	a = m.M
	if -1 < cz {
		goto P
	}
	Fn4471(m, 16867495, 0)
	a = m.M
P:
	if f == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+28)))
	cC = Fn5008(m, cB, f)
	a = m.M
	if -1 < cC {
		goto p
	}
	Fn4471(m, 16912141, 0)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	Fn4456(m, cq)
	a = m.M
	h = B
	goto a
F:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if e == aS {
		goto d
	}
	goto k
m:
	r = Fn4274(m, l0, a8)
	a = m.M
	cD = Fn4477(m)
	a = m.M
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cE != 1 {
		g = 0
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	E = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		g = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
	g = E
q:
	Z = l0 + 48
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn4239(m, cG)
	a = m.M
	ba = l0 + 52
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	cH = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	aa = cH + -1
	if aa < 0 {
		goto Q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+aa<<2)))
	cK = Fn928(m, cJ, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ba)))
	cM = Fn515(m, cL, aa)
	a = m.M
	if -1 < cM {
		goto R
	}
	Fn4471(m, 16867495, 0)
	a = m.M
R:
	if g == 0 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	cP = Fn5008(m, cO, g)
	a = m.M
	if -1 < cP {
		goto r
	}
	Fn4471(m, 16912141, 0)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	Fn4456(m, cD)
	a = m.M
	if r != 0 {
		goto S
	}
	h = -1
	goto a
O:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = a5
	if f == a5 {
		goto e
	}
	goto p
Q:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc
	if g == bc {
		goto f
	}
	goto r
S:
	da = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = db
	cQ = Fn4190(m, l0, b, r, aE)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto s
	}
	Fn2323(m, r)
	a = m.M
s:
	bh = -1
	if cQ == bh {
		goto T
	}
	bi = 0
U:
	h = bi
	goto a
T:
	bi = bh
	goto U
}
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, f, X, Y, w, Z, g, aa, ab, x, ac, h, y, ad, ae, z int32
	var af, ag, ah, p, ai, i, aj, A, e, B, q, ak, al, C, am, D int32
	var E, j, r, an, k, ao, b, F, l, G, ap, H, aq, s, I, J int32
	var t, K, ar, as, L, N, at, au, av, n, aw, c, O, o, P, ax int32
	var Q, ay, u, R, S, v, T, az, aA, U, V, d int32
	var aB, aC, aD, aE, aF int64
	_ = ai
	W = m.G0
	f = W - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+28)))
	w = Y + 20
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	g = Z + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	if g == -1 {
		d = -1
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa+28)))
		x = ab + 20
		ac = *(*int32)(unsafe.Add(a, uint32(x)))
		h = ac + 1
		*(*int32)(unsafe.Add(a, uint32(x))) = h
		if h == -1 {
			d = -1
		} else {
			y = -1
			ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			ae = Fn4197(m, l0, ad, h, 0)
			a = m.M
			if ae == y {
				d = y
			} else {
				z = -1
				af = *(*int32)(unsafe.Add(a, uint32(l1+8)))
				ag = Fn4150(m, l0, af)
				a = m.M
				if ag == z {
					d = z
				} else {
					ah = *(*int32)(unsafe.Add(a, uint32(l0+48)))
					p = *(*int32)(unsafe.Add(a, uint32(ah+28)))
					ai = 0
					aB = *(*int64)(unsafe.Add(a, _consts[3]))
					*(*int64)(unsafe.Add(a, uint32(f)+8)) = aB
					aC = *(*int64)(unsafe.Add(a, _consts[4]))
					*(*int64)(unsafe.Add(a, uint32(f))) = aC
					i = -1
					aj = m.G0
					A = 16
					e = aj - A
					m.G0 = e
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
					B = p + 8
					aD = *(*int64)(unsafe.Add(a, uint32(B)))
					*(*int64)(unsafe.Add(a, uint32(e))) = aD
					q = p + A
					ak = *(*int32)(unsafe.Add(a, uint32(q)))
					al = Fn4148(m, e, ak+1)
					a = m.M
					if al == i {
						r = i
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(B))) = C
						am = *(*int32)(unsafe.Add(a, uint32(e)+4))
						*(*int32)(unsafe.Add(a, uint32(p+12))) = am
						D = *(*int32)(unsafe.Add(a, uint32(q)))
						E = D + 1
						*(*int32)(unsafe.Add(a, uint32(q))) = E
						if E == 0 {
							r = i
						} else {
							j = C + D*44
							*(*int32)(unsafe.Add(a, uint32(j))) = 260
							*(*int32)(unsafe.Add(a, uint32(j+4))) = g
							aE = *(*int64)(unsafe.Add(a, uint32(f)))
							*(*int64)(unsafe.Add(a, uint32(j+8))) = aE
							aF = *(*int64)(unsafe.Add(a, uint32(f)+8))
							*(*int64)(unsafe.Add(a, uint32(j+16))) = aF
							r = 0
						}
					}
					m.G0 = e + 16
					if r == -1 {
						d = i
					} else {
						an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						k = *(*int32)(unsafe.Add(a, uint32(an+28)))
						ao = m.G0
						b = ao - 16
						m.G0 = b
						F = k + 28
						l = *(*int32)(unsafe.Add(a, uint32(F)))
						*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42949672964
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
						G = k + 24
						ap = *(*int32)(unsafe.Add(a, uint32(G)))
						*(*int32)(unsafe.Add(a, uint32(b))) = ap
						H = -1
						aq = Fn4148(m, b, h)
						a = m.M
						if aq == H {
							L = H
						} else {
							s = *(*int32)(unsafe.Add(a, uint32(b)))
							*(*int32)(unsafe.Add(a, uint32(G))) = s
							I = *(*int32)(unsafe.Add(a, uint32(b)+4))
							*(*int32)(unsafe.Add(a, uint32(F))) = I
							if I <= l {
							} else {
								J = l
								t = s + l<<2
								for {
									*(*int32)(unsafe.Add(a, uint32(t))) = -111
									K = J + 1
									ar = *(*int32)(unsafe.Add(a, uint32(k+28)))
									if K < ar {
										J = K
										t = t + 4
										continue
									}
									break
									break
								}
							}
							as = *(*int32)(unsafe.Add(a, uint32(k+16)))
							*(*int32)(unsafe.Add(a, uint32(s+h<<2))) = as
							L = 0
						}
						m.G0 = b + 16
						if L == -1 {
							d = -1
						} else {
							N = -1
							at = *(*int32)(unsafe.Add(a, uint32(l1+12)))
							au = Fn4150(m, l0, at)
							a = m.M
							if au == N {
								d = N
							} else {
								av = *(*int32)(unsafe.Add(a, uint32(l0+48)))
								n = *(*int32)(unsafe.Add(a, uint32(av+28)))
								aw = m.G0
								c = aw - 16
								m.G0 = c
								O = n + 28
								o = *(*int32)(unsafe.Add(a, uint32(O)))
								*(*int64)(unsafe.Add(a, uint32(c)+8)) = 42949672964
								*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
								P = n + 24
								ax = *(*int32)(unsafe.Add(a, uint32(P)))
								*(*int32)(unsafe.Add(a, uint32(c))) = ax
								Q = -1
								ay = Fn4148(m, c, g)
								a = m.M
								if ay == Q {
									U = Q
								} else {
									u = *(*int32)(unsafe.Add(a, uint32(c)))
									*(*int32)(unsafe.Add(a, uint32(P))) = u
									R = *(*int32)(unsafe.Add(a, uint32(c)+4))
									*(*int32)(unsafe.Add(a, uint32(O))) = R
									if R <= o {
									} else {
										S = o
										v = u + o<<2
										for {
											*(*int32)(unsafe.Add(a, uint32(v))) = -111
											T = S + 1
											az = *(*int32)(unsafe.Add(a, uint32(n+28)))
											if T < az {
												S = T
												v = v + 4
												continue
											}
											break
											break
										}
									}
									aA = *(*int32)(unsafe.Add(a, uint32(n+16)))
									*(*int32)(unsafe.Add(a, uint32(u+g<<2))) = aA
									U = 0
								}
								m.G0 = c + 16
								if U == -1 {
									V = -1
								} else {
									V = 0
								}
								d = V
							}
						}
					}
				}
			}
		}
	}
	m.G0 = f + 16
	return d
}
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, j, k, l, n, ae, t, H, u, s, o, p, aW, aX, af int32
	var aY, aZ, I, v, ag, ah, a0, ai, d, aj, J, a1, a2, ak, a3, al int32
	var am, w, K, a4, L, x, an, a5, ao, e, ap, N, a6, a7, aq, a8 int32
	var ar, as, y, O, at, a9, ba, bb, bc, P, z, Q, au, bd, av, f int32
	var aw, R, be, bf, ax, bg, ay, az, A, S, aA, bh, aB, bi, T, B int32
	var U, aC, bj, aD, g, aE, V, bk, bl, aF, bm, aG, aH, C, W, q int32
	var r, aI, aJ, bn, bo, X, D, aK, Y, aL, bp, h, aM, Z, bq, br int32
	var aN, bs, aO, aP, E, aa, bt, ab, F, bu, aQ, i, aR, ac, bv, bw int32
	var aS, bx, aT, aU, G, ad, c int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	aV = m.G0
	b = aV - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ae == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	if t < 1 {
		goto b
	}
	H = 0
	u = 8
	s = H
	o = H
	p = H
l:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+u)))
	if aX != 0 {
		goto m
	}
	if o == 0 {
		goto n
	}
	af = -1
	aY = Fn4226(m, l0, l1, p-o, p)
	a = m.M
	if aY == af {
		c = af
		goto a
	}
	if s == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	by = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	v = -1
	ag = 1
	ah = b + 64
	a0 = m.G0
	ai = 16
	d = a0 - ai
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	aj = I + 8
	bA = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bA
	J = I + ai
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a2 = Fn4148(m, d, a1+ag)
	a = m.M
	if a2 == v {
		K = v
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = a3
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if am == 0 {
		K = v
		goto f
	}
	w = ak + al*44
	*(*int32)(unsafe.Add(a, uint32(w))) = 65
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = bC
	K = 0
f:
	m.G0 = d + 16
	if K != -1 {
		goto c
	}
	c = v
a:
	m.G0 = b + 112
	return c
d:
	c = 0
	goto a
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ab = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	bX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	F = -1
	bu = m.G0
	aQ = 16
	i = bu - aQ
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	aR = ab + 8
	bZ = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bZ
	ac = ab + aQ
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = Fn4148(m, i, bv+1)
	a = m.M
	if bw == F {
		ad = F
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = bx
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU
	if aU == 0 {
		ad = F
		goto g
	}
	G = aS + aT*44
	*(*int32)(unsafe.Add(a, uint32(G))) = 45
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 0
	b0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G+8))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(G+16))) = b1
	ad = 0
g:
	m.G0 = i + 16
	if ad == -1 {
		c = F
		goto a
	}
	goto d
o:
	if r == 0 {
		goto p
	}
	aJ = -1
	bn = Fn4226(m, l0, l1, t-r, t)
	a = m.M
	if bn == aJ {
		c = aJ
		goto a
	}
	if q == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	X = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	bS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	D = -1
	aK = 1
	Y = 16
	aL = b + Y
	bp = m.G0
	h = bp - Y
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	aM = X + 8
	bU = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bU
	Z = X + Y
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	br = Fn4148(m, h, bq+aK)
	a = m.M
	if br == D {
		aa = D
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = bs
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	if aP == 0 {
		aa = D
		goto h
	}
	E = aN + aO*44
	*(*int32)(unsafe.Add(a, uint32(E))) = 65
	*(*int32)(unsafe.Add(a, uint32(E+4))) = aK
	bV = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(E+8))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(E+16))) = bW
	aa = 0
h:
	m.G0 = h + 16
	if aa != -1 {
		goto d
	}
	c = D
	goto a
e:
	aI = p + 1
	if t != aI {
		u = u + 4
		s = q
		o = r
		p = aI
		goto l
	}
	goto o
m:
	if o<<1 < 31 {
		goto q
	}
	aA = -1
	bh = Fn4226(m, l0, l1, p-o, p+1)
	a = m.M
	if bh == aA {
		c = aA
		goto a
	}
	aB = 0
	if s != 0 {
		goto r
	}
	q = 1
	r = aB
	goto e
c:
	at = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+u)))
	bb = Fn4150(m, l0, ba)
	a = m.M
	if bb == at {
		c = at
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	P = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	bI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	z = -1
	Q = 1
	au = b + 32
	bd = m.G0
	av = 16
	f = bd - av
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	aw = P + 8
	bK = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bK
	R = P + av
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	bf = Fn4148(m, f, be+Q)
	a = m.M
	if bf == z {
		S = z
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(P+12))) = bg
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = az
	if az == 0 {
		S = z
		goto i
	}
	A = ax + ay*44
	*(*int32)(unsafe.Add(a, uint32(A))) = 65
	*(*int32)(unsafe.Add(a, uint32(A+4))) = Q
	bL = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(A+8))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(A+16))) = bM
	S = 0
i:
	m.G0 = f + 16
	if S == -1 {
		c = z
		goto a
	}
	q = Q
	r = 0
	goto e
n:
	if s != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	bD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	x = -1
	an = b + 48
	a5 = m.G0
	ao = 16
	e = a5 - ao
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	ap = L + 8
	bF = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bF
	N = L + ao
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = Fn4148(m, e, a6+1)
	a = m.M
	if a7 == x {
		O = x
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(L+12))) = a8
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	if as == 0 {
		O = x
		goto j
	}
	y = aq + ar*44
	*(*int32)(unsafe.Add(a, uint32(y))) = 45
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 0
	bG = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = bH
	O = 0
j:
	m.G0 = e + 16
	if O == -1 {
		c = x
		goto a
	}
	goto c
q:
	q = s
	r = o + 1
	goto e
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	T = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	bN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	B = -1
	U = 1
	aC = b + 80
	bj = m.G0
	aD = 16
	g = bj - aD
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	aE = T + 8
	bP = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bP
	V = T + aD
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	bl = Fn4148(m, g, bk+U)
	a = m.M
	if bl == B {
		W = B
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(T+12))) = bm
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH == 0 {
		W = B
		goto k
	}
	C = aF + aG*44
	*(*int32)(unsafe.Add(a, uint32(C))) = 65
	*(*int32)(unsafe.Add(a, uint32(C+4))) = U
	bQ = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(C+8))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = bR
	W = 0
k:
	m.G0 = g + 16
	if W != -1 {
		q = U
		r = aB
		goto e
	}
	c = B
	goto a
p:
	if q != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, b, f, g, h, i, j, k int32
	var l, n int64
	c = 0
	e = m.G0
	d = 32
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	k = Fn4215(m, l0, b, f, c, c, 46, 106, 108, c)
	a = m.M
	m.G0 = b + d
	return k
}
func Fn4158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var hH, hI, b, hJ, hK, ax, Y, c3, hL, hM, hN, c4, c5, hO, c, h int32
	var hP, hQ, c6, hR, Z, hS, hT, ay, c7, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, bm, h2, h3, c8, c9, h4, h5, h6, h7, az, aA, h8, h9, ia, da int32
	var ib, aa, db, ic, id, dc, dd, bn, de, df, ie, ig, aB, ih, dg, dh int32
	var aC, aD, ii, ij, di, s, dj, dk, dl, dm, bo, dn, ik, do, il, bp int32
	var im, in, dp, io, ip, ab, dq, ac, dr, ds, dt, iq, ir, du, bq, dv int32
	var dw, is, dx, it, ad, dy, ae, dz, dA, dB, iu, iv, dC, br, iw, dD int32
	var ix, af, dE, ag, dF, dG, dH, iy, iz, dI, bs, ah, ai, iA, iB, dJ int32
	var iC, dK, bt, iD, iE, bu, iF, iG, iH, iI, bv, iJ, dL, iK, dM, dN int32
	var iL, dO, t, dP, bw, bx, iM, iN, dQ, iO, dR, dS, aE, by, iP, iQ int32
	var dT, iR, aj, aF, iS, ak, dU, dV, bz, iT, S, dW, iU, bA, dX, iV int32
	var dY, u, dZ, bB, bC, iW, iX, d0, iY, d1, d2, aG, bD, d3, iZ, d int32
	var d4, i0, i1, i2, i3, i4, d5, i5, i6, d6, i7, i8, bE, i9, bF, ja int32
	var v, bG, d7, jb, d8, w, d9, bH, bI, jc, jd, ea, je, bJ, eb, ec int32
	var bK, ed, jf, x, ee, T, jg, ef, jh, al, eg, eh, ji, ei, aH, ej int32
	var ek, jj, bL, el, bM, jk, y, aI, jl, jm, jn, jo, aJ, em, jp, en int32
	var z, eo, bN, bO, jq, jr, ep, js, bP, eq, er, bQ, es, jt, A, et int32
	var U, ju, eu, jv, am, ev, ew, jw, ex, aK, ey, ez, jx, bR, eA, bS int32
	var jy, B, aL, jz, jA, jB, jC, jD, aM, eB, eC, jE, eD, C, eE, bT int32
	var bU, jF, jG, eF, jH, bV, eG, eH, bW, eI, jI, D, eJ, V, jJ, eK int32
	var jK, an, eL, eM, jL, eN, aN, eO, eP, jM, bX, eQ, bY, W, eR, eS int32
	var jN, jO, bZ, jP, b0, jQ, jR, b1, jS, eT, jT, eU, E, eV, b2, b3 int32
	var jU, jV, eW, jW, eX, eY, aO, b4, jX, b5, eZ, jY, e0, F, e1, b6 int32
	var b7, jZ, j0, e2, j1, e3, e4, aP, b8, j2, j3, e5, j4, e6, j5, aQ int32
	var j6, j7, b9, j8, e7, j9, e8, G, e9, ca, cb, ka, kb, fa, kc, fb int32
	var fc, aR, cc, kd, fd, ke, kf, kg, fe, kh, ao, ki, cd, kj, ff, kk int32
	var fg, H, fh, ce, cf, kl, km, fi, kn, fj, fk, aS, cg, ko, aT, fl int32
	var kp, i, fm, aU, fn, kq, fo, kr, ch, fp, fq, ci, fr, ks, kt, fs int32
	var ku, cj, kv, ft, kw, fu, I, fv, ck, cl, kx, ky, fw, kz, fx, fy int32
	var aV, cm, kA, cn, kB, fz, kC, fA, J, fB, co, cp, kD, kE, fC, kF int32
	var fD, fE, aW, cq, kG, cr, kH, cs, fF, fG, kI, fH, K, fI, ct, cu int32
	var kJ, kK, fJ, kL, fK, fL, aX, cv, fM, cw, aY, kM, kN, kO, kP, kQ int32
	var kR, kS, aZ, kT, kU, fN, kV, ap, fO, aq, fP, fQ, fR, kW, kX, fS int32
	var cx, kY, cy, kZ, fT, k0, fU, L, fV, cz, cA, k1, k2, fW, k3, fX int32
	var fY, a0, cB, k4, a1, k5, j, fZ, a2, f0, k6, f1, k7, cC, f2, f3 int32
	var cD, f4, k8, k9, f5, a3, f6, la, k, lb, cE, lc, f7, ld, cF, f8 int32
	var le, f9, lf, lg, ga, lh, gb, ar, a4, gc, gd, ge, li, l, gf, lj int32
	var gg, lk, gh, ll, lm, ln, lo, lp, lq, lr, ls, lt, gi, a5, gj, gk int32
	var gl, cG, lu, lv, lw, as, gm, at, lx, ly, lz, gn, gp, gq, a6, gr int32
	var gs, n, lA, cH, lB, lC, lD, lE, a7, gt, lF, gu, N, gv, cI, lG int32
	var lH, gw, lI, gx, gy, a8, cJ, lJ, lK, lL, a9, gz, o, cK, lM, gA int32
	var gB, lN, cL, lO, lP, lQ, lR, lS, lT, lU, lV, gC, gD, gE, lW, e int32
	var gF, lX, cM, gG, cN, gH, lY, lZ, cO, l7, gI, l8, l9, gJ, ma, mb int32
	var mc, gK, md, gL, me, mf, mg, mh, gM, mi, mj, mk, gN, ml, gO, p int32
	var gP, O, mm, mn, mo, ba, gQ, q, cP, mp, gR, gS, mq, cQ, mr, ms int32
	var mt, mu, mv, mw, mx, my, gT, gU, gV, mz, mA, mB, mC, gW, mD, bb int32
	var gX, gY, mE, mF, mG, cR, bc, gZ, mH, g0, P, g1, cS, mI, mJ, g2 int32
	var mK, g3, g4, bd, cT, mL, cU, be, g5, mM, g6, Q, g7, cV, mN, mO int32
	var g8, mP, g9, ha, bf, cW, mQ, cX, bg, hb, mR, hc, R, hd, cY, mS int32
	var mT, he, mU, hf, hg, bh, cZ, hh, mV, au, hi, mW, hj, mX, hk, hl int32
	var hm, mY, av, mZ, m0, m1, bi, hn, r, c0, m2, ho, hp, m3, c1, m4 int32
	var m5, m6, m7, m8, m9, na, nb, hq, hr, hs, g, aw, ht, hu, hv, hw int32
	var bj, hx, hy, bk, hz, hA, hB, bl, hC, c2, hD, f int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int64
	var X, hE, nI, hF, nJ, hG, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int64
	var oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op int64
	var oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF int64
	var oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int64
	var oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb int64
	var pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int64
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int64
	var pI, pJ, pK, pL, pM, pN, pO int64
	_, _, _, _, _, _, _ = hH, iT, kj, kv, lZ, l9, mh
	hH = 0
	hI = m.G0
	b = hI - 640
	m.G0 = b
	nc = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nc
	nd = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nd
	hJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	hK = m.G0
	ax = hK - 16
	m.G0 = ax
	Y = Fn1809(m, l1)
	a = m.M
	if Y != 0 {
		goto ap
	}
	c = 0
aq:
	m.G0 = ax + 16
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = h
	hP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = hQ
	c6 = 32
	hR = *(*int32)(unsafe.Add(a, uint32(l1+c6)))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = hR
	Z = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c+52))))
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(c+60))))
	ay = hT & c6
	if ay == 0 {
		goto ar
	}
	c7 = -1
	hU = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	hV = Fn4150(m, l0, hU)
	a = m.M
	if hV == c7 {
		f = c7
		goto b
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nf
	hW = Fn4253(m, l0, b+504, c, b+600)
	a = m.M
	if hW == -1 {
		aw = c
		goto n
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+40)))
	if hZ != 1 {
		bm = 0
		goto as
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+40)))
	bm = base.B2i32(h1 == 0)
as:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = c8
	c9 = c + 12
	h4 = *(*int32)(unsafe.Add(a, uint32(c9)))
	h5 = Fn1938(m, h4, b+616, b+552, b+620, c8)
	a = m.M
	if h5 == 0 {
		goto at
	}
au:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+620))
	h7 = m.G0
	az = h7 - 16
	m.G0 = az
	aA = Fn1789(m, h6, az+12)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if h8 == 0 {
		goto av
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, h9, 16876685)
	a = m.M
av:
	m.G0 = az + 16
	if aA == -1 {
		g = c
		goto c
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+552))
	da = 0
	ib = m.G0
	aa = ib - 16
	m.G0 = aa
	db = 12
	ic = *(*int32)(unsafe.Add(a, uint32(h3+db)))
	id = Fn1954(m, ic, ia, aa+db)
	a = m.M
	if id < da {
		goto u
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if dc == 0 {
		aB = da
		goto v
	}
	dd = Fn1790(m, dc)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < de {
		goto w
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = df
	if df != 0 {
		goto w
	}
	Fn2323(m, bn)
	a = m.M
w:
	if -1 < dd {
		aB = dd
		goto v
	}
	ie = Fn4469(m)
	a = m.M
	if ie != 0 {
		goto u
	}
	ig = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ig, 16868393)
	a = m.M
u:
	aB = -1
v:
	m.G0 = aa + 16
	if aB == -1 {
		g = c
		goto c
	}
	if aA&2 == 0 {
		goto aw
	}
	if (base.B2i32(aA&8 == 0)|bm)&1 != 0 {
		goto x
	}
y:
	iF = *(*int32)(unsafe.Add(a, uint32(c9)))
	iG = Fn1938(m, iF, b+616, b+552, b+620, 0)
	a = m.M
	if iG != 0 {
		goto au
	}
at:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if iH == 0 {
		goto ax
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(iI+28)))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	dL = 8
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+dL)))
	ns = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nt
	dM = 1
	dN = b + 440
	iL = m.G0
	dO = 16
	t = iL - dO
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	dP = bv + dL
	nu = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(t))) = nu
	bw = -1
	bx = bv + dO
	iM = *(*int32)(unsafe.Add(a, uint32(bx)))
	iN = Fn4148(m, t, iM+dM)
	a = m.M
	if iN == bw {
		by = bw
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	iO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+12))) = iO
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	dS = dR + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dS
	if dS == 0 {
		by = bw
		goto z
	}
	aE = dQ + dR*44
	*(*int32)(unsafe.Add(a, uint32(aE))) = 116
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = iK + dM
	nv = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(aE+8))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	*(*int64)(unsafe.Add(a, uint32(aE+16))) = nw
	by = 0
z:
	m.G0 = t + 16
	if by == -1 {
		g = c
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+28)))
	dT = iQ + 20
	iR = *(*int32)(unsafe.Add(a, uint32(dT)))
	aj = iR + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = aj
	if aj == -1 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = aj
	nx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ny
	aF = b + 424
	iS = m.G0
	ak = iS - 16
	m.G0 = ak
	dU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dV = dU + 36
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if bz < 21 {
		goto ay
	}
	nz = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = nA
	iT = Fn4243(m, l0, ak, 16813400, 0)
	a = m.M
	dW = -1
az:
	m.G0 = ak + 16
	if dW == -1 {
		g = c
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(iU+28)))
	nD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nE
	dX = b + 408
	iV = m.G0
	dY = 16
	u = iV - dY
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	dZ = bA + 8
	nF = *(*int64)(unsafe.Add(a, uint32(dZ)))
	*(*int64)(unsafe.Add(a, uint32(u))) = nF
	bB = -1
	bC = bA + dY
	iW = *(*int32)(unsafe.Add(a, uint32(bC)))
	iX = Fn4148(m, u, iW+1)
	a = m.M
	if iX == bB {
		bD = bB
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	iY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = iY
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	d2 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = d2
	if d2 == 0 {
		bD = bB
		goto A
	}
	aG = d0 + d1*44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 264
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = aj
	nG = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aG+8))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = nH
	bD = 0
A:
	m.G0 = u + 16
	if bD == -1 {
		g = c
		goto c
	}
ax:
	W = 1
B:
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eS
	if eS != 0 {
		goto C
	}
	Fn2323(m, c)
	a = m.M
C:
	if l2 != 0 {
		goto aA
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+12)))
	if jO == 0 {
		goto aB
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = og
	bZ = 0
	jP = Fn4228(m, l0, b+344, l4, bZ, bZ, l5, l6, bZ, W)
	a = m.M
	aQ = jP
o:
	if aQ < 0 {
		goto p
	}
	if ay == 0 {
		goto aC
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j6 == 0 {
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j7+28)))
	j8 = 0
	ox = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ox
	oy = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oy
	e7 = b + 248
	j9 = m.G0
	e8 = 16
	G = j9 - e8
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 429496729644
	e9 = b9 + 8
	oz = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(G))) = oz
	ca = -1
	cb = b9 + e8
	ka = *(*int32)(unsafe.Add(a, uint32(cb)))
	kb = Fn4148(m, G, ka+1)
	a = m.M
	if kb == ca {
		cc = ca
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	kc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+12))) = kc
	fb = *(*int32)(unsafe.Add(a, uint32(cb)))
	fc = fb + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fc
	if fc == 0 {
		cc = ca
		goto D
	}
	aR = fa + fb*44
	*(*int32)(unsafe.Add(a, uint32(aR))) = 262
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = j8
	oA = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(aR+8))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(e7)+8))
	*(*int64)(unsafe.Add(a, uint32(aR+16))) = oB
	cc = 0
D:
	m.G0 = G + 16
	if cc == -1 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fd = kd + 36
	ke = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ke + -1
	kf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+28)))
	fe = kg + 20
	kh = *(*int32)(unsafe.Add(a, uint32(fe)))
	ao = kh + 1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ao
	if ao == -1 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cd = *(*int32)(unsafe.Add(a, uint32(ki+28)))
	kj = 0
	oC = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oC
	oD = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oD
	ff = b + 232
	kk = m.G0
	fg = 16
	H = kk - fg
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	fh = cd + 8
	oE = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(H))) = oE
	ce = -1
	cf = cd + fg
	kl = *(*int32)(unsafe.Add(a, uint32(cf)))
	km = Fn4148(m, H, kl+1)
	a = m.M
	if km == ce {
		cg = ce
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	kn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(cd+12))) = kn
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	fk = fj + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fk
	if fk == 0 {
		cg = ce
		goto E
	}
	aS = fi + fj*44
	*(*int32)(unsafe.Add(a, uint32(aS))) = 260
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = ao
	oF = *(*int64)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(aS+8))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(ff)+8))
	*(*int64)(unsafe.Add(a, uint32(aS+16))) = oG
	cg = 0
E:
	m.G0 = H + 16
	if cg == -1 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(ko+28)))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+612))
	kp = m.G0
	i = kp - 16
	m.G0 = i
	fm = aT + 28
	aU = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aU
	fn = aT + 24
	kq = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(i))) = kq
	fo = -1
	kr = Fn4148(m, i, fl)
	a = m.M
	if kr == fo {
		fs = fo
		goto aD
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = ch
	fp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fp
	if fp <= aU {
		goto aE
	}
	fq = aU
	ci = ch + aU<<2
aF:
	*(*int32)(unsafe.Add(a, uint32(ci))) = -111
	fr = fq + 1
	ks = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if fr < ks {
		fq = fr
		ci = ci + 4
		goto aF
	}
aE:
	kt = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	*(*int32)(unsafe.Add(a, uint32(ch+fl<<2))) = kt
	fs = 0
aD:
	m.G0 = i + 16
	if fs == -1 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cj = *(*int32)(unsafe.Add(a, uint32(ku+28)))
	kv = 0
	oH = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oH
	oI = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oI
	ft = b + 216
	kw = m.G0
	fu = 16
	I = kw - fu
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 429496729644
	fv = cj + 8
	oJ = *(*int64)(unsafe.Add(a, uint32(fv)))
	*(*int64)(unsafe.Add(a, uint32(I))) = oJ
	ck = -1
	cl = cj + fu
	kx = *(*int32)(unsafe.Add(a, uint32(cl)))
	ky = Fn4148(m, I, kx+1)
	a = m.M
	if ky == ck {
		cm = ck
		goto F
	}
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	kz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(cj+12))) = kz
	fx = *(*int32)(unsafe.Add(a, uint32(cl)))
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = fy
	if fy == 0 {
		cm = ck
		goto F
	}
	aV = fw + fx*44
	*(*int32)(unsafe.Add(a, uint32(aV))) = 116
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = 2
	oK = *(*int64)(unsafe.Add(a, uint32(ft)))
	*(*int64)(unsafe.Add(a, uint32(aV+8))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(ft)+8))
	*(*int64)(unsafe.Add(a, uint32(aV+16))) = oL
	cm = 0
F:
	m.G0 = I + 16
	if cm == -1 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cn = *(*int32)(unsafe.Add(a, uint32(kA+28)))
	kB = 0
	oM = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oM
	oN = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oN
	fz = b + 200
	kC = m.G0
	fA = 16
	J = kC - fA
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 429496729644
	fB = cn + 8
	oO = *(*int64)(unsafe.Add(a, uint32(fB)))
	*(*int64)(unsafe.Add(a, uint32(J))) = oO
	co = -1
	cp = cn + fA
	kD = *(*int32)(unsafe.Add(a, uint32(cp)))
	kE = Fn4148(m, J, kD+1)
	a = m.M
	if kE == co {
		cq = co
		goto G
	}
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC
	kF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(cn+12))) = kF
	fD = *(*int32)(unsafe.Add(a, uint32(cp)))
	fE = fD + 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fE
	if fE == 0 {
		cq = co
		goto G
	}
	aW = fC + fD*44
	*(*int32)(unsafe.Add(a, uint32(aW))) = 29
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = kB
	oP = *(*int64)(unsafe.Add(a, uint32(fz)))
	*(*int64)(unsafe.Add(a, uint32(aW+8))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(fz)+8))
	*(*int64)(unsafe.Add(a, uint32(aW+16))) = oQ
	cq = 0
G:
	m.G0 = J + 16
	if cq == -1 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+600))
	cr = *(*int32)(unsafe.Add(a, uint32(kG+8)))
	kH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(kH+28)))
	oR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oS
	fF = 1
	fG = b + 184
	kI = m.G0
	fH = 16
	K = kI - fH
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 429496729644
	fI = cs + 8
	oT = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(K))) = oT
	ct = -1
	cu = cs + fH
	kJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	kK = Fn4148(m, K, kJ+fF)
	a = m.M
	if kK == ct {
		cv = ct
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	kL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(cs+12))) = kL
	fK = *(*int32)(unsafe.Add(a, uint32(cu)))
	fL = fK + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fL
	if fL == 0 {
		cv = ct
		goto H
	}
	aX = fJ + fK*44
	*(*int32)(unsafe.Add(a, uint32(aX))) = 116
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = cr + fF
	oU = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(aX+8))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(fG)+8))
	*(*int64)(unsafe.Add(a, uint32(aX+16))) = oV
	cv = 0
H:
	m.G0 = K + 16
	if cv == -1 {
		goto a
	}
	if cr+-1 < 0 {
		goto aG
	}
	fM = cr
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+600))
	aY = fM + -1
	kM = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM+87))))
	if kN&2 != 0 {
		goto aI
	}
	Fn4503(m, 16937432, 415)
	a = m.M
	aZ = 0
I:
	if aZ == 0 {
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT+736)))
	oW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oX
	fN = b + 168
	kV = m.G0
	ap = kV - 16
	m.G0 = ap
	fO = -1
	aq = Fn4260(m, l0, aZ)
	a = m.M
	if aq == 0 {
		cx = fO
		goto J
	}
	fP = Fn4234(m, kU, aq)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fQ {
		goto K
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fR
	if fR != 0 {
		goto K
	}
	Fn2323(m, aq)
	a = m.M
K:
	if fP < 0 {
		cx = fO
		goto J
	}
	kW = Fn4261(m, l0)
	a = m.M
	oY = *(*int64)(unsafe.Add(a, uint32(fN)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(fN)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = oZ
	kX = Fn5004(m, kW, 266, fP<<0|0, ap)
	a = m.M
	if kX == -1 {
		goto aJ
	}
	fS = 0
aK:
	cx = fS
J:
	m.G0 = ap + 16
	if cx == -1 {
		goto a
	}
	if 1 <= aY {
		fM = aY
		goto aH
	}
aG:
	kY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cy = *(*int32)(unsafe.Add(a, uint32(kY+28)))
	kZ = 0
	o0 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o0
	o1 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o1
	fT = b + 152
	k0 = m.G0
	fU = 16
	L = k0 - fU
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 429496729644
	fV = cy + 8
	o2 = *(*int64)(unsafe.Add(a, uint32(fV)))
	*(*int64)(unsafe.Add(a, uint32(L))) = o2
	cz = -1
	cA = cy + fU
	k1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	k2 = Fn4148(m, L, k1+1)
	a = m.M
	if k2 == cz {
		cB = cz
		goto L
	}
	fW = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	k3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(cy+12))) = k3
	fX = *(*int32)(unsafe.Add(a, uint32(cA)))
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fY
	if fY == 0 {
		cB = cz
		goto L
	}
	a0 = fW + fX*44
	*(*int32)(unsafe.Add(a, uint32(a0))) = 104
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = kZ
	o3 = *(*int64)(unsafe.Add(a, uint32(fT)))
	*(*int64)(unsafe.Add(a, uint32(a0+8))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(fT)+8))
	*(*int64)(unsafe.Add(a, uint32(a0+16))) = o4
	cB = 0
L:
	m.G0 = L + 16
	if cB == -1 {
		goto a
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k4+28)))
	k5 = m.G0
	j = k5 - 16
	m.G0 = j
	fZ = a1 + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a2
	f0 = a1 + 24
	k6 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k6
	f1 = -1
	k7 = Fn4148(m, j, ao)
	a = m.M
	if k7 == f1 {
		f5 = f1
		goto aL
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = cC
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f2
	if f2 <= a2 {
		goto aM
	}
	f3 = a2
	cD = cC + a2<<2
aN:
	*(*int32)(unsafe.Add(a, uint32(cD))) = -111
	f4 = f3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if f4 < k8 {
		f3 = f4
		cD = cD + 4
		goto aN
	}
aM:
	k9 = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	*(*int32)(unsafe.Add(a, uint32(cC+ao<<2))) = k9
	f5 = 0
aL:
	m.G0 = j + 16
	if f5 == -1 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o6
	a3 = b + 136
	f6 = b + 600
	la = m.G0
	k = la - 32
	m.G0 = k
	lb = *(*int32)(unsafe.Add(a, uint32(f6)))
	cE = *(*int32)(unsafe.Add(a, uint32(lb+8)))
	lc = Fn4261(m, l0)
	a = m.M
	o7 = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = o8
	f7 = -1
	ld = Fn5004(m, lc, 116, cE+1, k+16)
	a = m.M
	if ld == f7 {
		ar = f7
		goto i
	}
	if 0 <= cE+-1 {
		goto aO
	}
	ar = 0
i:
	m.G0 = k + 32
	if ar == -1 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if a4 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gd
	if gd != 0 {
		goto h
	}
	Fn2323(m, a4)
	a = m.M
h:
	pb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pc
	ge = 0
	li = m.G0
	l = li - 16
	m.G0 = l
	gf = l0 + 48
	lj = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = lj + 40
	lk = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = lk + -1
	gh = b + 604
	ll = *(*int32)(unsafe.Add(a, uint32(gh)))
	if ll == ge {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
aP:
	lm = *(*int32)(unsafe.Add(a, uint32(gh)))
	ln = Fn1939(m, lm, l+4, l+12, l+8)
	a = m.M
	if ln == 0 {
		goto aQ
	}
	lo = *(*int32)(unsafe.Add(a, uint32(gf)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp+12)))
	lr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(l)+8))
	lt = Fn1964(m, lq, lr, ls)
	a = m.M
	if lt == 0 {
		goto aP
	}
	n = -1
d:
	m.G0 = l + 16
	if n == -1 {
		goto a
	}
	f = ge
b:
	m.G0 = b + 640
	return f
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bj == 0 {
		goto q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hx {
		goto q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hy
	if hy != 0 {
		goto q
	}
	Fn2323(m, bj)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bk == 0 {
		goto r
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto r
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto r
	}
	Fn2323(m, bk)
	a = m.M
r:
	hB = -1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if bl == 0 {
		f = hB
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hC {
		f = hB
		goto b
	}
	c2 = -1
	hD = hC + c2
	*(*int32)(unsafe.Add(a, uint32(bl))) = hD
	if hD != 0 {
		f = c2
		goto b
	}
	Fn2323(m, bl)
	a = m.M
	f = c2
	goto b
ap:
	c3 = 12
	hL = *(*int32)(unsafe.Add(a, uint32(hJ+c3)))
	hM = Fn1954(m, hL, Y, ax+c3)
	a = m.M
	if hM != 0 {
		goto aR
	}
	hN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, hN, 16778734)
	a = m.M
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c4 {
		goto M
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c5
	if c5 != 0 {
		goto M
	}
	Fn2323(m, Y)
	a = m.M
M:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	c = hO
	goto aq
N:
	Fn2323(m, hw)
	a = m.M
	goto a
aS:
	if 1073741823 < bb {
		goto a
	}
	hv = bb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hv
	if hv != 0 {
		goto a
	}
	hw = O
	goto N
n:
	ht = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ht {
		goto a
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hu
	if hu == 0 {
		hw = aw
		goto N
	}
	goto a
c:
	if g == 0 {
		goto a
	}
	aw = g
	goto n
g:
	mZ = Fn4477(m)
	a = m.M
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if m0 != 1 {
		r = 0
		goto O
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bi = *(*int32)(unsafe.Add(a, uint32(m1+28)))
	hn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hn {
		r = bi
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hn + 1
	r = bi
O:
	c0 = l0 + 48
	m2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	Fn4239(m, m2)
	a = m.M
	ho = l0 + 52
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	m3 = *(*int32)(unsafe.Add(a, uint32(hp+8)))
	c1 = m3 + -1
	if c1 < 0 {
		goto aT
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(hp+12)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4+c1<<2)))
	m6 = Fn928(m, m5, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0))) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(ho)))
	m8 = Fn515(m, m7, c1)
	a = m.M
	if -1 < m8 {
		goto aU
	}
	Fn4471(m, 16867495, 0)
	a = m.M
aU:
	if r == 0 {
		goto j
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	na = *(*int32)(unsafe.Add(a, uint32(m9+28)))
	nb = Fn5008(m, na, r)
	a = m.M
	if -1 < nb {
		goto s
	}
	Fn4471(m, 16912141, 0)
	a = m.M
s:
	hr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hr {
		goto j
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hs
	if hs != 0 {
		goto j
	}
	Fn2323(m, r)
	a = m.M
j:
	Fn4456(m, mZ)
	a = m.M
	g = av
	goto c
ar:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 1
	d3 = 0
	iZ = m.G0
	d = iZ - 80
	m.G0 = d
	d4 = -1
	i0 = Fn4237(m, l0, l3, 5, l1, h, d3, b+552)
	a = m.M
	if i0 == d4 {
		bF = d4
		goto P
	}
	i1 = Fn4233(m, l0)
	a = m.M
	if i1 < 0 {
		goto k
	}
	i2 = Fn4266(m, l0)
	a = m.M
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2+52))))
	if i3&3 == 0 {
		goto aV
	}
	i4 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	hE = -1
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = hE
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hE
	nI = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = nI
	d5 = 0
	i5 = Fn5004(m, i4, 32, d5, d+48)
	a = m.M
	if i5 < d5 {
		goto k
	}
	i6 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	hF = -1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hF
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hF
	nJ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = nJ
	d6 = 0
	i7 = Fn5004(m, i6, 29, d6, d+32)
	a = m.M
	if i7 < d6 {
		goto k
	}
aV:
	i8 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hG
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hG
	nK = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = nK
	bE = 0
	i9 = Fn5004(m, i8, 128, bE, d+16)
	a = m.M
	if i9 < bE {
		goto k
	}
	bF = bE
P:
	m.G0 = d + 80
	if bF < 0 {
		aw = c
		goto n
	}
	if l2 != 0 {
		W = d3
		goto B
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	v = *(*int32)(unsafe.Add(a, uint32(ja+28)))
	bG = 0
	nL = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nL
	nM = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nM
	d7 = b + 392
	jb = m.G0
	d8 = 16
	w = jb - d8
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	d9 = v + 8
	nN = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = nN
	bH = -1
	bI = v + d8
	jc = *(*int32)(unsafe.Add(a, uint32(bI)))
	jd = Fn4148(m, w, jc+1)
	a = m.M
	if jd == bH {
		bM = bH
		goto Q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	je = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = je
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	eb = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eb
	if eb == 0 {
		bM = bH
		goto Q
	}
	ec = bJ + -1
	if ec < bG {
		al = ea
		goto aW
	}
	bK = bJ * 44
	ed = ec
aX:
	jf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	x = jf + bK
	ee = -44
	T = x + ee
	jg = *(*int32)(unsafe.Add(a, uint32(T)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = jg
	nO = *(*int64)(unsafe.Add(a, uint32(T)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(x))) = nS
	ef = ed + -1
	if bG <= ef {
		bK = bK + ee
		ed = ef
		goto aX
	}
	jh = *(*int32)(unsafe.Add(a, uint32(v+8)))
	al = jh
aW:
	nT = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	*(*int64)(unsafe.Add(a, uint32(al+16))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(al+8))) = nU
	*(*int32)(unsafe.Add(a, uint32(al+0))) = 128
	*(*int32)(unsafe.Add(a, uint32(al+4))) = 4
	eg = v + 28
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if eh < 1 {
		goto aY
	}
	ji = *(*int32)(unsafe.Add(a, uint32(v+24)))
	ei = eh
	aH = ji
	ej = 0
aZ:
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ek < bG {
		bL = ei
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek + 1
	jj = *(*int32)(unsafe.Add(a, uint32(eg)))
	bL = jj
a0:
	el = ej + 1
	if el < bL {
		ei = bL
		aH = aH + 4
		ej = el
		goto aZ
	}
aY:
	bM = 0
Q:
	m.G0 = w + 16
	if bM < 0 {
		av = c
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(jk+28)))
	aI = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	jl = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jo
	nV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nW
	aJ = 1
	em = b + 376
	jp = m.G0
	en = 16
	z = jp - en
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	eo = y + 8
	nX = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(z))) = nX
	bN = -1
	bO = y + en
	jq = *(*int32)(unsafe.Add(a, uint32(bO)))
	jr = Fn4148(m, z, jq+aJ)
	a = m.M
	if jr == bN {
		bS = bN
		goto R
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	js = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = js
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	eq = bP + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eq
	if eq == 0 {
		bS = bN
		goto R
	}
	er = bP + -1
	if er < aJ {
		am = ep
		goto a1
	}
	bQ = bP * 44
	es = er
a2:
	jt = *(*int32)(unsafe.Add(a, uint32(y+8)))
	A = jt + bQ
	et = -44
	U = A + et
	ju = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = ju
	nY = *(*int64)(unsafe.Add(a, uint32(U)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(A))) = n2
	eu = es + -1
	if aJ <= eu {
		bQ = bQ + et
		es = eu
		goto a2
	}
	jv = *(*int32)(unsafe.Add(a, uint32(y+8)))
	am = jv
a1:
	n3 = *(*int64)(unsafe.Add(a, uint32(em)+8))
	*(*int64)(unsafe.Add(a, uint32(am+60))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(am+52))) = n4
	*(*int32)(unsafe.Add(a, uint32(am+44))) = 83
	*(*int32)(unsafe.Add(a, uint32(am+48))) = 0
	ev = y + 28
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew < 1 {
		goto a3
	}
	jw = *(*int32)(unsafe.Add(a, uint32(y+24)))
	ex = ew
	aK = jw
	ey = 0
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ez < aJ {
		bR = ex
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ez + 1
	jx = *(*int32)(unsafe.Add(a, uint32(ev)))
	bR = jx
a5:
	eA = ey + 1
	if eA < bR {
		ex = bR
		aK = aK + 4
		ey = eA
		goto a4
	}
a3:
	bS = 0
R:
	m.G0 = z + 16
	if bS < 0 {
		av = c
		goto g
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = *(*int32)(unsafe.Add(a, uint32(jy+28)))
	aL = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	jz = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n6
	aM = 2
	if jD != 0 {
		goto a6
	}
	eB = 70
a7:
	eC = b + 360
	jE = m.G0
	eD = 16
	C = jE - eD
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	eE = B + 8
	n7 = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(C))) = n7
	bT = -1
	bU = B + eD
	jF = *(*int32)(unsafe.Add(a, uint32(bU)))
	jG = Fn4148(m, C, jF+1)
	a = m.M
	if jG == bT {
		bY = bT
		goto S
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	jH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = jH
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	eG = bV + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eG
	if eG == 0 {
		bY = bT
		goto S
	}
	eH = bV + -1
	if eH < aM {
		an = eF
		goto a8
	}
	bW = bV * 44
	eI = eH
a9:
	jI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	D = jI + bW
	eJ = -44
	V = D + eJ
	jJ = *(*int32)(unsafe.Add(a, uint32(V)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = jJ
	n8 = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(D))) = oc
	eK = eI + -1
	if aM <= eK {
		bW = bW + eJ
		eI = eK
		goto a9
	}
	jK = *(*int32)(unsafe.Add(a, uint32(B+8)))
	an = jK
a8:
	od = *(*int64)(unsafe.Add(a, uint32(eC)+8))
	*(*int64)(unsafe.Add(a, uint32(an+104))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(an+96))) = oe
	*(*int32)(unsafe.Add(a, uint32(an+88))) = eB
	*(*int32)(unsafe.Add(a, uint32(an+92))) = 0
	eL = B + 28
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM < 1 {
		goto ba
	}
	jL = *(*int32)(unsafe.Add(a, uint32(B+24)))
	eN = eM
	aN = jL
	eO = 0
bb:
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eP < aM {
		bX = eN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eP + 1
	jM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bX = jM
bc:
	eQ = eO + 1
	if eQ < bX {
		eN = bX
		aN = aN + 4
		eO = eQ
		goto bb
	}
ba:
	bY = 0
S:
	m.G0 = C + 16
	if bY <= -1 {
		av = c
		goto g
	}
	W = aM
	goto B
x:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ih != 0 {
		goto bd
	}
	dg = 0
	dh = 0
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	if aD == dh {
		goto be
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10]))) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11]))) = ij + -1
	Fn2386(m, aD)
	a = m.M
	s = aD
bf:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	dj = *(*int32)(unsafe.Add(a, _consts[9]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+3836)))
	dl = dk + 4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bo = s + -8
	*(*int32)(unsafe.Add(a, uint32(dm))) = bo
	dn = s + -4
	ik = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm | ik&3
	*(*int32)(unsafe.Add(a, uint32(s+16))) = dg
	*(*int32)(unsafe.Add(a, uint32(s+8))) = dg
	do = dj + 3824
	il = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = il + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dk
	*(*int32)(unsafe.Add(a, uint32(dl))) = bo
	bp = s
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	if bp == 0 {
		g = c
		goto c
	}
bd:
	im = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	in = *(*int32)(unsafe.Add(a, uint32(im+736)))
	ng = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nh
	dp = b + 488
	io = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ip = m.G0
	ab = ip - 16
	m.G0 = ab
	dq = -1
	ac = Fn4260(m, l0, io)
	a = m.M
	if ac == 0 {
		bq = dq
		goto T
	}
	dr = Fn4234(m, in, ac)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ds {
		goto U
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt
	if dt != 0 {
		goto U
	}
	Fn2323(m, ac)
	a = m.M
U:
	if dr < 0 {
		bq = dq
		goto T
	}
	iq = Fn4261(m, l0)
	a = m.M
	ni = *(*int64)(unsafe.Add(a, uint32(dp)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(dp)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = nj
	ir = Fn5004(m, iq, 84, dr<<0|0, ab)
	a = m.M
	if ir == -1 {
		goto bh
	}
	du = 0
bi:
	bq = du
T:
	m.G0 = ab + 16
	if bq == -1 {
		g = c
		goto c
	}
	if aA&61440 != 20480 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aB&61440 != 16384 {
		goto bj
	}
	is = *(*int32)(unsafe.Add(a, uint32(dv+744)))
	nk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nl
	dx = b + 456
	it = m.G0
	ad = it - 16
	m.G0 = ad
	dy = -1
	ae = Fn4260(m, l0, dw)
	a = m.M
	if ae == 0 {
		br = dy
		goto V
	}
	dz = Fn4234(m, is, ae)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dA {
		goto W
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dB
	if dB != 0 {
		goto W
	}
	Fn2323(m, ae)
	a = m.M
W:
	if dz < 0 {
		br = dy
		goto V
	}
	iu = Fn4261(m, l0)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(dx)+8))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = nn
	iv = Fn5004(m, iu, 96, dz<<0|0, ad)
	a = m.M
	if iv == -1 {
		goto bk
	}
	dC = 0
bl:
	br = dC
V:
	m.G0 = ad + 16
	if br != -1 {
		goto t
	}
	g = c
	goto c
aw:
	if bm == 0 {
		goto y
	}
	goto x
bm:
	bp = dh
	goto bg
be:
	di = Fn4588(m, 19608672)
	a = m.M
	if di == 0 {
		goto bm
	}
	s = di
	goto bf
bh:
	du = -1
	goto bi
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+600))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ai == 0 {
		goto X
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA+84)))
	if iB&33554432 == 0 {
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ + 1
bn:
	iC = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	dK = ah + 8
	bt = *(*int32)(unsafe.Add(a, uint32(dK)))
	if iC <= bt {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = bt + 1
	iD = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	*(*int32)(unsafe.Add(a, uint32(iD+bt<<2))) = ai
	bu = 0
Y:
	if bu < 0 {
		g = c
		goto c
	}
	goto y
bj:
	iw = *(*int32)(unsafe.Add(a, uint32(dv+740)))
	no = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = np
	dD = b + 472
	ix = m.G0
	af = ix - 16
	m.G0 = af
	dE = -1
	ag = Fn4260(m, l0, dw)
	a = m.M
	if ag == 0 {
		bs = dE
		goto Z
	}
	dF = Fn4234(m, iw, ag)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto aa
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto aa
	}
	Fn2323(m, ag)
	a = m.M
aa:
	if dF < 0 {
		bs = dE
		goto Z
	}
	iy = Fn4261(m, l0)
	a = m.M
	nq = *(*int64)(unsafe.Add(a, uint32(dD)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(af))) = nr
	iz = Fn5004(m, iy, 96, dF<<0|0, af)
	a = m.M
	if iz == -1 {
		goto bp
	}
	dI = 0
bq:
	bs = dI
Z:
	m.G0 = af + 16
	if bs == -1 {
		g = c
		goto c
	}
	goto t
bk:
	dC = -1
	goto bl
bp:
	dI = -1
	goto bq
X:
	Fn4503(m, 16937432, 569)
	a = m.M
	bu = -1
	goto Y
bo:
	iE = Fn1700(m, ah, ai)
	a = m.M
	bu = iE
	goto Y
ay:
	*(*int32)(unsafe.Add(a, uint32(dV))) = bz + 1
	S = dU + bz<<5
	*(*int32)(unsafe.Add(a, uint32(S+52))) = aj
	*(*int32)(unsafe.Add(a, uint32(S+48))) = 13
	nB = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(S+56))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(S+64))) = nC
	*(*int32)(unsafe.Add(a, uint32(S+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(S+72))) = -1
	dW = 0
	goto az
k:
	Fn4241(m, l0)
	a = m.M
	bF = -1
	goto P
a6:
	eB = 14
	goto a7
p:
	if ay != 0 {
		goto a
	}
	av = 0
	goto g
aA:
	jR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b1 = *(*int32)(unsafe.Add(a, uint32(jR+28)))
	oj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ok
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[12]))))
	eT = b + 312
	jT = m.G0
	eU = 16
	E = jT - eU
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	eV = b1 + 8
	ol = *(*int64)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ol
	b2 = -1
	b3 = b1 + eU
	jU = *(*int32)(unsafe.Add(a, uint32(b3)))
	jV = Fn4148(m, E, jU+1)
	a = m.M
	if jV == b2 {
		b4 = b2
		goto ab
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	jW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b1+12))) = jW
	eX = *(*int32)(unsafe.Add(a, uint32(b3)))
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eY
	if eY == 0 {
		b4 = b2
		goto ab
	}
	aO = eW + eX*44
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = 0
	om = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(aO+8))) = om
	on = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(aO+16))) = on
	b4 = 0
ab:
	m.G0 = E + 16
	if b4 == -1 {
		goto p
	}
	if ay == 0 {
		goto br
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(jX+28)))
	oo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = op
	eZ = b + 296
	jY = m.G0
	e0 = 16
	F = jY - e0
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	e1 = b5 + 8
	oq = *(*int64)(unsafe.Add(a, uint32(e1)))
	*(*int64)(unsafe.Add(a, uint32(F))) = oq
	b6 = -1
	b7 = b5 + e0
	jZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	j0 = Fn4148(m, F, jZ+1)
	a = m.M
	if j0 == b6 {
		b8 = b6
		goto ac
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	j1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b5+12))) = j1
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	e4 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = e4
	if e4 == 0 {
		b8 = b6
		goto ac
	}
	aP = e2 + e3*44
	*(*int32)(unsafe.Add(a, uint32(aP))) = 116
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 2
	or = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = or
	os = *(*int64)(unsafe.Add(a, uint32(eZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aP+16))) = os
	b8 = 0
ac:
	m.G0 = F + 16
	if b8 == -1 {
		goto p
	}
br:
	j2 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+12)))
	if j3 == 0 {
		goto bs
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ou
	e5 = 0
	j4 = Fn4228(m, l0, b+280, l4, e5, e5, l5, l6, l2, W)
	a = m.M
	aQ = j4
	goto o
aB:
	oh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oi
	b0 = 0
	jQ = Fn4229(m, l0, b+328, l4, b0, b0, l5, l6, b0, W)
	a = m.M
	aQ = jQ
	goto o
bs:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ow
	e6 = 0
	j5 = Fn4229(m, l0, b+264, l4, e6, e6, l5, l6, l2, W)
	a = m.M
	aQ = j5
	goto o
aC:
	if l2 == 0 {
		goto bt
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cH = *(*int32)(unsafe.Add(a, uint32(lA+28)))
	lB = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	lC = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	lD = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	lE = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = lC
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = lB
	pd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pe
	a7 = -1
	gt = b + 104
	lF = m.G0
	gu = 16
	N = lF - gu
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 429496729644
	gv = cH + 8
	pf = *(*int64)(unsafe.Add(a, uint32(gv)))
	*(*int64)(unsafe.Add(a, uint32(N))) = pf
	cI = cH + gu
	lG = *(*int32)(unsafe.Add(a, uint32(cI)))
	lH = Fn4148(m, N, lG+1)
	a = m.M
	if lH == a7 {
		cJ = a7
		goto ad
	}
	gw = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	lI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(cH+12))) = lI
	gx = *(*int32)(unsafe.Add(a, uint32(cI)))
	gy = gx + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gy
	if gy == 0 {
		cJ = a7
		goto ad
	}
	a8 = gw + gx*44
	*(*int32)(unsafe.Add(a, uint32(a8))) = 33
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = 0
	pg = *(*int64)(unsafe.Add(a, uint32(gt)))
	*(*int64)(unsafe.Add(a, uint32(a8+8))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(gt)+8))
	*(*int64)(unsafe.Add(a, uint32(a8+16))) = ph
	cJ = 0
ad:
	m.G0 = N + 16
	if -1 < cJ {
		goto ae
	}
	lJ = Fn4477(m)
	a = m.M
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if lK != 1 {
		o = 0
		goto af
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a9 = *(*int32)(unsafe.Add(a, uint32(lL+28)))
	gz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gz {
		o = a9
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gz + 1
	o = a9
af:
	cK = l0 + 48
	lM = *(*int32)(unsafe.Add(a, uint32(cK)))
	Fn4239(m, lM)
	a = m.M
	gA = l0 + 52
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	lN = *(*int32)(unsafe.Add(a, uint32(gB+8)))
	cL = lN + -1
	if cL < 0 {
		goto bu
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gB+12)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO+cL<<2)))
	lQ = Fn928(m, lP, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK))) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(gA)))
	lS = Fn515(m, lR, cL)
	a = m.M
	if -1 < lS {
		goto bv
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bv:
	if o == 0 {
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT+28)))
	lV = Fn5008(m, lU, o)
	a = m.M
	if -1 < lV {
		goto ag
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ag:
	gD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gD {
		goto l
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gE
	if gE != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	Fn4456(m, lJ)
	a = m.M
	f = a7
	goto b
aI:
	kO = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	if !(uint32(aY) < uint32(kO)) {
		kP = 0
		kQ = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4462(m, kQ, 19697728)
		a = m.M
		aZ = kP
		goto I
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+aY<<2)))
	aZ = kS
	goto I
aJ:
	fS = -1
	goto aK
aO:
	cF = cE
bw:
	f8 = -1
	le = *(*int32)(unsafe.Add(a, uint32(f6)))
	f9 = Fn1694(m, le, cF+f8)
	a = m.M
	if f9 == 0 {
		ar = f8
		goto i
	}
	lf = Fn4272(m, l0)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(lf+16)))
	o9 = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(k))) = pa
	ga = -1
	lh = Fn4170(m, l0, k, 266, lg, f9)
	a = m.M
	if lh == ga {
		ar = ga
		goto i
	}
	gb = cF + -1
	if 1 <= gb {
		cF = gb
		goto bw
	}
	ar = 0
	goto i
f:
	gl = 0
	cG = b + 608
	lu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lu == gl {
		n = gl
		goto d
	}
bx:
	lv = *(*int32)(unsafe.Add(a, uint32(cG)))
	lw = Fn2683(m, lv)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lw < 1 {
		goto by
	}
	gm = -1
	at = Fn2694(m, as)
	a = m.M
	if at == 0 {
		n = gm
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx+748)))
	lz = Fn1964(m, ly, at, 19571624)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gn {
		goto ah
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gp
	if gp != 0 {
		goto ah
	}
	Fn2323(m, at)
	a = m.M
ah:
	if lz == 0 {
		goto bx
	}
	n = gm
	goto d
aQ:
	gi = b + 604
	a5 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if a5 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gk
	if gk != 0 {
		goto f
	}
	Fn2323(m, a5)
	a = m.M
	goto f
by:
	gq = 0
	if as == gq {
		n = gq
		goto d
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b+608))) = a6
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		n = a6
		goto d
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		n = a6
		goto d
	}
	Fn2323(m, as)
	a = m.M
	n = a6
	goto d
ae:
	gP = 1
	O = Fn4274(m, l0, gP)
	a = m.M
	mm = Fn4477(m)
	a = m.M
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if mn != gP {
		q = 0
		goto ai
	}
	mo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(mo+28)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gQ {
		q = ba
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gQ + 1
	q = ba
ai:
	cP = l0 + 48
	mp = *(*int32)(unsafe.Add(a, uint32(cP)))
	Fn4239(m, mp)
	a = m.M
	gR = l0 + 52
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	mq = *(*int32)(unsafe.Add(a, uint32(gS+8)))
	cQ = mq + -1
	if cQ < 0 {
		goto bz
	}
	mr = *(*int32)(unsafe.Add(a, uint32(gS+12)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr+cQ<<2)))
	mt = Fn928(m, ms, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP))) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(gR)))
	mv = Fn515(m, mu, cQ)
	a = m.M
	if -1 < mv {
		goto bA
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bA:
	if q == 0 {
		goto m
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw+28)))
	my = Fn5008(m, mx, q)
	a = m.M
	if -1 < my {
		goto aj
	}
	Fn4471(m, 16912141, 0)
	a = m.M
aj:
	gU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gU {
		goto m
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gV
	if gV != 0 {
		goto m
	}
	Fn2323(m, q)
	a = m.M
m:
	Fn4456(m, mm)
	a = m.M
	if O == 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = mC
	ps = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pt
	gW = 0
	mD = Fn4190(m, l0, b+88, O, gW)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if mD < gW {
		goto aS
	}
	if 1073741823 < bb {
		goto ak
	}
	gX = bb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gX
	if gX != 0 {
		goto ak
	}
	Fn2323(m, O)
	a = m.M
ak:
	gY = -1
	mE = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	mF = Fn4150(m, l0, mE)
	a = m.M
	if mF == gY {
		f = gY
		goto b
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cR = *(*int32)(unsafe.Add(a, uint32(mG+28)))
	pu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pv
	bc = -1
	gZ = b + 72
	mH = m.G0
	g0 = 16
	P = mH - g0
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 429496729644
	g1 = cR + 8
	pw = *(*int64)(unsafe.Add(a, uint32(g1)))
	*(*int64)(unsafe.Add(a, uint32(P))) = pw
	cS = cR + g0
	mI = *(*int32)(unsafe.Add(a, uint32(cS)))
	mJ = Fn4148(m, P, mI+1)
	a = m.M
	if mJ == bc {
		cT = bc
		goto al
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	mK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(cR+12))) = mK
	g3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	g4 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = g4
	if g4 == 0 {
		cT = bc
		goto al
	}
	bd = g2 + g3*44
	*(*int32)(unsafe.Add(a, uint32(bd))) = 50
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = 0
	px = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(bd+8))) = px
	py = *(*int64)(unsafe.Add(a, uint32(gZ)+8))
	*(*int64)(unsafe.Add(a, uint32(bd+16))) = py
	cT = 0
al:
	m.G0 = P + 16
	if cT == -1 {
		f = bc
		goto b
	}
	if l2 == 0 {
		goto am
	}
	if hS&2 == 0 {
		goto am
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cU = *(*int32)(unsafe.Add(a, uint32(mL+28)))
	pz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pA
	be = -1
	g5 = b + 56
	mM = m.G0
	g6 = 16
	Q = mM - g6
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 429496729644
	g7 = cU + 8
	pB = *(*int64)(unsafe.Add(a, uint32(g7)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = pB
	cV = cU + g6
	mN = *(*int32)(unsafe.Add(a, uint32(cV)))
	mO = Fn4148(m, Q, mN+1)
	a = m.M
	if mO == be {
		cW = be
		goto an
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	mP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(cU+12))) = mP
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ha
	if ha == 0 {
		cW = be
		goto an
	}
	bf = g8 + g9*44
	*(*int32)(unsafe.Add(a, uint32(bf))) = 69
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = 0
	pC = *(*int64)(unsafe.Add(a, uint32(g5)))
	*(*int64)(unsafe.Add(a, uint32(bf+8))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(g5)+8))
	*(*int64)(unsafe.Add(a, uint32(bf+16))) = pD
	cW = 0
an:
	m.G0 = Q + 16
	if cW == -1 {
		f = be
		goto b
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cX = *(*int32)(unsafe.Add(a, uint32(mQ+28)))
	pE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pF
	bg = -1
	hb = b + 40
	mR = m.G0
	hc = 16
	R = mR - hc
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 429496729644
	hd = cX + 8
	pG = *(*int64)(unsafe.Add(a, uint32(hd)))
	*(*int64)(unsafe.Add(a, uint32(R))) = pG
	cY = cX + hc
	mS = *(*int32)(unsafe.Add(a, uint32(cY)))
	mT = Fn4148(m, R, mS+1)
	a = m.M
	if mT == bg {
		cZ = bg
		goto ao
	}
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	mU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(cX+12))) = mU
	hf = *(*int32)(unsafe.Add(a, uint32(cY)))
	hg = hf + 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hg
	if hg == 0 {
		cZ = bg
		goto ao
	}
	bh = he + hf*44
	*(*int32)(unsafe.Add(a, uint32(bh))) = 31
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = 0
	pH = *(*int64)(unsafe.Add(a, uint32(hb)))
	*(*int64)(unsafe.Add(a, uint32(bh+8))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(hb)+8))
	*(*int64)(unsafe.Add(a, uint32(bh+16))) = pI
	cZ = 0
ao:
	m.G0 = R + 16
	if cZ == -1 {
		f = bg
		goto b
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pK
	hh = b + 24
	mV = m.G0
	au = mV - 16
	m.G0 = au
	hi = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= hi {
		goto bB
	}
	hl = -1
bC:
	m.G0 = au + 16
	if hl == -1 {
		f = -1
		goto b
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pO
	hm = -1
	mY = Fn4161(m, l0, b+8, 1)
	a = m.M
	if mY == hm {
		f = hm
		goto b
	}
am:
	f = 0
	goto b
bt:
	lW = m.G0
	e = lW - 128
	m.G0 = e
	gF = -1
	lX = Fn4261(m, l0)
	a = m.M
	cM = Fn5001(m, lX)
	a = m.M
	if cM == gF {
		p = gF
		goto e
	}
	gG = Fn4261(m, l0)
	a = m.M
	cN = 1
bD:
	Fn5006(m, e+84, gG, cN+-1)
	a = m.M
	gH = cN + 1
	lY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if lY != 32 {
		cN = gH
		goto bD
	}
	lZ = 0
	pi = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = pi
	pj = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = pj
	cO = -1
	l7 = Fn5005(m, gG, gH, 263, cM, e+64)
	a = m.M
	if l7 == cO {
		p = cO
		goto e
	}
	gI = Fn4235(m, l0, 19619644)
	a = m.M
	if gI < 0 {
		p = cO
		goto e
	}
	l8 = Fn4261(m, l0)
	a = m.M
	l9 = 0
	pk = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = pk
	pl = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = pl
	gJ = -1
	ma = Fn5004(m, l8, 81, gI, e+48)
	a = m.M
	if ma == gJ {
		p = gJ
		goto e
	}
	mb = Fn4261(m, l0)
	a = m.M
	mc = 0
	pm = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = pm
	pn = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = pn
	gK = -1
	md = Fn5004(m, mb, 33, mc, e+32)
	a = m.M
	if md == gK {
		p = gK
		goto e
	}
	gL = -1
	me = Fn4261(m, l0)
	a = m.M
	mf = Fn5002(m, me, cM)
	a = m.M
	if mf == gL {
		p = gL
		goto e
	}
	mg = Fn4261(m, l0)
	a = m.M
	mh = 0
	po = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = po
	pp = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = pp
	gM = -1
	mi = Fn5004(m, mg, 51, 3, e+16)
	a = m.M
	if mi == gM {
		p = gM
		goto e
	}
	mj = Fn4261(m, l0)
	a = m.M
	mk = 0
	pq = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = pq
	pr = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e))) = pr
	gN = -1
	ml = Fn5004(m, mj, 104, 1, e)
	a = m.M
	if ml == gN {
		goto bE
	}
	gO = mk
bF:
	p = gO
e:
	m.G0 = e + 128
	if p < 0 {
		av = 0
		goto g
	}
	goto ae
bu:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(cK))) = gC
	if o == gC {
		goto l
	}
	goto ag
bE:
	gO = gN
	goto bF
bz:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(cP))) = gT
	if q == gT {
		goto m
	}
	goto aj
bB:
	mW = Fn4261(m, l0)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(hh)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(hh)))
	*(*int64)(unsafe.Add(a, uint32(au))) = pM
	hj = -1
	mX = Fn5004(m, mW, 81, hi, au)
	a = m.M
	if mX == hj {
		goto bG
	}
	hk = 0
bH:
	hl = hk
	goto bC
bG:
	hk = hj
	goto bH
aT:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(c0))) = hq
	if r == hq {
		goto j
	}
	goto s
	goto s
}
func Fn4162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ca, b, cb, cc, cd, ce, aI, cf, aJ, cg, ch, aK, aL, ci, aM, aN int32
	var cj, ck, cl, aO, cm, cn, aP, g, co, d, cp, cq, cr, cs, ct, cu int32
	var cv, cw, l, cx, cy, cz, y, aQ, aR, D, cA, cB, aS, cC, z, E int32
	var aT, cD, cE, cF, cG, ac, F, aU, cH, aV, n, aW, ad, cI, cJ, aX int32
	var cK, aY, aZ, G, ae, cL, af, H, a0, cM, a1, o, a2, ag, cN, cO int32
	var a3, cP, a4, a5, I, ah, cQ, cR, a6, h, cS, e, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, p, c1, c2, c3, A, a7, a8, c4, ai, J, a9, ba int32
	var c5, bb, q, bc, aj, c6, c7, bd, c8, be, bf, K, ak, c9, al, L int32
	var bg, da, bh, r, bi, am, db, dc, bj, dd, bk, bl, N, an, de, ao int32
	var O, bm, df, bn, s, bo, ap, dg, dh, bp, di, bq, br, P, aq, dj int32
	var ar, Q, bs, dk, bt, t, bu, as, dl, dm, bv, dn, bw, bx, R, at int32
	var by, bz, do, bA, dp, dq, bB, dr, ds, bC, i, dt, f, du, dv, dw int32
	var dx, dy, dz, dA, dB, u, dC, dD, dE, B, bD, bE, dF, dG, bF, dH int32
	var C, dI, au, dJ, S, bG, dK, bH, v, bI, av, dL, dM, bJ, dN, bK int32
	var bL, T, aw, dO, U, dP, j, bM, V, bN, dQ, bO, dR, ax, bP, bQ int32
	var ay, bR, dS, dT, bS, dU, az, W, aA, bT, dV, w, bU, aB, dW, dX int32
	var bV, dY, bW, bX, X, aC, dZ, aD, Y, d0, bY, x, bZ, aE, d1, d2 int32
	var b0, d3, b1, b2, Z, aF, d4, aa, d5, k, b3, ab, b4, d6, b5, d7 int32
	var aG, b6, b7, aH, b8, d8, d9, b9, c int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs int64
	_ = dJ
	ca = m.G0
	b = ca - 208
	m.G0 = b
	cb = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	aI = -1
	cf = Fn4218(m, l0, l1)
	a = m.M
	if cf == aI {
		c = aI
		goto a
	}
	aJ = -1
	cg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ch = Fn4150(m, l0, cg)
	a = m.M
	if ch == aJ {
		c = aJ
		goto a
	}
	aK = -1
	aL = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aL == 0 {
		D = aK
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = ci + -1
	if aM != 0 {
		D = aM
		goto h
	}
	aN = -1
	cj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	cl = Fn4150(m, l0, ck)
	a = m.M
	if cl == aN {
		c = aN
		goto a
	}
	aO = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l1+aO)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+aO)))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eb
	aP = -1
	g = b + 176
	co = m.G0
	d = co - 80
	m.G0 = d
	switch cn + aP {
	default:
		l = 2
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	}
b:
	cx = Fn4261(m, l0)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = el
	cy = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[14])))
	cz = Fn5004(m, cx, 54, cy|l<<5, d)
	a = m.M
	y = cz
e:
	m.G0 = d + 80
	aQ = -1
	if y == aQ {
		goto C
	}
	aR = 0
D:
	if aR != -1 {
		goto i
	}
	c = aP
a:
	m.G0 = b + 208
	return c
i:
	c = 0
	goto a
h:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+28)))
	aS = cB + 20
	cC = *(*int32)(unsafe.Add(a, uint32(aS)))
	z = cC + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = z
	if z == -1 {
		c = aK
		goto a
	}
	if D < 1 {
		goto j
	}
	E = 8
	aT = D
E:
	cD = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+E)))
	cF = Fn4150(m, l0, cE)
	a = m.M
	if cF != -1 {
		goto F
	}
	c = -1
	goto a
t:
	l = 3
	goto b
B:
	cv = Fn4261(m, l0)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ej
	cw = Fn5004(m, cv, 55, 1, d+64)
	a = m.M
	y = cw
	goto e
A:
	ct = Fn4261(m, l0)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = eh
	cu = Fn5004(m, ct, 55, 0, d+48)
	a = m.M
	y = cu
	goto e
z:
	cr = Fn4261(m, l0)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ef
	cs = Fn5004(m, cr, 73, 1, d+32)
	a = m.M
	y = cs
	goto e
y:
	cp = Fn4261(m, l0)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ed
	cq = Fn5004(m, cp, 73, 0, d+16)
	a = m.M
	y = cq
	goto e
x:
	l = 5
	goto b
w:
	l = 4
	goto b
v:
	l = 1
	goto b
u:
	l = 0
	goto b
C:
	aR = aQ
	goto D
j:
	bz = -1
	do = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bA = D << 2
	dp = *(*int32)(unsafe.Add(a, uint32(do+bA+8)))
	dq = Fn4150(m, l0, dp)
	a = m.M
	if dq == bz {
		c = bz
		goto a
	}
	bB = 8
	dr = *(*int32)(unsafe.Add(a, uint32(l1+bB)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bA+bB)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	bC = -1
	i = b + 48
	dt = m.G0
	f = dt - 80
	m.G0 = f
	switch ds + bC {
	default:
		u = 2
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	}
c:
	dC = Fn4261(m, l0)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fd
	dD = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[14])))
	dE = Fn5004(m, dC, 54, dD|u<<5, f)
	a = m.M
	B = dE
f:
	m.G0 = f + 80
	bD = -1
	if B == bD {
		goto P
	}
	bE = 0
Q:
	if bE == -1 {
		c = bC
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+28)))
	bF = dG + 20
	dH = *(*int32)(unsafe.Add(a, uint32(bF)))
	C = dH + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = C
	if C == -1 {
		c = -1
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	au = *(*int32)(unsafe.Add(a, uint32(dI+28)))
	dJ = 0
	fe = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fe
	ff = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ff
	S = -1
	bG = b + 32
	dK = m.G0
	bH = 16
	v = dK - bH
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	bI = au + 8
	fg = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(v))) = fg
	av = au + bH
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	dM = Fn4148(m, v, dL+1)
	a = m.M
	if dM == S {
		aw = S
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	dN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(au+12))) = dN
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bL
	if bL == 0 {
		aw = S
		goto k
	}
	T = bJ + bK*44
	*(*int32)(unsafe.Add(a, uint32(T))) = 260
	*(*int32)(unsafe.Add(a, uint32(T+4))) = C
	fh = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(T+16))) = fi
	aw = 0
k:
	m.G0 = v + 16
	if aw == -1 {
		c = S
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	U = *(*int32)(unsafe.Add(a, uint32(dO+28)))
	dP = m.G0
	j = dP - 16
	m.G0 = j
	bM = U + 28
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V
	bN = U + 24
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	bO = -1
	dR = Fn4148(m, j, z)
	a = m.M
	if dR == bO {
		bS = bO
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ax
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bP
	if bP <= V {
		goto S
	}
	bQ = V
	ay = ax + V<<2
T:
	*(*int32)(unsafe.Add(a, uint32(ay))) = -111
	bR = bQ + 1
	dS = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if bR < dS {
		bQ = bR
		ay = ay + 4
		goto T
	}
S:
	dT = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(ax+z<<2))) = dT
	bS = 0
R:
	m.G0 = j + 16
	if bS == -1 {
		c = -1
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	az = *(*int32)(unsafe.Add(a, uint32(dU+28)))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
	W = -1
	aA = 16
	bT = b + aA
	dV = m.G0
	w = dV - aA
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	bU = az + 8
	fl = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fl
	aB = az + aA
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	dX = Fn4148(m, w, dW+1)
	a = m.M
	if dX == W {
		aC = W
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	dY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(az+12))) = dY
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bX
	if bX == 0 {
		aC = W
		goto l
	}
	X = bV + bW*44
	*(*int32)(unsafe.Add(a, uint32(X))) = 116
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 2
	fm = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(X+8))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(X+16))) = fn
	aC = 0
l:
	m.G0 = w + 16
	if aC == -1 {
		c = W
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aD = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	fo = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	Y = -1
	d0 = m.G0
	bY = 16
	x = d0 - bY
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	bZ = aD + 8
	fq = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fq
	aE = aD + bY
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	d2 = Fn4148(m, x, d1+1)
	a = m.M
	if d2 == Y {
		aF = Y
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = d3
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	if b2 == 0 {
		aF = Y
		goto m
	}
	Z = b0 + b1*44
	*(*int32)(unsafe.Add(a, uint32(Z))) = 29
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = 0
	fr = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(Z+8))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(Z+16))) = fs
	aF = 0
m:
	m.G0 = x + 16
	if aF == -1 {
		c = Y
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(d4+28)))
	d5 = m.G0
	k = d5 - 16
	m.G0 = k
	b3 = aa + 28
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	b4 = aa + 24
	d6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	b5 = -1
	d7 = Fn4148(m, k, C)
	a = m.M
	if d7 == b5 {
		b9 = b5
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aG
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b6
	if b6 <= ab {
		goto V
	}
	b7 = ab
	aH = aG + ab<<2
W:
	*(*int32)(unsafe.Add(a, uint32(aH))) = -111
	b8 = b7 + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if b8 < d8 {
		b7 = b8
		aH = aH + 4
		goto W
	}
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(aG+C<<2))) = d9
	b9 = 0
U:
	m.G0 = k + 16
	if b9 == -1 {
		c = -1
		goto a
	}
	goto i
F:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	em = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = en
	F = -1
	aU = b + 160
	cH = m.G0
	aV = 16
	n = cH - aV
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	aW = ac + 8
	eo = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(n))) = eo
	ad = ac + aV
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = Fn4148(m, n, cI+1)
	a = m.M
	if cJ == F {
		ae = F
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	cK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = cK
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ
	if aZ == 0 {
		ae = F
		goto n
	}
	G = aX + aY*44
	*(*int32)(unsafe.Add(a, uint32(G))) = 116
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 2
	ep = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(G+8))) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(G+16))) = eq
	ae = 0
n:
	m.G0 = n + 16
	if ae == -1 {
		c = F
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	af = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = es
	H = -1
	a0 = b + 144
	cM = m.G0
	a1 = 16
	o = cM - a1
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	a2 = af + 8
	et = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(o))) = et
	ag = af + a1
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	cO = Fn4148(m, o, cN+1)
	a = m.M
	if cO == H {
		ah = H
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	cP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(af+12))) = cP
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5
	if a5 == 0 {
		ah = H
		goto o
	}
	I = a3 + a4*44
	*(*int32)(unsafe.Add(a, uint32(I))) = 57
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 2
	eu = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(I+8))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(I+16))) = ev
	ah = 0
o:
	m.G0 = o + 16
	if ah == -1 {
		c = H
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+E)))
	ew = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	a6 = -1
	h = b + 128
	cS = m.G0
	e = cS - 80
	m.G0 = e
	switch cR + a6 {
	default:
		p = 2
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	}
d:
	c1 = Fn4261(m, l0)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eH
	c2 = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[14])))
	c3 = Fn5004(m, c1, 54, c2|p<<5, e)
	a = m.M
	A = c3
g:
	m.G0 = e + 80
	a7 = -1
	if A == a7 {
		goto ag
	}
	a8 = 0
ah:
	if a8 == -1 {
		c = a6
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(c4+28)))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	J = -1
	a9 = 1
	ba = b + 112
	c5 = m.G0
	bb = 16
	q = c5 - bb
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	bc = ai + 8
	eK = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eK
	aj = ai + bb
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	c7 = Fn4148(m, q, c6+a9)
	a = m.M
	if c7 == J {
		ak = J
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = c8
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf
	if bf == 0 {
		ak = J
		goto p
	}
	K = bd + be*44
	*(*int32)(unsafe.Add(a, uint32(K))) = 57
	*(*int32)(unsafe.Add(a, uint32(K+4))) = a9
	eL = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(K+8))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(K+16))) = eM
	ak = 0
p:
	m.G0 = q + 16
	if ak == -1 {
		c = J
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eO
	L = -1
	bg = b + 96
	da = m.G0
	bh = 16
	r = da - bh
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	bi = al + 8
	eP = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(r))) = eP
	am = al + bh
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	dc = Fn4148(m, r, db+1)
	a = m.M
	if dc == L {
		an = L
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	dd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = dd
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bl
	if bl == 0 {
		an = L
		goto q
	}
	N = bj + bk*44
	*(*int32)(unsafe.Add(a, uint32(N))) = 37
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 0
	eQ = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(N+8))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(N+16))) = eR
	an = 0
q:
	m.G0 = r + 16
	if an == -1 {
		c = L
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ao = *(*int32)(unsafe.Add(a, uint32(de+28)))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	O = -1
	bm = b + 80
	df = m.G0
	bn = 16
	s = df - bn
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	bo = ao + 8
	eU = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(s))) = eU
	ap = ao + bn
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	dh = Fn4148(m, s, dg+1)
	a = m.M
	if dh == O {
		aq = O
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	di = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = di
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = br
	if br == 0 {
		aq = O
		goto r
	}
	P = bp + bq*44
	*(*int32)(unsafe.Add(a, uint32(P))) = 99
	*(*int32)(unsafe.Add(a, uint32(P+4))) = z
	eV = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(P+16))) = eW
	aq = 0
r:
	m.G0 = s + 16
	if aq == -1 {
		c = O
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = *(*int32)(unsafe.Add(a, uint32(dj+28)))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	Q = -1
	bs = b + 64
	dk = m.G0
	bt = 16
	t = dk - bt
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	bu = ar + 8
	eZ = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eZ
	as = ar + bt
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	dm = Fn4148(m, t, dl+1)
	a = m.M
	if dm == Q {
		at = Q
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	dn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = dn
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bx
	if bx == 0 {
		at = Q
		goto s
	}
	R = bv + bw*44
	*(*int32)(unsafe.Add(a, uint32(R))) = 29
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 0
	e0 = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = e1
	at = 0
s:
	m.G0 = t + 16
	if at == -1 {
		c = Q
		goto a
	}
	by = aT + -1
	if by != 0 {
		E = E + 4
		aT = by
		goto E
	}
	goto j
X:
	p = 3
	goto d
af:
	cZ = Fn4261(m, l0)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = eF
	c0 = Fn5004(m, cZ, 55, 1, e+64)
	a = m.M
	A = c0
	goto g
ae:
	cX = Fn4261(m, l0)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = eD
	cY = Fn5004(m, cX, 55, 0, e+48)
	a = m.M
	A = cY
	goto g
ad:
	cV = Fn4261(m, l0)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eB
	cW = Fn5004(m, cV, 73, 1, e+32)
	a = m.M
	A = cW
	goto g
ac:
	cT = Fn4261(m, l0)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ez
	cU = Fn5004(m, cT, 73, 0, e+16)
	a = m.M
	A = cU
	goto g
ab:
	p = 5
	goto d
aa:
	p = 4
	goto d
Z:
	p = 1
	goto d
Y:
	p = 0
	goto d
ag:
	a8 = a7
	goto ah
G:
	u = 3
	goto c
O:
	dA = Fn4261(m, l0)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fb
	dB = Fn5004(m, dA, 55, 1, f+64)
	a = m.M
	B = dB
	goto f
N:
	dy = Fn4261(m, l0)
	a = m.M
	e8 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = e9
	dz = Fn5004(m, dy, 55, 0, f+48)
	a = m.M
	B = dz
	goto f
M:
	dw = Fn4261(m, l0)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = e7
	dx = Fn5004(m, dw, 73, 1, f+32)
	a = m.M
	B = dx
	goto f
L:
	du = Fn4261(m, l0)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = e5
	dv = Fn5004(m, du, 73, 0, f+16)
	a = m.M
	B = dv
	goto f
K:
	u = 5
	goto c
J:
	u = 4
	goto c
I:
	u = 1
	goto c
H:
	u = 0
	goto c
P:
	bE = bD
	goto Q
}
func Fn4163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var km, b, aB, aC, cb, cc, cd, ce, cf, kn, cg, eo, ab, aD, ch, ko int32
	var ep, ac, eq, er, es, kp, kq, kr, et, ks, kt, ku, kv, ci, eu, kw int32
	var ev, kx, ky, kz, kA, aE, ew, kB, cj, ad, kC, kD, kE, ex, kF, kG int32
	var ey, ez, e, kH, kI, h, ck, eA, kJ, kK, kL, kM, eB, kN, ae, eC int32
	var kO, kP, eD, eE, cl, eF, eG, kQ, kR, aF, cm, kS, af, kT, f, eH int32
	var cn, eI, kU, kV, eJ, co, eK, kW, kX, eL, kY, kZ, eM, k0, X, l int32
	var cp, k1, k2, k3, k4, ag, i, cq, ah, ai, Y, k5, eN, k6, k7, k8 int32
	var k9, la, eO, lb, eP, lc, eQ, eR, ld, eS, le, eT, lf, lg, eU, cr int32
	var eV, eW, lh, li, lj, lk, ll, lm, ln, lo, lp, g, cs, ct, eX, t int32
	var lq, d, aG, cu, lr, eY, eZ, ls, lt, lu, lv, lw, lx, e0, ly, cv int32
	var lz, e1, lA, lB, e2, lC, lD, lE, e3, e4, lF, lG, lH, lI, e5, lJ int32
	var lK, e6, Z, lL, e7, lM, e8, aj, lN, lO, lP, e9, lQ, ak, fa, al int32
	var fb, fc, fd, lR, cw, cx, fe, j, lS, am, lT, aa, lU, ff, aH, fg int32
	var fh, lV, fi, fj, fk, fl, fm, lW, fn, cy, an, aI, fo, lX, aJ, lY int32
	var aK, aL, fp, fq, fr, fs, ft, fu, fv, lZ, cz, aM, fw, l2, fx, u int32
	var fy, cA, l3, l4, fz, l5, fA, fB, aN, cB, l6, l7, ao, aO, fC, l8 int32
	var aP, l9, aQ, aR, fD, fE, fF, fG, fH, fI, fJ, ma, mb, mc, fK, fL int32
	var md, ap, aq, fM, fN, fO, me, mf, fP, cC, aS, mg, fQ, cD, fR, mh int32
	var mi, fS, mj, mk, fT, cE, fU, ml, mm, mn, fV, mo, fW, mp, ar, v int32
	var aT, fX, aU, mq, cF, fY, mr, cG, fZ, f0, cH, f1, f2, ms, cI, f3 int32
	var f4, mt, f5, mu, f6, aV, f7, f8, aW, f9, ga, aX, gb, as, mv, aY int32
	var gc, mw, aZ, mx, a0, a1, gd, ge, gf, gg, gh, gi, gj, my, cJ, gk int32
	var mz, gl, w, gm, cK, cL, mA, mB, gn, mC, gp, gq, a2, cM, gr, gs int32
	var a3, gt, at, mD, a4, gu, mE, a5, mF, a6, a7, gv, gw, gx, gy, gz int32
	var gA, gB, mG, cN, gC, mH, gD, x, gE, cO, cP, mI, mJ, gF, mK, gG int32
	var gH, a8, cQ, gI, mL, mM, n, mN, a9, gJ, mO, cR, mP, au, mQ, mR int32
	var mS, gK, mT, mU, mV, cS, gL, gM, av, mW, cT, gN, mX, gO, o, mY int32
	var cU, mZ, gP, m0, cV, m1, m2, m3, ba, aw, gQ, m4, m5, m6, gR, gS int32
	var m7, y, bb, m8, gT, gU, m9, gV, na, nb, nc, nd, ne, gW, nf, ax int32
	var gX, bc, gY, bd, gZ, g0, ng, g1, nh, g2, ni, be, bf, g3, cW, g4 int32
	var nj, g5, nk, g6, nl, cX, g7, g8, g9, ha, hb, bg, hc, cY, hd, nm int32
	var he, nn, hf, no, cZ, c0, bh, hg, c1, hh, np, hi, nq, hj, nr, c2 int32
	var c3, bi, hk, c4, hl, ns, hm, nt, hn, nu, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, bj, ho, hp, hq, hr, nv, de, bk, hs, ht, nw, hu, z int32
	var hv, df, nx, ny, hw, nz, hx, hy, bl, dg, nA, dh, bm, hz, nB, hA int32
	var A, hB, di, nC, nD, hC, nE, hD, hE, bn, dj, nF, dk, bo, hF, nG int32
	var hG, B, hH, dl, nH, nI, hI, nJ, hJ, hK, bp, dm, nK, dn, bq, hL int32
	var nL, hM, C, hN, do, nM, nN, hO, nO, hP, hQ, br, dp, nP, dq, bs int32
	var hR, nQ, hS, D, hT, dr, nR, nS, hU, nT, hV, hW, bt, ds, hX, nU int32
	var dt, bu, hY, nV, hZ, E, h0, du, nW, nX, h1, nY, h2, h3, bv, dv int32
	var nZ, dw, bw, h4, n0, h5, F, h6, dx, n1, n2, h7, n3, h8, h9, bx int32
	var dy, ia, n4, n5, n6, ib, n7, G, n8, n9, ic, oa, ay, ob, dz, by int32
	var id, oc, ie, H, ig, dA, od, oe, ih, of, ii, ij, bz, dB, og, bA int32
	var oh, p, ik, bB, il, oi, im, oj, dC, in, io, dD, ip, ok, ol, iq int32
	var om, dE, bC, ir, on, is, I, it, dF, oo, op, iu, oq, iv, iw, bD int32
	var dG, or, k, bE, ix, os, iy, J, iz, dH, ot, ou, iA, ov, iB, iC int32
	var bF, dI, ow, dJ, bG, iD, ox, iE, K, iF, dK, oy, oz, iG, oA, iH int32
	var iI, bH, dL, bI, iJ, oB, iK, L, iL, dM, oC, oD, iM, oE, iN, iO int32
	var bJ, dN, oF, dO, bK, iP, oG, iQ, N, iR, dP, oH, oI, iS, oJ, iT int32
	var iU, bL, dQ, bM, iV, oK, iW, O, iX, dR, oL, oM, iY, oN, iZ, i0 int32
	var bN, dS, oO, dT, bO, i1, oP, i2, P, i3, dU, oQ, oR, i4, oS, i5 int32
	var i6, bP, dV, oT, dW, oU, bQ, i7, oV, i8, Q, i9, dX, oW, oX, ja int32
	var oY, jb, jc, bR, dY, jd, je, oZ, az, jf, o0, jg, o1, jh, ji, o2 int32
	var dZ, bS, jj, o3, jk, R, jl, d0, o4, o5, jm, o6, jn, jo, bT, d1 int32
	var o7, bU, o8, q, jp, bV, jq, o9, jr, pa, d2, js, jt, d3, ju, pb int32
	var pc, jv, pd, d4, pe, bW, jw, pf, jx, S, jy, d5, pg, ph, jz, pi int32
	var jA, jB, bX, d6, pj, d7, pk, bY, jC, pl, jD, T, jE, d8, pm, pn int32
	var jF, po, jG, jH, bZ, d9, pp, ea, b0, jI, pq, jJ, U, jK, eb, pr int32
	var ps, jL, pt, jM, jN, b1, ec, jO, pu, aA, jP, pv, jQ, pw, jR, jS int32
	var px, ed, b2, jT, py, jU, V, jV, ee, pz, pA, jW, pB, jX, jY, b3 int32
	var ef, pC, b4, pD, r, jZ, b5, j0, pE, j1, pF, eg, j2, j3, eh, j4 int32
	var pG, pH, j5, b6, pI, pJ, pK, j6, pL, pM, ei, b7, ej, j7, pN, W int32
	var j8, ek, pO, pP, j9, pQ, ka, kb, b8, el, pR, pS, pT, pU, pV, kc int32
	var pW, kd, pX, pY, b9, pZ, s, ke, ca, kf, p0, kg, p1, em, kh, ki int32
	var en, kj, p2, p3, kk, kl, c int32
	var p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj int64
	var qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int64
	var rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int64
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7 int64
	var r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn int64
	var so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB int64
	_, _, _, _, _, _, _, _, _ = kv, lS, lT, lU, lV, lY, l9, mx, mF
	km = m.G0
	b = km - 608
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aB == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC < 1 {
		goto o
	}
	cb = aB + 12
	cc = aC + -1
	cd = 0
ao:
	ce = cd + 1
	if aC <= ce {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aB+8+cd<<2)))
	kn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if kn == 0 {
		goto p
	}
	cg = cb
	eo = cc
ap:
	ab = *(*int32)(unsafe.Add(a, uint32(cg)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aD == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cf)))
	ko = m.G0
	ep = 16
	ac = ko - ep
	m.G0 = ac
	eq = 4
	er = *(*int32)(unsafe.Add(a, uint32(aD+eq)))
	es = *(*int32)(unsafe.Add(a, uint32(ch+eq)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(es+87))))
	if kp&ep == 0 {
		goto q
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if kq&16 == 0 {
		goto q
	}
	if ch != aD {
		goto ar
	}
	ci = 0
r:
	m.G0 = ac + 16
	if ci == 0 {
		goto as
	}
aq:
	eu = eo + -1
	if eu != 0 {
		cg = cg + 4
		eo = eu
		goto ap
	}
p:
	if ce != aC {
		cb = cb + 4
		cc = cc + -1
		cd = ce
		goto ao
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	kH = *(*int32)(unsafe.Add(a, uint32(e)))
	if kH != 23 {
		goto f
	}
	kI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if kI != 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if kJ != 26 {
		goto at
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK+8)))
	kM = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	eB = 0
	kN = m.G0
	ae = kN - 16
	m.G0 = ae
	eC = 12
	kO = *(*int32)(unsafe.Add(a, uint32(kL+eC)))
	kP = Fn1954(m, kO, kM, ae+eC)
	a = m.M
	if kP < eB {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if eD == 0 {
		aF = eB
		goto t
	}
	eE = Fn1790(m, eD)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = eG
	if eG != 0 {
		goto u
	}
	Fn2323(m, cl)
	a = m.M
u:
	if -1 < eE {
		aF = eE
		goto t
	}
	kQ = Fn4469(m)
	a = m.M
	if kQ != 0 {
		goto s
	}
	kR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, kR, 16868393)
	a = m.M
s:
	aF = -1
t:
	m.G0 = ae + 16
	if aF == -1 {
		c = -1
		goto a
	}
	if aF&128 != 0 {
		goto f
	}
at:
	cm = 0
	if ck == cm {
		af = cm
		goto au
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ck)))
	af = kS
au:
	if h == 0 {
		f = cm
		goto av
	}
	kT = *(*int32)(unsafe.Add(a, uint32(h)))
	f = kT
av:
	eH = f + af
	if 29 < eH+base.B2i32(f != 0) {
		goto f
	}
	if af < 1 {
		goto aw
	}
	cn = ck + 8
	eI = af
ax:
	kU = *(*int32)(unsafe.Add(a, uint32(cn)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	if kV == 25 {
		goto f
	}
	eJ = eI + -1
	if eJ != 0 {
		cn = cn + 4
		eI = eJ
		goto ax
	}
aw:
	if f < 1 {
		goto v
	}
	co = h + 8
	eK = f
ay:
	kW = *(*int32)(unsafe.Add(a, uint32(co)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	if kX == 0 {
		goto f
	}
	eL = eK + -1
	if eL == 0 {
		goto v
	}
	co = co + 4
	eK = eL
	goto ay
a:
	m.G0 = b + 608
	return c
as:
	kw = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kw
	ev = 16
	kx = *(*int32)(unsafe.Add(a, uint32(ab+ev)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kA
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p5
	aE = b + 544
	ew = b + 528
	kB = m.G0
	cj = kB - ev
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ew
	ad = Fn3324(m, 16947206, ew)
	a = m.M
	if ad == 0 {
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l0)))
	kD = *(*int32)(unsafe.Add(a, uint32(aE)))
	kE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ex = 1
	kF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn4522(m, ad, kC, kD, kE+ex, kF, kG+ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto i
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto i
	}
	Fn2323(m, ad)
	a = m.M
i:
	m.G0 = cj + 16
	c = -1
	goto a
q:
	et = 12
	ks = *(*int32)(unsafe.Add(a, uint32(er+et)))
	kt = *(*int32)(unsafe.Add(a, uint32(es+et)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = kt
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ks
	ku = *(*int32)(unsafe.Add(a, _consts[15]))
	kv = Fn4454(m, ku, 16831626, ac)
	a = m.M
	ci = -1
	goto r
ar:
	kr = Fn3443(m, ch, aD)
	a = m.M
	ci = kr
	goto r
j:
	gN = -1
	mX = Fn4150(m, l0, cT)
	a = m.M
	if mX == gN {
		c = gN
		goto a
	}
	gO = l1 + 4
	o = *(*int32)(unsafe.Add(a, uint32(gO)))
	mY = *(*int32)(unsafe.Add(a, uint32(o)))
	if mY != 26 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cU == 0 {
		goto c
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if mZ != 1 {
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if gP == 0 {
		goto az
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if m0 != 0 {
		goto c
	}
az:
	cV = *(*int32)(unsafe.Add(a, uint32(cU+8)))
	m1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if m1 != 12 {
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m3 = m.G0
	ba = m3 - 16
	m.G0 = ba
	aw = Fn1809(m, cV)
	a = m.M
	if aw != 0 {
		goto aA
	}
	y = 0
aB:
	m.G0 = ba + 16
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+52))))
	if m8&2 == 0 {
		goto aC
	}
	if 1073741823 < bb {
		goto c
	}
	gT = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gT
	if gT != 0 {
		goto c
	}
	Fn2323(m, y)
	a = m.M
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	pI = *(*int32)(unsafe.Add(a, uint32(b6+24)))
	pJ = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	pK = *(*int32)(unsafe.Add(a, uint32(b6+20)))
	j6 = 28
	pL = *(*int32)(unsafe.Add(a, uint32(b6+j6)))
	pM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ei = *(*int32)(unsafe.Add(a, uint32(pM+j6)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = pI
	sv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = sw
	b7 = -1
	ej = 16
	j7 = b + ej
	pN = m.G0
	W = pN - ej
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 429496729644
	j8 = ei + 8
	sx = *(*int64)(unsafe.Add(a, uint32(j8)))
	*(*int64)(unsafe.Add(a, uint32(W))) = sx
	ek = ei + ej
	pO = *(*int32)(unsafe.Add(a, uint32(ek)))
	pP = Fn4148(m, W, pO+1)
	a = m.M
	if pP == b7 {
		el = b7
		goto w
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	pQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(ei+12))) = pQ
	ka = *(*int32)(unsafe.Add(a, uint32(ek)))
	kb = ka + 1
	*(*int32)(unsafe.Add(a, uint32(ek))) = kb
	if kb == 0 {
		el = b7
		goto w
	}
	b8 = j9 + ka*44
	*(*int32)(unsafe.Add(a, uint32(b8))) = 31
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = 0
	sy = *(*int64)(unsafe.Add(a, uint32(j7)))
	*(*int64)(unsafe.Add(a, uint32(b8+8))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(j7)+8))
	*(*int64)(unsafe.Add(a, uint32(b8+16))) = sz
	el = 0
w:
	m.G0 = W + 16
	if el == -1 {
		c = b7
		goto a
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	pS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	pT = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	pU = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	pV = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	kc = 28
	pW = *(*int32)(unsafe.Add(a, uint32(l1+kc)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pW
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = pV
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = pU
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = pT
	sA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sB
	kd = 0
	pX = Fn4189(m, l0, b, kd, pS, kd, pR)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b9 = *(*int32)(unsafe.Add(a, uint32(pY+kc)))
	pZ = m.G0
	s = pZ - 16
	m.G0 = s
	ke = b9 + 28
	ca = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ca
	kf = b9 + 24
	p0 = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p0
	kg = -1
	p1 = Fn4148(m, s, X)
	a = m.M
	if p1 == kg {
		kk = kg
		goto aD
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = em
	kh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kh
	if kh <= ca {
		goto aE
	}
	ki = ca
	en = em + ca<<2
aF:
	*(*int32)(unsafe.Add(a, uint32(en))) = -111
	kj = ki + 1
	p2 = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	if kj < p2 {
		ki = kj
		en = en + 4
		goto aF
	}
aE:
	p3 = *(*int32)(unsafe.Add(a, uint32(b9+16)))
	*(*int32)(unsafe.Add(a, uint32(em+X<<2))) = p3
	kk = 0
aD:
	m.G0 = s + 16
	if kk == -1 {
		goto aG
	}
	kl = pX
aH:
	c = kl
	goto a
d:
	mN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	qE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qF
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = mN
	a9 = b + 416
	gJ = b + 400
	mO = m.G0
	cR = mO - 16
	m.G0 = cR
	mP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if mP != 0 {
		av = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = gJ
	au = Fn3324(m, 16976134, gJ)
	a = m.M
	if au != 0 {
		goto aI
	}
	av = -1
h:
	m.G0 = cR + 16
	if av == -1 {
		c = -1
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cT = mW
	goto j
aJ:
	n = 19608672
	goto d
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gI = 4
	mL = *(*int32)(unsafe.Add(a, uint32(l+gI)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL+gI)))
	n = mM
	goto d
aM:
	n = 19646544
	goto d
aN:
	n = 19636824
	goto d
aO:
	n = 19600612
	goto d
aP:
	n = 19634640
	goto d
aQ:
	n = 19611248
	goto d
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ag
	i = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = i
	cq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = cq
	ah = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ah
	ai = 0
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k5 != 17 {
		g = ai
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if k6 != 26 {
		g = ai
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	k8 = Fn3447(m, k7, 16843226)
	a = m.M
	if k8 == 0 {
		g = ai
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	la = Fn3447(m, k9, 16941146)
	a = m.M
	if la != 0 {
		g = ai
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if eO == 0 {
		goto aR
	}
	lb = *(*int32)(unsafe.Add(a, uint32(eO)))
	if lb != 0 {
		g = ai
		goto b
	}
aR:
	eP = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if eP != 0 {
		goto aS
	}
	eQ = 0
aT:
	eR = 4
	ld = *(*int32)(unsafe.Add(a, uint32(Y+eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(ld+eR)))
	le = Fn4266(m, l0)
	a = m.M
	eT = Fn5557(m, le, eS)
	a = m.M
	switch eT + 1 {
	case 0:
		g = eT
		goto b
	default:
	case 4:
		goto aU
	}
aV:
	cs = 0
x:
	switch cs + 1 {
	case 0:
		goto e
	case 1:
		goto aW
	default:
	}
	ct = 4
	eX = e + ct
	t = *(*int32)(unsafe.Add(a, uint32(eX)))
	lq = m.G0
	d = lq - 96
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, uint32(t+ct)))
	cu = 32
	lr = *(*int32)(unsafe.Add(a, uint32(aG+cu)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = lr
	eY = 24
	p6 = *(*int64)(unsafe.Add(a, uint32(aG+eY)))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = base.I64_rotl(p6, int64(32))
	eZ = 20
	ls = *(*int32)(unsafe.Add(a, uint32(aG+eZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(t+eZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(t+eY)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(t+cu)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(aG+ct)))
	p7 = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p8
	e0 = -1
	ly = Fn4173(m, l0, d+cu, lx, 1)
	a = m.M
	if ly == e0 {
		Z = e0
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cv == 0 {
		goto y
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if lz != 2 {
		goto y
	}
	e1 = -1
	lA = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	lB = Fn4150(m, l0, lA)
	a = m.M
	if lB == e1 {
		Z = e1
		goto g
	}
	e2 = -1
	lC = *(*int32)(unsafe.Add(a, uint32(t+8)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC+12)))
	lE = Fn4150(m, l0, lD)
	a = m.M
	if lE == e2 {
		goto aX
	}
	e3 = 0
aY:
	Z = e3
g:
	m.G0 = d + 96
	if Z == -1 {
		goto e
	}
	lL = *(*int32)(unsafe.Add(a, uint32(eX)))
	e7 = *(*int32)(unsafe.Add(a, uint32(lL+8)))
	if e7 != 0 {
		goto aZ
	}
	aj = -4
a0:
	lN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	lP = *(*int32)(unsafe.Add(a, uint32(lN+732)))
	qd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qe
	e9 = b + 496
	lQ = m.G0
	ak = lQ - 16
	m.G0 = ak
	fa = -1
	al = Fn4260(m, l0, lO)
	a = m.M
	if al == 0 {
		cy = fa
		goto z
	}
	fb = Fn4234(m, lP, al)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fc {
		goto A
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fd
	if fd != 0 {
		goto A
	}
	Fn2323(m, al)
	a = m.M
A:
	if fb < 0 {
		cy = fa
		goto z
	}
	lR = Fn4261(m, l0)
	a = m.M
	qf = *(*int64)(unsafe.Add(a, uint32(e9)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = qg
	cw = -1
	cx = 95
	fe = base.B2i32(aj == cw)
	if aj == cw {
		goto a1
	}
	j = aj
a2:
	lS = base.B2i32(j == -2)
	if j == -2 {
		goto a3
	}
	am = j
a4:
	lT = base.B2i32(am == -3)
	if am == -3 {
		goto a5
	}
	aa = am
a6:
	lU = base.B2i32(aa == -4)
	if aa == -4 {
		goto a7
	}
	ff = aa
a8:
	aH = 2
	if aa == -4 {
		goto a9
	}
	fg = fe | base.B2i32(aj == 79)
ba:
	if am == -3 {
		goto bb
	}
	fh = fg
bc:
	lV = base.B2i32(j == 95)
	if j == 95 {
		goto bd
	}
	fi = fh
be:
	if j == -2 {
		goto bf
	}
	fj = fi
bg:
	if j == 95 {
		goto bh
	}
	fk = fe
bi:
	if j == -2 {
		goto bj
	}
	fl = fk
bk:
	if aa == -4 {
		goto bl
	}
	fm = fl
bm:
	lW = Fn5004(m, lR, ff, int32(int64(fb<<(uint(fj)%32))|int64(fm)), ak)
	a = m.M
	if lW == -1 {
		goto bn
	}
	fn = 0
bo:
	cy = fn
z:
	m.G0 = ak + 16
	if cy == -1 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ag != an {
		goto bp
	}
	fs = i
	ft = ah
	fu = ag
	fv = cq
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fu
	lZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cz = *(*int32)(unsafe.Add(a, uint32(lZ+28)))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qi
	aM = -1
	fw = b + 480
	l2 = m.G0
	fx = 16
	u = l2 - fx
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	fy = cz + 8
	qj = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(u))) = qj
	cA = cz + fx
	l3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	l4 = Fn4148(m, u, l3+1)
	a = m.M
	if l4 == aM {
		cB = aM
		goto B
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	l5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(cz+12))) = l5
	fA = *(*int32)(unsafe.Add(a, uint32(cA)))
	fB = fA + 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fB
	if fB == 0 {
		cB = aM
		goto B
	}
	aN = fz + fA*44
	*(*int32)(unsafe.Add(a, uint32(aN))) = 25
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = 0
	qk = *(*int64)(unsafe.Add(a, uint32(fw)))
	*(*int64)(unsafe.Add(a, uint32(aN+8))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	*(*int64)(unsafe.Add(a, uint32(aN+16))) = ql
	cB = 0
B:
	m.G0 = u + 16
	if cB != -1 {
		goto C
	}
	c = aM
	goto a
f:
	kY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+28)))
	eM = kZ + 20
	k0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	X = k0 + 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = X
	if X == -1 {
		c = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 28 < uint32(cp) {
		cT = l
		goto j
	}
	if int32(1)<<(uint(cp)%32)&410787712 == 0 {
		cT = l
		goto j
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(l+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = k4
	switch cp + -7 {
	default:
		goto aQ
	case 1, 3:
		goto aP
	case 2, 20:
		goto aJ
	case 5:
		goto aO
	case 6, 7, 8, 9, 10, 16, 17, 18, 19:
		goto aK
	case 11, 13:
		goto aM
	case 12, 14:
		goto aN
	case 15:
		goto aL
	case 21:
		n = 19637168
		goto d
	}
e:
	c = -1
	goto a
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aS == 0 {
		goto D
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if mg < 1 {
		goto D
	}
	fQ = 0
	cD = aS + 8
br:
	fR = -1
	mh = *(*int32)(unsafe.Add(a, uint32(cD)))
	mi = Fn4150(m, l0, mh)
	a = m.M
	if mi == fR {
		c = fR
		goto a
	}
	fS = fQ + 1
	mj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fS < mj {
		fQ = fS
		cD = cD + 4
		goto br
	}
D:
	if f == 0 {
		goto bs
	}
	if h == 0 {
		goto E
	}
	mk = *(*int32)(unsafe.Add(a, uint32(h)))
	if mk < 1 {
		goto E
	}
	fT = 0
	cE = h + 8
bt:
	fU = -1
	ml = *(*int32)(unsafe.Add(a, uint32(cE)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml+4)))
	mn = Fn4150(m, l0, mm)
	a = m.M
	if mn == fU {
		c = fU
		goto a
	}
	fV = fT + 1
	mo = *(*int32)(unsafe.Add(a, uint32(h)))
	if fV < mo {
		fT = fV
		cE = cE + 4
		goto bt
	}
E:
	qq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qr
	fW = b + 448
	mp = m.G0
	ar = mp - 16
	m.G0 = ar
	v = Fn2792(m, f)
	a = m.M
	if v != 0 {
		goto bu
	}
	aW = -1
k:
	m.G0 = ar + 16
	if aW == -1 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ga = 28
	aX = *(*int32)(unsafe.Add(a, uint32(l1+ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	as = *(*int32)(unsafe.Add(a, uint32(e+ga)))
	if gb != as {
		goto bv
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	gg = aX
	gh = gb
	gi = mv
	gj = f9
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gh
	my = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cJ = *(*int32)(unsafe.Add(a, uint32(my+28)))
	qu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qv
	gk = b + 432
	mz = m.G0
	gl = 16
	w = mz - gl
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	gm = cJ + 8
	qw = *(*int64)(unsafe.Add(a, uint32(gm)))
	*(*int64)(unsafe.Add(a, uint32(w))) = qw
	cK = -1
	cL = cJ + gl
	mA = *(*int32)(unsafe.Add(a, uint32(cL)))
	mB = Fn4148(m, w, mA+1)
	a = m.M
	if mB == cK {
		cM = cK
		goto F
	}
	gn = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	mC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(cJ+12))) = mC
	gp = *(*int32)(unsafe.Add(a, uint32(cL)))
	gq = gp + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gq
	if gq == 0 {
		cM = cK
		goto F
	}
	a2 = gn + gp*44
	*(*int32)(unsafe.Add(a, uint32(a2))) = 53
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = eH
	qx = *(*int64)(unsafe.Add(a, uint32(gk)))
	*(*int64)(unsafe.Add(a, uint32(a2+8))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(gk)+8))
	*(*int64)(unsafe.Add(a, uint32(a2+16))) = qy
	cM = 0
F:
	m.G0 = w + 16
	if cM == -1 {
		goto e
	}
	c = 0
	goto a
aW:
	l6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l7 = Fn4150(m, l0, l6)
	a = m.M
	if l7 == -1 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ag != ao {
		goto bx
	}
	fG = i
	fH = ah
	fI = ag
	fJ = cq
by:
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fI
	ma = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mb = *(*int32)(unsafe.Add(a, uint32(e+8)))
	mc = *(*int32)(unsafe.Add(a, uint32(ma+732)))
	qm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qn
	fK = b + 512
	fL = -1
	md = m.G0
	ap = md - 16
	m.G0 = ap
	aq = Fn4260(m, l0, mb)
	a = m.M
	if aq == 0 {
		cC = fL
		goto G
	}
	fM = Fn4234(m, mc, aq)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fN {
		goto H
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fO
	if fO != 0 {
		goto H
	}
	Fn2323(m, aq)
	a = m.M
H:
	if fM < 0 {
		cC = fL
		goto G
	}
	me = Fn4261(m, l0)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = qp
	mf = Fn5004(m, me, 79, fM<<1|1, ap)
	a = m.M
	if mf == -1 {
		goto bz
	}
	fP = 0
bA:
	cC = fP
G:
	m.G0 = ap + 16
	if cC == -1 {
		goto e
	}
	goto C
b:
	cs = g
	goto x
aS:
	lc = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = lc
	goto aT
aU:
	lf = Fn4265(m, l0)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(lf+8)))
	eU = Fn5557(m, lg, eS)
	a = m.M
	switch eU + 1 {
	case 0:
		g = eU
		goto b
	case 1:
	default:
		goto aV
	}
	cr = 0
	switch eQ {
	case 0:
	default:
		g = cr
		goto b
	case 2:
		goto bB
	}
	ll = Fn4272(m, l0)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(ll+32)))
	if lm != 0 {
		goto bC
	}
	ln = Fn4272(m, l0)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(ln+36)))
	if lo == 0 {
		g = cr
		goto b
	}
bC:
	lp = Fn4248(m, l0, 19699560)
	a = m.M
	g = base.B2i32(lp == 4)
	goto b
bB:
	eV = 8
	eW = *(*int32)(unsafe.Add(a, uint32(Y+eV)))
	lh = *(*int32)(unsafe.Add(a, uint32(eW+eV)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	if li == 25 {
		g = cr
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(eW+12)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	cs = base.B2i32(lk != 25)
	goto x
y:
	p9 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = qa
	e4 = -1
	lF = Fn4173(m, l0, d+16, 19699560, 1)
	a = m.M
	if lF == e4 {
		Z = e4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	lG = Fn4272(m, l0)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(lG+16)))
	lI = Fn1939(m, lH, d+60, d+56, d+52)
	a = m.M
	if lI != 0 {
		goto bD
	}
	Z = -1
	goto g
aX:
	e3 = e2
	goto aY
bD:
	qb = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = qc
	e5 = -1
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lK = Fn4173(m, l0, d, lJ, 1)
	a = m.M
	if lK == e5 {
		goto bE
	}
	e6 = 0
bF:
	Z = e6
	goto g
bE:
	e6 = e5
	goto bF
aZ:
	lM = *(*int32)(unsafe.Add(a, uint32(e7)))
	if lM != 0 {
		goto bG
	}
	e8 = -4
bH:
	aj = e8
	goto a0
bG:
	e8 = -2
	goto bH
a1:
	j = 79
	goto a2
a3:
	am = cx
	goto a4
a5:
	aa = cx
	goto a6
a7:
	ff = cx
	goto a8
a9:
	fg = aH
	goto ba
bb:
	fh = aH
	goto bc
bd:
	fi = aH
	goto be
bf:
	fj = aH
	goto bg
bh:
	fk = 2
	goto bi
bj:
	fl = 3
	goto bk
bl:
	fm = 1
	goto bm
bn:
	fn = cw
	goto bo
bp:
	aI = *(*int32)(unsafe.Add(a, uint32(e+32)))
	fo = 8
	lX = *(*int32)(unsafe.Add(a, uint32(e+fo)))
	aJ = *(*int32)(unsafe.Add(a, uint32(lX+fo)))
	lY = base.B2i32(aI < aJ)
	if aI < aJ {
		goto bI
	}
	aK = ah
bJ:
	if aI < aJ {
		goto bK
	}
	aL = aI - aJ
bL:
	if aK < aL {
		goto bM
	}
	fp = aK
bN:
	if an < i {
		goto bO
	}
	fq = fp
bP:
	if i < an {
		goto bQ
	}
	fr = i
bR:
	fs = fr
	ft = fq
	fu = an
	fv = aL
	goto bq
bI:
	aK = -1
	goto bJ
bK:
	aL = -1
	goto bL
bM:
	fp = aL
	goto bN
bO:
	fq = aK
	goto bP
bQ:
	fr = an
	goto bR
bx:
	aO = *(*int32)(unsafe.Add(a, uint32(e+32)))
	fC = 8
	l8 = *(*int32)(unsafe.Add(a, uint32(e+fC)))
	aP = *(*int32)(unsafe.Add(a, uint32(l8+fC)))
	l9 = base.B2i32(aO < aP)
	if aO < aP {
		goto bS
	}
	aQ = ah
bT:
	if aO < aP {
		goto bU
	}
	aR = aO - aP
bV:
	if aQ < aR {
		goto bW
	}
	fD = aQ
bX:
	if ao < i {
		goto bY
	}
	fE = fD
bZ:
	if i < ao {
		goto b0
	}
	fF = i
b1:
	fG = fF
	fH = fE
	fI = ao
	fJ = aR
	goto by
bS:
	aQ = -1
	goto bT
bU:
	aR = -1
	goto bV
bW:
	fD = aR
	goto bX
bY:
	fE = aQ
	goto bZ
b0:
	fF = ao
	goto b1
bz:
	fP = -1
	goto bA
bs:
	gr = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	gs = 28
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	at = *(*int32)(unsafe.Add(a, uint32(e+gs)))
	if gt != at {
		goto b2
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	gy = a3
	gz = gt
	gA = mD
	gB = gr
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gz
	mG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cN = *(*int32)(unsafe.Add(a, uint32(mG+28)))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qA
	gC = b + 464
	mH = m.G0
	gD = 16
	x = mH - gD
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	gE = cN + 8
	qB = *(*int64)(unsafe.Add(a, uint32(gE)))
	*(*int64)(unsafe.Add(a, uint32(x))) = qB
	cO = -1
	cP = cN + gD
	mI = *(*int32)(unsafe.Add(a, uint32(cP)))
	mJ = Fn4148(m, x, mI+1)
	a = m.M
	if mJ == cO {
		cQ = cO
		goto I
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	mK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(cN+12))) = mK
	gG = *(*int32)(unsafe.Add(a, uint32(cP)))
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gH
	if gH == 0 {
		cQ = cO
		goto I
	}
	a8 = gF + gG*44
	*(*int32)(unsafe.Add(a, uint32(a8))) = 50
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = af
	qC = *(*int64)(unsafe.Add(a, uint32(gC)))
	*(*int64)(unsafe.Add(a, uint32(a8+8))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(gC)+8))
	*(*int64)(unsafe.Add(a, uint32(a8+16))) = qD
	cQ = 0
I:
	m.G0 = x + 16
	if cQ == -1 {
		goto e
	}
	c = 0
	goto a
bu:
	if f < 1 {
		goto J
	}
	if f == 1 {
		f1 = 0
		goto b4
	}
	aT = v + 20
	fX = 0
	aU = h + 12
b5:
	mq = *(*int32)(unsafe.Add(a, uint32(aU+-4)))
	cF = *(*int32)(unsafe.Add(a, uint32(mq)))
	fY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fY {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fY + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(aT+-4))) = cF
	mr = *(*int32)(unsafe.Add(a, uint32(aU)))
	cG = *(*int32)(unsafe.Add(a, uint32(mr)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fZ + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cG
	f0 = 8
	cH = fX + 2
	if f&2147483646 != cH {
		aT = aT + f0
		fX = cH
		aU = aU + f0
		goto b5
	}
	if f&1 == 0 {
		goto J
	}
	f1 = cH
b4:
	f2 = f1 << 2
	ms = *(*int32)(unsafe.Add(a, uint32(h+8+f2)))
	cI = *(*int32)(unsafe.Add(a, uint32(ms)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < f3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = f3 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(v+16+f2))) = cI
J:
	f4 = Fn4235(m, l0, v)
	a = m.M
	if 0 <= f4 {
		goto b9
	}
	aV = -1
ca:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f7 {
		aW = aV
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f8
	if f8 != 0 {
		aW = aV
		goto k
	}
	Fn2323(m, v)
	a = m.M
	aW = aV
	goto k
b9:
	mt = Fn4261(m, l0)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(fW)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(fW)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = qt
	f5 = -1
	mu = Fn5004(m, mt, 81, f4, ar)
	a = m.M
	if mu == f5 {
		goto cb
	}
	f6 = 0
cc:
	aV = f6
	goto ca
cb:
	f6 = f5
	goto cc
bv:
	aY = *(*int32)(unsafe.Add(a, uint32(e+32)))
	gc = 8
	mw = *(*int32)(unsafe.Add(a, uint32(e+gc)))
	aZ = *(*int32)(unsafe.Add(a, uint32(mw+gc)))
	mx = base.B2i32(aY < aZ)
	if aY < aZ {
		goto cd
	}
	a0 = f9
ce:
	if aY < aZ {
		goto cf
	}
	a1 = aY - aZ
cg:
	if a0 < a1 {
		goto ch
	}
	gd = a0
ci:
	if as < aX {
		goto cj
	}
	ge = gd
ck:
	if aX < as {
		goto cl
	}
	gf = aX
cm:
	gg = gf
	gh = as
	gi = a1
	gj = ge
	goto bw
cd:
	a0 = -1
	goto ce
cf:
	a1 = -1
	goto cg
ch:
	gd = a1
	goto ci
cj:
	ge = a0
	goto ck
cl:
	gf = as
	goto cm
b2:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	gu = 8
	mE = *(*int32)(unsafe.Add(a, uint32(e+gu)))
	a5 = *(*int32)(unsafe.Add(a, uint32(mE+gu)))
	mF = base.B2i32(a4 < a5)
	if a4 < a5 {
		goto cn
	}
	a6 = gr
co:
	if a4 < a5 {
		goto cp
	}
	a7 = a4 - a5
cq:
	if a6 < a7 {
		goto cr
	}
	gv = a6
cs:
	if at < a3 {
		goto ct
	}
	gw = gv
cu:
	if a3 < at {
		goto cv
	}
	gx = a3
cw:
	gy = gx
	gz = at
	gA = a7
	gB = gw
	goto b3
cn:
	a6 = -1
	goto co
cp:
	a7 = -1
	goto cq
cr:
	gv = a7
	goto cs
ct:
	gw = a6
	goto cu
cv:
	gx = at
	goto cw
aI:
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	mR = *(*int32)(unsafe.Add(a, uint32(a9)))
	mS = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	gK = 1
	mT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	mV = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	cS = Fn4524(m, au, mQ, mR, mS+gK, mT, mU+gK, mV)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gL {
		av = cS
		goto h
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gM
	if gM != 0 {
		av = cS
		goto h
	}
	Fn2323(m, au)
	a = m.M
	av = cS
	goto h
aA:
	gQ = 12
	m4 = *(*int32)(unsafe.Add(a, uint32(m2+gQ)))
	m5 = Fn1954(m, m4, aw, ba+gQ)
	a = m.M
	if m5 != 0 {
		goto cx
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, m6, 16778734)
	a = m.M
cx:
	gR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gR {
		goto K
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gS
	if gS != 0 {
		goto K
	}
	Fn2323(m, aw)
	a = m.M
K:
	m7 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	y = m7
	goto aB
aC:
	if 1073741823 < bb {
		goto L
	}
	gU = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gU
	if gU != 0 {
		goto L
	}
	Fn2323(m, y)
	a = m.M
L:
	m9 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = m9
	gV = 28
	na = *(*int32)(unsafe.Add(a, uint32(o+gV)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd+gV)))
	gW = ne + 20
	nf = *(*int32)(unsafe.Add(a, uint32(gW)))
	ax = nf + 1
	*(*int32)(unsafe.Add(a, uint32(gW))) = ax
	if ax == -1 {
		c = -1
		goto a
	}
	gX = 4
	bc = 0
	gY = o + gX
	bd = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = 16868997
	g0 = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	if g0&64 == bc {
		be = bc
		goto M
	}
	ng = Fn9540(m, gZ)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if ng != g1 {
		be = bc
		goto M
	}
	if g0&32 == 0 {
		goto cy
	}
	g2 = bd + 20
cz:
	ni = Fn9530(m, g2, gZ, g1)
	a = m.M
	be = base.B2i32(ni == 0)
M:
	if be == 0 {
		goto cA
	}
	g7 = 3
	g8 = 102
	g9 = 19571608
cB:
	ha = 0
	dc = bc
	dd = ha
	bj = ha
	ho = g7
	hp = g8
	hq = g9
	hr = 1
cC:
	nv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	de = *(*int32)(unsafe.Add(a, uint32(nv+28)))
	qG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qH
	bk = -1
	hs = 1
	ht = b + 384
	nw = m.G0
	hu = 16
	z = nw - hu
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	hv = de + 8
	qI = *(*int64)(unsafe.Add(a, uint32(hv)))
	*(*int64)(unsafe.Add(a, uint32(z))) = qI
	df = de + hu
	nx = *(*int32)(unsafe.Add(a, uint32(df)))
	ny = Fn4148(m, z, nx+hs)
	a = m.M
	if ny == bk {
		dg = bk
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	nz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(de+12))) = nz
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = hx + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = hy
	if hy == 0 {
		dg = bk
		goto N
	}
	bl = hw + hx*44
	*(*int32)(unsafe.Add(a, uint32(bl))) = 57
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = hs
	qJ = *(*int64)(unsafe.Add(a, uint32(ht)))
	*(*int64)(unsafe.Add(a, uint32(bl+8))) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(ht)+8))
	*(*int64)(unsafe.Add(a, uint32(bl+16))) = qK
	dg = 0
N:
	m.G0 = z + 16
	if dg == -1 {
		c = bk
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dh = *(*int32)(unsafe.Add(a, uint32(nA+28)))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qM
	bm = -1
	hz = b + 368
	nB = m.G0
	hA = 16
	A = nB - hA
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	hB = dh + 8
	qN = *(*int64)(unsafe.Add(a, uint32(hB)))
	*(*int64)(unsafe.Add(a, uint32(A))) = qN
	di = dh + hA
	nC = *(*int32)(unsafe.Add(a, uint32(di)))
	nD = Fn4148(m, A, nC+1)
	a = m.M
	if nD == bm {
		dj = bm
		goto O
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	nE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(dh+12))) = nE
	hD = *(*int32)(unsafe.Add(a, uint32(di)))
	hE = hD + 1
	*(*int32)(unsafe.Add(a, uint32(di))) = hE
	if hE == 0 {
		dj = bm
		goto O
	}
	bn = hC + hD*44
	*(*int32)(unsafe.Add(a, uint32(bn))) = 80
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = ho
	qO = *(*int64)(unsafe.Add(a, uint32(hz)))
	*(*int64)(unsafe.Add(a, uint32(bn+8))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(hz)+8))
	*(*int64)(unsafe.Add(a, uint32(bn+16))) = qP
	dj = 0
O:
	m.G0 = A + 16
	if dj == -1 {
		c = bm
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dk = *(*int32)(unsafe.Add(a, uint32(nF+28)))
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qR
	bo = -1
	hF = b + 352
	nG = m.G0
	hG = 16
	B = nG - hG
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	hH = dk + 8
	qS = *(*int64)(unsafe.Add(a, uint32(hH)))
	*(*int64)(unsafe.Add(a, uint32(B))) = qS
	dl = dk + hG
	nH = *(*int32)(unsafe.Add(a, uint32(dl)))
	nI = Fn4148(m, B, nH+1)
	a = m.M
	if nI == bo {
		dm = bo
		goto P
	}
	hI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	nJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(dk+12))) = nJ
	hJ = *(*int32)(unsafe.Add(a, uint32(dl)))
	hK = hJ + 1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hK
	if hK == 0 {
		dm = bo
		goto P
	}
	bp = hI + hJ*44
	*(*int32)(unsafe.Add(a, uint32(bp))) = 73
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = 0
	qT = *(*int64)(unsafe.Add(a, uint32(hF)))
	*(*int64)(unsafe.Add(a, uint32(bp+8))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(hF)+8))
	*(*int64)(unsafe.Add(a, uint32(bp+16))) = qU
	dm = 0
P:
	m.G0 = B + 16
	if dm == -1 {
		c = bo
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dn = *(*int32)(unsafe.Add(a, uint32(nK+28)))
	qV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qW
	bq = -1
	hL = b + 336
	nL = m.G0
	hM = 16
	C = nL - hM
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	hN = dn + 8
	qX = *(*int64)(unsafe.Add(a, uint32(hN)))
	*(*int64)(unsafe.Add(a, uint32(C))) = qX
	do = dn + hM
	nM = *(*int32)(unsafe.Add(a, uint32(do)))
	nN = Fn4148(m, C, nM+1)
	a = m.M
	if nN == bq {
		dp = bq
		goto Q
	}
	hO = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	nO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(dn+12))) = nO
	hP = *(*int32)(unsafe.Add(a, uint32(do)))
	hQ = hP + 1
	*(*int32)(unsafe.Add(a, uint32(do))) = hQ
	if hQ == 0 {
		dp = bq
		goto Q
	}
	br = hO + hP*44
	*(*int32)(unsafe.Add(a, uint32(br))) = 99
	*(*int32)(unsafe.Add(a, uint32(br+4))) = ax
	qY = *(*int64)(unsafe.Add(a, uint32(hL)))
	*(*int64)(unsafe.Add(a, uint32(br+8))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(hL)+8))
	*(*int64)(unsafe.Add(a, uint32(br+16))) = qZ
	dp = 0
Q:
	m.G0 = C + 16
	if dp == -1 {
		c = bq
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dq = *(*int32)(unsafe.Add(a, uint32(nP+28)))
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q1
	bs = -1
	hR = b + 320
	nQ = m.G0
	hS = 16
	D = nQ - hS
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	hT = dq + 8
	q2 = *(*int64)(unsafe.Add(a, uint32(hT)))
	*(*int64)(unsafe.Add(a, uint32(D))) = q2
	dr = dq + hS
	nR = *(*int32)(unsafe.Add(a, uint32(dr)))
	nS = Fn4148(m, D, nR+1)
	a = m.M
	if nS == bs {
		ds = bs
		goto R
	}
	hU = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	nT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(dq+12))) = nT
	hV = *(*int32)(unsafe.Add(a, uint32(dr)))
	hW = hV + 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hW
	if hW == 0 {
		ds = bs
		goto R
	}
	bt = hU + hV*44
	*(*int32)(unsafe.Add(a, uint32(bt))) = 29
	*(*int32)(unsafe.Add(a, uint32(bt+4))) = 0
	q3 = *(*int64)(unsafe.Add(a, uint32(hR)))
	*(*int64)(unsafe.Add(a, uint32(bt+8))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(hR)+8))
	*(*int64)(unsafe.Add(a, uint32(bt+16))) = q4
	ds = 0
R:
	m.G0 = D + 16
	if ds == -1 {
		c = bs
		goto a
	}
	hX = dc | dd
	if hX != 1 {
		goto cD
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dt = *(*int32)(unsafe.Add(a, uint32(nU+28)))
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q6
	bu = -1
	hY = b + 288
	nV = m.G0
	hZ = 16
	E = nV - hZ
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	h0 = dt + 8
	q7 = *(*int64)(unsafe.Add(a, uint32(h0)))
	*(*int64)(unsafe.Add(a, uint32(E))) = q7
	du = dt + hZ
	nW = *(*int32)(unsafe.Add(a, uint32(du)))
	nX = Fn4148(m, E, nW+1)
	a = m.M
	if nX == bu {
		dv = bu
		goto S
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	nY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(dt+12))) = nY
	h2 = *(*int32)(unsafe.Add(a, uint32(du)))
	h3 = h2 + 1
	*(*int32)(unsafe.Add(a, uint32(du))) = h3
	if h3 == 0 {
		dv = bu
		goto S
	}
	bv = h1 + h2*44
	*(*int32)(unsafe.Add(a, uint32(bv))) = 44
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = 0
	q8 = *(*int64)(unsafe.Add(a, uint32(hY)))
	*(*int64)(unsafe.Add(a, uint32(bv+8))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(hY)+8))
	*(*int64)(unsafe.Add(a, uint32(bv+16))) = q9
	dv = 0
S:
	m.G0 = E + 16
	if dv != -1 {
		goto l
	}
	c = bu
	goto a
T:
	pC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b4 = *(*int32)(unsafe.Add(a, uint32(pC+28)))
	pD = m.G0
	r = pD - 16
	m.G0 = r
	jZ = b4 + 28
	b5 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b5
	j0 = b4 + 24
	pE = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = pE
	j1 = -1
	pF = Fn4148(m, r, ax)
	a = m.M
	if pF == j1 {
		j5 = j1
		goto cE
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = eg
	j2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j2
	if j2 <= b5 {
		goto cF
	}
	j3 = b5
	eh = eg + b5<<2
cG:
	*(*int32)(unsafe.Add(a, uint32(eh))) = -111
	j4 = j3 + 1
	pG = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	if j4 < pG {
		j3 = j4
		eh = eh + 4
		goto cG
	}
cF:
	pH = *(*int32)(unsafe.Add(a, uint32(b4+16)))
	*(*int32)(unsafe.Add(a, uint32(eg+ax<<2))) = pH
	j5 = 0
cE:
	m.G0 = r + 16
	if j5 == -1 {
		c = -1
		goto a
	}
	goto c
cH:
	hb = o + 4
	bg = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = 16901327
	cY = 0
	hd = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	if hd&64 == cY {
		cZ = cY
		goto U
	}
	nm = Fn9540(m, hc)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if nm != he {
		cZ = cY
		goto U
	}
	if hd&32 == 0 {
		goto cI
	}
	hf = bg + 20
cJ:
	no = Fn9530(m, hf, hc, he)
	a = m.M
	cZ = base.B2i32(no == 0)
U:
	if cZ == 0 {
		goto cK
	}
	c0 = 0
	c7 = 1
	c8 = c0
	c9 = c0
	da = 2
	db = c0
V:
	dc = c7
	dd = c8
	bj = c9
	ho = da
	hp = -1
	hq = db
	hr = 0
	goto cC
cA:
	bf = *(*int32)(unsafe.Add(a, uint32(gY)))
	g3 = 16779664
	cW = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(bf+16)))
	if g4&64 == cW {
		cX = cW
		goto W
	}
	nj = Fn9540(m, g3)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	if nj != g5 {
		cX = cW
		goto W
	}
	if g4&32 == 0 {
		goto cL
	}
	g6 = bf + 20
cM:
	nl = Fn9530(m, g6, g3, g5)
	a = m.M
	cX = base.B2i32(nl == 0)
W:
	if cX == 0 {
		goto cH
	}
	g7 = gX
	g8 = 99
	g9 = 19571624
	goto cB
cy:
	nh = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	g2 = nh
	goto cz
cL:
	nk = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	g6 = nk
	goto cM
cK:
	bh = *(*int32)(unsafe.Add(a, uint32(hb)))
	hg = 16785353
	c1 = 0
	hh = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	if hh&64 == c1 {
		c2 = c1
		goto X
	}
	np = Fn9540(m, hg)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	if np != hi {
		c2 = c1
		goto X
	}
	if hh&32 == 0 {
		goto cN
	}
	hj = bh + 20
cO:
	nr = Fn9530(m, hj, hg, hi)
	a = m.M
	c2 = base.B2i32(nr == 0)
X:
	if c2 == 0 {
		goto cP
	}
	c3 = 0
	c7 = c3
	c8 = 1
	c9 = c3
	da = 5
	db = c3
	goto V
cI:
	nn = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	hf = nn
	goto cJ
cP:
	bi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	hk = 16794619
	c4 = 0
	hl = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	if hl&64 == c4 {
		c5 = c4
		goto Y
	}
	ns = Fn9540(m, hk)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	if ns != hm {
		c5 = c4
		goto Y
	}
	if hl&32 == 0 {
		goto cQ
	}
	hn = bi + 20
cR:
	nu = Fn9530(m, hn, hk, hm)
	a = m.M
	c5 = base.B2i32(nu == 0)
Y:
	if c5 == 0 {
		goto T
	}
	c6 = 0
	c7 = c6
	c8 = c6
	c9 = 1
	da = 6
	db = c6
	goto V
cN:
	nq = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	hj = nq
	goto cO
cQ:
	nt = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	hn = nt
	goto cR
l:
	ia = -1
	n4 = Fn4150(m, l0, cV)
	a = m.M
	if n4 == ia {
		c = ia
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5+28)))
	ib = n6 + 20
	n7 = *(*int32)(unsafe.Add(a, uint32(ib)))
	G = n7 + 1
	*(*int32)(unsafe.Add(a, uint32(ib))) = G
	if G == -1 {
		c = -1
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8+28)))
	ic = n9 + 20
	oa = *(*int32)(unsafe.Add(a, uint32(ic)))
	ay = oa + 1
	*(*int32)(unsafe.Add(a, uint32(ic))) = ay
	if ay == -1 {
		c = -1
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dz = *(*int32)(unsafe.Add(a, uint32(ob+28)))
	rf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rg
	by = -1
	id = b + 272
	oc = m.G0
	ie = 16
	H = oc - ie
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	ig = dz + 8
	rh = *(*int64)(unsafe.Add(a, uint32(ig)))
	*(*int64)(unsafe.Add(a, uint32(H))) = rh
	dA = dz + ie
	od = *(*int32)(unsafe.Add(a, uint32(dA)))
	oe = Fn4148(m, H, od+1)
	a = m.M
	if oe == by {
		dB = by
		goto Z
	}
	ih = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih
	of = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(dz+12))) = of
	ii = *(*int32)(unsafe.Add(a, uint32(dA)))
	ij = ii + 1
	*(*int32)(unsafe.Add(a, uint32(dA))) = ij
	if ij == 0 {
		dB = by
		goto Z
	}
	bz = ih + ii*44
	*(*int32)(unsafe.Add(a, uint32(bz))) = 31
	*(*int32)(unsafe.Add(a, uint32(bz+4))) = 0
	ri = *(*int64)(unsafe.Add(a, uint32(id)))
	*(*int64)(unsafe.Add(a, uint32(bz+8))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(id)+8))
	*(*int64)(unsafe.Add(a, uint32(bz+16))) = rj
	dB = 0
Z:
	m.G0 = H + 16
	if dB == -1 {
		c = by
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(og+28)))
	oh = m.G0
	p = oh - 16
	m.G0 = p
	ik = bA + 28
	bB = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bB
	il = bA + 24
	oi = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(p))) = oi
	im = -1
	oj = Fn4148(m, p, G)
	a = m.M
	if oj == im {
		iq = im
		goto cS
	}
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(il))) = dC
	in = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(ik))) = in
	if in <= bB {
		goto cT
	}
	io = bB
	dD = dC + bB<<2
cU:
	*(*int32)(unsafe.Add(a, uint32(dD))) = -111
	ip = io + 1
	ok = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if ip < ok {
		io = ip
		dD = dD + 4
		goto cU
	}
cT:
	ol = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	*(*int32)(unsafe.Add(a, uint32(dC+G<<2))) = ol
	iq = 0
cS:
	m.G0 = p + 16
	if iq == -1 {
		c = -1
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dE = *(*int32)(unsafe.Add(a, uint32(om+28)))
	rk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rl
	bC = -1
	ir = b + 256
	on = m.G0
	is = 16
	I = on - is
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 429496729644
	it = dE + 8
	rm = *(*int64)(unsafe.Add(a, uint32(it)))
	*(*int64)(unsafe.Add(a, uint32(I))) = rm
	dF = dE + is
	oo = *(*int32)(unsafe.Add(a, uint32(dF)))
	op = Fn4148(m, I, oo+1)
	a = m.M
	if op == bC {
		dG = bC
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	oq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(dE+12))) = oq
	iv = *(*int32)(unsafe.Add(a, uint32(dF)))
	iw = iv + 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iw
	if iw == 0 {
		dG = bC
		goto aa
	}
	bD = iu + iv*44
	*(*int32)(unsafe.Add(a, uint32(bD))) = 68
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = ay
	rn = *(*int64)(unsafe.Add(a, uint32(ir)))
	*(*int64)(unsafe.Add(a, uint32(bD+8))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(ir)+8))
	*(*int64)(unsafe.Add(a, uint32(bD+16))) = ro
	dG = 0
aa:
	m.G0 = I + 16
	if dG == -1 {
		c = bC
		goto a
	}
	or = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(or+28)))
	if hX == 0 {
		goto cV
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rq
	bE = -1
	ix = b + 176
	os = m.G0
	iy = 16
	J = os - iy
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 429496729644
	iz = k + 8
	rr = *(*int64)(unsafe.Add(a, uint32(iz)))
	*(*int64)(unsafe.Add(a, uint32(J))) = rr
	dH = k + iy
	ot = *(*int32)(unsafe.Add(a, uint32(dH)))
	ou = Fn4148(m, J, ot+1)
	a = m.M
	if ou == bE {
		dI = bE
		goto ab
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	ov = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ov
	iB = *(*int32)(unsafe.Add(a, uint32(dH)))
	iC = iB + 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iC
	if iC == 0 {
		dI = bE
		goto ab
	}
	bF = iA + iB*44
	*(*int32)(unsafe.Add(a, uint32(bF))) = 77
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = 3
	rs = *(*int64)(unsafe.Add(a, uint32(ix)))
	*(*int64)(unsafe.Add(a, uint32(bF+8))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(ix)+8))
	*(*int64)(unsafe.Add(a, uint32(bF+16))) = rt
	dI = 0
ab:
	m.G0 = J + 16
	if dI == -1 {
		c = bE
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ow+28)))
	ru = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rv
	bG = -1
	iD = b + 160
	ox = m.G0
	iE = 16
	K = ox - iE
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 429496729644
	iF = dJ + 8
	rw = *(*int64)(unsafe.Add(a, uint32(iF)))
	*(*int64)(unsafe.Add(a, uint32(K))) = rw
	dK = dJ + iE
	oy = *(*int32)(unsafe.Add(a, uint32(dK)))
	oz = Fn4148(m, K, oy+1)
	a = m.M
	if oz == bG {
		dL = bG
		goto ac
	}
	iG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	oA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(dJ+12))) = oA
	iH = *(*int32)(unsafe.Add(a, uint32(dK)))
	iI = iH + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = iI
	if iI == 0 {
		dL = bG
		goto ac
	}
	bH = iG + iH*44
	*(*int32)(unsafe.Add(a, uint32(bH))) = 257
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = G
	rx = *(*int64)(unsafe.Add(a, uint32(iD)))
	*(*int64)(unsafe.Add(a, uint32(bH+8))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(iD)+8))
	*(*int64)(unsafe.Add(a, uint32(bH+16))) = ry
	dL = 0
ac:
	m.G0 = K + 16
	if dL != -1 {
		goto m
	}
	c = bG
	goto a
cD:
	if bj == 0 {
		goto l
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dw = *(*int32)(unsafe.Add(a, uint32(nZ+28)))
	ra = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = rb
	bw = -1
	h4 = b + 304
	n0 = m.G0
	h5 = 16
	F = n0 - h5
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	h6 = dw + 8
	rc = *(*int64)(unsafe.Add(a, uint32(h6)))
	*(*int64)(unsafe.Add(a, uint32(F))) = rc
	dx = dw + h5
	n1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	n2 = Fn4148(m, F, n1+1)
	a = m.M
	if n2 == bw {
		dy = bw
		goto ad
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	n3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(dw+12))) = n3
	h8 = *(*int32)(unsafe.Add(a, uint32(dx)))
	h9 = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = h9
	if h9 == 0 {
		dy = bw
		goto ad
	}
	bx = h7 + h8*44
	*(*int32)(unsafe.Add(a, uint32(bx))) = 46
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = 0
	rd = *(*int64)(unsafe.Add(a, uint32(h4)))
	*(*int64)(unsafe.Add(a, uint32(bx+8))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(h4)+8))
	*(*int64)(unsafe.Add(a, uint32(bx+16))) = re
	dy = 0
ad:
	m.G0 = F + 16
	if dy == -1 {
		c = bw
		goto a
	}
	goto l
m:
	oT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dW = *(*int32)(unsafe.Add(a, uint32(oT+28)))
	oU = 0
	rT = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rT
	rU = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rU
	bQ = -1
	i7 = b + 144
	oV = m.G0
	i8 = 16
	Q = oV - i8
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 429496729644
	i9 = dW + 8
	rV = *(*int64)(unsafe.Add(a, uint32(i9)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = rV
	dX = dW + i8
	oW = *(*int32)(unsafe.Add(a, uint32(dX)))
	oX = Fn4148(m, Q, oW+1)
	a = m.M
	if oX == bQ {
		dY = bQ
		goto ae
	}
	ja = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = ja
	oY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(dW+12))) = oY
	jb = *(*int32)(unsafe.Add(a, uint32(dX)))
	jc = jb + 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jc
	if jc == 0 {
		dY = bQ
		goto ae
	}
	bR = ja + jb*44
	*(*int32)(unsafe.Add(a, uint32(bR))) = 28
	*(*int32)(unsafe.Add(a, uint32(bR+4))) = oU
	rW = *(*int64)(unsafe.Add(a, uint32(i7)))
	*(*int64)(unsafe.Add(a, uint32(bR+8))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(i7)+8))
	*(*int64)(unsafe.Add(a, uint32(bR+16))) = rX
	dY = 0
ae:
	m.G0 = Q + 16
	if dY == -1 {
		c = bQ
		goto a
	}
	if hr == 0 {
		goto cW
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rZ
	jd = b + 128
	if be != 0 {
		goto cX
	}
	je = 19571608
cY:
	oZ = m.G0
	az = oZ - 16
	m.G0 = az
	jf = Fn4235(m, l0, je)
	a = m.M
	if 0 <= jf {
		goto cZ
	}
	ji = -1
c0:
	m.G0 = az + 16
	if ji == -1 {
		c = -1
		goto a
	}
cW:
	o2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dZ = *(*int32)(unsafe.Add(a, uint32(o2+28)))
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r3
	bS = -1
	jj = b + 112
	o3 = m.G0
	jk = 16
	R = o3 - jk
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 429496729644
	jl = dZ + 8
	r4 = *(*int64)(unsafe.Add(a, uint32(jl)))
	*(*int64)(unsafe.Add(a, uint32(R))) = r4
	d0 = dZ + jk
	o4 = *(*int32)(unsafe.Add(a, uint32(d0)))
	o5 = Fn4148(m, R, o4+1)
	a = m.M
	if o5 == bS {
		d1 = bS
		goto af
	}
	jm = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jm
	o6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(dZ+12))) = o6
	jn = *(*int32)(unsafe.Add(a, uint32(d0)))
	jo = jn + 1
	*(*int32)(unsafe.Add(a, uint32(d0))) = jo
	if jo == 0 {
		d1 = bS
		goto af
	}
	bT = jm + jn*44
	*(*int32)(unsafe.Add(a, uint32(bT))) = 257
	*(*int32)(unsafe.Add(a, uint32(bT+4))) = X
	r5 = *(*int64)(unsafe.Add(a, uint32(jj)))
	*(*int64)(unsafe.Add(a, uint32(bT+8))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(jj)+8))
	*(*int64)(unsafe.Add(a, uint32(bT+16))) = r6
	d1 = 0
af:
	m.G0 = R + 16
	if d1 == -1 {
		c = bS
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bU = *(*int32)(unsafe.Add(a, uint32(o7+28)))
	o8 = m.G0
	q = o8 - 16
	m.G0 = q
	jp = bU + 28
	bV = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bV
	jq = bU + 24
	o9 = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o9
	jr = -1
	pa = Fn4148(m, q, ay)
	a = m.M
	if pa == jr {
		jv = jr
		goto c1
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = d2
	js = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(jp))) = js
	if js <= bV {
		goto c2
	}
	jt = bV
	d3 = d2 + bV<<2
c3:
	*(*int32)(unsafe.Add(a, uint32(d3))) = -111
	ju = jt + 1
	pb = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	if ju < pb {
		jt = ju
		d3 = d3 + 4
		goto c3
	}
c2:
	pc = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	*(*int32)(unsafe.Add(a, uint32(d2+ay<<2))) = pc
	jv = 0
c1:
	m.G0 = q + 16
	if jv == -1 {
		c = -1
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d4 = *(*int32)(unsafe.Add(a, uint32(pd+28)))
	pe = 0
	r7 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r7
	r8 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r8
	bW = -1
	jw = b + 96
	pf = m.G0
	jx = 16
	S = pf - jx
	m.G0 = S
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 429496729644
	jy = d4 + 8
	r9 = *(*int64)(unsafe.Add(a, uint32(jy)))
	*(*int64)(unsafe.Add(a, uint32(S))) = r9
	d5 = d4 + jx
	pg = *(*int32)(unsafe.Add(a, uint32(d5)))
	ph = Fn4148(m, S, pg+1)
	a = m.M
	if ph == bW {
		d6 = bW
		goto ag
	}
	jz = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz
	pi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(d4+12))) = pi
	jA = *(*int32)(unsafe.Add(a, uint32(d5)))
	jB = jA + 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jB
	if jB == 0 {
		d6 = bW
		goto ag
	}
	bX = jz + jA*44
	*(*int32)(unsafe.Add(a, uint32(bX))) = 9
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = pe
	sa = *(*int64)(unsafe.Add(a, uint32(jw)))
	*(*int64)(unsafe.Add(a, uint32(bX+8))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(jw)+8))
	*(*int64)(unsafe.Add(a, uint32(bX+16))) = sb
	d6 = 0
ag:
	m.G0 = S + 16
	if d6 == -1 {
		c = bW
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d7 = *(*int32)(unsafe.Add(a, uint32(pj+28)))
	pk = 0
	sc = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sc
	sd = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sd
	bY = -1
	jC = b + 80
	pl = m.G0
	jD = 16
	T = pl - jD
	m.G0 = T
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 429496729644
	jE = d7 + 8
	se = *(*int64)(unsafe.Add(a, uint32(jE)))
	*(*int64)(unsafe.Add(a, uint32(T))) = se
	d8 = d7 + jD
	pm = *(*int32)(unsafe.Add(a, uint32(d8)))
	pn = Fn4148(m, T, pm+1)
	a = m.M
	if pn == bY {
		d9 = bY
		goto ah
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF
	po = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(d7+12))) = po
	jG = *(*int32)(unsafe.Add(a, uint32(d8)))
	jH = jG + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = jH
	if jH == 0 {
		d9 = bY
		goto ah
	}
	bZ = jF + jG*44
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 28
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = pk
	sf = *(*int64)(unsafe.Add(a, uint32(jC)))
	*(*int64)(unsafe.Add(a, uint32(bZ+8))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(jC)+8))
	*(*int64)(unsafe.Add(a, uint32(bZ+16))) = sg
	d9 = 0
ah:
	m.G0 = T + 16
	if d9 == -1 {
		c = bY
		goto a
	}
	if dc == 0 {
		goto c4
	}
	pp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ea = *(*int32)(unsafe.Add(a, uint32(pp+28)))
	sh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = si
	b0 = -1
	jI = b + 48
	pq = m.G0
	jJ = 16
	U = pq - jJ
	m.G0 = U
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 429496729644
	jK = ea + 8
	sj = *(*int64)(unsafe.Add(a, uint32(jK)))
	*(*int64)(unsafe.Add(a, uint32(U))) = sj
	eb = ea + jJ
	pr = *(*int32)(unsafe.Add(a, uint32(eb)))
	ps = Fn4148(m, U, pr+1)
	a = m.M
	if ps == b0 {
		ec = b0
		goto ai
	}
	jL = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jL
	pt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(ea+12))) = pt
	jM = *(*int32)(unsafe.Add(a, uint32(eb)))
	jN = jM + 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = jN
	if jN == 0 {
		ec = b0
		goto ai
	}
	b1 = jL + jM*44
	*(*int32)(unsafe.Add(a, uint32(b1))) = 51
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = 6
	sk = *(*int64)(unsafe.Add(a, uint32(jI)))
	*(*int64)(unsafe.Add(a, uint32(b1+8))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(jI)+8))
	*(*int64)(unsafe.Add(a, uint32(b1+16))) = sl
	ec = 0
ai:
	m.G0 = U + 16
	if ec != -1 {
		goto n
	}
	c = b0
	goto a
cV:
	if bj == 0 {
		goto c5
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rA
	bI = -1
	iJ = b + 208
	oB = m.G0
	iK = 16
	L = oB - iK
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 429496729644
	iL = k + 8
	rB = *(*int64)(unsafe.Add(a, uint32(iL)))
	*(*int64)(unsafe.Add(a, uint32(L))) = rB
	dM = k + iK
	oC = *(*int32)(unsafe.Add(a, uint32(dM)))
	oD = Fn4148(m, L, oC+1)
	a = m.M
	if oD == bI {
		dN = bI
		goto aj
	}
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	oE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = oE
	iN = *(*int32)(unsafe.Add(a, uint32(dM)))
	iO = iN + 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = iO
	if iO == 0 {
		dN = bI
		goto aj
	}
	bJ = iM + iN*44
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 106
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = 3
	rC = *(*int64)(unsafe.Add(a, uint32(iJ)))
	*(*int64)(unsafe.Add(a, uint32(bJ+8))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(iJ)+8))
	*(*int64)(unsafe.Add(a, uint32(bJ+16))) = rD
	dN = 0
aj:
	m.G0 = L + 16
	if dN == -1 {
		c = bI
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dO = *(*int32)(unsafe.Add(a, uint32(oF+28)))
	rE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = rF
	bK = -1
	iP = b + 192
	oG = m.G0
	iQ = 16
	N = oG - iQ
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 429496729644
	iR = dO + 8
	rG = *(*int64)(unsafe.Add(a, uint32(iR)))
	*(*int64)(unsafe.Add(a, uint32(N))) = rG
	dP = dO + iQ
	oH = *(*int32)(unsafe.Add(a, uint32(dP)))
	oI = Fn4148(m, N, oH+1)
	a = m.M
	if oI == bK {
		dQ = bK
		goto ak
	}
	iS = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	oJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(dO+12))) = oJ
	iT = *(*int32)(unsafe.Add(a, uint32(dP)))
	iU = iT + 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iU
	if iU == 0 {
		dQ = bK
		goto ak
	}
	bL = iS + iT*44
	*(*int32)(unsafe.Add(a, uint32(bL))) = 257
	*(*int32)(unsafe.Add(a, uint32(bL+4))) = G
	rH = *(*int64)(unsafe.Add(a, uint32(iP)))
	*(*int64)(unsafe.Add(a, uint32(bL+8))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(iP)+8))
	*(*int64)(unsafe.Add(a, uint32(bL+16))) = rI
	dQ = 0
ak:
	m.G0 = N + 16
	if dQ != -1 {
		goto m
	}
	c = bK
	goto a
c5:
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rK
	bM = -1
	iV = b + 240
	oK = m.G0
	iW = 16
	O = oK - iW
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 429496729644
	iX = k + 8
	rL = *(*int64)(unsafe.Add(a, uint32(iX)))
	*(*int64)(unsafe.Add(a, uint32(O))) = rL
	dR = k + iW
	oL = *(*int32)(unsafe.Add(a, uint32(dR)))
	oM = Fn4148(m, O, oL+1)
	a = m.M
	if oM == bM {
		dS = bM
		goto al
	}
	iY = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iY
	oN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = oN
	iZ = *(*int32)(unsafe.Add(a, uint32(dR)))
	i0 = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = i0
	if i0 == 0 {
		dS = bM
		goto al
	}
	bN = iY + iZ*44
	*(*int32)(unsafe.Add(a, uint32(bN))) = 37
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = 0
	rM = *(*int64)(unsafe.Add(a, uint32(iV)))
	*(*int64)(unsafe.Add(a, uint32(bN+8))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(iV)+8))
	*(*int64)(unsafe.Add(a, uint32(bN+16))) = rN
	dS = 0
al:
	m.G0 = O + 16
	if dS == -1 {
		c = bM
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dT = *(*int32)(unsafe.Add(a, uint32(oO+28)))
	rO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rP
	bO = -1
	i1 = b + 224
	oP = m.G0
	i2 = 16
	P = oP - i2
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 429496729644
	i3 = dT + 8
	rQ = *(*int64)(unsafe.Add(a, uint32(i3)))
	*(*int64)(unsafe.Add(a, uint32(P))) = rQ
	dU = dT + i2
	oQ = *(*int32)(unsafe.Add(a, uint32(dU)))
	oR = Fn4148(m, P, oQ+1)
	a = m.M
	if oR == bO {
		dV = bO
		goto am
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	oS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(dT+12))) = oS
	i5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	i6 = i5 + 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = i6
	if i6 == 0 {
		dV = bO
		goto am
	}
	bP = i4 + i5*44
	*(*int32)(unsafe.Add(a, uint32(bP))) = hp
	*(*int32)(unsafe.Add(a, uint32(bP+4))) = G
	rR = *(*int64)(unsafe.Add(a, uint32(i1)))
	*(*int64)(unsafe.Add(a, uint32(bP+8))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(i1)+8))
	*(*int64)(unsafe.Add(a, uint32(bP+16))) = rS
	dV = 0
am:
	m.G0 = P + 16
	if dV == -1 {
		c = bO
		goto a
	}
	goto m
cX:
	je = 19571624
	goto cY
cZ:
	o0 = Fn4261(m, l0)
	a = m.M
	r0 = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(jd)))
	*(*int64)(unsafe.Add(a, uint32(az))) = r1
	jg = -1
	o1 = Fn5004(m, o0, 81, jf, az)
	a = m.M
	if o1 == jg {
		goto c6
	}
	jh = 0
c7:
	ji = jh
	goto c0
c6:
	jh = jg
	goto c7
n:
	px = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ed = *(*int32)(unsafe.Add(a, uint32(px+28)))
	sq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sr
	b2 = -1
	jT = b + 32
	py = m.G0
	jU = 16
	V = py - jU
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 429496729644
	jV = ed + 8
	ss = *(*int64)(unsafe.Add(a, uint32(jV)))
	*(*int64)(unsafe.Add(a, uint32(V))) = ss
	ee = ed + jU
	pz = *(*int32)(unsafe.Add(a, uint32(ee)))
	pA = Fn4148(m, V, pz+1)
	a = m.M
	if pA == b2 {
		ef = b2
		goto an
	}
	jW = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	pB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(ed+12))) = pB
	jX = *(*int32)(unsafe.Add(a, uint32(ee)))
	jY = jX + 1
	*(*int32)(unsafe.Add(a, uint32(ee))) = jY
	if jY == 0 {
		ef = b2
		goto an
	}
	b3 = jW + jX*44
	*(*int32)(unsafe.Add(a, uint32(b3))) = 257
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = X
	st = *(*int64)(unsafe.Add(a, uint32(jT)))
	*(*int64)(unsafe.Add(a, uint32(b3+8))) = st
	su = *(*int64)(unsafe.Add(a, uint32(jT)+8))
	*(*int64)(unsafe.Add(a, uint32(b3+16))) = su
	ef = 0
an:
	m.G0 = V + 16
	if ef == -1 {
		c = b2
		goto a
	}
	goto T
c4:
	if dd|bj != 0 {
		goto n
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sn
	jO = b + 64
	pu = m.G0
	aA = pu - 16
	m.G0 = aA
	jP = Fn4235(m, l0, hq)
	a = m.M
	if 0 <= jP {
		goto c8
	}
	jS = -1
c9:
	m.G0 = aA + 16
	if jS == -1 {
		c = -1
		goto a
	}
	goto n
c8:
	pv = Fn4261(m, l0)
	a = m.M
	so = *(*int64)(unsafe.Add(a, uint32(jO)+8))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(jO)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = sp
	jQ = -1
	pw = Fn5004(m, pv, 81, jP, aA)
	a = m.M
	if pw == jQ {
		goto da
	}
	jR = 0
db:
	jS = jR
	goto c9
da:
	jR = jQ
	goto db
aG:
	kl = -1
	goto aH
}
func Fn4164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bI, b, e, f, g, h, s, v, au, bJ, t, bK, bL, bM, av, aw int32
	var J, bN, K, ax, bO, ay, i, az, L, N, bP, bQ, aA, bR, aB, aC int32
	var w, O, aD, aE, aF, P, bS, Q, aG, bT, bU, r, bV, j, aH, bW int32
	var aI, aJ, R, aK, bX, S, aL, T, aM, bY, x, U, aN, aO, aP, aQ int32
	var d, aR, aS, bZ, V, y, W, aT, b0, aU, k, aV, X, b1, b2, aW int32
	var b3, aX, aY, z, Y, b4, Z, A, aZ, b5, a0, l, a1, aa, b6, b7 int32
	var a2, b8, a3, a4, B, ab, a5, a6, ac, a7, ad, a8, b9, a9, ca, cb int32
	var cc, ae, C, ba, bb, cd, bc, n, bd, af, ce, cf, be, cg, bf, bg int32
	var D, ag, bh, ch, ah, E, bi, ai, bj, ci, o, bk, aj, cj, ck, bl int32
	var cl, bm, bn, F, ak, cm, al, bo, bp, cn, co, bq, cp, cq, am, G int32
	var br, cr, bs, p, bt, an, cs, ct, bu, cu, bv, bw, H, ao, bx, cv int32
	var u, cw, cx, cy, by, bz, ap, cz, aq, cA, bA, q, bB, ar, as, cB int32
	var cC, bC, cD, bD, bE, I, at, bF, bG, bH, c int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc int64
	bI = m.G0
	b = bI - 128
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if v < 31 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < au {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = au + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	t = Fn4236(m, bJ, 19697544, 1)
	a = m.M
	if t != 0 {
		goto v
	}
	J = -1
w:
	if 0 <= J {
		goto x
	}
	aD = 1
y:
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = aF
	if aF != 0 {
		goto e
	}
	Fn2323(m, 19697544)
	a = m.M
e:
	P = -1
	if aD != 0 {
		c = P
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Q = *(*int32)(unsafe.Add(a, uint32(bS+732)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	aG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bT = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	r = Fn5560(m, bT, bU, 19714864)
	a = m.M
	if r == 0 {
		c = P
		goto a
	}
	bV = m.G0
	j = bV - 16
	m.G0 = j
	aH = -1
	bW = Fn1954(m, Q, r, j+12)
	a = m.M
	if bW < 0 {
		d = aH
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aI != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	R = Fn1812(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	if R == 0 {
		d = aH
		goto b
	}
	aK = -1
	bX = Fn1964(m, Q, r, R)
	a = m.M
	if aK < bX {
		x = aJ
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		d = aK
		goto b
	}
	T = -1
	aM = aL + T
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	if aM == 0 {
		aP = S
		aQ = T
		goto g
	}
	d = T
b:
	m.G0 = j + 16
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	if d <= -1 {
		c = P
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	y = -1
	W = 1
	aT = b + 64
	b0 = m.G0
	aU = 16
	k = b0 - aU
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	aV = V + 8
	cL = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cL
	X = V + aU
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	b2 = Fn4148(m, k, b1+W)
	a = m.M
	if b2 == y {
		Y = y
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = b3
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	if aY == 0 {
		Y = y
		goto i
	}
	z = aW + aX*44
	*(*int32)(unsafe.Add(a, uint32(z))) = 79
	*(*int32)(unsafe.Add(a, uint32(z+4))) = d<<(uint(W)%32) | W
	cM = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cN
	Y = 0
i:
	m.G0 = k + 16
	if Y == -1 {
		c = y
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Z = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	A = -1
	aZ = b + 48
	b5 = m.G0
	a0 = 16
	l = b5 - a0
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	a1 = Z + 8
	cQ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cQ
	aa = Z + a0
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b7 = Fn4148(m, l, b6+1)
	a = m.M
	if b7 == A {
		ab = A
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = b8
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	if a4 == 0 {
		ab = A
		goto j
	}
	B = a2 + a3*44
	*(*int32)(unsafe.Add(a, uint32(B))) = 44
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
	cR = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(B+16))) = cS
	ab = 0
j:
	m.G0 = l + 16
	if ab == -1 {
		c = A
		goto a
	}
	a5 = l1 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto k
	}
	ac = a6
	a7 = -1
	ad = 8
A:
	a8 = a7 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b9 <= a8 {
		goto k
	}
	a9 = -1
	ca = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	cb = Fn4150(m, l0, ca)
	a = m.M
	if cb == a9 {
		c = a9
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ae = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	cT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	C = -1
	ba = 1
	bb = b + 32
	cd = m.G0
	bc = 16
	n = cd - bc
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	bd = ae + 8
	cV = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cV
	af = ae + bc
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	cf = Fn4148(m, n, ce+ba)
	a = m.M
	if cf == C {
		ag = C
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = cg
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = bg
	if bg == 0 {
		ag = C
		goto l
	}
	D = be + bf*44
	*(*int32)(unsafe.Add(a, uint32(D))) = 77
	*(*int32)(unsafe.Add(a, uint32(D+4))) = ba
	cW = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(D+8))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(D+16))) = cX
	ag = 0
l:
	m.G0 = n + 16
	if ag == -1 {
		c = C
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bh != 0 {
		ac = bh
		a7 = a8
		ad = ad + 4
		goto A
	}
k:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	cY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	E = -1
	bi = 1
	ai = 16
	bj = b + ai
	ci = m.G0
	o = ci - ai
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bk = ah + 8
	c0 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(o))) = c0
	aj = ah + ai
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	ck = Fn4148(m, o, cj+bi)
	a = m.M
	if ck == E {
		ak = E
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = cl
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn
	if bn == 0 {
		ak = E
		goto m
	}
	F = bl + bm*44
	*(*int32)(unsafe.Add(a, uint32(F))) = 50
	*(*int32)(unsafe.Add(a, uint32(F+4))) = bi
	c1 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(F+8))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(F+16))) = c2
	ak = 0
m:
	m.G0 = o + 16
	if ak != -1 {
		goto c
	}
	c = E
a:
	m.G0 = b + 128
	return c
c:
	c = 0
	goto a
d:
	bx = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bx {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bx + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	cv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	u = Fn4236(m, cv, 19697544, 1)
	a = m.M
	if u != 0 {
		goto C
	}
	ap = -1
D:
	if 0 <= ap {
		goto E
	}
	bF = 1
F:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = bH
	if bH != 0 {
		goto n
	}
	Fn2323(m, 19697544)
	a = m.M
n:
	if bF != 0 {
		c = -1
		goto a
	}
	goto c
t:
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if cm < 1 {
		goto G
	}
	al = s + 8
	bo = 0
H:
	bp = -1
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	co = Fn4150(m, l0, cn)
	a = m.M
	if co == bp {
		c = bp
		goto a
	}
	bq = bo + 1
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if bq < cp {
		al = al + 4
		bo = bq
		goto H
	}
G:
	if v < 2 {
		goto I
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	am = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	G = -1
	br = b + 96
	cr = m.G0
	bs = 16
	p = cr - bs
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	bt = am + 8
	c5 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(p))) = c5
	an = am + bs
	cs = *(*int32)(unsafe.Add(a, uint32(an)))
	ct = Fn4148(m, p, cs+1)
	a = m.M
	if ct == G {
		ao = G
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	cu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(am+12))) = cu
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bw
	if bw == 0 {
		ao = G
		goto o
	}
	H = bu + bv*44
	*(*int32)(unsafe.Add(a, uint32(H))) = 48
	*(*int32)(unsafe.Add(a, uint32(H+4))) = v
	c6 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(H+8))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = c7
	ao = 0
o:
	m.G0 = p + 16
	if ao != -1 {
		goto c
	}
	c = G
	goto a
x:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	K = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	ax = b + 80
	bO = m.G0
	ay = 16
	i = bO - ay
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	az = K + 8
	cG = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cG
	L = -1
	N = K + ay
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	bQ = Fn4148(m, i, bP+1)
	a = m.M
	if bQ == L {
		O = L
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(K+12))) = bR
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	if aC == 0 {
		O = L
		goto p
	}
	w = aA + aB*44
	*(*int32)(unsafe.Add(a, uint32(w))) = 81
	*(*int32)(unsafe.Add(a, uint32(w+4))) = J
	cH = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = cI
	O = 0
p:
	m.G0 = i + 16
	aD = base.B2i32(O == -1)
	goto y
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+728)))
	bM = Fn4234(m, bL, t)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto q
	}
	Fn2323(m, t)
	a = m.M
q:
	J = bM
	goto w
g:
	Fn2323(m, aP)
	a = m.M
	d = aQ
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if aN <= 1073741823 {
		goto J
	}
	d = x
	goto b
z:
	bY = Fn1790(m, aI)
	a = m.M
	x = bY
	goto f
J:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aO
	if aO != 0 {
		d = x
		goto b
	}
	aP = U
	aQ = x
	goto g
I:
	if v != 0 {
		goto c
	}
	goto d
E:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aq = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	cA = m.G0
	bA = 16
	q = cA - bA
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	bB = aq + 8
	da = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(q))) = da
	ar = -1
	as = aq + bA
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	cC = Fn4148(m, q, cB+1)
	a = m.M
	if cC == ar {
		at = ar
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = cD
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bE
	if bE == 0 {
		at = ar
		goto r
	}
	I = bC + bD*44
	*(*int32)(unsafe.Add(a, uint32(I))) = 81
	*(*int32)(unsafe.Add(a, uint32(I+4))) = ap
	db = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(I+8))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(I+16))) = dc
	at = 0
r:
	m.G0 = q + 16
	bF = base.B2i32(at == -1)
	goto F
C:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+728)))
	cy = Fn4234(m, cx, u)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto s
	}
	Fn2323(m, u)
	a = m.M
s:
	ap = cy
	goto D
}
func Fn4165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, i, j, k, l, ae, B, af, n, C, r, ag, ah, a9, ai int32
	var aj, ak, ba, o, bb, bc, bd, al, am, D, be, E, s, an, bf, ao int32
	var d, ap, F, bg, bh, aq, bi, ar, as, t, G, at, au, bj, p, H int32
	var av, aw, I, J, K, ax, ay, bk, q, bl, bm, bn, az, aA, L, bo int32
	var N, aB, bp, aC, e, aD, O, P, bq, br, aE, bs, aF, aG, u, Q int32
	var aH, aI, aJ, bt, R, v, aK, bu, aL, f, aM, S, bv, bw, aN, bx int32
	var aO, aP, w, T, aQ, U, V, aR, by, aS, bz, aT, bA, W, aU, aV int32
	var bB, X, x, Y, aW, bC, g, aX, Z, bD, bE, aY, bF, aZ, a0, y int32
	var aa, bG, ab, z, a1, bH, a2, h, a3, ac, bI, bJ, a4, bK, a5, a6 int32
	var A, ad, a7, c int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 0 {
		goto k
	}
	B = 0
	I = B
	J = B
	K = B
b:
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ax {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ax + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	ay = -1
	bk = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	q = Fn4236(m, bk, 19697544, 1)
	a = m.M
	if q != 0 {
		goto m
	}
	L = -1
n:
	if L <= -1 {
		c = ay
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	aB = b + 48
	bp = m.G0
	aC = 16
	e = bp - aC
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	aD = N + 8
	bS = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bS
	O = -1
	P = N + aC
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	br = Fn4148(m, e, bq+1)
	a = m.M
	if br == O {
		Q = O
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = bs
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aG
	if aG == 0 {
		Q = O
		goto c
	}
	u = aE + aF*44
	*(*int32)(unsafe.Add(a, uint32(u))) = 81
	*(*int32)(unsafe.Add(a, uint32(u+4))) = L
	bT = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(u+8))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(u+16))) = bU
	Q = 0
c:
	m.G0 = e + 16
	if Q == -1 {
		c = ay
		goto a
	}
	aH = I + 1
	aI = J
	aJ = K
o:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	v = -1
	aK = b + 32
	bu = m.G0
	aL = 16
	f = bu - aL
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	aM = R + 8
	bX = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bX
	S = R + aL
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	bw = Fn4148(m, f, bv+1)
	a = m.M
	if bw == v {
		T = v
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bx
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aP
	if aP == 0 {
		T = v
		goto d
	}
	w = aN + aO*44
	*(*int32)(unsafe.Add(a, uint32(w))) = 49
	*(*int32)(unsafe.Add(a, uint32(w+4))) = aH
	bY = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = bZ
	T = 0
d:
	m.G0 = f + 16
	if T == -1 {
		c = v
		goto a
	}
	aQ = 0
	if aJ == aQ {
		aV = aQ
		goto p
	}
	U = 8
	V = 0
	aR = aI
q:
	by = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(by+U)))
	bz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bz != 19 {
		W = V
		goto r
	}
	aT = -1
	bA = Fn4150(m, l0, aS)
	a = m.M
	if bA == aT {
		c = aT
		goto a
	}
	W = V + 1
r:
	aU = aR + -1
	if aU != 0 {
		U = U + 4
		V = W
		aR = aU
		goto q
	}
	aV = W
p:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	X = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	x = -1
	Y = 16
	aW = b + Y
	bC = m.G0
	g = bC - Y
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	aX = X + 8
	b2 = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b2
	Z = X + Y
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	bE = Fn4148(m, g, bD+1)
	a = m.M
	if bE == x {
		aa = x
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = bF
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	a0 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0
	if a0 == 0 {
		aa = x
		goto e
	}
	y = aY + aZ*44
	*(*int32)(unsafe.Add(a, uint32(y))) = 49
	*(*int32)(unsafe.Add(a, uint32(y+4))) = aV
	b3 = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = b4
	aa = 0
e:
	m.G0 = g + 16
	if aa == -1 {
		c = x
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ab = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	z = -1
	a1 = 0
	bH = m.G0
	a2 = 16
	h = bH - a2
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	a3 = ab + 8
	b7 = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(h))) = b7
	ac = ab + a2
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	bJ = Fn4148(m, h, bI+1)
	a = m.M
	if bJ == z {
		ad = z
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = bK
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6
	if a6 == 0 {
		ad = z
		goto f
	}
	A = a4 + a5*44
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	*(*int32)(unsafe.Add(a, uint32(A+4))) = a1
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(A+8))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(A+16))) = b9
	ad = 0
f:
	m.G0 = h + 16
	if ad == -1 {
		goto s
	}
	a7 = a1
t:
	c = a7
a:
	m.G0 = b + 96
	return c
k:
	af = 0
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	if !(1 <= n) {
		I = af
		J = n
		K = 0
		goto b
	}
	C = 8
	r = af
	ag = n
	ah = 1
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a9+C)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 19 {
		goto v
	}
	if ah != 0 {
		goto w
	}
	p = r
	H = 1
g:
	av = ag + -1
	if av != 0 {
		C = C + 4
		r = p
		ag = av
		ah = H
		goto u
	}
	aw = 1
	if aj != 19 {
		aH = p
		aI = n
		aJ = aw
		goto o
	}
	I = p
	J = n
	K = aw
	goto b
v:
	au = -1
	bj = Fn4150(m, l0, ai)
	a = m.M
	if bj == au {
		c = au
		goto a
	}
	p = r + 1
	H = 0
	goto g
w:
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ak + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	ba = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	o = Fn4236(m, ba, 19697544, 1)
	a = m.M
	if o != 0 {
		goto y
	}
	D = -1
z:
	if !(-1 < D) {
		c = -1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	E = *(*int32)(unsafe.Add(a, uint32(be+28)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	s = -1
	an = b + 64
	bf = m.G0
	ao = 16
	d = bf - ao
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	ap = E + 8
	bN = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bN
	F = E + ao
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	bh = Fn4148(m, d, bg+1)
	a = m.M
	if bh == s {
		G = s
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bi
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as == 0 {
		G = s
		goto h
	}
	t = aq + ar*44
	*(*int32)(unsafe.Add(a, uint32(t))) = 81
	*(*int32)(unsafe.Add(a, uint32(t+4))) = D
	bO = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = bP
	G = 0
h:
	m.G0 = d + 16
	if G == -1 {
		c = s
		goto a
	}
	at = 1
	p = r + at
	H = at
	goto g
y:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+728)))
	bd = Fn4234(m, bc, o)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto i
	}
	Fn2323(m, o)
	a = m.M
i:
	D = bd
	goto z
m:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+728)))
	bn = Fn4234(m, bm, q)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto j
	}
	Fn2323(m, q)
	a = m.M
j:
	L = bn
	goto n
s:
	a7 = z
	goto t
}
func Fn4166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, n, o, Z, aa, p, q, r, s, ab, ac, t, ad, u, g int32
	var E, ae, F, c, G, v, af, ag, H, ah, I, J, h, w, K, L int32
	var ai, aj, x, i, N, ak, O, d, P, y, al, am, Q, an, R, S int32
	var j, z, ao, A, k, B, T, ap, e, U, C, aq, ar, V, as, W int32
	var X, l, D, f int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	_ = ac
	Y = m.G0
	b = Y - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aa = Fn4150(m, l0, Z)
	a = m.M
	if aa == o {
		f = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	switch n + -97 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto i
	case 17:
		goto j
	case 18:
		t = 1
		goto b
	default:
	}
	if n == -1 {
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn4454(m, ab, 16933602, b)
	a = m.M
	f = o
a:
	m.G0 = b + 80
	return f
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if K == 0 {
		goto k
	}
	L = -1
	ai = Fn4150(m, l0, K)
	a = m.M
	if ai == L {
		f = L
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	i = -1
	N = b + 32
	ak = m.G0
	O = 16
	d = ak - O
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	P = x + 8
	aA = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	y = x + O
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = Fn4148(m, d, al+1)
	a = m.M
	if am == i {
		z = i
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = an
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S == 0 {
		z = i
		goto e
	}
	j = Q + R*44
	*(*int32)(unsafe.Add(a, uint32(j))) = 13
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	aB = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aC
	z = 0
e:
	m.G0 = d + 16
	if z != -1 {
		goto c
	}
	f = i
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	g = -1
	E = b + 48
	ae = m.G0
	F = 16
	c = ae - F
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	G = u + 8
	av = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	v = u + F
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = Fn4148(m, c, af+1)
	a = m.M
	if ag == g {
		w = g
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ah
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J == 0 {
		w = g
		goto f
	}
	h = H + I*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	*(*int32)(unsafe.Add(a, uint32(h+4))) = t
	aw = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ax
	w = 0
f:
	m.G0 = c + 16
	if w == -1 {
		f = g
		goto a
	}
	goto d
j:
	t = 2
	goto b
h:
	t = 3
	goto b
c:
	f = 0
	goto a
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	A = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	k = -1
	B = 16
	T = b + B
	ap = m.G0
	e = ap - B
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	U = A + 8
	aF = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	C = A + B
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = Fn4148(m, e, aq+1)
	a = m.M
	if ar == k {
		D = k
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = as
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	if X == 0 {
		D = k
		goto g
	}
	l = V + W*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 12
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 0
	aG = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aH
	D = 0
g:
	m.G0 = e + 16
	if D == -1 {
		f = k
		goto a
	}
	goto c
	goto c
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, b, w, x, y, z, A, U, V, W, B, X, f, Y, Z, aa int32
	var C, D, l, ab, n, E, ac, F, c, G, o, p, ad, ae, H, af int32
	var I, J, h, q, K, L, ag, g, r, i, ah, s, j, t, N, ai int32
	var d, O, u, aj, ak, P, al, Q, R, k, v, S, am, an, e int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax int64
	_ = an
	T = m.G0
	b = T - 64
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	A = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = Fn4150(m, l0, U)
	a = m.M
	if V == A {
		e = A
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	B = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	f = Fn4236(m, X, W, 1)
	a = m.M
	if f != 0 {
		goto g
	}
	l = -1
h:
	if l <= -1 {
		e = B
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	E = b + 32
	ac = m.G0
	F = 16
	c = ac - F
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	G = n + 8
	aq = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	o = -1
	p = n + F
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = Fn4148(m, c, ad+1)
	a = m.M
	if ae == o {
		q = o
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = af
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if J == 0 {
		q = o
		goto c
	}
	h = H + I*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 81
	*(*int32)(unsafe.Add(a, uint32(h+4))) = l
	ar = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = as
	q = 0
c:
	m.G0 = c + 16
	if q == -1 {
		e = B
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if K != 0 {
		goto i
	}
	g = 2
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	switch r + -97 {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto d
	case 17:
		goto l
	case 18:
		goto m
	default:
	}
	if r != -1 {
		goto d
	}
	i = g
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	s = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	j = -1
	t = 16
	N = b + t
	ai = m.G0
	d = ai - t
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	O = s + 8
	av = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	u = s + t
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = Fn4148(m, d, aj+1)
	a = m.M
	if ak == j {
		v = j
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = al
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	if R == 0 {
		v = j
		goto e
	}
	k = P + Q*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 43
	*(*int32)(unsafe.Add(a, uint32(k+4))) = i
	aw = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = ax
	v = 0
e:
	m.G0 = d + 16
	if v == -1 {
		goto n
	}
	S = 0
o:
	e = S
a:
	m.G0 = b + 64
	return e
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+728)))
	aa = Fn4234(m, Z, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	l = aa
	goto h
i:
	L = -1
	ag = Fn4150(m, l0, K)
	a = m.M
	if ag == L {
		e = L
		goto a
	}
	g = 3
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Fn4454(m, am, 16933602, b)
	a = m.M
	e = -1
	goto a
k:
	i = g | 12
	goto b
l:
	i = g | 8
	goto b
m:
	i = g | 4
	goto b
n:
	S = j
	goto o
}
func Fn4169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, d, e, s, h, i, t, u, v, w, x, y, j, z int32
	var f, A, k, B, C, l, D, E, F, n, o, G, H, I, J, p int32
	var K, L, q, c int32
	var N, O, P, Q, R, S, T int64
	r = m.G0
	b = r - 96
	m.G0 = b
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	e = 32
	s = *(*int32)(unsafe.Add(a, uint32(d+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	h = 24
	N = *(*int64)(unsafe.Add(a, uint32(d+h)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(N, int64(32))
	i = 20
	t = *(*int32)(unsafe.Add(a, uint32(d+i)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d+g)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	j = -1
	z = Fn4173(m, l0, b+e, y, 1)
	a = m.M
	if z == j {
		c = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != 2 {
		goto b
	}
	k = -1
	B = *(*int32)(unsafe.Add(a, uint32(f+8)))
	C = Fn4150(m, l0, B)
	a = m.M
	if C == k {
		c = k
		goto a
	}
	l = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = Fn4150(m, l0, E)
	a = m.M
	if F == l {
		goto c
	}
	n = 0
d:
	c = n
a:
	m.G0 = b + 96
	return c
b:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	o = -1
	G = Fn4173(m, l0, b+16, 19699560, 1)
	a = m.M
	if G == o {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(H+736)))
	J = Fn1938(m, I, b+60, b+56, b+52, 0)
	a = m.M
	if J != 0 {
		goto e
	}
	c = -1
	goto a
c:
	n = l
	goto d
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	p = -1
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = Fn4173(m, l0, b, K, 1)
	a = m.M
	if L == p {
		goto f
	}
	q = 0
g:
	c = q
	goto a
f:
	q = p
	goto g
}
func Fn4171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b4, b, h, u, v, w, x, C, S, s, D, b5, aJ, T, U, aK int32
	var aL, aM, V, aN, b6, aO, W, X, Y, aP, Z, aa, aQ, aR, aS, ab int32
	var aT, b7, aU, ac, ad, E, aV, ae, af, aW, aX, aY, ag, aZ, b8, a0 int32
	var ah, ai, a1, a2, aj, ak, a3, a4, a5, al, a6, b9, a7, am, an, ca int32
	var cb, cc, cd, ce, a8, cf, cg, i, ch, F, a9, ci, ao, cj, y, ck int32
	var cl, cm, ba, cn, co, cp, ap, bb, bc, z, d, bd, cq, be, cr, bf int32
	var f, cs, G, bg, ct, bh, cu, cv, cw, cx, cy, cz, cA, cB, cC, bi int32
	var cD, cE, j, bj, cF, cG, H, bk, cH, aq, cI, A, cJ, cK, cL, bl int32
	var cM, cN, cO, ar, bm, bn, B, cP, k, bo, cQ, e, cR, bp, cS, bq int32
	var cT, br, cU, cV, cW, c, bs, bt, cX, cY, cZ, c0, c1, as, bu, c2 int32
	var c3, bv, bw, c4, c5, c6, c7, c8, at, bx, c9, da, l, db, t, I int32
	var by, bz, dc, bA, n, bB, au, dd, de, bC, df, bD, bE, J, av, K int32
	var bF, dg, bG, o, bH, aw, dh, di, bI, dj, bJ, bK, L, ax, bL, dk int32
	var bM, dl, ay, N, dm, bN, p, bO, az, dn, do, bP, dp, bQ, bR, O int32
	var aA, dq, aB, P, aC, bS, dr, q, bT, aD, ds, dt, bU, du, bV, bW int32
	var Q, aE, dv, aF, bX, bY, dw, bZ, r, b0, aG, aH, dx, dy, b1, dz int32
	var b2, b3, R, aI, g int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6 int64
	b4 = m.G0
	b = b4 - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	v = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	w = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if C != 1 {
		k = h
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 22 < uint32(S) {
		goto l
	}
	if int32(1)<<(uint(S)%32)&2626848 != 0 {
		goto a
	}
	if S != 22 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if s == 19619644 {
		goto a
	}
	if s == 19635908 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if D == 19603868 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if b5&16777216 != 0 {
		goto a
	}
	aJ = 19603868
	T = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if T != 0 {
		goto D
	}
	U = D
E:
	if U != aJ {
		goto F
	}
	X = 1
q:
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if Y == 19579228 {
		goto a
	}
	aP = 19579228
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if Z != 0 {
		goto G
	}
	aa = Y
H:
	if aa != aP {
		goto I
	}
	ad = 1
r:
	if ad != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if E == 19634640 {
		goto a
	}
	if E == 19635216 {
		goto a
	}
	aV = 19634640
	ae = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if ae != 0 {
		goto J
	}
	af = E
K:
	if af != aV {
		goto L
	}
	ai = 1
s:
	if ai != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	a2 = 19635216
	aj = *(*int32)(unsafe.Add(a, uint32(a1+172)))
	if aj != 0 {
		goto M
	}
	ak = a1
N:
	if ak != a2 {
		goto O
	}
	an = 1
t:
	if an == 0 {
		goto l
	}
a:
	ca = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ce + -5 {
	default:
	case 1, 8, 9, 10, 11, 12, 18, 19, 20, 21:
		goto u
	case 2, 6:
		goto P
	case 3, 5:
		goto Q
	case 4, 22:
		goto R
	case 7:
		goto S
	case 13, 15:
		goto T
	case 14, 16:
		goto U
	case 17:
		goto V
	case 23:
		i = 19637168
		goto f
	}
	i = 19605664
f:
	ch = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	F = b + 128
	a9 = b + 112
	ci = m.G0
	ao = ci - 16
	m.G0 = ao
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a9
	y = Fn3324(m, 16976068, a9)
	a = m.M
	if y != 0 {
		goto W
	}
	z = -1
j:
	m.G0 = ao + 16
	if z == -1 {
		g = -1
		goto b
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	switch cq + -5 {
	case 0:
		goto X
	default:
		k = d
	case 2, 6:
		goto Y
	case 3, 5:
		goto Z
	case 4, 22:
		goto aa
	case 7:
		goto ab
	case 13, 15:
		goto ac
	case 14, 16:
		goto ad
	case 17:
		goto ae
	case 23:
		f = 19637168
		goto c
	}
e:
	bo = -1
	cQ = Fn4150(m, l0, k)
	a = m.M
	if cQ == bo {
		g = bo
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if cR != 29 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp == 0 {
		goto af
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cS != 22 {
		goto v
	}
af:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto ag
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cT != 22 {
		goto v
	}
ag:
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if cU == 22 {
		goto i
	}
v:
	if C == 3 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cV != 0 {
		goto i
	}
	cW = m.G0
	c = cW - 48
	m.G0 = c
	bs = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bs == 0 {
		goto ah
	}
	bt = -1
	cX = Fn4150(m, l0, bs)
	a = m.M
	if cX != bt {
		goto w
	}
	l = bt
g:
	m.G0 = c + 48
	if l == -1 {
		g = -1
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(db+28)))
	if C != 1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	dI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	I = -1
	by = 1
	bz = b + 48
	dc = m.G0
	bA = 16
	n = dc - bA
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	bB = t + 8
	dK = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dK
	au = t + bA
	dd = *(*int32)(unsafe.Add(a, uint32(au)))
	de = Fn4148(m, n, dd+by)
	a = m.M
	if de == I {
		av = I
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = df
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bE
	if bE == 0 {
		av = I
		goto x
	}
	J = bC + bD*44
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 0
	dL = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(J+8))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(J+16))) = dM
	av = 0
x:
	m.G0 = n + 16
	if av != -1 {
		goto h
	}
	g = I
b:
	m.G0 = b + 160
	return g
d:
	bj = 12
	cF = *(*int32)(unsafe.Add(a, uint32(f+bj)))
	cG = *(*int32)(unsafe.Add(a, uint32(j+bj)))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	H = b + 96
	bk = b + 80
	cH = m.G0
	aq = cH - 16
	m.G0 = aq
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI != 0 {
		B = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bk
	A = Fn3324(m, 16975985, bk)
	a = m.M
	if A != 0 {
		goto aj
	}
	B = -1
k:
	m.G0 = aq + 16
	if B == -1 {
		g = -1
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = cP
	goto e
ak:
	bi = 4
	cD = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+bi)))
	j = cE
	goto d
u:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	X = W
	goto q
D:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aM < 1 {
		W = aL
		goto m
	}
	V = T + 16
	aN = aM
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b6 == aJ {
		goto am
	}
	aO = aN + -1
	if aO == 0 {
		W = aL
		goto m
	}
	V = V + 4
	aN = aO
	goto al
an:
	W = 0
	goto m
F:
	aK = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aK != 0 {
		U = aK
		goto E
	}
	goto an
am:
	X = 1
	goto q
n:
	ad = ac
	goto r
G:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aS < 1 {
		ac = aR
		goto n
	}
	ab = Z + 16
	aT = aS
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b7 == aP {
		goto ap
	}
	aU = aT + -1
	if aU == 0 {
		ac = aR
		goto n
	}
	ab = ab + 4
	aT = aU
	goto ao
aq:
	ac = 0
	goto n
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if aQ != 0 {
		aa = aQ
		goto H
	}
	goto aq
ap:
	ad = 1
	goto r
o:
	ai = ah
	goto s
J:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if aY < 1 {
		ah = aX
		goto o
	}
	ag = ae + 16
	aZ = aY
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b8 == aV {
		goto as
	}
	a0 = aZ + -1
	if a0 == 0 {
		ah = aX
		goto o
	}
	ag = ag + 4
	aZ = a0
	goto ar
at:
	ah = 0
	goto o
L:
	aW = *(*int32)(unsafe.Add(a, uint32(af+128)))
	if aW != 0 {
		af = aW
		goto K
	}
	goto at
as:
	ai = 1
	goto s
p:
	an = am
	goto t
M:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if a5 < 1 {
		am = a4
		goto p
	}
	al = aj + 16
	a6 = a5
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if b9 == a2 {
		goto av
	}
	a7 = a6 + -1
	if a7 == 0 {
		am = a4
		goto p
	}
	al = al + 4
	a6 = a7
	goto au
aw:
	am = 0
	goto p
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(ak+128)))
	if a3 != 0 {
		ak = a3
		goto N
	}
	goto aw
av:
	an = 1
	goto t
R:
	i = 19608672
	goto f
V:
	a8 = 4
	cf = *(*int32)(unsafe.Add(a, uint32(h+a8)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+a8)))
	i = cg
	goto f
T:
	i = 19646544
	goto f
U:
	i = 19636824
	goto f
S:
	i = 19600612
	goto f
Q:
	i = 19634640
	goto f
P:
	i = 19611248
	goto f
W:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ba = 1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	ap = Fn4524(m, y, ck, cl, cm+ba, cn, co+ba, cp)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		z = ap
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		z = ap
		goto j
	}
	Fn2323(m, y)
	a = m.M
	z = ap
	goto j
c:
	if f == 19636064 {
		k = d
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if cs&16777216 != 0 {
		k = d
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 28 < uint32(G) {
		k = d
		goto e
	}
	if int32(1)<<(uint(G)%32)&403964416 != 0 {
		goto ax
	}
	if G != 22 {
		k = d
		goto e
	}
	bg = 4
	ct = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ct+bg)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if cu&28 == 0 {
		k = d
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	j = bh
	goto d
aa:
	f = 19608672
	goto c
ae:
	be = 4
	cr = *(*int32)(unsafe.Add(a, uint32(bd+be)))
	bf = *(*int32)(unsafe.Add(a, uint32(cr+be)))
	if bf != 0 {
		f = bf
		goto c
	}
	k = d
	goto e
ac:
	f = 19646544
	goto c
ad:
	f = 19636824
	goto c
X:
	f = 19605664
	goto c
ab:
	f = 19600612
	goto c
Z:
	f = 19634640
	goto c
Y:
	f = 19611248
	goto c
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	switch G + -9 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4, 5, 6, 7, 8, 14, 15, 16, 17:
		goto u
	case 9, 11:
		goto aB
	case 10, 12:
		goto aC
	case 13:
		goto ak
	case 19:
		j = 19637168
		goto d
	}
	j = 19608672
	goto d
aB:
	j = 19646544
	goto d
aC:
	j = 19636824
	goto d
aA:
	j = 19600612
	goto d
ay:
	j = 19634640
	goto d
az:
	j = 19611248
	goto d
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bl = 1
	cM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	ar = Fn4524(m, A, cJ, cK, cL+bl, cM, cN+bl, cO)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		B = ar
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		B = ar
		goto k
	}
	Fn2323(m, A)
	a = m.M
	B = ar
	goto k
h:
	g = 0
	goto b
i:
	bL = -1
	dk = Fn4150(m, l0, e)
	a = m.M
	if dk == bL {
		g = bL
		goto b
	}
	bM = -1
	switch C + bM {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
		goto h
	}
w:
	bv = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bv == 0 {
		goto aG
	}
	bw = -1
	c4 = Fn4150(m, l0, bv)
	a = m.M
	if c4 != bw {
		goto y
	}
	l = bw
	goto g
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	c1 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	as = -1
	bu = Fn4235(m, l0, 19619644)
	a = m.M
	if bu <= as {
		l = as
		goto g
	}
	c2 = Fn4261(m, l0)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dF
	c3 = Fn5004(m, c2, 81, bu, c+16)
	a = m.M
	if c3 == -1 {
		l = as
		goto g
	}
	goto w
y:
	l = 0
	goto g
aG:
	c5 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c5
	at = -1
	bx = Fn4235(m, l0, 19619644)
	a = m.M
	if bx <= at {
		l = at
		goto g
	}
	c9 = Fn4261(m, l0)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = dH
	da = Fn5004(m, c9, 81, bx, c)
	a = m.M
	if da == -1 {
		l = at
		goto g
	}
	goto y
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	dN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	K = -1
	bF = b + 64
	dg = m.G0
	bG = 16
	o = dg - bG
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bH = t + 8
	dP = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dP
	aw = t + bG
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	di = Fn4148(m, o, dh+1)
	a = m.M
	if di == K {
		ax = K
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = dj
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bK
	if bK == 0 {
		ax = K
		goto z
	}
	L = bI + bJ*44
	*(*int32)(unsafe.Add(a, uint32(L))) = 35
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
	dQ = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(L+8))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = dR
	ax = 0
z:
	m.G0 = o + 16
	if ax != -1 {
		goto h
	}
	g = K
	goto b
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aF = *(*int32)(unsafe.Add(a, uint32(dv+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	bX = 8
	bY = b + 32
	dw = m.G0
	bZ = 16
	r = dw - bZ
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	b0 = aF + bX
	d4 = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(r))) = d4
	aG = -1
	aH = aF + bZ
	dx = *(*int32)(unsafe.Add(a, uint32(aH)))
	dy = Fn4148(m, r, dx+1)
	a = m.M
	if dy == aG {
		aI = aG
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	dz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = dz
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3
	if b3 == 0 {
		aI = aG
		goto A
	}
	R = b1 + b2*44
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 0
	d5 = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = d6
	aI = 0
A:
	m.G0 = r + 16
	if aI == -1 {
		g = bM
		goto b
	}
	goto h
aE:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aB = *(*int32)(unsafe.Add(a, uint32(dq+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	dX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	P = -1
	aC = 16
	bS = b + aC
	dr = m.G0
	q = dr - aC
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	bT = aB + 8
	dZ = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dZ
	aD = aB + aC
	ds = *(*int32)(unsafe.Add(a, uint32(aD)))
	dt = Fn4148(m, q, ds+1)
	a = m.M
	if dt == P {
		aE = P
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = du
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bW
	if bW == 0 {
		aE = P
		goto B
	}
	Q = bU + bV*44
	*(*int32)(unsafe.Add(a, uint32(Q))) = 36
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 0
	d0 = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(Q+8))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(Q+16))) = d1
	aE = 0
B:
	m.G0 = q + 16
	if aE != -1 {
		goto h
	}
	g = P
	goto b
aD:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(dl+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	dS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dT
	N = -1
	dm = m.G0
	bN = 16
	p = dm - bN
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	bO = ay + 8
	dU = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dU
	az = ay + bN
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	do = Fn4148(m, p, dn+1)
	a = m.M
	if do == N {
		aA = N
		goto C
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	dp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = dp
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bR
	if bR == 0 {
		aA = N
		goto C
	}
	O = bP + bQ*44
	*(*int32)(unsafe.Add(a, uint32(O))) = 42
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 26
	dV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(O+8))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(O+16))) = dW
	aA = 0
C:
	m.G0 = p + 16
	if aA != -1 {
		goto h
	}
	g = N
	goto b
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, am, j, an, k, ao, l, ap, u, aq, v, ar, w, as, x int32
	var n, o, I, J, K, h, at, au, av, aw, ax, i, ay, az, aA, L int32
	var N, y, aB, z, p, aC, O, d, P, A, aD, aE, Q, aF, R, S int32
	var q, B, T, r, U, V, aG, c, W, X, aH, aI, aJ, aK, aL, C int32
	var Y, aM, aN, Z, aa, aO, aP, aQ, aR, aS, D, ab, aT, aU, e, ac int32
	var ad, aV, ae, aW, E, aX, aY, aZ, a0, s, F, af, a1, f, ag, G int32
	var a2, a3, ah, a4, ai, aj, t, H, ak, g int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	al = m.G0
	b = al - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am != 29 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an != 22 {
		goto c
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao != 22 {
		goto c
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if l == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 22 {
		goto c
	}
k:
	u = 0
	if j == u {
		v = u
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	v = aq
l:
	if k == 0 {
		w = u
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k+4)))
	w = ar
m:
	if l != 0 {
		goto n
	}
	x = 0
o:
	if w != 0 {
		goto p
	}
	n = 19619644
q:
	if v != 0 {
		goto r
	}
	o = 19619644
s:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
t:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
u:
	if x != 0 {
		goto v
	}
	K = 19619644
w:
	h = Fn2745(m, o, n, K)
	a = m.M
	if h != 0 {
		goto x
	}
	g = -1
a:
	m.G0 = b + 48
	return g
c:
	aG = m.G0
	c = aG - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if W == 0 {
		goto y
	}
	X = -1
	aH = Fn4150(m, l0, W)
	a = m.M
	if aH != X {
		goto d
	}
	e = X
b:
	m.G0 = c + 48
	if e == -1 {
		g = -1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ac != 0 {
		goto z
	}
	ae = 2
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	E = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	s = -1
	F = 16
	af = b + F
	a1 = m.G0
	f = a1 - F
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	ag = E + 8
	bg = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bg
	G = E + F
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = Fn4148(m, f, a2+1)
	a = m.M
	if a3 == s {
		H = s
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = a4
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	if aj == 0 {
		H = s
		goto e
	}
	t = ah + ai*44
	*(*int32)(unsafe.Add(a, uint32(t))) = 47
	*(*int32)(unsafe.Add(a, uint32(t+4))) = ae
	bh = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = bi
	H = 0
e:
	m.G0 = f + 16
	if H == -1 {
		goto B
	}
	ak = 0
C:
	g = ak
	goto a
n:
	as = *(*int32)(unsafe.Add(a, uint32(l+4)))
	x = as
	goto o
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i = Fn4236(m, ax, h, 1)
	a = m.M
	if i != 0 {
		goto D
	}
	y = -1
E:
	if 0 <= y {
		goto F
	}
	r = -1
G:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		g = r
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		g = r
		goto a
	}
	Fn2323(m, h)
	a = m.M
	g = r
	goto a
p:
	n = w
	goto q
r:
	o = v
	goto s
v:
	K = x
	goto w
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	p = -1
	aC = m.G0
	O = 16
	d = aC - O
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	P = z + 8
	a7 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a7
	A = z + O
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = Fn4148(m, d, aD+1)
	a = m.M
	if aE == p {
		B = p
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = aF
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	if S == 0 {
		B = p
		goto f
	}
	q = Q + R*44
	*(*int32)(unsafe.Add(a, uint32(q))) = 81
	*(*int32)(unsafe.Add(a, uint32(q+4))) = y
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q+8))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = a9
	B = 0
f:
	m.G0 = d + 16
	if B == -1 {
		goto H
	}
	T = 0
I:
	r = T
	goto G
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+728)))
	aA = Fn4234(m, az, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	y = aA
	goto E
H:
	T = p
	goto I
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Z == 0 {
		goto J
	}
	aa = -1
	aO = Fn4150(m, l0, Z)
	a = m.M
	if aO != aa {
		goto h
	}
	e = aa
	goto b
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aI
	C = -1
	Y = Fn4235(m, l0, 19619644)
	a = m.M
	if Y <= C {
		e = C
		goto b
	}
	aM = Fn4261(m, l0)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	aN = Fn5004(m, aM, 81, Y, c+16)
	a = m.M
	if aN == -1 {
		e = C
		goto b
	}
	goto d
h:
	e = 0
	goto b
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	D = -1
	ab = Fn4235(m, l0, 19619644)
	a = m.M
	if ab <= D {
		e = D
		goto b
	}
	aT = Fn4261(m, l0)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	aU = Fn5004(m, aT, 81, ab, c)
	a = m.M
	if aU == -1 {
		e = D
		goto b
	}
	goto h
z:
	ad = -1
	aV = Fn4150(m, l0, ac)
	a = m.M
	if aV == ad {
		g = ad
		goto a
	}
	ae = 3
	goto A
B:
	ak = s
	goto C
}
func Fn4174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, b, d, z, A, B, C, ac, D, f, ad, c, g, E, o, k int32
	var F, G, p, q, i, ae, H, af, ag, ah, ai, I, aj, J, K, r int32
	var ak, L, al, j, s, N, t, am, an, O, P, ao, Q, u, ap, v int32
	var R, S, aq, ar, T, as, at, w, l, U, au, V, h, W, x, av int32
	var aw, X, ax, Y, Z, n, y, aa, e int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO int64
	ab = m.G0
	b = ab - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch ac + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if d != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = b + 80
	return e
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(at+28)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	l = -1
	U = 0
	au = m.G0
	V = 16
	h = au - V
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	W = w + 8
	aM = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aM
	x = w + V
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	aw = Fn4148(m, h, av+1)
	a = m.M
	if aw == l {
		y = l
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ax
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z == 0 {
		y = l
		goto c
	}
	n = X + Y*44
	*(*int32)(unsafe.Add(a, uint32(n))) = 118
	*(*int32)(unsafe.Add(a, uint32(n+4))) = U
	aN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = aO
	y = 0
c:
	m.G0 = h + 16
	if y == -1 {
		goto j
	}
	aa = U
k:
	e = aa
	goto a
h:
	v = d + 8
	R = -1
l:
	S = R + 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if S < aq {
		goto m
	}
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	u = 0
	ap = Fn4215(m, l0, b+32, d, u, u, 44, 77, 78, u)
	a = m.M
	e = ap
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	if d == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	f = b + 16
	ad = m.G0
	c = ad - 64
	m.G0 = c
	if d != 0 {
		goto n
	}
	r = 0
d:
	ak = Fn4261(m, l0)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aH
	L = -1
	al = Fn5004(m, ak, 118, r, c)
	a = m.M
	if al == L {
		j = L
		goto b
	}
e:
	j = 0
b:
	m.G0 = c + 64
	if j == -1 {
		e = -1
		goto a
	}
	if 1 <= D {
		goto o
	}
	e = 0
	goto a
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g < 1 {
		r = g
		goto d
	}
	E = 8
	o = 0
	k = o
	F = o
	G = 1
p:
	p = d + E + k<<2
	q = g<<(uint(E)%32) + -256 - k*255
	i = k + 1
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = base.B2i32(H != 25)
	if (af|F)&1 != 0 {
		goto r
	}
	if 255 < uint32(i+-1) {
		goto s
	}
	if g-i < 8388607 {
		goto t
	}
s:
	aA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
	ag = Fn4243(m, l0, c+32, 16789925, 0)
	a = m.M
	j = ag
	goto b
u:
	if G&1 == 0 {
		goto e
	}
	r = g
	goto d
v:
	J = 1
	K = i + J
	if o-g+K != J {
		p = p + 4
		q = q + -255
		i = K
		goto q
	}
	goto u
t:
	ai = Fn4261(m, l0)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aF
	I = -1
	aj = Fn5004(m, ai, 117, q, c+48)
	a = m.M
	if aj == I {
		j = I
		goto b
	}
	if g != i {
		k = i
		F = 1
		G = 0
		goto p
	}
	goto e
r:
	if H != 25 {
		goto v
	}
	aC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	ah = Fn4243(m, l0, c+16, 16789782, 0)
	a = m.M
	j = ah
	goto b
o:
	s = d + 8
	N = D
w:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 25 {
		O = t
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(t+4)))
	O = an
x:
	P = -1
	ao = Fn4150(m, l0, O)
	a = m.M
	if ao == P {
		e = P
		goto a
	}
	Q = N + -1
	if Q != 0 {
		s = s + 4
		N = Q
		goto w
	}
	e = 0
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	T = -1
	as = Fn4150(m, l0, ar)
	a = m.M
	if as != T {
		v = v + 4
		R = S
		goto l
	}
	e = T
	goto a
j:
	aa = l
	goto k
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, b, d, y, z, A, B, ac, C, f, ad, c, g, D, o, k int32
	var E, F, p, q, i, ae, G, af, ag, ah, ai, H, aj, I, J, r int32
	var ak, K, al, j, s, L, t, am, an, N, O, ao, P, Q, ap, u int32
	var R, S, aq, ar, T, as, at, v, l, U, au, V, h, W, w, av int32
	var aw, X, ax, Y, Z, n, x, aa, e int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO int64
	ab = m.G0
	b = ab - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch ac + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if d != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = b + 80
	return e
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	v = *(*int32)(unsafe.Add(a, uint32(at+28)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	l = -1
	U = 0
	au = m.G0
	V = 16
	h = au - V
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	W = v + 8
	aM = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aM
	w = v + V
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = Fn4148(m, h, av+1)
	a = m.M
	if aw == l {
		x = l
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ax
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z == 0 {
		x = l
		goto c
	}
	n = X + Y*44
	*(*int32)(unsafe.Add(a, uint32(n))) = 118
	*(*int32)(unsafe.Add(a, uint32(n+4))) = U
	aN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = aO
	x = 0
c:
	m.G0 = h + 16
	if x == -1 {
		goto j
	}
	aa = U
k:
	e = aa
	goto a
h:
	u = d + 8
	R = -1
l:
	S = R + 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if S < aq {
		goto m
	}
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Q = 0
	ap = Fn4215(m, l0, b+32, d, Q, Q, 44, 77, 78, 1)
	a = m.M
	e = ap
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if d == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	f = b + 16
	ad = m.G0
	c = ad - 64
	m.G0 = c
	if d != 0 {
		goto n
	}
	r = 0
d:
	ak = Fn4261(m, l0)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aH
	K = -1
	al = Fn5004(m, ak, 118, r, c)
	a = m.M
	if al == K {
		j = K
		goto b
	}
e:
	j = 0
b:
	m.G0 = c + 64
	if j == -1 {
		e = -1
		goto a
	}
	if 1 <= C {
		goto o
	}
	e = 0
	goto a
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g < 1 {
		r = g
		goto d
	}
	D = 8
	o = 0
	k = o
	E = o
	F = 1
p:
	p = d + D + k<<2
	q = g<<(uint(D)%32) + -256 - k*255
	i = k + 1
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = base.B2i32(G != 25)
	if (af|E)&1 != 0 {
		goto r
	}
	if 255 < uint32(i+-1) {
		goto s
	}
	if g-i < 8388607 {
		goto t
	}
s:
	aA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
	ag = Fn4243(m, l0, c+32, 16789925, 0)
	a = m.M
	j = ag
	goto b
u:
	if F&1 == 0 {
		goto e
	}
	r = g
	goto d
v:
	I = 1
	J = i + I
	if o-g+J != I {
		p = p + 4
		q = q + -255
		i = J
		goto q
	}
	goto u
t:
	ai = Fn4261(m, l0)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aF
	H = -1
	aj = Fn5004(m, ai, 117, q, c+48)
	a = m.M
	if aj == H {
		j = H
		goto b
	}
	if g != i {
		k = i
		E = 1
		F = 0
		goto p
	}
	goto e
r:
	if G != 25 {
		goto v
	}
	aC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	ah = Fn4243(m, l0, c+16, 16789782, 0)
	a = m.M
	j = ah
	goto b
o:
	s = d + 8
	L = C
w:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 25 {
		N = t
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(t+4)))
	N = an
x:
	O = -1
	ao = Fn4150(m, l0, N)
	a = m.M
	if ao == O {
		e = O
		goto a
	}
	P = L + -1
	if P != 0 {
		s = s + 4
		L = P
		goto w
	}
	e = 0
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	T = -1
	as = Fn4150(m, l0, ar)
	a = m.M
	if as != T {
		u = u + 4
		R = S
		goto l
	}
	e = T
	goto a
j:
	aa = l
	goto k
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cm, b, u, W, X, Y, Z, aa, cn, ab, aP, p, v, ac, co, aQ int32
	var q, aR, aS, aT, cp, cq, cr, aU, cs, ct, cu, cv, ad, aV, cw, aW int32
	var cx, cy, cz, cA, w, aX, cB, ae, r, cC, cD, cE, aY, cF, cG, aZ int32
	var a0, af, cH, e, cI, d, ag, a1, cJ, cK, a2, ah, a3, cL, cM, a4 int32
	var ai, a5, cN, cO, a6, a7, cP, aj, cQ, ak, a8, a9, cR, cS, cT, ba int32
	var cU, bb, cV, s, f, x, bc, y, cW, al, bd, cX, am, be, bf, an int32
	var bg, bh, cY, ao, bi, bj, cZ, bk, c0, bl, z, bm, bn, A, c1, ap int32
	var B, bo, c2, bp, g, bq, aq, c3, c4, br, c5, bs, bt, C, ar, c6 int32
	var as, D, bu, c7, bv, h, bw, at, c8, c9, bx, da, by, bz, E, au int32
	var bA, db, bB, dc, dd, bC, de, bD, F, G, av, t, bE, df, H, bF int32
	var dg, dh, aw, I, bG, bH, bI, di, bJ, i, bK, ax, dj, dk, bL, dl int32
	var bM, bN, J, ay, dm, az, K, bO, dn, bP, j, bQ, aA, do, dp, bR int32
	var dq, bS, bT, L, aB, bU, dr, ds, dt, aC, N, bV, bW, du, bX, k int32
	var bY, aD, dv, dw, bZ, dx, b0, b1, O, aE, P, b2, dy, dz, aF, Q int32
	var b3, b4, dA, b5, l, b6, aG, dB, dC, b7, dD, b8, b9, R, aH, dE int32
	var aI, S, aJ, ca, dF, n, cb, aK, dG, dH, cc, dI, cd, ce, T, aL int32
	var dJ, aM, U, cf, dK, cg, o, ch, aN, dL, dM, ci, dN, cj, ck, V int32
	var aO, cl, c int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF int64
	_ = cv
	cm = m.G0
	b = cm - 256
	m.G0 = b
	if l5 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u < 1 {
		goto h
	}
	W = l5 + 12
	X = u + -1
	Y = 0
x:
	Z = Y + 1
	if u <= Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5+8+Y<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cn == 0 {
		goto i
	}
	ab = W
	aP = X
y:
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	co = m.G0
	aQ = 16
	q = co - aQ
	m.G0 = q
	aR = 4
	aS = *(*int32)(unsafe.Add(a, uint32(v+aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(ac+aR)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if cp&aQ == 0 {
		goto j
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if cq&16 == 0 {
		goto j
	}
	if ac != v {
		goto A
	}
	ad = 0
k:
	m.G0 = q + 16
	if ad == 0 {
		goto B
	}
z:
	aV = aP + -1
	if aV != 0 {
		ab = ab + 4
		aP = aV
		goto y
	}
i:
	if Z != u {
		W = W + 4
		X = X + -1
		Y = Z
		goto x
	}
h:
	af = 0
	if l3 == af {
		e = af
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = cH
C:
	if l5 == 0 {
		d = af
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = cI
D:
	if 30 < d<<1+e {
		goto d
	}
	if e < 1 {
		goto E
	}
	ag = l3 + 8
	a1 = e
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK == 25 {
		goto d
	}
	a2 = a1 + -1
	if a2 != 0 {
		ag = ag + 4
		a1 = a2
		goto F
	}
E:
	if d < 1 {
		goto G
	}
	ah = l5 + 8
	a3 = d
H:
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == 0 {
		goto d
	}
	a4 = a3 + -1
	if a4 != 0 {
		ah = ah + 4
		a3 = a4
		goto H
	}
G:
	if e < 1 {
		goto I
	}
	ai = l3 + 8
	a5 = e
J:
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	cO = Fn4150(m, l0, cN)
	a = m.M
	if cO == -1 {
		c = -1
		goto a
	}
	a6 = a5 + -1
	if a6 != 0 {
		ai = ai + 4
		a5 = a6
		goto J
	}
I:
	if l4 == 0 {
		aj = e
		goto K
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	a7 = -1
	cP = Fn4173(m, l0, b+192, l4, 1)
	a = m.M
	if cP == a7 {
		c = a7
		goto a
	}
	aj = e + 1
K:
	if d == 0 {
		goto L
	}
	if l5 == 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cQ < 1 {
		goto l
	}
	ak = l5 + 8
	a8 = 0
M:
	a9 = -1
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	cT = Fn4150(m, l0, cS)
	a = m.M
	if cT == a9 {
		c = a9
		goto a
	}
	ba = a8 + 1
	cU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ba < cU {
		ak = ak + 4
		a8 = ba
		goto M
	}
l:
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	bb = b + 176
	cV = m.G0
	s = cV - 16
	m.G0 = s
	f = Fn2792(m, d)
	a = m.M
	if f != 0 {
		goto N
	}
	A = -1
e:
	m.G0 = s + 16
	if A == -1 {
		c = -1
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ap = *(*int32)(unsafe.Add(a, uint32(c1+28)))
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	B = -1
	bo = b + 160
	c2 = m.G0
	bp = 16
	g = c2 - bp
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	bq = ap + 8
	dY = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dY
	aq = ap + bp
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	c4 = Fn4148(m, g, c3+1)
	a = m.M
	if c4 == B {
		ar = B
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = c5
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bt
	if bt == 0 {
		ar = B
		goto m
	}
	C = br + bs*44
	*(*int32)(unsafe.Add(a, uint32(C))) = 53
	*(*int32)(unsafe.Add(a, uint32(C+4))) = d + l2 + aj
	dZ = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(C+8))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = d0
	ar = 0
m:
	m.G0 = g + 16
	if ar != -1 {
		goto n
	}
	c = B
a:
	m.G0 = b + 256
	return c
B:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	aW = 16
	cx = *(*int32)(unsafe.Add(a, uint32(p+aW)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(p+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cA
	dO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	w = b + 224
	aX = b + 208
	cB = m.G0
	ae = cB - aW
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aX
	r = Fn3324(m, 16947206, aX)
	a = m.M
	if r == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aY = 1
	cF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn4522(m, r, cC, cD, cE+aY, cF, cG+aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto f
	}
	Fn2323(m, r)
	a = m.M
f:
	m.G0 = ae + 16
	c = -1
	goto a
j:
	aU = 12
	cs = *(*int32)(unsafe.Add(a, uint32(aS+aU)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cs
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	cv = Fn4454(m, cu, 16831626, q)
	a = m.M
	ad = -1
	goto k
A:
	cr = Fn3443(m, ac, v)
	a = m.M
	ad = cr
	goto k
d:
	if l2 != 0 {
		goto g
	}
	if e != 1 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	if db != 25 {
		goto g
	}
	bB = -1
	dc = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	dd = Fn4150(m, l0, dc)
	a = m.M
	if dd != bB {
		goto o
	}
	c = bB
	goto a
n:
	c = 0
	goto a
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	as = *(*int32)(unsafe.Add(a, uint32(c6+28)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d2
	D = -1
	bu = b + 144
	c7 = m.G0
	bv = 16
	h = c7 - bv
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	bw = as + 8
	d3 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(h))) = d3
	at = as + bv
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	c9 = Fn4148(m, h, c8+1)
	a = m.M
	if c9 == D {
		au = D
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	da = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(as+12))) = da
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bz
	if bz == 0 {
		au = D
		goto p
	}
	E = bx + by*44
	*(*int32)(unsafe.Add(a, uint32(E))) = 50
	*(*int32)(unsafe.Add(a, uint32(E+4))) = aj + l2
	d4 = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(E+8))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	*(*int64)(unsafe.Add(a, uint32(E+16))) = d5
	au = 0
p:
	m.G0 = h + 16
	if au == -1 {
		c = D
		goto a
	}
	goto n
N:
	if d < 1 {
		goto q
	}
	if d == 1 {
		bg = 0
		goto O
	}
	x = f + 20
	bc = 0
	y = l5 + 12
P:
	cW = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	al = *(*int32)(unsafe.Add(a, uint32(cW)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bd {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(x+-4))) = al
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(cX)))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
R:
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	bf = 8
	an = bc + 2
	if d&2147483646 != an {
		x = x + bf
		bc = an
		y = y + bf
		goto P
	}
	if d&1 == 0 {
		goto q
	}
	bg = an
O:
	bh = bg << 2
	cY = *(*int32)(unsafe.Add(a, uint32(l5+8+bh)))
	ao = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bi {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bi + 1
S:
	*(*int32)(unsafe.Add(a, uint32(f+16+bh))) = ao
q:
	bj = Fn4235(m, l0, f)
	a = m.M
	if 0 <= bj {
		goto T
	}
	z = -1
U:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		A = z
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		A = z
		goto e
	}
	Fn2323(m, f)
	a = m.M
	A = z
	goto e
T:
	cZ = Fn4261(m, l0)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dV
	bk = -1
	c0 = Fn5004(m, cZ, 81, bj, s)
	a = m.M
	if c0 == bk {
		goto V
	}
	bl = 0
W:
	z = bl
	goto U
V:
	bl = bk
	goto W
o:
	if d == 0 {
		goto X
	}
	if d < 1 {
		goto b
	}
	bD = 1
	F = bD
	G = 0
Y:
	av = l5 + 8 + G<<2
	t = 0
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	df = *(*int32)(unsafe.Add(a, uint32(bE)))
	if df != 0 {
		goto aa
	}
	H = G + t
	if t == 0 {
		goto ab
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	bF = -1
	dg = Fn4216(m, l0, b+80, l5, H-t, H)
	a = m.M
	if dg == bF {
		c = bF
		goto a
	}
	if F&1 != 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(dh+28)))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	I = -1
	bG = 64
	bH = 1
	bI = b + bG
	di = m.G0
	bJ = 16
	i = di - bJ
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	bK = aw + 8
	ec = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ec
	ax = aw + bJ
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	dk = Fn4148(m, i, dj+bH)
	a = m.M
	if dk == I {
		ay = I
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = dl
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bN
	if bN == 0 {
		ay = I
		goto r
	}
	J = bL + bM*44
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	*(*int32)(unsafe.Add(a, uint32(J+4))) = bH
	ed = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(J+8))) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(J+16))) = ee
	ay = 0
r:
	m.G0 = i + 16
	if ay != -1 {
		goto c
	}
	c = I
	goto a
g:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d7
	bC = -1
	de = Fn4215(m, l0, b+128, l3, l4, l2, 44, 77, 78, 1)
	a = m.M
	if de == bC {
		c = bC
		goto a
	}
	goto o
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aM = *(*int32)(unsafe.Add(a, uint32(dJ+28)))
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	U = -1
	cf = 0
	dK = m.G0
	cg = 16
	o = dK - cg
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	ch = aM + 8
	eD = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eD
	aN = aM + cg
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	dM = Fn4148(m, o, dL+1)
	a = m.M
	if dM == U {
		aO = U
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	dN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = dN
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ck
	if ck == 0 {
		aO = U
		goto s
	}
	V = ci + cj*44
	*(*int32)(unsafe.Add(a, uint32(V))) = 4
	*(*int32)(unsafe.Add(a, uint32(V+4))) = cf
	eE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(V+8))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(V+16))) = eF
	aO = 0
s:
	m.G0 = o + 16
	if aO == -1 {
		goto ac
	}
	cl = cf
ad:
	c = cl
	goto a
X:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aI = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ex
	S = -1
	aJ = 16
	ca = b + aJ
	dF = m.G0
	n = dF - aJ
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	cb = aI + 8
	ey = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ey
	aK = aI + aJ
	dG = *(*int32)(unsafe.Add(a, uint32(aK)))
	dH = Fn4148(m, n, dG+1)
	a = m.M
	if dH == S {
		aL = S
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = dI
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ce
	if ce == 0 {
		aL = S
		goto t
	}
	T = cc + cd*44
	*(*int32)(unsafe.Add(a, uint32(T))) = 31
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 0
	ez = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	*(*int64)(unsafe.Add(a, uint32(T+16))) = eA
	aL = 0
t:
	m.G0 = n + 16
	if aL == -1 {
		c = S
		goto a
	}
	goto b
ae:
	if P == 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eq
	b2 = -1
	dy = Fn4216(m, l0, b+112, l5, d-P, d)
	a = m.M
	if dy == b2 {
		c = b2
		goto a
	}
	if F&1 != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aF = *(*int32)(unsafe.Add(a, uint32(dz+28)))
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = es
	Q = -1
	b3 = 1
	b4 = b + 96
	dA = m.G0
	b5 = 16
	l = dA - b5
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	b6 = aF + 8
	et = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(l))) = et
	aG = aF + b5
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	dC = Fn4148(m, l, dB+b3)
	a = m.M
	if dC == Q {
		aH = Q
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	dD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = dD
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b9
	if b9 == 0 {
		aH = Q
		goto u
	}
	R = b7 + b8*44
	*(*int32)(unsafe.Add(a, uint32(R))) = 64
	*(*int32)(unsafe.Add(a, uint32(R+4))) = b3
	eu = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = ev
	aH = 0
u:
	m.G0 = l + 16
	if aH != -1 {
		goto b
	}
	c = Q
	goto a
aa:
	P = t + 1
	if d-G != P {
		av = av + 4
		t = P
		goto Z
	}
	goto ae
c:
	bU = -1
	dr = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	ds = Fn4150(m, l0, dr)
	a = m.M
	if ds == bU {
		c = bU
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aC = *(*int32)(unsafe.Add(a, uint32(dt+28)))
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
	N = -1
	bV = 1
	bW = b + 32
	du = m.G0
	bX = 16
	k = du - bX
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	bY = aC + 8
	em = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(k))) = em
	aD = aC + bX
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	dw = Fn4148(m, k, dv+bV)
	a = m.M
	if dw == N {
		aE = N
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = dx
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b1
	if b1 == 0 {
		aE = N
		goto v
	}
	O = bZ + b0*44
	*(*int32)(unsafe.Add(a, uint32(O))) = 64
	*(*int32)(unsafe.Add(a, uint32(O+4))) = bV
	en = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(O+8))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(O+16))) = eo
	aE = 0
v:
	m.G0 = k + 16
	if aE == -1 {
		c = N
		goto a
	}
	if H+(bD-d) != 0 {
		F = 0
		G = H + 1
		goto Y
	}
	goto b
ab:
	if F&1 == 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	az = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	K = -1
	bO = b + 48
	dn = m.G0
	bP = 16
	j = dn - bP
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	bQ = az + 8
	eh = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(j))) = eh
	aA = az + bP
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	dp = Fn4148(m, j, do+1)
	a = m.M
	if dp == K {
		aB = K
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	dq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(az+12))) = dq
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bT
	if bT == 0 {
		aB = K
		goto w
	}
	L = bR + bS*44
	*(*int32)(unsafe.Add(a, uint32(L))) = 45
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
	ei = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(L+8))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = ej
	aB = 0
w:
	m.G0 = j + 16
	if aB == -1 {
		c = K
		goto a
	}
	goto c
ac:
	cl = U
	goto ad
}
func Fn4193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, v, w, R, S, T, U, V, x, W, f, X, Y, Z, y int32
	var z, j, aa, k, l, A, ab, c, B, n, o, ac, ad, C, ae, D int32
	var E, h, p, F, G, af, ag, ah, ai, aj, H, ak, g, al, am, an int32
	var I, J, q, ao, r, ap, K, d, L, s, t, aq, ar, N, as, O int32
	var P, i, u, e int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 0 {
		goto h
	}
	w = -1
	R = Fn4150(m, l0, v)
	a = m.M
	if R != w {
		goto b
	}
	e = w
a:
	m.G0 = b + 48
	return e
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if F == 0 {
		goto i
	}
	G = -1
	af = Fn4150(m, l0, F)
	a = m.M
	if af != G {
		goto c
	}
	e = G
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	T = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	x = -1
	W = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	f = Fn4236(m, W, 19619644, 1)
	a = m.M
	if f != 0 {
		goto j
	}
	j = -1
k:
	if j <= -1 {
		e = x
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	l = 16
	A = b + l
	ab = m.G0
	c = ab - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	B = k + 8
	av = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	n = -1
	o = k + l
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = Fn4148(m, c, ac+1)
	a = m.M
	if ad == n {
		p = n
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ae
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E == 0 {
		p = n
		goto d
	}
	h = C + D*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 81
	*(*int32)(unsafe.Add(a, uint32(h+4))) = j
	aw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ax
	p = 0
d:
	m.G0 = c + 16
	if p == -1 {
		e = x
		goto a
	}
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+728)))
	Z = Fn4234(m, Y, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	j = Z
	goto k
c:
	e = 0
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	H = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	g = Fn4236(m, ak, 19619644, 1)
	a = m.M
	if g != 0 {
		goto l
	}
	q = -1
m:
	if q <= -1 {
		e = H
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	ap = m.G0
	K = 16
	d = ap - K
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	L = r + 8
	aA = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	s = -1
	t = r + K
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = Fn4148(m, d, aq+1)
	a = m.M
	if ar == s {
		u = s
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = as
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	if P == 0 {
		u = s
		goto f
	}
	i = N + O*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 81
	*(*int32)(unsafe.Add(a, uint32(i+4))) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = aC
	u = 0
f:
	m.G0 = d + 16
	if u == -1 {
		e = H
		goto a
	}
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	am = *(*int32)(unsafe.Add(a, uint32(al+728)))
	an = Fn4234(m, am, g)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	q = an
	goto m
}
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, c, i, bo, bp, dM, dN, P, dO, Q, bq, dP, dQ, br, dR int32
	var ay, D, az, bs, dS, dT, bt, bu, dU, dV, dW, R, dX, j, bv, S int32
	var bw, dY, bx, dZ, aA, by, bz, aB, bA, d0, d1, bB, d2, d3, bC, d4 int32
	var E, d5, d6, bD, d7, F, bE, d8, d9, bF, ea, eb, ec, aC, ed, T int32
	var bG, ee, bH, p, bI, aD, ef, eg, bJ, eh, bK, bL, U, aE, ei, V int32
	var ej, k, bM, W, bN, ek, bO, el, aF, bP, bQ, aG, bR, em, en, bS int32
	var bT, eo, ep, eq, X, er, l, bU, Y, bV, es, bW, et, aH, bX, bY int32
	var aI, bZ, eu, ev, b0, b1, b2, b3, ew, aJ, ex, ey, ez, b4, eA, G int32
	var b5, eB, eC, H, I, J, K, Z, b6, eD, eE, eF, eG, aK, eH, eI int32
	var eJ, eK, aa, b7, eL, b8, q, b9, aL, eM, eN, ca, eO, cb, cc, ab int32
	var aM, eP, aN, eQ, eR, eS, eT, ac, cd, eU, ce, r, cf, aO, eV, eW int32
	var cg, eX, ch, ci, ad, aP, eY, eZ, e0, e1, e2, e3, cj, g, e4, e int32
	var e5, e6, e7, e8, e9, fa, fb, fc, s, fd, fe, ff, L, ck, cl, fg int32
	var aQ, fh, fi, fj, fk, ae, cm, fl, cn, t, co, aR, fm, fn, cp, fo int32
	var cq, cr, af, aS, fp, aT, fq, fr, fs, ft, ag, cs, fu, ct, u, cu int32
	var aU, fv, fw, cv, fx, cw, cx, ah, aV, cy, cz, fy, cA, fz, fA, cB int32
	var fB, cC, fC, cD, fD, cE, fE, cF, fF, fG, cG, h, fH, f, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, v, fQ, fR, fS, N, cH, cI, fT, aW, fU int32
	var fV, fW, fX, ai, cJ, fY, cK, w, cL, aX, fZ, f0, cM, f1, cN, cO int32
	var aj, aY, f2, aZ, f3, f4, f5, f6, cP, cQ, f7, cR, x, cS, a0, a1 int32
	var f8, f9, cT, ga, cU, cV, ak, a2, gb, gc, cW, gd, O, ge, a3, gf int32
	var al, cX, gg, cY, y, cZ, a4, gh, gi, c0, gj, c1, c2, am, a5, gk int32
	var an, gl, n, c3, ao, c4, gm, c5, gn, a6, c6, c7, a7, c8, gp, gq int32
	var c9, gr, a8, gs, gt, gu, gv, ap, da, gw, db, z, dc, a9, gx, gy int32
	var dd, gz, de, df, aq, ba, gA, bb, gB, ar, dg, gC, dh, A, di, bc int32
	var gD, gE, dj, gF, dk, dl, as, bd, gG, at, gH, o, dm, au, dn, gI int32
	var do, gJ, be, dp, dq, bf, dr, gK, gL, ds, dt, du, gM, gN, bg, dv int32
	var gO, dw, gP, dx, gQ, dy, gR, av, bh, dz, gS, B, dA, bi, gT, gU int32
	var dB, gV, dC, dD, aw, bj, gW, bk, gX, gY, gZ, g0, dE, g1, dF, C int32
	var dG, bl, bm, g2, g3, dH, g4, dI, dJ, ax, bn, dK, d int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir int64
	_, _, _ = ed, gf, gB
	dL = m.G0
	b = dL - 272
	m.G0 = b
	c = l1
	i = l3
s:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo == 4 {
		goto t
	}
	bp = -1
	switch bo + bp {
	case 0:
		goto u
	default:
	case 5:
		goto v
	case 15:
		goto w
	}
f:
	du = -1
	gM = Fn4150(m, l0, c)
	a = m.M
	if gM == du {
		d = du
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bg = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	dv = c + 24
	gO = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = c + 32
	gP = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = c + 20
	gQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = c + 28
	gR = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gO
	ii = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ij
	av = -1
	bh = 16
	dz = b + bh
	gS = m.G0
	B = gS - bh
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	dA = bg + 8
	ik = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ik
	bi = bg + bh
	gT = *(*int32)(unsafe.Add(a, uint32(bi)))
	gU = Fn4148(m, B, gT+1)
	a = m.M
	if gU == av {
		bj = av
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	gV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = gV
	dC = *(*int32)(unsafe.Add(a, uint32(bi)))
	dD = dC + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dD
	if dD == 0 {
		bj = av
		goto g
	}
	aw = dB + dC*44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 37
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = 0
	il = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = il
	im = *(*int64)(unsafe.Add(a, uint32(dz)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = im
	bj = 0
g:
	m.G0 = B + 16
	if bj == -1 {
		d = av
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bk = *(*int32)(unsafe.Add(a, uint32(gW+28)))
	gX = *(*int32)(unsafe.Add(a, uint32(dv)))
	gY = *(*int32)(unsafe.Add(a, uint32(dw)))
	gZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gX
	in = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	if i != 0 {
		goto x
	}
	dE = 99
y:
	g1 = m.G0
	dF = 16
	C = g1 - dF
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	dG = bk + 8
	ip = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ip
	bl = -1
	bm = bk + dF
	g2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	g3 = Fn4148(m, C, g2+1)
	a = m.M
	if g3 == bl {
		bn = bl
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(bk+12))) = g4
	dI = *(*int32)(unsafe.Add(a, uint32(bm)))
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dJ
	if dJ == 0 {
		bn = bl
		goto h
	}
	ax = dH + dI*44
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = l2
	iq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(ax+8))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(ax+16))) = ir
	bn = 0
h:
	m.G0 = C + 16
	if bn == -1 {
		goto z
	}
	dK = 0
A:
	d = dK
a:
	m.G0 = b + 272
	return d
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b2 == 0 {
		goto f
	}
	b3 = -1
	ew = *(*int32)(unsafe.Add(a, uint32(b2)))
	aJ = ew + b3
	if aJ < 1 {
		goto f
	}
	ex = Fn4218(m, l0, c)
	a = m.M
	if ex == -1 {
		d = b3
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+28)))
	b4 = ez + 20
	eA = *(*int32)(unsafe.Add(a, uint32(b4)))
	G = eA + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = G
	if G == -1 {
		d = -1
		goto a
	}
	b5 = -1
	eB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eC = Fn4150(m, l0, eB)
	a = m.M
	if eC == b5 {
		d = b5
		goto a
	}
	H = c + 24
	I = c + 32
	J = c + 20
	K = c + 28
	Z = 8
	b6 = aJ
B:
	eD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+Z)))
	eF = Fn4150(m, l0, eE)
	a = m.M
	if eF != -1 {
		goto C
	}
	d = -1
	goto a
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	bC = d3 + 20
	d4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = E
	if E == -1 {
		d = bp
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	bD = d6 + 20
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	F = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = F
	if F == -1 {
		d = -1
		goto a
	}
	bE = -1
	d8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d9 = Fn4197(m, l0, d8, F, 0)
	a = m.M
	if d9 == bE {
		d = bE
		goto a
	}
	bF = -1
	ea = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eb = Fn4197(m, l0, ea, l2, i)
	a = m.M
	if eb == bF {
		d = bF
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aC = *(*int32)(unsafe.Add(a, uint32(ec+28)))
	ed = 0
	g5 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g6
	T = -1
	bG = b + 32
	ee = m.G0
	bH = 16
	p = ee - bH
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	bI = aC + 8
	g7 = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(p))) = g7
	aD = aC + bH
	ef = *(*int32)(unsafe.Add(a, uint32(aD)))
	eg = Fn4148(m, p, ef+1)
	a = m.M
	if eg == T {
		aE = T
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	eh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = eh
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bL
	if bL == 0 {
		aE = T
		goto i
	}
	U = bJ + bK*44
	*(*int32)(unsafe.Add(a, uint32(U))) = 260
	*(*int32)(unsafe.Add(a, uint32(U+4))) = E
	g8 = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(U+8))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(U+16))) = g9
	aE = 0
i:
	m.G0 = p + 16
	if aE == -1 {
		d = T
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(ei+28)))
	ej = m.G0
	k = ej - 16
	m.G0 = k
	bM = V + 28
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	bN = V + 24
	ek = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ek
	bO = -1
	el = Fn4148(m, k, F)
	a = m.M
	if el == bO {
		bS = bO
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bP
	if bP <= W {
		goto E
	}
	bQ = W
	aG = aF + W<<2
F:
	*(*int32)(unsafe.Add(a, uint32(aG))) = -111
	bR = bQ + 1
	em = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if bR < em {
		bQ = bR
		aG = aG + 4
		goto F
	}
E:
	en = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(aF+F<<2))) = en
	bS = 0
D:
	m.G0 = k + 16
	if bS == -1 {
		d = -1
		goto a
	}
	bT = -1
	eo = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ep = Fn4197(m, l0, eo, l2, i)
	a = m.M
	if ep == bT {
		d = bT
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	X = *(*int32)(unsafe.Add(a, uint32(eq+28)))
	er = m.G0
	l = er - 16
	m.G0 = l
	bU = X + 28
	Y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	bV = X + 24
	es = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = es
	bW = -1
	et = Fn4148(m, l, E)
	a = m.M
	if et == bW {
		b0 = bW
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aH
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bX
	if bX <= Y {
		goto H
	}
	bY = Y
	aI = aH + Y<<2
I:
	*(*int32)(unsafe.Add(a, uint32(aI))) = -111
	bZ = bY + 1
	eu = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if bZ < eu {
		bY = bZ
		aI = aI + 4
		goto I
	}
H:
	ev = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(aH+E<<2))) = ev
	b0 = 0
G:
	m.G0 = l + 16
	if b0 == -1 {
		goto J
	}
	b1 = 0
K:
	d = b1
	goto a
u:
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if P != 0 {
		goto L
	}
	Q = -1
M:
	bq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i != base.B2i32(bq != 2) {
		D = l2
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+28)))
	br = dQ + 20
	dR = *(*int32)(unsafe.Add(a, uint32(br)))
	ay = dR + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = ay
	if ay == -1 {
		d = -1
		goto a
	}
	D = ay
N:
	if Q < 1 {
		goto O
	}
	az = P + 8
	bs = Q
P:
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	dT = Fn4197(m, l0, dS, D, base.B2i32(bq == 2))
	a = m.M
	if dT == -1 {
		d = -1
		goto a
	}
	bt = bs + -1
	if bt != 0 {
		az = az + 4
		bs = bt
		goto P
	}
O:
	bu = -1
	dU = *(*int32)(unsafe.Add(a, uint32(P+Q<<2+8)))
	dV = Fn4197(m, l0, dU, l2, i)
	a = m.M
	if dV == bu {
		d = bu
		goto a
	}
	if D == l2 {
		goto Q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(dW+28)))
	dX = m.G0
	j = dX - 16
	m.G0 = j
	bv = R + 28
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	bw = R + 24
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dY
	bx = -1
	dZ = Fn4148(m, j, D)
	a = m.M
	if dZ == bx {
		bB = bx
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aA
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(bv))) = by
	if by <= S {
		goto S
	}
	bz = S
	aB = aA + S<<2
T:
	*(*int32)(unsafe.Add(a, uint32(aB))) = -111
	bA = bz + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if bA < d0 {
		bz = bA
		aB = aB + 4
		goto T
	}
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(aA+D<<2))) = d1
	bB = 0
R:
	m.G0 = j + 16
	if bB == -1 {
		d = -1
		goto a
	}
Q:
	d = 0
	goto a
t:
	dM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dM != 2 {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c = dN
	i = i ^ 1
	goto s
L:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = dO + -1
	goto M
J:
	b1 = -1
	goto K
U:
	cz = -1
	fy = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cA = aJ << 2
	fz = *(*int32)(unsafe.Add(a, uint32(fy+cA+8)))
	fA = Fn4150(m, l0, fz)
	a = m.M
	if fA == cz {
		d = cz
		goto a
	}
	cB = c + 20
	fB = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fB
	cC = c + 28
	fC = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fC
	cD = c + 32
	fD = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fD
	cE = c + 24
	fE = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fE
	cF = 8
	fF = *(*int32)(unsafe.Add(a, uint32(c+cF)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+cA+cF)))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hH
	cG = -1
	h = b + 128
	fH = m.G0
	f = fH - 80
	m.G0 = f
	switch fG + cG {
	default:
		v = 2
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8:
		goto ac
	case 9:
		goto ad
	}
b:
	fQ = Fn4261(m, l0)
	a = m.M
	hQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hR
	fR = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[14])))
	fS = Fn5004(m, fQ, 54, fR|v<<5, f)
	a = m.M
	N = fS
d:
	m.G0 = f + 80
	cH = -1
	if N == cH {
		goto ae
	}
	cI = 0
af:
	if cI == -1 {
		d = cG
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(fT+28)))
	fU = *(*int32)(unsafe.Add(a, uint32(cE)))
	fV = *(*int32)(unsafe.Add(a, uint32(cD)))
	fW = *(*int32)(unsafe.Add(a, uint32(cB)))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	hS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hT
	ai = -1
	cJ = b + 112
	fY = m.G0
	cK = 16
	w = fY - cK
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	cL = aW + 8
	hU = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(w))) = hU
	aX = aW + cK
	fZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	f0 = Fn4148(m, w, fZ+1)
	a = m.M
	if f0 == ai {
		aY = ai
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+12))) = f1
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cO
	if cO == 0 {
		aY = ai
		goto j
	}
	aj = cM + cN*44
	*(*int32)(unsafe.Add(a, uint32(aj))) = 37
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
	hV = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(aj+8))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aj+16))) = hW
	aY = 0
j:
	m.G0 = w + 16
	if aY == -1 {
		d = ai
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f2+28)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	f5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	f6 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f3
	hX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hY
	if i != 0 {
		goto ag
	}
	cP = 99
ah:
	cQ = b + 96
	f7 = m.G0
	cR = 16
	x = f7 - cR
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	cS = aZ + 8
	hZ = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(x))) = hZ
	a0 = -1
	a1 = aZ + cR
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f9 = Fn4148(m, x, f8+1)
	a = m.M
	if f9 == a0 {
		a2 = a0
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	ga = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ+12))) = ga
	cU = *(*int32)(unsafe.Add(a, uint32(a1)))
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cV
	if cV == 0 {
		a2 = a0
		goto k
	}
	ak = cT + cU*44
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = l2
	h0 = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(ak+8))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(cQ)+8))
	*(*int64)(unsafe.Add(a, uint32(ak+16))) = h1
	a2 = 0
k:
	m.G0 = x + 16
	if a2 == -1 {
		d = -1
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	cW = gc + 20
	gd = *(*int32)(unsafe.Add(a, uint32(cW)))
	O = gd + 1
	*(*int32)(unsafe.Add(a, uint32(cW))) = O
	if O == -1 {
		d = -1
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ge+28)))
	gf = 0
	h2 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h2
	h3 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h3
	al = -1
	cX = b + 80
	gg = m.G0
	cY = 16
	y = gg - cY
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	cZ = a3 + 8
	h4 = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(y))) = h4
	a4 = a3 + cY
	gh = *(*int32)(unsafe.Add(a, uint32(a4)))
	gi = Fn4148(m, y, gh+1)
	a = m.M
	if gi == al {
		a5 = al
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	gj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = gj
	c1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c2
	if c2 == 0 {
		a5 = al
		goto l
	}
	am = c0 + c1*44
	*(*int32)(unsafe.Add(a, uint32(am))) = 260
	*(*int32)(unsafe.Add(a, uint32(am+4))) = O
	h5 = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(am+8))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(cX)+8))
	*(*int64)(unsafe.Add(a, uint32(am+16))) = h6
	a5 = 0
l:
	m.G0 = y + 16
	if a5 == -1 {
		d = al
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	an = *(*int32)(unsafe.Add(a, uint32(gk+28)))
	gl = m.G0
	n = gl - 16
	m.G0 = n
	c3 = an + 28
	ao = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	c4 = an + 24
	gm = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	c5 = -1
	gn = Fn4148(m, n, G)
	a = m.M
	if gn == c5 {
		c9 = c5
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a6
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c6
	if c6 <= ao {
		goto aj
	}
	c7 = ao
	a7 = a6 + ao<<2
ak:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -111
	c8 = c7 + 1
	gp = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if c8 < gp {
		c7 = c8
		a7 = a7 + 4
		goto ak
	}
aj:
	gq = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(a6+G<<2))) = gq
	c9 = 0
ai:
	m.G0 = n + 16
	if c9 == -1 {
		d = -1
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a8 = *(*int32)(unsafe.Add(a, uint32(gr+28)))
	gs = *(*int32)(unsafe.Add(a, uint32(c+24)))
	gt = *(*int32)(unsafe.Add(a, uint32(c+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gv = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gs
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h8
	ap = -1
	da = b + 64
	gw = m.G0
	db = 16
	z = gw - db
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	dc = a8 + 8
	h9 = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(z))) = h9
	a9 = a8 + db
	gx = *(*int32)(unsafe.Add(a, uint32(a9)))
	gy = Fn4148(m, z, gx+1)
	a = m.M
	if gy == ap {
		ba = ap
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	gz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(a8+12))) = gz
	de = *(*int32)(unsafe.Add(a, uint32(a9)))
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = df
	if df == 0 {
		ba = ap
		goto m
	}
	aq = dd + de*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 29
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 0
	ia = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(da)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = ib
	ba = 0
m:
	m.G0 = z + 16
	if ba == -1 {
		d = ap
		goto a
	}
	if i != 0 {
		goto al
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bb = *(*int32)(unsafe.Add(a, uint32(gA+28)))
	gB = 0
	ic = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ic
	id = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = id
	ar = -1
	dg = b + 48
	gC = m.G0
	dh = 16
	A = gC - dh
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	di = bb + 8
	ie = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ie
	bc = bb + dh
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	gE = Fn4148(m, A, gD+1)
	a = m.M
	if gE == ar {
		bd = ar
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	gF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = gF
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dl
	if dl == 0 {
		bd = ar
		goto n
	}
	as = dj + dk*44
	*(*int32)(unsafe.Add(a, uint32(as))) = 260
	*(*int32)(unsafe.Add(a, uint32(as+4))) = l2
	ig = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(as+8))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(dg)+8))
	*(*int64)(unsafe.Add(a, uint32(as+16))) = ih
	bd = 0
n:
	m.G0 = A + 16
	if bd == -1 {
		d = ar
		goto a
	}
al:
	gG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(gG+28)))
	gH = m.G0
	o = gH - 16
	m.G0 = o
	dm = at + 28
	au = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = au
	dn = at + 24
	gI = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(o))) = gI
	do = -1
	gJ = Fn4148(m, o, O)
	a = m.M
	if gJ == do {
		ds = do
		goto am
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = be
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dp
	if dp <= au {
		goto an
	}
	dq = au
	bf = be + au<<2
ao:
	*(*int32)(unsafe.Add(a, uint32(bf))) = -111
	dr = dq + 1
	gK = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if dr < gK {
		dq = dr
		bf = bf + 4
		goto ao
	}
an:
	gL = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(be+O<<2))) = gL
	ds = 0
am:
	m.G0 = o + 16
	if ds == -1 {
		goto ap
	}
	dt = 0
aq:
	d = dt
	goto a
C:
	eG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aK = *(*int32)(unsafe.Add(a, uint32(eG+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	eK = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eH
	ha = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hb
	aa = -1
	b7 = b + 208
	eL = m.G0
	b8 = 16
	q = eL - b8
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	b9 = aK + 8
	hc = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(q))) = hc
	aL = aK + b8
	eM = *(*int32)(unsafe.Add(a, uint32(aL)))
	eN = Fn4148(m, q, eM+1)
	a = m.M
	if eN == aa {
		aM = aa
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	eO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(aK+12))) = eO
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cc
	if cc == 0 {
		aM = aa
		goto o
	}
	ab = ca + cb*44
	*(*int32)(unsafe.Add(a, uint32(ab))) = 116
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = 2
	hd = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(ab+8))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = he
	aM = 0
o:
	m.G0 = q + 16
	if aM == -1 {
		d = aa
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aN = *(*int32)(unsafe.Add(a, uint32(eP+28)))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	eR = *(*int32)(unsafe.Add(a, uint32(I)))
	eS = *(*int32)(unsafe.Add(a, uint32(J)))
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eQ
	hf = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hg
	ac = -1
	cd = b + 192
	eU = m.G0
	ce = 16
	r = eU - ce
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	cf = aN + 8
	hh = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(r))) = hh
	aO = aN + ce
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	eW = Fn4148(m, r, eV+1)
	a = m.M
	if eW == ac {
		aP = ac
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	eX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = eX
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ci
	if ci == 0 {
		aP = ac
		goto p
	}
	ad = cg + ch*44
	*(*int32)(unsafe.Add(a, uint32(ad))) = 57
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = 2
	hi = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(ad+8))) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(ad+16))) = hj
	aP = 0
p:
	m.G0 = r + 16
	if aP == -1 {
		d = ac
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+Z)))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hl
	cj = -1
	g = b + 176
	e4 = m.G0
	e = e4 - 80
	m.G0 = e
	switch e3 + cj {
	default:
		s = 2
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
		goto ax
	case 8:
		goto ay
	case 9:
		goto az
	}
c:
	fd = Fn4261(m, l0)
	a = m.M
	hu = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = hv
	fe = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[14])))
	ff = Fn5004(m, fd, 54, fe|s<<5, e)
	a = m.M
	L = ff
e:
	m.G0 = e + 80
	ck = -1
	if L == ck {
		goto aA
	}
	cl = 0
aB:
	if cl == -1 {
		d = cj
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fg+28)))
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	fi = *(*int32)(unsafe.Add(a, uint32(I)))
	fj = *(*int32)(unsafe.Add(a, uint32(J)))
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fh
	hw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hx
	ae = -1
	cm = b + 160
	fl = m.G0
	cn = 16
	t = fl - cn
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	co = aQ + 8
	hy = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hy
	aR = aQ + cn
	fm = *(*int32)(unsafe.Add(a, uint32(aR)))
	fn = Fn4148(m, t, fm+1)
	a = m.M
	if fn == ae {
		aS = ae
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	fo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ+12))) = fo
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cr
	if cr == 0 {
		aS = ae
		goto q
	}
	af = cp + cq*44
	*(*int32)(unsafe.Add(a, uint32(af))) = 37
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 0
	hz = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	*(*int64)(unsafe.Add(a, uint32(af+16))) = hA
	aS = 0
q:
	m.G0 = t + 16
	if aS == -1 {
		d = ae
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(fp+28)))
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	fs = *(*int32)(unsafe.Add(a, uint32(J)))
	ft = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fq
	hB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hC
	ag = -1
	cs = b + 144
	fu = m.G0
	ct = 16
	u = fu - ct
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	cu = aT + 8
	hD = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hD
	aU = aT + ct
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	fw = Fn4148(m, u, fv+1)
	a = m.M
	if fw == ag {
		aV = ag
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	fx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = fx
	cw = *(*int32)(unsafe.Add(a, uint32(aU)))
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx
	if cx == 0 {
		aV = ag
		goto r
	}
	ah = cv + cw*44
	*(*int32)(unsafe.Add(a, uint32(ah))) = 99
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = G
	hE = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(ah+8))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = hF
	aV = 0
r:
	m.G0 = u + 16
	if aV == -1 {
		d = ag
		goto a
	}
	cy = b6 + -1
	if cy != 0 {
		Z = Z + 4
		b6 = cy
		goto B
	}
	goto U
ar:
	s = 3
	goto c
az:
	fb = Fn4261(m, l0)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = ht
	fc = Fn5004(m, fb, 55, 1, e+64)
	a = m.M
	L = fc
	goto e
ay:
	e9 = Fn4261(m, l0)
	a = m.M
	hq = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hr
	fa = Fn5004(m, e9, 55, 0, e+48)
	a = m.M
	L = fa
	goto e
ax:
	e7 = Fn4261(m, l0)
	a = m.M
	ho = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = hp
	e8 = Fn5004(m, e7, 73, 1, e+32)
	a = m.M
	L = e8
	goto e
aw:
	e5 = Fn4261(m, l0)
	a = m.M
	hm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hn
	e6 = Fn5004(m, e5, 73, 0, e+16)
	a = m.M
	L = e6
	goto e
av:
	s = 5
	goto c
au:
	s = 4
	goto c
at:
	s = 1
	goto c
as:
	s = 0
	goto c
aA:
	cl = ck
	goto aB
V:
	v = 3
	goto b
ad:
	fO = Fn4261(m, l0)
	a = m.M
	hO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = hP
	fP = Fn5004(m, fO, 55, 1, f+64)
	a = m.M
	N = fP
	goto d
ac:
	fM = Fn4261(m, l0)
	a = m.M
	hM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hN
	fN = Fn5004(m, fM, 55, 0, f+48)
	a = m.M
	N = fN
	goto d
ab:
	fK = Fn4261(m, l0)
	a = m.M
	hK = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hL
	fL = Fn5004(m, fK, 73, 1, f+32)
	a = m.M
	N = fL
	goto d
aa:
	fI = Fn4261(m, l0)
	a = m.M
	hI = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hJ
	fJ = Fn5004(m, fI, 73, 0, f+16)
	a = m.M
	N = fJ
	goto d
Z:
	v = 5
	goto b
Y:
	v = 4
	goto b
X:
	v = 1
	goto b
W:
	v = 0
	goto b
ae:
	cI = cH
	goto af
ag:
	cP = 102
	goto ah
ap:
	dt = -1
	goto aq
x:
	dE = 102
	goto y
z:
	dK = -1
	goto A
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, y, z, A, h, n, B, C, D, aa, ab, E, ac, ad, f int32
	var ae, g, af, ag, ah, F, G, o, ai, p, q, H, aj, c, I, r int32
	var s, ak, al, J, am, K, L, i, t, N, O, P, Q, an, ao, u int32
	var j, R, ap, v, k, S, aq, T, d, U, w, ar, as, V, at, W int32
	var X, l, x, Y, e int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1 <= y {
		goto f
	}
	e = 0
a:
	m.G0 = b + 32
	return e
f:
	z = 0
	A = y
	h = 8
	n = z
	B = z
g:
	C = *(*int32)(unsafe.Add(a, uint32(l3+h)))
	if C == 0 {
		u = A
		j = n
		goto h
	}
	D = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	f = Fn5560(m, ac, ad, ab)
	a = m.M
	if f == 0 {
		e = D
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	g = Fn4236(m, ae, f, 1)
	a = m.M
	if g != 0 {
		goto i
	}
	o = -1
j:
	if 0 <= o {
		goto k
	}
	N = 1
l:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	if N != 0 {
		e = D
		goto a
	}
	Q = -1
	an = Fn4150(m, l0, C)
	a = m.M
	if an == Q {
		e = Q
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = ao
	j = n + 1
h:
	R = B + 1
	if R < u {
		A = u
		h = h + 4
		n = j
		B = R
		goto g
	}
	if j != 0 {
		goto m
	}
	e = 0
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	q = 16
	H = b + q
	aj = m.G0
	c = aj - q
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	I = p + 8
	aw = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	r = -1
	s = p + q
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	al = Fn4148(m, c, ak+1)
	a = m.M
	if al == r {
		t = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = am
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L == 0 {
		t = r
		goto c
	}
	i = J + K*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 81
	*(*int32)(unsafe.Add(a, uint32(i+4))) = o
	ax = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = ay
	t = 0
c:
	m.G0 = c + 16
	N = base.B2i32(t == -1)
	goto l
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+728)))
	ah = Fn4234(m, ag, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	o = ah
	goto j
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	v = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	k = -1
	S = 1
	aq = m.G0
	T = 16
	d = aq - T
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	U = v + 8
	aB = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	w = v + T
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = Fn4148(m, d, ar+S)
	a = m.M
	if as == k {
		x = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = at
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X == 0 {
		x = k
		goto e
	}
	l = V + W*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 45
	*(*int32)(unsafe.Add(a, uint32(l+4))) = j
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aD
	x = 0
e:
	m.G0 = d + 16
	if x == -1 {
		goto n
	}
	Y = S
o:
	e = Y
	goto a
n:
	Y = k
	goto o
}
func Fn4215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var bq, b, an, E, d, ao, F, ap, br, bs, aq, ar, as, bt, G, o int32
	var at, bu, au, e, av, H, bv, bw, aw, bx, ax, ay, p, I, az, aA int32
	var J, aB, K, L, N, by, bz, O, q, aC, bA, aD, f, aE, P, bB int32
	var bC, aF, bD, aG, aH, r, Q, aI, bE, bF, bG, R, s, S, aJ, bH int32
	var aK, g, aL, T, bI, bJ, aM, bK, aN, aO, t, U, aP, bL, bM, V int32
	var u, W, aQ, bN, aR, h, aS, X, bO, bP, aT, bQ, aU, aV, v, Y int32
	var Z, aW, aX, bR, bS, aa, w, aY, aZ, bT, a0, i, a1, ab, bU, bV int32
	var a2, bW, a3, a4, x, ac, bX, ad, y, a5, bY, a6, j, a7, ae, bZ int32
	var b0, a8, b1, a9, ba, z, af, ag, bb, b2, b3, bc, bd, be, b4, ah int32
	var bf, b5, n, A, ai, bg, b6, k, bh, aj, b7, b8, bi, b9, bj, bk int32
	var B, ak, C, ca, bl, l, bm, al, cb, cc, bn, cd, bo, bp, D, am int32
	var c int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	bq = m.G0
	b = bq - 160
	m.G0 = b
	if l2 != 0 {
		goto r
	}
	an = 0
	if l3 != 0 {
		bd = an
		goto d
	}
	ah = an
e:
	bf = ah + l4
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if l8 == 0 {
		goto s
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	A = -1
	ai = 16
	bg = b + ai
	b6 = m.G0
	k = b6 - ai
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	bh = n + 8
	cO = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cO
	aj = n + ai
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	b8 = Fn4148(m, k, b7+1)
	a = m.M
	if b8 == A {
		ak = A
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = b9
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	if bk == 0 {
		ak = A
		goto f
	}
	B = bi + bj*44
	*(*int32)(unsafe.Add(a, uint32(B))) = 49
	*(*int32)(unsafe.Add(a, uint32(B+4))) = bf
	cP = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(B+16))) = cQ
	ak = 0
f:
	m.G0 = k + 16
	if ak != -1 {
		goto b
	}
	c = A
a:
	m.G0 = b + 160
	return c
b:
	c = 0
	goto a
d:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	be = -1
	b4 = Fn4173(m, l0, b+32, l3, 1)
	a = m.M
	if b4 == be {
		c = be
		goto a
	}
	ah = bd + 1
	goto e
r:
	E = l2 + 8
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = l4 + base.B2i32(l3 != 0) + d
	if d < 1 {
		goto g
	}
	F = E
	ap = d
t:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 25 {
		goto u
	}
	aq = ap + -1
	if aq == 0 {
		goto g
	}
	F = F + 4
	ap = aq
	goto t
v:
	if d < 1 {
		goto w
	}
	ag = E
	bb = d
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	b3 = Fn4150(m, l0, b2)
	a = m.M
	if b3 == -1 {
		c = -1
		goto a
	}
	bc = bb + -1
	if bc != 0 {
		ag = ag + 4
		bb = bc
		goto x
	}
w:
	if l3 == 0 {
		ah = d
		goto e
	}
	bd = d
	goto d
h:
	if aA == 0 {
		goto i
	}
	J = l4
	aB = d
	K = E
	L = az
y:
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if by != 25 {
		goto z
	}
	if L != 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	O = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	q = -1
	aC = b + 112
	bA = m.G0
	aD = 16
	f = bA - aD
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	aE = O + 8
	cl = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cl
	P = O + aD
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	bC = Fn4148(m, f, bB+1)
	a = m.M
	if bC == q {
		Q = q
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = bD
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH == 0 {
		Q = q
		goto j
	}
	r = aF + aG*44
	*(*int32)(unsafe.Add(a, uint32(r))) = l5
	*(*int32)(unsafe.Add(a, uint32(r+4))) = J
	cm = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = cn
	Q = 0
j:
	m.G0 = f + 16
	if Q == -1 {
		c = q
		goto a
	}
A:
	aI = -1
	bE = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bF = Fn4150(m, l0, bE)
	a = m.M
	if bF == aI {
		c = aI
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	s = -1
	S = 1
	aJ = b + 96
	bH = m.G0
	aK = 16
	g = bH - aK
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	aL = R + 8
	cq = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cq
	T = R + aK
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	bJ = Fn4148(m, g, bI+S)
	a = m.M
	if bJ == s {
		U = s
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bK
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO == 0 {
		U = s
		goto k
	}
	t = aM + aN*44
	*(*int32)(unsafe.Add(a, uint32(t))) = l7
	*(*int32)(unsafe.Add(a, uint32(t+4))) = S
	cr = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = cs
	U = 0
k:
	m.G0 = g + 16
	if U != -1 {
		Z = S
		goto c
	}
	c = s
	goto a
l:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	G = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	o = -1
	at = b + 144
	bu = m.G0
	au = 16
	e = bu - au
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	av = G + 8
	cg = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cg
	H = G + au
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	bw = Fn4148(m, e, bv+1)
	a = m.M
	if bw == o {
		I = o
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = bx
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay == 0 {
		I = o
		goto m
	}
	p = aw + ax*44
	*(*int32)(unsafe.Add(a, uint32(p))) = l5
	*(*int32)(unsafe.Add(a, uint32(p+4))) = l4
	ch = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ci
	I = 0
m:
	m.G0 = e + 16
	if I == -1 {
		c = o
		goto a
	}
	az = 1
	aA = as
	goto h
g:
	if ao <= 30 {
		goto v
	}
	as = base.B2i32(0 < d)
	goto l
u:
	ar = 1
	if 30 < ao {
		as = ar
		goto l
	}
	az = 0
	aA = ar
	goto h
i:
	if l3 == 0 {
		goto B
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	aX = -1
	bR = Fn4173(m, l0, b+80, l3, 1)
	a = m.M
	if bR == aX {
		c = aX
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	w = -1
	aY = 1
	aZ = b + 64
	bT = m.G0
	a0 = 16
	i = bT - a0
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	a1 = aa + 8
	cC = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cC
	ab = aa + a0
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	bV = Fn4148(m, i, bU+aY)
	a = m.M
	if bV == w {
		ac = w
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = bW
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4
	if a4 == 0 {
		ac = w
		goto n
	}
	x = a2 + a3*44
	*(*int32)(unsafe.Add(a, uint32(x))) = l6
	*(*int32)(unsafe.Add(a, uint32(x+4))) = aY
	cD = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = cE
	ac = 0
n:
	m.G0 = i + 16
	if ac == -1 {
		c = w
		goto a
	}
B:
	if l8 == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	y = -1
	a5 = b + 48
	bY = m.G0
	a6 = 16
	j = bY - a6
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	a7 = ad + 8
	cH = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cH
	ae = ad + a6
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	b0 = Fn4148(m, j, bZ+1)
	a = m.M
	if b0 == y {
		af = y
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if ba == 0 {
		af = y
		goto o
	}
	z = a8 + a9*44
	*(*int32)(unsafe.Add(a, uint32(z))) = 51
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 6
	cI = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cJ
	af = 0
o:
	m.G0 = j + 16
	if af == -1 {
		c = y
		goto a
	}
	goto b
c:
	aW = aB + -1
	if aW != 0 {
		J = J + 1
		aB = aW
		K = K + 4
		L = Z
		goto y
	}
	goto i
z:
	aP = -1
	bL = Fn4150(m, l0, N)
	a = m.M
	if bL == aP {
		c = aP
		goto a
	}
	if L == 0 {
		Z = 0
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	u = -1
	W = 1
	aQ = b + 128
	bN = m.G0
	aR = 16
	h = bN - aR
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	aS = V + 8
	cv = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cv
	X = V + aR
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	bP = Fn4148(m, h, bO+W)
	a = m.M
	if bP == u {
		Y = u
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = bQ
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aV
	if aV == 0 {
		Y = u
		goto p
	}
	v = aT + aU*44
	*(*int32)(unsafe.Add(a, uint32(v))) = l6
	*(*int32)(unsafe.Add(a, uint32(v+4))) = W
	cw = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = cx
	Y = 0
p:
	m.G0 = h + 16
	if Y == -1 {
		c = u
		goto a
	}
	Z = W
	goto c
s:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	C = -1
	ca = m.G0
	bl = 16
	l = ca - bl
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	bm = n + 8
	cT = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cT
	al = n + bl
	cb = *(*int32)(unsafe.Add(a, uint32(al)))
	cc = Fn4148(m, l, cb+1)
	a = m.M
	if cc == C {
		am = C
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cd
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bp
	if bp == 0 {
		am = C
		goto q
	}
	D = bn + bo*44
	*(*int32)(unsafe.Add(a, uint32(D))) = l5
	*(*int32)(unsafe.Add(a, uint32(D+4))) = bf
	cU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(D+8))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(D+16))) = cV
	am = 0
q:
	m.G0 = l + 16
	if am == -1 {
		c = C
		goto a
	}
	goto b
	goto b
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, b, k, R, aI, w, aJ, l, S, aK, T, d, U, x, aL, aM int32
	var V, aN, W, X, n, y, z, Y, Z, aO, aP, i, aQ, aR, aS, aa int32
	var ab, A, aT, B, o, ac, aU, ad, e, ae, C, aV, aW, af, aX, ag int32
	var ah, p, D, ai, aY, aZ, a0, E, a1, q, aj, F, ak, a2, f, al int32
	var G, a3, a4, am, a5, an, ao, r, H, ap, I, aq, ar, a6, a7, j int32
	var a8, a9, ba, as, at, J, bb, K, s, au, bc, av, g, aw, L, bd int32
	var be, ax, bf, ay, az, t, N, aA, bg, bh, aB, bi, O, u, bj, aC int32
	var h, aD, P, bk, bl, aE, bm, aF, aG, v, Q, c int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	_ = a1
	aH = m.G0
	b = aH - 80
	m.G0 = b
	k = l4 - l3
	R = k << 1
	if R < 31 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	aJ = 0
	bn = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	l = -1
	S = b + 48
	aK = m.G0
	T = 16
	d = aK - T
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	U = w + 8
	bp = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	x = w + T
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = Fn4148(m, d, aL+1)
	a = m.M
	if aM == l {
		y = l
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = aN
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X == 0 {
		y = l
		goto c
	}
	n = V + W*44
	*(*int32)(unsafe.Add(a, uint32(n))) = 45
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aJ
	bq = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = br
	y = 0
c:
	m.G0 = d + 16
	if y == -1 {
		c = l
		goto a
	}
	if l4 <= l3 {
		goto b
	}
	z = l3<<2 + l2 + 8
	Y = k
m:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i = Fn4236(m, aP, aO, 1)
	a = m.M
	if i != 0 {
		goto n
	}
	A = -1
o:
	if 0 <= A {
		goto p
	}
	c = -1
a:
	m.G0 = b + 80
	return c
d:
	c = 0
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	O = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	u = -1
	bj = m.G0
	aC = 16
	h = bj - aC
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	aD = O + 8
	bJ = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bJ
	P = O + aC
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	bl = Fn4148(m, h, bk+1)
	a = m.M
	if bl == u {
		Q = u
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = bm
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aG
	if aG == 0 {
		Q = u
		goto f
	}
	v = aE + aF*44
	*(*int32)(unsafe.Add(a, uint32(v))) = 45
	*(*int32)(unsafe.Add(a, uint32(v+4))) = k
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = bL
	Q = 0
f:
	m.G0 = h + 16
	if Q == -1 {
		c = u
		goto a
	}
	goto d
b:
	if 30 < R {
		goto d
	}
	goto e
l:
	if l4 <= l3 {
		goto e
	}
	I = l3<<2 + l2 + 8
	aq = k
q:
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	j = Fn4236(m, a7, a6, 1)
	a = m.M
	if j != 0 {
		goto r
	}
	J = -1
s:
	if 0 <= J {
		goto t
	}
	c = -1
	goto a
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	o = -1
	ac = b + 32
	aU = m.G0
	ad = 16
	e = aU - ad
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	ae = B + 8
	bu = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bu
	C = B + ad
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	aW = Fn4148(m, e, aV+1)
	a = m.M
	if aW == o {
		D = o
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aX
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah == 0 {
		D = o
		goto g
	}
	p = af + ag*44
	*(*int32)(unsafe.Add(a, uint32(p))) = 81
	*(*int32)(unsafe.Add(a, uint32(p+4))) = A
	bv = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = bw
	D = 0
g:
	m.G0 = e + 16
	if D == -1 {
		c = o
		goto a
	}
	ai = -1
	aY = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aZ = Fn4150(m, l0, aY)
	a = m.M
	if aZ == ai {
		c = ai
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	E = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	a1 = 0
	bx = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	q = -1
	aj = 1
	F = 16
	ak = b + F
	a2 = m.G0
	f = a2 - F
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	al = E + 8
	bz = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bz
	G = E + F
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	a4 = Fn4148(m, f, a3+aj)
	a = m.M
	if a4 == q {
		H = q
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = a5
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	if ao == 0 {
		H = q
		goto h
	}
	r = am + an*44
	*(*int32)(unsafe.Add(a, uint32(r))) = 97
	*(*int32)(unsafe.Add(a, uint32(r+4))) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = bB
	H = 0
h:
	m.G0 = f + 16
	if H == -1 {
		c = q
		goto a
	}
	ap = Y + -1
	if ap != 0 {
		z = z + 4
		Y = ap
		goto m
	}
	goto b
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+728)))
	aS = Fn4234(m, aR, i)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	A = aS
	goto o
t:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	K = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	s = -1
	au = b + 64
	bc = m.G0
	av = 16
	g = bc - av
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	aw = K + 8
	bE = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bE
	L = K + av
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	be = Fn4148(m, g, bd+1)
	a = m.M
	if be == s {
		N = s
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(K+12))) = bf
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	if az == 0 {
		N = s
		goto j
	}
	t = ax + ay*44
	*(*int32)(unsafe.Add(a, uint32(t))) = 81
	*(*int32)(unsafe.Add(a, uint32(t+4))) = J
	bF = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = bG
	N = 0
j:
	m.G0 = g + 16
	if N == -1 {
		c = s
		goto a
	}
	aA = -1
	bg = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	bh = Fn4150(m, l0, bg)
	a = m.M
	if bh == aA {
		c = aA
		goto a
	}
	aB = aq + -1
	if aB != 0 {
		I = I + 4
		aq = aB
		goto q
	}
	goto b
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+728)))
	ba = Fn4234(m, a9, j)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	J = ba
	goto s
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, q, r, s, t, g, E, ae, u, h, F, af, G, d, H int32
	var v, ag, ah, I, ai, J, K, i, w, j, L, aj, ak, al, N, am int32
	var an, ao, ap, x, k, O, y, P, aq, e, Q, z, ar, as, R, at int32
	var S, T, l, A, U, n, V, au, av, aw, W, ax, ay, az, X, aA int32
	var B, o, aB, Y, f, Z, C, aC, aD, aa, aE, ab, ac, p, D, c int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	ad = m.G0
	b = ad - 64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	t = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	g = l3 - l2
	E = g << 1
	if E < 31 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	h = -1
	F = b + 32
	af = m.G0
	G = 16
	d = af - G
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	H = u + 8
	aH = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	v = u + G
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = Fn4148(m, d, ag+1)
	a = m.M
	if ah == h {
		w = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ai
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	K = J + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	if K == 0 {
		w = h
		goto c
	}
	i = I + J*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 45
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	aI = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = aJ
	w = 0
c:
	m.G0 = d + 16
	if w == -1 {
		c = h
		goto a
	}
	if l3 <= l2 {
		goto b
	}
	j = l2<<2 + 8
	L = g
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+j)))
	al = Fn4150(m, l0, ak)
	a = m.M
	if al != -1 {
		goto j
	}
	c = -1
a:
	m.G0 = b + 64
	return c
d:
	c = 0
	goto a
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	o = -1
	aB = m.G0
	Y = 16
	f = aB - Y
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	Z = B + 8
	aR = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
	C = B + Y
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	aD = Fn4148(m, f, aC+1)
	a = m.M
	if aD == o {
		D = o
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aE
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac == 0 {
		D = o
		goto f
	}
	p = aa + ab*44
	*(*int32)(unsafe.Add(a, uint32(p))) = 45
	*(*int32)(unsafe.Add(a, uint32(p+4))) = g
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = aT
	D = 0
f:
	m.G0 = f + 16
	if D == -1 {
		c = o
		goto a
	}
	goto d
b:
	if 30 < E {
		goto d
	}
	goto e
h:
	if l3 <= l2 {
		goto e
	}
	n = l2<<2 + 8
	V = g
k:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+n)))
	aw = Fn4150(m, l0, av)
	a = m.M
	if aw != -1 {
		goto l
	}
	c = -1
	goto a
j:
	N = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+j)))
	ao = Fn4150(m, l0, an)
	a = m.M
	if ao == N {
		c = N
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	k = -1
	O = 1
	y = 16
	P = b + y
	aq = m.G0
	e = aq - y
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	Q = x + 8
	aM = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aM
	z = x + y
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	as = Fn4148(m, e, ar+O)
	a = m.M
	if as == k {
		A = k
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = at
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	if T == 0 {
		A = k
		goto g
	}
	l = R + S*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 97
	*(*int32)(unsafe.Add(a, uint32(l+4))) = O
	aN = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aO
	A = 0
g:
	m.G0 = e + 16
	if A == -1 {
		c = k
		goto a
	}
	U = L + -1
	if U != 0 {
		j = j + 4
		L = U
		goto i
	}
	goto b
l:
	W = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+n)))
	az = Fn4150(m, l0, ay)
	a = m.M
	if az == W {
		c = W
		goto a
	}
	X = V + -1
	if X != 0 {
		n = n + 4
		V = X
		goto k
	}
	goto b
	goto b
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var fU, b, fV, fW, cm, fX, I, fY, fZ, cn, f0, O, f1, f2, co, f3 int32
	var P, f4, f5, cp, f6, Q, R, f7, a1, W, cq, f8, cr, n, cs, a2 int32
	var f9, ga, ct, gb, cu, cv, X, a3, cw, gc, gd, ge, a4, Y, gf, gg int32
	var gh, gi, Z, cx, gj, cy, o, cz, a5, gk, gl, cA, gm, cB, cC, aa int32
	var a6, gn, ab, gp, f, cD, ac, cE, gq, cF, gr, a7, cG, cH, a8, cI int32
	var gs, gt, cJ, cK, ad, gu, S, cL, cM, a9, gv, J, cN, gw, ba, ae int32
	var cO, gx, cP, p, cQ, bb, gy, gz, cR, gA, cS, cT, af, bc, gB, bd int32
	var ag, cU, gC, cV, q, cW, be, gD, gE, cX, gF, cY, cZ, ah, bf, gG int32
	var bg, ai, c0, gH, c1, r, c2, bh, gI, gJ, c3, gK, c4, c5, aj, bi int32
	var c6, gL, T, c7, gM, c8, gN, c9, da, gO, ak, gP, g, db, al, dc int32
	var gQ, dd, gR, bj, de, df, bk, dg, gS, gT, dh, di, gU, gV, bl, am int32
	var dj, gW, dk, s, dl, bm, gX, gY, dm, gZ, dn, do, an, bn, dp, g0 int32
	var g1, dq, dr, bo, ds, g2, g3, g4, dt, bp, du, dv, dw, dx, dy, g5 int32
	var K, dz, dA, bq, ao, br, g6, h, g7, g8, g9, ha, dB, hb, hc, hd int32
	var he, hf, dC, hg, hh, hi, dD, hj, U, hk, hl, dE, hm, V, dF, hn int32
	var ho, hp, bs, ap, dG, hq, dH, t, dI, bt, hr, hs, dJ, ht, dK, dL int32
	var aq, bu, hu, ar, hv, i, dM, as, dN, hw, dO, hx, bv, dP, dQ, bw int32
	var dR, hy, hz, dS, hA, bx, at, dT, hB, dU, u, dV, by, hC, hD, dW int32
	var hE, dX, dY, au, bz, L, hF, d, hG, hH, dZ, hI, d0, hJ, hK, d1 int32
	var hL, hM, d2, hN, d3, bA, hO, bB, av, d4, hP, d5, v, d6, bC, hQ int32
	var hR, d7, hS, d8, d9, aw, bD, hT, bE, hU, ax, ea, hV, eb, w, ec int32
	var bF, hW, hX, ed, hY, ee, ef, ay, bG, hZ, az, h0, j, eg, aA, eh int32
	var h1, ei, h2, bH, ej, ek, bI, el, h3, h4, em, h5, bJ, h6, aB, en int32
	var h7, eo, x, ep, bK, h8, h9, eq, ia, er, es, aC, bL, ib, bM, ic int32
	var aD, et, id, eu, y, ev, bN, ie, ig, ew, ih, ex, ey, aE, bO, ez int32
	var ii, N, ij, e, ik, il, eA, im, eB, in, io, eC, ip, iq, eD, ir int32
	var eE, bP, is, bQ, aF, eF, it, eG, z, eH, bR, iu, iv, eI, iw, eJ int32
	var eK, aG, bS, ix, eL, iy, iz, iA, bT, aH, eM, iB, eN, A, eO, bU int32
	var iC, iD, eP, iE, eQ, eR, aI, bV, eS, iF, iG, bW, aJ, eT, iH, eU int32
	var B, eV, bX, iI, iJ, eW, iK, eX, eY, aK, bY, iL, eZ, iM, iN, iO int32
	var bZ, aL, e0, iP, e1, C, e2, b0, iQ, iR, e3, iS, e4, e5, aM, b1 int32
	var e6, iT, iU, b2, aN, e7, iV, e8, D, e9, b3, iW, iX, fa, iY, fb int32
	var fc, aO, b4, fd, fe, iZ, b5, aP, ff, i0, fg, E, fh, b6, i1, i2 int32
	var fi, i3, fj, fk, aQ, b7, fl, fm, i4, i5, i6, fn, i7, i8, i9, b8 int32
	var aR, fo, ja, fp, F, fq, b9, jb, jc, fr, jd, fs, ft, aS, ca, je int32
	var aT, jf, k, fu, aU, fv, jg, fw, jh, cb, fx, fy, cc, fz, ji, jj int32
	var fA, jk, cd, aV, ce, fB, jl, G, fC, cf, jm, jn, fD, jo, fE, fF int32
	var aW, cg, jp, fG, jq, jr, aX, js, l, fH, aY, fI, jt, fJ, ju, ch int32
	var fK, fL, ci, fM, jv, jw, fN, jx, cj, aZ, jy, fO, H, fP, ck, jz int32
	var jA, fQ, jB, fR, fS, a0, cl, fT, c int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int64
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int64
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	_, _ = gv, hU
	fU = m.G0
	b = fU - 464
	m.G0 = b
	fV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+28)))
	cm = fW + 20
	fX = *(*int32)(unsafe.Add(a, uint32(cm)))
	I = fX + 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = I
	if I == -1 {
		c = -1
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+28)))
	cn = fZ + 20
	f0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	O = f0 + 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = O
	if O == -1 {
		c = -1
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	co = f2 + 20
	f3 = *(*int32)(unsafe.Add(a, uint32(co)))
	P = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	if P == -1 {
		c = -1
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+28)))
	cp = f5 + 20
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	Q = f6 + 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = Q
	if Q == -1 {
		c = -1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2+l3<<2+8)))
	switch l8 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
c:
	ge = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ge+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(R+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	gg = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	gh = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	gi = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = gf
	jH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jI
	Z = -1
	cx = b + 400
	gj = m.G0
	cy = 16
	o = gj - cy
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	cz = a4 + 8
	jJ = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(o))) = jJ
	a5 = a4 + cy
	gk = *(*int32)(unsafe.Add(a, uint32(a5)))
	gl = Fn4148(m, o, gk+1)
	a = m.M
	if gl == Z {
		a6 = Z
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	gm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = gm
	cB = *(*int32)(unsafe.Add(a, uint32(a5)))
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC
	if cC == 0 {
		a6 = Z
		goto d
	}
	aa = cA + cB*44
	*(*int32)(unsafe.Add(a, uint32(aa))) = 14
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
	jK = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = jL
	a6 = 0
d:
	m.G0 = o + 16
	if a6 == -1 {
		c = Z
		goto a
	}
D:
	gn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ab = *(*int32)(unsafe.Add(a, uint32(gn+28)))
	gp = m.G0
	f = gp - 16
	m.G0 = f
	cD = ab + 28
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
	cE = ab + 24
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = gq
	cF = -1
	gr = Fn4148(m, f, I)
	a = m.M
	if gr == cF {
		cJ = cF
		goto E
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = a7
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cG
	if cG <= ac {
		goto F
	}
	cH = ac
	a8 = a7 + ac<<2
G:
	*(*int32)(unsafe.Add(a, uint32(a8))) = -111
	cI = cH + 1
	gs = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if cI < gs {
		cH = cI
		a8 = a8 + 4
		goto G
	}
F:
	gt = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int32)(unsafe.Add(a, uint32(a7+I<<2))) = gt
	cJ = 0
E:
	m.G0 = f + 16
	if cJ == -1 {
		c = -1
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jN
	cK = -1
	ad = b + 384
	gu = m.G0
	S = gu - 16
	m.G0 = S
	cL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cM = cL + 36
	a9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if a9 < 21 {
		goto H
	}
	jO = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(S))) = jP
	gv = Fn4243(m, l0, S, 16813400, 0)
	a = m.M
	cN = -1
I:
	m.G0 = S + 16
	if cN == -1 {
		c = cK
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(gw+28)))
	jS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jT
	ae = -1
	cO = b + 368
	gx = m.G0
	cP = 16
	p = gx - cP
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	cQ = ba + 8
	jU = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(p))) = jU
	bb = ba + cP
	gy = *(*int32)(unsafe.Add(a, uint32(bb)))
	gz = Fn4148(m, p, gy+1)
	a = m.M
	if gz == ae {
		bc = ae
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	gA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = gA
	cS = *(*int32)(unsafe.Add(a, uint32(bb)))
	cT = cS + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cT
	if cT == 0 {
		bc = ae
		goto e
	}
	af = cR + cS*44
	*(*int32)(unsafe.Add(a, uint32(af))) = 264
	*(*int32)(unsafe.Add(a, uint32(af+4))) = P
	jV = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	*(*int64)(unsafe.Add(a, uint32(af+16))) = jW
	bc = 0
e:
	m.G0 = p + 16
	if bc == -1 {
		c = ae
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bd = *(*int32)(unsafe.Add(a, uint32(gB+28)))
	jX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jY
	ag = -1
	cU = b + 352
	gC = m.G0
	cV = 16
	q = gC - cV
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	cW = bd + 8
	jZ = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(q))) = jZ
	be = bd + cV
	gD = *(*int32)(unsafe.Add(a, uint32(be)))
	gE = Fn4148(m, q, gD+1)
	a = m.M
	if gE == ag {
		bf = ag
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	gF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = gF
	cY = *(*int32)(unsafe.Add(a, uint32(be)))
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = cZ
	if cZ == 0 {
		bf = ag
		goto f
	}
	ah = cX + cY*44
	*(*int32)(unsafe.Add(a, uint32(ah))) = 15
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 0
	j0 = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(ah+8))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = j1
	bf = 0
f:
	m.G0 = q + 16
	if bf == -1 {
		c = ag
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bg = *(*int32)(unsafe.Add(a, uint32(gG+28)))
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j3
	ai = -1
	c0 = b + 336
	gH = m.G0
	c1 = 16
	r = gH - c1
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	c2 = bg + 8
	j4 = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(r))) = j4
	bh = bg + c1
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	gJ = Fn4148(m, r, gI+1)
	a = m.M
	if gJ == ai {
		bi = ai
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	gK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = gK
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = c5
	if c5 == 0 {
		bi = ai
		goto g
	}
	aj = c3 + c4*44
	*(*int32)(unsafe.Add(a, uint32(aj))) = 31
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
	j5 = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(aj+8))) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	*(*int64)(unsafe.Add(a, uint32(aj+16))) = j6
	bi = 0
g:
	m.G0 = r + 16
	if bi == -1 {
		c = ai
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j8
	c6 = b + 320
	gL = m.G0
	T = gL - 16
	m.G0 = T
	c7 = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= c7 {
		goto J
	}
	da = -1
K:
	m.G0 = T + 16
	if da == -1 {
		c = -1
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ak = *(*int32)(unsafe.Add(a, uint32(gO+28)))
	gP = m.G0
	g = gP - 16
	m.G0 = g
	db = ak + 28
	al = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	dc = ak + 24
	gQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	dd = -1
	gR = Fn4148(m, g, O)
	a = m.M
	if gR == dd {
		dh = dd
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bj
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(db))) = de
	if de <= al {
		goto M
	}
	df = al
	bk = bj + al<<2
N:
	*(*int32)(unsafe.Add(a, uint32(bk))) = -111
	dg = df + 1
	gS = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if dg < gS {
		df = dg
		bk = bk + 4
		goto N
	}
M:
	gT = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	*(*int32)(unsafe.Add(a, uint32(bj+O<<2))) = gT
	dh = 0
L:
	m.G0 = g + 16
	if dh == -1 {
		c = -1
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kc
	di = -1
	gU = Fn4161(m, l0, b+304, 1)
	a = m.M
	if gU == di {
		c = di
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(gV+28)))
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ke
	am = -1
	dj = b + 288
	gW = m.G0
	dk = 16
	s = gW - dk
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	dl = bl + 8
	kf = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(s))) = kf
	bm = bl + dk
	gX = *(*int32)(unsafe.Add(a, uint32(bm)))
	gY = Fn4148(m, s, gX+1)
	a = m.M
	if gY == am {
		bn = am
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	gZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = gZ
	dn = *(*int32)(unsafe.Add(a, uint32(bm)))
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = do
	if do == 0 {
		bn = am
		goto h
	}
	an = dm + dn*44
	*(*int32)(unsafe.Add(a, uint32(an))) = 262
	*(*int32)(unsafe.Add(a, uint32(an+4))) = 0
	kg = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(an+8))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	*(*int64)(unsafe.Add(a, uint32(an+16))) = kh
	bn = 0
h:
	m.G0 = s + 16
	if bn == -1 {
		c = am
		goto a
	}
	dp = -1
	g0 = *(*int32)(unsafe.Add(a, uint32(R)))
	g1 = Fn4150(m, l0, g0)
	a = m.M
	if g1 == dp {
		c = dp
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if dq == 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr < 1 {
		goto i
	}
	bo = 8
	ds = dr
O:
	g2 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2+bo)))
	g4 = Fn4197(m, l0, g3, Q, 0)
	a = m.M
	if g4 == -1 {
		c = -1
		goto a
	}
	dt = ds + -1
	if dt != 0 {
		bo = bo + 4
		ds = dt
		goto O
	}
	bp = 1
	du = l3 + bp
	dv = l4 + bp
	if l2 != 0 {
		dx = du
		dy = dv
		goto j
	}
	K = du
	dz = bp
	dA = 0
	bq = dv
P:
	if dA <= K {
		goto Q
	}
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kj
	ao = b + 272
	br = 0
	g6 = m.G0
	h = g6 - 32
	m.G0 = h
	g7 = *(*int32)(unsafe.Add(a, uint32(l2+K<<2+8)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+12)))
	if g8 == br {
		goto R
	}
	kk = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = kl
	g9 = Fn4228(m, l0, h+16, l2, K, bq, l5, l6, l7, br)
	a = m.M
	dB = g9
S:
	m.G0 = h + 32
	if dB == -1 {
		c = -1
		goto a
	}
Q:
	hb = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l5+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(l5+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(l5+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = he
	if dz != 0 {
		dC = 0
		goto T
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l2)))
	dC = hf
T:
	if K < dC {
		goto b
	}
	switch l7 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if hg != 25 {
		goto X
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh+28)))
	dD = hi + 20
	hj = *(*int32)(unsafe.Add(a, uint32(dD)))
	U = hj + 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = U
	if U == -1 {
		c = -1
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk+28)))
	dE = hl + 20
	hm = *(*int32)(unsafe.Add(a, uint32(dE)))
	V = hm + 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = V
	if V == -1 {
		c = -1
		goto a
	}
	dF = -1
	hn = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	ho = Fn4150(m, l0, hn)
	a = m.M
	if ho == dF {
		c = dF
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bs = *(*int32)(unsafe.Add(a, uint32(hp+28)))
	ko = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kp
	ap = -1
	dG = b + 128
	hq = m.G0
	dH = 16
	t = hq - dH
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	dI = bs + 8
	kq = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(t))) = kq
	bt = bs + dH
	hr = *(*int32)(unsafe.Add(a, uint32(bt)))
	hs = Fn4148(m, t, hr+1)
	a = m.M
	if hs == ap {
		bu = ap
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	ht = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = ht
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = dK + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dL
	if dL == 0 {
		bu = ap
		goto k
	}
	aq = dJ + dK*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 70
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 0
	kr = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = ks
	bu = 0
k:
	m.G0 = t + 16
	if bu == -1 {
		c = ap
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = *(*int32)(unsafe.Add(a, uint32(hu+28)))
	hv = m.G0
	i = hv - 16
	m.G0 = i
	dM = ar + 28
	as = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = as
	dN = ar + 24
	hw = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hw
	dO = -1
	hx = Fn4148(m, i, U)
	a = m.M
	if hx == dO {
		dS = dO
		goto Y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bv
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dP
	if dP <= as {
		goto Z
	}
	dQ = as
	bw = bv + as<<2
aa:
	*(*int32)(unsafe.Add(a, uint32(bw))) = -111
	dR = dQ + 1
	hy = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if dR < hy {
		dQ = dR
		bw = bw + 4
		goto aa
	}
Z:
	hz = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	*(*int32)(unsafe.Add(a, uint32(bv+U<<2))) = hz
	dS = 0
Y:
	m.G0 = i + 16
	if dS == -1 {
		c = -1
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bx = *(*int32)(unsafe.Add(a, uint32(hA+28)))
	kt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ku
	at = -1
	dT = b + 112
	hB = m.G0
	dU = 16
	u = hB - dU
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	dV = bx + 8
	kv = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(u))) = kv
	by = bx + dU
	hC = *(*int32)(unsafe.Add(a, uint32(by)))
	hD = Fn4148(m, u, hC+1)
	a = m.M
	if hD == at {
		bz = at
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	hE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(bx+12))) = hE
	dX = *(*int32)(unsafe.Add(a, uint32(by)))
	dY = dX + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = dY
	if dY == 0 {
		bz = at
		goto l
	}
	au = dW + dX*44
	*(*int32)(unsafe.Add(a, uint32(au))) = 68
	*(*int32)(unsafe.Add(a, uint32(au+4))) = V
	kw = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(au+8))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	*(*int64)(unsafe.Add(a, uint32(au+16))) = kx
	bz = 0
l:
	m.G0 = u + 16
	if bz == -1 {
		c = at
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kz
	L = b + 96
	hF = m.G0
	d = hF - 48
	m.G0 = d
	hG = Fn4266(m, l0)
	a = m.M
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG+52))))
	dZ = 3
	if hH&dZ != dZ {
		goto ab
	}
	hI = Fn4261(m, l0)
	a = m.M
	kA = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = kB
	d0 = -1
	hJ = Fn5004(m, hI, 51, 4, d+32)
	a = m.M
	if hJ == d0 {
		bA = d0
		goto m
	}
ab:
	hK = Fn4261(m, l0)
	a = m.M
	kC = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kD
	d1 = -1
	hL = Fn5004(m, hK, 119, 0, d+16)
	a = m.M
	if hL == d1 {
		bA = d1
		goto m
	}
	hM = Fn4261(m, l0)
	a = m.M
	kE = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d))) = kF
	d2 = -1
	hN = Fn5004(m, hM, 128, 1, d)
	a = m.M
	if hN == d2 {
		goto ac
	}
	d3 = 0
ad:
	bA = d3
m:
	m.G0 = d + 48
	if bA == -1 {
		c = -1
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bB = *(*int32)(unsafe.Add(a, uint32(hO+28)))
	kG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kH
	av = -1
	d4 = b + 80
	hP = m.G0
	d5 = 16
	v = hP - d5
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	d6 = bB + 8
	kI = *(*int64)(unsafe.Add(a, uint32(d6)))
	*(*int64)(unsafe.Add(a, uint32(v))) = kI
	bC = bB + d5
	hQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	hR = Fn4148(m, v, hQ+1)
	a = m.M
	if hR == av {
		bD = av
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	hS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(bB+12))) = hS
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	d9 = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = d9
	if d9 == 0 {
		bD = av
		goto n
	}
	aw = d7 + d8*44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 29
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = 0
	kJ = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = kK
	bD = 0
n:
	m.G0 = v + 16
	if bD == -1 {
		c = av
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bE = *(*int32)(unsafe.Add(a, uint32(hT+28)))
	hU = 0
	kL = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kL
	kM = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kM
	ax = -1
	ea = b + 64
	hV = m.G0
	eb = 16
	w = hV - eb
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	ec = bE + 8
	kN = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(w))) = kN
	bF = bE + eb
	hW = *(*int32)(unsafe.Add(a, uint32(bF)))
	hX = Fn4148(m, w, hW+1)
	a = m.M
	if hX == ax {
		bG = ax
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	hY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(bE+12))) = hY
	ee = *(*int32)(unsafe.Add(a, uint32(bF)))
	ef = ee + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ef
	if ef == 0 {
		bG = ax
		goto o
	}
	ay = ed + ee*44
	*(*int32)(unsafe.Add(a, uint32(ay))) = 257
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = U
	kO = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(ay+8))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	*(*int64)(unsafe.Add(a, uint32(ay+16))) = kP
	bG = 0
o:
	m.G0 = w + 16
	if bG == -1 {
		c = ax
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	az = *(*int32)(unsafe.Add(a, uint32(hZ+28)))
	h0 = m.G0
	j = h0 - 16
	m.G0 = j
	eg = az + 28
	aA = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aA
	eh = az + 24
	h1 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	ei = -1
	h2 = Fn4148(m, j, V)
	a = m.M
	if h2 == ei {
		em = ei
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bH
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ej
	if ej <= aA {
		goto af
	}
	ek = aA
	bI = bH + aA<<2
ag:
	*(*int32)(unsafe.Add(a, uint32(bI))) = -111
	el = ek + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if el < h3 {
		ek = el
		bI = bI + 4
		goto ag
	}
af:
	h4 = *(*int32)(unsafe.Add(a, uint32(az+16)))
	*(*int32)(unsafe.Add(a, uint32(bH+V<<2))) = h4
	em = 0
ae:
	m.G0 = j + 16
	if em == -1 {
		c = -1
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h5+28)))
	h6 = 0
	kQ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kQ
	kR = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kR
	aB = -1
	en = b + 48
	h7 = m.G0
	eo = 16
	x = h7 - eo
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	ep = bJ + 8
	kS = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(x))) = kS
	bK = bJ + eo
	h8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	h9 = Fn4148(m, x, h8+1)
	a = m.M
	if h9 == aB {
		bL = aB
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	ia = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ+12))) = ia
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	es = er + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = es
	if es == 0 {
		bL = aB
		goto p
	}
	aC = eq + er*44
	*(*int32)(unsafe.Add(a, uint32(aC))) = 9
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = h6
	kT = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(aC+8))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(en)+8))
	*(*int64)(unsafe.Add(a, uint32(aC+16))) = kU
	bL = 0
p:
	m.G0 = x + 16
	if bL == -1 {
		c = aB
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bM = *(*int32)(unsafe.Add(a, uint32(ib+28)))
	ic = 0
	kV = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kV
	kW = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kW
	aD = -1
	et = b + 32
	id = m.G0
	eu = 16
	y = id - eu
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	ev = bM + 8
	kX = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(y))) = kX
	bN = bM + eu
	ie = *(*int32)(unsafe.Add(a, uint32(bN)))
	ig = Fn4148(m, y, ie+1)
	a = m.M
	if ig == aD {
		bO = aD
		goto q
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	ih = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(bM+12))) = ih
	ex = *(*int32)(unsafe.Add(a, uint32(bN)))
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ey
	if ey == 0 {
		bO = aD
		goto q
	}
	aE = ew + ex*44
	*(*int32)(unsafe.Add(a, uint32(aE))) = 28
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = ic
	kY = *(*int64)(unsafe.Add(a, uint32(et)))
	*(*int64)(unsafe.Add(a, uint32(aE+8))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(et)+8))
	*(*int64)(unsafe.Add(a, uint32(aE+16))) = kZ
	bO = 0
q:
	m.G0 = y + 16
	if bO != -1 {
		goto b
	}
	c = aD
a:
	m.G0 = b + 464
	return c
C:
	if l3 != 0 {
		goto ah
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f7+28)))
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jD
	W = -1
	cq = b + 416
	f8 = m.G0
	cr = 16
	n = f8 - cr
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	cs = a1 + 8
	jE = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(n))) = jE
	a2 = a1 + cr
	f9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	ga = Fn4148(m, n, f9+1)
	a = m.M
	if ga == W {
		a3 = W
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	gb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = gb
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cv
	if cv == 0 {
		a3 = W
		goto r
	}
	X = ct + cu*44
	*(*int32)(unsafe.Add(a, uint32(X))) = 83
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
	jF = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(X+8))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(X+16))) = jG
	a3 = 0
r:
	m.G0 = n + 16
	if a3 != -1 {
		goto c
	}
	c = W
	goto a
ah:
	cw = -1
	gc = *(*int32)(unsafe.Add(a, uint32(R+4)))
	gd = Fn4150(m, l0, gc)
	a = m.M
	if gd == cw {
		c = cw
		goto a
	}
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(cM))) = a9 + 1
	J = cL + a9<<5
	*(*int32)(unsafe.Add(a, uint32(J+52))) = I
	*(*int32)(unsafe.Add(a, uint32(J+48))) = 12
	jQ = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(J+56))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(J+64))) = jR
	*(*int32)(unsafe.Add(a, uint32(J+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(J+72))) = cK
	cN = 0
	goto I
J:
	gM = Fn4261(m, l0)
	a = m.M
	j9 = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ka
	c8 = -1
	gN = Fn5004(m, gM, 81, c7, T)
	a = m.M
	if gN == c8 {
		goto ai
	}
	c9 = 0
aj:
	da = c9
	goto K
ai:
	c9 = c8
	goto aj
j:
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = dx
	dz = 0
	dA = g5
	bq = dy
	goto P
i:
	dw = 1
	dx = l3 + dw
	dy = l4 + dw
	goto j
R:
	km = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(h))) = kn
	ha = Fn4229(m, l0, h, l2, K, bq, l5, l6, l7, br)
	a = m.M
	dB = ha
	goto S
b:
	je = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(je+28)))
	jf = m.G0
	k = jf - 16
	m.G0 = k
	fu = aT + 28
	aU = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
	fv = aT + 24
	jg = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(k))) = jg
	fw = -1
	jh = Fn4148(m, k, Q)
	a = m.M
	if jh == fw {
		fA = fw
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cb
	fx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fx
	if fx <= aU {
		goto al
	}
	fy = aU
	cc = cb + aU<<2
am:
	*(*int32)(unsafe.Add(a, uint32(cc))) = -111
	fz = fy + 1
	ji = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if fz < ji {
		fy = fz
		cc = cc + 4
		goto am
	}
al:
	jj = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	*(*int32)(unsafe.Add(a, uint32(cb+Q<<2))) = jj
	fA = 0
ak:
	m.G0 = k + 16
	if fA == -1 {
		c = -1
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cd = *(*int32)(unsafe.Add(a, uint32(jk+28)))
	lH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lI
	aV = -1
	ce = 16
	fB = b + ce
	jl = m.G0
	G = jl - ce
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 429496729644
	fC = cd + 8
	lJ = *(*int64)(unsafe.Add(a, uint32(fC)))
	*(*int64)(unsafe.Add(a, uint32(G))) = lJ
	cf = cd + ce
	jm = *(*int32)(unsafe.Add(a, uint32(cf)))
	jn = Fn4148(m, G, jm+1)
	a = m.M
	if jn == aV {
		cg = aV
		goto s
	}
	fD = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	jo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(cd+12))) = jo
	fE = *(*int32)(unsafe.Add(a, uint32(cf)))
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fF
	if fF == 0 {
		cg = aV
		goto s
	}
	aW = fD + fE*44
	*(*int32)(unsafe.Add(a, uint32(aW))) = 257
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = I
	lK = *(*int64)(unsafe.Add(a, uint32(fB)))
	*(*int64)(unsafe.Add(a, uint32(aW+8))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(fB)+8))
	*(*int64)(unsafe.Add(a, uint32(aW+16))) = lL
	cg = 0
s:
	m.G0 = G + 16
	if cg == -1 {
		c = aV
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fG = jp + 36
	jq = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = jq + -1
	jr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aX = *(*int32)(unsafe.Add(a, uint32(jr+28)))
	js = m.G0
	l = js - 16
	m.G0 = l
	fH = aX + 28
	aY = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aY
	fI = aX + 24
	jt = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = jt
	fJ = -1
	ju = Fn4148(m, l, P)
	a = m.M
	if ju == fJ {
		fN = fJ
		goto an
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = ch
	fK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fK
	if fK <= aY {
		goto ao
	}
	fL = aY
	ci = ch + aY<<2
ap:
	*(*int32)(unsafe.Add(a, uint32(ci))) = -111
	fM = fL + 1
	jv = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if fM < jv {
		fL = fM
		ci = ci + 4
		goto ap
	}
ao:
	jw = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	*(*int32)(unsafe.Add(a, uint32(ch+P<<2))) = jw
	fN = 0
an:
	m.G0 = l + 16
	if fN == -1 {
		c = -1
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cj = *(*int32)(unsafe.Add(a, uint32(jx+28)))
	lM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lN
	aZ = -1
	jy = m.G0
	fO = 16
	H = jy - fO
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	fP = cj + 8
	lO = *(*int64)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(H))) = lO
	ck = cj + fO
	jz = *(*int32)(unsafe.Add(a, uint32(ck)))
	jA = Fn4148(m, H, jz+1)
	a = m.M
	if jA == aZ {
		cl = aZ
		goto t
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	jB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(cj+12))) = jB
	fR = *(*int32)(unsafe.Add(a, uint32(ck)))
	fS = fR + 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fS
	if fS == 0 {
		cl = aZ
		goto t
	}
	a0 = fQ + fR*44
	*(*int32)(unsafe.Add(a, uint32(a0))) = 66
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = O
	lP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(a0+8))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(a0+16))) = lQ
	cl = 0
t:
	m.G0 = H + 16
	if cl == -1 {
		goto aq
	}
	fT = 0
ar:
	c = fT
	goto a
W:
	fd = Fn4150(m, l0, l5)
	a = m.M
	if l6 != 0 {
		goto as
	}
	fe = -1
	if fd == fe {
		c = fe
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(iZ+28)))
	lx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ly
	aP = -1
	ff = b + 240
	i0 = m.G0
	fg = 16
	E = i0 - fg
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	fh = b5 + 8
	lz = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(E))) = lz
	b6 = b5 + fg
	i1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	i2 = Fn4148(m, E, i1+1)
	a = m.M
	if i2 == aP {
		b7 = aP
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	i3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b5+12))) = i3
	fj = *(*int32)(unsafe.Add(a, uint32(b6)))
	fk = fj + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fk
	if fk == 0 {
		b7 = aP
		goto u
	}
	aQ = fi + fj*44
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 65
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = l4 + 2
	lA = *(*int64)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(aQ+8))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(ff)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ+16))) = lB
	b7 = 0
u:
	m.G0 = E + 16
	if b7 != -1 {
		goto b
	}
	c = aP
	goto a
V:
	iL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if iL != 25 {
		goto at
	}
	eZ = -1
	iM = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	iN = Fn4150(m, l0, iM)
	a = m.M
	if iN == eZ {
		c = eZ
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bZ = *(*int32)(unsafe.Add(a, uint32(iO+28)))
	ln = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lo
	aL = -1
	e0 = b + 208
	iP = m.G0
	e1 = 16
	C = iP - e1
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	e2 = bZ + 8
	lp = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(C))) = lp
	b0 = bZ + e1
	iQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	iR = Fn4148(m, C, iQ+1)
	a = m.M
	if iR == aL {
		b1 = aL
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	iS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = iS
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = e5
	if e5 == 0 {
		b1 = aL
		goto v
	}
	aM = e3 + e4*44
	*(*int32)(unsafe.Add(a, uint32(aM))) = 108
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = l4 + 2
	lq = *(*int64)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(aM+8))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(e0)+8))
	*(*int64)(unsafe.Add(a, uint32(aM+16))) = lr
	b1 = 0
v:
	m.G0 = C + 16
	if b1 != -1 {
		goto b
	}
	c = aL
	goto a
U:
	ix = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ix != 25 {
		goto au
	}
	eL = -1
	iy = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	iz = Fn4150(m, l0, iy)
	a = m.M
	if iz == eL {
		c = eL
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bT = *(*int32)(unsafe.Add(a, uint32(iA+28)))
	ld = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = le
	aH = -1
	eM = b + 176
	iB = m.G0
	eN = 16
	A = iB - eN
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	eO = bT + 8
	lf = *(*int64)(unsafe.Add(a, uint32(eO)))
	*(*int64)(unsafe.Add(a, uint32(A))) = lf
	bU = bT + eN
	iC = *(*int32)(unsafe.Add(a, uint32(bU)))
	iD = Fn4148(m, A, iC+1)
	a = m.M
	if iD == aH {
		bV = aH
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	iE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bT+12))) = iE
	eQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eR
	if eR == 0 {
		bV = aH
		goto w
	}
	aI = eP + eQ*44
	*(*int32)(unsafe.Add(a, uint32(aI))) = 78
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = l4 + 2
	lg = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(aI+8))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	*(*int64)(unsafe.Add(a, uint32(aI+16))) = lh
	bV = 0
w:
	m.G0 = A + 16
	if bV != -1 {
		goto b
	}
	c = aH
	goto a
X:
	ez = -1
	ii = Fn4150(m, l0, l5)
	a = m.M
	if ii == ez {
		c = ez
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k1
	N = b + 160
	ij = m.G0
	e = ij - 48
	m.G0 = e
	ik = Fn4266(m, l0)
	a = m.M
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik+52))))
	eA = 3
	if il&eA != eA {
		goto av
	}
	im = Fn4261(m, l0)
	a = m.M
	k2 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k3
	eB = -1
	in = Fn5004(m, im, 51, 4, e+32)
	a = m.M
	if in == eB {
		bP = eB
		goto x
	}
av:
	io = Fn4261(m, l0)
	a = m.M
	k4 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k5
	eC = -1
	ip = Fn5004(m, io, 119, 0, e+16)
	a = m.M
	if ip == eC {
		bP = eC
		goto x
	}
	iq = Fn4261(m, l0)
	a = m.M
	k6 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e))) = k7
	eD = -1
	ir = Fn5004(m, iq, 128, 1, e)
	a = m.M
	if ir == eD {
		goto aw
	}
	eE = 0
ax:
	bP = eE
x:
	m.G0 = e + 48
	if bP == -1 {
		c = -1
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bQ = *(*int32)(unsafe.Add(a, uint32(is+28)))
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k9
	aF = -1
	eF = b + 144
	it = m.G0
	eG = 16
	z = it - eG
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	eH = bQ + 8
	la = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(z))) = la
	bR = bQ + eG
	iu = *(*int32)(unsafe.Add(a, uint32(bR)))
	iv = Fn4148(m, z, iu+1)
	a = m.M
	if iv == aF {
		bS = aF
		goto y
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	iw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(bQ+12))) = iw
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK
	if eK == 0 {
		bS = aF
		goto y
	}
	aG = eI + eJ*44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 29
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = 0
	lb = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(aG+8))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = lc
	bS = 0
y:
	m.G0 = z + 16
	if bS != -1 {
		goto b
	}
	c = aF
	goto a
ac:
	d3 = d2
	goto ad
aw:
	eE = eD
	goto ax
au:
	eS = -1
	iF = Fn4150(m, l0, l5)
	a = m.M
	if iF == eS {
		c = eS
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bW = *(*int32)(unsafe.Add(a, uint32(iG+28)))
	li = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lj
	aJ = -1
	eT = b + 192
	iH = m.G0
	eU = 16
	B = iH - eU
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	eV = bW + 8
	lk = *(*int64)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(B))) = lk
	bX = bW + eU
	iI = *(*int32)(unsafe.Add(a, uint32(bX)))
	iJ = Fn4148(m, B, iI+1)
	a = m.M
	if iJ == aJ {
		bY = aJ
		goto z
	}
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	iK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(bW+12))) = iK
	eX = *(*int32)(unsafe.Add(a, uint32(bX)))
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eY
	if eY == 0 {
		bY = aJ
		goto z
	}
	aK = eW + eX*44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 77
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = l4 + 2
	ll = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(aK+8))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = lm
	bY = 0
z:
	m.G0 = B + 16
	if bY != -1 {
		goto b
	}
	c = aJ
	goto a
at:
	e6 = -1
	iT = Fn4150(m, l0, l5)
	a = m.M
	if iT == e6 {
		c = e6
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b2 = *(*int32)(unsafe.Add(a, uint32(iU+28)))
	ls = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lt
	aN = -1
	e7 = b + 224
	iV = m.G0
	e8 = 16
	D = iV - e8
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	e9 = b2 + 8
	lu = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(D))) = lu
	b3 = b2 + e8
	iW = *(*int32)(unsafe.Add(a, uint32(b3)))
	iX = Fn4148(m, D, iW+1)
	a = m.M
	if iX == aN {
		b4 = aN
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	iY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b2+12))) = iY
	fb = *(*int32)(unsafe.Add(a, uint32(b3)))
	fc = fb + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fc
	if fc == 0 {
		b4 = aN
		goto A
	}
	aO = fa + fb*44
	*(*int32)(unsafe.Add(a, uint32(aO))) = 106
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = l4 + 2
	lv = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(aO+8))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(e7)+8))
	*(*int64)(unsafe.Add(a, uint32(aO+16))) = lw
	b4 = 0
A:
	m.G0 = D + 16
	if b4 != -1 {
		goto b
	}
	c = aN
	goto a
as:
	fl = -1
	if fd == fl {
		c = fl
		goto a
	}
	fm = -1
	i4 = Fn4150(m, l0, l6)
	a = m.M
	if i4 == fm {
		c = fm
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l6+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(l5+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = i6
	fn = 28
	i7 = *(*int32)(unsafe.Add(a, uint32(l6+fn)))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i9+fn)))
	lC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lD
	aR = -1
	fo = b + 256
	ja = m.G0
	fp = 16
	F = ja - fp
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	fq = b8 + 8
	lE = *(*int64)(unsafe.Add(a, uint32(fq)))
	*(*int64)(unsafe.Add(a, uint32(F))) = lE
	b9 = b8 + fp
	jb = *(*int32)(unsafe.Add(a, uint32(b9)))
	jc = Fn4148(m, F, jb+1)
	a = m.M
	if jc == aR {
		ca = aR
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	jd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b8+12))) = jd
	fs = *(*int32)(unsafe.Add(a, uint32(b9)))
	ft = fs + 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ft
	if ft == 0 {
		ca = aR
		goto B
	}
	aS = fr + fs*44
	*(*int32)(unsafe.Add(a, uint32(aS))) = 97
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = l4 + 2
	lF = *(*int64)(unsafe.Add(a, uint32(fo)))
	*(*int64)(unsafe.Add(a, uint32(aS+8))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	*(*int64)(unsafe.Add(a, uint32(aS+16))) = lG
	ca = 0
B:
	m.G0 = F + 16
	if ca == -1 {
		c = aR
		goto a
	}
	goto b
aq:
	fT = aZ
	goto ar
}
func Fn4229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var fb, b, fc, fd, bY, fe, J, ff, fg, bZ, fh, K, fi, fj, b0, fk int32
	var L, b1, F, fl, aN, P, b2, fm, b3, l, b4, aO, fn, fo, b5, fp int32
	var b6, b7, Q, aP, aQ, fq, aR, fr, b8, fs, b9, ft, ca, fu, fv, aS int32
	var R, fw, fx, fy, fz, S, cb, fA, cc, n, cd, aT, fB, fC, ce, fD int32
	var cf, cg, T, aU, ch, fE, U, fF, g, ci, V, cj, fG, ck, fH, aV int32
	var cl, cm, aW, cn, fI, fJ, co, fK, aX, W, fL, fM, fN, fO, X, cp int32
	var fP, cq, o, cr, aY, fQ, fR, cs, fS, ct, cu, Y, aZ, f, cv, cw int32
	var cx, fT, fU, cy, cz, a0, cA, fV, fW, fX, cB, cC, cD, cE, fY, G int32
	var cF, cG, fZ, f0, f1, f2, cH, cI, f3, f4, f5, f6, f7, cJ, f8, f9 int32
	var ga, cK, gb, N, gc, gd, cL, ge, O, cM, gf, gg, gh, a1, Z, cN int32
	var gi, cO, p, cP, a2, gj, gk, cQ, gl, cR, cS, aa, a3, gm, ab, gn int32
	var h, cT, ac, cU, gp, cV, gq, a4, cW, cX, a5, cY, gr, gs, cZ, gt int32
	var a6, ad, c0, gu, c1, q, c2, a7, gv, gw, c3, gx, c4, c5, ae, a8 int32
	var H, gy, d, gz, gA, c6, gB, c7, gC, gD, c8, gE, gF, c9, gG, da int32
	var a9, gH, ba, af, db, gI, dc, r, dd, bb, gJ, gK, de, gL, df, dg int32
	var ag, bc, gM, bd, gN, ah, dh, gO, di, s, dj, be, gP, gQ, dk, gR int32
	var dl, dm, ai, bf, gS, aj, gT, i, dn, ak, do, gU, dp, gV, bg, dq int32
	var dr, bh, ds, gW, gX, dt, gY, bi, gZ, al, du, g0, dv, t, dw, bj int32
	var g1, g2, dx, g3, dy, dz, am, bk, g4, bl, g5, an, dA, g6, dB, u int32
	var dC, bm, g7, g8, dD, g9, dE, dF, ao, bn, dG, ha, I, hb, e, hc int32
	var hd, dH, he, dI, hf, hg, dJ, hh, hi, dK, hj, dL, bo, hk, bp, ap int32
	var dM, hl, dN, v, dO, bq, hm, hn, dP, ho, dQ, dR, aq, br, hp, dS int32
	var hq, hr, hs, bs, ar, dT, dU, ht, dV, w, dW, bt, hu, hv, dX, hw int32
	var dY, dZ, as, bu, d0, hx, hy, bv, at, d1, d2, hz, d3, x, d4, bw int32
	var hA, hB, d5, hC, d6, d7, au, bx, hD, d8, hE, hF, hG, by, av, d9 int32
	var ea, hH, eb, y, ec, bz, hI, hJ, ed, hK, ee, ef, aw, bA, eg, hL int32
	var hM, bB, ax, eh, ei, hN, ej, z, ek, bC, hO, hP, el, hQ, em, en int32
	var ay, bD, eo, ep, hR, bE, az, eq, er, hS, es, A, et, bF, hT, hU int32
	var eu, hV, ev, ew, aA, bG, ex, ey, hW, hX, hY, ez, hZ, h0, h1, bH int32
	var aB, eA, eB, h2, eC, B, eD, bI, h3, h4, eE, h5, eF, eG, aC, bJ int32
	var h6, aD, h7, j, eH, aE, eI, h8, eJ, h9, bK, eK, eL, bL, eM, ia int32
	var ib, eN, ic, bM, aF, eO, id, eP, C, eQ, bN, ie, ig, eR, ih, eS int32
	var eT, aG, bO, ii, aH, ij, k, eU, aI, eV, ik, eW, il, bP, eX, eY int32
	var bQ, eZ, im, in, e0, io, bR, ip, aJ, bS, e1, iq, D, e2, bT, ir int32
	var is, e3, it, e4, e5, aK, bU, iu, bV, iv, aL, iw, e6, E, e7, bW int32
	var ix, iy, e8, iz, e9, fa, aM, bX, c int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int64
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq int64
	_ = gN
	fb = m.G0
	b = fb - 400
	m.G0 = b
	fc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+28)))
	bY = fd + 20
	fe = *(*int32)(unsafe.Add(a, uint32(bY)))
	J = fe + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	if J == -1 {
		c = -1
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	bZ = fg + 20
	fh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	K = fh + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = K
	if K == -1 {
		c = -1
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+28)))
	b0 = fj + 20
	fk = *(*int32)(unsafe.Add(a, uint32(b0)))
	L = fk + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = L
	if L == -1 {
		c = -1
		goto a
	}
	b1 = l2 + 8
	F = *(*int32)(unsafe.Add(a, uint32(b1+l3<<2)))
	switch l8 {
	case 0:
		goto B
	default:
	case 2:
		ch = l4
		goto C
	}
d:
	fv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aS = *(*int32)(unsafe.Add(a, uint32(fv+28)))
	R = *(*int32)(unsafe.Add(a, uint32(F+4)))
	fw = *(*int32)(unsafe.Add(a, uint32(R+24)))
	fx = *(*int32)(unsafe.Add(a, uint32(R+32)))
	fy = *(*int32)(unsafe.Add(a, uint32(R+20)))
	fz = *(*int32)(unsafe.Add(a, uint32(R+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fw
	iF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iG
	S = -1
	cb = b + 336
	fA = m.G0
	cc = 16
	n = fA - cc
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	cd = aS + 8
	iH = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(n))) = iH
	aT = aS + cc
	fB = *(*int32)(unsafe.Add(a, uint32(aT)))
	fC = Fn4148(m, n, fB+1)
	a = m.M
	if fC == S {
		aU = S
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	fD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = fD
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cg
	if cg == 0 {
		aU = S
		goto e
	}
	T = ce + cf*44
	*(*int32)(unsafe.Add(a, uint32(T))) = 70
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(T+16))) = iJ
	aU = 0
e:
	m.G0 = n + 16
	if aU == -1 {
		c = S
		goto a
	}
	ch = l4 + 1
C:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	U = *(*int32)(unsafe.Add(a, uint32(fE+28)))
	fF = m.G0
	g = fF - 16
	m.G0 = g
	ci = U + 28
	V = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	cj = U + 24
	fG = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fG
	ck = -1
	fH = Fn4148(m, g, J)
	a = m.M
	if fH == ck {
		co = ck
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aV
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cl
	if cl <= V {
		goto E
	}
	cm = V
	aW = aV + V<<2
F:
	*(*int32)(unsafe.Add(a, uint32(aW))) = -111
	cn = cm + 1
	fI = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if cn < fI {
		cm = cn
		aW = aW + 4
		goto F
	}
E:
	fJ = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(aV+J<<2))) = fJ
	co = 0
D:
	m.G0 = g + 16
	if co == -1 {
		c = -1
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aX = *(*int32)(unsafe.Add(a, uint32(fK+28)))
	W = *(*int32)(unsafe.Add(a, uint32(F+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(W+24)))
	fM = *(*int32)(unsafe.Add(a, uint32(W+32)))
	fN = *(*int32)(unsafe.Add(a, uint32(W+20)))
	fO = *(*int32)(unsafe.Add(a, uint32(W+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fL
	iK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iL
	X = -1
	cp = b + 320
	fP = m.G0
	cq = 16
	o = fP - cq
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	cr = aX + 8
	iM = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(o))) = iM
	aY = aX + cq
	fQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	fR = Fn4148(m, o, fQ+1)
	a = m.M
	if fR == X {
		aZ = X
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	fS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = fS
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cu
	if cu == 0 {
		aZ = X
		goto f
	}
	Y = cs + ct*44
	*(*int32)(unsafe.Add(a, uint32(Y))) = 68
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = L
	iN = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = iO
	aZ = 0
f:
	m.G0 = o + 16
	if aZ == -1 {
		c = X
		goto a
	}
	f = ch + 1
	cv = J
	cw = 0
G:
	cx = -1
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	fU = Fn4150(m, l0, fT)
	a = m.M
	if fU == cx {
		c = cx
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if cy == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz < 1 {
		goto g
	}
	a0 = 8
	cA = cz
H:
	fV = *(*int32)(unsafe.Add(a, uint32(F+8)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+a0)))
	fX = Fn4197(m, l0, fW, K, 0)
	a = m.M
	if fX == -1 {
		c = -1
		goto a
	}
	cB = cA + -1
	if cB != 0 {
		a0 = a0 + 4
		cA = cB
		goto H
	}
	cC = 1
	cD = l3 + cC
	if l2 != 0 {
		cE = cD
		goto h
	}
	G = cD
	cF = cC
	cG = 0
I:
	if cG <= G {
		goto J
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b1+G<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+12)))
	if f0 == 0 {
		goto K
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iQ
	f1 = Fn4228(m, l0, b+304, l2, G, f, l5, l6, l7, 0)
	a = m.M
	cH = f1
L:
	cI = -1
	if cH == cI {
		c = cI
		goto a
	}
J:
	f3 = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l5+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l5+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l5+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f6
	if cF != 0 {
		cJ = 0
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cJ = f7
M:
	if G < cJ {
		goto b
	}
	switch l7 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f8 != 25 {
		goto Q
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+28)))
	cK = ga + 20
	gb = *(*int32)(unsafe.Add(a, uint32(cK)))
	N = gb + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = N
	if N == -1 {
		c = -1
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+28)))
	cL = gd + 20
	ge = *(*int32)(unsafe.Add(a, uint32(cL)))
	O = ge + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = O
	if O == -1 {
		c = -1
		goto a
	}
	cM = -1
	gf = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	gg = Fn4150(m, l0, gf)
	a = m.M
	if gg == cM {
		c = cM
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(gh+28)))
	iT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iU
	Z = -1
	cN = b + 144
	gi = m.G0
	cO = 16
	p = gi - cO
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	cP = a1 + 8
	iV = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(p))) = iV
	a2 = a1 + cO
	gj = *(*int32)(unsafe.Add(a, uint32(a2)))
	gk = Fn4148(m, p, gj+1)
	a = m.M
	if gk == Z {
		a3 = Z
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	gl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = gl
	cR = *(*int32)(unsafe.Add(a, uint32(a2)))
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cS
	if cS == 0 {
		a3 = Z
		goto i
	}
	aa = cQ + cR*44
	*(*int32)(unsafe.Add(a, uint32(aa))) = 70
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
	iW = *(*int64)(unsafe.Add(a, uint32(cN)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = iX
	a3 = 0
i:
	m.G0 = p + 16
	if a3 == -1 {
		c = Z
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ab = *(*int32)(unsafe.Add(a, uint32(gm+28)))
	gn = m.G0
	h = gn - 16
	m.G0 = h
	cT = ab + 28
	ac = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	cU = ab + 24
	gp = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gp
	cV = -1
	gq = Fn4148(m, h, N)
	a = m.M
	if gq == cV {
		cZ = cV
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a4
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cW
	if cW <= ac {
		goto S
	}
	cX = ac
	a5 = a4 + ac<<2
T:
	*(*int32)(unsafe.Add(a, uint32(a5))) = -111
	cY = cX + 1
	gr = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if cY < gr {
		cX = cY
		a5 = a5 + 4
		goto T
	}
S:
	gs = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int32)(unsafe.Add(a, uint32(a4+N<<2))) = gs
	cZ = 0
R:
	m.G0 = h + 16
	if cZ == -1 {
		c = -1
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a6 = *(*int32)(unsafe.Add(a, uint32(gt+28)))
	iY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iZ
	ad = -1
	c0 = b + 128
	gu = m.G0
	c1 = 16
	q = gu - c1
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	c2 = a6 + 8
	i0 = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(q))) = i0
	a7 = a6 + c1
	gv = *(*int32)(unsafe.Add(a, uint32(a7)))
	gw = Fn4148(m, q, gv+1)
	a = m.M
	if gw == ad {
		a8 = ad
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	gx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = gx
	c4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = c5
	if c5 == 0 {
		a8 = ad
		goto j
	}
	ae = c3 + c4*44
	*(*int32)(unsafe.Add(a, uint32(ae))) = 68
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = O
	i1 = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(ae+8))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = i2
	a8 = 0
j:
	m.G0 = q + 16
	if a8 == -1 {
		c = ad
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i4
	H = b + 112
	gy = m.G0
	d = gy - 48
	m.G0 = d
	gz = Fn4266(m, l0)
	a = m.M
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+52))))
	c6 = 3
	if gA&c6 != c6 {
		goto U
	}
	gB = Fn4261(m, l0)
	a = m.M
	i5 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i6
	c7 = -1
	gC = Fn5004(m, gB, 51, 4, d+32)
	a = m.M
	if gC == c7 {
		a9 = c7
		goto k
	}
U:
	gD = Fn4261(m, l0)
	a = m.M
	i7 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i8
	c8 = -1
	gE = Fn5004(m, gD, 119, 0, d+16)
	a = m.M
	if gE == c8 {
		a9 = c8
		goto k
	}
	gF = Fn4261(m, l0)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ja
	c9 = -1
	gG = Fn5004(m, gF, 128, 1, d)
	a = m.M
	if gG == c9 {
		goto V
	}
	da = 0
W:
	a9 = da
k:
	m.G0 = d + 48
	if a9 == -1 {
		c = -1
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(gH+28)))
	jb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jc
	af = -1
	db = b + 96
	gI = m.G0
	dc = 16
	r = gI - dc
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	dd = ba + 8
	jd = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(r))) = jd
	bb = ba + dc
	gJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	gK = Fn4148(m, r, gJ+1)
	a = m.M
	if gK == af {
		bc = af
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	gL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = gL
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dg
	if dg == 0 {
		bc = af
		goto l
	}
	ag = de + df*44
	*(*int32)(unsafe.Add(a, uint32(ag))) = 29
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = 0
	je = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ag+8))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(db)+8))
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = jf
	bc = 0
l:
	m.G0 = r + 16
	if bc == -1 {
		c = af
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bd = *(*int32)(unsafe.Add(a, uint32(gM+28)))
	gN = 0
	jg = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jg
	jh = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jh
	ah = -1
	dh = b + 80
	gO = m.G0
	di = 16
	s = gO - di
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	dj = bd + 8
	ji = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(s))) = ji
	be = bd + di
	gP = *(*int32)(unsafe.Add(a, uint32(be)))
	gQ = Fn4148(m, s, gP+1)
	a = m.M
	if gQ == ah {
		bf = ah
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	gR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = gR
	dl = *(*int32)(unsafe.Add(a, uint32(be)))
	dm = dl + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = dm
	if dm == 0 {
		bf = ah
		goto m
	}
	ai = dk + dl*44
	*(*int32)(unsafe.Add(a, uint32(ai))) = 257
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = N
	jj = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(ai+8))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	*(*int64)(unsafe.Add(a, uint32(ai+16))) = jk
	bf = 0
m:
	m.G0 = s + 16
	if bf == -1 {
		c = ah
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aj = *(*int32)(unsafe.Add(a, uint32(gS+28)))
	gT = m.G0
	i = gT - 16
	m.G0 = i
	dn = aj + 28
	ak = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	do = aj + 24
	gU = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	dp = -1
	gV = Fn4148(m, i, O)
	a = m.M
	if gV == dp {
		dt = dp
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bg
	dq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dq
	if dq <= ak {
		goto Y
	}
	dr = ak
	bh = bg + ak<<2
Z:
	*(*int32)(unsafe.Add(a, uint32(bh))) = -111
	ds = dr + 1
	gW = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if ds < gW {
		dr = ds
		bh = bh + 4
		goto Z
	}
Y:
	gX = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	*(*int32)(unsafe.Add(a, uint32(bg+O<<2))) = gX
	dt = 0
X:
	m.G0 = i + 16
	if dt == -1 {
		c = -1
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bi = *(*int32)(unsafe.Add(a, uint32(gY+28)))
	gZ = 0
	jl = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jl
	jm = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jm
	al = -1
	du = b + 64
	g0 = m.G0
	dv = 16
	t = g0 - dv
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	dw = bi + 8
	jn = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(t))) = jn
	bj = bi + dv
	g1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	g2 = Fn4148(m, t, g1+1)
	a = m.M
	if g2 == al {
		bk = al
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = g3
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	dz = dy + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dz
	if dz == 0 {
		bk = al
		goto n
	}
	am = dx + dy*44
	*(*int32)(unsafe.Add(a, uint32(am))) = 9
	*(*int32)(unsafe.Add(a, uint32(am+4))) = gZ
	jo = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(am+8))) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(du)+8))
	*(*int64)(unsafe.Add(a, uint32(am+16))) = jp
	bk = 0
n:
	m.G0 = t + 16
	if bk == -1 {
		c = al
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(g4+28)))
	g5 = 0
	jq = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jq
	jr = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jr
	an = -1
	dA = b + 48
	g6 = m.G0
	dB = 16
	u = g6 - dB
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	dC = bl + 8
	js = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(u))) = js
	bm = bl + dB
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	g8 = Fn4148(m, u, g7+1)
	a = m.M
	if g8 == an {
		bn = an
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	g9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = g9
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	dF = dE + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dF
	if dF == 0 {
		bn = an
		goto o
	}
	ao = dD + dE*44
	*(*int32)(unsafe.Add(a, uint32(ao))) = 28
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = g5
	jt = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(ao+8))) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(dA)+8))
	*(*int64)(unsafe.Add(a, uint32(ao+16))) = ju
	bn = 0
o:
	m.G0 = u + 16
	if bn != -1 {
		goto b
	}
	c = an
a:
	m.G0 = b + 400
	return c
B:
	if l3 != 0 {
		goto aa
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aN = *(*int32)(unsafe.Add(a, uint32(fl+28)))
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iB
	P = -1
	b2 = b + 352
	fm = m.G0
	b3 = 16
	l = fm - b3
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	b4 = aN + 8
	iC = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(l))) = iC
	aO = aN + b3
	fn = *(*int32)(unsafe.Add(a, uint32(aO)))
	fo = Fn4148(m, l, fn+1)
	a = m.M
	if fo == P {
		aP = P
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = fp
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b7 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = b7
	if b7 == 0 {
		aP = P
		goto p
	}
	Q = b5 + b6*44
	*(*int32)(unsafe.Add(a, uint32(Q))) = 83
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 0
	iD = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(Q+8))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	*(*int64)(unsafe.Add(a, uint32(Q+16))) = iE
	aP = 0
p:
	m.G0 = l + 16
	if aP != -1 {
		goto d
	}
	c = P
	goto a
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1 < uint32(fq+-27) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if aR == 0 {
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fr != 1 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(b8)))
	if fs == 25 {
		goto c
	}
	b9 = -1
	ft = Fn4150(m, l0, b8)
	a = m.M
	if ft != b9 {
		goto ab
	}
	c = -1
	goto a
c:
	ca = -1
	fu = Fn4150(m, l0, aQ)
	a = m.M
	if fu == ca {
		c = ca
		goto a
	}
	goto d
ab:
	f = l4
	cv = b9
	cw = 1
	goto G
h:
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = cE
	cF = 0
	cG = fY
	goto I
g:
	cE = l3 + 1
	goto h
K:
	iR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iS
	f2 = Fn4229(m, l0, b+288, l2, G, f, l5, l6, l7, 0)
	a = m.M
	cH = f2
	goto L
b:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aD = *(*int32)(unsafe.Add(a, uint32(h6+28)))
	h7 = m.G0
	j = h7 - 16
	m.G0 = j
	eH = aD + 28
	aE = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	eI = aD + 24
	h8 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h8
	eJ = -1
	h9 = Fn4148(m, j, K)
	a = m.M
	if h9 == eJ {
		eN = eJ
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bK
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eK
	if eK <= aE {
		goto ad
	}
	eL = aE
	bL = bK + aE<<2
ae:
	*(*int32)(unsafe.Add(a, uint32(bL))) = -111
	eM = eL + 1
	ia = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if eM < ia {
		eL = eM
		bL = bL + 4
		goto ae
	}
ad:
	ib = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	*(*int32)(unsafe.Add(a, uint32(bK+K<<2))) = ib
	eN = 0
ac:
	m.G0 = j + 16
	if eN == -1 {
		c = -1
		goto a
	}
	if cw != 0 {
		goto af
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bM = *(*int32)(unsafe.Add(a, uint32(ic+28)))
	kc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kd
	aF = -1
	eO = b + 32
	id = m.G0
	eP = 16
	C = id - eP
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	eQ = bM + 8
	ke = *(*int64)(unsafe.Add(a, uint32(eQ)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ke
	bN = bM + eP
	ie = *(*int32)(unsafe.Add(a, uint32(bN)))
	ig = Fn4148(m, C, ie+1)
	a = m.M
	if ig == aF {
		bO = aF
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	ih = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(bM+12))) = ih
	eS = *(*int32)(unsafe.Add(a, uint32(bN)))
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eT
	if eT == 0 {
		bO = aF
		goto q
	}
	aG = eR + eS*44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 257
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = cv
	kf = *(*int64)(unsafe.Add(a, uint32(eO)))
	*(*int64)(unsafe.Add(a, uint32(aG+8))) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(eO)+8))
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = kg
	bO = 0
q:
	m.G0 = C + 16
	if bO == -1 {
		c = aF
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aH = *(*int32)(unsafe.Add(a, uint32(ii+28)))
	ij = m.G0
	k = ij - 16
	m.G0 = k
	eU = aH + 28
	aI = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aI
	eV = aH + 24
	ik = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ik
	eW = -1
	il = Fn4148(m, k, L)
	a = m.M
	if il == eW {
		e0 = eW
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bP
	eX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eX
	if eX <= aI {
		goto ah
	}
	eY = aI
	bQ = bP + aI<<2
ai:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = -111
	eZ = eY + 1
	im = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if eZ < im {
		eY = eZ
		bQ = bQ + 4
		goto ai
	}
ah:
	in = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	*(*int32)(unsafe.Add(a, uint32(bP+L<<2))) = in
	e0 = 0
ag:
	m.G0 = k + 16
	if e0 == -1 {
		c = -1
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bR = *(*int32)(unsafe.Add(a, uint32(io+28)))
	ip = 0
	kh = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ki
	aJ = -1
	bS = 16
	e1 = b + bS
	iq = m.G0
	D = iq - bS
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	e2 = bR + 8
	kj = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(D))) = kj
	bT = bR + bS
	ir = *(*int32)(unsafe.Add(a, uint32(bT)))
	is = Fn4148(m, D, ir+1)
	a = m.M
	if is == aJ {
		bU = aJ
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	it = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = it
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = e5
	if e5 == 0 {
		bU = aJ
		goto r
	}
	aK = e3 + e4*44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 9
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = ip
	kk = *(*int64)(unsafe.Add(a, uint32(e1)))
	*(*int64)(unsafe.Add(a, uint32(aK+8))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(e1)+8))
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = kl
	bU = 0
r:
	m.G0 = D + 16
	if bU == -1 {
		c = aJ
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bV = *(*int32)(unsafe.Add(a, uint32(iu+28)))
	iv = 0
	km = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = km
	kn = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b))) = kn
	aL = -1
	iw = m.G0
	e6 = 16
	E = iw - e6
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	e7 = bV + 8
	ko = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ko
	bW = bV + e6
	ix = *(*int32)(unsafe.Add(a, uint32(bW)))
	iy = Fn4148(m, E, ix+1)
	a = m.M
	if iy == aL {
		bX = aL
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	iz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(bV+12))) = iz
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fa
	if fa == 0 {
		bX = aL
		goto s
	}
	aM = e8 + e9*44
	*(*int32)(unsafe.Add(a, uint32(aM))) = 28
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = iv
	kp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aM+8))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(aM+16))) = kq
	bX = 0
s:
	m.G0 = E + 16
	if bX == -1 {
		c = aL
		goto a
	}
af:
	c = 0
	goto a
P:
	eo = Fn4150(m, l0, l5)
	a = m.M
	if l6 != 0 {
		goto aj
	}
	ep = -1
	if eo == ep {
		c = ep
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bE = *(*int32)(unsafe.Add(a, uint32(hR+28)))
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j3
	az = -1
	eq = 1
	er = b + 256
	hS = m.G0
	es = 16
	A = hS - es
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	et = bE + 8
	j4 = *(*int64)(unsafe.Add(a, uint32(et)))
	*(*int64)(unsafe.Add(a, uint32(A))) = j4
	bF = bE + es
	hT = *(*int32)(unsafe.Add(a, uint32(bF)))
	hU = Fn4148(m, A, hT+eq)
	a = m.M
	if hU == az {
		bG = az
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	hV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bE+12))) = hV
	ev = *(*int32)(unsafe.Add(a, uint32(bF)))
	ew = ev + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ew
	if ew == 0 {
		bG = az
		goto t
	}
	aA = eu + ev*44
	*(*int32)(unsafe.Add(a, uint32(aA))) = 65
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = f + eq
	j5 = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(aA+8))) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(er)+8))
	*(*int64)(unsafe.Add(a, uint32(aA+16))) = j6
	bG = 0
t:
	m.G0 = A + 16
	if bG != -1 {
		goto b
	}
	c = az
	goto a
O:
	hD = *(*int32)(unsafe.Add(a, uint32(l5)))
	if hD != 25 {
		goto ak
	}
	d8 = -1
	hE = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	hF = Fn4150(m, l0, hE)
	a = m.M
	if hF == d8 {
		c = d8
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	by = *(*int32)(unsafe.Add(a, uint32(hG+28)))
	jS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jT
	av = -1
	d9 = 1
	ea = b + 224
	hH = m.G0
	eb = 16
	y = hH - eb
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	ec = by + 8
	jU = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(y))) = jU
	bz = by + eb
	hI = *(*int32)(unsafe.Add(a, uint32(bz)))
	hJ = Fn4148(m, y, hI+d9)
	a = m.M
	if hJ == av {
		bA = av
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	hK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(by+12))) = hK
	ee = *(*int32)(unsafe.Add(a, uint32(bz)))
	ef = ee + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ef
	if ef == 0 {
		bA = av
		goto u
	}
	aw = ed + ee*44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 108
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = f + d9
	jV = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = jW
	bA = 0
u:
	m.G0 = y + 16
	if bA != -1 {
		goto b
	}
	c = av
	goto a
N:
	hp = *(*int32)(unsafe.Add(a, uint32(l5)))
	if hp != 25 {
		goto al
	}
	dS = -1
	hq = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	hr = Fn4150(m, l0, hq)
	a = m.M
	if hr == dS {
		c = dS
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bs = *(*int32)(unsafe.Add(a, uint32(hs+28)))
	jI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jJ
	ar = -1
	dT = 1
	dU = b + 192
	ht = m.G0
	dV = 16
	w = ht - dV
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	dW = bs + 8
	jK = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(w))) = jK
	bt = bs + dV
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	hv = Fn4148(m, w, hu+dT)
	a = m.M
	if hv == ar {
		bu = ar
		goto v
	}
	dX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = hw
	dY = *(*int32)(unsafe.Add(a, uint32(bt)))
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dZ
	if dZ == 0 {
		bu = ar
		goto v
	}
	as = dX + dY*44
	*(*int32)(unsafe.Add(a, uint32(as))) = 78
	*(*int32)(unsafe.Add(a, uint32(as+4))) = f + dT
	jL = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(as+8))) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(dU)+8))
	*(*int64)(unsafe.Add(a, uint32(as+16))) = jM
	bu = 0
v:
	m.G0 = w + 16
	if bu != -1 {
		goto b
	}
	c = ar
	goto a
Q:
	dG = -1
	ha = Fn4150(m, l0, l5)
	a = m.M
	if ha == dG {
		c = dG
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jw
	I = b + 176
	hb = m.G0
	e = hb - 48
	m.G0 = e
	hc = Fn4266(m, l0)
	a = m.M
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+52))))
	dH = 3
	if hd&dH != dH {
		goto am
	}
	he = Fn4261(m, l0)
	a = m.M
	jx = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = jy
	dI = -1
	hf = Fn5004(m, he, 51, 4, e+32)
	a = m.M
	if hf == dI {
		bo = dI
		goto w
	}
am:
	hg = Fn4261(m, l0)
	a = m.M
	jz = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = jA
	dJ = -1
	hh = Fn5004(m, hg, 119, 0, e+16)
	a = m.M
	if hh == dJ {
		bo = dJ
		goto w
	}
	hi = Fn4261(m, l0)
	a = m.M
	jB = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e))) = jC
	dK = -1
	hj = Fn5004(m, hi, 128, 1, e)
	a = m.M
	if hj == dK {
		goto an
	}
	dL = 0
ao:
	bo = dL
w:
	m.G0 = e + 48
	if bo == -1 {
		c = -1
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = *(*int32)(unsafe.Add(a, uint32(hk+28)))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jE
	ap = -1
	dM = b + 160
	hl = m.G0
	dN = 16
	v = hl - dN
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	dO = bp + 8
	jF = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(v))) = jF
	bq = bp + dN
	hm = *(*int32)(unsafe.Add(a, uint32(bq)))
	hn = Fn4148(m, v, hm+1)
	a = m.M
	if hn == ap {
		br = ap
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	ho = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = ho
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	dR = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dR
	if dR == 0 {
		br = ap
		goto x
	}
	aq = dP + dQ*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 29
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 0
	jG = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(dM)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = jH
	br = 0
x:
	m.G0 = v + 16
	if br != -1 {
		goto b
	}
	c = ap
	goto a
V:
	da = c9
	goto W
an:
	dL = dK
	goto ao
al:
	d0 = -1
	hx = Fn4150(m, l0, l5)
	a = m.M
	if hx == d0 {
		c = d0
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(hy+28)))
	jN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jO
	at = -1
	d1 = 1
	d2 = b + 208
	hz = m.G0
	d3 = 16
	x = hz - d3
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	d4 = bv + 8
	jP = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(x))) = jP
	bw = bv + d3
	hA = *(*int32)(unsafe.Add(a, uint32(bw)))
	hB = Fn4148(m, x, hA+d1)
	a = m.M
	if hB == at {
		bx = at
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	hC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+12))) = hC
	d6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	d7 = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = d7
	if d7 == 0 {
		bx = at
		goto y
	}
	au = d5 + d6*44
	*(*int32)(unsafe.Add(a, uint32(au))) = 77
	*(*int32)(unsafe.Add(a, uint32(au+4))) = f + d1
	jQ = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(au+8))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(d2)+8))
	*(*int64)(unsafe.Add(a, uint32(au+16))) = jR
	bx = 0
y:
	m.G0 = x + 16
	if bx != -1 {
		goto b
	}
	c = at
	goto a
ak:
	eg = -1
	hL = Fn4150(m, l0, l5)
	a = m.M
	if hL == eg {
		c = eg
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bB = *(*int32)(unsafe.Add(a, uint32(hM+28)))
	jX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jY
	ax = -1
	eh = 1
	ei = b + 240
	hN = m.G0
	ej = 16
	z = hN - ej
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	ek = bB + 8
	jZ = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(z))) = jZ
	bC = bB + ej
	hO = *(*int32)(unsafe.Add(a, uint32(bC)))
	hP = Fn4148(m, z, hO+eh)
	a = m.M
	if hP == ax {
		bD = ax
		goto z
	}
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	hQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(bB+12))) = hQ
	em = *(*int32)(unsafe.Add(a, uint32(bC)))
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = en
	if en == 0 {
		bD = ax
		goto z
	}
	ay = el + em*44
	*(*int32)(unsafe.Add(a, uint32(ay))) = 106
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = f + eh
	j0 = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(ay+8))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(ei)+8))
	*(*int64)(unsafe.Add(a, uint32(ay+16))) = j1
	bD = 0
z:
	m.G0 = z + 16
	if bD != -1 {
		goto b
	}
	c = ax
	goto a
aj:
	ex = -1
	if eo == ex {
		c = ex
		goto a
	}
	ey = -1
	hW = Fn4150(m, l0, l6)
	a = m.M
	if hW == ey {
		c = ey
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l6+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(l5+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hY
	ez = 28
	hZ = *(*int32)(unsafe.Add(a, uint32(l6+ez)))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = *(*int32)(unsafe.Add(a, uint32(h1+ez)))
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j8
	aB = -1
	eA = 1
	eB = b + 272
	h2 = m.G0
	eC = 16
	B = h2 - eC
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	eD = bH + 8
	j9 = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(B))) = j9
	bI = bH + eC
	h3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	h4 = Fn4148(m, B, h3+eA)
	a = m.M
	if h4 == aB {
		bJ = aB
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(bH+12))) = h5
	eF = *(*int32)(unsafe.Add(a, uint32(bI)))
	eG = eF + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG
	if eG == 0 {
		bJ = aB
		goto A
	}
	aC = eE + eF*44
	*(*int32)(unsafe.Add(a, uint32(aC))) = 97
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = f + eA
	ka = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aC+8))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(eB)+8))
	*(*int64)(unsafe.Add(a, uint32(aC+16))) = kb
	bJ = 0
A:
	m.G0 = B + 16
	if bJ == -1 {
		c = aB
		goto a
	}
	goto b
	goto b
}
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c int32
	var i, j, k, l int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2+l3<<2+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if f == 0 {
		k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = l
		h = Fn4229(m, l0, b, l2, l3, l4, l5, l6, l7, l8)
		a = m.M
		c = h
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
		g = Fn4228(m, l0, b+16, l2, l3, l4, l5, l6, l7, l8)
		a = m.M
		c = g
	}
	m.G0 = b + 32
	return c
}
func Fn5735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cp, b, cq, cr, cs, aA, w, ct, cu, cv, aB, aC, cw, cx, aD, aE int32
	var cy, aF, i, cz, cA, aG, cB, cC, aH, aI, j, L, cD, aJ, aK, aL int32
	var aM, aN, cE, ab, ac, aO, cF, N, aP, aQ, O, aR, aS, P, cG, ad int32
	var aT, aU, ae, aV, Q, R, aW, aX, o, aY, cH, aZ, x, af, a0, a1 int32
	var p, a2, a3, ag, a4, a5, a6, ah, S, a7, ai, y, z, A, B, C int32
	var a8, a9, cI, cJ, cK, c, ba, bb, cL, cM, cN, D, aj, cO, e, cP int32
	var bc, bd, cQ, cR, be, bf, bg, cS, cT, ak, E, bh, bi, bj, bk, cU int32
	var q, bl, cV, cW, r, cX, al, f, F, bm, bn, bo, T, bp, bq, br int32
	var bs, am, bt, bu, k, an, bv, bw, bx, by, ao, ap, U, bz, bA, bB int32
	var bC, bD, cY, s, bE, cZ, c0, t, c1, aq, g, G, bF, bG, bH, V int32
	var bI, bJ, bK, bL, ar, bM, bN, l, as, bO, bP, bQ, c2, H, at, c3 int32
	var bR, c4, bS, bT, c5, c6, bU, c7, bV, c8, bW, c9, bX, W, bY, bZ int32
	var X, Y, b0, b1, Z, da, I, au, b2, db, dc, dd, de, df, dg, av int32
	var J, b3, b4, b5, b6, b7, b8, b9, ca, dh, u, cb, di, dj, v, dk int32
	var aw, h, K, cc, cd, ce, aa, cf, cg, ch, ci, ax, cj, ck, n, ay int32
	var cl, cm, az, cn, co, d int32
	_, _ = cr, cv
	cp = m.G0
	b = cp - 48
	m.G0 = b
	if l0 != 0 {
		goto M
	}
	d = 0
a:
	m.G0 = b + 48
	return d
M:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cq != 19851308 {
		cr = 0
		cs = m.G0
		aA = 16
		w = cs - aA
		m.G0 = w
		*(*int32)(unsafe.Add(a, uint32(w))) = 16938136
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = 787
		ct = *(*int32)(unsafe.Add(a, _consts[0]))
		cu = *(*int32)(unsafe.Add(a, _consts[2]))
		cv = Fn4459(m, ct, cu, 16855515, w)
		a = m.M
		m.G0 = w + aA
		d = -1
		goto a
	}
	aB = -1
	aC = b + 36
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(cx+3840)))
	if aD != 0 {
		goto N
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE
	aF = aE
O:
	if aF < 0 {
		d = aB
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i != 0 {
		goto P
	}
	o = 1000
h:
	aY = Fn4469(m)
	a = m.M
	if l2 != 0 {
		goto Q
	}
	if aY != 0 {
		p = -1
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cH, 16878815)
	a = m.M
	a2 = -1
R:
	if a2 < 0 {
		d = aB
		goto a
	}
	a3 = l0
	ag = -1
S:
	a4 = ag + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if a5 != 0 {
		a3 = a5
		ag = a4
		goto S
	}
	if ag+2 <= o {
		a7 = l0
		goto n
	}
	a6 = l0
	ah = a4
T:
	S = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if S == 0 {
		goto U
	}
	if uint32(o) < uint32(ah) {
		a6 = S
		ah = ah + -1
		goto T
	}
U:
	if S != 0 {
		a7 = S
		goto n
	}
	d = 0
	goto a
N:
	cy = Fn2030(m, aD, 16792686, aC)
	a = m.M
	aF = cy
	goto O
P:
	cz = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+87))))
	if cA&1 == 0 {
		Q = i
		R = 1000
		goto o
	}
	aG = b + 44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	if i != 0 {
		goto V
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	P = -1
p:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < cG {
		ae = 2147483647
		goto q
	}
	if 0 < P {
		ae = P
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	if aU != 0 {
		goto r
	}
	Fn2323(m, ad)
	a = m.M
r:
	d = 0
	goto a
o:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		o = R
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX
	if aX != 0 {
		o = R
		goto h
	}
	Fn2323(m, Q)
	a = m.M
	o = R
	goto h
V:
	cB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+84)))
	aH = cC & 16777216
	if aH != 0 {
		j = i
		goto s
	}
	aI = Fn509(m, i)
	a = m.M
	if aI != 0 {
		j = aI
		goto s
	}
	P = -1
	goto p
s:
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(L) {
		goto W
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	O = cD * (1 - L&3)
i:
	if aH != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	P = O
	goto p
W:
	aJ = 3
	aK = int32(uint32(L) >> (uint(aJ) % 32))
	aL = L & aJ
	aM = 1 - aL
	aN = aK<<2 + j
	cE = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	ab = cE
	ac = aN + 4
	aO = aK + -1
X:
	if 4 <= uint32(ab) {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	N = cF | ab<<30
	aP = aO + -1
	if 0 < aP {
		ab = N
		ac = ac + -4
		aO = aP
		goto X
	}
	if N < 0 {
		goto Y
	}
	O = N * aM
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aM
	O = -1
	goto i
Y:
	if uint32(aL) < 2 {
		goto k
	}
	aQ = -2147483648
	if N == aQ {
		O = aQ
		goto i
	}
	goto k
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV == 0 {
		o = ae
		goto h
	}
	Q = aV
	R = ae
	goto o
f:
	a2 = p
	goto R
Q:
	aZ = -1
	if aY != 0 {
		p = aZ
		goto f
	}
	x = Fn3310(m, l1)
	a = m.M
	if x == 0 {
		p = aZ
		goto f
	}
	af = Fn1423(m, x, l2, 1)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		p = af
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		p = af
		goto f
	}
	Fn2323(m, x)
	a = m.M
	p = af
	goto f
n:
	ai = 0
	y = a7
	z = ai
	A = ai
	B = -1
	C = ai
Z:
	a8 = 12
	a9 = y + a8
	cI = *(*int32)(unsafe.Add(a, uint32(a9)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+a8)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	c = cK & -2
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if bb != -1 {
		E = bb
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a9)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	D = cN & -2
	aj = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cO = m.G0
	e = cO - 32
	m.G0 = e
	if -1 < aj {
		goto ac
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D+44)))
	ak = cP
t:
	m.G0 = e + 32
	E = ak
ab:
	if C == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if bh != C {
		goto g
	}
	if B == -1 {
		goto g
	}
	if E != B {
		goto g
	}
	if A == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if bi == A {
		goto ad
	}
g:
	if z < 4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + -3
	if z == 4 {
		goto af
	}
	bj = 17035511
ag:
	bk = b + 32
	cU = m.G0
	q = cU - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bk
	bl = q + 12
	Fn3245(m, bl)
	a = m.M
	cV = Fn3325(m, bl, bj, bk)
	a = m.M
	if -1 < cV {
		goto ah
	}
	Fn3249(m, q+12)
	a = m.M
	r = 0
ai:
	m.G0 = q + 48
	if r == 0 {
		goto u
	}
	if l2 != 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, cX, 16902401)
	a = m.M
	an = -1
v:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto w
	}
	Fn2323(m, r)
	a = m.M
w:
	if an < 0 {
		goto u
	}
ae:
	bx = *(*int32)(unsafe.Add(a, uint32(c+84)))
	by = *(*int32)(unsafe.Add(a, uint32(c+80)))
	ap = bx
	U = by
	bz = 1
	bA = bx
	bB = E
	bC = by
ak:
	if ap == 0 {
		goto b
	}
	if U == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	bD = b + 16
	cY = m.G0
	s = cY - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bD
	bE = s + 12
	Fn3245(m, bE)
	a = m.M
	cZ = Fn3325(m, bE, 17035631, bD)
	a = m.M
	if -1 < cZ {
		goto al
	}
	Fn3249(m, s+12)
	a = m.M
	t = 0
am:
	m.G0 = s + 48
	if t == 0 {
		goto b
	}
	if l2 != 0 {
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, c1, 16902401)
	a = m.M
	as = -1
x:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto y
	}
	Fn2323(m, t)
	a = m.M
y:
	if as < 0 {
		goto b
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	c2 = Fn5734(m, l2, U, E, 4, b+44, b+40)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c2 != 0 {
		goto ao
	}
	if H != 0 {
		Y = bQ
		goto ap
	}
ao:
	at = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(c3+88)))
	if bR == at {
		bS = at
		goto aq
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = c4
aq:
	if bS == 0 {
		X = at
		goto z
	}
	bT = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[17]))
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(c6+88)))
	if bU == bT {
		bV = bT
		goto ar
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	bV = c7
ar:
	c8 = Fn4470(m, bV, c5)
	a = m.M
	if c8 != 0 {
		X = -1
		goto z
	}
	bW = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = c9 + 88
	W = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW
	if W == bW {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto l
	}
	Fn2323(m, W)
	a = m.M
l:
	X = 0
z:
	if H == 0 {
		Z = X
		goto m
	}
	Y = X
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		Z = Y
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		Z = Y
		goto m
	}
	Fn2323(m, H)
	a = m.M
	Z = Y
m:
	if Z < 0 {
		goto b
	}
	da = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	au = I + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b2&16 == da {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = db & -17
	Fn4587(m, I)
	a = m.M
as:
	if b2&8 == 0 {
		goto A
	}
	dc = Fn4669(m, I)
	a = m.M
	if 0 <= dc {
		goto A
	}
	av = -1
B:
	if av < 0 {
		goto b
	}
	J = bz
	b3 = bA
	b4 = bB
	b5 = bC
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto C
	}
	Fn2323(m, c)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if b8 != 0 {
		y = b8
		z = J
		A = b3
		B = b4
		C = b5
		goto Z
	}
	b9 = 0
	if J < 4 {
		d = b9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + -3
	if J == 4 {
		goto au
	}
	ca = 17035511
av:
	dh = m.G0
	u = dh - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	cb = u + 12
	Fn3245(m, cb)
	a = m.M
	di = Fn3325(m, cb, ca, b)
	a = m.M
	if -1 < di {
		goto aw
	}
	Fn3249(m, u+12)
	a = m.M
	v = 0
ax:
	m.G0 = u + 48
	if v == 0 {
		goto ay
	}
	if l2 != 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, dk, 16902401)
	a = m.M
	ay = -1
D:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto E
	}
	Fn2323(m, v)
	a = m.M
E:
	if -1 < ay {
		d = b9
		goto a
	}
ay:
	d = -1
	goto a
b:
	az = -1
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		d = az
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		d = az
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = az
	goto a
u:
	if c != 0 {
		goto b
	}
	d = -1
	goto a
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(D+112)))
	if bc == 0 {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc+68)))
	if bd != 0 {
		cQ = Fn4947(m, D, bd, int32(uint32(aj)>>1))
		a = m.M
		ak = cQ
		goto t
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	cR = *(*int32)(unsafe.Add(a, uint32(D+44)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cR
	be = *(*int32)(unsafe.Add(a, uint32(D+92)))
	bf = be + 16
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bf
	bg = 8
	cS = *(*int32)(unsafe.Add(a, uint32(be+bg)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bf + cS
	cT = Fn990(m, aj, e+bg)
	a = m.M
	ak = cT
	goto t
ad:
	ao = z + 1
	if 3 < ao {
		J = ao
		b3 = A
		b4 = B
		b5 = C
		goto at
	}
	ap = bi
	U = bh
	bz = ao
	bA = A
	bB = B
	bC = C
	goto ak
af:
	bj = 17035554
	goto ag
ah:
	cW = Fn3264(m, q+12)
	a = m.M
	r = cW
	goto ai
aj:
	al = -1
	f = Fn2349(m, l2, 19724252)
	a = m.M
	if f == 0 {
		k = al
		goto c
	}
	F = Fn2333(m, r)
	a = m.M
	if F != 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		k = al
		goto c
	}
	bn = -1
	bo = bm + bn
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		k = bn
		goto c
	}
	Fn2323(m, f)
	a = m.M
	an = -1
	goto v
c:
	an = k
	goto v
aB:
	T = Fn903(m, f, F)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto F
	}
	Fn2323(m, F)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto G
	}
	Fn2323(m, f)
	a = m.M
G:
	if T == 0 {
		k = al
		goto c
	}
	am = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		k = am
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		k = am
		goto c
	}
	Fn2323(m, T)
	a = m.M
	k = am
	goto c
al:
	c0 = Fn3264(m, s+12)
	a = m.M
	t = c0
	goto am
an:
	aq = -1
	g = Fn2349(m, l2, 19724252)
	a = m.M
	if g == 0 {
		l = aq
		goto d
	}
	G = Fn2333(m, t)
	a = m.M
	if G != 0 {
		goto aC
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		l = aq
		goto d
	}
	bG = -1
	bH = bF + bG
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		l = bG
		goto d
	}
	Fn2323(m, g)
	a = m.M
	as = -1
	goto x
d:
	as = l
	goto x
aC:
	V = Fn903(m, g, G)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto H
	}
	Fn2323(m, G)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto I
	}
	Fn2323(m, g)
	a = m.M
I:
	if V == 0 {
		l = aq
		goto d
	}
	ar = 0
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		l = ar
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	if bN != 0 {
		l = ar
		goto d
	}
	Fn2323(m, V)
	a = m.M
	l = ar
	goto d
A:
	dd = *(*int32)(unsafe.Add(a, uint32(I+8)))
	de = Fn5362(m)
	a = m.M
	if de == 0 {
		goto J
	}
	df = Fn5336(m)
	a = m.M
	if dd != df {
		goto J
	}
	dg = Fn7546(m, I)
	a = m.M
	if !(0 <= dg) {
		av = -1
		goto B
	}
J:
	av = 0
	goto B
au:
	ca = 17035554
	goto av
aw:
	dj = Fn3264(m, u+12)
	a = m.M
	v = dj
	goto ax
az:
	aw = -1
	h = Fn2349(m, l2, 19724252)
	a = m.M
	if h == 0 {
		n = aw
		goto e
	}
	K = Fn2333(m, v)
	a = m.M
	if K != 0 {
		goto aD
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		n = aw
		goto e
	}
	cd = -1
	ce = cc + cd
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		n = cd
		goto e
	}
	Fn2323(m, h)
	a = m.M
	ay = -1
	goto D
e:
	ay = n
	goto D
aD:
	aa = Fn903(m, h, K)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto K
	}
	Fn2323(m, K)
	a = m.M
K:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto L
	}
	Fn2323(m, h)
	a = m.M
L:
	if aa == 0 {
		n = aw
		goto e
	}
	ax = 0
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		n = ax
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		n = ax
		goto e
	}
	Fn2323(m, aa)
	a = m.M
	n = ax
	goto e
}
func Fn6265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dn, kC, b, kD, bo, kE, do, kF, bp, dp, kG, bq, kH, kI, ak, dq int32
	var dr, kJ, br, aD, ds, kK, aE, kL, dt, kM, du, dv, kN, kO, al, kP int32
	var am, dw, dx, dy, dz, dA, bs, dB, aF, Y, kQ, kR, kS, kT, S, dC int32
	var kU, dD, dE, dF, Z, dG, dH, kV, bt, dI, kW, L, kX, dJ, dK, bu int32
	var kY, kZ, dL, k0, dM, bv, dN, bw, dO, k1, k2, k3, k4, dP, bx, dQ int32
	var by, dR, dS, k5, aG, k6, dT, dU, k7, dV, k8, dW, dX, k9, dY, dZ int32
	var la, bz, l, lb, lc, d0, bA, d1, aH, ld, d2, le, d3, d4, bB, d5 int32
	var d6, lf, lg, lh, d7, li, lj, d8, bC, d9, ea, lk, ll, lm, ln, eb int32
	var lo, bD, ec, ed, lp, B, n, lq, ee, lr, ef, eg, bE, eh, ei, ls int32
	var lt, lu, ej, lv, lw, C, bF, ek, el, lx, ly, em, lz, lA, lB, en int32
	var lC, eo, lD, ep, lE, lF, eq, lG, er, lH, es, lI, lJ, et, lK, lL int32
	var eu, lM, lN, ev, lO, bG, aI, lP, ew, lQ, ex, ey, bH, ez, eA, lR int32
	var lS, lT, eB, lU, lV, eC, bI, eD, eE, lW, lX, lY, lZ, eF, l4, bJ int32
	var eG, bK, eH, eI, eJ, r, eK, eL, l5, eM, l6, eN, eO, bL, bM, eP int32
	var l7, l8, l9, ma, eQ, bN, eR, bO, eS, eT, mb, aJ, mc, eU, eV, md int32
	var eW, me, eX, eY, mf, eZ, mg, mh, mi, e0, mj, e1, bP, e2, bQ, e3 int32
	var mk, ml, mm, mn, e4, bR, e5, bS, e6, e7, mo, aK, e8, mp, e9, fa int32
	var mq, fb, mr, fc, fd, fe, ms, mt, ff, mu, fg, bT, fh, bU, fi, mv int32
	var mw, mx, my, fj, bV, fk, bW, fl, fm, mz, aL, mA, an, fn, mB, fo int32
	var mC, fp, fq, mD, ao, mE, fr, mF, fs, mG, mH, mI, d, ft, mJ, mK int32
	var fu, fv, T, aM, mL, fw, fx, fy, fz, fA, mM, bX, bY, fB, mN, aN int32
	var fC, fD, aO, fE, fF, aa, mO, mP, mQ, mR, mS, mT, fG, bZ, mU, ab int32
	var mV, aP, mW, aQ, mX, aR, mY, b0, ac, fH, fI, fJ, fK, b1, fL, fM int32
	var fN, b2, fO, fP, mZ, ap, fQ, i, fR, m0, fS, m1, fT, fU, b3, fV int32
	var fW, m2, m3, m4, fX, m5, m6, D, b4, fY, fZ, m7, m8, f0, m9, na int32
	var nb, nc, f1, nd, ne, nf, ng, f2, nh, ni, nj, nk, nl, nm, nn, f3 int32
	var no, b5, np, nq, aS, nr, ns, nt, nu, nv, nw, nx, f4, ny, f5, b6 int32
	var f6, b7, f7, nz, nA, nB, nC, f8, b8, f9, b9, ga, gb, nD, aT, nE int32
	var ca, gc, nF, gd, nG, ge, gf, nH, gg, cb, nI, nJ, nK, gh, gi, nL int32
	var aU, u, nM, nN, nO, nP, nQ, U, gj, nR, gk, gl, gm, s, aV, cc int32
	var nS, nT, gn, nU, nV, gp, f, j, gq, gr, nW, gs, nX, gt, gu, cd int32
	var gv, gw, nY, nZ, n0, gx, n1, n2, E, ce, gy, gz, n3, n4, gA, n5 int32
	var n6, n7, n8, gB, n9, oa, ob, oc, gC, od, oe, of, og, oh, oi, oj int32
	var gD, ok, cf, ol, gE, om, gF, gG, cg, gH, gI, on, oo, op, gJ, oq int32
	var or, F, ch, gK, gL, os, ot, gM, ou, ov, ow, ox, gN, oy, oz, oA int32
	var oB, gO, oC, oD, oE, oF, oG, oH, oI, gP, oJ, ci, G, ad, H, oK int32
	var gQ, oL, gR, cj, gS, ck, gT, oM, oN, oO, oP, gU, cl, gV, cm, gW int32
	var gX, oQ, aW, aq, oR, gY, gZ, oS, g0, oT, g1, g2, oU, g3, oV, o int32
	var oW, g4, oX, g5, g6, cn, g7, g8, oY, oZ, o0, g9, o1, o2, I, co int32
	var ha, hb, o3, o4, hc, o5, o6, o7, hd, o8, he, o9, hf, pa, pb, hg int32
	var pc, hh, pd, hi, pe, pf, hj, pg, ph, hk, pi, pj, hl, pk, cp, pl int32
	var hm, pm, hn, ho, cq, cr, hp, pn, po, pp, pq, hq, hr, cs, hs, ht int32
	var pr, aX, ps, ct, hu, pt, hv, pu, hw, hx, pv, cu, pw, px, py, w int32
	var x, hy, hz, pz, pA, pB, hA, pC, hB, cv, hC, cw, hD, pD, pE, pF int32
	var pG, hE, cx, hF, cy, hG, hH, pH, aY, pI, hI, hJ, pJ, hK, pK, hL int32
	var hM, hN, pL, hO, pM, pN, hP, pO, hQ, hR, cz, cA, hS, pP, pQ, pR int32
	var pS, hT, cB, hU, cC, hV, hW, pT, aZ, ar, pU, hX, hY, pV, hZ, pW int32
	var h0, h1, pX, h2, pY, h3, g, pZ, p0, cD, p1, a0, p2, a1, p3, h4 int32
	var a2, p4, cE, ae, h5, h6, h7, h8, cF, h9, ia, ib, cG, ic, id, p5 int32
	var as, k, p6, ie, p7, ig, ih, cH, ii, ij, p8, p9, qa, ik, qb, qc int32
	var J, cI, il, im, qd, qe, in, qf, qg, qh, io, qi, ip, qj, iq, qk int32
	var ql, ir, qm, is, qn, it, qo, qp, iu, qq, qr, iv, qs, qt, iw, qu int32
	var cJ, qv, ix, qw, iy, iz, cK, cL, iA, qx, qy, qz, qA, iB, iC, cM int32
	var iD, iE, qB, a3, qC, iF, iG, qD, iH, qE, iI, iJ, qF, iK, qG, cN int32
	var iL, cO, iM, iN, iO, a4, a5, cP, iP, iQ, cQ, a6, a7, a8, qH, p int32
	var iR, cR, iS, iT, iU, a9, ba, cS, iV, iW, cT, bb, bc, bd, cU, qI int32
	var qJ, qK, qL, iX, qM, qN, af, qO, qP, qQ, qR, qS, cV, qT, iY, qU int32
	var v, qV, iZ, qW, at, qX, cW, i0, i1, N, cX, i2, i3, i4, au, i5 int32
	var i6, qY, qZ, O, q0, i7, cY, i8, i9, q1, cZ, q2, q3, q4, q5, q6 int32
	var q7, y, q8, q9, ra, av, c0, ja, jb, P, c1, jc, jd, je, c2, rb int32
	var rc, jf, rd, re, Q, rf, q, rg, rh, ri, rj, rk, rl, jg, aw, jh int32
	var ji, jj, jk, jl, rm, rn, ro, rp, jm, rq, rr, rs, rt, ag, c3, jn int32
	var c4, jo, jp, ru, z, ax, c5, jq, jr, ay, c6, js, jt, az, c7, ju int32
	var jv, rv, t, be, c8, rw, V, c9, rx, ry, rz, jw, jx, bf, ah, rA int32
	var jy, jz, rB, jA, rC, jB, jC, rD, jD, jE, jF, rE, rF, A, jG, rG int32
	var jH, rH, jI, jJ, jK, jL, rI, jM, rJ, rK, bg, jN, jO, jP, rL, jQ int32
	var jR, jS, da, db, jT, jU, jV, dc, jW, rM, jX, dd, de, df, bh, rN int32
	var rO, rP, aA, rQ, rR, jY, jZ, dg, rS, j0, rT, bi, K, rU, j1, rV int32
	var rW, rX, j2, j3, rY, dh, rZ, j4, ai, aB, r0, j5, j6, r1, r2, j7 int32
	var bj, j8, j9, di, ka, W, r3, dj, kb, bk, kc, kd, ke, kf, kg, r4 int32
	var kh, ki, r5, dk, r6, kj, aj, aC, r7, kk, kl, r8, r9, km, bl, kn int32
	var ko, dl, kp, X, sa, dm, kq, bm, kr, ks, kt, ku, sb, sc, kv, sd int32
	var e, h, bn, kw, kx, ky, kz, c int32
	var kA, R, se, sf, sg, sh, si, sj, sk, sl int64
	var kB float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k3, lg, lt, lS, l9, mm, mx, mU, m3, nu, nB, nZ, oo, oO, oZ, pp
	_, _, _, _, _, _, _, _, _, _ = pF, pR, p0, p9, qz, qM, rD, rE, rX, sc
	dn = 0
	kC = m.G0
	b = kC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	kD = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if kD == dn {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if bo == -1 {
		goto v
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	do = kE - bo + -9
	if do < 65536 {
		goto v
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bp = kF + bo
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(bp+21))) = dp
	*(*int32)(unsafe.Add(a, uint32(bp+17))) = do
	kG = 149
	*(*uint8)(unsafe.Add(a, uint32(bp+16))) = uint8(kG)
	bq = -1
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = bq
	kH = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if kH == dp {
		goto v
	}
	kI = m.G0
	ak = kI - 16
	m.G0 = ak
	dq = l1 + 32
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dr
	kJ = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if kJ == 0 {
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if br == -1 {
		goto ad
	}
	aD = dr + br
	ds = aD + 16
	kK = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aE = kK - br + -9
	if uint32(aE) < 4 {
		goto a5
	}
	kL = 149
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(kL)
	*(*int32)(unsafe.Add(a, uint32(aD+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD+17))) = aE
a6:
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = -1
ad:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(dq))) = du
	dv = -1
	kN = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	kO = Fn817(m, ak+12, kN)
	a = m.M
	if kO < du {
		bs = dv
		goto ae
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if al == 0 {
		bs = dv
		goto ae
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	am = Fn903(m, kP, al)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto af
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto af
	}
	Fn2323(m, al)
	a = m.M
af:
	if am == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dz
	if dz != 0 {
		goto w
	}
	Fn2323(m, am)
	a = m.M
w:
	if am != 0 {
		goto a7
	}
	dA = -1
a8:
	bs = dA
ae:
	m.G0 = ak + 16
	if bs < 0 {
		c = bq
		goto a
	}
	dB = l1 + 32
	aF = *(*int32)(unsafe.Add(a, uint32(dB)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if -1 < Y {
		goto a9
	}
	kQ = 0
	kR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, kR, 16883995)
	a = m.M
	Z = kQ
x:
	*(*int32)(unsafe.Add(a, uint32(dB))) = Z
	if aF == 0 {
		bt = Z
		goto ag
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		bt = Z
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto ba
	}
	Fn2323(m, aF)
	a = m.M
ba:
	kV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bt = kV
ag:
	if bt == 0 {
		c = bq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = 0
v:
	if l3 != 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if dI == 0 {
		goto y
	}
	kW = 80
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(kW)
	L = Fn903(m, dI, l2)
	a = m.M
	if L != 0 {
		goto bb
	}
	c = -1
a:
	m.G0 = b + 128
	return c
a5:
	if aE == 0 {
		goto bc
	}
	base.MemoryCopy(m, ds, aD+25, aE)
bc:
	dt = l1 + 36
	kM = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = kM + -9
	goto a6
a7:
	dA = 0
	goto a8
a9:
	if Y == 0 {
		Z = 19690960
		goto x
	}
	if !(uint32(Y) < 2147483631) {
		kS = 0
		kT = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, kT, 16905618)
		a = m.M
		Z = kS
		goto x
	}
	S = Fn2589(m, Y+17)
	a = m.M
	if S == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 19575216
	dC = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < dC {
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = dC + 1
be:
	Fn2386(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(S+8))) = Y
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(S+Y+16))) = uint8(kU)
	dE = S
bf:
	dF = dE
bg:
	Z = dF
	goto x
bd:
	dD = Fn4493(m)
	a = m.M
	if dD != 0 {
		dE = dD
		goto bf
	}
	dF = 0
	goto bg
y:
	if l2 != 19619644 {
		goto bh
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if l5 != 0 {
		goto bi
	}
	eO = 0
	bL = 1
bj:
	bM = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	eP = bM + bL
	l7 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if eP <= l7 {
		aJ = bM
		goto ah
	}
	if bM < bL^1073741823 {
		goto bk
	}
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	l9 = Fn1228(m, l8)
	a = m.M
	c = -1
	goto a
bb:
	if L != 19619644 {
		goto bl
	}
	r = 0
c:
	eK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eK {
		goto ai
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eL
	if eL != 0 {
		goto ai
	}
	Fn2323(m, L)
	a = m.M
ai:
	if L != 19619644 {
		c = r
		goto a
	}
	goto y
bl:
	kX = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if kX == 0 {
		goto bm
	}
	dJ = 0
	dK = 1
	bu = -1
	kY = Fn6265(m, l0, l1, L, dK)
	a = m.M
	if kY < dJ {
		r = bu
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if kZ == 0 {
		bv = dK
		dN = dJ
		goto bn
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	k0 = base.B2i32(dL == -1)
	if dL == -1 {
		goto bo
	}
	dM = 1
bp:
	bv = dM
	dN = k0
bn:
	bw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	dO = bw + bv
	k1 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if dO <= k1 {
		aG = bw
		goto aj
	}
	if bw < bv^1073741823 {
		goto bq
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[0]))
	k3 = Fn1228(m, k2)
	a = m.M
	r = bu
	goto c
bm:
	bz = -1
	l = Fn2333(m, L)
	a = m.M
	if l == 0 {
		r = bz
		goto c
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if lb&64 != 0 {
		goto br
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4467(m, lc, 16814759)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		r = bz
		goto c
	}
	bA = -1
	d1 = d0 + bA
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		r = bA
		goto c
	}
	Fn2323(m, l)
	a = m.M
	r = bA
	goto c
bo:
	dM = 10
	goto bp
aj:
	k6 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	dT = k6 + 16
	if dN == 0 {
		dX = aG
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aG
	dU = dT + aG
	k7 = -2
	*(*uint8)(unsafe.Add(a, uint32(dU)+8)) = uint8(k7)
	*(*int64)(unsafe.Add(a, uint32(dU))) = -72340172838076674
	dV = l1 + 36
	k8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = k8 + 9
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	dX = dW
bs:
	k9 = 81
	*(*uint8)(unsafe.Add(a, uint32(dT+dX))) = uint8(k9)
	dY = 1
	dZ = l1 + 36
	la = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = la + dY
	r = dY
	goto c
bq:
	k4 = base.I32_div_s(dO, int32(2))
	dP = k4 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = dP
	bx = l1 + 32
	dQ = Fn816(m, bx, dP)
	a = m.M
	if -1 < dQ {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dS
	if dS != 0 {
		goto z
	}
	Fn2323(m, by)
	a = m.M
z:
	if dQ < 0 {
		r = bu
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aG = k5
	goto aj
br:
	aH = 1
	ld = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ld != 0 {
		goto bt
	}
	d4 = 0
	bB = aH
bu:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	d6 = d5 + bB
	lf = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if d6 <= lf {
		goto ak
	}
	if d5 < 1073741823-bB {
		goto bv
	}
	lg = Fn4493(m)
	a = m.M
	bD = -1
al:
	if bD < 0 {
		goto am
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ec&32 == 0 {
		goto bw
	}
	if ec&64 != 0 {
		goto bx
	}
	ed = 28
by:
	B = l + ed
bz:
	n = *(*int32)(unsafe.Add(a, uint32(l+8)))
	lq = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lq != 0 {
		goto bA
	}
	eg = 0
	bE = n
bB:
	eh = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ei = eh + bE
	ls = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ei <= ls {
		goto an
	}
	if eh < 1073741823-bE {
		goto bC
	}
	lt = Fn4493(m)
	a = m.M
	bG = -1
ao:
	if bG < 0 {
		goto am
	}
	aI = 1
	lP = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lP != 0 {
		goto bD
	}
	ey = 0
	bH = aI
bE:
	ez = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	eA = ez + bH
	lR = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if eA <= lR {
		goto ap
	}
	if ez < 1073741823-bH {
		goto bF
	}
	lS = Fn4493(m)
	a = m.M
	bJ = -1
aq:
	if -1 < bJ {
		goto bG
	}
am:
	eG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eG {
		r = bz
		goto c
	}
	bK = -1
	eH = eG + bK
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		r = bK
		goto c
	}
	Fn2323(m, l)
	a = m.M
	r = bK
	goto c
bG:
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto ar
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto ar
	}
	Fn2323(m, l)
	a = m.M
ar:
	r = 1
	goto c
bt:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	le = base.B2i32(d2 == -1)
	if d2 == -1 {
		goto bH
	}
	d3 = aH
bI:
	d4 = le
	bB = d3
	goto bu
bH:
	d3 = 10
	goto bI
ak:
	lj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	d8 = lj + 16
	if d4 == 0 {
		goto bJ
	}
	bC = l1 + 36
	d9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = d9
	ea = d8 + d9
	lk = -2
	*(*uint8)(unsafe.Add(a, uint32(ea)+8)) = uint8(lk)
	*(*int64)(unsafe.Add(a, uint32(ea))) = -72340172838076674
	ll = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ll + 9
bJ:
	lm = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(b+80))))
	*(*uint8)(unsafe.Add(a, uint32(d8+lm))) = uint8(ln)
	eb = l1 + 36
	lo = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = lo + aH
	bD = aH
	goto al
bv:
	lh = base.I32_div_s(d6, int32(2))
	d7 = lh * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = d7
	li = Fn817(m, l1+32, d7)
	a = m.M
	if 0 <= li {
		goto ak
	}
	bD = -1
	goto al
bw:
	lp = *(*int32)(unsafe.Add(a, uint32(l+28)))
	B = lp
	goto bz
bx:
	ed = 20
	goto by
bA:
	ee = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	lr = base.B2i32(ee == -1)
	if ee == -1 {
		goto bK
	}
	ef = n
bL:
	eg = lr
	bE = ef
	goto bB
bK:
	ef = n + 9
	goto bL
an:
	lw = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	C = lw + 16
	if eg == 0 {
		goto bM
	}
	bF = l1 + 36
	ek = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = ek
	el = C + ek
	lx = -2
	*(*uint8)(unsafe.Add(a, uint32(el)+8)) = uint8(lx)
	*(*int64)(unsafe.Add(a, uint32(el))) = -72340172838076674
	ly = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ly + 9
bM:
	if 7 < n {
		goto bN
	}
	if n < 1 {
		goto g
	}
	em = l1 + 36
	lz = *(*int32)(unsafe.Add(a, uint32(em)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(C+lz))) = uint8(lA)
	if n == 1 {
		goto g
	}
	lB = *(*int32)(unsafe.Add(a, uint32(em)))
	en = 1
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(B+en))))
	*(*uint8)(unsafe.Add(a, uint32(C+lB+en))) = uint8(lC)
	if n == 2 {
		goto g
	}
	eo = l1 + 36
	lD = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = 2
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(B+ep))))
	*(*uint8)(unsafe.Add(a, uint32(C+lD+ep))) = uint8(lE)
	if n == 3 {
		goto g
	}
	lF = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = 3
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(B+eq))))
	*(*uint8)(unsafe.Add(a, uint32(C+lF+eq))) = uint8(lG)
	if n == 4 {
		goto g
	}
	er = l1 + 36
	lH = *(*int32)(unsafe.Add(a, uint32(er)))
	es = 4
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(B+es))))
	*(*uint8)(unsafe.Add(a, uint32(C+lH+es))) = uint8(lI)
	if n == 5 {
		goto g
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(er)))
	et = 5
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(B+et))))
	*(*uint8)(unsafe.Add(a, uint32(C+lJ+et))) = uint8(lK)
	if n == 6 {
		goto g
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	eu = 6
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(B+eu))))
	*(*uint8)(unsafe.Add(a, uint32(C+lL+eu))) = uint8(lM)
g:
	ev = l1 + 36
	lO = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = lO + n
	bG = n
	goto ao
bC:
	lu = base.I32_div_s(ei, int32(2))
	ej = lu * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = ej
	lv = Fn817(m, l1+32, ej)
	a = m.M
	if 0 <= lv {
		goto an
	}
	bG = -1
	goto ao
bN:
	if n == 0 {
		goto g
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, C+lN, B, n)
	goto g
bD:
	ew = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	lQ = base.B2i32(ew == -1)
	if ew == -1 {
		goto bO
	}
	ex = aI
bP:
	ey = lQ
	bH = ex
	goto bE
bO:
	ex = 10
	goto bP
ap:
	lV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	eC = lV + 16
	if ey == 0 {
		goto bQ
	}
	bI = l1 + 36
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = eD
	eE = eC + eD
	lW = -2
	*(*uint8)(unsafe.Add(a, uint32(eE)+8)) = uint8(lW)
	*(*int64)(unsafe.Add(a, uint32(eE))) = -72340172838076674
	lX = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = lX + 9
bQ:
	lY = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lZ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(eC+lY))) = uint8(lZ)
	eF = l1 + 36
	l4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = l4 + aI
	bJ = aI
	goto aq
bF:
	lT = base.I32_div_s(eA, int32(2))
	eB = lT * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = eB
	lU = Fn817(m, l1+32, eB)
	a = m.M
	if 0 <= lU {
		goto ap
	}
	bJ = -1
	goto aq
bh:
	if l2 == 19571624 {
		goto bR
	}
	if l2 != 19571608 {
		goto bS
	}
bR:
	mh = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if mh < 2 {
		goto bT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mi != 0 {
		goto bU
	}
	bP = 1
	e2 = 0
bV:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	e3 = bQ + bP
	mk = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if e3 <= mk {
		aK = bQ
		goto as
	}
	if bQ < bP^1073741823 {
		goto bW
	}
	ml = *(*int32)(unsafe.Add(a, _consts[0]))
	mm = Fn1228(m, ml)
	a = m.M
	c = -1
	goto a
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	l6 = base.B2i32(eM == -1)
	if eM == -1 {
		goto bX
	}
	eN = 1
bY:
	eO = l6
	bL = eN
	goto bj
bX:
	eN = 10
	goto bY
ah:
	mc = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	eU = mc + 16
	if eO == 0 {
		eY = aJ
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aJ
	eV = eU + aJ
	md = -2
	*(*uint8)(unsafe.Add(a, uint32(eV)+8)) = uint8(md)
	*(*int64)(unsafe.Add(a, uint32(eV))) = -72340172838076674
	eW = l1 + 36
	me = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = me + 9
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	eY = eX
bZ:
	mf = 78
	*(*uint8)(unsafe.Add(a, uint32(eU+eY))) = uint8(mf)
	eZ = l1 + 36
	mg = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = mg + 1
	c = 0
	goto a
bk:
	ma = base.I32_div_s(eP, int32(2))
	eQ = ma * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = eQ
	bN = l1 + 32
	eR = Fn816(m, bN, eQ)
	a = m.M
	if -1 < eR {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eS {
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eT
	if eT != 0 {
		goto A
	}
	Fn2323(m, bO)
	a = m.M
A:
	if !(0 <= eR) {
		c = -1
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aJ = mb
	goto ah
bS:
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if d != 19610276 {
		goto b0
	}
	ft = b + 120
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	if l2 != 0 {
		goto b1
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aa = -1
at:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if mO != 0 {
		goto b2
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if mP == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+81)) = aa
	if uint32(aa) < 65536 {
		goto b4
	}
	mQ = 74
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(mQ)
	i = 5
B:
	fR = b + 80
	m0 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if m0 != 0 {
		goto b5
	}
	fU = 0
	b3 = i
b6:
	fV = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	fW = fV + b3
	m2 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if fW <= m2 {
		goto au
	}
	if fV < 1073741823-b3 {
		goto b7
	}
	m3 = Fn4493(m)
	a = m.M
	b5 = -1
av:
	c = b5 >> 31
	goto a
bT:
	mt = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mt != 0 {
		goto b8
	}
	bT = 4
	fh = 0
b9:
	bU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	fi = bU + bT
	mv = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if fi <= mv {
		aL = bU
		goto aw
	}
	if bU < bT^1073741823 {
		goto ca
	}
	mw = *(*int32)(unsafe.Add(a, _consts[0]))
	mx = Fn1228(m, mw)
	a = m.M
	c = -1
	goto a
bU:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mj = base.B2i32(e0 == -1)
	if e0 == -1 {
		goto cb
	}
	e1 = 1
cc:
	bP = e1
	e2 = mj
	goto bV
cb:
	e1 = 10
	goto cc
as:
	if l2 == 19571608 {
		goto cd
	}
	e8 = -119
ce:
	mp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	e9 = mp + 16
	if e2 == 0 {
		fd = aK
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aK
	fa = e9 + aK
	mq = -2
	*(*uint8)(unsafe.Add(a, uint32(fa)+8)) = uint8(mq)
	*(*int64)(unsafe.Add(a, uint32(fa))) = -72340172838076674
	fb = l1 + 36
	mr = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = mr + 9
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = fc
cf:
	*(*uint8)(unsafe.Add(a, uint32(e9+fd))) = uint8(e8)
	fe = l1 + 36
	ms = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ms + 1
	c = 0
	goto a
bW:
	mn = base.I32_div_s(e3, int32(2))
	e4 = mn * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = e4
	bR = l1 + 32
	e5 = Fn816(m, bR, e4)
	a = m.M
	if -1 < e5 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e7
	if e7 != 0 {
		goto C
	}
	Fn2323(m, bS)
	a = m.M
C:
	if !(0 <= e5) {
		c = -1
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aK = mo
	goto as
cd:
	e8 = -120
	goto ce
b8:
	ff = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mu = base.B2i32(ff == -1)
	if ff == -1 {
		goto cg
	}
	fg = 4
ch:
	bT = fg
	fh = mu
	goto b9
cg:
	fg = 13
	goto ch
aw:
	mA = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	an = mA + 16
	if fh == 0 {
		fq = aL
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aL
	fn = an + aL
	mB = -2
	*(*uint8)(unsafe.Add(a, uint32(fn)+8)) = uint8(mB)
	*(*int64)(unsafe.Add(a, uint32(fn))) = -72340172838076674
	fo = l1 + 36
	mC = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = mC + 9
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	fq = fp
ci:
	mD = 73
	*(*uint8)(unsafe.Add(a, uint32(an+fq))) = uint8(mD)
	ao = l1 + 36
	mE = *(*int32)(unsafe.Add(a, uint32(ao)))
	fr = 48
	*(*uint8)(unsafe.Add(a, uint32(an+mE+1))) = uint8(fr)
	mF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if l2 == 19571608 {
		goto cj
	}
	fs = fr
ck:
	*(*uint8)(unsafe.Add(a, uint32(an+mF+2))) = uint8(fs)
	mG = *(*int32)(unsafe.Add(a, uint32(ao)))
	mH = 10
	*(*uint8)(unsafe.Add(a, uint32(an+mG+3))) = uint8(mH)
	mI = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = mI + 4
	c = 0
	goto a
ca:
	my = base.I32_div_s(fi, int32(2))
	fj = my * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = fj
	bV = l1 + 32
	fk = Fn816(m, bV, fj)
	a = m.M
	if -1 < fk {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fl {
		goto D
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fm
	if fm != 0 {
		goto D
	}
	Fn2323(m, bW)
	a = m.M
D:
	if !(0 <= fk) {
		c = -1
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aL = mz
	goto aw
cj:
	fs = 49
	goto ck
E:
	c = -1
	goto a
b0:
	if d != 19603868 {
		goto cl
	}
	kB = *(*float64)(unsafe.Add(a, uint32(l2+8)))
	pz = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if pz == 0 {
		goto cm
	}
	pA = 71
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(pA)
	R = base.I64_reinterpret_f64(kB)
	*(*uint8)(unsafe.Add(a, uint32(b+88))) = uint8(R)
	se = int64(uint64(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+87))) = uint8(se)
	sf = int64(uint64(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+86))) = uint8(sf)
	sg = int64(uint64(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+85))) = uint8(sg)
	sh = int64(uint64(R) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b+84))) = uint8(sh)
	si = int64(uint64(R) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b+83))) = uint8(si)
	sj = int64(uint64(R) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b+82))) = uint8(sj)
	sk = int64(uint64(R) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b+81))) = uint8(sk)
	pB = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if pB != 0 {
		goto cn
	}
	cv = 9
	hC = 0
co:
	cw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hD = cw + cv
	pD = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hD <= pD {
		aY = cw
		goto ax
	}
	if cw < cv^1073741823 {
		goto cp
	}
	pE = *(*int32)(unsafe.Add(a, _consts[0]))
	pF = Fn1228(m, pE)
	a = m.M
cq:
	c = -1
	goto a
b1:
	mJ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ+84)))
	fu = mK & 16777216
	if fu != 0 {
		T = l2
		goto ay
	}
	fv = Fn509(m, l2)
	a = m.M
	if fv != 0 {
		T = fv
		goto ay
	}
	aa = -1
	goto at
ay:
	aM = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if 15 < uint32(aM) {
		goto cr
	}
	mL = *(*int32)(unsafe.Add(a, uint32(T+12)))
	aO = mL * (1 - aM&3)
F:
	if fu != 0 {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fE {
		goto G
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fF
	if fF != 0 {
		goto G
	}
	Fn2323(m, T)
	a = m.M
G:
	aa = aO
	goto at
cr:
	fw = 3
	fx = int32(uint32(aM) >> (uint(fw) % 32))
	fy = aM & fw
	fz = 1 - fy
	fA = fx<<2 + T
	mM = *(*int32)(unsafe.Add(a, uint32(fA+8)))
	bX = mM
	bY = fA + 4
	fB = fx + -1
cs:
	if 4 <= uint32(bX) {
		goto H
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bY)))
	aN = mN | bX<<30
	fC = fB + -1
	if 0 < fC {
		bX = aN
		bY = bY + -4
		fB = fC
		goto cs
	}
	if aN < 0 {
		goto ct
	}
	aO = aN * fz
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(ft))) = fz
	aO = -1
	goto F
ct:
	if uint32(fy) < 2 {
		goto H
	}
	fD = -2147483648
	if aN == fD {
		aO = fD
		goto F
	}
	goto H
b2:
	np = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if np < 2 {
		goto cu
	}
	nq = m.G0
	aS = nq - 16
	m.G0 = aS
	nr = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr+87))))
	if ns&1 != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = l2
	nt = *(*int32)(unsafe.Add(a, _consts[15]))
	nu = Fn4454(m, nt, 16954299, aS)
	a = m.M
cw:
	m.G0 = aS + 16
	nw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if nw != 0 {
		goto cx
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if nx != 0 {
		goto cy
	}
	b6 = 2
	f6 = 0
cz:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	f7 = b7 + b6
	nz = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if f7 <= nz {
		aT = b7
		goto az
	}
	if b7 < b6^1073741823 {
		goto cA
	}
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	nB = Fn1228(m, nA)
	a = m.M
	c = -1
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = 73
	mT = m.G0
	fG = 16
	bZ = mT - fG
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = b
	mU = Fn9518(m, b+80, 17035087, b)
	a = m.M
	m.G0 = bZ + fG
	ab = b + 80
	if ab&3 == 0 {
		ac = ab
		goto p
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if mV != 0 {
		goto cB
	}
	fQ = ab - ab
cC:
	i = fQ
	goto B
b4:
	if !(uint32(aa) < 256) {
		mR = 77
		*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(mR)
		i = 3
		goto B
	}
	mS = 75
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(mS)
	i = 2
	goto B
q:
	fQ = ap - ab
	goto cC
p:
	fH = ac + -5
	fI = ac + -4
cD:
	fJ = 4
	fK = fH + fJ
	b1 = fI + fJ
	fL = *(*int32)(unsafe.Add(a, uint32(b1)))
	fM = -2139062144
	if (16843008-fL|fL)&fM == fM {
		fH = fK
		fI = b1
		goto cD
	}
	fN = fK
	b2 = b1
cE:
	fO = 1
	fP = fN + fO
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if mZ != 0 {
		fN = fP
		b2 = b2 + fO
		goto cE
	}
	ap = fP
	goto q
cB:
	aP = b + 81
	if aP&3 == 0 {
		ac = aP
		goto p
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if mW == 0 {
		ap = aP
		goto q
	}
	aQ = b + 82
	if aQ&3 == 0 {
		ac = aQ
		goto p
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if mX == 0 {
		ap = aQ
		goto q
	}
	aR = b + 83
	if aR&3 == 0 {
		ac = aR
		goto p
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if mY == 0 {
		ap = aR
		goto q
	}
	b0 = b + 84
	if b0&3 != 0 {
		ap = b0
		goto q
	}
	ac = b0
	goto p
b5:
	fS = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	m1 = base.B2i32(fS == -1)
	if fS == -1 {
		goto cF
	}
	fT = i
cG:
	fU = m1
	b3 = fT
	goto b6
cF:
	fT = i + 9
	goto cG
au:
	m6 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	D = m6 + 16
	if fU == 0 {
		goto cH
	}
	b4 = l1 + 36
	fY = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = fY
	fZ = D + fY
	m7 = -2
	*(*uint8)(unsafe.Add(a, uint32(fZ)+8)) = uint8(m7)
	*(*int64)(unsafe.Add(a, uint32(fZ))) = -72340172838076674
	m8 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = m8 + 9
cH:
	if 7 < i {
		goto cI
	}
	if i < 1 {
		goto h
	}
	f0 = l1 + 36
	m9 = *(*int32)(unsafe.Add(a, uint32(f0)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	*(*uint8)(unsafe.Add(a, uint32(D+m9))) = uint8(na)
	if i == 1 {
		goto h
	}
	nb = *(*int32)(unsafe.Add(a, uint32(f0)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(b+81))))
	*(*uint8)(unsafe.Add(a, uint32(D+nb+1))) = uint8(nc)
	if i == 2 {
		goto h
	}
	f1 = l1 + 36
	nd = *(*int32)(unsafe.Add(a, uint32(f1)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(b+82))))
	*(*uint8)(unsafe.Add(a, uint32(D+nd+2))) = uint8(ne)
	if i == 3 {
		goto h
	}
	nf = *(*int32)(unsafe.Add(a, uint32(f1)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(b+83))))
	*(*uint8)(unsafe.Add(a, uint32(D+nf+3))) = uint8(ng)
	if i == 4 {
		goto h
	}
	f2 = l1 + 36
	nh = *(*int32)(unsafe.Add(a, uint32(f2)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	*(*uint8)(unsafe.Add(a, uint32(D+nh+4))) = uint8(ni)
	if i == 5 {
		goto h
	}
	nj = *(*int32)(unsafe.Add(a, uint32(f2)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	*(*uint8)(unsafe.Add(a, uint32(D+nj+5))) = uint8(nk)
	if i == 6 {
		goto h
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(b+86))))
	*(*uint8)(unsafe.Add(a, uint32(D+nl+6))) = uint8(nm)
h:
	f3 = l1 + 36
	no = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = no + i
	b5 = i
	goto av
b7:
	m4 = base.I32_div_s(fW, int32(2))
	fX = m4 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = fX
	m5 = Fn817(m, l1+32, fX)
	a = m.M
	if 0 <= m5 {
		goto au
	}
	b5 = -1
	goto av
cI:
	if i == 0 {
		goto h
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, D+nn, fR, i)
	goto h
i:
	hy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hy {
		c = x
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hz
	if hz != 0 {
		c = x
		goto a
	}
	Fn2323(m, w)
	a = m.M
	c = x
	goto a
I:
	w = s
	x = -1
	goto i
cu:
	G = Fn2334(m, l2)
	a = m.M
	if G != 0 {
		goto cJ
	}
	c = -1
	goto a
cv:
	nv = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 1 - nv&3
	goto cw
cx:
	nK = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	gh = int32(uint32(nK) >> 3)
	if gh != 0 {
		goto cK
	}
	kA = 0
cL:
	aU = base.I32_wrap_i64(int64(uint64(kA) >> 3))
	u = aU + 1
	if -1 < u {
		goto cM
	}
	nM = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, nM, 16901711)
	a = m.M
	goto E
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ny = base.B2i32(f4 == -1)
	if f4 == -1 {
		goto cN
	}
	f5 = 2
cO:
	b6 = f5
	f6 = ny
	goto cz
cN:
	f5 = 11
	goto cO
az:
	nE = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ca = nE + 16
	if f6 == 0 {
		gf = aT
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aT
	gc = ca + aT
	nF = -2
	*(*uint8)(unsafe.Add(a, uint32(gc)+8)) = uint8(nF)
	*(*int64)(unsafe.Add(a, uint32(gc))) = -72340172838076674
	gd = l1 + 36
	nG = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = nG + 9
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	gf = ge
cP:
	nH = 138
	*(*uint8)(unsafe.Add(a, uint32(ca+gf))) = uint8(nH)
	gg = 0
	cb = l1 + 36
	nI = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*uint8)(unsafe.Add(a, uint32(ca+nI+1))) = uint8(gg)
	nJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = nJ + 2
	c = gg
	goto a
cA:
	nC = base.I32_div_s(f7, int32(2))
	f8 = nC * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = f8
	b8 = l1 + 32
	f9 = Fn816(m, b8, f8)
	a = m.M
	if -1 < f9 {
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gb
	if gb != 0 {
		goto J
	}
	Fn2323(m, b9)
	a = m.M
J:
	if f9 < 0 {
		goto E
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aT = nD
	goto az
cM:
	if -1 < u {
		goto cQ
	}
	nN = 0
	nO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, nO, 16883995)
	a = m.M
	s = nN
K:
	if s == 0 {
		goto E
	}
	aV = s + 16
	cc = 1
	nS = Fn1805(m, l2, aV, u, cc, cc, cc)
	a = m.M
	if nS < 0 {
		goto I
	}
	if uint32(u) < 2 {
		f = u
		goto L
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if -1 < nT {
		f = u
		goto L
	}
	gn = aV + aU
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	if nU != 255 {
		f = u
		goto L
	}
	nV = int32(*(*int8)(unsafe.Add(a, uint32(gn+-1))))
	if nV < 0 {
		goto cR
	}
	gp = u
cS:
	f = gp
L:
	if 255 < uint32(f) {
		goto cT
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(f)
	j = 2
	gq = 138
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(gq)
	gr = b + 80
	nW = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if nW != 0 {
		goto cV
	}
	gu = 0
	cd = j
cW:
	gv = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gw = gv + cd
	nY = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gw <= nY {
		goto aA
	}
	if gv < 1073741823-cd {
		goto cX
	}
	nZ = Fn4493(m)
	a = m.M
	cf = -1
aB:
	if cf < 0 {
		goto I
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ol != 0 {
		goto cY
	}
	gG = 0
	cg = f
cZ:
	gH = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gI = gH + cg
	on = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gI <= on {
		goto aC
	}
	if gH < 1073741823-cg {
		goto c0
	}
	oo = Fn4493(m)
	a = m.M
	ci = -1
aD:
	if ci < 0 {
		goto I
	}
	w = s
	x = 0
	goto i
cK:
	gi = gh + -1
	nL = *(*int32)(unsafe.Add(a, uint32(l2+gi<<2+12)))
	kA = base.I64_extend_i32_u(gi)*30 + base.I64_extend_i32_u(32-base.I32_clz(nL))
	goto cL
cQ:
	if u == 0 {
		s = 19690960
		goto K
	}
	if !(uint32(u) < 2147483631) {
		nP = 0
		nQ = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, nQ, 16905618)
		a = m.M
		s = nP
		goto K
	}
	U = Fn2589(m, aU+18)
	a = m.M
	if U == 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(U+4))) = 19575216
	gj = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < gj {
		goto c2
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = gj + 1
c2:
	Fn2386(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(U+8))) = u
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(U+u+16))) = uint8(nR)
	gl = U
c3:
	gm = gl
c4:
	s = gm
	goto K
c1:
	gk = Fn4493(m)
	a = m.M
	if gk != 0 {
		gl = gk
		goto c3
	}
	gm = 0
	goto c4
cR:
	gp = aU
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+81)) = f
	j = 5
	gq = 139
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	nX = base.B2i32(gs == -1)
	if gs == -1 {
		goto c5
	}
	gt = j
c6:
	gu = nX
	cd = gt
	goto cW
c5:
	gt = j + 9
	goto c6
aA:
	n2 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	E = n2 + 16
	if gu == 0 {
		goto c7
	}
	ce = l1 + 36
	gy = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = gy
	gz = E + gy
	n3 = -2
	*(*uint8)(unsafe.Add(a, uint32(gz)+8)) = uint8(n3)
	*(*int64)(unsafe.Add(a, uint32(gz))) = -72340172838076674
	n4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = n4 + 9
c7:
	if 7 < j {
		goto c8
	}
	if j < 1 {
		goto j
	}
	gA = l1 + 36
	n5 = *(*int32)(unsafe.Add(a, uint32(gA)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	*(*uint8)(unsafe.Add(a, uint32(E+n5))) = uint8(n6)
	if j == 1 {
		goto j
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(gA)))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+81))))
	*(*uint8)(unsafe.Add(a, uint32(E+n7+1))) = uint8(n8)
	if j == 2 {
		goto j
	}
	gB = l1 + 36
	n9 = *(*int32)(unsafe.Add(a, uint32(gB)))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(b+82))))
	*(*uint8)(unsafe.Add(a, uint32(E+n9+2))) = uint8(oa)
	if j == 3 {
		goto j
	}
	ob = *(*int32)(unsafe.Add(a, uint32(gB)))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(b+83))))
	*(*uint8)(unsafe.Add(a, uint32(E+ob+3))) = uint8(oc)
	if j == 4 {
		goto j
	}
	gC = l1 + 36
	od = *(*int32)(unsafe.Add(a, uint32(gC)))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	*(*uint8)(unsafe.Add(a, uint32(E+od+4))) = uint8(oe)
	if j == 5 {
		goto j
	}
	of = *(*int32)(unsafe.Add(a, uint32(gC)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	*(*uint8)(unsafe.Add(a, uint32(E+of+5))) = uint8(og)
	if j == 6 {
		goto j
	}
	oh = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(b+86))))
	*(*uint8)(unsafe.Add(a, uint32(E+oh+6))) = uint8(oi)
j:
	gD = l1 + 36
	ok = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ok + j
	cf = j
	goto aB
cX:
	n0 = base.I32_div_s(gw, int32(2))
	gx = n0 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gx
	n1 = Fn817(m, l1+32, gx)
	a = m.M
	if 0 <= n1 {
		goto aA
	}
	cf = -1
	goto aB
c8:
	if j == 0 {
		goto j
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, E+oj, gr, j)
	goto j
cY:
	gE = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	om = base.B2i32(gE == -1)
	if gE == -1 {
		goto c9
	}
	gF = f
da:
	gG = om
	cg = gF
	goto cZ
c9:
	gF = f + 9
	goto da
aC:
	or = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	F = or + 16
	if gG == 0 {
		goto db
	}
	ch = l1 + 36
	gK = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = gK
	gL = F + gK
	os = -2
	*(*uint8)(unsafe.Add(a, uint32(gL)+8)) = uint8(os)
	*(*int64)(unsafe.Add(a, uint32(gL))) = -72340172838076674
	ot = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ot + 9
db:
	if 7 < f {
		goto dc
	}
	if f < 1 {
		goto k
	}
	gM = l1 + 36
	ou = *(*int32)(unsafe.Add(a, uint32(gM)))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(F+ou))) = uint8(ov)
	if f == 1 {
		goto k
	}
	ow = *(*int32)(unsafe.Add(a, uint32(gM)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(s+17))))
	*(*uint8)(unsafe.Add(a, uint32(F+ow+1))) = uint8(ox)
	if f == 2 {
		goto k
	}
	gN = l1 + 36
	oy = *(*int32)(unsafe.Add(a, uint32(gN)))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(s+18))))
	*(*uint8)(unsafe.Add(a, uint32(F+oy+2))) = uint8(oz)
	if f == 3 {
		goto k
	}
	oA = *(*int32)(unsafe.Add(a, uint32(gN)))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(s+19))))
	*(*uint8)(unsafe.Add(a, uint32(F+oA+3))) = uint8(oB)
	if f == 4 {
		goto k
	}
	gO = l1 + 36
	oC = *(*int32)(unsafe.Add(a, uint32(gO)))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	*(*uint8)(unsafe.Add(a, uint32(F+oC+4))) = uint8(oD)
	if f == 5 {
		goto k
	}
	oE = *(*int32)(unsafe.Add(a, uint32(gO)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(s+21))))
	*(*uint8)(unsafe.Add(a, uint32(F+oE+5))) = uint8(oF)
	if f == 6 {
		goto k
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(s+22))))
	*(*uint8)(unsafe.Add(a, uint32(F+oG+6))) = uint8(oH)
k:
	gP = l1 + 36
	oJ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = oJ + f
	ci = f
	goto aD
c0:
	op = base.I32_div_s(gI, int32(2))
	gJ = op * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gJ
	oq = Fn817(m, l1+32, gJ)
	a = m.M
	if 0 <= oq {
		goto aC
	}
	ci = -1
	goto aD
dc:
	if f == 0 {
		goto k
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, F+oI, aV, f)
	goto k
cJ:
	ad = -1
	H = Fn3380(m, G, b+124)
	a = m.M
	if H == 0 {
		w = G
		x = ad
		goto i
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if oK != 0 {
		goto dd
	}
	cj = 1
	gS = 0
de:
	ck = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gT = ck + cj
	oM = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gT <= oM {
		aW = ck
		goto aE
	}
	if ck < cj^1073741823 {
		goto df
	}
	oN = *(*int32)(unsafe.Add(a, _consts[0]))
	oO = Fn1228(m, oN)
	a = m.M
	w = G
	x = ad
	goto i
dd:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	oL = base.B2i32(gQ == -1)
	if gQ == -1 {
		goto dg
	}
	gR = 1
dh:
	cj = gR
	gS = oL
	goto de
dg:
	gR = 10
	goto dh
aE:
	aq = l1 + 32
	oR = *(*int32)(unsafe.Add(a, uint32(aq)))
	gY = oR + 16
	if gS == 0 {
		g2 = aW
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aW
	gZ = gY + aW
	oS = -2
	*(*uint8)(unsafe.Add(a, uint32(gZ)+8)) = uint8(oS)
	*(*int64)(unsafe.Add(a, uint32(gZ))) = -72340172838076674
	g0 = l1 + 36
	oT = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = oT + 9
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	g2 = g1
di:
	oU = 76
	*(*uint8)(unsafe.Add(a, uint32(gY+g2))) = uint8(oU)
	g3 = l1 + 36
	oV = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = oV + 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oW = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if oW != 0 {
		goto dj
	}
	g6 = 0
	cn = o
dk:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	g8 = g7 + cn
	oY = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if g8 <= oY {
		goto aF
	}
	if g7 < 1073741823-cn {
		goto dl
	}
	oZ = Fn4493(m)
	a = m.M
	cp = -1
aG:
	if cp < 0 {
		w = G
		x = ad
		goto i
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if pl != 0 {
		goto dm
	}
	ho = 0
	cq = 2
dn:
	cr = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hp = cr + cq
	pn = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hp <= pn {
		aX = cr
		goto aH
	}
	if cr < cq^1073741823 {
		goto do
	}
	po = *(*int32)(unsafe.Add(a, _consts[0]))
	pp = Fn1228(m, po)
	a = m.M
	w = G
	x = ad
	goto i
df:
	oP = base.I32_div_s(gT, int32(2))
	gU = oP * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gU
	cl = l1 + 32
	gV = Fn816(m, cl, gU)
	a = m.M
	if -1 < gV {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gW {
		goto M
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gX
	if gX != 0 {
		goto M
	}
	Fn2323(m, cm)
	a = m.M
M:
	if gV < 0 {
		w = G
		x = ad
		goto i
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aW = oQ
	goto aE
dj:
	g4 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	oX = base.B2i32(g4 == -1)
	if g4 == -1 {
		goto dp
	}
	g5 = o
dq:
	g6 = oX
	cn = g5
	goto dk
dp:
	g5 = o + 9
	goto dq
aF:
	o2 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	I = o2 + 16
	if g6 == 0 {
		goto dr
	}
	co = l1 + 36
	ha = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = ha
	hb = I + ha
	o3 = -2
	*(*uint8)(unsafe.Add(a, uint32(hb)+8)) = uint8(o3)
	*(*int64)(unsafe.Add(a, uint32(hb))) = -72340172838076674
	o4 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = o4 + 9
dr:
	if 7 < o {
		goto ds
	}
	if o < 1 {
		goto l
	}
	hc = l1 + 36
	o5 = *(*int32)(unsafe.Add(a, uint32(hc)))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(I+o5))) = uint8(o6)
	if o == 1 {
		goto l
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = 1
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(H+hd))))
	*(*uint8)(unsafe.Add(a, uint32(I+o7+hd))) = uint8(o8)
	if o == 2 {
		goto l
	}
	he = l1 + 36
	o9 = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = 2
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(H+hf))))
	*(*uint8)(unsafe.Add(a, uint32(I+o9+hf))) = uint8(pa)
	if o == 3 {
		goto l
	}
	pb = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = 3
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(H+hg))))
	*(*uint8)(unsafe.Add(a, uint32(I+pb+hg))) = uint8(pc)
	if o == 4 {
		goto l
	}
	hh = l1 + 36
	pd = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = 4
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(H+hi))))
	*(*uint8)(unsafe.Add(a, uint32(I+pd+hi))) = uint8(pe)
	if o == 5 {
		goto l
	}
	pf = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = 5
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(H+hj))))
	*(*uint8)(unsafe.Add(a, uint32(I+pf+hj))) = uint8(pg)
	if o == 6 {
		goto l
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hk = 6
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(H+hk))))
	*(*uint8)(unsafe.Add(a, uint32(I+ph+hk))) = uint8(pi)
l:
	hl = l1 + 36
	pk = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = pk + o
	cp = o
	goto aG
dl:
	o0 = base.I32_div_s(g8, int32(2))
	g9 = o0 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = g9
	o1 = Fn817(m, l1+32, g9)
	a = m.M
	if 0 <= o1 {
		goto aF
	}
	cp = -1
	goto aG
ds:
	if o == 0 {
		goto l
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, I+pj, H, o)
	goto l
dm:
	hm = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	pm = base.B2i32(hm == -1)
	if hm == -1 {
		goto dt
	}
	hn = 2
du:
	ho = pm
	cq = hn
	goto dn
dt:
	hn = 11
	goto du
aH:
	ps = *(*int32)(unsafe.Add(a, uint32(aq)))
	ct = ps + 16
	if ho == 0 {
		hx = aX
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aX
	hu = ct + aX
	pt = -2
	*(*uint8)(unsafe.Add(a, uint32(hu)+8)) = uint8(pt)
	*(*int64)(unsafe.Add(a, uint32(hu))) = -72340172838076674
	hv = l1 + 36
	pu = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = pu + 9
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	hx = hw
dv:
	pv = 76
	*(*uint8)(unsafe.Add(a, uint32(ct+hx))) = uint8(pv)
	cu = l1 + 36
	pw = *(*int32)(unsafe.Add(a, uint32(cu)))
	px = 10
	*(*uint8)(unsafe.Add(a, uint32(ct+pw+1))) = uint8(px)
	py = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = py + 2
	w = G
	x = 0
	goto i
do:
	pq = base.I32_div_s(hp, int32(2))
	hq = pq * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hq
	hr = Fn816(m, aq, hq)
	a = m.M
	if -1 < hr {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hs {
		goto N
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ht
	if ht != 0 {
		goto N
	}
	Fn2323(m, cs)
	a = m.M
N:
	if hr < 0 {
		w = G
		x = ad
		goto i
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aX = pr
	goto aH
cl:
	iL = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(iL+12)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = 3
	iO = l2 >> (uint(iN) % 32)
	a4 = iM & iO
	a5 = *(*int32)(unsafe.Add(a, uint32(cO+a4<<(uint(iN)%32))))
	if a5 != 0 {
		goto dw
	}
	a7 = a5
	a8 = a4
O:
	if a7 == 0 {
		goto aI
	}
	if cO+a8<<3+4 == 0 {
		goto aI
	}
	qH = m.G0
	p = qH - 48
	m.G0 = p
	iR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(iR+12)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = 3
	iU = l2 >> (uint(iT) % 32)
	a9 = iS & iU
	ba = *(*int32)(unsafe.Add(a, uint32(cR+a9<<(uint(iT)%32))))
	if ba != 0 {
		goto dx
	}
	bc = ba
	bd = a9
P:
	if bc == 0 {
		goto dy
	}
	cU = cR + bd<<3 + 4
	if cU != 0 {
		goto dz
	}
dy:
	qI = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, qI, l2)
	a = m.M
	iY = -1
dA:
	m.G0 = p + 48
	c = iY
	goto a
cm:
	pN = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if pN != 0 {
		goto dB
	}
	hR = 0
	cz = 1
dC:
	cA = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hS = cA + cz
	pP = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hS <= pP {
		aZ = cA
		goto aJ
	}
	if cA < cz^1073741823 {
		goto dD
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[0]))
	pR = Fn1228(m, pQ)
	a = m.M
	Fn2582(m, 0)
	a = m.M
	c = -1
	goto a
cn:
	hA = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	pC = base.B2i32(hA == -1)
	if hA == -1 {
		goto dE
	}
	hB = 9
dF:
	cv = hB
	hC = pC
	goto co
dE:
	hB = 18
	goto dF
ax:
	pI = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hI = pI + 16
	if hC == 0 {
		hM = aY
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aY
	hJ = hI + aY
	pJ = -2
	*(*uint8)(unsafe.Add(a, uint32(hJ)+8)) = uint8(pJ)
	*(*int64)(unsafe.Add(a, uint32(hJ))) = -72340172838076674
	hK = l1 + 36
	pK = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = pK + 9
	*(*int32)(unsafe.Add(a, uint32(hK))) = hL
	hM = hL
dG:
	hN = hI + hM
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	*(*uint8)(unsafe.Add(a, uint32(hN)+8)) = uint8(pL)
	sl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(hN))) = sl
	hO = l1 + 36
	pM = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = pM + 9
	c = 0
	goto a
cp:
	pG = base.I32_div_s(hD, int32(2))
	hE = pG * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hE
	cx = l1 + 32
	hF = Fn816(m, cx, hE)
	a = m.M
	if -1 < hF {
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hG {
		goto Q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hH
	if hH != 0 {
		goto Q
	}
	Fn2323(m, cy)
	a = m.M
Q:
	if hF < 0 {
		goto cq
	}
	pH = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aY = pH
	goto ax
dB:
	hP = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	pO = base.B2i32(hP == -1)
	if hP == -1 {
		goto dH
	}
	hQ = 1
dI:
	hR = pO
	cz = hQ
	goto dC
dH:
	hQ = 10
	goto dI
aJ:
	ar = l1 + 32
	pU = *(*int32)(unsafe.Add(a, uint32(ar)))
	hX = pU + 16
	if hR == 0 {
		h1 = aZ
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aZ
	hY = hX + aZ
	pV = -2
	*(*uint8)(unsafe.Add(a, uint32(hY)+8)) = uint8(pV)
	*(*int64)(unsafe.Add(a, uint32(hY))) = -72340172838076674
	hZ = l1 + 36
	pW = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = pW + 9
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	h1 = h0
dJ:
	pX = 70
	*(*uint8)(unsafe.Add(a, uint32(hX+h1))) = uint8(pX)
	h2 = l1 + 36
	pY = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = pY + 1
	h3 = 0
	g = Fn5795(m, kB, 114, h3, 2, h3)
	a = m.M
	if g != 0 {
		goto dK
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[0]))
	p0 = Fn1228(m, pZ)
	a = m.M
	Fn2582(m, 0)
	a = m.M
	c = -1
	goto a
dD:
	pS = base.I32_div_s(hS, int32(2))
	hT = pS * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hT
	cB = l1 + 32
	hU = Fn816(m, cB, hT)
	a = m.M
	if -1 < hU {
		goto R
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hV {
		goto R
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hW
	if hW != 0 {
		goto R
	}
	Fn2323(m, cC)
	a = m.M
R:
	if !(0 <= hU) {
		Fn2582(m, 0)
		a = m.M
		c = -1
		goto a
	}
	pT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aZ = pT
	goto aJ
dK:
	cD = -1
	if g&3 == 0 {
		ae = g
		goto r
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p1 != 0 {
		goto dL
	}
	k = g - g
dM:
	p6 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if p6 != 0 {
		goto dN
	}
	ih = 0
	cH = k
dO:
	ii = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ij = ii + cH
	p8 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ij <= p8 {
		goto aK
	}
	if ii < 1073741823-cH {
		goto dP
	}
	p9 = Fn4493(m)
	a = m.M
	cJ = -1
aL:
	if cJ < 0 {
		cN = cD
		goto S
	}
	qv = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if qv != 0 {
		goto dQ
	}
	iz = 0
	cK = 1
dR:
	cL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	iA = cL + cK
	qx = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if iA <= qx {
		a3 = cL
		goto aM
	}
	if cL < cK^1073741823 {
		goto dS
	}
	qy = *(*int32)(unsafe.Add(a, _consts[0]))
	qz = Fn1228(m, qy)
	a = m.M
	Fn2582(m, g)
	a = m.M
	c = cD
	goto a
S:
	Fn2582(m, g)
	a = m.M
	c = cN
	goto a
s:
	k = as - g
	goto dM
r:
	h5 = ae + -5
	h6 = ae + -4
dT:
	h7 = 4
	h8 = h5 + h7
	cF = h6 + h7
	h9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	ia = -2139062144
	if (16843008-h9|h9)&ia == ia {
		h5 = h8
		h6 = cF
		goto dT
	}
	ib = h8
	cG = cF
dU:
	ic = 1
	id = ib + ic
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if p5 != 0 {
		ib = id
		cG = cG + ic
		goto dU
	}
	as = id
	goto s
dL:
	a0 = g + 1
	if a0&3 == 0 {
		ae = a0
		goto r
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if p2 == 0 {
		as = a0
		goto s
	}
	a1 = g + 2
	if a1&3 == 0 {
		ae = a1
		goto r
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if p3 == 0 {
		as = a1
		goto s
	}
	h4 = 3
	a2 = g + h4
	if a2&h4 == 0 {
		ae = a2
		goto r
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if p4 == 0 {
		as = a2
		goto s
	}
	cE = g + 4
	if cE&3 != 0 {
		as = cE
		goto s
	}
	ae = cE
	goto r
dN:
	ie = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	p7 = base.B2i32(ie == -1)
	if ie == -1 {
		goto dV
	}
	ig = k
dW:
	ih = p7
	cH = ig
	goto dO
dV:
	ig = k + 9
	goto dW
aK:
	qc = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	J = qc + 16
	if ih == 0 {
		goto dX
	}
	cI = l1 + 36
	il = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = il
	im = J + il
	qd = -2
	*(*uint8)(unsafe.Add(a, uint32(im)+8)) = uint8(qd)
	*(*int64)(unsafe.Add(a, uint32(im))) = -72340172838076674
	qe = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = qe + 9
dX:
	if 7 < k {
		goto dY
	}
	if k < 1 {
		goto m
	}
	in = l1 + 36
	qf = *(*int32)(unsafe.Add(a, uint32(in)))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(J+qf))) = uint8(qg)
	if k == 1 {
		goto m
	}
	qh = *(*int32)(unsafe.Add(a, uint32(in)))
	io = 1
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(g+io))))
	*(*uint8)(unsafe.Add(a, uint32(J+qh+io))) = uint8(qi)
	if k == 2 {
		goto m
	}
	ip = l1 + 36
	qj = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = 2
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(g+iq))))
	*(*uint8)(unsafe.Add(a, uint32(J+qj+iq))) = uint8(qk)
	if k == 3 {
		goto m
	}
	ql = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = 3
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(g+ir))))
	*(*uint8)(unsafe.Add(a, uint32(J+ql+ir))) = uint8(qm)
	if k == 4 {
		goto m
	}
	is = l1 + 36
	qn = *(*int32)(unsafe.Add(a, uint32(is)))
	it = 4
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(g+it))))
	*(*uint8)(unsafe.Add(a, uint32(J+qn+it))) = uint8(qo)
	if k == 5 {
		goto m
	}
	qp = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = 5
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(g+iu))))
	*(*uint8)(unsafe.Add(a, uint32(J+qp+iu))) = uint8(qq)
	if k == 6 {
		goto m
	}
	qr = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	iv = 6
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(g+iv))))
	*(*uint8)(unsafe.Add(a, uint32(J+qr+iv))) = uint8(qs)
m:
	iw = l1 + 36
	qu = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = qu + k
	cJ = k
	goto aL
dP:
	qa = base.I32_div_s(ij, int32(2))
	ik = qa * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = ik
	qb = Fn817(m, l1+32, ik)
	a = m.M
	if 0 <= qb {
		goto aK
	}
	cJ = -1
	goto aL
dY:
	if k == 0 {
		goto m
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, J+qt, g, k)
	goto m
dQ:
	ix = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	qw = base.B2i32(ix == -1)
	if ix == -1 {
		goto dZ
	}
	iy = 1
d0:
	iz = qw
	cK = iy
	goto dR
dZ:
	iy = 10
	goto d0
aM:
	qC = *(*int32)(unsafe.Add(a, uint32(ar)))
	iF = qC + 16
	if iz == 0 {
		iJ = a3
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = a3
	iG = iF + a3
	qD = -2
	*(*uint8)(unsafe.Add(a, uint32(iG)+8)) = uint8(qD)
	*(*int64)(unsafe.Add(a, uint32(iG))) = -72340172838076674
	iH = l1 + 36
	qE = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = qE + 9
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI
	iJ = iI
d1:
	qF = 10
	*(*uint8)(unsafe.Add(a, uint32(iF+iJ))) = uint8(qF)
	iK = l1 + 36
	qG = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = qG + 1
	cN = 0
	goto S
dS:
	qA = base.I32_div_s(iA, int32(2))
	iB = qA * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = iB
	iC = Fn816(m, ar, iB)
	a = m.M
	if -1 < iC {
		goto T
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	iD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < iD {
		goto T
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = iE
	if iE != 0 {
		goto T
	}
	Fn2323(m, cM)
	a = m.M
T:
	if iC < 0 {
		cN = cD
		goto S
	}
	qB = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a3 = qB
	goto aM
dw:
	if a5 == l2 {
		a7 = a5
		a8 = a4
		goto O
	}
	cP = iO
	iP = a4
d2:
	iQ = cP + iP*5 + 1
	cQ = iQ & iM
	a6 = *(*int32)(unsafe.Add(a, uint32(cO+cQ<<3)))
	if a6 == 0 {
		a7 = a6
		a8 = cQ
		goto O
	}
	if a6 != l2 {
		cP = int32(uint32(cP) >> 5)
		iP = iQ
		goto d2
	}
	a7 = a6
	a8 = cQ
	goto O
aI:
	if d != 19575216 {
		goto d3
	}
	qU = m.G0
	v = qU - 48
	m.G0 = v
	qV = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 2 < qV {
		goto d4
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if iZ != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 19575216
	qW = Fn5125(m, 17019502, v)
	a = m.M
	N = qW
U:
	if N != 0 {
		goto d6
	}
	O = -1
n:
	m.G0 = v + 48
	c = O
	goto a
dx:
	if ba == l2 {
		bc = ba
		bd = a9
		goto P
	}
	cS = iU
	iV = a9
d7:
	iW = cS + iV*5 + 1
	cT = iW & iS
	bb = *(*int32)(unsafe.Add(a, uint32(cR+cT<<3)))
	if bb == 0 {
		bc = bb
		bd = cT
		goto P
	}
	if bb != l2 {
		cS = int32(uint32(cS) >> 5)
		iV = iW
		goto d7
	}
	bc = bb
	bd = cT
	goto P
dz:
	qJ = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if qJ != 0 {
		goto d8
	}
	qK = 103
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(qK)
	qL = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = qL
	iX = p + 16
	qM = Fn5146(m, iX|1, 29, 17035074, p)
	a = m.M
	qN = Fn9540(m, iX)
	a = m.M
	cV = qN
aN:
	qT = Fn6267(m, l1, p+16, cV)
	a = m.M
	iY = qT >> 31
	goto dA
d8:
	af = *(*int32)(unsafe.Add(a, uint32(cU)))
	if !(255 < af) {
		*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(af)
		qO = 104
		*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(qO)
		cV = 2
		goto aN
	}
	qP = 106
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(qP)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(af)
	qQ = int32(uint32(af) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(qQ)
	qR = int32(uint32(af) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(p)+19)) = uint8(qR)
	qS = int32(uint32(af) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(qS)
	cV = 5
	goto aN
d3:
	if d != 19646544 {
		goto d9
	}
	q0 = Fn6270(m, l1, l2)
	a = m.M
	c = q0
	goto a
d4:
	i4 = -1
	au = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if au < 0 {
		O = i4
		goto n
	}
	if 255 < uint32(au) {
		goto ea
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+40)) = uint8(au)
	i5 = 2
	i6 = 67
eb:
	*(*uint8)(unsafe.Add(a, uint32(v)+39)) = uint8(i6)
	qY = Fn6284(m, l1, v+39, i5, l2+16, au, l2)
	a = m.M
	if qY < 0 {
		O = i4
		goto n
	}
	qZ = Fn6285(m, l1, l2)
	a = m.M
	O = qZ
	goto n
d5:
	at = Fn3348(m, l2+16, iZ, 16795051)
	a = m.M
	if at == 0 {
		O = -1
		goto n
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19715412
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = qX
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = at
	cW = Fn5125(m, 17019409, v+16)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i0 {
		N = cW
		goto U
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i1
	if i1 != 0 {
		N = cW
		goto U
	}
	Fn2323(m, at)
	a = m.M
	N = cW
	goto U
d6:
	cX = Fn6282(m, l0, l1, N, l2)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i2 {
		O = cX
		goto n
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i3
	if i3 != 0 {
		O = cX
		goto n
	}
	Fn2323(m, N)
	a = m.M
	O = cX
	goto n
ea:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = au
	i5 = 5
	i6 = 66
	goto eb
d9:
	i7 = 0
	cY = m.G0
	i8 = *(*int32)(unsafe.Add(a, _consts[0]))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+788)))
	if uint32(i9) <= uint32(cY) {
		cZ = i7
		goto aO
	}
	if uint32(cY) < uint32(i9+-16384) {
		cZ = i7
		goto aO
	}
	q1 = Fn4010(m, i8, 16796835)
	a = m.M
	cZ = base.B2i32(q1 != 0)
aO:
	m.G0 = cY
	if cZ != 0 {
		c = -1
		goto a
	}
	if d != 19611248 {
		goto ec
	}
	q2 = Fn6272(m, l0, l1, l2)
	a = m.M
	e = 0
	h = q2
b:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bn == 0 {
		goto V
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kw {
		goto V
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kx
	if kx != 0 {
		goto V
	}
	Fn2323(m, bn)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ky {
		goto W
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kz
	if kz != 0 {
		goto W
	}
	Fn2323(m, e)
	a = m.M
W:
	c = h
	goto a
ec:
	if d == 19634640 {
		q3 = Fn6273(m, l0, l1, l2)
		a = m.M
		e = 0
		h = q3
		goto b
	}
	if d == 19635216 {
		q4 = Fn6274(m, l0, l1, l2)
		a = m.M
		e = 0
		h = q4
		goto b
	}
	if d == 19608672 {
		q5 = Fn6275(m, l0, l1, l2)
		a = m.M
		e = 0
		h = q5
		goto b
	}
	if d == 19637168 {
		q6 = Fn6276(m, l0, l1, l2)
		a = m.M
		e = 0
		h = q6
		goto b
	}
	if d != 19573120 {
		goto ed
	}
	q7 = m.G0
	y = q7 - 48
	m.G0 = y
	q8 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 4 < q8 {
		goto ee
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if q9 != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 19573120
	ra = Fn5125(m, 17019502, y)
	a = m.M
	P = ra
X:
	if P != 0 {
		goto eg
	}
	Q = -1
o:
	m.G0 = y + 48
	e = 0
	h = Q
	goto b
ed:
	if d != 19631904 {
		goto eh
	}
	rf = m.G0
	q = rf - 48
	m.G0 = q
	rg = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 4 < rg {
		goto ei
	}
	rh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4467(m, rh, 16981498)
	a = m.M
	c3 = -1
aP:
	m.G0 = q + 48
	e = 0
	h = c3
	goto b
ee:
	je = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if c2 < 0 {
		Q = je
		goto o
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = c2
	rc = 150
	*(*uint8)(unsafe.Add(a, uint32(y)+39)) = uint8(rc)
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = jf
	rd = Fn6284(m, l1, y+39, 9, rb, c2, l2)
	a = m.M
	if rd < jf {
		Q = je
		goto o
	}
	re = Fn6285(m, l1, l2)
	a = m.M
	Q = re
	goto o
ef:
	av = Fn804(m, l2)
	a = m.M
	if av == 0 {
		Q = -1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 19573120
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = av
	c0 = Fn5125(m, 17019417, y+16)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ja {
		P = c0
		goto X
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jb
	if jb != 0 {
		P = c0
		goto X
	}
	Fn2323(m, av)
	a = m.M
	P = c0
	goto X
eg:
	c1 = Fn6282(m, l0, l1, P, l2)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jc {
		Q = c1
		goto o
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jd
	if jd != 0 {
		Q = c1
		goto o
	}
	Fn2323(m, P)
	a = m.M
	Q = c1
	goto o
eh:
	jn = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if jn == 0 {
		goto Y
	}
	c4 = Fn903(m, jn, l2)
	a = m.M
	if c4 == 0 {
		goto Z
	}
	if c4 != 19620436 {
		K = c4
		goto aQ
	}
	jo = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < jo {
		goto Y
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = jp
	if jp != 0 {
		goto Y
	}
	Fn2323(m, 19620436)
	a = m.M
Y:
	if d != 19638356 {
		goto ej
	}
	ru = m.G0
	z = ru - 48
	m.G0 = z
	if l2 != 19619832 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(z))) = 19638356
	ax = Fn5125(m, 17018031, z)
	a = m.M
	if ax != 0 {
		goto el
	}
	t = -1
d:
	m.G0 = z + 48
	e = 0
	h = t
	goto b
ei:
	ri = Fn524(m, l2, q+4, 284)
	a = m.M
	if ri != 0 {
		c3 = -1
		goto aP
	}
	rj = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if rj != 0 {
		goto em
	}
	rk = Fn525(m, q+4, 65)
	a = m.M
	if rk != 0 {
		goto en
	}
em:
	rl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4467(m, rl, 16846790)
	a = m.M
aR:
	ag = -1
t:
	Fn519(m, q+4)
	a = m.M
	c3 = ag
	goto aP
en:
	jg = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if jg == 0 {
		goto eo
	}
	aw = Fn903(m, jg, l2)
	a = m.M
	if aw == 0 {
		goto aR
	}
	jh = Fn2345(m, aw)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ji {
		goto aS
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jj
	if jj != 0 {
		goto aS
	}
	Fn2323(m, aw)
	a = m.M
aS:
	switch jh + 1 {
	case 0:
		ag = jh
		goto t
	case 1:
		goto ep
	default:
	}
eo:
	jk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if rm == 0 {
		goto eq
	}
	rn = Fn6290(m, l1, l2, jl, jk)
	a = m.M
	ag = rn
	goto t
ep:
	rp = 151
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(rp)
	jm = -1
	rq = Fn6267(m, l1, q+3, 1)
	a = m.M
	if rq <= jm {
		ag = jm
		goto t
	}
	rr = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if rr == 0 {
		goto er
	}
	rs = 152
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(rs)
	rt = Fn6267(m, l1, q+2, 1)
	a = m.M
	if rt < 0 {
		goto aR
	}
er:
	ag = 0
	goto t
eq:
	ro = Fn6291(m, l1, l2, jl, jk)
	a = m.M
	ag = ro
	goto t
Z:
	e = 0
	h = -1
	goto b
aT:
	kv = 0
	sd = Fn6281(m, l0, l1, l2, kv)
	a = m.M
	e = kv
	h = sd
	goto b
es:
	sb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	sc = Fn4454(m, sb, 16798797, b+16)
	a = m.M
	e = dg
	h = bh
	goto b
aQ:
	rU = *(*int32)(unsafe.Add(a, uint32(K+4)))
	j1 = *(*int32)(unsafe.Add(a, uint32(rU+84)))
	if j1&268435456 == 0 {
		goto et
	}
	rV = Fn6281(m, l0, l1, l2, K)
	a = m.M
	e = K
	h = rV
	goto b
ej:
	if d == 19605664 {
		goto aT
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if be != 0 {
		goto eu
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	rw = m.G0
	V = rw - 16
	m.G0 = V
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	if c9 == 19614240 {
		goto aa
	}
	rx = *(*int32)(unsafe.Add(a, uint32(c9+84)))
	if rx&536870912 != 0 {
		goto aa
	}
	ry = Fn2866(m, c9, 19614240)
	a = m.M
	if ry != 0 {
		goto aa
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	A = 0
u:
	m.G0 = V + 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto ev
	}
	jG = 0
	rG = *(*int32)(unsafe.Add(a, _consts[0]))
	jH = *(*int32)(unsafe.Add(a, uint32(rG+88)))
	if jH == jG {
		jI = jG
		goto ew
	}
	rH = *(*int32)(unsafe.Add(a, uint32(jH+4)))
	jI = rH
ew:
	if jI != 0 {
		goto Z
	}
ex:
	jS = 19638356
	da = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if da != 0 {
		goto ey
	}
	db = d
ez:
	if db != jS {
		goto eA
	}
	de = 1
aU:
	if de != 0 {
		goto aT
	}
	df = 0
	bh = -1
	rN = Fn2340(m, l2, 19702856, b+72)
	a = m.M
	if rN < df {
		e = df
		h = bh
		goto b
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if rO == 0 {
		goto eB
	}
	rP = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aA = Fn1784(m, rP)
	a = m.M
	if aA == 0 {
		e = df
		h = bh
		goto b
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rR = Fn903(m, rQ, aA)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jY {
		goto aV
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jZ
	if jZ != 0 {
		goto aV
	}
	Fn2323(m, aA)
	a = m.M
aV:
	bi = rR
aW:
	if bi == 0 {
		goto Z
	}
	K = bi
	goto aQ
ek:
	if l2 != 19635696 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 19635908
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 19638356
	ay = Fn5125(m, 17018031, z+16)
	a = m.M
	if ay != 0 {
		goto eD
	}
	t = -1
	goto d
el:
	c5 = Fn6282(m, l0, l1, ax, 19619832)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jq {
		t = c5
		goto d
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jr
	if jr != 0 {
		t = c5
		goto d
	}
	Fn2323(m, ax)
	a = m.M
	t = c5
	goto d
eC:
	if l2 != 19620224 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = 19620436
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = 19638356
	az = Fn5125(m, 17018031, z+32)
	a = m.M
	if az != 0 {
		goto eF
	}
	t = -1
	goto d
eD:
	c6 = Fn6282(m, l0, l1, ay, 19635696)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < js {
		t = c6
		goto d
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jt
	if jt != 0 {
		t = c6
		goto d
	}
	Fn2323(m, ay)
	a = m.M
	t = c6
	goto d
eE:
	rv = Fn6281(m, l0, l1, l2, 0)
	a = m.M
	t = rv
	goto d
eF:
	c7 = Fn6282(m, l0, l1, az, 19620224)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ju {
		t = c7
		goto d
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jv
	if jv != 0 {
		t = c7
		goto d
	}
	Fn2323(m, az)
	a = m.M
	t = c7
	goto d
aX:
	jP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jP {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jP + 1
eG:
	rL = Fn903(m, jO, l2)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jQ {
		goto aY
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = jR
	if jR != 0 {
		goto aY
	}
	Fn2323(m, l2)
	a = m.M
aY:
	bi = rL
	goto aW
aZ:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jN == 0 {
		goto ex
	}
	jO = jN
	goto aX
eu:
	jK = b + 72
	jL = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if jL == 19611248 {
		goto eH
	}
	if jL != 19614240 {
		goto eI
	}
eH:
	rI = Fn1954(m, be, d, jK)
	a = m.M
	bg = rI
ab:
	if 0 <= bg {
		goto aZ
	}
	e = 0
	h = -1
	goto b
aa:
	rz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if rz != 19646544 {
		goto eJ
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if jw != -1 {
		jF = jw
		goto a0
	}
eJ:
	jx = Fn2347(m, d)
	a = m.M
	if jx != -1 {
		jF = jx
		goto a0
	}
	bf = 0
	ah = Fn4477(m)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	jy = *(*int32)(unsafe.Add(a, _consts[15]))
	if rA == jy {
		goto eK
	}
	Fn4456(m, ah)
	a = m.M
	A = bf
	goto u
a0:
	rE = Fn1934(m, c8, d, jF, V+12)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = rF
	goto u
eK:
	jz = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	if jz != 19614240 {
		goto eL
	}
	jB = 17017318
	jC = jy
eM:
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ah
	rD = Fn4454(m, jC, jB, V)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jD {
		A = bf
		goto u
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jE
	if jE != 0 {
		A = bf
		goto u
	}
	Fn2323(m, ah)
	a = m.M
	A = bf
	goto u
eL:
	rB = Fn2866(m, jz, 19614240)
	a = m.M
	if rB != 0 {
		goto eN
	}
	jA = 17017359
eO:
	rC = *(*int32)(unsafe.Add(a, _consts[15]))
	jB = jA
	jC = rC
	goto eM
eN:
	jA = 17017318
	goto eO
ev:
	jJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jJ {
		jO = A
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jJ + 1
	goto aZ
eI:
	jM = Fn506(m, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM
	if jM != 0 {
		bg = 1
		goto ab
	}
	rJ = *(*int32)(unsafe.Add(a, _consts[8]))
	rK = Fn4474(m, rJ)
	a = m.M
	if rK == 0 {
		bg = -1
		goto ab
	}
	Fn4479(m)
	a = m.M
	bg = 0
	goto ab
ac:
	de = dd
	goto aU
ey:
	jU = 0
	jV = *(*int32)(unsafe.Add(a, uint32(da+8)))
	if jV < 1 {
		dd = jU
		goto ac
	}
	dc = da + 16
	jW = jV
eP:
	rM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if rM == jS {
		goto eQ
	}
	jX = jW + -1
	if jX == 0 {
		dd = jU
		goto ac
	}
	dc = dc + 4
	jW = jX
	goto eP
eR:
	dd = 0
	goto ac
eA:
	jT = *(*int32)(unsafe.Add(a, uint32(db+128)))
	if jT != 0 {
		db = jT
		goto ez
	}
	goto eR
eQ:
	de = 1
	goto aU
eB:
	dg = 0
	rS = Fn2340(m, l2, 19702824, b+72)
	a = m.M
	if rS < dg {
		e = dg
		h = bh
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j0 == 0 {
		goto es
	}
	rT = Fn888(m, j0)
	a = m.M
	bi = rT
	goto aW
et:
	if j1&67108864 != 0 {
		goto eS
	}
	rW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	rX = Fn4454(m, rW, 16953388, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	j2 = b + 32
	j3 = 0
	rY = m.G0
	dh = rY - 16
	m.G0 = dh
	rZ = *(*int32)(unsafe.Add(a, _consts[0]))
	j4 = rZ + 88
	ai = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j3
	if ai == j3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = j2
	aB = Fn3324(m, 16798770, j2)
	a = m.M
	if aB == 0 {
		goto a1
	}
	r0 = Fn1241(m, ai, aB)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j5 {
		goto a2
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j6
	if j6 != 0 {
		goto a2
	}
	Fn2323(m, aB)
	a = m.M
a2:
	if r0 < 0 {
		goto a1
	}
	r1 = 0
	r2 = *(*int32)(unsafe.Add(a, _consts[0]))
	j7 = r2 + 88
	bj = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = ai
	if bj == r1 {
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j8 {
		goto e
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j9
	if j9 != 0 {
		goto e
	}
	Fn2323(m, bj)
	a = m.M
e:
	m.G0 = dh + 16
	e = K
	h = -1
	goto b
eS:
	kg = -1
	r4 = Fn6282(m, l0, l1, K, l2)
	a = m.M
	if r4 <= kg {
		goto eT
	}
	e = K
	h = 0
	goto b
a1:
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	ka = di + 88
	W = *(*int32)(unsafe.Add(a, uint32(ka)))
	if W == 0 {
		*(*int32)(unsafe.Add(a, uint32(ka))) = ai
		goto e
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if r3 == 0 {
		goto eU
	}
	dj = di + 88
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(dj))) = kb
	Fn1187(m, W, ai)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = W
	if bk == kb {
		goto e
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kc {
		goto e
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kd
	if kd != 0 {
		goto e
	}
	Fn2323(m, bk)
	a = m.M
	goto e
eU:
	*(*int32)(unsafe.Add(a, uint32(di+88))) = ai
	ke = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ke {
		goto e
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kf
	if kf != 0 {
		goto e
	}
	Fn2323(m, W)
	a = m.M
	goto e
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	kh = b + 64
	ki = 0
	r5 = m.G0
	dk = r5 - 16
	m.G0 = dk
	r6 = *(*int32)(unsafe.Add(a, _consts[0]))
	kj = r6 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = ki
	if aj == ki {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = kh
	aC = Fn3324(m, 16798770, kh)
	a = m.M
	if aC == 0 {
		goto a3
	}
	r7 = Fn1241(m, aj, aC)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kk {
		goto a4
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kl
	if kl != 0 {
		goto a4
	}
	Fn2323(m, aC)
	a = m.M
a4:
	if r7 < 0 {
		goto a3
	}
	r8 = 0
	r9 = *(*int32)(unsafe.Add(a, _consts[0]))
	km = r9 + 88
	bl = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(km))) = aj
	if bl == r8 {
		goto f
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kn {
		goto f
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ko
	if ko != 0 {
		goto f
	}
	Fn2323(m, bl)
	a = m.M
f:
	m.G0 = dk + 16
	e = K
	h = kg
	goto b
a3:
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	kp = dl + 88
	X = *(*int32)(unsafe.Add(a, uint32(kp)))
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(kp))) = aj
		goto f
	}
	sa = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if sa == 0 {
		goto eV
	}
	dm = dl + 88
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(dm))) = kq
	Fn1187(m, X, aj)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = X
	if bm == kq {
		goto f
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kr {
		goto f
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ks
	if ks != 0 {
		goto f
	}
	Fn2323(m, bm)
	a = m.M
	goto f
eV:
	*(*int32)(unsafe.Add(a, uint32(dl+88))) = aj
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kt {
		goto f
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ku
	if ku != 0 {
		goto f
	}
	Fn2323(m, X)
	a = m.M
	goto f
}
func Fn6269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, b, ap, i, H, w, aq, c, r, ar, as, at, s, t, I, J int32
	var K, x, n, L, o, N, au, y, av, z, j, O, P, aw, Q, A int32
	var h, ax, R, S, T, B, ay, d, u, az, aA, aB, k, U, V, f int32
	var C, W, X, Y, p, Z, aa, aC, aD, e, aE, D, ab, q, aF, aG int32
	var aH, ac, aI, ad, E, ae, F, af, aJ, aK, aL, ag, aM, aN, v, aO int32
	var ah, ai, aP, aj, aQ, ak, al, aR, am, aS, aT, aU, an, aV, aW, aX int32
	var aY, G, aZ, l, g int32
	_, _ = aK, aV
	ao = m.G0
	b = ao - 48
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 2 < ap {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19575216
	H = 17019502
	w = 0
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	r = Fn5126(m, H, w)
	a = m.M
	if r < w {
		s = w
		goto c
	}
	if r != 0 {
		goto m
	}
	s = 19619644
c:
	m.G0 = c + 16
	f = s
d:
	if f != 0 {
		goto n
	}
	g = -1
a:
	m.G0 = b + 48
	return g
k:
	Y = -1
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if p < 0 {
		g = Y
		goto a
	}
	if 255 < uint32(p) {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(p)
	Z = 2
	aa = 67
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(aa)
	aC = Fn6284(m, l1, b+39, Z, l2+16, p, l2)
	a = m.M
	if aC < 0 {
		g = Y
		goto a
	}
	aD = m.G0
	e = aD - 48
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if aE != 0 {
		l = 0
		goto b
	}
	D = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	aF = Fn6295(m, ab, l2, q)
	a = m.M
	if aF < 0 {
		l = D
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if aG < 4 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if aH != 0 {
		goto r
	}
	E = 1
	ae = 0
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	af = F + E
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if af <= aJ {
		v = F
		goto g
	}
	if F < E^1073741823 {
		goto t
	}
	aK = Fn4493(m)
	a = m.M
	l = D
b:
	m.G0 = e + 48
	g = l
	goto a
l:
	t = l2 + 16
	switch i {
	case 0:
		A = 19697544
		goto e
	case 1:
		goto u
	default:
	}
	x = t + i
	n = t
v:
	L = 127
	if uint32(x) <= uint32(n) {
		z = L
		goto h
	}
	if n&3 == 0 {
		goto w
	}
	y = n
x:
	av = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -1 < av {
		n = y + 1
		goto v
	}
y:
	z = 255
h:
	j = Fn3297(m, i, z)
	a = m.M
	if j != 0 {
		goto z
	}
	h = 0
i:
	if h != 0 {
		goto A
	}
	g = -1
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	if r == 1 {
		as = Fn5127(m, c+8, c+4)
		a = m.M
		s = as
		goto c
	}
	at = Fn5128(m, c+8, c+4, 0, r)
	a = m.M
	s = at
	goto c
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19715412
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	R = 17019409
	S = 16
	T = b + S
	B = 0
	ay = m.G0
	d = ay - S
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	u = Fn5126(m, R, B)
	a = m.M
	if u < B {
		k = B
		goto f
	}
	if u != 0 {
		goto B
	}
	k = 19619644
f:
	m.G0 = d + 16
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		f = k
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		f = k
		goto d
	}
	Fn2323(m, h)
	a = m.M
	f = k
	goto d
e:
	h = A
	goto i
u:
	I = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	J = I & 255
	if I < 0 {
		goto C
	}
	K = J*24 + 19724404
D:
	h = K
	goto i
C:
	K = J<<5 + 19723380
	goto D
w:
	o = n
E:
	N = o + 4
	if uint32(x) < uint32(N) {
		goto F
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if au&-2139062144 == 0 {
		o = N
		goto E
	}
	goto y
F:
	if o == x {
		z = L
		goto h
	}
	y = o
	goto x
z:
	O = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if O&32 == 0 {
		goto G
	}
	if O&64 != 0 {
		goto H
	}
	P = 28
I:
	Q = j + P
J:
	if i == 0 {
		A = j
		goto e
	}
	base.MemoryCopy(m, Q, t, i)
	A = j
	goto e
G:
	aw = *(*int32)(unsafe.Add(a, uint32(j+28)))
	Q = aw
	goto J
H:
	P = 20
	goto I
B:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	if u == 1 {
		aA = Fn5127(m, d+8, d+4)
		a = m.M
		k = aA
		goto f
	}
	aB = Fn5128(m, d+8, d+4, 0, u)
	a = m.M
	k = aB
	goto f
n:
	C = Fn6282(m, l0, l1, f, l2)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		g = C
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		g = C
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = C
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Z = 5
	aa = 66
	goto p
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if aT != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	aU = 112
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aU)
	an = e + 16
	aV = Fn5146(m, an|1, 29, 17035074, e)
	a = m.M
	aW = Fn9540(m, an)
	a = m.M
	G = aW
j:
	aZ = Fn6267(m, l1, e+16, G)
	a = m.M
	l = aZ >> 31
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aI = base.B2i32(ac == -1)
	if ac == -1 {
		goto L
	}
	ad = 1
M:
	E = ad
	ae = aI
	goto s
L:
	ad = 10
	goto M
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ah = aO + 16
	if ae == 0 {
		al = v
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = v
	ai = ah + v
	aP = -2
	*(*uint8)(unsafe.Add(a, uint32(ai)+8)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(ai))) = -72340172838076674
	aj = l1 + 36
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aQ + 9
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = ak
N:
	aR = 148
	*(*uint8)(unsafe.Add(a, uint32(ah+al))) = uint8(aR)
	am = l1 + 36
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
	l = 0
	goto b
t:
	aL = base.I32_div_s(af, int32(2))
	ag = aL * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = ag
	aM = Fn817(m, l1+32, ag)
	a = m.M
	if aM < 0 {
		l = D
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	v = aN
	goto g
K:
	if !(255 < q) {
		*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(q)
		aX = 113
		*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aX)
		G = 2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = q
	aY = 114
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aY)
	G = 5
	goto j
}
func Fn6272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var df, b, dg, dh, s, aD, aE, di, aF, aG, dj, aH, i, dk, aI, dl int32
	var dm, dn, do, dp, dq, aJ, aK, aL, aM, V, aN, dr, aO, ds, aP, W int32
	var aQ, X, aR, dt, du, dv, dw, aS, Y, aT, Z, aU, aV, dx, B, dy int32
	var aW, aX, dz, aY, dA, aZ, a0, dB, a1, dC, a2, dD, a3, aa, a4, ab int32
	var a5, dE, dF, dG, dH, a6, ac, a7, ad, a8, a9, dI, C, dJ, ae, ba int32
	var dK, bb, dL, bc, bd, dM, af, dN, dO, dP, be, dQ, h, dR, ag, bf int32
	var t, dS, dT, dU, bg, dV, bh, ah, bi, ai, bj, dW, dX, dY, bk, dZ int32
	var d0, D, d1, bl, bm, d2, bn, d3, bo, bp, d4, bq, d5, d6, d7, br int32
	var d8, d9, ea, eb, aj, ec, n, ak, ed, ee, o, bs, bt, ef, d, eg int32
	var E, eh, ei, ej, ek, el, bu, em, bv, en, eo, bw, ep, eq, u, F int32
	var e, bx, f, G, H, I, er, by, bz, bA, bB, es, bC, et, eu, bD int32
	var ev, v, bE, bF, J, bG, bH, ew, bI, ex, bJ, al, bK, am, bL, ey int32
	var ez, eA, eB, bM, bN, an, bO, bP, eC, K, eD, bQ, bR, eE, bS, eF int32
	var bT, bU, eG, bV, eH, eI, bW, eJ, bX, ao, bY, ap, bZ, eK, eL, eM int32
	var eN, b0, b1, aq, b2, b3, eO, L, eP, b4, b5, eQ, eR, b6, b7, eS int32
	var eT, ar, eU, b8, b9, ca, cb, eV, cc, eW, eX, cd, eY, w, ce, cf int32
	var N, cg, ch, ci, as, eZ, cj, e0, ck, at, cl, au, cm, e1, e2, e3 int32
	var e4, cn, co, av, cp, cq, e5, O, e6, cr, cs, e7, e8, ct, cu, e9 int32
	var fa, fb, fc, fd, fe, cv, cw, ff, aw, fg, cx, p, x, fh, cy, cz int32
	var fi, fj, cA, P, cB, cC, ax, cD, k, fk, ay, cE, Q, cF, cG, cH int32
	var cI, R, cJ, cK, cL, S, cM, az, cN, y, l, cO, cP, q, cQ, cR int32
	var fl, g, fm, T, fn, fo, fp, fq, fr, cS, fs, cT, ft, fu, cU, fv int32
	var cV, aA, cW, aB, cX, cY, cZ, c, fw, c0, c1, j, c2, fx, z, fy int32
	var c3, c4, r, fz, c5, c6, fA, c7, fB, c8, c9, fC, da, aC, db, dc int32
	var fD, A, dd, de, U int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = do, dv, dG, dX, d8, el, ep, er, eA, eM, e3, fe, fr, fv, fC
	df = m.G0
	b = df - 32
	m.G0 = b
	dg = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if dg == 0 {
		goto s
	}
	dh = m.G0
	s = dh - 16
	m.G0 = s
	aD = 1
	aE = l1 + 68
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = di + aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF < 50 {
		V = aD
		goto t
	}
	aG = l1 + 80
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dj != 0 {
		goto M
	}
	aH = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH == 0 {
		goto c
	}
M:
	i = Fn1809(m, l2)
	a = m.M
	if i == 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	aI = Fn2016(m, dk, i)
	a = m.M
	if aI < 1 {
		goto N
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	dn = *(*int32)(unsafe.Add(a, _consts[21]))
	do = Fn4454(m, dn, 16850849, s)
	a = m.M
O:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l1+68))) = -1
	V = 0
t:
	m.G0 = s + 16
	if V != 0 {
		goto s
	}
	c = -1
a:
	fw = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if fw == 0 {
		U = c
		goto f
	}
	c0 = l1 + 68
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1 + -1
	if c1 < 50 {
		U = c
		goto f
	}
	j = Fn1785(m, l2)
	a = m.M
	if j == 0 {
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	fx = m.G0
	z = fx - 16
	m.G0 = z
	fy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if fy != 19646544 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if c3 != -1 {
		dc = c3
		goto u
	}
Q:
	c4 = Fn2347(m, j)
	a = m.M
	if c4 != -1 {
		dc = c4
		goto u
	}
	r = Fn4477(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c5 = *(*int32)(unsafe.Add(a, _consts[15]))
	if fz == c5 {
		goto R
	}
	Fn4456(m, r)
	a = m.M
	A = -1
e:
	m.G0 = z + 16
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto v
	}
	Fn2323(m, j)
	a = m.M
v:
	if -1 < A {
		U = c
		goto f
	}
P:
	U = -1
f:
	m.G0 = b + 32
	return U
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	dr = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if dr == 0 {
		goto S
	}
	if aN != 0 {
		goto T
	}
	W = 1
	aQ = 0
U:
	X = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aR = X + W
	dt = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aR <= dt {
		B = X
		goto w
	}
	if X < W^1073741823 {
		goto V
	}
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = Fn1228(m, du)
	a = m.M
	c = -1
	goto a
N:
	if aI != 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dq = Fn1964(m, dp, i, 19619644)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto x
	}
	Fn2323(m, i)
	a = m.M
x:
	if dq != 0 {
		goto c
	}
	V = 1
	goto t
y:
	be = 0
	dQ = m.G0
	h = dQ - 48
	m.G0 = h
	dR = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if dR != 0 {
		n = be
		goto d
	}
	ag = -1
	bf = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	t = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	dS = Fn6295(m, bf, l2, t)
	a = m.M
	if dS < 0 {
		n = ag
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if dT < 4 {
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if dU != 0 {
		goto X
	}
	ah = 1
	bi = 0
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bj = ai + ah
	dW = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bj <= dW {
		D = ai
		goto z
	}
	if ai < ah^1073741823 {
		goto Z
	}
	dX = Fn4493(m)
	a = m.M
	n = ag
d:
	m.G0 = h + 48
	if 0 <= n {
		goto aa
	}
	c = -1
	goto a
S:
	if aN != 0 {
		goto ab
	}
	aa = 2
	a4 = 0
ac:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a5 = ab + aa
	dE = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if a5 <= dE {
		C = ab
		goto A
	}
	if ab < aa^1073741823 {
		goto ad
	}
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = Fn1228(m, dF)
	a = m.M
	c = -1
	goto a
T:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ds = base.B2i32(aO == -1)
	if aO == -1 {
		goto ae
	}
	aP = 1
af:
	W = aP
	aQ = ds
	goto U
ae:
	aP = 10
	goto af
w:
	dy = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aW = dy + 16
	if aQ == 0 {
		a0 = B
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = B
	aX = aW + B
	dz = -2
	*(*uint8)(unsafe.Add(a, uint32(aX)+8)) = uint8(dz)
	*(*int64)(unsafe.Add(a, uint32(aX))) = -72340172838076674
	aY = l1 + 36
	dA = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = dA + 9
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = aZ
ag:
	dB = 125
	*(*uint8)(unsafe.Add(a, uint32(aW+a0))) = uint8(dB)
	a1 = l1 + 36
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC + 1
	goto y
V:
	dw = base.I32_div_s(aR, int32(2))
	aS = dw * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aS
	Y = l1 + 32
	aT = Fn816(m, Y, aS)
	a = m.M
	if -1 < aT {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV
	if aV != 0 {
		goto g
	}
	Fn2323(m, Z)
	a = m.M
g:
	if !(0 <= aT) {
		c = -1
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	B = dx
	goto w
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	dD = base.B2i32(a2 == -1)
	if a2 == -1 {
		goto ah
	}
	a3 = 2
ai:
	aa = a3
	a4 = dD
	goto ac
ah:
	a3 = 11
	goto ai
A:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ae = dJ + 16
	if a4 == 0 {
		bd = C
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = C
	ba = ae + C
	dK = -2
	*(*uint8)(unsafe.Add(a, uint32(ba)+8)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(ba))) = -72340172838076674
	bb = l1 + 36
	dL = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = dL + 9
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = bc
aj:
	dM = 40
	*(*uint8)(unsafe.Add(a, uint32(ae+bd))) = uint8(dM)
	af = l1 + 36
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	dO = 100
	*(*uint8)(unsafe.Add(a, uint32(ae+dN+1))) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = dP + 2
	goto y
ad:
	dH = base.I32_div_s(a5, int32(2))
	a6 = dH * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = a6
	ac = l1 + 32
	a7 = Fn816(m, ac, a6)
	a = m.M
	if -1 < a7 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a9
	if a9 != 0 {
		goto h
	}
	Fn2323(m, ad)
	a = m.M
h:
	if !(0 <= a7) {
		c = -1
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	C = dI
	goto A
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ak == 0 {
		c = be
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ed != 19611248 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if ee < 1 {
		goto B
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(o+788)))
	if uint32(bs) <= uint32(b) {
		u = ak
		goto C
	}
	if uint32(b) < uint32(bs+-16384) {
		u = ak
		goto C
	}
	bt = 16796835
	ef = m.G0
	d = ef - 112
	m.G0 = d
	eg = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if uint32(d) < uint32(eg) {
		goto ak
	}
	E = o + 44
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if eh != 0 {
		bv = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	ei = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bt
	ej = base.I32_div_s(ei-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ej
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	el = Fn4459(m, o, ek, 16832682, d+16)
	a = m.M
	bu = -1
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = em + bu
	bv = bu
al:
	m.G0 = d + 112
	if bv != 0 {
		c = -1
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	u = eq
C:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	e = l1 + 32
	bx = l1 + 52
	f = l1 + 36
	G = l1 + 40
	H = l1 + 56
	I = F
am:
	if u-I != 1 {
		goto an
	}
	er = Fn1938(m, l2, b+20, b+28, b+24, 0)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB + 1
ap:
	es = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bC = 0
	et = Fn6265(m, l0, l1, es, bC)
	a = m.M
	if et < bC {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = 0
	ev = Fn6265(m, l0, l1, eu, bD)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ev < bD {
		cv = v
		goto D
	}
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto j
	}
	Fn2323(m, v)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto k
	}
	Fn2323(m, J)
	a = m.M
k:
	ew = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ew != 0 {
		goto aq
	}
	al = 1
	bK = 0
ar:
	am = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bL = am + al
	ey = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bL <= ey {
		K = am
		goto E
	}
	if am < al^1073741823 {
		goto as
	}
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = Fn1228(m, ez)
	a = m.M
	c = -1
	goto a
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if d6 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	d7 = 112
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(d7)
	br = h + 16
	d8 = Fn5146(m, br|1, 29, 17035074, h)
	a = m.M
	d9 = Fn9540(m, br)
	a = m.M
	aj = d9
F:
	ec = Fn6267(m, l1, h+16, aj)
	a = m.M
	n = ec >> 31
	goto d
X:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	dV = base.B2i32(bg == -1)
	if bg == -1 {
		goto au
	}
	bh = 1
av:
	ah = bh
	bi = dV
	goto Y
au:
	bh = 10
	goto av
z:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bl = d1 + 16
	if bi == 0 {
		bp = D
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = D
	bm = bl + D
	d2 = -2
	*(*uint8)(unsafe.Add(a, uint32(bm)+8)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(bm))) = -72340172838076674
	bn = l1 + 36
	d3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = d3 + 9
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	bp = bo
aw:
	d4 = 148
	*(*uint8)(unsafe.Add(a, uint32(bl+bp))) = uint8(d4)
	bq = l1 + 36
	d5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d5 + 1
	n = 0
	goto d
Z:
	dY = base.I32_div_s(bj, int32(2))
	bk = dY * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = bk
	dZ = Fn817(m, l1+32, bk)
	a = m.M
	if dZ < 0 {
		n = ag
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	D = d0
	goto z
at:
	if !(255 < t) {
		*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(t)
		ea = 113
		*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ea)
		aj = 2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = t
	eb = 114
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(eb)
	aj = 5
	goto F
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	y = Fn920(m, 19714744, b+28, -2147483647, 0)
	a = m.M
	if y != 0 {
		goto ax
	}
	c = -1
	goto a
ak:
	en = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bt
	eo = base.I32_div_s(en-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = eo
	bw = d + 32
	ep = Fn9512(m, bw, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cJ {
		goto l
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cK
	if cK != 0 {
		goto l
	}
	Fn2323(m, R)
	a = m.M
l:
	cL = -1
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == 0 {
		c = cL
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		c = cL
		goto a
	}
	az = -1
	cN = cM + az
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	if cN != 0 {
		c = az
		goto a
	}
	Fn2323(m, S)
	a = m.M
	c = az
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	cw = 0
	ff = m.G0
	aw = ff - 16
	m.G0 = aw
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = fg + 88
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw
	if p == cw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	x = Fn3324(m, 16960675, b)
	a = m.M
	if x == 0 {
		goto G
	}
	fh = Fn1241(m, p, x)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto H
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto H
	}
	Fn2323(m, x)
	a = m.M
H:
	if fh < 0 {
		goto G
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = fj + 88
	P = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = p
	if P == fi {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cB {
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cC
	if cC != 0 {
		goto b
	}
	Fn2323(m, P)
	a = m.M
b:
	m.G0 = aw + 16
	goto i
ay:
	c = 0
	goto a
an:
	eI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eI != 0 {
		goto az
	}
	ao = 1
	bY = 0
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = ap + ao
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if bZ <= eK {
		L = ap
		goto I
	}
	if ap < ao^1073741823 {
		goto aB
	}
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = Fn1228(m, eL)
	a = m.M
	c = -1
	goto a
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ex = base.B2i32(bI == -1)
	if bI == -1 {
		goto aC
	}
	bJ = 1
aD:
	al = bJ
	bK = ex
	goto ar
aC:
	bJ = 10
	goto aD
E:
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = eD + 16
	if bK == 0 {
		bU = K
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = K
	bR = bQ + K
	eE = -2
	*(*uint8)(unsafe.Add(a, uint32(bR)+8)) = uint8(eE)
	*(*int64)(unsafe.Add(a, uint32(bR))) = -72340172838076674
	bS = l1 + 36
	eF = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eF + 9
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = bT
aE:
	eG = 115
	*(*uint8)(unsafe.Add(a, uint32(bQ+bU))) = uint8(eG)
	bV = l1 + 36
	eH = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = eH + 1
	c = 0
	goto a
as:
	eB = base.I32_div_s(bL, int32(2))
	bM = eB * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = bM
	bN = Fn816(m, e, bM)
	a = m.M
	if -1 < bN {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bP
	if bP != 0 {
		goto m
	}
	Fn2323(m, an)
	a = m.M
m:
	if !(0 <= bN) {
		c = -1
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	K = eC
	goto E
az:
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	eJ = base.B2i32(bW == -1)
	if bW == -1 {
		goto aF
	}
	bX = 1
aG:
	ao = bX
	bY = eJ
	goto aA
aF:
	bX = 10
	goto aG
I:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = eP + 16
	if bY == 0 {
		b7 = L
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = L
	b5 = b4 + L
	eQ = -2
	*(*uint8)(unsafe.Add(a, uint32(b5)+8)) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint32(b5))) = -72340172838076674
	eR = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = eR + 9
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	b7 = b6
aH:
	eS = 40
	*(*uint8)(unsafe.Add(a, uint32(b4+b7))) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eT + 1
	ar = 0
aI:
	eU = Fn1938(m, l2, b+20, b+28, b+24, 0)
	a = m.M
	if eU == 0 {
		goto aJ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 + 1
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb + 1
aL:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cc = 0
	eW = Fn6265(m, l0, l1, eV, cc)
	a = m.M
	if eW < cc {
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cd = 0
	eY = Fn6265(m, l0, l1, eX, cd)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eY < cd {
		cv = w
		goto D
	}
	if w == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto n
	}
	Fn2323(m, w)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto o
	}
	Fn2323(m, N)
	a = m.M
o:
	ci = ar + 1
	if ci != 1000 {
		ar = ci
		goto aI
	}
	as = I + 1000
aM:
	eZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eZ != 0 {
		goto aN
	}
	at = 1
	cl = 0
aO:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = au + at
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if cm <= e1 {
		O = au
		goto J
	}
	if au < at^1073741823 {
		goto aP
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = Fn1228(m, e2)
	a = m.M
	c = -1
	goto a
aB:
	eN = base.I32_div_s(bZ, int32(2))
	b0 = eN * 3
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	b1 = Fn816(m, e, b0)
	a = m.M
	if -1 < b1 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b3
	if b3 != 0 {
		goto p
	}
	Fn2323(m, aq)
	a = m.M
p:
	if !(0 <= b1) {
		c = -1
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	L = eO
	goto I
aJ:
	as = I + ar
	goto aM
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(H)))
	e0 = base.B2i32(cj == -1)
	if cj == -1 {
		goto aQ
	}
	ck = 1
aR:
	at = ck
	cl = e0
	goto aO
aQ:
	ck = 10
	goto aR
J:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = e6 + 16
	if cl == 0 {
		cu = O
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = O
	cs = cr + O
	e7 = -2
	*(*uint8)(unsafe.Add(a, uint32(cs)+8)) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(cs))) = -72340172838076674
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = e8 + 9
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	cu = ct
aS:
	e9 = 117
	*(*uint8)(unsafe.Add(a, uint32(cr+cu))) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fa + 1
	fb = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if fb == u {
		goto aT
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[22]))
	fe = Fn4454(m, fd, 16856977, fc)
	a = m.M
	c = -1
	goto a
aP:
	e4 = base.I32_div_s(cm, int32(2))
	cn = e4 * 3
	*(*int32)(unsafe.Add(a, uint32(G))) = cn
	co = Fn816(m, e, cn)
	a = m.M
	if -1 < co {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cq
	if cq != 0 {
		goto q
	}
	Fn2323(m, av)
	a = m.M
q:
	if !(0 <= co) {
		c = -1
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	O = e5
	goto J
aT:
	if as < u {
		I = as
		goto am
	}
	goto ay
G:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = ax + 88
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(cD))) = p
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if fk == 0 {
		goto aU
	}
	ay = ax + 88
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cE
	Fn1187(m, k, p)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	if Q == cE {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto b
	}
	Fn2323(m, Q)
	a = m.M
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(ax+88))) = p
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
	goto b
ax:
	l = Fn591(m, y)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto K
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto K
	}
	Fn2323(m, y)
	a = m.M
K:
	if l == 0 {
		c = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, uint32(q+788)))
	if uint32(cQ) <= uint32(b) {
		goto r
	}
	if uint32(b) < uint32(cQ+-16384) {
		goto r
	}
	cR = 16796835
	fl = m.G0
	g = fl - 112
	m.G0 = g
	fm = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if uint32(g) < uint32(fm) {
		goto aV
	}
	T = q + 44
	fn = *(*int32)(unsafe.Add(a, uint32(T)))
	if fn != 0 {
		cT = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	fo = *(*int32)(unsafe.Add(a, uint32(q+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cR
	fp = base.I32_div_s(fo-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fp
	fq = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = Fn4459(m, q, fq, 16832682, g+16)
	a = m.M
	cS = -1
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = fs + cS
	cT = cS
aW:
	m.G0 = g + 112
	if cT == 0 {
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		c = -1
		goto a
	}
	aA = -1
	cW = cV + aA
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW == 0 {
		cZ = aA
		goto L
	}
	c = aA
	goto a
L:
	Fn2323(m, l)
	a = m.M
	c = cZ
	goto a
r:
	aB = Fn6287(m, l0, l1, l, l2)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		c = aB
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		c = aB
		goto a
	}
	cZ = aB
	goto L
aV:
	ft = *(*int32)(unsafe.Add(a, uint32(q+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cR
	fu = base.I32_div_s(ft-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g))) = fu
	cU = g + 32
	fv = Fn9512(m, cU, 80, 16832638, g)
	a = m.M
	Fn5245(m, 16868904, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fD = Fn1970(m, c2, j, dc)
	a = m.M
	A = fD
	goto e
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	if c6 != 19614240 {
		goto aX
	}
	c8 = 17017318
	c9 = c5
aY:
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	fC = Fn4454(m, c9, c8, z)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		A = -1
		goto e
	}
	aC = -1
	db = da + aC
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		A = aC
		goto e
	}
	Fn2323(m, r)
	a = m.M
	A = aC
	goto e
aX:
	fA = Fn2866(m, c6, 19614240)
	a = m.M
	if fA != 0 {
		goto aZ
	}
	c7 = 17017359
a0:
	fB = *(*int32)(unsafe.Add(a, _consts[15]))
	c8 = c7
	c9 = fB
	goto aY
aZ:
	c7 = 17017318
	goto a0
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, bM, c, bN, ak, al, am, an, bO, bP, bQ, o, k, t, ao, ap int32
	var aq, ar, p, i, as, G, bR, e, u, bS, bT, bU, h, at, au, H int32
	var av, aw, bV, ax, bW, ay, az, I, J, aA, bX, bY, bZ, b0, aB, K int32
	var aC, L, aD, aE, b1, v, g, b2, aF, aG, b3, aH, b4, aI, aJ, b5 int32
	var aK, b6, aL, b7, f, b8, N, aM, q, b9, ca, cb, aN, cc, aO, O int32
	var aP, P, aQ, cd, ce, cf, aR, cg, ch, w, ci, aS, aT, cj, aU, ck int32
	var aV, aW, cl, aX, cm, cn, co, aY, cp, cq, cr, cs, Q, ct, l, aZ int32
	var R, a0, d, x, y, S, a1, cu, a2, cv, a3, T, a4, U, a5, cw int32
	var cx, cy, cz, a6, a7, V, a8, a9, cA, z, cB, ba, bb, cC, cD, bc int32
	var bd, cE, cF, W, X, Y, cG, cH, cI, A, be, cJ, B, Z, r, aa int32
	var bf, bg, cK, ab, cL, bh, cM, C, bi, bj, bk, bl, bm, cN, ac, cO int32
	var bn, n, s, cP, bo, bp, cQ, cR, bq, D, br, bs, ad, bt, j, cS int32
	var ae, bu, E, bv, bw, bx, by, bz, af, cT, bA, cU, bB, ag, bC, ah int32
	var bD, cV, cW, cX, cY, bE, bF, ai, bG, bH, cZ, F, c0, bI, bJ, c1 int32
	var c2, bK, bL, c3, c4, c5, c6, c7, c8, b int32
	_, _, _, _, _, _ = bZ, ce, cp, cy, cX, c8
	aj = 0
	bM = m.G0
	c = bM - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	bN = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 3 < bN {
		goto x
	}
	ak = -1
	if l2 != 0 {
		goto y
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if an == al {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bO != 0 {
		p = al
		goto c
	}
z:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4466(m, am, bQ, 16896653)
	a = m.M
	i = bP
k:
	if i == 0 {
		b = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 19634640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	as = 17019417
	G = 0
	bR = m.G0
	e = bR - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	u = Fn5126(m, as, G)
	a = m.M
	if u < G {
		h = G
		goto f
	}
	if u != 0 {
		goto A
	}
	h = 19619644
f:
	m.G0 = e + 16
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto l
	}
	Fn2323(m, i)
	a = m.M
l:
	if h == 0 {
		b = ak
		goto a
	}
	H = Fn6282(m, l0, l1, h, l2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		b = H
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		b = H
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = H
a:
	m.G0 = c + 32
	return b
x:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bV != 0 {
		goto B
	}
	az = aj
	I = 1
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aA = J + I
	bX = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aA <= bX {
		v = J
		goto m
	}
	if J < I^1073741823 {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = Fn1228(m, bY)
	a = m.M
	b = -1
	goto a
c:
	i = p
	goto k
y:
	o = 0
	k = Fn1692(m, o)
	a = m.M
	if k == o {
		p = o
		goto c
	}
	t = Fn1709(m, k, l2)
	a = m.M
	if t != 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		p = o
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		p = o
		goto c
	}
	Fn2323(m, k)
	a = m.M
	i = 0
	goto k
E:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto n
	}
	Fn2323(m, t)
	a = m.M
n:
	p = k
	goto c
A:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bS
	if u == 1 {
		bT = Fn5127(m, e+8, e+4)
		a = m.M
		h = bT
		goto f
	}
	bU = Fn5128(m, e+8, e+4, 0, u)
	a = m.M
	h = bU
	goto f
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bW = base.B2i32(ax == -1)
	if ax == -1 {
		goto F
	}
	ay = 1
G:
	az = bW
	I = ay
	goto C
F:
	ay = 10
	goto G
m:
	g = l1 + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = b2 + 16
	if az == 0 {
		aJ = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = v
	aG = aF + v
	b3 = -2
	*(*uint8)(unsafe.Add(a, uint32(aG)+8)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(aG))) = -72340172838076674
	aH = l1 + 36
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b4 + 9
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = aI
H:
	b5 = 143
	*(*uint8)(unsafe.Add(a, uint32(aF+aJ))) = uint8(b5)
	aK = l1 + 36
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b6 + 1
	aL = 0
	b7 = m.G0
	f = b7 - 48
	m.G0 = f
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if b8 != 0 {
		l = aL
		goto d
	}
	N = -1
	aM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	b9 = Fn6295(m, aM, l2, q)
	a = m.M
	if b9 < 0 {
		l = N
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if ca < 4 {
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if cb != 0 {
		goto J
	}
	O = 1
	aP = 0
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aQ = P + O
	cd = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aQ <= cd {
		w = P
		goto o
	}
	if P < O^1073741823 {
		goto L
	}
	ce = Fn4493(m)
	a = m.M
	l = N
d:
	m.G0 = f + 48
	if 0 <= l {
		goto M
	}
	b = -1
	goto a
D:
	b0 = base.I32_div_s(aA, int32(2))
	aB = b0 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aB
	K = l1 + 32
	aC = Fn816(m, K, aB)
	a = m.M
	if -1 < aC {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	if aE != 0 {
		goto g
	}
	Fn2323(m, L)
	a = m.M
g:
	if !(0 <= aC) {
		b = -1
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	v = b1
	goto m
M:
	aZ = l2 + 12
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if R == 0 {
		b = aL
		goto a
	}
	a0 = l1 + 52
	d = l1 + 36
	x = l1 + 40
	y = l1 + 56
	S = 0
N:
	a1 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cu == a1 {
		T = 1
		a4 = a1
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	cv = base.B2i32(a2 == -1)
	if a2 == -1 {
		goto P
	}
	a3 = 1
Q:
	T = a3
	a4 = cv
O:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = U + T
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 <= cw {
		z = U
		goto p
	}
	if U < T^1073741823 {
		goto R
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1228(m, cx)
	a = m.M
	b = -1
	goto a
I:
	cn = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if cn != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	co = 112
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(co)
	aY = f + 16
	cp = Fn5146(m, aY|1, 29, 17035074, f)
	a = m.M
	cq = Fn9540(m, aY)
	a = m.M
	Q = cq
q:
	ct = Fn6267(m, l1, f+16, Q)
	a = m.M
	l = ct >> 31
	goto d
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	cc = base.B2i32(aN == -1)
	if aN == -1 {
		goto T
	}
	aO = 1
U:
	O = aO
	aP = cc
	goto K
T:
	aO = 10
	goto U
o:
	ci = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aS = ci + 16
	if aP == 0 {
		aW = w
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = w
	aT = aS + w
	cj = -2
	*(*uint8)(unsafe.Add(a, uint32(aT)+8)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(aT))) = -72340172838076674
	aU = l1 + 36
	ck = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ck + 9
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	aW = aV
V:
	cl = 148
	*(*uint8)(unsafe.Add(a, uint32(aS+aW))) = uint8(cl)
	aX = l1 + 36
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm + 1
	l = 0
	goto d
L:
	cf = base.I32_div_s(aQ, int32(2))
	aR = cf * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aR
	cg = Fn817(m, l1+32, aR)
	a = m.M
	if cg < 0 {
		l = N
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	w = ch
	goto o
S:
	if !(255 < q) {
		*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(q)
		cr = 113
		*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cr)
		Q = 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = q
	cs = 114
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cs)
	Q = 5
	goto q
r:
	b = 0
	goto a
P:
	a3 = 10
	goto Q
p:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = cB + 16
	if a4 == 0 {
		bd = z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	bb = ba + z
	cC = -2
	*(*uint8)(unsafe.Add(a, uint32(bb)+8)) = uint8(cC)
	*(*int64)(unsafe.Add(a, uint32(bb))) = -72340172838076674
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = cD + 9
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	bd = bc
W:
	cE = 40
	*(*uint8)(unsafe.Add(a, uint32(ba+bd))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
	W = 0
X:
	X = c + 24
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 19634640 {
		goto e
	}
	if Y == 19635216 {
		goto e
	}
	cG = Fn2866(m, Y, 19634640)
	a = m.M
	if cG != 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cI = Fn2866(m, cH, 19635216)
	a = m.M
	if cI != 0 {
		goto e
	}
	Fn4503(m, 16937459, 3147)
	a = m.M
	ab = -1
s:
	if ab == 0 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = 0
	cM = Fn6265(m, l0, l1, cL, bh)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C == bh {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto h
	}
	Fn2323(m, C)
	a = m.M
h:
	if -1 < cM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	bk = 16
	bl = c + bk
	bm = 0
	cN = m.G0
	ac = cN - bk
	m.G0 = ac
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = cO + 88
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	if n == bm {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bl
	s = Fn3324(m, 16791198, bl)
	a = m.M
	if s == 0 {
		goto t
	}
	cP = Fn1241(m, n, s)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto u
	}
	Fn2323(m, s)
	a = m.M
u:
	if cP < 0 {
		goto t
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = cR + 88
	D = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = n
	if D == cQ {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto b
	}
	Fn2323(m, D)
	a = m.M
b:
	m.G0 = ac + 16
	b = -1
	goto a
R:
	cz = base.I32_div_s(a5, int32(2))
	a6 = cz * 3
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	a7 = Fn816(m, g, a6)
	a = m.M
	if -1 < a7 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a9
	if a9 != 0 {
		goto i
	}
	Fn2323(m, V)
	a = m.M
i:
	if !(0 <= a7) {
		b = -1
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	z = cA
	goto p
v:
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cT != 0 {
		goto aa
	}
	ag = 1
	bC = 0
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = ah + ag
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if bD <= cV {
		F = ah
		goto w
	}
	if ah < ag^1073741823 {
		goto ac
	}
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = Fn1228(m, cW)
	a = m.M
	b = -1
	goto a
Y:
	af = S + W
	goto v
ad:
	af = S + 1000
	goto v
e:
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	be = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if be < A {
		bf = A
		goto ae
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	B = cJ + A<<3
	Z = A
af:
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	if r == 0 {
		goto ag
	}
	if r != 19635428 {
		goto ah
	}
ag:
	aa = Z + 1
	if aa <= be {
		B = B + 8
		Z = aa
		goto af
	}
	bf = aa
ae:
	*(*int32)(unsafe.Add(a, uint32(X))) = bf + 1
	ab = 0
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 1
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = r
	cK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = cK
	ab = 1
	goto s
Z:
	bz = W + 1
	if bz != 1000 {
		W = bz
		goto X
	}
	goto ad
t:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = ad + 88
	j = *(*int32)(unsafe.Add(a, uint32(bt)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(bt))) = n
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cS == 0 {
		goto aj
	}
	ae = ad + 88
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu
	Fn1187(m, j, n)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	if E == bu {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto b
	}
	Fn2323(m, E)
	a = m.M
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(ad+88))) = n
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
	goto b
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	cU = base.B2i32(bA == -1)
	if bA == -1 {
		goto ak
	}
	bB = 1
al:
	ag = bB
	bC = cU
	goto ab
ak:
	bB = 10
	goto al
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = c0 + 16
	if bC == 0 {
		bL = F
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	bJ = bI + F
	c1 = -2
	*(*uint8)(unsafe.Add(a, uint32(bJ)+8)) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(bJ))) = -72340172838076674
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = c2 + 9
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	bL = bK
am:
	c3 = 144
	*(*uint8)(unsafe.Add(a, uint32(bI+bL))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if c5 == R {
		goto an
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[22]))
	c8 = Fn4454(m, c7, 16857053, c6)
	a = m.M
	b = -1
	goto a
ac:
	cY = base.I32_div_s(bD, int32(2))
	bE = cY * 3
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	bF = Fn816(m, g, bE)
	a = m.M
	if -1 < bF {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH
	if bH != 0 {
		goto j
	}
	Fn2323(m, ai)
	a = m.M
j:
	if !(0 <= bF) {
		b = -1
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	F = cZ
	goto w
an:
	if af < R {
		S = af
		goto N
	}
	goto r
	goto r
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cO, j, cP, cQ, v, aC, aD, cR, aE, aF, cS, aG, g, cT, aH, cU int32
	var cV, cW, cX, cY, cZ, aI, aJ, aK, aL, X, c0, aM, aN, aO, aP, c1 int32
	var c2, c3, w, p, C, aQ, aR, aS, aT, x, n, aU, Y, c4, d, D int32
	var c5, c6, c7, k, aV, aW, Z, aX, aY, c8, aZ, c9, a0, aa, a1, ab int32
	var a2, da, db, dc, dd, a3, ac, a4, ad, a5, a6, de, E, h, df, a7 int32
	var a8, dg, a9, dh, ba, bb, di, bc, dj, q, e, bd, l, dk, be, bf int32
	var bg, dl, ae, dm, bh, r, y, dn, bi, bj, do, dp, bk, F, bl, bm int32
	var af, bn, o, dq, ag, bo, G, bp, bq, br, bs, bt, bu, ah, bv, bw int32
	var bx, by, bz, bA, dr, bB, ds, bC, H, ai, bD, bE, bF, aj, bG, bH int32
	var bI, I, J, ak, bJ, bK, al, K, L, N, bL, bM, dt, bN, am, bO int32
	var an, bP, du, dv, dw, dx, bQ, bR, ao, bS, bT, dy, O, dz, bU, bV int32
	var dA, bW, dB, bX, bY, dC, bZ, dD, dE, c, b0, ap, b1, b2, b3, P int32
	var Q, aq, b4, b5, ar, R, S, T, as, dF, dG, dH, dI, b6, dJ, dK int32
	var s, dL, dM, dN, dO, dP, at, dQ, b7, b8, dR, b9, au, ca, av, cb int32
	var dS, dT, dU, dV, cc, cd, aw, ce, cf, dW, U, dX, cg, ch, dY, ci int32
	var dZ, cj, ck, d0, cl, d1, d2, f, d3, ax, cm, z, d4, d5, d6, cn int32
	var d7, co, ay, cp, az, cq, d8, d9, ea, cr, eb, ec, V, ed, cs, ct int32
	var ee, cu, ef, cv, cw, eg, cx, eh, ei, ej, cy, ek, el, em, en, aA int32
	var eo, t, b, ep, cz, cA, i, cB, eq, A, er, cC, cD, u, es, cE int32
	var cF, et, cG, eu, cH, cI, ev, cJ, aB, cK, cL, ew, B, cM, cN, W int32
	_, _, _, _, _, _, _, _ = cX, dc, dw, dJ, dU, d9, ek, ev
	cO = m.G0
	j = cO - 32
	m.G0 = j
	cP = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if cP == 0 {
		goto I
	}
	cQ = m.G0
	v = cQ - 16
	m.G0 = v
	aC = 1
	aD = l1 + 68
	cR = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cR + aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE < 50 {
		X = aC
		goto n
	}
	aF = l1 + 80
	cS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cS != 0 {
		goto J
	}
	aG = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG == 0 {
		goto c
	}
J:
	g = Fn1809(m, l2)
	a = m.M
	if g == 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	aH = Fn2016(m, cT, g)
	a = m.M
	if aH < 1 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l2
	cW = *(*int32)(unsafe.Add(a, _consts[21]))
	cX = Fn4454(m, cW, 16850849, v)
	a = m.M
L:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l1+68))) = -1
	X = 0
n:
	m.G0 = v + 16
	if X == 0 {
		goto o
	}
I:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 3 < c0 {
		goto M
	}
	aM = -1
	if l2 != 0 {
		goto N
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if aP == aN {
		goto O
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if c1 != 0 {
		x = aN
		goto d
	}
O:
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4466(m, aO, c3, 16896653)
	a = m.M
	n = c2
p:
	if n == 0 {
		b = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 19635216
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	aU = 17019417
	Y = 0
	c4 = m.G0
	d = c4 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	D = Fn5126(m, aU, Y)
	a = m.M
	if D < Y {
		k = Y
		goto g
	}
	if D != 0 {
		goto P
	}
	k = 19619644
g:
	m.G0 = d + 16
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto q
	}
	Fn2323(m, n)
	a = m.M
q:
	if k == 0 {
		b = aM
		goto a
	}
	Z = Fn6282(m, l0, l1, k, l2)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		b = Z
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		b = Z
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = Z
a:
	ep = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if ep == 0 {
		W = b
		goto h
	}
	cz = l1 + 68
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA + -1
	if cA < 50 {
		W = b
		goto h
	}
	i = Fn1785(m, l2)
	a = m.M
	if i == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	eq = m.G0
	A = eq - 16
	m.G0 = A
	er = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if er != 19646544 {
		goto Q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cC != -1 {
		cL = cC
		goto r
	}
Q:
	cD = Fn2347(m, i)
	a = m.M
	if cD != -1 {
		cL = cD
		goto r
	}
	u = Fn4477(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	if es == cE {
		goto R
	}
	Fn4456(m, u)
	a = m.M
	B = -1
f:
	m.G0 = A + 16
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	if cN != 0 {
		goto s
	}
	Fn2323(m, i)
	a = m.M
s:
	if -1 < B {
		W = b
		goto h
	}
o:
	W = -1
h:
	m.G0 = j + 32
	return W
K:
	if aH != 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cZ = Fn1964(m, cY, g, 19619644)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto t
	}
	Fn2323(m, g)
	a = m.M
t:
	if cZ != 0 {
		goto c
	}
	X = 1
	goto n
M:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if c8 != 0 {
		goto S
	}
	aa = 1
	a1 = 0
T:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a2 = ab + aa
	da = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if a2 <= da {
		E = ab
		goto u
	}
	if ab < aa^1073741823 {
		goto U
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = Fn1228(m, db)
	a = m.M
	b = -1
	goto a
d:
	n = x
	goto p
N:
	w = 0
	p = Fn1692(m, w)
	a = m.M
	if p == w {
		x = w
		goto d
	}
	C = Fn1709(m, p, l2)
	a = m.M
	if C != 0 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		x = w
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		x = w
		goto d
	}
	Fn2323(m, p)
	a = m.M
	n = 0
	goto p
V:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto v
	}
	Fn2323(m, C)
	a = m.M
v:
	x = p
	goto d
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c5
	if D == 1 {
		c6 = Fn5127(m, d+8, d+4)
		a = m.M
		k = c6
		goto g
	}
	c7 = Fn5128(m, d+8, d+4, 0, D)
	a = m.M
	k = c7
	goto g
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	c9 = base.B2i32(aZ == -1)
	if aZ == -1 {
		goto W
	}
	a0 = 1
X:
	aa = a0
	a1 = c9
	goto T
W:
	a0 = 10
	goto X
u:
	h = l1 + 32
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = df + 16
	if a1 == 0 {
		bb = E
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = E
	a8 = a7 + E
	dg = -2
	*(*uint8)(unsafe.Add(a, uint32(a8)+8)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(a8))) = -72340172838076674
	a9 = l1 + 36
	dh = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dh + 9
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	bb = ba
Y:
	di = 40
	*(*uint8)(unsafe.Add(a, uint32(a7+bb))) = uint8(di)
	bc = l1 + 36
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dj + 1
	q = -1
	e = Fn591(m, l2)
	a = m.M
	if e == 0 {
		b = q
		goto a
	}
	bd = Fn592(m, e)
	a = m.M
	if bd == 0 {
		goto w
	}
	l = bd
Z:
	dk = Fn6265(m, l0, l1, l, 0)
	a = m.M
	if -1 < dk {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l2
	be = 16
	bf = j + be
	bg = 0
	dl = m.G0
	ae = dl - be
	m.G0 = ae
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = dm + 88
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if r == bg {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bf
	y = Fn3324(m, 16791198, bf)
	a = m.M
	if y == 0 {
		goto x
	}
	dn = Fn1241(m, r, y)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto y
	}
	Fn2323(m, y)
	a = m.M
y:
	if dn < 0 {
		goto x
	}
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = dp + 88
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = r
	if F == do {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto b
	}
	Fn2323(m, F)
	a = m.M
b:
	m.G0 = ae + 16
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto z
	}
	Fn2323(m, l)
	a = m.M
z:
	ah = -1
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		b = ah
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		b = ah
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = ah
	goto a
U:
	dd = base.I32_div_s(a2, int32(2))
	a3 = dd * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = a3
	ac = l1 + 32
	a4 = Fn816(m, ac, a3)
	a = m.M
	if -1 < a4 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6
	if a6 != 0 {
		goto i
	}
	Fn2323(m, ad)
	a = m.M
i:
	if !(0 <= a4) {
		b = -1
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	E = de
	goto u
w:
	bA = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, uint32(dr+88)))
	if bB == bA {
		bC = bA
		goto ab
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	bC = ds
ab:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if bC == 0 {
		goto ac
	}
	if 1073741823 < H {
		b = q
		goto a
	}
	ai = -1
	bD = H + ai
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		b = ai
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = ai
	goto a
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto A
	}
	Fn2323(m, l)
	a = m.M
A:
	bz = Fn592(m, e)
	a = m.M
	if bz != 0 {
		l = bz
		goto Z
	}
	goto w
x:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = af + 88
	o = *(*int32)(unsafe.Add(a, uint32(bn)))
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(bn))) = r
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if dq == 0 {
		goto ad
	}
	ag = af + 88
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo
	Fn1187(m, o, r)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = o
	if G == bo {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto b
	}
	Fn2323(m, G)
	a = m.M
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(af+88))) = r
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
	goto b
ac:
	if 1073741823 < H {
		goto B
	}
	bE = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto B
	}
	Fn2323(m, e)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = 3
	bI = l2 >> (uint(bH) % 32)
	I = bG & bI
	J = *(*int32)(unsafe.Add(a, uint32(aj+I<<(uint(bH)%32))))
	if J != 0 {
		goto ae
	}
	L = J
	N = I
j:
	bL = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if L == 0 {
		goto C
	}
	if aj+N<<3+4 == 0 {
		goto C
	}
	if bL != 0 {
		goto af
	}
	am = 1
	bO = 0
ag:
	an = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bP = an + am
	du = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bP <= du {
		O = an
		goto D
	}
	if an < am^1073741823 {
		goto ah
	}
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = Fn1228(m, dv)
	a = m.M
	b = q
	goto a
ae:
	if J == l2 {
		L = J
		N = I
		goto j
	}
	ak = bI
	bJ = I
ai:
	bK = ak + bJ*5 + 1
	al = bK & bG
	K = *(*int32)(unsafe.Add(a, uint32(aj+al<<3)))
	if K == 0 {
		L = K
		N = al
		goto j
	}
	if K != l2 {
		ak = int32(uint32(ak) >> 5)
		bJ = bK
		goto ai
	}
	L = K
	N = al
	goto j
C:
	if bL != 0 {
		goto aj
	}
	au = 1
	ca = 0
ak:
	av = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	cb = av + au
	dS = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if cb <= dS {
		U = av
		goto E
	}
	if av < au^1073741823 {
		goto al
	}
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = Fn1228(m, dT)
	a = m.M
	b = q
	goto a
af:
	bM = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	dt = base.B2i32(bM == -1)
	if bM == -1 {
		goto am
	}
	bN = 1
an:
	am = bN
	bO = dt
	goto ag
am:
	bN = 10
	goto an
D:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = dz + 16
	if bO == 0 {
		bY = O
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = O
	bV = bU + O
	dA = -2
	*(*uint8)(unsafe.Add(a, uint32(bV)+8)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(bV))) = -72340172838076674
	bW = l1 + 36
	dB = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = dB + 9
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = bX
ao:
	dC = 49
	*(*uint8)(unsafe.Add(a, uint32(bU+bY))) = uint8(dC)
	bZ = l1 + 36
	dD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dD + 1
	dE = m.G0
	c = dE - 48
	m.G0 = c
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = 3
	b3 = l2 >> (uint(b2) % 32)
	P = b1 & b3
	Q = *(*int32)(unsafe.Add(a, uint32(ap+P<<(uint(b2)%32))))
	if Q != 0 {
		goto ap
	}
	S = Q
	T = P
k:
	if S == 0 {
		goto aq
	}
	as = ap + T<<3 + 4
	if as != 0 {
		goto ar
	}
aq:
	dF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, dF, l2)
	a = m.M
	b7 = -1
as:
	m.G0 = c + 48
	b = b7
	goto a
ah:
	dx = base.I32_div_s(bP, int32(2))
	bQ = dx * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = bQ
	bR = Fn816(m, h, bQ)
	a = m.M
	if -1 < bR {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bT
	if bT != 0 {
		goto l
	}
	Fn2323(m, ao)
	a = m.M
l:
	if bR < 0 {
		b = q
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	O = dy
	goto D
ap:
	if Q == l2 {
		S = Q
		T = P
		goto k
	}
	aq = b3
	b4 = P
at:
	b5 = aq + b4*5 + 1
	ar = b5 & b1
	R = *(*int32)(unsafe.Add(a, uint32(ap+ar<<3)))
	if R == 0 {
		S = R
		T = ar
		goto k
	}
	if R != l2 {
		aq = int32(uint32(aq) >> 5)
		b4 = b5
		goto at
	}
	S = R
	T = ar
	goto k
ar:
	dG = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if dG != 0 {
		goto au
	}
	dH = 103
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	b6 = c + 16
	dJ = Fn5146(m, b6|1, 29, 17035074, c)
	a = m.M
	dK = Fn9540(m, b6)
	a = m.M
	at = dK
F:
	dQ = Fn6267(m, l1, c+16, at)
	a = m.M
	b7 = dQ >> 31
	goto as
au:
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	if !(255 < s) {
		*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
		dL = 104
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dL)
		at = 2
		goto F
	}
	dM = 106
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	dN = int32(uint32(s) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(dN)
	dO = int32(uint32(s) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dO)
	dP = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dP)
	at = 5
	goto F
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	dR = base.B2i32(b8 == -1)
	if b8 == -1 {
		goto av
	}
	b9 = 1
aw:
	au = b9
	ca = dR
	goto ak
av:
	b9 = 10
	goto aw
E:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = dX + 16
	if ca == 0 {
		ck = U
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = U
	ch = cg + U
	dY = -2
	*(*uint8)(unsafe.Add(a, uint32(ch)+8)) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(ch))) = -72340172838076674
	ci = l1 + 36
	dZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = dZ + 9
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = cj
ax:
	d0 = 145
	*(*uint8)(unsafe.Add(a, uint32(cg+ck))) = uint8(d0)
	cl = l1 + 36
	d1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = d1 + 1
	d2 = m.G0
	f = d2 - 48
	m.G0 = f
	d3 = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if d3 != 0 {
		t = 0
		goto e
	}
	ax = -1
	cm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	d4 = Fn6295(m, cm, l2, z)
	a = m.M
	if d4 < 0 {
		t = ax
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if d5 < 4 {
		goto ay
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if d6 != 0 {
		goto az
	}
	ay = 1
	cp = 0
aA:
	az = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	cq = az + ay
	d8 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if cq <= d8 {
		V = az
		goto G
	}
	if az < ay^1073741823 {
		goto aB
	}
	d9 = Fn4493(m)
	a = m.M
	t = ax
e:
	m.G0 = f + 48
	b = t
	goto a
al:
	dV = base.I32_div_s(cb, int32(2))
	cc = dV * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = cc
	cd = Fn816(m, h, cc)
	a = m.M
	if -1 < cd {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cf
	if cf != 0 {
		goto m
	}
	Fn2323(m, aw)
	a = m.M
m:
	if cd < 0 {
		b = q
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	U = dW
	goto E
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if ei != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	ej = 112
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ej)
	cy = f + 16
	ek = Fn5146(m, cy|1, 29, 17035074, f)
	a = m.M
	el = Fn9540(m, cy)
	a = m.M
	aA = el
H:
	eo = Fn6267(m, l1, f+16, aA)
	a = m.M
	t = eo >> 31
	goto e
az:
	cn = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	d7 = base.B2i32(cn == -1)
	if cn == -1 {
		goto aD
	}
	co = 1
aE:
	ay = co
	cp = d7
	goto aA
aD:
	co = 10
	goto aE
G:
	ed = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	cs = ed + 16
	if cp == 0 {
		cw = V
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = V
	ct = cs + V
	ee = -2
	*(*uint8)(unsafe.Add(a, uint32(ct)+8)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(ct))) = -72340172838076674
	cu = l1 + 36
	ef = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = ef + 9
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	cw = cv
aF:
	eg = 148
	*(*uint8)(unsafe.Add(a, uint32(cs+cw))) = uint8(eg)
	cx = l1 + 36
	eh = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = eh + 1
	t = 0
	goto e
aB:
	ea = base.I32_div_s(cq, int32(2))
	cr = ea * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = cr
	eb = Fn817(m, l1+32, cr)
	a = m.M
	if eb < 0 {
		t = ax
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	V = ec
	goto G
aC:
	if !(255 < z) {
		*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(z)
		em = 113
		*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(em)
		aA = 2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = z
	en = 114
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(en)
	aA = 5
	goto H
r:
	ew = Fn1970(m, cB, i, cL)
	a = m.M
	B = ew
	goto f
R:
	cF = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if cF != 19614240 {
		goto aG
	}
	cH = 17017318
	cI = cE
aH:
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u
	ev = Fn4454(m, cI, cH, A)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		B = -1
		goto f
	}
	aB = -1
	cK = cJ + aB
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		B = aB
		goto f
	}
	Fn2323(m, u)
	a = m.M
	B = aB
	goto f
aG:
	et = Fn2866(m, cF, 19614240)
	a = m.M
	if et != 0 {
		goto aI
	}
	cG = 17017359
aJ:
	eu = *(*int32)(unsafe.Add(a, _consts[15]))
	cH = cG
	cI = eu
	goto aH
aI:
	cG = 17017318
	goto aJ
}
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, bl, bm, o, T, U, bn, V, W, bo, X, f, bp, Y, bq, br int32
	var bs, bt, bu, bv, Z, aa, ab, ac, z, ad, bw, ae, bx, af, A, ag int32
	var B, ah, by, bz, bA, bB, ai, C, aj, D, ak, al, bC, t, bD, am int32
	var an, bE, ao, bF, ap, aq, bG, ar, bH, as, bI, at, E, au, F, av int32
	var bJ, bK, bL, bM, aw, G, ax, H, ay, az, bN, u, bO, I, aA, bP int32
	var aB, bQ, aC, aD, bR, J, bS, bT, bU, p, bV, bW, bX, K, bY, e int32
	var bZ, L, aE, q, b0, b1, b2, aF, b3, aG, N, aH, O, aI, b4, b5 int32
	var b6, aJ, b7, b8, v, b9, aK, aL, ca, aM, cb, aN, aO, cc, aP, cd int32
	var ce, cf, aQ, cg, ch, ci, cj, P, ck, i, cl, cm, j, aR, aS, cn int32
	var c, co, w, cp, cq, cr, cs, ct, aT, cu, aU, cv, cw, aV, cx, cy int32
	var h, k, aW, aX, cz, d, cA, x, cB, cC, cD, cE, cF, aY, cG, aZ int32
	var cH, cI, a0, cJ, a1, Q, a2, R, a3, a4, a5, b, cK, a6, a7, g int32
	var a8, cL, r, cM, a9, ba, l, cN, bb, bc, cO, bd, cP, be, bf, cQ int32
	var bg, S, bh, bi, cR, s, bj, bk, y int32
	_, _, _, _, _, _, _, _, _, _ = bt, bA, bL, b5, cg, ct, cx, cF, cJ, cQ
	n = m.G0
	bl = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if bl == 0 {
		goto i
	}
	bm = m.G0
	o = bm - 16
	m.G0 = o
	T = 1
	U = l1 + 68
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bn + T
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V < 50 {
		z = T
		goto j
	}
	W = l1 + 80
	bo = *(*int32)(unsafe.Add(a, uint32(W)))
	if bo != 0 {
		goto v
	}
	X = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X == 0 {
		goto b
	}
v:
	f = Fn1809(m, l2)
	a = m.M
	if f == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Y = Fn2016(m, bp, f)
	a = m.M
	if Y < 1 {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	bs = *(*int32)(unsafe.Add(a, _consts[21]))
	bt = Fn4454(m, bs, 16850849, o)
	a = m.M
x:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1+68))) = -1
	z = 0
j:
	m.G0 = o + 16
	if z != 0 {
		goto i
	}
	b = -1
a:
	cK = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if cK == 0 {
		y = b
		goto e
	}
	a6 = l1 + 68
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + -1
	if a7 < 50 {
		y = b
		goto e
	}
	g = Fn1785(m, l2)
	a = m.M
	if g == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cL = m.G0
	r = cL - 16
	m.G0 = r
	cM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cM != 19646544 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a9 != -1 {
		bi = a9
		goto k
	}
z:
	ba = Fn2347(m, g)
	a = m.M
	if ba != -1 {
		bi = ba
		goto k
	}
	l = Fn4477(m)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	if cN == bb {
		goto A
	}
	Fn4456(m, l)
	a = m.M
	s = -1
d:
	m.G0 = r + 16
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	if -1 < s {
		y = b
		goto e
	}
y:
	y = -1
e:
	m.G0 = n
	return y
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if bw == 0 {
		goto B
	}
	if ad != 0 {
		goto C
	}
	A = 1
	ag = 0
D:
	B = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ah = B + A
	by = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ah <= by {
		t = B
		goto m
	}
	if B < A^1073741823 {
		goto E
	}
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = Fn1228(m, bz)
	a = m.M
	b = -1
	goto a
w:
	if Y != 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	bv = Fn1964(m, bu, f, 19619644)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	if bv != 0 {
		goto b
	}
	z = 1
	goto j
o:
	p = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&2 != 0 {
		goto F
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	K = -1
G:
	if K < 0 {
		b = p
		goto a
	}
	bY = m.G0
	e = bY - 48
	m.G0 = e
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if bZ != 0 {
		i = 0
		goto c
	}
	L = -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	b0 = Fn6295(m, aE, l2, q)
	a = m.M
	if b0 < 0 {
		i = L
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if b1 < 4 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if b2 != 0 {
		goto I
	}
	N = 1
	aH = 0
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aI = O + N
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aI <= b4 {
		v = O
		goto p
	}
	if O < N^1073741823 {
		goto K
	}
	b5 = Fn4493(m)
	a = m.M
	i = L
c:
	m.G0 = e + 48
	if i < 0 {
		b = p
		goto a
	}
	if K != 0 {
		goto L
	}
	b = 0
	goto a
B:
	if ad != 0 {
		goto M
	}
	E = 2
	au = 0
N:
	F = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	av = F + E
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if av <= bJ {
		u = F
		goto q
	}
	if F < E^1073741823 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn1228(m, bK)
	a = m.M
	b = -1
	goto a
C:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bx = base.B2i32(ae == -1)
	if ae == -1 {
		goto P
	}
	af = 1
Q:
	A = af
	ag = bx
	goto D
P:
	af = 10
	goto Q
m:
	bD = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	am = bD + 16
	if ag == 0 {
		aq = t
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = t
	an = am + t
	bE = -2
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(an))) = -72340172838076674
	ao = l1 + 36
	bF = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bF + 9
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = ap
R:
	bG = 93
	*(*uint8)(unsafe.Add(a, uint32(am+aq))) = uint8(bG)
	ar = l1 + 36
	bH = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bH + 1
	goto o
E:
	bB = base.I32_div_s(ah, int32(2))
	ai = bB * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = ai
	C = l1 + 32
	aj = Fn816(m, C, ai)
	a = m.M
	if -1 < aj {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, D)
	a = m.M
f:
	if !(0 <= aj) {
		b = -1
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	t = bC
	goto m
M:
	as = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bI = base.B2i32(as == -1)
	if as == -1 {
		goto S
	}
	at = 2
T:
	E = at
	au = bI
	goto N
S:
	at = 11
	goto T
q:
	bO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	I = bO + 16
	if au == 0 {
		aD = u
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = u
	aA = I + u
	bP = -2
	*(*uint8)(unsafe.Add(a, uint32(aA)+8)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(aA))) = -72340172838076674
	aB = l1 + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bQ + 9
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = aC
U:
	bR = 40
	*(*uint8)(unsafe.Add(a, uint32(I+aD))) = uint8(bR)
	J = l1 + 36
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	bT = 108
	*(*uint8)(unsafe.Add(a, uint32(I+bS+1))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bU + 2
	goto o
O:
	bM = base.I32_div_s(av, int32(2))
	aw = bM * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aw
	G = l1 + 32
	ax = Fn816(m, G, aw)
	a = m.M
	if -1 < ax {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = az
	if az != 0 {
		goto g
	}
	Fn2323(m, H)
	a = m.M
g:
	if !(0 <= ax) {
		b = -1
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	u = bN
	goto q
F:
	bX = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	K = bX
	goto G
H:
	ce = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if ce != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	cf = 112
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cf)
	aQ = e + 16
	cg = Fn5146(m, aQ|1, 29, 17035074, e)
	a = m.M
	ch = Fn9540(m, aQ)
	a = m.M
	P = ch
r:
	ck = Fn6267(m, l1, e+16, P)
	a = m.M
	i = ck >> 31
	goto c
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	b3 = base.B2i32(aF == -1)
	if aF == -1 {
		goto W
	}
	aG = 1
X:
	N = aG
	aH = b3
	goto J
W:
	aG = 10
	goto X
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aK = b9 + 16
	if aH == 0 {
		aO = v
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = v
	aL = aK + v
	ca = -2
	*(*uint8)(unsafe.Add(a, uint32(aL)+8)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(aL))) = -72340172838076674
	aM = l1 + 36
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cb + 9
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = aN
Y:
	cc = 148
	*(*uint8)(unsafe.Add(a, uint32(aK+aO))) = uint8(cc)
	aP = l1 + 36
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cd + 1
	i = 0
	goto c
K:
	b6 = base.I32_div_s(aI, int32(2))
	aJ = b6 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aJ
	b7 = Fn817(m, l1+32, aJ)
	a = m.M
	if b7 < 0 {
		i = L
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	v = b8
	goto p
V:
	if !(255 < q) {
		*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(q)
		ci = 113
		*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ci)
		P = 2
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = q
	cj = 114
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cj)
	P = 5
	goto r
L:
	cl = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cl != 19608672 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if cm < 1 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(j+788)))
	if uint32(aR) <= uint32(n) {
		goto t
	}
	if uint32(n) < uint32(aR+-16384) {
		goto t
	}
	aS = 16796835
	cn = m.G0
	c = cn - 112
	m.G0 = c
	co = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if uint32(c) < uint32(co) {
		goto Z
	}
	w = j + 44
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if cp != 0 {
		aU = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	cq = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	cr = base.I32_div_s(cq-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = Fn4459(m, j, cs, 16832682, c+16)
	a = m.M
	aT = -1
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cu + aT
	aU = aT
aa:
	m.G0 = c + 112
	if aU != 0 {
		b = p
		goto a
	}
t:
	cy = Fn6288(m, l0, l1, l2)
	a = m.M
	b = cy
	goto a
s:
	h = Fn591(m, l2)
	a = m.M
	if h == 0 {
		b = p
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(k+788)))
	if uint32(aW) <= uint32(n) {
		goto h
	}
	if uint32(n) < uint32(aW+-16384) {
		goto h
	}
	aX = 16796835
	cz = m.G0
	d = cz - 112
	m.G0 = d
	cA = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if uint32(d) < uint32(cA) {
		goto ab
	}
	x = k + 44
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if cB != 0 {
		aZ = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	cC = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aX
	cD = base.I32_div_s(cC-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cD
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = Fn4459(m, k, cE, 16832682, d+16)
	a = m.M
	aY = -1
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + aY
	aZ = aY
ac:
	m.G0 = d + 112
	if aZ == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		b = p
		goto a
	}
	Q = -1
	a2 = a1 + Q
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 == 0 {
		a5 = Q
		goto u
	}
	b = Q
	goto a
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	cw = base.I32_div_s(cv-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	aV = c + 32
	cx = Fn9512(m, aV, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2323(m, h)
	a = m.M
	b = a5
	goto a
h:
	R = Fn6289(m, l0, l1, h, l2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		b = R
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		b = R
		goto a
	}
	a5 = R
	goto u
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
	cI = base.I32_div_s(cH-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	a0 = d + 32
	cJ = Fn9512(m, a0, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cR = Fn1970(m, a8, g, bi)
	a = m.M
	s = cR
	goto d
A:
	bc = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if bc != 19614240 {
		goto ad
	}
	be = 17017318
	bf = bb
ae:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	cQ = Fn4454(m, bf, be, r)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		s = -1
		goto d
	}
	S = -1
	bh = bg + S
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		s = S
		goto d
	}
	Fn2323(m, l)
	a = m.M
	s = S
	goto d
ad:
	cO = Fn2866(m, bc, 19614240)
	a = m.M
	if cO != 0 {
		goto af
	}
	bd = 17017359
ag:
	cP = *(*int32)(unsafe.Add(a, _consts[15]))
	be = bd
	bf = cP
	goto ae
af:
	bd = 17017318
	goto ag
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eF, g, j, br, eG, eH, eI, i, bs, eJ, bt, eK, bu, ao, bv, ap int32
	var bw, eL, eM, eN, eO, bx, aq, by, ar, bz, bA, eP, z, eQ, bB, bC int32
	var eR, bD, eS, bE, bF, eT, bG, eU, bH, eV, bI, as, bJ, at, bK, eW int32
	var eX, eY, eZ, bL, au, bM, av, bN, bO, e0, A, e1, aw, bP, e2, bQ int32
	var e3, bR, bS, e4, ax, e5, e6, e7, e8, B, ay, az, bT, e9, bU, fa int32
	var aA, fb, bV, n, w, fc, bW, bX, fd, fe, bY, C, bZ, b0, aB, b1 int32
	var k, ff, aC, b2, D, b3, b4, b5, b6, b7, b8, aD, b9, ca, cb, E int32
	var F, aE, cc, cd, aF, G, H, I, J, o, ce, cf, cg, ch, fg, ci int32
	var fh, cj, ck, aG, aH, cl, fi, fj, fk, fl, cm, cn, aI, co, cp, fm int32
	var K, fn, cq, cr, fo, fp, cs, ct, fq, fr, cu, fs, c, cv, aJ, cw int32
	var cx, cy, L, N, aK, cz, cA, aL, O, P, Q, aM, ft, fu, fv, fw int32
	var cB, fx, fy, p, fz, fA, fB, fC, fD, aN, fE, cC, fF, cD, fG, cE int32
	var aO, cF, aP, cG, fH, fI, fJ, fK, cH, aQ, cI, aR, cJ, cK, fL, R int32
	var fM, cL, cM, fN, cN, fO, cO, cP, fP, cQ, fQ, fR, cR, fS, cS, aS int32
	var cT, aT, cU, fT, fU, fV, fW, cV, aU, cW, aV, cX, cY, fX, S, f int32
	var fY, cZ, c0, fZ, c1, f0, c2, c3, f1, c4, f2, q, aW, aX, c5, f3 int32
	var c6, c7, c8, f4, aY, f5, c9, r, x, f6, da, db, f7, f8, dc, T int32
	var dd, de, aZ, df, l, f9, a0, dg, U, dh, di, dj, dk, dl, dm, a1 int32
	var dn, do, dp, V, W, a2, dq, dr, a3, X, Y, Z, ga, s, ds, dt int32
	var du, dv, gb, dw, gc, dx, dy, a4, a5, dz, gd, ge, gf, gg, dA, dB int32
	var a6, dC, dD, gh, aa, gi, dE, dF, gj, gk, dG, dH, gl, gm, dI, dJ int32
	var gn, d, dK, a7, dL, dM, dN, ab, ac, a8, dO, dP, a9, ad, ae, af int32
	var ba, gp, gq, gr, gs, dQ, gt, gu, t, gv, gw, gx, gy, gz, bb, gA int32
	var dR, gB, dS, gC, dT, bc, dU, bd, dV, gD, gE, gF, gG, dW, dX, be int32
	var dY, dZ, gH, ag, gI, d0, d1, gJ, d2, gK, d3, d4, gL, d5, gM, gN int32
	var h, gO, bf, d6, y, gP, gQ, gR, d7, gS, d8, bg, d9, bh, ea, gT int32
	var gU, gV, eb, gW, gX, ah, gY, ec, ed, gZ, ee, g0, ef, eg, g1, eh int32
	var g2, g3, g4, ei, g5, g6, g7, g8, bi, g9, u, ha, ej, hb, ek, bj int32
	var el, bk, em, hc, hd, he, hf, en, eo, bl, ep, eq, hg, ai, hh, er int32
	var es, hi, et, hj, eu, ev, hk, ew, hl, hm, e, ex, bm, ey, ez, eA int32
	var aj, ak, bn, eB, eC, bo, al, am, an, bp, hn, ho, hp, hq, eD, hr int32
	var hs, v, ht, hu, hv, hw, hx, bq, hy, eE, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = eN, eY, fk, fx, fJ, fV, gf, gt, gF, gU, g5, he, hr
	eF = m.G0
	g = eF - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -2021227223
	j = -1
	br = 4
	eG = *(*int32)(unsafe.Add(a, uint32(l2+br)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG+87))))
	if eH&br != 0 {
		goto M
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	i = -1
N:
	if i < 0 {
		b = j
		goto a
	}
	if i != 0 {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if eJ == 0 {
		goto P
	}
	if bs != 0 {
		goto Q
	}
	ao = 1
	bv = 0
R:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bw = ap + ao
	eL = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bw <= eL {
		z = ap
		goto r
	}
	if ap < ao^1073741823 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	eN = Fn1228(m, eM)
	a = m.M
	b = j
a:
	m.G0 = g + 32
	return b
M:
	eI = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = eI
	goto N
O:
	if 3 < uint32(i) {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if e8 < 2 {
		goto s
	}
	B = -1
	ay = l2 + 16
	az = 0
T:
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bT == 0 {
		b = B
		goto a
	}
	e9 = Fn6265(m, l0, l1, bT, 0)
	a = m.M
	if -1 < e9 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	bU = 0
	fa = m.G0
	aA = fa - 16
	m.G0 = aA
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = fb + 88
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	if n == bU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = g
	w = Fn3324(m, 16915751, g)
	a = m.M
	if w == 0 {
		goto t
	}
	fc = Fn1241(m, n, w)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto u
	}
	Fn2323(m, w)
	a = m.M
u:
	if fc < 0 {
		goto t
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = fe + 88
	C = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	if C == fd {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto b
	}
	Fn2323(m, C)
	a = m.M
b:
	m.G0 = aA + 16
	b = B
	goto a
P:
	if bs != 0 {
		goto V
	}
	as = 2
	bJ = 0
W:
	at = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bK = at + as
	eW = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bK <= eW {
		A = at
		goto v
	}
	if at < as^1073741823 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = Fn1228(m, eX)
	a = m.M
	b = j
	goto a
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	eK = base.B2i32(bt == -1)
	if bt == -1 {
		goto Y
	}
	bu = 1
Z:
	ao = bu
	bv = eK
	goto R
Y:
	bu = 10
	goto Z
r:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bB = eQ + 16
	if bv == 0 {
		bF = z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = z
	bC = bB + z
	eR = -2
	*(*uint8)(unsafe.Add(a, uint32(bC)+8)) = uint8(eR)
	*(*int64)(unsafe.Add(a, uint32(bC))) = -72340172838076674
	bD = l1 + 36
	eS = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = eS + 9
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	bF = bE
aa:
	eT = 41
	*(*uint8)(unsafe.Add(a, uint32(bB+bF))) = uint8(eT)
	bG = l1 + 36
	eU = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = eU + 1
	b = 0
	goto a
S:
	eO = base.I32_div_s(bw, int32(2))
	bx = eO * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = bx
	aq = l1 + 32
	by = Fn816(m, aq, bx)
	a = m.M
	if -1 < by {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bz {
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA
	if bA != 0 {
		goto e
	}
	Fn2323(m, ar)
	a = m.M
e:
	if by < 0 {
		b = j
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	z = eP
	goto r
V:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	eV = base.B2i32(bH == -1)
	if bH == -1 {
		goto ab
	}
	bI = 2
ac:
	as = bI
	bJ = eV
	goto W
ab:
	bI = 11
	goto ac
v:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aw = e1 + 16
	if bJ == 0 {
		bS = A
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = A
	bP = aw + A
	e2 = -2
	*(*uint8)(unsafe.Add(a, uint32(bP)+8)) = uint8(e2)
	*(*int64)(unsafe.Add(a, uint32(bP))) = -72340172838076674
	bQ = l1 + 36
	e3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = e3 + 9
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = bR
ad:
	e4 = 40
	*(*uint8)(unsafe.Add(a, uint32(aw+bS))) = uint8(e4)
	ax = l1 + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	e6 = 116
	*(*uint8)(unsafe.Add(a, uint32(aw+e5+1))) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = e7 + 2
	b = 0
	goto a
X:
	eZ = base.I32_div_s(bK, int32(2))
	bL = eZ * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = bL
	au = l1 + 32
	bM = Fn816(m, au, bL)
	a = m.M
	if -1 < bM {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bO
	if bO != 0 {
		goto f
	}
	Fn2323(m, av)
	a = m.M
f:
	if bM < 0 {
		b = j
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	A = e0
	goto v
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ha != 0 {
		goto af
	}
	bj = 1
	el = 0
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	em = bk + bj
	hc = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if em <= hc {
		ai = bk
		goto w
	}
	if bk < bj^1073741823 {
		goto ah
	}
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	he = Fn1228(m, hd)
	a = m.M
	b = q
	goto a
x:
	gN = m.G0
	h = gN - 48
	m.G0 = h
	gO = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if gO != 0 {
		u = 0
		goto d
	}
	bf = -1
	d6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	gP = Fn6295(m, d6, l2, y)
	a = m.M
	if gP < 0 {
		u = bf
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if gQ < 4 {
		goto ai
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if gR != 0 {
		goto aj
	}
	bg = 1
	d9 = 0
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ea = bh + bg
	gT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ea <= gT {
		ah = bh
		goto y
	}
	if bh < bg^1073741823 {
		goto al
	}
	gU = Fn4493(m)
	a = m.M
	u = bf
d:
	m.G0 = h + 48
	b = u
	goto a
s:
	fR = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if fR != 0 {
		goto am
	}
	aS = 1
	cT = 0
an:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	cU = aT + aS
	fT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if cU <= fT {
		S = aT
		goto z
	}
	if aT < aS^1073741823 {
		goto ao
	}
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = Fn1228(m, fU)
	a = m.M
	b = j
	goto a
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = 3
	cb = l2 >> (uint(ca) % 32)
	E = b9 & cb
	F = *(*int32)(unsafe.Add(a, uint32(aD+E<<(uint(ca)%32))))
	if F != 0 {
		goto aq
	}
	H = F
	I = E
g:
	if H == 0 {
		goto A
	}
	if aD+I<<3+4 == 0 {
		goto A
	}
	J = l1 + 32
	o = l1 + 36
	ce = l1 + 40
	cf = l1 + 56
	cg = i
ar:
	ch = 0
	fg = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if fg == ch {
		ck = ch
		aG = 1
		goto as
	}
	ci = *(*int32)(unsafe.Add(a, uint32(cf)))
	fh = base.B2i32(ci == -1)
	if ci == -1 {
		goto at
	}
	cj = 1
au:
	ck = fh
	aG = cj
as:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	cl = aH + aG
	fi = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cl <= fi {
		K = aH
		goto B
	}
	if aH < aG^1073741823 {
		goto av
	}
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = Fn1228(m, fj)
	a = m.M
	b = -1
	goto a
U:
	b7 = az + 1
	if i != b7 {
		ay = ay + 4
		az = b7
		goto T
	}
	goto ap
t:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = aB + 88
	k = *(*int32)(unsafe.Add(a, uint32(b1)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(b1))) = n
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ff == 0 {
		goto aw
	}
	aC = aB + 88
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = b2
	Fn1187(m, k, n)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = k
	if D == b2 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto b
	}
	Fn2323(m, D)
	a = m.M
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(aB+88))) = n
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
	goto b
aq:
	if F == l2 {
		H = F
		I = E
		goto g
	}
	aE = cb
	cc = E
ax:
	cd = aE + cc*5 + 1
	aF = cd & b9
	G = *(*int32)(unsafe.Add(a, uint32(aD+aF<<3)))
	if G == 0 {
		H = G
		I = aF
		goto g
	}
	if G != l2 {
		aE = int32(uint32(aE) >> 5)
		cc = cd
		goto ax
	}
	H = G
	I = aF
	goto g
A:
	fF = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if fF != 0 {
		goto ay
	}
	aO = 1
	cF = 0
az:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	cG = aP + aO
	fH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if cG <= fH {
		R = aP
		goto C
	}
	if aP < aO^1073741823 {
		goto aA
	}
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = Fn1228(m, fI)
	a = m.M
	b = B
	goto a
aB:
	fs = m.G0
	c = fs - 48
	m.G0 = c
	cv = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = 3
	cy = l2 >> (uint(cx) % 32)
	L = cw & cy
	N = *(*int32)(unsafe.Add(a, uint32(aJ+L<<(uint(cx)%32))))
	if N != 0 {
		goto aC
	}
	P = N
	Q = L
h:
	if P == 0 {
		goto aD
	}
	aM = aJ + Q<<3 + 4
	if aM != 0 {
		goto aE
	}
aD:
	ft = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, ft, l2)
	a = m.M
	cC = -1
aF:
	m.G0 = c + 48
	b = cC
	goto a
at:
	cj = 10
	goto au
B:
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	cq = fn + 16
	if ck == 0 {
		ct = K
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = K
	cr = cq + K
	fo = -2
	*(*uint8)(unsafe.Add(a, uint32(cr)+8)) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(cr))) = -72340172838076674
	fp = *(*int32)(unsafe.Add(a, uint32(o)))
	cs = fp + 9
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	ct = cs
aG:
	fq = 48
	*(*uint8)(unsafe.Add(a, uint32(cq+ct))) = uint8(fq)
	fr = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fr + 1
	cu = cg + -1
	if cu != 0 {
		cg = cu
		goto ar
	}
	goto aB
av:
	fl = base.I32_div_s(cl, int32(2))
	cm = fl * 3
	*(*int32)(unsafe.Add(a, uint32(ce))) = cm
	cn = Fn816(m, J, cm)
	a = m.M
	if -1 < cn {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cp
	if cp != 0 {
		goto i
	}
	Fn2323(m, aI)
	a = m.M
i:
	if !(0 <= cn) {
		b = -1
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	K = fm
	goto B
aC:
	if N == l2 {
		P = N
		Q = L
		goto h
	}
	aK = cy
	cz = L
aH:
	cA = aK + cz*5 + 1
	aL = cA & cw
	O = *(*int32)(unsafe.Add(a, uint32(aJ+aL<<3)))
	if O == 0 {
		P = O
		Q = aL
		goto h
	}
	if O != l2 {
		aK = int32(uint32(aK) >> 5)
		cz = cA
		goto aH
	}
	P = O
	Q = aL
	goto h
aE:
	fu = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if fu != 0 {
		goto aI
	}
	fv = 103
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	cB = c + 16
	fx = Fn5146(m, cB|1, 29, 17035074, c)
	a = m.M
	fy = Fn9540(m, cB)
	a = m.M
	aN = fy
D:
	fE = Fn6267(m, l1, c+16, aN)
	a = m.M
	cC = fE >> 31
	goto aF
aI:
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(255 < p) {
		*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(p)
		fz = 104
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fz)
		aN = 2
		goto D
	}
	fA = 106
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(p)
	fB = int32(uint32(p) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(fB)
	fC = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(fC)
	fD = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(fD)
	aN = 5
	goto D
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	fG = base.B2i32(cD == -1)
	if cD == -1 {
		goto aJ
	}
	cE = 1
aK:
	aO = cE
	cF = fG
	goto az
aJ:
	cE = 10
	goto aK
C:
	fM = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	cL = fM + 16
	if cF == 0 {
		cP = R
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = R
	cM = cL + R
	fN = -2
	*(*uint8)(unsafe.Add(a, uint32(cM)+8)) = uint8(fN)
	*(*int64)(unsafe.Add(a, uint32(cM))) = -72340172838076674
	cN = l1 + 36
	fO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = fO + 9
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = cO
aL:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g+28+i))))
	*(*uint8)(unsafe.Add(a, uint32(cL+cP))) = uint8(fP)
	cQ = l1 + 36
	fQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fQ + 1
	goto x
aA:
	fK = base.I32_div_s(cG, int32(2))
	cH = fK * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = cH
	aQ = l1 + 32
	cI = Fn816(m, aQ, cH)
	a = m.M
	if -1 < cI {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cK
	if cK != 0 {
		goto j
	}
	Fn2323(m, aR)
	a = m.M
j:
	if cI < 0 {
		b = B
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	R = fL
	goto C
am:
	cR = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	fS = base.B2i32(cR == -1)
	if cR == -1 {
		goto aM
	}
	cS = 1
aN:
	aS = cS
	cT = fS
	goto an
aM:
	cS = 10
	goto aN
z:
	f = l1 + 32
	fY = *(*int32)(unsafe.Add(a, uint32(f)))
	cZ = fY + 16
	if cT == 0 {
		c3 = S
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = S
	c0 = cZ + S
	fZ = -2
	*(*uint8)(unsafe.Add(a, uint32(c0)+8)) = uint8(fZ)
	*(*int64)(unsafe.Add(a, uint32(c0))) = -72340172838076674
	c1 = l1 + 36
	f0 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = f0 + 9
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	c3 = c2
aO:
	f1 = 40
	*(*uint8)(unsafe.Add(a, uint32(cZ+c3))) = uint8(f1)
	c4 = l1 + 36
	f2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = f2 + 1
	q = -1
	aW = l2 + 16
	aX = 0
aP:
	c5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if c5 == 0 {
		b = q
		goto a
	}
	f3 = Fn6265(m, l0, l1, c5, 0)
	a = m.M
	if -1 < f3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l2
	c6 = 16
	c7 = g + c6
	c8 = 0
	f4 = m.G0
	aY = f4 - c6
	m.G0 = aY
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = f5 + 88
	r = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8
	if r == c8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = c7
	x = Fn3324(m, 16915751, c7)
	a = m.M
	if x == 0 {
		goto E
	}
	f6 = Fn1241(m, r, x)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto F
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto F
	}
	Fn2323(m, x)
	a = m.M
F:
	if f6 < 0 {
		goto E
	}
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = f8 + 88
	T = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = r
	if T == f7 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dd {
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = de
	if de != 0 {
		goto c
	}
	Fn2323(m, T)
	a = m.M
c:
	m.G0 = aY + 16
	b = q
	goto a
ao:
	fW = base.I32_div_s(cU, int32(2))
	cV = fW * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = cV
	aU = l1 + 32
	cW = Fn816(m, aU, cV)
	a = m.M
	if -1 < cW {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cY
	if cY != 0 {
		goto k
	}
	Fn2323(m, aV)
	a = m.M
k:
	if cW < 0 {
		b = j
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	S = fX
	goto z
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = 3
	dp = l2 >> (uint(do) % 32)
	V = dn & dp
	W = *(*int32)(unsafe.Add(a, uint32(a1+V<<(uint(do)%32))))
	if W != 0 {
		goto aS
	}
	Y = W
	Z = V
l:
	if Y == 0 {
		goto G
	}
	if a1+Z<<3+4 == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if ga != 0 {
		goto ae
	}
	s = l1 + 36
	ds = l1 + 40
	dt = l1 + 56
	du = 0
aT:
	dv = 0
	gb = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if gb == dv {
		dy = dv
		a4 = 1
		goto aU
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dt)))
	gc = base.B2i32(dw == -1)
	if dw == -1 {
		goto aV
	}
	dx = 1
aW:
	dy = gc
	a4 = dx
aU:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	dz = a5 + a4
	gd = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dz <= gd {
		aa = a5
		goto H
	}
	if a5 < a4^1073741823 {
		goto aX
	}
	ge = *(*int32)(unsafe.Add(a, _consts[0]))
	gf = Fn1228(m, ge)
	a = m.M
	b = -1
	goto a
aQ:
	dl = aX + 1
	if i != dl {
		aW = aW + 4
		aX = dl
		goto aP
	}
	goto aR
E:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	df = aZ + 88
	l = *(*int32)(unsafe.Add(a, uint32(df)))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(df))) = r
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f9 == 0 {
		goto aY
	}
	a0 = aZ + 88
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg
	Fn1187(m, l, r)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = l
	if U == dg {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = di
	if di != 0 {
		goto c
	}
	Fn2323(m, U)
	a = m.M
	goto c
aY:
	*(*int32)(unsafe.Add(a, uint32(aZ+88))) = r
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
	goto c
aS:
	if W == l2 {
		Y = W
		Z = V
		goto l
	}
	a2 = dp
	dq = V
aZ:
	dr = a2 + dq*5 + 1
	a3 = dr & dn
	X = *(*int32)(unsafe.Add(a, uint32(a1+a3<<3)))
	if X == 0 {
		Y = X
		Z = a3
		goto l
	}
	if X != l2 {
		a2 = int32(uint32(a2) >> 5)
		dq = dr
		goto aZ
	}
	Y = X
	Z = a3
	goto l
G:
	gB = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if gB != 0 {
		goto a0
	}
	bc = 1
	dU = 0
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	dV = bd + bc
	gD = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if dV <= gD {
		ag = bd
		goto I
	}
	if bd < bc^1073741823 {
		goto a2
	}
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	gF = Fn1228(m, gE)
	a = m.M
	b = q
	goto a
a3:
	gn = m.G0
	d = gn - 48
	m.G0 = d
	dK = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = 3
	dN = l2 >> (uint(dM) % 32)
	ab = dL & dN
	ac = *(*int32)(unsafe.Add(a, uint32(a7+ab<<(uint(dM)%32))))
	if ac != 0 {
		goto a4
	}
	ae = ac
	af = ab
m:
	if ae == 0 {
		goto a5
	}
	ba = a7 + af<<3 + 4
	if ba != 0 {
		goto a6
	}
a5:
	gp = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, gp, l2)
	a = m.M
	dR = -1
a7:
	m.G0 = d + 48
	b = dR
	goto a
aV:
	dx = 10
	goto aW
H:
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	dE = gi + 16
	if dy == 0 {
		dH = aa
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = aa
	dF = dE + aa
	gj = -2
	*(*uint8)(unsafe.Add(a, uint32(dF)+8)) = uint8(gj)
	*(*int64)(unsafe.Add(a, uint32(dF))) = -72340172838076674
	gk = *(*int32)(unsafe.Add(a, uint32(s)))
	dG = gk + 9
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	dH = dG
a8:
	gl = 48
	*(*uint8)(unsafe.Add(a, uint32(dE+dH))) = uint8(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(s)))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gm + dI
	dJ = du + dI
	if dJ <= i {
		du = dJ
		goto aT
	}
	goto a3
aX:
	gg = base.I32_div_s(dz, int32(2))
	dA = gg * 3
	*(*int32)(unsafe.Add(a, uint32(ds))) = dA
	dB = Fn816(m, f, dA)
	a = m.M
	if -1 < dB {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dD
	if dD != 0 {
		goto n
	}
	Fn2323(m, a6)
	a = m.M
n:
	if !(0 <= dB) {
		b = -1
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = gh
	goto H
a4:
	if ac == l2 {
		ae = ac
		af = ab
		goto m
	}
	a8 = dN
	dO = ab
a9:
	dP = a8 + dO*5 + 1
	a9 = dP & dL
	ad = *(*int32)(unsafe.Add(a, uint32(a7+a9<<3)))
	if ad == 0 {
		ae = ad
		af = a9
		goto m
	}
	if ad != l2 {
		a8 = int32(uint32(a8) >> 5)
		dO = dP
		goto a9
	}
	ae = ad
	af = a9
	goto m
a6:
	gq = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if gq != 0 {
		goto ba
	}
	gr = 103
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	dQ = d + 16
	gt = Fn5146(m, dQ|1, 29, 17035074, d)
	a = m.M
	gu = Fn9540(m, dQ)
	a = m.M
	bb = gu
J:
	gA = Fn6267(m, l1, d+16, bb)
	a = m.M
	dR = gA >> 31
	goto a7
ba:
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	if !(255 < t) {
		*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
		gv = 104
		*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(gv)
		bb = 2
		goto J
	}
	gw = 106
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(gw)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	gx = int32(uint32(t) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(gx)
	gy = int32(uint32(t) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(gy)
	gz = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(gz)
	bb = 5
	goto J
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	gC = base.B2i32(dS == -1)
	if dS == -1 {
		goto bb
	}
	dT = 1
bc:
	bc = dT
	dU = gC
	goto a1
bb:
	dT = 10
	goto bc
I:
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	d0 = gI + 16
	if dU == 0 {
		d4 = ag
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = ag
	d1 = d0 + ag
	gJ = -2
	*(*uint8)(unsafe.Add(a, uint32(d1)+8)) = uint8(gJ)
	*(*int64)(unsafe.Add(a, uint32(d1))) = -72340172838076674
	d2 = l1 + 36
	gK = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = gK + 9
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = d3
bd:
	gL = 116
	*(*uint8)(unsafe.Add(a, uint32(d0+d4))) = uint8(gL)
	d5 = l1 + 36
	gM = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = gM + 1
	goto x
a2:
	gG = base.I32_div_s(dV, int32(2))
	dW = gG * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = dW
	dX = Fn816(m, f, dW)
	a = m.M
	if -1 < dX {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dZ
	if dZ != 0 {
		goto o
	}
	Fn2323(m, be)
	a = m.M
o:
	if dX < 0 {
		b = q
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ag = gH
	goto I
ai:
	g3 = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if g3 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	g4 = 112
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(g4)
	ei = h + 16
	g5 = Fn5146(m, ei|1, 29, 17035074, h)
	a = m.M
	g6 = Fn9540(m, ei)
	a = m.M
	bi = g6
K:
	g9 = Fn6267(m, l1, h+16, bi)
	a = m.M
	u = g9 >> 31
	goto d
aj:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	gS = base.B2i32(d7 == -1)
	if d7 == -1 {
		goto bf
	}
	d8 = 1
bg:
	bg = d8
	d9 = gS
	goto ak
bf:
	d8 = 10
	goto bg
y:
	gY = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ec = gY + 16
	if d9 == 0 {
		eg = ah
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = ah
	ed = ec + ah
	gZ = -2
	*(*uint8)(unsafe.Add(a, uint32(ed)+8)) = uint8(gZ)
	*(*int64)(unsafe.Add(a, uint32(ed))) = -72340172838076674
	ee = l1 + 36
	g0 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = g0 + 9
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	eg = ef
bh:
	g1 = 148
	*(*uint8)(unsafe.Add(a, uint32(ec+eg))) = uint8(g1)
	eh = l1 + 36
	g2 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = g2 + 1
	u = 0
	goto d
al:
	gV = base.I32_div_s(ea, int32(2))
	eb = gV * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = eb
	gW = Fn817(m, l1+32, eb)
	a = m.M
	if gW < 0 {
		u = bf
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ah = gX
	goto y
be:
	if !(255 < y) {
		*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(y)
		g7 = 113
		*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(g7)
		bi = 2
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = y
	g8 = 114
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(g8)
	bi = 5
	goto K
af:
	ej = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	hb = base.B2i32(ej == -1)
	if ej == -1 {
		goto bi
	}
	ek = 1
bj:
	bj = ek
	el = hb
	goto ag
bi:
	ek = 10
	goto bj
w:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	er = hh + 16
	if el == 0 {
		ev = ai
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = ai
	es = er + ai
	hi = -2
	*(*uint8)(unsafe.Add(a, uint32(es)+8)) = uint8(hi)
	*(*int64)(unsafe.Add(a, uint32(es))) = -72340172838076674
	et = l1 + 36
	hj = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = hj + 9
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	ev = eu
bk:
	hk = 49
	*(*uint8)(unsafe.Add(a, uint32(er+ev))) = uint8(hk)
	ew = l1 + 36
	hl = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hl + 1
	hm = m.G0
	e = hm - 48
	m.G0 = e
	ex = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bm = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = 3
	eA = l2 >> (uint(ez) % 32)
	aj = ey & eA
	ak = *(*int32)(unsafe.Add(a, uint32(bm+aj<<(uint(ez)%32))))
	if ak != 0 {
		goto bl
	}
	am = ak
	an = aj
p:
	if am == 0 {
		goto bm
	}
	bp = bm + an<<3 + 4
	if bp != 0 {
		goto bn
	}
bm:
	hn = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, hn, l2)
	a = m.M
	eE = -1
bo:
	m.G0 = e + 48
	b = eE
	goto a
ah:
	hf = base.I32_div_s(em, int32(2))
	en = hf * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = en
	eo = Fn816(m, f, en)
	a = m.M
	if -1 < eo {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ep {
		goto q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eq
	if eq != 0 {
		goto q
	}
	Fn2323(m, bl)
	a = m.M
q:
	if eo < 0 {
		b = q
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ai = hg
	goto w
bl:
	if ak == l2 {
		am = ak
		an = aj
		goto p
	}
	bn = eA
	eB = aj
bp:
	eC = bn + eB*5 + 1
	bo = eC & ey
	al = *(*int32)(unsafe.Add(a, uint32(bm+bo<<3)))
	if al == 0 {
		am = al
		an = bo
		goto p
	}
	if al != l2 {
		bn = int32(uint32(bn) >> 5)
		eB = eC
		goto bp
	}
	am = al
	an = bo
	goto p
bn:
	ho = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if ho != 0 {
		goto bq
	}
	hp = 103
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hq
	eD = e + 16
	hr = Fn5146(m, eD|1, 29, 17035074, e)
	a = m.M
	hs = Fn9540(m, eD)
	a = m.M
	bq = hs
L:
	hy = Fn6267(m, l1, e+16, bq)
	a = m.M
	eE = hy >> 31
	goto bo
bq:
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	if !(255 < v) {
		*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(v)
		ht = 104
		*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ht)
		bq = 2
		goto L
	}
	hu = 106
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(hu)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(v)
	hv = int32(uint32(v) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(hv)
	hw = int32(uint32(v) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(hw)
	hx = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(hx)
	bq = 5
	goto L
}
func Fn6277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, b, X, Y, y, q, Z, c, l, aa, ab, ac, n, j, z, A int32
	var B, r, ad, d, o, ae, af, ag, h, C, D, f, s, E, F, G int32
	var t, ah, ai, H, aj, ak, e, al, u, I, k, am, an, ao, J, ap int32
	var K, v, L, w, N, aq, ar, as, O, at, au, p, av, P, Q, aw int32
	var R, ax, S, T, ay, U, az, aA, aB, V, aC, aD, aE, aF, x, aG int32
	var i, g int32
	_, _ = ar, aC
	W = m.G0
	b = W - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 4 < X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Y != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19573120
	y = 17019502
	q = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	l = Fn5126(m, y, q)
	a = m.M
	if l < q {
		n = q
		goto c
	}
	if l != 0 {
		goto j
	}
	n = 19619644
c:
	m.G0 = c + 16
	f = n
d:
	if f != 0 {
		goto k
	}
	g = -1
a:
	m.G0 = b + 48
	return g
h:
	G = -1
	t = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if t < 0 {
		g = G
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	ai = 150
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(ai)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	aj = Fn6284(m, l1, b+39, 9, ah, t, l2)
	a = m.M
	if aj < H {
		g = G
		goto a
	}
	ak = m.G0
	e = ak - 48
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if al != 0 {
		i = 0
		goto b
	}
	u = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	k = *(*int32)(unsafe.Add(a, uint32(I+4)))
	am = Fn6295(m, I, l2, k)
	a = m.M
	if am < 0 {
		i = u
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if an < 4 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ao != 0 {
		goto m
	}
	v = 1
	L = 0
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	N = w + v
	aq = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if N <= aq {
		p = w
		goto f
	}
	if w < v^1073741823 {
		goto o
	}
	ar = Fn4493(m)
	a = m.M
	i = u
b:
	m.G0 = e + 48
	g = i
	goto a
i:
	j = Fn804(m, l2)
	a = m.M
	if j != 0 {
		goto p
	}
	g = -1
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	if l == 1 {
		ab = Fn5127(m, c+8, c+4)
		a = m.M
		n = ab
		goto c
	}
	ac = Fn5128(m, c+8, c+4, 0, l)
	a = m.M
	n = ac
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19573120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	z = 17019417
	A = 16
	B = b + A
	r = 0
	ad = m.G0
	d = ad - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	o = Fn5126(m, z, r)
	a = m.M
	if o < r {
		h = r
		goto e
	}
	if o != 0 {
		goto q
	}
	h = 19619644
e:
	m.G0 = d + 16
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		f = h
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		f = h
		goto d
	}
	Fn2323(m, j)
	a = m.M
	f = h
	goto d
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	if o == 1 {
		af = Fn5127(m, d+8, d+4)
		a = m.M
		h = af
		goto e
	}
	ag = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	h = ag
	goto e
k:
	s = Fn6282(m, l0, l1, f, l2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		g = s
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = s
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = s
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if aA != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	aB = 112
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	V = e + 16
	aC = Fn5146(m, V|1, 29, 17035074, e)
	a = m.M
	aD = Fn9540(m, V)
	a = m.M
	x = aD
g:
	aG = Fn6267(m, l1, e+16, x)
	a = m.M
	i = aG >> 31
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ap = base.B2i32(J == -1)
	if J == -1 {
		goto s
	}
	K = 1
t:
	v = K
	L = ap
	goto n
s:
	K = 10
	goto t
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	P = av + 16
	if L == 0 {
		T = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = p
	Q = P + p
	aw = -2
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(Q))) = -72340172838076674
	R = l1 + 36
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	S = ax + 9
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = S
u:
	ay = 148
	*(*uint8)(unsafe.Add(a, uint32(P+T))) = uint8(ay)
	U = l1 + 36
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
	i = 0
	goto b
o:
	as = base.I32_div_s(N, int32(2))
	O = as * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = O
	at = Fn817(m, l1+32, O)
	a = m.M
	if at < 0 {
		i = u
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	p = au
	goto f
r:
	if !(255 < k) {
		*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(k)
		aE = 113
		*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aE)
		x = 2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = k
	aF = 114
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aF)
	x = 5
	goto g
}
func Fn6279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, t, n, G, d, j, H, I, J, g, o, u, v, w, x int32
	var y, p, K, e, k, L, N, O, h, q, z, A, B, C, r, P int32
	var f, l, Q, R, S, i, s, D, E, T, b int32
	F = m.G0
	c = F - 48
	m.G0 = c
	if l2 != 19619832 {
		if l2 != 19635696 {
			if l2 != 19620224 {
				T = Fn6281(m, l0, l1, l2, 0)
				a = m.M
				b = T
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+36)) = 19620436
				*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19638356
				B = 17018031
				C = c + 32
				r = 0
				P = m.G0
				f = P - 16
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f))) = C
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
				l = Fn5126(m, B, r)
				a = m.M
				if l < r {
					i = r
				} else {
					if l != 0 {
						Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
						if l != 1 {
							S = Fn5128(m, f+8, f+4, 0, l)
							a = m.M
							i = S
						} else {
							R = Fn5127(m, f+8, f+4)
							a = m.M
							i = R
						}
					} else {
						i = 19619644
					}
				}
				m.G0 = f + 16
				if i != 0 {
					s = Fn6282(m, l0, l1, i, 19620224)
					a = m.M
					D = *(*int32)(unsafe.Add(a, uint32(i)))
					if 1073741823 < D {
						b = s
					} else {
						E = D + -1
						*(*int32)(unsafe.Add(a, uint32(i))) = E
						if E != 0 {
							b = s
						} else {
							Fn2323(m, i)
							a = m.M
							b = s
						}
					}
				} else {
					b = -1
				}
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = 19635908
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19638356
			w = 17018031
			x = 16
			y = c + x
			p = 0
			K = m.G0
			e = K - x
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e))) = y
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
			k = Fn5126(m, w, p)
			a = m.M
			if k < p {
				h = p
			} else {
				if k != 0 {
					L = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
					if k != 1 {
						O = Fn5128(m, e+8, e+4, 0, k)
						a = m.M
						h = O
					} else {
						N = Fn5127(m, e+8, e+4)
						a = m.M
						h = N
					}
				} else {
					h = 19619644
				}
			}
			m.G0 = e + 16
			if h != 0 {
				q = Fn6282(m, l0, l1, h, 19635696)
				a = m.M
				z = *(*int32)(unsafe.Add(a, uint32(h)))
				if 1073741823 < z {
					b = q
				} else {
					A = z + -1
					*(*int32)(unsafe.Add(a, uint32(h))) = A
					if A != 0 {
						b = q
					} else {
						Fn2323(m, h)
						a = m.M
						b = q
					}
				}
			} else {
				b = -1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619644
		*(*int32)(unsafe.Add(a, uint32(c))) = 19638356
		t = 17018031
		n = 0
		G = m.G0
		d = G - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
		j = Fn5126(m, t, n)
		a = m.M
		if j < n {
			g = n
		} else {
			if j != 0 {
				H = *(*int32)(unsafe.Add(a, uint32(d)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
				if j != 1 {
					J = Fn5128(m, d+8, d+4, 0, j)
					a = m.M
					g = J
				} else {
					I = Fn5127(m, d+8, d+4)
					a = m.M
					g = I
				}
			} else {
				g = 19619644
			}
		}
		m.G0 = d + 16
		if g != 0 {
			o = Fn6282(m, l0, l1, g, 19619832)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < u {
				b = o
			} else {
				v = u + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = v
				if v != 0 {
					b = o
				} else {
					Fn2323(m, g)
					a = m.M
					b = o
				}
			}
		} else {
			b = -1
		}
	}
	m.G0 = c + 48
	return b
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, in, b, cx, io, cy, aW, U, cz, cA, ip, N, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, c, cB, cC, aX, cD, aY, aZ, ak, a0 int32
	var V, a1, cE, a2, iB, d, O, iC, iD, a3, j, o, al, cF, iE, iF int32
	var iG, cG, iH, iI, iJ, cH, iK, cI, iL, W, cJ, iM, cK, iN, cL, iO int32
	var cM, iP, cN, iQ, cO, iR, a4, cP, a5, cQ, iS, cR, iT, cS, iU, cT int32
	var iV, cU, iW, cV, iX, a6, a7, cW, iY, cX, iZ, cY, i0, cZ, i1, c0 int32
	var i2, c1, i3, a8, P, c2, i4, i5, a9, i6, c3, c4, ba, c5, bb, am int32
	var y, i7, i8, i9, c6, ja, jb, c7, c8, bc, c9, da, jc, bd, be, db int32
	var bf, dc, jd, an, dd, bg, de, je, df, jf, dg, jg, bh, dh, jh, ji int32
	var jj, C, di, dj, bi, jk, z, jl, jm, jn, jo, jp, jq, jr, js, dk int32
	var jt, ju, jv, jw, jx, f, jy, jz, dl, dm, bj, dn, jA, D, ao, jB int32
	var X, bk, jC, jD, jE, jF, jG, jH, bl, do, dp, dq, dr, Y, bm, jI int32
	var jJ, jK, ds, dt, ap, du, jL, aq, bn, dv, dw, Z, aa, ar, dx, bo int32
	var dy, dz, dA, bp, dB, dC, dD, jM, dE, jN, dF, dG, dH, k, bq, A int32
	var E, dI, dJ, dK, dL, dM, dN, jO, ab, br, jP, jQ, jR, jS, jT, jU int32
	var bs, dO, dP, dQ, dR, ac, bt, jV, jW, jX, dS, dT, as, dU, jY, at int32
	var bu, dV, dW, ad, ae, au, dX, dY, dZ, d0, d1, d2, bv, d3, d4, d5 int32
	var jZ, d6, j0, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, j1, eh, j2 int32
	var ei, ej, ek, el, Q, em, j3, j4, en, j5, eo, j6, ep, j7, j8, eq int32
	var j9, er, ka, kb, kc, es, af, kd, ke, bw, et, F, kf, bx, eu, av int32
	var ev, ew, ex, ey, by, ez, eA, eB, eC, ag, bz, eD, kg, kh, bA, eE int32
	var eF, eG, u, bB, eH, eI, eJ, ki, kj, eK, kk, eL, kl, km, kn, eM int32
	var aw, ko, kp, kq, bC, eN, G, kr, bD, eO, ax, eP, eQ, eR, eS, bE int32
	var eT, eU, ay, eV, ks, kt, ku, bF, eW, eX, eY, eZ, bG, e0, e1, H int32
	var e2, bH, e3, e4, p, e5, bI, bJ, kv, I, bK, kw, kx, ky, e6, e7 int32
	var R, kz, e8, e9, kA, fa, kB, fb, fc, kC, fd, fe, ff, kD, ah, fg int32
	var fh, fi, az, aA, bL, aB, fj, fk, fl, kE, aC, B, kF, kG, bM, fm int32
	var fn, fo, kH, fp, kI, fq, kJ, kK, kL, kM, kN, kO, g, fr, kP, fs int32
	var kQ, ft, fu, bN, fv, fw, kR, kS, kT, fx, kU, kV, v, bO, fy, fz int32
	var kW, kX, fA, kY, kZ, k0, k1, fB, k2, k3, k4, k5, fC, k6, k7, k8 int32
	var k9, la, lb, lc, fD, ld, bP, fE, aD, fF, le, lf, fG, lg, lh, fH int32
	var li, fI, bQ, fJ, bR, fK, lj, lk, ll, lm, fL, bS, fM, bT, fN, fO int32
	var ln, aE, lo, fP, fQ, lp, fR, lq, fS, fT, lr, fU, ls, fV, fW, lt int32
	var lu, bU, lv, bV, fX, fY, fZ, f0, lw, aF, S, f1, f2, f3, lx, f4 int32
	var ly, lz, lA, f5, lB, f6, bW, f7, bX, f8, lC, lD, lE, lF, f9, ga int32
	var bY, gb, gc, lG, aG, lH, gd, ge, lI, lJ, gf, gg, lK, lL, gh, lM int32
	var lN, gi, lO, gj, bZ, gk, b0, gl, lP, lQ, lR, lS, gm, b1, gn, b2 int32
	var gp, gq, lT, aH, lU, gr, gs, lV, gt, lW, gu, gv, lX, gw, lY, b3 int32
	var lZ, l4, l5, l6, b4, aI, b5, l, gx, l7, l8, gy, l9, gz, ma, mb int32
	var mc, gA, aJ, md, me, mf, b6, gB, J, mg, b7, gC, aK, gD, gE, gF int32
	var gG, gH, h, mh, gI, mi, gJ, gK, b8, gL, gM, mj, mk, ml, gN, mm int32
	var mn, w, b9, gO, gP, mo, mp, gQ, mq, mr, ms, mt, gR, mu, mv, mw int32
	var mx, gS, my, mz, mA, mB, mC, mD, mE, gT, mF, ca, aL, gU, gV, aM int32
	var mG, gW, mH, gX, gY, cb, gZ, g0, mI, mJ, mK, g1, mL, mM, g2, cc int32
	var g3, g4, mN, mO, mP, mQ, g5, mR, cd, mS, n, g6, mT, mU, g7, mV int32
	var g8, mW, mX, mY, g9, aN, mZ, m0, m1, m2, ce, ha, K, m3, cf, hb int32
	var aO, hc, hd, he, hf, hg, i, m4, hh, m5, hi, hj, cg, hk, hl, m6 int32
	var m7, m8, hm, m9, na, x, ch, hn, ho, nb, nc, hp, nd, ne, nf, ng int32
	var hq, nh, ni, nj, nk, hr, nl, nm, nn, no, np, nq, nr, hs, ns, ci int32
	var aP, ht, hu, aQ, nt, hv, nu, hw, hx, cj, hy, hz, nv, nw, nx, hA int32
	var ny, nz, hB, ck, hC, hD, nA, nB, nC, nD, hE, nE, cl, hF, nF, cm int32
	var hG, nG, nH, hH, nI, aR, nJ, hI, nK, hJ, hK, cn, hL, hM, nL, nM int32
	var nN, hN, nO, nP, hO, co, hP, hQ, nQ, nR, nS, nT, hR, nU, cp, aS int32
	var nV, hS, nW, hT, hU, cq, hV, hW, nX, nY, nZ, hX, n0, n1, hY, cr int32
	var hZ, h0, n2, n3, n4, n5, h1, n6, cs, h2, n7, e, n8, q, n9, ct int32
	var h3, ai, oa, ob, oc, h4, od, h5, cu, h6, cv, h7, oe, of, og, h8 int32
	var oh, oi, aT, oj, h9, ia, ok, ib, ol, ic, id, om, ie, on, oo, op int32
	var ig, oq, or, os, ot, cw, ou, T, r, s, aU, ih, ii, t, L, aV int32
	var ij, ik, il, im int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iu, iz, ji, jp, jw, jK, jX, ke, kq, ku, kC, kK, kS, ll, lE, lR
	_, _, _, _, _, _, _, _, _, _ = mf, mk, mJ, m2, m7, nw, nM, nY, of, oq
	aj = 0
	in = m.G0
	b = in - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	if l3 == aj {
		goto aU
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	U = l3
F:
	cz = -1
	cA = 19725508
	ip = m.G0
	N = ip - 32
	m.G0 = N
	iq = *(*int32)(unsafe.Add(a, uint32(U+4)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+87))))
	if ir&16 != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = U
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[15]))
	iu = Fn4454(m, it, 16951421, N)
	a = m.M
	c = is
G:
	m.G0 = N + 32
	if c != 0 {
		goto aX
	}
	r = 0
	s = cz
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aU == 0 {
		t = r
		L = s
		goto k
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ih {
		t = r
		L = s
		goto k
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ii
	if ii != 0 {
		t = r
		L = s
		goto k
	}
	Fn2323(m, aU)
	a = m.M
	t = r
	L = s
k:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV == 0 {
		goto s
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ij {
		goto s
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ik
	if ik != 0 {
		goto s
	}
	Fn2323(m, aV)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	il = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < il {
		goto t
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = im
	if im != 0 {
		goto t
	}
	Fn2323(m, t)
	a = m.M
t:
	m.G0 = b + 128
	return L
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	t = c
	L = -1
	goto k
u:
	n8 = m.G0
	q = n8 - 48
	m.G0 = q
	n9 = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if n9 != 0 {
		T = 0
		goto l
	}
	ct = -1
	h3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(h3+4)))
	oa = Fn6295(m, h3, l2, ai)
	a = m.M
	if oa < 0 {
		T = ct
		goto l
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if ob < 4 {
		goto aY
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if oc != 0 {
		goto aZ
	}
	cu = 1
	h6 = 0
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h7 = cv + cu
	oe = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if h7 <= oe {
		aT = cv
		goto H
	}
	if cv < cu^1073741823 {
		goto a1
	}
	of = Fn4493(m)
	a = m.M
	T = ct
l:
	m.G0 = q + 48
	r = c
	s = T
	goto f
a:
	r = e
	s = -1
	goto f
aU:
	io = Fn2340(m, l2, 19702692, b+116)
	a = m.M
	if !(0 <= io) {
		t = aj
		L = -1
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cy != 0 {
		U = cy
		goto F
	}
	aW = Fn2349(m, l2, 19702160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	if aW != 0 {
		U = aW
		goto F
	}
	e = 0
	goto a
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cC = cB + -1
	if 1 <= cC {
		goto a2
	}
	bb = 0
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb != 0 {
		goto a3
	}
	be = am
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if db < 1 {
		goto J
	}
	bf = 0
	dc = db
a5:
	jd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = *(*int32)(unsafe.Add(a, uint32(jd+bf)))
	dd = 16978071
	bg = 0
	de = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if de&64 == bg {
		bh = bg
		goto K
	}
	je = Fn9540(m, dd)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if je != df {
		bh = bg
		goto K
	}
	if de&32 == 0 {
		goto a6
	}
	dg = an + 20
a7:
	jg = Fn9530(m, dg, dd, df)
	a = m.M
	bh = base.B2i32(jg == 0)
K:
	if bh != 0 {
		goto a8
	}
	dh = dc + -1
	if dh == 0 {
		goto J
	}
	bf = bf + 4
	dc = dh
	goto a5
aW:
	iv = *(*int32)(unsafe.Add(a, _consts[23]))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv+87))))
	if iw&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+16)) = cA
		ix = 0
		iy = *(*int32)(unsafe.Add(a, _consts[15]))
		iz = Fn4454(m, iy, 16951421, N+16)
		a = m.M
		c = ix
		goto G
	}
	iA = Fn3465(m, U, cA, cz)
	a = m.M
	c = iA
	goto G
a2:
	aX = c + 12
	cD = cB
	aY = cC
	aZ = 0
a9:
	a0 = aY << 2
	a1 = aY
	a2 = cD
	ak = a0
	V = a1
	cE = a2
ba:
	iB = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = *(*int32)(unsafe.Add(a, uint32(iB+ak)))
	O = 0
	iC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+87))))
	if iD&16 == O {
		P = O
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 < 3 {
		P = O
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+16)))
	o = j & 32
	al = int32(uint32(j)>>2) & 7
	switch al + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	if o == 0 {
		goto bd
	}
	if j&64 != 0 {
		goto be
	}
	cH = 28
bf:
	cI = d + cH
bg:
	iL = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = iL
p:
	if W != 95 {
		P = O
		goto m
	}
	switch al + -1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	if o == 0 {
		goto bj
	}
	if j&64 != 0 {
		goto bk
	}
	cN = 28
bl:
	cO = d + cN
bm:
	iR = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	a4 = iR
L:
	if a4 != 95 {
		P = O
		goto m
	}
	cP = -1
	a5 = a3 + cP
	switch al + cP {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	if o == 0 {
		goto bp
	}
	if j&64 != 0 {
		goto bq
	}
	cU = 28
br:
	cV = d + cU
bs:
	iX = *(*int32)(unsafe.Add(a, uint32(cV+a5<<2)))
	a6 = iX
M:
	if a6 != 95 {
		goto bt
	}
	a7 = a3 + -2
	switch al + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	if o == 0 {
		goto bw
	}
	if j&64 != 0 {
		goto bx
	}
	c0 = 28
by:
	c1 = d + c0
bz:
	i3 = *(*int32)(unsafe.Add(a, uint32(c1+a7<<2)))
	a8 = i3
N:
	if a8 == 95 {
		P = O
		goto m
	}
bt:
	P = 1
m:
	if P != 0 {
		goto bA
	}
	c2 = V + -1
	if c2 < 1 {
		bb = aZ
		goto I
	}
	a0 = ak + -4
	a1 = c2
	a2 = V
	ak = a0
	V = a1
	cE = a2
	goto ba
bB:
	bb = ba
	goto I
bA:
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4+cE<<2+-8)))
	a9 = Fn5561(m, i5, d)
	a = m.M
	if a9 == 0 {
		e = c
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i6+ak))) = a9
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto O
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto O
	}
	Fn2323(m, d)
	a = m.M
O:
	if a9 == d {
		goto bC
	}
	ba = 1
bD:
	c5 = V + -1
	if 0 < c5 {
		cD = V
		aY = c5
		aZ = ba
		goto a9
	}
	goto bB
bc:
	if o == 0 {
		goto bE
	}
	if j&64 != 0 {
		goto bF
	}
	cG = 28
bG:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(d+cG))))
	W = iH
	goto p
bb:
	if o == 0 {
		goto bH
	}
	if j&64 != 0 {
		goto bI
	}
	cF = 28
bJ:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(d+cF))))
	W = iE
	goto p
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(d+28)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	W = iG
	goto p
bI:
	cF = 20
	goto bJ
bE:
	iI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	W = iJ
	goto p
bF:
	cG = 20
	goto bG
bd:
	iK = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cI = iK
	goto bg
be:
	cH = 20
	goto bf
bi:
	if o == 0 {
		goto bK
	}
	if j&64 != 0 {
		goto bL
	}
	cL = 28
bM:
	cM = d + cL
bN:
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(cM+2))))
	a4 = iP
	goto L
bh:
	if o == 0 {
		goto bO
	}
	if j&64 != 0 {
		goto bP
	}
	cJ = 28
bQ:
	cK = d + cJ
bR:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cK+1))))
	a4 = iN
	goto L
bO:
	iM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cK = iM
	goto bR
bP:
	cJ = 20
	goto bQ
bK:
	iO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cM = iO
	goto bN
bL:
	cL = 20
	goto bM
bj:
	iQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cO = iQ
	goto bm
bk:
	cN = 20
	goto bl
bo:
	if o == 0 {
		goto bS
	}
	if j&64 != 0 {
		goto bT
	}
	cS = 28
bU:
	cT = d + cS
bV:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(cT+a5<<1))))
	a6 = iV
	goto M
bn:
	if o == 0 {
		goto bW
	}
	if j&64 != 0 {
		goto bX
	}
	cQ = 28
bY:
	cR = d + cQ
bZ:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+a5))))
	a6 = iT
	goto M
bW:
	iS = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cR = iS
	goto bZ
bX:
	cQ = 20
	goto bY
bS:
	iU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cT = iU
	goto bV
bT:
	cS = 20
	goto bU
bp:
	iW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cV = iW
	goto bs
bq:
	cU = 20
	goto br
bv:
	if o == 0 {
		goto b0
	}
	if j&64 != 0 {
		goto b1
	}
	cY = 28
b2:
	cZ = d + cY
b3:
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+a7<<1))))
	a8 = i1
	goto N
bu:
	if o == 0 {
		goto b4
	}
	if j&64 != 0 {
		goto b5
	}
	cW = 28
b6:
	cX = d + cW
b7:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cX+a7))))
	a8 = iZ
	goto N
b4:
	iY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cX = iY
	goto b7
b5:
	cW = 20
	goto b6
b0:
	i0 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cZ = i0
	goto b3
b1:
	cY = 20
	goto b2
bw:
	i2 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c1 = i2
	goto bz
bx:
	c0 = 20
	goto by
bC:
	ba = aZ
	goto bD
a3:
	y = Fn594(m, c, 16903895)
	a = m.M
	if y != 0 {
		goto b8
	}
	bc = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	c9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c9 {
		bd = bc
		goto ca
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = da
	if da != 0 {
		goto cb
	}
	Fn2323(m, am)
	a = m.M
cb:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bd = jc
ca:
	if bd == 0 {
		e = c
		goto a
	}
	be = bd
	goto a4
b8:
	i7 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7+87))))
	if i8&2 == 0 {
		goto cc
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	c6 = i9
cd:
	ja = *(*int32)(unsafe.Add(a, uint32(y+8)))
	jb = Fn3437(m, 19725508, c6, ja)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto P
	}
	Fn2323(m, y)
	a = m.M
P:
	bc = jb
	goto b9
cc:
	c6 = y + 16
	goto cd
J:
	jj = Fn2340(m, l2, 19702064, b+104)
	a = m.M
	if jj < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto ce
	}
	if C != 19619644 {
		el = C
		goto Q
	}
ce:
	if C == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dj
	if dj != 0 {
		goto v
	}
	Fn2323(m, C)
	a = m.M
v:
	bi = 19716760
	jk = m.G0
	z = jk - 32
	m.G0 = z
	jl = *(*int32)(unsafe.Add(a, _consts[24]))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl+87))))
	if jm&16 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	jn = 0
	jo = *(*int32)(unsafe.Add(a, _consts[15]))
	jp = Fn4454(m, jo, 17030080, z)
	a = m.M
	f = jn
R:
	m.G0 = z + 32
	if f == 0 {
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if jy != 19611248 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
ch:
	jz = Fn1938(m, f, b+120, b+104, b+124, 0)
	a = m.M
	if jz == 0 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm + 1
ci:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dn = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dn {
		D = bj
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dn + 1
	jA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	D = jA
cj:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jB = m.G0
	X = jB - 16
	m.G0 = X
	bk = -1
	if D == 19619644 {
		Z = bk
		goto q
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jC+87))))
	if jD&16 == 0 {
		goto S
	}
	jE = Fn3447(m, ao, 16942191)
	a = m.M
	if jE != 0 {
		Z = bk
		goto q
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF+87))))
	if jG&16 == 0 {
		goto S
	}
	jH = Fn3447(m, ao, 16942081)
	a = m.M
	if jH != 0 {
		Z = bk
		goto q
	}
S:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = D
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		dp = bl
		goto ck
	}
	do = bl + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = do
	dp = do
ck:
	dq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dq < 1 {
		aq = D
		bn = dp
		goto cl
	}
	dr = dq
	Y = D
	bm = 0
cm:
	jI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI+bm)))
	jK = Fn2340(m, Y, jJ, X+12)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= ds {
		goto T
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto T
	}
	Fn2323(m, Y)
	a = m.M
T:
	ap = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if ap == 0 {
		goto cn
	}
	du = dr + -1
	if du != 0 {
		dr = du
		Y = ap
		bm = bm + 4
		goto cm
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	bn = jL
cl:
	if 1073741823 < bn {
		goto U
	}
	dv = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto U
	}
	Fn2323(m, aq)
	a = m.M
U:
	if aq != l2 {
		goto co
	}
	dw = 0
cp:
	Z = dw
q:
	m.G0 = X + 16
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Z != 0 {
		goto cq
	}
	if 1073741823 < ar {
		goto V
	}
	dx = ar + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		goto V
	}
	Fn2323(m, aa)
	a = m.M
V:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto W
	}
	Fn2323(m, f)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	H = bo
cr:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if e2 < 2 {
		fV = e2
		goto X
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e3 + 1
cs:
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = e4 + 1
ct:
	p = Fn2800(m, H, bH)
	a = m.M
	if p == 0 {
		e = c
		goto a
	}
	e5 = 16
	bI = *(*int32)(unsafe.Add(a, uint32(l0+e5)))
	bJ = b + 124
	kv = m.G0
	I = kv - e5
	m.G0 = I
	bK = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if bK == 19614240 {
		goto w
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bK+84)))
	if kw&536870912 != 0 {
		goto w
	}
	kx = Fn2866(m, bK, 19614240)
	a = m.M
	if kx != 0 {
		goto w
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bL = -1
Y:
	m.G0 = I + 16
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < bL {
		goto cu
	}
	if 1073741823 < aB {
		e = c
		goto a
	}
	fj = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		e = c
		goto a
	}
	Fn2323(m, p)
	a = m.M
	e = c
	goto a
a8:
	jh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	ji = Fn4454(m, jh, 16959922, b+96)
	a = m.M
	goto b
a6:
	jf = *(*int32)(unsafe.Add(a, uint32(an+28)))
	dg = jf
	goto a7
cv:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto b
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
o:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	if bG != 0 {
		H = bG
		goto cr
	}
	t = c
	L = -1
	goto k
Z:
	Fn2323(m, eZ)
	a = m.M
	goto o
Q:
	Q = Fn4799(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	if Q != 0 {
		goto cw
	}
	em = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[25]))
	j4 = *(*int32)(unsafe.Add(a, _consts[0]))
	en = *(*int32)(unsafe.Add(a, uint32(j4+88)))
	if en == em {
		eo = em
		goto cx
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(en+4)))
	eo = j5
cx:
	j6 = Fn4470(m, eo, j3)
	a = m.M
	if j6 != 0 {
		goto cy
	}
	ep = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[21]))
	j8 = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = *(*int32)(unsafe.Add(a, uint32(j8+88)))
	if eq == ep {
		er = ep
		goto cz
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	er = j9
cz:
	ka = Fn4470(m, er, j7)
	a = m.M
	if ka == 0 {
		goto x
	}
cy:
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[0]))
	es = kc + 88
	af = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = kb
	kd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	ke = Fn4454(m, kd, 16956975, b)
	a = m.M
	if af == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	et = bw + 88
	F = *(*int32)(unsafe.Add(a, uint32(et)))
	if F != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = af
x:
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ez = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ez {
		goto b
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eA
	if eA != 0 {
		goto b
	}
	Fn2323(m, by)
	a = m.M
	goto b
cf:
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	js = *(*int32)(unsafe.Add(a, uint32(jr+8)))
	dk = *(*int32)(unsafe.Add(a, uint32(js+3840)))
	if dk == 0 {
		jt = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, jt, 16899179)
		a = m.M
		f = jq
		goto R
	}
	ju = Fn1954(m, dk, bi, z+28)
	a = m.M
	if ju != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bi
	jv = *(*int32)(unsafe.Add(a, _consts[22]))
	jw = Fn4454(m, jv, 16946412, z+16)
	a = m.M
cB:
	jx = *(*int32)(unsafe.Add(a, uint32(z)+28))
	f = jx
	goto R
n:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		goto aa
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		goto aa
	}
	Fn2323(m, f)
	a = m.M
aa:
	eg = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*int32)(unsafe.Add(a, uint32(j1+88)))
	if eh == eg {
		ei = eg
		goto cC
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eh+4)))
	ei = j2
cC:
	if ei != 0 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < ej {
		goto cD
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ej + 1
cD:
	ek = 19701904
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	el = ek
	goto Q
cg:
	k = Fn591(m, f)
	a = m.M
	if k == 0 {
		goto cv
	}
cE:
	bq = Fn592(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	if bq == 0 {
		goto cF
	}
	A = Fn506(m, f, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		goto cG
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto ab
	}
	Fn2323(m, E)
	a = m.M
ab:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto ac
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto ac
	}
	Fn2323(m, k)
	a = m.M
ac:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
cH:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto b
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
cn:
	Z = -1
	goto q
co:
	dw = -1
	goto cp
cq:
	if 1073741823 < ar {
		goto ad
	}
	dA = ar + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dA
	if dA != 0 {
		goto ad
	}
	Fn2323(m, aa)
	a = m.M
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dC
	if dC != 0 {
		goto ae
	}
	Fn2323(m, bp)
	a = m.M
ae:
	dD = 0
	jM = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(jM+88)))
	if dE == dD {
		dF = dD
		goto cI
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	dF = jN
cI:
	if dF == 0 {
		goto ch
	}
	goto cH
cF:
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ed
	if ed != 0 {
		goto n
	}
	Fn2323(m, k)
	a = m.M
	goto n
cJ:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto af
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto af
	}
	Fn2323(m, k)
	a = m.M
af:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto b
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
cG:
	jO = m.G0
	ab = jO - 16
	m.G0 = ab
	br = -1
	if A == 19619644 {
		ad = br
		goto r
	}
	jP = *(*int32)(unsafe.Add(a, uint32(E+4)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP+87))))
	if jQ&16 == 0 {
		goto ag
	}
	jR = Fn3447(m, E, 16942191)
	a = m.M
	if jR != 0 {
		ad = br
		goto r
	}
	jS = *(*int32)(unsafe.Add(a, uint32(E+4)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS+87))))
	if jT&16 == 0 {
		goto ag
	}
	jU = Fn3447(m, E, 16942081)
	a = m.M
	if jU != 0 {
		ad = br
		goto r
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		dP = bs
		goto cK
	}
	dO = bs + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	dP = dO
cK:
	dQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dQ < 1 {
		at = A
		bu = dP
		goto cL
	}
	dR = dQ
	ac = A
	bt = 0
cM:
	jV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+bt)))
	jX = Fn2340(m, ac, jW, ab+12)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= dS {
		goto ah
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto ah
	}
	Fn2323(m, ac)
	a = m.M
ah:
	as = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if as == 0 {
		goto cN
	}
	dU = dR + -1
	if dU != 0 {
		dR = dU
		ac = as
		bt = bt + 4
		goto cM
	}
	jY = *(*int32)(unsafe.Add(a, uint32(as)))
	at = as
	bu = jY
cL:
	if 1073741823 < bu {
		goto ai
	}
	dV = bu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dV
	if dV != 0 {
		goto ai
	}
	Fn2323(m, at)
	a = m.M
ai:
	if at != l2 {
		goto cO
	}
	dW = 0
cP:
	ad = dW
r:
	m.G0 = ab + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ad != 0 {
		goto cQ
	}
	if 1073741823 < au {
		goto aj
	}
	dX = au + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dX
	if dX != 0 {
		goto aj
	}
	Fn2323(m, ae)
	a = m.M
aj:
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto ak
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto ak
	}
	Fn2323(m, k)
	a = m.M
ak:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 == 0 {
		eZ = f
		goto Z
	}
	goto o
cN:
	ad = -1
	goto r
cO:
	dW = -1
	goto cP
cQ:
	if 1073741823 < au {
		goto al
	}
	d2 = au + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d2
	if d2 != 0 {
		goto al
	}
	Fn2323(m, ae)
	a = m.M
al:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = d4
	if d4 != 0 {
		goto am
	}
	Fn2323(m, bv)
	a = m.M
am:
	d5 = 0
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = *(*int32)(unsafe.Add(a, uint32(jZ+88)))
	if d6 == d5 {
		d7 = d5
		goto cR
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	d7 = j0
cR:
	if d7 == 0 {
		goto cE
	}
	goto cJ
cw:
	eB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eB {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB + 1
cS:
	eC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1 <= eC {
		goto cT
	}
	u = Q
an:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eH {
		goto ao
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eI
	if eI != 0 {
		goto ao
	}
	Fn2323(m, bB)
	a = m.M
ao:
	if u != 0 {
		goto cU
	}
	eJ = 0
	ki = *(*int32)(unsafe.Add(a, _consts[27]))
	kj = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*int32)(unsafe.Add(a, uint32(kj+88)))
	if eK == eJ {
		eL = eJ
		goto cV
	}
	kk = *(*int32)(unsafe.Add(a, uint32(eK+4)))
	eL = kk
cV:
	kl = Fn4470(m, eL, ki)
	a = m.M
	if kl == 0 {
		goto y
	}
	km = 0
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = kn + 88
	aw = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = km
	ko = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	kp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	kq = Fn4454(m, ko, 16956882, b+16)
	a = m.M
	if aw == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	eN = bC + 88
	G = *(*int32)(unsafe.Add(a, uint32(eN)))
	if G != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = aw
y:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eT {
		goto b
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eU
	if eU != 0 {
		goto b
	}
	Fn2323(m, bE)
	a = m.M
	goto b
g:
	goto x
cA:
	kf = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if kf == 0 {
		goto cX
	}
	bx = bw + 88
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(bx))) = eu
	Fn1187(m, F, af)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = F
	if av == eu {
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto g
	}
	Fn2323(m, av)
	a = m.M
	goto x
cX:
	*(*int32)(unsafe.Add(a, uint32(bw+88))) = af
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto g
	}
	Fn2323(m, F)
	a = m.M
	goto g
cT:
	ag = Q
	bz = 0
	eD = eC
cY:
	kg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg+bz)))
	bA = Fn2349(m, ag, kh)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto ap
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto ap
	}
	Fn2323(m, ag)
	a = m.M
ap:
	if bA == 0 {
		goto cZ
	}
	eG = eD + -1
	if eG == 0 {
		u = bA
		goto an
	}
	ag = bA
	bz = bz + 4
	eD = eG
	goto cY
cZ:
	u = 0
	goto an
cU:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if u == l2 {
		goto c0
	}
	if 1073741823 < ay {
		goto aq
	}
	eV = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eV
	if eV != 0 {
		goto aq
	}
	Fn2323(m, u)
	a = m.M
aq:
	ks = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	kt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	ku = Fn4454(m, ks, 16956831, b+80)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eW {
		goto b
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eX
	if eX != 0 {
		goto b
	}
	Fn2323(m, bF)
	a = m.M
	goto b
h:
	goto y
cW:
	kr = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if kr == 0 {
		goto c1
	}
	bD = bC + 88
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(bD))) = eO
	Fn1187(m, G, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = G
	if ax == eO {
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eP {
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eQ
	if eQ != 0 {
		goto h
	}
	Fn2323(m, ax)
	a = m.M
	goto y
c1:
	*(*int32)(unsafe.Add(a, uint32(bC+88))) = aw
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eS
	if eS != 0 {
		goto h
	}
	Fn2323(m, G)
	a = m.M
	goto h
c0:
	if 1073741823 < ay {
		goto o
	}
	eY = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eY
	if eY != 0 {
		goto o
	}
	eZ = u
	goto Z
X:
	if fV < 2 {
		goto c2
	}
	fW = -122
c3:
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(fW)
	lt = 82
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(lt)
	lu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if lu < 2 {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bV = *(*int32)(unsafe.Add(a, uint32(lv)))
	fX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fX {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fX + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bV
	fY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fY {
		goto ar
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fZ
	if fZ != 0 {
		goto ar
	}
	Fn2323(m, bU)
	a = m.M
ar:
	f0 = c + 8
	lw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if lw < 2 {
		goto z
	}
	aF = l1 + 32
	S = l1 + 36
	f1 = l1 + 40
	f2 = l1 + 56
	f3 = 1
c5:
	lx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f4 = 0
	ly = Fn6265(m, l0, l1, lx, f4)
	a = m.M
	if ly < f4 {
		e = c
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 1 < lz {
		goto as
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lA != 0 {
		goto c6
	}
	bW = 1
	f7 = 0
c7:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	f8 = bX + bW
	lC = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f8 <= lC {
		aG = bX
		goto at
	}
	if bX < bW^1073741823 {
		goto c8
	}
	lD = *(*int32)(unsafe.Add(a, _consts[0]))
	lE = Fn1228(m, lD)
	a = m.M
	e = c
	goto a
w:
	ky = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ky != 19646544 {
		goto c9
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if e6 != -1 {
		ff = e6
		goto au
	}
c9:
	e7 = Fn2347(m, p)
	a = m.M
	if e7 != -1 {
		ff = e7
		goto au
	}
	R = Fn4477(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(R+4)))
	e8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if kz == e8 {
		goto da
	}
	Fn4456(m, R)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bL = -1
	goto Y
au:
	kD = Fn1934(m, bI, p, ff, I+12)
	a = m.M
	if kD != -3 {
		goto db
	}
	az = 0
	aA = -1
B:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = az
	bL = aA
	goto Y
da:
	e9 = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if e9 != 19614240 {
		goto dc
	}
	fb = 17017318
	fc = e8
dd:
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = R
	kC = Fn4454(m, fc, fb, I)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto A
	}
	Fn2323(m, R)
	a = m.M
	goto A
dc:
	kA = Fn2866(m, e9, 19614240)
	a = m.M
	if kA != 0 {
		goto de
	}
	fa = 17017359
df:
	kB = *(*int32)(unsafe.Add(a, _consts[15]))
	fb = fa
	fc = kB
	goto dd
de:
	fa = 17017318
	goto df
db:
	ah = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ah == 0 {
		fg = 0
		az = fg
		aA = fg
		goto B
	}
	fh = 1
	fi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fi {
		az = ah
		aA = fh
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fi + 1
	az = ah
	aA = fh
	goto B
cu:
	if 1073741823 < aB {
		goto av
	}
	fk = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fk
	if fk != 0 {
		goto av
	}
	Fn2323(m, p)
	a = m.M
av:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fl == 0 {
		goto dg
	}
	kE = m.G0
	aC = kE - 16
	m.G0 = aC
	B = Fn1789(m, fl, aC+12)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if kF == 0 {
		goto dh
	}
	kG = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, kG, 16876685)
	a = m.M
dh:
	m.G0 = aC + 16
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fm {
		goto aw
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fn
	if fn != 0 {
		goto aw
	}
	Fn2323(m, bM)
	a = m.M
aw:
	if 0 < B {
		goto di
	}
	fo = 0
	kH = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = *(*int32)(unsafe.Add(a, uint32(kH+88)))
	if fp == fo {
		fq = fo
		goto dj
	}
	kI = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	fq = kI
dj:
	if fq != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	kJ = *(*int32)(unsafe.Add(a, _consts[22]))
	kK = Fn4454(m, kJ, 16906434, b+64)
	a = m.M
	e = c
	goto a
dg:
	fE = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if fE < 4 {
		fV = fE
		goto X
	}
	aD = -1
	fF = 0
	le = Fn6265(m, l0, l1, H, fF)
	a = m.M
	if le < fF {
		r = c
		s = aD
		goto f
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fG = 0
	lg = Fn6265(m, l0, l1, lf, fG)
	a = m.M
	if lg < fG {
		r = c
		s = aD
		goto f
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lh != 0 {
		goto dk
	}
	bQ = 1
	fJ = 0
dl:
	bR = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	fK = bR + bQ
	lj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if fK <= lj {
		aE = bR
		goto ax
	}
	if bR < bQ^1073741823 {
		goto dm
	}
	lk = *(*int32)(unsafe.Add(a, _consts[0]))
	ll = Fn1228(m, lk)
	a = m.M
	r = c
	s = aD
	goto f
di:
	if 255 < uint32(B) {
		goto dn
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(B)
	kL = 130
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(kL)
	g = 2
ay:
	fr = b + 104
	kP = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if kP != 0 {
		goto do
	}
	fu = 0
	bN = g
dp:
	fv = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	fw = fv + bN
	kR = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if fw <= kR {
		goto az
	}
	if fv < 1073741823-bN {
		goto dq
	}
	kS = Fn4493(m)
	a = m.M
	bP = -1
aA:
	if bP < 0 {
		e = c
		goto a
	}
	r = c
	s = 0
	goto f
dn:
	if !(65535 < uint32(B)) {
		kM = 131
		*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(kM)
		*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(B)
		kN = int32(uint32(B) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(kN)
		g = 3
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+105)) = B
	kO = 132
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(kO)
	g = 5
	goto ay
do:
	fs = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	kQ = base.B2i32(fs == -1)
	if fs == -1 {
		goto dr
	}
	ft = g
ds:
	fu = kQ
	bN = ft
	goto dp
dr:
	ft = g + 9
	goto ds
az:
	kV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	v = kV + 16
	if fu == 0 {
		goto dt
	}
	bO = l1 + 36
	fy = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = fy
	fz = v + fy
	kW = -2
	*(*uint8)(unsafe.Add(a, uint32(fz)+8)) = uint8(kW)
	*(*int64)(unsafe.Add(a, uint32(fz))) = -72340172838076674
	kX = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = kX + 9
dt:
	if 7 < g {
		goto du
	}
	if g < 1 {
		goto c
	}
	fA = l1 + 36
	kY = *(*int32)(unsafe.Add(a, uint32(fA)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	*(*uint8)(unsafe.Add(a, uint32(v+kY))) = uint8(kZ)
	if g == 1 {
		goto c
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+105))))
	*(*uint8)(unsafe.Add(a, uint32(v+k0+1))) = uint8(k1)
	if g == 2 {
		goto c
	}
	fB = l1 + 36
	k2 = *(*int32)(unsafe.Add(a, uint32(fB)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+106))))
	*(*uint8)(unsafe.Add(a, uint32(v+k2+2))) = uint8(k3)
	if g == 3 {
		goto c
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(fB)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+107))))
	*(*uint8)(unsafe.Add(a, uint32(v+k4+3))) = uint8(k5)
	if g == 4 {
		goto c
	}
	fC = l1 + 36
	k6 = *(*int32)(unsafe.Add(a, uint32(fC)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+108))))
	*(*uint8)(unsafe.Add(a, uint32(v+k6+4))) = uint8(k7)
	if g == 5 {
		goto c
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+109))))
	*(*uint8)(unsafe.Add(a, uint32(v+k8+5))) = uint8(k9)
	if g == 6 {
		goto c
	}
	la = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(b+110))))
	*(*uint8)(unsafe.Add(a, uint32(v+la+6))) = uint8(lb)
c:
	fD = l1 + 36
	ld = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = ld + g
	bP = g
	goto aA
dq:
	kT = base.I32_div_s(fw, int32(2))
	fx = kT * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = fx
	kU = Fn817(m, l1+32, fx)
	a = m.M
	if 0 <= kU {
		goto az
	}
	bP = -1
	goto aA
du:
	if g == 0 {
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, v+lc, fr, g)
	goto c
dk:
	fH = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	li = base.B2i32(fH == -1)
	if fH == -1 {
		goto dv
	}
	fI = 1
dw:
	bQ = fI
	fJ = li
	goto dl
dv:
	fI = 10
	goto dw
ax:
	lo = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	fP = lo + 16
	if fJ == 0 {
		fT = aE
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aE
	fQ = fP + aE
	lp = -2
	*(*uint8)(unsafe.Add(a, uint32(fQ)+8)) = uint8(lp)
	*(*int64)(unsafe.Add(a, uint32(fQ))) = -72340172838076674
	fR = l1 + 36
	lq = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = lq + 9
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	fT = fS
dx:
	lr = 147
	*(*uint8)(unsafe.Add(a, uint32(fP+fT))) = uint8(lr)
	fU = l1 + 36
	ls = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = ls + 1
	goto u
dm:
	lm = base.I32_div_s(fK, int32(2))
	fL = lm * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = fL
	bS = l1 + 32
	fM = Fn816(m, bS, fL)
	a = m.M
	if -1 < fM {
		goto C
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fN {
		goto C
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO
	if fO != 0 {
		goto C
	}
	Fn2323(m, bT)
	a = m.M
C:
	if fM < 0 {
		r = c
		s = aD
		goto f
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aE = ln
	goto ax
c2:
	fW = 116
	goto c3
z:
	lN = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lN != 0 {
		goto dy
	}
	bZ = 1
	gk = 0
dz:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gl = b0 + bZ
	lP = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gl <= lP {
		aH = b0
		goto aB
	}
	if b0 < bZ^1073741823 {
		goto dA
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[0]))
	lR = Fn1228(m, lQ)
	a = m.M
	e = c
	goto a
as:
	gh = f3 + 1
	lM = *(*int32)(unsafe.Add(a, uint32(f0)))
	if gh < lM {
		f3 = gh
		goto c5
	}
	goto z
c6:
	f5 = *(*int32)(unsafe.Add(a, uint32(f2)))
	lB = base.B2i32(f5 == -1)
	if f5 == -1 {
		goto dB
	}
	f6 = 1
dC:
	bW = f6
	f7 = lB
	goto c7
dB:
	f6 = 10
	goto dC
at:
	lH = *(*int32)(unsafe.Add(a, uint32(aF)))
	gd = lH + 16
	if f7 == 0 {
		gg = aG
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = aG
	ge = gd + aG
	lI = -2
	*(*uint8)(unsafe.Add(a, uint32(ge)+8)) = uint8(lI)
	*(*int64)(unsafe.Add(a, uint32(ge))) = -72340172838076674
	lJ = *(*int32)(unsafe.Add(a, uint32(S)))
	gf = lJ + 9
	*(*int32)(unsafe.Add(a, uint32(S))) = gf
	gg = gf
dD:
	lK = 40
	*(*uint8)(unsafe.Add(a, uint32(gd+gg))) = uint8(lK)
	lL = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = lL + 1
	goto as
c8:
	lF = base.I32_div_s(f8, int32(2))
	f9 = lF * 3
	*(*int32)(unsafe.Add(a, uint32(f1))) = f9
	ga = Fn816(m, aF, f9)
	a = m.M
	if -1 < ga {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gb {
		goto D
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gc
	if gc != 0 {
		goto D
	}
	Fn2323(m, bY)
	a = m.M
D:
	if ga < 0 {
		e = c
		goto a
	}
	lG = *(*int32)(unsafe.Add(a, uint32(S)))
	aG = lG
	goto at
dy:
	gi = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	lO = base.B2i32(gi == -1)
	if gi == -1 {
		goto dE
	}
	gj = 1
dF:
	bZ = gj
	gk = lO
	goto dz
dE:
	gj = 10
	goto dF
aB:
	lU = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	gr = lU + 16
	if gk == 0 {
		gv = aH
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aH
	gs = gr + aH
	lV = -2
	*(*uint8)(unsafe.Add(a, uint32(gs)+8)) = uint8(lV)
	*(*int64)(unsafe.Add(a, uint32(gs))) = -72340172838076674
	gt = l1 + 36
	lW = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = lW + 9
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	gv = gu
dG:
	lX = 99
	*(*uint8)(unsafe.Add(a, uint32(gr+gv))) = uint8(lX)
	gw = l1 + 36
	lY = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = lY + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 2 < b3 {
		b4 = b3
		aI = H
		goto aC
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	if lZ == 0 {
		b4 = b3
		aI = H
		goto aC
	}
	l4 = Fn6293(m, l0, b+112, b+116)
	a = m.M
	if l4 < 0 {
		e = c
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b4 = l5
	aI = l6
aC:
	if b4 == 3 {
		goto dH
	}
	b5 = 2399
dI:
	l = m.T0[b5].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	if l != 0 {
		goto dJ
	}
	gx = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[28]))
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	gy = *(*int32)(unsafe.Add(a, uint32(l8+88)))
	if gy == gx {
		gz = gx
		goto dK
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(gy+4)))
	gz = l9
dK:
	ma = Fn4470(m, gz, l7)
	a = m.M
	if ma == 0 {
		e = c
		goto a
	}
	mb = 0
	mc = *(*int32)(unsafe.Add(a, _consts[0]))
	gA = mc + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = mb
	md = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	me = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	mf = Fn4454(m, md, 16874144, b+32)
	a = m.M
	if aJ == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	gB = b6 + 88
	J = *(*int32)(unsafe.Add(a, uint32(gB)))
	if J != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = aJ
aD:
	e = c
	goto a
dA:
	lS = base.I32_div_s(gl, int32(2))
	gm = lS * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gm
	b1 = l1 + 32
	gn = Fn816(m, b1, gm)
	a = m.M
	if -1 < gn {
		goto E
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gp {
		goto E
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gq
	if gq != 0 {
		goto E
	}
	Fn2323(m, b2)
	a = m.M
E:
	if gn < 0 {
		e = c
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aH = lT
	goto aB
dJ:
	gH = l + 16
	h = *(*int32)(unsafe.Add(a, uint32(l+8)))
	mh = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mh != 0 {
		goto dM
	}
	gK = 0
	b8 = h
dN:
	gL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gM = gL + b8
	mj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gM <= mj {
		goto aE
	}
	if gL < 1073741823-b8 {
		goto dO
	}
	mk = Fn4493(m)
	a = m.M
	ca = -1
aF:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if -1 < ca {
		goto dP
	}
	if 1073741823 < aL {
		e = c
		goto a
	}
	gU = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gU
	if gU != 0 {
		e = c
		goto a
	}
	Fn2323(m, l)
	a = m.M
	e = c
	goto a
dH:
	b5 = 2398
	goto dI
i:
	goto aD
dL:
	mg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if mg == 0 {
		goto dQ
	}
	b7 = b6 + 88
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = gC
	Fn1187(m, J, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = J
	if aK == gC {
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gD {
		goto i
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gE
	if gE != 0 {
		goto i
	}
	Fn2323(m, aK)
	a = m.M
	goto aD
dQ:
	*(*int32)(unsafe.Add(a, uint32(b6+88))) = aJ
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto i
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto i
	}
	Fn2323(m, J)
	a = m.M
	goto i
dM:
	gI = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mi = base.B2i32(gI == -1)
	if gI == -1 {
		goto dR
	}
	gJ = h
dS:
	gK = mi
	b8 = gJ
	goto dN
dR:
	gJ = h + 9
	goto dS
aE:
	mn = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	w = mn + 16
	if gK == 0 {
		goto dT
	}
	b9 = l1 + 36
	gO = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = gO
	gP = w + gO
	mo = -2
	*(*uint8)(unsafe.Add(a, uint32(gP)+8)) = uint8(mo)
	*(*int64)(unsafe.Add(a, uint32(gP))) = -72340172838076674
	mp = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = mp + 9
dT:
	if 7 < h {
		goto dU
	}
	if h < 1 {
		goto d
	}
	gQ = l1 + 36
	mq = *(*int32)(unsafe.Add(a, uint32(gQ)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	*(*uint8)(unsafe.Add(a, uint32(w+mq))) = uint8(mr)
	if h == 1 {
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, uint32(gQ)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l+17))))
	*(*uint8)(unsafe.Add(a, uint32(w+ms+1))) = uint8(mt)
	if h == 2 {
		goto d
	}
	gR = l1 + 36
	mu = *(*int32)(unsafe.Add(a, uint32(gR)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l+18))))
	*(*uint8)(unsafe.Add(a, uint32(w+mu+2))) = uint8(mv)
	if h == 3 {
		goto d
	}
	mw = *(*int32)(unsafe.Add(a, uint32(gR)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l+19))))
	*(*uint8)(unsafe.Add(a, uint32(w+mw+3))) = uint8(mx)
	if h == 4 {
		goto d
	}
	gS = l1 + 36
	my = *(*int32)(unsafe.Add(a, uint32(gS)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l+20))))
	*(*uint8)(unsafe.Add(a, uint32(w+my+4))) = uint8(mz)
	if h == 5 {
		goto d
	}
	mA = *(*int32)(unsafe.Add(a, uint32(gS)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(l+21))))
	*(*uint8)(unsafe.Add(a, uint32(w+mA+5))) = uint8(mB)
	if h == 6 {
		goto d
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l+22))))
	*(*uint8)(unsafe.Add(a, uint32(w+mC+6))) = uint8(mD)
d:
	gT = l1 + 36
	mF = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = mF + h
	ca = h
	goto aF
dO:
	ml = base.I32_div_s(gM, int32(2))
	gN = ml * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gN
	mm = Fn817(m, l1+32, gN)
	a = m.M
	if 0 <= mm {
		goto aE
	}
	ca = -1
	goto aF
dU:
	if h == 0 {
		goto d
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, w+mE, gH, h)
	goto d
dP:
	if 1073741823 < aL {
		goto aG
	}
	gV = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gV
	if gV != 0 {
		goto aG
	}
	Fn2323(m, l)
	a = m.M
aG:
	aM = 1
	mG = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mG != 0 {
		goto dV
	}
	gY = 0
	cb = aM
dW:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	g0 = gZ + cb
	mI = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if g0 <= mI {
		goto aH
	}
	if gZ < 1073741823-cb {
		goto dX
	}
	mJ = Fn4493(m)
	a = m.M
	cd = -1
aI:
	if cd < 0 {
		e = c
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n = m.T0[b5].(func(*base.Module, int32) int32)(m, mS)
	a = m.M
	if n != 0 {
		goto dY
	}
	g6 = 0
	mT = *(*int32)(unsafe.Add(a, _consts[28]))
	mU = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = *(*int32)(unsafe.Add(a, uint32(mU+88)))
	if g7 == g6 {
		g8 = g6
		goto dZ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(g7+4)))
	g8 = mV
dZ:
	mW = Fn4470(m, g8, mT)
	a = m.M
	if mW == 0 {
		e = c
		goto a
	}
	mX = 0
	mY = *(*int32)(unsafe.Add(a, _consts[0]))
	g9 = mY + 88
	aN = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = mX
	mZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m0 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	m2 = Fn4454(m, mZ, 16874085, b+48)
	a = m.M
	if aN == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = ce + 88
	K = *(*int32)(unsafe.Add(a, uint32(ha)))
	if K != 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = aN
aJ:
	e = c
	goto a
dV:
	gW = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mH = base.B2i32(gW == -1)
	if gW == -1 {
		goto d1
	}
	gX = aM
d2:
	gY = mH
	cb = gX
	goto dW
d1:
	gX = 10
	goto d2
aH:
	mM = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g2 = mM + 16
	if gY == 0 {
		goto d3
	}
	cc = l1 + 36
	g3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = g3
	g4 = g2 + g3
	mN = -2
	*(*uint8)(unsafe.Add(a, uint32(g4)+8)) = uint8(mN)
	*(*int64)(unsafe.Add(a, uint32(g4))) = -72340172838076674
	mO = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = mO + 9
d3:
	mP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	mQ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(g2+mP))) = uint8(mQ)
	g5 = l1 + 36
	mR = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = mR + aM
	cd = aM
	goto aI
dX:
	mK = base.I32_div_s(g0, int32(2))
	g1 = mK * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = g1
	mL = Fn817(m, l1+32, g1)
	a = m.M
	if 0 <= mL {
		goto aH
	}
	cd = -1
	goto aI
dY:
	hg = n + 16
	i = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m4 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if m4 != 0 {
		goto d4
	}
	hj = 0
	cg = i
d5:
	hk = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hl = hk + cg
	m6 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hl <= m6 {
		goto aK
	}
	if hk < 1073741823-cg {
		goto d6
	}
	m7 = Fn4493(m)
	a = m.M
	ci = -1
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < ci {
		goto d7
	}
	if 1073741823 < aP {
		e = c
		goto a
	}
	ht = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ht
	if ht != 0 {
		e = c
		goto a
	}
	Fn2323(m, n)
	a = m.M
	e = c
	goto a
j:
	goto aJ
d0:
	m3 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if m3 == 0 {
		goto d8
	}
	cf = ce + 88
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = hb
	Fn1187(m, K, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = K
	if aO == hb {
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hc {
		goto j
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hd
	if hd != 0 {
		goto j
	}
	Fn2323(m, aO)
	a = m.M
	goto aJ
d8:
	*(*int32)(unsafe.Add(a, uint32(ce+88))) = aN
	he = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < he {
		goto j
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hf
	if hf != 0 {
		goto j
	}
	Fn2323(m, K)
	a = m.M
	goto j
d4:
	hh = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	m5 = base.B2i32(hh == -1)
	if hh == -1 {
		goto d9
	}
	hi = i
ea:
	hj = m5
	cg = hi
	goto d5
d9:
	hi = i + 9
	goto ea
aK:
	na = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	x = na + 16
	if hj == 0 {
		goto eb
	}
	ch = l1 + 36
	hn = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hn
	ho = x + hn
	nb = -2
	*(*uint8)(unsafe.Add(a, uint32(ho)+8)) = uint8(nb)
	*(*int64)(unsafe.Add(a, uint32(ho))) = -72340172838076674
	nc = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = nc + 9
eb:
	if 7 < i {
		goto ec
	}
	if i < 1 {
		goto e
	}
	hp = l1 + 36
	nd = *(*int32)(unsafe.Add(a, uint32(hp)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	*(*uint8)(unsafe.Add(a, uint32(x+nd))) = uint8(ne)
	if i == 1 {
		goto e
	}
	nf = *(*int32)(unsafe.Add(a, uint32(hp)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	*(*uint8)(unsafe.Add(a, uint32(x+nf+1))) = uint8(ng)
	if i == 2 {
		goto e
	}
	hq = l1 + 36
	nh = *(*int32)(unsafe.Add(a, uint32(hq)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(n+18))))
	*(*uint8)(unsafe.Add(a, uint32(x+nh+2))) = uint8(ni)
	if i == 3 {
		goto e
	}
	nj = *(*int32)(unsafe.Add(a, uint32(hq)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(n+19))))
	*(*uint8)(unsafe.Add(a, uint32(x+nj+3))) = uint8(nk)
	if i == 4 {
		goto e
	}
	hr = l1 + 36
	nl = *(*int32)(unsafe.Add(a, uint32(hr)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(n+20))))
	*(*uint8)(unsafe.Add(a, uint32(x+nl+4))) = uint8(nm)
	if i == 5 {
		goto e
	}
	nn = *(*int32)(unsafe.Add(a, uint32(hr)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(n+21))))
	*(*uint8)(unsafe.Add(a, uint32(x+nn+5))) = uint8(no)
	if i == 6 {
		goto e
	}
	np = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(n+22))))
	*(*uint8)(unsafe.Add(a, uint32(x+np+6))) = uint8(nq)
e:
	hs = l1 + 36
	ns = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = ns + i
	ci = i
	goto aL
d6:
	m8 = base.I32_div_s(hl, int32(2))
	hm = m8 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hm
	m9 = Fn817(m, l1+32, hm)
	a = m.M
	if 0 <= m9 {
		goto aK
	}
	ci = -1
	goto aL
ec:
	if i == 0 {
		goto e
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	base.MemoryCopy(m, x+nr, hg, i)
	goto e
d7:
	if 1073741823 < aP {
		goto aM
	}
	hu = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hu
	if hu != 0 {
		goto aM
	}
	Fn2323(m, n)
	a = m.M
aM:
	aQ = 1
	nt = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if nt != 0 {
		goto ed
	}
	hx = 0
	cj = aQ
ee:
	hy = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hz = hy + cj
	nv = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hz <= nv {
		goto aN
	}
	if hy < 1073741823-cj {
		goto ef
	}
	nw = Fn4493(m)
	a = m.M
	cl = -1
aO:
	if cl < 0 {
		e = c
		goto a
	}
	hF = c + 8
	nF = *(*int32)(unsafe.Add(a, uint32(hF)))
	if nF < 2 {
		goto u
	}
	cm = 4
	hG = 1
eg:
	nG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG+cm)))
	hH = 0
	nI = Fn6265(m, l0, l1, nH, hH)
	a = m.M
	if nI < hH {
		e = c
		goto a
	}
	aR = 1
	nJ = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if nJ != 0 {
		goto eh
	}
	hK = 0
	cn = aR
ei:
	hL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hM = hL + cn
	nL = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hM <= nL {
		goto aP
	}
	if hL < 1073741823-cn {
		goto ej
	}
	nM = Fn4493(m)
	a = m.M
	cp = -1
aQ:
	if cp < 0 {
		e = c
		goto a
	}
	aS = 1
	nV = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if nV != 0 {
		goto ek
	}
	hU = 0
	cq = aS
el:
	hV = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hW = hV + cq
	nX = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hW <= nX {
		goto aR
	}
	if hV < 1073741823-cq {
		goto em
	}
	nY = Fn4493(m)
	a = m.M
	cs = -1
aS:
	if cs <= -1 {
		e = c
		goto a
	}
	h2 = hG + 1
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if n7 <= h2 {
		goto u
	}
	cm = cm + 4
	hG = h2
	goto eg
ed:
	hv = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	nu = base.B2i32(hv == -1)
	if hv == -1 {
		goto en
	}
	hw = aQ
eo:
	hx = nu
	cj = hw
	goto ee
en:
	hw = 10
	goto eo
aN:
	nz = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hB = nz + 16
	if hx == 0 {
		goto ep
	}
	ck = l1 + 36
	hC = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hC
	hD = hB + hC
	nA = -2
	*(*uint8)(unsafe.Add(a, uint32(hD)+8)) = uint8(nA)
	*(*int64)(unsafe.Add(a, uint32(hD))) = -72340172838076674
	nB = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = nB + 9
ep:
	nC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	nD = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(hB+nC))) = uint8(nD)
	hE = l1 + 36
	nE = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = nE + aQ
	cl = aQ
	goto aO
ef:
	nx = base.I32_div_s(hz, int32(2))
	hA = nx * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hA
	ny = Fn817(m, l1+32, hA)
	a = m.M
	if 0 <= ny {
		goto aN
	}
	cl = -1
	goto aO
eh:
	hI = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	nK = base.B2i32(hI == -1)
	if hI == -1 {
		goto eq
	}
	hJ = aR
er:
	hK = nK
	cn = hJ
	goto ei
eq:
	hJ = 10
	goto er
aP:
	nP = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hO = nP + 16
	if hK == 0 {
		goto es
	}
	co = l1 + 36
	hP = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hP
	hQ = hO + hP
	nQ = -2
	*(*uint8)(unsafe.Add(a, uint32(hQ)+8)) = uint8(nQ)
	*(*int64)(unsafe.Add(a, uint32(hQ))) = -72340172838076674
	nR = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = nR + 9
es:
	nS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(b+104))))
	*(*uint8)(unsafe.Add(a, uint32(hO+nS))) = uint8(nT)
	hR = l1 + 36
	nU = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = nU + aR
	cp = aR
	goto aQ
ej:
	nN = base.I32_div_s(hM, int32(2))
	hN = nN * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hN
	nO = Fn817(m, l1+32, hN)
	a = m.M
	if 0 <= nO {
		goto aP
	}
	cp = -1
	goto aQ
ek:
	hS = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	nW = base.B2i32(hS == -1)
	if hS == -1 {
		goto et
	}
	hT = aS
eu:
	hU = nW
	cq = hT
	goto el
et:
	hT = 10
	goto eu
aR:
	n1 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hY = n1 + 16
	if hU == 0 {
		goto ev
	}
	cr = l1 + 36
	hZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hZ
	h0 = hY + hZ
	n2 = -2
	*(*uint8)(unsafe.Add(a, uint32(h0)+8)) = uint8(n2)
	*(*int64)(unsafe.Add(a, uint32(h0))) = -72340172838076674
	n3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = n3 + 9
ev:
	n4 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	*(*uint8)(unsafe.Add(a, uint32(hY+n4))) = uint8(n5)
	h1 = l1 + 36
	n6 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = n6 + aS
	cs = aS
	goto aS
em:
	nZ = base.I32_div_s(hW, int32(2))
	hX = nZ * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hX
	n0 = Fn817(m, l1+32, hX)
	a = m.M
	if 0 <= n0 {
		goto aR
	}
	cs = -1
	goto aS
aY:
	oo = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if oo != 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	op = 112
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(op)
	ig = q + 16
	oq = Fn5146(m, ig|1, 29, 17035074, q)
	a = m.M
	or = Fn9540(m, ig)
	a = m.M
	cw = or
aT:
	ou = Fn6267(m, l1, q+16, cw)
	a = m.M
	T = ou >> 31
	goto l
aZ:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	od = base.B2i32(h4 == -1)
	if h4 == -1 {
		goto ex
	}
	h5 = 1
ey:
	cu = h5
	h6 = od
	goto a0
ex:
	h5 = 10
	goto ey
H:
	oj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	h9 = oj + 16
	if h6 == 0 {
		id = aT
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aT
	ia = h9 + aT
	ok = -2
	*(*uint8)(unsafe.Add(a, uint32(ia)+8)) = uint8(ok)
	*(*int64)(unsafe.Add(a, uint32(ia))) = -72340172838076674
	ib = l1 + 36
	ol = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = ol + 9
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic
	id = ic
ez:
	om = 148
	*(*uint8)(unsafe.Add(a, uint32(h9+id))) = uint8(om)
	ie = l1 + 36
	on = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = on + 1
	T = 0
	goto l
a1:
	og = base.I32_div_s(h7, int32(2))
	h8 = og * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = h8
	oh = Fn817(m, l1+32, h8)
	a = m.M
	if oh < 0 {
		T = ct
		goto l
	}
	oi = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aT = oi
	goto H
ew:
	if !(255 < ai) {
		*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(ai)
		os = 113
		*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(os)
		cw = 2
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q)+17)) = ai
	ot = 114
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ot)
	cw = 5
	goto aT
}
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ib, b, aU, ic, id, ie, ig, cs, ih, ii, ij, ct, ik, aV, il, aW int32
	var cu, im, in, io, ip, K, iq, aa, cv, cw, v, w, ir, is, cx, it int32
	var iu, iv, iw, ix, iy, cy, cz, aX, cA, cB, cC, aY, aZ, iz, iA, cD int32
	var cE, L, cF, iB, iC, cG, iD, iE, iF, cH, cI, iG, iH, iI, iJ, iK int32
	var cJ, iL, cK, iM, iN, iO, cL, iP, cM, iQ, iR, iS, a0, iT, iU, cN int32
	var iV, iW, iX, iY, iZ, i0, f, i1, i2, cO, cP, i3, cQ, a1, cR, cS int32
	var a2, cT, cU, i4, cV, cW, i5, cX, i6, a3, cY, i, cZ, c0, ab, c1 int32
	var i7, i8, j, i9, ja, jb, jc, x, c2, jd, je, jf, jg, ac, jh, ji int32
	var jj, jk, jl, c3, jm, c4, c5, jn, a4, jo, c6, y, N, jp, c7, c8 int32
	var jq, jr, c9, ad, da, db, a5, dc, k, js, a6, dd, ae, de, df, dg int32
	var dh, di, jt, dj, ju, dk, dl, jv, a7, jw, dm, z, O, jx, dn, do int32
	var jy, jz, dp, af, dq, dr, a8, ds, l, jA, a9, dt, ag, du, dv, dw int32
	var dx, jB, n, jC, jD, ah, ai, jE, jF, dy, dz, ba, P, dA, dB, dC int32
	var dD, dE, bb, dF, jG, dG, jH, d, dH, dI, bc, dJ, dK, dL, dM, bd int32
	var be, dN, dO, bf, dP, jI, bg, dQ, dR, jJ, jK, dS, dT, dU, jL, dV int32
	var bh, jM, dW, jN, jO, dX, dY, jP, bi, jQ, dZ, A, Q, jR, d0, d1 int32
	var jS, jT, d2, aj, d3, d4, bj, d5, o, jU, bk, d6, ak, d7, d8, d9 int32
	var ea, eb, ec, bl, ed, bm, ee, ef, eg, bn, eh, ei, al, jV, ej, jW int32
	var ek, el, bo, em, en, jX, jY, jZ, eo, j0, j1, ep, bp, eq, er, j2 int32
	var j3, j4, j5, es, j6, bq, et, eu, j7, ev, br, ew, ex, bs, ey, ez int32
	var j8, eA, eB, j9, eC, ka, bt, eD, am, eE, eF, eG, eH, kb, kc, R int32
	var kd, ke, kf, kg, kh, an, ki, kj, ao, eI, g, kk, kl, eJ, bu, eK int32
	var eL, eM, bv, km, eN, eO, kn, bw, ko, eP, B, S, kp, eQ, eR, kq int32
	var kr, eS, ap, eT, eU, bx, eV, p, ks, by, eW, aq, eX, eY, eZ, e0 int32
	var T, bz, e1, e2, kt, ku, e3, bA, e4, kv, C, kw, e5, e6, bB, e7 int32
	var e8, kx, bC, ky, e9, D, U, kz, fa, fb, kA, kB, fc, ar, fd, fe int32
	var bD, ff, q, kC, bE, fg, as, fh, fi, fj, fk, at, kD, fl, kE, fm int32
	var fn, bF, fo, fp, kF, kG, kH, fq, kI, kJ, fr, bG, fs, ft, kK, kL int32
	var kM, kN, fu, kO, bH, fv, fw, fx, kP, kQ, fy, fz, kR, bI, kS, fA int32
	var E, V, kT, fB, fC, kU, kV, fD, au, fE, fF, bJ, fG, r, kW, bK int32
	var fH, av, fI, fJ, fK, fL, kX, kY, fM, fN, kZ, bL, k0, fO, F, W int32
	var k1, fP, fQ, k2, k3, fR, aw, fS, fT, bM, fU, s, k4, bN, fV, ax int32
	var fW, fX, fY, fZ, ay, k5, f0, k6, f1, f2, bO, f3, f4, k7, k8, k9 int32
	var f5, la, lb, f6, bP, f7, f8, lc, ld, le, lf, f9, lg, bQ, az, lh int32
	var ga, li, gb, gc, bR, gd, ge, lj, lk, ll, gf, lm, ln, gg, bS, gh int32
	var gi, lo, lp, lq, lr, gj, ls, bT, gk, gl, bU, gm, gn, aA, aB, bV int32
	var gp, gq, bW, aC, aD, aE, gr, lt, aF, lu, gs, lv, gt, gu, bX, gv int32
	var gw, lw, lx, ly, gx, lz, lA, gy, bY, gz, gA, lB, lC, lD, lE, gB int32
	var lF, bZ, lG, e, gC, b0, gD, gE, gF, aG, aH, b1, gG, gH, b2, aI int32
	var aJ, aK, b3, lH, lI, lJ, lK, gI, lL, lM, G, lN, lO, lP, lQ, lR int32
	var b4, lS, gJ, lT, h, lU, b5, gK, X, lV, lW, lX, gL, lY, gM, b6 int32
	var gN, b7, gO, lZ, l4, l5, gP, l6, l7, aL, l8, gQ, gR, l9, gS, ma int32
	var gT, gU, mb, gV, mc, md, me, gW, mf, mg, mh, mi, b8, mj, H, gX int32
	var mk, gY, ml, gZ, g0, b9, mm, g1, g2, mn, ca, mo, g3, I, Y, mp int32
	var g4, g5, mq, mr, g6, aM, g7, g8, cb, g9, t, ms, cc, ha, aN, hb int32
	var hc, hd, he, aO, mt, hf, mu, hg, hh, cd, hi, hj, mv, mw, mx, hk int32
	var my, mz, hl, ce, hm, hn, mA, mB, mC, mD, ho, mE, cf, mF, mG, hp int32
	var mH, hq, mI, mJ, hr, mK, aP, mL, hs, mM, ht, hu, cg, hv, hw, mN int32
	var mO, mP, hx, mQ, mR, hy, ch, hz, hA, mS, mT, mU, mV, hB, mW, ci int32
	var aQ, mX, hC, mY, hD, hE, cj, hF, hG, mZ, m0, m1, hH, m2, m3, hI int32
	var ck, hJ, hK, m4, m5, m6, m7, hL, m8, cl, aR, m9, hM, na, hN, hO int32
	var cm, hP, hQ, nb, nc, nd, hR, ne, nf, hS, cn, hT, hU, ng, nh, ni int32
	var nj, hV, nk, co, hW, hX, hY, nl, cp, nm, hZ, J, Z, nn, h0, h1 int32
	var no, np, h2, aS, h3, h4, cq, h5, u, nq, cr, h6, aT, h7, h8, h9 int32
	var ia, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iF, iJ, iO, iS, iX, i8, jc, jg, jk, jY, kc, kg, kl, kG, k8, lk
	_, _, _, _, _, _, _, _ = lx, lL, l4, mf, mw, mO, m0, nc
	ib = m.G0
	b = ib - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	aU = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aU
	ic = 82
	*(*uint8)(unsafe.Add(a, uint32(b)+375)) = uint8(ic)
	id = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+374)) = uint8(id)
	ie = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+373)) = uint8(ie)
	ig = 146
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(ig)
	cs = 4
	ih = *(*int32)(unsafe.Add(a, uint32(l2+cs)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+87))))
	if ii&cs != 0 {
		goto aw
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	ct = -1
ax:
	if 4294967290 < uint32(ct+-7) {
		goto ay
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4467(m, ik, 16805045)
	a = m.M
	c = -1
a:
	m.G0 = b + 400
	return c
ay:
	*(*int32)(unsafe.Add(a, uint32(b+356))) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b+352))) = b + 380
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 388
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 396
	aV = b + 336
	il = m.G0
	aW = il - 16
	m.G0 = aW
	cu = 4
	im = *(*int32)(unsafe.Add(a, uint32(l2+cu)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(im+87))))
	if in&cu != 0 {
		goto az
	}
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ip, 16900653)
	a = m.M
	L = io
m:
	m.G0 = aW + 16
	if L == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if cF != 0 {
		goto aA
	}
	cG = 0
aB:
	if cG != 0 {
		goto aC
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b))) = iE
	iF = Fn4454(m, iD, 16953760, b)
	a = m.M
	c = -1
	goto a
aw:
	ij = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ct = ij
	goto ax
b:
	c = -1
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aV
	K = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	iq = Fn4626(m, 16911682, K, 2, 6)
	a = m.M
	if iq == 0 {
		L = 0
		goto m
	}
	aa = 1
	if K < aa {
		L = aa
		goto m
	}
	cv = K & 3
	if uint32(K) < 4 {
		cA = 0
		cB = aV
		goto aD
	}
	cw = 0
	v = l2 + 28
	w = aV
aE:
	ir = *(*int32)(unsafe.Add(a, uint32(w)))
	is = *(*int32)(unsafe.Add(a, uint32(v+-12)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	cx = 4
	it = *(*int32)(unsafe.Add(a, uint32(w+cx)))
	iu = *(*int32)(unsafe.Add(a, uint32(v+-8)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	iw = *(*int32)(unsafe.Add(a, uint32(v+-4)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(w+12)))
	iy = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	cy = 16
	cz = w + cy
	aX = cw + cx
	if K&2147483644 != aX {
		cw = aX
		v = v + cy
		w = cz
		goto aE
	}
	if cv == 0 {
		L = aa
		goto m
	}
	cA = aX
	cB = cz
aD:
	cC = cv
	aY = cA<<2 + l2 + 16
	aZ = cB
aF:
	iz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	iA = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	cD = 4
	cE = cC + -1
	if cE != 0 {
		cC = cE
		aY = aY + cD
		aZ = aZ + cD
		goto aF
	}
	L = aa
	goto m
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	cI = 4
	iG = *(*int32)(unsafe.Add(a, uint32(cH+cI)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+87))))
	if iH&cI != 0 {
		goto aG
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	iJ = Fn4454(m, iI, 16953542, b+16)
	a = m.M
	c = -1
	goto a
aA:
	iB = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB+64)))
	cG = base.B2i32(iC != 0)
	goto aB
aG:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if iK != 19619644 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if cJ != 19619644 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
aJ:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if cL != 19619644 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
aL:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if a0 != 19619644 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
aN:
	iY = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if iY < 2 {
		goto p
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	i0 = Fn2340(m, iZ, 19702160, b+368)
	a = m.M
	if i0 < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if f == 0 {
		goto x
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i1+87))))
	if i2&16 == 0 {
		goto x
	}
	cO = 19702308
	if f != cO {
		goto aO
	}
	cY = 1
aP:
	i = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cY == 0 {
		goto aQ
	}
	if i == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c0
	if c0 != 0 {
		goto q
	}
	Fn2323(m, i)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+392))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if c1 == 3 {
		goto aR
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c1
	i8 = Fn4454(m, i7, 16914356, b+272)
	a = m.M
	c = -1
	goto a
aI:
	iL = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(iL+112)))
	if base.B2i32(cK != 0)&base.B2i32(cK != 51) != 0 {
		goto aJ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iN
	iO = Fn4454(m, iM, 16951695, b+320)
	a = m.M
	c = -1
	goto a
aK:
	iP = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(iP+112)))
	if base.B2i32(cM != 0)&base.B2i32(cM != 51) != 0 {
		goto aL
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iR
	iS = Fn4454(m, iQ, 16951771, b+304)
	a = m.M
	c = -1
	goto a
aM:
	if a0 != 0 {
		goto aS
	}
	cN = 0
aT:
	if cN != 0 {
		goto aN
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iW
	iX = Fn4454(m, iV, 16953832, b+288)
	a = m.M
	c = -1
	goto a
aS:
	iT = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT+64)))
	cN = base.B2i32(iU != 0)
	goto aT
n:
	if l3 == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bU = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	gm = 3
	gn = l3 >> (uint(gm) % 32)
	aA = gn & gl
	aB = *(*int32)(unsafe.Add(a, uint32(bU+aA<<(uint(gm)%32))))
	if aB != 0 {
		goto aU
	}
	aD = aB
	aE = aA
r:
	if aD != 0 {
		goto aV
	}
	gr = 0
aW:
	if gr == 0 {
		goto aX
	}
	lt = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(lt)
	aF = 1
	lu = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lu != 0 {
		goto aY
	}
	gu = 0
	bX = aF
aZ:
	gv = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gw = gv + bX
	lw = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gw <= lw {
		goto z
	}
	if gv < 1073741823-bX {
		goto a0
	}
	lx = Fn4493(m)
	a = m.M
	bZ = -1
A:
	if 0 <= bZ {
		goto a1
	}
	c = -1
	goto a
a2:
	az = 1
	lh = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lh != 0 {
		goto a3
	}
	gc = 0
	bR = az
a4:
	gd = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ge = gd + bR
	lj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ge <= lj {
		goto B
	}
	if gd < 1073741823-bR {
		goto a5
	}
	lk = Fn4493(m)
	a = m.M
	bT = -1
C:
	if bT < 0 {
		c = dj
		goto a
	}
	goto n
p:
	fx = -1
	kP = *(*int32)(unsafe.Add(a, uint32(b)+396))
	kQ = Fn6265(m, l0, l1, kP, 0)
	a = m.M
	if fx < kQ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	fy = b + 32
	fz = 0
	kR = m.G0
	bI = kR - 16
	m.G0 = bI
	kS = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = kS + 88
	E = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz
	if E == fz {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = fy
	V = Fn3324(m, 16836401, fy)
	a = m.M
	if V == 0 {
		goto D
	}
	kT = Fn1241(m, E, V)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fC
	if fC != 0 {
		goto E
	}
	Fn2323(m, V)
	a = m.M
E:
	if kT < 0 {
		goto D
	}
	kU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[0]))
	fD = kV + 88
	au = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = E
	if au == kU {
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fE {
		goto c
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fF
	if fF != 0 {
		goto c
	}
	Fn2323(m, au)
	a = m.M
c:
	m.G0 = bI + 16
	c = fx
	goto a
x:
	if f == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
s:
	goto p
aO:
	cP = 0
	i3 = *(*int32)(unsafe.Add(a, _consts[29]))
	cQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if i3 != cQ {
		a3 = cP
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[30]))
	cR = 2
	cS = 7
	a2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cT = int32(uint32(a2)>>(uint(cR)%32)) & cS
	if int32(uint32(a1)>>(uint(cR)%32))&cS != cT {
		a3 = cP
		goto F
	}
	if a2&32 == 0 {
		goto a7
	}
	if a2&64 != 0 {
		goto a8
	}
	cU = 28
a9:
	cV = f + cU
ba:
	if a1&32 == 0 {
		goto bb
	}
	if a1&64 != 0 {
		goto bc
	}
	cW = 28
bd:
	cX = cO + cW
be:
	i6 = Fn9530(m, cV, cX, cT*cQ)
	a = m.M
	a3 = base.B2i32(i6 == 0)
F:
	cY = a3
	goto aP
a7:
	i4 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cV = i4
	goto ba
a8:
	cU = 20
	goto a9
bb:
	i5 = *(*int32)(unsafe.Add(a, _consts[31]))
	cX = i5
	goto be
bc:
	cW = 20
	goto bd
aQ:
	et = 19702276
	if i != et {
		goto bf
	}
	eD = 1
bg:
	am = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if am == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eF
	if eF != 0 {
		goto t
	}
	Fn2323(m, am)
	a = m.M
t:
	if eD == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+8)))
	if 0 < eH {
		goto bh
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	kc = Fn4454(m, kb, 16914129, b+96)
	a = m.M
	c = -1
	goto a
aR:
	j = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	i9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+84)))
	if !(ja < 0) {
		jb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = j
		jc = Fn4454(m, jb, 16950964, b+176)
		a = m.M
		c = -1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	c2 = 4
	jd = *(*int32)(unsafe.Add(a, uint32(x+c2)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+87))))
	if je&c2 == 0 {
		jf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = x
		jg = Fn4454(m, jf, 16953614, b+192)
		a = m.M
		c = -1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	jh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh+87))))
	if ji&32 == 0 {
		jj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = ac
		jk = Fn4454(m, jj, 16950806, b+208)
		a = m.M
		c = -1
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if jl < 4 {
		goto bi
	}
	c3 = -1
	jm = Fn6265(m, l0, l1, j, 0)
	a = m.M
	if c3 < jm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	c4 = b + 224
	c5 = 0
	jn = m.G0
	a4 = jn - 16
	m.G0 = a4
	jo = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = jo + 88
	y = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	if y == c5 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = c4
	N = Fn3324(m, 16807222, c4)
	a = m.M
	if N == 0 {
		goto G
	}
	jp = Fn1241(m, y, N)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c8
	if c8 != 0 {
		goto H
	}
	Fn2323(m, N)
	a = m.M
H:
	if jp < 0 {
		goto G
	}
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = jr + 88
	ad = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = y
	if ad == jq {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto d
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto d
	}
	Fn2323(m, ad)
	a = m.M
d:
	m.G0 = a4 + 16
	c = c3
	goto a
bi:
	jB = *(*int32)(unsafe.Add(a, uint32(x+8)))
	n = jB + 2
	if n != 0 {
		goto bk
	}
	d = 19731580
u:
	if d == 0 {
		goto b
	}
	dH = Fn2349(m, j, 19702248)
	a = m.M
	if dH != 0 {
		goto bl
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		c = -1
		goto a
	}
	bc = -1
	dJ = dI + bc
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		c = bc
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = bc
	goto a
bj:
	di = 0
	jt = Fn6265(m, l0, l1, x, di)
	a = m.M
	if jt < di {
		goto bm
	}
	dj = -1
	ju = Fn6265(m, l0, l1, ac, 0)
	a = m.M
	if dj < ju {
		goto a2
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	dk = b + 240
	dl = 0
	jv = m.G0
	a7 = jv - 16
	m.G0 = a7
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = jw + 88
	z = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl
	if z == dl {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dk
	O = Fn3324(m, 16804642, dk)
	a = m.M
	if O == 0 {
		goto I
	}
	jx = Fn1241(m, z, O)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		goto J
	}
	Fn2323(m, O)
	a = m.M
J:
	if jx < 0 {
		goto I
	}
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = jz + 88
	af = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = z
	if af == jy {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dq {
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dr
	if dr != 0 {
		goto e
	}
	Fn2323(m, af)
	a = m.M
e:
	m.G0 = a7 + 16
	c = -1
	goto a
G:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = a5 + 88
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(dc))) = y
		goto d
	}
	js = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if js == 0 {
		goto bn
	}
	a6 = a5 + 88
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = dd
	Fn1187(m, k, y)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = k
	if ae == dd {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto d
	}
	Fn2323(m, ae)
	a = m.M
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(a5+88))) = y
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
	goto d
I:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = a8 + 88
	l = *(*int32)(unsafe.Add(a, uint32(ds)))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(ds))) = z
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if jA == 0 {
		goto bo
	}
	a9 = a8 + 88
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = dt
	Fn1187(m, l, z)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l
	if ag == dt {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < du {
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv
	if dv != 0 {
		goto e
	}
	Fn2323(m, ag)
	a = m.M
	goto e
bo:
	*(*int32)(unsafe.Add(a, uint32(a8+88))) = z
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
	goto e
bk:
	if !(-1 < n) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto u
	}
	if 20 < uint32(n) {
		goto bp
	}
	jC = 0
	jD = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = jD + n<<3
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	if ai == jC {
		goto K
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32]))) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33]))) = jF + -1
	Fn2386(m, ai)
	a = m.M
	ba = ai
bq:
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = -1
	P = ba
br:
	dA = n << 2
	if dA == 0 {
		goto bs
	}
	base.MemoryFill(m, P+16, int32(0), dA)
bs:
	dB = *(*int32)(unsafe.Add(a, _consts[9]))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+3836)))
	dD = dC + 4
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bb = P + -8
	*(*int32)(unsafe.Add(a, uint32(dE))) = bb
	dF = P + -4
	jG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE | jG&3
	dG = dB + 3824
	jH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = jH + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dC
	*(*int32)(unsafe.Add(a, uint32(dD))) = bb
	d = P
	goto u
L:
	d = 0
	goto u
bt:
	dz = Fn4493(m)
	a = m.M
	if dz != 0 {
		P = dz
		goto br
	}
	goto L
K:
	dy = Fn4590(m, 19637168, n)
	a = m.M
	if dy != 0 {
		ba = dy
		goto bq
	}
	goto L
bp:
	if 536870907 < uint32(n) {
		goto bt
	}
	goto K
bl:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = dH
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dK + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	dL = x + 8
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM < 1 {
		goto bv
	}
	bd = d + 24
	be = x + 16
	dN = dM
	dO = 0
bw:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	dP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dP {
		bg = dN
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dP + 1
	jI = *(*int32)(unsafe.Add(a, uint32(dL)))
	bg = jI
bx:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	dQ = 4
	dR = dO + 1
	if dR < bg {
		bd = bd + dQ
		be = be + dQ
		dN = bg
		dO = dR
		goto bw
	}
bv:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	jK = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = Fn900(m, jK, jJ, d, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		dV = dS
		goto by
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto bz
	}
	Fn2323(m, d)
	a = m.M
bz:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dV = jL
by:
	if dV == 0 {
		goto b
	}
	bh = 19731580
	jM = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dW = 0
	jN = Fn6265(m, l0, l1, jM, dW)
	a = m.M
	if jN < dW {
		goto bA
	}
	jO = Fn6265(m, l0, l1, bh, 0)
	a = m.M
	if -1 < jO {
		goto bB
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l3
	dX = b + 256
	dY = 0
	jP = m.G0
	bi = jP - 16
	m.G0 = bi
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = jQ + 88
	A = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY
	if A == dY {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = dX
	Q = Fn3324(m, 16836401, dX)
	a = m.M
	if Q == 0 {
		goto M
	}
	jR = Fn1241(m, A, Q)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d0 {
		goto N
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d1
	if d1 != 0 {
		goto N
	}
	Fn2323(m, Q)
	a = m.M
N:
	if jR < 0 {
		goto M
	}
	jS = 0
	jT = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = jT + 88
	aj = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = A
	if aj == jS {
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto f
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	if d4 != 0 {
		goto f
	}
	Fn2323(m, aj)
	a = m.M
f:
	m.G0 = bi + 16
	eb = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = ec
	if ec != 0 {
		goto O
	}
	Fn2323(m, bh)
	a = m.M
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ed = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ed {
		c = -1
		goto a
	}
	bm = -1
	ee = ed + bm
	*(*int32)(unsafe.Add(a, uint32(bl))) = ee
	if ee != 0 {
		c = bm
		goto a
	}
	Fn2323(m, bl)
	a = m.M
	c = bm
	goto a
bB:
	ef = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < ef {
		goto P
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = eg
	if eg != 0 {
		goto P
	}
	Fn2323(m, bh)
	a = m.M
P:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+396))
	eh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eh {
		goto Q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ei
	if ei != 0 {
		goto Q
	}
	Fn2323(m, bn)
	a = m.M
Q:
	al = 1
	jV = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if jV != 0 {
		goto bC
	}
	el = 0
	bo = al
bD:
	em = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	en = em + bo
	jX = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if en <= jX {
		goto R
	}
	if em < 1073741823-bo {
		goto bE
	}
	jY = Fn4493(m)
	a = m.M
	bq = -1
S:
	if -1 < bq {
		goto n
	}
	c = -1
	goto a
M:
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	d5 = bj + 88
	o = *(*int32)(unsafe.Add(a, uint32(d5)))
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(d5))) = A
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if jU == 0 {
		goto bF
	}
	bk = bj + 88
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = d6
	Fn1187(m, o, A)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = o
	if ak == d6 {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto f
	}
	Fn2323(m, ak)
	a = m.M
	goto f
bF:
	*(*int32)(unsafe.Add(a, uint32(bj+88))) = A
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
	goto f
bC:
	ej = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	jW = base.B2i32(ej == -1)
	if ej == -1 {
		goto bG
	}
	ek = al
bH:
	el = jW
	bo = ek
	goto bD
bG:
	ek = 10
	goto bH
R:
	j1 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ep = j1 + 16
	if el == 0 {
		goto bI
	}
	bp = l1 + 36
	eq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = eq
	er = ep + eq
	j2 = -2
	*(*uint8)(unsafe.Add(a, uint32(er)+8)) = uint8(j2)
	*(*int64)(unsafe.Add(a, uint32(er))) = -72340172838076674
	j3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = j3 + 9
bI:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+375))))
	*(*uint8)(unsafe.Add(a, uint32(ep+j4))) = uint8(j5)
	es = l1 + 36
	j6 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = j6 + al
	bq = al
	goto S
bE:
	jZ = base.I32_div_s(en, int32(2))
	eo = jZ * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = eo
	j0 = Fn817(m, l1+32, eo)
	a = m.M
	if 0 <= j0 {
		goto R
	}
	bq = -1
	goto S
bf:
	eu = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[35]))
	ev = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j7 != ev {
		bt = eu
		goto T
	}
	br = *(*int32)(unsafe.Add(a, _consts[36]))
	ew = 2
	ex = 7
	bs = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ey = int32(uint32(bs)>>(uint(ew)%32)) & ex
	if int32(uint32(br)>>(uint(ew)%32))&ex != ey {
		bt = eu
		goto T
	}
	if bs&32 == 0 {
		goto bJ
	}
	if bs&64 != 0 {
		goto bK
	}
	ez = 28
bL:
	eA = i + ez
bM:
	if br&32 == 0 {
		goto bN
	}
	if br&64 != 0 {
		goto bO
	}
	eB = 28
bP:
	eC = et + eB
bQ:
	ka = Fn9530(m, eA, eC, ey*ev)
	a = m.M
	bt = base.B2i32(ka == 0)
T:
	eD = bt
	goto bg
bJ:
	j8 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	eA = j8
	goto bM
bK:
	ez = 20
	goto bL
bN:
	j9 = *(*int32)(unsafe.Add(a, _consts[37]))
	eC = j9
	goto bQ
bO:
	eB = 20
	goto bP
bh:
	R = *(*int32)(unsafe.Add(a, uint32(eG+16)))
	kd = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd+84)))
	if !(ke < 0) {
		kf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
		kg = Fn4454(m, kf, 16951022, b+112)
		a = m.M
		c = -1
		goto a
	}
	if l3 == 0 {
		goto o
	}
	kh = m.G0
	an = kh - 16
	m.G0 = an
	ki = Fn2340(m, l3, 19699560, an+12)
	a = m.M
	if ki == 0 {
		goto bR
	}
	kj = *(*int32)(unsafe.Add(a, uint32(an)+12))
	g = kj
U:
	m.G0 = an + 16
	if g == 0 {
		goto b
	}
	if g == R {
		goto bS
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	kl = Fn4454(m, kk, 16958673, b+160)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		c = -1
		goto a
	}
	bu = -1
	eK = eJ + bu
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		c = bu
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = bu
	goto a
o:
	bv = -1
	km = Fn6265(m, l0, l1, R, 0)
	a = m.M
	if bv < km {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l3
	eN = b + 128
	eO = 0
	kn = m.G0
	bw = kn - 16
	m.G0 = bw
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	eP = ko + 88
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO
	if B == eO {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eN
	S = Fn3324(m, 16807222, eN)
	a = m.M
	if S == 0 {
		goto V
	}
	kp = Fn1241(m, B, S)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto W
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto W
	}
	Fn2323(m, S)
	a = m.M
W:
	if kp < 0 {
		goto V
	}
	kq = 0
	kr = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = kr + 88
	ap = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = B
	if ap == kq {
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eT {
		goto g
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eU
	if eU != 0 {
		goto g
	}
	Fn2323(m, ap)
	a = m.M
g:
	m.G0 = bw + 16
	c = bv
	goto a
bR:
	ao = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	eI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eI {
		g = ao
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI + 1
	g = ao
	goto U
bS:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eM
	if eM != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
	goto o
bT:
	T = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bz = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if T == 0 {
		goto bU
	}
	e2 = 4
	kt = *(*int32)(unsafe.Add(a, uint32(T+e2)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt+87))))
	if ku&e2 != 0 {
		goto bV
	}
bU:
	Fn4503(m, 16937735, 557)
	a = m.M
	C = 0
bW:
	if C == 0 {
		c = bv
		goto a
	}
	kw = Fn6265(m, l0, l1, C, 0)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto X
	}
	Fn2323(m, C)
	a = m.M
X:
	bB = -1
	if bB < kw {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l3
	e7 = b + 144
	e8 = 0
	kx = m.G0
	bC = kx - 16
	m.G0 = bC
	ky = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = ky + 88
	D = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = e8
	if D == e8 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e7
	U = Fn3324(m, 16804642, e7)
	a = m.M
	if U == 0 {
		goto Y
	}
	kz = Fn1241(m, D, U)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fb
	if fb != 0 {
		goto Z
	}
	Fn2323(m, U)
	a = m.M
Z:
	if kz < 0 {
		goto Y
	}
	kA = 0
	kB = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = kB + 88
	ar = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = D
	if ar == kA {
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto h
	}
	Fn2323(m, ar)
	a = m.M
h:
	m.G0 = bC + 16
	c = bB
	goto a
V:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	eV = bx + 88
	p = *(*int32)(unsafe.Add(a, uint32(eV)))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(eV))) = B
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ks == 0 {
		goto bY
	}
	by = bx + 88
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = eW
	Fn1187(m, p, B)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = p
	if aq == eW {
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eX {
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY
	if eY != 0 {
		goto g
	}
	Fn2323(m, aq)
	a = m.M
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(bx+88))) = B
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto g
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	if e0 != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
	goto g
bV:
	e3 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if e1 < e3 {
		goto bZ
	}
	bA = e3
b0:
	if bz < bA {
		goto b1
	}
	e4 = bz
b2:
	kv = Fn2802(m, T+20, e4-bz)
	a = m.M
	C = kv
	goto bW
bZ:
	bA = e1
	goto b0
b1:
	e4 = bA
	goto b2
bX:
	at = 1
	kD = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if kD != 0 {
		goto b3
	}
	fn = 0
	bF = at
b4:
	fo = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	fp = fo + bF
	kF = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if fp <= kF {
		goto aa
	}
	if fo < 1073741823-bF {
		goto b5
	}
	kG = Fn4493(m)
	a = m.M
	bH = -1
ab:
	if -1 < bH {
		goto n
	}
	c = bB
	goto a
Y:
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = bD + 88
	q = *(*int32)(unsafe.Add(a, uint32(ff)))
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(ff))) = D
		goto h
	}
	kC = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if kC == 0 {
		goto b6
	}
	bE = bD + 88
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = fg
	Fn1187(m, q, D)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = q
	if as == fg {
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fh {
		goto h
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fi
	if fi != 0 {
		goto h
	}
	Fn2323(m, as)
	a = m.M
	goto h
b6:
	*(*int32)(unsafe.Add(a, uint32(bD+88))) = D
	fj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fj {
		goto h
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fk
	if fk != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
	goto h
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	kE = base.B2i32(fl == -1)
	if fl == -1 {
		goto b7
	}
	fm = at
b8:
	fn = kE
	bF = fm
	goto b4
b7:
	fm = 10
	goto b8
aa:
	kJ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	fr = kJ + 16
	if fn == 0 {
		goto b9
	}
	bG = l1 + 36
	fs = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = fs
	ft = fr + fs
	kK = -2
	*(*uint8)(unsafe.Add(a, uint32(ft)+8)) = uint8(kK)
	*(*int64)(unsafe.Add(a, uint32(ft))) = -72340172838076674
	kL = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = kL + 9
b9:
	kM = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(b+373))))
	*(*uint8)(unsafe.Add(a, uint32(fr+kM))) = uint8(kN)
	fu = l1 + 36
	kO = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = kO + at
	bH = at
	goto ab
b5:
	kH = base.I32_div_s(fp, int32(2))
	fq = kH * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = fq
	kI = Fn817(m, l1+32, fq)
	a = m.M
	if 0 <= kI {
		goto aa
	}
	bH = -1
	goto ab
a6:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	kY = Fn6265(m, l0, l1, kX, 0)
	a = m.M
	if -1 < kY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	fM = b + 48
	fN = 0
	kZ = m.G0
	bL = kZ - 16
	m.G0 = bL
	k0 = *(*int32)(unsafe.Add(a, _consts[0]))
	fO = k0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fN
	if F == fN {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fM
	W = Fn3324(m, 16803078, fM)
	a = m.M
	if W == 0 {
		goto ac
	}
	k1 = Fn1241(m, F, W)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto ad
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ
	if fQ != 0 {
		goto ad
	}
	Fn2323(m, W)
	a = m.M
ad:
	if k1 < 0 {
		goto ac
	}
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[0]))
	fR = k3 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = F
	if aw == k2 {
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fS {
		goto i
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fT
	if fT != 0 {
		goto i
	}
	Fn2323(m, aw)
	a = m.M
i:
	m.G0 = bL + 16
	c = -1
	goto a
D:
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fG = bJ + 88
	r = *(*int32)(unsafe.Add(a, uint32(fG)))
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(fG))) = E
		goto c
	}
	kW = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if kW == 0 {
		goto cb
	}
	bK = bJ + 88
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = fH
	Fn1187(m, r, E)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = r
	if av == fH {
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fI {
		goto c
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fJ
	if fJ != 0 {
		goto c
	}
	Fn2323(m, av)
	a = m.M
	goto c
cb:
	*(*int32)(unsafe.Add(a, uint32(bJ+88))) = E
	fK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fK {
		goto c
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fL
	if fL != 0 {
		goto c
	}
	Fn2323(m, r)
	a = m.M
	goto c
ca:
	ay = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if k5 != 0 {
		goto cc
	}
	f2 = 0
	bO = ay
cd:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	f4 = f3 + bO
	k7 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if f4 <= k7 {
		goto ae
	}
	if f3 < 1073741823-bO {
		goto ce
	}
	k8 = Fn4493(m)
	a = m.M
	bQ = -1
af:
	if 0 <= bQ {
		goto n
	}
	goto b
ac:
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	fU = bM + 88
	s = *(*int32)(unsafe.Add(a, uint32(fU)))
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(fU))) = F
		goto i
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if k4 == 0 {
		goto cf
	}
	bN = bM + 88
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = fV
	Fn1187(m, s, F)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = s
	if ax == fV {
		goto i
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fW {
		goto i
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fX
	if fX != 0 {
		goto i
	}
	Fn2323(m, ax)
	a = m.M
	goto i
cf:
	*(*int32)(unsafe.Add(a, uint32(bM+88))) = F
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto i
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto i
	}
	Fn2323(m, s)
	a = m.M
	goto i
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	k6 = base.B2i32(f0 == -1)
	if f0 == -1 {
		goto cg
	}
	f1 = ay
ch:
	f2 = k6
	bO = f1
	goto cd
cg:
	f1 = 10
	goto ch
ae:
	lb = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	f6 = lb + 16
	if f2 == 0 {
		goto ci
	}
	bP = l1 + 36
	f7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = f7
	f8 = f6 + f7
	lc = -2
	*(*uint8)(unsafe.Add(a, uint32(f8)+8)) = uint8(lc)
	*(*int64)(unsafe.Add(a, uint32(f8))) = -72340172838076674
	ld = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ld + 9
ci:
	le = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(b+375))))
	*(*uint8)(unsafe.Add(a, uint32(f6+le))) = uint8(lf)
	f9 = l1 + 36
	lg = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = lg + ay
	bQ = ay
	goto af
ce:
	k9 = base.I32_div_s(f4, int32(2))
	f5 = k9 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = f5
	la = Fn817(m, l1+32, f5)
	a = m.M
	if 0 <= la {
		goto ae
	}
	bQ = -1
	goto af
a3:
	ga = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	li = base.B2i32(ga == -1)
	if ga == -1 {
		goto cj
	}
	gb = az
ck:
	gc = li
	bR = gb
	goto a4
cj:
	gb = 10
	goto ck
B:
	ln = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	gg = ln + 16
	if gc == 0 {
		goto cl
	}
	bS = l1 + 36
	gh = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = gh
	gi = gg + gh
	lo = -2
	*(*uint8)(unsafe.Add(a, uint32(gi)+8)) = uint8(lo)
	*(*int64)(unsafe.Add(a, uint32(gi))) = -72340172838076674
	lp = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = lp + 9
cl:
	lq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b+372))))
	*(*uint8)(unsafe.Add(a, uint32(gg+lq))) = uint8(lr)
	gj = l1 + 36
	ls = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ls + az
	bT = az
	goto C
a5:
	ll = base.I32_div_s(ge, int32(2))
	gf = ll * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gf
	lm = Fn817(m, l1+32, gf)
	a = m.M
	if 0 <= lm {
		goto B
	}
	bT = -1
	goto C
y:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gX == 0 {
		goto cm
	}
	mk = Fn6289(m, l0, l1, gX, l3)
	a = m.M
	if mk < 0 {
		goto b
	}
cm:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if gY == 0 {
		goto cn
	}
	ml = Fn6287(m, l0, l1, gY, l3)
	a = m.M
	if ml < 0 {
		goto b
	}
cn:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if gZ == 0 {
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if g0 != 0 {
		goto co
	}
	b9 = -1
	mm = Fn6265(m, l0, l1, gZ, 0)
	a = m.M
	if b9 < mm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	g1 = b + 64
	g2 = 0
	mn = m.G0
	ca = mn - 16
	m.G0 = ca
	mo = *(*int32)(unsafe.Add(a, _consts[0]))
	g3 = mo + 88
	I = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g2
	if I == g2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = g1
	Y = Fn3324(m, 16890780, g1)
	a = m.M
	if Y == 0 {
		goto ag
	}
	mp = Fn1241(m, I, Y)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g5
	if g5 != 0 {
		goto ah
	}
	Fn2323(m, Y)
	a = m.M
ah:
	if mp < 0 {
		goto ag
	}
	mq = 0
	mr = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = mr + 88
	aM = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = I
	if aM == mq {
		goto j
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g7 {
		goto j
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g8
	if g8 != 0 {
		goto j
	}
	Fn2323(m, aM)
	a = m.M
j:
	m.G0 = ca + 16
	c = b9
	goto a
aX:
	lT = m.G0
	h = lT - 48
	m.G0 = h
	lU = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if lU != 0 {
		H = 0
		goto l
	}
	b5 = -1
	gK = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	X = *(*int32)(unsafe.Add(a, uint32(gK+4)))
	lV = Fn6295(m, gK, l3, X)
	a = m.M
	if lV < 0 {
		H = b5
		goto l
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if lW < 4 {
		goto cq
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if lX != 0 {
		goto cr
	}
	b6 = 1
	gN = 0
cs:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gO = b7 + b6
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if gO <= lZ {
		aL = b7
		goto ai
	}
	if b7 < b6^1073741823 {
		goto ct
	}
	l4 = Fn4493(m)
	a = m.M
	H = b5
l:
	m.G0 = h + 48
	if H < 0 {
		goto b
	}
	goto y
aU:
	if aB == l3 {
		aD = aB
		aE = aA
		goto r
	}
	bV = gn
	gp = aA
cu:
	gq = bV + gp*5 + 1
	bW = gq & gl
	aC = *(*int32)(unsafe.Add(a, uint32(bU+bW<<3)))
	if aC == 0 {
		aD = aC
		aE = bW
		goto r
	}
	if aC != l3 {
		bV = int32(uint32(bV) >> 5)
		gp = gq
		goto cu
	}
	aD = aC
	aE = bW
	goto r
aV:
	gr = bU + aE<<3 + 4
	goto aW
a1:
	lG = m.G0
	e = lG - 48
	m.G0 = e
	gC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(gC+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = 3
	gF = l3 >> (uint(gE) % 32)
	aG = gD & gF
	aH = *(*int32)(unsafe.Add(a, uint32(b0+aG<<(uint(gE)%32))))
	if aH != 0 {
		goto cv
	}
	aJ = aH
	aK = aG
w:
	if aJ == 0 {
		goto cw
	}
	b3 = b0 + aK<<3 + 4
	if b3 != 0 {
		goto cx
	}
cw:
	lH = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, lH, l3)
	a = m.M
	gJ = -1
cy:
	m.G0 = e + 48
	c = gJ
	goto a
aY:
	gs = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	lv = base.B2i32(gs == -1)
	if gs == -1 {
		goto cz
	}
	gt = aF
cA:
	gu = lv
	bX = gt
	goto aZ
cz:
	gt = 10
	goto cA
z:
	lA = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	gy = lA + 16
	if gu == 0 {
		goto cB
	}
	bY = l1 + 36
	gz = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = gz
	gA = gy + gz
	lB = -2
	*(*uint8)(unsafe.Add(a, uint32(gA)+8)) = uint8(lB)
	*(*int64)(unsafe.Add(a, uint32(gA))) = -72340172838076674
	lC = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = lC + 9
cB:
	lD = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(b+368))))
	*(*uint8)(unsafe.Add(a, uint32(gy+lD))) = uint8(lE)
	gB = l1 + 36
	lF = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = lF + aF
	bZ = aF
	goto A
a0:
	ly = base.I32_div_s(gw, int32(2))
	gx = ly * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gx
	lz = Fn817(m, l1+32, gx)
	a = m.M
	if 0 <= lz {
		goto z
	}
	bZ = -1
	goto A
cv:
	if aH == l3 {
		aJ = aH
		aK = aG
		goto w
	}
	b1 = gF
	gG = aG
cC:
	gH = b1 + gG*5 + 1
	b2 = gH & gD
	aI = *(*int32)(unsafe.Add(a, uint32(b0+b2<<3)))
	if aI == 0 {
		aJ = aI
		aK = b2
		goto w
	}
	if aI != l3 {
		b1 = int32(uint32(b1) >> 5)
		gG = gH
		goto cC
	}
	aJ = aI
	aK = b2
	goto w
cx:
	lI = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if lI != 0 {
		goto cD
	}
	lJ = 103
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(lJ)
	lK = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = lK
	gI = e + 16
	lL = Fn5146(m, gI|1, 29, 17035074, e)
	a = m.M
	lM = Fn9540(m, gI)
	a = m.M
	b4 = lM
aj:
	lS = Fn6267(m, l1, e+16, b4)
	a = m.M
	gJ = lS >> 31
	goto cy
cD:
	G = *(*int32)(unsafe.Add(a, uint32(b3)))
	if !(255 < G) {
		*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(G)
		lN = 104
		*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(lN)
		b4 = 2
		goto aj
	}
	lO = 106
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(lO)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(G)
	lP = int32(uint32(G) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(lP)
	lQ = int32(uint32(G) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(lQ)
	lR = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(lR)
	b4 = 5
	goto aj
cq:
	md = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if md != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	me = 112
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(me)
	gW = h + 16
	mf = Fn5146(m, gW|1, 29, 17035074, h)
	a = m.M
	mg = Fn9540(m, gW)
	a = m.M
	b8 = mg
ak:
	mj = Fn6267(m, l1, h+16, b8)
	a = m.M
	H = mj >> 31
	goto l
cr:
	gL = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	lY = base.B2i32(gL == -1)
	if gL == -1 {
		goto cF
	}
	gM = 1
cG:
	b6 = gM
	gN = lY
	goto cs
cF:
	gM = 10
	goto cG
ai:
	l8 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	gQ = l8 + 16
	if gN == 0 {
		gU = aL
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aL
	gR = gQ + aL
	l9 = -2
	*(*uint8)(unsafe.Add(a, uint32(gR)+8)) = uint8(l9)
	*(*int64)(unsafe.Add(a, uint32(gR))) = -72340172838076674
	gS = l1 + 36
	ma = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = ma + 9
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	gU = gT
cH:
	mb = 148
	*(*uint8)(unsafe.Add(a, uint32(gQ+gU))) = uint8(mb)
	gV = l1 + 36
	mc = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = mc + 1
	H = 0
	goto l
ct:
	l5 = base.I32_div_s(gO, int32(2))
	gP = l5 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = gP
	l6 = Fn817(m, l1+32, gP)
	a = m.M
	if l6 < 0 {
		H = b5
		goto l
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aL = l7
	goto ai
cE:
	if !(255 < X) {
		*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(X)
		mh = 113
		*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(mh)
		b8 = 2
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = X
	mi = 114
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(mi)
	b8 = 5
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	hX = b + 80
	hY = 0
	nl = m.G0
	cp = nl - 16
	m.G0 = cp
	nm = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = nm + 88
	J = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = hY
	if J == hY {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = hX
	Z = Fn3324(m, hW, hX)
	a = m.M
	if Z == 0 {
		goto am
	}
	nn = Fn1241(m, J, Z)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h0 {
		goto an
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h1
	if h1 != 0 {
		goto an
	}
	Fn2323(m, Z)
	a = m.M
an:
	if nn < 0 {
		goto am
	}
	no = 0
	np = *(*int32)(unsafe.Add(a, _consts[0]))
	h2 = np + 88
	aS = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = J
	if aS == no {
		goto k
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h3 {
		goto k
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h4
	if h4 != 0 {
		goto k
	}
	Fn2323(m, aS)
	a = m.M
k:
	m.G0 = cp + 16
	goto b
v:
	c = 0
	goto a
co:
	mF = 134
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(mF)
	mG = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(mG)
	hp = 0
	mH = Fn6265(m, l0, l1, g0, hp)
	a = m.M
	if hp <= mH {
		goto cI
	}
	hW = 16840689
	goto al
cp:
	aO = 1
	mt = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mt != 0 {
		goto cJ
	}
	hh = 0
	cd = aO
cK:
	hi = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hj = hi + cd
	mv = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hj <= mv {
		goto ao
	}
	if hi < 1073741823-cd {
		goto cL
	}
	mw = Fn4493(m)
	a = m.M
	cf = -1
ap:
	if 0 <= cf {
		goto v
	}
	c = b9
	goto a
ag:
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	g9 = cb + 88
	t = *(*int32)(unsafe.Add(a, uint32(g9)))
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(g9))) = I
		goto j
	}
	ms = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ms == 0 {
		goto cM
	}
	cc = cb + 88
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(cc))) = ha
	Fn1187(m, t, I)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = t
	if aN == ha {
		goto j
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hb {
		goto j
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hc
	if hc != 0 {
		goto j
	}
	Fn2323(m, aN)
	a = m.M
	goto j
cM:
	*(*int32)(unsafe.Add(a, uint32(cb+88))) = I
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto j
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = he
	if he != 0 {
		goto j
	}
	Fn2323(m, t)
	a = m.M
	goto j
cJ:
	hf = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mu = base.B2i32(hf == -1)
	if hf == -1 {
		goto cN
	}
	hg = aO
cO:
	hh = mu
	cd = hg
	goto cK
cN:
	hg = 10
	goto cO
ao:
	mz = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hl = mz + 16
	if hh == 0 {
		goto cP
	}
	ce = l1 + 36
	hm = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hm
	hn = hl + hm
	mA = -2
	*(*uint8)(unsafe.Add(a, uint32(hn)+8)) = uint8(mA)
	*(*int64)(unsafe.Add(a, uint32(hn))) = -72340172838076674
	mB = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = mB + 9
cP:
	mC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(b+374))))
	*(*uint8)(unsafe.Add(a, uint32(hl+mC))) = uint8(mD)
	ho = l1 + 36
	mE = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = mE + aO
	cf = aO
	goto ap
cL:
	mx = base.I32_div_s(hj, int32(2))
	hk = mx * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hk
	my = Fn817(m, l1+32, hk)
	a = m.M
	if 0 <= my {
		goto ao
	}
	cf = -1
	goto ap
cI:
	hq = 0
	mI = Fn6265(m, l0, l1, l3, hq)
	a = m.M
	if mI < hq {
		goto b
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	hr = 0
	mK = Fn6265(m, l0, l1, mJ, hr)
	a = m.M
	if !(hr <= mK) {
		hW = 16890780
		goto al
	}
	aP = 1
	mL = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mL != 0 {
		goto cQ
	}
	hu = 0
	cg = aP
cR:
	hv = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hw = hv + cg
	mN = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hw <= mN {
		goto aq
	}
	if hv < 1073741823-cg {
		goto cS
	}
	mO = Fn4493(m)
	a = m.M
	ci = -1
ar:
	if ci < 0 {
		goto b
	}
	aQ = 1
	mX = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if mX != 0 {
		goto cT
	}
	hE = 0
	cj = aQ
cU:
	hF = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hG = hF + cj
	mZ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hG <= mZ {
		goto as
	}
	if hF < 1073741823-cj {
		goto cV
	}
	m0 = Fn4493(m)
	a = m.M
	cl = -1
at:
	if cl < 0 {
		goto b
	}
	aR = 1
	m9 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if m9 != 0 {
		goto cW
	}
	hO = 0
	cm = aR
cX:
	hP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	hQ = hP + cm
	nb = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if hQ <= nb {
		goto au
	}
	if hP < 1073741823-cm {
		goto cY
	}
	nc = Fn4493(m)
	a = m.M
	co = -1
av:
	if co < 0 {
		goto b
	}
	goto v
cQ:
	hs = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mM = base.B2i32(hs == -1)
	if hs == -1 {
		goto cZ
	}
	ht = aP
c0:
	hu = mM
	cg = ht
	goto cR
cZ:
	ht = 10
	goto c0
aq:
	mR = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hy = mR + 16
	if hu == 0 {
		goto c1
	}
	ch = l1 + 36
	hz = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hz
	hA = hy + hz
	mS = -2
	*(*uint8)(unsafe.Add(a, uint32(hA)+8)) = uint8(mS)
	*(*int64)(unsafe.Add(a, uint32(hA))) = -72340172838076674
	mT = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = mT + 9
c1:
	mU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(b+368))))
	*(*uint8)(unsafe.Add(a, uint32(hy+mU))) = uint8(mV)
	hB = l1 + 36
	mW = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = mW + aP
	ci = aP
	goto ar
cS:
	mP = base.I32_div_s(hw, int32(2))
	hx = mP * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hx
	mQ = Fn817(m, l1+32, hx)
	a = m.M
	if 0 <= mQ {
		goto aq
	}
	ci = -1
	goto ar
cT:
	hC = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	mY = base.B2i32(hC == -1)
	if hC == -1 {
		goto c2
	}
	hD = aQ
c3:
	hE = mY
	cj = hD
	goto cU
c2:
	hD = 10
	goto c3
as:
	m3 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hI = m3 + 16
	if hE == 0 {
		goto c4
	}
	ck = l1 + 36
	hJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hJ
	hK = hI + hJ
	m4 = -2
	*(*uint8)(unsafe.Add(a, uint32(hK)+8)) = uint8(m4)
	*(*int64)(unsafe.Add(a, uint32(hK))) = -72340172838076674
	m5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = m5 + 9
c4:
	m6 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+375))))
	*(*uint8)(unsafe.Add(a, uint32(hI+m6))) = uint8(m7)
	hL = l1 + 36
	m8 = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = m8 + aQ
	cl = aQ
	goto at
cV:
	m1 = base.I32_div_s(hG, int32(2))
	hH = m1 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hH
	m2 = Fn817(m, l1+32, hH)
	a = m.M
	if 0 <= m2 {
		goto as
	}
	cl = -1
	goto at
cW:
	hM = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	na = base.B2i32(hM == -1)
	if hM == -1 {
		goto c5
	}
	hN = aR
c6:
	hO = na
	cm = hN
	goto cX
c5:
	hN = 10
	goto c6
au:
	nf = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hS = nf + 16
	if hO == 0 {
		goto c7
	}
	cn = l1 + 36
	hT = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = hT
	hU = hS + hT
	ng = -2
	*(*uint8)(unsafe.Add(a, uint32(hU)+8)) = uint8(ng)
	*(*int64)(unsafe.Add(a, uint32(hU))) = -72340172838076674
	nh = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = nh + 9
c7:
	ni = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(b+367))))
	*(*uint8)(unsafe.Add(a, uint32(hS+ni))) = uint8(nj)
	hV = l1 + 36
	nk = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = nk + aR
	co = aR
	goto av
cY:
	nd = base.I32_div_s(hQ, int32(2))
	hR = nd * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = hR
	ne = Fn817(m, l1+32, hR)
	a = m.M
	if 0 <= ne {
		goto au
	}
	co = -1
	goto av
am:
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	h5 = cq + 88
	u = *(*int32)(unsafe.Add(a, uint32(h5)))
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(h5))) = J
		goto k
	}
	nq = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if nq == 0 {
		goto c8
	}
	cr = cq + 88
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(cr))) = h6
	Fn1187(m, u, J)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = u
	if aT == h6 {
		goto k
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h7 {
		goto k
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h8
	if h8 != 0 {
		goto k
	}
	Fn2323(m, aT)
	a = m.M
	goto k
c8:
	*(*int32)(unsafe.Add(a, uint32(cq+88))) = J
	h9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h9 {
		goto k
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ia
	if ia != 0 {
		goto k
	}
	Fn2323(m, u)
	a = m.M
	goto k
}
func Fn6287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, d, cZ, c0, i, ax, g, z, A, b, ay, c1, az, c2, aA, aB int32
	var c3, c4, aC, c5, c6, c7, aD, c8, c9, o, P, da, aE, db, aF, Q int32
	var dc, dd, R, de, df, S, dg, aG, aH, dh, T, di, aI, p, v, dj int32
	var aJ, aK, dk, dl, aL, B, aM, aN, U, aO, j, dm, V, aP, C, aQ int32
	var aR, aS, aT, D, dn, aU, do, aV, aW, W, aX, aY, dp, dq, dr, aZ int32
	var ds, dt, a0, X, a1, a2, du, dv, dw, dx, a3, dy, Y, Z, a4, a5 int32
	var dz, a6, dA, a7, aa, a8, ab, a9, dB, dC, dD, dE, ba, bb, ac, bc int32
	var bd, dF, E, dG, be, bf, dH, dI, bg, bh, dJ, dK, dL, bi, dM, dN int32
	var dO, bj, dP, bk, bl, dQ, ad, dR, bm, q, w, dS, bn, bo, dT, dU int32
	var bp, F, bq, br, ae, bs, k, dV, af, bt, G, bu, bv, bw, bx, by int32
	var bz, bA, f, bB, dW, dX, bC, dY, dZ, d0, bD, d1, d2, bE, d3, d4 int32
	var d5, bF, d6, bG, bH, d7, ag, d8, bI, r, x, d9, bJ, bK, ea, eb int32
	var bL, H, bM, bN, ah, bO, l, ec, ai, bP, I, bQ, bR, bS, bT, bU int32
	var bV, aj, bW, bX, ed, bY, ee, bZ, ef, b0, eg, b1, ak, b2, al, b3 int32
	var eh, ei, ej, ek, b4, b5, am, b6, b7, el, J, em, b8, b9, en, eo int32
	var ca, cb, ep, eq, cc, h, cd, ce, s, cf, an, cg, ch, K, t, ci int32
	var cj, e, ck, er, es, cl, et, eu, ev, cm, ew, ao, cn, co, ex, cp int32
	var ey, ez, eA, cq, eB, cr, eC, ap, eD, cs, u, y, eE, ct, cu, eF int32
	var eG, cv, L, cw, cx, aq, cy, n, eH, ar, cz, N, cA, cB, cC, cD int32
	var cE, cF, cG, eI, cH, eJ, cI, cJ, as, at, cK, eK, eL, eM, eN, cL int32
	var cM, au, cN, cO, eO, O, eP, cP, cQ, eQ, eR, cR, cS, eS, eT, cT int32
	var av, eU, cU, eV, cV, cW, aw, cX, c int32
	_, _, _, _ = dq, dD, ej, eM
	cY = m.G0
	d = cY - 64
	m.G0 = d
	cZ = 115
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if c0 == 0 {
		goto E
	}
	i = l1 + 32
	ax = l1 + 52
	g = l1 + 36
	z = l1 + 40
	A = l1 + 56
F:
	b = Fn592(m, l2)
	a = m.M
	if b != 0 {
		goto G
	}
	ay = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(c1+88)))
	if az == ay {
		aA = ay
		goto H
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = c2
H:
	if aA != 0 {
		goto g
	}
	c = 0
a:
	m.G0 = d + 64
	return c
E:
	ch = Fn592(m, l2)
	a = m.M
	if ch == 0 {
		goto l
	}
	K = l1 + 32
	t = l1 + 36
	ci = l1 + 40
	cj = l1 + 56
	e = ch
I:
	ck = 4
	er = *(*int32)(unsafe.Add(a, uint32(e+ck)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if es&ck == 0 {
		goto J
	}
	cl = 4
	et = *(*int32)(unsafe.Add(a, uint32(e+cl)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+87))))
	if eu&cl != 0 {
		goto K
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	cm = -1
L:
	if cm == 2 {
		goto M
	}
J:
	ew = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, ew, 16820575)
	a = m.M
	ao = -1
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		c = ao
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		c = ao
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = ao
	goto a
h:
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	if cf <= 1073741823 {
		goto N
	}
	c = -1
	goto a
f:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	if ce != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	if h != 0 {
		s = h
		goto h
	}
	c = -1
	goto a
g:
	c = -1
	goto a
G:
	aB = 4
	c3 = *(*int32)(unsafe.Add(a, uint32(b+aB)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&aB == 0 {
		goto O
	}
	aC = 4
	c5 = *(*int32)(unsafe.Add(a, uint32(b+aC)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+87))))
	if c6&aC != 0 {
		goto P
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	aD = -1
Q:
	if aD == 2 {
		goto R
	}
O:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, c9, 16820575)
	a = m.M
	h = c8
	goto f
R:
	o = Fn592(m, l2)
	a = m.M
	if o != 0 {
		goto S
	}
	P = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(da+88)))
	if aE == P {
		aF = P
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = db
T:
	if aF != 0 {
		h = P
		goto f
	}
	Q = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dd = Fn6265(m, l0, l1, dc, Q)
	a = m.M
	if dd < Q {
		h = Q
		goto f
	}
	R = 0
	de = *(*int32)(unsafe.Add(a, uint32(b+20)))
	df = Fn6265(m, l0, l1, de, R)
	a = m.M
	if -1 < df {
		goto U
	}
	S = 16
	dg = *(*int32)(unsafe.Add(a, uint32(b+S)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	aG = d + S
	aH = 0
	dh = m.G0
	T = dh - S
	m.G0 = T
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = di + 88
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if p == aH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aG
	v = Fn3324(m, 16960675, aG)
	a = m.M
	if v == 0 {
		goto n
	}
	dj = Fn1241(m, p, v)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto o
	}
	Fn2323(m, v)
	a = m.M
o:
	if dj < 0 {
		goto n
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = dl + 88
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = p
	if B == dk {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto b
	}
	Fn2323(m, B)
	a = m.M
b:
	m.G0 = T + 16
	h = R
	goto f
P:
	c7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aD = c7
	goto Q
S:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dz != 0 {
		goto V
	}
	aa = 1
	a8 = 0
W:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = ab + aa
	dB = *(*int32)(unsafe.Add(a, uint32(z)))
	if a9 <= dB {
		E = ab
		goto p
	}
	if ab < aa^1073741823 {
		goto X
	}
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = Fn1228(m, dC)
	a = m.M
	h = o
	goto f
U:
	D = 1
	dn = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if dn != 0 {
		goto Y
	}
	aW = 0
	W = D
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aY = aX + W
	dp = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aY <= dp {
		goto q
	}
	if aX < 1073741823-W {
		goto aa
	}
	dq = Fn4493(m)
	a = m.M
	Y = -1
r:
	if Y < 0 {
		h = R
		goto f
	}
	Z = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		c = Z
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		c = Z
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = Z
	goto a
n:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = U + 88
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(aO))) = p
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dm == 0 {
		goto ab
	}
	V = U + 88
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = aP
	Fn1187(m, j, p)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	if C == aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto b
	}
	Fn2323(m, C)
	a = m.M
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(U+88))) = p
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
	goto b
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	do = base.B2i32(aU == -1)
	if aU == -1 {
		goto ac
	}
	aV = D
ad:
	aW = do
	W = aV
	goto Z
ac:
	aV = 10
	goto ad
q:
	dt = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a0 = dt + 16
	if aW == 0 {
		goto ae
	}
	X = l1 + 36
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = a1
	a2 = a0 + a1
	du = -2
	*(*uint8)(unsafe.Add(a, uint32(a2)+8)) = uint8(du)
	*(*int64)(unsafe.Add(a, uint32(a2))) = -72340172838076674
	dv = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dv + 9
ae:
	dw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d+63))))
	*(*uint8)(unsafe.Add(a, uint32(a0+dw))) = uint8(dx)
	a3 = l1 + 36
	dy = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = dy + D
	Y = D
	goto r
aa:
	dr = base.I32_div_s(aY, int32(2))
	aZ = dr * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aZ
	ds = Fn817(m, l1+32, aZ)
	a = m.M
	if 0 <= ds {
		goto q
	}
	Y = -1
	goto r
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	dA = base.B2i32(a6 == -1)
	if a6 == -1 {
		goto af
	}
	a7 = 1
ag:
	aa = a7
	a8 = dA
	goto W
af:
	a7 = 10
	goto ag
p:
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	be = dG + 16
	if a8 == 0 {
		bh = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = E
	bf = be + E
	dH = -2
	*(*uint8)(unsafe.Add(a, uint32(bf)+8)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(bf))) = -72340172838076674
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = dI + 9
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	bh = bg
ah:
	dJ = 40
	*(*uint8)(unsafe.Add(a, uint32(be+bh))) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dK + 1
	dL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bi = 0
	dM = Fn6265(m, l0, l1, dL, bi)
	a = m.M
	if dM < bi {
		h = o
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+20)))
	dO = Fn6265(m, l0, l1, dN, 0)
	a = m.M
	if -1 < dO {
		goto ai
	}
	bj = 16
	dP = *(*int32)(unsafe.Add(a, uint32(b+bj)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dP
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l3
	bk = d + 32
	bl = 0
	dQ = m.G0
	ad = dQ - bj
	m.G0 = ad
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = dR + 88
	q = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	if q == bl {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bk
	w = Fn3324(m, 16960675, bk)
	a = m.M
	if w == 0 {
		goto s
	}
	dS = Fn1241(m, q, w)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto t
	}
	Fn2323(m, w)
	a = m.M
t:
	if dS < 0 {
		goto s
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = dU + 88
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = q
	if F == dT {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto c
	}
	Fn2323(m, F)
	a = m.M
c:
	m.G0 = ad + 16
	h = o
	goto f
X:
	dE = base.I32_div_s(a9, int32(2))
	ba = dE * 3
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	bb = Fn816(m, i, ba)
	a = m.M
	if -1 < bb {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd
	if bd != 0 {
		goto i
	}
	Fn2323(m, ac)
	a = m.M
i:
	if bb < 0 {
		h = o
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	E = dF
	goto p
ai:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		goto u
	}
	Fn2323(m, b)
	a = m.M
u:
	bA = 999
	f = o
aj:
	bB = 4
	dW = *(*int32)(unsafe.Add(a, uint32(f+bB)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+87))))
	if dX&bB == 0 {
		goto ak
	}
	bC = 4
	dY = *(*int32)(unsafe.Add(a, uint32(f+bC)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+87))))
	if dZ&bC != 0 {
		goto al
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	bD = -1
am:
	if bD == 2 {
		goto an
	}
ak:
	d1 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, d1, 16820575)
	a = m.M
	s = f
	goto h
s:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = ae + 88
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(bs))) = q
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if dV == 0 {
		goto ao
	}
	af = ae + 88
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bt
	Fn1187(m, k, q)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	if G == bt {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto c
	}
	Fn2323(m, G)
	a = m.M
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(ae+88))) = q
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
	goto c
v:
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ef != 0 {
		goto ap
	}
	ak = 1
	b2 = 0
aq:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = al + ak
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if b3 <= eh {
		J = al
		goto w
	}
	if al < ak^1073741823 {
		goto ar
	}
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = Fn1228(m, ei)
	a = m.M
	goto g
as:
	bX = 0
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, uint32(ed+88)))
	if bY == bX {
		bZ = bX
		goto at
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	bZ = ee
at:
	if bZ != 0 {
		goto g
	}
	goto v
an:
	d2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bE = 0
	d3 = Fn6265(m, l0, l1, d2, bE)
	a = m.M
	if d3 < bE {
		s = f
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	d5 = Fn6265(m, l0, l1, d4, 0)
	a = m.M
	if -1 < d5 {
		goto au
	}
	bF = 16
	d6 = *(*int32)(unsafe.Add(a, uint32(f+bF)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d6
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l3
	bG = d + 48
	bH = 0
	d7 = m.G0
	ag = d7 - bF
	m.G0 = ag
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = d8 + 88
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	if r == bH {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bG
	x = Fn3324(m, 16960675, bG)
	a = m.M
	if x == 0 {
		goto x
	}
	d9 = Fn1241(m, r, x)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto y
	}
	Fn2323(m, x)
	a = m.M
y:
	if d9 < 0 {
		goto x
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = eb + 88
	H = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = r
	if H == ea {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	Fn2323(m, H)
	a = m.M
d:
	m.G0 = ag + 16
	s = f
	goto h
al:
	d0 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bD = d0
	goto am
au:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto z
	}
	Fn2323(m, f)
	a = m.M
z:
	aj = bA + -1
	if aj == 0 {
		goto v
	}
	bW = Fn592(m, l2)
	a = m.M
	if bW != 0 {
		bA = aj
		f = bW
		goto aj
	}
	goto as
x:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = ah + 88
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(bO))) = r
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ec == 0 {
		goto av
	}
	ai = ah + 88
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bP
	Fn1187(m, l, r)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = l
	if I == bP {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto d
	}
	Fn2323(m, I)
	a = m.M
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(ah+88))) = r
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
	goto d
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	eg = base.B2i32(b0 == -1)
	if b0 == -1 {
		goto aw
	}
	b1 = 1
ax:
	ak = b1
	b2 = eg
	goto aq
aw:
	b1 = 10
	goto ax
w:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = em + 16
	if b2 == 0 {
		cb = J
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J
	b9 = b8 + J
	en = -2
	*(*uint8)(unsafe.Add(a, uint32(b9)+8)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(b9))) = -72340172838076674
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	ca = eo + 9
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	cb = ca
ay:
	ep = 117
	*(*uint8)(unsafe.Add(a, uint32(b8+cb))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eq + 1
	cc = 0
	if aj == cc {
		goto F
	}
	c = cc
	goto a
ar:
	ek = base.I32_div_s(b3, int32(2))
	b4 = ek * 3
	*(*int32)(unsafe.Add(a, uint32(z))) = b4
	b5 = Fn816(m, i, b4)
	a = m.M
	if -1 < b5 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto j
	}
	Fn2323(m, am)
	a = m.M
j:
	if b5 < 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	J = el
	goto w
N:
	an = -1
	cg = cf + an
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		c = an
		goto a
	}
	Fn2323(m, s)
	a = m.M
	c = an
	goto a
az:
	aw = -1
	cX = cE + aw
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		c = aw
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = aw
	goto a
l:
	av = 0
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(eU+88)))
	if cU == av {
		cV = av
		goto aA
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = eV
aA:
	if cV != 0 {
		goto aB
	}
	cW = av
aC:
	c = cW
	goto a
M:
	ex = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cp = 0
	ey = Fn6265(m, l0, l1, ex, cp)
	a = m.M
	if ey < cp {
		goto aD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eA = Fn6265(m, l0, l1, ez, 0)
	a = m.M
	if -1 < eA {
		goto aE
	}
	cq = 16
	eB = *(*int32)(unsafe.Add(a, uint32(e+cq)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	cr = 0
	eC = m.G0
	ap = eC - cq
	m.G0 = ap
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = eD + 88
	u = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr
	if u == cr {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = d
	y = Fn3324(m, 16960675, d)
	a = m.M
	if y == 0 {
		goto A
	}
	eE = Fn1241(m, u, y)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto B
	}
	Fn2323(m, y)
	a = m.M
B:
	if eE < 0 {
		goto A
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = eG + 88
	L = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = u
	if L == eF {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto e
	}
	Fn2323(m, L)
	a = m.M
e:
	m.G0 = ap + 16
aD:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if cE <= 1073741823 {
		goto az
	}
	c = -1
	goto a
K:
	ev = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cm = ev
	goto L
aE:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto C
	}
	Fn2323(m, e)
	a = m.M
C:
	eI = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if eI != 0 {
		goto aF
	}
	cJ = 0
	as = 1
aG:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	cK = at + as
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cK <= eK {
		O = at
		goto D
	}
	if at < as^1073741823 {
		goto aH
	}
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = Fn1228(m, eL)
	a = m.M
	c = -1
	goto a
A:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = aq + 88
	n = *(*int32)(unsafe.Add(a, uint32(cy)))
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(cy))) = u
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if eH == 0 {
		goto aI
	}
	ar = aq + 88
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = cz
	Fn1187(m, n, u)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = n
	if N == cz {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cB
	if cB != 0 {
		goto e
	}
	Fn2323(m, N)
	a = m.M
	goto e
aI:
	*(*int32)(unsafe.Add(a, uint32(aq+88))) = u
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
	goto e
aF:
	cH = *(*int32)(unsafe.Add(a, uint32(cj)))
	eJ = base.B2i32(cH == -1)
	if cH == -1 {
		goto aJ
	}
	cI = 1
aK:
	cJ = eJ
	as = cI
	goto aG
aJ:
	cI = 10
	goto aK
D:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	cP = eP + 16
	if cJ == 0 {
		cS = O
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = O
	cQ = cP + O
	eQ = -2
	*(*uint8)(unsafe.Add(a, uint32(cQ)+8)) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint32(cQ))) = -72340172838076674
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	cR = eR + 9
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	cS = cR
aL:
	eS = 115
	*(*uint8)(unsafe.Add(a, uint32(cP+cS))) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = eT + 1
	cT = Fn592(m, l2)
	a = m.M
	if cT != 0 {
		e = cT
		goto I
	}
	goto l
aH:
	eN = base.I32_div_s(cK, int32(2))
	cL = eN * 3
	*(*int32)(unsafe.Add(a, uint32(ci))) = cL
	cM = Fn816(m, K, cL)
	a = m.M
	if -1 < cM {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cO
	if cO != 0 {
		goto k
	}
	Fn2323(m, au)
	a = m.M
k:
	if !(0 <= cM) {
		c = -1
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(t)))
	O = eO
	goto D
aB:
	cW = -1
	goto aC
}
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b2, b, c, N, O, am, d, w, x, f, b3, b4, b5, b6, b7, b8 int32
	var y, an, b9, ca, ao, g, ap, cb, P, cc, aq, n, r, cd, ar, as int32
	var ce, cf, at, z, au, av, Q, aw, h, cg, R, ax, A, ay, az, aA int32
	var aB, ch, aC, aD, aE, aF, aG, aH, ci, S, cj, aI, o, s, ck, aJ int32
	var aK, cl, cm, aL, B, aM, aN, T, aO, i, cn, U, aP, C, aQ, aR int32
	var aS, aT, co, aU, cp, aV, V, aW, W, aX, cq, cr, cs, ct, aY, aZ int32
	var X, a0, a1, cu, D, cv, a2, a3, cw, a4, cx, a5, a6, cy, a7, cz int32
	var cA, a8, cB, a9, Y, ba, Z, bb, cC, cD, cE, cF, bc, bd, aa, be int32
	var bf, cG, E, cH, bg, bh, cI, cJ, bi, bj, cK, cL, t, F, cM, cN int32
	var cO, cP, cQ, cR, cS, G, bk, cT, cU, bl, j, bm, bn, cV, ab, cW int32
	var bo, p, u, cX, bp, bq, cY, cZ, br, H, bs, bt, ac, bu, k, c0 int32
	var ad, bv, I, bw, bx, by, bz, c1, bA, bB, bC, bD, c2, ae, c3, bE int32
	var q, v, c4, bF, bG, c5, c6, bH, J, bI, bJ, af, bK, l, c7, ag int32
	var bL, K, bM, bN, bO, bP, ah, ai, c8, bQ, c9, bR, aj, bS, ak, bT int32
	var da, db, dc, dd, bU, bV, al, bW, bX, de, L, df, bY, bZ, dg, dh int32
	var b0, b1, di, dj, dk, dl, dm, dn, e int32
	_, _, _, _ = cs, cE, dc, dn
	b2 = m.G0
	b = b2 - 64
	m.G0 = b
	c = l1 + 32
	N = l2 + 8
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	am = l1 + 52
	d = l1 + 36
	w = l1 + 40
	x = l1 + 56
	f = 0
B:
	if O-f != 1 {
		goto C
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+87))))
	if b4&2 != 0 {
		goto D
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, b6, 16785342)
	a = m.M
	g = b5
j:
	if g != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	ap = 0
	cb = m.G0
	P = cb - 16
	m.G0 = P
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cc + 88
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if n == ap {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	r = Fn3324(m, 16915751, b)
	a = m.M
	if r == 0 {
		goto k
	}
	cd = Fn1241(m, n, r)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto l
	}
	Fn2323(m, r)
	a = m.M
l:
	if cd < 0 {
		goto k
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cf + 88
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = n
	if z == ce {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto a
	}
	Fn2323(m, z)
	a = m.M
a:
	m.G0 = P + 16
	e = -1
e:
	m.G0 = b + 64
	return e
f:
	e = 0
	goto e
C:
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if cA != 0 {
		goto F
	}
	Y = 1
	ba = 0
G:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = Z + Y
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bb <= cC {
		E = Z
		goto m
	}
	if Z < Y^1073741823 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = Fn1228(m, cD)
	a = m.M
	e = -1
	goto e
E:
	ch = Fn6265(m, l0, l1, g, 0)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto n
	}
	Fn2323(m, g)
	a = m.M
n:
	aE = -1
	if aE < ch {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aF = 16
	aG = b + aF
	aH = 0
	ci = m.G0
	S = ci - aF
	m.G0 = S
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = cj + 88
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if o == aH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aG
	s = Fn3324(m, 16915751, aG)
	a = m.M
	if s == 0 {
		goto o
	}
	ck = Fn1241(m, o, s)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto p
	}
	Fn2323(m, s)
	a = m.M
p:
	if ck < 0 {
		goto o
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = cm + 88
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = o
	if B == cl {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto b
	}
	Fn2323(m, B)
	a = m.M
b:
	m.G0 = S + 16
	e = aE
	goto e
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if uint32(b7) <= uint32(f) {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	y = *(*int32)(unsafe.Add(a, uint32(b8+f<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		ao = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
	g = y
	goto j
q:
	g = ao
	goto j
J:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4462(m, ca, 19697728)
	a = m.M
	ao = b9
	goto q
k:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Q + 88
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(aw))) = n
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if cg == 0 {
		goto K
	}
	R = Q + 88
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = ax
	Fn1187(m, h, n)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	if A == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		goto a
	}
	Fn2323(m, A)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(Q+88))) = n
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto a
I:
	co = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if co != 0 {
		goto L
	}
	V = 1
	aW = 0
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aX = W + V
	cq = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aX <= cq {
		D = W
		goto r
	}
	if W < V^1073741823 {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = Fn1228(m, cr)
	a = m.M
	e = -1
	goto e
o:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = T + 88
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(aO))) = o
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if cn == 0 {
		goto O
	}
	U = T + 88
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
	Fn1187(m, i, o)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	if C == aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto b
	}
	Fn2323(m, C)
	a = m.M
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(T+88))) = o
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
	goto b
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	cp = base.B2i32(aU == -1)
	if aU == -1 {
		goto P
	}
	aV = 1
Q:
	V = aV
	aW = cp
	goto M
P:
	aV = 10
	goto Q
r:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cv + 16
	if aW == 0 {
		a6 = D
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = D
	a3 = a2 + D
	cw = -2
	*(*uint8)(unsafe.Add(a, uint32(a3)+8)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(a3))) = -72340172838076674
	a4 = l1 + 36
	cx = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cx + 9
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	a6 = a5
R:
	cy = 97
	*(*uint8)(unsafe.Add(a, uint32(a2+a6))) = uint8(cy)
	a7 = l1 + 36
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cz + 1
	goto f
N:
	ct = base.I32_div_s(aX, int32(2))
	aY = ct * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aY
	aZ = Fn816(m, c, aY)
	a = m.M
	if -1 < aZ {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a1
	if a1 != 0 {
		goto g
	}
	Fn2323(m, X)
	a = m.M
g:
	if !(0 <= aZ) {
		e = -1
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	D = cu
	goto r
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	cB = base.B2i32(a8 == -1)
	if a8 == -1 {
		goto S
	}
	a9 = 1
T:
	Y = a9
	ba = cB
	goto G
S:
	a9 = 10
	goto T
m:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = cH + 16
	if ba == 0 {
		bj = E
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	bh = bg + E
	cI = -2
	*(*uint8)(unsafe.Add(a, uint32(bh)+8)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(bh))) = -72340172838076674
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = cJ + 9
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	bj = bi
U:
	cK = 40
	*(*uint8)(unsafe.Add(a, uint32(bg+bj))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cL + 1
	t = 0
V:
	F = f + t
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if cM <= F {
		goto W
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if cO&2 != 0 {
		goto X
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, cQ, 16785342)
	a = m.M
	j = cP
s:
	if j != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + t
	bm = b + 32
	bn = 0
	cV = m.G0
	ab = cV - 16
	m.G0 = ab
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = cW + 88
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	if p == bn {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bm
	u = Fn3324(m, 16915751, bm)
	a = m.M
	if u == 0 {
		goto t
	}
	cX = Fn1241(m, p, u)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto u
	}
	Fn2323(m, u)
	a = m.M
u:
	if cX < 0 {
		goto t
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	br = cZ + 88
	H = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = p
	if H == cY {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto c
	}
	Fn2323(m, H)
	a = m.M
c:
	m.G0 = ab + 16
	e = -1
	goto e
H:
	cF = base.I32_div_s(bb, int32(2))
	bc = cF * 3
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	bd = Fn816(m, c, bc)
	a = m.M
	if -1 < bd {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf
	if bf != 0 {
		goto h
	}
	Fn2323(m, aa)
	a = m.M
h:
	if !(0 <= bd) {
		e = -1
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	E = cG
	goto m
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c8 != 0 {
		goto Z
	}
	aj = 1
	bS = 0
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = ak + aj
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if bT <= da {
		L = ak
		goto w
	}
	if ak < aj^1073741823 {
		goto ab
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = Fn1228(m, db)
	a = m.M
	e = -1
	goto e
ac:
	ai = f + ah
	goto v
ad:
	ah = t + 1
	if ah != 1000 {
		t = ah
		goto V
	}
	goto ac
W:
	ai = F
	goto v
Y:
	c1 = Fn6265(m, l0, l1, j, 0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto x
	}
	Fn2323(m, j)
	a = m.M
x:
	if -1 < c1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + t
	bC = b + 48
	bD = 0
	c2 = m.G0
	ae = c2 - 16
	m.G0 = ae
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = c3 + 88
	q = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	if q == bD {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bC
	v = Fn3324(m, 16915751, bC)
	a = m.M
	if v == 0 {
		goto y
	}
	c4 = Fn1241(m, q, v)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto z
	}
	Fn2323(m, v)
	a = m.M
z:
	if c4 < 0 {
		goto y
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = c6 + 88
	J = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = q
	if J == c5 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto d
	}
	Fn2323(m, J)
	a = m.M
d:
	m.G0 = ae + 16
	e = -1
	goto e
X:
	cR = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if uint32(cR) <= uint32(F) {
		goto ae
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	G = *(*int32)(unsafe.Add(a, uint32(cS+F<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		bl = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	j = G
	goto s
A:
	j = bl
	goto s
ae:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4462(m, cU, 19697728)
	a = m.M
	bl = cT
	goto A
t:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = ac + 88
	k = *(*int32)(unsafe.Add(a, uint32(bu)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(bu))) = p
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if c0 == 0 {
		goto af
	}
	ad = ac + 88
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv
	Fn1187(m, k, p)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	if I == bv {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto c
	}
	Fn2323(m, I)
	a = m.M
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(ac+88))) = p
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
	goto c
y:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = af + 88
	l = *(*int32)(unsafe.Add(a, uint32(bK)))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(bK))) = q
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if c7 == 0 {
		goto ag
	}
	ag = af + 88
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bL
	Fn1187(m, l, q)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	if K == bL {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto d
	}
	Fn2323(m, K)
	a = m.M
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(af+88))) = q
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
	goto d
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = base.B2i32(bQ == -1)
	if bQ == -1 {
		goto ah
	}
	bR = 1
ai:
	aj = bR
	bS = c9
	goto aa
ah:
	bR = 10
	goto ai
w:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = df + 16
	if bS == 0 {
		b1 = L
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	bZ = bY + L
	dg = -2
	*(*uint8)(unsafe.Add(a, uint32(bZ)+8)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(bZ))) = -72340172838076674
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = dh + 9
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	b1 = b0
aj:
	di = 101
	*(*uint8)(unsafe.Add(a, uint32(bY+b1))) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if dk == O {
		goto ak
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[22]))
	dn = Fn4454(m, dm, 16857018, dl)
	a = m.M
	e = -1
	goto e
ab:
	dd = base.I32_div_s(bT, int32(2))
	bU = dd * 3
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	bV = Fn816(m, c, bU)
	a = m.M
	if -1 < bV {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bX
	if bX != 0 {
		goto i
	}
	Fn2323(m, al)
	a = m.M
i:
	if !(0 <= bV) {
		e = -1
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	L = de
	goto w
ak:
	if ai < O {
		f = ai
		goto B
	}
	goto f
	goto f
}
func Fn6289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, cE, cF, f, as, d, y, z, k, e, at, cG, au, cH, av int32
	var A, aw, cI, ax, cJ, ay, cK, az, aA, aB, cL, Q, cM, aC, l, s int32
	var cN, aD, aE, cO, cP, aF, B, aG, aH, R, aI, g, cQ, S, aJ, C int32
	var aK, aL, aM, aN, D, cR, aO, cS, aP, aQ, T, aR, aS, cT, cU, cV int32
	var aT, cW, cX, aU, U, aV, aW, cY, cZ, c0, c1, aX, c2, V, W, aY int32
	var aZ, c3, a0, c4, a1, X, a2, Y, a3, c5, c6, c7, c8, a4, a5, Z int32
	var a6, a7, c9, E, da, a8, a9, db, dc, ba, bb, dd, de, df, bc, bd int32
	var dg, aa, dh, be, n, t, di, bf, bg, dj, dk, bh, F, bi, bj, ab int32
	var bk, h, dl, ac, bl, G, bm, bn, bo, bp, bq, br, u, o, dm, bs int32
	var bt, dn, ad, do, bu, p, v, dp, bv, bw, dq, dr, bx, H, by, bz int32
	var ae, bA, i, ds, af, bB, I, bC, bD, bE, bF, bG, bH, dt, bI, bJ int32
	var bK, du, bL, dv, bM, bN, dw, bO, dx, bP, ag, bQ, ah, bR, dy, dz int32
	var dA, dB, bS, bT, ai, bU, bV, dC, J, dD, bW, bX, dE, dF, bY, bZ int32
	var dG, dH, b0, b1, K, b2, aj, b3, b4, L, q, b5, b6, ak, w, dI int32
	var b7, b8, b9, dJ, al, dK, ca, r, x, dL, cb, cc, dM, dN, cd, N int32
	var ce, cf, am, cg, j, dO, an, ch, O, ci, cj, ck, cl, dP, cm, dQ int32
	var cn, co, ao, ap, cp, dR, dS, dT, dU, cq, cr, aq, cs, ct, dV, P int32
	var dW, cu, cv, dX, dY, cw, cx, dZ, d0, cy, cz, ar, d1, cA, d2, cB int32
	var cC, c int32
	_, _, _, _ = cU, c7, dA, dT
	cD = m.G0
	b = cD - 64
	m.G0 = b
	cE = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if cF == 0 {
		goto E
	}
	f = l1 + 32
	as = l1 + 52
	d = l1 + 36
	y = l1 + 40
	z = l1 + 56
	k = 0
F:
	e = Fn592(m, l2)
	a = m.M
	if e != 0 {
		goto G
	}
	at = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(cG+88)))
	if au == at {
		av = at
		goto H
	}
	cH = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = cH
H:
	if av != 0 {
		goto g
	}
	c = 0
a:
	m.G0 = b + 64
	return c
E:
	b4 = Fn592(m, l2)
	a = m.M
	if b4 == 0 {
		goto k
	}
	L = l1 + 32
	q = l1 + 36
	b5 = l1 + 40
	b6 = l1 + 56
	ak = 0
	w = b4
I:
	dI = Fn6265(m, l0, l1, w, 0)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b8
	if b8 != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	if -1 < dI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	b9 = 0
	dJ = m.G0
	al = dJ - 16
	m.G0 = al
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = dK + 88
	r = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	if r == b9 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b
	x = Fn3324(m, 16915751, b)
	a = m.M
	if x == 0 {
		goto m
	}
	dL = Fn1241(m, r, x)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto n
	}
	Fn2323(m, x)
	a = m.M
n:
	if dL < 0 {
		goto m
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = dN + 88
	N = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = r
	if N == dM {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto b
	}
	Fn2323(m, N)
	a = m.M
b:
	m.G0 = al + 16
	c = -1
	goto a
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b2 <= 1073741823 {
		goto K
	}
	c = -1
	goto a
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	if A != 0 {
		K = A
		goto o
	}
	c = -1
	goto a
g:
	c = -1
	goto a
L:
	c = 0
	goto a
G:
	A = Fn592(m, l2)
	a = m.M
	if A != 0 {
		goto M
	}
	aw = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(cI+88)))
	if ax == aw {
		ay = aw
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = cJ
N:
	if ay != 0 {
		goto f
	}
	cK = Fn6265(m, l0, l1, e, 0)
	a = m.M
	if -1 < cK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	az = 16
	aA = b + az
	aB = 0
	cL = m.G0
	Q = cL - az
	m.G0 = Q
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cM + 88
	l = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if l == aB {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aA
	s = Fn3324(m, 16915751, aA)
	a = m.M
	if s == 0 {
		goto q
	}
	cN = Fn1241(m, l, s)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	Fn2323(m, s)
	a = m.M
r:
	if cN < 0 {
		goto q
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = cP + 88
	B = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	if B == cO {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto c
	}
	Fn2323(m, B)
	a = m.M
c:
	m.G0 = Q + 16
	goto f
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c3 != 0 {
		goto P
	}
	X = 1
	a2 = 0
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = Y + X
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a3 <= c5 {
		E = Y
		goto s
	}
	if Y < X^1073741823 {
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = Fn1228(m, c6)
	a = m.M
	goto f
O:
	D = 1
	cR = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if cR != 0 {
		goto S
	}
	aQ = 0
	T = D
T:
	aR = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aS = aR + T
	cT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aS <= cT {
		goto t
	}
	if aR < 1073741823-T {
		goto U
	}
	cU = Fn4493(m)
	a = m.M
	V = -1
u:
	if V < 0 {
		goto f
	}
	W = 0
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		c = W
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		c = W
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = W
	goto a
q:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = R + 88
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(aI))) = l
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cQ == 0 {
		goto V
	}
	S = R + 88
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	Fn1187(m, g, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	if C == aJ {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto c
	}
	Fn2323(m, C)
	a = m.M
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(R+88))) = l
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	cS = base.B2i32(aO == -1)
	if aO == -1 {
		goto W
	}
	aP = D
X:
	aQ = cS
	T = aP
	goto T
W:
	aP = 10
	goto X
t:
	cX = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aU = cX + 16
	if aQ == 0 {
		goto Y
	}
	U = l1 + 36
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aV
	aW = aU + aV
	cY = -2
	*(*uint8)(unsafe.Add(a, uint32(aW)+8)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(aW))) = -72340172838076674
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 9
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+63))))
	*(*uint8)(unsafe.Add(a, uint32(aU+c0))) = uint8(c1)
	aX = l1 + 36
	c2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c2 + D
	V = D
	goto u
U:
	cV = base.I32_div_s(aS, int32(2))
	aT = cV * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aT
	cW = Fn817(m, l1+32, aT)
	a = m.M
	if 0 <= cW {
		goto t
	}
	V = -1
	goto u
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = base.B2i32(a0 == -1)
	if a0 == -1 {
		goto Z
	}
	a1 = 1
aa:
	X = a1
	a2 = c4
	goto Q
Z:
	a1 = 10
	goto aa
s:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = da + 16
	if a2 == 0 {
		bb = E
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	a9 = a8 + E
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(a9)+8)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(a9))) = -72340172838076674
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = dc + 9
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	bb = ba
ab:
	dd = 40
	*(*uint8)(unsafe.Add(a, uint32(a8+bb))) = uint8(dd)
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
	df = Fn6265(m, l0, l1, e, 0)
	a = m.M
	if -1 < df {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	bc = b + 32
	bd = 0
	dg = m.G0
	aa = dg - 16
	m.G0 = aa
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	be = dh + 88
	n = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	if n == bd {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bc
	t = Fn3324(m, 16915751, bc)
	a = m.M
	if t == 0 {
		goto v
	}
	di = Fn1241(m, n, t)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto w
	}
	Fn2323(m, t)
	a = m.M
w:
	if di < 0 {
		goto v
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = dk + 88
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = n
	if F == dj {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto d
	}
	Fn2323(m, F)
	a = m.M
d:
	m.G0 = aa + 16
	goto f
R:
	c8 = base.I32_div_s(a3, int32(2))
	a4 = c8 * 3
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	a5 = Fn816(m, f, a4)
	a = m.M
	if -1 < a5 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7
	if a7 != 0 {
		goto h
	}
	Fn2323(m, Z)
	a = m.M
h:
	if a5 < 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = c9
	goto s
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto x
	}
	Fn2323(m, e)
	a = m.M
x:
	u = -1
	o = A
ad:
	dm = Fn6265(m, l0, l1, o, 0)
	a = m.M
	if -1 < dm {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k - u
	bs = b + 48
	bt = 0
	dn = m.G0
	ad = dn - 16
	m.G0 = ad
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = do + 88
	p = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	if p == bt {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bs
	v = Fn3324(m, 16915751, bs)
	a = m.M
	if v == 0 {
		goto y
	}
	dp = Fn1241(m, p, v)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto z
	}
	Fn2323(m, v)
	a = m.M
z:
	if dp < 0 {
		goto y
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = dr + 88
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = p
	if H == dq {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto e
	}
	Fn2323(m, H)
	a = m.M
e:
	m.G0 = ad + 16
	K = o
	goto o
v:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = ab + 88
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(bk))) = n
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if dl == 0 {
		goto af
	}
	ac = ab + 88
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl
	Fn1187(m, h, n)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = h
	if G == bl {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto d
	}
	Fn2323(m, G)
	a = m.M
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(ab+88))) = n
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
	goto d
A:
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if dw != 0 {
		goto ag
	}
	ag = 1
	bQ = 0
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = ah + ag
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if bR <= dy {
		J = ah
		goto B
	}
	if ah < ag^1073741823 {
		goto ai
	}
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = Fn1228(m, dz)
	a = m.M
	goto g
aj:
	bK = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*int32)(unsafe.Add(a, uint32(du+88)))
	if bL == bK {
		bM = bK
		goto ak
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = dv
ak:
	if bM != 0 {
		goto g
	}
	bN = k - bI
	goto A
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		goto C
	}
	Fn2323(m, o)
	a = m.M
C:
	dt = base.B2i32(u == -999)
	if dt == 0 {
		goto al
	}
	bN = k + 1000
	goto A
y:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = ae + 88
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(bA))) = p
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ds == 0 {
		goto am
	}
	af = ae + 88
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bB
	Fn1187(m, i, p)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	if I == bB {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto e
	}
	Fn2323(m, I)
	a = m.M
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(ae+88))) = p
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
	goto e
al:
	bI = u + -1
	bJ = Fn592(m, l2)
	a = m.M
	if bJ != 0 {
		u = bI
		o = bJ
		goto ad
	}
	goto aj
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	dx = base.B2i32(bO == -1)
	if bO == -1 {
		goto an
	}
	bP = 1
ao:
	ag = bP
	bQ = dx
	goto ah
an:
	bP = 10
	goto ao
B:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = dD + 16
	if bQ == 0 {
		bZ = J
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	bX = bW + J
	dE = -2
	*(*uint8)(unsafe.Add(a, uint32(bX)+8)) = uint8(dE)
	*(*int64)(unsafe.Add(a, uint32(bX))) = -72340172838076674
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = dF + 9
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	bZ = bY
ap:
	dG = 101
	*(*uint8)(unsafe.Add(a, uint32(bW+bZ))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
	if u == -999 {
		k = bN
		goto F
	}
	goto L
ai:
	dB = base.I32_div_s(bR, int32(2))
	bS = dB * 3
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	bT = Fn816(m, f, bS)
	a = m.M
	if -1 < bT {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bV
	if bV != 0 {
		goto i
	}
	Fn2323(m, ai)
	a = m.M
i:
	if bT < 0 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	J = dC
	goto B
K:
	aj = -1
	b3 = b2 + aj
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		c = aj
		goto a
	}
	Fn2323(m, K)
	a = m.M
	c = aj
	goto a
k:
	ar = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = *(*int32)(unsafe.Add(a, uint32(d1+88)))
	if cA == ar {
		cB = ar
		goto aq
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cA+4)))
	cB = d2
aq:
	if cB != 0 {
		goto ar
	}
	cC = ar
as:
	c = cC
	goto a
J:
	dP = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if dP != 0 {
		goto at
	}
	co = 0
	ao = 1
au:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = ap + ao
	dR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if cp <= dR {
		P = ap
		goto D
	}
	if ap < ao^1073741823 {
		goto av
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = Fn1228(m, dS)
	a = m.M
	c = -1
	goto a
m:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = am + 88
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(cg))) = r
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dO == 0 {
		goto aw
	}
	an = am + 88
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = ch
	Fn1187(m, j, r)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	if O == ch {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto b
	}
	Fn2323(m, O)
	a = m.M
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(am+88))) = r
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
	goto b
at:
	cm = *(*int32)(unsafe.Add(a, uint32(b6)))
	dQ = base.B2i32(cm == -1)
	if cm == -1 {
		goto ax
	}
	cn = 1
ay:
	co = dQ
	ao = cn
	goto au
ax:
	cn = 10
	goto ay
D:
	dW = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = dW + 16
	if co == 0 {
		cx = P
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = P
	cv = cu + P
	dX = -2
	*(*uint8)(unsafe.Add(a, uint32(cv)+8)) = uint8(dX)
	*(*int64)(unsafe.Add(a, uint32(cv))) = -72340172838076674
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	cw = dY + 9
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	cx = cw
az:
	dZ = 97
	*(*uint8)(unsafe.Add(a, uint32(cu+cx))) = uint8(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(q)))
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = d0 + cy
	cz = Fn592(m, l2)
	a = m.M
	if cz != 0 {
		ak = ak + cy
		w = cz
		goto I
	}
	goto k
av:
	dU = base.I32_div_s(cp, int32(2))
	cq = dU * 3
	*(*int32)(unsafe.Add(a, uint32(b5))) = cq
	cr = Fn816(m, L, cq)
	a = m.M
	if -1 < cr {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ct
	if ct != 0 {
		goto j
	}
	Fn2323(m, aq)
	a = m.M
j:
	if !(0 <= cr) {
		c = -1
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	P = dV
	goto D
ar:
	cC = -1
	goto as
}
