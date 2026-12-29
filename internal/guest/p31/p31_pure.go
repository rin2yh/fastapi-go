//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30"
	"math"
	"unsafe"
)

func Fn5202(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var jD, b, ec, ed, ee, ef, jE, U, aD, bN, eg, bO, eh, bP, H, ei int32
	var bQ, ej, aX, bR, ek, bS, ae, bT, el, em, bU, en, eo, aE, bV, ep int32
	var eq, er, aY, es, bW, et, bX, eu, ev, aF, ew, d, ex, I, aZ, bY int32
	var ey, ez, eA, eB, jF, bZ, a0, eC, eD, b0, eE, b1, af, eF, eG, eH int32
	var eI, eJ, eK, b2, b3, eL, eM, eN, eO, aG, eP, eQ, b4, eR, eS, eT int32
	var eU, V, eV, n, ag, eW, eX, jG, ah, b5, a1, J, a2, jH, jI, b6 int32
	var b7, eY, eZ, aH, e0, aI, e1, b8, ai, a3, a4, a5, s, e2, a6, e3 int32
	var e4, e, b9, aJ, f, aj, ca, W, e5, e6, aK, e7, cb, a7, e8, e9 int32
	var fa, a8, fb, fc, cc, cd, fd, a9, fe, ff, fg, fh, ce, cf, fi, fj int32
	var aL, o, cg, fk, jJ, ch, fl, jK, ci, fm, jL, cj, fn, jM, ck, fo int32
	var jN, cl, fp, jO, cm, fq, jP, cn, fr, jQ, co, fs, jR, ft, cp, fu int32
	var jS, fv, fw, jT, cq, fx, jU, cr, fy, jV, cs, fz, jW, ct, fA, jX int32
	var cu, fB, jY, cv, fC, jZ, j0, p, K, fD, fE, fF, fG, cw, fH, ba int32
	var bb, j1, j2, j3, j4, cx, cy, fI, fJ, fK, cz, fL, j5, fM, fN, aM int32
	var X, fO, fP, cA, fQ, j6, fR, fS, fT, fU, cB, cC, fV, bc, bd, j7 int32
	var j8, j9, fW, ka, fX, fY, q, fZ, be, bf, ak, kb, f0, f1, f2, al int32
	var f3, cD, f4, f5, f6, f7, f8, am, bg, bh, bi, bj, bk, f9, cE, kc int32
	var ga, cF, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, bl, gn int32
	var gp, gq, gr, gs, an, gt, bm, ao, t, gu, gv, gw, gx, cG, kd, cH int32
	var gy, gz, cI, cJ, gA, gB, gC, cK, ke, cL, gD, h, gE, kf, aN, gF int32
	var gG, gH, gI, aO, gJ, gK, gL, Y, kg, bn, gM, cM, kh, gN, cN, gO int32
	var gP, gQ, gR, gS, gT, bo, gU, D, gV, ki, gW, aP, kj, aQ, cO, kk int32
	var cP, gX, cQ, r, gY, kl, cR, gZ, km, kn, g0, ko, kp, kq, kr, aR int32
	var g1, g2, ks, cS, g3, g4, cT, g5, g6, kt, ku, g7, u, g8, kv, kw int32
	var aS, cU, kx, cV, g9, cW, ap, ha, aT, hb, ky, hc, cX, kz, cY, cZ int32
	var L, kA, hd, he, kB, hf, kC, bp, hg, bq, hh, hi, kD, hj, kE, aq int32
	var c0, kF, hk, br, c1, hl, c2, c3, c4, hm, bs, hn, ho, k, hp, c5 int32
	var kG, hq, c6, kH, c7, N, c8, kI, hr, hs, kJ, ht, kK, c9, hu, da int32
	var db, hv, hw, l, hx, hy, j, c, hz, Z, hA, dc, hB, hC, hD, bt int32
	var hE, hF, hG, hH, hI, ar, hJ, hK, hL, kL, hM, dd, kM, hN, hO, de int32
	var kN, hP, df, hQ, v, hR, hS, bu, kO, x, hT, dg, hU, hV, bv, hW int32
	var hX, hY, hZ, h0, bw, kP, dh, bx, E, kQ, di, as, kR, dj, at, kS int32
	var dk, au, kT, dl, dm, h1, aa, h2, kU, h3, h4, kV, by, dn, do, h5 int32
	var kW, h6, dp, dq, h7, h8, bz, kX, dr, bA, F, kY, ds, av, kZ, dt int32
	var aw, k0, du, ax, k1, dv, dw, h9, ab, ia, k2, ib, ic, k3, bB, dx int32
	var dy, id, k4, ie, dz, dA, k5, k6, k7, dB, ig, k8, k9, ih, aU, ii int32
	var ij, ik, il, im, dC, in, la, io, lb, ip, lc, iq, ld, ir, le, is int32
	var lf, it, lg, iu, lh, dD, bC, dE, dF, dG, dH, ay, az, dI, dJ, iv int32
	var i, g, li, dK, iw, ix, dL, y, z, A, B, C, iy, iz, iA, iB int32
	var iC, iD, aV, bD, bE, bF, bG, bH, bI, aW, iE, dM, iF, iG, iH, iI int32
	var iJ, dN, dO, dP, dQ, dR, dS, dT, O, aA, P, Q, R, S, iK, lj int32
	var iL, lk, iM, ll, iN, lm, iO, ln, iP, lo, iQ, lp, iR, lq, iS, lr int32
	var iT, ls, ac int32
	var iU, iV, dU, lt, dV, T, iW, lu, lv, lw, lx, aB, ly, iX, dW, dX float64
	var lz, dY, dZ, lA, lB, iY, lC, iZ, d0, d1, lD, d2, bJ, lE, i0, lF float64
	var i1, i2, i3, lG, i4, i5, i6, i7, i8, i9, ja, lH, jb, jc, jd, je float64
	var bK, bL, jf, d3, jg, d4, jh, w, G, lI, ji, d5, jj, jk, jl, d6 float64
	var d7, lJ, jm, d8, d9, jn, jo, jp, ea, eb, bM, jq, aC, ad float64
	var jr, js, jt, ju, jv, jw, lK, jx, jy, jz, jA, jB, jC int64
	_, _, _, _, _, _, _, _, _, _ = kf, kF, kQ, kR, kS, kT, kY, kZ, k0, k1
	jD = m.G0
	b = jD - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ec = 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ed + -43 {
	case 0:
		ee = ec
		goto w
	default:
		U = ec
		aD = l0
		bN = ed
	case 2:
		goto ad
	}
ae:
	if bN&255 != 48 {
		bP = bN
		H = aD
		goto af
	}
	eg = aD
ag:
	bO = eg + 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eh == 48 {
		eg = bO
		goto ag
	}
	bP = eh
	H = bO
af:
	if 9 < uint32((bP+-48)&255) {
		aX = H
		bR = bP
		goto ah
	}
	ei = H
ai:
	bQ = ei + 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if uint32((ej+-48)&255) < 10 {
		ei = bQ
		goto ai
	}
	aX = bQ
	bR = ej
ah:
	ek = base.B2i32(H != aD)
	bS = aX - H
	if bR&255 == 46 {
		goto aj
	}
	aF = aX
	ew = base.I32_extend8_s(bR)
	d = H
	ex = ek
	I = bS
	aZ = 0
ak:
	if ex != 0 {
		goto x
	}
	if I != 0 {
		goto x
	}
	iU = float64(0)
	if l1 == 0 {
		ac = b
		ad = iU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	ac = b
	ad = iU
e:
	m.G0 = ac + 48
	return ad
w:
	ef = l0 + 1
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	U = ee
	aD = ef
	bN = jE
	goto ae
ad:
	ee = 0
	goto w
aj:
	ae = aX + 1
	bT = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	el = 0
	if bS == el {
		goto al
	}
	bV = bT
	ep = H
	eq = ek
	er = el
	aY = ae
am:
	if 9 < uint32(bV+-48) {
		bX = aY
		eu = bV
		goto an
	}
	es = aY
ao:
	bW = es + 1
	et = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	if uint32(et+-48) < 10 {
		es = bW
		goto ao
	}
	bX = bW
	eu = et
an:
	ev = bX - aY
	aF = bX
	ew = eu
	d = ep
	ex = eq
	I = ev + bS
	aZ = ev + er
	goto ak
al:
	if bT != 48 {
		eo = bT
		aE = ae
		goto ap
	}
	em = ae
aq:
	bU = em + 1
	en = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	if en == 48 {
		em = bU
		goto aq
	}
	eo = en
	aE = bU
ap:
	bV = eo
	ep = aE
	eq = base.B2i32(H != aD) | base.B2i32(aE != ae)
	er = aE - ae
	aY = aE
	goto am
x:
	if 1000000000 < uint32(I) {
		goto ar
	}
	if uint32(aZ) < 1000000001 {
		goto as
	}
ar:
	iV = float64(0)
	if l1 == 0 {
		ac = b
		ad = iV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	ac = b
	ad = iV
	goto e
as:
	if ew&-33 != 69 {
		eS = aF
		eT = 0
		goto at
	}
	bY = 1
	ey = aF + bY
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	switch ez + -43 {
	case 0:
		eA = bY
		goto y
	default:
		bZ = ez
		a0 = ey
		eC = bY
	case 2:
		goto au
	}
av:
	if bZ&255 != 48 {
		b1 = bZ
		af = a0
		goto aw
	}
	eD = a0
ax:
	b0 = eD + 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if eE == 48 {
		eD = b0
		goto ax
	}
	b1 = eE
	af = b0
aw:
	if 9 < uint32((b1+-48)&255) {
		eO = 0
		aG = af
		goto ay
	}
	eF = 0
	eG = af
	eH = b1
az:
	eI = 255
	eJ = 10
	eK = -48
	b2 = eH&eI + eF*eJ + eK
	b3 = eG + 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32((eL+eK)&eI) < uint32(eJ) {
		eF = b2
		eG = b3
		eH = eL
		goto az
	}
	eM = 1100000000
	if uint32(b2) < uint32(eM) {
		goto aA
	}
	eN = eM
aB:
	eO = eN
	aG = b3
ay:
	if aG != af {
		goto aC
	}
	eP = aF
aD:
	if af != a0 {
		goto aE
	}
	eQ = eP
aF:
	if 9 < aG-af {
		goto aG
	}
	b4 = eO
aH:
	if eC != 0 {
		goto aI
	}
	eR = 0 - b4
aJ:
	eS = eQ
	eT = eR
at:
	if l1 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eS
aK:
	if I != 0 {
		goto aL
	}
	iW = float64(0)
	e2 = 0
aM:
	a6 = 0
	dN = a6
	dO = b
	dP = U
	dQ = a6
	dR = a6
	dS = a6
	bM = iW
	dT = e2
z:
	if dP != 0 {
		goto aN
	}
	jq = base.F64_neg(bM)
aO:
	O = dN
	aA = dO
	P = dQ
	Q = dR
	R = dS
	aC = jq
	S = dT
i:
	if S == 0 {
		goto A
	}
	iK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if iK < 8 {
		goto aP
	}
	Fn2365(m, S)
	a = m.M
A:
	if P == 0 {
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if iM < 8 {
		goto aQ
	}
	Fn2365(m, P)
	a = m.M
B:
	if Q == 0 {
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if iO < 8 {
		goto aR
	}
	Fn2365(m, Q)
	a = m.M
C:
	if O == 0 {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if iQ < 8 {
		goto aS
	}
	Fn2365(m, O)
	a = m.M
D:
	if R == 0 {
		ac = aA
		ad = aC
		goto e
	}
	iS = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if iS < 8 {
		goto aT
	}
	Fn2365(m, R)
	a = m.M
	ac = aA
	ad = aC
	goto e
y:
	eB = aF + 2
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	bZ = jF
	a0 = eB
	eC = eA
	goto av
au:
	eA = 0
	goto y
aA:
	eN = b2
	goto aB
aC:
	eP = aG
	goto aD
aE:
	eQ = aG
	goto aF
aG:
	b4 = 1100000000
	goto aH
aI:
	eR = b4
	goto aJ
E:
	*(*float64)(unsafe.Add(a, uint32(dM)+24)) = eb
	dN = iE
	dO = dM
	dP = iF
	dQ = iG
	dR = iH
	dS = iI
	bM = eb
	dT = iJ
	goto z
j:
	aW = 0
	iE = aW
	dM = b
	iF = U
	iG = aW
	iH = aW
	iI = aW
	eb = ea
	iJ = aW
	goto E
k:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	W = aj + (e - b9)
	if W < 1 {
		goto aU
	}
	e5 = W & 15
	if e5 == 0 {
		dW = aB
		goto aV
	}
	ly = *(*float64)(unsafe.Add(a, uint32(e5<<3)+uint32(_consts[0])))
	iX = base.F64_mul(ly, aB)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = iX
	dW = iX
aV:
	e6 = W & 2147483632
	if e6 == 0 {
		o = ca
		goto g
	}
	aK = 0
	if 308 < uint32(e6) {
		dD = aK
		bC = b
		dE = aK
		dF = aK
		dG = aK
		dH = aK
		goto l
	}
	if 32 <= uint32(W) {
		goto aW
	}
	fa = 0
	dZ = dW
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = dZ
	jr = 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(dZ))>>(uint(jr)%64))) + -55574528
	lA = *(*float64)(unsafe.Add(a, uint32(fa<<3)+uint32(_consts[1])))
	lB = *(*float64)(unsafe.Add(a, uint32(b)+24))
	iY = base.F64_mul(lA, lB)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = iY
	a8 = 0
	fb = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(iY)) >> (uint(jr) % 64)))
	fc = fb & 2146435072
	if 2090860544 < uint32(fc) {
		dD = a8
		bC = b
		dE = a8
		dF = a8
		dG = a8
		dH = 0
		goto l
	}
	if uint32(fc) < 2089811969 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9218868437227405311
aZ:
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if 41 <= e {
		goto a0
	}
	be = f
	bf = aj
	ak = e
a1:
	kb = base.I32_div_u_s(ak+8, int32(9))
	if ak < 10 {
		f4 = aJ
		f5 = be
		f6 = bf
		f7 = ak
		goto F
	}
	f0 = 1
	f1 = 0
a2:
	f2 = 1
	al = f1 + f2
	f3 = f0 << (uint(f2) % 32)
	if f3 < kb {
		f0 = f3
		f1 = al
		goto a2
	}
	if al <= 7 {
		f8 = 20537588
		am = al
		bg = aJ
		bh = be
		bi = bf
		bj = ak
		goto G
	}
	ge = int32(1) << (uint(al) % 32)
	gf = int32(int64(int32(4)<<(uint(al)%32)) + int64(int32(24)))
	gg = al
	gh = aJ
	gi = be
	gj = bf
	gk = ak
a3:
	gl = Fn2362(m, gf&-8)
	a = m.M
	if gl == 0 {
		dK = b
		goto m
	}
	gm = ge
	bl = gl
	gn = gg
	gp = gh
	gq = gi
	gr = gj
	gs = gk
a4:
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = gm
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = gn
	an = bl
	gt = gp
	bm = gq
	ao = gr
	t = gs
a5:
	*(*int32)(unsafe.Add(a, uint32(an+20))) = gt
	*(*int64)(unsafe.Add(a, uint32(an+12))) = 4294967296
	if t < 10 {
		h = an
		goto H
	}
	gu = 9
	gv = d + gu
	if bm < 10 {
		cI = an
		cJ = gu
		gA = gv
		goto a6
	}
	gw = an
	gx = bm + -9
	cG = gv
a7:
	kd = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	cH = Fn5203(m, gw, 10, kd+-48)
	a = m.M
	if cH == 0 {
		dK = b
		goto m
	}
	gy = cG + 1
	gz = gx + -1
	if gz != 0 {
		gw = cH
		gx = gz
		cG = gy
		goto a7
	}
	cI = cH
	cJ = bm
	gA = gy
a6:
	if t <= cJ {
		h = cI
		goto H
	}
	gB = cI
	gC = t - cJ
	cK = gA + 1
a8:
	ke = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	cL = Fn5203(m, gB, 10, ke+-48)
	a = m.M
	if cL == 0 {
		dK = b
		goto m
	}
	gD = gC + -1
	if gD != 0 {
		gB = cL
		gC = gD
		cK = cK + 1
		goto a8
	}
	h = cL
H:
	gE = 0
	kf = base.B2i32(-1 < ao)
	if -1 < ao {
		goto a9
	}
	aN = gE - ao
ba:
	gF = 2
	gG = int32(uint32(aN) >> (uint(gF) % 32))
	gH = aN & 3
	gI = 0
	if -1 < ao {
		goto bb
	}
	aO = gI
bc:
	gJ = 2
	gK = int32(uint32(aO) >> (uint(gJ) % 32))
	gL = aO & 3
I:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if 7 < Y {
		goto bd
	}
	kg = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	gM = bn + Y<<2
	cM = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[3])))
	if cM == kg {
		goto be
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[3]))) = kh
	D = cM
bf:
	gV = D + 12
	*(*int64)(unsafe.Add(a, uint32(gV))) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(h+16)))
	gW = ki<<2 + 8
	if gW == 0 {
		goto bg
	}
	base.MemoryCopy(m, gV, h+12, gW)
bg:
	aP = b + 36
	kj = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if cO == kj {
		goto bh
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4]))) = kk
	r = cO
bi:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 8589934592
	gY = 20
	kl = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(r+gY))) = kl
	cR = r + 24
	gZ = b + 28
	km = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = km & 1048575
	kn = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = int32(uint32(kn)>>(uint(gY)%32)) & 2047
	*(*int32)(unsafe.Add(a, uint32(aP))) = g0 + -1075
	if g0 != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = -1074
bk:
	if o == 0 {
		goto n
	}
	kp = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if kp != 0 {
		goto bl
	}
	kq = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if kq == 0 {
		goto bm
	}
bl:
	kr = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = kr - o
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR
	if -1075 < aR {
		goto n
	}
	g1 = -1074
	*(*int32)(unsafe.Add(a, uint32(aP))) = g1
	if 4294966190 < uint32(aR) {
		cS = g1
		goto bn
	}
	g2 = r + 24
	ks = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+20))) = ks
	cS = -1106
bn:
	if cS == aR {
		goto n
	}
	g3 = r + 24
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cT = cS - aR
	g5 = int32(uint32(g4) >> (uint(cT) % 32))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5
	g6 = r + 20
	kt = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = int32(int64(g4<<(uint(32-cT)%32)) | int64(int32(uint32(kt)>>(uint(cT)%32))))
	g7 = g5
bo:
	if g7 != 0 {
		goto bp
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 1
bp:
	u = r
bq:
	if u != 0 {
		goto br
	}
	g8 = 0
	y = h
	z = b
	A = D
	B = g8
	C = g8
c:
	iy = y
	iz = z
	iA = A
	iB = B
	iC = 0
	iD = C
bs:
	*(*int32)(unsafe.Add(a, _consts[5])) = 48
	O = iy
	aA = iz
	P = iA
	Q = iB
	R = iC
	aC = float64(-1)
	S = iD
	goto i
bt:
	if s < 1 {
		goto bu
	}
	if 22 < uint32(s) {
		goto bv
	}
	lu = *(*float64)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[0])))
	ea = base.F64_mul(lu, T)
	goto j
aL:
	eU = I - aZ
	if eU < 1 {
		goto bw
	}
	V = eU
bx:
	eV = eT - aZ
	n = I
	ag = eV
by:
	eW = n + -1
	if V < n {
		goto bz
	}
	eX = eW
bA:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(d+eX))))
	if jG != 48 {
		goto bB
	}
	if n < 2 {
		goto bC
	}
	n = eW
	ag = ag + 1
	goto by
bw:
	V = I
	goto bx
o:
	if s != 0 {
		goto bt
	}
	iW = T
	e2 = 0
	goto aM
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e1 = I + eV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e1
	b8 = 0
	ai = b8
	a3 = b8
	a4 = b8
	a5 = V & (V >> 31)
	s = e1
	T = float64(0)
	goto o
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if V < n {
		goto bD
	}
	ah = n
bE:
	b5 = 0
	a1 = b5
	J = b5
	a2 = b5
bF:
	if 8 < uint32(J) {
		goto bG
	}
	jH = int32(*(*int8)(unsafe.Add(a, uint32(d+(J+base.B2i32(ah <= J))))))
	b6 = a1
	b7 = a2*10 + jH + -48
bH:
	eY = J + 1
	if n != eY {
		a1 = b6
		J = eY
		a2 = b7
		goto bF
	}
	eZ = b6
	aH = b7
bI:
	dU = base.F64_convert_i32_u(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = dU
	e0 = 16
	if n < e0 {
		goto bJ
	}
	aI = e0
bK:
	if n < 10 {
		ai = n
		a3 = aI
		a4 = aH
		a5 = ah
		s = ag
		T = dU
		goto o
	}
	lt = *(*float64)(unsafe.Add(a, uint32(aI<<3)+uint32(_consts[6])))
	dV = base.F64_add(base.F64_mul(lt, dU), base.F64_convert_i32_u(eZ))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = dV
	if 15 < uint32(n) {
		e = n
		b9 = aI
		aJ = aH
		f = ah
		aj = ag
		aB = dV
		goto k
	}
	ai = n
	a3 = aI
	a4 = aH
	a5 = ah
	s = ag
	T = dV
	goto o
bz:
	eX = n
	goto bA
bD:
	ah = V
	goto bE
bG:
	if 15 < uint32(J) {
		eZ = a1
		aH = a2
		goto bI
	}
	jI = int32(*(*int8)(unsafe.Add(a, uint32(d+(J+base.B2i32(ah <= J))))))
	b6 = a1*10 + jI + -48
	b7 = a2
	goto bH
bJ:
	aI = n
	goto bK
bu:
	if uint32(s) < 4294967274 {
		e = ai
		b9 = a3
		aJ = a4
		f = a5
		aj = s
		aB = T
		goto k
	}
	lx = *(*float64)(unsafe.Add(a, uint32(17504048-s<<3)))
	ea = base.F64_div(T, lx)
	goto j
bv:
	if uint32(37-ai) < uint32(s) {
		e = ai
		b9 = a3
		aJ = a4
		f = a5
		aj = s
		aB = T
		goto k
	}
	e3 = ai ^ 15
	e4 = 3
	lv = *(*float64)(unsafe.Add(a, uint32(e3<<(uint(e4)%32))+uint32(_consts[0])))
	lw = *(*float64)(unsafe.Add(a, uint32((s-e3)<<(uint(e4)%32))+uint32(_consts[0])))
	ea = base.F64_mul(base.F64_mul(lv, T), lw)
	goto j
h:
	if U != 0 {
		goto bL
	}
	jp = math.Float64frombits(uint64(0x8000000000000000))
bM:
	O = bD
	aA = bE
	P = bF
	Q = bG
	R = bH
	aC = jp
	S = bI
	goto i
J:
	aV = 0
	bD = aV
	bE = b
	bF = aV
	bG = aV
	bH = aV
	bI = aV
	goto h
K:
	dL = 0
	y = iw
	z = ix
	A = dL
	B = dL
	C = dL
	goto c
m:
	iw = 0
	ix = dK
	goto K
a:
	if i <= t {
		goto bN
	}
	li = Fn5209(m, b+24, d, b+8)
	a = m.M
	if li != 0 {
		iy = h
		iz = b
		iA = l
		iB = j
		iC = g
		iD = k
		goto bs
	}
bN:
	jo = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		dN = h
		dO = b
		dP = U
		dQ = l
		dR = j
		dS = g
		bM = jo
		dT = k
		goto z
	}
	iE = h
	dM = b
	iF = U
	iG = l
	iH = j
	iI = g
	eb = base.F64_mul(jo, float64(1.232595164407831e-32))
	iJ = k
	goto E
p:
	dJ = dI & 2146435072
	if o == 0 {
		goto L
	}
	if 112197632 < uint32(dJ) {
		goto L
	}
	if t < ay {
		i = ay
		g = az
		goto a
	}
	if uint32(dJ) <= 57671680 {
		bD = h
		bE = b
		bF = l
		bG = j
		bH = az
		bI = k
		goto h
	}
	i = ay
	g = az
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 68
	*(*int64)(unsafe.Add(a, uint32(bC)+24)) = 9218868437227405312
	if U != 0 {
		goto bO
	}
	jn = math.Float64frombits(uint64(0xfff0000000000000))
bP:
	O = dD
	aA = bC
	P = dE
	Q = dF
	R = dG
	aC = jn
	S = dH
	goto i
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fb + 55574528
	goto aZ
aU:
	if -1 < W {
		o = ca
		goto g
	}
	cc = 0
	cd = cc - W
	fd = cd & 15
	if fd == cc {
		d0 = aB
		goto bQ
	}
	lC = *(*float64)(unsafe.Add(a, uint32(fd<<3)+uint32(_consts[0])))
	iZ = base.F64_div(aB, lC)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = iZ
	d0 = iZ
bQ:
	a9 = cd >> 4
	if a9 == 0 {
		o = cc
		goto g
	}
	if 31 < a9 {
		goto J
	}
	fe = 0
	ff = cd & 256
	if ff == fe {
		fh = fe
		goto bR
	}
	fg = 106
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fg
	fh = fg
bR:
	if a9 < 1 {
		bJ = d0
		goto bS
	}
	ce = 17504288
	cf = a9
	d1 = d0
bT:
	if cf&1 == 0 {
		d2 = d1
		goto bU
	}
	lD = *(*float64)(unsafe.Add(a, uint32(ce)))
	d2 = base.F64_mul(lD, d1)
bU:
	fi = int32(uint32(cf) >> 1)
	if fi != 0 {
		ce = ce + 8
		cf = fi
		d1 = d2
		goto bT
	}
	bJ = d2
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bJ
	if ff == 0 {
		i0 = bJ
		goto bV
	}
	js = base.I64_reinterpret_f64(bJ)
	fj = base.I32_wrap_i64(int64(uint64(js) >> 32))
	aL = int32(uint32(fj)>>20) & 2047
	if 106 < uint32(aL) {
		goto q
	}
	if 75 < uint32(aL) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if 54 < uint32(aL) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 57671680
q:
	lE = *(*float64)(unsafe.Add(a, uint32(b)+24))
	i0 = lE
bV:
	if base.F64_eq(i0, float64(0)) != 0 {
		goto J
	}
	o = fh
	goto g
aW:
	e7 = 0
	cb = 17504240
	a7 = int32(uint32(W) >> 4)
	dX = dW
bY:
	if a7&1 == 0 {
		dY = dX
		goto bZ
	}
	lz = *(*float64)(unsafe.Add(a, uint32(cb)))
	dY = base.F64_mul(lz, dX)
bZ:
	e8 = 1
	e9 = e7 + e8
	if 3 < uint32(a7) {
		e7 = e9
		cb = cb + 8
		a7 = int32(uint32(a7) >> (uint(e8) % 32))
		dX = dY
		goto bY
	}
	fa = e9
	dZ = dY
	goto aX
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(-1) << (uint(107-aL) % 32) & base.I32_wrap_i64(js)
	goto q
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = int32(-1) << (uint(75-aL) % 32) & fj
	goto q
G:
	bk = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = bk + am<<2
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[3])))
	if cE == 0 {
		goto b0
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[3]))) = kc
	an = cE
	gt = bg
	bm = bh
	ao = bi
	t = bj
	goto a5
F:
	f8 = 20537588
	am = 0
	bg = f4
	bh = f5
	bi = f6
	bj = f7
	goto G
r:
	f4 = cD
	f5 = K
	f6 = e - p + aj
	f7 = p
	goto F
a0:
	cg = 18
	if V < cg {
		goto b1
	}
	fk = 17
b2:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fk))))
	if jJ != 48 {
		q = cg
		goto b
	}
	ch = 17
	if f < ch {
		goto b3
	}
	fl = 16
b4:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d+fl))))
	if jK != 48 {
		q = ch
		goto b
	}
	ci = 16
	if f < ci {
		goto b5
	}
	fm = 15
b6:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d+fm))))
	if jL != 48 {
		q = ci
		goto b
	}
	cj = 15
	if f < cj {
		goto b7
	}
	fn = 14
b8:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(d+fn))))
	if jM != 48 {
		q = cj
		goto b
	}
	ck = 14
	if f < ck {
		goto b9
	}
	fo = 13
ca:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d+fo))))
	if jN != 48 {
		q = ck
		goto b
	}
	cl = 13
	if f < cl {
		goto cb
	}
	fp = 12
cc:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(d+fp))))
	if jO != 48 {
		q = cl
		goto b
	}
	cm = 12
	if f < cm {
		goto cd
	}
	fq = 11
ce:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d+fq))))
	if jP != 48 {
		q = cm
		goto b
	}
	cn = 11
	if f < cn {
		goto cf
	}
	fr = 10
cg:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fr))))
	if jQ != 48 {
		q = cn
		goto b
	}
	co = 10
	if f < co {
		goto ch
	}
	fs = 9
ci:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(d+fs))))
	if jR != 48 {
		q = co
		goto b
	}
	ft = 8
	cp = 9
	if f < cp {
		goto cj
	}
	fu = ft
ck:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(d+fu))))
	if jS != 48 {
		q = cp
		goto b
	}
	fv = 8
	if f < fv {
		goto cl
	}
	fw = 7
cm:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(d+fw))))
	if jT != 48 {
		p = ft
		goto d
	}
	cq = 7
	if f < cq {
		goto cn
	}
	fx = 6
co:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(d+fx))))
	if jU != 48 {
		p = cq
		goto d
	}
	cr = 6
	if f < cr {
		goto cp
	}
	fy = 5
cq:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(d+fy))))
	if jV != 48 {
		p = cr
		goto d
	}
	cs = 5
	if f < cs {
		goto cr
	}
	fz = 4
cs:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(d+fz))))
	if jW != 48 {
		p = cs
		goto d
	}
	ct = 4
	if f < ct {
		goto ct
	}
	fA = 3
cu:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d+fA))))
	if jX != 48 {
		p = ct
		goto d
	}
	cu = 3
	if f < cu {
		goto cv
	}
	fB = 2
cw:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(d+fB))))
	if jY != 48 {
		p = cu
		goto d
	}
	cv = 2
	if f < cv {
		goto cx
	}
	fC = 1
cy:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fC))))
	if jZ != 48 {
		p = cv
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = base.B2i32(j0 != 48)
d:
	if f < p {
		goto cz
	}
	K = p
cA:
	if 1 <= K {
		goto cB
	}
	fD = 0
	aM = fD
	X = fD
M:
	if uint32(p) <= uint32(X) {
		cD = aM
		goto r
	}
	fO = (p - X) & 3
	if fO != 0 {
		goto cC
	}
	fU = X
	cB = aM
cD:
	if 4294967292 < uint32(X-p) {
		cD = cB
		goto r
	}
	cC = fU
	fV = cB
cE:
	bc = 10
	bd = d + cC
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(bd+1))))
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(bd+2))))
	j9 = int32(*(*int8)(unsafe.Add(a, uint32(bd+3))))
	fW = 4
	ka = int32(*(*int8)(unsafe.Add(a, uint32(bd+fW))))
	fX = (((fV*bc+j7)*bc+j8)*bc+j9)*bc + ka + -53328
	fY = cC + fW
	if p != fY {
		cC = fY
		fV = fX
		goto cE
	}
	cD = fX
	goto r
b:
	if f < q {
		goto cF
	}
	fZ = q
cG:
	be = fZ
	bf = e - q + aj
	ak = q
	goto a1
b1:
	fk = cg
	goto b2
b3:
	fl = ch
	goto b4
b5:
	fm = ci
	goto b6
b7:
	fn = cj
	goto b8
b9:
	fo = ck
	goto ca
cb:
	fp = cl
	goto cc
cd:
	fq = cm
	goto ce
cf:
	fr = cn
	goto cg
ch:
	fs = co
	goto ci
cj:
	fu = cp
	goto ck
cl:
	fw = fv
	goto cm
cn:
	fx = cq
	goto co
cp:
	fy = cr
	goto cq
cr:
	fz = cs
	goto cs
ct:
	fA = ct
	goto cu
cv:
	fB = cu
	goto cw
cx:
	fC = cv
	goto cy
cB:
	fE = K & 3
	fF = 0
	if uint32(K) < 4 {
		fI = fF
		fJ = fF
		goto cH
	}
	fG = 0
	cw = fG
	fH = fG
cI:
	ba = 10
	bb = d + cw
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(bb+1))))
	j3 = int32(*(*int8)(unsafe.Add(a, uint32(bb+2))))
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(bb+3))))
	cx = (((fH*ba+j1)*ba+j2)*ba+j3)*ba + j4 + -53328
	cy = cw + 4
	if K&2147483644 != cy {
		cw = cy
		fH = cx
		goto cI
	}
	if fE == 0 {
		aM = cx
		X = K
		goto M
	}
	fI = cy
	fJ = cx
cH:
	fK = fE
	cz = d + fI
	fL = fJ
cJ:
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fM = fL*10 + j5 + -48
	fN = fK + -1
	if fN != 0 {
		fK = fN
		cz = cz + 1
		fL = fM
		goto cJ
	}
	aM = fM
	X = K
	goto M
cz:
	K = f
	goto cA
cC:
	fP = fO
	cA = X
	fQ = aM
cK:
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(d+1+cA))))
	fR = fQ*10 + j6 + -48
	fS = cA + 1
	fT = fP + -1
	if fT != 0 {
		fP = fT
		cA = fS
		fQ = fR
		goto cK
	}
	fU = fS
	cB = fR
	goto cD
cF:
	fZ = f
	goto cG
b0:
	ga = int32(1) << (uint(am) % 32)
	cF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	gb = 3
	gc = int32(int64(int32(4)<<(uint(am)%32)) + int64(int32(24)))
	gd = int32(uint32(gc) >> (uint(gb) % 32))
	if 288 < uint32((cF-bk+-6224)>>(uint(gb)%32)+gd) {
		ge = ga
		gf = gc
		gg = am
		gh = bg
		gi = bh
		gj = bi
		gk = bj
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7]))) = cF + gd<<3
	gm = ga
	bl = cF
	gn = am
	gp = bg
	gq = bh
	gr = bi
	gs = bj
	goto a4
a9:
	aN = gE
	goto ba
bb:
	aO = ao
	goto bc
cL:
	if 0 < dg-hV {
		ay = v
		az = x
		dI = bu
		goto p
	}
	i = v
	g = x
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(bo+8))) = gU
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = Y
	D = bo
	goto bf
O:
	gT = Fn2362(m, gR&-8)
	a = m.M
	if gT == 0 {
		iw = h
		ix = b
		goto K
	}
	bo = gT
	gU = gS
	goto N
bd:
	gR = int32(int64(int32(4)<<(uint(Y)%32)) + int64(int32(24)))
	gS = int32(1) << (uint(Y) % 32)
	goto O
be:
	gN = int32(1) << (uint(Y) % 32)
	cN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7])))
	gO = 3
	gP = int32(int64(int32(4)<<(uint(Y)%32)) + int64(int32(24)))
	gQ = int32(uint32(gP) >> (uint(gO) % 32))
	if 288 < uint32((cN-bn+-6224)>>(uint(gO)%32)+gQ) {
		gR = gP
		gS = gN
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7]))) = cN + gQ<<3
	bo = cN
	gU = gN
	goto N
br:
	kv = *(*int32)(unsafe.Add(a, uint32(u+20)))
	kw = 0
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	cU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if cU == kw {
		goto cM
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4]))) = kx
	ap = cU
cN:
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(ap+20))) = ha
	*(*int64)(unsafe.Add(a, uint32(ap+12))) = 4294967296
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ha <= aN {
		goto cO
	}
	aq = ap
	c0 = u
cP:
	kF = base.B2i32(-1 < aT)
	if -1 < aT {
		goto cQ
	}
	hk = 0
cR:
	br = hk + aN
	c1 = br + 1
	if -1 < aT {
		goto cS
	}
	hl = aT
cT:
	c2 = aO - hl + 1
	if c1 < c2 {
		goto cU
	}
	c3 = c2
cV:
	if c3 < br {
		goto cW
	}
	c4 = br
cX:
	hm = 0
	if hm < c4 {
		goto cY
	}
	bs = hm
cZ:
	hn = c1 - bs
	if hn < 1 {
		k = c0
		goto c0
	}
	ho = Fn5206(m, c0, hn)
	a = m.M
	if ho == 0 {
		hp = aq
		goto P
	}
	k = ho
c0:
	if 1 <= aO {
		goto c1
	}
	db = D
c2:
	hv = c2 - bs
	if hv < 1 {
		l = db
		goto c3
	}
	hw = Fn5206(m, db, hv)
	a = m.M
	if hw == 0 {
		goto s
	}
	l = hw
c3:
	hx = br - bs
	if hx < 1 {
		j = aq
		goto Q
	}
	hy = Fn5206(m, aq, hx)
	a = m.M
	if hy != 0 {
		j = hy
		goto Q
	}
	y = h
	z = b
	A = l
	B = 0
	C = k
	goto c
bh:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	if 288 < uint32((cP-aQ+-6224)>>3+4) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7]))) = cP + 32
	cQ = cP
c5:
	*(*int64)(unsafe.Add(a, uint32(cQ+4))) = 8589934593
	r = cQ
	goto bi
c4:
	gX = Fn2362(m, 32)
	a = m.M
	if gX != 0 {
		cQ = gX
		goto c5
	}
	u = 0
	goto bq
bj:
	ko = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ko | 1048576
	goto bk
n:
	ku = *(*int32)(unsafe.Add(a, uint32(r+24)))
	g7 = ku
	goto bo
Q:
	c = Fn5207(m, k, l)
	a = m.M
	if c == 0 {
		y = h
		z = b
		A = l
		B = j
		C = k
		goto c
	}
	hz = c + 12
	Z = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	hA = 16
	dc = *(*int32)(unsafe.Add(a, uint32(c+hA)))
	hB = j + hA
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = dc - hC
	if hD != 0 {
		de = hD
		goto c6
	}
	bt = hC << 2
c7:
	hE = 16
	hF = *(*int32)(unsafe.Add(a, uint32(c+bt+hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(j+bt+hE)))
	if hF == hG {
		goto c8
	}
	if uint32(hF) < uint32(hG) {
		goto c9
	}
	hH = 1
da:
	de = hH
c6:
	if e <= t {
		goto db
	}
	if de < 1 {
		goto R
	}
db:
	if -1 < de {
		goto dc
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = e
	hR = kN
	hS = base.B2i32(Z != 0)
dd:
	if hS != 0 {
		i = v
		g = c
		goto a
	}
	if hR != 0 {
		i = v
		g = c
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bu&1048575 != 0 {
		i = v
		g = c
		goto a
	}
	if uint32(bu&2146435072) < 112197633 {
		i = v
		g = c
		goto a
	}
	if 1 < dc {
		goto de
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if kO == 0 {
		i = v
		g = c
		goto a
	}
de:
	x = Fn5206(m, c, 1)
	a = m.M
	if x == 0 {
		y = h
		z = b
		A = l
		B = j
		C = k
		goto c
	}
	hT = 16
	dg = *(*int32)(unsafe.Add(a, uint32(x+hT)))
	hU = j + hT
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	if dg != hV {
		goto cL
	}
	bv = dg << 2
df:
	hW = *(*int32)(unsafe.Add(a, uint32(x+bv+16)))
	hX = *(*int32)(unsafe.Add(a, uint32(hU+bv)))
	if hW == hX {
		goto dg
	}
	if uint32(hX) <= uint32(hW) {
		ay = v
		az = x
		dI = bu
		goto p
	}
	i = v
	g = x
	goto a
s:
	y = h
	z = b
	A = 0
	B = aq
	C = k
	goto c
c1:
	if gL == 0 {
		c6 = D
		goto dh
	}
	c5 = 0
	kG = *(*int32)(unsafe.Add(a, uint32(gL<<(uint(gJ)%32))+uint32(_consts[8])))
	hq = Fn5203(m, D, kG, c5)
	a = m.M
	if hq == c5 {
		y = h
		z = b
		A = c5
		B = aq
		C = k
		goto c
	}
	c6 = hq
dh:
	if gK != 0 {
		goto di
	}
	da = c6
dj:
	if da == 0 {
		goto s
	}
	db = da
	goto c2
P:
	y = h
	z = b
	A = D
	B = hp
	C = 0
	goto c
t:
	y = h
	z = b
	A = D
	B = 0
	C = u
	goto c
cM:
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	if 288 < uint32((cV-aS+-6224)>>3+4) {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7]))) = cV + 32
	cW = cV
dl:
	*(*int64)(unsafe.Add(a, uint32(cW+4))) = 8589934593
	ap = cW
	goto cN
dk:
	g9 = Fn2362(m, 32)
	a = m.M
	if g9 == 0 {
		goto t
	}
	cW = g9
	goto dl
cO:
	if gH == 0 {
		cX = ap
		goto S
	}
	hb = 0
	ky = *(*int32)(unsafe.Add(a, uint32(gH<<(uint(gF)%32))+uint32(_consts[8])))
	hc = Fn5203(m, ap, ky, hb)
	a = m.M
	if hc != 0 {
		cX = hc
		goto S
	}
	y = h
	z = b
	A = D
	B = hb
	C = u
	goto c
S:
	if gG != 0 {
		goto dm
	}
	bq = cX
dn:
	hh = Fn5205(m, bq, u)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if hi < 8 {
		goto do
	}
	Fn2365(m, u)
	a = m.M
dp:
	if hh != 0 {
		aq = bq
		c0 = hh
		goto cP
	}
	hp = bq
	goto P
dm:
	kz = *(*int32)(unsafe.Add(a, _consts[2]))
	cY = kz + 6160
	cZ = gG
	L = cX
dq:
	if cZ&1 != 0 {
		goto dr
	}
	bp = L
ds:
	hg = int32(uint32(cZ) >> 1)
	if hg != 0 {
		cY = cY + 4
		cZ = hg
		L = bp
		goto dq
	}
	if bp == 0 {
		goto t
	}
	bq = bp
	goto dn
dr:
	kA = *(*int32)(unsafe.Add(a, uint32(cY)))
	hd = Fn5205(m, L, kA)
	a = m.M
	if L == 0 {
		goto T
	}
	he = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if he < 8 {
		goto dt
	}
	Fn2365(m, L)
	a = m.M
T:
	if hd == 0 {
		goto t
	}
	bp = hd
	goto ds
dt:
	kB = *(*int32)(unsafe.Add(a, _consts[2]))
	hf = kB + he<<2
	kC = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(L))) = kC
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[3]))) = L
	goto T
do:
	kD = *(*int32)(unsafe.Add(a, _consts[2]))
	hj = kD + hi<<2
	kE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(u))) = kE
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[3]))) = u
	goto dp
cQ:
	hk = aT
	goto cR
cS:
	hl = 0
	goto cT
cU:
	c3 = c1
	goto cV
cW:
	c4 = c3
	goto cX
cY:
	bs = c4
	goto cZ
di:
	kH = *(*int32)(unsafe.Add(a, _consts[2]))
	c7 = kH + 6160
	N = c6
	c8 = gK
du:
	if c8&1 != 0 {
		goto dv
	}
	c9 = N
dw:
	hu = int32(uint32(c8) >> 1)
	if hu != 0 {
		c7 = c7 + 4
		N = c9
		c8 = hu
		goto du
	}
	da = c9
	goto dj
dv:
	kI = *(*int32)(unsafe.Add(a, uint32(c7)))
	hr = Fn5205(m, N, kI)
	a = m.M
	if N == 0 {
		goto U
	}
	hs = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if hs < 8 {
		goto dx
	}
	Fn2365(m, N)
	a = m.M
U:
	if hr == 0 {
		goto s
	}
	c9 = hr
	goto dw
dx:
	kJ = *(*int32)(unsafe.Add(a, _consts[2]))
	ht = kJ + hs<<2
	kK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(N))) = kK
	*(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[3]))) = N
	goto U
dc:
	hZ = 0
	h0 = 16
	bw = c + 20
	kP = *(*int32)(unsafe.Add(a, uint32(c+h0)))
	dh = bw + kP<<2
	bx = dh + -4
	E = *(*int32)(unsafe.Add(a, uint32(bx)))
	kQ = base.B2i32(uint32(E) < 65536)
	if uint32(E) < 65536 {
		goto dy
	}
	di = hZ
dz:
	if uint32(E) < 65536 {
		goto dA
	}
	as = E
dB:
	kR = base.B2i32(uint32(as) < 16777216)
	if uint32(as) < 16777216 {
		goto dC
	}
	dj = di
dD:
	if uint32(as) < 16777216 {
		goto dE
	}
	at = as
dF:
	kS = base.B2i32(uint32(at) < 268435456)
	if uint32(at) < 268435456 {
		goto dG
	}
	dk = dj
dH:
	if uint32(at) < 268435456 {
		goto dI
	}
	au = at
dJ:
	kT = base.B2i32(uint32(au) < 1073741824)
	if uint32(au) < 1073741824 {
		goto dK
	}
	dl = dk
dL:
	if uint32(au) < 1073741824 {
		goto dM
	}
	dm = au
dN:
	if uint32(dm) < 1073741824 {
		goto dO
	}
	h1 = dl + 1
dP:
	if dm < 0 {
		goto dQ
	}
	aa = h1
dR:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 32 - aa
	if 10 < uint32(aa) {
		goto dS
	}
	h2 = 11 - aa
	if uint32(bx) <= uint32(bw) {
		h3 = 0
		goto dT
	}
	kU = *(*int32)(unsafe.Add(a, uint32(dh+-8)))
	h3 = kU
dT:
	dp = int32(int64(int32(uint32(h3)>>(uint(h2)%32))) | int64(E<<(uint(aa+21)%32)))
	dq = int32(uint32(E) >> (uint(h2) % 32))
V:
	jb = base.F64_reinterpret_i64(base.I64_extend_i32_u(dq|1072693248)<<32 | base.I64_extend_i32_u(dp))
	h7 = 0
	h8 = 16
	bz = j + 20
	kX = *(*int32)(unsafe.Add(a, uint32(j+h8)))
	dr = bz + kX<<2
	bA = dr + -4
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	kY = base.B2i32(uint32(F) < 65536)
	if uint32(F) < 65536 {
		goto dU
	}
	ds = h7
dV:
	if uint32(F) < 65536 {
		goto dW
	}
	av = F
dX:
	kZ = base.B2i32(uint32(av) < 16777216)
	if uint32(av) < 16777216 {
		goto dY
	}
	dt = ds
dZ:
	if uint32(av) < 16777216 {
		goto d0
	}
	aw = av
d1:
	k0 = base.B2i32(uint32(aw) < 268435456)
	if uint32(aw) < 268435456 {
		goto d2
	}
	du = dt
d3:
	if uint32(aw) < 268435456 {
		goto d4
	}
	ax = aw
d5:
	k1 = base.B2i32(uint32(ax) < 1073741824)
	if uint32(ax) < 1073741824 {
		goto d6
	}
	dv = du
d7:
	if uint32(ax) < 1073741824 {
		goto d8
	}
	dw = ax
d9:
	if uint32(dw) < 1073741824 {
		goto ea
	}
	h9 = dv + 1
eb:
	if dw < 0 {
		goto ec
	}
	ab = h9
ed:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 32 - ab
	if 10 < uint32(ab) {
		goto ee
	}
	ia = 11 - ab
	if uint32(bA) <= uint32(bz) {
		ib = 0
		goto ef
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dr+-8)))
	ib = k2
ef:
	dz = int32(int64(int32(uint32(ib)>>(uint(ia)%32))) | int64(F<<(uint(ab+21)%32)))
	dA = int32(uint32(F) >> (uint(ia) % 32))
W:
	jc = base.F64_reinterpret_i64(base.I64_extend_i32_u(dA|1072693248)<<32 | base.I64_extend_i32_u(dz))
	k5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dB = (dc-k5)<<5 + (k6 - k7)
	if dB < 1 {
		goto eg
	}
	jt = base.I64_reinterpret_f64(jb)
	ju = 32
	jd = base.F64_reinterpret_i64(base.I64_extend_i32_u(dB<<20+base.I32_wrap_i64(int64(uint64(jt)>>(uint(ju)%64))))<<(uint(ju)%64) | jt&4294967295)
	je = jc
eh:
	bK = base.F64_div(jd, je)
	if base.F64_le(bK, float64(2)) == 0 {
		goto ei
	}
	bL = float64(1)
	if Z == 0 {
		goto ej
	}
	w = bL
	G = float64(1)
f:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = ih & 2146435072
	if aU != 2145386496 {
		goto ek
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ih + -55574528
	lI = *(*float64)(unsafe.Add(a, uint32(b)+24))
	ji = base.F64_add(base.F64_mul(G, float64(2.2158278651204453e+276)), lI)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ji
	jx = base.I64_reinterpret_f64(ji)
	ii = base.I32_wrap_i64(int64(uint64(jx) >> 32))
	if uint32(ii&2145386496) < 2090860544 {
		goto el
	}
	if lK == 9218868437227405311 {
		dD = h
		bC = b
		dE = l
		dF = j
		dG = c
		dH = k
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9218868437227405311
u:
	in = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if in < 8 {
		goto em
	}
	Fn2365(m, k)
	a = m.M
en:
	if l == 0 {
		goto X
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ip < 8 {
		goto eo
	}
	Fn2365(m, l)
	a = m.M
X:
	ir = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ir < 8 {
		goto ep
	}
	Fn2365(m, j)
	a = m.M
eq:
	it = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if it < 8 {
		goto er
	}
	Fn2365(m, c)
	a = m.M
	goto I
R:
	if Z != 0 {
		i = e
		g = c
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hP != 0 {
		goto v
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if df&1048575 != 0 {
		goto v
	}
	if int32(uint32(df)>>20)&2047-o < 2 {
		goto v
	}
	hQ = df & 2146435072
	i8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(hQ+-54525952) << 32)
	if uint32(hQ) < 112197632 {
		goto es
	}
	i9 = i8
et:
	if o != 0 {
		goto eu
	}
	ja = i8
ev:
	lH = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_add(base.F64_mul(ja, float64(-0.5)), lH)
	i = e
	g = c
	goto a
ew:
	if t < e {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hJ = ar & 1048575
	hK = kv & 1
	if Z == 0 {
		goto ex
	}
	if hJ != 1048575 {
		goto Y
	}
	hL = -1
	kL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		dd = hL
		goto Z
	}
	hM = ar & 2146435072
	if 111149056 < uint32(hM) {
		dd = hL
		goto Z
	}
	dd = int32(-1) << (uint(107-int32(uint32(hM)>>20)) % 32)
Z:
	if kL != dd {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar&2146435072 + 1048576
	i = e
	g = c
	goto a
c8:
	hI = bt + -4
	if uint32(c+20) < uint32(c+hI+20) {
		bt = hI
		goto c7
	}
	goto ew
c9:
	hH = -1
	goto da
ey:
	if hK == 0 {
		i = e
		g = c
		goto a
	}
	lG = *(*float64)(unsafe.Add(a, uint32(b)+24))
	hO = ar & 2146435072
	i4 = base.F64_reinterpret_i64(base.I64_extend_i32_u(hO+-54525952) << 32)
	if uint32(hO) < 112197632 {
		goto ez
	}
	i5 = i4
eA:
	if o != 0 {
		goto eB
	}
	i6 = i4
eC:
	i7 = base.F64_sub(lG, i6)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = i7
	if base.F64_eq(i7, float64(0)) != 0 {
		bD = h
		bE = b
		bF = l
		bG = j
		bH = c
		bI = k
		goto h
	}
	i = e
	g = c
	goto a
Y:
	if hK == 0 {
		i = e
		g = c
		goto a
	}
	lF = *(*float64)(unsafe.Add(a, uint32(b)+24))
	hN = ar & 2146435072
	i1 = base.F64_reinterpret_i64(base.I64_extend_i32_u(hN+-54525952) << 32)
	if uint32(hN) < 112197632 {
		goto eD
	}
	i2 = i1
eE:
	if o != 0 {
		goto eF
	}
	i3 = i1
eG:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_add(lF, i3)
	i = e
	g = c
	goto a
ex:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hJ|kM != 0 {
		goto ey
	}
	ay = e
	az = c
	dI = ar
	goto p
eD:
	i2 = float64(4.008336720017946e-292)
	goto eE
eF:
	i3 = i2
	goto eG
ez:
	i5 = float64(4.008336720017946e-292)
	goto eA
eB:
	i6 = i5
	goto eC
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	v = t
	hR = hP
	hS = 0
	goto dd
es:
	i9 = float64(4.008336720017946e-292)
	goto et
eu:
	ja = i9
	goto ev
dg:
	hY = bv + -4
	if uint32(x+20) < uint32(x+hY+20) {
		bv = hY
		goto df
	}
	i = v
	g = x
	goto a
dy:
	di = h0
	goto dz
dA:
	as = E << 16
	goto dB
dC:
	dj = di | 8
	goto dD
dE:
	at = as << 8
	goto dF
dG:
	dk = dj | 4
	goto dH
dI:
	au = at << 4
	goto dJ
dK:
	dl = dk | 2
	goto dL
dM:
	dm = au << 2
	goto dN
dO:
	h1 = 32
	goto dP
dQ:
	aa = dl
	goto dR
dS:
	if uint32(bx) <= uint32(bw) {
		by = hZ
		dn = bx
		goto eH
	}
	h4 = dh + -8
	kV = *(*int32)(unsafe.Add(a, uint32(h4)))
	by = kV
	dn = h4
eH:
	do = aa + -11
	if do == 0 {
		dp = by
		dq = E
		goto V
	}
	h5 = 43 - aa
	if uint32(dn) <= uint32(bw) {
		h6 = 0
		goto eI
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dn+-4)))
	h6 = kW
eI:
	dp = int32(int64(int32(uint32(h6)>>(uint(h5)%32))) | int64(by<<(uint(do)%32)))
	dq = int32(int64(E<<(uint(do)%32)) | int64(int32(uint32(by)>>(uint(h5)%32))))
	goto V
dU:
	ds = h8
	goto dV
dW:
	av = F << 16
	goto dX
dY:
	dt = ds | 8
	goto dZ
d0:
	aw = av << 8
	goto d1
d2:
	du = dt | 4
	goto d3
d4:
	ax = aw << 4
	goto d5
d6:
	dv = du | 2
	goto d7
d8:
	dw = ax << 2
	goto d9
ea:
	h9 = 32
	goto eb
ec:
	ab = dv
	goto ed
ee:
	if uint32(bA) <= uint32(bz) {
		bB = h7
		dx = bA
		goto eJ
	}
	ic = dr + -8
	k3 = *(*int32)(unsafe.Add(a, uint32(ic)))
	bB = k3
	dx = ic
eJ:
	dy = ab + -11
	if dy == 0 {
		dz = bB
		dA = F
		goto W
	}
	id = 43 - ab
	if uint32(dx) <= uint32(bz) {
		ie = 0
		goto eK
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dx+-4)))
	ie = k4
eK:
	dz = int32(int64(int32(uint32(ie)>>(uint(id)%32))) | int64(bB<<(uint(dy)%32)))
	dA = int32(int64(F<<(uint(dy)%32)) | int64(int32(uint32(bB)>>(uint(id)%32))))
	goto W
eg:
	jv = base.I64_reinterpret_f64(jc)
	jw = 32
	jd = jb
	je = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(jv)>>(uint(jw)%64)))-dB<<20)<<(uint(jw)%64) | jv&4294967295)
	goto eh
ei:
	d4 = base.F64_mul(bK, float64(0.5))
	if Z != 0 {
		goto eL
	}
	jh = base.F64_neg(d4)
eM:
	w = d4
	G = jh
	goto f
ej:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ig != 0 {
		goto eN
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k8&1048575 != 0 {
		w = bL
		G = float64(-1)
		goto f
	}
	jf = float64(0.5)
	if base.F64_lt(bK, float64(1)) != 0 {
		goto eO
	}
	d3 = base.F64_mul(bK, jf)
eP:
	w = d3
	G = base.F64_neg(d3)
	goto f
eN:
	jg = float64(-1)
	if ig != 1 {
		w = bL
		G = jg
		goto f
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k9 != 0 {
		w = bL
		G = jg
		goto f
	}
	if e <= t {
		bD = h
		bE = b
		bF = l
		bG = j
		bH = c
		bI = k
		goto h
	}
	i = e
	g = c
	goto a
eO:
	d3 = jf
	goto eP
eL:
	jh = d4
	goto eM
aa:
	if base.B2i32(o == gI)&base.B2i32(e == t)&base.B2i32(aU == dC&2146435072) != 1 {
		goto u
	}
	d9 = base.F64_sub(d8, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(d8)))
	if Z != 0 {
		goto ab
	}
	if jC&4294967295 != 0 {
		goto ab
	}
	if dC&1048575 == 0 {
		goto eQ
	}
ab:
	if base.F64_lt(d9, float64(0.4999999)) != 0 {
		i = e
		g = c
		goto a
	}
	if base.F64_gt(d9, float64(0.5000001)) == 0 {
		goto u
	}
	i = e
	g = c
	goto a
ek:
	if o == 0 {
		d6 = w
		d7 = G
		goto ac
	}
	if 111149056 < uint32(aU) {
		d6 = w
		d7 = G
		goto ac
	}
	if base.F64_le(w, float64(2.147483647e+09)) == 0 {
		jk = w
		jl = G
		goto eR
	}
	ik = base.I32_trunc_sat_f64_u(w)
	il = 1
	if uint32(il) < uint32(ik) {
		goto eS
	}
	im = il
eT:
	d5 = base.F64_convert_i32_u(im)
	if Z != 0 {
		goto eU
	}
	jj = base.F64_neg(d5)
eV:
	jk = d5
	jl = jj
eR:
	jy = base.I64_reinterpret_f64(jl)
	jz = 32
	d6 = jk
	d7 = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(jy)>>(uint(jz)%64)))-aU+112197632)<<(uint(jz)%64) | jy&4294967295)
ac:
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+24))
	jA = 32
	jm = base.F64_add(lJ, base.F64_mul(d7, base.F64_reinterpret_i64(base.I64_extend_i32_u(aU+-54525952)<<(uint(jA)%64))))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = jm
	jB = base.I64_reinterpret_f64(jm)
	dC = base.I32_wrap_i64(int64(uint64(jB) >> (uint(jA) % 64)))
	d8 = d6
	jC = jB
	goto aa
el:
	ij = ii + 55574528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ij
	dC = ij
	d8 = w
	jC = jx
	goto aa
eS:
	im = ik
	goto eT
eU:
	jj = d5
	goto eV
eQ:
	if base.F64_lt(d9, float64(0.24999995)) != 0 {
		i = e
		g = c
		goto a
	}
	goto u
em:
	la = *(*int32)(unsafe.Add(a, _consts[2]))
	io = la + in<<2
	lb = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(k))) = lb
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3]))) = k
	goto en
eo:
	lc = *(*int32)(unsafe.Add(a, _consts[2]))
	iq = lc + ip<<2
	ld = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(l))) = ld
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[3]))) = l
	goto X
ep:
	le = *(*int32)(unsafe.Add(a, _consts[2]))
	is = le + ir<<2
	lf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(j))) = lf
	*(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[3]))) = j
	goto eq
er:
	lg = *(*int32)(unsafe.Add(a, _consts[2]))
	iu = lg + it<<2
	lh = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c))) = lh
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[3]))) = c
	goto I
bO:
	jn = math.Float64frombits(uint64(0x7ff0000000000000))
	goto bP
L:
	iv = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dJ + iv
	i = ay
	g = az
	goto a
bL:
	jp = float64(0)
	goto bM
aN:
	jq = bM
	goto aO
aP:
	lj = *(*int32)(unsafe.Add(a, _consts[2]))
	iL = lj + iK<<2
	lk = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(S))) = lk
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[3]))) = S
	goto A
aQ:
	ll = *(*int32)(unsafe.Add(a, _consts[2]))
	iN = ll + iM<<2
	lm = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(P))) = lm
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[3]))) = P
	goto B
aR:
	ln = *(*int32)(unsafe.Add(a, _consts[2]))
	iP = ln + iO<<2
	lo = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(Q))) = lo
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[3]))) = Q
	goto C
aS:
	lp = *(*int32)(unsafe.Add(a, _consts[2]))
	iR = lp + iQ<<2
	lq = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(O))) = lq
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[3]))) = O
	goto D
aT:
	lr = *(*int32)(unsafe.Add(a, _consts[2]))
	iT = lr + iS<<2
	ls = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(R))) = ls
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[3]))) = R
	ac = aA
	ad = aC
	goto e
}
func Fn10350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ea, b, bB, eb, au, aj, u, bC, aU, an, bD, av, bE, ec, aV, aW int32
	var ao, ed, l, bF, aX, n, j, ee, aY, bG, bH, bI, aZ, bJ, s, k int32
	var p, a0, bK, bL, q, bM, aw, ef, bN, bO, bP, a1, ax, eg, aa, a2 int32
	var bQ, eh, bR, a3, ei, ej, ek, el, em, bS, ay, bT, bU, bV, en, a4 int32
	var eo, ep, ab, a5, bW, eq, bX, a6, er, es, et, eu, a7, ev, bY, a8 int32
	var az, bZ, a9, ew, ac, b0, b1, ex, ey, aA, ez, eA, b2, b3, b4, eB int32
	var eC, eD, ba, bb, b5, eE, eF, eG, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, aB, eH, bc, eI, eJ, ad, bd, ci, eK, cj, be, eL int32
	var eM, eN, eO, eP, t, ck, eQ, cl, eR, bf, eS, eT, cm, eU, ae, eV int32
	var eW, eX, eY, cn, co, eZ, aC, cp, e0, e1, cq, e2, cr, e3, e4, e5 int32
	var cs, e6, e7, e8, ap, ct, e9, cu, fa, cv, fb, cw, fc, cx, fd, cy int32
	var fe, cz, ff, cA, fg, cB, bg, v, fh, cC, o, aD, cD, cE, bh, cF int32
	var cG, aq, fi, fj, ak, fk, aE, fl, fm, fn, aF, cH, cI, cJ, cK, fo int32
	var fp, fq, fr, bi, bj, bk, cL, cM, cN, cO, cP, bl, fs, ft, bm, bn int32
	var bo, cQ, cR, cS, cT, cU, bp, al, fu, fv, aG, fw, fx, cV, cW, fy int32
	var cX, cY, fz, fA, fB, aH, fC, fD, cZ, c0, fE, fF, c1, c2, c3, aI int32
	var fG, c4, c5, r, c6, c7, fH, c8, L, fI, af, c9, da, db, bq, fJ int32
	var dc, aJ, br, fK, fL, ag, bs, dd, fM, de, bt, fN, fO, fP, fQ, bu int32
	var fR, df, bv, aK, dg, bw, fS, ah, dh, di, fT, fU, aL, fV, fW, dj int32
	var dk, dl, fX, fY, dm, dn, do, ai, dp, fZ, f0, aM, f1, f2, dq, dr int32
	var ds, f3, dt, du, ar, f4, aN, f5, am, f6, aO, f7, f8, f9, aP, dv int32
	var dw, dx, dy, ga, gb, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, bx, dL, dM, dN, by, dO, dP, dQ, bz, dR, gc, dS, gd, ge, aQ int32
	var gf, gg, dT, dU int32
	var gh, gi, bA, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, dV, g0, as int64
	var at, c, d, e, f, g, h, i, A, N, B, aR, dW, C, O, dX int64
	var D, P, w, E, aS, Q, aT, dY, F, R, dZ, G, S, x, T, H int64
	var U, I, V, y, W, J, X, K, Y, z, Z, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, d0, d1, d2, d3, d4, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, d5, d6, d7, d8, d9, hB, hC, hD, hE int64
	_, _, _, _ = en, eD, eH, eZ
	ea = m.G0
	b = ea - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gi
	bB = l1 + 16
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = base.I32_wrap_i64(int64(uint64(bA) >> 32))
	u = b + 312
	bC = b + 284
	aU = b + 152 | 4
	an = b + 304
	bD = b + 212
	av = b + 76
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bF = base.I32_wrap_i64(bA)
i:
	Fn10376(m, b+64, b+48)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX == -2 {
		goto X
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aX == -1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	ee = *(*int32)(unsafe.Add(a, uint32(av)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ee
	gj = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gl
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dM
	if dM != 0 {
		goto v
	}
	Fn2144(m, bx)
	a = m.M
v:
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	if dN == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by == 0 {
		goto e
	}
	dO = by << 3
	if dO+by == -17 {
		goto e
	}
	dP = dN
	dQ = dO
Z:
	Fn12726(m, dP-dQ+-8)
	a = m.M
e:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bz == 0 {
		goto w
	}
	dR = bz << 3
	if dR+bz == -17 {
		goto w
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn12725(m, gc-dR+-8)
	a = m.M
w:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dS == -1 {
		goto d
	}
	switch dS {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
d:
	m.G0 = b + 368
	return
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	Fn10343(m, b+296, b+104, 1, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+308))
	k = *(*int32)(unsafe.Add(a, uint32(b)+304))
	p = *(*int32)(unsafe.Add(a, uint32(b)+300))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a0 == -1 {
		goto ac
	}
	gm = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gp
	if a0 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	bK = s * 72
	bL = k + bK
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	if s == 0 {
		a8 = k
		goto q
	}
	q = k
	bM = bK
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(q+56)))
	if aw == -2 {
		goto af
	}
	gq = *(*int64)(unsafe.Add(a, uint32(q+60)))
	*(*int64)(unsafe.Add(a, uint32(bD))) = gq
	ef = *(*int32)(unsafe.Add(a, uint32(q+68)))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	gr = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gx
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bN + 1
ag:
	Fn9690(m, b+224, j)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto x
	}
	Fn2144(m, j)
	a = m.M
x:
	if aw == -1 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if a1 != aw {
		goto y
	}
	ax = b + 208
	eg = m.G0
	aa = eg - 16
	m.G0 = aa
	a2 = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	eh = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bR = bQ << 1
	if uint32(a2) < uint32(bR) {
		goto ai
	}
	a3 = a2
aj:
	Fn8635(m, aa+a2, bQ, eh, a3, 8, 16)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ei != 1 {
		goto ak
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn8633(m, ej, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = bH
	if bH != 0 {
		goto z
	}
	Fn2144(m, aY)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ == 0 {
		goto e
	}
	bJ = aZ << 3
	if bJ+aZ == -17 {
		goto e
	}
	dP = bI
	dQ = bJ
	goto Z
A:
	Fn2144(m, j)
	a = m.M
	goto i
a:
	if p == -2 {
		goto al
	}
	if !(4294967293 < uint32(p+-1)) {
		Fn12726(m, k)
		a = m.M
	}
r:
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		goto B
	}
	Fn2144(m, n)
	a = m.M
B:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dJ {
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dK
	if dK != 0 {
		goto i
	}
	goto A
f:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto C
	}
	Fn2144(m, n)
	a = m.M
C:
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		goto p
	}
	Fn2144(m, j)
	a = m.M
	goto p
l:
	if 4294967293 < uint32(p+-1) {
		goto f
	}
	Fn12726(m, k)
	a = m.M
	goto f
am:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
	goto f
D:
	switch ed {
	default:
	case 1:
		goto an
	case 2:
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if eQ != 0 {
		goto ao
	}
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	if cl != 0 {
		bf = cl
		goto ap
	}
	eR = Fn8643(m)
	a = m.M
	bf = eR
ap:
	eS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(bf)))
	cm = *(*int32)(unsafe.Add(a, _consts[10]))
	if cm != 0 {
		ae = cm
		goto aq
	}
	eU = Fn8644(m)
	a = m.M
	ae = eU
aq:
	eV = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, eT)
	a = m.M
	eX = 0
	dV = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dV
	g0 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g0
	as = *(*int64)(unsafe.Add(a, uint32(ae+8)))
	at = as ^ base.I64_extend_i32_u(eW)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	N = (at<<(uint(c)%64) | at&d<<(uint(e)%64) | (at&f<<(uint(g)%64) | at&h<<(uint(i)%64)) | (int64(uint64(as)>>(uint(i)%64))&h | int64(uint64(as)>>(uint(g)%64))&f | (int64(uint64(as)>>(uint(e)%64))&d | int64(uint64(as)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	aR = N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64)))) ^ at*B
	dW = *(*int64)(unsafe.Add(a, uint32(ae)+56))
	C = aR ^ dW
	O = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	dX = *(*int64)(unsafe.Add(a, uint32(ae)+32))
	D = C*B ^ (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) ^ dX
	P = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	w = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ae)))
	aS = E ^ -1
	Q = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * aS
	aT = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_rotl(Q<<(uint(c)%64)|Q&d<<(uint(e)%64)|(Q&f<<(uint(g)%64)|Q&h<<(uint(i)%64))|(int64(uint64(Q)>>(uint(i)%64))&h|int64(uint64(Q)>>(uint(g)%64))&f|(int64(uint64(Q)>>(uint(e)%64))&d|int64(uint64(Q)>>(uint(c)%64))))^w*aT, w)
	dY = *(*int64)(unsafe.Add(a, uint32(ae)+48))
	F = aR ^ dY
	R = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	dZ = *(*int64)(unsafe.Add(a, uint32(ae)+40))
	G = F*B ^ (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) ^ dZ
	S = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	x = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ G*B
	T = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * aS
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_rotl(T<<(uint(c)%64)|T&d<<(uint(e)%64)|(T&f<<(uint(g)%64)|T&h<<(uint(i)%64))|(int64(uint64(T)>>(uint(i)%64))&h|int64(uint64(T)>>(uint(g)%64))&f|(int64(uint64(T)>>(uint(e)%64))&d|int64(uint64(T)>>(uint(c)%64))))^x*aT, x)
	H = aR ^ dZ
	U = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = dW ^ (H*B ^ (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))))
	V = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	y = V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64)))) ^ I*B
	W = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * aS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = base.I64_rotl(W<<(uint(c)%64)|W&d<<(uint(e)%64)|(W&f<<(uint(g)%64)|W&h<<(uint(i)%64))|(int64(uint64(W)>>(uint(i)%64))&h|int64(uint64(W)>>(uint(g)%64))&f|(int64(uint64(W)>>(uint(e)%64))&d|int64(uint64(W)>>(uint(c)%64))))^y*aT, y)
	J = aR ^ dX
	X = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = dY ^ (J*B ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))))
	Y = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	z = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ K*B
	Z = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^z*aT, z)
	eY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if eY != 0 {
		goto ar
	}
	cn = eX
as:
	co = au - cn
	if uint32(co) <= uint32(base.I32_wrap_i64(dV)) {
		goto at
	}
	eZ = Fn10345(m, b+296, co, u)
	a = m.M
at:
	if au == 0 {
		goto au
	}
	aC = eb + 64
	cp = au
av:
	e0 = *(*int32)(unsafe.Add(a, uint32(aC+-4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn10336(m, b+296, e0, e1)
	a = m.M
	cq = cp + -1
	if cq != 0 {
		aC = aC + 76
		cp = cq
		goto av
	}
au:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b))) = g6
ao:
	e2 = Fn10344(m, b, cd, cc)
	a = m.M
	if e2 != 0 {
		goto a
	}
	if p != -2 {
		goto aw
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= cr {
		o = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cr + 1
	o = k
s:
	if aW == 0 {
		goto ax
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == -1 {
		goto ay
	}
	if 1073741823 < aD {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
az:
	Fn9690(m, b+296, j)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto E
	}
	Fn2144(m, j)
	a = m.M
E:
	bh = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aV != cF {
		al = bh
		goto k
	}
	switch aV {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if fq != aj {
		al = bh
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	bi = 0
	if aj == bi {
		bl = bi
		goto F
	}
	bj = bF
	bk = fr
	cL = aj
aC:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cM != cN {
		goto aD
	}
	cO = 1
	cP = cL + -1
	if cP != 0 {
		bj = bj + cO
		bk = bk + cO
		cL = cP
		goto aC
	}
	bl = bi
F:
	al = base.B2i32(bl == 0)
k:
	switch cF {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
g:
	if al == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(ao)+37)) = uint8(ec)
	Fn10267(m, b+152, aW, b+108, ao)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch fy + 1 {
	case 0:
		goto G
	case 1:
		goto aG
	default:
	}
aH:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hk
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto H
	}
	Fn2144(m, o)
	a = m.M
	if p != -2 {
		goto l
	}
	goto j
h:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto I
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto I
	}
	Fn2144(m, n)
	a = m.M
I:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto i
	}
	goto A
ac:
	eD = base.B2i32(p != -2)
	if p != -2 {
		goto aI
	}
	Fn9641(m, b+296, k)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+304))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b5 == -1 {
		goto aJ
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gM
	eE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	goto j
ad:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto f
aK:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	az = b + 136
	bZ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ew = base.I32_div_u_s(bZ-a9, int32(72))
	if bZ == a9 {
		goto aL
	}
	ac = a9
	b0 = ew
aM:
	Fn9357(m, ac+16)
	a = m.M
	b1 = ac + 56
	ex = *(*int32)(unsafe.Add(a, uint32(b1)))
	if ex == -1 {
		goto aN
	}
	Fn9358(m, b1)
	a = m.M
aN:
	ey = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ey != -1 {
		goto aO
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[13]))
	if ez < eA {
		goto aP
	}
	Fn8601(m, aA)
	a = m.M
m:
	b4 = b0 + -1
	if b4 != 0 {
		ac = ac + 72
		b0 = b4
		goto aM
	}
aL:
	eB = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if eB == 0 {
		goto aQ
	}
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn12725(m, eC)
	a = m.M
aQ:
	goto h
af:
	a8 = q + 72
	goto q
aR:
	a8 = bL
	goto q
J:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bT
	bU = b + 296
	bV = 72
	base.MemoryCopy(m, bU, b+152, bV)
	Fn9357(m, u)
	a = m.M
	en = 0
	gC = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(u))) = gG
	base.MemoryCopy(m, b+224, bU, bV)
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 != eo {
		goto K
	}
	ep = m.G0
	ab = ep - 16
	m.G0 = ab
	a5 = 4
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bX = bW << 1
	if uint32(a5) < uint32(bX) {
		goto aS
	}
	a6 = a5
aT:
	Fn8635(m, ab+a5, bW, eq, a6, 8, 72)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if er != 1 {
		goto aU
	}
	es = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn8633(m, es, et)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ay = Fn12723(m, 48)
	a = m.M
	if ay == 0 {
		goto aK
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(ay))) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	bT = 1
	goto J
y:
	em = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bS = em + a1<<4
	gy = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(bS))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = gz
	bT = a1 + 1
	goto J
ai:
	a3 = bR
	goto aj
ak:
	el = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = el
	m.G0 = aa + 16
	goto y
K:
	a7 = 72
	ev = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, ev+a4*a7, b+224, a7)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a4 + 1
	bY = bM + -72
	if bY != 0 {
		q = q + a7
		bM = bY
		goto ae
	}
	goto aR
aS:
	a6 = bX
	goto aT
aU:
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = eu
	m.G0 = ab + 16
	goto K
aO:
	Fn9645(m, ac)
	a = m.M
	goto m
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b3
	if b3 != 0 {
		goto m
	}
	Fn2144(m, aA)
	a = m.M
	goto m
aJ:
	eG = Fn10344(m, bB, bb, ba)
	a = m.M
	if eG == 0 {
		cc = ba
		cd = bb
		goto D
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto h
	}
	Fn2144(m, k)
	a = m.M
	goto h
aI:
	eF = Fn10344(m, bB, k, s)
	a = m.M
	if eF == 0 {
		cc = s
		cd = k
		goto D
	}
	if 4294967293 < uint32(p+-1) {
		goto h
	}
	Fn12726(m, k)
	a = m.M
	goto h
an:
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ce + 1
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cf + 1
aW:
	Fn9690(m, b+224, j)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto L
	}
	Fn2144(m, j)
	a = m.M
L:
	aB = Fn12723(m, 48)
	a = m.M
	if aB == 0 {
		goto am
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(aB))) = gO
	eH = 0
	gP = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = gP
	gQ = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = gQ
	gR = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = gR
	gS = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(an))) = gT
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc != eI {
		goto M
	}
	eJ = m.G0
	ad = eJ - 16
	m.G0 = ad
	bd = 4
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	eK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = ci << 1
	if uint32(bd) < uint32(cj) {
		goto aX
	}
	be = bd
aY:
	Fn8635(m, ad+bd, ci, eK, be, 8, 72)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if eL != 1 {
		goto aZ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn8633(m, eM, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = eP + bc*72
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	gU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = gZ
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bc + ck
	goto a
aX:
	be = cj
	goto aY
aZ:
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = eO
	m.G0 = ad + 16
	goto M
ar:
	cn = int32(uint32(au) >> 1)
	goto as
aw:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if e3 == 0 {
		goto a0
	}
	if -1 < s {
		goto a1
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, e5, 16907809)
	a = m.M
	ap = e4
t:
	if ap != 0 {
		o = ap
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if uint32(s+-2) < 62 {
		goto a2
	}
	ct = Fn3049(m, k, s)
	a = m.M
	if ct != 0 {
		cC = ct
		goto N
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if k != 0 {
		cs = 0
		e6 = Fn3050(m, k, s, 1, cs, cs)
		a = m.M
		ap = e6
		goto t
	}
	if s == 0 {
		ap = 20275416
		goto t
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, e8, 16907861)
	a = m.M
	ap = e7
	goto t
a3:
	o = cC
	goto s
a4:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	goto a3
a2:
	e9 = 0
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = e9
	if cu != 0 {
		v = cu
		goto c
	}
	fa = 0
	cv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = fa
	if cv != 0 {
		v = cv
		goto c
	}
	fb = 0
	cw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fb
	if cw != 0 {
		v = cw
		goto c
	}
	fc = 0
	cx = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = fc
	if cx != 0 {
		v = cx
		goto c
	}
	fd = 0
	cy = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = fd
	if cy != 0 {
		v = cy
		goto c
	}
	fe = 0
	cz = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fe
	if cz != 0 {
		v = cz
		goto c
	}
	ff = 0
	cA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ff
	if cA != 0 {
		v = cA
		goto c
	}
	fg = 0
	cB = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = fg
	if cB != 0 {
		v = cB
		goto c
	}
	bg = Fn12722(m, 40)
	a = m.M
	if bg == 0 {
		goto a4
	}
	Fn11346(m, bg)
	a = m.M
	v = bg
c:
	fh = Fn11347(m, v, k, s, 0)
	a = m.M
	Fn11297(m, v)
	a = m.M
	cC = fh
	goto N
G:
	ar = b + 296
	f4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f5 = m.G0
	am = f5 - 48
	m.G0 = am
	f6 = Fn1807(m, f4, o, aN)
	a = m.M
	if -1 < f6 {
		d5 = 0
		goto a5
	}
	aO = Fn4125(m)
	a = m.M
	if aO == 0 {
		goto a6
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	f8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if f8 == 2 {
		goto a7
	}
	Fn8564(m, am+47)
	a = m.M
a7:
	f9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if f7 == f9 {
		goto a8
	}
	Fn8565(m, am+8, aO)
	a = m.M
a9:
	aP = am + 8
	hx = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hA
	d5 = 1
a5:
	*(*int64)(unsafe.Add(a, uint32(ar))) = d5
	dv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dw
	if dw != 0 {
		goto O
	}
	Fn2144(m, aN)
	a = m.M
O:
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dy
	if dy != 0 {
		goto P
	}
	Fn2144(m, o)
	a = m.M
P:
	m.G0 = am + 48
	ga = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ga == 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = d9
	hB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = d8
	hC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = d7
	hD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = d6
	hE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hE
	gb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gb
	if p != -2 {
		goto l
	}
	goto j
H:
	if p == -2 {
		goto j
	}
	goto l
Q:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
aG:
	dm = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if dn == 0 {
		goto ba
	}
	do = dn
	ai = dm
bb:
	Fn9357(m, ai+16)
	a = m.M
	dp = ai + 56
	fZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if fZ == -1 {
		goto bc
	}
	Fn9358(m, dp)
	a = m.M
bc:
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f0 != -1 {
		goto bd
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if f1 < f2 {
		goto be
	}
	Fn8601(m, aM)
	a = m.M
n:
	ds = do + -1
	if ds != 0 {
		do = ds
		ai = ai + 72
		goto bb
	}
ba:
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if f3 == 0 {
		goto bf
	}
	Fn12725(m, dm)
	a = m.M
bf:
	goto Q
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	c4 = c3 * 72
	c5 = aI + c4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	if c3 == 0 {
		bv = aI
		goto u
	}
	r = aI
	c6 = c4
bh:
	c7 = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if c7 == -2 {
		goto bi
	}
	hl = *(*int64)(unsafe.Add(a, uint32(r+60)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = hl
	fH = *(*int32)(unsafe.Add(a, uint32(r+68)))
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c7
	hm = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hs
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c8 + 1
bj:
	L = b + 224
	fI = m.G0
	af = fI - 16
	m.G0 = af
	Fn9690(m, af, j)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto R
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto R
	}
	Fn2144(m, j)
	a = m.M
R:
	db = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if db == -1 {
		goto bk
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)+64))
	if bq != db {
		goto bl
	}
	Fn10260(m, b+280)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = bq + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+60))
	dc = fJ + bq<<4
	ht = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = hu
bm:
	base.MemoryCopy(m, b+296, L, int32(72))
	m.G0 = af + 16
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if br != fK {
		goto S
	}
	fL = m.G0
	ag = fL - 16
	m.G0 = ag
	bs = 4
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	fM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	de = dd << 1
	if uint32(bs) < uint32(de) {
		goto bn
	}
	bt = bs
bo:
	Fn8635(m, ag+bs, dd, fM, bt, 8, 72)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if fN != 1 {
		goto bp
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn8633(m, fO, fP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+37)) = uint8(fE)
	Fn10267(m, b+152, aW, b+108, ao)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch fF + 1 {
	case 0:
		goto G
	case 1:
		goto bg
	default:
		goto aH
	}
ay:
	if 1073741823 < aD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
bq:
	Fn9690(m, b+296, j)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto T
	}
	Fn2144(m, j)
	a = m.M
T:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch fz {
	case 0:
		goto br
	case 1:
		goto bs
	default:
		goto b
	}
aA:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if fs != aj {
		al = bh
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+304))
	bm = 0
	if aj == bm {
		bp = bm
		goto U
	}
	bn = bF
	bo = ft
	cQ = aj
bt:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cR != cS {
		goto bu
	}
	cT = 1
	cU = cQ + -1
	if cU != 0 {
		bn = bn + cT
		bo = bo + cT
		cQ = cU
		goto bt
	}
	bp = bm
U:
	al = base.B2i32(bp == 0)
	goto k
aB:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	al = base.B2i32(bA == hf)
	goto k
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
bv:
	aq = b + 296
	fi = *(*int32)(unsafe.Add(a, uint32(bE)))
	fj = m.G0
	ak = fj - 48
	m.G0 = ak
	fk = Fn1807(m, fi, o, n)
	a = m.M
	if -1 < fk {
		d0 = 0
		goto bw
	}
	aE = Fn4125(m)
	a = m.M
	if aE == 0 {
		goto bx
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fm = *(*int32)(unsafe.Add(a, _consts[33]))
	if fm == 2 {
		goto by
	}
	Fn8564(m, ak+47)
	a = m.M
by:
	fn = *(*int32)(unsafe.Add(a, _consts[34]))
	if fl == fn {
		goto bz
	}
	Fn8565(m, ak+8, aE)
	a = m.M
bA:
	aF = ak + 8
	g7 = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ha
	d0 = 1
bw:
	*(*int64)(unsafe.Add(a, uint32(aq))) = d0
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto V
	}
	Fn2144(m, n)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto W
	}
	Fn2144(m, o)
	a = m.M
W:
	m.G0 = ak + 48
	fo = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if fo == 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = d4
	hb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = d3
	hc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = d2
	hd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = d1
	he = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = he
	fp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fp
	if p != -2 {
		goto l
	}
	goto j
bz:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8566(m, ak+8)
	a = m.M
	goto bA
aD:
	bl = cM - cN
	goto F
bu:
	bp = cR - cS
	goto U
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[13]))
	if fw < fx {
		goto bB
	}
	Fn8601(m, aG)
	a = m.M
	goto g
aE:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if fu == 0 {
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn12726(m, fv)
	a = m.M
	goto g
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cV {
		goto g
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cW
	if cW != 0 {
		goto g
	}
	Fn2144(m, aG)
	a = m.M
	goto g
bs:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[13]))
	if fC < fD {
		goto bC
	}
	Fn8601(m, aH)
	a = m.M
	goto b
br:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if fA == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn12726(m, fB)
	a = m.M
	goto b
bC:
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto b
	}
	Fn2144(m, aH)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	aK = b + 112
	dg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fS = base.I32_div_u_s(dg-bw, int32(72))
	if dg == bw {
		goto bD
	}
	ah = bw
	dh = fS
bE:
	Fn9357(m, ah+16)
	a = m.M
	di = ah + 56
	fT = *(*int32)(unsafe.Add(a, uint32(di)))
	if fT == -1 {
		goto bF
	}
	Fn9358(m, di)
	a = m.M
bF:
	fU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fU != -1 {
		goto bG
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[13]))
	if fV < fW {
		goto bH
	}
	Fn8601(m, aL)
	a = m.M
o:
	dl = dh + -1
	if dl != 0 {
		ah = ah + 72
		dh = dl
		goto bE
	}
bD:
	fX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if fX == 0 {
		goto bI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fn12725(m, fY)
	a = m.M
bI:
	goto Q
bi:
	bv = r + 72
	goto u
bJ:
	bv = c5
	goto u
bK:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aJ = Fn12722(m, 48)
	a = m.M
	if aJ == 0 {
		goto bK
	}
	hv = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = hw
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = 3
	goto bm
S:
	bu = 72
	fR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, fR+br*bu, b+296, bu)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br + 1
	df = c6 + -72
	if df != 0 {
		r = r + bu
		c6 = df
		goto bh
	}
	goto bJ
bn:
	bt = de
	goto bo
bp:
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fQ
	m.G0 = ag + 16
	goto S
bG:
	Fn9645(m, ah)
	a = m.M
	goto o
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dj {
		goto o
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dk
	if dk != 0 {
		goto o
	}
	Fn2144(m, aL)
	a = m.M
	goto o
bd:
	Fn9645(m, ai)
	a = m.M
	goto n
be:
	dq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dr
	if dr != 0 {
		goto n
	}
	Fn2144(m, aM)
	a = m.M
	goto n
a8:
	Fn8570(m, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8566(m, am+8)
	a = m.M
	goto a9
al:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto r
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
	goto r
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[13]))
	if gf < gg {
		goto bL
	}
	Fn8601(m, aQ)
	a = m.M
	goto d
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if gd == 0 {
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn12725(m, ge)
	a = m.M
	goto d
bL:
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto d
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		goto d
	}
	Fn2144(m, aQ)
	a = m.M
	goto d
}
func Fn11282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, gi, b, c1, gj, a4, a5, al, a6, aI, am, gk, a7, a8, an, a9 int32
	var aJ, ao, gl, aK, ba, ap, aL, aM, S, gm, gn, gp, gq, gr, bI, c2 int32
	var bJ, gs, gt, bK, bb, c3, gu, ax, bL, c4, c5, bM, gv, gw, bc, bd int32
	var gx, gy, c6, T, c7, c8, c9, da, db, bN, dc, gz, dd, gA, U, de int32
	var gB, bO, gC, gD, df, gE, aq, gF, gG, gH, dg, gI, bP, bQ, j, gJ int32
	var ay, dh, bR, q, gK, k, di, be, gL, bf, gM, az, gN, dj, bS, dk int32
	var dl, aN, dm, gO, dn, gP, gQ, do, ar, bT, dp, bg, B, dq, bU, dr int32
	var gR, ds, dt, gS, du, gT, dv, gU, dw, gV, dx, gW, dy, gX, dz, gY int32
	var dA, gZ, dB, bV, r, dC, g0, bW, V, dD, bX, bY, g1, bZ, dE, dF int32
	var b0, dG, g2, g3, g4, g5, aO, dH, g6, b1, g7, bh, dI, dJ, dK, dL int32
	var dM, l, g8, C, b2, aA, dN, aB, dO, b3, W, dP, b4, g9, ha, dQ int32
	var b5, b6, dR, dS, bi, dT, hb, dU, hc, hd, b7, dV, bj, D, dW, b8 int32
	var dX, he, dY, dZ, hf, d0, hg, d1, hh, d2, hi, d3, hj, d4, hk, d5 int32
	var hl, d6, hm, d7, b9, s, d8, hn, ca, X, cb, cc, ho, cd, d9, ea int32
	var ce, eb, hp, hq, hr, hs, aP, ec, ht, cf, hu, bk, ed, ee, ef, eg int32
	var eh, ei, hv, hw, ej, ek, hx, hy, el, hz, em, en, eo, ep, bl, bm int32
	var hA, hB, eq, as, er, es, et, eu, cg, ev, hC, ew, hD, ch, ex, bn int32
	var bo, bp, bq, br, ey, ez, aQ, aR, aS, aT, aU, eA, eB, ci, eC, cj int32
	var eD, ck, cl, eE, cm, eF, eG, cn, eH, eI, eJ, hE, hF, eK, eL, hG int32
	var bs, co, eM, eN, eO, t, n, u, v, w, cp, eP, cq, cr, cs, eQ int32
	var eR, ct, eS, eT, cu, eU, eV, eW, hH, hI, eX, eY, hJ, hK, eZ, e0 int32
	var e1, e2, e3, e4, e5, hL, hM, hN, cv, e6, hO, E, bt, e7, hP, cw int32
	var hQ, e8, hR, hS, cx, e9, fa, hT, cy, fb, fc, fd, aC, aD, fe, aE int32
	var ff, cz, bu, fg, aV, aW, fh, cA, fi, fj, hU, hV, hW, fk, hX, fl int32
	var fm, hY, fn, bv, fo, hZ, cB, h0, h1, h2, fp, cC, fq, h3, cD, fr int32
	var at, au, av, bw, aF, bx, h4, h5, fs, cE, cF, ft, cG, fu, fv, fw int32
	var fx, fy, cH, fz, cI, fA, fB, fC, by, h6, h7, h8, h9, ia, bz, ib int32
	var fD, ic, o, id, ie, ig, ih, fE, ii, fF, cJ, fG, bA, F, fH, cK int32
	var fI, ij, fJ, fK, ik, fL, il, fM, im, fN, in, fO, io, fP, ip, fQ int32
	var iq, fR, ir, fS, cL, x, fT, is, cM, fU, cN, cO, it, cP, iu, cQ int32
	var iv, cR, iw, fV, fW, aG, aH, cS, fX, ix, cT, iy, cU, iz, fY, fZ int32
	var aX, aY, cV, f0, iA, cW, iB, cX, iC, f1, f2, aZ, a0 int32
	var f3, f4, iD, iE, a1, a2, c, d, e, f, g, h, i, G, Y, H int64
	var bB, f5, I, Z, f6, J, aa, y, K, bC, ab, bD, f7, L, ac, f8 int64
	var N, ad, z, ae, O, af, P, ag, A, ah, Q, ai, R, aj, p, ak int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, bE, f9, ga, iN, iO, iP, iQ, a3 int64
	var gb, gc, gd, iR, cY, iS, ge, gf, bF, cZ, iT, c0, iU, gg, gh, bG int64
	var iV, iW, bH, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb int64
	_, _, _, _, _, _, _ = gk, gl, gm, gH, iw, iz, iC
	aw = 0
	f3 = 0
	gi = m.G0
	b = gi - 192
	m.G0 = b
	c1 = l2 & 255
	switch c1 + -91 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto aa
	case 11:
		goto ab
	case 19:
		goto ac
	case 25:
		goto ad
	case 32:
		goto ae
	default:
	}
	if c1 == 34 {
		goto af
	}
aa:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11298(m, l0, l1+12, l2, gj)
	a = m.M
a:
	m.G0 = b + 192
	return
l:
	if uint32(al) < uint32(am) {
		goto ag
	}
	cV = al
ah:
	if uint32(am) <= uint32(al) {
		goto x
	}
	f0 = 10
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(a6+al))))
	if iA != 117 {
		aZ = f0
		a0 = al
		goto i
	}
	cW = a4 + 2
	if uint32(am) <= uint32(cW) {
		goto x
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(a6+cW))))
	if iB != 108 {
		aZ = f0
		a0 = cW
		goto i
	}
	if uint32(am) <= uint32(aI) {
		aZ = 6
		a0 = cV
		goto i
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a6+aI))))
	iC = base.B2i32(cX == 108)
	if cX == 108 {
		goto ai
	}
	f1 = 10
aj:
	if cX == 108 {
		goto ak
	}
	f2 = aI
al:
	aZ = f1
	a0 = f2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	goto a
m:
	if uint32(an) < uint32(ao) {
		goto am
	}
	cS = an
an:
	if uint32(ao) <= uint32(an) {
		goto y
	}
	fX = 10
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(a9+an))))
	if ix != 114 {
		aX = fX
		aY = an
		goto j
	}
	cT = a7 + 2
	if uint32(ao) <= uint32(cT) {
		goto y
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(a9+cT))))
	if iy != 117 {
		aX = fX
		aY = cT
		goto j
	}
	if uint32(ao) <= uint32(aJ) {
		aX = 6
		aY = cS
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+aJ))))
	iz = base.B2i32(cU == 101)
	if cU == 101 {
		goto ao
	}
	fY = 10
ap:
	if cU == 101 {
		goto aq
	}
	fZ = aJ
ar:
	aX = fY
	aY = fZ
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto a
n:
	if uint32(ap) < uint32(S) {
		goto as
	}
	cN = ap
at:
	if uint32(S) <= uint32(ap) {
		goto o
	}
	cO = 10
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ap))))
	if it != 97 {
		aG = cO
		aH = ap
		goto h
	}
	cP = aK + 2
	if uint32(S) <= uint32(cP) {
		goto o
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cP))))
	if iu != 108 {
		aG = cO
		aH = cP
		goto h
	}
	cQ = aK + 3
	if uint32(S) <= uint32(cQ) {
		goto o
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cQ))))
	if iv != 115 {
		aG = cO
		aH = cQ
		goto h
	}
	if uint32(S) <= uint32(aM) {
		aG = 6
		aH = cN
		goto h
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aM))))
	iw = base.B2i32(cR == 101)
	if cR == 101 {
		goto au
	}
	fV = 10
av:
	if cR == 101 {
		goto aw
	}
	fW = aM
ax:
	aG = fV
	aH = fW
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto a
z:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jb
	ii = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fE
	fF = l1 + 24
	cJ = b + 8
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	F = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(F+-2) < 62 {
		goto ay
	}
	if fG&1 != 0 {
		goto az
	}
	fH = Fn3049(m, bA, F)
	a = m.M
	if fH != 0 {
		cM = fH
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if bL != 93 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ax + 1
	e1 = 0
	e2 = Fn1558(m, e1)
	a = m.M
	if e2 == e1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cp == 0 {
		goto aC
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eP == 0 {
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iT = *(*int64)(unsafe.Add(a, uint32(cq)))
	cr = cq
	cs = cq + 8
	eQ = eP
	c0 = (iT ^ -1) & -9187201950435737472
aE:
	if c0 != 0 {
		cu = cr
		eU = cs
		bG = c0
		goto aF
	}
	eR = cr
	ct = cs
aG:
	eS = ct + 8
	eT = eR + -96
	iU = *(*int64)(unsafe.Add(a, uint32(ct)))
	gg = -9187201950435737472
	gh = iU & gg
	if gh == gg {
		eR = eT
		ct = eS
		goto aG
	}
	cu = eT
	eU = eS
	bG = gh ^ -9187201950435737472
aF:
	eV = 0
	eW = cu + (eV-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG)))>>3))*12
	hH = *(*int32)(unsafe.Add(a, uint32(eW+-12)))
	if hH != eV {
		hI = *(*int32)(unsafe.Add(a, uint32(eW+-8)))
		Fn12726(m, hI)
		a = m.M
	}
	eX = eQ + -1
	if eX != 0 {
		cr = cu
		cs = eU
		eQ = eX
		c0 = (bG + -1) & bG
		goto aE
	}
aD:
	eY = cp * 12 & -8
	if eY+cp != -25 {
		hJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn12726(m, hJ-eY+-16)
		a = m.M
	}
aC:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hK == 0 {
		goto B
	}
	if 9 < uint32(n) {
		goto B
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	eZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eZ {
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
	if e0 != 0 {
		goto a
	}
	Fn2144(m, U)
	a = m.M
	goto a
C:
	t = eM
	n = eN
	u = eO
	v = base.I32_wrap_i64(int64(uint64(cZ) >> 32))
	w = base.I32_wrap_i64(cZ)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eM = bs
	cZ = p
	eN = co
	eO = aw
	goto C
aH:
	bs = ay
	co = 17
	goto q
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ci == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eC == 0 {
		goto aI
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iR = *(*int64)(unsafe.Add(a, uint32(cj)))
	eD = eC
	ck = cj
	cl = cj + 8
	cY = (iR ^ -1) & -9187201950435737472
aJ:
	if cY != 0 {
		cn = ck
		eH = cl
		bF = cY
		goto aK
	}
	eE = ck
	cm = cl
aL:
	eF = cm + 8
	eG = eE + -96
	iS = *(*int64)(unsafe.Add(a, uint32(cm)))
	ge = -9187201950435737472
	gf = iS & ge
	if gf == ge {
		eE = eG
		cm = eF
		goto aL
	}
	cn = eG
	eH = eF
	bF = gf ^ -9187201950435737472
aK:
	eI = 0
	eJ = cn + (eI-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF)))>>3))*12
	hE = *(*int32)(unsafe.Add(a, uint32(eJ+-12)))
	if hE != eI {
		hF = *(*int32)(unsafe.Add(a, uint32(eJ+-8)))
		Fn12726(m, hF)
		a = m.M
	}
	eK = eD + -1
	if eK != 0 {
		eD = eK
		ck = cn
		cl = eH
		cY = (bF + -1) & bF
		goto aJ
	}
aI:
	eL = ci * 12 & -8
	if eL+ci == -25 {
		goto k
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn12726(m, hG-eL+-16)
	a = m.M
	goto k
D:
	if dh != 125 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay + 1
	goto r
s:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eA {
		t = aQ
		n = aR
		u = aS
		v = aT
		w = aU
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eB
	if eB != 0 {
		t = aQ
		n = aR
		u = aS
		v = aT
		w = aU
		goto b
	}
	Fn2144(m, V)
	a = m.M
	t = aQ
	n = aR
	u = aS
	v = aT
	w = aU
	goto b
E:
	ey = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ey {
		t = bn
		n = bo
		u = bp
		v = bq
		w = br
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ez
	if ez != 0 {
		t = bn
		n = bo
		u = bp
		v = bq
		w = br
		goto b
	}
	Fn2144(m, X)
	a = m.M
	t = bn
	n = bo
	u = bp
	v = bq
	w = br
	goto b
F:
	bn = ex
	bo = 6
	bp = bi
	bq = ar
	br = aw
	goto E
aM:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	eo = 0
	ep = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	if bm == ep {
		goto aP
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35]))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36]))) = hB + -1
	Fn2197(m, bm)
	a = m.M
	as = bm
aQ:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = 0
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	es = *(*int32)(unsafe.Add(a, uint32(er+3836)))
	et = es + 4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	cg = as + -8
	*(*int32)(unsafe.Add(a, uint32(eu))) = cg
	ev = as + -4
	hC = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu | hC&3
	*(*int32)(unsafe.Add(a, uint32(as+16))) = eo
	*(*int32)(unsafe.Add(a, uint32(as+8))) = eo
	ew = er + 3824
	hD = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hD + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = es
	*(*int32)(unsafe.Add(a, uint32(et))) = cg
	ch = as
aR:
	if ch == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	goto a
aS:
	en = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	gd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = en
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
aT:
	hz = *(*int32)(unsafe.Add(a, uint32(aL+ap)))
	if hz != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ba
	em = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < em {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = em + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aV:
	ek = a9 + an
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ek+2))))
	if hx|hy<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a8
	el = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < el {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = el + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aX:
	ei = a6 + al
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ei+2))))
	if hv|hw<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a5
	ej = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < ej {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ej + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ae:
	gw = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	if bd == gw {
		goto aZ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40]))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41]))) = gy + -1
	Fn2197(m, bd)
	a = m.M
	T = bd
a0:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+3836)))
	da = c9 + 4
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bN = T + -8
	*(*int32)(unsafe.Add(a, uint32(db))) = bN
	dc = T + -4
	gz = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = db | gz&3
	*(*int32)(unsafe.Add(a, uint32(T+28))) = c7
	*(*int32)(unsafe.Add(a, uint32(T+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(T+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(T+8))) = c7
	dd = c8 + 3824
	gA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = gA + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = c9
	*(*int32)(unsafe.Add(a, uint32(da))) = bN
	U = T
a1:
	if U == 0 {
		goto aN
	}
	de = *(*int32)(unsafe.Add(a, _consts[9]))
	if de != 0 {
		bO = de
		goto a2
	}
	gB = Fn8643(m)
	a = m.M
	bO = gB
a2:
	gC = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(bO)))
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	if df != 0 {
		aq = df
		goto a3
	}
	gE = Fn8644(m)
	a = m.M
	aq = gE
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, gD)
	a = m.M
	gH = 0
	iD = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iD
	iE = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iE
	a1 = *(*int64)(unsafe.Add(a, uint32(aq+8)))
	a2 = a1 ^ base.I64_extend_i32_u(gG)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	G = -6364136223846793006
	Y = (a2<<(uint(c)%64) | a2&d<<(uint(e)%64) | (a2&f<<(uint(g)%64) | a2&h<<(uint(i)%64)) | (int64(uint64(a1)>>(uint(i)%64))&h | int64(uint64(a1)>>(uint(g)%64))&f | (int64(uint64(a1)>>(uint(e)%64))&d | int64(uint64(a1)>>(uint(c)%64))))) * G
	H = 3278503208170049880
	bB = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ a2*H
	f5 = *(*int64)(unsafe.Add(a, uint32(aq)+56))
	I = bB ^ f5
	Z = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * G
	f6 = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	J = I*H ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) ^ f6
	aa = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * G
	y = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ J*H
	K = *(*int64)(unsafe.Add(a, uint32(aq)))
	bC = K ^ -1
	ab = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bC
	bD = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^y*bD, y)
	f7 = *(*int64)(unsafe.Add(a, uint32(aq)+48))
	L = bB ^ f7
	ac = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * G
	f8 = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	N = L*H ^ (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) ^ f8
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * G
	z = ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64)))) ^ N*H
	ae = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(ae<<(uint(c)%64)|ae&d<<(uint(e)%64)|(ae&f<<(uint(g)%64)|ae&h<<(uint(i)%64))|(int64(uint64(ae)>>(uint(i)%64))&h|int64(uint64(ae)>>(uint(g)%64))&f|(int64(uint64(ae)>>(uint(e)%64))&d|int64(uint64(ae)>>(uint(c)%64))))^z*bD, z)
	O = bB ^ f8
	af = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * G
	P = f5 ^ (O*H ^ (af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))))
	ag = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * G
	A = ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64)))) ^ P*H
	ah = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(ah<<(uint(c)%64)|ah&d<<(uint(e)%64)|(ah&f<<(uint(g)%64)|ah&h<<(uint(i)%64))|(int64(uint64(ah)>>(uint(i)%64))&h|int64(uint64(ah)>>(uint(g)%64))&f|(int64(uint64(ah)>>(uint(e)%64))&d|int64(uint64(ah)>>(uint(c)%64))))^A*bD, A)
	Q = bB ^ f6
	ai = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * G
	R = f7 ^ (Q*H ^ (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))))
	aj = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * G
	p = aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64)))) ^ R*H
	ak = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ak<<(uint(c)%64)|ak&d<<(uint(e)%64)|(ak&f<<(uint(g)%64)|ak&h<<(uint(i)%64))|(int64(uint64(ak)>>(uint(i)%64))&h|int64(uint64(ak)>>(uint(g)%64))&f|(int64(uint64(ak)>>(uint(e)%64))&d|int64(uint64(ak)>>(uint(c)%64))))^p*bD, p)
	dg = 4
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = gI + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) <= uint32(bP) {
		bs = bP
		co = dg
		goto q
	}
	j = l1 + 12
	gJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = bP
a4:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+ay))))
	bR = dh + -9
	if 25 < uint32(bR) {
		goto D
	}
	if int32(1)<<(uint(bR)%32)&8388627 != 0 {
		goto a5
	}
	if bR != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	q = b + 64
	gK = m.G0
	k = gK - 48
	m.G0 = k
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, di, be, gL, l1, 0)
	a = m.M
	iF = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iG
	bf = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gM != 1 {
		goto a6
	}
	iH = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = iI
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bf
G:
	m.G0 = k + 48
	dl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != -1 {
		eM = dl
		cZ = bE
		eN = dm
		eO = aN
		goto C
	}
	if aN == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bE
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+64, b+128, base.I32_wrap_i64(bE), base.I32_wrap_i64(int64(uint64(bE)>>32)), gO)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn == -1 {
		goto a7
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = gP
	n = dn
	u = gQ
	v = base.I32_wrap_i64(int64(uint64(f9) >> 32))
	w = base.I32_wrap_i64(f9)
	goto b
Z:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = gt + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bb) <= uint32(bK) {
		bM = bK
		goto a8
	}
	c3 = b + 116
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = bK
a9:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(gu+ax))))
	c4 = bL + -9
	if 23 < uint32(c4) {
		goto A
	}
	if int32(1)<<(uint(c4)%32)&8388627 == 0 {
		goto A
	}
	c5 = ax + 1
	if bb != c5 {
		ax = c5
		goto a9
	}
	bM = bb
a8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gv != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
af:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+128, gn, gp, gq, l1, base.B2i32(gr == 2))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gs != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	fE = c2
	goto z
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ba = aK + 5
	ap = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = aK + 4
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gm = base.B2i32(uint32(S) <= uint32(aM))
	if uint32(S) <= uint32(aM) {
		goto n
	}
	if uint32(ap) <= uint32(ba) {
		goto aT
	}
	goto n
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a8 = a7 + 4
	an = a7 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = a7 + 3
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gl = base.B2i32(uint32(ao) <= uint32(aJ))
	if uint32(ao) <= uint32(aJ) {
		goto m
	}
	if uint32(an) <= uint32(a8) {
		goto aV
	}
	goto m
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = a4 + 4
	al = a4 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = a4 + 3
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gk = base.B2i32(uint32(am) <= uint32(aI))
	if uint32(am) <= uint32(aI) {
		goto l
	}
	if uint32(al) <= uint32(a5) {
		goto aX
	}
	goto l
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if bJ != -1 {
		goto aS
	}
	fE = bI
	goto z
aZ:
	c6 = Fn4220(m, 20190240)
	a = m.M
	if c6 != 0 {
		T = c6
		goto a0
	}
	Fn1777(m, 20193444)
	a = m.M
	U = 0
	goto a1
a7:
	ar = l1 + 24
	bT = b + 176
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	B = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(B+-2) < 62 {
		goto bb
	}
	if dp&1 != 0 {
		goto bc
	}
	dq = Fn3049(m, bg, B)
	a = m.M
	if dq != 0 {
		bW = dq
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bs = bQ
	co = dg
	goto q
a5:
	do = ay + 1
	if bQ != do {
		ay = do
		goto a4
	}
	goto bd
a6:
	iJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iK
	if uint32(be) <= uint32(bf) {
		bS = bf
		goto H
	}
	az = bf
be:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(di+az))))
	switch gN + -9 {
	case 0, 1, 4, 23:
		goto bf
	default:
	case 49:
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	dk = az
bh:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	goto G
bg:
	iL = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = iM
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az + 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	dk = bS
	goto bh
bi:
	bS = be
	goto H
bf:
	dj = az + 1
	if be != dj {
		az = dj
		goto be
	}
	goto bi
I:
	dD = 6
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bX) < uint32(bY) {
		goto bj
	}
	aQ = bX
	aR = dD
	aS = aN
	aT = ar
	aU = aw
	goto s
bk:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = bW
	goto I
bb:
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dt != 0 {
		dC = dt
		goto bl
	}
	gS = 0
	du = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gS
	if du != 0 {
		r = du
		goto c
	}
	gT = 0
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gT
	if dv != 0 {
		r = dv
		goto c
	}
	gU = 0
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gU
	if dw != 0 {
		r = dw
		goto c
	}
	gV = 0
	dx = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gV
	if dx != 0 {
		r = dx
		goto c
	}
	gW = 0
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = gW
	if dy != 0 {
		r = dy
		goto c
	}
	gX = 0
	dz = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gX
	if dz != 0 {
		r = dz
		goto c
	}
	gY = 0
	dA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = gY
	if dA != 0 {
		r = dA
		goto c
	}
	gZ = 0
	dB = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = gZ
	if dB != 0 {
		r = dB
		goto c
	}
	bV = Fn12722(m, 40)
	a = m.M
	if bV == 0 {
		goto bk
	}
	Fn11346(m, bV)
	a = m.M
	r = bV
c:
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	dC = r
bl:
	g0 = Fn11347(m, dC, bg, B, dp&1)
	a = m.M
	bW = g0
	goto t
bc:
	if uint32(B) < 2 {
		goto bm
	}
	bU = Fn3042(m, B, 127)
	a = m.M
	if bU == 0 {
		goto bn
	}
	dr = Fn3222(m, bU)
	a = m.M
	if B == 0 {
		goto bo
	}
	base.MemoryCopy(m, dr, bg, B)
bo:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(dr+B))) = uint8(gR)
	V = bU
	goto I
bn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	ds = Fn3049(m, bg, B)
	a = m.M
	if ds != 0 {
		bW = ds
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = bX
bp:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g1+bZ))))
	dF = dE + -9
	if 23 < uint32(dF) {
		goto bq
	}
	if int32(1)<<(uint(dF)%32)&8388627 != 0 {
		goto br
	}
bq:
	b0 = b + 64
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dG == 0 {
		goto bs
	}
	g2 = dG + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g2)
	Fn11282(m, b0, l1, dE)
	a = m.M
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	g4 = g3 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g4)
bt:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dH != -1 {
		ga = *(*int64)(unsafe.Add(a, uint32(b)+72))
		g6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aQ = g6
		aR = dH
		aS = aO
		aT = base.I32_wrap_i64(int64(uint64(ga) >> 32))
		aU = base.I32_wrap_i64(ga)
		goto s
	}
	g7 = m.G0
	bh = g7 - 16
	m.G0 = bh
	dI = Fn1807(m, U, V, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dI
	if dI == -1 {
		goto bu
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dK
	if dK != 0 {
		goto J
	}
	Fn2144(m, aO)
	a = m.M
J:
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto K
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto K
	}
	Fn2144(m, V)
	a = m.M
K:
	m.G0 = bh + 16
bv:
	l = b + 64
	g8 = m.G0
	C = g8 - 32
	m.G0 = C
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aA) <= uint32(b2) {
		dR = b2
		goto L
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = b2
bw:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+aB))))
	switch dO + -9 {
	case 0, 1, 4, 23:
		goto bx
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto by
	case 35:
		goto bz
	default:
	}
	if dO == 125 {
		goto bA
	}
by:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
f:
	m.G0 = C + 32
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dT == -1 {
		goto bB
	}
	t = dS
	n = dT
	u = bi
	v = base.I32_wrap_i64(int64(uint64(a3) >> 32))
	w = base.I32_wrap_i64(a3)
	goto b
bC:
	aQ = bY
	aR = dD
	aS = aN
	aT = ar
	aU = aw
	goto s
br:
	b1 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b1
	if bY != b1 {
		bZ = b1
		goto bp
	}
	goto bC
bs:
	*(*int32)(unsafe.Add(a, uint32(b0))) = 22
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = g5
	goto bt
bu:
	Fn11345(m, bh+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if dP == 125 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto f
bE:
	dR = aA
	goto L
bx:
	b6 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	if aA != b6 {
		aB = b6
		goto bw
	}
	goto bE
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB + 1
	goto f
bz:
	b3 = aB + 1
	if uint32(aA) <= uint32(b3) {
		b5 = b3
		goto N
	}
	W = b3
bF:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dN+W))))
	b4 = dP + -9
	if 25 < uint32(b4) {
		goto M
	}
	if int32(1)<<(uint(b4)%32)&8388627 != 0 {
		goto bG
	}
	if b4 != 25 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	Fn11300(m, C+12, j, l1)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if g9 != -1 {
		ha = *(*int32)(unsafe.Add(a, uint32(C)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = ha
		iN = *(*int64)(unsafe.Add(a, uint32(C)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(C)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = iO
		goto f
	}
	iP = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b5
	goto f
bH:
	b5 = aA
	goto N
bG:
	dQ = W + 1
	if uint32(dQ) < uint32(aA) {
		W = dQ
		goto bF
	}
	goto bH
bD:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto f
bB:
	if bi == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a3
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+64, b+128, base.I32_wrap_i64(a3), base.I32_wrap_i64(int64(uint64(a3)>>32)), hb)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dU != -1 {
		gb = *(*int64)(unsafe.Add(a, uint32(b)+72))
		hc = *(*int32)(unsafe.Add(a, uint32(b)+80))
		hd = *(*int32)(unsafe.Add(a, uint32(b)+68))
		t = hc
		n = dU
		u = hd
		v = base.I32_wrap_i64(int64(uint64(gb) >> 32))
		w = base.I32_wrap_i64(gb)
		goto b
	}
	b7 = b + 24
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if uint32(D+-2) < 62 {
		goto bI
	}
	if dV&1 != 0 {
		goto bJ
	}
	dW = Fn3049(m, bj, D)
	a = m.M
	if dW != 0 {
		ca = dW
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cb) < uint32(cc) {
		goto bK
	}
	ex = cb
	goto F
bL:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = ca
	goto O
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dZ != 0 {
		d8 = dZ
		goto bM
	}
	hf = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hf
	if d0 != 0 {
		s = d0
		goto d
	}
	hg = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hg
	if d1 != 0 {
		s = d1
		goto d
	}
	hh = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = hh
	if d2 != 0 {
		s = d2
		goto d
	}
	hi = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = hi
	if d3 != 0 {
		s = d3
		goto d
	}
	hj = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = hj
	if d4 != 0 {
		s = d4
		goto d
	}
	hk = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = hk
	if d5 != 0 {
		s = d5
		goto d
	}
	hl = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = hl
	if d6 != 0 {
		s = d6
		goto d
	}
	hm = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = hm
	if d7 != 0 {
		s = d7
		goto d
	}
	b9 = Fn12722(m, 40)
	a = m.M
	if b9 == 0 {
		goto bL
	}
	Fn11346(m, b9)
	a = m.M
	s = b9
d:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	d8 = s
bM:
	hn = Fn11347(m, d8, bj, D, dV&1)
	a = m.M
	ca = hn
	goto u
bJ:
	if uint32(D) < 2 {
		goto bN
	}
	b8 = Fn3042(m, D, 127)
	a = m.M
	if b8 == 0 {
		goto bO
	}
	dX = Fn3222(m, b8)
	a = m.M
	if D == 0 {
		goto bP
	}
	base.MemoryCopy(m, dX, bj, D)
bP:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(dX+D))) = uint8(he)
	X = b8
	goto O
bO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dY = Fn3049(m, bj, D)
	a = m.M
	if dY != 0 {
		ca = dY
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ho = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = cb
bQ:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ho+cd))))
	ea = d9 + -9
	if 23 < uint32(ea) {
		goto bR
	}
	if int32(1)<<(uint(ea)%32)&8388627 != 0 {
		goto bS
	}
bR:
	ce = b + 64
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eb == 0 {
		goto bT
	}
	hp = eb + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hp)
	Fn11282(m, ce, l1, d9)
	a = m.M
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hr = hq + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hr)
bU:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ec != -1 {
		gc = *(*int64)(unsafe.Add(a, uint32(b)+72))
		ht = *(*int32)(unsafe.Add(a, uint32(b)+80))
		bn = ht
		bo = ec
		bp = aP
		bq = base.I32_wrap_i64(int64(uint64(gc) >> 32))
		br = base.I32_wrap_i64(gc)
		goto E
	}
	hu = m.G0
	bk = hu - 16
	m.G0 = bk
	ed = Fn1807(m, U, X, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ed
	if ed == -1 {
		goto bV
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto P
	}
	Fn2144(m, aP)
	a = m.M
P:
	eg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eg {
		goto Q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eh
	if eh != 0 {
		goto Q
	}
	Fn2144(m, X)
	a = m.M
Q:
	m.G0 = bk + 16
	goto bv
bW:
	ex = cc
	goto F
bS:
	cf = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cf
	if cc != cf {
		cd = cf
		goto bQ
	}
	goto bW
bT:
	*(*int32)(unsafe.Add(a, uint32(ce))) = 22
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = hs
	goto bU
bV:
	Fn11345(m, bk+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ch = ep
	goto aR
aP:
	eq = Fn4220(m, 20187664)
	a = m.M
	if eq == 0 {
		goto bX
	}
	as = eq
	goto aQ
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ax
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if e4 != 0 {
		goto bY
	}
	bw = ax
	aF = 22
	bx = bb
	bH = f3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if h4 == 0 {
		goto R
	}
	if 9 < uint32(aF) {
		goto R
	}
	if int32(1)<<(uint(aF)%32)&888 != 0 {
		goto bZ
	}
R:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h5
	iX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iY
	fs = b + 24
	cE = *(*int32)(unsafe.Add(a, uint32(fs)+36))
	if 8 < uint32(cE) {
		goto b0
	}
	if cE == 0 {
		goto S
	}
	cF = b + 28
	ft = cE
b1:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	fu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fu {
		goto T
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fv
	if fv != 0 {
		goto T
	}
	Fn2144(m, cG)
	a = m.M
T:
	fw = ft + -1
	if fw != 0 {
		cF = cF + 4
		ft = fw
		goto b1
	}
S:
	goto a
aB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i3
	Fn11309(m, b+64, b+128)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ia == 0 {
		goto b2
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i7
	bz = b + 108
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fD = 0
	ic = m.G0
	o = ic - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	id = Fn8814(m, b+128, o+12)
	a = m.M
	if id == fD {
		goto b3
	}
	Fn8600(m, 20089860, 55, o+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	e5 = -1
	hL = e4 + e5
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hL)
	Fn11282(m, b+128, l1, bL)
	a = m.M
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hN = hM + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hN)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e6 != e5 {
		hO = *(*int32)(unsafe.Add(a, uint32(b)+144))
		iV = *(*int64)(unsafe.Add(a, uint32(b)+136))
		bw = hO
		aF = e6
		bx = cv
		bH = iV
		goto v
	}
	E = b + 24
	bt = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if uint32(bt) < 9 {
		goto b4
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if e7 != bt {
		cw = e7
		goto b5
	}
	Fn11307(m, E)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = hP
b5:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cw + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(hQ+cw<<2))) = cv
b6:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cy) < uint32(fb) {
		goto b7
	}
	at = cy
	au = 3
	av = aw
g:
	bw = at
	aF = au
	bx = av&255<<8 | 1
	bH = f3
	goto v
b4:
	e8 = b + 28
	if bt == 8 {
		goto b8
	}
	cx = b + 60
	e9 = bt
	fa = e8
b9:
	*(*int32)(unsafe.Add(a, uint32(fa+e9<<2))) = cv
	hT = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = hT + 1
	goto b6
b8:
	Fn11307(m, E)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = e8
	e9 = hR
	fa = hS
	goto b9
b7:
	fc = b + 28
	fd = cy
	aC = fb
	aD = aw
ca:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = fd
cb:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+aE))))
	switch ff + -9 {
	case 0, 1, 4, 23:
		goto cc
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto cd
	case 35:
		goto ce
	default:
	}
	if ff == 93 {
		goto cf
	}
cd:
	at = aE
	au = 8
	av = aD
	goto g
cg:
	at = cD
	au = 3
	av = aW
	goto g
V:
	if aW != 93 {
		goto ch
	}
	at = aV
	au = 19
	av = aD
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aE + 1
	goto U
ce:
	bu = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bu
	fg = 6
	if uint32(aC) <= uint32(bu) {
		at = bu
		au = fg
		av = aD
		goto g
	}
	aV = bu
ci:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(fe+aV))))
	fh = aW + -9
	if 23 < uint32(fh) {
		goto V
	}
	if int32(1)<<(uint(fh)%32)&8388627 == 0 {
		goto V
	}
	cA = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cA
	if aC != cA {
		aV = cA
		goto ci
	}
	at = aC
	au = fg
	av = aD
	goto g
cj:
	at = aC
	au = 3
	av = aD
	goto g
cc:
	cz = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cz
	if aC != cz {
		aE = cz
		goto cb
	}
	goto cj
ch:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if fi != 0 {
		goto ck
	}
	fl = aV
	fm = 22
cl:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bw = fl
	aF = fm
	bx = hY
	bH = iW
	goto v
cm:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bv) < 9 {
		goto cn
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fo != bv {
		cB = fo
		goto co
	}
	Fn11307(m, b+24)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cB = hZ
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(h0+cB<<2))) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cB + 1
cp:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cD) < uint32(fr) {
		fd = cD
		aC = fr
		aD = aW
		goto ca
	}
	goto cg
ck:
	fj = -1
	hU = fi + fj
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hU)
	Fn11282(m, b+128, l1, aW)
	a = m.M
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hW = hV + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hW)
	fk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fk == fj {
		goto cm
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fl = hX
	fm = fk
	goto cl
cn:
	if bv != 8 {
		fp = bv
		cC = b + 60
		fq = fc
		goto cq
	}
	Fn11307(m, b+24)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fp = h1
	cC = fc
	fq = h2
cq:
	*(*int32)(unsafe.Add(a, uint32(fq+fp<<2))) = fn
	h3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = h3 + 1
	goto cp
bZ:
	by = b + 128
	h6 = *(*int32)(unsafe.Add(a, uint32(by)))
	switch h6 + -1 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
w:
	goto U
b0:
	fx = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fy == 0 {
		goto ct
	}
	cH = fx
	fz = fy
cu:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	fA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fA {
		goto W
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fB
	if fB != 0 {
		goto W
	}
	Fn2144(m, cI)
	a = m.M
W:
	fC = fz + -1
	if fC != 0 {
		cH = cH + 4
		fz = fC
		goto cu
	}
ct:
	Fn12725(m, fx)
	a = m.M
	goto S
X:
	h9 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	Fn12725(m, h9)
	a = m.M
	goto w
cs:
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if h8 != 0 {
		goto X
	}
	goto w
cr:
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if h7 == 0 {
		goto w
	}
	goto X
b2:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ih
	goto a
cv:
	Fn9035(m, b+128)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ja
	ig = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ig
	goto a
b3:
	ie = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ie
	i8 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bz)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(bz))) = 2
	m.G0 = o + 32
	goto cv
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU
	goto a
cw:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fU = cM
	goto Y
ay:
	fK = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fK != 0 {
		fT = fK
		goto cx
	}
	ik = 0
	fL = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ik
	if fL != 0 {
		x = fL
		goto e
	}
	il = 0
	fM = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = il
	if fM != 0 {
		x = fM
		goto e
	}
	im = 0
	fN = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = im
	if fN != 0 {
		x = fN
		goto e
	}
	in = 0
	fO = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = in
	if fO != 0 {
		x = fO
		goto e
	}
	io = 0
	fP = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = io
	if fP != 0 {
		x = fP
		goto e
	}
	ip = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ip
	if fQ != 0 {
		x = fQ
		goto e
	}
	iq = 0
	fR = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = iq
	if fR != 0 {
		x = fR
		goto e
	}
	ir = 0
	fS = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ir
	if fS != 0 {
		x = fS
		goto e
	}
	cL = Fn12722(m, 40)
	a = m.M
	if cL == 0 {
		goto cw
	}
	Fn11346(m, cL)
	a = m.M
	x = cL
e:
	*(*int32)(unsafe.Add(a, uint32(fF))) = x
	fT = x
cx:
	is = Fn11347(m, fT, bA, F, fG&1)
	a = m.M
	cM = is
	goto p
az:
	if uint32(F) < 2 {
		goto cy
	}
	cK = Fn3042(m, F, 127)
	a = m.M
	if cK == 0 {
		goto cz
	}
	fI = Fn3222(m, cK)
	a = m.M
	if F == 0 {
		goto cA
	}
	base.MemoryCopy(m, fI, bA, F)
cA:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+F))) = uint8(ij)
	fU = cK
	goto Y
cz:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	fJ = Fn3049(m, bA, F)
	a = m.M
	if fJ != 0 {
		cM = fJ
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cN = S
	goto at
o:
	aG = 6
	aH = cN
	goto h
au:
	fV = 6
	goto av
aw:
	fW = ba
	goto ax
am:
	cS = ao
	goto an
y:
	aX = 6
	aY = cS
	goto j
ao:
	fY = 6
	goto ap
aq:
	fZ = a8
	goto ar
ag:
	cV = am
	goto ah
x:
	aZ = 6
	a0 = cV
	goto i
ai:
	f1 = 6
	goto aj
ak:
	f2 = a5
	goto al
}
func Fn11283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, gi, b, c1, gj, a4, a5, al, a6, aI, am, gk, a7, a8, an, a9 int32
	var aJ, ao, gl, aK, ba, ap, aL, aM, S, gm, gn, gp, gq, gr, bI, c2 int32
	var bJ, gs, gt, bK, bb, c3, gu, ax, bL, c4, c5, bM, gv, gw, bc, bd int32
	var gx, gy, c6, T, c7, c8, c9, da, db, bN, dc, gz, dd, gA, U, de int32
	var gB, bO, gC, gD, df, gE, aq, gF, gG, gH, dg, gI, bP, bQ, j, gJ int32
	var ay, dh, bR, q, gK, k, di, be, gL, bf, gM, az, gN, dj, bS, dk int32
	var dl, aN, dm, gO, dn, gP, gQ, do, ar, bT, dp, bg, B, dq, bU, dr int32
	var gR, ds, dt, gS, du, gT, dv, gU, dw, gV, dx, gW, dy, gX, dz, gY int32
	var dA, gZ, dB, bV, r, dC, g0, bW, V, dD, bX, bY, g1, bZ, dE, dF int32
	var b0, dG, g2, g3, g4, g5, aO, dH, g6, b1, g7, bh, dI, dJ, dK, dL int32
	var dM, l, g8, C, b2, aA, dN, aB, dO, b3, W, dP, b4, g9, ha, dQ int32
	var b5, b6, dR, dS, bi, dT, hb, dU, hc, hd, b7, dV, bj, D, dW, b8 int32
	var dX, he, dY, dZ, hf, d0, hg, d1, hh, d2, hi, d3, hj, d4, hk, d5 int32
	var hl, d6, hm, d7, b9, s, d8, hn, ca, X, cb, cc, ho, cd, d9, ea int32
	var ce, eb, hp, hq, hr, hs, aP, ec, ht, cf, hu, bk, ed, ee, ef, eg int32
	var eh, ei, hv, hw, ej, ek, hx, hy, el, hz, em, en, eo, ep, bl, bm int32
	var hA, hB, eq, as, er, es, et, eu, cg, ev, hC, ew, hD, ch, ex, bn int32
	var bo, bp, bq, br, ey, ez, aQ, aR, aS, aT, aU, eA, eB, ci, eC, cj int32
	var eD, ck, cl, eE, cm, eF, eG, cn, eH, eI, eJ, hE, hF, eK, eL, hG int32
	var bs, co, eM, eN, eO, t, n, u, v, w, cp, eP, cq, cr, cs, eQ int32
	var eR, ct, eS, eT, cu, eU, eV, eW, hH, hI, eX, eY, hJ, hK, eZ, e0 int32
	var e1, e2, e3, e4, e5, hL, hM, hN, cv, e6, hO, E, bt, e7, hP, cw int32
	var hQ, e8, hR, hS, cx, e9, fa, hT, cy, fb, fc, fd, aC, aD, fe, aE int32
	var ff, cz, bu, fg, aV, aW, fh, cA, fi, fj, hU, hV, hW, fk, hX, fl int32
	var fm, hY, fn, bv, fo, hZ, cB, h0, h1, h2, fp, cC, fq, h3, cD, fr int32
	var at, au, av, bw, aF, bx, h4, h5, fs, cE, cF, ft, cG, fu, fv, fw int32
	var fx, fy, cH, fz, cI, fA, fB, fC, by, h6, h7, h8, h9, ia, bz, ib int32
	var fD, ic, o, id, ie, ig, ih, fE, ii, fF, cJ, fG, bA, F, fH, cK int32
	var fI, ij, fJ, fK, ik, fL, il, fM, im, fN, in, fO, io, fP, ip, fQ int32
	var iq, fR, ir, fS, cL, x, fT, is, cM, fU, cN, cO, it, cP, iu, cQ int32
	var iv, cR, iw, fV, fW, aG, aH, cS, fX, ix, cT, iy, cU, iz, fY, fZ int32
	var aX, aY, cV, f0, iA, cW, iB, cX, iC, f1, f2, aZ, a0 int32
	var f3, f4, iD, iE, a1, a2, c, d, e, f, g, h, i, G, Y, H int64
	var bB, f5, I, Z, f6, J, aa, y, K, bC, ab, bD, f7, L, ac, f8 int64
	var N, ad, z, ae, O, af, P, ag, A, ah, Q, ai, R, aj, p, ak int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, bE, f9, ga, iN, iO, iP, iQ, a3 int64
	var gb, gc, gd, iR, cY, iS, ge, gf, bF, cZ, iT, c0, iU, gg, gh, bG int64
	var iV, iW, bH, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb int64
	_, _, _, _, _, _, _ = gk, gl, gm, gH, iw, iz, iC
	aw = 0
	f3 = 0
	gi = m.G0
	b = gi - 192
	m.G0 = b
	c1 = l2 & 255
	switch c1 + -91 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto aa
	case 11:
		goto ab
	case 19:
		goto ac
	case 25:
		goto ad
	case 32:
		goto ae
	default:
	}
	if c1 == 34 {
		goto af
	}
aa:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11311(m, l0, l1+12, l2, gj)
	a = m.M
a:
	m.G0 = b + 192
	return
l:
	if uint32(al) < uint32(am) {
		goto ag
	}
	cV = al
ah:
	if uint32(am) <= uint32(al) {
		goto x
	}
	f0 = 10
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(a6+al))))
	if iA != 117 {
		aZ = f0
		a0 = al
		goto i
	}
	cW = a4 + 2
	if uint32(am) <= uint32(cW) {
		goto x
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(a6+cW))))
	if iB != 108 {
		aZ = f0
		a0 = cW
		goto i
	}
	if uint32(am) <= uint32(aI) {
		aZ = 6
		a0 = cV
		goto i
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a6+aI))))
	iC = base.B2i32(cX == 108)
	if cX == 108 {
		goto ai
	}
	f1 = 10
aj:
	if cX == 108 {
		goto ak
	}
	f2 = aI
al:
	aZ = f1
	a0 = f2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	goto a
m:
	if uint32(an) < uint32(ao) {
		goto am
	}
	cS = an
an:
	if uint32(ao) <= uint32(an) {
		goto y
	}
	fX = 10
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(a9+an))))
	if ix != 114 {
		aX = fX
		aY = an
		goto j
	}
	cT = a7 + 2
	if uint32(ao) <= uint32(cT) {
		goto y
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(a9+cT))))
	if iy != 117 {
		aX = fX
		aY = cT
		goto j
	}
	if uint32(ao) <= uint32(aJ) {
		aX = 6
		aY = cS
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+aJ))))
	iz = base.B2i32(cU == 101)
	if cU == 101 {
		goto ao
	}
	fY = 10
ap:
	if cU == 101 {
		goto aq
	}
	fZ = aJ
ar:
	aX = fY
	aY = fZ
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto a
n:
	if uint32(ap) < uint32(S) {
		goto as
	}
	cN = ap
at:
	if uint32(S) <= uint32(ap) {
		goto o
	}
	cO = 10
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ap))))
	if it != 97 {
		aG = cO
		aH = ap
		goto h
	}
	cP = aK + 2
	if uint32(S) <= uint32(cP) {
		goto o
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cP))))
	if iu != 108 {
		aG = cO
		aH = cP
		goto h
	}
	cQ = aK + 3
	if uint32(S) <= uint32(cQ) {
		goto o
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cQ))))
	if iv != 115 {
		aG = cO
		aH = cQ
		goto h
	}
	if uint32(S) <= uint32(aM) {
		aG = 6
		aH = cN
		goto h
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aM))))
	iw = base.B2i32(cR == 101)
	if cR == 101 {
		goto au
	}
	fV = 10
av:
	if cR == 101 {
		goto aw
	}
	fW = aM
ax:
	aG = fV
	aH = fW
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto a
z:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jb
	ii = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fE
	fF = l1 + 24
	cJ = b + 8
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	F = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(F+-2) < 62 {
		goto ay
	}
	if fG&1 != 0 {
		goto az
	}
	fH = Fn3049(m, bA, F)
	a = m.M
	if fH != 0 {
		cM = fH
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if bL != 93 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ax + 1
	e1 = 0
	e2 = Fn1558(m, e1)
	a = m.M
	if e2 == e1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cp == 0 {
		goto aC
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eP == 0 {
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iT = *(*int64)(unsafe.Add(a, uint32(cq)))
	cr = cq
	cs = cq + 8
	eQ = eP
	c0 = (iT ^ -1) & -9187201950435737472
aE:
	if c0 != 0 {
		cu = cr
		eU = cs
		bG = c0
		goto aF
	}
	eR = cr
	ct = cs
aG:
	eS = ct + 8
	eT = eR + -96
	iU = *(*int64)(unsafe.Add(a, uint32(ct)))
	gg = -9187201950435737472
	gh = iU & gg
	if gh == gg {
		eR = eT
		ct = eS
		goto aG
	}
	cu = eT
	eU = eS
	bG = gh ^ -9187201950435737472
aF:
	eV = 0
	eW = cu + (eV-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG)))>>3))*12
	hH = *(*int32)(unsafe.Add(a, uint32(eW+-12)))
	if hH != eV {
		hI = *(*int32)(unsafe.Add(a, uint32(eW+-8)))
		Fn12726(m, hI)
		a = m.M
	}
	eX = eQ + -1
	if eX != 0 {
		cr = cu
		cs = eU
		eQ = eX
		c0 = (bG + -1) & bG
		goto aE
	}
aD:
	eY = cp * 12 & -8
	if eY+cp != -25 {
		hJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn12726(m, hJ-eY+-16)
		a = m.M
	}
aC:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hK == 0 {
		goto B
	}
	if 9 < uint32(n) {
		goto B
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	eZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eZ {
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
	if e0 != 0 {
		goto a
	}
	Fn2144(m, U)
	a = m.M
	goto a
C:
	t = eM
	n = eN
	u = eO
	v = base.I32_wrap_i64(int64(uint64(cZ) >> 32))
	w = base.I32_wrap_i64(cZ)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eM = bs
	cZ = p
	eN = co
	eO = aw
	goto C
aH:
	bs = ay
	co = 17
	goto q
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ci == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eC == 0 {
		goto aI
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iR = *(*int64)(unsafe.Add(a, uint32(cj)))
	eD = eC
	ck = cj
	cl = cj + 8
	cY = (iR ^ -1) & -9187201950435737472
aJ:
	if cY != 0 {
		cn = ck
		eH = cl
		bF = cY
		goto aK
	}
	eE = ck
	cm = cl
aL:
	eF = cm + 8
	eG = eE + -96
	iS = *(*int64)(unsafe.Add(a, uint32(cm)))
	ge = -9187201950435737472
	gf = iS & ge
	if gf == ge {
		eE = eG
		cm = eF
		goto aL
	}
	cn = eG
	eH = eF
	bF = gf ^ -9187201950435737472
aK:
	eI = 0
	eJ = cn + (eI-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF)))>>3))*12
	hE = *(*int32)(unsafe.Add(a, uint32(eJ+-12)))
	if hE != eI {
		hF = *(*int32)(unsafe.Add(a, uint32(eJ+-8)))
		Fn12726(m, hF)
		a = m.M
	}
	eK = eD + -1
	if eK != 0 {
		eD = eK
		ck = cn
		cl = eH
		cY = (bF + -1) & bF
		goto aJ
	}
aI:
	eL = ci * 12 & -8
	if eL+ci == -25 {
		goto k
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn12726(m, hG-eL+-16)
	a = m.M
	goto k
D:
	if dh != 125 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay + 1
	goto r
s:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eA {
		t = aQ
		n = aR
		u = aS
		v = aT
		w = aU
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eB
	if eB != 0 {
		t = aQ
		n = aR
		u = aS
		v = aT
		w = aU
		goto b
	}
	Fn2144(m, V)
	a = m.M
	t = aQ
	n = aR
	u = aS
	v = aT
	w = aU
	goto b
E:
	ey = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ey {
		t = bn
		n = bo
		u = bp
		v = bq
		w = br
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ez
	if ez != 0 {
		t = bn
		n = bo
		u = bp
		v = bq
		w = br
		goto b
	}
	Fn2144(m, X)
	a = m.M
	t = bn
	n = bo
	u = bp
	v = bq
	w = br
	goto b
F:
	bn = ex
	bo = 6
	bp = bi
	bq = ar
	br = aw
	goto E
aM:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	eo = 0
	ep = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	if bm == ep {
		goto aP
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35]))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36]))) = hB + -1
	Fn2197(m, bm)
	a = m.M
	as = bm
aQ:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = 0
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	es = *(*int32)(unsafe.Add(a, uint32(er+3836)))
	et = es + 4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	cg = as + -8
	*(*int32)(unsafe.Add(a, uint32(eu))) = cg
	ev = as + -4
	hC = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu | hC&3
	*(*int32)(unsafe.Add(a, uint32(as+16))) = eo
	*(*int32)(unsafe.Add(a, uint32(as+8))) = eo
	ew = er + 3824
	hD = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hD + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = es
	*(*int32)(unsafe.Add(a, uint32(et))) = cg
	ch = as
aR:
	if ch == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	goto a
aS:
	en = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	gd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = en
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
aT:
	hz = *(*int32)(unsafe.Add(a, uint32(aL+ap)))
	if hz != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ba
	em = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < em {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = em + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aV:
	ek = a9 + an
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ek+2))))
	if hx|hy<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a8
	el = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < el {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = el + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aX:
	ei = a6 + al
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ei+2))))
	if hv|hw<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a5
	ej = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < ej {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ej + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ae:
	gw = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	if bd == gw {
		goto aZ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40]))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41]))) = gy + -1
	Fn2197(m, bd)
	a = m.M
	T = bd
a0:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+3836)))
	da = c9 + 4
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bN = T + -8
	*(*int32)(unsafe.Add(a, uint32(db))) = bN
	dc = T + -4
	gz = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = db | gz&3
	*(*int32)(unsafe.Add(a, uint32(T+28))) = c7
	*(*int32)(unsafe.Add(a, uint32(T+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(T+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(T+8))) = c7
	dd = c8 + 3824
	gA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = gA + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = c9
	*(*int32)(unsafe.Add(a, uint32(da))) = bN
	U = T
a1:
	if U == 0 {
		goto aN
	}
	de = *(*int32)(unsafe.Add(a, _consts[9]))
	if de != 0 {
		bO = de
		goto a2
	}
	gB = Fn8643(m)
	a = m.M
	bO = gB
a2:
	gC = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(bO)))
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	if df != 0 {
		aq = df
		goto a3
	}
	gE = Fn8644(m)
	a = m.M
	aq = gE
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, gD)
	a = m.M
	gH = 0
	iD = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iD
	iE = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iE
	a1 = *(*int64)(unsafe.Add(a, uint32(aq+8)))
	a2 = a1 ^ base.I64_extend_i32_u(gG)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	G = -6364136223846793006
	Y = (a2<<(uint(c)%64) | a2&d<<(uint(e)%64) | (a2&f<<(uint(g)%64) | a2&h<<(uint(i)%64)) | (int64(uint64(a1)>>(uint(i)%64))&h | int64(uint64(a1)>>(uint(g)%64))&f | (int64(uint64(a1)>>(uint(e)%64))&d | int64(uint64(a1)>>(uint(c)%64))))) * G
	H = 3278503208170049880
	bB = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ a2*H
	f5 = *(*int64)(unsafe.Add(a, uint32(aq)+56))
	I = bB ^ f5
	Z = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * G
	f6 = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	J = I*H ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) ^ f6
	aa = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * G
	y = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ J*H
	K = *(*int64)(unsafe.Add(a, uint32(aq)))
	bC = K ^ -1
	ab = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bC
	bD = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^y*bD, y)
	f7 = *(*int64)(unsafe.Add(a, uint32(aq)+48))
	L = bB ^ f7
	ac = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * G
	f8 = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	N = L*H ^ (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) ^ f8
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * G
	z = ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64)))) ^ N*H
	ae = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(ae<<(uint(c)%64)|ae&d<<(uint(e)%64)|(ae&f<<(uint(g)%64)|ae&h<<(uint(i)%64))|(int64(uint64(ae)>>(uint(i)%64))&h|int64(uint64(ae)>>(uint(g)%64))&f|(int64(uint64(ae)>>(uint(e)%64))&d|int64(uint64(ae)>>(uint(c)%64))))^z*bD, z)
	O = bB ^ f8
	af = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * G
	P = f5 ^ (O*H ^ (af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))))
	ag = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * G
	A = ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64)))) ^ P*H
	ah = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(ah<<(uint(c)%64)|ah&d<<(uint(e)%64)|(ah&f<<(uint(g)%64)|ah&h<<(uint(i)%64))|(int64(uint64(ah)>>(uint(i)%64))&h|int64(uint64(ah)>>(uint(g)%64))&f|(int64(uint64(ah)>>(uint(e)%64))&d|int64(uint64(ah)>>(uint(c)%64))))^A*bD, A)
	Q = bB ^ f6
	ai = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * G
	R = f7 ^ (Q*H ^ (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))))
	aj = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * G
	p = aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64)))) ^ R*H
	ak = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ak<<(uint(c)%64)|ak&d<<(uint(e)%64)|(ak&f<<(uint(g)%64)|ak&h<<(uint(i)%64))|(int64(uint64(ak)>>(uint(i)%64))&h|int64(uint64(ak)>>(uint(g)%64))&f|(int64(uint64(ak)>>(uint(e)%64))&d|int64(uint64(ak)>>(uint(c)%64))))^p*bD, p)
	dg = 4
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = gI + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) <= uint32(bP) {
		bs = bP
		co = dg
		goto q
	}
	j = l1 + 12
	gJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = bP
a4:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+ay))))
	bR = dh + -9
	if 25 < uint32(bR) {
		goto D
	}
	if int32(1)<<(uint(bR)%32)&8388627 != 0 {
		goto a5
	}
	if bR != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	q = b + 64
	gK = m.G0
	k = gK - 48
	m.G0 = k
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, di, be, gL, l1, 0)
	a = m.M
	iF = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iG
	bf = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gM != 1 {
		goto a6
	}
	iH = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = iI
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bf
G:
	m.G0 = k + 48
	dl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != -1 {
		eM = dl
		cZ = bE
		eN = dm
		eO = aN
		goto C
	}
	if aN == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bE
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+64, b+128, base.I32_wrap_i64(bE), base.I32_wrap_i64(int64(uint64(bE)>>32)), gO)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn == -1 {
		goto a7
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = gP
	n = dn
	u = gQ
	v = base.I32_wrap_i64(int64(uint64(f9) >> 32))
	w = base.I32_wrap_i64(f9)
	goto b
Z:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = gt + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bb) <= uint32(bK) {
		bM = bK
		goto a8
	}
	c3 = b + 116
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = bK
a9:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(gu+ax))))
	c4 = bL + -9
	if 23 < uint32(c4) {
		goto A
	}
	if int32(1)<<(uint(c4)%32)&8388627 == 0 {
		goto A
	}
	c5 = ax + 1
	if bb != c5 {
		ax = c5
		goto a9
	}
	bM = bb
a8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gv != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
af:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+128, gn, gp, gq, l1, base.B2i32(gr == 2))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gs != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	fE = c2
	goto z
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ba = aK + 5
	ap = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = aK + 4
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gm = base.B2i32(uint32(S) <= uint32(aM))
	if uint32(S) <= uint32(aM) {
		goto n
	}
	if uint32(ap) <= uint32(ba) {
		goto aT
	}
	goto n
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a8 = a7 + 4
	an = a7 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = a7 + 3
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gl = base.B2i32(uint32(ao) <= uint32(aJ))
	if uint32(ao) <= uint32(aJ) {
		goto m
	}
	if uint32(an) <= uint32(a8) {
		goto aV
	}
	goto m
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = a4 + 4
	al = a4 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = a4 + 3
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gk = base.B2i32(uint32(am) <= uint32(aI))
	if uint32(am) <= uint32(aI) {
		goto l
	}
	if uint32(al) <= uint32(a5) {
		goto aX
	}
	goto l
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if bJ != -1 {
		goto aS
	}
	fE = bI
	goto z
aZ:
	c6 = Fn4220(m, 20190240)
	a = m.M
	if c6 != 0 {
		T = c6
		goto a0
	}
	Fn1777(m, 20193444)
	a = m.M
	U = 0
	goto a1
a7:
	ar = l1 + 24
	bT = b + 176
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	B = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(B+-2) < 62 {
		goto bb
	}
	if dp&1 != 0 {
		goto bc
	}
	dq = Fn3049(m, bg, B)
	a = m.M
	if dq != 0 {
		bW = dq
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bs = bQ
	co = dg
	goto q
a5:
	do = ay + 1
	if bQ != do {
		ay = do
		goto a4
	}
	goto bd
a6:
	iJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iK
	if uint32(be) <= uint32(bf) {
		bS = bf
		goto H
	}
	az = bf
be:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(di+az))))
	switch gN + -9 {
	case 0, 1, 4, 23:
		goto bf
	default:
	case 49:
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	dk = az
bh:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	goto G
bg:
	iL = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = iM
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az + 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	dk = bS
	goto bh
bi:
	bS = be
	goto H
bf:
	dj = az + 1
	if be != dj {
		az = dj
		goto be
	}
	goto bi
I:
	dD = 6
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bX) < uint32(bY) {
		goto bj
	}
	aQ = bX
	aR = dD
	aS = aN
	aT = ar
	aU = aw
	goto s
bk:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = bW
	goto I
bb:
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dt != 0 {
		dC = dt
		goto bl
	}
	gS = 0
	du = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gS
	if du != 0 {
		r = du
		goto c
	}
	gT = 0
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gT
	if dv != 0 {
		r = dv
		goto c
	}
	gU = 0
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gU
	if dw != 0 {
		r = dw
		goto c
	}
	gV = 0
	dx = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gV
	if dx != 0 {
		r = dx
		goto c
	}
	gW = 0
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = gW
	if dy != 0 {
		r = dy
		goto c
	}
	gX = 0
	dz = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gX
	if dz != 0 {
		r = dz
		goto c
	}
	gY = 0
	dA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = gY
	if dA != 0 {
		r = dA
		goto c
	}
	gZ = 0
	dB = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = gZ
	if dB != 0 {
		r = dB
		goto c
	}
	bV = Fn12722(m, 40)
	a = m.M
	if bV == 0 {
		goto bk
	}
	Fn11346(m, bV)
	a = m.M
	r = bV
c:
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	dC = r
bl:
	g0 = Fn11347(m, dC, bg, B, dp&1)
	a = m.M
	bW = g0
	goto t
bc:
	if uint32(B) < 2 {
		goto bm
	}
	bU = Fn3042(m, B, 127)
	a = m.M
	if bU == 0 {
		goto bn
	}
	dr = Fn3222(m, bU)
	a = m.M
	if B == 0 {
		goto bo
	}
	base.MemoryCopy(m, dr, bg, B)
bo:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(dr+B))) = uint8(gR)
	V = bU
	goto I
bn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	ds = Fn3049(m, bg, B)
	a = m.M
	if ds != 0 {
		bW = ds
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = bX
bp:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g1+bZ))))
	dF = dE + -9
	if 23 < uint32(dF) {
		goto bq
	}
	if int32(1)<<(uint(dF)%32)&8388627 != 0 {
		goto br
	}
bq:
	b0 = b + 64
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dG == 0 {
		goto bs
	}
	g2 = dG + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g2)
	Fn11283(m, b0, l1, dE)
	a = m.M
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	g4 = g3 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g4)
bt:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dH != -1 {
		ga = *(*int64)(unsafe.Add(a, uint32(b)+72))
		g6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aQ = g6
		aR = dH
		aS = aO
		aT = base.I32_wrap_i64(int64(uint64(ga) >> 32))
		aU = base.I32_wrap_i64(ga)
		goto s
	}
	g7 = m.G0
	bh = g7 - 16
	m.G0 = bh
	dI = Fn1807(m, U, V, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dI
	if dI == -1 {
		goto bu
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dK
	if dK != 0 {
		goto J
	}
	Fn2144(m, aO)
	a = m.M
J:
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto K
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto K
	}
	Fn2144(m, V)
	a = m.M
K:
	m.G0 = bh + 16
bv:
	l = b + 64
	g8 = m.G0
	C = g8 - 32
	m.G0 = C
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aA) <= uint32(b2) {
		dR = b2
		goto L
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = b2
bw:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+aB))))
	switch dO + -9 {
	case 0, 1, 4, 23:
		goto bx
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto by
	case 35:
		goto bz
	default:
	}
	if dO == 125 {
		goto bA
	}
by:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
f:
	m.G0 = C + 32
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dT == -1 {
		goto bB
	}
	t = dS
	n = dT
	u = bi
	v = base.I32_wrap_i64(int64(uint64(a3) >> 32))
	w = base.I32_wrap_i64(a3)
	goto b
bC:
	aQ = bY
	aR = dD
	aS = aN
	aT = ar
	aU = aw
	goto s
br:
	b1 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b1
	if bY != b1 {
		bZ = b1
		goto bp
	}
	goto bC
bs:
	*(*int32)(unsafe.Add(a, uint32(b0))) = 22
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = g5
	goto bt
bu:
	Fn11345(m, bh+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if dP == 125 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto f
bE:
	dR = aA
	goto L
bx:
	b6 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	if aA != b6 {
		aB = b6
		goto bw
	}
	goto bE
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB + 1
	goto f
bz:
	b3 = aB + 1
	if uint32(aA) <= uint32(b3) {
		b5 = b3
		goto N
	}
	W = b3
bF:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dN+W))))
	b4 = dP + -9
	if 25 < uint32(b4) {
		goto M
	}
	if int32(1)<<(uint(b4)%32)&8388627 != 0 {
		goto bG
	}
	if b4 != 25 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	Fn11300(m, C+12, j, l1)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if g9 != -1 {
		ha = *(*int32)(unsafe.Add(a, uint32(C)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = ha
		iN = *(*int64)(unsafe.Add(a, uint32(C)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(C)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = iO
		goto f
	}
	iP = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b5
	goto f
bH:
	b5 = aA
	goto N
bG:
	dQ = W + 1
	if uint32(dQ) < uint32(aA) {
		W = dQ
		goto bF
	}
	goto bH
bD:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto f
bB:
	if bi == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a3
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+64, b+128, base.I32_wrap_i64(a3), base.I32_wrap_i64(int64(uint64(a3)>>32)), hb)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dU != -1 {
		gb = *(*int64)(unsafe.Add(a, uint32(b)+72))
		hc = *(*int32)(unsafe.Add(a, uint32(b)+80))
		hd = *(*int32)(unsafe.Add(a, uint32(b)+68))
		t = hc
		n = dU
		u = hd
		v = base.I32_wrap_i64(int64(uint64(gb) >> 32))
		w = base.I32_wrap_i64(gb)
		goto b
	}
	b7 = b + 24
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if uint32(D+-2) < 62 {
		goto bI
	}
	if dV&1 != 0 {
		goto bJ
	}
	dW = Fn3049(m, bj, D)
	a = m.M
	if dW != 0 {
		ca = dW
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cb) < uint32(cc) {
		goto bK
	}
	ex = cb
	goto F
bL:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = ca
	goto O
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dZ != 0 {
		d8 = dZ
		goto bM
	}
	hf = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hf
	if d0 != 0 {
		s = d0
		goto d
	}
	hg = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hg
	if d1 != 0 {
		s = d1
		goto d
	}
	hh = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = hh
	if d2 != 0 {
		s = d2
		goto d
	}
	hi = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = hi
	if d3 != 0 {
		s = d3
		goto d
	}
	hj = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = hj
	if d4 != 0 {
		s = d4
		goto d
	}
	hk = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = hk
	if d5 != 0 {
		s = d5
		goto d
	}
	hl = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = hl
	if d6 != 0 {
		s = d6
		goto d
	}
	hm = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = hm
	if d7 != 0 {
		s = d7
		goto d
	}
	b9 = Fn12722(m, 40)
	a = m.M
	if b9 == 0 {
		goto bL
	}
	Fn11346(m, b9)
	a = m.M
	s = b9
d:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	d8 = s
bM:
	hn = Fn11347(m, d8, bj, D, dV&1)
	a = m.M
	ca = hn
	goto u
bJ:
	if uint32(D) < 2 {
		goto bN
	}
	b8 = Fn3042(m, D, 127)
	a = m.M
	if b8 == 0 {
		goto bO
	}
	dX = Fn3222(m, b8)
	a = m.M
	if D == 0 {
		goto bP
	}
	base.MemoryCopy(m, dX, bj, D)
bP:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(dX+D))) = uint8(he)
	X = b8
	goto O
bO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dY = Fn3049(m, bj, D)
	a = m.M
	if dY != 0 {
		ca = dY
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ho = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = cb
bQ:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ho+cd))))
	ea = d9 + -9
	if 23 < uint32(ea) {
		goto bR
	}
	if int32(1)<<(uint(ea)%32)&8388627 != 0 {
		goto bS
	}
bR:
	ce = b + 64
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eb == 0 {
		goto bT
	}
	hp = eb + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hp)
	Fn11283(m, ce, l1, d9)
	a = m.M
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hr = hq + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hr)
bU:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ec != -1 {
		gc = *(*int64)(unsafe.Add(a, uint32(b)+72))
		ht = *(*int32)(unsafe.Add(a, uint32(b)+80))
		bn = ht
		bo = ec
		bp = aP
		bq = base.I32_wrap_i64(int64(uint64(gc) >> 32))
		br = base.I32_wrap_i64(gc)
		goto E
	}
	hu = m.G0
	bk = hu - 16
	m.G0 = bk
	ed = Fn1807(m, U, X, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ed
	if ed == -1 {
		goto bV
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto P
	}
	Fn2144(m, aP)
	a = m.M
P:
	eg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eg {
		goto Q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eh
	if eh != 0 {
		goto Q
	}
	Fn2144(m, X)
	a = m.M
Q:
	m.G0 = bk + 16
	goto bv
bW:
	ex = cc
	goto F
bS:
	cf = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cf
	if cc != cf {
		cd = cf
		goto bQ
	}
	goto bW
bT:
	*(*int32)(unsafe.Add(a, uint32(ce))) = 22
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = hs
	goto bU
bV:
	Fn11345(m, bk+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ch = ep
	goto aR
aP:
	eq = Fn4220(m, 20187664)
	a = m.M
	if eq == 0 {
		goto bX
	}
	as = eq
	goto aQ
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ax
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if e4 != 0 {
		goto bY
	}
	bw = ax
	aF = 22
	bx = bb
	bH = f3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if h4 == 0 {
		goto R
	}
	if 9 < uint32(aF) {
		goto R
	}
	if int32(1)<<(uint(aF)%32)&888 != 0 {
		goto bZ
	}
R:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h5
	iX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iY
	fs = b + 24
	cE = *(*int32)(unsafe.Add(a, uint32(fs)+36))
	if 8 < uint32(cE) {
		goto b0
	}
	if cE == 0 {
		goto S
	}
	cF = b + 28
	ft = cE
b1:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	fu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fu {
		goto T
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fv
	if fv != 0 {
		goto T
	}
	Fn2144(m, cG)
	a = m.M
T:
	fw = ft + -1
	if fw != 0 {
		cF = cF + 4
		ft = fw
		goto b1
	}
S:
	goto a
aB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i3
	Fn11309(m, b+64, b+128)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ia == 0 {
		goto b2
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i7
	bz = b + 108
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fD = 0
	ic = m.G0
	o = ic - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	id = Fn8814(m, b+128, o+12)
	a = m.M
	if id == fD {
		goto b3
	}
	Fn8600(m, 20089860, 55, o+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	e5 = -1
	hL = e4 + e5
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hL)
	Fn11283(m, b+128, l1, bL)
	a = m.M
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hN = hM + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hN)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e6 != e5 {
		hO = *(*int32)(unsafe.Add(a, uint32(b)+144))
		iV = *(*int64)(unsafe.Add(a, uint32(b)+136))
		bw = hO
		aF = e6
		bx = cv
		bH = iV
		goto v
	}
	E = b + 24
	bt = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if uint32(bt) < 9 {
		goto b4
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if e7 != bt {
		cw = e7
		goto b5
	}
	Fn11307(m, E)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = hP
b5:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cw + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(hQ+cw<<2))) = cv
b6:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cy) < uint32(fb) {
		goto b7
	}
	at = cy
	au = 3
	av = aw
g:
	bw = at
	aF = au
	bx = av&255<<8 | 1
	bH = f3
	goto v
b4:
	e8 = b + 28
	if bt == 8 {
		goto b8
	}
	cx = b + 60
	e9 = bt
	fa = e8
b9:
	*(*int32)(unsafe.Add(a, uint32(fa+e9<<2))) = cv
	hT = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = hT + 1
	goto b6
b8:
	Fn11307(m, E)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = e8
	e9 = hR
	fa = hS
	goto b9
b7:
	fc = b + 28
	fd = cy
	aC = fb
	aD = aw
ca:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = fd
cb:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+aE))))
	switch ff + -9 {
	case 0, 1, 4, 23:
		goto cc
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto cd
	case 35:
		goto ce
	default:
	}
	if ff == 93 {
		goto cf
	}
cd:
	at = aE
	au = 8
	av = aD
	goto g
cg:
	at = cD
	au = 3
	av = aW
	goto g
V:
	if aW != 93 {
		goto ch
	}
	at = aV
	au = 19
	av = aD
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aE + 1
	goto U
ce:
	bu = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bu
	fg = 6
	if uint32(aC) <= uint32(bu) {
		at = bu
		au = fg
		av = aD
		goto g
	}
	aV = bu
ci:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(fe+aV))))
	fh = aW + -9
	if 23 < uint32(fh) {
		goto V
	}
	if int32(1)<<(uint(fh)%32)&8388627 == 0 {
		goto V
	}
	cA = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cA
	if aC != cA {
		aV = cA
		goto ci
	}
	at = aC
	au = fg
	av = aD
	goto g
cj:
	at = aC
	au = 3
	av = aD
	goto g
cc:
	cz = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cz
	if aC != cz {
		aE = cz
		goto cb
	}
	goto cj
ch:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if fi != 0 {
		goto ck
	}
	fl = aV
	fm = 22
cl:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bw = fl
	aF = fm
	bx = hY
	bH = iW
	goto v
cm:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bv) < 9 {
		goto cn
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fo != bv {
		cB = fo
		goto co
	}
	Fn11307(m, b+24)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cB = hZ
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(h0+cB<<2))) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cB + 1
cp:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cD) < uint32(fr) {
		fd = cD
		aC = fr
		aD = aW
		goto ca
	}
	goto cg
ck:
	fj = -1
	hU = fi + fj
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hU)
	Fn11283(m, b+128, l1, aW)
	a = m.M
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hW = hV + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hW)
	fk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fk == fj {
		goto cm
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fl = hX
	fm = fk
	goto cl
cn:
	if bv != 8 {
		fp = bv
		cC = b + 60
		fq = fc
		goto cq
	}
	Fn11307(m, b+24)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fp = h1
	cC = fc
	fq = h2
cq:
	*(*int32)(unsafe.Add(a, uint32(fq+fp<<2))) = fn
	h3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = h3 + 1
	goto cp
bZ:
	by = b + 128
	h6 = *(*int32)(unsafe.Add(a, uint32(by)))
	switch h6 + -1 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
w:
	goto U
b0:
	fx = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fy == 0 {
		goto ct
	}
	cH = fx
	fz = fy
cu:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	fA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fA {
		goto W
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fB
	if fB != 0 {
		goto W
	}
	Fn2144(m, cI)
	a = m.M
W:
	fC = fz + -1
	if fC != 0 {
		cH = cH + 4
		fz = fC
		goto cu
	}
ct:
	Fn12725(m, fx)
	a = m.M
	goto S
X:
	h9 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	Fn12725(m, h9)
	a = m.M
	goto w
cs:
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if h8 != 0 {
		goto X
	}
	goto w
cr:
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if h7 == 0 {
		goto w
	}
	goto X
b2:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ih
	goto a
cv:
	Fn9035(m, b+128)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ja
	ig = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ig
	goto a
b3:
	ie = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ie
	i8 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bz)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(bz))) = 2
	m.G0 = o + 32
	goto cv
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU
	goto a
cw:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fU = cM
	goto Y
ay:
	fK = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fK != 0 {
		fT = fK
		goto cx
	}
	ik = 0
	fL = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ik
	if fL != 0 {
		x = fL
		goto e
	}
	il = 0
	fM = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = il
	if fM != 0 {
		x = fM
		goto e
	}
	im = 0
	fN = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = im
	if fN != 0 {
		x = fN
		goto e
	}
	in = 0
	fO = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = in
	if fO != 0 {
		x = fO
		goto e
	}
	io = 0
	fP = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = io
	if fP != 0 {
		x = fP
		goto e
	}
	ip = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ip
	if fQ != 0 {
		x = fQ
		goto e
	}
	iq = 0
	fR = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = iq
	if fR != 0 {
		x = fR
		goto e
	}
	ir = 0
	fS = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ir
	if fS != 0 {
		x = fS
		goto e
	}
	cL = Fn12722(m, 40)
	a = m.M
	if cL == 0 {
		goto cw
	}
	Fn11346(m, cL)
	a = m.M
	x = cL
e:
	*(*int32)(unsafe.Add(a, uint32(fF))) = x
	fT = x
cx:
	is = Fn11347(m, fT, bA, F, fG&1)
	a = m.M
	cM = is
	goto p
az:
	if uint32(F) < 2 {
		goto cy
	}
	cK = Fn3042(m, F, 127)
	a = m.M
	if cK == 0 {
		goto cz
	}
	fI = Fn3222(m, cK)
	a = m.M
	if F == 0 {
		goto cA
	}
	base.MemoryCopy(m, fI, bA, F)
cA:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+F))) = uint8(ij)
	fU = cK
	goto Y
cz:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	fJ = Fn3049(m, bA, F)
	a = m.M
	if fJ != 0 {
		cM = fJ
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cN = S
	goto at
o:
	aG = 6
	aH = cN
	goto h
au:
	fV = 6
	goto av
aw:
	fW = ba
	goto ax
am:
	cS = ao
	goto an
y:
	aX = 6
	aY = cS
	goto j
ao:
	fY = 6
	goto ap
aq:
	fZ = a8
	goto ar
ag:
	cV = am
	goto ah
x:
	aZ = 6
	a0 = cV
	goto i
ai:
	f1 = 6
	goto aj
ak:
	f2 = a5
	goto al
}
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, gi, b, c1, gj, a4, a5, al, a6, aI, am, gk, a7, a8, an, a9 int32
	var aJ, ao, gl, aK, ba, ap, aL, aM, S, gm, gn, gp, gq, gr, bI, c2 int32
	var bJ, gs, gt, bK, bb, c3, gu, ax, bL, c4, c5, bM, gv, gw, bc, bd int32
	var gx, gy, c6, T, c7, c8, c9, da, db, bN, dc, gz, dd, gA, U, de int32
	var gB, bO, gC, gD, df, gE, aq, gF, gG, gH, dg, gI, bP, bQ, j, gJ int32
	var ay, dh, bR, q, gK, k, di, be, gL, bf, gM, az, gN, dj, bS, dk int32
	var dl, aN, dm, gO, dn, gP, gQ, do, ar, bT, dp, bg, B, dq, bU, dr int32
	var gR, ds, dt, gS, du, gT, dv, gU, dw, gV, dx, gW, dy, gX, dz, gY int32
	var dA, gZ, dB, bV, r, dC, g0, bW, V, dD, bX, bY, g1, bZ, dE, dF int32
	var b0, dG, g2, g3, g4, g5, aO, dH, g6, b1, g7, bh, dI, dJ, dK, dL int32
	var dM, l, g8, C, b2, aA, dN, aB, dO, b3, W, dP, b4, g9, ha, dQ int32
	var b5, b6, dR, dS, bi, dT, hb, dU, hc, hd, b7, dV, bj, D, dW, b8 int32
	var dX, he, dY, dZ, hf, d0, hg, d1, hh, d2, hi, d3, hj, d4, hk, d5 int32
	var hl, d6, hm, d7, b9, s, d8, hn, ca, X, cb, cc, ho, cd, d9, ea int32
	var ce, eb, hp, hq, hr, hs, aP, ec, ht, cf, hu, bk, ed, ee, ef, eg int32
	var eh, ei, hv, hw, ej, ek, hx, hy, el, hz, em, en, eo, ep, bl, bm int32
	var hA, hB, eq, as, er, es, et, eu, cg, ev, hC, ew, hD, ch, ex, bn int32
	var bo, bp, bq, br, ey, ez, aQ, aR, aS, aT, aU, eA, eB, ci, eC, cj int32
	var eD, ck, cl, eE, cm, eF, eG, cn, eH, eI, eJ, hE, hF, eK, eL, hG int32
	var bs, co, eM, eN, eO, t, n, u, v, w, cp, eP, cq, cr, cs, eQ int32
	var eR, ct, eS, eT, cu, eU, eV, eW, hH, hI, eX, eY, hJ, hK, eZ, e0 int32
	var e1, e2, e3, e4, e5, hL, hM, hN, cv, e6, hO, E, bt, e7, hP, cw int32
	var hQ, e8, hR, hS, cx, e9, fa, hT, cy, fb, fc, fd, aC, aD, fe, aE int32
	var ff, cz, bu, fg, aV, aW, fh, cA, fi, fj, hU, hV, hW, fk, hX, fl int32
	var fm, hY, fn, bv, fo, hZ, cB, h0, h1, h2, fp, cC, fq, h3, cD, fr int32
	var at, au, av, bw, aF, bx, h4, h5, fs, cE, cF, ft, cG, fu, fv, fw int32
	var fx, fy, cH, fz, cI, fA, fB, fC, by, h6, h7, h8, h9, ia, bz, ib int32
	var fD, ic, o, id, ie, ig, ih, fE, ii, fF, cJ, fG, bA, F, fH, cK int32
	var fI, ij, fJ, fK, ik, fL, il, fM, im, fN, in, fO, io, fP, ip, fQ int32
	var iq, fR, ir, fS, cL, x, fT, is, cM, fU, cN, cO, it, cP, iu, cQ int32
	var iv, cR, iw, fV, fW, aG, aH, cS, fX, ix, cT, iy, cU, iz, fY, fZ int32
	var aX, aY, cV, f0, iA, cW, iB, cX, iC, f1, f2, aZ, a0 int32
	var f3, f4, iD, iE, a1, a2, c, d, e, f, g, h, i, G, Y, H int64
	var bB, f5, I, Z, f6, J, aa, y, K, bC, ab, bD, f7, L, ac, f8 int64
	var N, ad, z, ae, O, af, P, ag, A, ah, Q, ai, R, aj, p, ak int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, bE, f9, ga, iN, iO, iP, iQ, a3 int64
	var gb, gc, gd, iR, cY, iS, ge, gf, bF, cZ, iT, c0, iU, gg, gh, bG int64
	var iV, iW, bH, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb int64
	_, _, _, _, _, _, _ = gk, gl, gm, gH, iw, iz, iC
	aw = 0
	f3 = 0
	gi = m.G0
	b = gi - 192
	m.G0 = b
	c1 = l2 & 255
	switch c1 + -91 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto aa
	case 11:
		goto ab
	case 19:
		goto ac
	case 25:
		goto ad
	case 32:
		goto ae
	default:
	}
	if c1 == 34 {
		goto af
	}
aa:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11313(m, l0, l1+12, l2, gj)
	a = m.M
a:
	m.G0 = b + 192
	return
l:
	if uint32(al) < uint32(am) {
		goto ag
	}
	cV = al
ah:
	if uint32(am) <= uint32(al) {
		goto x
	}
	f0 = 10
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(a6+al))))
	if iA != 117 {
		aZ = f0
		a0 = al
		goto i
	}
	cW = a4 + 2
	if uint32(am) <= uint32(cW) {
		goto x
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(a6+cW))))
	if iB != 108 {
		aZ = f0
		a0 = cW
		goto i
	}
	if uint32(am) <= uint32(aI) {
		aZ = 6
		a0 = cV
		goto i
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a6+aI))))
	iC = base.B2i32(cX == 108)
	if cX == 108 {
		goto ai
	}
	f1 = 10
aj:
	if cX == 108 {
		goto ak
	}
	f2 = aI
al:
	aZ = f1
	a0 = f2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	goto a
m:
	if uint32(an) < uint32(ao) {
		goto am
	}
	cS = an
an:
	if uint32(ao) <= uint32(an) {
		goto y
	}
	fX = 10
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(a9+an))))
	if ix != 114 {
		aX = fX
		aY = an
		goto j
	}
	cT = a7 + 2
	if uint32(ao) <= uint32(cT) {
		goto y
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(a9+cT))))
	if iy != 117 {
		aX = fX
		aY = cT
		goto j
	}
	if uint32(ao) <= uint32(aJ) {
		aX = 6
		aY = cS
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+aJ))))
	iz = base.B2i32(cU == 101)
	if cU == 101 {
		goto ao
	}
	fY = 10
ap:
	if cU == 101 {
		goto aq
	}
	fZ = aJ
ar:
	aX = fY
	aY = fZ
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto a
n:
	if uint32(ap) < uint32(S) {
		goto as
	}
	cN = ap
at:
	if uint32(S) <= uint32(ap) {
		goto o
	}
	cO = 10
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ap))))
	if it != 97 {
		aG = cO
		aH = ap
		goto h
	}
	cP = aK + 2
	if uint32(S) <= uint32(cP) {
		goto o
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cP))))
	if iu != 108 {
		aG = cO
		aH = cP
		goto h
	}
	cQ = aK + 3
	if uint32(S) <= uint32(cQ) {
		goto o
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aL+cQ))))
	if iv != 115 {
		aG = cO
		aH = cQ
		goto h
	}
	if uint32(S) <= uint32(aM) {
		aG = 6
		aH = cN
		goto h
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aM))))
	iw = base.B2i32(cR == 101)
	if cR == 101 {
		goto au
	}
	fV = 10
av:
	if cR == 101 {
		goto aw
	}
	fW = aM
ax:
	aG = fV
	aH = fW
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto a
z:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jb
	ii = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fE
	fF = l1 + 24
	cJ = b + 8
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	F = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(F+-2) < 62 {
		goto ay
	}
	if fG&1 != 0 {
		goto az
	}
	fH = Fn3049(m, bA, F)
	a = m.M
	if fH != 0 {
		cM = fH
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if bL != 93 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ax + 1
	e1 = 0
	e2 = Fn1558(m, e1)
	a = m.M
	if e2 == e1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cp == 0 {
		goto aC
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eP == 0 {
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iT = *(*int64)(unsafe.Add(a, uint32(cq)))
	cr = cq
	cs = cq + 8
	eQ = eP
	c0 = (iT ^ -1) & -9187201950435737472
aE:
	if c0 != 0 {
		cu = cr
		eU = cs
		bG = c0
		goto aF
	}
	eR = cr
	ct = cs
aG:
	eS = ct + 8
	eT = eR + -96
	iU = *(*int64)(unsafe.Add(a, uint32(ct)))
	gg = -9187201950435737472
	gh = iU & gg
	if gh == gg {
		eR = eT
		ct = eS
		goto aG
	}
	cu = eT
	eU = eS
	bG = gh ^ -9187201950435737472
aF:
	eV = 0
	eW = cu + (eV-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG)))>>3))*12
	hH = *(*int32)(unsafe.Add(a, uint32(eW+-12)))
	if hH != eV {
		hI = *(*int32)(unsafe.Add(a, uint32(eW+-8)))
		Fn12726(m, hI)
		a = m.M
	}
	eX = eQ + -1
	if eX != 0 {
		cr = cu
		cs = eU
		eQ = eX
		c0 = (bG + -1) & bG
		goto aE
	}
aD:
	eY = cp * 12 & -8
	if eY+cp != -25 {
		hJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn12726(m, hJ-eY+-16)
		a = m.M
	}
aC:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hK == 0 {
		goto B
	}
	if 9 < uint32(n) {
		goto B
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	eZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eZ {
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
	if e0 != 0 {
		goto a
	}
	Fn2144(m, U)
	a = m.M
	goto a
C:
	t = eM
	n = eN
	u = eO
	v = base.I32_wrap_i64(int64(uint64(cZ) >> 32))
	w = base.I32_wrap_i64(cZ)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eM = bs
	cZ = p
	eN = co
	eO = aw
	goto C
aH:
	bs = ay
	co = 17
	goto q
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ci == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eC == 0 {
		goto aI
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iR = *(*int64)(unsafe.Add(a, uint32(cj)))
	eD = eC
	ck = cj
	cl = cj + 8
	cY = (iR ^ -1) & -9187201950435737472
aJ:
	if cY != 0 {
		cn = ck
		eH = cl
		bF = cY
		goto aK
	}
	eE = ck
	cm = cl
aL:
	eF = cm + 8
	eG = eE + -96
	iS = *(*int64)(unsafe.Add(a, uint32(cm)))
	ge = -9187201950435737472
	gf = iS & ge
	if gf == ge {
		eE = eG
		cm = eF
		goto aL
	}
	cn = eG
	eH = eF
	bF = gf ^ -9187201950435737472
aK:
	eI = 0
	eJ = cn + (eI-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF)))>>3))*12
	hE = *(*int32)(unsafe.Add(a, uint32(eJ+-12)))
	if hE != eI {
		hF = *(*int32)(unsafe.Add(a, uint32(eJ+-8)))
		Fn12726(m, hF)
		a = m.M
	}
	eK = eD + -1
	if eK != 0 {
		eD = eK
		ck = cn
		cl = eH
		cY = (bF + -1) & bF
		goto aJ
	}
aI:
	eL = ci * 12 & -8
	if eL+ci == -25 {
		goto k
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn12726(m, hG-eL+-16)
	a = m.M
	goto k
D:
	if dh != 125 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay + 1
	goto r
s:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eA {
		t = aQ
		n = aR
		u = aS
		v = aT
		w = aU
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eB
	if eB != 0 {
		t = aQ
		n = aR
		u = aS
		v = aT
		w = aU
		goto b
	}
	Fn2144(m, V)
	a = m.M
	t = aQ
	n = aR
	u = aS
	v = aT
	w = aU
	goto b
E:
	ey = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ey {
		t = bn
		n = bo
		u = bp
		v = bq
		w = br
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ez
	if ez != 0 {
		t = bn
		n = bo
		u = bp
		v = bq
		w = br
		goto b
	}
	Fn2144(m, X)
	a = m.M
	t = bn
	n = bo
	u = bp
	v = bq
	w = br
	goto b
F:
	bn = ex
	bo = 6
	bp = bi
	bq = ar
	br = aw
	goto E
aM:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	eo = 0
	ep = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	if bm == ep {
		goto aP
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35]))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36]))) = hB + -1
	Fn2197(m, bm)
	a = m.M
	as = bm
aQ:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = 0
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	es = *(*int32)(unsafe.Add(a, uint32(er+3836)))
	et = es + 4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	cg = as + -8
	*(*int32)(unsafe.Add(a, uint32(eu))) = cg
	ev = as + -4
	hC = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu | hC&3
	*(*int32)(unsafe.Add(a, uint32(as+16))) = eo
	*(*int32)(unsafe.Add(a, uint32(as+8))) = eo
	ew = er + 3824
	hD = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hD + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = es
	*(*int32)(unsafe.Add(a, uint32(et))) = cg
	ch = as
aR:
	if ch == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	goto a
aS:
	en = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	gd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = en
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
aT:
	hz = *(*int32)(unsafe.Add(a, uint32(aL+ap)))
	if hz != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ba
	em = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < em {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = em + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aV:
	ek = a9 + an
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ek+2))))
	if hx|hy<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a8
	el = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < el {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = el + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aX:
	ei = a6 + al
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ei+2))))
	if hv|hw<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a5
	ej = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < ej {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ej + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ae:
	gw = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	if bd == gw {
		goto aZ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40]))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41]))) = gy + -1
	Fn2197(m, bd)
	a = m.M
	T = bd
a0:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+3836)))
	da = c9 + 4
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bN = T + -8
	*(*int32)(unsafe.Add(a, uint32(db))) = bN
	dc = T + -4
	gz = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = db | gz&3
	*(*int32)(unsafe.Add(a, uint32(T+28))) = c7
	*(*int32)(unsafe.Add(a, uint32(T+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(T+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(T+8))) = c7
	dd = c8 + 3824
	gA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = gA + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = c9
	*(*int32)(unsafe.Add(a, uint32(da))) = bN
	U = T
a1:
	if U == 0 {
		goto aN
	}
	de = *(*int32)(unsafe.Add(a, _consts[9]))
	if de != 0 {
		bO = de
		goto a2
	}
	gB = Fn8643(m)
	a = m.M
	bO = gB
a2:
	gC = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(bO)))
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	if df != 0 {
		aq = df
		goto a3
	}
	gE = Fn8644(m)
	a = m.M
	aq = gE
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, gD)
	a = m.M
	gH = 0
	iD = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iD
	iE = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iE
	a1 = *(*int64)(unsafe.Add(a, uint32(aq+8)))
	a2 = a1 ^ base.I64_extend_i32_u(gG)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	G = -6364136223846793006
	Y = (a2<<(uint(c)%64) | a2&d<<(uint(e)%64) | (a2&f<<(uint(g)%64) | a2&h<<(uint(i)%64)) | (int64(uint64(a1)>>(uint(i)%64))&h | int64(uint64(a1)>>(uint(g)%64))&f | (int64(uint64(a1)>>(uint(e)%64))&d | int64(uint64(a1)>>(uint(c)%64))))) * G
	H = 3278503208170049880
	bB = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ a2*H
	f5 = *(*int64)(unsafe.Add(a, uint32(aq)+56))
	I = bB ^ f5
	Z = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * G
	f6 = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	J = I*H ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) ^ f6
	aa = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * G
	y = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ J*H
	K = *(*int64)(unsafe.Add(a, uint32(aq)))
	bC = K ^ -1
	ab = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bC
	bD = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^y*bD, y)
	f7 = *(*int64)(unsafe.Add(a, uint32(aq)+48))
	L = bB ^ f7
	ac = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * G
	f8 = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	N = L*H ^ (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) ^ f8
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * G
	z = ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64)))) ^ N*H
	ae = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(ae<<(uint(c)%64)|ae&d<<(uint(e)%64)|(ae&f<<(uint(g)%64)|ae&h<<(uint(i)%64))|(int64(uint64(ae)>>(uint(i)%64))&h|int64(uint64(ae)>>(uint(g)%64))&f|(int64(uint64(ae)>>(uint(e)%64))&d|int64(uint64(ae)>>(uint(c)%64))))^z*bD, z)
	O = bB ^ f8
	af = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * G
	P = f5 ^ (O*H ^ (af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))))
	ag = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * G
	A = ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64)))) ^ P*H
	ah = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(ah<<(uint(c)%64)|ah&d<<(uint(e)%64)|(ah&f<<(uint(g)%64)|ah&h<<(uint(i)%64))|(int64(uint64(ah)>>(uint(i)%64))&h|int64(uint64(ah)>>(uint(g)%64))&f|(int64(uint64(ah)>>(uint(e)%64))&d|int64(uint64(ah)>>(uint(c)%64))))^A*bD, A)
	Q = bB ^ f6
	ai = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * G
	R = f7 ^ (Q*H ^ (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))))
	aj = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * G
	p = aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64)))) ^ R*H
	ak = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ak<<(uint(c)%64)|ak&d<<(uint(e)%64)|(ak&f<<(uint(g)%64)|ak&h<<(uint(i)%64))|(int64(uint64(ak)>>(uint(i)%64))&h|int64(uint64(ak)>>(uint(g)%64))&f|(int64(uint64(ak)>>(uint(e)%64))&d|int64(uint64(ak)>>(uint(c)%64))))^p*bD, p)
	dg = 4
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = gI + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) <= uint32(bP) {
		bs = bP
		co = dg
		goto q
	}
	j = l1 + 12
	gJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = bP
a4:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+ay))))
	bR = dh + -9
	if 25 < uint32(bR) {
		goto D
	}
	if int32(1)<<(uint(bR)%32)&8388627 != 0 {
		goto a5
	}
	if bR != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	q = b + 64
	gK = m.G0
	k = gK - 48
	m.G0 = k
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, di, be, gL, l1, 0)
	a = m.M
	iF = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iG
	bf = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gM != 1 {
		goto a6
	}
	iH = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = iI
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bf
G:
	m.G0 = k + 48
	dl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != -1 {
		eM = dl
		cZ = bE
		eN = dm
		eO = aN
		goto C
	}
	if aN == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bE
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+64, b+128, base.I32_wrap_i64(bE), base.I32_wrap_i64(int64(uint64(bE)>>32)), gO)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn == -1 {
		goto a7
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = gP
	n = dn
	u = gQ
	v = base.I32_wrap_i64(int64(uint64(f9) >> 32))
	w = base.I32_wrap_i64(f9)
	goto b
Z:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = gt + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bb) <= uint32(bK) {
		bM = bK
		goto a8
	}
	c3 = b + 116
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = bK
a9:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(gu+ax))))
	c4 = bL + -9
	if 23 < uint32(c4) {
		goto A
	}
	if int32(1)<<(uint(c4)%32)&8388627 == 0 {
		goto A
	}
	c5 = ax + 1
	if bb != c5 {
		ax = c5
		goto a9
	}
	bM = bb
a8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gv != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
af:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+128, gn, gp, gq, l1, base.B2i32(gr == 2))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gs != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	fE = c2
	goto z
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ba = aK + 5
	ap = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = aK + 4
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gm = base.B2i32(uint32(S) <= uint32(aM))
	if uint32(S) <= uint32(aM) {
		goto n
	}
	if uint32(ap) <= uint32(ba) {
		goto aT
	}
	goto n
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a8 = a7 + 4
	an = a7 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = a7 + 3
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gl = base.B2i32(uint32(ao) <= uint32(aJ))
	if uint32(ao) <= uint32(aJ) {
		goto m
	}
	if uint32(an) <= uint32(a8) {
		goto aV
	}
	goto m
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = a4 + 4
	al = a4 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = a4 + 3
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gk = base.B2i32(uint32(am) <= uint32(aI))
	if uint32(am) <= uint32(aI) {
		goto l
	}
	if uint32(al) <= uint32(a5) {
		goto aX
	}
	goto l
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if bJ != -1 {
		goto aS
	}
	fE = bI
	goto z
aZ:
	c6 = Fn4220(m, 20190240)
	a = m.M
	if c6 != 0 {
		T = c6
		goto a0
	}
	Fn1777(m, 20193444)
	a = m.M
	U = 0
	goto a1
a7:
	ar = l1 + 24
	bT = b + 176
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	B = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(B+-2) < 62 {
		goto bb
	}
	if dp&1 != 0 {
		goto bc
	}
	dq = Fn3049(m, bg, B)
	a = m.M
	if dq != 0 {
		bW = dq
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bs = bQ
	co = dg
	goto q
a5:
	do = ay + 1
	if bQ != do {
		ay = do
		goto a4
	}
	goto bd
a6:
	iJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iK
	if uint32(be) <= uint32(bf) {
		bS = bf
		goto H
	}
	az = bf
be:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(di+az))))
	switch gN + -9 {
	case 0, 1, 4, 23:
		goto bf
	default:
	case 49:
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	dk = az
bh:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	goto G
bg:
	iL = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = iM
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az + 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	dk = bS
	goto bh
bi:
	bS = be
	goto H
bf:
	dj = az + 1
	if be != dj {
		az = dj
		goto be
	}
	goto bi
I:
	dD = 6
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bX) < uint32(bY) {
		goto bj
	}
	aQ = bX
	aR = dD
	aS = aN
	aT = ar
	aU = aw
	goto s
bk:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = bW
	goto I
bb:
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dt != 0 {
		dC = dt
		goto bl
	}
	gS = 0
	du = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gS
	if du != 0 {
		r = du
		goto c
	}
	gT = 0
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gT
	if dv != 0 {
		r = dv
		goto c
	}
	gU = 0
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gU
	if dw != 0 {
		r = dw
		goto c
	}
	gV = 0
	dx = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gV
	if dx != 0 {
		r = dx
		goto c
	}
	gW = 0
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = gW
	if dy != 0 {
		r = dy
		goto c
	}
	gX = 0
	dz = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gX
	if dz != 0 {
		r = dz
		goto c
	}
	gY = 0
	dA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = gY
	if dA != 0 {
		r = dA
		goto c
	}
	gZ = 0
	dB = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = gZ
	if dB != 0 {
		r = dB
		goto c
	}
	bV = Fn12722(m, 40)
	a = m.M
	if bV == 0 {
		goto bk
	}
	Fn11346(m, bV)
	a = m.M
	r = bV
c:
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	dC = r
bl:
	g0 = Fn11347(m, dC, bg, B, dp&1)
	a = m.M
	bW = g0
	goto t
bc:
	if uint32(B) < 2 {
		goto bm
	}
	bU = Fn3042(m, B, 127)
	a = m.M
	if bU == 0 {
		goto bn
	}
	dr = Fn3222(m, bU)
	a = m.M
	if B == 0 {
		goto bo
	}
	base.MemoryCopy(m, dr, bg, B)
bo:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(dr+B))) = uint8(gR)
	V = bU
	goto I
bn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	ds = Fn3049(m, bg, B)
	a = m.M
	if ds != 0 {
		bW = ds
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = bX
bp:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g1+bZ))))
	dF = dE + -9
	if 23 < uint32(dF) {
		goto bq
	}
	if int32(1)<<(uint(dF)%32)&8388627 != 0 {
		goto br
	}
bq:
	b0 = b + 64
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dG == 0 {
		goto bs
	}
	g2 = dG + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g2)
	Fn11284(m, b0, l1, dE)
	a = m.M
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	g4 = g3 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g4)
bt:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dH != -1 {
		ga = *(*int64)(unsafe.Add(a, uint32(b)+72))
		g6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aQ = g6
		aR = dH
		aS = aO
		aT = base.I32_wrap_i64(int64(uint64(ga) >> 32))
		aU = base.I32_wrap_i64(ga)
		goto s
	}
	g7 = m.G0
	bh = g7 - 16
	m.G0 = bh
	dI = Fn1807(m, U, V, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dI
	if dI == -1 {
		goto bu
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dK
	if dK != 0 {
		goto J
	}
	Fn2144(m, aO)
	a = m.M
J:
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto K
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto K
	}
	Fn2144(m, V)
	a = m.M
K:
	m.G0 = bh + 16
bv:
	l = b + 64
	g8 = m.G0
	C = g8 - 32
	m.G0 = C
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aA) <= uint32(b2) {
		dR = b2
		goto L
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = b2
bw:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+aB))))
	switch dO + -9 {
	case 0, 1, 4, 23:
		goto bx
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto by
	case 35:
		goto bz
	default:
	}
	if dO == 125 {
		goto bA
	}
by:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
f:
	m.G0 = C + 32
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dT == -1 {
		goto bB
	}
	t = dS
	n = dT
	u = bi
	v = base.I32_wrap_i64(int64(uint64(a3) >> 32))
	w = base.I32_wrap_i64(a3)
	goto b
bC:
	aQ = bY
	aR = dD
	aS = aN
	aT = ar
	aU = aw
	goto s
br:
	b1 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b1
	if bY != b1 {
		bZ = b1
		goto bp
	}
	goto bC
bs:
	*(*int32)(unsafe.Add(a, uint32(b0))) = 22
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = g5
	goto bt
bu:
	Fn11345(m, bh+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if dP == 125 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto f
bE:
	dR = aA
	goto L
bx:
	b6 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	if aA != b6 {
		aB = b6
		goto bw
	}
	goto bE
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB + 1
	goto f
bz:
	b3 = aB + 1
	if uint32(aA) <= uint32(b3) {
		b5 = b3
		goto N
	}
	W = b3
bF:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dN+W))))
	b4 = dP + -9
	if 25 < uint32(b4) {
		goto M
	}
	if int32(1)<<(uint(b4)%32)&8388627 != 0 {
		goto bG
	}
	if b4 != 25 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	Fn11300(m, C+12, j, l1)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if g9 != -1 {
		ha = *(*int32)(unsafe.Add(a, uint32(C)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = ha
		iN = *(*int64)(unsafe.Add(a, uint32(C)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(C)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = iO
		goto f
	}
	iP = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b5
	goto f
bH:
	b5 = aA
	goto N
bG:
	dQ = W + 1
	if uint32(dQ) < uint32(aA) {
		W = dQ
		goto bF
	}
	goto bH
bD:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto f
bB:
	if bi == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a3
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+64, b+128, base.I32_wrap_i64(a3), base.I32_wrap_i64(int64(uint64(a3)>>32)), hb)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dU != -1 {
		gb = *(*int64)(unsafe.Add(a, uint32(b)+72))
		hc = *(*int32)(unsafe.Add(a, uint32(b)+80))
		hd = *(*int32)(unsafe.Add(a, uint32(b)+68))
		t = hc
		n = dU
		u = hd
		v = base.I32_wrap_i64(int64(uint64(gb) >> 32))
		w = base.I32_wrap_i64(gb)
		goto b
	}
	b7 = b + 24
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if uint32(D+-2) < 62 {
		goto bI
	}
	if dV&1 != 0 {
		goto bJ
	}
	dW = Fn3049(m, bj, D)
	a = m.M
	if dW != 0 {
		ca = dW
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cb) < uint32(cc) {
		goto bK
	}
	ex = cb
	goto F
bL:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = ca
	goto O
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dZ != 0 {
		d8 = dZ
		goto bM
	}
	hf = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hf
	if d0 != 0 {
		s = d0
		goto d
	}
	hg = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hg
	if d1 != 0 {
		s = d1
		goto d
	}
	hh = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = hh
	if d2 != 0 {
		s = d2
		goto d
	}
	hi = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = hi
	if d3 != 0 {
		s = d3
		goto d
	}
	hj = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = hj
	if d4 != 0 {
		s = d4
		goto d
	}
	hk = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = hk
	if d5 != 0 {
		s = d5
		goto d
	}
	hl = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = hl
	if d6 != 0 {
		s = d6
		goto d
	}
	hm = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = hm
	if d7 != 0 {
		s = d7
		goto d
	}
	b9 = Fn12722(m, 40)
	a = m.M
	if b9 == 0 {
		goto bL
	}
	Fn11346(m, b9)
	a = m.M
	s = b9
d:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	d8 = s
bM:
	hn = Fn11347(m, d8, bj, D, dV&1)
	a = m.M
	ca = hn
	goto u
bJ:
	if uint32(D) < 2 {
		goto bN
	}
	b8 = Fn3042(m, D, 127)
	a = m.M
	if b8 == 0 {
		goto bO
	}
	dX = Fn3222(m, b8)
	a = m.M
	if D == 0 {
		goto bP
	}
	base.MemoryCopy(m, dX, bj, D)
bP:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(dX+D))) = uint8(he)
	X = b8
	goto O
bO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dY = Fn3049(m, bj, D)
	a = m.M
	if dY != 0 {
		ca = dY
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ho = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = cb
bQ:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ho+cd))))
	ea = d9 + -9
	if 23 < uint32(ea) {
		goto bR
	}
	if int32(1)<<(uint(ea)%32)&8388627 != 0 {
		goto bS
	}
bR:
	ce = b + 64
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eb == 0 {
		goto bT
	}
	hp = eb + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hp)
	Fn11284(m, ce, l1, d9)
	a = m.M
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hr = hq + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hr)
bU:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ec != -1 {
		gc = *(*int64)(unsafe.Add(a, uint32(b)+72))
		ht = *(*int32)(unsafe.Add(a, uint32(b)+80))
		bn = ht
		bo = ec
		bp = aP
		bq = base.I32_wrap_i64(int64(uint64(gc) >> 32))
		br = base.I32_wrap_i64(gc)
		goto E
	}
	hu = m.G0
	bk = hu - 16
	m.G0 = bk
	ed = Fn1807(m, U, X, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ed
	if ed == -1 {
		goto bV
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto P
	}
	Fn2144(m, aP)
	a = m.M
P:
	eg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eg {
		goto Q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eh
	if eh != 0 {
		goto Q
	}
	Fn2144(m, X)
	a = m.M
Q:
	m.G0 = bk + 16
	goto bv
bW:
	ex = cc
	goto F
bS:
	cf = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cf
	if cc != cf {
		cd = cf
		goto bQ
	}
	goto bW
bT:
	*(*int32)(unsafe.Add(a, uint32(ce))) = 22
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = hs
	goto bU
bV:
	Fn11345(m, bk+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ch = ep
	goto aR
aP:
	eq = Fn4220(m, 20187664)
	a = m.M
	if eq == 0 {
		goto bX
	}
	as = eq
	goto aQ
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ax
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if e4 != 0 {
		goto bY
	}
	bw = ax
	aF = 22
	bx = bb
	bH = f3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if h4 == 0 {
		goto R
	}
	if 9 < uint32(aF) {
		goto R
	}
	if int32(1)<<(uint(aF)%32)&888 != 0 {
		goto bZ
	}
R:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h5
	iX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iY
	fs = b + 24
	cE = *(*int32)(unsafe.Add(a, uint32(fs)+36))
	if 8 < uint32(cE) {
		goto b0
	}
	if cE == 0 {
		goto S
	}
	cF = b + 28
	ft = cE
b1:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	fu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fu {
		goto T
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fv
	if fv != 0 {
		goto T
	}
	Fn2144(m, cG)
	a = m.M
T:
	fw = ft + -1
	if fw != 0 {
		cF = cF + 4
		ft = fw
		goto b1
	}
S:
	goto a
aB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i3
	Fn11309(m, b+64, b+128)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ia == 0 {
		goto b2
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i7
	bz = b + 108
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fD = 0
	ic = m.G0
	o = ic - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	id = Fn8814(m, b+128, o+12)
	a = m.M
	if id == fD {
		goto b3
	}
	Fn8600(m, 20089860, 55, o+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	e5 = -1
	hL = e4 + e5
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hL)
	Fn11284(m, b+128, l1, bL)
	a = m.M
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hN = hM + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hN)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e6 != e5 {
		hO = *(*int32)(unsafe.Add(a, uint32(b)+144))
		iV = *(*int64)(unsafe.Add(a, uint32(b)+136))
		bw = hO
		aF = e6
		bx = cv
		bH = iV
		goto v
	}
	E = b + 24
	bt = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if uint32(bt) < 9 {
		goto b4
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if e7 != bt {
		cw = e7
		goto b5
	}
	Fn11307(m, E)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = hP
b5:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cw + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(hQ+cw<<2))) = cv
b6:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cy) < uint32(fb) {
		goto b7
	}
	at = cy
	au = 3
	av = aw
g:
	bw = at
	aF = au
	bx = av&255<<8 | 1
	bH = f3
	goto v
b4:
	e8 = b + 28
	if bt == 8 {
		goto b8
	}
	cx = b + 60
	e9 = bt
	fa = e8
b9:
	*(*int32)(unsafe.Add(a, uint32(fa+e9<<2))) = cv
	hT = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = hT + 1
	goto b6
b8:
	Fn11307(m, E)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = e8
	e9 = hR
	fa = hS
	goto b9
b7:
	fc = b + 28
	fd = cy
	aC = fb
	aD = aw
ca:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = fd
cb:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+aE))))
	switch ff + -9 {
	case 0, 1, 4, 23:
		goto cc
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto cd
	case 35:
		goto ce
	default:
	}
	if ff == 93 {
		goto cf
	}
cd:
	at = aE
	au = 8
	av = aD
	goto g
cg:
	at = cD
	au = 3
	av = aW
	goto g
V:
	if aW != 93 {
		goto ch
	}
	at = aV
	au = 19
	av = aD
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aE + 1
	goto U
ce:
	bu = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bu
	fg = 6
	if uint32(aC) <= uint32(bu) {
		at = bu
		au = fg
		av = aD
		goto g
	}
	aV = bu
ci:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(fe+aV))))
	fh = aW + -9
	if 23 < uint32(fh) {
		goto V
	}
	if int32(1)<<(uint(fh)%32)&8388627 == 0 {
		goto V
	}
	cA = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cA
	if aC != cA {
		aV = cA
		goto ci
	}
	at = aC
	au = fg
	av = aD
	goto g
cj:
	at = aC
	au = 3
	av = aD
	goto g
cc:
	cz = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cz
	if aC != cz {
		aE = cz
		goto cb
	}
	goto cj
ch:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if fi != 0 {
		goto ck
	}
	fl = aV
	fm = 22
cl:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bw = fl
	aF = fm
	bx = hY
	bH = iW
	goto v
cm:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bv) < 9 {
		goto cn
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fo != bv {
		cB = fo
		goto co
	}
	Fn11307(m, b+24)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cB = hZ
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(h0+cB<<2))) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cB + 1
cp:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cD) < uint32(fr) {
		fd = cD
		aC = fr
		aD = aW
		goto ca
	}
	goto cg
ck:
	fj = -1
	hU = fi + fj
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hU)
	Fn11284(m, b+128, l1, aW)
	a = m.M
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hW = hV + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hW)
	fk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fk == fj {
		goto cm
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fl = hX
	fm = fk
	goto cl
cn:
	if bv != 8 {
		fp = bv
		cC = b + 60
		fq = fc
		goto cq
	}
	Fn11307(m, b+24)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fp = h1
	cC = fc
	fq = h2
cq:
	*(*int32)(unsafe.Add(a, uint32(fq+fp<<2))) = fn
	h3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = h3 + 1
	goto cp
bZ:
	by = b + 128
	h6 = *(*int32)(unsafe.Add(a, uint32(by)))
	switch h6 + -1 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
w:
	goto U
b0:
	fx = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fy == 0 {
		goto ct
	}
	cH = fx
	fz = fy
cu:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	fA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fA {
		goto W
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fB
	if fB != 0 {
		goto W
	}
	Fn2144(m, cI)
	a = m.M
W:
	fC = fz + -1
	if fC != 0 {
		cH = cH + 4
		fz = fC
		goto cu
	}
ct:
	Fn12725(m, fx)
	a = m.M
	goto S
X:
	h9 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	Fn12725(m, h9)
	a = m.M
	goto w
cs:
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if h8 != 0 {
		goto X
	}
	goto w
cr:
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if h7 == 0 {
		goto w
	}
	goto X
b2:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ih
	goto a
cv:
	Fn9035(m, b+128)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ja
	ig = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ig
	goto a
b3:
	ie = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ie
	i8 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bz)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(bz))) = 2
	m.G0 = o + 32
	goto cv
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU
	goto a
cw:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fU = cM
	goto Y
ay:
	fK = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fK != 0 {
		fT = fK
		goto cx
	}
	ik = 0
	fL = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ik
	if fL != 0 {
		x = fL
		goto e
	}
	il = 0
	fM = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = il
	if fM != 0 {
		x = fM
		goto e
	}
	im = 0
	fN = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = im
	if fN != 0 {
		x = fN
		goto e
	}
	in = 0
	fO = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = in
	if fO != 0 {
		x = fO
		goto e
	}
	io = 0
	fP = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = io
	if fP != 0 {
		x = fP
		goto e
	}
	ip = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ip
	if fQ != 0 {
		x = fQ
		goto e
	}
	iq = 0
	fR = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = iq
	if fR != 0 {
		x = fR
		goto e
	}
	ir = 0
	fS = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ir
	if fS != 0 {
		x = fS
		goto e
	}
	cL = Fn12722(m, 40)
	a = m.M
	if cL == 0 {
		goto cw
	}
	Fn11346(m, cL)
	a = m.M
	x = cL
e:
	*(*int32)(unsafe.Add(a, uint32(fF))) = x
	fT = x
cx:
	is = Fn11347(m, fT, bA, F, fG&1)
	a = m.M
	cM = is
	goto p
az:
	if uint32(F) < 2 {
		goto cy
	}
	cK = Fn3042(m, F, 127)
	a = m.M
	if cK == 0 {
		goto cz
	}
	fI = Fn3222(m, cK)
	a = m.M
	if F == 0 {
		goto cA
	}
	base.MemoryCopy(m, fI, bA, F)
cA:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+F))) = uint8(ij)
	fU = cK
	goto Y
cz:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	fJ = Fn3049(m, bA, F)
	a = m.M
	if fJ != 0 {
		cM = fJ
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cN = S
	goto at
o:
	aG = 6
	aH = cN
	goto h
au:
	fV = 6
	goto av
aw:
	fW = ba
	goto ax
am:
	cS = ao
	goto an
y:
	aX = 6
	aY = cS
	goto j
ao:
	fY = 6
	goto ap
aq:
	fZ = a8
	goto ar
ag:
	cV = am
	goto ah
x:
	aZ = 6
	a0 = cV
	goto i
ai:
	f1 = 6
	goto aj
ak:
	f2 = a5
	goto al
}
func Fn11290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, ge, b, c2, gf, a8, a9, am, ba, aK, an, gg, bb, bc, ao, bd int32
	var aL, ap, gh, aM, be, aq, aN, aO, S, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, c3, c4, c5, c6, gt, gu, bN, bf, c7, gv, ay, bO, c8 int32
	var c9, bP, gw, gx, bg, bh, gy, gz, da, T, db, dc, dd, de, df, bQ int32
	var dg, gA, dh, gB, U, di, gC, bR, gD, gE, dj, gF, ar, gG, gH, gI int32
	var dk, gJ, bS, bT, j, gK, az, dl, bU, dm, s, gL, k, dn, bi, gM int32
	var bj, gN, aA, gO, do, bV, dp, dq, aP, dr, gP, ds, gQ, gR, dt, as int32
	var bW, du, bk, C, dv, bX, dw, gS, dx, dy, gT, dz, gU, dA, gV, dB int32
	var gW, dC, gX, dD, gY, dE, gZ, dF, g0, dG, bY, t, dH, g1, bZ, V int32
	var dI, b0, b1, g2, b2, dJ, dK, b3, dL, g3, g4, g5, g6, aQ, dM, g7 int32
	var b4, g8, bl, dN, dO, dP, dQ, dR, l, g9, D, b5, aB, dS, aC, dT int32
	var b6, W, dU, b7, ha, hb, dV, b8, b9, dW, dX, bm, dY, hc, dZ, hd int32
	var he, ca, d0, bn, E, d1, cb, d2, hf, d3, d4, hg, d5, hh, d6, hi int32
	var d7, hj, d8, hk, d9, hl, ea, hm, eb, hn, ec, cc, u, ed, ho, cd int32
	var X, ce, cf, hp, cg, ee, ef, ch, eg, hq, hr, hs, ht, aR, eh, hu int32
	var ci, hv, bo, ei, ej, ek, el, em, en, hw, hx, eo, ep, hy, hz, eq int32
	var hA, er, es, et, bp, bq, hB, hC, eu, at, ev, ew, ex, ey, cj, ez int32
	var hD, eA, hE, ck, eB, br, bs, bt, bu, bv, eC, eD, aS, aT, aU, aV int32
	var aW, eE, eF, cl, eG, cm, eH, cn, co, eI, cp, eJ, eK, cq, eL, eM int32
	var eN, hF, hG, eO, eP, hH, bw, cr, eQ, eR, eS, v, o, w, x, y int32
	var cs, eT, ct, cu, cv, eU, eV, cw, eW, eX, cx, eY, eZ, e0, hI, hJ int32
	var e1, e2, hK, hL, e3, e4, e5, e6, e7, e8, e9, hM, hN, fa, cy, fb int32
	var hO, F, bx, fc, hP, cz, hQ, fd, hR, hS, cA, fe, ff, hT, cB, fg int32
	var fh, fi, aD, cC, aE, fj, aF, fk, cD, by, fl, aX, aY, fm, cE, fn int32
	var hU, hV, fo, fp, hW, fq, fr, hX, fs, bz, ft, hY, cF, hZ, h0, h1 int32
	var fu, cG, fv, h2, cH, fw, au, av, aw, bA, aG, bB, h3, h4, fx, fy int32
	var cI, cJ, fz, cK, fA, fB, fC, fD, fE, cL, fF, cM, fG, fH, fI, bC int32
	var h5, h6, h7, h8, h9, bD, ia, fJ, ib, p, ic, id, ie, ig, n, fK int32
	var aH, ih, ii, fL, ij, ik, il, aZ, fM, im, in, io, Y, ip, fN, fO int32
	var iq, ir, q, is, fP, bE, it, iu, iv, iw, ix, fQ, fR, iy, bF, iz int32
	var iA, iB, fS, iC, iD, iE, a0, cN, cO, cP, iF, cQ, iG, cR, iH, cS int32
	var iI, fT, fU, aI, aJ, cT, fV, iJ, cU, iK, cV, iL, fW, fX, a1, a2 int32
	var cW, fY, iM, cX, iN, cY, iO, fZ, f0, a3, a4 int32
	var f1, iP, iQ, a5, a6, c, d, e, f, g, h, i, G, Z, H, bG int64
	var f2, I, aa, f3, J, ab, z, K, bH, ac, bI, f4, L, ad, f5, N int64
	var ae, A, af, O, ag, P, ah, B, ai, Q, aj, R, ak, r, al, iR int64
	var iS, iT, iU, iV, iW, iX, iY, bJ, f6, f7, iZ, i0, i1, i2, a7, f8 int64
	var f9, i3, cZ, i4, ga, gb, bK, c0, i5, c1, i6, gc, gd, bL, i7, i8 int64
	var bM, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	_, _, _, _, _, _, _, _ = gg, gh, gi, gI, ix, iI, iL, iO
	ax = 0
	f1 = 0
	ge = m.G0
	b = ge - 176
	m.G0 = b
	c2 = l2 & 255
	switch c2 + -91 {
	case 0:
		goto ab
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto ac
	case 11:
		goto ad
	case 19:
		goto ae
	case 25:
		goto af
	case 32:
		goto ag
	default:
	}
	if c2 == 34 {
		goto ah
	}
ac:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11313(m, l0, l1+12, l2, gf)
	a = m.M
a:
	m.G0 = b + 176
	return
l:
	if uint32(am) < uint32(an) {
		goto ai
	}
	cW = am
aj:
	if uint32(an) <= uint32(am) {
		goto z
	}
	fY = 10
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ba+am))))
	if iM != 117 {
		a3 = fY
		a4 = am
		goto h
	}
	cX = a8 + 2
	if uint32(an) <= uint32(cX) {
		goto z
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(ba+cX))))
	if iN != 108 {
		a3 = fY
		a4 = cX
		goto h
	}
	if uint32(an) <= uint32(aK) {
		a3 = 6
		a4 = cW
		goto h
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+aK))))
	iO = base.B2i32(cY == 108)
	if cY == 108 {
		goto ak
	}
	fZ = 10
al:
	if cY == 108 {
		goto am
	}
	f0 = aK
an:
	a3 = fZ
	a4 = f0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	goto a
m:
	if uint32(ao) < uint32(ap) {
		goto ao
	}
	cT = ao
ap:
	if uint32(ap) <= uint32(ao) {
		goto A
	}
	fV = 10
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bd+ao))))
	if iJ != 114 {
		a1 = fV
		a2 = ao
		goto i
	}
	cU = bb + 2
	if uint32(ap) <= uint32(cU) {
		goto A
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bd+cU))))
	if iK != 117 {
		a1 = fV
		a2 = cU
		goto i
	}
	if uint32(ap) <= uint32(aL) {
		a1 = 6
		a2 = cT
		goto i
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bd+aL))))
	iL = base.B2i32(cV == 101)
	if cV == 101 {
		goto aq
	}
	fW = 10
ar:
	if cV == 101 {
		goto as
	}
	fX = aL
at:
	a1 = fW
	a2 = fX
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	goto a
n:
	if uint32(aq) < uint32(S) {
		goto au
	}
	cO = aq
av:
	if uint32(S) <= uint32(aq) {
		goto o
	}
	cP = 10
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aq))))
	if iF != 97 {
		aI = cP
		aJ = aq
		goto g
	}
	cQ = aM + 2
	if uint32(S) <= uint32(cQ) {
		goto o
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aN+cQ))))
	if iG != 108 {
		aI = cP
		aJ = cQ
		goto g
	}
	cR = aM + 3
	if uint32(S) <= uint32(cR) {
		goto o
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aN+cR))))
	if iH != 115 {
		aI = cP
		aJ = cR
		goto g
	}
	if uint32(S) <= uint32(aO) {
		aI = 6
		aJ = cO
		goto g
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO))))
	iI = base.B2i32(cS == 101)
	if cS == 101 {
		goto aw
	}
	fT = 10
ax:
	if cS == 101 {
		goto ay
	}
	fU = aO
az:
	aI = fT
	aJ = fU
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	goto a
B:
	if fK&1 != 0 {
		goto aA
	}
	if -1 < n {
		goto aB
	}
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, ii, 16907809)
	a = m.M
	aZ = ih
p:
	if aZ != 0 {
		cN = aZ
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if bO != 93 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay + 1
	e5 = 0
	e6 = Fn1558(m, e5)
	a = m.M
	if e6 == e5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e6
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
b:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cs == 0 {
		goto aE
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eT == 0 {
		goto aF
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i5 = *(*int64)(unsafe.Add(a, uint32(ct)))
	cu = ct
	cv = ct + 8
	eU = eT
	c1 = (i5 ^ -1) & -9187201950435737472
aG:
	if c1 != 0 {
		cx = cu
		eY = cv
		bL = c1
		goto aH
	}
	eV = cu
	cw = cv
aI:
	eW = cw + 8
	eX = eV + -96
	i6 = *(*int64)(unsafe.Add(a, uint32(cw)))
	gc = -9187201950435737472
	gd = i6 & gc
	if gd == gc {
		eV = eX
		cw = eW
		goto aI
	}
	cx = eX
	eY = eW
	bL = gd ^ -9187201950435737472
aH:
	eZ = 0
	e0 = cx + (eZ-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bL)))>>3))*12
	hI = *(*int32)(unsafe.Add(a, uint32(e0+-12)))
	if hI != eZ {
		hJ = *(*int32)(unsafe.Add(a, uint32(e0+-8)))
		Fn12726(m, hJ)
		a = m.M
	}
	e1 = eU + -1
	if e1 != 0 {
		cu = cx
		cv = eY
		eU = e1
		c1 = (bL + -1) & bL
		goto aG
	}
aF:
	e2 = cs * 12 & -8
	if e2+cs != -25 {
		hK = *(*int32)(unsafe.Add(a, uint32(b)+112))
		Fn12726(m, hK-e2+-16)
		a = m.M
	}
aE:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hL == 0 {
		goto D
	}
	if 9 < uint32(o) {
		goto D
	}
	if int32(1)<<(uint(o)%32)&888 != 0 {
		goto j
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	e3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e3 {
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e4
	if e4 != 0 {
		goto a
	}
	Fn2144(m, U)
	a = m.M
	goto a
E:
	v = eQ
	o = eR
	w = eS
	x = base.I32_wrap_i64(int64(uint64(c0) >> 32))
	y = base.I32_wrap_i64(c0)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bw
	eQ = bw
	eR = cr
	c0 = r
	eS = ax
	goto E
aJ:
	bw = az
	cr = 17
	goto r
s:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto j
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eG == 0 {
		goto aK
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i3 = *(*int64)(unsafe.Add(a, uint32(cm)))
	eH = eG
	cn = cm
	co = cm + 8
	cZ = (i3 ^ -1) & -9187201950435737472
aL:
	if cZ != 0 {
		cq = cn
		eL = co
		bK = cZ
		goto aM
	}
	eI = cn
	cp = co
aN:
	eJ = cp + 8
	eK = eI + -96
	i4 = *(*int64)(unsafe.Add(a, uint32(cp)))
	ga = -9187201950435737472
	gb = i4 & ga
	if gb == ga {
		eI = eK
		cp = eJ
		goto aN
	}
	cq = eK
	eL = eJ
	bK = gb ^ -9187201950435737472
aM:
	eM = 0
	eN = cq + (eM-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bK)))>>3))*12
	hF = *(*int32)(unsafe.Add(a, uint32(eN+-12)))
	if hF != eM {
		hG = *(*int32)(unsafe.Add(a, uint32(eN+-8)))
		Fn12726(m, hG)
		a = m.M
	}
	eO = eH + -1
	if eO != 0 {
		eH = eO
		cn = cq
		co = eL
		cZ = (bK + -1) & bK
		goto aL
	}
aK:
	eP = cl * 12 & -8
	if eP+cl == -25 {
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12726(m, hH-eP+-16)
	a = m.M
	goto j
F:
	if dl != 125 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az + 1
	goto s
t:
	eE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eE {
		v = aS
		o = aT
		w = aU
		x = aV
		y = aW
		goto b
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eF
	if eF != 0 {
		v = aS
		o = aT
		w = aU
		x = aV
		y = aW
		goto b
	}
	Fn2144(m, V)
	a = m.M
	v = aS
	o = aT
	w = aU
	x = aV
	y = aW
	goto b
G:
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		v = br
		o = bs
		w = bt
		x = bu
		y = bv
		goto b
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eD
	if eD != 0 {
		v = br
		o = bs
		w = bt
		x = bu
		y = bv
		goto b
	}
	Fn2144(m, X)
	a = m.M
	v = br
	o = bs
	w = bt
	x = bu
	y = bv
	goto b
H:
	br = eB
	bs = 6
	bt = bm
	bu = as
	bv = ax
	goto G
aO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	es = 0
	et = 0
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[35])))
	if bq == et {
		goto aR
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[35]))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[36]))) = hC + -1
	Fn2197(m, bq)
	a = m.M
	at = bq
aS:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = 0
	ev = *(*int32)(unsafe.Add(a, _consts[2]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+3836)))
	ex = ew + 4
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cj = at + -8
	*(*int32)(unsafe.Add(a, uint32(ey))) = cj
	ez = at + -4
	hD = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey | hD&3
	*(*int32)(unsafe.Add(a, uint32(at+16))) = es
	*(*int32)(unsafe.Add(a, uint32(at+8))) = es
	eA = ev + 3824
	hE = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hE + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ew
	*(*int32)(unsafe.Add(a, uint32(ex))) = cj
	ck = at
aT:
	if ck == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	goto a
aU:
	hA = *(*int32)(unsafe.Add(a, uint32(aN+aq)))
	if hA != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	er = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < er {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = er + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aW:
	ep = bd + ao
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ep+2))))
	if hy|hz<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	eq = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < eq {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = eq + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aY:
	en = ba + am
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(en+2))))
	if hw|hx<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	eo = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < eo {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = eo + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ag:
	gx = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[40])))
	if bh == gx {
		goto a0
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[40]))) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[41]))) = gz + -1
	Fn2197(m, bh)
	a = m.M
	T = bh
a1:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+3836)))
	de = dd + 4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bQ = T + -8
	*(*int32)(unsafe.Add(a, uint32(df))) = bQ
	dg = T + -4
	gA = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = df | gA&3
	*(*int32)(unsafe.Add(a, uint32(T+28))) = db
	*(*int32)(unsafe.Add(a, uint32(T+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(T+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(T+8))) = db
	dh = dc + 3824
	gB = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = gB + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dd
	*(*int32)(unsafe.Add(a, uint32(de))) = bQ
	U = T
a2:
	if U == 0 {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, _consts[9]))
	if di != 0 {
		bR = di
		goto a3
	}
	gC = Fn8643(m)
	a = m.M
	bR = gC
a3:
	gD = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bR)))
	dj = *(*int32)(unsafe.Add(a, _consts[10]))
	if dj != 0 {
		ar = dj
		goto a4
	}
	gF = Fn8644(m)
	a = m.M
	ar = gF
a4:
	gG = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, gE)
	a = m.M
	gI = 0
	iP = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iQ
	a5 = *(*int64)(unsafe.Add(a, uint32(ar+8)))
	a6 = a5 ^ base.I64_extend_i32_u(gH)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	G = -6364136223846793006
	Z = (a6<<(uint(c)%64) | a6&d<<(uint(e)%64) | (a6&f<<(uint(g)%64) | a6&h<<(uint(i)%64)) | (int64(uint64(a5)>>(uint(i)%64))&h | int64(uint64(a5)>>(uint(g)%64))&f | (int64(uint64(a5)>>(uint(e)%64))&d | int64(uint64(a5)>>(uint(c)%64))))) * G
	H = 3278503208170049880
	bG = Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64)))) ^ a6*H
	f2 = *(*int64)(unsafe.Add(a, uint32(ar)+56))
	I = bG ^ f2
	aa = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * G
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)+32))
	J = I*H ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) ^ f3
	ab = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * G
	z = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ J*H
	K = *(*int64)(unsafe.Add(a, uint32(ar)))
	bH = K ^ -1
	ac = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bH
	bI = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^z*bI, z)
	f4 = *(*int64)(unsafe.Add(a, uint32(ar)+48))
	L = bG ^ f4
	ad = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * G
	f5 = *(*int64)(unsafe.Add(a, uint32(ar)+40))
	N = L*H ^ (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) ^ f5
	ae = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * G
	A = ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64)))) ^ N*H
	af = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * bH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(af<<(uint(c)%64)|af&d<<(uint(e)%64)|(af&f<<(uint(g)%64)|af&h<<(uint(i)%64))|(int64(uint64(af)>>(uint(i)%64))&h|int64(uint64(af)>>(uint(g)%64))&f|(int64(uint64(af)>>(uint(e)%64))&d|int64(uint64(af)>>(uint(c)%64))))^A*bI, A)
	O = bG ^ f5
	ag = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * G
	P = f2 ^ (O*H ^ (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))))
	ah = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * G
	B = ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64)))) ^ P*H
	ai = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * bH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(ai<<(uint(c)%64)|ai&d<<(uint(e)%64)|(ai&f<<(uint(g)%64)|ai&h<<(uint(i)%64))|(int64(uint64(ai)>>(uint(i)%64))&h|int64(uint64(ai)>>(uint(g)%64))&f|(int64(uint64(ai)>>(uint(e)%64))&d|int64(uint64(ai)>>(uint(c)%64))))^B*bI, B)
	Q = bG ^ f3
	aj = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * G
	R = f4 ^ (Q*H ^ (aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64))))))
	ak = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * G
	r = ak<<(uint(c)%64) | ak&d<<(uint(e)%64) | (ak&f<<(uint(g)%64) | ak&h<<(uint(i)%64)) | (int64(uint64(ak)>>(uint(i)%64))&h | int64(uint64(ak)>>(uint(g)%64))&f | (int64(uint64(ak)>>(uint(e)%64))&d | int64(uint64(ak)>>(uint(c)%64)))) ^ R*H
	al = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * bH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(al<<(uint(c)%64)|al&d<<(uint(e)%64)|(al&f<<(uint(g)%64)|al&h<<(uint(i)%64))|(int64(uint64(al)>>(uint(i)%64))&h|int64(uint64(al)>>(uint(g)%64))&f|(int64(uint64(al)>>(uint(e)%64))&d|int64(uint64(al)>>(uint(c)%64))))^r*bI, r)
	dk = 4
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bS = gJ + 1
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bT) <= uint32(bS) {
		bw = bS
		cr = dk
		goto r
	}
	j = l1 + 12
	gK = *(*int32)(unsafe.Add(a, uint32(j)))
	az = bS
a5:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(gK+az))))
	bU = dl + -9
	if 25 < uint32(bU) {
		goto F
	}
	if int32(1)<<(uint(bU)%32)&8388627 != 0 {
		goto a6
	}
	if bU != 25 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	dm = 48
	s = b + dm
	gL = m.G0
	k = gL - dm
	m.G0 = k
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, dn, bi, gM, l1, 0)
	a = m.M
	iR = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iS
	bj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gN != 1 {
		goto a7
	}
	iT = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = iU
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bj
I:
	m.G0 = k + 48
	dq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dr != -1 {
		eQ = dq
		eR = dr
		c0 = bJ
		eS = aP
		goto E
	}
	if aP == 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bJ
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(bJ), base.I32_wrap_i64(int64(uint64(bJ)>>32)), gP)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ds == -1 {
		goto a8
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = gQ
	o = ds
	w = gR
	x = base.I32_wrap_i64(int64(uint64(f6) >> 32))
	y = base.I32_wrap_i64(f6)
	goto b
ab:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = gu + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bf) <= uint32(bN) {
		bP = bN
		goto a9
	}
	c7 = b + 100
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = bN
ba:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(gv+ay))))
	c8 = bO + -9
	if 23 < uint32(c8) {
		goto C
	}
	if int32(1)<<(uint(c8)%32)&8388627 == 0 {
		goto C
	}
	c9 = ay + 1
	if bf != c9 {
		ay = c9
		goto ba
	}
	bP = bf
a9:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bP
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gw != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ah:
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+112, gj, gk, gl, l1, base.B2i32(gm == 2))
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gn != 0 {
		goto bb
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = gs
	n = gq
	fK = gp
	aH = gr
	goto B
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	be = aM + 5
	aq = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = aM + 4
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gi = base.B2i32(uint32(S) <= uint32(aO))
	if uint32(S) <= uint32(aO) {
		goto n
	}
	if uint32(aq) <= uint32(be) {
		goto aU
	}
	goto n
af:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bc = bb + 4
	ao = bb + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = bb + 3
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gh = base.B2i32(uint32(ap) <= uint32(aL))
	if uint32(ap) <= uint32(aL) {
		goto m
	}
	if uint32(ao) <= uint32(bc) {
		goto aW
	}
	goto m
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = a8 + 4
	am = a8 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = a8 + 3
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gg = base.B2i32(uint32(an) <= uint32(aK))
	if uint32(an) <= uint32(aK) {
		goto l
	}
	if uint32(am) <= uint32(a9) {
		goto aY
	}
	goto l
bb:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c6 == -1 {
		n = c4
		fK = c3
		aH = c5
		goto B
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6
	goto a
a0:
	da = Fn4220(m, 20190240)
	a = m.M
	if da != 0 {
		T = da
		goto a1
	}
	Fn1777(m, 20193444)
	a = m.M
	U = 0
	goto a2
a8:
	as = l1 + 24
	bW = b + 160
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if uint32(C+-2) < 62 {
		goto bc
	}
	if du&1 != 0 {
		goto bd
	}
	dv = Fn3049(m, bk, C)
	a = m.M
	if dv != 0 {
		bZ = dv
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	bw = bT
	cr = dk
	goto r
a6:
	dt = az + 1
	if bT != dt {
		az = dt
		goto a5
	}
	goto be
a7:
	iV = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iW
	if uint32(bi) <= uint32(bj) {
		bV = bj
		goto J
	}
	aA = bj
bf:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dn+aA))))
	switch gO + -9 {
	case 0, 1, 4, 23:
		goto bg
	default:
	case 49:
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
	dp = aA
bi:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dp
	goto I
bh:
	iX = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = iY
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(s))) = 4
	dp = bV
	goto bi
bj:
	bV = bi
	goto J
bg:
	do = aA + 1
	if bi != do {
		aA = do
		goto bf
	}
	goto bj
K:
	dI = 6
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b0) < uint32(b1) {
		goto bk
	}
	aS = b0
	aT = dI
	aU = aP
	aV = as
	aW = ax
	goto t
bl:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = bZ
	goto K
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if dy != 0 {
		dH = dy
		goto bm
	}
	gT = 0
	dz = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gT
	if dz != 0 {
		t = dz
		goto c
	}
	gU = 0
	dA = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gU
	if dA != 0 {
		t = dA
		goto c
	}
	gV = 0
	dB = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gV
	if dB != 0 {
		t = dB
		goto c
	}
	gW = 0
	dC = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gW
	if dC != 0 {
		t = dC
		goto c
	}
	gX = 0
	dD = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = gX
	if dD != 0 {
		t = dD
		goto c
	}
	gY = 0
	dE = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gY
	if dE != 0 {
		t = dE
		goto c
	}
	gZ = 0
	dF = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = gZ
	if dF != 0 {
		t = dF
		goto c
	}
	g0 = 0
	dG = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = g0
	if dG != 0 {
		t = dG
		goto c
	}
	bY = Fn12722(m, 40)
	a = m.M
	if bY == 0 {
		goto bl
	}
	Fn11346(m, bY)
	a = m.M
	t = bY
c:
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	dH = t
bm:
	g1 = Fn11347(m, dH, bk, C, du&1)
	a = m.M
	bZ = g1
	goto u
bd:
	if uint32(C) < 2 {
		goto bn
	}
	bX = Fn3042(m, C, 127)
	a = m.M
	if bX == 0 {
		goto bo
	}
	dw = Fn3222(m, bX)
	a = m.M
	if C == 0 {
		goto bp
	}
	base.MemoryCopy(m, dw, bk, C)
bp:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(dw+C))) = uint8(gS)
	V = bX
	goto K
bo:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	dx = Fn3049(m, bk, C)
	a = m.M
	if dx != 0 {
		bZ = dx
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	g2 = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = b0
bq:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g2+b2))))
	dK = dJ + -9
	if 23 < uint32(dK) {
		goto br
	}
	if int32(1)<<(uint(dK)%32)&8388627 != 0 {
		goto bs
	}
br:
	b3 = b + 48
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dL == 0 {
		goto bt
	}
	g3 = dL + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g3)
	Fn11290(m, b3, l1, dJ)
	a = m.M
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	g5 = g4 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g5)
bu:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dM != -1 {
		f7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		g7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aS = g7
		aT = dM
		aU = aQ
		aV = base.I32_wrap_i64(int64(uint64(f7) >> 32))
		aW = base.I32_wrap_i64(f7)
		goto t
	}
	g8 = m.G0
	bl = g8 - 16
	m.G0 = bl
	dN = Fn1807(m, U, V, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dN
	if dN == -1 {
		goto bv
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dO {
		goto L
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dP
	if dP != 0 {
		goto L
	}
	Fn2144(m, aQ)
	a = m.M
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto M
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto M
	}
	Fn2144(m, V)
	a = m.M
M:
	m.G0 = bl + 16
bw:
	l = b + 48
	g9 = m.G0
	D = g9 - 32
	m.G0 = D
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aB) <= uint32(b5) {
		dW = b5
		goto N
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = b5
bx:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+aC))))
	switch dT + -9 {
	case 0, 1, 4, 23:
		goto by
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bz
	case 35:
		goto bA
	default:
	}
	if dT == 125 {
		goto bB
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
e:
	m.G0 = D + 32
	dX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dY == -1 {
		goto bC
	}
	v = dX
	o = dY
	w = bm
	x = base.I32_wrap_i64(int64(uint64(a7) >> 32))
	y = base.I32_wrap_i64(a7)
	goto b
bD:
	aS = b1
	aT = dI
	aU = aP
	aV = as
	aW = ax
	goto t
bs:
	b4 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if b1 != b4 {
		b2 = b4
		goto bq
	}
	goto bD
bt:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 22
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = g6
	goto bu
bv:
	Fn11345(m, bl+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if dU == 125 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dW
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto e
bF:
	dW = aB
	goto N
by:
	b9 = aC + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b9
	if aB != b9 {
		aC = b9
		goto bx
	}
	goto bF
bB:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC + 1
	goto e
bA:
	b6 = aC + 1
	if uint32(aB) <= uint32(b6) {
		b8 = b6
		goto P
	}
	W = b6
bG:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dS+W))))
	b7 = dU + -9
	if 25 < uint32(b7) {
		goto O
	}
	if int32(1)<<(uint(b7)%32)&8388627 != 0 {
		goto bH
	}
	if b7 != 25 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	Fn11300(m, D+12, j, l1)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ha != -1 {
		hb = *(*int32)(unsafe.Add(a, uint32(D)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = hb
		iZ = *(*int64)(unsafe.Add(a, uint32(D)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(D)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = i0
		goto e
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b8
	goto e
bI:
	b8 = aB
	goto P
bH:
	dV = W + 1
	if uint32(dV) < uint32(aB) {
		W = dV
		goto bG
	}
	goto bI
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto e
bC:
	if bm == 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a7
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(a7), base.I32_wrap_i64(int64(uint64(a7)>>32)), hc)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dZ != -1 {
		f8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		hd = *(*int32)(unsafe.Add(a, uint32(b)+64))
		he = *(*int32)(unsafe.Add(a, uint32(b)+52))
		v = hd
		o = dZ
		w = he
		x = base.I32_wrap_i64(int64(uint64(f8) >> 32))
		y = base.I32_wrap_i64(f8)
		goto b
	}
	ca = b + 8
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if uint32(E+-2) < 62 {
		goto bJ
	}
	if d0&1 != 0 {
		goto bK
	}
	d1 = Fn3049(m, bn, E)
	a = m.M
	if d1 != 0 {
		cd = d1
		goto v
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ce) < uint32(cf) {
		goto bL
	}
	eB = ce
	goto H
bM:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	X = cd
	goto Q
bJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if d4 != 0 {
		ed = d4
		goto bN
	}
	hg = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hg
	if d5 != 0 {
		u = d5
		goto d
	}
	hh = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hh
	if d6 != 0 {
		u = d6
		goto d
	}
	hi = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = hi
	if d7 != 0 {
		u = d7
		goto d
	}
	hj = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = hj
	if d8 != 0 {
		u = d8
		goto d
	}
	hk = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = hk
	if d9 != 0 {
		u = d9
		goto d
	}
	hl = 0
	ea = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = hl
	if ea != 0 {
		u = ea
		goto d
	}
	hm = 0
	eb = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = hm
	if eb != 0 {
		u = eb
		goto d
	}
	hn = 0
	ec = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = hn
	if ec != 0 {
		u = ec
		goto d
	}
	cc = Fn12722(m, 40)
	a = m.M
	if cc == 0 {
		goto bM
	}
	Fn11346(m, cc)
	a = m.M
	u = cc
d:
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	ed = u
bN:
	ho = Fn11347(m, ed, bn, E, d0&1)
	a = m.M
	cd = ho
	goto v
bK:
	if uint32(E) < 2 {
		goto bO
	}
	cb = Fn3042(m, E, 127)
	a = m.M
	if cb == 0 {
		goto bP
	}
	d2 = Fn3222(m, cb)
	a = m.M
	if E == 0 {
		goto bQ
	}
	base.MemoryCopy(m, d2, bn, E)
bQ:
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(d2+E))) = uint8(hf)
	X = cb
	goto Q
bP:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	d3 = Fn3049(m, bn, E)
	a = m.M
	if d3 != 0 {
		cd = d3
		goto v
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	cg = ce
bR:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(hp+cg))))
	ef = ee + -9
	if 23 < uint32(ef) {
		goto bS
	}
	if int32(1)<<(uint(ef)%32)&8388627 != 0 {
		goto bT
	}
bS:
	ch = b + 48
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eg == 0 {
		goto bU
	}
	hq = eg + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hq)
	Fn11290(m, ch, l1, ee)
	a = m.M
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	hs = hr + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hs)
bV:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eh != -1 {
		f9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		hu = *(*int32)(unsafe.Add(a, uint32(b)+64))
		br = hu
		bs = eh
		bt = aR
		bu = base.I32_wrap_i64(int64(uint64(f9) >> 32))
		bv = base.I32_wrap_i64(f9)
		goto G
	}
	hv = m.G0
	bo = hv - 16
	m.G0 = bo
	ei = Fn1807(m, U, X, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ei
	if ei == -1 {
		goto bW
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto R
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto R
	}
	Fn2144(m, aR)
	a = m.M
R:
	el = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < el {
		goto S
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = em
	if em != 0 {
		goto S
	}
	Fn2144(m, X)
	a = m.M
S:
	m.G0 = bo + 16
	goto bw
bX:
	eB = cf
	goto H
bT:
	ci = cg + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ci
	if cf != ci {
		cg = ci
		goto bR
	}
	goto bX
bU:
	*(*int32)(unsafe.Add(a, uint32(ch))) = 22
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = ht
	goto bV
bW:
	Fn11345(m, bo+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	ck = et
	goto aT
aR:
	eu = Fn4220(m, 20187664)
	a = m.M
	if eu == 0 {
		goto bY
	}
	at = eu
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e7
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if e8 != 0 {
		goto bZ
	}
	bA = ay
	aG = 22
	bB = bf
	bM = f1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if h3 == 0 {
		goto T
	}
	if 9 < uint32(aG) {
		goto T
	}
	if int32(1)<<(uint(aG)%32)&888 != 0 {
		goto b0
	}
T:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h4
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
	fx = 8
	fy = b + fx
	cI = *(*int32)(unsafe.Add(a, uint32(fy)+36))
	if uint32(fx) < uint32(cI) {
		goto b1
	}
	if cI == 0 {
		goto U
	}
	cJ = b + 12
	fz = cI
b2:
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fB
	if fB != 0 {
		goto V
	}
	Fn2144(m, cK)
	a = m.M
V:
	fC = fz + -1
	if fC != 0 {
		cJ = cJ + 4
		fz = fC
		goto b2
	}
U:
	goto a
aD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jf
	Fn11309(m, b+48, b+112)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h9 == 0 {
		goto b3
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jj
	bD = b + 92
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fJ = 0
	ib = m.G0
	p = ib - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fJ
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p
	ic = Fn8814(m, b+112, p+12)
	a = m.M
	if ic == fJ {
		goto b4
	}
	Fn8600(m, 20089860, 55, p+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	e9 = -1
	hM = e8 + e9
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hM)
	Fn11290(m, b+112, l1, bO)
	a = m.M
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fa = hN + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fa)
	cy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fb != e9 {
		hO = *(*int32)(unsafe.Add(a, uint32(b)+128))
		i7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bA = hO
		aG = fb
		bB = cy
		bM = i7
		goto w
	}
	F = b + 8
	bx = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if uint32(bx) < 9 {
		goto b5
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if fc != bx {
		cz = fc
		goto b6
	}
	Fn11307(m, F)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cz = hP
b6:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cz + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(hQ+cz<<2))) = cy
b7:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cB) < uint32(fg) {
		goto b8
	}
	au = cB
	av = 3
	aw = ax
f:
	bA = au
	aG = av
	bB = aw&255<<8 | 1
	bM = f1
	goto w
b5:
	fd = b + 12
	if bx == 8 {
		goto b9
	}
	cA = b + 44
	fe = bx
	ff = fd
ca:
	*(*int32)(unsafe.Add(a, uint32(ff+fe<<2))) = cy
	hT = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = hT + 1
	goto b7
b9:
	Fn11307(m, F)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cA = fd
	fe = hR
	ff = hS
	goto ca
b8:
	fh = b + 12
	fi = cB
	aD = fg
	cC = fa
	aE = ax
cb:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = fi
cc:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+aF))))
	switch fk + -9 {
	case 0, 1, 4, 23:
		goto cd
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto ce
	case 35:
		goto cf
	default:
	}
	if fk == 93 {
		goto cg
	}
ce:
	au = aF
	av = 8
	aw = aE
	goto f
ch:
	au = cH
	av = 3
	aw = aY
	goto f
X:
	if aY != 93 {
		goto ci
	}
	au = aX
	av = 19
	aw = aE
	goto f
cg:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aF + 1
	goto W
cf:
	by = aF + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = by
	fl = 6
	if uint32(aD) <= uint32(by) {
		au = by
		av = fl
		aw = aE
		goto f
	}
	aX = by
cj:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(fj+aX))))
	fm = aY + -9
	if 23 < uint32(fm) {
		goto X
	}
	if int32(1)<<(uint(fm)%32)&8388627 == 0 {
		goto X
	}
	cE = aX + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cE
	if aD != cE {
		aX = cE
		goto cj
	}
	au = aD
	av = fl
	aw = aE
	goto f
ck:
	au = aD
	av = 3
	aw = aE
	goto f
cd:
	cD = aF + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cD
	if aD != cD {
		aF = cD
		goto cc
	}
	goto ck
ci:
	if cC&255 != 0 {
		goto cl
	}
	fq = aX
	fr = 22
cm:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bA = fq
	aG = fr
	bB = hX
	bM = i8
	goto w
cn:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bz) < 9 {
		goto co
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ft != bz {
		cF = ft
		goto cp
	}
	Fn11307(m, b+8)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cF = hY
cp:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(hZ+cF<<2))) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF + 1
cq:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cH) < uint32(fw) {
		fi = cH
		aD = fw
		cC = fo
		aE = aY
		goto cb
	}
	goto ch
cl:
	fn = -1
	hU = cC + fn
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(hU)
	Fn11290(m, b+112, l1, aY)
	a = m.M
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fo = hV + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fp == fn {
		goto cn
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fq = hW
	fr = fp
	goto cm
co:
	if bz != 8 {
		fu = bz
		cG = b + 44
		fv = fh
		goto cr
	}
	Fn11307(m, b+8)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fu = h0
	cG = fh
	fv = h1
cr:
	*(*int32)(unsafe.Add(a, uint32(fv+fu<<2))) = fs
	h2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = h2 + 1
	goto cq
b0:
	bC = b + 112
	h5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	switch h5 + -1 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
x:
	goto W
b1:
	fD = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if fE == 0 {
		goto cu
	}
	cL = fD
	fF = fE
cv:
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fG {
		goto Y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = fH
	if fH != 0 {
		goto Y
	}
	Fn2144(m, cM)
	a = m.M
Y:
	fI = fF + -1
	if fI != 0 {
		cL = cL + 4
		fF = fI
		goto cv
	}
cu:
	Fn12725(m, fD)
	a = m.M
	goto U
Z:
	h8 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	Fn12725(m, h8)
	a = m.M
	goto x
ct:
	h7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if h7 != 0 {
		goto Z
	}
	goto x
cs:
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if h6 == 0 {
		goto x
	}
	goto Z
b3:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ig
	goto a
cw:
	Fn9035(m, b+112)
	a = m.M
	jl = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jm
	ie = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ie
	goto a
b4:
	id = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = id
	jk = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bD)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = ia
	*(*int32)(unsafe.Add(a, uint32(bD))) = 2
	m.G0 = p + 32
	goto cw
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN
	goto a
aA:
	if uint32(n) < 2 {
		goto cx
	}
	if n != 0 {
		goto cy
	}
	q = 20275416
k:
	if q == 0 {
		goto cz
	}
	is = m.G0
	fP = 16
	bE = is - fP
	m.G0 = bE
	it = *(*int32)(unsafe.Add(a, uint32(q+4)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it+87))))
	if iu&fP != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = q
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[42]))
	ix = Fn4103(m, iw, 16977036, bE)
	a = m.M
	bF = iv
aa:
	m.G0 = bE + 16
	if n == 0 {
		goto cB
	}
	base.MemoryCopy(m, bF, aH, n)
cB:
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+n))) = uint8(iz)
	cN = q
	goto q
aB:
	if aH != 0 {
		fL = 0
		ij = Fn3050(m, aH, n, 1, fL, fL)
		a = m.M
		aZ = ij
		goto p
	}
	if n == 0 {
		aZ = 20275416
		goto p
	}
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, il, 16907861)
	a = m.M
	aZ = ik
	goto p
cz:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	if -1 < n {
		goto cC
	}
	iA = 0
	iB = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, iB, 16907809)
	a = m.M
	a0 = iA
y:
	if a0 != 0 {
		cN = a0
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	fM = 1
	if !(-1 < n) {
		im = 0
		in = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, in, 16786371)
		a = m.M
		q = im
		goto k
	}
	if !(uint32(n) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(fM))%32)))) {
		io = Fn4137(m)
		a = m.M
		q = io
		goto k
	}
	Y = Fn2372(m, 20+fM*(n+1))
	a = m.M
	if Y == 0 {
		ip = Fn4137(m)
		a = m.M
		q = ip
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = 20225472
	fN = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < fN {
		goto cD
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = fN + 1
cD:
	Fn2197(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = n
	fO = Y + 16
	iq = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = iq&-256 | 4 | 64 | 32
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+20+n))) = uint8(ir)
	q = Y
	goto k
cA:
	fQ = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if fQ&32 == 0 {
		goto cE
	}
	if fQ&64 != 0 {
		goto cF
	}
	fR = 28
cG:
	bF = q + fR
	goto aa
cE:
	iy = *(*int32)(unsafe.Add(a, uint32(q+28)))
	bF = iy
	goto aa
cF:
	fR = 20
	goto cG
cC:
	if aH != 0 {
		fS = 0
		iC = Fn3050(m, aH, n, 1, fS, fS)
		a = m.M
		a0 = iC
		goto y
	}
	if n == 0 {
		a0 = 20275416
		goto y
	}
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, iE, 16907861)
	a = m.M
	a0 = iD
	goto y
au:
	cO = S
	goto av
o:
	aI = 6
	aJ = cO
	goto g
aw:
	fT = 6
	goto ax
ay:
	fU = be
	goto az
ao:
	cT = ap
	goto ap
A:
	a1 = 6
	a2 = cT
	goto i
aq:
	fW = 6
	goto ar
as:
	fX = bc
	goto at
ai:
	cW = an
	goto aj
z:
	a3 = 6
	a4 = cW
	goto h
ak:
	fZ = 6
	goto al
am:
	f0 = a9
	goto an
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, fL, b, cV, fM, a5, a6, aj, a7, aH, ak, fN, a8, a9, al, ba int32
	var aI, am, fO, aJ, bb, an, aK, aL, R, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, cW, cX, cY, cZ, fZ, f0, bK, bc, c0, f1, av, bL, c1 int32
	var c2, bM, f2, f3, bd, be, f4, f5, c3, S, c4, c5, c6, c7, c8, bN int32
	var c9, f6, da, f7, T, db, f8, bO, f9, ga, dc, gb, ao, gc, gd, ge int32
	var dd, gf, bP, bQ, j, gg, aw, de, bR, df, s, gh, k, dg, bf, gi int32
	var bg, gj, ax, gk, dh, bS, di, dj, aM, dk, bh, dl, gl, gm, dm, bT int32
	var ap, bU, gn, dn, bV, do, gp, dp, B, dq, bW, gq, bX, dr, ds, bY int32
	var dt, gr, gs, gt, gu, aN, du, gv, bZ, gw, bi, dv, dw, dx, dy, dz int32
	var l, gx, C, b0, ay, dA, az, dB, b1, U, dC, b2, gy, gz, dD, b3 int32
	var b4, dE, dF, bj, dG, bk, dH, gA, gB, b5, aq, b6, gC, dI, b7, dJ int32
	var gD, dK, D, b8, gE, b9, dL, dM, ca, dN, gF, gG, gH, gI, aO, dO int32
	var gJ, cb, gK, bl, dP, dQ, dR, dS, dT, dU, gL, gM, dV, dW, gN, gO int32
	var dX, gP, dY, dZ, d0, bm, bn, gQ, gR, d1, ar, d2, d3, d4, d5, cc int32
	var d6, gS, d7, gT, cd, d8, bo, bp, bq, br, bs, d9, ea, aP, aQ, aR int32
	var aS, aT, eb, ec, ce, ed, cf, ee, cg, ch, ef, ci, eg, eh, cj, ei int32
	var ej, ek, gU, gV, el, em, gW, bt, ck, en, eo, ep, t, o, u, v int32
	var w, cl, eq, cm, cn, co, er, es, cp, et, eu, cq, ev, ew, ex, gX int32
	var gY, ey, ez, gZ, g0, eA, eB, eC, eD, eE, eF, eG, g1, g2, eH, cr int32
	var eI, g3, E, bu, eJ, g4, cs, g5, eK, g6, g7, ct, eL, eM, g8, cu int32
	var eN, eO, eP, aA, cv, aB, eQ, aC, eR, cw, bv, eS, aU, aV, eT, cx int32
	var eU, g9, ha, eV, eW, hb, eX, eY, hc, eZ, bw, e0, hd, cy, he, hf int32
	var hg, e1, cz, e2, hh, cA, e3, as, at, au, bx, aD, by, hi, hj, e4 int32
	var e5, cB, cC, e6, cD, e7, e8, e9, fa, fb, cE, fc, cF, fd, fe, ff int32
	var bz, hk, hl, hm, hn, ho, bA, hp, fg, hq, p, hr, hs, ht, hu, n int32
	var fh, aE, hv, hw, fi, hx, hy, hz, aW, fj, hA, hB, hC, V, hD, fk int32
	var fl, hE, hF, q, hG, fm, bB, hH, hI, hJ, hK, hL, fn, fo, hM, bC int32
	var hN, hO, hP, fp, hQ, hR, hS, aX, cG, cH, cI, hT, cJ, hU, cK, hV int32
	var cL, hW, fq, fr, aF, aG, cM, fs, hX, cN, hY, cO, hZ, ft, fu, aY int32
	var aZ, cP, fv, h0, cQ, h1, cR, h2, fw, fx, a0, a1 int32
	var fy, h3, h4, a2, a3, c, d, e, f, g, h, i, F, W, G, bD int64
	var fz, H, X, fA, I, Y, x, J, bE, Z, bF, fB, K, aa, fC, L int64
	var ab, y, ac, N, ad, O, ae, z, af, P, ag, Q, ah, r, ai, h5 int64
	var h6, h7, h8, h9, ia, ib, ic, bG, fD, fE, id, ie, ig, ih, a4, fF int64
	var fG, ii, cS, ij, fH, fI, bH, cT, ik, cU, il, fJ, fK, bI, im, in int64
	var bJ, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	_, _, _, _, _, _, _, _ = fN, fO, fP, ge, hL, hW, hZ, h2
	A = 0
	fy = 0
	fL = m.G0
	b = fL - 176
	m.G0 = b
	cV = l2 & 255
	switch cV + -91 {
	case 0:
		goto X
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Y
	case 11:
		goto Z
	case 19:
		goto aa
	case 25:
		goto ab
	case 32:
		goto ac
	default:
	}
	if cV == 34 {
		goto ad
	}
Y:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11298(m, l0, l1+12, l2, fM)
	a = m.M
a:
	m.G0 = b + 176
	return
j:
	if uint32(aj) < uint32(ak) {
		goto ae
	}
	cP = aj
af:
	if uint32(ak) <= uint32(aj) {
		goto x
	}
	fv = 10
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aj))))
	if h0 != 117 {
		a0 = fv
		a1 = aj
		goto f
	}
	cQ = a5 + 2
	if uint32(ak) <= uint32(cQ) {
		goto x
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+cQ))))
	if h1 != 108 {
		a0 = fv
		a1 = cQ
		goto f
	}
	if uint32(ak) <= uint32(aH) {
		a0 = 6
		a1 = cP
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aH))))
	h2 = base.B2i32(cR == 108)
	if cR == 108 {
		goto ag
	}
	fw = 10
ah:
	if cR == 108 {
		goto ai
	}
	fx = aH
aj:
	a0 = fw
	a1 = fx
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto a
k:
	if uint32(al) < uint32(am) {
		goto ak
	}
	cM = al
al:
	if uint32(am) <= uint32(al) {
		goto y
	}
	fs = 10
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ba+al))))
	if hX != 114 {
		aY = fs
		aZ = al
		goto g
	}
	cN = a8 + 2
	if uint32(am) <= uint32(cN) {
		goto y
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+cN))))
	if hY != 117 {
		aY = fs
		aZ = cN
		goto g
	}
	if uint32(am) <= uint32(aI) {
		aY = 6
		aZ = cM
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ba+aI))))
	hZ = base.B2i32(cO == 101)
	if cO == 101 {
		goto am
	}
	ft = 10
an:
	if cO == 101 {
		goto ao
	}
	fu = aI
ap:
	aY = ft
	aZ = fu
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto a
l:
	if uint32(an) < uint32(R) {
		goto aq
	}
	cH = an
ar:
	if uint32(R) <= uint32(an) {
		goto m
	}
	cI = 10
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aK+an))))
	if hT != 97 {
		aF = cI
		aG = an
		goto e
	}
	cJ = aJ + 2
	if uint32(R) <= uint32(cJ) {
		goto m
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(aK+cJ))))
	if hU != 108 {
		aF = cI
		aG = cJ
		goto e
	}
	cK = aJ + 3
	if uint32(R) <= uint32(cK) {
		goto m
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aK+cK))))
	if hV != 115 {
		aF = cI
		aG = cK
		goto e
	}
	if uint32(R) <= uint32(aL) {
		aF = 6
		aG = cH
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	hW = base.B2i32(cL == 101)
	if cL == 101 {
		goto as
	}
	fq = 10
at:
	if cL == 101 {
		goto au
	}
	fr = aL
av:
	aF = fq
	aG = fr
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	goto a
z:
	if fh&1 != 0 {
		goto aw
	}
	if -1 < n {
		goto ax
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hw, 16907809)
	a = m.M
	aW = hv
n:
	if aW != 0 {
		cG = aW
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if bL != 93 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av + 1
	eC = 0
	eD = Fn1558(m, eC)
	a = m.M
	if eD == eC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eD
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	goto a
b:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto aA
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eq == 0 {
		goto aB
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ik = *(*int64)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = cm + 8
	er = eq
	cU = (ik ^ -1) & -9187201950435737472
aC:
	if cU != 0 {
		cq = cn
		ev = co
		bI = cU
		goto aD
	}
	es = cn
	cp = co
aE:
	et = cp + 8
	eu = es + -96
	il = *(*int64)(unsafe.Add(a, uint32(cp)))
	fJ = -9187201950435737472
	fK = il & fJ
	if fK == fJ {
		es = eu
		cp = et
		goto aE
	}
	cq = eu
	ev = et
	bI = fK ^ -9187201950435737472
aD:
	ew = 0
	ex = cq + (ew-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3))*12
	gX = *(*int32)(unsafe.Add(a, uint32(ex+-12)))
	if gX != ew {
		gY = *(*int32)(unsafe.Add(a, uint32(ex+-8)))
		Fn12726(m, gY)
		a = m.M
	}
	ey = er + -1
	if ey != 0 {
		cn = cq
		co = ev
		er = ey
		cU = (bI + -1) & bI
		goto aC
	}
aB:
	ez = cl * 12 & -8
	if ez+cl != -25 {
		gZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
		Fn12726(m, gZ-ez+-16)
		a = m.M
	}
aA:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if g0 == 0 {
		goto B
	}
	if 9 < uint32(o) {
		goto B
	}
	if int32(1)<<(uint(o)%32)&888 != 0 {
		goto h
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eA {
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eB
	if eB != 0 {
		goto a
	}
	Fn2144(m, T)
	a = m.M
	goto a
C:
	t = en
	o = eo
	u = ep
	v = base.I32_wrap_i64(int64(uint64(cT) >> 32))
	w = base.I32_wrap_i64(cT)
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt
	en = bt
	eo = ck
	cT = r
	ep = A
	goto C
aF:
	bt = aw
	ck = 17
	goto p
q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ce == 0 {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ed == 0 {
		goto aG
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ii = *(*int64)(unsafe.Add(a, uint32(cf)))
	ee = ed
	cg = cf
	ch = cf + 8
	cS = (ii ^ -1) & -9187201950435737472
aH:
	if cS != 0 {
		cj = cg
		ei = ch
		bH = cS
		goto aI
	}
	ef = cg
	ci = ch
aJ:
	eg = ci + 8
	eh = ef + -96
	ij = *(*int64)(unsafe.Add(a, uint32(ci)))
	fH = -9187201950435737472
	fI = ij & fH
	if fI == fH {
		ef = eh
		ci = eg
		goto aJ
	}
	cj = eh
	ei = eg
	bH = fI ^ -9187201950435737472
aI:
	ej = 0
	ek = cj + (ej-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH)))>>3))*12
	gU = *(*int32)(unsafe.Add(a, uint32(ek+-12)))
	if gU != ej {
		gV = *(*int32)(unsafe.Add(a, uint32(ek+-8)))
		Fn12726(m, gV)
		a = m.M
	}
	el = ee + -1
	if el != 0 {
		ee = el
		cg = cj
		ch = ei
		cS = (bH + -1) & bH
		goto aH
	}
aG:
	em = ce * 12 & -8
	if em+ce == -25 {
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12726(m, gW-em+-16)
	a = m.M
	goto h
D:
	if de != 125 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw + 1
	goto q
r:
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		t = aP
		o = aQ
		u = aR
		v = aS
		w = aT
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		t = aP
		o = aQ
		u = aR
		v = aS
		w = aT
		goto b
	}
	Fn2144(m, B)
	a = m.M
	t = aP
	o = aQ
	u = aR
	v = aS
	w = aT
	goto b
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		t = bo
		o = bp
		u = bq
		v = br
		w = bs
		goto b
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		t = bo
		o = bp
		u = bq
		v = br
		w = bs
		goto b
	}
	Fn2144(m, D)
	a = m.M
	t = bo
	o = bp
	u = bq
	v = br
	w = bs
	goto b
F:
	bo = d8
	bp = 6
	bq = bj
	br = A
	bs = A
	goto E
aK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dZ = 0
	d0 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35])))
	if bn == d0 {
		goto aN
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35]))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36]))) = gR + -1
	Fn2197(m, bn)
	a = m.M
	ar = bn
aO:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+3836)))
	d4 = d3 + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	cc = ar + -8
	*(*int32)(unsafe.Add(a, uint32(d5))) = cc
	d6 = ar + -4
	gS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 | gS&3
	*(*int32)(unsafe.Add(a, uint32(ar+16))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = dZ
	d7 = d2 + 3824
	gT = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gT + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = d3
	*(*int32)(unsafe.Add(a, uint32(d4))) = cc
	cd = ar
aP:
	if cd == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
aQ:
	gP = *(*int32)(unsafe.Add(a, uint32(aK+an)))
	if gP != 1702063201 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bb
	dY = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < dY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = dY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aS:
	dW = ba + al
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dW+2))))
	if gN|gO<<16 != 6649202 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	dX = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aU:
	dU = a7 + aj
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dU+2))))
	if gL|gM<<16 != 7105653 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < dV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = dV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ac:
	f3 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	if be == f3 {
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41]))) = f5 + -1
	Fn2197(m, be)
	a = m.M
	S = be
aX:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+3836)))
	c7 = c6 + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bN = S + -8
	*(*int32)(unsafe.Add(a, uint32(c8))) = bN
	c9 = S + -4
	f6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 | f6&3
	*(*int32)(unsafe.Add(a, uint32(S+28))) = c4
	*(*int32)(unsafe.Add(a, uint32(S+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(S+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(S+8))) = c4
	da = c5 + 3824
	f7 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7))) = bN
	T = S
aY:
	if T == 0 {
		goto aL
	}
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	if db != 0 {
		bO = db
		goto aZ
	}
	f8 = Fn8643(m)
	a = m.M
	bO = f8
aZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(bO)))
	dc = *(*int32)(unsafe.Add(a, _consts[10]))
	if dc != 0 {
		ao = dc
		goto a0
	}
	gb = Fn8644(m)
	a = m.M
	ao = gb
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, ga)
	a = m.M
	ge = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h3
	h4 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h4
	a2 = *(*int64)(unsafe.Add(a, uint32(ao+8)))
	a3 = a2 ^ base.I64_extend_i32_u(gd)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	F = -6364136223846793006
	W = (a3<<(uint(c)%64) | a3&d<<(uint(e)%64) | (a3&f<<(uint(g)%64) | a3&h<<(uint(i)%64)) | (int64(uint64(a2)>>(uint(i)%64))&h | int64(uint64(a2)>>(uint(g)%64))&f | (int64(uint64(a2)>>(uint(e)%64))&d | int64(uint64(a2)>>(uint(c)%64))))) * F
	G = 3278503208170049880
	bD = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ a3*G
	fz = *(*int64)(unsafe.Add(a, uint32(ao)+56))
	H = bD ^ fz
	X = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * F
	fA = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	I = H*G ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) ^ fA
	Y = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * F
	x = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ I*G
	J = *(*int64)(unsafe.Add(a, uint32(ao)))
	bE = J ^ -1
	Z = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bE
	bF = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^x*bF, x)
	fB = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	K = bD ^ fB
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * F
	fC = *(*int64)(unsafe.Add(a, uint32(ao)+40))
	L = K*G ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) ^ fC
	ab = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * F
	y = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ L*G
	ac = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^y*bF, y)
	N = bD ^ fC
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * F
	O = fz ^ (N*G ^ (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))))
	ae = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * F
	z = ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64)))) ^ O*G
	af = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(af<<(uint(c)%64)|af&d<<(uint(e)%64)|(af&f<<(uint(g)%64)|af&h<<(uint(i)%64))|(int64(uint64(af)>>(uint(i)%64))&h|int64(uint64(af)>>(uint(g)%64))&f|(int64(uint64(af)>>(uint(e)%64))&d|int64(uint64(af)>>(uint(c)%64))))^z*bF, z)
	P = bD ^ fA
	ag = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * F
	Q = fB ^ (P*G ^ (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))))
	ah = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * F
	r = ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64)))) ^ Q*G
	ai = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ai<<(uint(c)%64)|ai&d<<(uint(e)%64)|(ai&f<<(uint(g)%64)|ai&h<<(uint(i)%64))|(int64(uint64(ai)>>(uint(i)%64))&h|int64(uint64(ai)>>(uint(g)%64))&f|(int64(uint64(ai)>>(uint(e)%64))&d|int64(uint64(ai)>>(uint(c)%64))))^r*bF, r)
	dd = 4
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = gf + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) <= uint32(bP) {
		bt = bP
		ck = dd
		goto p
	}
	j = l1 + 12
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = bP
a1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(gg+aw))))
	bR = de + -9
	if 25 < uint32(bR) {
		goto D
	}
	if int32(1)<<(uint(bR)%32)&8388627 != 0 {
		goto a2
	}
	if bR != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	df = 48
	s = b + df
	gh = m.G0
	k = gh - df
	m.G0 = k
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, dg, bf, gi, l1, 0)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h6
	bg = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gj != 1 {
		goto a3
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = h8
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bg
G:
	m.G0 = k + 48
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dk != -1 {
		en = dj
		eo = dk
		cT = bG
		ep = aM
		goto C
	}
	if aM == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bG
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(bG), base.I32_wrap_i64(int64(uint64(bG)>>32)), bh)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dl == -1 {
		goto a4
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = gl
	o = dl
	u = gm
	v = base.I32_wrap_i64(int64(uint64(fD) >> 32))
	w = base.I32_wrap_i64(fD)
	goto b
X:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = f0 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) <= uint32(bK) {
		bM = bK
		goto a5
	}
	c0 = b + 100
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = bK
a6:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f1+av))))
	c1 = bL + -9
	if 23 < uint32(c1) {
		goto A
	}
	if int32(1)<<(uint(c1)%32)&8388627 == 0 {
		goto A
	}
	c2 = av + 1
	if bc != c2 {
		av = c2
		goto a6
	}
	bM = bc
a5:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f2 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ad:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+112, fQ, fR, fS, l1, base.B2i32(fT == 2))
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fU != 0 {
		goto a7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fY
	n = fW
	fh = fV
	aE = fX
	goto z
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = aJ + 5
	an = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = aJ + 4
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fP = base.B2i32(uint32(R) <= uint32(aL))
	if uint32(R) <= uint32(aL) {
		goto l
	}
	if uint32(an) <= uint32(bb) {
		goto aQ
	}
	goto l
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = a8 + 4
	al = a8 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = a8 + 3
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fO = base.B2i32(uint32(am) <= uint32(aI))
	if uint32(am) <= uint32(aI) {
		goto k
	}
	if uint32(al) <= uint32(a9) {
		goto aS
	}
	goto k
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = a5 + 4
	aj = a5 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = a5 + 3
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fN = base.B2i32(uint32(ak) <= uint32(aH))
	if uint32(ak) <= uint32(aH) {
		goto j
	}
	if uint32(aj) <= uint32(a6) {
		goto aU
	}
	goto j
a7:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ == -1 {
		n = cX
		fh = cW
		aE = cY
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
aW:
	c3 = Fn4220(m, 20190240)
	a = m.M
	if c3 != 0 {
		S = c3
		goto aX
	}
	Fn1777(m, 20193444)
	a = m.M
	T = 0
	goto aY
a4:
	bT = b + 160
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	if gn != 0 {
		goto a8
	}
	dn = Fn3049(m, bU, ap)
	a = m.M
	if dn != 0 {
		B = dn
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bt = bQ
	ck = dd
	goto p
a2:
	dm = aw + 1
	if bQ != dm {
		aw = dm
		goto a1
	}
	goto a9
a3:
	h9 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ia
	if uint32(bf) <= uint32(bg) {
		bS = bg
		goto H
	}
	ax = bg
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dg+ax))))
	switch gk + -9 {
	case 0, 1, 4, 23:
		goto bb
	default:
	case 49:
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
	di = ax
bd:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = di
	goto G
bc:
	ib = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax + 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(s))) = 4
	di = bS
	goto bd
be:
	bS = bf
	goto H
bb:
	dh = ax + 1
	if bf != dh {
		ax = dh
		goto ba
	}
	goto be
bf:
	dq = 6
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bh) < uint32(bW) {
		goto bg
	}
	aP = bh
	aQ = dq
	aR = aM
	aS = A
	aT = A
	goto r
s:
	goto bf
a8:
	if uint32(ap) < 2 {
		goto bh
	}
	bV = Fn3042(m, ap, 127)
	a = m.M
	if bV == 0 {
		goto bi
	}
	do = Fn3222(m, bV)
	a = m.M
	if ap == 0 {
		goto bj
	}
	base.MemoryCopy(m, do, bU, ap)
bj:
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(do+ap))) = uint8(gp)
	B = bV
	goto s
bi:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dp = Fn3049(m, bU, ap)
	a = m.M
	if dp != 0 {
		B = dp
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = bh
bk:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+bX))))
	ds = dr + -9
	if 23 < uint32(ds) {
		goto bl
	}
	if int32(1)<<(uint(ds)%32)&8388627 != 0 {
		goto bm
	}
bl:
	bY = b + 48
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dt == 0 {
		goto bn
	}
	gr = dt + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gr)
	Fn11294(m, bY, l1, dr)
	a = m.M
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gt = gs + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gt)
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if du != -1 {
		fE = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gv = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aP = gv
		aQ = du
		aR = aN
		aS = base.I32_wrap_i64(int64(uint64(fE) >> 32))
		aT = base.I32_wrap_i64(fE)
		goto r
	}
	gw = m.G0
	bi = gw - 16
	m.G0 = bi
	dv = Fn1807(m, T, B, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = dv
	if dv == -1 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto I
	}
	Fn2144(m, aN)
	a = m.M
I:
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto J
	}
	Fn2144(m, B)
	a = m.M
J:
	m.G0 = bi + 16
bq:
	l = b + 48
	gx = m.G0
	C = gx - 32
	m.G0 = C
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ay) <= uint32(b0) {
		dE = b0
		goto K
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	az = b0
br:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+az))))
	switch dB + -9 {
	case 0, 1, 4, 23:
		goto bs
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bt
	case 35:
		goto bu
	default:
	}
	if dB == 125 {
		goto bv
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = C + 32
	dF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dG == -1 {
		goto bw
	}
	t = dF
	o = dG
	u = bj
	v = base.I32_wrap_i64(int64(uint64(a4) >> 32))
	w = base.I32_wrap_i64(a4)
	goto b
bx:
	aP = bW
	aQ = dq
	aR = aM
	aS = A
	aT = A
	goto r
bm:
	bZ = bX + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bZ
	if bW != bZ {
		bX = bZ
		goto bk
	}
	goto bx
bn:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 22
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = gu
	goto bo
bp:
	Fn11345(m, bi+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if dC == 125 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
bz:
	dE = ay
	goto K
bs:
	b4 = az + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b4
	if ay != b4 {
		az = b4
		goto br
	}
	goto bz
bv:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az + 1
	goto c
bu:
	b1 = az + 1
	if uint32(ay) <= uint32(b1) {
		b3 = b1
		goto M
	}
	U = b1
bA:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dA+U))))
	b2 = dC + -9
	if 25 < uint32(b2) {
		goto L
	}
	if int32(1)<<(uint(b2)%32)&8388627 != 0 {
		goto bB
	}
	if b2 != 25 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	Fn11300(m, C+12, j, l1)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if gy != -1 {
		gz = *(*int32)(unsafe.Add(a, uint32(C)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = gz
		id = *(*int64)(unsafe.Add(a, uint32(C)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(C)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = ie
		goto c
	}
	ig = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	goto c
bC:
	b3 = ay
	goto M
bB:
	dD = U + 1
	if uint32(dD) < uint32(ay) {
		U = dD
		goto bA
	}
	goto bC
by:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	goto c
bw:
	if bj == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a4
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(a4), base.I32_wrap_i64(int64(uint64(a4)>>32)), bk)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dH != -1 {
		fF = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gA = *(*int32)(unsafe.Add(a, uint32(b)+64))
		gB = *(*int32)(unsafe.Add(a, uint32(b)+52))
		t = gA
		o = dH
		u = gB
		v = base.I32_wrap_i64(int64(uint64(fF) >> 32))
		w = base.I32_wrap_i64(fF)
		goto b
	}
	b5 = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+12)))
	if gC != 0 {
		goto bD
	}
	dI = Fn3049(m, b6, aq)
	a = m.M
	if dI != 0 {
		D = dI
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bk) < uint32(b8) {
		goto bF
	}
	d8 = bk
	goto F
t:
	goto bE
bD:
	if uint32(aq) < 2 {
		goto bG
	}
	b7 = Fn3042(m, aq, 127)
	a = m.M
	if b7 == 0 {
		goto bH
	}
	dJ = Fn3222(m, b7)
	a = m.M
	if aq == 0 {
		goto bI
	}
	base.MemoryCopy(m, dJ, b6, aq)
bI:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(dJ+aq))) = uint8(gD)
	D = b7
	goto t
bH:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	dK = Fn3049(m, b6, aq)
	a = m.M
	if dK != 0 {
		D = dK
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = bk
bJ:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gE+b9))))
	dM = dL + -9
	if 23 < uint32(dM) {
		goto bK
	}
	if int32(1)<<(uint(dM)%32)&8388627 != 0 {
		goto bL
	}
bK:
	ca = b + 48
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dN == 0 {
		goto bM
	}
	gF = dN + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gF)
	Fn11294(m, ca, l1, dL)
	a = m.M
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gH = gG + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gH)
bN:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dO != -1 {
		fG = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
		bo = gJ
		bp = dO
		bq = aO
		br = base.I32_wrap_i64(int64(uint64(fG) >> 32))
		bs = base.I32_wrap_i64(fG)
		goto E
	}
	gK = m.G0
	bl = gK - 16
	m.G0 = bl
	dP = Fn1807(m, T, D, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dP
	if dP == -1 {
		goto bO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dR
	if dR != 0 {
		goto N
	}
	Fn2144(m, aO)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dT
	if dT != 0 {
		goto O
	}
	Fn2144(m, D)
	a = m.M
O:
	m.G0 = bl + 16
	goto bq
bP:
	d8 = b8
	goto F
bL:
	cb = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cb
	if b8 != cb {
		b9 = cb
		goto bJ
	}
	goto bP
bM:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 22
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = gI
	goto bN
bO:
	Fn11345(m, bl+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	cd = d0
	goto aP
aN:
	d1 = Fn4220(m, 20187664)
	a = m.M
	if d1 == 0 {
		goto bQ
	}
	ar = d1
	goto aO
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eF != 0 {
		goto bR
	}
	bx = av
	aD = 22
	by = bc
	bJ = fy
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hi == 0 {
		goto P
	}
	if 9 < uint32(aD) {
		goto P
	}
	if int32(1)<<(uint(aD)%32)&888 != 0 {
		goto bS
	}
P:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hj
	io = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	e4 = 8
	e5 = b + e4
	cB = *(*int32)(unsafe.Add(a, uint32(e5)+36))
	if uint32(e4) < uint32(cB) {
		goto bT
	}
	if cB == 0 {
		goto Q
	}
	cC = b + 12
	e6 = cB
bU:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e7 {
		goto R
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8
	if e8 != 0 {
		goto R
	}
	Fn2144(m, cD)
	a = m.M
R:
	e9 = e6 + -1
	if e9 != 0 {
		cC = cC + 4
		e6 = e9
		goto bU
	}
Q:
	goto a
az:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iu
	Fn11309(m, b+48, b+112)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ho == 0 {
		goto bV
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iy
	bA = b + 92
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = 0
	hq = m.G0
	p = hq - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p
	hr = Fn8814(m, b+112, p+12)
	a = m.M
	if hr == fg {
		goto bW
	}
	Fn8600(m, 20089860, 55, p+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	eG = -1
	g1 = eF + eG
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g1)
	Fn11294(m, b+112, l1, bL)
	a = m.M
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eH = g2 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eH)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI != eG {
		g3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
		im = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bx = g3
		aD = eI
		by = cr
		bJ = im
		goto u
	}
	E = b + 8
	bu = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if uint32(bu) < 9 {
		goto bX
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if eJ != bu {
		cs = eJ
		goto bY
	}
	Fn11307(m, E)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cs = g4
bY:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cs + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(g5+cs<<2))) = cr
bZ:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cu) < uint32(eN) {
		goto b0
	}
	as = cu
	at = 3
	au = A
d:
	bx = as
	aD = at
	by = au&255<<8 | 1
	bJ = fy
	goto u
bX:
	eK = b + 12
	if bu == 8 {
		goto b1
	}
	ct = b + 44
	eL = bu
	eM = eK
b2:
	*(*int32)(unsafe.Add(a, uint32(eM+eL<<2))) = cr
	g8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = g8 + 1
	goto bZ
b1:
	Fn11307(m, E)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ct = eK
	eL = g6
	eM = g7
	goto b2
b0:
	eO = b + 12
	eP = cu
	aA = eN
	cv = eH
	aB = A
b3:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = eP
b4:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+aC))))
	switch eR + -9 {
	case 0, 1, 4, 23:
		goto b5
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b6
	case 35:
		goto b7
	default:
	}
	if eR == 93 {
		goto b8
	}
b6:
	as = aC
	at = 8
	au = aB
	goto d
b9:
	as = cA
	at = 3
	au = aV
	goto d
T:
	if aV != 93 {
		goto ca
	}
	as = aU
	at = 19
	au = aB
	goto d
b8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC + 1
	goto S
b7:
	bv = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	eS = 6
	if uint32(aA) <= uint32(bv) {
		as = bv
		at = eS
		au = aB
		goto d
	}
	aU = bv
cb:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+aU))))
	eT = aV + -9
	if 23 < uint32(eT) {
		goto T
	}
	if int32(1)<<(uint(eT)%32)&8388627 == 0 {
		goto T
	}
	cx = aU + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cx
	if aA != cx {
		aU = cx
		goto cb
	}
	as = aA
	at = eS
	au = aB
	goto d
cc:
	as = aA
	at = 3
	au = aB
	goto d
b5:
	cw = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cw
	if aA != cw {
		aC = cw
		goto b4
	}
	goto cc
ca:
	if cv&255 != 0 {
		goto cd
	}
	eX = aU
	eY = 22
ce:
	in = *(*int64)(unsafe.Add(a, uint32(b)+120))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bx = eX
	aD = eY
	by = hc
	bJ = in
	goto u
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bw) < 9 {
		goto cg
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e0 != bw {
		cy = e0
		goto ch
	}
	Fn11307(m, b+8)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cy = hd
ch:
	he = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(he+cy<<2))) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy + 1
ci:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cA) < uint32(e3) {
		eP = cA
		aA = e3
		cv = eV
		aB = aV
		goto b3
	}
	goto b9
cd:
	eU = -1
	g9 = cv + eU
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g9)
	Fn11294(m, b+112, l1, aV)
	a = m.M
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eV = ha + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eW == eU {
		goto cf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eX = hb
	eY = eW
	goto ce
cg:
	if bw != 8 {
		e1 = bw
		cz = b + 44
		e2 = eO
		goto cj
	}
	Fn11307(m, b+8)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e1 = hf
	cz = eO
	e2 = hg
cj:
	*(*int32)(unsafe.Add(a, uint32(e2+e1<<2))) = eZ
	hh = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = hh + 1
	goto ci
bS:
	bz = b + 112
	hk = *(*int32)(unsafe.Add(a, uint32(bz)))
	switch hk + -1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
v:
	goto S
bT:
	fa = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if fb == 0 {
		goto cm
	}
	cE = fa
	fc = fb
cn:
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fe
	if fe != 0 {
		goto U
	}
	Fn2144(m, cF)
	a = m.M
U:
	ff = fc + -1
	if ff != 0 {
		cE = cE + 4
		fc = ff
		goto cn
	}
cm:
	Fn12725(m, fa)
	a = m.M
	goto Q
V:
	hn = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	Fn12725(m, hn)
	a = m.M
	goto v
cl:
	hm = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if hm != 0 {
		goto V
	}
	goto v
ck:
	hl = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if hl == 0 {
		goto v
	}
	goto V
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hu
	goto a
co:
	Fn9035(m, b+112)
	a = m.M
	iA = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	ht = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ht
	goto a
bW:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = hs
	iz = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bA)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = hp
	*(*int32)(unsafe.Add(a, uint32(bA))) = 2
	m.G0 = p + 32
	goto co
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cG
	goto a
aw:
	if uint32(n) < 2 {
		goto cp
	}
	if n != 0 {
		goto cq
	}
	q = 20275416
i:
	if q == 0 {
		goto cr
	}
	hG = m.G0
	fm = 16
	bB = hG - fm
	m.G0 = bB
	hH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+87))))
	if hI&fm != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = q
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[42]))
	hL = Fn4103(m, hK, 16977036, bB)
	a = m.M
	bC = hJ
W:
	m.G0 = bB + 16
	if n == 0 {
		goto ct
	}
	base.MemoryCopy(m, bC, aE, n)
ct:
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+n))) = uint8(hN)
	cG = q
	goto o
ax:
	if aE != 0 {
		fi = 0
		hx = Fn3050(m, aE, n, 1, fi, fi)
		a = m.M
		aW = hx
		goto n
	}
	if n == 0 {
		aW = 20275416
		goto n
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hz, 16907861)
	a = m.M
	aW = hy
	goto n
cr:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	if -1 < n {
		goto cu
	}
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hP, 16907809)
	a = m.M
	aX = hO
w:
	if aX != 0 {
		cG = aX
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	fj = 1
	if !(-1 < n) {
		hA = 0
		hB = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, hB, 16786371)
		a = m.M
		q = hA
		goto i
	}
	if !(uint32(n) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(fj))%32)))) {
		hC = Fn4137(m)
		a = m.M
		q = hC
		goto i
	}
	V = Fn2372(m, 20+fj*(n+1))
	a = m.M
	if V == 0 {
		hD = Fn4137(m)
		a = m.M
		q = hD
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 20225472
	fk = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < fk {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = fk + 1
cv:
	Fn2197(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(V+8))) = n
	fl = V + 16
	hE = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = hE&-256 | 4 | 64 | 32
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(V+20+n))) = uint8(hF)
	q = V
	goto i
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if fn&32 == 0 {
		goto cw
	}
	if fn&64 != 0 {
		goto cx
	}
	fo = 28
cy:
	bC = q + fo
	goto W
cw:
	hM = *(*int32)(unsafe.Add(a, uint32(q+28)))
	bC = hM
	goto W
cx:
	fo = 20
	goto cy
cu:
	if aE != 0 {
		fp = 0
		hQ = Fn3050(m, aE, n, 1, fp, fp)
		a = m.M
		aX = hQ
		goto w
	}
	if n == 0 {
		aX = 20275416
		goto w
	}
	hR = 0
	hS = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hS, 16907861)
	a = m.M
	aX = hR
	goto w
aq:
	cH = R
	goto ar
m:
	aF = 6
	aG = cH
	goto e
as:
	fq = 6
	goto at
au:
	fr = bb
	goto av
ak:
	cM = am
	goto al
y:
	aY = 6
	aZ = cM
	goto g
am:
	ft = 6
	goto an
ao:
	fu = a9
	goto ap
ae:
	cP = ak
	goto af
x:
	a0 = 6
	a1 = cP
	goto f
ag:
	fw = 6
	goto ah
ai:
	fx = a6
	goto aj
}
func Fn11295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, fL, b, cV, fM, a5, a6, aj, a7, aH, ak, fN, a8, a9, al, ba int32
	var aI, am, fO, aJ, bb, an, aK, aL, R, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, cW, cX, cY, cZ, fZ, f0, bK, bc, c0, f1, av, bL, c1 int32
	var c2, bM, f2, f3, bd, be, f4, f5, c3, S, c4, c5, c6, c7, c8, bN int32
	var c9, f6, da, f7, T, db, f8, bO, f9, ga, dc, gb, ao, gc, gd, ge int32
	var dd, gf, bP, bQ, j, gg, aw, de, bR, df, s, gh, k, dg, bf, gi int32
	var bg, gj, ax, gk, dh, bS, di, dj, aM, dk, bh, dl, gl, gm, dm, bT int32
	var ap, bU, gn, dn, bV, do, gp, dp, B, dq, bW, gq, bX, dr, ds, bY int32
	var dt, gr, gs, gt, gu, aN, du, gv, bZ, gw, bi, dv, dw, dx, dy, dz int32
	var l, gx, C, b0, ay, dA, az, dB, b1, U, dC, b2, gy, gz, dD, b3 int32
	var b4, dE, dF, bj, dG, bk, dH, gA, gB, b5, aq, b6, gC, dI, b7, dJ int32
	var gD, dK, D, b8, gE, b9, dL, dM, ca, dN, gF, gG, gH, gI, aO, dO int32
	var gJ, cb, gK, bl, dP, dQ, dR, dS, dT, dU, gL, gM, dV, dW, gN, gO int32
	var dX, gP, dY, dZ, d0, bm, bn, gQ, gR, d1, ar, d2, d3, d4, d5, cc int32
	var d6, gS, d7, gT, cd, d8, bo, bp, bq, br, bs, d9, ea, aP, aQ, aR int32
	var aS, aT, eb, ec, ce, ed, cf, ee, cg, ch, ef, ci, eg, eh, cj, ei int32
	var ej, ek, gU, gV, el, em, gW, bt, ck, en, eo, ep, t, o, u, v int32
	var w, cl, eq, cm, cn, co, er, es, cp, et, eu, cq, ev, ew, ex, gX int32
	var gY, ey, ez, gZ, g0, eA, eB, eC, eD, eE, eF, eG, g1, g2, eH, cr int32
	var eI, g3, E, bu, eJ, g4, cs, g5, eK, g6, g7, ct, eL, eM, g8, cu int32
	var eN, eO, eP, aA, cv, aB, eQ, aC, eR, cw, bv, eS, aU, aV, eT, cx int32
	var eU, g9, ha, eV, eW, hb, eX, eY, hc, eZ, bw, e0, hd, cy, he, hf int32
	var hg, e1, cz, e2, hh, cA, e3, as, at, au, bx, aD, by, hi, hj, e4 int32
	var e5, cB, cC, e6, cD, e7, e8, e9, fa, fb, cE, fc, cF, fd, fe, ff int32
	var bz, hk, hl, hm, hn, ho, bA, hp, fg, hq, p, hr, hs, ht, hu, n int32
	var fh, aE, hv, hw, fi, hx, hy, hz, aW, fj, hA, hB, hC, V, hD, fk int32
	var fl, hE, hF, q, hG, fm, bB, hH, hI, hJ, hK, hL, fn, fo, hM, bC int32
	var hN, hO, hP, fp, hQ, hR, hS, aX, cG, cH, cI, hT, cJ, hU, cK, hV int32
	var cL, hW, fq, fr, aF, aG, cM, fs, hX, cN, hY, cO, hZ, ft, fu, aY int32
	var aZ, cP, fv, h0, cQ, h1, cR, h2, fw, fx, a0, a1 int32
	var fy, h3, h4, a2, a3, c, d, e, f, g, h, i, F, W, G, bD int64
	var fz, H, X, fA, I, Y, x, J, bE, Z, bF, fB, K, aa, fC, L int64
	var ab, y, ac, N, ad, O, ae, z, af, P, ag, Q, ah, r, ai, h5 int64
	var h6, h7, h8, h9, ia, ib, ic, bG, fD, fE, id, ie, ig, ih, a4, fF int64
	var fG, ii, cS, ij, fH, fI, bH, cT, ik, cU, il, fJ, fK, bI, im, in int64
	var bJ, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	_, _, _, _, _, _, _, _ = fN, fO, fP, ge, hL, hW, hZ, h2
	A = 0
	fy = 0
	fL = m.G0
	b = fL - 176
	m.G0 = b
	cV = l2 & 255
	switch cV + -91 {
	case 0:
		goto X
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Y
	case 11:
		goto Z
	case 19:
		goto aa
	case 25:
		goto ab
	case 32:
		goto ac
	default:
	}
	if cV == 34 {
		goto ad
	}
Y:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11311(m, l0, l1+12, l2, fM)
	a = m.M
a:
	m.G0 = b + 176
	return
j:
	if uint32(aj) < uint32(ak) {
		goto ae
	}
	cP = aj
af:
	if uint32(ak) <= uint32(aj) {
		goto x
	}
	fv = 10
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aj))))
	if h0 != 117 {
		a0 = fv
		a1 = aj
		goto f
	}
	cQ = a5 + 2
	if uint32(ak) <= uint32(cQ) {
		goto x
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+cQ))))
	if h1 != 108 {
		a0 = fv
		a1 = cQ
		goto f
	}
	if uint32(ak) <= uint32(aH) {
		a0 = 6
		a1 = cP
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aH))))
	h2 = base.B2i32(cR == 108)
	if cR == 108 {
		goto ag
	}
	fw = 10
ah:
	if cR == 108 {
		goto ai
	}
	fx = aH
aj:
	a0 = fw
	a1 = fx
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto a
k:
	if uint32(al) < uint32(am) {
		goto ak
	}
	cM = al
al:
	if uint32(am) <= uint32(al) {
		goto y
	}
	fs = 10
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ba+al))))
	if hX != 114 {
		aY = fs
		aZ = al
		goto g
	}
	cN = a8 + 2
	if uint32(am) <= uint32(cN) {
		goto y
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+cN))))
	if hY != 117 {
		aY = fs
		aZ = cN
		goto g
	}
	if uint32(am) <= uint32(aI) {
		aY = 6
		aZ = cM
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ba+aI))))
	hZ = base.B2i32(cO == 101)
	if cO == 101 {
		goto am
	}
	ft = 10
an:
	if cO == 101 {
		goto ao
	}
	fu = aI
ap:
	aY = ft
	aZ = fu
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto a
l:
	if uint32(an) < uint32(R) {
		goto aq
	}
	cH = an
ar:
	if uint32(R) <= uint32(an) {
		goto m
	}
	cI = 10
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aK+an))))
	if hT != 97 {
		aF = cI
		aG = an
		goto e
	}
	cJ = aJ + 2
	if uint32(R) <= uint32(cJ) {
		goto m
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(aK+cJ))))
	if hU != 108 {
		aF = cI
		aG = cJ
		goto e
	}
	cK = aJ + 3
	if uint32(R) <= uint32(cK) {
		goto m
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aK+cK))))
	if hV != 115 {
		aF = cI
		aG = cK
		goto e
	}
	if uint32(R) <= uint32(aL) {
		aF = 6
		aG = cH
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	hW = base.B2i32(cL == 101)
	if cL == 101 {
		goto as
	}
	fq = 10
at:
	if cL == 101 {
		goto au
	}
	fr = aL
av:
	aF = fq
	aG = fr
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	goto a
z:
	if fh&1 != 0 {
		goto aw
	}
	if -1 < n {
		goto ax
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hw, 16907809)
	a = m.M
	aW = hv
n:
	if aW != 0 {
		cG = aW
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if bL != 93 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av + 1
	eC = 0
	eD = Fn1558(m, eC)
	a = m.M
	if eD == eC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eD
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	goto a
b:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto aA
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eq == 0 {
		goto aB
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ik = *(*int64)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = cm + 8
	er = eq
	cU = (ik ^ -1) & -9187201950435737472
aC:
	if cU != 0 {
		cq = cn
		ev = co
		bI = cU
		goto aD
	}
	es = cn
	cp = co
aE:
	et = cp + 8
	eu = es + -96
	il = *(*int64)(unsafe.Add(a, uint32(cp)))
	fJ = -9187201950435737472
	fK = il & fJ
	if fK == fJ {
		es = eu
		cp = et
		goto aE
	}
	cq = eu
	ev = et
	bI = fK ^ -9187201950435737472
aD:
	ew = 0
	ex = cq + (ew-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3))*12
	gX = *(*int32)(unsafe.Add(a, uint32(ex+-12)))
	if gX != ew {
		gY = *(*int32)(unsafe.Add(a, uint32(ex+-8)))
		Fn12726(m, gY)
		a = m.M
	}
	ey = er + -1
	if ey != 0 {
		cn = cq
		co = ev
		er = ey
		cU = (bI + -1) & bI
		goto aC
	}
aB:
	ez = cl * 12 & -8
	if ez+cl != -25 {
		gZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
		Fn12726(m, gZ-ez+-16)
		a = m.M
	}
aA:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if g0 == 0 {
		goto B
	}
	if 9 < uint32(o) {
		goto B
	}
	if int32(1)<<(uint(o)%32)&888 != 0 {
		goto h
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eA {
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eB
	if eB != 0 {
		goto a
	}
	Fn2144(m, T)
	a = m.M
	goto a
C:
	t = en
	o = eo
	u = ep
	v = base.I32_wrap_i64(int64(uint64(cT) >> 32))
	w = base.I32_wrap_i64(cT)
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt
	en = bt
	eo = ck
	cT = r
	ep = A
	goto C
aF:
	bt = aw
	ck = 17
	goto p
q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ce == 0 {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ed == 0 {
		goto aG
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ii = *(*int64)(unsafe.Add(a, uint32(cf)))
	ee = ed
	cg = cf
	ch = cf + 8
	cS = (ii ^ -1) & -9187201950435737472
aH:
	if cS != 0 {
		cj = cg
		ei = ch
		bH = cS
		goto aI
	}
	ef = cg
	ci = ch
aJ:
	eg = ci + 8
	eh = ef + -96
	ij = *(*int64)(unsafe.Add(a, uint32(ci)))
	fH = -9187201950435737472
	fI = ij & fH
	if fI == fH {
		ef = eh
		ci = eg
		goto aJ
	}
	cj = eh
	ei = eg
	bH = fI ^ -9187201950435737472
aI:
	ej = 0
	ek = cj + (ej-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH)))>>3))*12
	gU = *(*int32)(unsafe.Add(a, uint32(ek+-12)))
	if gU != ej {
		gV = *(*int32)(unsafe.Add(a, uint32(ek+-8)))
		Fn12726(m, gV)
		a = m.M
	}
	el = ee + -1
	if el != 0 {
		ee = el
		cg = cj
		ch = ei
		cS = (bH + -1) & bH
		goto aH
	}
aG:
	em = ce * 12 & -8
	if em+ce == -25 {
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12726(m, gW-em+-16)
	a = m.M
	goto h
D:
	if de != 125 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw + 1
	goto q
r:
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		t = aP
		o = aQ
		u = aR
		v = aS
		w = aT
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		t = aP
		o = aQ
		u = aR
		v = aS
		w = aT
		goto b
	}
	Fn2144(m, B)
	a = m.M
	t = aP
	o = aQ
	u = aR
	v = aS
	w = aT
	goto b
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		t = bo
		o = bp
		u = bq
		v = br
		w = bs
		goto b
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		t = bo
		o = bp
		u = bq
		v = br
		w = bs
		goto b
	}
	Fn2144(m, D)
	a = m.M
	t = bo
	o = bp
	u = bq
	v = br
	w = bs
	goto b
F:
	bo = d8
	bp = 6
	bq = bj
	br = A
	bs = A
	goto E
aK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dZ = 0
	d0 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35])))
	if bn == d0 {
		goto aN
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35]))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36]))) = gR + -1
	Fn2197(m, bn)
	a = m.M
	ar = bn
aO:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+3836)))
	d4 = d3 + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	cc = ar + -8
	*(*int32)(unsafe.Add(a, uint32(d5))) = cc
	d6 = ar + -4
	gS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 | gS&3
	*(*int32)(unsafe.Add(a, uint32(ar+16))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = dZ
	d7 = d2 + 3824
	gT = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gT + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = d3
	*(*int32)(unsafe.Add(a, uint32(d4))) = cc
	cd = ar
aP:
	if cd == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
aQ:
	gP = *(*int32)(unsafe.Add(a, uint32(aK+an)))
	if gP != 1702063201 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bb
	dY = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < dY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = dY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aS:
	dW = ba + al
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dW+2))))
	if gN|gO<<16 != 6649202 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	dX = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aU:
	dU = a7 + aj
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dU+2))))
	if gL|gM<<16 != 7105653 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < dV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = dV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ac:
	f3 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	if be == f3 {
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41]))) = f5 + -1
	Fn2197(m, be)
	a = m.M
	S = be
aX:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+3836)))
	c7 = c6 + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bN = S + -8
	*(*int32)(unsafe.Add(a, uint32(c8))) = bN
	c9 = S + -4
	f6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 | f6&3
	*(*int32)(unsafe.Add(a, uint32(S+28))) = c4
	*(*int32)(unsafe.Add(a, uint32(S+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(S+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(S+8))) = c4
	da = c5 + 3824
	f7 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7))) = bN
	T = S
aY:
	if T == 0 {
		goto aL
	}
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	if db != 0 {
		bO = db
		goto aZ
	}
	f8 = Fn8643(m)
	a = m.M
	bO = f8
aZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(bO)))
	dc = *(*int32)(unsafe.Add(a, _consts[10]))
	if dc != 0 {
		ao = dc
		goto a0
	}
	gb = Fn8644(m)
	a = m.M
	ao = gb
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, ga)
	a = m.M
	ge = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h3
	h4 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h4
	a2 = *(*int64)(unsafe.Add(a, uint32(ao+8)))
	a3 = a2 ^ base.I64_extend_i32_u(gd)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	F = -6364136223846793006
	W = (a3<<(uint(c)%64) | a3&d<<(uint(e)%64) | (a3&f<<(uint(g)%64) | a3&h<<(uint(i)%64)) | (int64(uint64(a2)>>(uint(i)%64))&h | int64(uint64(a2)>>(uint(g)%64))&f | (int64(uint64(a2)>>(uint(e)%64))&d | int64(uint64(a2)>>(uint(c)%64))))) * F
	G = 3278503208170049880
	bD = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ a3*G
	fz = *(*int64)(unsafe.Add(a, uint32(ao)+56))
	H = bD ^ fz
	X = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * F
	fA = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	I = H*G ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) ^ fA
	Y = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * F
	x = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ I*G
	J = *(*int64)(unsafe.Add(a, uint32(ao)))
	bE = J ^ -1
	Z = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bE
	bF = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^x*bF, x)
	fB = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	K = bD ^ fB
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * F
	fC = *(*int64)(unsafe.Add(a, uint32(ao)+40))
	L = K*G ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) ^ fC
	ab = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * F
	y = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ L*G
	ac = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^y*bF, y)
	N = bD ^ fC
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * F
	O = fz ^ (N*G ^ (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))))
	ae = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * F
	z = ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64)))) ^ O*G
	af = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(af<<(uint(c)%64)|af&d<<(uint(e)%64)|(af&f<<(uint(g)%64)|af&h<<(uint(i)%64))|(int64(uint64(af)>>(uint(i)%64))&h|int64(uint64(af)>>(uint(g)%64))&f|(int64(uint64(af)>>(uint(e)%64))&d|int64(uint64(af)>>(uint(c)%64))))^z*bF, z)
	P = bD ^ fA
	ag = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * F
	Q = fB ^ (P*G ^ (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))))
	ah = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * F
	r = ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64)))) ^ Q*G
	ai = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ai<<(uint(c)%64)|ai&d<<(uint(e)%64)|(ai&f<<(uint(g)%64)|ai&h<<(uint(i)%64))|(int64(uint64(ai)>>(uint(i)%64))&h|int64(uint64(ai)>>(uint(g)%64))&f|(int64(uint64(ai)>>(uint(e)%64))&d|int64(uint64(ai)>>(uint(c)%64))))^r*bF, r)
	dd = 4
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = gf + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) <= uint32(bP) {
		bt = bP
		ck = dd
		goto p
	}
	j = l1 + 12
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = bP
a1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(gg+aw))))
	bR = de + -9
	if 25 < uint32(bR) {
		goto D
	}
	if int32(1)<<(uint(bR)%32)&8388627 != 0 {
		goto a2
	}
	if bR != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	df = 48
	s = b + df
	gh = m.G0
	k = gh - df
	m.G0 = k
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, dg, bf, gi, l1, 0)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h6
	bg = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gj != 1 {
		goto a3
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = h8
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bg
G:
	m.G0 = k + 48
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dk != -1 {
		en = dj
		eo = dk
		cT = bG
		ep = aM
		goto C
	}
	if aM == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bG
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(bG), base.I32_wrap_i64(int64(uint64(bG)>>32)), bh)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dl == -1 {
		goto a4
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = gl
	o = dl
	u = gm
	v = base.I32_wrap_i64(int64(uint64(fD) >> 32))
	w = base.I32_wrap_i64(fD)
	goto b
X:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = f0 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) <= uint32(bK) {
		bM = bK
		goto a5
	}
	c0 = b + 100
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = bK
a6:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f1+av))))
	c1 = bL + -9
	if 23 < uint32(c1) {
		goto A
	}
	if int32(1)<<(uint(c1)%32)&8388627 == 0 {
		goto A
	}
	c2 = av + 1
	if bc != c2 {
		av = c2
		goto a6
	}
	bM = bc
a5:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f2 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ad:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+112, fQ, fR, fS, l1, base.B2i32(fT == 2))
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fU != 0 {
		goto a7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fY
	n = fW
	fh = fV
	aE = fX
	goto z
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = aJ + 5
	an = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = aJ + 4
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fP = base.B2i32(uint32(R) <= uint32(aL))
	if uint32(R) <= uint32(aL) {
		goto l
	}
	if uint32(an) <= uint32(bb) {
		goto aQ
	}
	goto l
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = a8 + 4
	al = a8 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = a8 + 3
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fO = base.B2i32(uint32(am) <= uint32(aI))
	if uint32(am) <= uint32(aI) {
		goto k
	}
	if uint32(al) <= uint32(a9) {
		goto aS
	}
	goto k
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = a5 + 4
	aj = a5 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = a5 + 3
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fN = base.B2i32(uint32(ak) <= uint32(aH))
	if uint32(ak) <= uint32(aH) {
		goto j
	}
	if uint32(aj) <= uint32(a6) {
		goto aU
	}
	goto j
a7:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ == -1 {
		n = cX
		fh = cW
		aE = cY
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
aW:
	c3 = Fn4220(m, 20190240)
	a = m.M
	if c3 != 0 {
		S = c3
		goto aX
	}
	Fn1777(m, 20193444)
	a = m.M
	T = 0
	goto aY
a4:
	bT = b + 160
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	if gn != 0 {
		goto a8
	}
	dn = Fn3049(m, bU, ap)
	a = m.M
	if dn != 0 {
		B = dn
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bt = bQ
	ck = dd
	goto p
a2:
	dm = aw + 1
	if bQ != dm {
		aw = dm
		goto a1
	}
	goto a9
a3:
	h9 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ia
	if uint32(bf) <= uint32(bg) {
		bS = bg
		goto H
	}
	ax = bg
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dg+ax))))
	switch gk + -9 {
	case 0, 1, 4, 23:
		goto bb
	default:
	case 49:
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
	di = ax
bd:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = di
	goto G
bc:
	ib = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax + 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(s))) = 4
	di = bS
	goto bd
be:
	bS = bf
	goto H
bb:
	dh = ax + 1
	if bf != dh {
		ax = dh
		goto ba
	}
	goto be
bf:
	dq = 6
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bh) < uint32(bW) {
		goto bg
	}
	aP = bh
	aQ = dq
	aR = aM
	aS = A
	aT = A
	goto r
s:
	goto bf
a8:
	if uint32(ap) < 2 {
		goto bh
	}
	bV = Fn3042(m, ap, 127)
	a = m.M
	if bV == 0 {
		goto bi
	}
	do = Fn3222(m, bV)
	a = m.M
	if ap == 0 {
		goto bj
	}
	base.MemoryCopy(m, do, bU, ap)
bj:
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(do+ap))) = uint8(gp)
	B = bV
	goto s
bi:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dp = Fn3049(m, bU, ap)
	a = m.M
	if dp != 0 {
		B = dp
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = bh
bk:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+bX))))
	ds = dr + -9
	if 23 < uint32(ds) {
		goto bl
	}
	if int32(1)<<(uint(ds)%32)&8388627 != 0 {
		goto bm
	}
bl:
	bY = b + 48
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dt == 0 {
		goto bn
	}
	gr = dt + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gr)
	Fn11295(m, bY, l1, dr)
	a = m.M
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gt = gs + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gt)
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if du != -1 {
		fE = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gv = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aP = gv
		aQ = du
		aR = aN
		aS = base.I32_wrap_i64(int64(uint64(fE) >> 32))
		aT = base.I32_wrap_i64(fE)
		goto r
	}
	gw = m.G0
	bi = gw - 16
	m.G0 = bi
	dv = Fn1807(m, T, B, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = dv
	if dv == -1 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto I
	}
	Fn2144(m, aN)
	a = m.M
I:
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto J
	}
	Fn2144(m, B)
	a = m.M
J:
	m.G0 = bi + 16
bq:
	l = b + 48
	gx = m.G0
	C = gx - 32
	m.G0 = C
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ay) <= uint32(b0) {
		dE = b0
		goto K
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	az = b0
br:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+az))))
	switch dB + -9 {
	case 0, 1, 4, 23:
		goto bs
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bt
	case 35:
		goto bu
	default:
	}
	if dB == 125 {
		goto bv
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = C + 32
	dF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dG == -1 {
		goto bw
	}
	t = dF
	o = dG
	u = bj
	v = base.I32_wrap_i64(int64(uint64(a4) >> 32))
	w = base.I32_wrap_i64(a4)
	goto b
bx:
	aP = bW
	aQ = dq
	aR = aM
	aS = A
	aT = A
	goto r
bm:
	bZ = bX + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bZ
	if bW != bZ {
		bX = bZ
		goto bk
	}
	goto bx
bn:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 22
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = gu
	goto bo
bp:
	Fn11345(m, bi+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if dC == 125 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
bz:
	dE = ay
	goto K
bs:
	b4 = az + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b4
	if ay != b4 {
		az = b4
		goto br
	}
	goto bz
bv:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az + 1
	goto c
bu:
	b1 = az + 1
	if uint32(ay) <= uint32(b1) {
		b3 = b1
		goto M
	}
	U = b1
bA:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dA+U))))
	b2 = dC + -9
	if 25 < uint32(b2) {
		goto L
	}
	if int32(1)<<(uint(b2)%32)&8388627 != 0 {
		goto bB
	}
	if b2 != 25 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	Fn11300(m, C+12, j, l1)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if gy != -1 {
		gz = *(*int32)(unsafe.Add(a, uint32(C)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = gz
		id = *(*int64)(unsafe.Add(a, uint32(C)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(C)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = ie
		goto c
	}
	ig = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	goto c
bC:
	b3 = ay
	goto M
bB:
	dD = U + 1
	if uint32(dD) < uint32(ay) {
		U = dD
		goto bA
	}
	goto bC
by:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	goto c
bw:
	if bj == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a4
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(a4), base.I32_wrap_i64(int64(uint64(a4)>>32)), bk)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dH != -1 {
		fF = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gA = *(*int32)(unsafe.Add(a, uint32(b)+64))
		gB = *(*int32)(unsafe.Add(a, uint32(b)+52))
		t = gA
		o = dH
		u = gB
		v = base.I32_wrap_i64(int64(uint64(fF) >> 32))
		w = base.I32_wrap_i64(fF)
		goto b
	}
	b5 = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+12)))
	if gC != 0 {
		goto bD
	}
	dI = Fn3049(m, b6, aq)
	a = m.M
	if dI != 0 {
		D = dI
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bk) < uint32(b8) {
		goto bF
	}
	d8 = bk
	goto F
t:
	goto bE
bD:
	if uint32(aq) < 2 {
		goto bG
	}
	b7 = Fn3042(m, aq, 127)
	a = m.M
	if b7 == 0 {
		goto bH
	}
	dJ = Fn3222(m, b7)
	a = m.M
	if aq == 0 {
		goto bI
	}
	base.MemoryCopy(m, dJ, b6, aq)
bI:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(dJ+aq))) = uint8(gD)
	D = b7
	goto t
bH:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	dK = Fn3049(m, b6, aq)
	a = m.M
	if dK != 0 {
		D = dK
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = bk
bJ:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gE+b9))))
	dM = dL + -9
	if 23 < uint32(dM) {
		goto bK
	}
	if int32(1)<<(uint(dM)%32)&8388627 != 0 {
		goto bL
	}
bK:
	ca = b + 48
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dN == 0 {
		goto bM
	}
	gF = dN + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gF)
	Fn11295(m, ca, l1, dL)
	a = m.M
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gH = gG + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gH)
bN:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dO != -1 {
		fG = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
		bo = gJ
		bp = dO
		bq = aO
		br = base.I32_wrap_i64(int64(uint64(fG) >> 32))
		bs = base.I32_wrap_i64(fG)
		goto E
	}
	gK = m.G0
	bl = gK - 16
	m.G0 = bl
	dP = Fn1807(m, T, D, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dP
	if dP == -1 {
		goto bO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dR
	if dR != 0 {
		goto N
	}
	Fn2144(m, aO)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dT
	if dT != 0 {
		goto O
	}
	Fn2144(m, D)
	a = m.M
O:
	m.G0 = bl + 16
	goto bq
bP:
	d8 = b8
	goto F
bL:
	cb = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cb
	if b8 != cb {
		b9 = cb
		goto bJ
	}
	goto bP
bM:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 22
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = gI
	goto bN
bO:
	Fn11345(m, bl+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	cd = d0
	goto aP
aN:
	d1 = Fn4220(m, 20187664)
	a = m.M
	if d1 == 0 {
		goto bQ
	}
	ar = d1
	goto aO
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eF != 0 {
		goto bR
	}
	bx = av
	aD = 22
	by = bc
	bJ = fy
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hi == 0 {
		goto P
	}
	if 9 < uint32(aD) {
		goto P
	}
	if int32(1)<<(uint(aD)%32)&888 != 0 {
		goto bS
	}
P:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hj
	io = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	e4 = 8
	e5 = b + e4
	cB = *(*int32)(unsafe.Add(a, uint32(e5)+36))
	if uint32(e4) < uint32(cB) {
		goto bT
	}
	if cB == 0 {
		goto Q
	}
	cC = b + 12
	e6 = cB
bU:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e7 {
		goto R
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8
	if e8 != 0 {
		goto R
	}
	Fn2144(m, cD)
	a = m.M
R:
	e9 = e6 + -1
	if e9 != 0 {
		cC = cC + 4
		e6 = e9
		goto bU
	}
Q:
	goto a
az:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iu
	Fn11309(m, b+48, b+112)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ho == 0 {
		goto bV
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iy
	bA = b + 92
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = 0
	hq = m.G0
	p = hq - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p
	hr = Fn8814(m, b+112, p+12)
	a = m.M
	if hr == fg {
		goto bW
	}
	Fn8600(m, 20089860, 55, p+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	eG = -1
	g1 = eF + eG
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g1)
	Fn11295(m, b+112, l1, bL)
	a = m.M
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eH = g2 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eH)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI != eG {
		g3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
		im = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bx = g3
		aD = eI
		by = cr
		bJ = im
		goto u
	}
	E = b + 8
	bu = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if uint32(bu) < 9 {
		goto bX
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if eJ != bu {
		cs = eJ
		goto bY
	}
	Fn11307(m, E)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cs = g4
bY:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cs + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(g5+cs<<2))) = cr
bZ:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cu) < uint32(eN) {
		goto b0
	}
	as = cu
	at = 3
	au = A
d:
	bx = as
	aD = at
	by = au&255<<8 | 1
	bJ = fy
	goto u
bX:
	eK = b + 12
	if bu == 8 {
		goto b1
	}
	ct = b + 44
	eL = bu
	eM = eK
b2:
	*(*int32)(unsafe.Add(a, uint32(eM+eL<<2))) = cr
	g8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = g8 + 1
	goto bZ
b1:
	Fn11307(m, E)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ct = eK
	eL = g6
	eM = g7
	goto b2
b0:
	eO = b + 12
	eP = cu
	aA = eN
	cv = eH
	aB = A
b3:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = eP
b4:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+aC))))
	switch eR + -9 {
	case 0, 1, 4, 23:
		goto b5
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b6
	case 35:
		goto b7
	default:
	}
	if eR == 93 {
		goto b8
	}
b6:
	as = aC
	at = 8
	au = aB
	goto d
b9:
	as = cA
	at = 3
	au = aV
	goto d
T:
	if aV != 93 {
		goto ca
	}
	as = aU
	at = 19
	au = aB
	goto d
b8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC + 1
	goto S
b7:
	bv = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	eS = 6
	if uint32(aA) <= uint32(bv) {
		as = bv
		at = eS
		au = aB
		goto d
	}
	aU = bv
cb:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+aU))))
	eT = aV + -9
	if 23 < uint32(eT) {
		goto T
	}
	if int32(1)<<(uint(eT)%32)&8388627 == 0 {
		goto T
	}
	cx = aU + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cx
	if aA != cx {
		aU = cx
		goto cb
	}
	as = aA
	at = eS
	au = aB
	goto d
cc:
	as = aA
	at = 3
	au = aB
	goto d
b5:
	cw = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cw
	if aA != cw {
		aC = cw
		goto b4
	}
	goto cc
ca:
	if cv&255 != 0 {
		goto cd
	}
	eX = aU
	eY = 22
ce:
	in = *(*int64)(unsafe.Add(a, uint32(b)+120))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bx = eX
	aD = eY
	by = hc
	bJ = in
	goto u
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bw) < 9 {
		goto cg
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e0 != bw {
		cy = e0
		goto ch
	}
	Fn11307(m, b+8)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cy = hd
ch:
	he = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(he+cy<<2))) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy + 1
ci:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cA) < uint32(e3) {
		eP = cA
		aA = e3
		cv = eV
		aB = aV
		goto b3
	}
	goto b9
cd:
	eU = -1
	g9 = cv + eU
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g9)
	Fn11295(m, b+112, l1, aV)
	a = m.M
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eV = ha + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eW == eU {
		goto cf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eX = hb
	eY = eW
	goto ce
cg:
	if bw != 8 {
		e1 = bw
		cz = b + 44
		e2 = eO
		goto cj
	}
	Fn11307(m, b+8)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e1 = hf
	cz = eO
	e2 = hg
cj:
	*(*int32)(unsafe.Add(a, uint32(e2+e1<<2))) = eZ
	hh = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = hh + 1
	goto ci
bS:
	bz = b + 112
	hk = *(*int32)(unsafe.Add(a, uint32(bz)))
	switch hk + -1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
v:
	goto S
bT:
	fa = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if fb == 0 {
		goto cm
	}
	cE = fa
	fc = fb
cn:
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fe
	if fe != 0 {
		goto U
	}
	Fn2144(m, cF)
	a = m.M
U:
	ff = fc + -1
	if ff != 0 {
		cE = cE + 4
		fc = ff
		goto cn
	}
cm:
	Fn12725(m, fa)
	a = m.M
	goto Q
V:
	hn = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	Fn12725(m, hn)
	a = m.M
	goto v
cl:
	hm = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if hm != 0 {
		goto V
	}
	goto v
ck:
	hl = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if hl == 0 {
		goto v
	}
	goto V
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hu
	goto a
co:
	Fn9035(m, b+112)
	a = m.M
	iA = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	ht = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ht
	goto a
bW:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = hs
	iz = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bA)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = hp
	*(*int32)(unsafe.Add(a, uint32(bA))) = 2
	m.G0 = p + 32
	goto co
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cG
	goto a
aw:
	if uint32(n) < 2 {
		goto cp
	}
	if n != 0 {
		goto cq
	}
	q = 20275416
i:
	if q == 0 {
		goto cr
	}
	hG = m.G0
	fm = 16
	bB = hG - fm
	m.G0 = bB
	hH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+87))))
	if hI&fm != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = q
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[42]))
	hL = Fn4103(m, hK, 16977036, bB)
	a = m.M
	bC = hJ
W:
	m.G0 = bB + 16
	if n == 0 {
		goto ct
	}
	base.MemoryCopy(m, bC, aE, n)
ct:
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+n))) = uint8(hN)
	cG = q
	goto o
ax:
	if aE != 0 {
		fi = 0
		hx = Fn3050(m, aE, n, 1, fi, fi)
		a = m.M
		aW = hx
		goto n
	}
	if n == 0 {
		aW = 20275416
		goto n
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hz, 16907861)
	a = m.M
	aW = hy
	goto n
cr:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	if -1 < n {
		goto cu
	}
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hP, 16907809)
	a = m.M
	aX = hO
w:
	if aX != 0 {
		cG = aX
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	fj = 1
	if !(-1 < n) {
		hA = 0
		hB = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, hB, 16786371)
		a = m.M
		q = hA
		goto i
	}
	if !(uint32(n) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(fj))%32)))) {
		hC = Fn4137(m)
		a = m.M
		q = hC
		goto i
	}
	V = Fn2372(m, 20+fj*(n+1))
	a = m.M
	if V == 0 {
		hD = Fn4137(m)
		a = m.M
		q = hD
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 20225472
	fk = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < fk {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = fk + 1
cv:
	Fn2197(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(V+8))) = n
	fl = V + 16
	hE = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = hE&-256 | 4 | 64 | 32
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(V+20+n))) = uint8(hF)
	q = V
	goto i
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if fn&32 == 0 {
		goto cw
	}
	if fn&64 != 0 {
		goto cx
	}
	fo = 28
cy:
	bC = q + fo
	goto W
cw:
	hM = *(*int32)(unsafe.Add(a, uint32(q+28)))
	bC = hM
	goto W
cx:
	fo = 20
	goto cy
cu:
	if aE != 0 {
		fp = 0
		hQ = Fn3050(m, aE, n, 1, fp, fp)
		a = m.M
		aX = hQ
		goto w
	}
	if n == 0 {
		aX = 20275416
		goto w
	}
	hR = 0
	hS = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hS, 16907861)
	a = m.M
	aX = hR
	goto w
aq:
	cH = R
	goto ar
m:
	aF = 6
	aG = cH
	goto e
as:
	fq = 6
	goto at
au:
	fr = bb
	goto av
ak:
	cM = am
	goto al
y:
	aY = 6
	aZ = cM
	goto g
am:
	ft = 6
	goto an
ao:
	fu = a9
	goto ap
ae:
	cP = ak
	goto af
x:
	a0 = 6
	a1 = cP
	goto f
ag:
	fw = 6
	goto ah
ai:
	fx = a6
	goto aj
}
func Fn11296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, fL, b, cV, fM, a5, a6, aj, a7, aH, ak, fN, a8, a9, al, ba int32
	var aI, am, fO, aJ, bb, an, aK, aL, R, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, cW, cX, cY, cZ, fZ, f0, bK, bc, c0, f1, av, bL, c1 int32
	var c2, bM, f2, f3, bd, be, f4, f5, c3, S, c4, c5, c6, c7, c8, bN int32
	var c9, f6, da, f7, T, db, f8, bO, f9, ga, dc, gb, ao, gc, gd, ge int32
	var dd, gf, bP, bQ, j, gg, aw, de, bR, df, s, gh, k, dg, bf, gi int32
	var bg, gj, ax, gk, dh, bS, di, dj, aM, dk, bh, dl, gl, gm, dm, bT int32
	var ap, bU, gn, dn, bV, do, gp, dp, B, dq, bW, gq, bX, dr, ds, bY int32
	var dt, gr, gs, gt, gu, aN, du, gv, bZ, gw, bi, dv, dw, dx, dy, dz int32
	var l, gx, C, b0, ay, dA, az, dB, b1, U, dC, b2, gy, gz, dD, b3 int32
	var b4, dE, dF, bj, dG, bk, dH, gA, gB, b5, aq, b6, gC, dI, b7, dJ int32
	var gD, dK, D, b8, gE, b9, dL, dM, ca, dN, gF, gG, gH, gI, aO, dO int32
	var gJ, cb, gK, bl, dP, dQ, dR, dS, dT, dU, gL, gM, dV, dW, gN, gO int32
	var dX, gP, dY, dZ, d0, bm, bn, gQ, gR, d1, ar, d2, d3, d4, d5, cc int32
	var d6, gS, d7, gT, cd, d8, bo, bp, bq, br, bs, d9, ea, aP, aQ, aR int32
	var aS, aT, eb, ec, ce, ed, cf, ee, cg, ch, ef, ci, eg, eh, cj, ei int32
	var ej, ek, gU, gV, el, em, gW, bt, ck, en, eo, ep, t, o, u, v int32
	var w, cl, eq, cm, cn, co, er, es, cp, et, eu, cq, ev, ew, ex, gX int32
	var gY, ey, ez, gZ, g0, eA, eB, eC, eD, eE, eF, eG, g1, g2, eH, cr int32
	var eI, g3, E, bu, eJ, g4, cs, g5, eK, g6, g7, ct, eL, eM, g8, cu int32
	var eN, eO, eP, aA, cv, aB, eQ, aC, eR, cw, bv, eS, aU, aV, eT, cx int32
	var eU, g9, ha, eV, eW, hb, eX, eY, hc, eZ, bw, e0, hd, cy, he, hf int32
	var hg, e1, cz, e2, hh, cA, e3, as, at, au, bx, aD, by, hi, hj, e4 int32
	var e5, cB, cC, e6, cD, e7, e8, e9, fa, fb, cE, fc, cF, fd, fe, ff int32
	var bz, hk, hl, hm, hn, ho, bA, hp, fg, hq, p, hr, hs, ht, hu, n int32
	var fh, aE, hv, hw, fi, hx, hy, hz, aW, fj, hA, hB, hC, V, hD, fk int32
	var fl, hE, hF, q, hG, fm, bB, hH, hI, hJ, hK, hL, fn, fo, hM, bC int32
	var hN, hO, hP, fp, hQ, hR, hS, aX, cG, cH, cI, hT, cJ, hU, cK, hV int32
	var cL, hW, fq, fr, aF, aG, cM, fs, hX, cN, hY, cO, hZ, ft, fu, aY int32
	var aZ, cP, fv, h0, cQ, h1, cR, h2, fw, fx, a0, a1 int32
	var fy, h3, h4, a2, a3, c, d, e, f, g, h, i, F, W, G, bD int64
	var fz, H, X, fA, I, Y, x, J, bE, Z, bF, fB, K, aa, fC, L int64
	var ab, y, ac, N, ad, O, ae, z, af, P, ag, Q, ah, r, ai, h5 int64
	var h6, h7, h8, h9, ia, ib, ic, bG, fD, fE, id, ie, ig, ih, a4, fF int64
	var fG, ii, cS, ij, fH, fI, bH, cT, ik, cU, il, fJ, fK, bI, im, in int64
	var bJ, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	_, _, _, _, _, _, _, _ = fN, fO, fP, ge, hL, hW, hZ, h2
	A = 0
	fy = 0
	fL = m.G0
	b = fL - 176
	m.G0 = b
	cV = l2 & 255
	switch cV + -91 {
	case 0:
		goto X
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Y
	case 11:
		goto Z
	case 19:
		goto aa
	case 25:
		goto ab
	case 32:
		goto ac
	default:
	}
	if cV == 34 {
		goto ad
	}
Y:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11313(m, l0, l1+12, l2, fM)
	a = m.M
a:
	m.G0 = b + 176
	return
j:
	if uint32(aj) < uint32(ak) {
		goto ae
	}
	cP = aj
af:
	if uint32(ak) <= uint32(aj) {
		goto x
	}
	fv = 10
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aj))))
	if h0 != 117 {
		a0 = fv
		a1 = aj
		goto f
	}
	cQ = a5 + 2
	if uint32(ak) <= uint32(cQ) {
		goto x
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+cQ))))
	if h1 != 108 {
		a0 = fv
		a1 = cQ
		goto f
	}
	if uint32(ak) <= uint32(aH) {
		a0 = 6
		a1 = cP
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aH))))
	h2 = base.B2i32(cR == 108)
	if cR == 108 {
		goto ag
	}
	fw = 10
ah:
	if cR == 108 {
		goto ai
	}
	fx = aH
aj:
	a0 = fw
	a1 = fx
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto a
k:
	if uint32(al) < uint32(am) {
		goto ak
	}
	cM = al
al:
	if uint32(am) <= uint32(al) {
		goto y
	}
	fs = 10
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ba+al))))
	if hX != 114 {
		aY = fs
		aZ = al
		goto g
	}
	cN = a8 + 2
	if uint32(am) <= uint32(cN) {
		goto y
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+cN))))
	if hY != 117 {
		aY = fs
		aZ = cN
		goto g
	}
	if uint32(am) <= uint32(aI) {
		aY = 6
		aZ = cM
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ba+aI))))
	hZ = base.B2i32(cO == 101)
	if cO == 101 {
		goto am
	}
	ft = 10
an:
	if cO == 101 {
		goto ao
	}
	fu = aI
ap:
	aY = ft
	aZ = fu
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto a
l:
	if uint32(an) < uint32(R) {
		goto aq
	}
	cH = an
ar:
	if uint32(R) <= uint32(an) {
		goto m
	}
	cI = 10
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aK+an))))
	if hT != 97 {
		aF = cI
		aG = an
		goto e
	}
	cJ = aJ + 2
	if uint32(R) <= uint32(cJ) {
		goto m
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(aK+cJ))))
	if hU != 108 {
		aF = cI
		aG = cJ
		goto e
	}
	cK = aJ + 3
	if uint32(R) <= uint32(cK) {
		goto m
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aK+cK))))
	if hV != 115 {
		aF = cI
		aG = cK
		goto e
	}
	if uint32(R) <= uint32(aL) {
		aF = 6
		aG = cH
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	hW = base.B2i32(cL == 101)
	if cL == 101 {
		goto as
	}
	fq = 10
at:
	if cL == 101 {
		goto au
	}
	fr = aL
av:
	aF = fq
	aG = fr
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	goto a
z:
	if fh&1 != 0 {
		goto aw
	}
	if -1 < n {
		goto ax
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hw, 16907809)
	a = m.M
	aW = hv
n:
	if aW != 0 {
		cG = aW
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if bL != 93 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av + 1
	eC = 0
	eD = Fn1558(m, eC)
	a = m.M
	if eD == eC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eD
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	goto a
b:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto aA
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eq == 0 {
		goto aB
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ik = *(*int64)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = cm + 8
	er = eq
	cU = (ik ^ -1) & -9187201950435737472
aC:
	if cU != 0 {
		cq = cn
		ev = co
		bI = cU
		goto aD
	}
	es = cn
	cp = co
aE:
	et = cp + 8
	eu = es + -96
	il = *(*int64)(unsafe.Add(a, uint32(cp)))
	fJ = -9187201950435737472
	fK = il & fJ
	if fK == fJ {
		es = eu
		cp = et
		goto aE
	}
	cq = eu
	ev = et
	bI = fK ^ -9187201950435737472
aD:
	ew = 0
	ex = cq + (ew-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3))*12
	gX = *(*int32)(unsafe.Add(a, uint32(ex+-12)))
	if gX != ew {
		gY = *(*int32)(unsafe.Add(a, uint32(ex+-8)))
		Fn12726(m, gY)
		a = m.M
	}
	ey = er + -1
	if ey != 0 {
		cn = cq
		co = ev
		er = ey
		cU = (bI + -1) & bI
		goto aC
	}
aB:
	ez = cl * 12 & -8
	if ez+cl != -25 {
		gZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
		Fn12726(m, gZ-ez+-16)
		a = m.M
	}
aA:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if g0 == 0 {
		goto B
	}
	if 9 < uint32(o) {
		goto B
	}
	if int32(1)<<(uint(o)%32)&888 != 0 {
		goto h
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eA {
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eB
	if eB != 0 {
		goto a
	}
	Fn2144(m, T)
	a = m.M
	goto a
C:
	t = en
	o = eo
	u = ep
	v = base.I32_wrap_i64(int64(uint64(cT) >> 32))
	w = base.I32_wrap_i64(cT)
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt
	en = bt
	eo = ck
	cT = r
	ep = A
	goto C
aF:
	bt = aw
	ck = 17
	goto p
q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ce == 0 {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ed == 0 {
		goto aG
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ii = *(*int64)(unsafe.Add(a, uint32(cf)))
	ee = ed
	cg = cf
	ch = cf + 8
	cS = (ii ^ -1) & -9187201950435737472
aH:
	if cS != 0 {
		cj = cg
		ei = ch
		bH = cS
		goto aI
	}
	ef = cg
	ci = ch
aJ:
	eg = ci + 8
	eh = ef + -96
	ij = *(*int64)(unsafe.Add(a, uint32(ci)))
	fH = -9187201950435737472
	fI = ij & fH
	if fI == fH {
		ef = eh
		ci = eg
		goto aJ
	}
	cj = eh
	ei = eg
	bH = fI ^ -9187201950435737472
aI:
	ej = 0
	ek = cj + (ej-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH)))>>3))*12
	gU = *(*int32)(unsafe.Add(a, uint32(ek+-12)))
	if gU != ej {
		gV = *(*int32)(unsafe.Add(a, uint32(ek+-8)))
		Fn12726(m, gV)
		a = m.M
	}
	el = ee + -1
	if el != 0 {
		ee = el
		cg = cj
		ch = ei
		cS = (bH + -1) & bH
		goto aH
	}
aG:
	em = ce * 12 & -8
	if em+ce == -25 {
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12726(m, gW-em+-16)
	a = m.M
	goto h
D:
	if de != 125 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw + 1
	goto q
r:
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		t = aP
		o = aQ
		u = aR
		v = aS
		w = aT
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		t = aP
		o = aQ
		u = aR
		v = aS
		w = aT
		goto b
	}
	Fn2144(m, B)
	a = m.M
	t = aP
	o = aQ
	u = aR
	v = aS
	w = aT
	goto b
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		t = bo
		o = bp
		u = bq
		v = br
		w = bs
		goto b
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		t = bo
		o = bp
		u = bq
		v = br
		w = bs
		goto b
	}
	Fn2144(m, D)
	a = m.M
	t = bo
	o = bp
	u = bq
	v = br
	w = bs
	goto b
F:
	bo = d8
	bp = 6
	bq = bj
	br = A
	bs = A
	goto E
aK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dZ = 0
	d0 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35])))
	if bn == d0 {
		goto aN
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35]))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36]))) = gR + -1
	Fn2197(m, bn)
	a = m.M
	ar = bn
aO:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+3836)))
	d4 = d3 + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	cc = ar + -8
	*(*int32)(unsafe.Add(a, uint32(d5))) = cc
	d6 = ar + -4
	gS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 | gS&3
	*(*int32)(unsafe.Add(a, uint32(ar+16))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = dZ
	d7 = d2 + 3824
	gT = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gT + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = d3
	*(*int32)(unsafe.Add(a, uint32(d4))) = cc
	cd = ar
aP:
	if cd == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
aQ:
	gP = *(*int32)(unsafe.Add(a, uint32(aK+an)))
	if gP != 1702063201 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bb
	dY = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < dY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = dY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aS:
	dW = ba + al
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dW+2))))
	if gN|gO<<16 != 6649202 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	dX = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aU:
	dU = a7 + aj
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dU+2))))
	if gL|gM<<16 != 7105653 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < dV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = dV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ac:
	f3 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	if be == f3 {
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41]))) = f5 + -1
	Fn2197(m, be)
	a = m.M
	S = be
aX:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+3836)))
	c7 = c6 + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bN = S + -8
	*(*int32)(unsafe.Add(a, uint32(c8))) = bN
	c9 = S + -4
	f6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 | f6&3
	*(*int32)(unsafe.Add(a, uint32(S+28))) = c4
	*(*int32)(unsafe.Add(a, uint32(S+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(S+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(S+8))) = c4
	da = c5 + 3824
	f7 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7))) = bN
	T = S
aY:
	if T == 0 {
		goto aL
	}
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	if db != 0 {
		bO = db
		goto aZ
	}
	f8 = Fn8643(m)
	a = m.M
	bO = f8
aZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(bO)))
	dc = *(*int32)(unsafe.Add(a, _consts[10]))
	if dc != 0 {
		ao = dc
		goto a0
	}
	gb = Fn8644(m)
	a = m.M
	ao = gb
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, ga)
	a = m.M
	ge = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h3
	h4 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h4
	a2 = *(*int64)(unsafe.Add(a, uint32(ao+8)))
	a3 = a2 ^ base.I64_extend_i32_u(gd)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	F = -6364136223846793006
	W = (a3<<(uint(c)%64) | a3&d<<(uint(e)%64) | (a3&f<<(uint(g)%64) | a3&h<<(uint(i)%64)) | (int64(uint64(a2)>>(uint(i)%64))&h | int64(uint64(a2)>>(uint(g)%64))&f | (int64(uint64(a2)>>(uint(e)%64))&d | int64(uint64(a2)>>(uint(c)%64))))) * F
	G = 3278503208170049880
	bD = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ a3*G
	fz = *(*int64)(unsafe.Add(a, uint32(ao)+56))
	H = bD ^ fz
	X = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * F
	fA = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	I = H*G ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) ^ fA
	Y = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * F
	x = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ I*G
	J = *(*int64)(unsafe.Add(a, uint32(ao)))
	bE = J ^ -1
	Z = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bE
	bF = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^x*bF, x)
	fB = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	K = bD ^ fB
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * F
	fC = *(*int64)(unsafe.Add(a, uint32(ao)+40))
	L = K*G ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) ^ fC
	ab = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * F
	y = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ L*G
	ac = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^y*bF, y)
	N = bD ^ fC
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * F
	O = fz ^ (N*G ^ (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))))
	ae = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * F
	z = ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64)))) ^ O*G
	af = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(af<<(uint(c)%64)|af&d<<(uint(e)%64)|(af&f<<(uint(g)%64)|af&h<<(uint(i)%64))|(int64(uint64(af)>>(uint(i)%64))&h|int64(uint64(af)>>(uint(g)%64))&f|(int64(uint64(af)>>(uint(e)%64))&d|int64(uint64(af)>>(uint(c)%64))))^z*bF, z)
	P = bD ^ fA
	ag = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * F
	Q = fB ^ (P*G ^ (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))))
	ah = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * F
	r = ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64)))) ^ Q*G
	ai = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * bE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ai<<(uint(c)%64)|ai&d<<(uint(e)%64)|(ai&f<<(uint(g)%64)|ai&h<<(uint(i)%64))|(int64(uint64(ai)>>(uint(i)%64))&h|int64(uint64(ai)>>(uint(g)%64))&f|(int64(uint64(ai)>>(uint(e)%64))&d|int64(uint64(ai)>>(uint(c)%64))))^r*bF, r)
	dd = 4
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = gf + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) <= uint32(bP) {
		bt = bP
		ck = dd
		goto p
	}
	j = l1 + 12
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = bP
a1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(gg+aw))))
	bR = de + -9
	if 25 < uint32(bR) {
		goto D
	}
	if int32(1)<<(uint(bR)%32)&8388627 != 0 {
		goto a2
	}
	if bR != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	df = 48
	s = b + df
	gh = m.G0
	k = gh - df
	m.G0 = k
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn11299(m, k+24, dg, bf, gi, l1, 0)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h6
	bg = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gj != 1 {
		goto a3
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = h8
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bg
G:
	m.G0 = k + 48
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dk != -1 {
		en = dj
		eo = dk
		cT = bG
		ep = aM
		goto C
	}
	if aM == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bG
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(bG), base.I32_wrap_i64(int64(uint64(bG)>>32)), bh)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dl == -1 {
		goto a4
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = gl
	o = dl
	u = gm
	v = base.I32_wrap_i64(int64(uint64(fD) >> 32))
	w = base.I32_wrap_i64(fD)
	goto b
X:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = f0 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) <= uint32(bK) {
		bM = bK
		goto a5
	}
	c0 = b + 100
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = bK
a6:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f1+av))))
	c1 = bL + -9
	if 23 < uint32(c1) {
		goto A
	}
	if int32(1)<<(uint(c1)%32)&8388627 == 0 {
		goto A
	}
	c2 = av + 1
	if bc != c2 {
		av = c2
		goto a6
	}
	bM = bc
a5:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f2 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ad:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+112, fQ, fR, fS, l1, base.B2i32(fT == 2))
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fU != 0 {
		goto a7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fY
	n = fW
	fh = fV
	aE = fX
	goto z
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = aJ + 5
	an = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = aJ + 4
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fP = base.B2i32(uint32(R) <= uint32(aL))
	if uint32(R) <= uint32(aL) {
		goto l
	}
	if uint32(an) <= uint32(bb) {
		goto aQ
	}
	goto l
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = a8 + 4
	al = a8 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = a8 + 3
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fO = base.B2i32(uint32(am) <= uint32(aI))
	if uint32(am) <= uint32(aI) {
		goto k
	}
	if uint32(al) <= uint32(a9) {
		goto aS
	}
	goto k
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = a5 + 4
	aj = a5 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = a5 + 3
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fN = base.B2i32(uint32(ak) <= uint32(aH))
	if uint32(ak) <= uint32(aH) {
		goto j
	}
	if uint32(aj) <= uint32(a6) {
		goto aU
	}
	goto j
a7:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ == -1 {
		n = cX
		fh = cW
		aE = cY
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
aW:
	c3 = Fn4220(m, 20190240)
	a = m.M
	if c3 != 0 {
		S = c3
		goto aX
	}
	Fn1777(m, 20193444)
	a = m.M
	T = 0
	goto aY
a4:
	bT = b + 160
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+12)))
	if gn != 0 {
		goto a8
	}
	dn = Fn3049(m, bU, ap)
	a = m.M
	if dn != 0 {
		B = dn
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bt = bQ
	ck = dd
	goto p
a2:
	dm = aw + 1
	if bQ != dm {
		aw = dm
		goto a1
	}
	goto a9
a3:
	h9 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ia
	if uint32(bf) <= uint32(bg) {
		bS = bg
		goto H
	}
	ax = bg
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dg+ax))))
	switch gk + -9 {
	case 0, 1, 4, 23:
		goto bb
	default:
	case 49:
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
	di = ax
bd:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = di
	goto G
bc:
	ib = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax + 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(s))) = 4
	di = bS
	goto bd
be:
	bS = bf
	goto H
bb:
	dh = ax + 1
	if bf != dh {
		ax = dh
		goto ba
	}
	goto be
bf:
	dq = 6
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bh) < uint32(bW) {
		goto bg
	}
	aP = bh
	aQ = dq
	aR = aM
	aS = A
	aT = A
	goto r
s:
	goto bf
a8:
	if uint32(ap) < 2 {
		goto bh
	}
	bV = Fn3042(m, ap, 127)
	a = m.M
	if bV == 0 {
		goto bi
	}
	do = Fn3222(m, bV)
	a = m.M
	if ap == 0 {
		goto bj
	}
	base.MemoryCopy(m, do, bU, ap)
bj:
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(do+ap))) = uint8(gp)
	B = bV
	goto s
bi:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dp = Fn3049(m, bU, ap)
	a = m.M
	if dp != 0 {
		B = dp
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = bh
bk:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+bX))))
	ds = dr + -9
	if 23 < uint32(ds) {
		goto bl
	}
	if int32(1)<<(uint(ds)%32)&8388627 != 0 {
		goto bm
	}
bl:
	bY = b + 48
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dt == 0 {
		goto bn
	}
	gr = dt + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gr)
	Fn11296(m, bY, l1, dr)
	a = m.M
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gt = gs + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gt)
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if du != -1 {
		fE = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gv = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aP = gv
		aQ = du
		aR = aN
		aS = base.I32_wrap_i64(int64(uint64(fE) >> 32))
		aT = base.I32_wrap_i64(fE)
		goto r
	}
	gw = m.G0
	bi = gw - 16
	m.G0 = bi
	dv = Fn1807(m, T, B, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = dv
	if dv == -1 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto I
	}
	Fn2144(m, aN)
	a = m.M
I:
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto J
	}
	Fn2144(m, B)
	a = m.M
J:
	m.G0 = bi + 16
bq:
	l = b + 48
	gx = m.G0
	C = gx - 32
	m.G0 = C
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ay) <= uint32(b0) {
		dE = b0
		goto K
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	az = b0
br:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+az))))
	switch dB + -9 {
	case 0, 1, 4, 23:
		goto bs
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bt
	case 35:
		goto bu
	default:
	}
	if dB == 125 {
		goto bv
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = C + 32
	dF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dG == -1 {
		goto bw
	}
	t = dF
	o = dG
	u = bj
	v = base.I32_wrap_i64(int64(uint64(a4) >> 32))
	w = base.I32_wrap_i64(a4)
	goto b
bx:
	aP = bW
	aQ = dq
	aR = aM
	aS = A
	aT = A
	goto r
bm:
	bZ = bX + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bZ
	if bW != bZ {
		bX = bZ
		goto bk
	}
	goto bx
bn:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 22
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = gu
	goto bo
bp:
	Fn11345(m, bi+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if dC == 125 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
bz:
	dE = ay
	goto K
bs:
	b4 = az + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b4
	if ay != b4 {
		az = b4
		goto br
	}
	goto bz
bv:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az + 1
	goto c
bu:
	b1 = az + 1
	if uint32(ay) <= uint32(b1) {
		b3 = b1
		goto M
	}
	U = b1
bA:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dA+U))))
	b2 = dC + -9
	if 25 < uint32(b2) {
		goto L
	}
	if int32(1)<<(uint(b2)%32)&8388627 != 0 {
		goto bB
	}
	if b2 != 25 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	Fn11300(m, C+12, j, l1)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if gy != -1 {
		gz = *(*int32)(unsafe.Add(a, uint32(C)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = gz
		id = *(*int64)(unsafe.Add(a, uint32(C)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(C)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = ie
		goto c
	}
	ig = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	goto c
bC:
	b3 = ay
	goto M
bB:
	dD = U + 1
	if uint32(dD) < uint32(ay) {
		U = dD
		goto bA
	}
	goto bC
by:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	goto c
bw:
	if bj == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a4
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn11315(m, b+48, b+112, base.I32_wrap_i64(a4), base.I32_wrap_i64(int64(uint64(a4)>>32)), bk)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dH != -1 {
		fF = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gA = *(*int32)(unsafe.Add(a, uint32(b)+64))
		gB = *(*int32)(unsafe.Add(a, uint32(b)+52))
		t = gA
		o = dH
		u = gB
		v = base.I32_wrap_i64(int64(uint64(fF) >> 32))
		w = base.I32_wrap_i64(fF)
		goto b
	}
	b5 = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+12)))
	if gC != 0 {
		goto bD
	}
	dI = Fn3049(m, b6, aq)
	a = m.M
	if dI != 0 {
		D = dI
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bk) < uint32(b8) {
		goto bF
	}
	d8 = bk
	goto F
t:
	goto bE
bD:
	if uint32(aq) < 2 {
		goto bG
	}
	b7 = Fn3042(m, aq, 127)
	a = m.M
	if b7 == 0 {
		goto bH
	}
	dJ = Fn3222(m, b7)
	a = m.M
	if aq == 0 {
		goto bI
	}
	base.MemoryCopy(m, dJ, b6, aq)
bI:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(dJ+aq))) = uint8(gD)
	D = b7
	goto t
bH:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	dK = Fn3049(m, b6, aq)
	a = m.M
	if dK != 0 {
		D = dK
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = bk
bJ:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gE+b9))))
	dM = dL + -9
	if 23 < uint32(dM) {
		goto bK
	}
	if int32(1)<<(uint(dM)%32)&8388627 != 0 {
		goto bL
	}
bK:
	ca = b + 48
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dN == 0 {
		goto bM
	}
	gF = dN + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gF)
	Fn11296(m, ca, l1, dL)
	a = m.M
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gH = gG + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gH)
bN:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dO != -1 {
		fG = *(*int64)(unsafe.Add(a, uint32(b)+56))
		gJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
		bo = gJ
		bp = dO
		bq = aO
		br = base.I32_wrap_i64(int64(uint64(fG) >> 32))
		bs = base.I32_wrap_i64(fG)
		goto E
	}
	gK = m.G0
	bl = gK - 16
	m.G0 = bl
	dP = Fn1807(m, T, D, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dP
	if dP == -1 {
		goto bO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dR
	if dR != 0 {
		goto N
	}
	Fn2144(m, aO)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dT
	if dT != 0 {
		goto O
	}
	Fn2144(m, D)
	a = m.M
O:
	m.G0 = bl + 16
	goto bq
bP:
	d8 = b8
	goto F
bL:
	cb = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cb
	if b8 != cb {
		b9 = cb
		goto bJ
	}
	goto bP
bM:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 22
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = gI
	goto bN
bO:
	Fn11345(m, bl+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	cd = d0
	goto aP
aN:
	d1 = Fn4220(m, 20187664)
	a = m.M
	if d1 == 0 {
		goto bQ
	}
	ar = d1
	goto aO
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if eF != 0 {
		goto bR
	}
	bx = av
	aD = 22
	by = bc
	bJ = fy
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if hi == 0 {
		goto P
	}
	if 9 < uint32(aD) {
		goto P
	}
	if int32(1)<<(uint(aD)%32)&888 != 0 {
		goto bS
	}
P:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hj
	io = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	e4 = 8
	e5 = b + e4
	cB = *(*int32)(unsafe.Add(a, uint32(e5)+36))
	if uint32(e4) < uint32(cB) {
		goto bT
	}
	if cB == 0 {
		goto Q
	}
	cC = b + 12
	e6 = cB
bU:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e7 {
		goto R
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8
	if e8 != 0 {
		goto R
	}
	Fn2144(m, cD)
	a = m.M
R:
	e9 = e6 + -1
	if e9 != 0 {
		cC = cC + 4
		e6 = e9
		goto bU
	}
Q:
	goto a
az:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iu
	Fn11309(m, b+48, b+112)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ho == 0 {
		goto bV
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iy
	bA = b + 92
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = 0
	hq = m.G0
	p = hq - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p
	hr = Fn8814(m, b+112, p+12)
	a = m.M
	if hr == fg {
		goto bW
	}
	Fn8600(m, 20089860, 55, p+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	eG = -1
	g1 = eF + eG
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g1)
	Fn11296(m, b+112, l1, bL)
	a = m.M
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eH = g2 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eH)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI != eG {
		g3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
		im = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bx = g3
		aD = eI
		by = cr
		bJ = im
		goto u
	}
	E = b + 8
	bu = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if uint32(bu) < 9 {
		goto bX
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if eJ != bu {
		cs = eJ
		goto bY
	}
	Fn11307(m, E)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cs = g4
bY:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cs + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(g5+cs<<2))) = cr
bZ:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cu) < uint32(eN) {
		goto b0
	}
	as = cu
	at = 3
	au = A
d:
	bx = as
	aD = at
	by = au&255<<8 | 1
	bJ = fy
	goto u
bX:
	eK = b + 12
	if bu == 8 {
		goto b1
	}
	ct = b + 44
	eL = bu
	eM = eK
b2:
	*(*int32)(unsafe.Add(a, uint32(eM+eL<<2))) = cr
	g8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = g8 + 1
	goto bZ
b1:
	Fn11307(m, E)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ct = eK
	eL = g6
	eM = g7
	goto b2
b0:
	eO = b + 12
	eP = cu
	aA = eN
	cv = eH
	aB = A
b3:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = eP
b4:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+aC))))
	switch eR + -9 {
	case 0, 1, 4, 23:
		goto b5
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b6
	case 35:
		goto b7
	default:
	}
	if eR == 93 {
		goto b8
	}
b6:
	as = aC
	at = 8
	au = aB
	goto d
b9:
	as = cA
	at = 3
	au = aV
	goto d
T:
	if aV != 93 {
		goto ca
	}
	as = aU
	at = 19
	au = aB
	goto d
b8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC + 1
	goto S
b7:
	bv = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	eS = 6
	if uint32(aA) <= uint32(bv) {
		as = bv
		at = eS
		au = aB
		goto d
	}
	aU = bv
cb:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+aU))))
	eT = aV + -9
	if 23 < uint32(eT) {
		goto T
	}
	if int32(1)<<(uint(eT)%32)&8388627 == 0 {
		goto T
	}
	cx = aU + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cx
	if aA != cx {
		aU = cx
		goto cb
	}
	as = aA
	at = eS
	au = aB
	goto d
cc:
	as = aA
	at = 3
	au = aB
	goto d
b5:
	cw = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cw
	if aA != cw {
		aC = cw
		goto b4
	}
	goto cc
ca:
	if cv&255 != 0 {
		goto cd
	}
	eX = aU
	eY = 22
ce:
	in = *(*int64)(unsafe.Add(a, uint32(b)+120))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bx = eX
	aD = eY
	by = hc
	bJ = in
	goto u
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bw) < 9 {
		goto cg
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e0 != bw {
		cy = e0
		goto ch
	}
	Fn11307(m, b+8)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cy = hd
ch:
	he = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(he+cy<<2))) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy + 1
ci:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cA) < uint32(e3) {
		eP = cA
		aA = e3
		cv = eV
		aB = aV
		goto b3
	}
	goto b9
cd:
	eU = -1
	g9 = cv + eU
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(g9)
	Fn11296(m, b+112, l1, aV)
	a = m.M
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eV = ha + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eW == eU {
		goto cf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eX = hb
	eY = eW
	goto ce
cg:
	if bw != 8 {
		e1 = bw
		cz = b + 44
		e2 = eO
		goto cj
	}
	Fn11307(m, b+8)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e1 = hf
	cz = eO
	e2 = hg
cj:
	*(*int32)(unsafe.Add(a, uint32(e2+e1<<2))) = eZ
	hh = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = hh + 1
	goto ci
bS:
	bz = b + 112
	hk = *(*int32)(unsafe.Add(a, uint32(bz)))
	switch hk + -1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
v:
	goto S
bT:
	fa = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if fb == 0 {
		goto cm
	}
	cE = fa
	fc = fb
cn:
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fe
	if fe != 0 {
		goto U
	}
	Fn2144(m, cF)
	a = m.M
U:
	ff = fc + -1
	if ff != 0 {
		cE = cE + 4
		fc = ff
		goto cn
	}
cm:
	Fn12725(m, fa)
	a = m.M
	goto Q
V:
	hn = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	Fn12725(m, hn)
	a = m.M
	goto v
cl:
	hm = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if hm != 0 {
		goto V
	}
	goto v
ck:
	hl = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if hl == 0 {
		goto v
	}
	goto V
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hu
	goto a
co:
	Fn9035(m, b+112)
	a = m.M
	iA = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	ht = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ht
	goto a
bW:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = hs
	iz = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bA)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = hp
	*(*int32)(unsafe.Add(a, uint32(bA))) = 2
	m.G0 = p + 32
	goto co
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cG
	goto a
aw:
	if uint32(n) < 2 {
		goto cp
	}
	if n != 0 {
		goto cq
	}
	q = 20275416
i:
	if q == 0 {
		goto cr
	}
	hG = m.G0
	fm = 16
	bB = hG - fm
	m.G0 = bB
	hH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+87))))
	if hI&fm != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = q
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[42]))
	hL = Fn4103(m, hK, 16977036, bB)
	a = m.M
	bC = hJ
W:
	m.G0 = bB + 16
	if n == 0 {
		goto ct
	}
	base.MemoryCopy(m, bC, aE, n)
ct:
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+n))) = uint8(hN)
	cG = q
	goto o
ax:
	if aE != 0 {
		fi = 0
		hx = Fn3050(m, aE, n, 1, fi, fi)
		a = m.M
		aW = hx
		goto n
	}
	if n == 0 {
		aW = 20275416
		goto n
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hz, 16907861)
	a = m.M
	aW = hy
	goto n
cr:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	if -1 < n {
		goto cu
	}
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hP, 16907809)
	a = m.M
	aX = hO
w:
	if aX != 0 {
		cG = aX
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	fj = 1
	if !(-1 < n) {
		hA = 0
		hB = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, hB, 16786371)
		a = m.M
		q = hA
		goto i
	}
	if !(uint32(n) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(fj))%32)))) {
		hC = Fn4137(m)
		a = m.M
		q = hC
		goto i
	}
	V = Fn2372(m, 20+fj*(n+1))
	a = m.M
	if V == 0 {
		hD = Fn4137(m)
		a = m.M
		q = hD
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 20225472
	fk = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < fk {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = fk + 1
cv:
	Fn2197(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(V+8))) = n
	fl = V + 16
	hE = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = hE&-256 | 4 | 64 | 32
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(V+20+n))) = uint8(hF)
	q = V
	goto i
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if fn&32 == 0 {
		goto cw
	}
	if fn&64 != 0 {
		goto cx
	}
	fo = 28
cy:
	bC = q + fo
	goto W
cw:
	hM = *(*int32)(unsafe.Add(a, uint32(q+28)))
	bC = hM
	goto W
cx:
	fo = 20
	goto cy
cu:
	if aE != 0 {
		fp = 0
		hQ = Fn3050(m, aE, n, 1, fp, fp)
		a = m.M
		aX = hQ
		goto w
	}
	if n == 0 {
		aX = 20275416
		goto w
	}
	hR = 0
	hS = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, hS, 16907861)
	a = m.M
	aX = hR
	goto w
aq:
	cH = R
	goto ar
m:
	aF = 6
	aG = cH
	goto e
as:
	fq = 6
	goto at
au:
	fr = bb
	goto av
ak:
	cM = am
	goto al
y:
	aY = 6
	aZ = cM
	goto g
am:
	ft = 6
	goto an
ao:
	fu = a9
	goto ap
ae:
	cP = ak
	goto af
x:
	a0 = 6
	a1 = cP
	goto f
ag:
	fw = 6
	goto ah
ai:
	fx = a6
	goto aj
}
func Fn11316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11282(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11283(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11284(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11290(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11294(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11295(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11296(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, dS, b, dT, aB, dU, bS, g, E, dV, bT, w, F, aC, bU, dW int32
	var dX, bV, bW, G, bX, bY, aD, d, H, B, dY, aE, I, bZ, b0, dZ int32
	var h, aF, b1, b2, d0, b3, b4, aG, aH, d1, d2, d3, d4, d5, aI, b5 int32
	var aJ, J, b6, b7, b8, aK, b9, ca, cb, cc, cd, d6, d7, ce, aL, C int32
	var cf, cg, ch, ci, d8, x, aM, cj, ck, d9, cl, cm, cn, i, co, aN int32
	var ea, cp, c, aO, cq, aP, K, cr, cs, eb, j, aQ, ct, cu, ec, cv int32
	var cw, aR, aS, ed, ee, ef, eg, eh, ei, L, N, cx, O, P, ej, k int32
	var aT, cy, cz, ek, cA, cB, aU, aV, el, em, en, eo, ep, aW, cC, eq int32
	var cD, aX, cE, D, Q, aY, R, cF, er, l, aZ, cG, cH, es, cI, cJ int32
	var a0, a1, et, eu, ev, ew, ex, ey, ez, a2, cK, a3, e, cL, a4, eA int32
	var S, T, cM, eB, n, a5, cN, cO, eC, cP, cQ, a6, a7, eD, eE, eF int32
	var eG, eH, U, eI, a8, V, eJ, W, cR, cS, eK, o, a9, cT, cU, eL int32
	var cV, cW, ba, bb, eM, eN, eO, eP, eQ, bc, cX, eR, y, bd, be, X int32
	var cY, eS, p, bf, cZ, c0, eT, c1, c2, bg, bh, eU, eV, eW, eX, eY int32
	var eZ, e0, Y, bi, Z, bj, aa, bk, ab, ac, ad, e1, q, bl, c3, c4 int32
	var e2, c5, c6, bm, bn, e3, e4, e5, e6, e7, c7, e8, bo, c8, ae, c9 int32
	var af, ag, da, ah, ai, e9, r, bp, db, dc, fa, dd, de, bq, br, fb int32
	var fc, fd, fe, ff, fg, df, bs, fh, bt, dg, dh, di, dj, dk, bu, bv int32
	var aj, ak, bw, dl, al, am, dm, an, ao, fi, s, bx, dn, do, fj, dp int32
	var dq, by, bz, fk, fl, fm, fn, fo, bA, fp, fq, bB, dr, ds, dt, du int32
	var dv, dw, dx, bC, dy, bD, ap, aq, dz, ar, as, fr, t, bE, dA, dB int32
	var fs, dC, dD, bF, bG, ft, fu, fv, fw, fx, at, fy, fz, bH, dE, bI int32
	var dF, z, bJ, au, av, dG, fA, u, bK, dH, dI, fB, dJ, dK, bL, bM int32
	var fC, fD, fE, fF, fG, fH, aw, bN, fI, bO, ax, ay, az, aA, fJ, v int32
	var bP, dL, dM, fK, dN, dO, bQ, bR, fL, fM, fN, fO, fP, fQ, fR, f int32
	var fS, dP, dQ, dR int64
	A = 0
	dS = m.G0
	b = dS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(dU)
	bS = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g != 0 {
		goto y
	}
	E = 4
z:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
a:
	Fn12188(m, b, b+24)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 0 {
		goto B
	}
	aD = w
	d = 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if g != 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 3 < uint32(dY-aE) {
		aI = aE
		goto f
	}
	I = b + 12
	bZ = 4
	b0 = 1
	dZ = m.G0
	h = dZ - 16
	m.G0 = h
	aF = bZ + aE
	if uint32(bZ) <= uint32(aF) {
		goto D
	}
	b1 = 0
	Fn8633(m, b1, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	E = g + 2
	goto z
E:
	fR = m.G0
	f = fR - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	dR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dR | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dR | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19830500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) <= uint32(be-y) {
		goto F
	}
	X = b + 12
	cY = 1
	eS = m.G0
	p = eS - 16
	m.G0 = p
	bf = d + y
	if uint32(d) <= uint32(bf) {
		goto G
	}
	cZ = 0
	Fn8633(m, cZ, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967296
	if g == c {
		D = aP
		Q = aP
		aY = 1
		goto i
	}
	K = b + 68
	cr = g - c
	cs = 1
	eb = m.G0
	j = eb - 16
	m.G0 = j
	aQ = cr + 0
	if uint32(cr) <= uint32(aQ) {
		goto H
	}
	ct = 0
	Fn8633(m, ct, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8672(m, 19631636, 43, 19830516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cp = 1
	c = cm
	aO = cp
	cq = cp
	goto h
A:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ea
	fS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fS
	m.G0 = b + 80
	return
B:
	aC = F + -1
	bU = aC + w
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dW != 10 {
		aD = w
		d = F
		goto e
	}
	if aC != 0 {
		goto L
	}
	bW = -1
	G = 0
M:
	if G != 0 {
		goto N
	}
	bX = aC
O:
	if G != 0 {
		goto P
	}
	bY = w
Q:
	aD = bY
	d = bX
	goto e
L:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bU+-1))))
	if dX == 13 {
		goto R
	}
	bV = 0
S:
	bW = F + -2
	G = bV
	goto M
R:
	bV = w
	goto S
N:
	bX = bW
	goto O
P:
	bY = G
	goto Q
C:
	if uint32(B) < 1000 {
		aL = 10
		C = B
		goto T
	}
	aJ = 10
	J = B
U:
	b6 = b + 68 + aJ
	b7 = -4
	b8 = 10000
	aK = base.I32_div_u_s(J, b8)
	b9 = J - aK*b8
	ca = 65535
	cb = 100
	cc = base.I32_div_u_s(b9&ca, cb)
	cd = 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<(uint(cd)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b6+b7))) = uint16(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32((b9-cc*cb)&ca<<(uint(cd)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b6+-2))) = uint16(d7)
	ce = aJ + b7
	if 9999999 < uint32(J) {
		aJ = ce
		J = aK
		goto U
	}
	aL = ce
	C = aK
T:
	if 9 < uint32(C) {
		goto V
	}
	x = aL
	aM = C
W:
	if B == 0 {
		goto X
	}
	if aM == 0 {
		goto Y
	}
X:
	cj = x + -1
	ck = b + 68 + cj
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(d9)
	cn = ck
	i = 11 - x
	co = base.B2i32(cj == 10)
Z:
	aN = Fn12723(m, i)
	a = m.M
	if aN == 0 {
		goto J
	}
	if i == 0 {
		goto aa
	}
	base.MemoryCopy(m, aN, cn, i)
aa:
	if uint32(g) < uint32(i) {
		goto I
	}
	c = i
	aO = aN
	cq = co
	goto h
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b5+aI))) = 538976288
	y = aI + 4
	bd = b5
	goto g
ab:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = d5
	goto f
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b3 = 8
	b4 = b2 << 1
	if uint32(aF) < uint32(b4) {
		goto ac
	}
	aG = aF
ad:
	if uint32(aG) < uint32(b3) {
		goto ae
	}
	aH = aG
af:
	Fn12063(m, h+4, b2, d0, aH, b0, b0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d1 != 1 {
		goto ag
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, d2, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aG = b4
	goto ad
ae:
	aH = b3
	goto af
ag:
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d4
	m.G0 = h + 16
	goto ab
V:
	cf = aL + -2
	cg = 65535
	ch = 100
	ci = base.I32_div_u_s(C&cg, ch)
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32((C-ci*ch)&cg<<1)+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b+68+cf))) = uint16(d8)
	x = cf
	aM = ci
	goto W
Y:
	cl = 10
	cm = cl - x
	if x == cl {
		goto K
	}
	cn = b + 68 + x
	i = cm
	co = 0
	goto Z
i:
	if uint32(c) <= uint32(Q-D) {
		goto ah
	}
	R = b + 68
	cF = 1
	er = m.G0
	l = er - 16
	m.G0 = l
	aZ = c + D
	if uint32(c) <= uint32(aZ) {
		goto ai
	}
	cG = 0
	Fn8633(m, cG, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = ei
	N = eh
	cx = 0 - g + c
ak:
	if L != N {
		aW = N
		goto j
	}
	O = b + 68
	P = 1
	ej = m.G0
	k = ej - 16
	m.G0 = k
	aT = P + N
	if uint32(P) <= uint32(aT) {
		goto al
	}
	cy = 0
	Fn8633(m, cy, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = 8
	cw = cu << 1
	if uint32(aQ) < uint32(cw) {
		goto am
	}
	aR = aQ
an:
	if uint32(aR) < uint32(cv) {
		goto ao
	}
	aS = aR
ap:
	Fn12063(m, j+4, cu, ec, aS, cs, cs)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ed != 1 {
		goto aq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aR = cw
	goto an
ao:
	aS = cv
	goto ap
aq:
	eg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = aS
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = eg
	m.G0 = j + 16
	goto aj
ar:
	D = aX
	Q = aW
	aY = cC
	goto i
j:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eq = 32
	*(*uint8)(unsafe.Add(a, uint32(cC+L))) = uint8(eq)
	cD = 1
	aX = L + cD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	cE = cx + cD
	if cE != 0 {
		L = aX
		N = aW
		cx = cE
		goto ak
	}
	goto ar
as:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = ep
	goto j
al:
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	ek = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cA = 8
	cB = cz << 1
	if uint32(aT) < uint32(cB) {
		goto at
	}
	aU = aT
au:
	if uint32(aU) < uint32(cA) {
		goto av
	}
	aV = aU
aw:
	Fn12063(m, k+4, cz, ek, aV, P, P)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if el != 1 {
		goto ax
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	en = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aU = cB
	goto au
av:
	aV = cA
	goto aw
ax:
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = eo
	m.G0 = k + 16
	goto as
k:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) <= uint32(eA-S) {
		goto ay
	}
	T = b + 12
	cM = 1
	eB = m.G0
	n = eB - 16
	m.G0 = n
	a5 = e + S
	if uint32(e) <= uint32(a5) {
		goto az
	}
	cN = 0
	Fn8633(m, cN, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if c == 0 {
		goto aA
	}
	base.MemoryCopy(m, a3+a2, aO, c)
aA:
	Fn12726(m, aO)
	a = m.M
	e = a2 + c
	cL = cK
	a4 = a3
	goto k
ah:
	if cq != 0 {
		e = D
		cL = Q
		a4 = aY
		goto k
	}
	a2 = D
	cK = Q
	a3 = aY
	goto l
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = ez
	cK = ex
	a3 = ey
	goto l
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(R)))
	es = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cI = 8
	cJ = cH << 1
	if uint32(aZ) < uint32(cJ) {
		goto aC
	}
	a0 = aZ
aD:
	if uint32(a0) < uint32(cI) {
		goto aE
	}
	a1 = a0
aF:
	Fn12063(m, l+4, cH, es, a1, cF, cF)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if et != 1 {
		goto aG
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, eu, ev)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	a0 = cJ
	goto aD
aE:
	a1 = cI
	goto aF
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = a1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ew
	m.G0 = l + 16
	goto aB
b:
	V = a8 + e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if cL != 0 {
		Fn12726(m, a4)
		a = m.M
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1 < uint32(eJ-V) {
		bc = V
		goto m
	}
	W = b + 12
	cR = 2
	cS = 1
	eK = m.G0
	o = eK - 16
	m.G0 = o
	a9 = cR + V
	if uint32(cR) <= uint32(a9) {
		goto aH
	}
	cT = 0
	Fn8633(m, cT, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if e == 0 {
		a8 = U
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, eI+U, a4, e)
	a8 = U
	goto b
ay:
	if e == 0 {
		a8 = S
		goto b
	}
	U = S
	goto n
aI:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = eH
	goto n
az:
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	eC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cP = 8
	cQ = cO << 1
	if uint32(a5) < uint32(cQ) {
		goto aJ
	}
	a6 = a5
aK:
	if uint32(a6) < uint32(cP) {
		goto aL
	}
	a7 = a6
aM:
	Fn12063(m, n+4, cO, eC, a7, cM, cM)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eD != 1 {
		goto aN
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, eE, eF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	a6 = cQ
	goto aK
aL:
	a7 = cP
	goto aM
aN:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = a7
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eG
	m.G0 = n + 16
	goto aI
m:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eR = 8250
	*(*uint16)(unsafe.Add(a, uint32(cX+bc))) = uint16(eR)
	y = bc + 2
	bd = cX
	goto g
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = eQ
	goto m
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	eL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cV = 8
	cW = cU << 1
	if uint32(a9) < uint32(cW) {
		goto aP
	}
	ba = a9
aQ:
	if uint32(ba) < uint32(cV) {
		goto aR
	}
	bb = ba
aS:
	Fn12063(m, o+4, cU, eL, bb, cS, cS)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if eM != 1 {
		goto aT
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ba = cW
	goto aQ
aR:
	bb = cV
	goto aS
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eP
	m.G0 = o + 16
	goto aO
c:
	ab = bj + d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if aa != ab {
		c7 = bk
		goto o
	}
	ac = b + 12
	ad = 1
	e1 = m.G0
	q = e1 - 16
	m.G0 = q
	bl = ad + aa
	if uint32(ad) <= uint32(bl) {
		goto aU
	}
	c3 = 0
	Fn8633(m, c3, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if d == 0 {
		bj = Y
		aa = bi
		bk = Z
		goto c
	}
	base.MemoryCopy(m, Z+Y, aD, d)
	bj = Y
	aa = bi
	bk = Z
	goto c
F:
	if d == 0 {
		bj = y
		aa = be
		bk = bd
		goto c
	}
	Y = y
	bi = be
	Z = bd
	goto p
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = e0
	bi = eY
	Z = eZ
	goto p
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(X)))
	eT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c1 = 8
	c2 = c0 << 1
	if uint32(bf) < uint32(c2) {
		goto aW
	}
	bg = bf
aX:
	if uint32(bg) < uint32(c1) {
		goto aY
	}
	bh = bg
aZ:
	Fn12063(m, p+4, c0, eT, bh, cY, cY)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eU != 1 {
		goto a0
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bg = c2
	goto aX
aY:
	bh = c1
	goto aZ
a0:
	eX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eX
	m.G0 = p + 16
	goto aV
o:
	e8 = 10
	*(*uint8)(unsafe.Add(a, uint32(c7+ab))) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 1
	if uint32(bT) <= uint32(H) {
		goto E
	}
	bo = dV + H*12
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if c8 == 0 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967296
	if E == ae {
		di = c8
		dj = ae
		goto q
	}
	c9 = 0
	af = c9
	ag = c9
	da = 1
a1:
	if af != ag {
		df = ag
		bs = da
		goto r
	}
	ah = b + 68
	ai = 1
	e9 = m.G0
	r = e9 - 16
	m.G0 = r
	bp = ai + ag
	if uint32(ai) <= uint32(bp) {
		goto a2
	}
	db = 0
	Fn8633(m, db, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = e7
	goto o
aU:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c5 = 8
	c6 = c4 << 1
	if uint32(bl) < uint32(c6) {
		goto a4
	}
	bm = bl
a5:
	if uint32(bm) < uint32(c5) {
		goto a6
	}
	bn = bm
a7:
	Fn12063(m, q+4, c4, e2, bn, ad, ad)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e3 != 1 {
		goto a8
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, e4, e5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bm = c6
	goto a5
a6:
	bn = c5
	goto a7
a8:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e6
	m.G0 = q + 16
	goto a3
s:
	if bI == -1 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	dF = base.I32_wrap_i64(dP)
	dQ = int64(uint64(dP) >> 32)
	z = base.I32_wrap_i64(dQ)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(z) <= uint32(bJ-au) {
		goto a9
	}
	av = b + 12
	dG = 1
	fA = m.G0
	u = fA - 16
	m.G0 = u
	bK = z + au
	if uint32(z) <= uint32(bK) {
		goto ba
	}
	dH = 0
	Fn8633(m, dH, dH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bu = E
	bv = dj
	aj = ae
	ak = dk
bb:
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dl = bw + -1
	if uint32(dl) <= uint32(aj) {
		ds = bu
		dt = bv
		du = aj
		goto t
	}
	al = bu
	am = bv
	dm = aj ^ -1 + bw
bc:
	if al != am {
		bA = am
		goto u
	}
	an = b + 68
	ao = 1
	fi = m.G0
	s = fi - 16
	m.G0 = s
	bx = ao + am
	if uint32(ao) <= uint32(bx) {
		goto bd
	}
	dn = 0
	Fn8633(m, dn, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dh = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if dh == 0 {
		bI = dg
		goto s
	}
	di = dh
	dj = dg
	goto q
r:
	fh = 32
	*(*uint8)(unsafe.Add(a, uint32(bs+af))) = uint8(fh)
	bt = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if E != bt {
		af = bt
		ag = df
		da = bs
		goto a1
	}
	goto be
bf:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	df = fg
	bs = ff
	goto r
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	fa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dd = 8
	de = dc << 1
	if uint32(bp) < uint32(de) {
		goto bg
	}
	bq = bp
bh:
	if uint32(bq) < uint32(dd) {
		goto bi
	}
	br = bq
bj:
	Fn12063(m, r+4, dc, fa, br, ai, ai)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fb != 1 {
		goto bk
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, fc, fd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bq = de
	goto bh
bi:
	br = dd
	goto bj
bk:
	fe = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = fe
	m.G0 = r + 16
	goto bf
bl:
	bI = at
	goto s
t:
	dv = ak + 24
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	dx = dw - bw
	if uint32(dw) < uint32(dx) {
		goto bm
	}
	bC = dx
bn:
	dy = 1
	if uint32(dy) < uint32(bC) {
		goto bo
	}
	bD = dy
bp:
	ap = ds
	aq = dt
	dz = bD
bq:
	if ap != aq {
		at = aq
		goto v
	}
	ar = b + 68
	as = 1
	fr = m.G0
	t = fr - 16
	m.G0 = t
	bE = as + aq
	if uint32(as) <= uint32(bE) {
		goto br
	}
	dA = 0
	Fn8633(m, dA, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ds = bB
	dt = bA
	du = dl
	goto t
u:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fq = 32
	*(*uint8)(unsafe.Add(a, uint32(fp+al))) = uint8(fq)
	bB = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	dr = dm + -1
	if dr != 0 {
		al = bB
		am = bA
		dm = dr
		goto bc
	}
	goto bs
bt:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bA = fo
	goto u
bd:
	do = *(*int32)(unsafe.Add(a, uint32(an)))
	fj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dp = 8
	dq = do << 1
	if uint32(bx) < uint32(dq) {
		goto bu
	}
	by = bx
bv:
	if uint32(by) < uint32(dp) {
		goto bw
	}
	bz = by
bx:
	Fn12063(m, s+4, do, fj, bz, ao, ao)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fk != 1 {
		goto by
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, fl, fm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	by = dq
	goto bv
bw:
	bz = dp
	goto bx
by:
	fn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fn
	m.G0 = s + 16
	goto bt
bm:
	bC = 0
	goto bn
bo:
	bD = bC
	goto bp
bz:
	if dv != dk+di*24 {
		bu = bH
		bv = at
		aj = bD + du
		ak = dv
		goto bb
	}
	goto bl
v:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fz = 94
	*(*uint8)(unsafe.Add(a, uint32(fy+ap))) = uint8(fz)
	bH = ap + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	dE = dz + -1
	if dE != 0 {
		ap = bH
		aq = at
		dz = dE
		goto bq
	}
	goto bz
bA:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = fx
	goto v
br:
	dB = *(*int32)(unsafe.Add(a, uint32(ar)))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dC = 8
	dD = dB << 1
	if uint32(bE) < uint32(dD) {
		goto bB
	}
	bF = bE
bC:
	if uint32(bF) < uint32(dC) {
		goto bD
	}
	bG = bF
bE:
	Fn12063(m, t+4, dB, fs, bG, as, as)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ft != 1 {
		goto bF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, fu, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bF = dD
	goto bC
bD:
	bG = dC
	goto bE
bF:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bG
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fw
	m.G0 = t + 16
	goto bA
d:
	ay = bO + z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ax != ay {
		goto w
	}
	az = b + 12
	aA = 1
	fJ = m.G0
	v = fJ - 16
	m.G0 = v
	bP = aA + ax
	if uint32(aA) <= uint32(bP) {
		goto bG
	}
	dL = 0
	Fn8633(m, dL, dL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if z == 0 {
		bO = aw
		ax = bN
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, fI+aw, dF, z)
	bO = aw
	ax = bN
	goto d
a9:
	if dQ == 0 {
		bO = au
		ax = bJ
		goto d
	}
	aw = au
	bN = bJ
	goto x
bH:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = fH
	bN = fG
	goto x
ba:
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	fB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dJ = 8
	dK = dI << 1
	if uint32(bK) < uint32(dK) {
		goto bI
	}
	bL = bK
bJ:
	if uint32(bL) < uint32(dJ) {
		goto bK
	}
	bM = bL
bL:
	Fn12063(m, u+4, dI, fB, bM, dG, dG)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fC != 1 {
		goto bM
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, fD, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bL = dK
	goto bJ
bK:
	bM = dJ
	goto bL
bM:
	fF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = bM
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fF
	m.G0 = u + 16
	goto bH
w:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fQ = 10
	*(*uint8)(unsafe.Add(a, uint32(fP+ay))) = uint8(fQ)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay + 1
	if bI == 0 {
		goto a
	}
	Fn12726(m, dF)
	a = m.M
	goto a
bG:
	dM = *(*int32)(unsafe.Add(a, uint32(az)))
	fK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dN = 8
	dO = dM << 1
	if uint32(bP) < uint32(dO) {
		goto bN
	}
	bQ = bP
bO:
	if uint32(bQ) < uint32(dN) {
		goto bP
	}
	bR = bQ
bQ:
	Fn12063(m, v+4, dM, fK, bR, aA, aA)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fL != 1 {
		goto bR
	}
	fM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, fM, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	bQ = dO
	goto bO
bP:
	bR = dN
	goto bQ
bR:
	fO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = bR
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = fO
	m.G0 = v + 16
	goto w
}
func Fn12497(m *base.Module) {
	return
}
