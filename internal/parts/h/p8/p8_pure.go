//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p7"
	"math"
	"unsafe"
)

func Fn2965(m *base.Module, l0 int32) {
	a := m.M
	var c, d, i, j, e, b, f, g, k, h int32
	c = l0 + 84
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = d & -8195
		return
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	e = j + -1
	b = i + e*28
	f = b + 91548
	if 10 < uint32(e) {
		g = f
	} else {
		g = b + 97240
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if k == l0 {
		h = f
	} else {
		h = g
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	return
}
func Fn5800(m *base.Module, l0 int32, l1 int32) float64 {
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
	Fn2582(m, S)
	a = m.M
A:
	if P == 0 {
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if iM < 8 {
		goto aQ
	}
	Fn2582(m, P)
	a = m.M
B:
	if Q == 0 {
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if iO < 8 {
		goto aR
	}
	Fn2582(m, Q)
	a = m.M
C:
	if O == 0 {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if iQ < 8 {
		goto aS
	}
	Fn2582(m, O)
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
	Fn2582(m, R)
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
	ly = *(*float64)(unsafe.Add(a, uint32(e5<<3)+uint32(_consts[2])))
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
	lA = *(*float64)(unsafe.Add(a, uint32(fa<<3)+uint32(_consts[3])))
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
		f8 = 19948340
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
	gl = Fn2579(m, gf&-8)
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
	cH = Fn5801(m, gw, 10, kd+-48)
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
	cL = Fn5801(m, gB, 10, ke+-48)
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
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	gM = bn + Y<<2
	cM = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[4])))
	if cM == kg {
		goto be
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[4]))) = kh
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
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	if cO == kj {
		goto bh
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5]))) = kk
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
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
	lu = *(*float64)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[2])))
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
	lt = *(*float64)(unsafe.Add(a, uint32(aI<<3)+uint32(_consts[7])))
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
	lx = *(*float64)(unsafe.Add(a, uint32(17479824-s<<3)))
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
	lv = *(*float64)(unsafe.Add(a, uint32(e3<<(uint(e4)%32))+uint32(_consts[2])))
	lw = *(*float64)(unsafe.Add(a, uint32((s-e3)<<(uint(e4)%32))+uint32(_consts[2])))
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
	li = Fn5807(m, b+24, d, b+8)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 68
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
	lC = *(*float64)(unsafe.Add(a, uint32(fd<<3)+uint32(_consts[2])))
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
	ce = 17480064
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
	cb = 17480016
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
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[4])))
	if cE == 0 {
		goto b0
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[4]))) = kc
	an = cE
	gt = bg
	bm = bh
	ao = bi
	t = bj
	goto a5
F:
	f8 = 19948340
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
	cF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8]))) = cF + gd<<3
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
	gT = Fn2579(m, gR&-8)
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
	cN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	gO = 3
	gP = int32(int64(int32(4)<<(uint(Y)%32)) + int64(int32(24)))
	gQ = int32(uint32(gP) >> (uint(gO) % 32))
	if 288 < uint32((cN-bn+-6224)>>(uint(gO)%32)+gQ) {
		gR = gP
		gS = gN
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8]))) = cN + gQ<<3
	bo = cN
	gU = gN
	goto N
br:
	kv = *(*int32)(unsafe.Add(a, uint32(u+20)))
	kw = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5])))
	if cU == kw {
		goto cM
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5]))) = kx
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
	ho = Fn5804(m, c0, hn)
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
	hw = Fn5804(m, db, hv)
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
	hy = Fn5804(m, aq, hx)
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
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	if 288 < uint32((cP-aQ+-6224)>>3+4) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8]))) = cP + 32
	cQ = cP
c5:
	*(*int64)(unsafe.Add(a, uint32(cQ+4))) = 8589934593
	r = cQ
	goto bi
c4:
	gX = Fn2579(m, 32)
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
	c = Fn5805(m, k, l)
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
	x = Fn5804(m, c, 1)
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
	kG = *(*int32)(unsafe.Add(a, uint32(gL<<(uint(gJ)%32))+uint32(_consts[9])))
	hq = Fn5801(m, D, kG, c5)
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
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	if 288 < uint32((cV-aS+-6224)>>3+4) {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8]))) = cV + 32
	cW = cV
dl:
	*(*int64)(unsafe.Add(a, uint32(cW+4))) = 8589934593
	ap = cW
	goto cN
dk:
	g9 = Fn2579(m, 32)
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
	ky = *(*int32)(unsafe.Add(a, uint32(gH<<(uint(gF)%32))+uint32(_consts[9])))
	hc = Fn5801(m, ap, ky, hb)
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
	hh = Fn5803(m, bq, u)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if hi < 8 {
		goto do
	}
	Fn2582(m, u)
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
	kz = *(*int32)(unsafe.Add(a, _consts[0]))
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
	hd = Fn5803(m, L, kA)
	a = m.M
	if L == 0 {
		goto T
	}
	he = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if he < 8 {
		goto dt
	}
	Fn2582(m, L)
	a = m.M
T:
	if hd == 0 {
		goto t
	}
	bp = hd
	goto ds
dt:
	kB = *(*int32)(unsafe.Add(a, _consts[0]))
	hf = kB + he<<2
	kC = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(L))) = kC
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[4]))) = L
	goto T
do:
	kD = *(*int32)(unsafe.Add(a, _consts[0]))
	hj = kD + hi<<2
	kE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(u))) = kE
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[4]))) = u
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
	kH = *(*int32)(unsafe.Add(a, _consts[0]))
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
	hr = Fn5803(m, N, kI)
	a = m.M
	if N == 0 {
		goto U
	}
	hs = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if hs < 8 {
		goto dx
	}
	Fn2582(m, N)
	a = m.M
U:
	if hr == 0 {
		goto s
	}
	c9 = hr
	goto dw
dx:
	kJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ht = kJ + hs<<2
	kK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(N))) = kK
	*(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[4]))) = N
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
	Fn2582(m, k)
	a = m.M
en:
	if l == 0 {
		goto X
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ip < 8 {
		goto eo
	}
	Fn2582(m, l)
	a = m.M
X:
	ir = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ir < 8 {
		goto ep
	}
	Fn2582(m, j)
	a = m.M
eq:
	it = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if it < 8 {
		goto er
	}
	Fn2582(m, c)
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
	la = *(*int32)(unsafe.Add(a, _consts[0]))
	io = la + in<<2
	lb = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(k))) = lb
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[4]))) = k
	goto en
eo:
	lc = *(*int32)(unsafe.Add(a, _consts[0]))
	iq = lc + ip<<2
	ld = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(l))) = ld
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[4]))) = l
	goto X
ep:
	le = *(*int32)(unsafe.Add(a, _consts[0]))
	is = le + ir<<2
	lf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(j))) = lf
	*(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[4]))) = j
	goto eq
er:
	lg = *(*int32)(unsafe.Add(a, _consts[0]))
	iu = lg + it<<2
	lh = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c))) = lh
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[4]))) = c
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
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	iL = lj + iK<<2
	lk = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(S))) = lk
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[4]))) = S
	goto A
aQ:
	ll = *(*int32)(unsafe.Add(a, _consts[0]))
	iN = ll + iM<<2
	lm = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(P))) = lm
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[4]))) = P
	goto B
aR:
	ln = *(*int32)(unsafe.Add(a, _consts[0]))
	iP = ln + iO<<2
	lo = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(Q))) = lo
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[4]))) = Q
	goto C
aS:
	lp = *(*int32)(unsafe.Add(a, _consts[0]))
	iR = lp + iQ<<2
	lq = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(O))) = lq
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[4]))) = O
	goto D
aT:
	lr = *(*int32)(unsafe.Add(a, _consts[0]))
	iT = lr + iS<<2
	ls = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(R))) = ls
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[4]))) = R
	ac = aA
	ad = aC
	goto e
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var pL, H, p, a1, Y, gQ, gR, dy, pM, pN, gS, gT, gU, pO, dz, F int32
	var pP, dA, aA, aB, dB, Z, dC, bl, L, T, U, V, W, gV, pQ, gW int32
	var gX, pR, gY, gZ, g0, g1, e, dD, X, d, c, b, cz, f, pS, bL int32
	var dE, g2, pT, pU, pV, pW, pX, pY, dF, o, J, aC, pZ, a2, cA, dG int32
	var g3, p0, g4, g5, cB, bm, g6, cC, p1, g7, cD, p2, p3, p4, g8, g9 int32
	var p5, dH, p6, p7, dI, p8, p9, qa, qb, qc, qd, qe, aM, qf, qg, qh int32
	var ha, qi, qj, qk, ql, dJ, qm, dK, qn, cE, qo, dL, qp, cF, dM, qq int32
	var dN, qr, cG, qs, dO, qt, cH, hb, qu, dP, dQ, qv, dR, dS, hc, qw int32
	var dT, dU, qx, dV, dW, hd, qy, cI, he, ai, qz, qA, hf, qB, hg, qC int32
	var qD, hh, qE, qF, hi, qG, qH, qI, hj, qJ, qK, bn, qL, cJ, aj, qM int32
	var qN, hk, qO, hl, qP, qQ, hm, qR, qS, hn, qT, qU, qV, ho, qW, qX int32
	var bo, hp, qY, cK, hq, ak, qZ, q0, hr, q1, hs, q2, q3, ht, q4, q5 int32
	var hu, q6, q7, q8, hv, q9, ra, bp, rb, cL, al, rc, rd, hw, re, hx int32
	var rf, rg, hy, rh, ri, hz, rj, rk, rl, hA, rm, rn, bq, ro, dX, rp int32
	var rq, rr, dY, rs, dZ, hB, ac, hC, hD, N, ap, aN, rt, ru, rv, rw int32
	var rx, ry, rz, rA, rB, hE, rC, rD, rE, hF, rF, rG, hG, aO, rH, hH int32
	var hI, d0, rI, hJ, rJ, d1, cM, rK, rL, hK, hL, hM, rM, rN, hN, rO int32
	var d2, d3, a3, hO, hP, hQ, hR, d4, rP, hS, rQ, d5, cN, rR, rS, hT int32
	var hU, hV, rT, rU, hW, rV, bM, d6, a4, hX, hY, hZ, h0, d7, rW, aa int32
	var h1, h2, O, aq, aP, rX, rY, rZ, r0, r1, r2, r3, r4, r5, h3, r6 int32
	var r7, r8, h4, r9, sa, h5, aQ, sb, d8, cO, sc, sd, h6, h7, h8, se int32
	var sf, ab, h9, ia, P, ar, aR, sg, sh, si, sj, sk, sl, sm, sn, so int32
	var ib, sp, sq, sr, ic, ss, st, id, aS, su, a5, bN, br, r, K, ie int32
	var ig, ih, ii, ad, am, a6, sv, ij, sw, sx, sy, sz, sA, sB, sC, sD int32
	var ik, ae, as, bs, sE, il, sF, sG, sH, sI, sJ, sK, sL, im, af, at int32
	var bt, sM, in, sN, sO, sP, sQ, sR, sS, sT, io, ag, aD, bO, sU, ip int32
	var sV, sW, sX, sY, iq, sZ, s0, ir, is, Q, au, aT, s1, s2, s3, s4 int32
	var s5, s6, s7, s8, s9, it, ta, tb, tc, iu, td, te, iv, aU, tf, d9 int32
	var tg, th, bP, ti, tj, tk, tl, tm, ea, eb, tn, to, iw, ix, iy, iz int32
	var iA, iB, ec, iC, iD, iE, iF, ed, tp, tq, tr, ee, ts, cP, tt, bQ int32
	var iG, av, tu, bR, tv, tw, tx, ty, tz, tA, ef, tB, tC, bS, tD, cQ int32
	var tE, tF, tG, eg, eh, tH, tI, iH, iI, iJ, iK, iL, iM, ei, iN, iO int32
	var iP, iQ, tJ, tK, tL, a7, tM, iR, tN, tO, iS, tP, tQ, ej, ek, bT int32
	var tR, el, tS, an, aE, cR, tT, tU, tV, tW, tX, tY, tZ, em, t0, t1 int32
	var bU, t2, t3, t4, t5, t6, en, eo, t7, t8, iT, iU, iV, iW, iX, iY int32
	var ep, iZ, i0, i1, i2, eq, t9, ua, ub, uc, i3, i4, ud, s, q, S int32
	var i5, z, G, aw, n, i6, er, i7, ue, uf, i8, i9, ja, ug, jb, es int32
	var jc, uh, ui, jd, je, jf, uj, uk, jg, jh, ji, et, jj, ul, um, jk int32
	var jl, jm, un, uo, jn, jo, jp, eu, jq, jr, js, jt, ju, jv, up, ev int32
	var uq, cS, ur, jw, cT, ew, ex, us, jx, ut, jy, cU, jz, jA, jB, ey int32
	var jC, ez, uu, uv, uw, jD, ux, jE, jF, uy, uz, uA, uB, jG, jH, uC int32
	var eA, jI, eB, uD, jJ, jK, eC, uE, uF, jL, bu, jM, eD, jN, eE, uG int32
	var jO, uH, uI, uJ, uK, uL, eF, eG, uM, uN, jP, jQ, jR, jS, jT, jU int32
	var eH, jV, uO, jW, bV, jX, jY, jZ, uP, j0, uQ, uR, bW, uS, uT, uU int32
	var uV, uW, uX, eI, eJ, uY, uZ, j1, j2, j3, j4, j5, j6, eK, j7, u0 int32
	var eL, j8, j9, eM, ka, u1, bX, kb, u2, u3, kc, u4, u5, kd, bY, ke int32
	var kf, u6, kg, kh, eN, u7, u8, u9, ki, va, kj, eO, kk, bv, bZ, vb int32
	var vc, kl, km, eP, vd, ve, vf, vg, kn, vh, ko, vi, vj, eQ, eR, vk int32
	var kp, vl, kq, vm, vn, eS, kr, cV, eT, vo, vp, ks, vq, vr, kt, vs int32
	var vt, ku, vu, vv, eU, kv, cW, eV, vw, vx, vy, vz, vA, vB, vC, vD int32
	var vE, vF, B, C, D, A, kw, vG, kx, ky, kz, kA, kB, b0, a8, aF int32
	var kC, ax, kD, cX, eW, aV, vH, cY, vI, vJ, vK, ah, kE, kF, R, ay int32
	var aW, vL, vM, vN, vO, vP, vQ, vR, vS, vT, kG, vU, vV, vW, kH, vX int32
	var vY, kI, aX, kJ, b1, vZ, kK, kL, v0, kM, eX, kN, kO, eY, kP, kQ int32
	var kR, b2, kS, v1, v2, v3, kT, v4, eZ, kU, v5, v6, kV, e0, v7, e1 int32
	var v8, b3, v9, wa, wb, wc, e2, e3, wd, we, kW, kX, kY, kZ, k0, k1 int32
	var e4, k2, k3, k4, k5, e5, wf, wg, wh, k6, bw, cZ, wi, wj, wk, e6 int32
	var e7, wl, wm, k7, k8, k9, la, lb, lc, e8, wn, ld, wo, c0, le, lf int32
	var lg, lh, e9, li, lj, wp, wq, lk, ll, c1, wr, ws, wt, fa, fb, wu int32
	var wv, lm, ln, lo, lp, lq, lr, fc, ww, ls, wx, c2, lt, wy, lu, wz int32
	var wA, wB, lv, lw, lx, wC, a9, wD, ly, wE, wF, lz, b4, b5, fd, bx int32
	var fe, lA, ff, lB, lC, lD, lE, ba, wG, lF, wH, wI, lG, c3, c4, fg int32
	var by, c5, wJ, wK, lH, lI, lJ, wL, wM, lK, c6, wN, wO, lL, lM, lN int32
	var wP, wQ, lO, lP, lQ, lR, lS, bz, wR, lT, wS, wT, lU, b6, b7, fh int32
	var bA, lV, lW, wU, lX, lY, lZ, wV, l3, l4, l5, l6, bb, wW, l7, wX int32
	var wY, l8, b8, b9, fi, bB, wZ, w0, l9, ma, mb, mc, c7, w1, w2, w3 int32
	var fj, fk, w4, w5, md, me, mf, mg, mh, mi, fl, w6, mj, w7, c8, mk int32
	var ca, ml, fm, w8, mm, bC, mn, fn, c9, da, w9, xa, mo, xb, xc, xd int32
	var fo, fp, fq, db, cb, mp, fr, xe, mq, bc, xf, mr, ms, xg, mt, fs int32
	var mu, mv, xh, ft, fu, dc, mw, mx, my, dd, aY, bD, bE, de, mz, mA int32
	var fv, xi, fw, fx, cc, xj, mB, fy, xk, mC, fz, mD, mE, fA, mF, mG int32
	var mH, xl, xm, xn, mI, xo, xp, fB, aZ, fC, mJ, xq, mK, mL, xr, mM int32
	var fD, mN, mO, xs, fE, fF, df, mP, fG, fH, dg, dh, fI, mQ, xt, xu int32
	var fJ, mR, di, fK, xv, xw, xx, mS, mT, dj, xy, fL, mU, xz, xA, xB int32
	var fM, xC, xD, xE, fN, fO, xF, xG, mV, mW, mX, mY, mZ, m0, fP, m1 int32
	var m2, fQ, m3, m4, xH, dk, m5, xI, cd, m6, xJ, xK, m7, xL, xM, m8 int32
	var m9, fR, xN, fS, ce, xO, xP, xQ, xR, fT, fU, xS, xT, na, nb, nc int32
	var nd, ne, nf, fV, ng, nh, ni, nj, fW, xU, xV, xW, nk, cf, bF, xX int32
	var xY, xZ, x0, fX, fY, x1, x2, nl, nm, nn, no, np, nq, fZ, nr, ns int32
	var nt, nu, cg, nv, x3, nw, x4, nx, ny, bd, x5, ch, nz, nA, x6, x7 int32
	var f0, x8, x9, ya, f1, f2, yb, yc, nB, nC, nD, nE, nF, nG, f3, nH int32
	var nI, f4, nJ, nK, yd, f5, nL, ye, ci, nM, yf, yg, nN, yh, yi, nO int32
	var yj, f6, yk, f7, yl, cj, ym, yn, yo, yp, f8, f9, yq, yr, nP, nQ int32
	var nR, nS, nT, nU, ga, nV, nW, nX, nY, gb, ys, yt, yu, nZ, n0, gc int32
	var yv, yw, yx, yy, gd, ge, yz, yA, n1, n2, n3, n4, n5, n6, gf, n7 int32
	var n8, n9, bG, gg, yB, oa, ob, yC, oc, yD, yE, dl, yF, yG, yH, yI int32
	var yJ, yK, gh, gi, yL, yM, od, oe, of, og, oh, oi, gj, oj, ok, gk int32
	var ol, om, yN, gl, on, yO, ck, oo, yP, yQ, op, yR, yS, cl, be, gm int32
	var cm, bH, gn, gp, gq, yT, oq, yU, or, os, yV, ot, gr, ou, ov, gs int32
	var ow, ox, oy, cn, oz, yW, yX, co, oA, gt, yY, oB, bI, oC, gu, dm int32
	var yZ, y0, oD, y1, y2, y3, y4, gv, y5, y6, y7, gw, gx, y8, y9, oE int32
	var oF, oG, oH, oI, oJ, gy, oK, oL, oM, oN, za, cp, oO, zb, oP, zc int32
	var oQ, zd, ze, cq, zf, cr, zg, aG, zh, a0, zi, bf, zj, zk, zl, zm int32
	var zn, aH, aI, az, dn, cs, bg, aJ, aK, bJ, do, oR, zo, zp, gz, zq int32
	var zr, zs, gA, gB, zt, zu, oS, oT, oU, oV, oW, oX, gC, oY, oZ, o0 int32
	var o1, zv, ct, o2, zw, zx, o3, zy, dp, dq, dr, cu, ds, o4, zz, gD int32
	var o5, zA, dt, o6, cv, bh, ao, bi, gE, du, o7, o8, bK, o9, zB, zC int32
	var pa, gF, gG, zD, pb, zE, gH, zF, zG, zH, gI, gJ, zI, zJ, pc, pd int32
	var pe, pf, pg, ph, gK, pi, pj, pk, pl, zK, cw, pm, zL, zM, pn, zN int32
	var dv, gL, cx, bj, aL, bk, po, dw, pp, zO, zP, gM, zQ, zR, zS, gN int32
	var gO, zT, zU, pq, pr, ps, pt, pu, pv, gP, pw, px, py, pz, zV, cy int32
	var pA, zW, zX, pB, zY, pC, zZ, pD, pE, pF, pG, pH, pI, pJ, pK, z0 int32
	var dx, E, z1, g, h, i, j, k, l, t, u, v, w, x, y, I int32
	var z2, z3, z4, z5, z6, z7 int64
	pL = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = l0 + 112
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = l0 + 108
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 35 < uint32(gQ-a1) {
		dz = a1
		goto F
	}
	gR = a1 + 36
	if gR <= gQ {
		dz = a1
		goto F
	}
	dy = l0 + 104
	pM = *(*int32)(unsafe.Add(a, uint32(dy)))
	pN = base.I32_div_s(gR, int32(4))
	gS = a1 + pN + 1060
	gT = Fn2581(m, pM, gS)
	a = m.M
	if gT != 0 {
		goto a0
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if gU == 0 {
		goto a1
	}
	Fn2582(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
a1:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
i:
	I = -9
e:
	return I
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = dz + 36
	F = l0 + 104
	pP = *(*int32)(unsafe.Add(a, uint32(F)))
	dA = pP + a1
	*(*int64)(unsafe.Add(a, uint32(dA+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(dA+24))) = l2
	aA = l0 + 100
	aB = l0 + 92
	dB = l0 + 96
	Z = l0 + 116
	dC = l0 + 120
	bl = l0 + 124
	L = l1
	T = pL
	U = a1
	V = dA
	W = 0
f:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)))
	pQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if pQ != 14 {
		gY = L
		goto R
	}
	gW = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if gW == 0 {
		goto S
	}
	if uint32(gW) <= uint32(H-gV) {
		goto S
	}
	gZ = L
	g0 = 1
	g1 = 0
a2:
	e = gZ
	dD = g0
	X = T
	d = U
	c = V
	b = gV
	cz = g1
T:
	switch dD {
	case 0:
		goto a3
	default:
	}
	uc = *(*int32)(unsafe.Add(a, uint32(p)))
	i3 = uc + -36
	*(*int32)(unsafe.Add(a, uint32(p))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if i4 == -1 {
		ky = cz
		goto U
	}
	ud = *(*int32)(unsafe.Add(a, uint32(c+28)))
	s = e
	q = i3
	S = i4
	i5 = ud
	z = b
	G = cz
a4:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	n = aw + S
	switch i5 + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	case 4:
		goto a9
	case 5:
		goto ba
	case 6:
		goto bb
	case 7:
		goto bc
	case 8:
		goto bd
	case 9:
		goto be
	case 10:
		goto bf
	case 11:
		goto bg
	case 12:
		goto bh
	case 13:
		goto bi
	case 14:
		goto bj
	case 15:
		goto bk
	default:
		kz = G
	}
bl:
	return kz
a0:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = gS
	*(*int32)(unsafe.Add(a, uint32(dy))) = gT
	pO = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	dz = pO
	goto F
R:
	gZ = gY
	g0 = 0
	g1 = W
	goto a2
S:
	gX = L + 4
	pR = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = gX + pR<<2
	goto R
b:
	e = t
	dD = 0
	X = u
	d = v
	c = w
	b = x
	cz = y
	goto T
a:
	e = g
	dD = 1
	X = h
	d = i
	c = j
	b = k
	cz = l
	goto T
c:
	if E == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + z1<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = a5
	goto b
C:
	E = base.B2i32(dx == 0)
	goto c
V:
	z0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z0 - pG<<2 + -4
	g = pF
	h = pH
	i = pI
	j = pJ
	k = pK
	l = 0
	goto a
W:
	zO = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if po < zO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gL
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = gL
	*(*int32)(unsafe.Add(a, uint32(aL+16))) = bk
	zP = *(*int32)(unsafe.Add(a, uint32(Y)))
	gM = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(zP-gM) < 36 {
		goto bn
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(F)))
	py = zQ
	pz = aL
bo:
	zV = *(*int32)(unsafe.Add(a, uint32(bk)))
	cy = py + gM
	pA = 24
	zW = *(*int32)(unsafe.Add(a, uint32(pz+pA)))
	*(*int32)(unsafe.Add(a, uint32(cy+pA))) = zW
	zX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zX + 36
	*(*int32)(unsafe.Add(a, uint32(cy+28))) = 9
	*(*int32)(unsafe.Add(a, uint32(cy+32))) = bj
	pB = 2
	*(*int32)(unsafe.Add(a, uint32(cy+16))) = bk + zV<<(uint(pB)%32)
	zY = *(*int32)(unsafe.Add(a, uint32(bk)))
	L = bk + zY<<(uint(pB)%32)
	T = cx
	U = gM
	V = cy
	W = pp
	goto f
X:
	o8 = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if gE < o8 {
		goto bp
	}
	bK = o6
	o9 = gE
bq:
	if uint32(H) <= uint32(bK) {
		goto br
	}
	zB = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if zB == zC {
		goto bs
	}
br:
	pa = -1
	gF = o9 + pa
	*(*int32)(unsafe.Add(a, uint32(ao))) = gF
	if o8 <= gF {
		bK = bK + pa
		o9 = gF
		goto bq
	}
bp:
	gG = 0
	zD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zD == gG {
		g = dt
		h = cv
		i = bh
		j = ao
		k = du
		l = gG
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if -1 < pb {
		pF = dt
		pG = pb
		pH = cv
		pI = bh
		pJ = ao
		pK = du
		goto V
	}
	g = dt
	h = cv
	i = bh
	j = ao
	k = du
	l = gG
	goto a
Y:
	o4 = 0
	zz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zz == o4 {
		g = dp
		h = dq
		i = dr
		j = cu
		k = ds
		l = o4
		goto a
	}
	gD = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	if o5 < gD {
		g = dp
		h = dq
		i = dr
		j = cu
		k = ds
		l = gD
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zA - o5<<2 + -4
	g = dp
	h = dq
	i = dr
	j = cu
	k = ds
	l = gD
	goto a
D:
	oR = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if oR == 2147483647 {
		goto bt
	}
	zo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if oR < zo {
		dp = dn
		dq = cs
		dr = bg
		cu = aJ
		ds = bJ
		goto Y
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aJ+20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aJ+16))) = aK
	zp = *(*int32)(unsafe.Add(a, uint32(Y)))
	gz = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(zp-gz) < 36 {
		goto bu
	}
	zq = *(*int32)(unsafe.Add(a, uint32(F)))
	o0 = zq
	o1 = aJ
bv:
	zv = *(*int32)(unsafe.Add(a, uint32(aK)))
	ct = o0 + gz
	o2 = 24
	zw = *(*int32)(unsafe.Add(a, uint32(o1+o2)))
	*(*int32)(unsafe.Add(a, uint32(ct+o2))) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zx + 36
	*(*int32)(unsafe.Add(a, uint32(ct+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(ct+32))) = bg
	o3 = 2
	*(*int32)(unsafe.Add(a, uint32(ct+16))) = aK + zv<<(uint(o3)%32)
	zy = *(*int32)(unsafe.Add(a, uint32(aK)))
	L = aK + zy<<(uint(o3)%32)
	T = cs
	U = gz
	V = ct
	W = do
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	g = aH
	h = f
	i = d
	j = aI
	k = az
	l = 1
	goto a
bw:
	ze = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b+ze) <= uint32(H) {
		goto bx
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
by:
	co = c + 4
	oA = l0 + 124
	gt = *(*int32)(unsafe.Add(a, uint32(oA)))
	if gt == 0 {
		goto bz
	}
	yY = *(*int32)(unsafe.Add(a, uint32(gt+20)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = yY
	bI = gt
bA:
	oC = l0 + 120
	gu = *(*int32)(unsafe.Add(a, uint32(oC)))
	if gu == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(gu+16))) = bI
bB:
	*(*int32)(unsafe.Add(a, uint32(bI+20))) = gu
	*(*int32)(unsafe.Add(a, uint32(bI+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(oC))) = bI
	dm = bI
bC:
	*(*int32)(unsafe.Add(a, uint32(co))) = dm
	if dm == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = -1
	yZ = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(yZ+4))) = o
	y0 = *(*int32)(unsafe.Add(a, uint32(co)))
	oD = l0 + 116
	y1 = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(y0+12))) = y1
	y2 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(y2+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	y3 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(oD))) = y3
	y4 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	gv = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(y4-gv) < 36 {
		goto bD
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	oM = y5
	oN = c
bE:
	za = *(*int32)(unsafe.Add(a, uint32(o)))
	cp = oM + gv
	oO = 24
	zb = *(*int32)(unsafe.Add(a, uint32(oN+oO)))
	*(*int32)(unsafe.Add(a, uint32(cp+oO))) = zb
	oP = l0 + 112
	zc = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = zc + 36
	*(*int32)(unsafe.Add(a, uint32(cp+28))) = 7
	*(*int32)(unsafe.Add(a, uint32(cp+32))) = d
	oQ = 2
	*(*int32)(unsafe.Add(a, uint32(cp+16))) = o + za<<(uint(oQ)%32)
	zd = *(*int32)(unsafe.Add(a, uint32(o)))
	L = o + zd<<(uint(oQ)%32)
	T = f
	U = gv
	V = cp
	W = J
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(bH+20))) = gp
	*(*int32)(unsafe.Add(a, uint32(bH+16))) = cl
	yT = *(*int32)(unsafe.Add(a, uint32(gn+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = yT
	oq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(oq-be) < 36 {
		goto bF
	}
	yU = *(*int32)(unsafe.Add(a, uint32(F)))
	ox = yU
	oy = bH
bG:
	cn = ox + be
	*(*int32)(unsafe.Add(a, uint32(cn+16))) = cl
	oz = 24
	yW = *(*int32)(unsafe.Add(a, uint32(oy+oz)))
	*(*int32)(unsafe.Add(a, uint32(cn+oz))) = yW
	*(*int32)(unsafe.Add(a, uint32(cn+32))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn+28))) = 3
	yX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = yX + 36
	L = cl
	T = gm
	U = be
	V = cn
	W = gq
	goto f
bH:
	nx = c + 4
	ny = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ny
	if ny != 0 {
		goto bI
	}
	return -2
bJ:
	mS = c + 4
	mT = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mT
	if mT != 0 {
		goto bK
	}
	return -2
H:
	mQ = dg + 4
	xt = *(*int32)(unsafe.Add(a, uint32(mQ)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = xu
	fJ = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = fJ + 20
	di = *(*int32)(unsafe.Add(a, uint32(mR)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+16)))
	if fK == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(fK+20))) = di
bM:
	if di == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(di+16))) = fK
bN:
	xv = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = xv
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ
	xw = *(*int32)(unsafe.Add(a, uint32(dh)))
	xx = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = dh + xw<<2 + 4
	u = fG
	v = fH
	w = dg
	x = xx
	y = fI
	goto b
Z:
	mz = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	if my < mz {
		goto aa
	}
	if mz == 2147483647 {
		goto aa
	}
	fG = dd
	fH = bE
	dg = aY
	dh = bD
	fI = de
	goto H
ab:
	xe = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if xe <= fo {
		mx = 0
		my = fo
		dd = fp
		aY = db
		bD = cb
		bE = fq
		de = fr
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(db+20))) = mp
	*(*int32)(unsafe.Add(a, uint32(db+16))) = cb
	mq = *(*int32)(unsafe.Add(a, uint32(Y)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(mq-bc) < 36 {
		goto bO
	}
	xf = *(*int32)(unsafe.Add(a, uint32(F)))
	ft = bc
	fu = xf
ac:
	*(*int32)(unsafe.Add(a, uint32(p))) = ft + 36
	dc = fu + bc
	*(*int32)(unsafe.Add(a, uint32(dc+32))) = fq
	*(*int64)(unsafe.Add(a, uint32(dc+24))) = 60129542144
	mw = cb + 12
	*(*int32)(unsafe.Add(a, uint32(dc+16))) = mw
	L = mw
	T = fp
	U = bc
	V = dc
	W = fr
	goto f
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	ca = c + 4
	ml = l0 + 124
	fm = *(*int32)(unsafe.Add(a, uint32(ml)))
	if fm == 0 {
		goto bQ
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(fm+20)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = w8
	bC = fm
bR:
	mn = l0 + 120
	fn = *(*int32)(unsafe.Add(a, uint32(mn)))
	if fn == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(fn+16))) = bC
bS:
	*(*int32)(unsafe.Add(a, uint32(bC+20))) = fn
	*(*int32)(unsafe.Add(a, uint32(bC+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(mn))) = bC
	c9 = bC
bT:
	*(*int32)(unsafe.Add(a, uint32(ca))) = c9
	if c9 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = -1
	da = 0
	w9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(w9+4))) = da
	xa = *(*int32)(unsafe.Add(a, uint32(ca)))
	mo = l0 + 116
	xb = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(xa+12))) = xb
	xc = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(xc+8))) = da
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	xd = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = xd
	fo = da
	fp = f
	fq = d
	db = c
	cb = o
	mp = b
	fr = J
	goto ab
bU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	mc = l0 + 112
	c7 = *(*int32)(unsafe.Add(a, uint32(mc)))
	w1 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(w1-c7) {
		mj = c7
		goto bV
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	w3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fj = w3 + 36
	if fj <= w2 {
		fl = 0
		goto bW
	}
	fk = l0 + 104
	w4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	w5 = base.I32_div_s(fj, int32(4))
	md = fj + w5 + 1024
	me = Fn2581(m, w4, md)
	a = m.M
	if me != 0 {
		goto bX
	}
	mf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if mf == 0 {
		goto bY
	}
	Fn2582(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
bY:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mg
	mh = mg
	mi = -9
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mh
	fl = mi
bW:
	if fl < 0 {
		I = fl
		goto e
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	mj = w6
bV:
	*(*int32)(unsafe.Add(a, uint32(mc))) = mj + 36
	w7 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	c8 = w7 + c7
	*(*int32)(unsafe.Add(a, uint32(c8+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c8+24))) = 68719476736
	mk = e + 8
	*(*int32)(unsafe.Add(a, uint32(c8+16))) = mk
	L = mk
	T = f
	U = c7
	V = c8
	W = J
	goto f
b0:
	bb = 0
	wW = *(*int32)(unsafe.Add(a, uint32(o)))
	l7 = wW << 1
	wX = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wX <= l7 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	wY = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	l8 = wY + l7<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if b8 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	if b9 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	if uint32(b9) < uint32(b8) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	if uint32(b9) <= uint32(b8) {
		mb = b
		goto b1
	}
	fi = b8
	bB = b
b2:
	if uint32(H) <= uint32(bB) {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = bb
		goto a
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if wZ != w0 {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = bb
		goto a
	}
	l9 = 1
	ma = fi + l9
	if ma != b9 {
		fi = ma
		bB = bB + l9
		goto b2
	}
	mb = b + (b9 - b8)
b1:
	t = e + 8
	u = f
	v = d
	w = c
	x = mb
	y = bb
	goto b
b3:
	bz = 0
	wR = *(*int32)(unsafe.Add(a, uint32(o)))
	lT = wR << 1
	wS = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wS <= lT {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	wT = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lU = wT + lT<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if b6 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(lU+4)))
	if b7 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	if uint32(b7) < uint32(b6) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	if uint32(b7) <= uint32(b6) {
		l6 = b
		goto ad
	}
	fh = b6
	bA = b
b4:
	if uint32(H) <= uint32(bA) {
		g = e
		h = f
		i = d
		j = c
		k = bA
		l = bz
		goto a
	}
	lV = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	lW = lV & 255
	if lV < 0 {
		lX = lW
		goto b5
	}
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[10]))))
	lX = wU
b5:
	lY = int32(*(*int8)(unsafe.Add(a, uint32(fh))))
	lZ = lY & 255
	if lY < 0 {
		l3 = lZ
		goto b6
	}
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+uint32(_consts[10]))))
	l3 = wV
b6:
	if lX == l3 {
		goto b7
	}
	g = e
	h = f
	i = d
	j = c
	k = bA
	l = 0
	goto a
b8:
	ba = 0
	wG = *(*int32)(unsafe.Add(a, uint32(o)))
	lF = wG << 1
	wH = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wH <= lF {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	wI = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lG = wI + lF<<2
	c3 = *(*int32)(unsafe.Add(a, uint32(lG)))
	if c3 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(lG+4)))
	if c4 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	if uint32(c4) < uint32(c3) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	if uint32(c4) <= uint32(c3) {
		lS = b
		goto b9
	}
	fg = c3
	by = b
ca:
	if uint32(H) <= uint32(by) {
		g = e
		h = f
		i = d
		j = c
		k = by
		l = ba
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 1114111 < uint32(c5) {
		lH = 0
		goto cb
	}
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c5)>>6)&67108862)+uint32(_consts[11]))))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(wJ<<8|c5&127<<1)+uint32(_consts[12]))))
	lH = wK
cb:
	lI = lH << 4
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[13])))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(lI)+uint32(_consts[14]))))
	if wL&64 == 0 {
		goto cc
	}
	wM = *(*int32)(unsafe.Add(a, uint32(lJ&65535<<2)+uint32(_consts[15])))
	lK = wM
cd:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if 1114111 < uint32(c6) {
		lL = 0
		goto ce
	}
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c6)>>6)&67108862)+uint32(_consts[11]))))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(wN<<8|c6&127<<1)+uint32(_consts[12]))))
	lL = wO
ce:
	lM = lL << 4
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[13])))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+uint32(_consts[14]))))
	if wP&64 == 0 {
		goto cf
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(lN&65535<<2)+uint32(_consts[15])))
	lO = wQ
cg:
	if lK != lO {
		g = e
		h = f
		i = d
		j = c
		k = by
		l = ba
		goto a
	}
	lP = 1
	lQ = by + lP
	lR = fg + lP
	if lR != c4 {
		fg = lR
		by = lQ
		goto ca
	}
	lS = lQ
b9:
	t = e + 8
	u = f
	v = d
	w = c
	x = lS
	y = ba
	goto b
ch:
	a9 = 0
	wD = *(*int32)(unsafe.Add(a, uint32(o)))
	ly = wD << 1
	wE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wE <= ly {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lz = wF + ly<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if b4 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(lz+4)))
	if b5 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	if uint32(b5) < uint32(b4) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	if uint32(b5) <= uint32(b4) {
		lE = b
		goto ci
	}
	fd = b4
	bx = b
cj:
	if uint32(H) <= uint32(bx) {
		g = e
		h = f
		i = d
		j = c
		k = bx
		l = a9
		goto a
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32(fe+-65) < 26 {
		goto ck
	}
	lA = fe
cl:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if uint32(ff+-65) < 26 {
		goto cm
	}
	lB = ff
cn:
	if lA != lB {
		g = e
		h = f
		i = d
		j = c
		k = bx
		l = a9
		goto a
	}
	lC = 1
	lD = fd + lC
	if lD != b5 {
		fd = lD
		bx = bx + lC
		goto cj
	}
	lE = b + (b5 - b4)
ci:
	t = e + 8
	u = f
	v = d
	w = c
	x = lE
	y = a9
	goto b
co:
	wy = *(*int32)(unsafe.Add(a, uint32(o)))
	lu = wy << 1
	wz = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if lu < wz {
		goto cp
	}
	wA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = o + wA<<2
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
cq:
	wq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(lk) <= uint32(b-wq) {
		goto cr
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
ae:
	wp = *(*int32)(unsafe.Add(a, uint32(e9)))
	t = e9 + wp<<2
	u = lf
	v = lg
	w = lh
	x = li
	y = lj
	goto b
cs:
	v6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b-v6) < uint32(kV) {
		lf = f
		lg = d
		lh = c
		e9 = o
		li = b
		lj = J
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - kV
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e0
	v7 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v7
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	v8 = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if v8 == 0 {
		bw = e1
		cZ = c
		goto af
	}
	if e0 < 0 {
		bw = e1
		cZ = c
		goto af
	}
	b3 = e0<<2 + 4
	v9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(v9-e1) < uint32(b3) {
		goto ct
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	k4 = wa
	k5 = c
cu:
	e5 = l0 + 112
	if b3 == 0 {
		goto cv
	}
	wf = *(*int32)(unsafe.Add(a, uint32(e5)))
	wg = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, k4+wf, wg, b3)
cv:
	wh = *(*int32)(unsafe.Add(a, uint32(e5)))
	k6 = wh + b3
	*(*int32)(unsafe.Add(a, uint32(e5))) = k6
	bw = k6
	cZ = k5
af:
	*(*int32)(unsafe.Add(a, uint32(cZ+20))) = b
	*(*int32)(unsafe.Add(a, uint32(cZ+16))) = o
	wi = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(wi-bw) {
		ld = bw
		goto cw
	}
	wj = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wk = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	e6 = wk + 36
	if e6 <= wj {
		e8 = 0
		goto cx
	}
	e7 = l0 + 104
	wl = *(*int32)(unsafe.Add(a, uint32(e7)))
	wm = base.I32_div_s(e6, int32(4))
	k7 = e6 + wm + 1024
	k8 = Fn2581(m, wl, k7)
	a = m.M
	if k8 != 0 {
		goto cy
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if k9 == 0 {
		goto cz
	}
	Fn2582(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
cz:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = la
	lb = la
	lc = -9
cA:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = lb
	e8 = lc
cx:
	if e8 < 0 {
		I = e8
		goto e
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ld = wn
cw:
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = ld + 36
	wo = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	c0 = wo + bw
	*(*int32)(unsafe.Add(a, uint32(c0+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c0+24))) = 55834574848
	le = e + 12
	*(*int32)(unsafe.Add(a, uint32(c0+16))) = le
	L = le
	T = f
	U = bw
	V = c0
	W = J
	goto f
ag:
	cX = kA
	eW = kB
	aV = kC
ah:
	switch eW {
	case 0:
		goto cB
	default:
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	eW = 0
	aV = aV + v3<<2
	goto ah
a3:
	f = X + 1
	if f&4095 != 0 {
		goto cC
	}
	pS = 0
	bL = *(*int32)(unsafe.Add(a, _consts[16]))
	dE = bL + 12
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if g2&16 == pS {
		goto cD
	}
	pT = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = pT & -17
	Fn4587(m, bL)
	a = m.M
cD:
	if g2&8 == 0 {
		goto ai
	}
	pU = Fn4669(m, bL)
	a = m.M
	if 0 <= pU {
		goto ai
	}
	dF = -1
aj:
	if dF != 0 {
		return -10
	}
cC:
	o = e + 4
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	switch J {
	case 0:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = J
		goto a
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	case 4:
		goto cq
	case 5:
		goto cs
	case 6:
		goto cH
	case 7:
		goto cI
	case 8:
		goto cJ
	default:
		I = -1
		goto e
	case 11:
		goto b0
	case 12:
		goto co
	case 13:
		goto cK
	case 14, 15:
		goto cL
	case 16:
		goto cM
	case 17:
		goto cN
	case 18:
		goto bH
	case 19:
		goto bJ
	case 20:
		goto cO
	case 23:
		goto by
	case 24:
		goto cP
	case 26:
		goto cQ
	case 27:
		goto bU
	case 28:
		goto bP
	case 29:
		goto bw
	case 30:
		goto b3
	case 31:
		goto cR
	case 32:
		goto cS
	case 33:
		goto cT
	case 34:
		goto ch
	case 35:
		goto cU
	case 36:
		goto cV
	case 37:
		goto cW
	case 38:
		goto b8
	case 39:
		goto cX
	case 40:
		goto cY
	case 41:
		goto cZ
	}
ai:
	pV = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	pW = Fn5362(m)
	a = m.M
	if pW == 0 {
		goto ak
	}
	pX = Fn5336(m)
	a = m.M
	if pV != pX {
		goto ak
	}
	pY = Fn7546(m, bL)
	a = m.M
	if !(0 <= pY) {
		dF = -1
		goto aj
	}
ak:
	dF = 0
	goto aj
cQ:
	ej = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ej <= H-b {
		goto c0
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cP:
	ts = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ts <= H-b {
		goto c1
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cI:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d9
	tg = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = tg
	th = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if th == 0 {
		ee = c
		goto al
	}
	if d9 < 0 {
		ee = c
		goto al
	}
	bP = d9<<2 + 4
	ti = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(ti-tj) < uint32(bP) {
		goto c2
	}
	tk = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	iE = c
	iF = tk
c3:
	ed = l0 + 112
	if bP == 0 {
		goto c4
	}
	tp = *(*int32)(unsafe.Add(a, uint32(ed)))
	tq = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, iF+tp, tq, bP)
c4:
	tr = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = tr + bP
	ee = iE
al:
	kA = e
	kB = 0
	b0 = f
	a8 = d
	aF = ee
	kC = o
	ax = b
	kD = J
	goto ag
cL:
	tf = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + tf<<2
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
cU:
	a5 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	}
	bN = e + 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(br+-65) < 26 {
		goto c5
	}
	r = br
c6:
	if uint32(br+-97) < 26 {
		goto c7
	}
	K = br
c8:
	if r == K {
		goto c9
	}
	ie = int32(1) << (uint(K) % 32)
	ig = int32(uint32(K) >> 5)
	if 255 < uint32(r) {
		goto da
	}
	ih = int32(1) << (uint(r) % 32)
	ii = int32(uint32(r) >> 5)
	if uint32(K) < 256 {
		goto db
	}
	ae = bN
	as = 1
t:
	bs = ae + 4
	sE = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch sE {
	case 0:
		dx = as
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto dc
	case 9:
		goto dd
	case 16:
		goto de
	case 21:
		goto df
	case 22:
		goto dg
	}
cX:
	d8 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d8
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(cO) {
		h6 = 0
		goto dh
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cO)>>6)&67108862)+uint32(_consts[11]))))
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(sc<<8|cO&127<<1)+uint32(_consts[12]))))
	h6 = sd
dh:
	h7 = h6 << 4
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[13])))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[14]))))
	if se&64 == 0 {
		goto di
	}
	sf = *(*int32)(unsafe.Add(a, uint32(h8&65535<<2)+uint32(_consts[15])))
	ab = sf
dj:
	h9 = 1
	ia = h9 << (uint(ab) % 32)
	P = e + 8
	ar = h9
j:
	aR = P + 4
	sg = *(*int32)(unsafe.Add(a, uint32(P)))
	switch sg {
	case 0:
		goto dk
	default:
		id = 0
	case 8:
		goto dl
	case 9:
		goto dm
	case 10:
		goto dn
	case 16:
		goto do
	case 21:
		goto dp
	case 22:
		goto dq
	case 42:
		goto dr
	}
ds:
	aS = id
k:
	if aS == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d8
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + su<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = d8
	goto b
cR:
	if uint32(b) < uint32(H) {
		goto dt
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cW:
	bM = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d6 == a4 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	if uint32(a4+-65) < 26 {
		goto du
	}
	hX = a4
dv:
	if hX == d6 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	if uint32(a4+-97) < 26 {
		goto dw
	}
	hY = a4
dx:
	if hY == d6 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = bM
	goto b
cZ:
	d5 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d5
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(cN) {
		hT = 0
		goto dy
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cN)>>6)&67108862)+uint32(_consts[11]))))
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<8|cN&127<<1)+uint32(_consts[12]))))
	hT = rS
dy:
	hU = hT << 4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[13])))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[14]))))
	if rT&64 == 0 {
		goto dz
	}
	rU = *(*int32)(unsafe.Add(a, uint32(hV&65535<<2)+uint32(_consts[15])))
	hW = rU
dA:
	rV = *(*int32)(unsafe.Add(a, uint32(o)))
	if hW == rV {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d5
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d5
	goto b
cT:
	if uint32(b) < uint32(H) {
		goto dB
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cV:
	d2 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d2
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d3 == a3 {
		goto am
	}
	if uint32(a3+-65) < 26 {
		goto dC
	}
	hO = a3
dD:
	if hO == d3 {
		goto am
	}
	if uint32(a3+-97) < 26 {
		goto dE
	}
	hP = a3
dF:
	if hP != d3 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d2
		goto a
	}
am:
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d2
	goto b
cY:
	d1 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d1
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(cM) {
		hK = 0
		goto dG
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cM)>>6)&67108862)+uint32(_consts[11]))))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(rK<<8|cM&127<<1)+uint32(_consts[12]))))
	hK = rL
dG:
	hL = hK << 4
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[13])))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[14]))))
	if rM&64 == 0 {
		goto dH
	}
	rN = *(*int32)(unsafe.Add(a, uint32(hM&65535<<2)+uint32(_consts[15])))
	hN = rN
dI:
	rO = *(*int32)(unsafe.Add(a, uint32(o)))
	if hN != rO {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d1
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d1
	goto b
cS:
	if uint32(b) < uint32(H) {
		goto dJ
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cK:
	dZ = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dZ
		goto a
	}
	hB = 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hC = 1
	hD = hC << (uint(ac) % 32)
	N = e + hB
	ap = hC
l:
	aN = N + 4
	rt = *(*int32)(unsafe.Add(a, uint32(N)))
	switch rt {
	case 0:
		goto dK
	default:
		hG = 0
	case 8:
		goto dL
	case 9:
		goto dM
	case 10:
		goto dN
	case 16:
		goto dO
	case 21:
		goto dP
	case 22:
		goto dQ
	case 42:
		goto dR
	}
dS:
	aO = hG
m:
	if aO == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dZ
		goto a
	}
	rH = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + rH<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = dZ
	goto b
cG:
	if uint32(b) < uint32(H) {
		goto dT
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cF:
	dY = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dY
		goto a
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if rs == 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dY
		goto a
	}
	t = o
	u = f
	v = d
	w = c
	x = b + 1
	y = dY
	goto b
cJ:
	dX = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dX
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(o)))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	rr = Fn8308(m, rp, rq)
	a = m.M
	if rr == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dX
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = dX
	goto b
cH:
	aM = 0
	qf = *(*int32)(unsafe.Add(a, uint32(o)))
	switch qf {
	case 0, 2:
		goto dU
	case 1:
		goto dV
	case 3:
		goto dW
	case 4:
		goto dX
	case 5:
		goto dY
	case 6:
		goto dZ
	case 7:
		goto d0
	case 8:
		goto d1
	case 9:
		goto d2
	case 10:
		goto d3
	case 11:
		goto d4
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aM
		goto a
	}
cE:
	qa = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if qa == 0 {
		aH = e
		aI = c
		az = b
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if qb == 0 {
		goto an
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == qc {
		goto an
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cO:
	dI = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dI
		goto a
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(o)))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p8 == p9 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dI
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = dI
	goto b
cM:
	dH = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dH
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(o)))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p6 != p7 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dH
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = dH
	goto b
cN:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC&1 == 0 {
		goto d5
	}
	pZ = base.I32_div_s(aC, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = pZ + 1
d5:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aC <= a2 {
		goto d6
	}
	if aC <= a2+1 {
		goto ao
	}
	cA = (aC + (a2 ^ -1)) & 3
	if cA == 0 {
		goto d7
	}
	dG = a2<<2 + 4
	g3 = cA
d8:
	p0 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(p0+dG))) = 0
	g4 = g3 + -1
	if g4 != 0 {
		dG = dG + 4
		g3 = g4
		goto d8
	}
d7:
	if uint32(aC-a2+-2) < 3 {
		goto ao
	}
	g5 = 2
	cB = cA << (uint(g5) % 32)
	bm = a2 << (uint(g5) % 32)
	g6 = a2 + cA - aC + 1
d9:
	cC = l0 + 100
	p1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g7 = 4
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(p1+cB+bm+g7))) = cD
	p2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(p2+cB+bm+8))) = cD
	p3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(p3+cB+bm+12))) = cD
	p4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g8 = 16
	*(*int32)(unsafe.Add(a, uint32(p4+cB+bm+g8))) = cD
	g9 = g6 + g7
	if g9 != 0 {
		bm = bm + g8
		g6 = g9
		goto d9
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = aC
d6:
	p5 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(p5+aC<<2))) = b
	t = e + 8
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
an:
	qd = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if qd == 0 {
		aH = e
		aI = c
		az = b
		goto h
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != qe {
		aH = e
		aI = c
		az = b
		goto h
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
g:
	t = e + 8
	u = f
	v = d
	w = c
	x = b
	y = aM
	goto b
dU:
	ro = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != ro {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aM
		goto a
	}
	goto g
d4:
	hp = 0
	qY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qY) {
		bp = hp
		goto u
	}
	cK = 1
	hq = b + -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if 1114111 < uint32(ak) {
		hr = 0
		goto ea
	}
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[11]))))
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(qZ<<8|ak&127<<1)+uint32(_consts[12]))))
	hr = q0
ea:
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(hr<<4)+uint32(_consts[17]))))
	if q1&1 != 0 {
		bp = cK
		goto u
	}
	if 1114111 < uint32(ak) {
		goto eb
	}
	hs = 1
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[11]))))
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(q2<<8|ak&127<<(uint(hs)%32))+uint32(_consts[12]))))
	if 65525 < uint32((q3+-16)&65535) {
		ht = hs
		goto ec
	}
eb:
	ht = 0
ec:
	if ht != 0 {
		bp = cK
		goto u
	}
	if 1114111 < uint32(ak) {
		hu = 0
		goto ed
	}
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[11]))))
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(q4<<8|ak&127<<1)+uint32(_consts[12]))))
	hu = q5
ed:
	q6 = int32(*(*uint16)(unsafe.Add(a, uint32(hu<<4)+uint32(_consts[17]))))
	if int32(uint32(q6)>>2)&1 != 0 {
		bp = cK
		goto u
	}
	if 1114111 < uint32(ak) {
		hv = 0
		goto ee
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[11]))))
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(q7<<8|ak&127<<1)+uint32(_consts[12]))))
	hv = q8
ee:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(hv<<4)+uint32(_consts[17]))))
	if int32(uint32(q9)>>11)&1 != 0 {
		bp = cK
		goto u
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	bp = base.B2i32(ra == 95)
u:
	rb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rb) <= uint32(b) {
		bq = hp
		goto v
	}
	cL = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(al) {
		hw = 0
		goto ef
	}
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[11]))))
	rd = int32(*(*uint16)(unsafe.Add(a, uint32(rc<<8|al&127<<1)+uint32(_consts[12]))))
	hw = rd
ef:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(hw<<4)+uint32(_consts[17]))))
	if re&1 != 0 {
		bq = cL
		goto v
	}
	if 1114111 < uint32(al) {
		goto eg
	}
	hx = 1
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[11]))))
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(rf<<8|al&127<<(uint(hx)%32))+uint32(_consts[12]))))
	if 65525 < uint32((rg+-16)&65535) {
		hy = hx
		goto eh
	}
eg:
	hy = 0
eh:
	if hy != 0 {
		bq = cL
		goto v
	}
	if 1114111 < uint32(al) {
		hz = 0
		goto ei
	}
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[11]))))
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(rh<<8|al&127<<1)+uint32(_consts[12]))))
	hz = ri
ei:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(hz<<4)+uint32(_consts[17]))))
	if int32(uint32(rj)>>2)&1 != 0 {
		bq = cL
		goto v
	}
	if 1114111 < uint32(al) {
		hA = 0
		goto ej
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[11]))))
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(rk<<8|al&127<<1)+uint32(_consts[12]))))
	hA = rl
ej:
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(hA<<4)+uint32(_consts[17]))))
	if int32(uint32(rm)>>11)&1 != 0 {
		bq = cL
		goto v
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bq = base.B2i32(rn == 95)
v:
	if bq == bp {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d3:
	hd = 0
	qy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qy) {
		bn = hd
		goto w
	}
	cI = 1
	he = b + -1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if 1114111 < uint32(ai) {
		hf = 0
		goto ek
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[11]))))
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(qz<<8|ai&127<<1)+uint32(_consts[12]))))
	hf = qA
ek:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(hf<<4)+uint32(_consts[17]))))
	if qB&1 != 0 {
		bn = cI
		goto w
	}
	if 1114111 < uint32(ai) {
		goto el
	}
	hg = 1
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[11]))))
	qD = int32(*(*uint16)(unsafe.Add(a, uint32(qC<<8|ai&127<<(uint(hg)%32))+uint32(_consts[12]))))
	if 65525 < uint32((qD+-16)&65535) {
		hh = hg
		goto em
	}
el:
	hh = 0
em:
	if hh != 0 {
		bn = cI
		goto w
	}
	if 1114111 < uint32(ai) {
		hi = 0
		goto en
	}
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[11]))))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(qE<<8|ai&127<<1)+uint32(_consts[12]))))
	hi = qF
en:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(hi<<4)+uint32(_consts[17]))))
	if int32(uint32(qG)>>2)&1 != 0 {
		bn = cI
		goto w
	}
	if 1114111 < uint32(ai) {
		hj = 0
		goto eo
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[11]))))
	qI = int32(*(*uint16)(unsafe.Add(a, uint32(qH<<8|ai&127<<1)+uint32(_consts[12]))))
	hj = qI
eo:
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(hj<<4)+uint32(_consts[17]))))
	if int32(uint32(qJ)>>11)&1 != 0 {
		bn = cI
		goto w
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	bn = base.B2i32(qK == 95)
w:
	qL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qL) <= uint32(b) {
		bo = hd
		goto x
	}
	cJ = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(aj) {
		hk = 0
		goto ep
	}
	qM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[11]))))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM<<8|aj&127<<1)+uint32(_consts[12]))))
	hk = qN
ep:
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(hk<<4)+uint32(_consts[17]))))
	if qO&1 != 0 {
		bo = cJ
		goto x
	}
	if 1114111 < uint32(aj) {
		goto eq
	}
	hl = 1
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[11]))))
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(qP<<8|aj&127<<(uint(hl)%32))+uint32(_consts[12]))))
	if 65525 < uint32((qQ+-16)&65535) {
		hm = hl
		goto er
	}
eq:
	hm = 0
er:
	if hm != 0 {
		bo = cJ
		goto x
	}
	if 1114111 < uint32(aj) {
		hn = 0
		goto es
	}
	qR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[11]))))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR<<8|aj&127<<1)+uint32(_consts[12]))))
	hn = qS
es:
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(hn<<4)+uint32(_consts[17]))))
	if int32(uint32(qT)>>2)&1 != 0 {
		bo = cJ
		goto x
	}
	if 1114111 < uint32(aj) {
		ho = 0
		goto et
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[11]))))
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(qU<<8|aj&127<<1)+uint32(_consts[12]))))
	ho = qV
et:
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(ho<<4)+uint32(_consts[17]))))
	if int32(uint32(qW)>>11)&1 != 0 {
		bo = cJ
		goto x
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bo = base.B2i32(qX == 95)
x:
	if bo != bn {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d2:
	hc = 0
	qw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qw) {
		dU = hc
		goto ap
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if base.B2i32(uint32(dT+-48) < 10)|base.B2i32(uint32(dT|32+-97) < 26) != 0 {
		dU = 1
		goto ap
	}
	dU = base.B2i32(dT == 95)
ap:
	qx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qx) <= uint32(b) {
		dW = hc
		goto aq
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(uint32(dV+-48) < 10)|base.B2i32(uint32(dV|32+-97) < 26) != 0 {
		dW = 1
		goto aq
	}
	dW = base.B2i32(dV == 95)
aq:
	if dW == dU {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d1:
	hb = 0
	qu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qu) {
		dQ = hb
		goto ar
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if base.B2i32(uint32(dP+-48) < 10)|base.B2i32(uint32(dP|32+-97) < 26) != 0 {
		dQ = 1
		goto ar
	}
	dQ = base.B2i32(dP == 95)
ar:
	qv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qv) <= uint32(b) {
		dS = hb
		goto as
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(uint32(dR+-48) < 10)|base.B2i32(uint32(dR|32+-97) < 26) != 0 {
		dS = 1
		goto as
	}
	dS = base.B2i32(dR == 95)
as:
	if dS != dQ {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
dX:
	dM = 0
	qq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qq) {
		cG = dM
		goto I
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if 122 < uint32(dN) {
		cG = 0
		goto I
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[18]))))
	if qr&7 != 0 {
		cG = 1
		goto I
	}
	cG = base.B2i32(dN == 95)
I:
	qs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qs) <= uint32(b) {
		cH = dM
		goto J
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(dO) {
		cH = dM
		goto J
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(dO<<2)+uint32(_consts[18]))))
	if qt&7 != 0 {
		cH = 1
		goto J
	}
	cH = base.B2i32(dO == 95)
J:
	if cH == cG {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
dW:
	dJ = 0
	qm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qm) {
		cE = dJ
		goto K
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if 122 < uint32(dK) {
		cE = 0
		goto K
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(dK<<2)+uint32(_consts[18]))))
	if qn&7 != 0 {
		cE = 1
		goto K
	}
	cE = base.B2i32(dK == 95)
K:
	qo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qo) <= uint32(b) {
		cF = dJ
		goto L
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(dL) {
		cF = dJ
		goto L
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(dL<<2)+uint32(_consts[18]))))
	if qp&7 != 0 {
		cF = 1
		goto L
	}
	cF = base.B2i32(dL == 95)
L:
	if cF != cE {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d0:
	ql = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == ql {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dZ:
	qj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == qj {
		goto g
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qk == 10 {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dY:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ha-b != 1 {
		goto eu
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qi == 10 {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dV:
	qg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == qg {
		goto g
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if qh == 10 {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
eu:
	if b == ha {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dT:
	t = o
	u = f
	v = d
	w = c
	x = b + 1
	y = J
	goto b
dK:
	hG = base.B2i32(ap == 0)
	goto dS
dN:
	rE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 65535 < uint32(ac) {
		goto at
	}
	hF = 8
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(ac)>>(uint(hB)%32))+hF))))
	rG = *(*int32)(unsafe.Add(a, uint32(N+int32(uint32(rF<<(uint(hF)%32)|ac&224)>>3)+264)))
	if rG&hD == 0 {
		goto at
	}
	aO = ap
	goto m
dP:
	N = aN
	ap = ap ^ 1
	goto l
dR:
	rA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ac) < uint32(rA) {
		goto au
	}
	rB = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if uint32(rB) < uint32(ac) {
		goto au
	}
	aO = ap
	goto m
dQ:
	ry = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ac) < uint32(ry) {
		goto av
	}
	rz = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if uint32(rz) < uint32(ac) {
		goto av
	}
	aO = ap
	goto m
dM:
	if 255 < uint32(ac) {
		goto aw
	}
	rx = *(*int32)(unsafe.Add(a, uint32(aN+int32(uint32(ac)>>5)<<2)))
	if rx&hD == 0 {
		goto aw
	}
	aO = ap
	goto m
dL:
	rv = *(*int32)(unsafe.Add(a, uint32(aN)))
	rw = Fn8308(m, rv, ac)
	a = m.M
	if rw == 0 {
		goto ev
	}
	aO = ap
	goto m
dO:
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ac == ru {
		aO = ap
		goto m
	}
	N = N + 8
	goto l
ev:
	N = N + 8
	goto l
aw:
	N = N + 36
	goto l
av:
	N = N + 12
	goto l
au:
	hE = Fn3281(m, ac)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(hE) < uint32(rC) {
		goto ew
	}
	rD = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if !(uint32(rD) < uint32(hE)) {
		aO = ap
		goto m
	}
ew:
	N = N + 12
	goto l
at:
	N = N + rE<<5 + 264
	goto l
dJ:
	hH = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	hI = hH & 255
	d0 = 0
	if hH < d0 {
		hJ = hI
		goto ex
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[10]))))
	hJ = rI
ex:
	rJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if hJ != rJ {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d0
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d0
	goto b
dH:
	hN = hM + cM
	goto dI
dC:
	hO = a3 | 32
	goto dD
dE:
	hP = a3 & 95
	goto dF
dB:
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	hR = hQ & 255
	d4 = 0
	if hQ < d4 {
		hS = hR
		goto ey
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+uint32(_consts[10]))))
	hS = rP
ey:
	rQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if hS == rQ {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d4
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d4
	goto b
dz:
	hW = hV + cN
	goto dA
du:
	hX = a4 | 32
	goto dv
dw:
	hY = a4 & 95
	goto dx
dt:
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h0 = hZ & 255
	d7 = 0
	if hZ < d7 {
		aa = h0
		goto ez
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+uint32(_consts[10]))))
	aa = rW
ez:
	h1 = 1
	h2 = h1 << (uint(aa) % 32)
	O = e + 8
	aq = h1
n:
	aP = O + 4
	rX = *(*int32)(unsafe.Add(a, uint32(O)))
	switch rX {
	case 0:
		goto eA
	default:
		h5 = 0
	case 8:
		goto eB
	case 9:
		goto eC
	case 10:
		goto eD
	case 16:
		goto eE
	case 21:
		goto eF
	case 22:
		goto eG
	case 42:
		goto eH
	}
eI:
	aQ = h5
o:
	if aQ == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d7
		goto a
	}
	sb = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + sb<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = d7
	goto b
eA:
	h5 = base.B2i32(aq == 0)
	goto eI
eD:
	r8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 65535 < uint32(aa) {
		goto ax
	}
	h4 = 8
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(aa)>>8)+h4))))
	sa = *(*int32)(unsafe.Add(a, uint32(O+int32(uint32(r9<<(uint(h4)%32)|aa&224)>>3)+264)))
	if sa&h2 == 0 {
		goto ax
	}
	aQ = aq
	goto o
eF:
	O = aP
	aq = aq ^ 1
	goto n
eH:
	r4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aa) < uint32(r4) {
		goto ay
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if uint32(r5) < uint32(aa) {
		goto ay
	}
	aQ = aq
	goto o
eG:
	r2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aa) < uint32(r2) {
		goto az
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if uint32(r3) < uint32(aa) {
		goto az
	}
	aQ = aq
	goto o
eC:
	if 255 < uint32(aa) {
		goto aA
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(aP+int32(uint32(aa)>>5)<<2)))
	if r1&h2 == 0 {
		goto aA
	}
	aQ = aq
	goto o
eB:
	rZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	r0 = Fn8308(m, rZ, aa)
	a = m.M
	if r0 == 0 {
		goto eJ
	}
	aQ = aq
	goto o
eE:
	rY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aa == rY {
		aQ = aq
		goto o
	}
	O = O + 8
	goto n
eJ:
	O = O + 8
	goto n
aA:
	O = O + 36
	goto n
az:
	O = O + 12
	goto n
ay:
	h3 = Fn3281(m, aa)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(h3) < uint32(r6) {
		goto eK
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if !(uint32(r7) < uint32(h3)) {
		aQ = aq
		goto o
	}
eK:
	O = O + 12
	goto n
ax:
	O = O + r8<<5 + 264
	goto n
di:
	ab = h8 + cO
	goto dj
dk:
	id = base.B2i32(ar == 0)
	goto ds
dn:
	sr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 65535 < uint32(ab) {
		goto aB
	}
	ic = 8
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(ab)>>8)+ic))))
	st = *(*int32)(unsafe.Add(a, uint32(P+int32(uint32(ss<<(uint(ic)%32)|ab&224)>>3)+264)))
	if st&ia == 0 {
		goto aB
	}
	aS = ar
	goto k
dp:
	P = aR
	ar = ar ^ 1
	goto j
dr:
	sn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ab) < uint32(sn) {
		goto aC
	}
	so = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if uint32(so) < uint32(ab) {
		goto aC
	}
	aS = ar
	goto k
dq:
	sl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ab) < uint32(sl) {
		goto aD
	}
	sm = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if uint32(sm) < uint32(ab) {
		goto aD
	}
	aS = ar
	goto k
dm:
	if 255 < uint32(ab) {
		goto aE
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aR+int32(uint32(ab)>>5)<<2)))
	if sk&ia == 0 {
		goto aE
	}
	aS = ar
	goto k
dl:
	si = *(*int32)(unsafe.Add(a, uint32(aR)))
	sj = Fn8308(m, si, ab)
	a = m.M
	if sj == 0 {
		goto eL
	}
	aS = ar
	goto k
do:
	sh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ab == sh {
		aS = ar
		goto k
	}
	P = P + 8
	goto j
eL:
	P = P + 8
	goto j
aE:
	P = P + 36
	goto j
aD:
	P = P + 12
	goto j
aC:
	ib = Fn3281(m, ab)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ib) < uint32(sp) {
		goto eM
	}
	sq = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if !(uint32(sq) < uint32(ib)) {
		aS = ar
		goto k
	}
eM:
	P = P + 12
	goto j
aB:
	P = P + sr<<5 + 264
	goto j
c9:
	ir = 1
	is = ir << (uint(r) % 32)
	Q = bN
	au = ir
p:
	aT = Q + 4
	s1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch s1 {
	case 0:
		goto eN
	default:
		iv = 0
	case 8:
		goto eO
	case 9:
		goto eP
	case 10:
		goto eQ
	case 16:
		goto eR
	case 21:
		goto eS
	case 22:
		goto eT
	case 42:
		goto eU
	}
eV:
	aU = iv
q:
	E = aU
	goto c
c5:
	r = br | 32
	goto c6
c7:
	K = br & 95
	goto c8
da:
	if uint32(K) < 256 {
		goto eW
	}
	ag = bN
	aD = 1
y:
	bO = ag + 4
	sU = *(*int32)(unsafe.Add(a, uint32(ag)))
	switch sU {
	case 0:
		dx = aD
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto eX
	case 9:
		goto eY
	case 16:
		goto eZ
	case 21:
		goto e0
	case 22:
		goto e1
	}
db:
	ad = bN
	am = 1
z:
	a6 = ad + 4
	sv = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch sv {
	case 0:
		dx = am
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto e2
	case 9:
		goto e3
	case 16:
	case 21:
		goto e4
	case 22:
		goto e5
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a6)))
	if r == ik {
		E = am
		goto c
	}
	if K == ik {
		E = am
		goto c
	}
	ad = ad + 8
	goto z
e2:
	sA = *(*int32)(unsafe.Add(a, uint32(a6)))
	sB = Fn8308(m, sA, r)
	a = m.M
	if sB != 0 {
		E = am
		goto c
	}
	sC = *(*int32)(unsafe.Add(a, uint32(a6)))
	sD = Fn8308(m, sC, K)
	a = m.M
	if sD != 0 {
		E = am
		goto c
	}
	ad = ad + 8
	goto z
e3:
	sy = *(*int32)(unsafe.Add(a, uint32(a6+ii<<2)))
	if sy&ih != 0 {
		E = am
		goto c
	}
	sz = *(*int32)(unsafe.Add(a, uint32(a6+ig<<2)))
	if sz&ie != 0 {
		E = am
		goto c
	}
	ad = ad + 36
	goto z
e5:
	ij = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(r) < uint32(ij) {
		goto e6
	}
	sw = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if uint32(r) <= uint32(sw) {
		E = am
		goto c
	}
e6:
	if uint32(K) < uint32(ij) {
		goto e7
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if uint32(K) <= uint32(sx) {
		E = am
		goto c
	}
e7:
	ad = ad + 12
	goto z
e4:
	ad = a6
	am = am ^ 1
	goto z
de:
	im = *(*int32)(unsafe.Add(a, uint32(bs)))
	if r == im {
		E = as
		goto c
	}
	if K == im {
		E = as
		goto c
	}
	ae = ae + 8
	goto t
dc:
	sI = *(*int32)(unsafe.Add(a, uint32(bs)))
	sJ = Fn8308(m, sI, r)
	a = m.M
	if sJ != 0 {
		E = as
		goto c
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bs)))
	sL = Fn8308(m, sK, K)
	a = m.M
	if sL != 0 {
		E = as
		goto c
	}
	ae = ae + 8
	goto t
dd:
	sH = *(*int32)(unsafe.Add(a, uint32(bs+ii<<2)))
	if sH&ih != 0 {
		E = as
		goto c
	}
	ae = ae + 36
	goto t
dg:
	il = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(r) < uint32(il) {
		goto e8
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(r) <= uint32(sF) {
		E = as
		goto c
	}
e8:
	if uint32(K) < uint32(il) {
		goto e9
	}
	sG = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(K) <= uint32(sG) {
		E = as
		goto c
	}
e9:
	ae = ae + 12
	goto t
df:
	ae = bs
	as = as ^ 1
	goto t
eW:
	af = bN
	at = 1
A:
	bt = af + 4
	sM = *(*int32)(unsafe.Add(a, uint32(af)))
	switch sM {
	case 0:
		dx = at
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto fa
	case 9:
		goto fb
	case 16:
	case 21:
		goto fc
	case 22:
		goto fd
	}
	io = *(*int32)(unsafe.Add(a, uint32(bt)))
	if r == io {
		E = at
		goto c
	}
	if K == io {
		E = at
		goto c
	}
	af = af + 8
	goto A
fa:
	sQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	sR = Fn8308(m, sQ, r)
	a = m.M
	if sR != 0 {
		E = at
		goto c
	}
	sS = *(*int32)(unsafe.Add(a, uint32(bt)))
	sT = Fn8308(m, sS, K)
	a = m.M
	if sT != 0 {
		E = at
		goto c
	}
	af = af + 8
	goto A
fb:
	sP = *(*int32)(unsafe.Add(a, uint32(bt+ig<<2)))
	if sP&ie != 0 {
		E = at
		goto c
	}
	af = af + 36
	goto A
fd:
	in = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(r) < uint32(in) {
		goto fe
	}
	sN = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if uint32(r) <= uint32(sN) {
		E = at
		goto c
	}
fe:
	if uint32(K) < uint32(in) {
		goto ff
	}
	sO = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if uint32(K) <= uint32(sO) {
		E = at
		goto c
	}
ff:
	af = af + 12
	goto A
fc:
	af = bt
	at = at ^ 1
	goto A
e0:
	ag = bO
	aD = aD ^ 1
	goto y
e1:
	iq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(r) < uint32(iq) {
		goto fg
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if uint32(r) <= uint32(sZ) {
		E = aD
		goto c
	}
fg:
	if uint32(K) < uint32(iq) {
		goto fh
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if uint32(K) <= uint32(s0) {
		E = aD
		goto c
	}
fh:
	ag = ag + 12
	goto y
eY:
	ag = ag + 36
	goto y
eX:
	sV = *(*int32)(unsafe.Add(a, uint32(bO)))
	sW = Fn8308(m, sV, r)
	a = m.M
	if sW != 0 {
		E = aD
		goto c
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bO)))
	sY = Fn8308(m, sX, K)
	a = m.M
	if sY != 0 {
		E = aD
		goto c
	}
	ag = ag + 8
	goto y
eZ:
	ip = *(*int32)(unsafe.Add(a, uint32(bO)))
	if r == ip {
		E = aD
		goto c
	}
	if K == ip {
		E = aD
		goto c
	}
	ag = ag + 8
	goto y
eN:
	iv = base.B2i32(au == 0)
	goto eV
eQ:
	tc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 65535 < uint32(r) {
		goto aF
	}
	iu = 8
	td = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(r)>>8)+iu))))
	te = *(*int32)(unsafe.Add(a, uint32(Q+int32(uint32(td<<(uint(iu)%32)|r&224)>>3)+264)))
	if te&is == 0 {
		goto aF
	}
	aU = au
	goto q
eS:
	Q = aT
	au = au ^ 1
	goto p
eU:
	s8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(r) < uint32(s8) {
		goto aG
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if uint32(s9) < uint32(r) {
		goto aG
	}
	aU = au
	goto q
eT:
	s6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(r) < uint32(s6) {
		goto aH
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if uint32(s7) < uint32(r) {
		goto aH
	}
	aU = au
	goto q
eP:
	if 255 < uint32(r) {
		goto aI
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(aT+int32(uint32(r)>>5)<<2)))
	if s5&is == 0 {
		goto aI
	}
	aU = au
	goto q
eO:
	s3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	s4 = Fn8308(m, s3, r)
	a = m.M
	if s4 == 0 {
		goto fi
	}
	aU = au
	goto q
eR:
	s2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if r == s2 {
		aU = au
		goto q
	}
	Q = Q + 8
	goto p
fi:
	Q = Q + 8
	goto p
aI:
	Q = Q + 36
	goto p
aH:
	Q = Q + 12
	goto p
aG:
	it = Fn3281(m, r)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(it) < uint32(ta) {
		goto fj
	}
	tb = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if !(uint32(tb) < uint32(it)) {
		aU = au
		goto q
	}
fj:
	Q = Q + 12
	goto p
aF:
	Q = Q + tc<<5 + 264
	goto p
c2:
	tl = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tm = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ea = tm + bP
	if ea <= tl {
		ec = 0
		goto fk
	}
	eb = l0 + 104
	tn = *(*int32)(unsafe.Add(a, uint32(eb)))
	to = base.I32_div_s(ea, int32(4))
	iw = ea + to + 1024
	ix = Fn2581(m, tn, iw)
	a = m.M
	if ix != 0 {
		goto fl
	}
	iy = *(*int32)(unsafe.Add(a, uint32(eb)))
	if iy == 0 {
		goto fm
	}
	Fn2582(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fm:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iz
	iA = iz
	iB = -9
fn:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iA
	ec = iB
fk:
	if ec < 0 {
		I = ec
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fo
	}
	iD = iC + d
fp:
	iE = iD
	iF = iC
	goto c3
fl:
	*(*int32)(unsafe.Add(a, uint32(eb))) = ix
	iA = iw
	iB = 0
	goto fn
fo:
	iD = c
	goto fp
c1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cP = 0
	tt = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bQ = Fn8311(m, l0, e+16, tt)
	a = m.M
	if bQ < cP {
		I = bQ
		goto e
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	av = iG + d
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ
	tu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bQ < tu {
		g = e
		h = f
		i = d
		j = av
		k = b
		l = cP
		goto a
	}
	bR = b + bQ
	tv = *(*int32)(unsafe.Add(a, uint32(o)))
	tw = *(*int32)(unsafe.Add(a, uint32(o+tv<<2)))
	if tw != 1 {
		goto M
	}
	tx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != tx {
		goto M
	}
	ty = *(*int32)(unsafe.Add(a, uint32(av+24)))
	if ty == 0 {
		goto aJ
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if tz == 0 {
		goto aJ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bR == tA {
		goto M
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	g = e
	h = f
	i = d
	j = av
	k = b
	l = 1
	goto a
M:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = ef
	tB = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(av+12))) = tB
	tC = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if tC == 0 {
		a7 = av
		goto aK
	}
	if ef < 0 {
		a7 = av
		goto aK
	}
	bS = ef<<2 + 4
	tD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	cQ = l0 + 112
	tE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(bS) <= uint32(tD-tE) {
		iP = av
		iQ = iG
		goto fq
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eg = tG + bS
	if eg <= tF {
		ei = 0
		goto fr
	}
	eh = l0 + 104
	tH = *(*int32)(unsafe.Add(a, uint32(eh)))
	tI = base.I32_div_s(eg, int32(4))
	iH = eg + tI + 1024
	iI = Fn2581(m, tH, iH)
	a = m.M
	if iI != 0 {
		goto fs
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if iJ == 0 {
		goto ft
	}
	Fn2582(m, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ft:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iK
	iL = iK
	iM = -9
fu:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iL
	ei = iM
fr:
	if ei < 0 {
		I = ei
		goto e
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fv
	}
	iO = iN + d
fw:
	iP = iO
	iQ = iN
fq:
	if bS == 0 {
		goto fx
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	tK = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, iQ+tJ, tK, bS)
fx:
	tL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tL + bS
	a7 = iP
aK:
	tM = *(*int32)(unsafe.Add(a, uint32(o)))
	iR = o + tM<<2
	tN = *(*int32)(unsafe.Add(a, uint32(iR)))
	if tN == 16 {
		goto fy
	}
	tO = *(*int32)(unsafe.Add(a, uint32(a7)))
	dv = e
	gL = bR
	cx = f
	bj = d
	aL = a7
	bk = o
	po = tO
	dw = b
	pp = cP
	goto W
fs:
	*(*int32)(unsafe.Add(a, uint32(eh))) = iI
	iL = iH
	iM = 0
	goto fu
fv:
	iO = av
	goto fw
fy:
	iS = 4
	tP = *(*int32)(unsafe.Add(a, uint32(iR+iS)))
	*(*int32)(unsafe.Add(a, uint32(a7+iS))) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	dt = e
	o6 = bR
	cv = f
	bh = d
	ao = a7
	bi = o
	gE = tQ
	du = b
	o7 = cP
	goto X
c0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if ej != 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	an = c
	aE = b
	cR = J
fA:
	tT = *(*int32)(unsafe.Add(a, uint32(o)))
	tU = *(*int32)(unsafe.Add(a, uint32(o+tT<<2)))
	if tU != 1 {
		goto aL
	}
	tV = *(*int32)(unsafe.Add(a, uint32(an+24)))
	if tV == 0 {
		aH = e
		aI = an
		az = aE
		goto h
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if tW == 0 {
		goto fB
	}
	tX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != tX {
		goto aL
	}
fB:
	tY = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if tY == 0 {
		aH = e
		aI = an
		az = aE
		goto h
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aE != tZ {
		aH = e
		aI = an
		az = aE
		goto h
	}
aL:
	em = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = em
	t0 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(an+12))) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if t1 == 0 {
		dn = e
		cs = f
		bg = d
		aJ = an
		aK = o
		bJ = aE
		do = cR
		goto D
	}
	if em < 0 {
		dn = e
		cs = f
		bg = d
		aJ = an
		aK = o
		bJ = aE
		do = cR
		goto D
	}
	bU = em<<2 + 4
	t2 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	t3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(t2-t3) < uint32(bU) {
		goto fC
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	i1 = an
	i2 = t4
fD:
	eq = l0 + 112
	if bU == 0 {
		goto fE
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	ua = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, i2+t9, ua, bU)
fE:
	ub = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ub + bU
	dn = e
	cs = f
	bg = d
	aJ = i1
	aK = o
	bJ = aE
	do = cR
	goto D
fz:
	ek = 0
	bT = Fn8311(m, l0, e+16, ej)
	a = m.M
	if bT < ek {
		I = bT
		goto e
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	el = tR + d
	tS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bT < tS {
		g = e
		h = f
		i = d
		j = el
		k = b
		l = ek
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = bT
	an = el
	aE = b + bT
	cR = ek
	goto fA
fC:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	t6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	en = t6 + bU
	if en <= t5 {
		ep = 0
		goto fF
	}
	eo = l0 + 104
	t7 = *(*int32)(unsafe.Add(a, uint32(eo)))
	t8 = base.I32_div_s(en, int32(4))
	iT = en + t8 + 1024
	iU = Fn2581(m, t7, iT)
	a = m.M
	if iU != 0 {
		goto fG
	}
	iV = *(*int32)(unsafe.Add(a, uint32(eo)))
	if iV == 0 {
		goto fH
	}
	Fn2582(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fH:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iW
	iX = iW
	iY = -9
fI:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iX
	ep = iY
fF:
	if ep < 0 {
		I = ep
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fJ
	}
	i0 = iZ + d
fK:
	i1 = i0
	i2 = iZ
	goto fD
fG:
	*(*int32)(unsafe.Add(a, uint32(eo))) = iU
	iX = iT
	iY = 0
	goto fI
fJ:
	i0 = an
	goto fK
U:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = X
	kz = ky
	goto bl
fL:
	ky = A
	goto U
d:
	kw = C + -36
	*(*int32)(unsafe.Add(a, uint32(p))) = kw
	vG = *(*int32)(unsafe.Add(a, uint32(n+28)))
	kx = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if kx != -1 {
		s = B
		q = kw
		S = kx
		i5 = vG
		z = D
		G = A
		goto a4
	}
	goto fL
fM:
	vD = *(*int32)(unsafe.Add(a, uint32(n+4)))
	vE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vE + -1
	vF = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vF
	B = s
	C = q
	D = z
	A = 0
	goto d
fN:
	vC = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vC
	B = s
	C = q
	D = z
	A = 0
	goto d
fO:
	vz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	vA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vA + -1
	vB = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vB
	B = s
	C = q
	D = z
	A = 0
	goto d
fP:
	vx = *(*int32)(unsafe.Add(a, uint32(kn)))
	vy = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = vg
	B = s
	C = eQ
	D = z
	A = 0
	goto d
fQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR
	ku = n + 4
	vu = *(*int32)(unsafe.Add(a, uint32(ku)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = vv
	eU = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = eU + 20
	cW = *(*int32)(unsafe.Add(a, uint32(kv)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+16)))
	if eV == 0 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eV+20))) = cW
fS:
	if cW == 0 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cW+16))) = eV
fT:
	vw = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = vw
	*(*int32)(unsafe.Add(a, uint32(bl))) = eU
	B = s
	C = q
	D = eR
	A = 0
	goto d
fU:
	kt = *(*int32)(unsafe.Add(a, uint32(n+16)))
	vs = *(*int32)(unsafe.Add(a, uint32(kt)))
	vt = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = kt + vs<<2
	u = X
	v = S
	w = n
	x = vt
	y = G
	goto b
bg:
	if G != 0 {
		goto fV
	}
	B = s
	C = q
	D = z
	A = 0
	goto d
bk:
	if G != 0 {
		goto fU
	}
	vp = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vp
	B = s
	C = q
	D = z
	A = 0
	goto d
bb:
	kq = n + 4
	vm = *(*int32)(unsafe.Add(a, uint32(kq)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = vn
	eS = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = eS + 20
	cV = *(*int32)(unsafe.Add(a, uint32(kr)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+16)))
	if eT == 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(eT+20))) = cV
fX:
	if cV == 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(cV+16))) = eT
fY:
	vo = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = vo
	*(*int32)(unsafe.Add(a, uint32(bl))) = eS
	B = s
	C = q
	D = z
	A = G
	goto d
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if G == 0 {
		goto fQ
	}
	vk = *(*int32)(unsafe.Add(a, uint32(n)))
	kp = vk + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kp
	vl = *(*int32)(unsafe.Add(a, uint32(n+16)))
	fo = kp
	fp = X
	fq = S
	db = n
	cb = vl
	mp = eR
	fr = G
	goto ab
a8:
	if G == 0 {
		goto fO
	}
	B = s
	C = q
	D = z
	A = 1
	goto d
a5:
	if G == 0 {
		goto fM
	}
	B = s
	C = q
	D = z
	A = 1
	goto d
ba:
	vg = *(*int32)(unsafe.Add(a, uint32(n+20)))
	kn = n + 4
	vh = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = -4
	vi = *(*int32)(unsafe.Add(a, uint32(aw+q+ko)))
	*(*int32)(unsafe.Add(a, uint32(vh+8))) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(p)))
	eQ = vj + ko
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if G == 0 {
		goto fP
	}
	B = s
	C = eQ
	D = z
	A = 1
	goto d
a7:
	vf = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = vf
	if G == 0 {
		goto fN
	}
	B = s
	C = q
	D = z
	A = 1
	goto d
fZ:
	vb = *(*int32)(unsafe.Add(a, uint32(n+20)))
	vc = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if kj == 0 {
		goto aM
	}
	kl = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if kl < 0 {
		goto aM
	}
	km = kl << 2
	eP = km + 4
	if eP == 0 {
		goto f0
	}
	vd = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, vd, aw+q-km+-4, eP)
f0:
	ve = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ve - eP
aM:
	z7 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z7
	lf = X
	lg = S
	lh = n
	e9 = vc
	li = vb
	lj = G
	goto ae
B:
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	B = s
	C = bv
	D = z
	A = bZ
	goto d
bh:
	kj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto fZ
	}
	if kj != 0 {
		goto f1
	}
	B = s
	C = q
	D = z
	A = 0
	goto d
bj:
	kd = n + 8
	bY = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(n+20)))
	kf = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if G == 0 {
		goto f2
	}
	if bY < 0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = q - bY<<2 + -4
f3:
	u6 = *(*int32)(unsafe.Add(a, uint32(n)))
	kg = u6 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kg
	mx = ke
	my = kg
	dd = X
	aY = n
	bD = kf
	bE = S
	de = G
	goto Z
a9:
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	jH = n + 4
	uC = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = uC
	if G == 0 {
		goto f4
	}
	eA = 1
	if jG == 0 {
		B = s
		C = q
		D = z
		A = eA
		goto d
	}
	jI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jI < 0 {
		B = s
		C = q
		D = z
		A = eA
		goto d
	}
	B = s
	C = q - jI<<2 + -4
	D = z
	A = eA
	goto d
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ew = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ex = n + 4
	us = *(*int32)(unsafe.Add(a, uint32(ex)))
	jx = -4
	ut = *(*int32)(unsafe.Add(a, uint32(aw+q+jx)))
	*(*int32)(unsafe.Add(a, uint32(us+8))) = ut
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	cU = jy + jx
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if G == 0 {
		goto f5
	}
	jz = 1
	jA = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jA < 0 {
		B = ew
		C = cU
		D = cT
		A = jz
		goto d
	}
	B = ew
	C = jy - jA<<2 + -8
	D = cT
	A = jz
	goto d
be:
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f6
	}
	eu = 1
	if jp == 0 {
		B = s
		C = q
		D = z
		A = eu
		goto d
	}
	jq = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jq < 0 {
		B = s
		C = q
		D = z
		A = eu
		goto d
	}
	bv = q - jq<<2 + -4
	bZ = eu
	goto B
bd:
	ji = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f7
	}
	et = 1
	if ji == 0 {
		B = s
		C = q
		D = z
		A = et
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jj < 0 {
		B = s
		C = q
		D = z
		A = et
		goto d
	}
	bv = q - jj<<2 + -4
	bZ = et
	goto B
bc:
	jb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f8
	}
	es = 1
	if jb == 0 {
		B = s
		C = q
		D = z
		A = es
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jc < 0 {
		B = s
		C = q
		D = z
		A = es
		goto d
	}
	bv = q - jc<<2 + -4
	bZ = es
	goto B
bf:
	i6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f9
	}
	er = 1
	if i6 == 0 {
		B = s
		C = q
		D = z
		A = er
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if i7 < 0 {
		B = s
		C = q
		D = z
		A = er
		goto d
	}
	bv = q - i7<<2 + -4
	bZ = er
	goto B
f9:
	ue = *(*int32)(unsafe.Add(a, uint32(n+20)))
	uf = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if i6 == 0 {
		goto N
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if i8 < 0 {
		goto N
	}
	i9 = i8 << 2
	ja = i9 + 4
	if ja == 0 {
		goto N
	}
	ug = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, ug, aw+q-i9+-4, ja)
N:
	z2 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z2
	kA = s
	kB = 1
	b0 = X
	a8 = S
	aF = n
	kC = uf
	ax = ue
	kD = G
	goto ag
f8:
	uh = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ui = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if jb == 0 {
		goto O
	}
	jd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jd < 0 {
		goto O
	}
	je = jd << 2
	jf = je + 4
	if jf == 0 {
		goto O
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, uj, aw+q-je+-4, jf)
O:
	z3 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z3
	uk = *(*int32)(unsafe.Add(a, uint32(n)))
	jg = -1
	jh = uk + jg
	*(*int32)(unsafe.Add(a, uint32(n))) = jh
	dt = s
	o6 = uh + jg
	cv = X
	bh = S
	ao = n
	bi = ui
	gE = jh
	du = z
	o7 = G
	goto X
f7:
	ul = *(*int32)(unsafe.Add(a, uint32(n+20)))
	um = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ji == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jk < 0 {
		goto P
	}
	jl = jk << 2
	jm = jl + 4
	if jm == 0 {
		goto P
	}
	un = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, un, aw+q-jl+-4, jm)
P:
	z4 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z4
	uo = *(*int32)(unsafe.Add(a, uint32(n)))
	jn = -1
	jo = uo + jn
	*(*int32)(unsafe.Add(a, uint32(n))) = jo
	dv = s
	gL = ul + jn
	cx = X
	bj = S
	aL = n
	bk = um
	po = jo
	dw = z
	pp = G
	goto W
f6:
	jr = *(*int32)(unsafe.Add(a, uint32(n+20)))
	js = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if jp == 0 {
		goto Q
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jt < 0 {
		goto Q
	}
	ju = jt << 2
	jv = ju + 4
	if jv == 0 {
		goto Q
	}
	up = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, up, aw+q-ju+-4, jv)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jr
	z5 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z5
	ev = Fn8311(m, l0, js+12, 1)
	a = m.M
	if ev < 0 {
		I = ev
		goto e
	}
	uq = *(*int32)(unsafe.Add(a, uint32(F)))
	cS = uq + S
	if ev == 0 {
		dp = s
		dq = X
		dr = S
		cu = cS
		ds = z
		goto Y
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cS)))
	jw = 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ur + jw
	dn = s
	cs = X
	bg = S
	aJ = cS
	aK = js
	bJ = jr + jw
	do = G
	goto D
f5:
	jB = n + 8
	ey = *(*int32)(unsafe.Add(a, uint32(jB)))
	if ey < 0 {
		jE = cU
		jF = ey
		goto ga
	}
	jC = ey << 2
	ez = jC + 4
	if ez == 0 {
		goto gb
	}
	uu = *(*int32)(unsafe.Add(a, uint32(aA)))
	uv = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, uu, uv+cU-jC+-4, ez)
gb:
	uw = *(*int32)(unsafe.Add(a, uint32(p)))
	jD = uw - ez
	*(*int32)(unsafe.Add(a, uint32(p))) = jD
	ux = *(*int32)(unsafe.Add(a, uint32(jB)))
	jE = jD
	jF = ux
ga:
	*(*int32)(unsafe.Add(a, uint32(aB))) = jF
	uy = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(ex)))
	uA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT
	uB = *(*int32)(unsafe.Add(a, uint32(ex)))
	cl = ew
	be = jE
	gm = X
	cm = S
	bH = n
	gn = uB
	gp = cT
	gq = G
	goto G
f4:
	eB = *(*int32)(unsafe.Add(a, uint32(n+20)))
	uD = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if jG == 0 {
		bu = q
		goto aN
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jJ < 0 {
		bu = q
		goto aN
	}
	jK = jJ << 2
	eC = jK + 4
	if eC == 0 {
		goto gc
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, uE, aw+q-jK+-4, eC)
gc:
	uF = *(*int32)(unsafe.Add(a, uint32(p)))
	jL = uF - eC
	*(*int32)(unsafe.Add(a, uint32(p))) = jL
	bu = jL
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eB
	jM = 8
	z6 = *(*int64)(unsafe.Add(a, uint32(n+jM)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z6
	eD = 0
	jN = *(*int32)(unsafe.Add(a, uint32(n)))
	eE = *(*int32)(unsafe.Add(a, uint32(jH)))
	uG = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	jO = *(*int32)(unsafe.Add(a, uint32(uG+jM)))
	if jN < jO {
		goto gd
	}
	if jO != 2147483647 {
		B = s
		C = bu
		D = z
		A = eD
		goto d
	}
gd:
	uH = *(*int32)(unsafe.Add(a, uint32(eE+8)))
	if eB == uH {
		B = s
		C = bu
		D = z
		A = eD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = jN
	uI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(uI-bu) < 4 {
		goto ge
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(F)))
	jW = bu
	bV = n
	jX = uJ
gf:
	jY = 4
	jZ = bV + jY
	uP = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = 8
	uQ = *(*int32)(unsafe.Add(a, uint32(uP+j0)))
	*(*int32)(unsafe.Add(a, uint32(jX+jW))) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = uR + jY
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV+20))) = eB
	*(*int32)(unsafe.Add(a, uint32(bV+16))) = uD
	uS = *(*int32)(unsafe.Add(a, uint32(jZ)))
	uT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uS+j0))) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(uU-bW) < 36 {
		goto gg
	}
	uV = *(*int32)(unsafe.Add(a, uint32(F)))
	eL = bV
	j8 = uV
	j9 = bW
gh:
	*(*int32)(unsafe.Add(a, uint32(p))) = j9 + 36
	eM = 4
	ka = eL + eM
	u1 = *(*int32)(unsafe.Add(a, uint32(ka)))
	bX = j8 + bW
	kb = 24
	u2 = *(*int32)(unsafe.Add(a, uint32(eL+kb)))
	*(*int32)(unsafe.Add(a, uint32(bX+kb))) = u2
	*(*int32)(unsafe.Add(a, uint32(bX+32))) = S
	*(*int32)(unsafe.Add(a, uint32(bX+28))) = 6
	u3 = *(*int32)(unsafe.Add(a, uint32(u1+eM)))
	kc = 12
	*(*int32)(unsafe.Add(a, uint32(bX+16))) = u3 + kc
	u4 = *(*int32)(unsafe.Add(a, uint32(ka)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4+eM)))
	L = u5 + kc
	T = X
	U = bW
	V = bX
	W = eD
	goto f
ge:
	uK = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uL = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eF = uL + 4
	if eF <= uK {
		eH = 0
		goto gi
	}
	eG = l0 + 104
	uM = *(*int32)(unsafe.Add(a, uint32(eG)))
	uN = base.I32_div_s(eF, int32(4))
	jP = eF + uN + 1024
	jQ = Fn2581(m, uM, jP)
	a = m.M
	if jQ != 0 {
		goto gj
	}
	jR = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jR == 0 {
		goto gk
	}
	Fn2582(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gk:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jS
	jT = jS
	jU = -9
gl:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = jT
	eH = jU
gi:
	if eH < 0 {
		I = eH
		goto e
	}
	jV = *(*int32)(unsafe.Add(a, uint32(F)))
	uO = *(*int32)(unsafe.Add(a, uint32(p)))
	jW = uO
	bV = jV + S
	jX = jV
	goto gf
gj:
	*(*int32)(unsafe.Add(a, uint32(eG))) = jQ
	jT = jP
	jU = 0
	goto gl
gg:
	uW = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uX = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eI = uX + 36
	if eI <= uW {
		eK = 0
		goto gm
	}
	eJ = l0 + 104
	uY = *(*int32)(unsafe.Add(a, uint32(eJ)))
	uZ = base.I32_div_s(eI, int32(4))
	j1 = eI + uZ + 1024
	j2 = Fn2581(m, uY, j1)
	a = m.M
	if j2 != 0 {
		goto gn
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if j3 == 0 {
		goto gp
	}
	Fn2582(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gp:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = j4
	j5 = j4
	j6 = -9
gq:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = j5
	eK = j6
gm:
	if eK < 0 {
		I = eK
		goto e
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(F)))
	u0 = *(*int32)(unsafe.Add(a, uint32(p)))
	eL = j7 + S
	j8 = j7
	j9 = u0
	goto gh
gn:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = j2
	j5 = j1
	j6 = 0
	goto gq
f2:
	if bY < 0 {
		ki = bY
		goto gr
	}
	kh = bY << 2
	eN = kh + 4
	if eN == 0 {
		goto gs
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, u7, aw+q-kh+-4, eN)
gs:
	u8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u8 - eN
	u9 = *(*int32)(unsafe.Add(a, uint32(kd)))
	ki = u9
gr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ke
	*(*int32)(unsafe.Add(a, uint32(aB))) = ki
	va = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = va
	fG = X
	fH = S
	dg = n
	dh = kf
	fI = G
	goto H
f1:
	eO = 0
	kk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if kk < eO {
		B = s
		C = q
		D = z
		A = eO
		goto d
	}
	bv = q - kk<<2 + -4
	bZ = eO
	goto B
fW:
	*(*int32)(unsafe.Add(a, uint32(dC))) = cV
	goto fX
fV:
	ks = *(*int32)(unsafe.Add(a, uint32(n+16)))
	vq = *(*int32)(unsafe.Add(a, uint32(ks)))
	vr = *(*int32)(unsafe.Add(a, uint32(n+20)))
	t = ks + vq<<2
	u = X
	v = S
	w = n
	x = vr
	y = G
	goto b
fR:
	*(*int32)(unsafe.Add(a, uint32(dC))) = cW
	goto fS
E:
	cX = cY
	eW = 1
	goto ah
gt:
	kT = 0
	v4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if v4 == kT {
		g = cX
		h = b0
		i = a8
		j = aF
		k = ax
		l = kT
		goto a
	}
	eZ = 0
	kU = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if kU < eZ {
		g = cX
		h = b0
		i = a8
		j = aF
		k = ax
		l = eZ
		goto a
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v5 - kU<<2 + -4
	g = cX
	h = b0
	i = a8
	j = aF
	k = ax
	l = eZ
	goto a
cB:
	vH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if vH == 0 {
		goto gt
	}
	cY = aV + 4
	vI = *(*int32)(unsafe.Add(a, uint32(cY)))
	switch vI + -13 {
	case 0:
		goto gu
	default:
	case 3:
		goto gv
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	*(*int32)(unsafe.Add(a, uint32(aF+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = aV
	kJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(kJ-b1) < 36 {
		goto gw
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(F)))
	kQ = vZ
	kR = aF
gx:
	b2 = kQ + b1
	*(*int32)(unsafe.Add(a, uint32(b2+16))) = cY
	kS = 24
	v1 = *(*int32)(unsafe.Add(a, uint32(kR+kS)))
	*(*int32)(unsafe.Add(a, uint32(b2+kS))) = v1
	*(*int32)(unsafe.Add(a, uint32(b2+32))) = a8
	*(*int32)(unsafe.Add(a, uint32(b2+28))) = 11
	v2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v2 + 36
	L = cY
	T = b0
	U = b1
	V = b2
	W = kD
	goto f
gu:
	if uint32(H) <= uint32(ax) {
		goto E
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	kE = 1
	kF = kE << (uint(ah) % 32)
	R = aV + 12
	ay = kE
r:
	aW = R + 4
	vL = *(*int32)(unsafe.Add(a, uint32(R)))
	switch vL {
	case 0:
		goto gy
	default:
		kI = 0
	case 8:
		goto gz
	case 9:
		goto gA
	case 10:
		goto gB
	case 16:
		goto gC
	case 21:
		goto gD
	case 22:
		goto gE
	case 42:
		goto gF
	}
gG:
	aX = kI
s:
	if aX == 0 {
		goto E
	}
	goto aO
gv:
	if uint32(H) <= uint32(ax) {
		goto E
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if vJ == vK {
		goto aO
	}
	goto E
gy:
	kI = base.B2i32(ay == 0)
	goto gG
gB:
	vW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 65535 < uint32(ah) {
		goto aP
	}
	kH = 8
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(ah)>>8)+kH))))
	vY = *(*int32)(unsafe.Add(a, uint32(R+int32(uint32(vX<<(uint(kH)%32)|ah&224)>>3)+264)))
	if vY&kF == 0 {
		goto aP
	}
	aX = ay
	goto s
gD:
	R = aW
	ay = ay ^ 1
	goto r
gF:
	vS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ah) < uint32(vS) {
		goto aQ
	}
	vT = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(vT) < uint32(ah) {
		goto aQ
	}
	aX = ay
	goto s
gE:
	vQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ah) < uint32(vQ) {
		goto aR
	}
	vR = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(vR) < uint32(ah) {
		goto aR
	}
	aX = ay
	goto s
gA:
	if 255 < uint32(ah) {
		goto aS
	}
	vP = *(*int32)(unsafe.Add(a, uint32(aW+int32(uint32(ah)>>5)<<2)))
	if vP&kF == 0 {
		goto aS
	}
	aX = ay
	goto s
gz:
	vN = *(*int32)(unsafe.Add(a, uint32(aW)))
	vO = Fn8308(m, vN, ah)
	a = m.M
	if vO == 0 {
		goto gH
	}
	aX = ay
	goto s
gC:
	vM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ah == vM {
		aX = ay
		goto s
	}
	R = R + 8
	goto r
gH:
	R = R + 8
	goto r
aS:
	R = R + 36
	goto r
aR:
	R = R + 12
	goto r
aQ:
	kG = Fn3281(m, ah)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(kG) < uint32(vU) {
		goto gI
	}
	vV = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if !(uint32(vV) < uint32(kG)) {
		aX = ay
		goto s
	}
gI:
	R = R + 12
	goto r
aP:
	R = R + vW<<5 + 264
	goto r
gw:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	kL = b1 + 36
	if kL <= kJ {
		eY = kK
		goto aT
	}
	v0 = base.I32_div_s(kL, int32(4))
	kM = b1 + v0 + 1060
	eX = Fn2581(m, kK, kM)
	a = m.M
	if eX != 0 {
		goto gJ
	}
	kN = l0 + 104
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	if kO == 0 {
		goto gK
	}
	Fn2582(m, kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
gK:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
aT:
	if a8 == -1 {
		goto gL
	}
	kP = eY + a8
gM:
	kQ = eY
	kR = kP
	goto gx
gJ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = kM
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	eY = eX
	goto aT
gL:
	kP = aF
	goto gM
ct:
	wb = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wc = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	e2 = wc + b3
	if e2 <= wb {
		e4 = 0
		goto gN
	}
	e3 = l0 + 104
	wd = *(*int32)(unsafe.Add(a, uint32(e3)))
	we = base.I32_div_s(e2, int32(4))
	kW = e2 + we + 1024
	kX = Fn2581(m, wd, kW)
	a = m.M
	if kX != 0 {
		goto gO
	}
	kY = *(*int32)(unsafe.Add(a, uint32(e3)))
	if kY == 0 {
		goto gP
	}
	Fn2582(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gP:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = kZ
	k0 = kZ
	k1 = -9
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = k0
	e4 = k1
gN:
	if e4 < 0 {
		I = e4
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gR
	}
	k3 = k2 + d
gS:
	k4 = k2
	k5 = k3
	goto cu
gO:
	*(*int32)(unsafe.Add(a, uint32(e3))) = kX
	k0 = kW
	k1 = 0
	goto gQ
gR:
	k3 = c
	goto gS
cy:
	*(*int32)(unsafe.Add(a, uint32(e7))) = k8
	lb = k7
	lc = 0
	goto cA
cr:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - lk
	ll = l0 + 112
	c1 = *(*int32)(unsafe.Add(a, uint32(ll)))
	wr = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(wr-c1) {
		ls = c1
		goto gT
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wt = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fa = wt + 36
	if fa <= ws {
		fc = 0
		goto gU
	}
	fb = l0 + 104
	wu = *(*int32)(unsafe.Add(a, uint32(fb)))
	wv = base.I32_div_s(fa, int32(4))
	lm = fa + wv + 1024
	ln = Fn2581(m, wu, lm)
	a = m.M
	if ln != 0 {
		goto gV
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fb)))
	if lo == 0 {
		goto gW
	}
	Fn2582(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gW:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lp
	lq = lp
	lr = -9
gX:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = lq
	fc = lr
gU:
	if fc < 0 {
		I = fc
		goto e
	}
	ww = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ls = ww
gT:
	*(*int32)(unsafe.Add(a, uint32(ll))) = ls + 36
	wx = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	c2 = wx + c1
	*(*int32)(unsafe.Add(a, uint32(c2+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c2+24))) = 51539607552
	lt = e + 12
	*(*int32)(unsafe.Add(a, uint32(c2+16))) = lt
	L = lt
	T = f
	U = c1
	V = c2
	W = J
	goto f
gV:
	*(*int32)(unsafe.Add(a, uint32(fb))) = ln
	lq = lm
	lr = 0
	goto gX
cp:
	wB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lv = wB + lu<<2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	if lw == 0 {
		goto aU
	}
	lx = *(*int32)(unsafe.Add(a, uint32(lv+4)))
	if lx == 0 {
		goto aU
	}
	if uint32(lw) <= uint32(lx) {
		goto gY
	}
aU:
	wC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = o + wC<<2
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
gY:
	t = e + 12
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
ck:
	lA = fe | 32
	goto cl
cm:
	lB = ff | 32
	goto cn
cc:
	lK = lJ + c5
	goto cd
cf:
	lO = lN + c6
	goto cg
ad:
	t = e + 8
	u = f
	v = d
	w = c
	x = l6
	y = bz
	goto b
gZ:
	l6 = b + (b7 - b6)
	goto ad
b7:
	l4 = 1
	l5 = fh + l4
	if l5 != b7 {
		fh = l5
		bA = bA + l4
		goto b4
	}
	goto gZ
bX:
	*(*int32)(unsafe.Add(a, uint32(fk))) = me
	mh = md
	mi = 0
	goto bZ
bQ:
	mm = Fn2579(m, 24)
	a = m.M
	if mm != 0 {
		bC = mm
		goto bR
	}
	c9 = 0
	goto bT
bO:
	mr = *(*int32)(unsafe.Add(a, uint32(F)))
	ms = bc + 36
	if !(mq < ms) {
		ft = bc
		fu = mr
		goto ac
	}
	xg = base.I32_div_s(ms, int32(4))
	mt = bc + xg + 1060
	fs = Fn2581(m, mr, mt)
	a = m.M
	if fs != 0 {
		goto g0
	}
	mu = l0 + 104
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	if mv == 0 {
		goto g1
	}
	Fn2582(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
g1:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
g0:
	*(*int32)(unsafe.Add(a, uint32(Y))) = mt
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	xh = *(*int32)(unsafe.Add(a, uint32(p)))
	ft = xh
	fu = fs
	goto ac
aa:
	mA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if mA == mx {
		fG = dd
		fH = bE
		dg = aY
		dh = bD
		fI = de
		goto H
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = fv
	xi = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = xi
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if fv < 0 {
		fB = fw
		aZ = fx
		fC = aY
		mJ = mA
		goto g2
	}
	cc = fv<<2 + 4
	if uint32(fw-fx) < uint32(cc) {
		goto g3
	}
	xj = *(*int32)(unsafe.Add(a, uint32(F)))
	mG = xj
	mH = aY
g4:
	if cc == 0 {
		goto g5
	}
	xl = *(*int32)(unsafe.Add(a, uint32(p)))
	xm = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, mG+xl, xm, cc)
g5:
	xn = *(*int32)(unsafe.Add(a, uint32(p)))
	mI = xn + cc
	*(*int32)(unsafe.Add(a, uint32(p))) = mI
	xo = *(*int32)(unsafe.Add(a, uint32(Y)))
	xp = *(*int32)(unsafe.Add(a, uint32(l0)))
	fB = xo
	aZ = mI
	fC = mH
	mJ = xp
g2:
	*(*int32)(unsafe.Add(a, uint32(fC+20))) = mJ
	*(*int32)(unsafe.Add(a, uint32(fC+16))) = bD
	if uint32(fB-aZ) < 36 {
		goto g6
	}
	xq = *(*int32)(unsafe.Add(a, uint32(F)))
	fE = aZ
	fF = xq
aV:
	*(*int32)(unsafe.Add(a, uint32(p))) = fE + 36
	df = fF + aZ
	*(*int32)(unsafe.Add(a, uint32(df+32))) = bE
	*(*int64)(unsafe.Add(a, uint32(df+24))) = 64424509440
	mP = bD + 12
	*(*int32)(unsafe.Add(a, uint32(df+16))) = mP
	L = mP
	T = dd
	U = aZ
	V = df
	W = de
	goto f
g3:
	mB = *(*int32)(unsafe.Add(a, uint32(F)))
	fy = fx + cc
	if fy <= fw {
		fA = mB
		goto aW
	}
	xk = base.I32_div_s(fy, int32(4))
	mC = fy + xk + 1024
	fz = Fn2581(m, mB, mC)
	a = m.M
	if fz != 0 {
		goto g7
	}
	mD = l0 + 104
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if mE == 0 {
		goto g8
	}
	Fn2582(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
g8:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
aW:
	if bE == -1 {
		goto g9
	}
	mF = fA + bE
ha:
	mG = fA
	mH = mF
	goto g4
g7:
	*(*int32)(unsafe.Add(a, uint32(Y))) = mC
	*(*int32)(unsafe.Add(a, uint32(F))) = fz
	fA = fz
	goto aW
g9:
	mF = aY
	goto ha
g6:
	mK = *(*int32)(unsafe.Add(a, uint32(F)))
	mL = aZ + 36
	if !(fB < mL) {
		fE = aZ
		fF = mK
		goto aV
	}
	xr = base.I32_div_s(mL, int32(4))
	mM = aZ + xr + 1060
	fD = Fn2581(m, mK, mM)
	a = m.M
	if fD != 0 {
		goto hb
	}
	mN = l0 + 104
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mO == 0 {
		goto hc
	}
	Fn2582(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mN))) = 0
hc:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
hb:
	*(*int32)(unsafe.Add(a, uint32(Y))) = mM
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	xs = *(*int32)(unsafe.Add(a, uint32(p)))
	fE = xs
	fF = fD
	goto aV
bL:
	*(*int32)(unsafe.Add(a, uint32(dC))) = di
	goto bM
bK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	dj = *(*int32)(unsafe.Add(a, uint32(mS)))
	xy = *(*int32)(unsafe.Add(a, uint32(dj)))
	fL = xy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fL
	mU = 4
	xz = *(*int32)(unsafe.Add(a, uint32(dj+mU)))
	xA = *(*int32)(unsafe.Add(a, uint32(xz+mU)))
	if xA <= fL {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fL
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	xB = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	fM = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(xB-fM) < 36 {
		goto he
	}
	xC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	fQ = c
	m3 = xC
hf:
	m4 = l0 + 112
	xH = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = xH + 36
	dk = 4
	m5 = fQ + dk
	xI = *(*int32)(unsafe.Add(a, uint32(m5)))
	cd = m3 + fM
	m6 = 24
	xJ = *(*int32)(unsafe.Add(a, uint32(fQ+m6)))
	*(*int32)(unsafe.Add(a, uint32(cd+m6))) = xJ
	*(*int32)(unsafe.Add(a, uint32(cd+32))) = d
	*(*int32)(unsafe.Add(a, uint32(cd+28))) = dk
	xK = *(*int32)(unsafe.Add(a, uint32(xI+dk)))
	m7 = 12
	*(*int32)(unsafe.Add(a, uint32(cd+16))) = xK + m7
	xL = *(*int32)(unsafe.Add(a, uint32(m5)))
	xM = *(*int32)(unsafe.Add(a, uint32(xL+dk)))
	L = xM + m7
	T = f
	U = fM
	V = cd
	W = J
	goto f
hd:
	m8 = 12
	m9 = *(*int32)(unsafe.Add(a, uint32(dj+m8)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = m9
	fR = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fR
	xN = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+m8))) = xN
	fS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if m9 == 0 {
		cf = fS
		bF = c
		goto aX
	}
	if fR < 0 {
		cf = fS
		bF = c
		goto aX
	}
	ce = fR<<2 + 4
	xO = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(xO-fS) < uint32(ce) {
		goto hg
	}
	xP = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ni = xP
	nj = c
hh:
	fW = l0 + 112
	if ce == 0 {
		goto hi
	}
	xU = *(*int32)(unsafe.Add(a, uint32(fW)))
	xV = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, ni+xU, xV, ce)
hi:
	xW = *(*int32)(unsafe.Add(a, uint32(fW)))
	nk = xW + ce
	*(*int32)(unsafe.Add(a, uint32(fW))) = nk
	cf = nk
	bF = nj
aX:
	*(*int32)(unsafe.Add(a, uint32(bF+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bF+16))) = o
	xX = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(xX-cf) < 36 {
		goto hj
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nt = xY
	nu = bF
hk:
	cg = nt + cf
	*(*int32)(unsafe.Add(a, uint32(cg+16))) = o
	nv = 24
	x3 = *(*int32)(unsafe.Add(a, uint32(nu+nv)))
	*(*int32)(unsafe.Add(a, uint32(cg+nv))) = x3
	*(*int32)(unsafe.Add(a, uint32(cg+32))) = d
	*(*int32)(unsafe.Add(a, uint32(cg+28))) = 5
	nw = l0 + 112
	x4 = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = x4 + 36
	L = o
	T = f
	U = cf
	V = cg
	W = J
	goto f
he:
	xD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fN = xE + 36
	if fN <= xD {
		fP = 0
		goto hl
	}
	fO = l0 + 104
	xF = *(*int32)(unsafe.Add(a, uint32(fO)))
	xG = base.I32_div_s(fN, int32(4))
	mV = fN + xG + 1024
	mW = Fn2581(m, xF, mV)
	a = m.M
	if mW != 0 {
		goto hm
	}
	mX = *(*int32)(unsafe.Add(a, uint32(fO)))
	if mX == 0 {
		goto hn
	}
	Fn2582(m, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hn:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mY
	mZ = mY
	m0 = -9
ho:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mZ
	fP = m0
hl:
	if fP < 0 {
		I = fP
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hp
	}
	m2 = m1 + d
hq:
	fQ = m2
	m3 = m1
	goto hf
hm:
	*(*int32)(unsafe.Add(a, uint32(fO))) = mW
	mZ = mV
	m0 = 0
	goto ho
hp:
	m2 = c
	goto hq
hg:
	xQ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xR = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fT = xR + ce
	if fT <= xQ {
		fV = 0
		goto hr
	}
	fU = l0 + 104
	xS = *(*int32)(unsafe.Add(a, uint32(fU)))
	xT = base.I32_div_s(fT, int32(4))
	na = fT + xT + 1024
	nb = Fn2581(m, xS, na)
	a = m.M
	if nb != 0 {
		goto hs
	}
	nc = *(*int32)(unsafe.Add(a, uint32(fU)))
	if nc == 0 {
		goto ht
	}
	Fn2582(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ht:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nd
	ne = nd
	nf = -9
hu:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ne
	fV = nf
hr:
	if fV < 0 {
		I = fV
		goto e
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hv
	}
	nh = ng + d
hw:
	ni = ng
	nj = nh
	goto hh
hs:
	*(*int32)(unsafe.Add(a, uint32(fU))) = nb
	ne = na
	nf = 0
	goto hu
hv:
	nh = c
	goto hw
hj:
	xZ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	x0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fX = x0 + 36
	if fX <= xZ {
		fZ = 0
		goto hx
	}
	fY = l0 + 104
	x1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	x2 = base.I32_div_s(fX, int32(4))
	nl = fX + x2 + 1024
	nm = Fn2581(m, x1, nl)
	a = m.M
	if nm != 0 {
		goto hy
	}
	nn = *(*int32)(unsafe.Add(a, uint32(fY)))
	if nn == 0 {
		goto hz
	}
	Fn2582(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hz:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = no
	np = no
	nq = -9
hA:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = np
	fZ = nq
hx:
	if fZ < 0 {
		I = fZ
		goto e
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hB
	}
	ns = nr + d
hC:
	nt = nr
	nu = ns
	goto hk
hy:
	*(*int32)(unsafe.Add(a, uint32(fY))) = nm
	np = nl
	nq = 0
	goto hA
hB:
	ns = bF
	goto hC
bI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bd = *(*int32)(unsafe.Add(a, uint32(nx)))
	x5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	ch = x5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	nz = 4
	nA = *(*int32)(unsafe.Add(a, uint32(bd+nz)))
	x6 = *(*int32)(unsafe.Add(a, uint32(nA+nz)))
	if x6 <= ch {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	x7 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(x7-f0) < 36 {
		goto hE
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	f4 = c
	nJ = x8
hF:
	nK = l0 + 112
	yd = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = yd + 36
	f5 = 4
	nL = f4 + f5
	ye = *(*int32)(unsafe.Add(a, uint32(nL)))
	ci = nJ + f0
	nM = 24
	yf = *(*int32)(unsafe.Add(a, uint32(f4+nM)))
	*(*int32)(unsafe.Add(a, uint32(ci+nM))) = yf
	*(*int32)(unsafe.Add(a, uint32(ci+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ci+28))) = 1
	yg = *(*int32)(unsafe.Add(a, uint32(ye+f5)))
	nN = 12
	*(*int32)(unsafe.Add(a, uint32(ci+16))) = yg + nN
	yh = *(*int32)(unsafe.Add(a, uint32(nL)))
	yi = *(*int32)(unsafe.Add(a, uint32(yh+f5)))
	L = yi + nN
	T = f
	U = f0
	V = ci
	W = J
	goto f
hD:
	nO = *(*int32)(unsafe.Add(a, uint32(nA+8)))
	if ch < nO {
		goto aY
	}
	if nO == 2147483647 {
		goto aY
	}
	yj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	cl = o
	be = yj
	gm = f
	cm = d
	bH = c
	gn = bd
	gp = b
	gq = J
	goto G
hE:
	x9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	ya = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f1 = ya + 36
	if f1 <= x9 {
		f3 = 0
		goto hG
	}
	f2 = l0 + 104
	yb = *(*int32)(unsafe.Add(a, uint32(f2)))
	yc = base.I32_div_s(f1, int32(4))
	nB = f1 + yc + 1024
	nC = Fn2581(m, yb, nB)
	a = m.M
	if nC != 0 {
		goto hH
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f2)))
	if nD == 0 {
		goto hI
	}
	Fn2582(m, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hI:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nE
	nF = nE
	nG = -9
hJ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nF
	f3 = nG
hG:
	if f3 < 0 {
		I = f3
		goto e
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hK
	}
	nI = nH + d
hL:
	f4 = nI
	nJ = nH
	goto hF
hH:
	*(*int32)(unsafe.Add(a, uint32(f2))) = nC
	nF = nB
	nG = 0
	goto hJ
hK:
	nI = c
	goto hL
aY:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	yk = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if b == yk {
		cl = o
		be = f6
		gm = f
		cm = d
		bH = c
		gn = bd
		gp = b
		gq = J
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f7
	yl = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = yl
	if f7 < 0 {
		n0 = f6
		gc = c
		goto hM
	}
	cj = f7<<2 + 4
	ym = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(ym-f6) < uint32(cj) {
		goto hN
	}
	yn = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nX = yn
	nY = c
hO:
	gb = l0 + 112
	if cj == 0 {
		goto hP
	}
	ys = *(*int32)(unsafe.Add(a, uint32(gb)))
	yt = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, nX+ys, yt, cj)
hP:
	yu = *(*int32)(unsafe.Add(a, uint32(gb)))
	nZ = yu + cj
	*(*int32)(unsafe.Add(a, uint32(gb))) = nZ
	n0 = nZ
	gc = nY
hM:
	yv = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(yv-n0) < 4 {
		goto hQ
	}
	yw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	n9 = yw
	bG = gc
hR:
	gg = l0 + 112
	yB = *(*int32)(unsafe.Add(a, uint32(gg)))
	oa = 4
	ob = bG + oa
	yC = *(*int32)(unsafe.Add(a, uint32(ob)))
	oc = 8
	yD = *(*int32)(unsafe.Add(a, uint32(yC+oc)))
	*(*int32)(unsafe.Add(a, uint32(n9+yB))) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(gg)))
	dl = yE + oa
	*(*int32)(unsafe.Add(a, uint32(gg))) = dl
	*(*int32)(unsafe.Add(a, uint32(bG+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bG+16))) = o
	yF = *(*int32)(unsafe.Add(a, uint32(ob)))
	yG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(yF+oc))) = yG
	yH = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(yH-dl) < 36 {
		goto hS
	}
	yI = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	gk = bG
	ol = yI
hT:
	om = l0 + 112
	yN = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(om))) = yN + 36
	gl = 4
	on = gk + gl
	yO = *(*int32)(unsafe.Add(a, uint32(on)))
	ck = ol + dl
	oo = 24
	yP = *(*int32)(unsafe.Add(a, uint32(gk+oo)))
	*(*int32)(unsafe.Add(a, uint32(ck+oo))) = yP
	*(*int32)(unsafe.Add(a, uint32(ck+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ck+28))) = 2
	yQ = *(*int32)(unsafe.Add(a, uint32(yO+gl)))
	op = 12
	*(*int32)(unsafe.Add(a, uint32(ck+16))) = yQ + op
	yR = *(*int32)(unsafe.Add(a, uint32(on)))
	yS = *(*int32)(unsafe.Add(a, uint32(yR+gl)))
	L = yS + op
	T = f
	U = dl
	V = ck
	W = J
	goto f
hN:
	yo = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	yp = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f8 = yp + cj
	if f8 <= yo {
		ga = 0
		goto hU
	}
	f9 = l0 + 104
	yq = *(*int32)(unsafe.Add(a, uint32(f9)))
	yr = base.I32_div_s(f8, int32(4))
	nP = f8 + yr + 1024
	nQ = Fn2581(m, yq, nP)
	a = m.M
	if nQ != 0 {
		goto hV
	}
	nR = *(*int32)(unsafe.Add(a, uint32(f9)))
	if nR == 0 {
		goto hW
	}
	Fn2582(m, nR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hW:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nS
	nT = nS
	nU = -9
hX:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nT
	ga = nU
hU:
	if ga < 0 {
		I = ga
		goto e
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hY
	}
	nW = nV + d
hZ:
	nX = nV
	nY = nW
	goto hO
hV:
	*(*int32)(unsafe.Add(a, uint32(f9))) = nQ
	nT = nP
	nU = 0
	goto hX
hY:
	nW = c
	goto hZ
hQ:
	yx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	yy = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gd = yy + 4
	if gd <= yx {
		gf = 0
		goto h0
	}
	ge = l0 + 104
	yz = *(*int32)(unsafe.Add(a, uint32(ge)))
	yA = base.I32_div_s(gd, int32(4))
	n1 = gd + yA + 1024
	n2 = Fn2581(m, yz, n1)
	a = m.M
	if n2 != 0 {
		goto h1
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if n3 == 0 {
		goto h2
	}
	Fn2582(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
h2:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = n4
	n5 = n4
	n6 = -9
h3:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = n5
	gf = n6
h0:
	if gf < 0 {
		I = gf
		goto e
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto h4
	}
	n8 = n7 + d
h5:
	n9 = n7
	bG = n8
	goto hR
h1:
	*(*int32)(unsafe.Add(a, uint32(ge))) = n2
	n5 = n1
	n6 = 0
	goto h3
h4:
	n8 = gc
	goto h5
hS:
	yJ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	yK = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gh = yK + 36
	if gh <= yJ {
		gj = 0
		goto h6
	}
	gi = l0 + 104
	yL = *(*int32)(unsafe.Add(a, uint32(gi)))
	yM = base.I32_div_s(gh, int32(4))
	od = gh + yM + 1024
	oe = Fn2581(m, yL, od)
	a = m.M
	if oe != 0 {
		goto h7
	}
	of = *(*int32)(unsafe.Add(a, uint32(gi)))
	if of == 0 {
		goto h8
	}
	Fn2582(m, of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
h8:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = og
	oh = og
	oi = -9
h9:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oh
	gj = oi
h6:
	if gj < 0 {
		I = gj
		goto e
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto ia
	}
	ok = oj + d
ib:
	gk = ok
	ol = oj
	goto hT
h7:
	*(*int32)(unsafe.Add(a, uint32(gi))) = oe
	oh = od
	oi = 0
	goto h9
ia:
	ok = bG
	goto ib
bF:
	or = *(*int32)(unsafe.Add(a, uint32(F)))
	os = be + 36
	if os <= oq {
		gs = or
		goto aZ
	}
	yV = base.I32_div_s(os, int32(4))
	ot = be + yV + 1060
	gr = Fn2581(m, or, ot)
	a = m.M
	if gr != 0 {
		goto ic
	}
	ou = l0 + 104
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ov == 0 {
		goto id
	}
	Fn2582(m, ov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ou))) = 0
id:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
aZ:
	if cm == -1 {
		goto ie
	}
	ow = gs + cm
ig:
	ox = gs
	oy = ow
	goto bG
ic:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ot
	*(*int32)(unsafe.Add(a, uint32(F))) = gr
	gs = gr
	goto aZ
ie:
	ow = bH
	goto ig
bz:
	oB = Fn2579(m, 24)
	a = m.M
	if oB != 0 {
		bI = oB
		goto bA
	}
	dm = 0
	goto bC
bD:
	y6 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	y7 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gw = y7 + 36
	if gw <= y6 {
		gy = 0
		goto ih
	}
	gx = l0 + 104
	y8 = *(*int32)(unsafe.Add(a, uint32(gx)))
	y9 = base.I32_div_s(gw, int32(4))
	oE = gw + y9 + 1024
	oF = Fn2581(m, y8, oE)
	a = m.M
	if oF != 0 {
		goto ii
	}
	oG = *(*int32)(unsafe.Add(a, uint32(gx)))
	if oG == 0 {
		goto ij
	}
	Fn2582(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ij:
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oH
	oI = oH
	oJ = -9
ik:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oI
	gy = oJ
ih:
	if gy < 0 {
		I = gy
		goto e
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto il
	}
	oL = oK + d
im:
	oM = oK
	oN = oL
	goto bE
ii:
	*(*int32)(unsafe.Add(a, uint32(gx))) = oF
	oI = oE
	oJ = 0
	goto ik
il:
	oL = c
	goto im
bx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cq = 0
	zf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cr = Fn8311(m, l0, e+16, zf)
	a = m.M
	if cr < cq {
		I = cr
		goto e
	}
	zg = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aG = zg + d
	*(*int32)(unsafe.Add(a, uint32(aG))) = cr
	zh = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cr < zh {
		g = e
		h = f
		i = d
		j = aG
		k = b
		l = cq
		goto a
	}
	a0 = b + cr
	zi = *(*int32)(unsafe.Add(a, uint32(o)))
	bf = o + zi<<2
	zj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if zj != 1 {
		t = bf
		u = f
		v = d
		w = aG
		x = a0
		y = cq
		goto b
	}
	zk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 != zk {
		t = bf
		u = f
		v = d
		w = aG
		x = a0
		y = cq
		goto b
	}
	zl = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	if zl == 0 {
		aH = bf
		aI = aG
		az = a0
		goto h
	}
	zm = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if zm == 0 {
		aH = bf
		aI = aG
		az = a0
		goto h
	}
	zn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a0 == zn {
		t = bf
		u = f
		v = d
		w = aG
		x = a0
		y = cq
		goto b
	}
	aH = bf
	aI = aG
	az = a0
	goto h
bu:
	zr = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	zs = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gA = zs + 36
	if gA <= zr {
		gC = 0
		goto in
	}
	gB = l0 + 104
	zt = *(*int32)(unsafe.Add(a, uint32(gB)))
	zu = base.I32_div_s(gA, int32(4))
	oS = gA + zu + 1024
	oT = Fn2581(m, zt, oS)
	a = m.M
	if oT != 0 {
		goto io
	}
	oU = *(*int32)(unsafe.Add(a, uint32(gB)))
	if oU == 0 {
		goto ip
	}
	Fn2582(m, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ip:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oV
	oW = oV
	oX = -9
iq:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oW
	gC = oX
in:
	if gC < 0 {
		I = gC
		goto e
	}
	oY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bg == -1 {
		goto ir
	}
	oZ = oY + bg
is:
	o0 = oY
	o1 = oZ
	goto bv
io:
	*(*int32)(unsafe.Add(a, uint32(gB))) = oT
	oW = oS
	oX = 0
	goto iq
ir:
	oZ = aJ
	goto is
bs:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bK
	*(*int32)(unsafe.Add(a, uint32(ao+20))) = bK
	*(*int32)(unsafe.Add(a, uint32(ao+16))) = bi
	zE = *(*int32)(unsafe.Add(a, uint32(Y)))
	gH = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(zE-gH) < 36 {
		goto it
	}
	zF = *(*int32)(unsafe.Add(a, uint32(F)))
	pk = zF
	pl = ao
iu:
	zK = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = pk + gH
	pm = 24
	zL = *(*int32)(unsafe.Add(a, uint32(pl+pm)))
	*(*int32)(unsafe.Add(a, uint32(cw+pm))) = zL
	zM = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zM + 36
	*(*int32)(unsafe.Add(a, uint32(cw+28))) = 8
	*(*int32)(unsafe.Add(a, uint32(cw+32))) = bh
	pn = 2
	*(*int32)(unsafe.Add(a, uint32(cw+16))) = bi + zK<<(uint(pn)%32)
	zN = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bi + zN<<(uint(pn)%32)
	T = cv
	U = gH
	V = cw
	W = o7
	goto f
it:
	zG = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	zH = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gI = zH + 36
	if gI <= zG {
		gK = 0
		goto iv
	}
	gJ = l0 + 104
	zI = *(*int32)(unsafe.Add(a, uint32(gJ)))
	zJ = base.I32_div_s(gI, int32(4))
	pc = gI + zJ + 1024
	pd = Fn2581(m, zI, pc)
	a = m.M
	if pd != 0 {
		goto iw
	}
	pe = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if pe == 0 {
		goto ix
	}
	Fn2582(m, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ix:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = pf
	pg = pf
	ph = -9
iy:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = pg
	gK = ph
iv:
	if gK < 0 {
		I = gK
		goto e
	}
	pi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bh == -1 {
		goto iz
	}
	pj = pi + bh
iA:
	pk = pi
	pl = pj
	goto iu
iw:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = pd
	pg = pc
	ph = 0
	goto iy
iz:
	pj = ao
	goto iA
bm:
	pC = 0
	zZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zZ == pC {
		g = dv
		h = cx
		i = bj
		j = aL
		k = dw
		l = pC
		goto a
	}
	pD = 0
	pE = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if pE < pD {
		g = dv
		h = cx
		i = bj
		j = aL
		k = dw
		l = pD
		goto a
	}
	pF = dv
	pG = pE
	pH = cx
	pI = bj
	pJ = aL
	pK = dw
	goto V
bn:
	zR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	zS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gN = zS + 36
	if gN <= zR {
		gP = 0
		goto iB
	}
	gO = l0 + 104
	zT = *(*int32)(unsafe.Add(a, uint32(gO)))
	zU = base.I32_div_s(gN, int32(4))
	pq = gN + zU + 1024
	pr = Fn2581(m, zT, pq)
	a = m.M
	if pr != 0 {
		goto iC
	}
	ps = *(*int32)(unsafe.Add(a, uint32(gO)))
	if ps == 0 {
		goto iD
	}
	Fn2582(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
iD:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = pt
	pu = pt
	pv = -9
iE:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = pu
	gP = pv
iB:
	if gP < 0 {
		I = gP
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(F)))
	if bj == -1 {
		goto iF
	}
	px = pw + bj
iG:
	py = pw
	pz = px
	goto bo
iC:
	*(*int32)(unsafe.Add(a, uint32(gO))) = pr
	pu = pq
	pv = 0
	goto iE
iF:
	px = aL
	goto iG
}
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var hx, qX, K, r, be, ao, hy, hz, d0, qY, qZ, hA, hB, hC, q0, d1 int32
	var L, q1, d2, aH, aI, d3, ad, d4, bx, Q, Y, Z, aa, W, ab, hD int32
	var q2, hE, d5, hF, hG, q3, hH, hI, hJ, hK, hL, hM, e, d6, ac, d int32
	var c, b, d7, cM, f, q4, bV, d8, hN, q5, q6, q7, q8, q9, ra, d9 int32
	var q, p, N, aJ, rb, bf, cN, ea, hO, rc, hP, hQ, cO, by, hR, cP int32
	var rd, hS, cQ, re, rf, rg, hT, hU, rh, eb, ri, rj, ec, rk, rl, rm int32
	var rn, ro, rp, rq, aT, rr, rs, hV, hW, rt, u, s, X, hX, t, E int32
	var ah, aw, o, hY, ed, ee, hZ, h0, ru, rv, h1, h2, h3, rw, h4, ef int32
	var eg, h5, h6, rx, ry, h7, h8, h9, rz, rA, ia, ib, eh, ei, ic, id int32
	var rB, rC, ie, ig, ih, rD, rE, ii, ij, ej, ek, ik, il, im, in, io int32
	var ip, iq, rF, el, rG, cR, rH, cS, em, en, rI, ir, rJ, is, cT, eo int32
	var it, iu, iv, ep, iw, eq, rK, rL, rM, ix, rN, iy, iz, rO, rP, rQ int32
	var rR, iA, iB, rS, er, es, iC, et, rT, iD, iE, eu, rU, rV, iF, bz int32
	var iG, ev, ew, iH, ex, rW, iI, rX, rY, rZ, r0, r1, ey, ez, r2, r3 int32
	var iJ, iK, iL, iM, iN, iO, eA, iP, r4, iQ, bW, iR, iS, iT, r5, iU int32
	var r6, r7, bX, r8, r9, sa, sb, sc, sd, eB, eC, se, sf, iV, iW, iX int32
	var iY, iZ, i0, eD, i1, sg, i2, eE, i3, eF, i4, sh, bY, i5, si, sj int32
	var i6, sk, sl, i7, bZ, i8, i9, sm, ja, jb, eG, sn, so, sp, jc, sq int32
	var jd, eH, eI, je, jf, sr, ss, jg, jh, eJ, st, su, sv, ji, sw, jj int32
	var sx, jk, sy, sz, eK, jl, jm, jn, eL, sA, jo, sB, jp, sC, sD, eM int32
	var jq, cU, eN, sE, sF, jr, sG, sH, js, sI, sJ, jt, sK, sL, eO, ju int32
	var cV, eP, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, bg, bh, G, H int32
	var I, J, F, jv, sW, jw, jx, jy, sX, jz, eQ, sY, eR, eS, sZ, b0 int32
	var s0, s1, s2, eT, eU, s3, s4, jA, jB, jC, jD, jE, jF, eV, jG, jH int32
	var jI, jJ, eW, s5, s6, s7, jK, s8, bA, cW, eX, s9, ta, eY, eZ, tb int32
	var tc, jL, jM, jN, jO, jP, jQ, e0, td, jR, te, cX, jS, jT, jU, jV int32
	var e1, jW, jX, jY, tf, e2, tg, jZ, j0, cY, th, ti, tj, e3, e4, tk int32
	var tl, j1, j2, j3, j4, j5, j6, e5, tm, j7, tn, cZ, j8, to, j9, tp int32
	var tq, tr, ka, kb, kc, ts, aU, bi, tt, kd, tu, tv, ke, c0, c1, e6 int32
	var bB, b1, kf, kg, b2, kh, ki, kj, kk, kl, km, aV, bj, tw, kn, tx int32
	var ty, ko, c2, c3, e7, bC, c4, tz, tA, kp, kq, kr, tB, tC, ks, c5 int32
	var tD, tE, kt, ku, kv, tF, tG, kw, kx, ky, kz, kA, aW, bk, tH, kB int32
	var tI, tJ, kC, c6, c7, e8, bD, e9, tK, kD, fa, tL, kE, kF, kG, kH int32
	var kI, aX, bl, tM, kJ, tN, tO, kK, c8, c9, fb, bE, tP, tQ, kL, kM int32
	var kN, kO, kP, da, tR, tS, tT, fc, fd, tU, tV, kQ, kR, kS, kT, kU int32
	var kV, fe, tW, kW, tX, db, kX, b3, kY, ff, tY, kZ, bF, k0, fg, dc int32
	var dd, tZ, t0, k1, t1, t2, t3, fh, fi, fj, de, b4, k2, fk, fl, t4 int32
	var df, t5, t6, t7, fm, fn, t8, t9, k3, k4, k5, k6, k7, k8, fo, ua int32
	var k9, ub, dg, la, bG, lb, dh, aY, bH, di, dj, lc, ld, le, fp, uc int32
	var lf, lg, b5, ud, ue, uf, fq, fr, ug, uh, lh, li, lj, lk, ll, lm int32
	var fs, ln, lo, lp, lq, ui, uj, uk, lr, ul, um, ls, b6, ft, lt, un int32
	var uo, fu, fv, up, uq, lu, lv, lw, lx, ly, lz, fw, ur, lA, us, dk int32
	var lB, fx, fy, dl, dm, fz, fA, lC, ut, uu, fB, lD, dn, fC, uv, uw int32
	var ux, lE, lF, do, uy, fD, lG, uz, uA, uB, fE, uC, uD, uE, fF, fG int32
	var uF, uG, lH, lI, lJ, lK, lL, lM, fH, lN, lO, lP, fI, lQ, uH, dp int32
	var lR, uI, b7, lS, uJ, uK, lT, uL, uM, lU, lV, fJ, uN, fK, b8, uO int32
	var uP, uQ, uR, fL, fM, uS, uT, lW, lX, lY, lZ, l3, l4, fN, l5, l6 int32
	var l7, l8, fO, uU, uV, uW, l9, b9, bI, uX, uY, uZ, u0, fP, fQ, u1 int32
	var u2, ma, mb, mc, md, me, mf, fR, mg, mh, mi, mj, ca, mk, u3, ml int32
	var u4, mm, mn, bm, u5, cb, mo, mp, u6, u7, fS, u8, u9, va, fT, fU int32
	var vb, vc, mq, mr, ms, mt, mu, mv, fV, mw, mx, fW, my, mz, vd, fX int32
	var mA, ve, cc, mB, vf, vg, mC, vh, vi, mD, vj, fY, vk, fZ, vl, cd int32
	var vm, vn, vo, vp, f0, f1, vq, vr, mE, mF, mG, mH, mI, mJ, f2, mK int32
	var mL, mM, mN, f3, vs, vt, vu, mO, mP, f4, vv, vw, vx, vy, f5, f6 int32
	var vz, vA, mQ, mR, mS, mT, mU, mV, f7, mW, mX, mY, bJ, f8, vB, mZ int32
	var m0, vC, m1, vD, vE, dq, vF, vG, vH, vI, vJ, vK, f9, ga, vL, vM int32
	var m2, m3, m4, m5, m6, m7, gb, m8, m9, gc, na, nb, vN, gd, nc, vO int32
	var ce, nd, vP, vQ, ne, vR, vS, cf, cg, ge, ch, bK, gf, gg, gh, gi int32
	var vT, vU, vV, vW, vX, gj, gk, vY, vZ, nf, ng, nh, ni, nj, nk, gl int32
	var nl, nm, nn, no, ci, np, v0, v1, cj, nq, gm, v2, nr, bL, ns, gn int32
	var dr, v3, v4, nt, v5, v6, v7, v8, gp, v9, wa, wb, gq, gr, wc, wd int32
	var nu, nv, nw, nx, ny, nz, gs, nA, nB, nC, nD, we, ck, nE, wf, nF int32
	var wg, nG, wh, nH, wi, cl, wj, cm, wk, aK, ds, wl, nI, aZ, wm, bn int32
	var wn, wo, wp, wq, wr, bM, gt, gu, cn, ws, gv, wt, at, aL, dt, wu int32
	var wv, ww, wx, wy, wz, wA, aM, aN, ax, gw, wB, wC, co, wD, wE, wF int32
	var wG, wH, gx, gy, wI, wJ, nJ, nK, nL, nM, nN, nO, gz, nP, nQ, nR int32
	var nS, gA, wK, wL, wM, du, cp, bo, aO, aP, bN, dv, dw, nT, wN, wO int32
	var gB, wP, wQ, wR, gC, gD, wS, wT, nU, nV, nW, nX, nY, nZ, gE, n0 int32
	var n1, n2, n3, wU, cq, n4, wV, wW, n5, wX, dx, dy, dz, cr, dA, n6 int32
	var gF, wY, gG, n7, wZ, n8, w0, dB, w1, cs, n9, ay, gH, w2, oa, ct int32
	var w3, w4, w5, w6, w7, w8, ob, oc, od, gI, w9, xa, cu, xb, dC, xc int32
	var xd, xe, gJ, gK, xf, xg, oe, of, og, oh, oi, oj, gL, ok, ol, om int32
	var on, xh, xi, xj, bp, xk, oo, xl, xm, dD, gM, cv, bq, aQ, br, op int32
	var dE, oq, or, xn, xo, gN, xp, os, xq, xr, dF, ot, cw, bs, au, bt int32
	var gO, dG, ou, ov, ow, bO, ox, xs, xt, gP, gQ, oy, xu, oz, xv, gR int32
	var xw, xx, xy, gS, gT, xz, xA, oA, oB, oC, oD, oE, oF, gU, oG, oH int32
	var oI, oJ, xB, cx, oK, xC, xD, oL, xE, xF, xG, gV, gW, xH, xI, oM int32
	var oN, oO, oP, oQ, oR, gX, oS, oT, oU, oV, xJ, cy, oW, xK, xL, oX int32
	var xM, oY, oZ, xN, o0, o1, o2, o3, o4, o5, o6, o7, xO, gY, xP, xQ int32
	var cz, xR, xS, xT, xU, xV, gZ, g0, xW, xX, o8, o9, pa, pb, pc, pd int32
	var g1, pe, pf, pg, ph, g2, xY, xZ, x0, g3, pi, pj, cA, bu, aR, pk int32
	var az, pl, pm, dH, g4, a0, x1, dI, x2, x3, x4, ai, pn, po, R, aA int32
	var a1, x5, x6, x7, x8, x9, ya, yb, yc, yd, pp, ye, yf, yg, pq, yh int32
	var yi, pr, a2, ps, cB, yj, pt, pu, yk, pv, g5, pw, px, g6, py, pz int32
	var pA, cC, pB, yl, ym, yn, pC, g7, yo, g8, pD, yp, yq, bv, cD, a3 int32
	var O, P, ae, pE, pF, S, aB, a4, yr, ys, yt, yu, yv, yw, yx, yy int32
	var yz, pG, yA, yB, yC, pH, yD, yE, pI, a5, pJ, pK, pL, pM, aj, av int32
	var bw, yF, pN, yG, yH, yI, yJ, yK, yL, yM, yN, pO, ak, aC, bP, yO int32
	var pP, yP, yQ, yR, yS, yT, yU, yV, pQ, al, aD, bQ, yW, pR, yX, yY int32
	var yZ, y0, y1, y2, y3, pS, am, aS, cE, y4, pT, y5, y6, y7, y8, pU int32
	var y9, za, dJ, C, pV, zb, g9, dK, zc, zd, pW, pX, pY, ze, zf, af int32
	var pZ, p0, T, aE, a6, zg, zh, zi, zj, zk, zl, zm, zn, zo, p1, zp int32
	var zq, zr, p2, zs, zt, p3, a7, p4, zu, ha, hb, zv, ag, p5, p6, U int32
	var aF, a8, zw, zx, zy, zz, zA, zB, zC, zD, zE, p7, zF, zG, zH, p8 int32
	var zI, zJ, p9, a9, qa, zK, cF, hc, ba, qb, qc, hd, dL, zL, zM, qd int32
	var qe, qf, zN, zO, qg, zP, he, hf, zQ, qh, zR, dM, hg, bb, qi, qj int32
	var hh, dN, zS, zT, qk, ql, qm, zU, zV, qn, zW, hi, hj, zX, qo, zY int32
	var hk, qp, an, qq, qr, V, aG, bc, zZ, z0, z1, z2, z3, z4, z5, z6 int32
	var z7, qs, z8, z9, Aa, qt, Ab, Ac, qu, bd, qv, Ad, hl, Ae, hm, Af int32
	var Ag, Ah, Ai, qw, Aj, dO, qx, ap, Ak, Al, qy, Am, qz, An, Ao, qA int32
	var Ap, Aq, qB, Ar, As, At, qC, Au, Av, bR, Aw, dP, aq, Ax, Ay, qD int32
	var Az, qE, AA, AB, qF, AC, AD, qG, AE, AF, AG, qH, AH, AI, bS, qI int32
	var AJ, dQ, qJ, ar, AK, AL, qK, AM, qL, AN, AO, qM, AP, AQ, qN, AR int32
	var AS, AT, qO, AU, AV, bT, AW, dR, as, AX, AY, qP, AZ, qQ, A0, A1 int32
	var qR, A2, A3, qS, A4, A5, A6, qT, A7, A8, bU, qU, A9, dS, hn, Ba int32
	var dT, ho, qV, Bb, dU, hp, Bc, dV, hq, hr, Bd, hs, Be, dW, Bf, ht int32
	var Bg, dX, hu, Bh, hv, Bi, dY, Bj, hw, Bk, dZ, Bl, Bm, Bn, qW, Bo int32
	var Bp, Bq, v, w, x, y, z, A, B, cG, cH, cI, cJ, cK, cL, g int32
	var h, i, j, k, l, n, D int32
	var Br, Bs, Bt, Bu, Bv, Bw int64
	hx = 0
	qX = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = l0 + 112
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = l0 + 108
	hy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 35 < uint32(hy-be) {
		d1 = be
		goto F
	}
	hz = be + 36
	if hz <= hy {
		d1 = be
		goto F
	}
	d0 = l0 + 104
	qY = *(*int32)(unsafe.Add(a, uint32(d0)))
	qZ = base.I32_div_s(hz, int32(4))
	hA = be + qZ + 1060
	hB = Fn2581(m, qY, hA)
	a = m.M
	if hB != 0 {
		goto aY
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if hC == 0 {
		goto aZ
	}
	Fn2582(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
G:
	D = -9
c:
	return D
F:
	*(*int32)(unsafe.Add(a, uint32(r))) = d1 + 36
	L = l0 + 104
	q1 = *(*int32)(unsafe.Add(a, uint32(L)))
	d2 = q1 + be
	*(*int64)(unsafe.Add(a, uint32(d2+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d2+24))) = l2
	aH = l0 + 100
	aI = l0 + 92
	d3 = l0 + 96
	ad = l0 + 116
	d4 = l0 + 120
	bx = l0 + 124
	Q = l1
	Y = qX
	Z = be
	aa = d2
	W = hx
	ab = hx
f:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q2 != 14 {
		hH = Q
		hI = W
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if hE == 0 {
		hF = W
		goto U
	}
	d5 = 1
	if uint32(hE) <= uint32((K-hD)>>(uint(d5)%32)) {
		hF = d5
		goto U
	}
	hJ = Q
	hK = 1
	hL = d5
	hM = 0
a0:
	e = hJ
	d6 = hK
	ac = Y
	d = Z
	c = aa
	b = hD
	d7 = hL
	cM = hM
V:
	switch d6 {
	case 0:
		goto a1
	default:
	}
	rs = *(*int32)(unsafe.Add(a, uint32(r)))
	hV = rs + -36
	*(*int32)(unsafe.Add(a, uint32(r))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if hW == -1 {
		jx = cM
		goto W
	}
	rt = *(*int32)(unsafe.Add(a, uint32(c+28)))
	u = e
	s = hV
	X = hW
	hX = rt
	t = b
	E = d7
	ah = cM
a2:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aw + X
	switch hX + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	case 7:
		goto ba
	case 8:
		goto bb
	case 9:
		goto bc
	case 10:
		goto bd
	case 11:
		goto be
	case 12:
		goto bf
	case 13:
		goto bg
	case 14:
		goto bh
	case 15:
		goto bi
	default:
		jy = ah
	}
bj:
	return jy
aY:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = hA
	*(*int32)(unsafe.Add(a, uint32(d0))) = hB
	q0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	d1 = q0
	goto F
T:
	hJ = hH
	hK = 0
	hL = hI
	hM = ab
	goto a0
U:
	hG = Q + 4
	q3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = hG + q3<<2
	hI = hF
	goto T
a:
	e = g
	d6 = 1
	ac = h
	d = i
	c = j
	b = k
	d7 = l
	cM = n
	goto V
t:
	g = cG
	h = cH
	i = cI
	j = cJ
	k = cK
	l = 1
	n = cL
	goto a
b:
	e = v
	d6 = 0
	ac = w
	d = x
	c = y
	b = z
	d7 = A
	cM = B
	goto V
g:
	v = e + 8
	w = f
	x = d
	y = c
	z = b
	A = p
	B = aT
	goto b
bk:
	Bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == Bp {
		goto g
	}
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if Bq != 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bl:
	qW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if qW-b != 2 {
		goto bm
	}
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Bo != 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bn:
	Bm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == Bm {
		goto g
	}
	Bn = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Bn != 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bo:
	Bl = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != Bl {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bp:
	hu = 0
	Bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Bh) {
		dY = hu
		goto H
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 122 < uint32(hv) {
		dY = 0
		goto H
	}
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(hv<<2)+uint32(_consts[18]))))
	if Bi&7 != 0 {
		dY = 1
		goto H
	}
	dY = base.B2i32(hv == 95)
H:
	Bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Bj) <= uint32(b) {
		dZ = hu
		goto I
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(hw) {
		dZ = hu
		goto I
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(hw<<2)+uint32(_consts[18]))))
	if Bk&7 != 0 {
		dZ = 1
		goto I
	}
	dZ = base.B2i32(hw == 95)
I:
	if dZ != dY {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bq:
	hr = 0
	Bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Bd) {
		dW = hr
		goto J
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 122 < uint32(hs) {
		dW = 0
		goto J
	}
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(hs<<2)+uint32(_consts[18]))))
	if Be&7 != 0 {
		dW = 1
		goto J
	}
	dW = base.B2i32(hs == 95)
J:
	Bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Bf) <= uint32(b) {
		dX = hr
		goto K
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(ht) {
		dX = hr
		goto K
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(ht<<2)+uint32(_consts[18]))))
	if Bg&7 != 0 {
		dX = 1
		goto K
	}
	dX = base.B2i32(ht == 95)
K:
	if dX == dW {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
br:
	qV = 0
	Bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Bb) {
		hp = qV
		goto X
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 255 < uint32(dU) {
		goto bs
	}
	if base.B2i32(uint32(dU+-48) < 10)|base.B2i32(uint32(dU|32+-97) < 26) != 0 {
		hp = 1
		goto X
	}
bs:
	hp = base.B2i32(dU == 95)
X:
	Bc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Bc) <= uint32(b) {
		hq = qV
		goto Y
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 255 < uint32(dV) {
		goto bt
	}
	if base.B2i32(uint32(dV+-48) < 10)|base.B2i32(uint32(dV|32+-97) < 26) != 0 {
		hq = 1
		goto Y
	}
bt:
	hq = base.B2i32(dV == 95)
Y:
	if hq != hp {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bu:
	qU = 0
	A9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(A9) {
		hn = qU
		goto Z
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 255 < uint32(dS) {
		goto bv
	}
	if base.B2i32(uint32(dS+-48) < 10)|base.B2i32(uint32(dS|32+-97) < 26) != 0 {
		hn = 1
		goto Z
	}
bv:
	hn = base.B2i32(dS == 95)
Z:
	Ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Ba) <= uint32(b) {
		ho = qU
		goto aa
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 255 < uint32(dT) {
		goto bw
	}
	if base.B2i32(uint32(dT+-48) < 10)|base.B2i32(uint32(dT|32+-97) < 26) != 0 {
		ho = 1
		goto aa
	}
bw:
	ho = base.B2i32(dT == 95)
aa:
	if ho == hn {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bx:
	qI = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(AJ) {
		bT = qI
		goto u
	}
	dQ = 1
	qJ = b + -2
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(qJ))))
	if 1114111 < uint32(ar) {
		qK = 0
		goto by
	}
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[11]))))
	AL = int32(*(*uint16)(unsafe.Add(a, uint32(AK<<8|ar&127<<1)+uint32(_consts[12]))))
	qK = AL
by:
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(qK<<4)+uint32(_consts[17]))))
	if AM&1 != 0 {
		bT = dQ
		goto u
	}
	if 1114111 < uint32(ar) {
		goto bz
	}
	qL = 1
	AN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[11]))))
	AO = int32(*(*uint16)(unsafe.Add(a, uint32(AN<<8|ar&127<<(uint(qL)%32))+uint32(_consts[12]))))
	if 65525 < uint32((AO+-16)&65535) {
		qM = qL
		goto bA
	}
bz:
	qM = 0
bA:
	if qM != 0 {
		bT = dQ
		goto u
	}
	if 1114111 < uint32(ar) {
		qN = 0
		goto bB
	}
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[11]))))
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(AP<<8|ar&127<<1)+uint32(_consts[12]))))
	qN = AQ
bB:
	AR = int32(*(*uint16)(unsafe.Add(a, uint32(qN<<4)+uint32(_consts[17]))))
	if int32(uint32(AR)>>2)&1 != 0 {
		bT = dQ
		goto u
	}
	if 1114111 < uint32(ar) {
		qO = 0
		goto bC
	}
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[11]))))
	AT = int32(*(*uint16)(unsafe.Add(a, uint32(AS<<8|ar&127<<1)+uint32(_consts[12]))))
	qO = AT
bC:
	AU = int32(*(*uint16)(unsafe.Add(a, uint32(qO<<4)+uint32(_consts[17]))))
	if int32(uint32(AU)>>11)&1 != 0 {
		bT = dQ
		goto u
	}
	AV = int32(*(*uint16)(unsafe.Add(a, uint32(qJ))))
	bT = base.B2i32(AV == 95)
u:
	AW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(AW) <= uint32(b) {
		bU = qI
		goto v
	}
	dR = 1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(as) {
		qP = 0
		goto bD
	}
	AX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[11]))))
	AY = int32(*(*uint16)(unsafe.Add(a, uint32(AX<<8|as&127<<1)+uint32(_consts[12]))))
	qP = AY
bD:
	AZ = int32(*(*uint16)(unsafe.Add(a, uint32(qP<<4)+uint32(_consts[17]))))
	if AZ&1 != 0 {
		bU = dR
		goto v
	}
	if 1114111 < uint32(as) {
		goto bE
	}
	qQ = 1
	A0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[11]))))
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(A0<<8|as&127<<(uint(qQ)%32))+uint32(_consts[12]))))
	if 65525 < uint32((A1+-16)&65535) {
		qR = qQ
		goto bF
	}
bE:
	qR = 0
bF:
	if qR != 0 {
		bU = dR
		goto v
	}
	if 1114111 < uint32(as) {
		qS = 0
		goto bG
	}
	A2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[11]))))
	A3 = int32(*(*uint16)(unsafe.Add(a, uint32(A2<<8|as&127<<1)+uint32(_consts[12]))))
	qS = A3
bG:
	A4 = int32(*(*uint16)(unsafe.Add(a, uint32(qS<<4)+uint32(_consts[17]))))
	if int32(uint32(A4)>>2)&1 != 0 {
		bU = dR
		goto v
	}
	if 1114111 < uint32(as) {
		qT = 0
		goto bH
	}
	A5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[11]))))
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(A5<<8|as&127<<1)+uint32(_consts[12]))))
	qT = A6
bH:
	A7 = int32(*(*uint16)(unsafe.Add(a, uint32(qT<<4)+uint32(_consts[17]))))
	if int32(uint32(A7)>>11)&1 != 0 {
		bU = dR
		goto v
	}
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bU = base.B2i32(A8 == 95)
v:
	if bU != bT {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bI:
	qw = 0
	Aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Aj) {
		bR = qw
		goto w
	}
	dO = 1
	qx = b + -2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(qx))))
	if 1114111 < uint32(ap) {
		qy = 0
		goto bJ
	}
	Ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[11]))))
	Al = int32(*(*uint16)(unsafe.Add(a, uint32(Ak<<8|ap&127<<1)+uint32(_consts[12]))))
	qy = Al
bJ:
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(qy<<4)+uint32(_consts[17]))))
	if Am&1 != 0 {
		bR = dO
		goto w
	}
	if 1114111 < uint32(ap) {
		goto bK
	}
	qz = 1
	An = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[11]))))
	Ao = int32(*(*uint16)(unsafe.Add(a, uint32(An<<8|ap&127<<(uint(qz)%32))+uint32(_consts[12]))))
	if 65525 < uint32((Ao+-16)&65535) {
		qA = qz
		goto bL
	}
bK:
	qA = 0
bL:
	if qA != 0 {
		bR = dO
		goto w
	}
	if 1114111 < uint32(ap) {
		qB = 0
		goto bM
	}
	Ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[11]))))
	Aq = int32(*(*uint16)(unsafe.Add(a, uint32(Ap<<8|ap&127<<1)+uint32(_consts[12]))))
	qB = Aq
bM:
	Ar = int32(*(*uint16)(unsafe.Add(a, uint32(qB<<4)+uint32(_consts[17]))))
	if int32(uint32(Ar)>>2)&1 != 0 {
		bR = dO
		goto w
	}
	if 1114111 < uint32(ap) {
		qC = 0
		goto bN
	}
	As = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[11]))))
	At = int32(*(*uint16)(unsafe.Add(a, uint32(As<<8|ap&127<<1)+uint32(_consts[12]))))
	qC = At
bN:
	Au = int32(*(*uint16)(unsafe.Add(a, uint32(qC<<4)+uint32(_consts[17]))))
	if int32(uint32(Au)>>11)&1 != 0 {
		bR = dO
		goto w
	}
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(qx))))
	bR = base.B2i32(Av == 95)
w:
	Aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Aw) <= uint32(b) {
		bS = qw
		goto x
	}
	dP = 1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(aq) {
		qD = 0
		goto bO
	}
	Ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[11]))))
	Ay = int32(*(*uint16)(unsafe.Add(a, uint32(Ax<<8|aq&127<<1)+uint32(_consts[12]))))
	qD = Ay
bO:
	Az = int32(*(*uint16)(unsafe.Add(a, uint32(qD<<4)+uint32(_consts[17]))))
	if Az&1 != 0 {
		bS = dP
		goto x
	}
	if 1114111 < uint32(aq) {
		goto bP
	}
	qE = 1
	AA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[11]))))
	AB = int32(*(*uint16)(unsafe.Add(a, uint32(AA<<8|aq&127<<(uint(qE)%32))+uint32(_consts[12]))))
	if 65525 < uint32((AB+-16)&65535) {
		qF = qE
		goto bQ
	}
bP:
	qF = 0
bQ:
	if qF != 0 {
		bS = dP
		goto x
	}
	if 1114111 < uint32(aq) {
		qG = 0
		goto bR
	}
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[11]))))
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(AC<<8|aq&127<<1)+uint32(_consts[12]))))
	qG = AD
bR:
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(qG<<4)+uint32(_consts[17]))))
	if int32(uint32(AE)>>2)&1 != 0 {
		bS = dP
		goto x
	}
	if 1114111 < uint32(aq) {
		qH = 0
		goto bS
	}
	AF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[11]))))
	AG = int32(*(*uint16)(unsafe.Add(a, uint32(AF<<8|aq&127<<1)+uint32(_consts[12]))))
	qH = AG
bS:
	AH = int32(*(*uint16)(unsafe.Add(a, uint32(qH<<4)+uint32(_consts[17]))))
	if int32(uint32(AH)>>11)&1 != 0 {
		bS = dP
		goto x
	}
	AI = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bS = base.B2i32(AI == 95)
x:
	if bS == bR {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bT:
	Ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != Ai {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bU:
	hm = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hm
		goto a
	}
	Af = *(*int32)(unsafe.Add(a, uint32(q)))
	Ag = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	Ah = Fn8308(m, Af, Ag)
	a = m.M
	if Ah == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hm
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hm
	goto b
bV:
	hl = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hl
		goto a
	}
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Ae == 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hl
		goto a
	}
	v = q
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hl
	goto b
bW:
	if uint32(b) < uint32(K) {
		goto bX
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bY:
	hk = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hk
		goto a
	}
	qp = 8
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	qq = 1
	qr = qq << (uint(an) % 32)
	V = e + qp
	aG = qq
i:
	bc = V + 4
	zZ = *(*int32)(unsafe.Add(a, uint32(V)))
	switch zZ {
	case 0:
		goto bZ
	default:
		qu = 0
	case 8:
		goto b0
	case 9:
		goto b1
	case 10:
		goto b2
	case 16:
		goto b3
	case 21:
		goto b4
	case 22:
		goto b5
	case 42:
		goto b6
	}
b7:
	bd = qu
j:
	if bd == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hk
		goto a
	}
	qv = 2
	Ad = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + Ad<<(uint(qv)%32)
	w = f
	x = d
	y = c
	z = b + qv
	A = p
	B = hk
	goto b
b8:
	hi = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hi
		goto a
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 127 < uint32(hj) {
		qo = hj
		goto b9
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[10]))))
	qo = zX
b9:
	zY = *(*int32)(unsafe.Add(a, uint32(q)))
	if qo != zY {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hi
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hi
	goto b
ca:
	hh = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hh
		goto a
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(dN) {
		qk = 0
		goto cb
	}
	zS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dN)>>6)&67108862)+uint32(_consts[11]))))
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(zS<<8|dN&127<<1)+uint32(_consts[12]))))
	qk = zT
cb:
	ql = qk << 4
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[13])))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+uint32(_consts[14]))))
	if zU&64 == 0 {
		goto cc
	}
	zV = *(*int32)(unsafe.Add(a, uint32(qm&65535<<2)+uint32(_consts[15])))
	qn = zV
cd:
	zW = *(*int32)(unsafe.Add(a, uint32(q)))
	if qn != zW {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hh
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hh
	goto b
ce:
	dM = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = dM
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if hg == bb {
		goto ab
	}
	if 255 < uint32(bb) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = dM
		goto a
	}
	if uint32(bb+-65) < 26 {
		goto cf
	}
	qi = bb
cg:
	if qi == hg {
		goto ab
	}
	if uint32(bb+-97) < 26 {
		goto ch
	}
	qj = bb
ci:
	if qj != hg {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = dM
		goto a
	}
ab:
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = dM
	goto b
cj:
	he = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = he
		goto a
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 127 < uint32(hf) {
		qh = hf
		goto ck
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[10]))))
	qh = zQ
ck:
	zR = *(*int32)(unsafe.Add(a, uint32(q)))
	if qh == zR {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = he
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = he
	goto b
cl:
	hd = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hd
		goto a
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(dL) {
		qd = 0
		goto cm
	}
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dL)>>6)&67108862)+uint32(_consts[11]))))
	zM = int32(*(*uint16)(unsafe.Add(a, uint32(zL<<8|dL&127<<1)+uint32(_consts[12]))))
	qd = zM
cm:
	qe = qd << 4
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[13])))
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[14]))))
	if zN&64 == 0 {
		goto cn
	}
	zO = *(*int32)(unsafe.Add(a, uint32(qf&65535<<2)+uint32(_consts[15])))
	qg = zO
co:
	zP = *(*int32)(unsafe.Add(a, uint32(q)))
	if qg == zP {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hd
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hd
	goto b
cp:
	cF = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if hc == ba {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
	if 255 < uint32(ba) {
		goto cq
	}
	if uint32(ba+-65) < 26 {
		goto cr
	}
	qb = ba
cs:
	if qb == hc {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
	if uint32(ba+-97) < 26 {
		goto ct
	}
	qc = ba
cu:
	if qc == hc {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
cq:
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = cF
	goto b
cv:
	ha = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ha
		goto a
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 127 < uint32(hb) {
		ag = hb
		goto cw
	}
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[10]))))
	ag = zv
cw:
	p5 = 1
	p6 = p5 << (uint(ag) % 32)
	U = e + 8
	aF = p5
k:
	a8 = U + 4
	zw = *(*int32)(unsafe.Add(a, uint32(U)))
	switch zw {
	case 0:
		goto cx
	default:
		p9 = 0
	case 8:
		goto cy
	case 9:
		goto cz
	case 10:
		goto cA
	case 16:
		goto cB
	case 21:
		goto cC
	case 22:
		goto cD
	case 42:
		goto cE
	}
cF:
	a9 = p9
l:
	if a9 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ha
		goto a
	}
	qa = 2
	zK = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + zK<<(uint(qa)%32)
	w = f
	x = d
	y = c
	z = b + qa
	A = p
	B = ha
	goto b
cG:
	g9 = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = g9
		goto a
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(dK) {
		pW = 0
		goto cH
	}
	zc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dK)>>6)&67108862)+uint32(_consts[11]))))
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(zc<<8|dK&127<<1)+uint32(_consts[12]))))
	pW = zd
cH:
	pX = pW << 4
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[13])))
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+uint32(_consts[14]))))
	if ze&64 == 0 {
		goto cI
	}
	zf = *(*int32)(unsafe.Add(a, uint32(pY&65535<<2)+uint32(_consts[15])))
	af = zf
cJ:
	pZ = 1
	p0 = pZ << (uint(af) % 32)
	T = e + 8
	aE = pZ
m:
	a6 = T + 4
	zg = *(*int32)(unsafe.Add(a, uint32(T)))
	switch zg {
	case 0:
		goto cK
	default:
		p3 = 0
	case 8:
		goto cL
	case 9:
		goto cM
	case 10:
		goto cN
	case 16:
		goto cO
	case 21:
		goto cP
	case 22:
		goto cQ
	case 42:
		goto cR
	}
cS:
	a7 = p3
n:
	if a7 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = g9
		goto a
	}
	p4 = 2
	zu = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + zu<<(uint(p4)%32)
	w = f
	x = d
	y = c
	z = b + p4
	A = p
	B = g9
	goto b
cT:
	bv = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = bv
		goto a
	}
	cD = e + 8
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 255 < uint32(a3) {
		ae = a3
		goto cU
	}
	if uint32(a3+-65) < 26 {
		goto cV
	}
	O = a3
cW:
	if uint32(a3+-97) < 26 {
		goto cX
	}
	P = a3
cY:
	if O != P {
		goto cZ
	}
	ae = O
cU:
	pE = 1
	pF = pE << (uint(ae) % 32)
	S = cD
	aB = pE
o:
	a4 = S + 4
	yr = *(*int32)(unsafe.Add(a, uint32(S)))
	switch yr {
	case 0:
		goto c0
	default:
		pI = 0
	case 8:
		goto c1
	case 9:
		goto c2
	case 10:
		goto c3
	case 16:
		goto c4
	case 21:
		goto c5
	case 22:
		goto c6
	case 42:
		goto c7
	}
c8:
	a5 = pI
p:
	C = a5
d:
	if C == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = bv
		goto a
	}
	pV = 2
	zb = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + zb<<(uint(pV)%32)
	w = f
	x = d
	y = c
	z = b + pV
	A = p
	B = bv
	goto b
c9:
	yq = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + yq<<2
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
ac:
	dH = pi
	g4 = pj
	a0 = pk
ad:
	switch g4 {
	case 0:
		goto da
	default:
	}
	yn = *(*int32)(unsafe.Add(a, uint32(a0)))
	g4 = 0
	a0 = a0 + yn<<2
	goto ad
db:
	gY = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = gY
	xP = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if xQ == 0 {
		g3 = c
		goto ae
	}
	if gY < 0 {
		g3 = c
		goto ae
	}
	cz = gY<<2 + 4
	xR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(xR-xS) < uint32(cz) {
		goto dc
	}
	xT = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	pg = c
	ph = xT
dd:
	g2 = l0 + 112
	if cz == 0 {
		goto de
	}
	xY = *(*int32)(unsafe.Add(a, uint32(g2)))
	xZ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, ph+xY, xZ, cz)
de:
	x0 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = x0 + cz
	g3 = pg
ae:
	pi = e
	pj = 0
	cA = f
	bu = d
	aR = g3
	pk = q
	az = b
	pl = p
	pm = N
	goto ac
af:
	xO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = xO - o3<<2 + -4
	cG = o2
	cH = o4
	cI = o5
	cJ = o6
	cK = o7
	cL = 0
	goto t
df:
	oY = 0
	oZ = 1
	xN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if xN == oY {
		g = dD
		h = cv
		i = bq
		j = aQ
		k = dE
		l = oZ
		n = oY
		goto a
	}
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if o1 < o0 {
		g = dD
		h = cv
		i = bq
		j = aQ
		k = dE
		l = oZ
		n = o0
		goto a
	}
	o2 = dD
	o3 = o1
	o4 = cv
	o5 = bq
	o6 = aQ
	o7 = dE
	goto af
ag:
	xJ = *(*int32)(unsafe.Add(a, uint32(br)))
	cy = oU + gN
	oW = 24
	xK = *(*int32)(unsafe.Add(a, uint32(oV+oW)))
	*(*int32)(unsafe.Add(a, uint32(cy+oW))) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = xL + 36
	*(*int32)(unsafe.Add(a, uint32(cy+28))) = 9
	*(*int32)(unsafe.Add(a, uint32(cy+32))) = bq
	oX = 2
	*(*int32)(unsafe.Add(a, uint32(cy+16))) = br + xJ<<(uint(oX)%32)
	xM = *(*int32)(unsafe.Add(a, uint32(br)))
	Q = br + xM<<(uint(oX)%32)
	Y = cv
	Z = gN
	aa = cy
	W = oq
	ab = or
	goto f
dg:
	xF = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gV = xG + 36
	if gV <= xF {
		gX = 0
		goto dh
	}
	gW = l0 + 104
	xH = *(*int32)(unsafe.Add(a, uint32(gW)))
	xI = base.I32_div_s(gV, int32(4))
	oM = gV + xI + 1024
	oN = Fn2581(m, xH, oM)
	a = m.M
	if oN != 0 {
		goto di
	}
	oO = *(*int32)(unsafe.Add(a, uint32(gW)))
	if oO == 0 {
		goto dj
	}
	Fn2582(m, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
dj:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oP
	oQ = oP
	oR = -9
dk:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oQ
	gX = oR
dh:
	if gX < 0 {
		D = gX
		goto c
	}
	oS = *(*int32)(unsafe.Add(a, uint32(L)))
	if bq == -1 {
		goto dl
	}
	oT = oS + bq
dm:
	oU = oS
	oV = oT
	goto ag
ah:
	ow = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if gO < ow {
		goto dn
	}
	bO = ot
	ox = gO
do:
	if uint32(K) <= uint32(bO) {
		goto dp
	}
	xs = *(*int32)(unsafe.Add(a, uint32(au+4)))
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	if xs == xt {
		goto dq
	}
dp:
	gP = ox + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gP
	if ow <= gP {
		bO = bO + -2
		ox = gP
		goto do
	}
dn:
	gQ = 0
	oy = 1
	xu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if xu == gQ {
		g = dF
		h = cw
		i = bs
		j = au
		k = dG
		l = oy
		n = gQ
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(au+8)))
	if oz <= -1 {
		g = dF
		h = cw
		i = bs
		j = au
		k = dG
		l = oy
		n = gQ
		goto a
	}
	o2 = dF
	o3 = oz
	o4 = cw
	o5 = bs
	o6 = au
	o7 = dG
	goto af
dr:
	os = 4
	xq = *(*int32)(unsafe.Add(a, uint32(oo+os)))
	*(*int32)(unsafe.Add(a, uint32(bp+os))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(bp)))
	dF = e
	ot = ct
	cw = f
	bs = d
	au = bp
	bt = q
	gO = xr
	dG = b
	ou = gH
	ov = dB
	goto ah
ai:
	xn = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if op < xn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	*(*int32)(unsafe.Add(a, uint32(aQ+20))) = gM
	*(*int32)(unsafe.Add(a, uint32(aQ+16))) = br
	xo = *(*int32)(unsafe.Add(a, uint32(ao)))
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(xo-gN) < 36 {
		goto dg
	}
	xp = *(*int32)(unsafe.Add(a, uint32(L)))
	oU = xp
	oV = aQ
	goto ag
L:
	gI = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = gI
	w9 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = w9
	xa = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if xa == 0 {
		bp = ay
		goto aj
	}
	if gI < 0 {
		bp = ay
		goto aj
	}
	cu = gI<<2 + 4
	xb = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dC = l0 + 112
	xc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if uint32(cu) <= uint32(xb-xc) {
		om = ay
		on = n9
		goto ds
	}
	xd = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xe = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gJ = xe + cu
	if gJ <= xd {
		gL = 0
		goto dt
	}
	gK = l0 + 104
	xf = *(*int32)(unsafe.Add(a, uint32(gK)))
	xg = base.I32_div_s(gJ, int32(4))
	oe = gJ + xg + 1024
	of = Fn2581(m, xf, oe)
	a = m.M
	if of != 0 {
		goto du
	}
	og = *(*int32)(unsafe.Add(a, uint32(gK)))
	if og == 0 {
		goto dv
	}
	Fn2582(m, og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
dv:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oh
	oi = oh
	oj = -9
dw:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oi
	gL = oj
dt:
	if gL < 0 {
		D = gL
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto dx
	}
	ol = ok + d
dy:
	om = ol
	on = ok
ds:
	if cu == 0 {
		goto dz
	}
	xh = *(*int32)(unsafe.Add(a, uint32(dC)))
	xi = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, on+xh, xi, cu)
dz:
	xj = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = xj + cu
	bp = om
aj:
	xk = *(*int32)(unsafe.Add(a, uint32(q)))
	oo = q + xk<<2
	xl = *(*int32)(unsafe.Add(a, uint32(oo)))
	if xl == 16 {
		goto dr
	}
	xm = *(*int32)(unsafe.Add(a, uint32(bp)))
	dD = e
	gM = ct
	cv = f
	bq = d
	aQ = bp
	br = q
	op = xm
	dE = b
	oq = gH
	or = dB
	goto ai
ak:
	g = ob
	h = f
	i = d
	j = oc
	k = od
	l = 0
	n = 1
	goto a
dA:
	n8 = 1
	w0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if w0 <= (K-b)>>(uint(n8)%32) {
		goto dB
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = n8
	n = 0
	goto a
al:
	n6 = 0
	gF = 1
	wY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if wY == n6 {
		g = dx
		h = dy
		i = dz
		j = cr
		k = dA
		l = gF
		n = n6
		goto a
	}
	gG = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(cr+8)))
	if n7 < gG {
		g = dx
		h = dy
		i = dz
		j = cr
		k = dA
		l = gF
		n = gG
		goto a
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = wZ - n7<<2 + -4
	g = dx
	h = dy
	i = dz
	j = cr
	k = dA
	l = gF
	n = gG
	goto a
C:
	nT = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if nT == 2147483647 {
		goto dC
	}
	wN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if nT < wN {
		dx = du
		dy = cp
		dz = bo
		cr = aO
		dA = bN
		goto al
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO+20))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO+16))) = aP
	wO = *(*int32)(unsafe.Add(a, uint32(ao)))
	gB = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(wO-gB) < 36 {
		goto dD
	}
	wP = *(*int32)(unsafe.Add(a, uint32(L)))
	n2 = wP
	n3 = aO
dE:
	wU = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = n2 + gB
	n4 = 24
	wV = *(*int32)(unsafe.Add(a, uint32(n3+n4)))
	*(*int32)(unsafe.Add(a, uint32(cq+n4))) = wV
	wW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = wW + 36
	*(*int32)(unsafe.Add(a, uint32(cq+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(cq+32))) = bo
	n5 = 2
	*(*int32)(unsafe.Add(a, uint32(cq+16))) = aP + wU<<(uint(n5)%32)
	wX = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aP + wX<<(uint(n5)%32)
	Y = cp
	Z = gB
	aa = cq
	W = dv
	ab = dw
	goto f
M:
	gw = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = gw
	wB = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if wC == 0 {
		du = e
		cp = f
		bo = d
		aO = at
		aP = q
		bN = aL
		dv = bM
		dw = dt
		goto C
	}
	if gw < 0 {
		du = e
		cp = f
		bo = d
		aO = at
		aP = q
		bN = aL
		dv = bM
		dw = dt
		goto C
	}
	co = gw<<2 + 4
	wD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(wD-wE) < uint32(co) {
		goto dF
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nR = at
	nS = wF
dG:
	gA = l0 + 112
	if co == 0 {
		goto dH
	}
	wK = *(*int32)(unsafe.Add(a, uint32(gA)))
	wL = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, nS+wK, wL, co)
dH:
	wM = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = wM + co
	du = e
	cp = f
	bo = d
	aO = nR
	aP = q
	bN = aL
	dv = bM
	dw = dt
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	ob = aM
	oc = aN
	od = ax
	goto ak
dI:
	bM = 1
	gt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if gt <= (K-b)>>(uint(bM)%32) {
		goto dJ
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = bM
	n = 0
	goto a
dK:
	nH = 1
	wi = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b+wi<<(uint(nH)%32)) <= uint32(K) {
		goto dL
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = nH
	n = 0
	goto a
dM:
	cj = c + 4
	nq = l0 + 124
	gm = *(*int32)(unsafe.Add(a, uint32(nq)))
	if gm == 0 {
		goto dN
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(gm+20)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = v2
	bL = gm
dO:
	ns = l0 + 120
	gn = *(*int32)(unsafe.Add(a, uint32(ns)))
	if gn == 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(gn+16))) = bL
dP:
	*(*int32)(unsafe.Add(a, uint32(bL+20))) = gn
	*(*int32)(unsafe.Add(a, uint32(bL+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ns))) = bL
	dr = bL
dQ:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dr
	if dr == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = -1
	v3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(v3+4))) = q
	v4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	nt = l0 + 116
	v5 = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(v4+12))) = v5
	v6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(v6+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	v7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(nt))) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	gp = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(v8-gp) < 36 {
		goto dR
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nC = v9
	nD = c
dS:
	we = *(*int32)(unsafe.Add(a, uint32(q)))
	ck = nC + gp
	nE = 24
	wf = *(*int32)(unsafe.Add(a, uint32(nD+nE)))
	*(*int32)(unsafe.Add(a, uint32(ck+nE))) = wf
	nF = l0 + 112
	wg = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = wg + 36
	*(*int32)(unsafe.Add(a, uint32(ck+28))) = 7
	*(*int32)(unsafe.Add(a, uint32(ck+32))) = d
	nG = 2
	*(*int32)(unsafe.Add(a, uint32(ck+16))) = q + we<<(uint(nG)%32)
	wh = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = q + wh<<(uint(nG)%32)
	Y = f
	Z = gp
	aa = ck
	W = p
	ab = N
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(bK+20))) = gg
	*(*int32)(unsafe.Add(a, uint32(bK+16))) = cf
	vT = *(*int32)(unsafe.Add(a, uint32(gf+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = vT
	vU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(vU-cg) < 36 {
		goto dT
	}
	vV = *(*int32)(unsafe.Add(a, uint32(L)))
	nn = vV
	no = bK
dU:
	ci = nn + cg
	*(*int32)(unsafe.Add(a, uint32(ci+16))) = cf
	np = 24
	v0 = *(*int32)(unsafe.Add(a, uint32(no+np)))
	*(*int32)(unsafe.Add(a, uint32(ci+np))) = v0
	*(*int32)(unsafe.Add(a, uint32(ci+32))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci+28))) = 3
	v1 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v1 + 36
	Q = cf
	Y = ge
	Z = cg
	aa = ci
	W = gh
	ab = gi
	goto f
dV:
	mm = c + 4
	mn = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mn
	if mn != 0 {
		goto dW
	}
	return -2
dX:
	lE = c + 4
	lF = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lF
	if lF != 0 {
		goto dY
	}
	return -2
O:
	lC = dl + 4
	ut = *(*int32)(unsafe.Add(a, uint32(lC)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = uu
	fB = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = fB + 20
	dn = *(*int32)(unsafe.Add(a, uint32(lD)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+16)))
	if fC == 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fC+20))) = dn
d0:
	if dn == 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dn+16))) = fC
d1:
	uv = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = uv
	*(*int32)(unsafe.Add(a, uint32(bx))) = fB
	uw = *(*int32)(unsafe.Add(a, uint32(dm)))
	ux = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = dm + uw<<2 + 4
	w = fx
	x = fy
	y = dl
	z = ux
	A = fz
	B = fA
	goto b
am:
	ld = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	if lb < ld {
		goto an
	}
	if ld == 2147483647 {
		goto an
	}
	fx = dh
	fy = bG
	dl = aY
	dm = bH
	fz = di
	fA = dj
	goto O
ao:
	t4 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if t4 <= fh {
		bG = fj
		lb = fh
		dh = fi
		aY = de
		bH = b4
		di = fk
		dj = fl
		lc = 0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(de+20))) = k2
	*(*int32)(unsafe.Add(a, uint32(de+16))) = b4
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	t5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 35 < uint32(t5-df) {
		k9 = df
		goto d2
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fm = t7 + 36
	if fm <= t6 {
		fo = 0
		goto d3
	}
	fn = l0 + 104
	t8 = *(*int32)(unsafe.Add(a, uint32(fn)))
	t9 = base.I32_div_s(fm, int32(4))
	k3 = fm + t9 + 1024
	k4 = Fn2581(m, t8, k3)
	a = m.M
	if k4 != 0 {
		goto d4
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if k5 == 0 {
		goto d5
	}
	Fn2582(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
d5:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = k6
	k7 = k6
	k8 = -9
d6:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = k7
	fo = k8
d3:
	if fo < 0 {
		D = fo
		goto c
	}
	ua = *(*int32)(unsafe.Add(a, uint32(r)))
	k9 = ua
d2:
	*(*int32)(unsafe.Add(a, uint32(r))) = k9 + 36
	ub = *(*int32)(unsafe.Add(a, uint32(L)))
	dg = ub + df
	*(*int32)(unsafe.Add(a, uint32(dg+32))) = fj
	*(*int64)(unsafe.Add(a, uint32(dg+24))) = 60129542144
	la = b4 + 12
	*(*int32)(unsafe.Add(a, uint32(dg+16))) = la
	Q = la
	Y = fi
	Z = df
	aa = dg
	W = fk
	ab = fl
	goto f
d7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	b3 = c + 4
	kY = l0 + 124
	ff = *(*int32)(unsafe.Add(a, uint32(kY)))
	if ff == 0 {
		goto d8
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ff+20)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = tY
	bF = ff
d9:
	k0 = l0 + 120
	fg = *(*int32)(unsafe.Add(a, uint32(k0)))
	if fg == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fg+16))) = bF
ea:
	*(*int32)(unsafe.Add(a, uint32(bF+20))) = fg
	*(*int32)(unsafe.Add(a, uint32(bF+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k0))) = bF
	dc = bF
eb:
	*(*int32)(unsafe.Add(a, uint32(b3))) = dc
	if dc == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = -1
	dd = 0
	tZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(tZ+4))) = dd
	t0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k1 = l0 + 116
	t1 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(t0+12))) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(t2+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	t3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = t3
	fh = dd
	fi = f
	fj = d
	de = c
	b4 = q
	k2 = b
	fk = p
	fl = N
	goto ao
ec:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	kP = l0 + 112
	da = *(*int32)(unsafe.Add(a, uint32(kP)))
	tR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(tR-da) {
		kW = da
		goto ed
	}
	tS = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tT = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fc = tT + 36
	if fc <= tS {
		fe = 0
		goto ee
	}
	fd = l0 + 104
	tU = *(*int32)(unsafe.Add(a, uint32(fd)))
	tV = base.I32_div_s(fc, int32(4))
	kQ = fc + tV + 1024
	kR = Fn2581(m, tU, kQ)
	a = m.M
	if kR != 0 {
		goto ef
	}
	kS = *(*int32)(unsafe.Add(a, uint32(fd)))
	if kS == 0 {
		goto eg
	}
	Fn2582(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
eg:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = kT
	kU = kT
	kV = -9
eh:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = kU
	fe = kV
ee:
	if fe < 0 {
		D = fe
		goto c
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	kW = tW
ed:
	*(*int32)(unsafe.Add(a, uint32(kP))) = kW + 36
	tX = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	db = tX + da
	*(*int32)(unsafe.Add(a, uint32(db+32))) = d
	*(*int64)(unsafe.Add(a, uint32(db+24))) = 68719476736
	kX = e + 8
	*(*int32)(unsafe.Add(a, uint32(db+16))) = kX
	Q = kX
	Y = f
	Z = da
	aa = db
	W = p
	ab = N
	goto f
ei:
	aX = 1
	bl = 0
	tM = *(*int32)(unsafe.Add(a, uint32(q)))
	kJ = tM << (uint(aX) % 32)
	tN = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tN <= kJ {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	kK = tO + kJ<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if c8 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(kK+4)))
	if c9 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	if uint32(c9) < uint32(c8) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	if uint32(c9) <= uint32(c8) {
		kO = b
		goto ej
	}
	fb = c8
	bE = b
ek:
	if uint32(K) <= uint32(bE) {
		g = e
		h = f
		i = d
		j = c
		k = bE
		l = aX
		n = bl
		goto a
	}
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if tP != tQ {
		g = e
		h = f
		i = d
		j = c
		k = bE
		l = aX
		n = bl
		goto a
	}
	kL = 2
	kM = bE + kL
	kN = fb + kL
	if uint32(kN) < uint32(c9) {
		fb = kN
		bE = kM
		goto ek
	}
	kO = kM
ej:
	v = e + 8
	w = f
	x = d
	y = c
	z = kO
	A = aX
	B = bl
	goto b
el:
	aW = 1
	bk = 0
	tH = *(*int32)(unsafe.Add(a, uint32(q)))
	kB = tH << (uint(aW) % 32)
	tI = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tI <= kB {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	kC = tJ + kB<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if c6 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(kC+4)))
	if c7 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	if uint32(c7) < uint32(c6) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	if uint32(c7) <= uint32(c6) {
		kI = b
		goto em
	}
	e8 = c6
	bD = b
en:
	if uint32(K) <= uint32(bD) {
		g = e
		h = f
		i = d
		j = c
		k = bD
		l = aW
		n = bk
		goto a
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if 127 < uint32(e9) {
		kD = e9
		goto eo
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[10]))))
	kD = tK
eo:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if 127 < uint32(fa) {
		kE = fa
		goto ep
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[10]))))
	kE = tL
ep:
	if kD != kE {
		g = e
		h = f
		i = d
		j = c
		k = bD
		l = aW
		n = bk
		goto a
	}
	kF = 2
	kG = bD + kF
	kH = e8 + kF
	if uint32(kH) < uint32(c7) {
		e8 = kH
		bD = kG
		goto en
	}
	kI = kG
em:
	v = e + 8
	w = f
	x = d
	y = c
	z = kI
	A = aW
	B = bk
	goto b
eq:
	aV = 1
	bj = 0
	tw = *(*int32)(unsafe.Add(a, uint32(q)))
	kn = tw << (uint(aV) % 32)
	tx = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tx <= kn {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	ty = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ko = ty + kn<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if c2 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ko+4)))
	if c3 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	if uint32(c3) < uint32(c2) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	if uint32(c3) <= uint32(c2) {
		kA = b
		goto er
	}
	e7 = c2
	bC = b
es:
	if uint32(K) <= uint32(bC) {
		g = e
		h = f
		i = d
		j = c
		k = bC
		l = aV
		n = bj
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if 1114111 < uint32(c4) {
		kp = 0
		goto et
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c4)>>6)&67108862)+uint32(_consts[11]))))
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(tz<<8|c4&127<<1)+uint32(_consts[12]))))
	kp = tA
et:
	kq = kp << 4
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[13])))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[14]))))
	if tB&64 == 0 {
		goto eu
	}
	tC = *(*int32)(unsafe.Add(a, uint32(kr&65535<<2)+uint32(_consts[15])))
	ks = tC
ev:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	if 1114111 < uint32(c5) {
		kt = 0
		goto ew
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c5)>>6)&67108862)+uint32(_consts[11]))))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(tD<<8|c5&127<<1)+uint32(_consts[12]))))
	kt = tE
ew:
	ku = kt << 4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[13])))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[14]))))
	if tF&64 == 0 {
		goto ex
	}
	tG = *(*int32)(unsafe.Add(a, uint32(kv&65535<<2)+uint32(_consts[15])))
	kw = tG
ey:
	if ks != kw {
		g = e
		h = f
		i = d
		j = c
		k = bC
		l = aV
		n = bj
		goto a
	}
	kx = 2
	ky = bC + kx
	kz = e7 + kx
	if uint32(kz) < uint32(c3) {
		e7 = kz
		bC = ky
		goto es
	}
	kA = ky
er:
	v = e + 8
	w = f
	x = d
	y = c
	z = kA
	A = aV
	B = bj
	goto b
ez:
	aU = 1
	bi = 0
	tt = *(*int32)(unsafe.Add(a, uint32(q)))
	kd = tt << (uint(aU) % 32)
	tu = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tu <= kd {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ke = tv + kd<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if c0 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ke+4)))
	if c1 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	if uint32(c1) < uint32(c0) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	if uint32(c1) <= uint32(c0) {
		km = b
		goto eA
	}
	e6 = c0
	bB = b
eB:
	if uint32(K) <= uint32(bB) {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = aU
		n = bi
		goto a
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if 255 < uint32(b1) {
		kg = b1
		goto eC
	}
	if uint32(b1+-65) < 26 {
		goto eD
	}
	kf = b1
eE:
	kg = kf
eC:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if 255 < uint32(b2) {
		ki = b2
		goto eF
	}
	if uint32(b2+-65) < 26 {
		goto eG
	}
	kh = b2
eH:
	ki = kh
eF:
	if kg != ki {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = aU
		n = bi
		goto a
	}
	kj = 2
	kk = bB + kj
	kl = e6 + kj
	if uint32(kl) < uint32(c1) {
		e6 = kl
		bB = kk
		goto eB
	}
	km = kk
eA:
	v = e + 8
	w = f
	x = d
	y = c
	z = km
	A = aU
	B = bi
	goto b
eI:
	to = *(*int32)(unsafe.Add(a, uint32(q)))
	j9 = to << 1
	tp = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if j9 < tp {
		goto eJ
	}
	tq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = q + tq<<2
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
eK:
	e2 = 1
	tg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(jZ) <= uint32((b-tg)>>(uint(e2)%32)) {
		goto eL
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = e2
	n = 0
	goto a
ap:
	tf = *(*int32)(unsafe.Add(a, uint32(e1)))
	v = e1 + tf<<2
	w = jT
	x = jU
	y = jV
	z = jW
	A = jX
	B = jY
	goto b
eM:
	sX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32((b-sX)>>1) < uint32(jz) {
		jT = f
		jU = d
		jV = c
		e1 = q
		jW = b
		jX = p
		jY = N
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - jz<<1
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = eQ
	sY = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = sY
	eR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	eS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	sZ = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if sZ == 0 {
		bA = eS
		cW = c
		eX = eR
		goto aq
	}
	if eQ < 0 {
		bA = eS
		cW = c
		eX = eR
		goto aq
	}
	b0 = eQ<<2 + 4
	if uint32(eR-eS) < uint32(b0) {
		goto eN
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	jI = s0
	jJ = c
eO:
	eW = l0 + 112
	if b0 == 0 {
		goto eP
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(eW)))
	s6 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, jI+s5, s6, b0)
eP:
	s7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	jK = s7 + b0
	*(*int32)(unsafe.Add(a, uint32(eW))) = jK
	s8 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	bA = jK
	cW = jJ
	eX = s8
aq:
	*(*int32)(unsafe.Add(a, uint32(cW+20))) = b
	*(*int32)(unsafe.Add(a, uint32(cW+16))) = q
	if 35 < uint32(eX-bA) {
		jR = bA
		goto eQ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	ta = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eY = ta + 36
	if eY <= s9 {
		e0 = 0
		goto eR
	}
	eZ = l0 + 104
	tb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	tc = base.I32_div_s(eY, int32(4))
	jL = eY + tc + 1024
	jM = Fn2581(m, tb, jL)
	a = m.M
	if jM != 0 {
		goto eS
	}
	jN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if jN == 0 {
		goto eT
	}
	Fn2582(m, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
eT:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jO
	jP = jO
	jQ = -9
eU:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = jP
	e0 = jQ
eR:
	if e0 < 0 {
		D = e0
		goto c
	}
	td = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	jR = td
eQ:
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jR + 36
	te = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	cX = te + bA
	*(*int32)(unsafe.Add(a, uint32(cX+32))) = d
	*(*int64)(unsafe.Add(a, uint32(cX+24))) = 55834574848
	jS = e + 12
	*(*int32)(unsafe.Add(a, uint32(cX+16))) = jS
	Q = jS
	Y = f
	Z = bA
	aa = cX
	W = p
	ab = N
	goto f
a1:
	f = ac + 1
	if f&4095 != 0 {
		goto eV
	}
	q4 = 0
	bV = *(*int32)(unsafe.Add(a, _consts[16]))
	d8 = bV + 12
	hN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if hN&16 == q4 {
		goto eW
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = q5 & -17
	Fn4587(m, bV)
	a = m.M
eW:
	if hN&8 == 0 {
		goto ar
	}
	q6 = Fn4669(m, bV)
	a = m.M
	if 0 <= q6 {
		goto ar
	}
	d9 = -1
as:
	if d9 != 0 {
		return -10
	}
eV:
	q = e + 4
	p = 1
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	switch N {
	case 0:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = N
		goto a
	case 1:
		goto eX
	case 2:
		goto bV
	case 3:
		goto bW
	case 4:
		goto eK
	case 5:
		goto eM
	case 6:
		goto eY
	case 7:
		goto db
	case 8:
		goto bU
	default:
		D = -1
		goto c
	case 11:
		goto ei
	case 12:
		goto eI
	case 13:
		goto bY
	case 14, 15:
		goto c9
	case 16:
		goto eZ
	case 17:
		goto e0
	case 18:
		goto dV
	case 19:
		goto dX
	case 20:
		goto e1
	case 23:
		goto dM
	case 24:
		goto dA
	case 26:
		goto dI
	case 27:
		goto ec
	case 28:
		goto d7
	case 29:
		goto dK
	case 30:
		goto el
	case 31:
		goto cv
	case 32:
		goto b8
	case 33:
		goto cj
	case 34:
		goto ez
	case 35:
		goto cT
	case 36:
		goto ce
	case 37:
		goto cp
	case 38:
		goto eq
	case 39:
		goto cG
	case 40:
		goto ca
	case 41:
		goto cl
	}
ar:
	q7 = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	q8 = Fn5362(m)
	a = m.M
	if q8 == 0 {
		goto at
	}
	q9 = Fn5336(m)
	a = m.M
	if q7 != q9 {
		goto at
	}
	ra = Fn7546(m, bV)
	a = m.M
	if !(0 <= ra) {
		d9 = -1
		goto as
	}
at:
	d9 = 0
	goto as
eY:
	aT = 0
	rr = *(*int32)(unsafe.Add(a, uint32(q)))
	switch rr {
	case 0, 2:
		goto bT
	case 1:
		goto bk
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto bl
	case 6:
		goto bn
	case 7:
		goto bo
	case 8:
		goto br
	case 9:
		goto bu
	case 10:
		goto bx
	case 11:
		goto bI
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
eX:
	rm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if rm == 0 {
		aM = e
		aN = c
		ax = b
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if rn == 0 {
		goto au
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == ro {
		goto au
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
e1:
	ec = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ec
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(q)))
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if rk == rl {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ec
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = ec
	goto b
eZ:
	eb = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = eb
		goto a
	}
	ri = *(*int32)(unsafe.Add(a, uint32(q)))
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ri != rj {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = eb
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = eb
	goto b
e0:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ&1 == 0 {
		goto e2
	}
	rb = base.I32_div_s(aJ, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = rb + 1
e2:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aJ <= bf {
		goto e3
	}
	if aJ <= bf+1 {
		goto av
	}
	cN = (aJ + (bf ^ -1)) & 3
	if cN == 0 {
		goto e4
	}
	ea = bf<<2 + 4
	hO = cN
e5:
	rc = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(rc+ea))) = 0
	hP = hO + -1
	if hP != 0 {
		ea = ea + 4
		hO = hP
		goto e5
	}
e4:
	if uint32(aJ-bf+-2) < 3 {
		goto av
	}
	hQ = 2
	cO = cN << (uint(hQ) % 32)
	by = bf << (uint(hQ) % 32)
	hR = bf + cN - aJ + 1
e6:
	cP = l0 + 100
	rd = *(*int32)(unsafe.Add(a, uint32(cP)))
	hS = 4
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(rd+cO+by+hS))) = cQ
	re = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(re+cO+by+8))) = cQ
	rf = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(rf+cO+by+12))) = cQ
	rg = *(*int32)(unsafe.Add(a, uint32(cP)))
	hT = 16
	*(*int32)(unsafe.Add(a, uint32(rg+cO+by+hT))) = cQ
	hU = hR + hS
	if hU != 0 {
		by = by + hT
		hR = hU
		goto e6
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = aJ
e3:
	rh = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(rh+aJ<<2))) = b
	v = e + 8
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
au:
	rp = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if rp == 0 {
		aM = e
		aN = c
		ax = b
		goto h
	}
	rq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != rq {
		aM = e
		aN = c
		ax = b
		goto h
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = ac
	jy = jx
	goto bj
e7:
	jx = F
	goto W
e:
	jv = H + -36
	*(*int32)(unsafe.Add(a, uint32(r))) = jv
	sW = *(*int32)(unsafe.Add(a, uint32(o+28)))
	jw = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if jw != -1 {
		u = G
		s = jv
		X = jw
		hX = sW
		t = I
		E = J
		ah = F
		goto a2
	}
	goto e7
q:
	G = u
	H = bg
	I = bh
	J = 1
	F = 0
	goto e
e8:
	sT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	sU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sU + -1
	sV = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sV
	bg = s
	bh = t
	goto q
e9:
	sS = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sS
	bg = s
	bh = t
	goto q
fa:
	sP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	sQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sQ + -1
	sR = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sR
	bg = s
	bh = t
	goto q
fb:
	sN = *(*int32)(unsafe.Add(a, uint32(jj)))
	sO = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = sw
	bg = eK
	bh = t
	goto q
fc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eL
	jt = o + 4
	sK = *(*int32)(unsafe.Add(a, uint32(jt)))
	sL = *(*int32)(unsafe.Add(a, uint32(sK+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = sL
	eO = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = eO + 20
	cV = *(*int32)(unsafe.Add(a, uint32(ju)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	if eP == 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eP+20))) = cV
fe:
	if cV == 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cV+16))) = eP
ff:
	sM = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = sM
	*(*int32)(unsafe.Add(a, uint32(bx))) = eO
	bg = s
	bh = eL
	goto q
fg:
	js = *(*int32)(unsafe.Add(a, uint32(o+16)))
	sI = *(*int32)(unsafe.Add(a, uint32(js)))
	sJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = js + sI<<2
	w = ac
	x = X
	y = o
	z = sJ
	A = E
	B = ah
	goto b
be:
	if E&1 != 0 {
		bg = s
		bh = t
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(o+16)))
	sG = *(*int32)(unsafe.Add(a, uint32(jr)))
	sH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	v = jr + sG<<2
	w = ac
	x = X
	y = o
	z = sH
	A = E
	B = ah
	goto b
bi:
	if E&1 == 0 {
		goto fg
	}
	sF = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sF
	bg = s
	bh = t
	goto q
a9:
	jp = o + 4
	sC = *(*int32)(unsafe.Add(a, uint32(jp)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = sD
	eM = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = eM + 20
	cU = *(*int32)(unsafe.Add(a, uint32(jq)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+16)))
	if eN == 0 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eN+20))) = cU
fi:
	if cU == 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(cU+16))) = eN
fj:
	sE = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = sE
	*(*int32)(unsafe.Add(a, uint32(bx))) = eM
	G = u
	H = s
	I = t
	J = E
	F = (E ^ -1) & 1
	goto e
bg:
	eL = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if E&1 != 0 {
		goto fc
	}
	sA = *(*int32)(unsafe.Add(a, uint32(o)))
	jo = sA + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = jo
	sB = *(*int32)(unsafe.Add(a, uint32(o+16)))
	fh = jo
	fi = ac
	fj = X
	de = o
	b4 = sB
	k2 = eL
	fk = E
	fl = ah
	goto ao
a6:
	jn = 1
	if E&jn != 0 {
		goto fa
	}
	G = u
	H = s
	I = t
	J = 0
	F = jn
	goto e
a3:
	jm = 1
	if E&jm != 0 {
		goto e8
	}
	G = u
	H = s
	I = t
	J = 0
	F = jm
	goto e
a8:
	sw = *(*int32)(unsafe.Add(a, uint32(o+20)))
	jj = o + 4
	sx = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = -4
	sy = *(*int32)(unsafe.Add(a, uint32(aw+s+jk)))
	*(*int32)(unsafe.Add(a, uint32(sx+8))) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(r)))
	eK = sz + jk
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	jl = 1
	if E&jl != 0 {
		goto fb
	}
	G = u
	H = eK
	I = t
	J = 0
	F = jl
	goto e
a5:
	sv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = sv
	ji = 1
	if E&ji != 0 {
		goto e9
	}
	G = u
	H = s
	I = t
	J = 0
	F = ji
	goto e
bf:
	jd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fk
	}
	eH = 1
	if jd != 0 {
		goto fl
	}
	G = u
	H = s
	I = t
	J = eH
	F = 0
	goto e
bh:
	i7 = o + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	i9 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if E&1 != 0 {
		goto fm
	}
	if bZ < 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s - bZ<<2 + -4
fn:
	sm = *(*int32)(unsafe.Add(a, uint32(o)))
	ja = sm + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ja
	bG = X
	lb = ja
	dh = ac
	aY = o
	bH = i9
	di = E
	dj = ah
	lc = i8
	goto am
a7:
	iA = *(*int32)(unsafe.Add(a, uint32(ad)))
	iB = o + 4
	rS = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = rS
	if E&1 != 0 {
		goto fo
	}
	er = 1
	if iA != 0 {
		goto fp
	}
	G = u
	H = s
	I = t
	J = 0
	F = er
	goto e
a4:
	cS = *(*int32)(unsafe.Add(a, uint32(o+20)))
	em = *(*int32)(unsafe.Add(a, uint32(o+16)))
	en = o + 4
	rI = *(*int32)(unsafe.Add(a, uint32(en)))
	ir = -4
	rJ = *(*int32)(unsafe.Add(a, uint32(aw+s+ir)))
	*(*int32)(unsafe.Add(a, uint32(rI+8))) = rJ
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	cT = is + ir
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if E&1 != 0 {
		goto fq
	}
	eo = 0
	it = 1
	iu = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if iu < eo {
		G = em
		H = cT
		I = cS
		J = eo
		F = it
		goto e
	}
	G = em
	H = is - iu<<2 + -8
	I = cS
	J = eo
	F = it
	goto e
bc:
	ij = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fr
	}
	ej = 1
	if ij != 0 {
		goto fs
	}
	G = u
	H = s
	I = t
	J = 0
	F = ej
	goto e
bb:
	ib = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto ft
	}
	eh = 1
	if ib != 0 {
		goto fu
	}
	G = u
	H = s
	I = t
	J = 0
	F = eh
	goto e
ba:
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fv
	}
	ef = 1
	if h4 != 0 {
		goto fw
	}
	G = u
	H = s
	I = t
	J = 0
	F = ef
	goto e
bd:
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fx
	}
	ed = 1
	if hY != 0 {
		goto fy
	}
	G = u
	H = s
	I = t
	J = 0
	F = ed
	goto e
fx:
	ru = *(*int32)(unsafe.Add(a, uint32(o+20)))
	rv = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if hY == 0 {
		goto P
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if h1 < 0 {
		goto P
	}
	h2 = h1 << 2
	h3 = h2 + 4
	if h3 == 0 {
		goto P
	}
	rw = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rw, aw+s-h2+-4, h3)
P:
	Br = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Br
	pi = u
	pj = 1
	cA = ac
	bu = X
	aR = o
	pk = rv
	az = ru
	pl = E
	pm = ah
	goto ac
fy:
	ee = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if hZ < ee {
		G = u
		H = s
		I = t
		J = ee
		F = ed
		goto e
	}
	h0 = s - hZ<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	G = u
	H = h0
	I = t
	J = ee
	F = ed
	goto e
fv:
	rx = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ry = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if h4 == 0 {
		goto Q
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if h7 < 0 {
		goto Q
	}
	h8 = h7 << 2
	h9 = h8 + 4
	if h9 == 0 {
		goto Q
	}
	rz = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rz, aw+s-h8+-4, h9)
Q:
	Bs = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bs
	rA = *(*int32)(unsafe.Add(a, uint32(o)))
	ia = rA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ia
	dF = u
	ot = rx + -2
	cw = ac
	bs = X
	au = o
	bt = ry
	gO = ia
	dG = t
	ou = E
	ov = ah
	goto ah
fw:
	eg = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if h5 < eg {
		G = u
		H = s
		I = t
		J = eg
		F = ef
		goto e
	}
	h6 = s - h5<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = h6
	G = u
	H = h6
	I = t
	J = eg
	F = ef
	goto e
ft:
	rB = *(*int32)(unsafe.Add(a, uint32(o+20)))
	rC = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ib == 0 {
		goto R
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ie < 0 {
		goto R
	}
	ig = ie << 2
	ih = ig + 4
	if ih == 0 {
		goto R
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rD, aw+s-ig+-4, ih)
R:
	Bt = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bt
	rE = *(*int32)(unsafe.Add(a, uint32(o)))
	ii = rE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ii
	dD = u
	gM = rB + -2
	cv = ac
	bq = X
	aQ = o
	br = rC
	op = ii
	dE = t
	oq = E
	or = ah
	goto ai
fu:
	ei = 0
	ic = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ic < ei {
		G = u
		H = s
		I = t
		J = ei
		F = eh
		goto e
	}
	id = s - ic<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = id
	G = u
	H = id
	I = t
	J = ei
	F = eh
	goto e
fr:
	im = *(*int32)(unsafe.Add(a, uint32(o+20)))
	in = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ij == 0 {
		goto S
	}
	io = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if io < 0 {
		goto S
	}
	ip = io << 2
	iq = ip + 4
	if iq == 0 {
		goto S
	}
	rF = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rF, aw+s-ip+-4, iq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = im
	Bu = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bu
	el = Fn8313(m, l0, in+12, 1)
	a = m.M
	if el < 0 {
		D = el
		goto c
	}
	rG = *(*int32)(unsafe.Add(a, uint32(L)))
	cR = rG + X
	if el == 0 {
		dx = u
		dy = ac
		dz = X
		cr = cR
		dA = t
		goto al
	}
	rH = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = rH + 1
	du = u
	cp = ac
	bo = X
	aO = cR
	aP = in
	bN = im + 2
	dv = E
	dw = ah
	goto C
fs:
	ek = 0
	ik = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ik < ek {
		G = u
		H = s
		I = t
		J = ek
		F = ej
		goto e
	}
	il = s - ik<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = il
	G = u
	H = il
	I = t
	J = ek
	F = ej
	goto e
fq:
	iv = o + 8
	ep = *(*int32)(unsafe.Add(a, uint32(iv)))
	if ep < 0 {
		iy = cT
		iz = ep
		goto fz
	}
	iw = ep << 2
	eq = iw + 4
	if eq == 0 {
		goto fA
	}
	rK = *(*int32)(unsafe.Add(a, uint32(aH)))
	rL = *(*int32)(unsafe.Add(a, uint32(L)))
	base.MemoryCopy(m, rK, rL+cT-iw+-4, eq)
fA:
	rM = *(*int32)(unsafe.Add(a, uint32(r)))
	ix = rM - eq
	*(*int32)(unsafe.Add(a, uint32(r))) = ix
	rN = *(*int32)(unsafe.Add(a, uint32(iv)))
	iy = ix
	iz = rN
fz:
	*(*int32)(unsafe.Add(a, uint32(aI))) = iz
	rO = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(en)))
	rQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS
	rR = *(*int32)(unsafe.Add(a, uint32(en)))
	cf = em
	cg = iy
	ge = ac
	ch = X
	bK = o
	gf = rR
	gg = cS
	gh = E
	gi = ah
	goto N
fo:
	et = *(*int32)(unsafe.Add(a, uint32(o+20)))
	rT = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if iA == 0 {
		bz = s
		goto aw
	}
	iD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if iD < 0 {
		bz = s
		goto aw
	}
	iE = iD << 2
	eu = iE + 4
	if eu == 0 {
		goto fB
	}
	rU = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rU, aw+s-iE+-4, eu)
fB:
	rV = *(*int32)(unsafe.Add(a, uint32(r)))
	iF = rV - eu
	*(*int32)(unsafe.Add(a, uint32(r))) = iF
	bz = iF
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = et
	iG = 8
	Bv = *(*int64)(unsafe.Add(a, uint32(o+iG)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bv
	ev = 0
	ew = 1
	iH = *(*int32)(unsafe.Add(a, uint32(o)))
	ex = *(*int32)(unsafe.Add(a, uint32(iB)))
	rW = *(*int32)(unsafe.Add(a, uint32(ex+4)))
	iI = *(*int32)(unsafe.Add(a, uint32(rW+iG)))
	if iH < iI {
		goto fC
	}
	if iI != 2147483647 {
		G = u
		H = bz
		I = t
		J = ew
		F = ev
		goto e
	}
fC:
	rX = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	if et == rX {
		G = u
		H = bz
		I = t
		J = ew
		F = ev
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = iH
	rY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(rY-bz) < 4 {
		goto fD
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(L)))
	iQ = bz
	bW = o
	iR = rZ
fE:
	iS = 4
	iT = bW + iS
	r5 = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = 8
	r6 = *(*int32)(unsafe.Add(a, uint32(r5+iU)))
	*(*int32)(unsafe.Add(a, uint32(iR+iQ))) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bX = r7 + iS
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	*(*int32)(unsafe.Add(a, uint32(bW+20))) = et
	*(*int32)(unsafe.Add(a, uint32(bW+16))) = rT
	r8 = *(*int32)(unsafe.Add(a, uint32(iT)))
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r8+iU))) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(sa-bX) < 36 {
		goto fF
	}
	sb = *(*int32)(unsafe.Add(a, uint32(L)))
	i2 = sb
	eE = bW
	i3 = bX
fG:
	*(*int32)(unsafe.Add(a, uint32(r))) = i3 + 36
	eF = 4
	i4 = eE + eF
	sh = *(*int32)(unsafe.Add(a, uint32(i4)))
	bY = i2 + bX
	i5 = 24
	si = *(*int32)(unsafe.Add(a, uint32(eE+i5)))
	*(*int32)(unsafe.Add(a, uint32(bY+i5))) = si
	*(*int32)(unsafe.Add(a, uint32(bY+32))) = X
	*(*int32)(unsafe.Add(a, uint32(bY+28))) = 6
	sj = *(*int32)(unsafe.Add(a, uint32(sh+eF)))
	i6 = 12
	*(*int32)(unsafe.Add(a, uint32(bY+16))) = sj + i6
	sk = *(*int32)(unsafe.Add(a, uint32(i4)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk+eF)))
	Q = sl + i6
	Y = ac
	Z = bX
	aa = bY
	W = ew
	ab = ev
	goto f
fp:
	es = 0
	iC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if iC < es {
		G = u
		H = s
		I = t
		J = es
		F = er
		goto e
	}
	G = u
	H = s - iC<<2 + -4
	I = t
	J = es
	F = er
	goto e
fD:
	r0 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ey = r1 + 4
	if ey <= r0 {
		eA = 0
		goto fH
	}
	ez = l0 + 104
	r2 = *(*int32)(unsafe.Add(a, uint32(ez)))
	r3 = base.I32_div_s(ey, int32(4))
	iJ = ey + r3 + 1024
	iK = Fn2581(m, r2, iJ)
	a = m.M
	if iK != 0 {
		goto fI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ez)))
	if iL == 0 {
		goto fJ
	}
	Fn2582(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fJ:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iM
	iN = iM
	iO = -9
fK:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iN
	eA = iO
fH:
	if eA < 0 {
		D = eA
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	r4 = *(*int32)(unsafe.Add(a, uint32(r)))
	iQ = r4
	bW = iP + X
	iR = iP
	goto fE
fI:
	*(*int32)(unsafe.Add(a, uint32(ez))) = iK
	iN = iJ
	iO = 0
	goto fK
fF:
	sc = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	sd = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eB = sd + 36
	if eB <= sc {
		eD = 0
		goto fL
	}
	eC = l0 + 104
	se = *(*int32)(unsafe.Add(a, uint32(eC)))
	sf = base.I32_div_s(eB, int32(4))
	iV = eB + sf + 1024
	iW = Fn2581(m, se, iV)
	a = m.M
	if iW != 0 {
		goto fM
	}
	iX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if iX == 0 {
		goto fN
	}
	Fn2582(m, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fN:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iY
	iZ = iY
	i0 = -9
fO:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iZ
	eD = i0
fL:
	if eD < 0 {
		D = eD
		goto c
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(L)))
	sg = *(*int32)(unsafe.Add(a, uint32(r)))
	i2 = i1
	eE = i1 + X
	i3 = sg
	goto fG
fM:
	*(*int32)(unsafe.Add(a, uint32(eC))) = iW
	iZ = iV
	i0 = 0
	goto fO
fm:
	if bZ < 0 {
		jc = bZ
		goto fP
	}
	jb = bZ << 2
	eG = jb + 4
	if eG == 0 {
		goto fQ
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, sn, aw+s-jb+-4, eG)
fQ:
	so = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = so - eG
	sp = *(*int32)(unsafe.Add(a, uint32(i7)))
	jc = sp
fP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i8
	*(*int32)(unsafe.Add(a, uint32(aI))) = jc
	sq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = sq
	fx = ac
	fy = X
	dl = o
	dm = i9
	fz = E
	fA = ah
	goto O
fk:
	sr = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ss = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if jd == 0 {
		goto ax
	}
	jg = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if jg < 0 {
		goto ax
	}
	jh = jg << 2
	eJ = jh + 4
	if eJ == 0 {
		goto fR
	}
	st = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, st, aw+s-jh+-4, eJ)
fR:
	su = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = su - eJ
ax:
	Bw = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bw
	jT = ac
	jU = X
	jV = o
	e1 = ss
	jW = sr
	jX = E
	jY = ah
	goto ap
fl:
	eI = 0
	je = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if je < eI {
		G = u
		H = s
		I = t
		J = eH
		F = eI
		goto e
	}
	jf = s - je<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = jf
	G = u
	H = jf
	I = t
	J = eH
	F = eI
	goto e
fh:
	*(*int32)(unsafe.Add(a, uint32(d4))) = cU
	goto fi
fd:
	*(*int32)(unsafe.Add(a, uint32(d4))) = cV
	goto fe
eN:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	s2 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eT = s2 + b0
	if eT <= s1 {
		eV = 0
		goto fS
	}
	eU = l0 + 104
	s3 = *(*int32)(unsafe.Add(a, uint32(eU)))
	s4 = base.I32_div_s(eT, int32(4))
	jA = eT + s4 + 1024
	jB = Fn2581(m, s3, jA)
	a = m.M
	if jB != 0 {
		goto fT
	}
	jC = *(*int32)(unsafe.Add(a, uint32(eU)))
	if jC == 0 {
		goto fU
	}
	Fn2582(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fU:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jD
	jE = jD
	jF = -9
fV:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = jE
	eV = jF
fS:
	if eV < 0 {
		D = eV
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fW
	}
	jH = jG + d
fX:
	jI = jG
	jJ = jH
	goto eO
fT:
	*(*int32)(unsafe.Add(a, uint32(eU))) = jB
	jE = jA
	jF = 0
	goto fV
fW:
	jH = c
	goto fX
eS:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jM
	jP = jL
	jQ = 0
	goto eU
eL:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - jZ<<1
	j0 = l0 + 112
	cY = *(*int32)(unsafe.Add(a, uint32(j0)))
	th = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(th-cY) {
		j7 = cY
		goto fY
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	e3 = tj + 36
	if e3 <= ti {
		e5 = 0
		goto fZ
	}
	e4 = l0 + 104
	tk = *(*int32)(unsafe.Add(a, uint32(e4)))
	tl = base.I32_div_s(e3, int32(4))
	j1 = e3 + tl + 1024
	j2 = Fn2581(m, tk, j1)
	a = m.M
	if j2 != 0 {
		goto f0
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if j3 == 0 {
		goto f1
	}
	Fn2582(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
f1:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = j4
	j5 = j4
	j6 = -9
f2:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = j5
	e5 = j6
fZ:
	if e5 < 0 {
		D = e5
		goto c
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	j7 = tm
fY:
	*(*int32)(unsafe.Add(a, uint32(j0))) = j7 + 36
	tn = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	cZ = tn + cY
	*(*int32)(unsafe.Add(a, uint32(cZ+32))) = d
	*(*int64)(unsafe.Add(a, uint32(cZ+24))) = 51539607552
	j8 = e + 12
	*(*int32)(unsafe.Add(a, uint32(cZ+16))) = j8
	Q = j8
	Y = f
	Z = cY
	aa = cZ
	W = e2
	ab = N
	goto f
f0:
	*(*int32)(unsafe.Add(a, uint32(e4))) = j2
	j5 = j1
	j6 = 0
	goto f2
eJ:
	tr = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ka = tr + j9<<2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	if kb == 0 {
		goto ay
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ka+4)))
	if kc == 0 {
		goto ay
	}
	if uint32(kb) <= uint32(kc) {
		goto f3
	}
ay:
	ts = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = q + ts<<2
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
f3:
	v = e + 12
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
eD:
	kf = b1 | 32
	goto eE
eG:
	kh = b2 | 32
	goto eH
eu:
	ks = kr + c4
	goto ev
ex:
	kw = kv + c5
	goto ey
ef:
	*(*int32)(unsafe.Add(a, uint32(fd))) = kR
	kU = kQ
	kV = 0
	goto eh
d8:
	kZ = Fn2579(m, 24)
	a = m.M
	if kZ != 0 {
		bF = kZ
		goto d9
	}
	dc = 0
	goto eb
d4:
	*(*int32)(unsafe.Add(a, uint32(fn))) = k4
	k7 = k3
	k8 = 0
	goto d6
an:
	le = *(*int32)(unsafe.Add(a, uint32(l0)))
	if le == lc {
		fx = dh
		fy = bG
		dl = aY
		dm = bH
		fz = di
		fA = dj
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = fp
	uc = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = uc
	lf = *(*int32)(unsafe.Add(a, uint32(ao)))
	lg = *(*int32)(unsafe.Add(a, uint32(r)))
	if fp < 0 {
		ls = lf
		b6 = lg
		ft = aY
		lt = le
		goto f4
	}
	b5 = fp<<2 + 4
	if uint32(lf-lg) < uint32(b5) {
		goto f5
	}
	ud = *(*int32)(unsafe.Add(a, uint32(L)))
	lp = ud
	lq = aY
f6:
	if b5 == 0 {
		goto f7
	}
	ui = *(*int32)(unsafe.Add(a, uint32(r)))
	uj = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, lp+ui, uj, b5)
f7:
	uk = *(*int32)(unsafe.Add(a, uint32(r)))
	lr = uk + b5
	*(*int32)(unsafe.Add(a, uint32(r))) = lr
	ul = *(*int32)(unsafe.Add(a, uint32(ao)))
	um = *(*int32)(unsafe.Add(a, uint32(l0)))
	ls = ul
	b6 = lr
	ft = lq
	lt = um
f4:
	*(*int32)(unsafe.Add(a, uint32(ft+20))) = lt
	*(*int32)(unsafe.Add(a, uint32(ft+16))) = bH
	if 35 < uint32(ls-b6) {
		lA = b6
		goto f8
	}
	un = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uo = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fu = uo + 36
	if fu <= un {
		fw = 0
		goto f9
	}
	fv = l0 + 104
	up = *(*int32)(unsafe.Add(a, uint32(fv)))
	uq = base.I32_div_s(fu, int32(4))
	lu = fu + uq + 1024
	lv = Fn2581(m, up, lu)
	a = m.M
	if lv != 0 {
		goto ga
	}
	lw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if lw == 0 {
		goto gb
	}
	Fn2582(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gb:
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lx
	ly = lx
	lz = -9
gc:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ly
	fw = lz
f9:
	if fw < 0 {
		D = fw
		goto c
	}
	ur = *(*int32)(unsafe.Add(a, uint32(r)))
	lA = ur
f8:
	*(*int32)(unsafe.Add(a, uint32(r))) = lA + 36
	us = *(*int32)(unsafe.Add(a, uint32(L)))
	dk = us + b6
	*(*int32)(unsafe.Add(a, uint32(dk+32))) = bG
	*(*int64)(unsafe.Add(a, uint32(dk+24))) = 64424509440
	lB = bH + 12
	*(*int32)(unsafe.Add(a, uint32(dk+16))) = lB
	Q = lB
	Y = dh
	Z = b6
	aa = dk
	W = di
	ab = dj
	goto f
f5:
	ue = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uf = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fq = uf + b5
	if fq <= ue {
		fs = 0
		goto gd
	}
	fr = l0 + 104
	ug = *(*int32)(unsafe.Add(a, uint32(fr)))
	uh = base.I32_div_s(fq, int32(4))
	lh = fq + uh + 1024
	li = Fn2581(m, ug, lh)
	a = m.M
	if li != 0 {
		goto ge
	}
	lj = *(*int32)(unsafe.Add(a, uint32(fr)))
	if lj == 0 {
		goto gf
	}
	Fn2582(m, lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gf:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lk
	ll = lk
	lm = -9
gg:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ll
	fs = lm
gd:
	if fs < 0 {
		D = fs
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(L)))
	if bG == -1 {
		goto gh
	}
	lo = ln + bG
gi:
	lp = ln
	lq = lo
	goto f6
ge:
	*(*int32)(unsafe.Add(a, uint32(fr))) = li
	ll = lh
	lm = 0
	goto gg
gh:
	lo = aY
	goto gi
ga:
	*(*int32)(unsafe.Add(a, uint32(fv))) = lv
	ly = lu
	lz = 0
	goto gc
dZ:
	*(*int32)(unsafe.Add(a, uint32(d4))) = dn
	goto d0
dY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	do = *(*int32)(unsafe.Add(a, uint32(lE)))
	uy = *(*int32)(unsafe.Add(a, uint32(do)))
	fD = uy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	lG = 4
	uz = *(*int32)(unsafe.Add(a, uint32(do+lG)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz+lG)))
	if uA <= fD {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fD
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	uB = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	fE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(uB-fE) < 36 {
		goto gk
	}
	uC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	lP = uC
	fI = c
gl:
	lQ = l0 + 112
	uH = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = uH + 36
	dp = 4
	lR = fI + dp
	uI = *(*int32)(unsafe.Add(a, uint32(lR)))
	b7 = lP + fE
	lS = 24
	uJ = *(*int32)(unsafe.Add(a, uint32(fI+lS)))
	*(*int32)(unsafe.Add(a, uint32(b7+lS))) = uJ
	*(*int32)(unsafe.Add(a, uint32(b7+32))) = d
	*(*int32)(unsafe.Add(a, uint32(b7+28))) = dp
	uK = *(*int32)(unsafe.Add(a, uint32(uI+dp)))
	lT = 12
	*(*int32)(unsafe.Add(a, uint32(b7+16))) = uK + lT
	uL = *(*int32)(unsafe.Add(a, uint32(lR)))
	uM = *(*int32)(unsafe.Add(a, uint32(uL+dp)))
	Q = uM + lT
	Y = f
	Z = fE
	aa = b7
	W = p
	ab = N
	goto f
gj:
	lU = 12
	lV = *(*int32)(unsafe.Add(a, uint32(do+lU)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = lV
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fJ
	uN = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+lU))) = uN
	fK = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if lV == 0 {
		b9 = fK
		bI = c
		goto az
	}
	if fJ < 0 {
		b9 = fK
		bI = c
		goto az
	}
	b8 = fJ<<2 + 4
	uO = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(uO-fK) < uint32(b8) {
		goto gm
	}
	uP = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	l7 = uP
	l8 = c
gn:
	fO = l0 + 112
	if b8 == 0 {
		goto gp
	}
	uU = *(*int32)(unsafe.Add(a, uint32(fO)))
	uV = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, l7+uU, uV, b8)
gp:
	uW = *(*int32)(unsafe.Add(a, uint32(fO)))
	l9 = uW + b8
	*(*int32)(unsafe.Add(a, uint32(fO))) = l9
	b9 = l9
	bI = l8
az:
	*(*int32)(unsafe.Add(a, uint32(bI+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bI+16))) = q
	uX = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(uX-b9) < 36 {
		goto gq
	}
	uY = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	mi = uY
	mj = bI
gr:
	ca = mi + b9
	*(*int32)(unsafe.Add(a, uint32(ca+16))) = q
	mk = 24
	u3 = *(*int32)(unsafe.Add(a, uint32(mj+mk)))
	*(*int32)(unsafe.Add(a, uint32(ca+mk))) = u3
	*(*int32)(unsafe.Add(a, uint32(ca+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ca+28))) = 5
	ml = l0 + 112
	u4 = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = u4 + 36
	Q = q
	Y = f
	Z = b9
	aa = ca
	W = p
	ab = N
	goto f
gk:
	uD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fF = uE + 36
	if fF <= uD {
		fH = 0
		goto gs
	}
	fG = l0 + 104
	uF = *(*int32)(unsafe.Add(a, uint32(fG)))
	uG = base.I32_div_s(fF, int32(4))
	lH = fF + uG + 1024
	lI = Fn2581(m, uF, lH)
	a = m.M
	if lI != 0 {
		goto gt
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if lJ == 0 {
		goto gu
	}
	Fn2582(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gu:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lK
	lL = lK
	lM = -9
gv:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = lL
	fH = lM
gs:
	if fH < 0 {
		D = fH
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gw
	}
	lO = lN + d
gx:
	lP = lN
	fI = lO
	goto gl
gt:
	*(*int32)(unsafe.Add(a, uint32(fG))) = lI
	lL = lH
	lM = 0
	goto gv
gw:
	lO = c
	goto gx
gm:
	uQ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uR = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fL = uR + b8
	if fL <= uQ {
		fN = 0
		goto gy
	}
	fM = l0 + 104
	uS = *(*int32)(unsafe.Add(a, uint32(fM)))
	uT = base.I32_div_s(fL, int32(4))
	lW = fL + uT + 1024
	lX = Fn2581(m, uS, lW)
	a = m.M
	if lX != 0 {
		goto gz
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fM)))
	if lY == 0 {
		goto gA
	}
	Fn2582(m, lY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gA:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lZ
	l3 = lZ
	l4 = -9
gB:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = l3
	fN = l4
gy:
	if fN < 0 {
		D = fN
		goto c
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gC
	}
	l6 = l5 + d
gD:
	l7 = l5
	l8 = l6
	goto gn
gz:
	*(*int32)(unsafe.Add(a, uint32(fM))) = lX
	l3 = lW
	l4 = 0
	goto gB
gC:
	l6 = c
	goto gD
gq:
	uZ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	u0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fP = u0 + 36
	if fP <= uZ {
		fR = 0
		goto gE
	}
	fQ = l0 + 104
	u1 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	u2 = base.I32_div_s(fP, int32(4))
	ma = fP + u2 + 1024
	mb = Fn2581(m, u1, ma)
	a = m.M
	if mb != 0 {
		goto gF
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if mc == 0 {
		goto gG
	}
	Fn2582(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gG:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = md
	me = md
	mf = -9
gH:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = me
	fR = mf
gE:
	if fR < 0 {
		D = fR
		goto c
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gI
	}
	mh = mg + d
gJ:
	mi = mg
	mj = mh
	goto gr
gF:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mb
	me = ma
	mf = 0
	goto gH
gI:
	mh = bI
	goto gJ
dW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bm = *(*int32)(unsafe.Add(a, uint32(mm)))
	u5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	cb = u5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	mo = 4
	mp = *(*int32)(unsafe.Add(a, uint32(bm+mo)))
	u6 = *(*int32)(unsafe.Add(a, uint32(mp+mo)))
	if u6 <= cb {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	u7 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	fS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(u7-fS) < 36 {
		goto gL
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	fW = c
	my = u8
gM:
	mz = l0 + 112
	vd = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = vd + 36
	fX = 4
	mA = fW + fX
	ve = *(*int32)(unsafe.Add(a, uint32(mA)))
	cc = my + fS
	mB = 24
	vf = *(*int32)(unsafe.Add(a, uint32(fW+mB)))
	*(*int32)(unsafe.Add(a, uint32(cc+mB))) = vf
	*(*int32)(unsafe.Add(a, uint32(cc+32))) = d
	*(*int32)(unsafe.Add(a, uint32(cc+28))) = 1
	vg = *(*int32)(unsafe.Add(a, uint32(ve+fX)))
	mC = 12
	*(*int32)(unsafe.Add(a, uint32(cc+16))) = vg + mC
	vh = *(*int32)(unsafe.Add(a, uint32(mA)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh+fX)))
	Q = vi + mC
	Y = f
	Z = fS
	aa = cc
	W = p
	ab = N
	goto f
gK:
	mD = *(*int32)(unsafe.Add(a, uint32(mp+8)))
	if cb < mD {
		goto aA
	}
	if mD == 2147483647 {
		goto aA
	}
	vj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	cf = q
	cg = vj
	ge = f
	ch = d
	bK = c
	gf = bm
	gg = b
	gh = p
	gi = N
	goto N
gL:
	u9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	va = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fT = va + 36
	if fT <= u9 {
		fV = 0
		goto gN
	}
	fU = l0 + 104
	vb = *(*int32)(unsafe.Add(a, uint32(fU)))
	vc = base.I32_div_s(fT, int32(4))
	mq = fT + vc + 1024
	mr = Fn2581(m, vb, mq)
	a = m.M
	if mr != 0 {
		goto gO
	}
	ms = *(*int32)(unsafe.Add(a, uint32(fU)))
	if ms == 0 {
		goto gP
	}
	Fn2582(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gP:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mt
	mu = mt
	mv = -9
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mu
	fV = mv
gN:
	if fV < 0 {
		D = fV
		goto c
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gR
	}
	mx = mw + d
gS:
	fW = mx
	my = mw
	goto gM
gO:
	*(*int32)(unsafe.Add(a, uint32(fU))) = mr
	mu = mq
	mv = 0
	goto gQ
gR:
	mx = c
	goto gS
aA:
	fY = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	vk = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if b == vk {
		cf = q
		cg = fY
		ge = f
		ch = d
		bK = c
		gf = bm
		gg = b
		gh = p
		gi = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fZ
	vl = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = vl
	if fZ < 0 {
		mP = fY
		f4 = c
		goto gT
	}
	cd = fZ<<2 + 4
	vm = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(vm-fY) < uint32(cd) {
		goto gU
	}
	vn = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	mM = vn
	mN = c
gV:
	f3 = l0 + 112
	if cd == 0 {
		goto gW
	}
	vs = *(*int32)(unsafe.Add(a, uint32(f3)))
	vt = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, mM+vs, vt, cd)
gW:
	vu = *(*int32)(unsafe.Add(a, uint32(f3)))
	mO = vu + cd
	*(*int32)(unsafe.Add(a, uint32(f3))) = mO
	mP = mO
	f4 = mN
gT:
	vv = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(vv-mP) < 4 {
		goto gX
	}
	vw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	mY = vw
	bJ = f4
gY:
	f8 = l0 + 112
	vB = *(*int32)(unsafe.Add(a, uint32(f8)))
	mZ = 4
	m0 = bJ + mZ
	vC = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = 8
	vD = *(*int32)(unsafe.Add(a, uint32(vC+m1)))
	*(*int32)(unsafe.Add(a, uint32(mY+vB))) = vD
	vE = *(*int32)(unsafe.Add(a, uint32(f8)))
	dq = vE + mZ
	*(*int32)(unsafe.Add(a, uint32(f8))) = dq
	*(*int32)(unsafe.Add(a, uint32(bJ+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bJ+16))) = q
	vF = *(*int32)(unsafe.Add(a, uint32(m0)))
	vG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(vF+m1))) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(vH-dq) < 36 {
		goto gZ
	}
	vI = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	gc = bJ
	na = vI
g0:
	nb = l0 + 112
	vN = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = vN + 36
	gd = 4
	nc = gc + gd
	vO = *(*int32)(unsafe.Add(a, uint32(nc)))
	ce = na + dq
	nd = 24
	vP = *(*int32)(unsafe.Add(a, uint32(gc+nd)))
	*(*int32)(unsafe.Add(a, uint32(ce+nd))) = vP
	*(*int32)(unsafe.Add(a, uint32(ce+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ce+28))) = 2
	vQ = *(*int32)(unsafe.Add(a, uint32(vO+gd)))
	ne = 12
	*(*int32)(unsafe.Add(a, uint32(ce+16))) = vQ + ne
	vR = *(*int32)(unsafe.Add(a, uint32(nc)))
	vS = *(*int32)(unsafe.Add(a, uint32(vR+gd)))
	Q = vS + ne
	Y = f
	Z = dq
	aa = ce
	W = p
	ab = N
	goto f
gU:
	vo = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vp = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f0 = vp + cd
	if f0 <= vo {
		f2 = 0
		goto g1
	}
	f1 = l0 + 104
	vq = *(*int32)(unsafe.Add(a, uint32(f1)))
	vr = base.I32_div_s(f0, int32(4))
	mE = f0 + vr + 1024
	mF = Fn2581(m, vq, mE)
	a = m.M
	if mF != 0 {
		goto g2
	}
	mG = *(*int32)(unsafe.Add(a, uint32(f1)))
	if mG == 0 {
		goto g3
	}
	Fn2582(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
g3:
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mH
	mI = mH
	mJ = -9
g4:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mI
	f2 = mJ
g1:
	if f2 < 0 {
		D = f2
		goto c
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto g5
	}
	mL = mK + d
g6:
	mM = mK
	mN = mL
	goto gV
g2:
	*(*int32)(unsafe.Add(a, uint32(f1))) = mF
	mI = mE
	mJ = 0
	goto g4
g5:
	mL = c
	goto g6
gX:
	vx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vy = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f5 = vy + 4
	if f5 <= vx {
		f7 = 0
		goto g7
	}
	f6 = l0 + 104
	vz = *(*int32)(unsafe.Add(a, uint32(f6)))
	vA = base.I32_div_s(f5, int32(4))
	mQ = f5 + vA + 1024
	mR = Fn2581(m, vz, mQ)
	a = m.M
	if mR != 0 {
		goto g8
	}
	mS = *(*int32)(unsafe.Add(a, uint32(f6)))
	if mS == 0 {
		goto g9
	}
	Fn2582(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
g9:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mT
	mU = mT
	mV = -9
ha:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mU
	f7 = mV
g7:
	if f7 < 0 {
		D = f7
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hb
	}
	mX = mW + d
hc:
	mY = mW
	bJ = mX
	goto gY
g8:
	*(*int32)(unsafe.Add(a, uint32(f6))) = mR
	mU = mQ
	mV = 0
	goto ha
hb:
	mX = f4
	goto hc
gZ:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vK = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f9 = vK + 36
	if f9 <= vJ {
		gb = 0
		goto hd
	}
	ga = l0 + 104
	vL = *(*int32)(unsafe.Add(a, uint32(ga)))
	vM = base.I32_div_s(f9, int32(4))
	m2 = f9 + vM + 1024
	m3 = Fn2581(m, vL, m2)
	a = m.M
	if m3 != 0 {
		goto he
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if m4 == 0 {
		goto hf
	}
	Fn2582(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hf:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = m5
	m6 = m5
	m7 = -9
hg:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = m6
	gb = m7
hd:
	if gb < 0 {
		D = gb
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hh
	}
	m9 = m8 + d
hi:
	gc = m9
	na = m8
	goto g0
he:
	*(*int32)(unsafe.Add(a, uint32(ga))) = m3
	m6 = m2
	m7 = 0
	goto hg
hh:
	m9 = bJ
	goto hi
dT:
	vW = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vX = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gj = vX + 36
	if gj <= vW {
		gl = 0
		goto hj
	}
	gk = l0 + 104
	vY = *(*int32)(unsafe.Add(a, uint32(gk)))
	vZ = base.I32_div_s(gj, int32(4))
	nf = gj + vZ + 1024
	ng = Fn2581(m, vY, nf)
	a = m.M
	if ng != 0 {
		goto hk
	}
	nh = *(*int32)(unsafe.Add(a, uint32(gk)))
	if nh == 0 {
		goto hl
	}
	Fn2582(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hl:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = ni
	nj = ni
	nk = -9
hm:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nj
	gl = nk
hj:
	if gl < 0 {
		D = gl
		goto c
	}
	nl = *(*int32)(unsafe.Add(a, uint32(L)))
	if ch == -1 {
		goto hn
	}
	nm = nl + ch
ho:
	nn = nl
	no = nm
	goto dU
hk:
	*(*int32)(unsafe.Add(a, uint32(gk))) = ng
	nj = nf
	nk = 0
	goto hm
hn:
	nm = bK
	goto ho
dN:
	nr = Fn2579(m, 24)
	a = m.M
	if nr != 0 {
		bL = nr
		goto dO
	}
	dr = 0
	goto dQ
dR:
	wa = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wb = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gq = wb + 36
	if gq <= wa {
		gs = 0
		goto hp
	}
	gr = l0 + 104
	wc = *(*int32)(unsafe.Add(a, uint32(gr)))
	wd = base.I32_div_s(gq, int32(4))
	nu = gq + wd + 1024
	nv = Fn2581(m, wc, nu)
	a = m.M
	if nv != 0 {
		goto hq
	}
	nw = *(*int32)(unsafe.Add(a, uint32(gr)))
	if nw == 0 {
		goto hr
	}
	Fn2582(m, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hr:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nx
	ny = nx
	nz = -9
hs:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ny
	gs = nz
hp:
	if gs < 0 {
		D = gs
		goto c
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto ht
	}
	nB = nA + d
hu:
	nC = nA
	nD = nB
	goto dS
hq:
	*(*int32)(unsafe.Add(a, uint32(gr))) = nv
	ny = nu
	nz = 0
	goto hs
ht:
	nB = c
	goto hu
dL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cl = 0
	wj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cm = Fn8313(m, l0, e+16, wj)
	a = m.M
	if cm < cl {
		D = cm
		goto c
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aK = wk + d
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm
	ds = 1
	wl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cm < wl {
		g = e
		h = f
		i = d
		j = aK
		k = b
		l = ds
		n = cl
		goto a
	}
	nI = 1
	aZ = b + cm<<(uint(nI)%32)
	wm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = q + wm<<2
	wn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if wn != nI {
		v = bn
		w = f
		x = d
		y = aK
		z = aZ
		A = ds
		B = cl
		goto b
	}
	wo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aZ != wo {
		v = bn
		w = f
		x = d
		y = aK
		z = aZ
		A = ds
		B = cl
		goto b
	}
	wp = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	if wp == 0 {
		aM = bn
		aN = aK
		ax = aZ
		goto h
	}
	wq = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if wq == 0 {
		aM = bn
		aN = aK
		ax = aZ
		goto h
	}
	wr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aZ == wr {
		v = bn
		w = f
		x = d
		y = aK
		z = aZ
		A = ds
		B = cl
		goto b
	}
	aM = bn
	aN = aK
	ax = aZ
	goto h
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if gt != 0 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	at = c
	aL = b
	dt = N
hw:
	wu = *(*int32)(unsafe.Add(a, uint32(q)))
	wv = *(*int32)(unsafe.Add(a, uint32(q+wu<<2)))
	if wv != 1 {
		goto M
	}
	ww = *(*int32)(unsafe.Add(a, uint32(at+24)))
	if ww == 0 {
		aM = e
		aN = at
		ax = aL
		goto h
	}
	wx = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if wx == 0 {
		goto hx
	}
	wy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != wy {
		goto M
	}
hx:
	wz = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if wz == 0 {
		aM = e
		aN = at
		ax = aL
		goto h
	}
	wA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aL == wA {
		goto M
	}
	aM = e
	aN = at
	ax = aL
	goto h
hv:
	gu = 0
	cn = Fn8313(m, l0, e+16, gt)
	a = m.M
	if cn < gu {
		D = cn
		goto c
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	gv = ws + d
	wt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cn < wt {
		g = e
		h = f
		i = d
		j = gv
		k = b
		l = bM
		n = gu
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = cn
	at = gv
	aL = b + cn<<1
	dt = gu
	goto hw
dF:
	wG = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wH = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gx = wH + co
	if gx <= wG {
		gz = 0
		goto hy
	}
	gy = l0 + 104
	wI = *(*int32)(unsafe.Add(a, uint32(gy)))
	wJ = base.I32_div_s(gx, int32(4))
	nJ = gx + wJ + 1024
	nK = Fn2581(m, wI, nJ)
	a = m.M
	if nK != 0 {
		goto hz
	}
	nL = *(*int32)(unsafe.Add(a, uint32(gy)))
	if nL == 0 {
		goto hA
	}
	Fn2582(m, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hA:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nM
	nN = nM
	nO = -9
hB:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nN
	gz = nO
hy:
	if gz < 0 {
		D = gz
		goto c
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hC
	}
	nQ = nP + d
hD:
	nR = nQ
	nS = nP
	goto dG
hz:
	*(*int32)(unsafe.Add(a, uint32(gy))) = nK
	nN = nJ
	nO = 0
	goto hB
hC:
	nQ = at
	goto hD
dD:
	wQ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wR = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gC = wR + 36
	if gC <= wQ {
		gE = 0
		goto hE
	}
	gD = l0 + 104
	wS = *(*int32)(unsafe.Add(a, uint32(gD)))
	wT = base.I32_div_s(gC, int32(4))
	nU = gC + wT + 1024
	nV = Fn2581(m, wS, nU)
	a = m.M
	if nV != 0 {
		goto hF
	}
	nW = *(*int32)(unsafe.Add(a, uint32(gD)))
	if nW == 0 {
		goto hG
	}
	Fn2582(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hG:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nX
	nY = nX
	nZ = -9
hH:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nY
	gE = nZ
hE:
	if gE < 0 {
		D = gE
		goto c
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if bo == -1 {
		goto hI
	}
	n1 = n0 + bo
hJ:
	n2 = n0
	n3 = n1
	goto dE
hF:
	*(*int32)(unsafe.Add(a, uint32(gD))) = nV
	nY = nU
	nZ = 0
	goto hH
hI:
	n1 = aO
	goto hJ
dB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	dB = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cs = Fn8313(m, l0, e+16, w1)
	a = m.M
	if cs < dB {
		D = cs
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ay = n9 + d
	*(*int32)(unsafe.Add(a, uint32(ay))) = cs
	gH = 1
	w2 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cs < w2 {
		g = e
		h = f
		i = d
		j = ay
		k = b
		l = gH
		n = dB
		goto a
	}
	oa = 1
	ct = b + cs<<(uint(oa)%32)
	w3 = *(*int32)(unsafe.Add(a, uint32(q)))
	w4 = *(*int32)(unsafe.Add(a, uint32(q+w3<<2)))
	if w4 != oa {
		goto L
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ct != w5 {
		goto L
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	if w6 == 0 {
		goto aB
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if w7 == 0 {
		goto aB
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ct == w8 {
		goto L
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	ob = e
	oc = ay
	od = b
	goto ak
du:
	*(*int32)(unsafe.Add(a, uint32(gK))) = of
	oi = oe
	oj = 0
	goto dw
dx:
	ol = ay
	goto dy
dq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO
	*(*int32)(unsafe.Add(a, uint32(au+20))) = bO
	*(*int32)(unsafe.Add(a, uint32(au+16))) = bt
	xv = *(*int32)(unsafe.Add(a, uint32(ao)))
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(xv-gR) < 36 {
		goto hK
	}
	xw = *(*int32)(unsafe.Add(a, uint32(L)))
	oI = xw
	oJ = au
hL:
	xB = *(*int32)(unsafe.Add(a, uint32(bt)))
	cx = oI + gR
	oK = 24
	xC = *(*int32)(unsafe.Add(a, uint32(oJ+oK)))
	*(*int32)(unsafe.Add(a, uint32(cx+oK))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = xD + 36
	*(*int32)(unsafe.Add(a, uint32(cx+28))) = 8
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = bs
	oL = 2
	*(*int32)(unsafe.Add(a, uint32(cx+16))) = bt + xB<<(uint(oL)%32)
	xE = *(*int32)(unsafe.Add(a, uint32(bt)))
	Q = bt + xE<<(uint(oL)%32)
	Y = cw
	Z = gR
	aa = cx
	W = ou
	ab = ov
	goto f
hK:
	xx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xy = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gS = xy + 36
	if gS <= xx {
		gU = 0
		goto hM
	}
	gT = l0 + 104
	xz = *(*int32)(unsafe.Add(a, uint32(gT)))
	xA = base.I32_div_s(gS, int32(4))
	oA = gS + xA + 1024
	oB = Fn2581(m, xz, oA)
	a = m.M
	if oB != 0 {
		goto hN
	}
	oC = *(*int32)(unsafe.Add(a, uint32(gT)))
	if oC == 0 {
		goto hO
	}
	Fn2582(m, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hO:
	oD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oD
	oE = oD
	oF = -9
hP:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oE
	gU = oF
hM:
	if gU < 0 {
		D = gU
		goto c
	}
	oG = *(*int32)(unsafe.Add(a, uint32(L)))
	if bs == -1 {
		goto hQ
	}
	oH = oG + bs
hR:
	oI = oG
	oJ = oH
	goto hL
hN:
	*(*int32)(unsafe.Add(a, uint32(gT))) = oB
	oE = oA
	oF = 0
	goto hP
hQ:
	oH = au
	goto hR
di:
	*(*int32)(unsafe.Add(a, uint32(gW))) = oN
	oQ = oM
	oR = 0
	goto dk
dl:
	oT = aQ
	goto dm
dc:
	xU = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xV = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gZ = xV + cz
	if gZ <= xU {
		g1 = 0
		goto hS
	}
	g0 = l0 + 104
	xW = *(*int32)(unsafe.Add(a, uint32(g0)))
	xX = base.I32_div_s(gZ, int32(4))
	o8 = gZ + xX + 1024
	o9 = Fn2581(m, xW, o8)
	a = m.M
	if o9 != 0 {
		goto hT
	}
	pa = *(*int32)(unsafe.Add(a, uint32(g0)))
	if pa == 0 {
		goto hU
	}
	Fn2582(m, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hU:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = pb
	pc = pb
	pd = -9
hV:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = pc
	g1 = pd
hS:
	if g1 < 0 {
		D = g1
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hW
	}
	pf = pe + d
hX:
	pg = pf
	ph = pe
	goto dd
hT:
	*(*int32)(unsafe.Add(a, uint32(g0))) = o9
	pc = o8
	pd = 0
	goto hV
hW:
	pf = c
	goto hX
D:
	dH = dI
	g4 = 1
	goto ad
hY:
	pC = 0
	g7 = 1
	yo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if yo == pC {
		g = dH
		h = cA
		i = bu
		j = aR
		k = az
		l = g7
		n = pC
		goto a
	}
	g8 = 0
	pD = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if pD < g8 {
		g = dH
		h = cA
		i = bu
		j = aR
		k = az
		l = g7
		n = g8
		goto a
	}
	yp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = yp - pD<<2 + -4
	g = dH
	h = cA
	i = bu
	j = aR
	k = az
	l = g7
	n = g8
	goto a
da:
	x1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if x1 == 0 {
		goto hY
	}
	dI = a0 + 4
	x2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	switch x2 + -13 {
	case 0:
		goto hZ
	default:
	case 3:
		goto h0
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	*(*int32)(unsafe.Add(a, uint32(aR+20))) = az
	*(*int32)(unsafe.Add(a, uint32(aR+16))) = a0
	ps = *(*int32)(unsafe.Add(a, uint32(ao)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ps-cB) < 36 {
		goto h1
	}
	yj = *(*int32)(unsafe.Add(a, uint32(L)))
	pz = yj
	pA = aR
h2:
	cC = pz + cB
	*(*int32)(unsafe.Add(a, uint32(cC+16))) = dI
	pB = 24
	yl = *(*int32)(unsafe.Add(a, uint32(pA+pB)))
	*(*int32)(unsafe.Add(a, uint32(cC+pB))) = yl
	*(*int32)(unsafe.Add(a, uint32(cC+32))) = bu
	*(*int32)(unsafe.Add(a, uint32(cC+28))) = 11
	ym = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ym + 36
	Q = dI
	Y = cA
	Z = cB
	aa = cC
	W = pl
	ab = pm
	goto f
hZ:
	if uint32(K) <= uint32(az) {
		goto D
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	pn = 1
	po = pn << (uint(ai) % 32)
	R = a0 + 12
	aA = pn
r:
	a1 = R + 4
	x5 = *(*int32)(unsafe.Add(a, uint32(R)))
	switch x5 {
	case 0:
		goto h3
	default:
		pr = 0
	case 8:
		goto h4
	case 9:
		goto h5
	case 10:
		goto h6
	case 16:
		goto h7
	case 21:
		goto h8
	case 22:
		goto h9
	case 42:
		goto ia
	}
ib:
	a2 = pr
s:
	if a2 == 0 {
		goto D
	}
	goto aC
h0:
	if uint32(K) <= uint32(az) {
		goto D
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if x3 == x4 {
		goto aC
	}
	goto D
h3:
	pr = base.B2i32(aA == 0)
	goto ib
h6:
	yg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 65535 < uint32(ai) {
		goto aD
	}
	pq = 8
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(ai)>>8)+pq))))
	yi = *(*int32)(unsafe.Add(a, uint32(R+int32(uint32(yh<<(uint(pq)%32)|ai&224)>>3)+264)))
	if yi&po == 0 {
		goto aD
	}
	a2 = aA
	goto s
h8:
	R = a1
	aA = aA ^ 1
	goto r
ia:
	yc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(ai) < uint32(yc) {
		goto aE
	}
	yd = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(yd) < uint32(ai) {
		goto aE
	}
	a2 = aA
	goto s
h9:
	ya = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(ai) < uint32(ya) {
		goto aF
	}
	yb = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(yb) < uint32(ai) {
		goto aF
	}
	a2 = aA
	goto s
h5:
	if 255 < uint32(ai) {
		goto aG
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(a1+int32(uint32(ai)>>5)<<2)))
	if x9&po == 0 {
		goto aG
	}
	a2 = aA
	goto s
h4:
	x7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x8 = Fn8308(m, x7, ai)
	a = m.M
	if x8 == 0 {
		goto ic
	}
	a2 = aA
	goto s
h7:
	x6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ai == x6 {
		a2 = aA
		goto s
	}
	R = R + 8
	goto r
ic:
	R = R + 8
	goto r
aG:
	R = R + 36
	goto r
aF:
	R = R + 12
	goto r
aE:
	pp = Fn3281(m, ai)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(pp) < uint32(ye) {
		goto id
	}
	yf = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if !(uint32(yf) < uint32(pp)) {
		a2 = aA
		goto s
	}
id:
	R = R + 12
	goto r
aD:
	R = R + yg<<5 + 264
	goto r
h1:
	pt = *(*int32)(unsafe.Add(a, uint32(L)))
	pu = cB + 36
	if pu <= ps {
		g6 = pt
		goto aH
	}
	yk = base.I32_div_s(pu, int32(4))
	pv = cB + yk + 1060
	g5 = Fn2581(m, pt, pv)
	a = m.M
	if g5 != 0 {
		goto ie
	}
	pw = l0 + 104
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	if px == 0 {
		goto ig
	}
	Fn2582(m, px)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pw))) = 0
ig:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto G
aH:
	if bu == -1 {
		goto ih
	}
	py = g6 + bu
ii:
	pz = g6
	pA = py
	goto h2
ie:
	*(*int32)(unsafe.Add(a, uint32(ao))) = pv
	*(*int32)(unsafe.Add(a, uint32(L))) = g5
	g6 = g5
	goto aH
ih:
	py = aR
	goto ii
cZ:
	pJ = int32(1) << (uint(P) % 32)
	pK = int32(uint32(P) >> 5)
	if 255 < uint32(O) {
		goto ij
	}
	pL = int32(1) << (uint(O) % 32)
	pM = int32(uint32(O) >> 5)
	if uint32(P) < 256 {
		goto ik
	}
	ak = cD
	aC = 1
y:
	bP = ak + 4
	yO = *(*int32)(unsafe.Add(a, uint32(ak)))
	switch yO {
	case 0:
		dJ = aC
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto il
	case 9:
		goto im
	case 16:
		goto in
	case 21:
		goto io
	case 22:
		goto ip
	}
cV:
	O = a3 | 32
	goto cW
cX:
	P = a3 & 95
	goto cY
c0:
	pI = base.B2i32(aB == 0)
	goto c8
c3:
	yC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 65535 < uint32(ae) {
		goto aI
	}
	pH = 8
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(ae)>>8)+pH))))
	yE = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(yD<<(uint(pH)%32)|ae&224)>>3)+264)))
	if yE&pF == 0 {
		goto aI
	}
	a5 = aB
	goto p
c5:
	S = a4
	aB = aB ^ 1
	goto o
c7:
	yy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(ae) < uint32(yy) {
		goto aJ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if uint32(yz) < uint32(ae) {
		goto aJ
	}
	a5 = aB
	goto p
c6:
	yw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(ae) < uint32(yw) {
		goto aK
	}
	yx = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if uint32(yx) < uint32(ae) {
		goto aK
	}
	a5 = aB
	goto p
c2:
	if 255 < uint32(ae) {
		goto aL
	}
	yv = *(*int32)(unsafe.Add(a, uint32(a4+int32(uint32(ae)>>5)<<2)))
	if yv&pF == 0 {
		goto aL
	}
	a5 = aB
	goto p
c1:
	yt = *(*int32)(unsafe.Add(a, uint32(a4)))
	yu = Fn8308(m, yt, ae)
	a = m.M
	if yu == 0 {
		goto iq
	}
	a5 = aB
	goto p
c4:
	ys = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ae == ys {
		a5 = aB
		goto p
	}
	S = S + 8
	goto o
iq:
	S = S + 8
	goto o
aL:
	S = S + 36
	goto o
aK:
	S = S + 12
	goto o
aJ:
	pG = Fn3281(m, ae)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(pG) < uint32(yA) {
		goto ir
	}
	yB = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if !(uint32(yB) < uint32(pG)) {
		a5 = aB
		goto p
	}
ir:
	S = S + 12
	goto o
aI:
	S = S + yC<<5 + 264
	goto o
E:
	C = base.B2i32(dJ == 0)
	goto d
ij:
	if uint32(P) < 256 {
		goto is
	}
	am = cD
	aS = 1
z:
	cE = am + 4
	y4 = *(*int32)(unsafe.Add(a, uint32(am)))
	switch y4 {
	case 0:
		dJ = aS
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto it
	case 9:
		goto iu
	case 16:
		goto iv
	case 21:
		goto iw
	case 22:
		goto ix
	}
ik:
	aj = cD
	av = 1
A:
	bw = aj + 4
	yF = *(*int32)(unsafe.Add(a, uint32(aj)))
	switch yF {
	case 0:
		dJ = av
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto iy
	case 9:
		goto iz
	case 16:
	case 21:
		goto iA
	case 22:
		goto iB
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if O == pO {
		C = av
		goto d
	}
	if P == pO {
		C = av
		goto d
	}
	aj = aj + 8
	goto A
iy:
	yK = *(*int32)(unsafe.Add(a, uint32(bw)))
	yL = Fn8308(m, yK, O)
	a = m.M
	if yL != 0 {
		C = av
		goto d
	}
	yM = *(*int32)(unsafe.Add(a, uint32(bw)))
	yN = Fn8308(m, yM, P)
	a = m.M
	if yN != 0 {
		C = av
		goto d
	}
	aj = aj + 8
	goto A
iz:
	yI = *(*int32)(unsafe.Add(a, uint32(bw+pM<<2)))
	if yI&pL != 0 {
		C = av
		goto d
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(bw+pK<<2)))
	if yJ&pJ != 0 {
		C = av
		goto d
	}
	aj = aj + 36
	goto A
iB:
	pN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(O) < uint32(pN) {
		goto iC
	}
	yG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if uint32(O) <= uint32(yG) {
		C = av
		goto d
	}
iC:
	if uint32(P) < uint32(pN) {
		goto iD
	}
	yH = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if uint32(P) <= uint32(yH) {
		C = av
		goto d
	}
iD:
	aj = aj + 12
	goto A
iA:
	aj = bw
	av = av ^ 1
	goto A
in:
	pQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if O == pQ {
		C = aC
		goto d
	}
	if P == pQ {
		C = aC
		goto d
	}
	ak = ak + 8
	goto y
il:
	yS = *(*int32)(unsafe.Add(a, uint32(bP)))
	yT = Fn8308(m, yS, O)
	a = m.M
	if yT != 0 {
		C = aC
		goto d
	}
	yU = *(*int32)(unsafe.Add(a, uint32(bP)))
	yV = Fn8308(m, yU, P)
	a = m.M
	if yV != 0 {
		C = aC
		goto d
	}
	ak = ak + 8
	goto y
im:
	yR = *(*int32)(unsafe.Add(a, uint32(bP+pM<<2)))
	if yR&pL != 0 {
		C = aC
		goto d
	}
	ak = ak + 36
	goto y
ip:
	pP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(O) < uint32(pP) {
		goto iE
	}
	yP = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if uint32(O) <= uint32(yP) {
		C = aC
		goto d
	}
iE:
	if uint32(P) < uint32(pP) {
		goto iF
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if uint32(P) <= uint32(yQ) {
		C = aC
		goto d
	}
iF:
	ak = ak + 12
	goto y
io:
	ak = bP
	aC = aC ^ 1
	goto y
is:
	al = cD
	aD = 1
B:
	bQ = al + 4
	yW = *(*int32)(unsafe.Add(a, uint32(al)))
	switch yW {
	case 0:
		dJ = aD
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto iG
	case 9:
		goto iH
	case 16:
	case 21:
		goto iI
	case 22:
		goto iJ
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if O == pS {
		C = aD
		goto d
	}
	if P == pS {
		C = aD
		goto d
	}
	al = al + 8
	goto B
iG:
	y0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	y1 = Fn8308(m, y0, O)
	a = m.M
	if y1 != 0 {
		C = aD
		goto d
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	y3 = Fn8308(m, y2, P)
	a = m.M
	if y3 != 0 {
		C = aD
		goto d
	}
	al = al + 8
	goto B
iH:
	yZ = *(*int32)(unsafe.Add(a, uint32(bQ+pK<<2)))
	if yZ&pJ != 0 {
		C = aD
		goto d
	}
	al = al + 36
	goto B
iJ:
	pR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(O) < uint32(pR) {
		goto iK
	}
	yX = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if uint32(O) <= uint32(yX) {
		C = aD
		goto d
	}
iK:
	if uint32(P) < uint32(pR) {
		goto iL
	}
	yY = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if uint32(P) <= uint32(yY) {
		C = aD
		goto d
	}
iL:
	al = al + 12
	goto B
iI:
	al = bQ
	aD = aD ^ 1
	goto B
iw:
	am = cE
	aS = aS ^ 1
	goto z
ix:
	pU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if uint32(O) < uint32(pU) {
		goto iM
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(O) <= uint32(y9) {
		C = aS
		goto d
	}
iM:
	if uint32(P) < uint32(pU) {
		goto iN
	}
	za = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(P) <= uint32(za) {
		C = aS
		goto d
	}
iN:
	am = am + 12
	goto z
iu:
	am = am + 36
	goto z
it:
	y5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	y6 = Fn8308(m, y5, O)
	a = m.M
	if y6 != 0 {
		C = aS
		goto d
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	y8 = Fn8308(m, y7, P)
	a = m.M
	if y8 != 0 {
		C = aS
		goto d
	}
	am = am + 8
	goto z
iv:
	pT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if O == pT {
		C = aS
		goto d
	}
	if P == pT {
		C = aS
		goto d
	}
	am = am + 8
	goto z
cI:
	af = pY + dK
	goto cJ
cK:
	p3 = base.B2i32(aE == 0)
	goto cS
cN:
	zr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 65535 < uint32(af) {
		goto aM
	}
	p2 = 8
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(af)>>8)+p2))))
	zt = *(*int32)(unsafe.Add(a, uint32(T+int32(uint32(zs<<(uint(p2)%32)|af&224)>>3)+264)))
	if zt&p0 == 0 {
		goto aM
	}
	a7 = aE
	goto n
cP:
	T = a6
	aE = aE ^ 1
	goto m
cR:
	zn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(af) < uint32(zn) {
		goto aN
	}
	zo = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if uint32(zo) < uint32(af) {
		goto aN
	}
	a7 = aE
	goto n
cQ:
	zl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(af) < uint32(zl) {
		goto aO
	}
	zm = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if uint32(zm) < uint32(af) {
		goto aO
	}
	a7 = aE
	goto n
cM:
	if 255 < uint32(af) {
		goto aP
	}
	zk = *(*int32)(unsafe.Add(a, uint32(a6+int32(uint32(af)>>5)<<2)))
	if zk&p0 == 0 {
		goto aP
	}
	a7 = aE
	goto n
cL:
	zi = *(*int32)(unsafe.Add(a, uint32(a6)))
	zj = Fn8308(m, zi, af)
	a = m.M
	if zj == 0 {
		goto iO
	}
	a7 = aE
	goto n
cO:
	zh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if af == zh {
		a7 = aE
		goto n
	}
	T = T + 8
	goto m
iO:
	T = T + 8
	goto m
aP:
	T = T + 36
	goto m
aO:
	T = T + 12
	goto m
aN:
	p1 = Fn3281(m, af)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(p1) < uint32(zp) {
		goto iP
	}
	zq = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if !(uint32(zq) < uint32(p1)) {
		a7 = aE
		goto n
	}
iP:
	T = T + 12
	goto m
aM:
	T = T + zr<<5 + 264
	goto m
cx:
	p9 = base.B2i32(aF == 0)
	goto cF
cA:
	zH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 65535 < uint32(ag) {
		goto aQ
	}
	p8 = 8
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(ag)>>8)+p8))))
	zJ = *(*int32)(unsafe.Add(a, uint32(U+int32(uint32(zI<<(uint(p8)%32)|ag&224)>>3)+264)))
	if zJ&p6 == 0 {
		goto aQ
	}
	a9 = aF
	goto l
cC:
	U = a8
	aF = aF ^ 1
	goto k
cE:
	zD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(ag) < uint32(zD) {
		goto aR
	}
	zE = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if uint32(zE) < uint32(ag) {
		goto aR
	}
	a9 = aF
	goto l
cD:
	zB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(ag) < uint32(zB) {
		goto aS
	}
	zC = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if uint32(zC) < uint32(ag) {
		goto aS
	}
	a9 = aF
	goto l
cz:
	if 255 < uint32(ag) {
		goto aT
	}
	zA = *(*int32)(unsafe.Add(a, uint32(a8+int32(uint32(ag)>>5)<<2)))
	if zA&p6 == 0 {
		goto aT
	}
	a9 = aF
	goto l
cy:
	zy = *(*int32)(unsafe.Add(a, uint32(a8)))
	zz = Fn8308(m, zy, ag)
	a = m.M
	if zz == 0 {
		goto iQ
	}
	a9 = aF
	goto l
cB:
	zx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ag == zx {
		a9 = aF
		goto l
	}
	U = U + 8
	goto k
iQ:
	U = U + 8
	goto k
aT:
	U = U + 36
	goto k
aS:
	U = U + 12
	goto k
aR:
	p7 = Fn3281(m, ag)
	a = m.M
	zF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(p7) < uint32(zF) {
		goto iR
	}
	zG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if !(uint32(zG) < uint32(p7)) {
		a9 = aF
		goto l
	}
iR:
	U = U + 12
	goto k
aQ:
	U = U + zH<<5 + 264
	goto k
cr:
	qb = ba | 32
	goto cs
ct:
	qc = ba & 95
	goto cu
cn:
	qg = qf + dL
	goto co
cf:
	qi = bb | 32
	goto cg
ch:
	qj = bb & 95
	goto ci
cc:
	qn = qm + dN
	goto cd
bZ:
	qu = base.B2i32(aG == 0)
	goto b7
b2:
	Aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 65535 < uint32(an) {
		goto aU
	}
	qt = 8
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(an)>>(uint(qp)%32))+qt))))
	Ac = *(*int32)(unsafe.Add(a, uint32(V+int32(uint32(Ab<<(uint(qt)%32)|an&224)>>3)+264)))
	if Ac&qr == 0 {
		goto aU
	}
	bd = aG
	goto j
b4:
	V = bc
	aG = aG ^ 1
	goto i
b6:
	z6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(an) < uint32(z6) {
		goto aV
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(z7) < uint32(an) {
		goto aV
	}
	bd = aG
	goto j
b5:
	z4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(an) < uint32(z4) {
		goto aW
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(z5) < uint32(an) {
		goto aW
	}
	bd = aG
	goto j
b1:
	if 255 < uint32(an) {
		goto aX
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(bc+int32(uint32(an)>>5)<<2)))
	if z3&qr == 0 {
		goto aX
	}
	bd = aG
	goto j
b0:
	z1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	z2 = Fn8308(m, z1, an)
	a = m.M
	if z2 == 0 {
		goto iS
	}
	bd = aG
	goto j
b3:
	z0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if an == z0 {
		bd = aG
		goto j
	}
	V = V + 8
	goto i
iS:
	V = V + 8
	goto i
aX:
	V = V + 36
	goto i
aW:
	V = V + 12
	goto i
aV:
	qs = Fn3281(m, an)
	a = m.M
	z8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(qs) < uint32(z8) {
		goto iT
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if !(uint32(z9) < uint32(qs)) {
		bd = aG
		goto j
	}
iT:
	V = V + 12
	goto i
aU:
	V = V + Aa<<5 + 264
	goto i
bX:
	v = q
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = N
	goto b
bm:
	if b != qW {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
	goto g
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dx, ri, rj, eG, bQ, hZ, h0, h1, eH, rk, rl, h2, h3, h4, rm, eI int32
	var h5, rn, eJ, aA, au, aE, aB, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, h6, ro, h7, h8, rp, h9, ia, ib, b, f int32
	var eK, dy, t, i, v, e, x, u, z, A, C, w, D, B, c, eL int32
	var h, F, G, g, rq, cA, eM, ic, rr, rs, rt, ru, rv, rw, eN, d int32
	var y, dz, bw, rx, bR, dA, eO, id, ry, ie, ig, dB, b7, ih, dC, rz int32
	var ii, dD, rA, rB, rC, ij, ik, rD, il, rE, rF, im, rG, rH, rI, rJ int32
	var rK, rL, rM, bS, rN, rO, rP, in, rQ, rR, rS, rT, eP, rU, eQ, rV int32
	var dE, rW, eR, rX, dF, eS, rY, eT, rZ, dG, r0, eU, r1, dH, io, r2 int32
	var dI, eV, r3, dJ, eW, ip, r4, dK, eX, r5, dL, eY, iq, r6, dM, ir int32
	var a5, r7, r8, is, r9, it, sa, sb, iu, sc, sd, iv, se, sf, sg, iw int32
	var sh, si, b8, sj, dN, a6, sk, sl, ix, sm, iy, sn, so, iz, sp, sq int32
	var iA, sr, ss, st, iB, su, sv, b9, iC, sw, dO, iD, a7, sx, sy, iE int32
	var sz, iF, sA, sB, iG, sC, sD, iH, sE, sF, sG, iI, sH, sI, ca, sJ int32
	var dP, a8, sK, sL, iJ, sM, iK, sN, sO, iL, sP, sQ, iM, sR, sS, sT int32
	var iN, sU, sV, cb, sW, iO, sX, sY, sZ, iP, s0, iQ, iR, aZ, iS, iT int32
	var av, bc, bB, s1, s2, s3, s4, s5, s6, s7, s8, s9, iU, ta, tb, tc int32
	var iV, td, te, iW, bC, tf, iX, eZ, tg, iY, th, iZ, dQ, ti, tj, i0 int32
	var i1, i2, tk, tl, i3, tm, e0, bD, e1, i4, i5, i6, e2, tn, i7, to int32
	var i8, dR, tp, tq, i9, ja, jb, tr, ts, jc, tt, dS, bE, e3, jd, je int32
	var jf, e4, tu, aW, jg, jh, aw, bd, bF, tv, tw, tx, ty, tz, tA, tB int32
	var tC, tD, ji, tE, tF, tG, jj, tH, tI, jk, bG, tJ, jl, dT, tK, tL int32
	var jm, jn, jo, tM, tN, aX, jp, jq, ax, be, bH, tO, tP, tQ, tR, tS int32
	var tT, tU, tV, tW, jr, tX, tY, tZ, js, t0, t1, jt, bI, t2, cc, cB int32
	var bJ, ar, as, aY, ju, jv, ay, bf, bK, t3, t4, t5, t6, t7, t8, t9 int32
	var ua, ub, jw, uc, ud, ue, jx, uf, ug, jy, bL, jz, jA, jB, jC, a0 int32
	var a9, bT, uh, jD, ui, uj, uk, ul, um, un, uo, up, jE, a1, bg, cd int32
	var uq, jF, ur, us, ut, uu, uv, uw, ux, jG, a2, bh, ce, uy, jH, uz int32
	var uA, uB, uC, uD, uE, uF, jI, a3, bx, cC, uG, jJ, uH, uI, uJ, uK int32
	var jK, uL, uM, dU, ag, uN, uO, e5, uP, uQ, cD, uR, uS, uT, uU, uV int32
	var e6, e7, uW, uX, jL, jM, jN, jO, jP, jQ, e8, jR, jS, jT, jU, e9 int32
	var uY, uZ, u0, fa, u1, dV, u2, cE, jV, bi, u3, jW, cf, u4, u5, u6 int32
	var u7, u8, u9, fb, va, vb, cF, vc, dW, vd, ve, vf, fc, fd, vg, vh int32
	var jX, jY, jZ, j0, j1, j2, fe, j3, j4, j5, j6, vi, vj, vk, bU, vl int32
	var j7, vm, vn, j8, vo, vp, ff, fg, cG, vq, fh, vr, ba, bV, j9, vs int32
	var vt, vu, vv, vw, vx, vy, fi, vz, vA, cH, vB, vC, vD, vE, vF, fj int32
	var fk, vG, vH, ka, kb, kc, kd, ke, kf, fl, kg, kh, ki, kj, fm, vI int32
	var vJ, vK, fn, vL, kk, vM, cI, vN, by, vO, kl, bM, vP, bW, vQ, vR int32
	var vS, vT, vU, bz, bA, bj, km, kn, ko, kp, cJ, kq, fo, vV, kr, cg int32
	var ks, fp, dX, vW, vX, kt, vY, vZ, v0, v1, fq, v2, v3, v4, fr, fs int32
	var v5, v6, ku, kv, kw, kx, ky, kz, ft, kA, kB, kC, kD, v7, cK, kE int32
	var v8, kF, v9, kG, wa, kH, kI, bX, wb, cL, kJ, kK, wc, wd, fu, we int32
	var wf, wg, fv, fw, wh, wi, kL, kM, kN, kO, kP, kQ, fx, kR, kS, fy int32
	var kT, kU, wj, fz, kV, wk, cM, kW, wl, wm, kX, wn, wo, kY, wp, fA int32
	var wq, fB, wr, cN, ws, wt, wu, wv, fC, fD, ww, wx, kZ, k0, k1, k2 int32
	var k3, k4, fE, k5, k6, k7, k8, fF, wy, wz, wA, k9, la, fG, wB, wC int32
	var wD, wE, fH, fI, wF, wG, lb, lc, ld, le, lf, lg, fJ, lh, li, lj int32
	var ch, fK, wH, lk, ll, wI, lm, wJ, wK, dY, wL, wM, wN, wO, wP, wQ int32
	var fL, fM, wR, wS, ln, lo, lp, lq, lr, ls, fN, lt, lu, fO, lv, lw int32
	var wT, fP, lx, wU, cO, ly, wV, wW, lz, wX, wY, lA, lB, dZ, wZ, fQ int32
	var lC, w0, w1, w2, fR, w3, w4, w5, fS, fT, w6, w7, lD, lE, lF, lG int32
	var lH, lI, fU, lJ, lK, fV, lL, lM, w8, d0, lN, w9, cP, lO, xa, xb int32
	var lP, xc, xd, lQ, lR, fW, xe, fX, cQ, xf, xg, xh, xi, fY, fZ, xj int32
	var xk, lS, lT, lU, lV, lW, lX, f0, lY, lZ, l3, l4, f1, xl, xm, xn int32
	var l5, cR, ci, xo, xp, xq, xr, f2, f3, xs, xt, l6, l7, l8, l9, ma int32
	var mb, f4, mc, md, me, mf, cS, mg, xu, mh, xv, cT, mi, f5, xw, mj int32
	var cj, mk, f6, d1, d2, xx, xy, ml, xz, xA, xB, mm, d3, xC, xD, xE int32
	var f7, f8, xF, xG, mn, mo, mp, mq, mr, ms, f9, xH, mt, xI, d4, mu int32
	var bY, ck, xJ, mv, xK, xL, mw, d5, d6, ga, cl, xM, xN, mx, my, mz int32
	var mA, bZ, cm, xO, mB, xP, xQ, mC, d7, d8, gb, cn, gc, xR, mD, gd int32
	var xS, mE, mF, mG, mH, mI, b0, co, xT, mJ, xU, xV, mK, d9, ea, ge int32
	var cp, eb, xW, xX, mL, mM, mN, xY, xZ, mO, ec, x0, x1, mP, mQ, mR int32
	var x2, x3, mS, mT, mU, mV, mW, b1, cq, x4, mX, x5, x6, mY, ed, ee int32
	var gf, cr, cU, mZ, m0, cV, m1, m2, m3, m4, m5, m6, x7, m7, x8, x9 int32
	var ya, m8, m9, na, yb, yc, nb, nc, ef, yd, ye, yf, gg, gh, yg, yh int32
	var nd, ne, nf, ng, nh, ni, gi, yi, nj, yj, eg, nk, yk, nl, gj, yl int32
	var gk, gl, ym, cW, yn, yo, yp, gm, gn, yq, yr, nm, nn, no, np, nq int32
	var nr, gp, ns, nt, nu, nv, gq, ys, yt, yu, nw, yv, cs, eh, gr, yw int32
	var yx, gs, gt, yy, yz, nx, ny, nz, nA, nB, nC, gu, yA, nD, yB, ei int32
	var nE, cX, cY, cZ, k, l, n, o, p, q, r, s, c0, c1, aC, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, aU, ct, ah, H, bk, ao, bb, E, ap int32
	var aV, aq, yC, nF, nG, yD, K, I, aD, at, nH, J, cu, bl, j, nI int32
	var gv, gw, nJ, nK, yE, yF, nL, nM, nN, yG, nO, gx, gy, nP, nQ, yH int32
	var yI, nR, nS, nT, yJ, yK, nU, nV, gz, gA, nW, nX, yL, yM, nY, nZ int32
	var n0, yN, yO, n1, n2, gB, gC, n3, n4, n5, gD, n6, n7, n8, yP, gE int32
	var yQ, ej, yR, ek, gF, gG, yS, n9, yT, oa, el, gH, ob, oc, od, gI int32
	var oe, gJ, yU, yV, yW, of, yX, og, oh, yY, yZ, y0, y1, oi, oj, y2 int32
	var gK, gL, ok, gM, y3, ol, om, gN, y4, y5, on, cv, oo, op, oq, or int32
	var gO, y6, os, y7, y8, y9, za, zb, gP, gQ, zc, zd, ot, ou, ov, ow int32
	var ox, oy, gR, oz, ze, oA, da, oB, oC, oD, zf, oE, zg, zh, db, zi int32
	var zj, zk, zl, zm, zn, gS, gT, zo, zp, oF, oG, oH, oI, oJ, oK, gU int32
	var oL, zq, gV, oM, oN, gW, oO, zr, dc, oP, zs, zt, oQ, zu, zv, oR int32
	var dd, oS, oT, zw, oU, oV, gX, zx, zy, zz, oW, zA, oX, gY, gZ, oY int32
	var oZ, zB, zC, o0, o1, g0, zD, zE, zF, o2, zG, o3, zH, o4, zI, zJ int32
	var g1, o5, o6, o7, g2, zK, o8, zL, o9, zM, zN, g3, pa, em, g4, zO int32
	var zP, pb, zQ, zR, pc, zS, zT, pd, zU, zV, g5, pe, en, g6, zW, zX int32
	var zY, zZ, z0, z1, z2, z3, z4, z5, b2, b3, ak, al, am, an, aj, pf int32
	var z6, pg, ph, pi, pj, z7, z8, g7, z9, Aa, Ab, g8, g9, Ac, Ad, pk int32
	var pl, pm, pn, po, pp, ha, pq, pr, ps, pt, Ae, de, pu, Af, Ag, pv int32
	var Ah, eo, ep, df, eq, er, pw, hb, Ai, hc, px, Aj, py, b4, hd, Ak int32
	var Al, es, pz, et, eu, he, pA, Am, pB, An, hf, Ao, Ap, Aq, hg, hh int32
	var Ar, As, pC, pD, pE, pF, pG, pH, hi, pI, pJ, pK, pL, At, dg, pM int32
	var Au, Av, pN, Aw, Ax, Ay, hj, Az, AA, AB, hk, hl, AC, AD, pO, pP int32
	var pQ, pR, pS, pT, hm, pU, pV, pW, pX, AE, dh, pY, AF, AG, pZ, AH int32
	var p0, p1, AI, p2, p3, p4, p5, p6, AJ, AK, b5, AL, AM, AN, a4, p7 int32
	var p8, az, bm, bN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, p9, AX, AY int32
	var AZ, qa, A0, A1, qb, bO, qc, di, A2, qd, qe, A3, qf, hn, qg, qh int32
	var ho, qi, qj, qk, dj, ql, A4, A5, dk, dl, dm, dn, do, dp, cw, A6 int32
	var qm, hp, A7, hq, qn, A8, bn, bo, bp, bq, br, bs, bt, bu, bv, qo int32
	var qp, qq, qr, ev, qs, qt, qu, A9, hr, hs, ht, ew, qv, cx, hu, hv int32
	var hw, Ba, ex, Bb, Bc, Bd, hx, hy, Be, Bf, qw, qx, qy, qz, qA, qB int32
	var hz, Bg, qC, Bh, ey, qD, qE, ez, bP, cy, qF, b6, eA, eB, eC, qG int32
	var qH, hA, Bi, qI, qJ, dq, Bj, Bk, Bl, hB, hC, Bm, Bn, qK, qL, qM int32
	var qN, qO, qP, hD, qQ, qR, qS, qT, Bo, Bp, Bq, qU, Br, Bs, qV, dr int32
	var hE, qW, Bt, Bu, hF, hG, Bv, Bw, qX, qY, qZ, q0, q1, q2, hH, Bx int32
	var q3, By, eD, q4, hI, hJ, eE, ds, hK, hL, hM, q5, Bz, BA, hN, q6 int32
	var eF, hO, BB, BC, BD, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, dt, du, hP, dv, cz, hQ, hR int32
	var hS, hT, hU, hV, BE, BF, BG, BH, BI, hW, hX, BJ, BK, q7, q8, q9 int32
	var ra, rb, rc, hY, rd, re, rf, rg, dw, rh, BL, BM, ai int32
	var BN, BO, BP, BQ, BR, BS int64
	dx = 0
	ri = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	rj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	eG = l0 + 112
	bQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	hZ = l0 + 108
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 35 < uint32(h0-bQ) {
		eI = bQ
		goto H
	}
	h1 = bQ + 36
	if h1 <= h0 {
		eI = bQ
		goto H
	}
	eH = l0 + 104
	rk = *(*int32)(unsafe.Add(a, uint32(eH)))
	rl = base.I32_div_s(h1, int32(4))
	h2 = bQ + rl + 1060
	h3 = Fn2581(m, rk, h2)
	a = m.M
	if h3 != 0 {
		goto aX
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if h4 == 0 {
		goto aY
	}
	Fn2582(m, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
aY:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
I:
	ai = -9
c:
	return ai
H:
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 36
	h5 = l0 + 104
	rn = *(*int32)(unsafe.Add(a, uint32(h5)))
	eJ = rn + bQ
	*(*int64)(unsafe.Add(a, uint32(eJ+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(eJ+24))) = l2
	aA = l0
	au = l1
	aE = ri
	aB = rj
	aF = eG
	aG = bQ
	aH = eJ
	aI = hZ
	aJ = h5
	aK = l0 + 100
	aL = l0 + 92
	aM = l0 + 96
	aN = l0 + 116
	aO = l0 + 120
	aP = l0 + 124
	aQ = dx
	aR = dx
	aS = dx
	aT = dx
f:
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ro = *(*int32)(unsafe.Add(a, uint32(au)))
	if ro != 14 {
		h9 = au
		goto U
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(au+12)))
	if h7 == 0 {
		goto V
	}
	if uint32(h7) <= uint32((aB-h6)>>2) {
		goto V
	}
	ia = au
	ib = 0
aZ:
	b = aA
	f = ia
	eK = ib
	dy = aE
	t = aB
	i = aF
	v = aG
	e = aH
	x = aI
	u = aJ
	z = aK
	A = aL
	C = aM
	w = aN
	D = aO
	B = aP
	c = h6
	eL = aQ
	h = aR
	F = aS
	G = aT
W:
	switch eK {
	case 0:
		goto a0
	default:
	}
	g = dy + 1
	if g&4095 != 0 {
		goto X
	}
	rq = 0
	cA = *(*int32)(unsafe.Add(a, _consts[16]))
	eM = cA + 12
	ic = *(*int32)(unsafe.Add(a, uint32(eM)))
	if ic&16 == rq {
		goto a1
	}
	rr = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = rr & -17
	Fn4587(m, cA)
	a = m.M
a1:
	if ic&8 == 0 {
		goto Y
	}
	rs = Fn4669(m, cA)
	a = m.M
	if 0 <= rs {
		goto Y
	}
	eN = -1
Z:
	if eN == 0 {
		goto X
	}
	return -10
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = h2
	*(*int32)(unsafe.Add(a, uint32(eH))) = h3
	rm = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eI = rm
	goto H
U:
	ia = h9
	ib = 1
	goto aZ
V:
	h8 = au + 4
	rp = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = h8 + rp<<2
	goto U
J:
	*(*int32)(unsafe.Add(a, uint32(cz+20))) = hR
	*(*int32)(unsafe.Add(a, uint32(cz+16))) = dt
	BE = *(*int32)(unsafe.Add(a, uint32(hQ+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = BE
	BF = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(BF-du) < 36 {
		goto a2
	}
	BG = *(*int32)(unsafe.Add(a, uint32(u)))
	rf = BG
	rg = cz
a3:
	dw = rf + du
	*(*int32)(unsafe.Add(a, uint32(dw+16))) = dt
	rh = 24
	BL = *(*int32)(unsafe.Add(a, uint32(rg+rh)))
	*(*int32)(unsafe.Add(a, uint32(dw+rh))) = BL
	*(*int32)(unsafe.Add(a, uint32(dw+32))) = dv
	*(*int32)(unsafe.Add(a, uint32(dw+28))) = 3
	BM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = BM + 36
	aA = b
	au = dt
	aE = hP
	aB = t
	aF = i
	aG = du
	aH = dw
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = hS
	aR = hT
	aS = hU
	aT = hV
	goto f
b:
	b = L
	f = N
	eK = 1
	dy = O
	t = P
	i = Q
	v = R
	e = S
	x = T
	u = U
	z = V
	A = W
	C = X
	w = Y
	D = Z
	B = aa
	c = ab
	eL = ac
	h = ad
	F = ae
	G = af
	goto W
K:
	q5 = eE + 4
	Bz = *(*int32)(unsafe.Add(a, uint32(q5)))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = BA
	hN = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = hN + 20
	eF = *(*int32)(unsafe.Add(a, uint32(q6)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN+16)))
	if hO == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(hO+20))) = eF
a5:
	if eF == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(eF+16))) = hO
a6:
	BB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = BB
	*(*int32)(unsafe.Add(a, uint32(B))) = hN
	BC = *(*int32)(unsafe.Add(a, uint32(ds)))
	BD = *(*int32)(unsafe.Add(a, uint32(b)))
	L = b
	N = ds + BC<<2 + 4
	O = hI
	P = t
	Q = i
	R = hJ
	S = eE
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = BD
	ac = ds
	ad = hK
	ae = hL
	af = hM
	goto b
aa:
	qG = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	if qE < qG {
		goto ab
	}
	if qG == 2147483647 {
		goto ab
	}
	hI = ez
	hJ = cy
	eE = bP
	ds = b6
	hK = eA
	hL = eB
	hM = eC
	goto K
ac:
	Ba = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if Ba <= hr {
		qE = hr
		ez = hs
		bP = ew
		cy = ht
		qF = 0
		b6 = cx
		eA = hu
		eB = hv
		eC = hw
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ew+20))) = qv
	*(*int32)(unsafe.Add(a, uint32(ew+16))) = cx
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	Bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 35 < uint32(Bb-ex) {
		qC = ex
		goto a7
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(b+108)))
	Bd = *(*int32)(unsafe.Add(a, uint32(b+112)))
	hx = Bd + 36
	if hx <= Bc {
		hz = 0
		goto a8
	}
	hy = b + 104
	Be = *(*int32)(unsafe.Add(a, uint32(hy)))
	Bf = base.I32_div_s(hx, int32(4))
	qw = hx + Bf + 1024
	qx = Fn2581(m, Be, qw)
	a = m.M
	if qx != 0 {
		goto a9
	}
	qy = *(*int32)(unsafe.Add(a, uint32(hy)))
	if qy == 0 {
		goto ba
	}
	Fn2582(m, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
ba:
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = qz
	qA = qz
	qB = -9
bb:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = qA
	hz = qB
a8:
	if hz < 0 {
		ai = hz
		goto c
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(i)))
	qC = Bg
a7:
	*(*int32)(unsafe.Add(a, uint32(i))) = qC + 36
	Bh = *(*int32)(unsafe.Add(a, uint32(u)))
	ey = Bh + ex
	*(*int32)(unsafe.Add(a, uint32(ey+32))) = ht
	*(*int64)(unsafe.Add(a, uint32(ey+24))) = 60129542144
	qD = cx + 12
	*(*int32)(unsafe.Add(a, uint32(ey+16))) = qD
	aA = b
	au = qD
	aE = hs
	aB = t
	aF = i
	aG = ex
	aH = ey
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = cx
	aR = hu
	aS = hv
	aT = hw
	goto f
ad:
	A9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	L = b
	N = ev + A9<<2
	O = qo
	P = t
	Q = i
	R = qp
	S = qq
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = qr
	ac = ev
	ad = qs
	ae = qt
	af = qu
	goto b
u:
	aU = c0
	ct = c1
	ah = v
	H = c2
	bk = c3
	ao = c4
	bb = c5
	E = c6
	ap = c7
	aV = c8
	aq = c9
v:
	switch ct {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	default:
	}
	pj = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if pj == 2147483647 {
		goto bg
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if pj < z7 {
		eo = aU
		ep = ah
		df = H
		eq = ao
		er = E
		goto ae
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int32)(unsafe.Add(a, uint32(H+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(H+16))) = E
	z8 = *(*int32)(unsafe.Add(a, uint32(x)))
	g7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(z8-g7) < 36 {
		goto bh
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(u)))
	ps = z9
	pt = H
bi:
	Ae = *(*int32)(unsafe.Add(a, uint32(E)))
	de = ps + g7
	pu = 24
	Af = *(*int32)(unsafe.Add(a, uint32(pt+pu)))
	*(*int32)(unsafe.Add(a, uint32(de+pu))) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Ag + 36
	*(*int32)(unsafe.Add(a, uint32(de+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(de+32))) = ah
	pv = 2
	*(*int32)(unsafe.Add(a, uint32(de+16))) = E + Ae<<(uint(pv)%32)
	Ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = b
	au = E + Ah<<(uint(pv)%32)
	aE = aC
	aB = t
	aF = i
	aG = g7
	aH = de
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = E
	aR = ap
	aS = aV
	aT = aq
	goto f
a:
	c0 = k
	c1 = 0
	aC = l
	c2 = n
	c3 = o
	c4 = p
	c5 = q
	c6 = r
	c7 = s
	c8 = F
	c9 = G
	goto u
w:
	k = f
	l = cX
	n = e
	o = 1
	p = c
	q = cY
	r = cZ
	s = h
	goto a
a0:
	cX = dy
	cY = 0
	cZ = eL
	goto w
X:
	d = f + 4
	y = 1
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	switch dz {
	case 0:
		k = f
		l = g
		n = e
		o = y
		p = c
		q = dz
		r = d
		s = h
		goto a
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	case 4:
		goto bm
	case 5:
		goto bn
	case 6:
		goto bo
	case 7:
		goto bp
	case 8:
		goto bq
	default:
		ai = -1
		goto c
	case 11:
		goto br
	case 12:
		goto bs
	case 13:
		goto bt
	case 14, 15:
		goto bu
	case 16:
		goto bv
	case 17:
		goto bw
	case 18:
		goto bx
	case 19:
		goto by
	case 20:
		goto bz
	case 23:
		goto bA
	case 24:
		goto bB
	case 26:
		goto bC
	case 27:
		goto bD
	case 28:
		goto bE
	case 29:
		goto bF
	case 30:
		goto bG
	case 31:
		goto bH
	case 32:
		goto bI
	case 33:
		goto bJ
	case 34:
		goto bK
	case 35:
		goto bL
	case 36:
		goto bM
	case 37:
		goto bN
	case 38:
		goto bO
	case 39:
		goto bP
	case 40:
		goto bQ
	case 41:
		goto bR
	}
Y:
	rt = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	ru = Fn5362(m)
	a = m.M
	if ru == 0 {
		goto af
	}
	rv = Fn5336(m)
	a = m.M
	if rt != rv {
		goto af
	}
	rw = Fn7546(m, cA)
	a = m.M
	if !(0 <= rw) {
		eN = -1
		goto Z
	}
af:
	eN = 0
	goto Z
bn:
	yk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	nl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32((c-yk)>>2) < uint32(nl) {
		qo = g
		qp = v
		qq = e
		qr = c
		ev = d
		qs = h
		qt = F
		qu = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c - nl<<2
	gj = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = gj
	yl = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = yl
	gk = *(*int32)(unsafe.Add(a, uint32(b+108)))
	gl = *(*int32)(unsafe.Add(a, uint32(b+112)))
	ym = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if ym == 0 {
		cs = gl
		eh = e
		gr = gk
		goto ag
	}
	if gj < 0 {
		cs = gl
		eh = e
		gr = gk
		goto ag
	}
	cW = gj<<2 + 4
	if uint32(gk-gl) < uint32(cW) {
		goto bS
	}
	yn = *(*int32)(unsafe.Add(a, uint32(b+104)))
	nu = yn
	nv = e
bT:
	gq = b + 112
	if cW == 0 {
		goto bU
	}
	ys = *(*int32)(unsafe.Add(a, uint32(gq)))
	yt = *(*int32)(unsafe.Add(a, uint32(b+100)))
	base.MemoryCopy(m, nu+ys, yt, cW)
bU:
	yu = *(*int32)(unsafe.Add(a, uint32(gq)))
	nw = yu + cW
	*(*int32)(unsafe.Add(a, uint32(gq))) = nw
	yv = *(*int32)(unsafe.Add(a, uint32(b+108)))
	cs = nw
	eh = nv
	gr = yv
ag:
	*(*int32)(unsafe.Add(a, uint32(eh+20))) = c
	*(*int32)(unsafe.Add(a, uint32(eh+16))) = d
	if 35 < uint32(gr-cs) {
		nD = cs
		goto bV
	}
	yw = *(*int32)(unsafe.Add(a, uint32(b+108)))
	yx = *(*int32)(unsafe.Add(a, uint32(b+112)))
	gs = yx + 36
	if gs <= yw {
		gu = 0
		goto bW
	}
	gt = b + 104
	yy = *(*int32)(unsafe.Add(a, uint32(gt)))
	yz = base.I32_div_s(gs, int32(4))
	nx = gs + yz + 1024
	ny = Fn2581(m, yy, nx)
	a = m.M
	if ny != 0 {
		goto bX
	}
	nz = *(*int32)(unsafe.Add(a, uint32(gt)))
	if nz == 0 {
		goto bY
	}
	Fn2582(m, nz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
bY:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = nA
	nB = nA
	nC = -9
bZ:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = nB
	gu = nC
bW:
	if gu < 0 {
		ai = gu
		goto c
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b+112)))
	nD = yA
bV:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = nD + 36
	yB = *(*int32)(unsafe.Add(a, uint32(b+104)))
	ei = yB + cs
	*(*int32)(unsafe.Add(a, uint32(ei+32))) = v
	*(*int64)(unsafe.Add(a, uint32(ei+24))) = 55834574848
	nE = f + 12
	*(*int32)(unsafe.Add(a, uint32(ei+16))) = nE
	aA = b
	au = nE
	aE = g
	aB = t
	aF = i
	aG = cs
	aH = ei
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
bm:
	yc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	nb = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(nb) <= uint32((c-yc)>>2) {
		goto b0
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
bs:
	x7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m7 = x7 << 1
	x8 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if m7 < x8 {
		goto b1
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = b
	N = d + x9<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bK:
	b1 = 1
	cq = 0
	x4 = *(*int32)(unsafe.Add(a, uint32(d)))
	mX = x4 << (uint(b1) % 32)
	x5 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if x5 <= mX {
		k = f
		l = g
		n = e
		o = b1
		p = c
		q = cq
		r = d
		s = h
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(b+100)))
	mY = x6 + mX<<2
	ed = *(*int32)(unsafe.Add(a, uint32(mY)))
	if ed == 0 {
		k = f
		l = g
		n = e
		o = b1
		p = c
		q = cq
		r = d
		s = h
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(mY+4)))
	if ee == 0 {
		k = f
		l = g
		n = e
		o = b1
		p = c
		q = cq
		r = d
		s = h
		goto a
	}
	if uint32(ee) < uint32(ed) {
		k = f
		l = g
		n = e
		o = b1
		p = c
		q = cq
		r = d
		s = h
		goto a
	}
	if uint32(ee) <= uint32(ed) {
		m6 = c
		goto b2
	}
	gf = ed
	cr = c
b3:
	if uint32(t) <= uint32(cr) {
		k = f
		l = g
		n = e
		o = b1
		p = cr
		q = cq
		r = d
		s = h
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 255 < uint32(cU) {
		m0 = cU
		goto b4
	}
	if uint32(cU+-65) < 26 {
		goto b5
	}
	mZ = cU
b6:
	m0 = mZ
b4:
	cV = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 255 < uint32(cV) {
		m2 = cV
		goto b7
	}
	if uint32(cV+-65) < 26 {
		goto b8
	}
	m1 = cV
b9:
	m2 = m1
b7:
	if m0 != m2 {
		k = f
		l = g
		n = e
		o = b1
		p = cr
		q = cq
		r = d
		s = h
		goto a
	}
	m3 = 4
	m4 = cr + m3
	m5 = gf + m3
	if uint32(m5) < uint32(ee) {
		gf = m5
		cr = m4
		goto b3
	}
	m6 = m4
b2:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = m6
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bO:
	b0 = 1
	co = 0
	xT = *(*int32)(unsafe.Add(a, uint32(d)))
	mJ = xT << (uint(b0) % 32)
	xU = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if xU <= mJ {
		k = f
		l = g
		n = e
		o = b0
		p = c
		q = co
		r = d
		s = h
		goto a
	}
	xV = *(*int32)(unsafe.Add(a, uint32(b+100)))
	mK = xV + mJ<<2
	d9 = *(*int32)(unsafe.Add(a, uint32(mK)))
	if d9 == 0 {
		k = f
		l = g
		n = e
		o = b0
		p = c
		q = co
		r = d
		s = h
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(mK+4)))
	if ea == 0 {
		k = f
		l = g
		n = e
		o = b0
		p = c
		q = co
		r = d
		s = h
		goto a
	}
	if uint32(ea) < uint32(d9) {
		k = f
		l = g
		n = e
		o = b0
		p = c
		q = co
		r = d
		s = h
		goto a
	}
	if uint32(ea) <= uint32(d9) {
		mW = c
		goto ca
	}
	ge = d9
	cp = c
cb:
	if uint32(t) <= uint32(cp) {
		k = f
		l = g
		n = e
		o = b0
		p = cp
		q = co
		r = d
		s = h
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1114111 < uint32(eb) {
		mL = 0
		goto cc
	}
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(eb)>>6)&67108862)+uint32(_consts[11]))))
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(xW<<8|eb&127<<1)+uint32(_consts[12]))))
	mL = xX
cc:
	mM = mL << 4
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[13])))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+uint32(_consts[14]))))
	if xY&64 == 0 {
		goto cd
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(mN&65535<<2)+uint32(_consts[15])))
	mO = xZ
ce:
	ec = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1114111 < uint32(ec) {
		mP = 0
		goto cf
	}
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ec)>>6)&67108862)+uint32(_consts[11]))))
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(x0<<8|ec&127<<1)+uint32(_consts[12]))))
	mP = x1
cf:
	mQ = mP << 4
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[13])))
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(mQ)+uint32(_consts[14]))))
	if x2&64 == 0 {
		goto cg
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(mR&65535<<2)+uint32(_consts[15])))
	mS = x3
ch:
	if mO != mS {
		k = f
		l = g
		n = e
		o = b0
		p = cp
		q = co
		r = d
		s = h
		goto a
	}
	mT = 4
	mU = cp + mT
	mV = ge + mT
	if uint32(mV) < uint32(ea) {
		ge = mV
		cp = mU
		goto cb
	}
	mW = mU
ca:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = mW
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bG:
	bZ = 1
	cm = 0
	xO = *(*int32)(unsafe.Add(a, uint32(d)))
	mB = xO << (uint(bZ) % 32)
	xP = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if xP <= mB {
		k = f
		l = g
		n = e
		o = bZ
		p = c
		q = cm
		r = d
		s = h
		goto a
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	mC = xQ + mB<<2
	d7 = *(*int32)(unsafe.Add(a, uint32(mC)))
	if d7 == 0 {
		k = f
		l = g
		n = e
		o = bZ
		p = c
		q = cm
		r = d
		s = h
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(mC+4)))
	if d8 == 0 {
		k = f
		l = g
		n = e
		o = bZ
		p = c
		q = cm
		r = d
		s = h
		goto a
	}
	if uint32(d8) < uint32(d7) {
		k = f
		l = g
		n = e
		o = bZ
		p = c
		q = cm
		r = d
		s = h
		goto a
	}
	if uint32(d8) <= uint32(d7) {
		mI = c
		goto ci
	}
	gb = d7
	cn = c
cj:
	if uint32(t) <= uint32(cn) {
		k = f
		l = g
		n = e
		o = bZ
		p = cn
		q = cm
		r = d
		s = h
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 127 < uint32(gc) {
		mD = gc
		goto ck
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[10]))))
	mD = xR
ck:
	gd = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 127 < uint32(gd) {
		mE = gd
		goto cl
	}
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[10]))))
	mE = xS
cl:
	if mD != mE {
		k = f
		l = g
		n = e
		o = bZ
		p = cn
		q = cm
		r = d
		s = h
		goto a
	}
	mF = 4
	mG = cn + mF
	mH = gb + mF
	if uint32(mH) < uint32(d8) {
		gb = mH
		cn = mG
		goto cj
	}
	mI = mG
ci:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = mI
	ac = d
	ad = h
	ae = F
	af = G
	goto b
br:
	bY = 1
	ck = 0
	xJ = *(*int32)(unsafe.Add(a, uint32(d)))
	mv = xJ << (uint(bY) % 32)
	xK = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if xK <= mv {
		k = f
		l = g
		n = e
		o = bY
		p = c
		q = ck
		r = d
		s = h
		goto a
	}
	xL = *(*int32)(unsafe.Add(a, uint32(b+100)))
	mw = xL + mv<<2
	d5 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if d5 == 0 {
		k = f
		l = g
		n = e
		o = bY
		p = c
		q = ck
		r = d
		s = h
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(mw+4)))
	if d6 == 0 {
		k = f
		l = g
		n = e
		o = bY
		p = c
		q = ck
		r = d
		s = h
		goto a
	}
	if uint32(d6) < uint32(d5) {
		k = f
		l = g
		n = e
		o = bY
		p = c
		q = ck
		r = d
		s = h
		goto a
	}
	if uint32(d6) <= uint32(d5) {
		mA = c
		goto cm
	}
	ga = d5
	cl = c
cn:
	if uint32(t) <= uint32(cl) {
		k = f
		l = g
		n = e
		o = bY
		p = cl
		q = ck
		r = d
		s = h
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(cl)))
	xN = *(*int32)(unsafe.Add(a, uint32(ga)))
	if xM != xN {
		k = f
		l = g
		n = e
		o = bY
		p = cl
		q = ck
		r = d
		s = h
		goto a
	}
	mx = 4
	my = cl + mx
	mz = ga + mx
	if uint32(mz) < uint32(d6) {
		ga = mz
		cl = my
		goto cn
	}
	mA = my
cm:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = mA
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	mm = b + 112
	d3 = *(*int32)(unsafe.Add(a, uint32(mm)))
	xC = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if 35 < uint32(xC-d3) {
		mt = d3
		goto co
	}
	xD = *(*int32)(unsafe.Add(a, uint32(b+108)))
	xE = *(*int32)(unsafe.Add(a, uint32(b+112)))
	f7 = xE + 36
	if f7 <= xD {
		f9 = 0
		goto cp
	}
	f8 = b + 104
	xF = *(*int32)(unsafe.Add(a, uint32(f8)))
	xG = base.I32_div_s(f7, int32(4))
	mn = f7 + xG + 1024
	mo = Fn2581(m, xF, mn)
	a = m.M
	if mo != 0 {
		goto cq
	}
	mp = *(*int32)(unsafe.Add(a, uint32(f8)))
	if mp == 0 {
		goto cr
	}
	Fn2582(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
cr:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = mq
	mr = mq
	ms = -9
cs:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = mr
	f9 = ms
cp:
	if f9 < 0 {
		ai = f9
		goto c
	}
	xH = *(*int32)(unsafe.Add(a, uint32(b+112)))
	mt = xH
co:
	*(*int32)(unsafe.Add(a, uint32(mm))) = mt + 36
	xI = *(*int32)(unsafe.Add(a, uint32(b+104)))
	d4 = xI + d3
	*(*int32)(unsafe.Add(a, uint32(d4+32))) = v
	*(*int64)(unsafe.Add(a, uint32(d4+24))) = 68719476736
	mu = f + 8
	*(*int32)(unsafe.Add(a, uint32(d4+16))) = mu
	aA = b
	au = mu
	aE = g
	aB = t
	aF = i
	aG = d3
	aH = d4
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
bE:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	cT = e + 4
	mi = b + 124
	f5 = *(*int32)(unsafe.Add(a, uint32(mi)))
	if f5 == 0 {
		goto ct
	}
	xw = *(*int32)(unsafe.Add(a, uint32(f5+20)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = xw
	cj = f5
cu:
	mk = b + 120
	f6 = *(*int32)(unsafe.Add(a, uint32(mk)))
	if f6 == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(f6+16))) = cj
cv:
	*(*int32)(unsafe.Add(a, uint32(cj+20))) = f6
	*(*int32)(unsafe.Add(a, uint32(cj+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(mk))) = cj
	d1 = cj
cw:
	*(*int32)(unsafe.Add(a, uint32(cT))) = d1
	if d1 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = -1
	d2 = 0
	xx = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(xx+4))) = d2
	xy = *(*int32)(unsafe.Add(a, uint32(cT)))
	ml = b + 116
	xz = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(xy+12))) = xz
	xA = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(xA+8))) = d2
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	xB = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = xB
	hr = d2
	hs = g
	ht = v
	ew = e
	qv = c
	cx = d
	hu = h
	hv = F
	hw = G
	goto ac
by:
	lA = e + 4
	lB = *(*int32)(unsafe.Add(a, uint32(b+116)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lB
	if lB != 0 {
		goto cx
	}
	return -2
bx:
	kH = e + 4
	kI = *(*int32)(unsafe.Add(a, uint32(b+116)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kI
	if kI != 0 {
		goto cy
	}
	return -2
bA:
	cJ = e + 4
	kq = b + 124
	fo = *(*int32)(unsafe.Add(a, uint32(kq)))
	if fo == 0 {
		goto cz
	}
	vV = *(*int32)(unsafe.Add(a, uint32(fo+20)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = vV
	cg = fo
cA:
	ks = b + 120
	fp = *(*int32)(unsafe.Add(a, uint32(ks)))
	if fp == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(fp+16))) = cg
cB:
	*(*int32)(unsafe.Add(a, uint32(cg+20))) = fp
	*(*int32)(unsafe.Add(a, uint32(cg+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ks))) = cg
	dX = cg
cC:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dX
	if dX == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = -1
	vW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(vW+4))) = d
	vX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	kt = b + 116
	vY = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(vX+12))) = vY
	vZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(vZ+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	v0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(kt))) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	fq = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if uint32(v1-fq) < 36 {
		goto cD
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	kC = v2
	kD = e
cE:
	v7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = kC + fq
	kE = 24
	v8 = *(*int32)(unsafe.Add(a, uint32(kD+kE)))
	*(*int32)(unsafe.Add(a, uint32(cK+kE))) = v8
	kF = b + 112
	v9 = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = v9 + 36
	*(*int32)(unsafe.Add(a, uint32(cK+28))) = 7
	*(*int32)(unsafe.Add(a, uint32(cK+32))) = v
	kG = 2
	*(*int32)(unsafe.Add(a, uint32(cK+16))) = d + v7<<(uint(kG)%32)
	wa = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = b
	au = d + wa<<(uint(kG)%32)
	aE = g
	aB = t
	aF = i
	aG = fq
	aH = cK
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
ah:
	k = km
	l = g
	n = kn
	o = 0
	p = ko
	q = 1
	r = d
	s = kp
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	km = bz
	kn = bA
	ko = bj
	kp = h
	goto ah
bF:
	vL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(c+vL<<2) <= uint32(t) {
		goto cF
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
bC:
	ff = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ff <= (t-c)>>2 {
		goto cG
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
bB:
	u1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if u1 <= (t-c)>>2 {
		goto cH
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = e5
	uP = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = uP
	uQ = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if uQ == 0 {
		fa = e
		goto ai
	}
	if e5 < 0 {
		fa = e
		goto ai
	}
	cD = e5<<2 + 4
	uR = *(*int32)(unsafe.Add(a, uint32(b+108)))
	uS = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if uint32(uR-uS) < uint32(cD) {
		goto cI
	}
	uT = *(*int32)(unsafe.Add(a, uint32(b+104)))
	jT = e
	jU = uT
cJ:
	e9 = b + 112
	if cD == 0 {
		goto cK
	}
	uY = *(*int32)(unsafe.Add(a, uint32(e9)))
	uZ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	base.MemoryCopy(m, jU+uY, uZ, cD)
cK:
	u0 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = u0 + cD
	fa = jT
ai:
	c0 = f
	c1 = 1
	aC = g
	c2 = fa
	c3 = y
	c4 = c
	c5 = dz
	c6 = d
	c7 = h
	c8 = F
	c9 = G
	goto u
bu:
	uO = *(*int32)(unsafe.Add(a, uint32(d)))
	L = b
	N = d + uO<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bL:
	cc = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = cc
		r = d
		s = h
		goto a
	}
	cB = f + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 255 < uint32(bJ) {
		aY = bJ
		goto cL
	}
	if uint32(bJ+-65) < 26 {
		goto cM
	}
	ar = bJ
cN:
	if uint32(bJ+-97) < 26 {
		goto cO
	}
	as = bJ
cP:
	if ar != as {
		goto cQ
	}
	aY = ar
cL:
	ju = 1
	jv = ju << (uint(aY) % 32)
	ay = cB
	bf = ju
j:
	bK = ay + 4
	t3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	switch t3 {
	case 0:
		goto cR
	default:
		jy = 0
	case 8:
		goto cS
	case 9:
		goto cT
	case 10:
		goto cU
	case 16:
		goto cV
	case 21:
		goto cW
	case 22:
		goto cX
	case 42:
		goto cY
	}
cZ:
	bL = jy
k:
	ag = bL
d:
	if ag == 0 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = cc
		r = d
		s = h
		goto a
	}
	uN = *(*int32)(unsafe.Add(a, uint32(d)))
	L = b
	N = d + uN<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bP:
	jl = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = jl
		r = d
		s = h
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(dT) {
		jm = 0
		goto c0
	}
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dT)>>6)&67108862)+uint32(_consts[11]))))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(tK<<8|dT&127<<1)+uint32(_consts[12]))))
	jm = tL
c0:
	jn = jm << 4
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[13])))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[14]))))
	if tM&64 == 0 {
		goto c1
	}
	tN = *(*int32)(unsafe.Add(a, uint32(jo&65535<<2)+uint32(_consts[15])))
	aX = tN
c2:
	jp = 1
	jq = jp << (uint(aX) % 32)
	ax = f + 8
	be = jp
l:
	bH = ax + 4
	tO = *(*int32)(unsafe.Add(a, uint32(ax)))
	switch tO {
	case 0:
		goto c3
	default:
		jt = 0
	case 8:
		goto c4
	case 9:
		goto c5
	case 10:
		goto c6
	case 16:
		goto c7
	case 21:
		goto c8
	case 22:
		goto c9
	case 42:
		goto da
	}
db:
	bI = jt
m:
	if bI == 0 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = jl
		r = d
		s = h
		goto a
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(d)))
	L = b
	N = d + t2<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bH:
	jf = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = jf
		r = d
		s = h
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(e4) {
		aW = e4
		goto dc
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[10]))))
	aW = tu
dc:
	jg = 1
	jh = jg << (uint(aW) % 32)
	aw = f + 8
	bd = jg
n:
	bF = aw + 4
	tv = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch tv {
	case 0:
		goto dd
	default:
		jk = 0
	case 8:
		goto de
	case 9:
		goto df
	case 10:
		goto dg
	case 16:
		goto dh
	case 21:
		goto di
	case 22:
		goto dj
	case 42:
		goto dk
	}
dl:
	bG = jk
o:
	if bG == 0 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = jf
		r = d
		s = h
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(d)))
	L = b
	N = d + tJ<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bN:
	dS = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = dS
		r = d
		s = h
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE == e3 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = dS
		r = d
		s = h
		goto a
	}
	if 255 < uint32(bE) {
		goto dm
	}
	if uint32(bE+-65) < 26 {
		goto dn
	}
	jd = bE
do:
	if jd == e3 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = dS
		r = d
		s = h
		goto a
	}
	if uint32(bE+-97) < 26 {
		goto dp
	}
	je = bE
dq:
	if je == e3 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = dS
		r = d
		s = h
		goto a
	}
dm:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bR:
	i8 = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = i8
		r = d
		s = h
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(dR) {
		i9 = 0
		goto dr
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dR)>>6)&67108862)+uint32(_consts[11]))))
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(tp<<8|dR&127<<1)+uint32(_consts[12]))))
	i9 = tq
dr:
	ja = i9 << 4
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[13])))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+uint32(_consts[14]))))
	if tr&64 == 0 {
		goto ds
	}
	ts = *(*int32)(unsafe.Add(a, uint32(jb&65535<<2)+uint32(_consts[15])))
	jc = ts
dt:
	tt = *(*int32)(unsafe.Add(a, uint32(d)))
	if jc == tt {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = i8
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bJ:
	i6 = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = i6
		r = d
		s = h
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(e2) {
		i7 = e2
		goto du
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[10]))))
	i7 = tn
du:
	to = *(*int32)(unsafe.Add(a, uint32(d)))
	if i7 == to {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = i6
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bM:
	e0 = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = e0
		r = d
		s = h
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == e1 {
		goto aj
	}
	if 255 < uint32(bD) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = e0
		r = d
		s = h
		goto a
	}
	if uint32(bD+-65) < 26 {
		goto dv
	}
	i4 = bD
dw:
	if i4 == e1 {
		goto aj
	}
	if uint32(bD+-97) < 26 {
		goto dx
	}
	i5 = bD
dy:
	if i5 != e1 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = e0
		r = d
		s = h
		goto a
	}
aj:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bQ:
	iZ = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iZ
		r = d
		s = h
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(dQ) {
		i0 = 0
		goto dz
	}
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dQ)>>6)&67108862)+uint32(_consts[11]))))
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(ti<<8|dQ&127<<1)+uint32(_consts[12]))))
	i0 = tj
dz:
	i1 = i0 << 4
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[13])))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+uint32(_consts[14]))))
	if tk&64 == 0 {
		goto dA
	}
	tl = *(*int32)(unsafe.Add(a, uint32(i2&65535<<2)+uint32(_consts[15])))
	i3 = tl
dB:
	tm = *(*int32)(unsafe.Add(a, uint32(d)))
	if i3 != tm {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iZ
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bI:
	iX = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iX
		r = d
		s = h
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(eZ) {
		iY = eZ
		goto dC
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[10]))))
	iY = tg
dC:
	th = *(*int32)(unsafe.Add(a, uint32(d)))
	if iY != th {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iX
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bt:
	iQ = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iQ
		r = d
		s = h
		goto a
	}
	iR = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	iS = 1
	iT = iS << (uint(aZ) % 32)
	av = f + iR
	bc = iS
p:
	bB = av + 4
	s1 = *(*int32)(unsafe.Add(a, uint32(av)))
	switch s1 {
	case 0:
		goto dD
	default:
		iW = 0
	case 8:
		goto dE
	case 9:
		goto dF
	case 10:
		goto dG
	case 16:
		goto dH
	case 21:
		goto dI
	case 22:
		goto dJ
	case 42:
		goto dK
	}
dL:
	bC = iW
q:
	if bC == 0 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iQ
		r = d
		s = h
		goto a
	}
	tf = *(*int32)(unsafe.Add(a, uint32(d)))
	L = b
	N = d + tf<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bl:
	if uint32(c) < uint32(t) {
		goto dM
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
bk:
	iP = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iP
		r = d
		s = h
		goto a
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if s0 == 10 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iP
		r = d
		s = h
		goto a
	}
	L = b
	N = d
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bq:
	iO = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iO
		r = d
		s = h
		goto a
	}
	sX = *(*int32)(unsafe.Add(a, uint32(d)))
	sY = *(*int32)(unsafe.Add(a, uint32(c)))
	sZ = Fn8308(m, sX, sY)
	a = m.M
	if sZ == 0 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = iO
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bo:
	bS = 0
	rN = *(*int32)(unsafe.Add(a, uint32(d)))
	switch rN {
	case 0, 2:
		goto dN
	case 1:
		goto dO
	case 3:
		goto dP
	case 4:
		goto dQ
	case 5:
		goto dR
	case 6:
		goto dS
	case 7:
		goto dT
	case 8:
		goto dU
	case 9:
		goto dV
	case 10:
		goto dW
	case 11:
		goto dX
	default:
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
bj:
	rI = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if rI == 0 {
		bz = f
		bA = e
		bj = c
		goto i
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if rJ == 0 {
		goto ak
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if c == rK {
		goto ak
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
bz:
	im = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = im
		r = d
		s = h
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(c)))
	rH = *(*int32)(unsafe.Add(a, uint32(d)))
	if rG == rH {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = im
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bv:
	il = 0
	if uint32(t) <= uint32(c) {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = il
		r = d
		s = h
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)))
	rF = *(*int32)(unsafe.Add(a, uint32(d)))
	if rE != rF {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = il
		r = d
		s = h
		goto a
	}
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
bw:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&1 == 0 {
		goto dY
	}
	rx = base.I32_div_s(bw, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = rx + 1
dY:
	bR = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if bw <= bR {
		goto dZ
	}
	if bw <= bR+1 {
		goto al
	}
	dA = (bw + (bR ^ -1)) & 3
	if dA == 0 {
		goto d0
	}
	eO = bR<<2 + 4
	id = dA
d1:
	ry = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(ry+eO))) = 0
	ie = id + -1
	if ie != 0 {
		eO = eO + 4
		id = ie
		goto d1
	}
d0:
	if uint32(bw-bR+-2) < 3 {
		goto al
	}
	ig = 2
	dB = dA << (uint(ig) % 32)
	b7 = bR << (uint(ig) % 32)
	ih = bR + dA - bw + 1
d2:
	dC = b + 100
	rz = *(*int32)(unsafe.Add(a, uint32(dC)))
	ii = 4
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(rz+dB+b7+ii))) = dD
	rA = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(rA+dB+b7+8))) = dD
	rB = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(rB+dB+b7+12))) = dD
	rC = *(*int32)(unsafe.Add(a, uint32(dC)))
	ij = 16
	*(*int32)(unsafe.Add(a, uint32(rC+dB+b7+ij))) = dD
	ik = ih + ii
	if ik != 0 {
		b7 = b7 + ij
		ih = ik
		goto d2
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bw
dZ:
	rD = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(rD+bw<<2))) = c
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c
	ac = d
	ad = h
	ae = F
	af = G
	goto b
ak:
	rL = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if rL == 0 {
		bz = f
		bA = e
		bj = c
		goto i
	}
	rM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if c != rM {
		bz = f
		bA = e
		bj = c
		goto i
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
g:
	L = b
	N = f + 8
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c
	ac = d
	ad = h
	ae = F
	af = G
	goto b
dN:
	sW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c != sW {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
	goto g
dX:
	iC = 0
	sw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(c) <= uint32(sw) {
		ca = iC
		goto x
	}
	dO = 1
	iD = c + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1114111 < uint32(a7) {
		iE = 0
		goto d3
	}
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a7)>>6)&67108862)+uint32(_consts[11]))))
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(sx<<8|a7&127<<1)+uint32(_consts[12]))))
	iE = sy
d3:
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(iE<<4)+uint32(_consts[17]))))
	if sz&1 != 0 {
		ca = dO
		goto x
	}
	if 1114111 < uint32(a7) {
		goto d4
	}
	iF = 1
	sA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a7)>>6)&67108862)+uint32(_consts[11]))))
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(sA<<8|a7&127<<(uint(iF)%32))+uint32(_consts[12]))))
	if 65525 < uint32((sB+-16)&65535) {
		iG = iF
		goto d5
	}
d4:
	iG = 0
d5:
	if iG != 0 {
		ca = dO
		goto x
	}
	if 1114111 < uint32(a7) {
		iH = 0
		goto d6
	}
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a7)>>6)&67108862)+uint32(_consts[11]))))
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(sC<<8|a7&127<<1)+uint32(_consts[12]))))
	iH = sD
d6:
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<4)+uint32(_consts[17]))))
	if int32(uint32(sE)>>2)&1 != 0 {
		ca = dO
		goto x
	}
	if 1114111 < uint32(a7) {
		iI = 0
		goto d7
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a7)>>6)&67108862)+uint32(_consts[11]))))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(sF<<8|a7&127<<1)+uint32(_consts[12]))))
	iI = sG
d7:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(iI<<4)+uint32(_consts[17]))))
	if int32(uint32(sH)>>11)&1 != 0 {
		ca = dO
		goto x
	}
	sI = *(*int32)(unsafe.Add(a, uint32(iD)))
	ca = base.B2i32(sI == 95)
x:
	sJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(sJ) <= uint32(c) {
		cb = iC
		goto y
	}
	dP = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(a8) {
		iJ = 0
		goto d8
	}
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a8)>>6)&67108862)+uint32(_consts[11]))))
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(sK<<8|a8&127<<1)+uint32(_consts[12]))))
	iJ = sL
d8:
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(iJ<<4)+uint32(_consts[17]))))
	if sM&1 != 0 {
		cb = dP
		goto y
	}
	if 1114111 < uint32(a8) {
		goto d9
	}
	iK = 1
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a8)>>6)&67108862)+uint32(_consts[11]))))
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(sN<<8|a8&127<<(uint(iK)%32))+uint32(_consts[12]))))
	if 65525 < uint32((sO+-16)&65535) {
		iL = iK
		goto ea
	}
d9:
	iL = 0
ea:
	if iL != 0 {
		cb = dP
		goto y
	}
	if 1114111 < uint32(a8) {
		iM = 0
		goto eb
	}
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a8)>>6)&67108862)+uint32(_consts[11]))))
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(sP<<8|a8&127<<1)+uint32(_consts[12]))))
	iM = sQ
eb:
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(iM<<4)+uint32(_consts[17]))))
	if int32(uint32(sR)>>2)&1 != 0 {
		cb = dP
		goto y
	}
	if 1114111 < uint32(a8) {
		iN = 0
		goto ec
	}
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a8)>>6)&67108862)+uint32(_consts[11]))))
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(sS<<8|a8&127<<1)+uint32(_consts[12]))))
	iN = sT
ec:
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(iN<<4)+uint32(_consts[17]))))
	if int32(uint32(sU)>>11)&1 != 0 {
		cb = dP
		goto y
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(sV == 95)
y:
	if cb == ca {
		goto g
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
dW:
	iq = 0
	r6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(c) <= uint32(r6) {
		b8 = iq
		goto z
	}
	dM = 1
	ir = c + -4
	a5 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1114111 < uint32(a5) {
		is = 0
		goto ed
	}
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a5)>>6)&67108862)+uint32(_consts[11]))))
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(r7<<8|a5&127<<1)+uint32(_consts[12]))))
	is = r8
ed:
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(is<<4)+uint32(_consts[17]))))
	if r9&1 != 0 {
		b8 = dM
		goto z
	}
	if 1114111 < uint32(a5) {
		goto ee
	}
	it = 1
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a5)>>6)&67108862)+uint32(_consts[11]))))
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(sa<<8|a5&127<<(uint(it)%32))+uint32(_consts[12]))))
	if 65525 < uint32((sb+-16)&65535) {
		iu = it
		goto ef
	}
ee:
	iu = 0
ef:
	if iu != 0 {
		b8 = dM
		goto z
	}
	if 1114111 < uint32(a5) {
		iv = 0
		goto eg
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a5)>>6)&67108862)+uint32(_consts[11]))))
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(sc<<8|a5&127<<1)+uint32(_consts[12]))))
	iv = sd
eg:
	se = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<4)+uint32(_consts[17]))))
	if int32(uint32(se)>>2)&1 != 0 {
		b8 = dM
		goto z
	}
	if 1114111 < uint32(a5) {
		iw = 0
		goto eh
	}
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a5)>>6)&67108862)+uint32(_consts[11]))))
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(sf<<8|a5&127<<1)+uint32(_consts[12]))))
	iw = sg
eh:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(iw<<4)+uint32(_consts[17]))))
	if int32(uint32(sh)>>11)&1 != 0 {
		b8 = dM
		goto z
	}
	si = *(*int32)(unsafe.Add(a, uint32(ir)))
	b8 = base.B2i32(si == 95)
z:
	sj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(sj) <= uint32(c) {
		b9 = iq
		goto A
	}
	dN = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(a6) {
		ix = 0
		goto ei
	}
	sk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a6)>>6)&67108862)+uint32(_consts[11]))))
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(sk<<8|a6&127<<1)+uint32(_consts[12]))))
	ix = sl
ei:
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(ix<<4)+uint32(_consts[17]))))
	if sm&1 != 0 {
		b9 = dN
		goto A
	}
	if 1114111 < uint32(a6) {
		goto ej
	}
	iy = 1
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a6)>>6)&67108862)+uint32(_consts[11]))))
	so = int32(*(*uint16)(unsafe.Add(a, uint32(sn<<8|a6&127<<(uint(iy)%32))+uint32(_consts[12]))))
	if 65525 < uint32((so+-16)&65535) {
		iz = iy
		goto ek
	}
ej:
	iz = 0
ek:
	if iz != 0 {
		b9 = dN
		goto A
	}
	if 1114111 < uint32(a6) {
		iA = 0
		goto el
	}
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a6)>>6)&67108862)+uint32(_consts[11]))))
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(sp<<8|a6&127<<1)+uint32(_consts[12]))))
	iA = sq
el:
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(iA<<4)+uint32(_consts[17]))))
	if int32(uint32(sr)>>2)&1 != 0 {
		b9 = dN
		goto A
	}
	if 1114111 < uint32(a6) {
		iB = 0
		goto em
	}
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a6)>>6)&67108862)+uint32(_consts[11]))))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(ss<<8|a6&127<<1)+uint32(_consts[12]))))
	iB = st
em:
	su = int32(*(*uint16)(unsafe.Add(a, uint32(iB<<4)+uint32(_consts[17]))))
	if int32(uint32(su)>>11)&1 != 0 {
		b9 = dN
		goto A
	}
	sv = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = base.B2i32(sv == 95)
A:
	if b9 != b8 {
		goto g
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
dV:
	ip = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(c) <= uint32(r4) {
		eX = ip
		goto am
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if 255 < uint32(dK) {
		goto en
	}
	if base.B2i32(uint32(dK+-48) < 10)|base.B2i32(uint32(dK|32+-97) < 26) != 0 {
		eX = 1
		goto am
	}
en:
	eX = base.B2i32(dK == 95)
am:
	r5 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(r5) <= uint32(c) {
		eY = ip
		goto an
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 255 < uint32(dL) {
		goto eo
	}
	if base.B2i32(uint32(dL+-48) < 10)|base.B2i32(uint32(dL|32+-97) < 26) != 0 {
		eY = 1
		goto an
	}
eo:
	eY = base.B2i32(dL == 95)
an:
	if eY == eX {
		goto g
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
dU:
	io = 0
	r2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(c) <= uint32(r2) {
		eV = io
		goto ao
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if 255 < uint32(dI) {
		goto ep
	}
	if base.B2i32(uint32(dI+-48) < 10)|base.B2i32(uint32(dI|32+-97) < 26) != 0 {
		eV = 1
		goto ao
	}
ep:
	eV = base.B2i32(dI == 95)
ao:
	r3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(r3) <= uint32(c) {
		eW = io
		goto ap
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 255 < uint32(dJ) {
		goto eq
	}
	if base.B2i32(uint32(dJ+-48) < 10)|base.B2i32(uint32(dJ|32+-97) < 26) != 0 {
		eW = 1
		goto ap
	}
eq:
	eW = base.B2i32(dJ == 95)
ap:
	if eW != eV {
		goto g
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
dQ:
	eS = 0
	rY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(c) <= uint32(rY) {
		dG = eS
		goto L
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if 122 < eT {
		dG = 0
		goto L
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(eT&255<<2)+uint32(_consts[18]))))
	if rZ&7 != 0 {
		dG = 1
		goto L
	}
	dG = base.B2i32(eT == 95)
L:
	r0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(r0) <= uint32(c) {
		dH = eS
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 122 < eU {
		dH = eS
		goto M
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(eU&255<<2)+uint32(_consts[18]))))
	if r1&7 != 0 {
		dH = 1
		goto M
	}
	dH = base.B2i32(eU == 95)
M:
	if dH == dG {
		goto g
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
dP:
	eP = 0
	rU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(c) <= uint32(rU) {
		dE = eP
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if 122 < eQ {
		dE = 0
		goto N
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(eQ&255<<2)+uint32(_consts[18]))))
	if rV&7 != 0 {
		dE = 1
		goto N
	}
	dE = base.B2i32(eQ == 95)
N:
	rW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(rW) <= uint32(c) {
		dF = eP
		goto O
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 122 < eR {
		dF = eP
		goto O
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(eR&255<<2)+uint32(_consts[18]))))
	if rX&7 != 0 {
		dF = 1
		goto O
	}
	dF = base.B2i32(eR == 95)
O:
	if dF != dE {
		goto g
	}
	k = f
	l = g
	n = e
	o = y
	p = c
	q = 0
	r = d
	s = h
	goto a
dT:
	rT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if c != rT {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
	goto g
dS:
	rR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if c == rR {
		goto g
	}
	rS = *(*int32)(unsafe.Add(a, uint32(c)))
	if rS != 10 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
	goto g
dR:
	in = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if in-c != 4 {
		goto er
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if rQ != 10 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
	goto g
dO:
	rO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c == rO {
		goto g
	}
	rP = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if rP != 10 {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
	goto g
er:
	if c != in {
		k = f
		l = g
		n = e
		o = y
		p = c
		q = bS
		r = d
		s = h
		goto a
	}
	goto g
dM:
	L = b
	N = d
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c + 4
	ac = d
	ad = h
	ae = F
	af = G
	goto b
dD:
	iW = base.B2i32(bc == 0)
	goto dL
dG:
	tc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 65535 < uint32(aZ) {
		goto aq
	}
	iV = 8
	td = int32(*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(aZ)>>(uint(iR)%32))+iV))))
	te = *(*int32)(unsafe.Add(a, uint32(av+int32(uint32(td<<(uint(iV)%32)|aZ&224)>>3)+264)))
	if te&iT == 0 {
		goto aq
	}
	bC = bc
	goto q
dI:
	av = bB
	bc = bc ^ 1
	goto p
dK:
	s8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(aZ) < uint32(s8) {
		goto ar
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if uint32(s9) < uint32(aZ) {
		goto ar
	}
	bC = bc
	goto q
dJ:
	s6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(aZ) < uint32(s6) {
		goto as
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if uint32(s7) < uint32(aZ) {
		goto as
	}
	bC = bc
	goto q
dF:
	if 255 < uint32(aZ) {
		goto at
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(bB+int32(uint32(aZ)>>5)<<2)))
	if s5&iT == 0 {
		goto at
	}
	bC = bc
	goto q
dE:
	s3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	s4 = Fn8308(m, s3, aZ)
	a = m.M
	if s4 == 0 {
		goto es
	}
	bC = bc
	goto q
dH:
	s2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if aZ == s2 {
		bC = bc
		goto q
	}
	av = av + 8
	goto p
es:
	av = av + 8
	goto p
at:
	av = av + 36
	goto p
as:
	av = av + 12
	goto p
ar:
	iU = Fn3281(m, aZ)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(iU) < uint32(ta) {
		goto et
	}
	tb = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if !(uint32(tb) < uint32(iU)) {
		bC = bc
		goto q
	}
et:
	av = av + 12
	goto p
aq:
	av = av + tc<<5 + 264
	goto p
dA:
	i3 = i2 + dQ
	goto dB
dv:
	i4 = bD | 32
	goto dw
dx:
	i5 = bD & 95
	goto dy
ds:
	jc = jb + dR
	goto dt
dn:
	jd = bE | 32
	goto do
dp:
	je = bE & 95
	goto dq
dd:
	jk = base.B2i32(bd == 0)
	goto dl
dg:
	tG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 65535 < uint32(aW) {
		goto au
	}
	jj = 8
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(aW)>>8)+jj))))
	tI = *(*int32)(unsafe.Add(a, uint32(aw+int32(uint32(tH<<(uint(jj)%32)|aW&224)>>3)+264)))
	if tI&jh == 0 {
		goto au
	}
	bG = bd
	goto o
di:
	aw = bF
	bd = bd ^ 1
	goto n
dk:
	tC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(aW) < uint32(tC) {
		goto av
	}
	tD = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if uint32(tD) < uint32(aW) {
		goto av
	}
	bG = bd
	goto o
dj:
	tA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(aW) < uint32(tA) {
		goto aw
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if uint32(tB) < uint32(aW) {
		goto aw
	}
	bG = bd
	goto o
df:
	if 255 < uint32(aW) {
		goto ax
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bF+int32(uint32(aW)>>5)<<2)))
	if tz&jh == 0 {
		goto ax
	}
	bG = bd
	goto o
de:
	tx = *(*int32)(unsafe.Add(a, uint32(bF)))
	ty = Fn8308(m, tx, aW)
	a = m.M
	if ty == 0 {
		goto eu
	}
	bG = bd
	goto o
dh:
	tw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if aW == tw {
		bG = bd
		goto o
	}
	aw = aw + 8
	goto n
eu:
	aw = aw + 8
	goto n
ax:
	aw = aw + 36
	goto n
aw:
	aw = aw + 12
	goto n
av:
	ji = Fn3281(m, aW)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(ji) < uint32(tE) {
		goto ev
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if !(uint32(tF) < uint32(ji)) {
		bG = bd
		goto o
	}
ev:
	aw = aw + 12
	goto n
au:
	aw = aw + tG<<5 + 264
	goto n
c1:
	aX = jo + dT
	goto c2
c3:
	jt = base.B2i32(be == 0)
	goto db
c6:
	tZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 65535 < uint32(aX) {
		goto ay
	}
	js = 8
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(aX)>>8)+js))))
	t1 = *(*int32)(unsafe.Add(a, uint32(ax+int32(uint32(t0<<(uint(js)%32)|aX&224)>>3)+264)))
	if t1&jq == 0 {
		goto ay
	}
	bI = be
	goto m
c8:
	ax = bH
	be = be ^ 1
	goto l
da:
	tV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(aX) < uint32(tV) {
		goto az
	}
	tW = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if uint32(tW) < uint32(aX) {
		goto az
	}
	bI = be
	goto m
c9:
	tT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(aX) < uint32(tT) {
		goto aA
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if uint32(tU) < uint32(aX) {
		goto aA
	}
	bI = be
	goto m
c5:
	if 255 < uint32(aX) {
		goto aB
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bH+int32(uint32(aX)>>5)<<2)))
	if tS&jq == 0 {
		goto aB
	}
	bI = be
	goto m
c4:
	tQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	tR = Fn8308(m, tQ, aX)
	a = m.M
	if tR == 0 {
		goto ew
	}
	bI = be
	goto m
c7:
	tP = *(*int32)(unsafe.Add(a, uint32(bH)))
	if aX == tP {
		bI = be
		goto m
	}
	ax = ax + 8
	goto l
ew:
	ax = ax + 8
	goto l
aB:
	ax = ax + 36
	goto l
aA:
	ax = ax + 12
	goto l
az:
	jr = Fn3281(m, aX)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(jr) < uint32(tX) {
		goto ex
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if !(uint32(tY) < uint32(jr)) {
		bI = be
		goto m
	}
ex:
	ax = ax + 12
	goto l
ay:
	ax = ax + tZ<<5 + 264
	goto l
cQ:
	jz = int32(1) << (uint(as) % 32)
	jA = int32(uint32(as) >> 5)
	if 255 < uint32(ar) {
		goto ey
	}
	jB = int32(1) << (uint(ar) % 32)
	jC = int32(uint32(ar) >> 5)
	if uint32(as) < 256 {
		goto ez
	}
	a1 = cB
	bg = 1
B:
	cd = a1 + 4
	uq = *(*int32)(unsafe.Add(a, uint32(a1)))
	switch uq {
	case 0:
		dU = bg
		goto G
	default:
		cX = g
		cY = cc
		cZ = d
		goto w
	case 8:
		goto eA
	case 9:
		goto eB
	case 16:
		goto eC
	case 21:
		goto eD
	case 22:
		goto eE
	}
cM:
	ar = bJ | 32
	goto cN
cO:
	as = bJ & 95
	goto cP
cR:
	jy = base.B2i32(bf == 0)
	goto cZ
cU:
	ue = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 65535 < uint32(aY) {
		goto aC
	}
	jx = 8
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(aY)>>8)+jx))))
	ug = *(*int32)(unsafe.Add(a, uint32(ay+int32(uint32(uf<<(uint(jx)%32)|aY&224)>>3)+264)))
	if ug&jv == 0 {
		goto aC
	}
	bL = bf
	goto k
cW:
	ay = bK
	bf = bf ^ 1
	goto j
cY:
	ua = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(aY) < uint32(ua) {
		goto aD
	}
	ub = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if uint32(ub) < uint32(aY) {
		goto aD
	}
	bL = bf
	goto k
cX:
	t8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(aY) < uint32(t8) {
		goto aE
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if uint32(t9) < uint32(aY) {
		goto aE
	}
	bL = bf
	goto k
cT:
	if 255 < uint32(aY) {
		goto aF
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(bK+int32(uint32(aY)>>5)<<2)))
	if t7&jv == 0 {
		goto aF
	}
	bL = bf
	goto k
cS:
	t5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	t6 = Fn8308(m, t5, aY)
	a = m.M
	if t6 == 0 {
		goto eF
	}
	bL = bf
	goto k
cV:
	t4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aY == t4 {
		bL = bf
		goto k
	}
	ay = ay + 8
	goto j
eF:
	ay = ay + 8
	goto j
aF:
	ay = ay + 36
	goto j
aE:
	ay = ay + 12
	goto j
aD:
	jw = Fn3281(m, aY)
	a = m.M
	uc = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(jw) < uint32(uc) {
		goto eG
	}
	ud = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if !(uint32(ud) < uint32(jw)) {
		bL = bf
		goto k
	}
eG:
	ay = ay + 12
	goto j
aC:
	ay = ay + ue<<5 + 264
	goto j
G:
	ag = base.B2i32(dU == 0)
	goto d
ey:
	if uint32(as) < 256 {
		goto eH
	}
	a3 = cB
	bx = 1
C:
	cC = a3 + 4
	uG = *(*int32)(unsafe.Add(a, uint32(a3)))
	switch uG {
	case 0:
		dU = bx
		goto G
	default:
		cX = g
		cY = cc
		cZ = d
		goto w
	case 8:
		goto eI
	case 9:
		goto eJ
	case 16:
		goto eK
	case 21:
		goto eL
	case 22:
		goto eM
	}
ez:
	a0 = cB
	a9 = 1
D:
	bT = a0 + 4
	uh = *(*int32)(unsafe.Add(a, uint32(a0)))
	switch uh {
	case 0:
		dU = a9
		goto G
	default:
		cX = g
		cY = cc
		cZ = d
		goto w
	case 8:
		goto eN
	case 9:
		goto eO
	case 16:
	case 21:
		goto eP
	case 22:
		goto eQ
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ar == jE {
		ag = a9
		goto d
	}
	if as == jE {
		ag = a9
		goto d
	}
	a0 = a0 + 8
	goto D
eN:
	um = *(*int32)(unsafe.Add(a, uint32(bT)))
	un = Fn8308(m, um, ar)
	a = m.M
	if un != 0 {
		ag = a9
		goto d
	}
	uo = *(*int32)(unsafe.Add(a, uint32(bT)))
	up = Fn8308(m, uo, as)
	a = m.M
	if up != 0 {
		ag = a9
		goto d
	}
	a0 = a0 + 8
	goto D
eO:
	uk = *(*int32)(unsafe.Add(a, uint32(bT+jC<<2)))
	if uk&jB != 0 {
		ag = a9
		goto d
	}
	ul = *(*int32)(unsafe.Add(a, uint32(bT+jA<<2)))
	if ul&jz != 0 {
		ag = a9
		goto d
	}
	a0 = a0 + 36
	goto D
eQ:
	jD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(ar) < uint32(jD) {
		goto eR
	}
	ui = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if uint32(ar) <= uint32(ui) {
		ag = a9
		goto d
	}
eR:
	if uint32(as) < uint32(jD) {
		goto eS
	}
	uj = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if uint32(as) <= uint32(uj) {
		ag = a9
		goto d
	}
eS:
	a0 = a0 + 12
	goto D
eP:
	a0 = bT
	a9 = a9 ^ 1
	goto D
eC:
	jG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ar == jG {
		ag = bg
		goto d
	}
	if as == jG {
		ag = bg
		goto d
	}
	a1 = a1 + 8
	goto B
eA:
	uu = *(*int32)(unsafe.Add(a, uint32(cd)))
	uv = Fn8308(m, uu, ar)
	a = m.M
	if uv != 0 {
		ag = bg
		goto d
	}
	uw = *(*int32)(unsafe.Add(a, uint32(cd)))
	ux = Fn8308(m, uw, as)
	a = m.M
	if ux != 0 {
		ag = bg
		goto d
	}
	a1 = a1 + 8
	goto B
eB:
	ut = *(*int32)(unsafe.Add(a, uint32(cd+jC<<2)))
	if ut&jB != 0 {
		ag = bg
		goto d
	}
	a1 = a1 + 36
	goto B
eE:
	jF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if uint32(ar) < uint32(jF) {
		goto eT
	}
	ur = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if uint32(ar) <= uint32(ur) {
		ag = bg
		goto d
	}
eT:
	if uint32(as) < uint32(jF) {
		goto eU
	}
	us = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if uint32(as) <= uint32(us) {
		ag = bg
		goto d
	}
eU:
	a1 = a1 + 12
	goto B
eD:
	a1 = cd
	bg = bg ^ 1
	goto B
eH:
	a2 = cB
	bh = 1
E:
	ce = a2 + 4
	uy = *(*int32)(unsafe.Add(a, uint32(a2)))
	switch uy {
	case 0:
		dU = bh
		goto G
	default:
		cX = g
		cY = cc
		cZ = d
		goto w
	case 8:
		goto eV
	case 9:
		goto eW
	case 16:
	case 21:
		goto eX
	case 22:
		goto eY
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ar == jI {
		ag = bh
		goto d
	}
	if as == jI {
		ag = bh
		goto d
	}
	a2 = a2 + 8
	goto E
eV:
	uC = *(*int32)(unsafe.Add(a, uint32(ce)))
	uD = Fn8308(m, uC, ar)
	a = m.M
	if uD != 0 {
		ag = bh
		goto d
	}
	uE = *(*int32)(unsafe.Add(a, uint32(ce)))
	uF = Fn8308(m, uE, as)
	a = m.M
	if uF != 0 {
		ag = bh
		goto d
	}
	a2 = a2 + 8
	goto E
eW:
	uB = *(*int32)(unsafe.Add(a, uint32(ce+jA<<2)))
	if uB&jz != 0 {
		ag = bh
		goto d
	}
	a2 = a2 + 36
	goto E
eY:
	jH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if uint32(ar) < uint32(jH) {
		goto eZ
	}
	uz = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if uint32(ar) <= uint32(uz) {
		ag = bh
		goto d
	}
eZ:
	if uint32(as) < uint32(jH) {
		goto e0
	}
	uA = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if uint32(as) <= uint32(uA) {
		ag = bh
		goto d
	}
e0:
	a2 = a2 + 12
	goto E
eX:
	a2 = ce
	bh = bh ^ 1
	goto E
eL:
	a3 = cC
	bx = bx ^ 1
	goto C
eM:
	jK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(ar) < uint32(jK) {
		goto e1
	}
	uL = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if uint32(ar) <= uint32(uL) {
		ag = bx
		goto d
	}
e1:
	if uint32(as) < uint32(jK) {
		goto e2
	}
	uM = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if uint32(as) <= uint32(uM) {
		ag = bx
		goto d
	}
e2:
	a3 = a3 + 12
	goto C
eJ:
	a3 = a3 + 36
	goto C
eI:
	uH = *(*int32)(unsafe.Add(a, uint32(cC)))
	uI = Fn8308(m, uH, ar)
	a = m.M
	if uI != 0 {
		ag = bx
		goto d
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	uK = Fn8308(m, uJ, as)
	a = m.M
	if uK != 0 {
		ag = bx
		goto d
	}
	a3 = a3 + 8
	goto C
eK:
	jJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ar == jJ {
		ag = bx
		goto d
	}
	if as == jJ {
		ag = bx
		goto d
	}
	a3 = a3 + 8
	goto C
cI:
	uU = *(*int32)(unsafe.Add(a, uint32(b+108)))
	uV = *(*int32)(unsafe.Add(a, uint32(b+112)))
	e6 = uV + cD
	if e6 <= uU {
		e8 = 0
		goto e3
	}
	e7 = b + 104
	uW = *(*int32)(unsafe.Add(a, uint32(e7)))
	uX = base.I32_div_s(e6, int32(4))
	jL = e6 + uX + 1024
	jM = Fn2581(m, uW, jL)
	a = m.M
	if jM != 0 {
		goto e4
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e7)))
	if jN == 0 {
		goto e5
	}
	Fn2582(m, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
e5:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = jO
	jP = jO
	jQ = -9
e6:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = jP
	e8 = jQ
e3:
	if e8 < 0 {
		ai = e8
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto e7
	}
	jS = jR + v
e8:
	jT = jS
	jU = jR
	goto cJ
e4:
	*(*int32)(unsafe.Add(a, uint32(e7))) = jM
	jP = jL
	jQ = 0
	goto e6
e7:
	jS = e
	goto e8
cH:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	dV = 0
	u2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cE = Fn8316(m, b, f+16, u2)
	a = m.M
	if cE < dV {
		ai = cE
		goto c
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	bi = jV + v
	*(*int32)(unsafe.Add(a, uint32(bi))) = cE
	u3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if cE < u3 {
		k = f
		l = g
		n = bi
		o = y
		p = c
		q = dV
		r = d
		s = h
		goto a
	}
	jW = 2
	cf = c + cE<<(uint(jW)%32)
	u4 = *(*int32)(unsafe.Add(a, uint32(d)))
	u5 = *(*int32)(unsafe.Add(a, uint32(d+u4<<(uint(jW)%32))))
	if u5 != 1 {
		goto P
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cf != u6 {
		goto P
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	if u7 == 0 {
		goto aG
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if u8 == 0 {
		goto aG
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cf == u9 {
		goto P
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	km = f
	kn = bi
	ko = c
	kp = cf
	goto ah
P:
	fb = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(bi+8))) = fb
	va = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = va
	vb = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if vb == 0 {
		bU = bi
		goto aH
	}
	if fb < 0 {
		bU = bi
		goto aH
	}
	cF = fb<<2 + 4
	vc = *(*int32)(unsafe.Add(a, uint32(b+108)))
	dW = b + 112
	vd = *(*int32)(unsafe.Add(a, uint32(dW)))
	if uint32(cF) <= uint32(vc-vd) {
		j5 = jV
		j6 = bi
		goto e9
	}
	ve = *(*int32)(unsafe.Add(a, uint32(b+108)))
	vf = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fc = vf + cF
	if fc <= ve {
		fe = 0
		goto fa
	}
	fd = b + 104
	vg = *(*int32)(unsafe.Add(a, uint32(fd)))
	vh = base.I32_div_s(fc, int32(4))
	jX = fc + vh + 1024
	jY = Fn2581(m, vg, jX)
	a = m.M
	if jY != 0 {
		goto fb
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)))
	if jZ == 0 {
		goto fc
	}
	Fn2582(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
fc:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = j0
	j1 = j0
	j2 = -9
fd:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = j1
	fe = j2
fa:
	if fe < 0 {
		ai = fe
		goto c
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto fe
	}
	j4 = j3 + v
ff:
	j5 = j3
	j6 = j4
e9:
	if cF == 0 {
		goto fg
	}
	vi = *(*int32)(unsafe.Add(a, uint32(dW)))
	vj = *(*int32)(unsafe.Add(a, uint32(b+100)))
	base.MemoryCopy(m, j5+vi, vj, cF)
fg:
	vk = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = vk + cF
	bU = j6
aH:
	vl = *(*int32)(unsafe.Add(a, uint32(d)))
	j7 = d + vl<<2
	vm = *(*int32)(unsafe.Add(a, uint32(j7)))
	if vm == 16 {
		goto fh
	}
	vn = *(*int32)(unsafe.Add(a, uint32(bU)))
	c0 = f
	c1 = 2
	aC = g
	c2 = bU
	c3 = y
	c4 = c
	c5 = dV
	c6 = d
	c7 = cf
	c8 = vn
	c9 = G
	goto u
fb:
	*(*int32)(unsafe.Add(a, uint32(fd))) = jY
	j1 = jX
	j2 = 0
	goto fd
fe:
	j4 = bi
	goto ff
fh:
	j8 = 4
	vo = *(*int32)(unsafe.Add(a, uint32(j7+j8)))
	*(*int32)(unsafe.Add(a, uint32(bU+j8))) = vo
	vp = *(*int32)(unsafe.Add(a, uint32(bU)))
	c0 = f
	c1 = 3
	aC = g
	c2 = bU
	c3 = y
	c4 = c
	c5 = dV
	c6 = d
	c7 = cf
	c8 = F
	c9 = vp
	goto u
cG:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if ff != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ba = e
	bV = c
	j9 = dz
fj:
	vs = *(*int32)(unsafe.Add(a, uint32(d)))
	vt = *(*int32)(unsafe.Add(a, uint32(d+vs<<2)))
	if vt != 1 {
		goto aI
	}
	vu = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	if vu == 0 {
		bz = f
		bA = ba
		bj = bV
		goto i
	}
	vv = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if vv == 0 {
		goto fk
	}
	vw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bV != vw {
		goto aI
	}
fk:
	vx = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if vx == 0 {
		bz = f
		bA = ba
		bj = bV
		goto i
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bV != vy {
		bz = f
		bA = ba
		bj = bV
		goto i
	}
aI:
	fi = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = fi
	vz = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = vz
	vA = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if vA == 0 {
		fn = ba
		goto aJ
	}
	if fi < 0 {
		fn = ba
		goto aJ
	}
	cH = fi<<2 + 4
	vB = *(*int32)(unsafe.Add(a, uint32(b+108)))
	vC = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if uint32(vB-vC) < uint32(cH) {
		goto fl
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b+104)))
	ki = ba
	kj = vD
fm:
	fm = b + 112
	if cH == 0 {
		goto fn
	}
	vI = *(*int32)(unsafe.Add(a, uint32(fm)))
	vJ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	base.MemoryCopy(m, kj+vI, vJ, cH)
fn:
	vK = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = vK + cH
	fn = ki
aJ:
	c0 = f
	c1 = 4
	aC = g
	c2 = fn
	c3 = y
	c4 = bV
	c5 = j9
	c6 = d
	c7 = h
	c8 = F
	c9 = G
	goto u
fi:
	fg = 0
	cG = Fn8316(m, b, f+16, ff)
	a = m.M
	if cG < fg {
		ai = cG
		goto c
	}
	vq = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fh = vq + v
	vr = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if cG < vr {
		k = f
		l = g
		n = fh
		o = y
		p = c
		q = fg
		r = d
		s = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = cG
	ba = fh
	bV = c + cG<<2
	j9 = fg
	goto fj
fl:
	vE = *(*int32)(unsafe.Add(a, uint32(b+108)))
	vF = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fj = vF + cH
	if fj <= vE {
		fl = 0
		goto fo
	}
	fk = b + 104
	vG = *(*int32)(unsafe.Add(a, uint32(fk)))
	vH = base.I32_div_s(fj, int32(4))
	ka = fj + vH + 1024
	kb = Fn2581(m, vG, ka)
	a = m.M
	if kb != 0 {
		goto fp
	}
	kc = *(*int32)(unsafe.Add(a, uint32(fk)))
	if kc == 0 {
		goto fq
	}
	Fn2582(m, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
fq:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = kd
	ke = kd
	kf = -9
fr:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ke
	fl = kf
fo:
	if fl < 0 {
		ai = fl
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto fs
	}
	kh = kg + v
ft:
	ki = kh
	kj = kg
	goto fm
fp:
	*(*int32)(unsafe.Add(a, uint32(fk))) = kb
	ke = ka
	kf = 0
	goto fr
fs:
	kh = ba
	goto ft
cF:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	kk = 0
	vM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cI = Fn8316(m, b, f+16, vM)
	a = m.M
	if cI < kk {
		ai = cI
		goto c
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b+104)))
	by = vN + v
	*(*int32)(unsafe.Add(a, uint32(by))) = cI
	vO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if cI < vO {
		k = f
		l = g
		n = by
		o = y
		p = c
		q = kk
		r = d
		s = h
		goto a
	}
	kl = 2
	bM = c + cI<<(uint(kl)%32)
	vP = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = d + vP<<(uint(kl)%32)
	vQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if vQ != 1 {
		L = b
		N = bW
		O = g
		P = t
		Q = i
		R = v
		S = by
		T = x
		U = u
		V = z
		W = A
		X = C
		Y = w
		Z = D
		aa = B
		ab = bM
		ac = d
		ad = h
		ae = F
		af = G
		goto b
	}
	vR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bM != vR {
		L = b
		N = bW
		O = g
		P = t
		Q = i
		R = v
		S = by
		T = x
		U = u
		V = z
		W = A
		X = C
		Y = w
		Z = D
		aa = B
		ab = bM
		ac = d
		ad = h
		ae = F
		af = G
		goto b
	}
	vS = *(*int32)(unsafe.Add(a, uint32(by+24)))
	if vS == 0 {
		bz = bW
		bA = by
		bj = bM
		goto i
	}
	vT = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if vT == 0 {
		bz = bW
		bA = by
		bj = bM
		goto i
	}
	vU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bM == vU {
		L = b
		N = bW
		O = g
		P = t
		Q = i
		R = v
		S = by
		T = x
		U = u
		V = z
		W = A
		X = C
		Y = w
		Z = D
		aa = B
		ab = bM
		ac = d
		ad = h
		ae = F
		af = G
		goto b
	}
	bz = bW
	bA = by
	bj = bM
	goto i
cz:
	kr = Fn2579(m, 24)
	a = m.M
	if kr != 0 {
		cg = kr
		goto cA
	}
	dX = 0
	goto cC
cD:
	v3 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	v4 = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fr = v4 + 36
	if fr <= v3 {
		ft = 0
		goto fu
	}
	fs = b + 104
	v5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	v6 = base.I32_div_s(fr, int32(4))
	ku = fr + v6 + 1024
	kv = Fn2581(m, v5, ku)
	a = m.M
	if kv != 0 {
		goto fv
	}
	kw = *(*int32)(unsafe.Add(a, uint32(fs)))
	if kw == 0 {
		goto fw
	}
	Fn2582(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
fw:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = kx
	ky = kx
	kz = -9
fx:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ky
	ft = kz
fu:
	if ft < 0 {
		ai = ft
		goto c
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto fy
	}
	kB = kA + v
fz:
	kC = kA
	kD = kB
	goto cE
fv:
	*(*int32)(unsafe.Add(a, uint32(fs))) = kv
	ky = ku
	kz = 0
	goto fx
fy:
	kB = e
	goto fz
cy:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bX = *(*int32)(unsafe.Add(a, uint32(kH)))
	wb = *(*int32)(unsafe.Add(a, uint32(bX)))
	cL = wb + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	kJ = 4
	kK = *(*int32)(unsafe.Add(a, uint32(bX+kJ)))
	wc = *(*int32)(unsafe.Add(a, uint32(kK+kJ)))
	if wc <= cL {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cL
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	wd = *(*int32)(unsafe.Add(a, uint32(b+108)))
	fu = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if uint32(wd-fu) < 36 {
		goto fB
	}
	we = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fy = e
	kT = we
fC:
	kU = b + 112
	wj = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = wj + 36
	fz = 4
	kV = fy + fz
	wk = *(*int32)(unsafe.Add(a, uint32(kV)))
	cM = kT + fu
	kW = 24
	wl = *(*int32)(unsafe.Add(a, uint32(fy+kW)))
	*(*int32)(unsafe.Add(a, uint32(cM+kW))) = wl
	*(*int32)(unsafe.Add(a, uint32(cM+32))) = v
	*(*int32)(unsafe.Add(a, uint32(cM+28))) = 1
	wm = *(*int32)(unsafe.Add(a, uint32(wk+fz)))
	kX = 12
	*(*int32)(unsafe.Add(a, uint32(cM+16))) = wm + kX
	wn = *(*int32)(unsafe.Add(a, uint32(kV)))
	wo = *(*int32)(unsafe.Add(a, uint32(wn+fz)))
	aA = b
	au = wo + kX
	aE = g
	aB = t
	aF = i
	aG = fu
	aH = cM
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
fA:
	kY = *(*int32)(unsafe.Add(a, uint32(kK+8)))
	if cL < kY {
		goto aK
	}
	if kY == 2147483647 {
		goto aK
	}
	wp = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dt = d
	du = wp
	hP = g
	dv = v
	cz = e
	hQ = bX
	hR = c
	hS = d
	hT = h
	hU = F
	hV = G
	goto J
fB:
	wf = *(*int32)(unsafe.Add(a, uint32(b+108)))
	wg = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fv = wg + 36
	if fv <= wf {
		fx = 0
		goto fD
	}
	fw = b + 104
	wh = *(*int32)(unsafe.Add(a, uint32(fw)))
	wi = base.I32_div_s(fv, int32(4))
	kL = fv + wi + 1024
	kM = Fn2581(m, wh, kL)
	a = m.M
	if kM != 0 {
		goto fE
	}
	kN = *(*int32)(unsafe.Add(a, uint32(fw)))
	if kN == 0 {
		goto fF
	}
	Fn2582(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
fF:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = kO
	kP = kO
	kQ = -9
fG:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = kP
	fx = kQ
fD:
	if fx < 0 {
		ai = fx
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto fH
	}
	kS = kR + v
fI:
	fy = kS
	kT = kR
	goto fC
fE:
	*(*int32)(unsafe.Add(a, uint32(fw))) = kM
	kP = kL
	kQ = 0
	goto fG
fH:
	kS = e
	goto fI
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(b+112)))
	wq = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	if c == wq {
		dt = d
		du = fA
		hP = g
		dv = v
		cz = e
		hQ = bX
		hR = c
		hS = d
		hT = h
		hU = F
		hV = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cL
	fB = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = fB
	wr = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = wr
	if fB < 0 {
		la = fA
		fG = e
		goto fJ
	}
	cN = fB<<2 + 4
	ws = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if uint32(ws-fA) < uint32(cN) {
		goto fK
	}
	wt = *(*int32)(unsafe.Add(a, uint32(b+104)))
	k7 = wt
	k8 = e
fL:
	fF = b + 112
	if cN == 0 {
		goto fM
	}
	wy = *(*int32)(unsafe.Add(a, uint32(fF)))
	wz = *(*int32)(unsafe.Add(a, uint32(b+100)))
	base.MemoryCopy(m, k7+wy, wz, cN)
fM:
	wA = *(*int32)(unsafe.Add(a, uint32(fF)))
	k9 = wA + cN
	*(*int32)(unsafe.Add(a, uint32(fF))) = k9
	la = k9
	fG = k8
fJ:
	wB = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if uint32(wB-la) < 4 {
		goto fN
	}
	wC = *(*int32)(unsafe.Add(a, uint32(b+104)))
	lj = wC
	ch = fG
fO:
	fK = b + 112
	wH = *(*int32)(unsafe.Add(a, uint32(fK)))
	lk = 4
	ll = ch + lk
	wI = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = 8
	wJ = *(*int32)(unsafe.Add(a, uint32(wI+lm)))
	*(*int32)(unsafe.Add(a, uint32(lj+wH))) = wJ
	wK = *(*int32)(unsafe.Add(a, uint32(fK)))
	dY = wK + lk
	*(*int32)(unsafe.Add(a, uint32(fK))) = dY
	*(*int32)(unsafe.Add(a, uint32(ch+20))) = c
	*(*int32)(unsafe.Add(a, uint32(ch+16))) = d
	wL = *(*int32)(unsafe.Add(a, uint32(ll)))
	wM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(wL+lm))) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if uint32(wN-dY) < 36 {
		goto fP
	}
	wO = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fO = ch
	lv = wO
fQ:
	lw = b + 112
	wT = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = wT + 36
	fP = 4
	lx = fO + fP
	wU = *(*int32)(unsafe.Add(a, uint32(lx)))
	cO = lv + dY
	ly = 24
	wV = *(*int32)(unsafe.Add(a, uint32(fO+ly)))
	*(*int32)(unsafe.Add(a, uint32(cO+ly))) = wV
	*(*int32)(unsafe.Add(a, uint32(cO+32))) = v
	*(*int32)(unsafe.Add(a, uint32(cO+28))) = 2
	wW = *(*int32)(unsafe.Add(a, uint32(wU+fP)))
	lz = 12
	*(*int32)(unsafe.Add(a, uint32(cO+16))) = wW + lz
	wX = *(*int32)(unsafe.Add(a, uint32(lx)))
	wY = *(*int32)(unsafe.Add(a, uint32(wX+fP)))
	aA = b
	au = wY + lz
	aE = g
	aB = t
	aF = i
	aG = dY
	aH = cO
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
fK:
	wu = *(*int32)(unsafe.Add(a, uint32(b+108)))
	wv = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fC = wv + cN
	if fC <= wu {
		fE = 0
		goto fR
	}
	fD = b + 104
	ww = *(*int32)(unsafe.Add(a, uint32(fD)))
	wx = base.I32_div_s(fC, int32(4))
	kZ = fC + wx + 1024
	k0 = Fn2581(m, ww, kZ)
	a = m.M
	if k0 != 0 {
		goto fS
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if k1 == 0 {
		goto fT
	}
	Fn2582(m, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
fT:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = k2
	k3 = k2
	k4 = -9
fU:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = k3
	fE = k4
fR:
	if fE < 0 {
		ai = fE
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto fV
	}
	k6 = k5 + v
fW:
	k7 = k5
	k8 = k6
	goto fL
fS:
	*(*int32)(unsafe.Add(a, uint32(fD))) = k0
	k3 = kZ
	k4 = 0
	goto fU
fV:
	k6 = e
	goto fW
fN:
	wD = *(*int32)(unsafe.Add(a, uint32(b+108)))
	wE = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fH = wE + 4
	if fH <= wD {
		fJ = 0
		goto fX
	}
	fI = b + 104
	wF = *(*int32)(unsafe.Add(a, uint32(fI)))
	wG = base.I32_div_s(fH, int32(4))
	lb = fH + wG + 1024
	lc = Fn2581(m, wF, lb)
	a = m.M
	if lc != 0 {
		goto fY
	}
	ld = *(*int32)(unsafe.Add(a, uint32(fI)))
	if ld == 0 {
		goto fZ
	}
	Fn2582(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
fZ:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = le
	lf = le
	lg = -9
f0:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = lf
	fJ = lg
fX:
	if fJ < 0 {
		ai = fJ
		goto c
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto f1
	}
	li = lh + v
f2:
	lj = lh
	ch = li
	goto fO
fY:
	*(*int32)(unsafe.Add(a, uint32(fI))) = lc
	lf = lb
	lg = 0
	goto f0
f1:
	li = fG
	goto f2
fP:
	wP = *(*int32)(unsafe.Add(a, uint32(b+108)))
	wQ = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fL = wQ + 36
	if fL <= wP {
		fN = 0
		goto f3
	}
	fM = b + 104
	wR = *(*int32)(unsafe.Add(a, uint32(fM)))
	wS = base.I32_div_s(fL, int32(4))
	ln = fL + wS + 1024
	lo = Fn2581(m, wR, ln)
	a = m.M
	if lo != 0 {
		goto f4
	}
	lp = *(*int32)(unsafe.Add(a, uint32(fM)))
	if lp == 0 {
		goto f5
	}
	Fn2582(m, lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
f5:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = lq
	lr = lq
	ls = -9
f6:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = lr
	fN = ls
f3:
	if fN < 0 {
		ai = fN
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto f7
	}
	lu = lt + v
f8:
	fO = lu
	lv = lt
	goto fQ
f4:
	*(*int32)(unsafe.Add(a, uint32(fM))) = lo
	lr = ln
	ls = 0
	goto f6
f7:
	lu = ch
	goto f8
cx:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	dZ = *(*int32)(unsafe.Add(a, uint32(lA)))
	wZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	fQ = wZ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fQ
	lC = 4
	w0 = *(*int32)(unsafe.Add(a, uint32(dZ+lC)))
	w1 = *(*int32)(unsafe.Add(a, uint32(w0+lC)))
	if w1 <= fQ {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fQ
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	w2 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	fR = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if uint32(w2-fR) < 36 {
		goto ga
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fV = e
	lL = w3
gb:
	lM = b + 112
	w8 = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = w8 + 36
	d0 = 4
	lN = fV + d0
	w9 = *(*int32)(unsafe.Add(a, uint32(lN)))
	cP = lL + fR
	lO = 24
	xa = *(*int32)(unsafe.Add(a, uint32(fV+lO)))
	*(*int32)(unsafe.Add(a, uint32(cP+lO))) = xa
	*(*int32)(unsafe.Add(a, uint32(cP+32))) = v
	*(*int32)(unsafe.Add(a, uint32(cP+28))) = d0
	xb = *(*int32)(unsafe.Add(a, uint32(w9+d0)))
	lP = 12
	*(*int32)(unsafe.Add(a, uint32(cP+16))) = xb + lP
	xc = *(*int32)(unsafe.Add(a, uint32(lN)))
	xd = *(*int32)(unsafe.Add(a, uint32(xc+d0)))
	aA = b
	au = xd + lP
	aE = g
	aB = t
	aF = i
	aG = fR
	aH = cP
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
f9:
	lQ = 12
	lR = *(*int32)(unsafe.Add(a, uint32(dZ+lQ)))
	*(*int32)(unsafe.Add(a, uint32(b+116))) = lR
	fW = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = fW
	xe = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(e+lQ))) = xe
	fX = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if lR == 0 {
		cR = fX
		ci = e
		goto aL
	}
	if fW < 0 {
		cR = fX
		ci = e
		goto aL
	}
	cQ = fW<<2 + 4
	xf = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if uint32(xf-fX) < uint32(cQ) {
		goto gc
	}
	xg = *(*int32)(unsafe.Add(a, uint32(b+104)))
	l3 = xg
	l4 = e
gd:
	f1 = b + 112
	if cQ == 0 {
		goto ge
	}
	xl = *(*int32)(unsafe.Add(a, uint32(f1)))
	xm = *(*int32)(unsafe.Add(a, uint32(b+100)))
	base.MemoryCopy(m, l3+xl, xm, cQ)
ge:
	xn = *(*int32)(unsafe.Add(a, uint32(f1)))
	l5 = xn + cQ
	*(*int32)(unsafe.Add(a, uint32(f1))) = l5
	cR = l5
	ci = l4
aL:
	*(*int32)(unsafe.Add(a, uint32(ci+20))) = c
	*(*int32)(unsafe.Add(a, uint32(ci+16))) = d
	xo = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if uint32(xo-cR) < 36 {
		goto gf
	}
	xp = *(*int32)(unsafe.Add(a, uint32(b+104)))
	me = xp
	mf = ci
gg:
	cS = me + cR
	*(*int32)(unsafe.Add(a, uint32(cS+16))) = d
	mg = 24
	xu = *(*int32)(unsafe.Add(a, uint32(mf+mg)))
	*(*int32)(unsafe.Add(a, uint32(cS+mg))) = xu
	*(*int32)(unsafe.Add(a, uint32(cS+32))) = v
	*(*int32)(unsafe.Add(a, uint32(cS+28))) = 5
	mh = b + 112
	xv = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = xv + 36
	aA = b
	au = d
	aE = g
	aB = t
	aF = i
	aG = cR
	aH = cS
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
ga:
	w4 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	w5 = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fS = w5 + 36
	if fS <= w4 {
		fU = 0
		goto gh
	}
	fT = b + 104
	w6 = *(*int32)(unsafe.Add(a, uint32(fT)))
	w7 = base.I32_div_s(fS, int32(4))
	lD = fS + w7 + 1024
	lE = Fn2581(m, w6, lD)
	a = m.M
	if lE != 0 {
		goto gi
	}
	lF = *(*int32)(unsafe.Add(a, uint32(fT)))
	if lF == 0 {
		goto gj
	}
	Fn2582(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
gj:
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = lG
	lH = lG
	lI = -9
gk:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = lH
	fU = lI
gh:
	if fU < 0 {
		ai = fU
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto gl
	}
	lK = lJ + v
gm:
	fV = lK
	lL = lJ
	goto gb
gi:
	*(*int32)(unsafe.Add(a, uint32(fT))) = lE
	lH = lD
	lI = 0
	goto gk
gl:
	lK = e
	goto gm
gc:
	xh = *(*int32)(unsafe.Add(a, uint32(b+108)))
	xi = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fY = xi + cQ
	if fY <= xh {
		f0 = 0
		goto gn
	}
	fZ = b + 104
	xj = *(*int32)(unsafe.Add(a, uint32(fZ)))
	xk = base.I32_div_s(fY, int32(4))
	lS = fY + xk + 1024
	lT = Fn2581(m, xj, lS)
	a = m.M
	if lT != 0 {
		goto gp
	}
	lU = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if lU == 0 {
		goto gq
	}
	Fn2582(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
gq:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = lV
	lW = lV
	lX = -9
gr:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = lW
	f0 = lX
gn:
	if f0 < 0 {
		ai = f0
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto gs
	}
	lZ = lY + v
gt:
	l3 = lY
	l4 = lZ
	goto gd
gp:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = lT
	lW = lS
	lX = 0
	goto gr
gs:
	lZ = e
	goto gt
gf:
	xq = *(*int32)(unsafe.Add(a, uint32(b+108)))
	xr = *(*int32)(unsafe.Add(a, uint32(b+112)))
	f2 = xr + 36
	if f2 <= xq {
		f4 = 0
		goto gu
	}
	f3 = b + 104
	xs = *(*int32)(unsafe.Add(a, uint32(f3)))
	xt = base.I32_div_s(f2, int32(4))
	l6 = f2 + xt + 1024
	l7 = Fn2581(m, xs, l6)
	a = m.M
	if l7 != 0 {
		goto gv
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if l8 == 0 {
		goto gw
	}
	Fn2582(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
gw:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l9
	ma = l9
	mb = -9
gx:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ma
	f4 = mb
gu:
	if f4 < 0 {
		ai = f4
		goto c
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto gy
	}
	md = mc + v
gz:
	me = mc
	mf = md
	goto gg
gv:
	*(*int32)(unsafe.Add(a, uint32(f3))) = l7
	ma = l6
	mb = 0
	goto gx
gy:
	md = ci
	goto gz
ct:
	mj = Fn2579(m, 24)
	a = m.M
	if mj != 0 {
		cj = mj
		goto cu
	}
	d1 = 0
	goto cw
cq:
	*(*int32)(unsafe.Add(a, uint32(f8))) = mo
	mr = mn
	ms = 0
	goto cs
cd:
	mO = mN + eb
	goto ce
cg:
	mS = mR + ec
	goto ch
b5:
	mZ = cU | 32
	goto b6
b8:
	m1 = cV | 32
	goto b9
b1:
	ya = *(*int32)(unsafe.Add(a, uint32(b+100)))
	m8 = ya + m7<<2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	if m9 == 0 {
		goto aM
	}
	na = *(*int32)(unsafe.Add(a, uint32(m8+4)))
	if na == 0 {
		goto aM
	}
	if uint32(m9) <= uint32(na) {
		goto gA
	}
aM:
	yb = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = b
	N = d + yb<<2
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c
	ac = d
	ad = h
	ae = F
	af = G
	goto b
gA:
	L = b
	N = f + 12
	O = g
	P = t
	Q = i
	R = v
	S = e
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = c
	ac = d
	ad = h
	ae = F
	af = G
	goto b
b0:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c - nb<<2
	nc = b + 112
	ef = *(*int32)(unsafe.Add(a, uint32(nc)))
	yd = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if 35 < uint32(yd-ef) {
		nj = ef
		goto gB
	}
	ye = *(*int32)(unsafe.Add(a, uint32(b+108)))
	yf = *(*int32)(unsafe.Add(a, uint32(b+112)))
	gg = yf + 36
	if gg <= ye {
		gi = 0
		goto gC
	}
	gh = b + 104
	yg = *(*int32)(unsafe.Add(a, uint32(gh)))
	yh = base.I32_div_s(gg, int32(4))
	nd = gg + yh + 1024
	ne = Fn2581(m, yg, nd)
	a = m.M
	if ne != 0 {
		goto gD
	}
	nf = *(*int32)(unsafe.Add(a, uint32(gh)))
	if nf == 0 {
		goto gE
	}
	Fn2582(m, nf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
gE:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ng
	nh = ng
	ni = -9
gF:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = nh
	gi = ni
gC:
	if gi < 0 {
		ai = gi
		goto c
	}
	yi = *(*int32)(unsafe.Add(a, uint32(b+112)))
	nj = yi
gB:
	*(*int32)(unsafe.Add(a, uint32(nc))) = nj + 36
	yj = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eg = yj + ef
	*(*int32)(unsafe.Add(a, uint32(eg+32))) = v
	*(*int64)(unsafe.Add(a, uint32(eg+24))) = 51539607552
	nk = f + 12
	*(*int32)(unsafe.Add(a, uint32(eg+16))) = nk
	aA = b
	au = nk
	aE = g
	aB = t
	aF = i
	aG = ef
	aH = eg
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = d
	aR = h
	aS = F
	aT = G
	goto f
gD:
	*(*int32)(unsafe.Add(a, uint32(gh))) = ne
	nh = nd
	ni = 0
	goto gF
bS:
	yo = *(*int32)(unsafe.Add(a, uint32(b+108)))
	yp = *(*int32)(unsafe.Add(a, uint32(b+112)))
	gm = yp + cW
	if gm <= yo {
		gp = 0
		goto gG
	}
	gn = b + 104
	yq = *(*int32)(unsafe.Add(a, uint32(gn)))
	yr = base.I32_div_s(gm, int32(4))
	nm = gm + yr + 1024
	nn = Fn2581(m, yq, nm)
	a = m.M
	if nn != 0 {
		goto gH
	}
	no = *(*int32)(unsafe.Add(a, uint32(gn)))
	if no == 0 {
		goto gI
	}
	Fn2582(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
gI:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = np
	nq = np
	nr = -9
gJ:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = nq
	gp = nr
gG:
	if gp < 0 {
		ai = gp
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if v == -1 {
		goto gK
	}
	nt = ns + v
gL:
	nu = ns
	nv = nt
	goto bT
gH:
	*(*int32)(unsafe.Add(a, uint32(gn))) = nn
	nq = nm
	nr = 0
	goto gJ
gK:
	nt = e
	goto gL
bX:
	*(*int32)(unsafe.Add(a, uint32(gt))) = ny
	nB = nx
	nC = 0
	goto bZ
gM:
	aU = dk
	ct = 1
	ah = dl
	H = dm
	bk = dn
	ao = do
	bb = dp
	E = cw + A6<<2
	goto v
h:
	aU = bn
	ct = 0
	ah = bo
	H = bp
	bk = bq
	ao = br
	bb = bs
	E = bt
	ap = bu
	aq = bv
	goto v
gN:
	qm = 0
	hp = 1
	A7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if A7 == qm {
		bn = aU
		bo = ah
		bp = H
		bq = hp
		br = ao
		bs = qm
		bt = E
		bu = ap
		bv = aq
		goto h
	}
	hq = 0
	qn = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if qn < hq {
		bn = aU
		bo = ah
		bp = H
		bq = hp
		br = ao
		bs = hq
		bt = E
		bu = ap
		bv = aq
		goto h
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A8 - qn<<2 + -4
	bn = aU
	bo = ah
	bp = H
	bq = hp
	br = ao
	bs = hq
	bt = E
	bu = ap
	bv = aq
	goto h
F:
	A6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	goto gM
bd:
	AK = *(*int32)(unsafe.Add(a, uint32(E)))
	if AK == 0 {
		goto gN
	}
	b5 = E + 4
	AL = *(*int32)(unsafe.Add(a, uint32(b5)))
	switch AL + -13 {
	case 0:
		goto gO
	default:
	case 3:
		goto gP
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int32)(unsafe.Add(a, uint32(H+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(H+16))) = E
	qc = *(*int32)(unsafe.Add(a, uint32(x)))
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(qc-di) < 36 {
		goto gQ
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(u)))
	qj = A2
	qk = H
gR:
	dj = qj + di
	*(*int32)(unsafe.Add(a, uint32(dj+16))) = b5
	ql = 24
	A4 = *(*int32)(unsafe.Add(a, uint32(qk+ql)))
	*(*int32)(unsafe.Add(a, uint32(dj+ql))) = A4
	*(*int32)(unsafe.Add(a, uint32(dj+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(dj+28))) = 11
	A5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A5 + 36
	aA = b
	au = b5
	aE = aC
	aB = t
	aF = i
	aG = di
	aH = dj
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = E
	aR = ap
	aS = aV
	aT = aq
	goto f
aO:
	AJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = AJ - p4<<2 + -4
	f = aU
	eK = 0
	dy = aC
	v = ah
	e = H
	c = ao
	eL = E
	h = p5
	F = aV
	G = p6
	goto W
be:
	Ax = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if aV < Ax {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	*(*int32)(unsafe.Add(a, uint32(H+20))) = ap
	*(*int32)(unsafe.Add(a, uint32(H+16))) = E
	Ay = *(*int32)(unsafe.Add(a, uint32(x)))
	hj = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(Ay-hj) < 36 {
		goto gT
	}
	Az = *(*int32)(unsafe.Add(a, uint32(u)))
	pW = Az
	pX = H
gU:
	AE = *(*int32)(unsafe.Add(a, uint32(E)))
	dh = pW + hj
	pY = 24
	AF = *(*int32)(unsafe.Add(a, uint32(pX+pY)))
	*(*int32)(unsafe.Add(a, uint32(dh+pY))) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = AG + 36
	*(*int32)(unsafe.Add(a, uint32(dh+28))) = 9
	*(*int32)(unsafe.Add(a, uint32(dh+32))) = ah
	pZ = 2
	*(*int32)(unsafe.Add(a, uint32(dh+16))) = E + AE<<(uint(pZ)%32)
	AH = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = b
	au = E + AH<<(uint(pZ)%32)
	aE = aC
	aB = t
	aF = i
	aG = hj
	aH = dh
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = E
	aR = ap
	aS = aV
	aT = aq
	goto f
bf:
	py = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if aq < py {
		et = ap
		eu = aq
		goto gV
	}
	b4 = ap
	hd = aq
gW:
	if uint32(t) <= uint32(b4) {
		goto gX
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(b4)))
	Al = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if Ak == Al {
		goto gY
	}
gX:
	es = hd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	pz = b4 + -4
	if py <= es {
		b4 = pz
		hd = es
		goto gW
	}
	et = pz
	eu = es
gV:
	he = 0
	pA = 1
	Am = *(*int32)(unsafe.Add(a, uint32(w)))
	if Am == he {
		bn = aU
		bo = ah
		bp = H
		bq = pA
		br = ao
		bs = he
		bt = E
		bu = et
		bv = eu
		goto h
	}
	pB = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if pB <= -1 {
		bn = aU
		bo = ah
		bp = H
		bq = pA
		br = ao
		bs = he
		bt = E
		bu = et
		bv = eu
		goto h
	}
	p4 = pB
	p5 = et
	p6 = eu
	goto aO
ae:
	pw = 0
	hb = 1
	Ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if Ai == pw {
		bn = eo
		bo = ep
		bp = df
		bq = hb
		br = eq
		bs = pw
		bt = er
		bu = ap
		bv = aq
		goto h
	}
	hc = 0
	px = *(*int32)(unsafe.Add(a, uint32(df+8)))
	if px < hc {
		bn = eo
		bo = ep
		bp = df
		bq = hb
		br = eq
		bs = hc
		bt = er
		bu = ap
		bv = aq
		goto h
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Aj - px<<2 + -4
	bn = eo
	bo = ep
	bp = df
	bq = hb
	br = eq
	bs = hc
	bt = er
	bu = ap
	bv = aq
	goto h
bc:
	yC = *(*int32)(unsafe.Add(a, uint32(i)))
	nF = yC + -36
	*(*int32)(unsafe.Add(a, uint32(i))) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(H+32)))
	if nG == -1 {
		ph = bb
		goto aP
	}
	yD = *(*int32)(unsafe.Add(a, uint32(H+28)))
	K = aU
	I = nF
	aD = nG
	at = bk
	nH = yD
	J = ao
	cu = bb
gZ:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	j = bl + aD
	switch nH + -1 {
	case 0:
		goto g0
	case 1:
		goto g1
	case 2:
		goto g2
	case 3:
		goto g3
	case 4:
		goto g4
	case 5:
		goto g5
	case 6:
		goto g6
	case 7:
		goto g7
	case 8:
		goto g8
	case 9:
		goto g9
	case 10:
		goto ha
	case 11:
		goto hb
	case 12:
		goto hc
	case 13:
		goto hd
	case 14:
		goto he
	case 15:
		goto hf
	default:
		pi = cu
	}
hg:
	return pi
aP:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aC
	pi = ph
	goto hg
hh:
	ph = aj
	goto aP
e:
	pf = al + -36
	*(*int32)(unsafe.Add(a, uint32(i))) = pf
	z6 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	pg = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if pg != -1 {
		K = ak
		I = pf
		aD = pg
		at = am
		nH = z6
		J = an
		cu = aj
		goto gZ
	}
	goto hh
r:
	ak = K
	al = b2
	am = 1
	an = b3
	aj = 0
	goto e
hi:
	z3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	z4 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z4 + -1
	z5 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z5
	b2 = I
	b3 = J
	goto r
hj:
	z2 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z2
	b2 = I
	b3 = J
	goto r
hk:
	zZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	z0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z0 + -1
	z1 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z1
	b2 = I
	b3 = J
	goto r
hl:
	zX = *(*int32)(unsafe.Add(a, uint32(o3)))
	zY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = zG
	b2 = g1
	b3 = J
	goto r
hm:
	*(*int32)(unsafe.Add(a, uint32(b))) = g2
	pd = j + 4
	zU = *(*int32)(unsafe.Add(a, uint32(pd)))
	zV = *(*int32)(unsafe.Add(a, uint32(zU+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = zV
	g5 = *(*int32)(unsafe.Add(a, uint32(pd)))
	pe = g5 + 20
	en = *(*int32)(unsafe.Add(a, uint32(pe)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+16)))
	if g6 == 0 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(g6+20))) = en
ho:
	if en == 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(en+16))) = g6
hp:
	zW = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = zW
	*(*int32)(unsafe.Add(a, uint32(B))) = g5
	b2 = I
	b3 = g2
	goto r
hq:
	pc = *(*int32)(unsafe.Add(a, uint32(j+16)))
	zS = *(*int32)(unsafe.Add(a, uint32(pc)))
	zT = *(*int32)(unsafe.Add(a, uint32(b)))
	L = b
	N = pc + zS<<2
	O = aC
	P = t
	Q = i
	R = aD
	S = j
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = zT
	ac = E
	ad = ap
	ae = aV
	af = aq
	goto b
hr:
	aU = K
	ct = 4
	ah = aD
	H = ej
	bk = at
	ao = n5 + 4
	bb = cu
	E = gD
	goto v
hs:
	aU = K
	ct = 3
	ah = aD
	H = j
	bk = at
	ao = J
	bb = cu
	E = yI
	ap = yH + -4
	aq = nU
	goto v
ht:
	aU = K
	ct = 2
	ah = aD
	H = j
	bk = at
	ao = J
	bb = cu
	E = yM
	ap = yL + -4
	aV = n1
	goto v
hb:
	if at&1 != 0 {
		b2 = I
		b3 = J
		goto r
	}
	pb = *(*int32)(unsafe.Add(a, uint32(j+16)))
	zQ = *(*int32)(unsafe.Add(a, uint32(pb)))
	zR = *(*int32)(unsafe.Add(a, uint32(j+20)))
	L = b
	N = pb + zQ<<2
	O = aC
	P = t
	Q = i
	R = aD
	S = j
	T = x
	U = u
	V = z
	W = A
	X = C
	Y = w
	Z = D
	aa = B
	ab = zR
	ac = E
	ad = ap
	ae = aV
	af = aq
	goto b
hf:
	if at&1 == 0 {
		goto hq
	}
	zP = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = zP
	b2 = I
	b3 = J
	goto r
g6:
	o9 = j + 4
	zM = *(*int32)(unsafe.Add(a, uint32(o9)))
	zN = *(*int32)(unsafe.Add(a, uint32(zM+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = zN
	g3 = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = g3 + 20
	em = *(*int32)(unsafe.Add(a, uint32(pa)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+16)))
	if g4 == 0 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(g4+20))) = em
hv:
	if em == 0 {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(em+16))) = g4
hw:
	zO = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = zO
	*(*int32)(unsafe.Add(a, uint32(B))) = g3
	ak = K
	al = I
	am = at
	an = J
	aj = (at ^ -1) & 1
	goto e
hd:
	g2 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if at&1 != 0 {
		goto hm
	}
	zK = *(*int32)(unsafe.Add(a, uint32(j)))
	o8 = zK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = o8
	zL = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hr = o8
	hs = aC
	ht = aD
	ew = j
	qv = g2
	cx = zL
	hu = ap
	hv = aV
	hw = aq
	goto ac
g3:
	o7 = 1
	if at&o7 != 0 {
		goto hk
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = o7
	goto e
g0:
	o6 = 1
	if at&o6 != 0 {
		goto hi
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = o6
	goto e
g5:
	zG = *(*int32)(unsafe.Add(a, uint32(j+20)))
	o3 = j + 4
	zH = *(*int32)(unsafe.Add(a, uint32(o3)))
	o4 = -4
	zI = *(*int32)(unsafe.Add(a, uint32(bl+I+o4)))
	*(*int32)(unsafe.Add(a, uint32(zH+8))) = zI
	zJ = *(*int32)(unsafe.Add(a, uint32(i)))
	g1 = zJ + o4
	*(*int32)(unsafe.Add(a, uint32(i))) = g1
	o5 = 1
	if at&o5 != 0 {
		goto hl
	}
	ak = K
	al = g1
	am = 0
	an = J
	aj = o5
	goto e
g2:
	zF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = zF
	o2 = 1
	if at&o2 != 0 {
		goto hj
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = o2
	goto e
hc:
	oX = *(*int32)(unsafe.Add(a, uint32(w)))
	if at&1 != 0 {
		goto hx
	}
	gY = 1
	if oX != 0 {
		goto hy
	}
	ak = K
	al = I
	am = gY
	an = J
	aj = 0
	goto e
he:
	oR = j + 8
	dd = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(j+20)))
	oT = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if at&1 != 0 {
		goto hz
	}
	if dd < 0 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I - dd<<2 + -4
hA:
	zw = *(*int32)(unsafe.Add(a, uint32(j)))
	oU = zw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = oU
	qE = oU
	ez = aC
	bP = j
	cy = aD
	qF = oS
	b6 = oT
	eA = ap
	eB = aV
	eC = aq
	goto aa
g4:
	oi = *(*int32)(unsafe.Add(a, uint32(w)))
	oj = j + 4
	y2 = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y2
	if at&1 != 0 {
		goto hB
	}
	gK = 1
	if oi != 0 {
		goto hC
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = gK
	goto e
g1:
	ek = *(*int32)(unsafe.Add(a, uint32(j+20)))
	gF = *(*int32)(unsafe.Add(a, uint32(j+16)))
	gG = j + 4
	yS = *(*int32)(unsafe.Add(a, uint32(gG)))
	n9 = -4
	yT = *(*int32)(unsafe.Add(a, uint32(bl+I+n9)))
	*(*int32)(unsafe.Add(a, uint32(yS+8))) = yT
	oa = *(*int32)(unsafe.Add(a, uint32(i)))
	el = oa + n9
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if at&1 != 0 {
		goto hD
	}
	gH = 0
	ob = 1
	oc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if oc < gH {
		ak = gF
		al = el
		am = gH
		an = ek
		aj = ob
		goto e
	}
	ak = gF
	al = oa - oc<<2 + -8
	am = gH
	an = ek
	aj = ob
	goto e
g9:
	n2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if at&1 != 0 {
		goto hE
	}
	gB = 1
	if n2 != 0 {
		goto hF
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = gB
	goto e
g8:
	nV = *(*int32)(unsafe.Add(a, uint32(w)))
	if at&1 != 0 {
		goto hG
	}
	gz = 1
	if nV != 0 {
		goto hH
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = gz
	goto e
g7:
	nO = *(*int32)(unsafe.Add(a, uint32(w)))
	if at&1 != 0 {
		goto hI
	}
	gx = 1
	if nO != 0 {
		goto hJ
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = gx
	goto e
ha:
	nI = *(*int32)(unsafe.Add(a, uint32(w)))
	if at&1 != 0 {
		goto hK
	}
	gv = 1
	if nI != 0 {
		goto hL
	}
	ak = K
	al = I
	am = 0
	an = J
	aj = gv
	goto e
hK:
	yE = *(*int32)(unsafe.Add(a, uint32(j+20)))
	yF = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if nI == 0 {
		goto Q
	}
	nL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if nL < 0 {
		goto Q
	}
	nM = nL << 2
	nN = nM + 4
	if nN == 0 {
		goto Q
	}
	yG = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, yG, bl+I-nM+-4, nN)
Q:
	BN = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = BN
	dk = K
	dl = aD
	dm = j
	dn = at
	do = yE
	dp = cu
	cw = yF
	goto F
hL:
	gw = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if nJ < gw {
		ak = K
		al = I
		am = gw
		an = J
		aj = gv
		goto e
	}
	nK = I - nJ<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(i))) = nK
	ak = K
	al = nK
	am = gw
	an = J
	aj = gv
	goto e
hI:
	yH = *(*int32)(unsafe.Add(a, uint32(j+20)))
	yI = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if nO == 0 {
		goto R
	}
	nR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if nR < 0 {
		goto R
	}
	nS = nR << 2
	nT = nS + 4
	if nT == 0 {
		goto R
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, yJ, bl+I-nS+-4, nT)
R:
	BO = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = BO
	yK = *(*int32)(unsafe.Add(a, uint32(j)))
	nU = yK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = nU
	goto hs
hJ:
	gy = 0
	nP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if nP < gy {
		ak = K
		al = I
		am = gy
		an = J
		aj = gx
		goto e
	}
	nQ = I - nP<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(i))) = nQ
	ak = K
	al = nQ
	am = gy
	an = J
	aj = gx
	goto e
hG:
	yL = *(*int32)(unsafe.Add(a, uint32(j+20)))
	yM = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if nV == 0 {
		goto S
	}
	nY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if nY < 0 {
		goto S
	}
	nZ = nY << 2
	n0 = nZ + 4
	if n0 == 0 {
		goto S
	}
	yN = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, yN, bl+I-nZ+-4, n0)
S:
	BP = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = BP
	yO = *(*int32)(unsafe.Add(a, uint32(j)))
	n1 = yO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = n1
	goto ht
hH:
	gA = 0
	nW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if nW < gA {
		ak = K
		al = I
		am = gA
		an = J
		aj = gz
		goto e
	}
	nX = I - nW<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(i))) = nX
	ak = K
	al = nX
	am = gA
	an = J
	aj = gz
	goto e
hE:
	n5 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	gD = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if n2 == 0 {
		goto T
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if n6 < 0 {
		goto T
	}
	n7 = n6 << 2
	n8 = n7 + 4
	if n8 == 0 {
		goto T
	}
	yP = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, yP, bl+I-n7+-4, n8)
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = n5
	BQ = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = BQ
	gE = Fn8316(m, b, gD+12, 1)
	a = m.M
	if gE < 0 {
		ai = gE
		goto c
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(u)))
	ej = yQ + aD
	if gE == 0 {
		eo = K
		ep = aD
		df = ej
		eq = J
		er = gD
		goto ae
	}
	yR = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = yR + 1
	goto hr
hF:
	gC = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if n3 < gC {
		ak = K
		al = I
		am = gC
		an = J
		aj = gB
		goto e
	}
	n4 = I - n3<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(i))) = n4
	ak = K
	al = n4
	am = gC
	an = J
	aj = gB
	goto e
hD:
	od = j + 8
	gI = *(*int32)(unsafe.Add(a, uint32(od)))
	if gI < 0 {
		og = el
		oh = gI
		goto hM
	}
	oe = gI << 2
	gJ = oe + 4
	if gJ == 0 {
		goto hN
	}
	yU = *(*int32)(unsafe.Add(a, uint32(z)))
	yV = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, yU, yV+el-oe+-4, gJ)
hN:
	yW = *(*int32)(unsafe.Add(a, uint32(i)))
	of = yW - gJ
	*(*int32)(unsafe.Add(a, uint32(i))) = of
	yX = *(*int32)(unsafe.Add(a, uint32(od)))
	og = of
	oh = yX
hM:
	*(*int32)(unsafe.Add(a, uint32(A))) = oh
	yY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = yY
	yZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	y0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	y1 = *(*int32)(unsafe.Add(a, uint32(gG)))
	dt = gF
	du = og
	hP = aC
	dv = aD
	cz = j
	hQ = y1
	hR = ek
	hS = E
	hT = ap
	hU = aV
	hV = aq
	goto J
hB:
	gM = *(*int32)(unsafe.Add(a, uint32(j+20)))
	y3 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if oi == 0 {
		cv = I
		goto aQ
	}
	ol = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ol < 0 {
		cv = I
		goto aQ
	}
	om = ol << 2
	gN = om + 4
	if gN == 0 {
		goto hO
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, y4, bl+I-om+-4, gN)
hO:
	y5 = *(*int32)(unsafe.Add(a, uint32(i)))
	on = y5 - gN
	*(*int32)(unsafe.Add(a, uint32(i))) = on
	cv = on
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	oo = 8
	BR = *(*int64)(unsafe.Add(a, uint32(j+oo)))
	*(*int64)(unsafe.Add(a, uint32(A))) = BR
	op = 0
	oq = 1
	or = *(*int32)(unsafe.Add(a, uint32(j)))
	gO = *(*int32)(unsafe.Add(a, uint32(oj)))
	y6 = *(*int32)(unsafe.Add(a, uint32(gO+4)))
	os = *(*int32)(unsafe.Add(a, uint32(y6+oo)))
	if or < os {
		goto hP
	}
	if os != 2147483647 {
		ak = K
		al = cv
		am = oq
		an = J
		aj = op
		goto e
	}
hP:
	y7 = *(*int32)(unsafe.Add(a, uint32(gO+8)))
	if gM == y7 {
		ak = K
		al = cv
		am = oq
		an = J
		aj = op
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = or
	y8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(y8-cv) < 4 {
		goto hQ
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(u)))
	oA = cv
	da = j
	oB = y9
hR:
	oC = 4
	oD = da + oC
	zf = *(*int32)(unsafe.Add(a, uint32(oD)))
	oE = 8
	zg = *(*int32)(unsafe.Add(a, uint32(zf+oE)))
	*(*int32)(unsafe.Add(a, uint32(oB+oA))) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(i)))
	db = zh + oC
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	*(*int32)(unsafe.Add(a, uint32(da+20))) = gM
	*(*int32)(unsafe.Add(a, uint32(da+16))) = y3
	zi = *(*int32)(unsafe.Add(a, uint32(oD)))
	zj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(zi+oE))) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(zk-db) < 36 {
		goto hS
	}
	zl = *(*int32)(unsafe.Add(a, uint32(u)))
	gV = da
	oM = zl
	oN = db
hT:
	*(*int32)(unsafe.Add(a, uint32(i))) = oN + 36
	gW = 4
	oO = gV + gW
	zr = *(*int32)(unsafe.Add(a, uint32(oO)))
	dc = oM + db
	oP = 24
	zs = *(*int32)(unsafe.Add(a, uint32(gV+oP)))
	*(*int32)(unsafe.Add(a, uint32(dc+oP))) = zs
	*(*int32)(unsafe.Add(a, uint32(dc+32))) = aD
	*(*int32)(unsafe.Add(a, uint32(dc+28))) = 6
	zt = *(*int32)(unsafe.Add(a, uint32(zr+gW)))
	oQ = 12
	*(*int32)(unsafe.Add(a, uint32(dc+16))) = zt + oQ
	zu = *(*int32)(unsafe.Add(a, uint32(oO)))
	zv = *(*int32)(unsafe.Add(a, uint32(zu+gW)))
	aA = b
	au = zv + oQ
	aE = aC
	aB = t
	aF = i
	aG = db
	aH = dc
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = E
	aR = ap
	aS = aV
	aT = aq
	goto f
hC:
	gL = 0
	ok = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ok < gL {
		ak = K
		al = I
		am = gL
		an = J
		aj = gK
		goto e
	}
	ak = K
	al = I - ok<<2 + -4
	am = gL
	an = J
	aj = gK
	goto e
hQ:
	za = *(*int32)(unsafe.Add(a, uint32(b+108)))
	zb = *(*int32)(unsafe.Add(a, uint32(b+112)))
	gP = zb + 4
	if gP <= za {
		gR = 0
		goto hU
	}
	gQ = b + 104
	zc = *(*int32)(unsafe.Add(a, uint32(gQ)))
	zd = base.I32_div_s(gP, int32(4))
	ot = gP + zd + 1024
	ou = Fn2581(m, zc, ot)
	a = m.M
	if ou != 0 {
		goto hV
	}
	ov = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if ov == 0 {
		goto hW
	}
	Fn2582(m, ov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
hW:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ow
	ox = ow
	oy = -9
hX:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ox
	gR = oy
hU:
	if gR < 0 {
		ai = gR
		goto c
	}
	oz = *(*int32)(unsafe.Add(a, uint32(u)))
	ze = *(*int32)(unsafe.Add(a, uint32(i)))
	oA = ze
	da = oz + aD
	oB = oz
	goto hR
hV:
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ou
	ox = ot
	oy = 0
	goto hX
hS:
	zm = *(*int32)(unsafe.Add(a, uint32(b+108)))
	zn = *(*int32)(unsafe.Add(a, uint32(b+112)))
	gS = zn + 36
	if gS <= zm {
		gU = 0
		goto hY
	}
	gT = b + 104
	zo = *(*int32)(unsafe.Add(a, uint32(gT)))
	zp = base.I32_div_s(gS, int32(4))
	oF = gS + zp + 1024
	oG = Fn2581(m, zo, oF)
	a = m.M
	if oG != 0 {
		goto hZ
	}
	oH = *(*int32)(unsafe.Add(a, uint32(gT)))
	if oH == 0 {
		goto h0
	}
	Fn2582(m, oH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
h0:
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = oI
	oJ = oI
	oK = -9
h1:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = oJ
	gU = oK
hY:
	if gU < 0 {
		ai = gU
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(u)))
	zq = *(*int32)(unsafe.Add(a, uint32(i)))
	gV = oL + aD
	oM = oL
	oN = zq
	goto hT
hZ:
	*(*int32)(unsafe.Add(a, uint32(gT))) = oG
	oJ = oF
	oK = 0
	goto h1
hz:
	if dd < 0 {
		oW = dd
		goto h2
	}
	oV = dd << 2
	gX = oV + 4
	if gX == 0 {
		goto h3
	}
	zx = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, zx, bl+I-oV+-4, gX)
h3:
	zy = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = zy - gX
	zz = *(*int32)(unsafe.Add(a, uint32(oR)))
	oW = zz
h2:
	*(*int32)(unsafe.Add(a, uint32(b))) = oS
	*(*int32)(unsafe.Add(a, uint32(A))) = oW
	zA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = zA
	hI = aC
	hJ = aD
	eE = j
	ds = oT
	hK = ap
	hL = aV
	hM = aq
	goto K
hx:
	zB = *(*int32)(unsafe.Add(a, uint32(j+20)))
	zC = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if oX == 0 {
		goto aR
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if o0 < 0 {
		goto aR
	}
	o1 = o0 << 2
	g0 = o1 + 4
	if g0 == 0 {
		goto h4
	}
	zD = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, zD, bl+I-o1+-4, g0)
h4:
	zE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = zE - g0
aR:
	BS = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = BS
	qo = aC
	qp = aD
	qq = j
	qr = zB
	ev = zC
	qs = ap
	qt = aV
	qu = aq
	goto ad
hy:
	gZ = 0
	oY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if oY < gZ {
		ak = K
		al = I
		am = gY
		an = J
		aj = gZ
		goto e
	}
	oZ = I - oY<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(i))) = oZ
	ak = K
	al = oZ
	am = gY
	an = J
	aj = gZ
	goto e
hu:
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	goto hv
hn:
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	goto ho
bh:
	Aa = *(*int32)(unsafe.Add(a, uint32(b+108)))
	Ab = *(*int32)(unsafe.Add(a, uint32(b+112)))
	g8 = Ab + 36
	if g8 <= Aa {
		ha = 0
		goto h5
	}
	g9 = b + 104
	Ac = *(*int32)(unsafe.Add(a, uint32(g9)))
	Ad = base.I32_div_s(g8, int32(4))
	pk = g8 + Ad + 1024
	pl = Fn2581(m, Ac, pk)
	a = m.M
	if pl != 0 {
		goto h6
	}
	pm = *(*int32)(unsafe.Add(a, uint32(g9)))
	if pm == 0 {
		goto h7
	}
	Fn2582(m, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
h7:
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = pn
	po = pn
	pp = -9
h8:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = po
	ha = pp
h5:
	if ha < 0 {
		ai = ha
		goto c
	}
	pq = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == -1 {
		goto h9
	}
	pr = pq + ah
ia:
	ps = pq
	pt = pr
	goto bi
h6:
	*(*int32)(unsafe.Add(a, uint32(g9))) = pl
	po = pk
	pp = 0
	goto h8
h9:
	pr = H
	goto ia
gY:
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	*(*int32)(unsafe.Add(a, uint32(H+20))) = b4
	*(*int32)(unsafe.Add(a, uint32(H+16))) = E
	An = *(*int32)(unsafe.Add(a, uint32(x)))
	hf = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(An-hf) < 36 {
		goto ib
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(u)))
	pK = Ao
	pL = H
ic:
	At = *(*int32)(unsafe.Add(a, uint32(E)))
	dg = pK + hf
	pM = 24
	Au = *(*int32)(unsafe.Add(a, uint32(pL+pM)))
	*(*int32)(unsafe.Add(a, uint32(dg+pM))) = Au
	Av = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Av + 36
	*(*int32)(unsafe.Add(a, uint32(dg+28))) = 8
	*(*int32)(unsafe.Add(a, uint32(dg+32))) = ah
	pN = 2
	*(*int32)(unsafe.Add(a, uint32(dg+16))) = E + At<<(uint(pN)%32)
	Aw = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = b
	au = E + Aw<<(uint(pN)%32)
	aE = aC
	aB = t
	aF = i
	aG = hf
	aH = dg
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = E
	aR = b4
	aS = aV
	aT = hd
	goto f
ib:
	Ap = *(*int32)(unsafe.Add(a, uint32(b+108)))
	Aq = *(*int32)(unsafe.Add(a, uint32(b+112)))
	hg = Aq + 36
	if hg <= Ap {
		hi = 0
		goto id
	}
	hh = b + 104
	Ar = *(*int32)(unsafe.Add(a, uint32(hh)))
	As = base.I32_div_s(hg, int32(4))
	pC = hg + As + 1024
	pD = Fn2581(m, Ar, pC)
	a = m.M
	if pD != 0 {
		goto ie
	}
	pE = *(*int32)(unsafe.Add(a, uint32(hh)))
	if pE == 0 {
		goto ig
	}
	Fn2582(m, pE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
ig:
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = pF
	pG = pF
	pH = -9
ih:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = pG
	hi = pH
id:
	if hi < 0 {
		ai = hi
		goto c
	}
	pI = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == -1 {
		goto ii
	}
	pJ = pI + ah
ij:
	pK = pI
	pL = pJ
	goto ic
ie:
	*(*int32)(unsafe.Add(a, uint32(hh))) = pD
	pG = pC
	pH = 0
	goto ih
ii:
	pJ = H
	goto ij
gS:
	p0 = 0
	p1 = 1
	AI = *(*int32)(unsafe.Add(a, uint32(w)))
	if AI == p0 {
		bn = aU
		bo = ah
		bp = H
		bq = p1
		br = ao
		bs = p0
		bt = E
		bu = ap
		bv = aq
		goto h
	}
	p2 = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if p3 < p2 {
		bn = aU
		bo = ah
		bp = H
		bq = p1
		br = ao
		bs = p2
		bt = E
		bu = ap
		bv = aq
		goto h
	}
	p4 = p3
	p5 = ap
	p6 = aq
	goto aO
gT:
	AA = *(*int32)(unsafe.Add(a, uint32(b+108)))
	AB = *(*int32)(unsafe.Add(a, uint32(b+112)))
	hk = AB + 36
	if hk <= AA {
		hm = 0
		goto ik
	}
	hl = b + 104
	AC = *(*int32)(unsafe.Add(a, uint32(hl)))
	AD = base.I32_div_s(hk, int32(4))
	pO = hk + AD + 1024
	pP = Fn2581(m, AC, pO)
	a = m.M
	if pP != 0 {
		goto il
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(hl)))
	if pQ == 0 {
		goto im
	}
	Fn2582(m, pQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
im:
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = pR
	pS = pR
	pT = -9
in:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = pS
	hm = pT
ik:
	if hm < 0 {
		ai = hm
		goto c
	}
	pU = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == -1 {
		goto io
	}
	pV = pU + ah
ip:
	pW = pU
	pX = pV
	goto gU
il:
	*(*int32)(unsafe.Add(a, uint32(hl))) = pP
	pS = pO
	pT = 0
	goto in
io:
	pV = H
	goto ip
gO:
	if uint32(t) <= uint32(ao) {
		dk = b5
		dl = ah
		dm = H
		dn = bk
		do = ao
		dp = bb
		cw = E
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p7 = 1
	p8 = p7 << (uint(a4) % 32)
	az = E + 12
	bm = p7
s:
	bN = az + 4
	AO = *(*int32)(unsafe.Add(a, uint32(az)))
	switch AO {
	case 0:
		goto iq
	default:
		qb = 0
	case 8:
		goto ir
	case 9:
		goto is
	case 10:
		goto it
	case 16:
		goto iu
	case 21:
		goto iv
	case 22:
		goto iw
	case 42:
		goto ix
	}
iy:
	bO = qb
t:
	if bO == 0 {
		dk = b5
		dl = ah
		dm = H
		dn = bk
		do = ao
		dp = bb
		cw = E
		goto F
	}
	goto aN
gP:
	if uint32(t) <= uint32(ao) {
		dk = b5
		dl = ah
		dm = H
		dn = bk
		do = ao
		dp = bb
		cw = E
		goto F
	}
	AM = *(*int32)(unsafe.Add(a, uint32(ao)))
	AN = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if AM == AN {
		goto aN
	}
	dk = b5
	dl = ah
	dm = H
	dn = bk
	do = ao
	dp = bb
	cw = E
	goto F
iq:
	qb = base.B2i32(bm == 0)
	goto iy
it:
	AZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 65535 < uint32(a4) {
		goto aS
	}
	qa = 8
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(a4)>>8)+qa))))
	A1 = *(*int32)(unsafe.Add(a, uint32(az+int32(uint32(A0<<(uint(qa)%32)|a4&224)>>3)+264)))
	if A1&p8 == 0 {
		goto aS
	}
	bO = bm
	goto t
iv:
	az = bN
	bm = bm ^ 1
	goto s
ix:
	AV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(a4) < uint32(AV) {
		goto aT
	}
	AW = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if uint32(AW) < uint32(a4) {
		goto aT
	}
	bO = bm
	goto t
iw:
	AT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(a4) < uint32(AT) {
		goto aU
	}
	AU = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if uint32(AU) < uint32(a4) {
		goto aU
	}
	bO = bm
	goto t
is:
	if 255 < uint32(a4) {
		goto aV
	}
	AS = *(*int32)(unsafe.Add(a, uint32(bN+int32(uint32(a4)>>5)<<2)))
	if AS&p8 == 0 {
		goto aV
	}
	bO = bm
	goto t
ir:
	AQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	AR = Fn8308(m, AQ, a4)
	a = m.M
	if AR == 0 {
		goto iz
	}
	bO = bm
	goto t
iu:
	AP = *(*int32)(unsafe.Add(a, uint32(bN)))
	if a4 == AP {
		bO = bm
		goto t
	}
	az = az + 8
	goto s
iz:
	az = az + 8
	goto s
aV:
	az = az + 36
	goto s
aU:
	az = az + 12
	goto s
aT:
	p9 = Fn3281(m, a4)
	a = m.M
	AX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(p9) < uint32(AX) {
		goto iA
	}
	AY = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if !(uint32(AY) < uint32(p9)) {
		bO = bm
		goto t
	}
iA:
	az = az + 12
	goto s
aS:
	az = az + AZ<<5 + 264
	goto s
gQ:
	qd = *(*int32)(unsafe.Add(a, uint32(u)))
	qe = di + 36
	if qe <= qc {
		ho = qd
		goto aW
	}
	A3 = base.I32_div_s(qe, int32(4))
	qf = di + A3 + 1060
	hn = Fn2581(m, qd, qf)
	a = m.M
	if hn != 0 {
		goto iB
	}
	qg = b + 104
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	if qh == 0 {
		goto iC
	}
	Fn2582(m, qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qg))) = 0
iC:
	*(*int64)(unsafe.Add(a, uint32(b+108))) = 0
	goto I
aW:
	if ah == -1 {
		goto iD
	}
	qi = ho + ah
iE:
	qj = ho
	qk = qi
	goto gR
iB:
	*(*int32)(unsafe.Add(a, uint32(x))) = qf
	*(*int32)(unsafe.Add(a, uint32(u))) = hn
	ho = hn
	goto aW
iD:
	qi = H
	goto iE
a9:
	*(*int32)(unsafe.Add(a, uint32(hy))) = qx
	qA = qw
	qB = 0
	goto bb
ab:
	qH = *(*int32)(unsafe.Add(a, uint32(b)))
	if qH == qF {
		hI = ez
		hJ = cy
		eE = bP
		ds = b6
		hK = eA
		hL = eB
		hM = eC
		goto K
	}
	hA = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = hA
	Bi = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = Bi
	qI = *(*int32)(unsafe.Add(a, uint32(x)))
	qJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if hA < 0 {
		qV = qI
		dr = qJ
		hE = bP
		qW = qH
		goto iF
	}
	dq = hA<<2 + 4
	if uint32(qI-qJ) < uint32(dq) {
		goto iG
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(u)))
	qS = Bj
	qT = bP
iH:
	if dq == 0 {
		goto iI
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(i)))
	Bp = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, qS+Bo, Bp, dq)
iI:
	Bq = *(*int32)(unsafe.Add(a, uint32(i)))
	qU = Bq + dq
	*(*int32)(unsafe.Add(a, uint32(i))) = qU
	Br = *(*int32)(unsafe.Add(a, uint32(x)))
	Bs = *(*int32)(unsafe.Add(a, uint32(b)))
	qV = Br
	dr = qU
	hE = qT
	qW = Bs
iF:
	*(*int32)(unsafe.Add(a, uint32(hE+20))) = qW
	*(*int32)(unsafe.Add(a, uint32(hE+16))) = b6
	if 35 < uint32(qV-dr) {
		q3 = dr
		goto iJ
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(b+108)))
	Bu = *(*int32)(unsafe.Add(a, uint32(b+112)))
	hF = Bu + 36
	if hF <= Bt {
		hH = 0
		goto iK
	}
	hG = b + 104
	Bv = *(*int32)(unsafe.Add(a, uint32(hG)))
	Bw = base.I32_div_s(hF, int32(4))
	qX = hF + Bw + 1024
	qY = Fn2581(m, Bv, qX)
	a = m.M
	if qY != 0 {
		goto iL
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if qZ == 0 {
		goto iM
	}
	Fn2582(m, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
iM:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = q0
	q1 = q0
	q2 = -9
iN:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = q1
	hH = q2
iK:
	if hH < 0 {
		ai = hH
		goto c
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(i)))
	q3 = Bx
iJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = q3 + 36
	By = *(*int32)(unsafe.Add(a, uint32(u)))
	eD = By + dr
	*(*int32)(unsafe.Add(a, uint32(eD+32))) = cy
	*(*int64)(unsafe.Add(a, uint32(eD+24))) = 64424509440
	q4 = b6 + 12
	*(*int32)(unsafe.Add(a, uint32(eD+16))) = q4
	aA = b
	au = q4
	aE = ez
	aB = t
	aF = i
	aG = dr
	aH = eD
	aI = x
	aJ = u
	aK = z
	aL = A
	aM = C
	aN = w
	aO = D
	aP = B
	aQ = b6
	aR = eA
	aS = eB
	aT = eC
	goto f
iG:
	Bk = *(*int32)(unsafe.Add(a, uint32(b+108)))
	Bl = *(*int32)(unsafe.Add(a, uint32(b+112)))
	hB = Bl + dq
	if hB <= Bk {
		hD = 0
		goto iO
	}
	hC = b + 104
	Bm = *(*int32)(unsafe.Add(a, uint32(hC)))
	Bn = base.I32_div_s(hB, int32(4))
	qK = hB + Bn + 1024
	qL = Fn2581(m, Bm, qK)
	a = m.M
	if qL != 0 {
		goto iP
	}
	qM = *(*int32)(unsafe.Add(a, uint32(hC)))
	if qM == 0 {
		goto iQ
	}
	Fn2582(m, qM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
iQ:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = qN
	qO = qN
	qP = -9
iR:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = qO
	hD = qP
iO:
	if hD < 0 {
		ai = hD
		goto c
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cy == -1 {
		goto iS
	}
	qR = qQ + cy
iT:
	qS = qQ
	qT = qR
	goto iH
iP:
	*(*int32)(unsafe.Add(a, uint32(hC))) = qL
	qO = qK
	qP = 0
	goto iR
iS:
	qR = bP
	goto iT
iL:
	*(*int32)(unsafe.Add(a, uint32(hG))) = qY
	q1 = qX
	q2 = 0
	goto iN
a4:
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	goto a5
a2:
	BH = *(*int32)(unsafe.Add(a, uint32(b+108)))
	BI = *(*int32)(unsafe.Add(a, uint32(b+112)))
	hW = BI + 36
	if hW <= BH {
		hY = 0
		goto iU
	}
	hX = b + 104
	BJ = *(*int32)(unsafe.Add(a, uint32(hX)))
	BK = base.I32_div_s(hW, int32(4))
	q7 = hW + BK + 1024
	q8 = Fn2581(m, BJ, q7)
	a = m.M
	if q8 != 0 {
		goto iV
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if q9 == 0 {
		goto iW
	}
	Fn2582(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 0
iW:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ra
	rb = ra
	rc = -9
iX:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = rb
	hY = rc
iU:
	if hY < 0 {
		ai = hY
		goto c
	}
	rd = *(*int32)(unsafe.Add(a, uint32(u)))
	if dv == -1 {
		goto iY
	}
	re = rd + dv
iZ:
	rf = rd
	rg = re
	goto a3
iV:
	*(*int32)(unsafe.Add(a, uint32(hX))) = q8
	rb = q7
	rc = 0
	goto iX
iY:
	re = cz
	goto iZ
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, C, c, ar, o, as, D, p, f, E, F, e, h, i, at, au int32
	var av, aw, ax, ay, az, aA, aB, G, aC, aD, aE, H, aF, aG, I, j int32
	var J, K, q, aH, L, aI, r, N, O, aJ, P, Q, aK, s, t, aL int32
	var aM, R, S, T, aN, aO, U, V, z, u, k, W, X, Y, Z, v int32
	var aP, aa, aQ, w, ab, ac, aR, ad, ae, aS, x, y, aT, aU, af, ag int32
	var ah, aV, aW, ai, aj, A, n, l, ak, al, am, an, ao, B, aX, ap int32
	var aq, d, g, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 < C-b {
		goto j
	}
	c = C
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ar + -2 {
	case 0:
		goto l
	case 1:
		g = c
		goto b
	default:
	case 11:
		goto m
	case 14:
		goto n
	case 18:
		goto o
	case 30:
		goto p
	case 31:
		goto q
	case 34:
		goto r
	case 35:
		goto s
	case 38:
		goto t
	case 39:
		goto u
	}
v:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= uint32(an) {
		ap = an
		goto w
	}
	ao = 0
	B = Fn8289(m, l0, l1, ao)
	a = m.M
	if B < ao {
		aq = B
		goto x
	}
	if B != 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = aX
w:
	aq = ap - b
x:
	return aq
j:
	c = b + l2
	goto k
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	return g - aY
a:
	g = d
	goto b
s:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b
y:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A == l {
		d = n
		goto a
	}
	if uint32(l+-65) < 26 {
		goto z
	}
	ak = l
A:
	if ak == A {
		d = n
		goto a
	}
	if uint32(l+-97) < 26 {
		goto B
	}
	al = l
C:
	if al == A {
		d = n
		goto a
	}
	am = n + 1
	if am == c {
		g = c
		goto b
	}
	n = am
	goto y
u:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = b
D:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 1114111 < uint32(y) {
		af = 0
		goto E
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(y)>>6)&67108862)+uint32(_consts[11]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<8|y&127<<1)+uint32(_consts[12]))))
	af = aU
E:
	ag = af << 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[14]))))
	if aV&64 == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ah&65535<<2)+uint32(_consts[15])))
	ai = aW
G:
	if ai == aS {
		d = x
		goto a
	}
	aj = x + 1
	if aj != c {
		x = aj
		goto D
	}
	g = c
	goto b
q:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = b
H:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ac = ab & 255
	if ab < 0 {
		ad = ac
		goto I
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[10]))))
	ad = aR
I:
	if ad == aQ {
		d = w
		goto a
	}
	ae = w + 1
	if ae != c {
		w = ae
		goto H
	}
	g = c
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if 255 < uint32(Z) {
		g = c
		goto b
	}
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	v = b
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == Z&255 {
		d = v
		goto a
	}
	aa = v + 1
	if aa != c {
		v = aa
		goto J
	}
	g = c
	goto b
r:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = b
K:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z == k {
		goto e
	}
	if uint32(k+-65) < 26 {
		goto L
	}
	W = k
M:
	if W == z {
		goto e
	}
	if uint32(k+-97) < 26 {
		goto N
	}
	X = k
O:
	if X != z {
		d = u
		goto a
	}
e:
	Y = u + 1
	if Y != c {
		u = Y
		goto K
	}
	g = c
	goto b
t:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = b
P:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 1114111 < uint32(t) {
		R = 0
		goto Q
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&67108862)+uint32(_consts[11]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<8|t&127<<1)+uint32(_consts[12]))))
	R = aM
Q:
	S = R << 4
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13])))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))))
	if aN&64 == 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T&65535<<2)+uint32(_consts[15])))
	U = aO
S:
	if U != aK {
		d = s
		goto a
	}
	V = s + 1
	if V != c {
		s = V
		goto P
	}
	g = c
	goto b
p:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = b
T:
	N = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	O = N & 255
	if N < 0 {
		P = O
		goto U
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[10]))))
	P = aJ
U:
	if P != aI {
		d = r
		goto a
	}
	Q = r + 1
	if Q != c {
		r = Q
		goto T
	}
	g = c
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if 255 < uint32(K) {
		d = b
		goto a
	}
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	q = b
V:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH != K&255 {
		d = q
		goto a
	}
	L = q + 1
	if L != c {
		q = L
		goto V
	}
	g = c
	goto b
m:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	p = b
W:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = 1
	F = E << (uint(f) % 32)
	e = l1 + 8
	h = E
c:
	i = e + 4
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	switch at {
	case 0:
		goto X
	default:
		I = 0
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	case 16:
		goto ab
	case 21:
		goto ac
	case 22:
		goto ad
	case 42:
		goto ae
	}
af:
	j = I
d:
	if j == 0 {
		d = p
		goto a
	}
	J = p + 1
	if J != c {
		p = J
		goto W
	}
	g = c
	goto b
l:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	o = b
ag:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as == 10 {
		d = o
		goto a
	}
	D = o + 1
	if D != c {
		o = D
		goto ag
	}
	g = c
	goto b
X:
	I = base.B2i32(h == 0)
	goto af
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 65535 < uint32(f) {
		goto f
	}
	H = 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(f)>>8)+H))))
	aG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aF<<(uint(H)%32)|f&224)>>3)+264)))
	if aG&F == 0 {
		goto f
	}
	j = h
	goto d
ac:
	e = i
	h = h ^ 1
	goto c
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f) < uint32(aA) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(aB) < uint32(f) {
		goto g
	}
	j = h
	goto d
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f) < uint32(ay) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(az) < uint32(f) {
		goto h
	}
	j = h
	goto d
Z:
	if 255 < uint32(f) {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>5)<<2)))
	if ax&F == 0 {
		goto i
	}
	j = h
	goto d
Y:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = Fn8308(m, av, f)
	a = m.M
	if aw == 0 {
		goto ah
	}
	j = h
	goto d
ab:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == au {
		j = h
		goto d
	}
	e = e + 8
	goto c
ah:
	e = e + 8
	goto c
i:
	e = e + 36
	goto c
h:
	e = e + 12
	goto c
g:
	G = Fn3281(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(G) < uint32(aC) {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(aD) < uint32(G)) {
		j = h
		goto d
	}
ai:
	e = e + 12
	goto c
f:
	e = e + aE<<5 + 264
	goto c
R:
	U = T + t
	goto S
L:
	W = k | 32
	goto M
N:
	X = k & 95
	goto O
F:
	ai = ah + y
	goto G
z:
	ak = l | 32
	goto A
B:
	al = l & 95
	goto C
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, P, d, ap, o, f, Q, R, e, g, h, aq, ar, as, at int32
	var au, av, aw, ax, ay, S, az, aA, aB, T, aC, aD, U, i, y, p int32
	var aE, z, V, q, aF, A, aG, r, B, aH, W, C, aI, s, t, aJ int32
	var aK, X, Y, Z, aL, aM, aa, D, E, n, j, ab, ac, F, ad, u int32
	var aN, G, aO, v, H, aP, ae, I, aQ, w, x, aR, aS, af, ag, ah int32
	var aT, aU, ai, J, K, l, k, aj, ak, L, b, aV, al, am, N, aW int32
	var an, ao int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 < (P-c)>>(uint(O)%32) {
		goto i
	}
	d = P
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ap + -2 {
	case 0:
		goto k
	case 1:
		b = d
		goto a
	default:
	case 11:
		goto l
	case 14:
		goto m
	case 18:
		goto n
	case 30:
		goto o
	case 31:
		goto p
	case 34:
		goto q
	case 35:
		goto r
	case 38:
		goto s
	case 39:
		goto t
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) <= uint32(al) {
		an = al
		goto v
	}
	am = 0
	N = Fn8290(m, l0, l1, am)
	a = m.M
	if N < am {
		ao = N
		goto w
	}
	if N != 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = aW
v:
	ao = (an - c) >> 1
w:
	return ao
i:
	d = c + l2<<(uint(O)%32)
	goto j
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	return (b - aV) >> 1
r:
	if uint32(c) < uint32(d) {
		goto x
	}
	b = c
	goto a
t:
	if uint32(c) < uint32(d) {
		goto y
	}
	b = c
	goto a
p:
	if uint32(c) < uint32(d) {
		goto z
	}
	b = c
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(ad) <= 65535 {
		goto A
	}
	b = d
	goto a
q:
	if uint32(c) < uint32(d) {
		goto B
	}
	b = c
	goto a
s:
	if uint32(c) < uint32(d) {
		goto C
	}
	b = c
	goto a
o:
	if uint32(c) < uint32(d) {
		goto D
	}
	b = c
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(V) <= 65535 {
		goto E
	}
	b = c
	goto a
F:
	p = c
G:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aE == 10 {
		b = p
		goto a
	}
	z = p + 2
	if uint32(z) < uint32(d) {
		p = z
		goto G
	}
	b = z
	goto a
l:
	if uint32(c) < uint32(d) {
		goto H
	}
	b = c
	goto a
k:
	if uint32(c) < uint32(d) {
		goto F
	}
	b = c
	goto a
H:
	o = c
I:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	Q = 1
	R = Q << (uint(f) % 32)
	e = l1 + 8
	g = Q
b:
	h = e + 4
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aq {
	case 0:
		goto J
	default:
		U = 0
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 16:
		goto N
	case 21:
		goto O
	case 22:
		goto P
	case 42:
		goto Q
	}
R:
	i = U
c:
	if i == 0 {
		b = o
		goto a
	}
	y = o + 2
	if uint32(y) < uint32(d) {
		o = y
		goto I
	}
	b = y
	goto a
J:
	U = base.B2i32(g == 0)
	goto R
M:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 65535 < uint32(f) {
		goto d
	}
	T = 8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(f)>>8)+T))))
	aD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aC<<(uint(T)%32)|f&224)>>3)+264)))
	if aD&R == 0 {
		goto d
	}
	i = g
	goto c
O:
	e = h
	g = g ^ 1
	goto b
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(ax) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(ay) < uint32(f) {
		goto e
	}
	i = g
	goto c
P:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(av) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(aw) < uint32(f) {
		goto f
	}
	i = g
	goto c
L:
	if 255 < uint32(f) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>5)<<2)))
	if au&R == 0 {
		goto g
	}
	i = g
	goto c
K:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = Fn8308(m, as, f)
	a = m.M
	if at == 0 {
		goto S
	}
	i = g
	goto c
N:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == ar {
		i = g
		goto c
	}
	e = e + 8
	goto b
S:
	e = e + 8
	goto b
g:
	e = e + 36
	goto b
f:
	e = e + 12
	goto b
e:
	S = Fn3281(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) < uint32(az) {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(aA) < uint32(S)) {
		i = g
		goto c
	}
T:
	e = e + 12
	goto b
d:
	e = e + aB<<5 + 264
	goto b
E:
	if !(uint32(c) < uint32(d)) {
		b = c
		goto a
	}
	q = c
U:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aF != V&65535 {
		b = q
		goto a
	}
	A = q + 2
	if uint32(A) < uint32(d) {
		q = A
		goto U
	}
	b = A
	goto a
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = c
V:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 127 < uint32(B) {
		W = B
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))))
	W = aH
W:
	if W != aG {
		b = r
		goto a
	}
	C = r + 2
	if uint32(C) < uint32(d) {
		r = C
		goto V
	}
	b = C
	goto a
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = c
X:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 1114111 < uint32(t) {
		X = 0
		goto Y
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&67108862)+uint32(_consts[11]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<8|t&127<<1)+uint32(_consts[12]))))
	X = aK
Y:
	Y = X << 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[14]))))
	if aL&64 == 0 {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Z&65535<<2)+uint32(_consts[15])))
	aa = aM
aa:
	if aa != aI {
		b = s
		goto a
	}
	D = s + 2
	if uint32(D) < uint32(d) {
		s = D
		goto X
	}
	b = D
	goto a
Z:
	aa = Z + t
	goto aa
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = c
ab:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if E == j {
		goto h
	}
	if 255 < uint32(j) {
		b = n
		goto a
	}
	if uint32(j+-65) < 26 {
		goto ac
	}
	ab = j
ad:
	if ab == E {
		goto h
	}
	if uint32(j+-97) < 26 {
		goto ae
	}
	ac = j
af:
	if ac != E {
		b = n
		goto a
	}
h:
	F = n + 2
	if uint32(F) < uint32(d) {
		n = F
		goto ab
	}
	b = F
	goto a
ac:
	ab = j | 32
	goto ad
ae:
	ac = j & 95
	goto af
A:
	if !(uint32(c) < uint32(d)) {
		b = c
		goto a
	}
	u = c
ag:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aN == ad&65535 {
		b = u
		goto a
	}
	G = u + 2
	if uint32(G) < uint32(d) {
		u = G
		goto ag
	}
	b = G
	goto a
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = c
ah:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 127 < uint32(H) {
		ae = H
		goto ai
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))))
	ae = aP
ai:
	if ae == aO {
		b = v
		goto a
	}
	I = v + 2
	if uint32(I) < uint32(d) {
		v = I
		goto ah
	}
	b = I
	goto a
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = c
aj:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 1114111 < uint32(x) {
		af = 0
		goto ak
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>6)&67108862)+uint32(_consts[11]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<8|x&127<<1)+uint32(_consts[12]))))
	af = aS
ak:
	ag = af << 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[14]))))
	if aT&64 == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ah&65535<<2)+uint32(_consts[15])))
	ai = aU
am:
	if ai == aQ {
		b = w
		goto a
	}
	J = w + 2
	if uint32(J) < uint32(d) {
		w = J
		goto aj
	}
	b = J
	goto a
al:
	ai = ah + x
	goto am
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = c
an:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if K == k {
		b = l
		goto a
	}
	if 255 < uint32(k) {
		goto ao
	}
	if uint32(k+-65) < 26 {
		goto ap
	}
	aj = k
aq:
	if aj == K {
		b = l
		goto a
	}
	if uint32(k+-97) < 26 {
		goto ar
	}
	ak = k
as:
	if ak == K {
		b = l
		goto a
	}
ao:
	L = l + 2
	if uint32(L) < uint32(d) {
		l = L
		goto an
	}
	b = L
	goto a
ap:
	aj = k | 32
	goto aq
ar:
	ak = k & 95
	goto as
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, P, d, an, o, f, Q, R, e, g, h, ao, ap, aq, ar int32
	var as, at, au, av, aw, S, ax, ay, az, T, aA, aB, U, i, y, p int32
	var aC, z, aD, q, aE, A, aF, r, B, aG, V, C, aH, s, t, aI int32
	var aJ, W, X, Y, aK, aL, Z, D, E, n, j, aa, ab, F, aM, u int32
	var aN, G, aO, v, H, aP, ac, I, aQ, w, x, aR, aS, ad, ae, af int32
	var aT, aU, ag, J, K, l, k, ah, ai, L, b, aV, aj, ak, N, aW int32
	var al, am int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 < (P-c)>>(uint(O)%32) {
		goto i
	}
	d = P
j:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch an + -2 {
	case 0:
		goto k
	case 1:
		b = d
		goto a
	default:
	case 11:
		goto l
	case 14:
		goto m
	case 18:
		goto n
	case 30:
		goto o
	case 31:
		goto p
	case 34:
		goto q
	case 35:
		goto r
	case 38:
		goto s
	case 39:
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) <= uint32(aj) {
		al = aj
		goto v
	}
	ak = 0
	N = Fn8291(m, l0, l1, ak)
	a = m.M
	if N < ak {
		am = N
		goto w
	}
	if N != 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = aW
v:
	am = (al - c) >> 2
w:
	return am
i:
	d = c + l2<<(uint(O)%32)
	goto j
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	return (b - aV) >> 2
r:
	if uint32(c) < uint32(d) {
		goto x
	}
	b = c
	goto a
t:
	if uint32(c) < uint32(d) {
		goto y
	}
	b = c
	goto a
p:
	if uint32(c) < uint32(d) {
		goto z
	}
	b = c
	goto a
n:
	if uint32(c) < uint32(d) {
		goto A
	}
	b = c
	goto a
q:
	if uint32(c) < uint32(d) {
		goto B
	}
	b = c
	goto a
s:
	if uint32(c) < uint32(d) {
		goto C
	}
	b = c
	goto a
o:
	if uint32(c) < uint32(d) {
		goto D
	}
	b = c
	goto a
m:
	if uint32(c) < uint32(d) {
		goto E
	}
	b = c
	goto a
F:
	p = c
G:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if aC == 10 {
		b = p
		goto a
	}
	z = p + 4
	if uint32(z) < uint32(d) {
		p = z
		goto G
	}
	b = z
	goto a
l:
	if uint32(c) < uint32(d) {
		goto H
	}
	b = c
	goto a
k:
	if uint32(c) < uint32(d) {
		goto F
	}
	b = c
	goto a
H:
	o = c
I:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = 1
	R = Q << (uint(f) % 32)
	e = l1 + 8
	g = Q
b:
	h = e + 4
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ao {
	case 0:
		goto J
	default:
		U = 0
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 16:
		goto N
	case 21:
		goto O
	case 22:
		goto P
	case 42:
		goto Q
	}
R:
	i = U
c:
	if i == 0 {
		b = o
		goto a
	}
	y = o + 4
	if uint32(y) < uint32(d) {
		o = y
		goto I
	}
	b = y
	goto a
J:
	U = base.B2i32(g == 0)
	goto R
M:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 65535 < uint32(f) {
		goto d
	}
	T = 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(f)>>8)+T))))
	aB = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aA<<(uint(T)%32)|f&224)>>3)+264)))
	if aB&R == 0 {
		goto d
	}
	i = g
	goto c
O:
	e = h
	g = g ^ 1
	goto b
Q:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(av) {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(aw) < uint32(f) {
		goto e
	}
	i = g
	goto c
P:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(at) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(au) < uint32(f) {
		goto f
	}
	i = g
	goto c
L:
	if 255 < uint32(f) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>5)<<2)))
	if as&R == 0 {
		goto g
	}
	i = g
	goto c
K:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = Fn8308(m, aq, f)
	a = m.M
	if ar == 0 {
		goto S
	}
	i = g
	goto c
N:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == ap {
		i = g
		goto c
	}
	e = e + 8
	goto b
S:
	e = e + 8
	goto b
g:
	e = e + 36
	goto b
f:
	e = e + 12
	goto b
e:
	S = Fn3281(m, f)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) < uint32(ax) {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(ay) < uint32(S)) {
		i = g
		goto c
	}
T:
	e = e + 12
	goto b
d:
	e = e + az<<5 + 264
	goto b
E:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = c
U:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if aE != aD {
		b = q
		goto a
	}
	A = q + 4
	if uint32(A) < uint32(d) {
		q = A
		goto U
	}
	b = A
	goto a
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = c
V:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 127 < uint32(B) {
		V = B
		goto W
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))))
	V = aG
W:
	if V != aF {
		b = r
		goto a
	}
	C = r + 4
	if uint32(C) < uint32(d) {
		r = C
		goto V
	}
	b = C
	goto a
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = c
X:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1114111 < uint32(t) {
		W = 0
		goto Y
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&67108862)+uint32(_consts[11]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<8|t&127<<1)+uint32(_consts[12]))))
	W = aJ
Y:
	X = W << 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[14]))))
	if aK&64 == 0 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y&65535<<2)+uint32(_consts[15])))
	Z = aL
aa:
	if Z != aH {
		b = s
		goto a
	}
	D = s + 4
	if uint32(D) < uint32(d) {
		s = D
		goto X
	}
	b = D
	goto a
Z:
	Z = Y + t
	goto aa
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = c
ab:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if j == E {
		goto h
	}
	if 255 < uint32(j) {
		b = n
		goto a
	}
	if uint32(j+-65) < 26 {
		goto ac
	}
	aa = j
ad:
	if aa == E {
		goto h
	}
	if uint32(j+-97) < 26 {
		goto ae
	}
	ab = j
af:
	if ab != E {
		b = n
		goto a
	}
h:
	F = n + 4
	if uint32(F) < uint32(d) {
		n = F
		goto ab
	}
	b = F
	goto a
ac:
	aa = j | 32
	goto ad
ae:
	ab = j & 95
	goto af
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = c
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if aN == aM {
		b = u
		goto a
	}
	G = u + 4
	if uint32(G) < uint32(d) {
		u = G
		goto ag
	}
	b = G
	goto a
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = c
ah:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 127 < uint32(H) {
		ac = H
		goto ai
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))))
	ac = aP
ai:
	if ac == aO {
		b = v
		goto a
	}
	I = v + 4
	if uint32(I) < uint32(d) {
		v = I
		goto ah
	}
	b = I
	goto a
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = c
aj:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1114111 < uint32(x) {
		ad = 0
		goto ak
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>6)&67108862)+uint32(_consts[11]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<8|x&127<<1)+uint32(_consts[12]))))
	ad = aS
ak:
	ae = ad << 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[14]))))
	if aT&64 == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(af&65535<<2)+uint32(_consts[15])))
	ag = aU
am:
	if ag == aQ {
		b = w
		goto a
	}
	J = w + 4
	if uint32(J) < uint32(d) {
		w = J
		goto aj
	}
	b = J
	goto a
al:
	ag = af + x
	goto am
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = c
an:
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	if k == K {
		b = l
		goto a
	}
	if 255 < uint32(k) {
		goto ao
	}
	if uint32(k+-65) < 26 {
		goto ap
	}
	ah = k
aq:
	if ah == K {
		b = l
		goto a
	}
	if uint32(k+-97) < 26 {
		goto ar
	}
	ai = k
as:
	if ai == K {
		b = l
		goto a
	}
ao:
	L = l + 4
	if uint32(L) < uint32(d) {
		l = L
		goto an
	}
	b = L
	goto a
ap:
	ah = k | 32
	goto aq
ar:
	ai = k & 95
	goto as
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var kh, bu, az, ki, dx, dy, dz, kj, b, g, h, Q, W, aA, dA, kk int32
	var bv, c, d, v, ah, k, j, dB, dC, X, o, l, aB, kl, aC, dD int32
	var km, kn, ko, kp, R, bw, kq, w, dE, dF, dG, dH, x, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, bx, kr, ai, Y, dR, dS, ks, by, kt, ku int32
	var bz, kv, bA, kw, dT, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, dU int32
	var dV, kH, kI, kJ, bB, dW, bC, dX, dY, kK, dZ, d0, aD, kL, d1, kM int32
	var d2, kN, kO, kP, kQ, bD, d3, d4, aj, bE, d5, bF, d6, d7, kR, d8 int32
	var kS, kT, d9, kU, kV, kW, kX, kY, kZ, ea, k0, k1, k2, k3, k4, k5 int32
	var eb, k6, ec, ed, k7, k8, k9, bG, ee, ef, I, C, bH, eg, eh, la int32
	var ei, bI, ej, lb, ek, el, em, lc, ld, le, lf, en, aE, lg, lh, li int32
	var lj, lk, ll, bJ, eo, ep, ak, bK, eq, bL, er, bM, es, lm, ln, et int32
	var lo, lp, lq, lr, al, ls, lt, eu, ev, ew, ex, aF, lu, lv, lw, lx int32
	var ly, lz, ey, lA, lB, ez, bN, lC, lD, lE, lF, lG, eA, aG, lH, lI int32
	var lJ, lK, eB, lL, lM, lN, lO, aH, eC, eD, eE, aI, lP, lQ, lR, lS int32
	var lT, lU, eF, lV, lW, eG, bO, lX, lY, lZ, bP, ma, mb, mc, eH, eI int32
	var D, bQ, eJ, bR, bS, eK, bT, eL, eM, eN, bU, bV, eO, md, Z, eP int32
	var me, eQ, eR, eS, mf, mg, bW, bX, eT, eU, aJ, mh, eV, mi, eW, eX int32
	var mj, mk, ml, mm, mn, mo, eY, mp, bY, aK, mq, eZ, mr, e0, ms, e1 int32
	var aL, mt, mu, mv, mw, mx, my, mz, e2, mA, y, aa, e3, e4, mB, e5 int32
	var mC, mD, mE, am, mF, mG, aM, aN, e6, mH, bZ, mI, e7, e8, b0, mJ int32
	var mK, b1, e9, fa, fb, mL, mM, fc, aO, b2, fd, b3, b4, fe, mN, b5 int32
	var ff, fg, mO, mP, mQ, b6, fh, mR, fi, mS, mT, mU, b7, fj, mV, fk int32
	var mW, mX, mY, b8, aP, mZ, fl, m0, m1, m2, m3, m4, m5, m6, aQ, b9 int32
	var fm, fn, an, ca, fo, cb, fp, fq, m7, fr, m8, fs, m9, ft, fu, cc int32
	var na, fv, E, aR, fw, nb, fx, nc, ao, nd, ne, aS, aT, fy, nf, cd int32
	var ng, fz, fA, ce, nh, ni, cf, fB, fC, fD, nj, nk, fE, aU, cg, ch int32
	var ci, fF, nl, cj, fG, fH, nm, nn, no, ck, fI, np, fJ, nq, nr, ns int32
	var cl, fK, nt, fL, nu, nv, nw, cm, aV, nx, ny, nz, nA, nB, nC, nD int32
	var nE, cn, fM, fN, ap, co, fO, cp, fP, fQ, nF, nG, fR, fS, fT, aW int32
	var aq, fU, A, fV, fW, nH, fX, nI, J, fY, fZ, nJ, nK, f0, nL, nM int32
	var f1, f2, f3, f4, f5, f6, nN, f7, cq, nO, nP, f8, nQ, f9, ga, gb int32
	var nR, gc, nS, nT, gd, ge, gf, nU, nV, gg, nW, nX, gh, aX, ab, ar int32
	var gi, gj, gk, cr, gl, gm, aY, nY, as, nZ, n0, n1, n2, n3, n4, n5 int32
	var gn, gp, n6, n7, gq, n8, n9, oa, ob, oc, od, oe, gr, gs, of, og int32
	var oh, cs, gt, ct, gu, gv, oi, cu, oj, ok, gw, aZ, ol, om, on, oo int32
	var gx, op, cv, ac, oq, or, os, gy, ot, ou, ov, ow, ox, oy, oz, gz int32
	var gA, oA, oB, oC, cw, gB, gC, gD, gE, gF, oD, oE, oF, oG, ad, gG int32
	var a0, oH, oI, oJ, oK, cx, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, gH, gI, oZ, o0, o1, cy, gJ, gK, z, gL, gM, o2 int32
	var gN, a1, o3, o4, o5, o6, o7, o8, o9, pa, gO, a2, pb, pc, pd, cz int32
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var gP, pu, gQ, gR, pv, pw, px, cA, cB, gS, cC, ae, py, pz, cD, pA int32
	var pB, pC, gT, pD, pE, pF, pG, pH, pI, pJ, pK, pL, gU, pM, gV, gW int32
	var pN, pO, pP, cE, cF, gX, cG, af, pQ, pR, pS, gY, pT, pU, pV, gZ int32
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, g0, g1, p7, p8, p9 int32
	var cH, g2, g3, g4, g5, qa, qb, qc, qd, qe, qf, g6, qg, qh, qi, qj int32
	var qk, ql, g7, qm, g8, g9, qn, qo, qp, cI, ha, hb, K, F, cJ, hc int32
	var hd, qq, he, cK, hf, qr, hg, hh, qs, qt, hi, qu, qv, qw, hj, qx int32
	var qy, qz, qA, qB, qC, hk, qD, hl, hm, qE, qF, qG, cL, hn, cM, ho int32
	var a3, qH, qI, qJ, qK, qL, qM, qN, cN, cO, hp, hq, at, cP, hr, cQ int32
	var hs, ht, hu, qO, hv, a4, qP, hw, qQ, qR, qS, qT, qU, cR, cS, hx int32
	var hy, au, cT, hz, cU, hA, hB, hC, hD, hE, hF, qV, qW, hG, hH, hI int32
	var hJ, qX, qY, qZ, q0, q1, a5, q2, hK, q3, hL, q4, q5, q6, q7, a6 int32
	var q8, q9, ra, hM, rb, rc, a7, rd, hN, cV, hO, hP, re, cW, rf, hQ int32
	var hR, cX, cY, rg, rh, a8, ri, t, rj, hS, hT, cZ, rk, a9, c0, c1 int32
	var c2, hU, rl, hV, c3, hW, rm, S, ba, hX, hY, rn, ro, bb, hZ, h0 int32
	var h1, G, h2, bc, rp, h3, rq, c4, rr, h4, h5, rs, h6, rt, ru, rv int32
	var rw, h7, rx, ry, rz, rA, rB, rC, h8, h9, ia, rD, rE, rF, rG, rH int32
	var ib, rI, rJ, bd, rK, ic, rL, id, rM, ie, rN, rO, rP, rQ, rR, rS int32
	var ig, rT, ih, ii, rU, rV, rW, c5, c6, ij, ik, c7, il, n, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, im, r5, in, r6, r7, r8, av, io, be, r9 int32
	var sa, sb, sc, sd, se, ip, sf, sg, sh, si, sj, sk, sl, c8, sm, sn int32
	var so, sp, sq, iq, ir, is, u, sr, it, iu, c9, ss, bf, da, db, dc int32
	var iv, st, iw, dd, ix, su, T, bg, iy, iz, sv, sw, bh, iA, iB, iC int32
	var L, iD, sx, iE, iF, iG, iH, sy, iI, sz, iJ, iK, iL, sA, bi, sB int32
	var iM, sC, de, sD, sE, sF, iN, iO, df, bj, iP, iQ, iR, sG, U, sH int32
	var dg, aw, B, ag, iS, iT, sI, ax, iU, dh, sJ, iV, iW, sK, di, dj int32
	var iX, dk, iY, iZ, i0, i1, i2, i3, sL, dl, dm, i4, bk, sM, sN, sO int32
	var sP, sQ, sR, i5, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3 int32
	var s4, i6, bl, s5, i7, s6, s7, s8, s9, i8, ta, i9, tb, dn, tc, ja int32
	var jb, td, q, V, jc, jd, te, je, jf, jg, do, dp, jh, dq, ji, jj int32
	var jk, tf, tg, th, jl, jm, jn, jo, jp, ti, tj, bm, tk, tl, tm, tn int32
	var to, tp, tq, tr, ts, r, N, jq, jr, tt, tu, js, tv, tw, tx, jt int32
	var ju, jv, jw, jx, jy, ty, tz, jz, tA, tB, tC, s, O, jA, jB, tD int32
	var tE, jC, tF, tG, tH, jD, jE, jF, jG, jH, jI, tI, tJ, jJ, tK, tL int32
	var jK, tM, tN, jL, bn, jM, bo, tO, tP, tQ, tR, tS, tT, ay, tU, tV int32
	var tW, jN, tX, tY, tZ, t0, t1, t2, jO, t3, jP, jQ, t4, t5, t6, dr int32
	var jR, jS, P, H, ds, jT, jU, t7, jV, dt, jW, t8, jX, jY, t9, ua int32
	var ub, uc, p, jZ, j0, ud, ue, j1, j2, j3, j4, uf, ug, uh, ui, uj int32
	var bp, uk, j5, ul, j6, um, un, uo, up, bq, uq, ur, us, i, ut, uu int32
	var j7, uv, uw, du, ux, uy, uz, uA, br, bs, e, f int32
	var j8, j9, ka, dv, kb, uB, dw, bt, kc, kd, ke int64
	var kf, uC, kg float32
	_, _, _, _, _ = kv, nO, tj, tz, tJ
	kh = m.G0
	bu = kh - 112
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+100)) = l5
	az = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	ki = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ki {
		goto az
	}
	dy = l0 + 312
	dz = l0 + 308
aA:
	kj = *(*int32)(unsafe.Add(a, _consts[19]))
	b = l0
	g = l1
	h = l2
	Q = l3
	W = l4
	aA = l6
	dA = l7
	kk = l8
	bv = l9
	c = bu
	d = az
	v = dy
	ah = dz
	k = l0 + 468
	j = l0 + 456
	dB = l0 + 312
	dC = l0 + 308
	X = az + 132
	o = az + 92
	l = az + 80
	aB = l0 + 276
	kl = kj
aB:
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if W <= 0 {
		goto aC
	}
	R = W
	bw = aC
F:
	kq = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = m.T0[kq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aB, R, h, bw, g)
	a = m.M
	if uint32(w+-1) < 2 {
		goto w
	}
	if w == 57 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dF = 1
	dG = R + 4
	if base.B2i32(uint32(dG) < 5)&int32(base.Ui32(int32(29))>>(uint(dG&255)%32)) != 0 {
		ai = dF
		goto j
	}
	if bv == 2 {
		ai = dF
		goto j
	}
	dH = -1
	x = b
aD:
	dI = dH + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if dJ != 0 {
		dH = dI
		x = dJ
		goto aD
	}
	dK = 0
	dL = base.B2i32(bv == dK) & base.B2i32(b == x)
	if dL != 0 {
		goto aE
	}
	dM = 568
aF:
	j8 = *(*int64)(unsafe.Add(a, uint32(x+dM)))
	dN = dE - h
	j9 = base.I64_extend_i32_s(dN)
	if uint64(j9^-1) < uint64(j8) {
		ai = dK
		goto j
	}
	dO = x + 560
	dP = x + 568
	if dL != 0 {
		goto aG
	}
	dQ = dP
aH:
	*(*int64)(unsafe.Add(a, uint32(dQ))) = j8 + j9
	ka = *(*int64)(unsafe.Add(a, uint32(dP)))
	dv = *(*int64)(unsafe.Add(a, uint32(dO)))
	kb = ka + dv
	if dv == 0 {
		goto aI
	}
	kf = base.F32_div(base.F32_convert_i64_u(kb), base.F32_convert_i64_u(dv))
aJ:
	uB = *(*int64)(unsafe.Add(a, uint32(x+584)))
	if uint64(kb) < uint64(uB) {
		bx = 1
		goto aK
	}
	uC = *(*float32)(unsafe.Add(a, uint32(x+580)))
	bx = base.F32_le(kf, uC)
aK:
	kr = *(*int32)(unsafe.Add(a, uint32(x+576)))
	if uint32(kr) < 2 {
		ai = bx
		goto j
	}
	Fn8972(m, x, 17038680)
	a = m.M
	Fn8973(m, x, dI, h, dE, dN, 5590, bv)
	a = m.M
	ai = bx
j:
	if ai != 0 {
		goto w
	}
	Y = b
aL:
	dR = *(*int32)(unsafe.Add(a, uint32(Y+516)))
	if dR != 0 {
		Y = dR
		goto aL
	}
	dS = 43
	ks = *(*int32)(unsafe.Add(a, uint32(Y+576)))
	if ks == 0 {
		e = c
		f = dS
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(Y+568)))
	bt = *(*int64)(unsafe.Add(a, uint32(Y+560)))
	if bt == 0 {
		goto aM
	}
	kg = base.F32_div(base.F32_convert_i64_u(dw+bt), base.F32_convert_i64_u(bt))
aN:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(c+24))) = base.F64_promote_f32(kg)
	by = 16
	*(*int64)(unsafe.Add(a, uint32(c+by))) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	kt = *(*int32)(unsafe.Add(a, _consts[19]))
	ku = m.G0
	bz = ku - by
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = c
	kv = Fn9572(m, kt, 16832426, c)
	a = m.M
	m.G0 = bz + by
	e = c
	f = dS
a:
	m.G0 = e + 112
	return f
az:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	dy = dx + 4
	dz = dx
	goto aA
k:
	*(*int32)(unsafe.Add(a, uint32(aA))) = br
	e = bs
	f = 0
	goto a
G:
	uz = *(*int32)(unsafe.Add(a, uint32(aB)))
	uA = m.T0[uz].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aB, -4, Q, Q, g)
	a = m.M
	if uA != -1 {
		br = h
		bs = c
		goto k
	}
	e = c
	f = 29
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+348))) = 0
	e = c
	f = 1
	goto a
c:
	ut = *(*int32)(unsafe.Add(a, uint32(b+520)))
	switch ut + -1 {
	case 0:
		goto aO
	case 1:
		e = c
		f = 35
		goto a
	case 2:
		goto aP
	default:
	}
	uw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	du = uw
aQ:
	ux = *(*int32)(unsafe.Add(a, uint32(i)))
	uy = m.T0[ux].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, du, Q, c+100)
	a = m.M
	g = i
	h = du
	W = uy
	goto aB
b:
	jZ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if jZ == 0 {
		i = g
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(g+68))))
	if ud != 0 {
		goto aR
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if g == ue {
		j2 = dC
		j3 = dB
		goto H
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b+320)))
	j2 = j1
	j3 = j1 + 4
H:
	j4 = b + 64
	uf = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = uf
	ug = *(*int32)(unsafe.Add(a, uint32(b+68)))
	uh = *(*int32)(unsafe.Add(a, uint32(g+56)))
	ui = m.T0[uh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, j0, c+104, ug)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(j3))) = uj
	bp = b + 636
	uk = *(*int32)(unsafe.Add(a, uint32(bp)))
	j5 = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = uk + j5
	ul = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)))
	um = *(*int32)(unsafe.Add(a, uint32(c)+104))
	un = *(*int32)(unsafe.Add(a, uint32(b+100)))
	m.T0[un].(func(*base.Module, int32, int32, int32))(m, ul, j6, um-j6)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(j2))) = uo
	up = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = up + -1
	if uint32(j5) < uint32(ui) {
		goto H
	}
	i = g
	goto c
d:
	if p == 0 {
		i = g
		goto c
	}
	goto b
I:
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if tU == 0 {
		p = ay
		goto d
	}
	tV = *(*int32)(unsafe.Add(a, uint32(b+344)))
	if tV == 0 {
		p = ay
		goto d
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	jN = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + jN
	tX = *(*int32)(unsafe.Add(a, uint32(o)))
	if tX != 0 {
		goto J
	}
	tY = Fn8878(m, l)
	a = m.M
	if tY == 0 {
		goto aS
	}
J:
	tZ = *(*int32)(unsafe.Add(a, uint32(d+88)))
	t0 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	t1 = m.T0[t0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, tW-jN, o, tZ)
	a = m.M
	if uint32(t1) < 2 {
		goto aT
	}
	t2 = Fn8878(m, l)
	a = m.M
	if t2 != 0 {
		goto J
	}
aS:
	e = c
	f = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+352))) = 0
	e = c
	f = 1
	goto a
n:
	tT = *(*int32)(unsafe.Add(a, uint32(b+344)))
	*(*int32)(unsafe.Add(a, uint32(tT+16))) = 0
	e = c
	f = 1
	goto a
o:
	tS = *(*int32)(unsafe.Add(a, uint32(b+344)))
	*(*int32)(unsafe.Add(a, uint32(tS+28))) = 0
	e = c
	f = 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+364))) = 0
	e = c
	f = 1
	goto a
K:
	if jL&255 != 0 {
		p = bn
		goto d
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if jM == 0 {
		p = bn
		goto d
	}
	bo = b + 636
	tO = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = tO + 1
	tP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	tQ = m.T0[jM].(func(*base.Module, int32) int32)(m, tP)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = tR + -1
	if tQ != 0 {
		p = bn
		goto d
	}
	e = c
	f = 22
	goto a
L:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	if s8 == 0 {
		goto aU
	}
	e = c
	f = 12
	goto a
x:
	if n != 0 {
		goto L
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	*(*uint8)(unsafe.Add(a, uint32(d+128))) = uint8(s4)
	if w != 60 {
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if i6 == 0 {
		goto b
	}
	bl = b + 636
	s5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	i7 = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = s5 + i7
	s6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[i6].(func(*base.Module, int32, int32, int32))(m, s6, c7, i7)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = s7 + -1
	i = g
	goto c
aV:
	e = c
	f = 5
	goto a
aC:
	if dA == 0 {
		goto aW
	}
	if W != 0 {
		br = h
		bs = c
		goto k
	}
aW:
	dD = 15
	switch W + dD {
	case 0:
		R = dD
		bw = aC
		goto F
	default:
	case 11:
		goto aX
	case 13:
		e = c
		f = 6
		goto a
	case 14:
		goto aV
	case 15:
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Q
	R = 0 - W
	bw = Q
	goto F
aX:
	km = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if g == km {
		goto aZ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b+320)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn+20))))
	if ko == 0 {
		br = h
		bs = c
		goto k
	}
	goto G
aY:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC
	e = c
	f = 4
	goto a
aZ:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b+528))))
	if kp != 0 {
		goto G
	}
	e = c
	f = 3
	goto a
w:
	bA = 1
	switch w + bA {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	case 4:
		goto a4
	case 5:
		goto a5
	case 6:
		goto a6
	case 7:
		goto a7
	case 8:
		goto a8
	case 9:
		goto a9
	case 10:
		goto ba
	case 11:
		goto bb
	case 12:
		goto bc
	case 13:
		goto bd
	case 14:
		ac = bA
		goto y
	case 15:
		goto M
	case 16:
		goto be
	case 17:
		goto bf
	case 18:
		goto bg
	case 19:
		goto bh
	case 20:
		goto bi
	case 21:
		goto bj
	case 22:
		goto bk
	case 23:
		goto bl
	case 24:
		goto bm
	case 25:
		goto bn
	case 26:
		goto bo
	case 27:
		goto bp
	case 28:
		goto bq
	case 29:
		goto br
	case 30:
		goto bs
	case 31:
		goto bt
	case 32, 33:
		goto bu
	case 34:
		goto bv
	case 35:
		goto bw
	case 36, 37:
		goto bx
	case 38, 39:
		goto by
	case 40:
		goto bz
	case 41:
		goto bA
	case 42, 43:
		goto bB
	case 44:
		goto bC
	case 45:
		goto bD
	case 46:
		bi = 0
		goto q
	case 47:
		goto bE
	case 48:
		goto bF
	case 49:
		goto bG
	case 50:
		goto bH
	case 51:
		goto bI
	case 52:
		goto bJ
	case 53:
		goto bK
	case 54:
		c8 = bA
		goto z
	case 55:
		goto bL
	case 56:
		goto bM
	case 57:
		goto bN
	case 58:
		goto bO
	case 59:
		goto bP
	case 60, 61:
		goto bQ
	default:
		goto b
	}
aE:
	dM = 560
	goto aF
aG:
	dQ = dO
	goto aH
aI:
	kf = base.F32_div(base.F32_convert_i64_u(ka+22), float32(22))
	goto aJ
aM:
	kg = base.F32_div(base.F32_convert_i64_u(dw+22), float32(22))
	goto aN
bR:
	*(*int32)(unsafe.Add(a, uint32(b+344))) = 0
	s3 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	*(*int32)(unsafe.Add(a, uint32(d+92))) = s3
	goto b
bz:
	s2 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if s2 == 0 {
		goto b
	}
	i = g
	goto c
bv:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if s0 == 0 {
		goto b
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if s1 == 0 {
		goto b
	}
	i = g
	goto c
bg:
	sZ = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if sZ == 0 {
		goto b
	}
	i = g
	goto c
bc:
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if sX == 0 {
		goto b
	}
	sY = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if sY == 0 {
		goto b
	}
	i = g
	goto c
a4:
	sW = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if sW == 0 {
		goto b
	}
	i = g
	goto c
a1:
	if R != 14 {
		goto b
	}
	i = g
	goto c
bN:
	sU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	sV = Fn8968(m, b, g, h, sU)
	a = m.M
	if sV != 0 {
		i = g
		goto c
	}
	e = c
	f = 1
	goto a
bM:
	sS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	sT = Fn8967(m, b, g, h, sS)
	a = m.M
	if sT != 0 {
		i = g
		goto c
	}
	e = c
	f = 1
	goto a
q:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if sB != 1 {
		goto b
	}
	iM = d + 180
	sC = *(*int32)(unsafe.Add(a, uint32(iM)))
	de = sC + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = de
	sD = *(*int32)(unsafe.Add(a, uint32(d+164)))
	sE = *(*int32)(unsafe.Add(a, uint32(d+184)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE+de<<2)))
	*(*int32)(unsafe.Add(a, uint32(sD+sF*28+4))) = bi
	iN = *(*int32)(unsafe.Add(a, uint32(b+148)))
	iO = base.B2i32(iN == 0)
	if de != 0 {
		p = iO
		goto d
	}
	if iN == 0 {
		goto bS
	}
	df = 1
	bj = *(*int32)(unsafe.Add(a, uint32(b+384)))
	iP = *(*int32)(unsafe.Add(a, uint32(bj+176)))
	if 214748364 < uint32(iP) {
		e = c
		f = df
		goto a
	}
	iQ = iP * 20
	iR = *(*int32)(unsafe.Add(a, uint32(bj+168)))
	if uint32(iR^-1) < uint32(iQ) {
		e = c
		f = df
		goto a
	}
	sG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = m.T0[sG].(func(*base.Module, int32) int32)(m, iR+iQ)
	a = m.M
	if U == 0 {
		e = c
		f = df
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U+12))) = 0
	sH = *(*int32)(unsafe.Add(a, uint32(bj+176)))
	dg = U + sH*20
	if uint32(dg) <= uint32(U) {
		goto bT
	}
	aw = U + 20
	B = U
	ag = dg
bU:
	iS = *(*int32)(unsafe.Add(a, uint32(bj+164)))
	iT = B + 12
	sI = *(*int32)(unsafe.Add(a, uint32(iT)))
	ax = iS + sI*28
	iU = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(B))) = iU
	dh = 4
	sJ = *(*int32)(unsafe.Add(a, uint32(ax+dh)))
	*(*int32)(unsafe.Add(a, uint32(B+dh))) = sJ
	if iU != dh {
		goto bV
	}
	iV = 8
	*(*int32)(unsafe.Add(a, uint32(B+iV))) = ag
	iW = *(*int32)(unsafe.Add(a, uint32(ax+iV)))
	sK = Fn9540(m, iW)
	a = m.M
	di = sK + 1
	if di == 0 {
		goto bW
	}
	base.MemoryCopy(m, ag, iW, di)
bW:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	dl = aw
	dm = ag + di
N:
	i4 = B + 20
	if uint32(i4) < uint32(dg) {
		aw = dl
		B = i4
		ag = dm
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	bk = b + 636
	sM = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = sM + 1
	sN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	sO = *(*int32)(unsafe.Add(a, uint32(b+372)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = *(*int32)(unsafe.Add(a, uint32(b+148)))
	m.T0[sQ].(func(*base.Module, int32, int32, int32))(m, sN, sP, U)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = sR + -1
bS:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(d+168))) = i5
	*(*uint8)(unsafe.Add(a, uint32(d+160))) = uint8(i5)
	p = iO
	goto d
bG:
	bi = 3
	goto q
bE:
	bi = 2
	goto q
bF:
	bi = 1
	goto q
O:
	is = 1
	u = *(*int32)(unsafe.Add(a, uint32(b+384)))
	sr = *(*int32)(unsafe.Add(a, uint32(u+184)))
	if sr != 0 {
		goto bX
	}
	it = -1
	iu = *(*int32)(unsafe.Add(a, uint32(b+508)))
	if 1073741823 < uint32(iu) {
		L = it
		goto h
	}
	c9 = Fn8870(m, b, iu<<2, 8688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+184))) = c9
	if c9 == 0 {
		L = it
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	ss = *(*int32)(unsafe.Add(a, uint32(b+508)))
	*(*int32)(unsafe.Add(a, uint32(u+188))) = ss
bX:
	bf = -1
	da = *(*int32)(unsafe.Add(a, uint32(u+176)))
	if da < 0 {
		L = bf
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(u+164)))
	dc = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if uint32(dc) <= uint32(da) {
		goto bY
	}
	T = da
	bg = db
bZ:
	*(*int32)(unsafe.Add(a, uint32(u+176))) = T + 1
	iy = bg + T*28
	iz = *(*int32)(unsafe.Add(a, uint32(u+180)))
	if iz == 0 {
		goto b0
	}
	sv = *(*int32)(unsafe.Add(a, uint32(u+184)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv+iz<<2+-4)))
	bh = bg + sw*28
	iA = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	if iA == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bg+iA*28+24))) = T
b1:
	iB = bh + 20
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	if iC != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bh+12))) = T
b2:
	*(*int32)(unsafe.Add(a, uint32(iB))) = iC + 1
	*(*int32)(unsafe.Add(a, uint32(bh+16))) = T
b0:
	ke = 0
	*(*int64)(unsafe.Add(a, uint32(iy+20))) = ke
	*(*int64)(unsafe.Add(a, uint32(iy+12))) = ke
	L = T
h:
	if L < 0 {
		e = c
		f = is
		goto a
	}
	iD = d + 164
	sx = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = L * 28
	iF = sx + iE
	iG = 4
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	*(*int32)(unsafe.Add(a, uint32(iF+iG))) = ir
	iH = Fn8958(m, b, g, h, iq)
	a = m.M
	if iH == 0 {
		e = c
		f = is
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, uint32(iD)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(sy+iE+8))) = iI
	sz = Fn9540(m, iI)
	a = m.M
	iJ = sz + 1
	iK = d + 168
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	if uint32(iL^-1) < uint32(iJ) {
		e = c
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL + iJ
	sA = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if sA == 0 {
		goto b
	}
	i = g
	goto c
bJ:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if sp != 1 {
		goto b
	}
	sq = *(*int32)(unsafe.Add(a, uint32(c)+100))
	iq = sq
	ir = 0
	goto O
z:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if sm == 0 {
		goto b
	}
	sn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	so = *(*int32)(unsafe.Add(a, uint32(g+64)))
	iq = sn - so
	ir = c8
	goto O
bL:
	c8 = 3
	goto z
bK:
	c8 = 2
	goto z
bC:
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if sg != 1 {
		goto b
	}
	sh = *(*int32)(unsafe.Add(a, uint32(d+164)))
	si = *(*int32)(unsafe.Add(a, uint32(d+184)))
	sj = *(*int32)(unsafe.Add(a, uint32(d+180)))
	sk = *(*int32)(unsafe.Add(a, uint32(si+sj<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(sh+sk*28))) = 3
	sl = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if sl == 0 {
		goto b
	}
	i = g
	goto c
bB:
	in = 1
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if r6 != in {
		goto b
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if r7 == 0 {
		ip = in
		goto P
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	av = m.T0[r8].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	if av != 0 {
		goto b3
	}
	e = c
	f = 1
	goto a
bA:
	r3 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if r3 == 0 {
		goto b
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	im = Fn8958(m, b, g, h, r4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+372))) = im
	if im != 0 {
		goto b4
	}
	e = c
	f = 1
	goto a
bQ:
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(d+129))) = uint8(ic)
	rL = *(*int32)(unsafe.Add(a, uint32(b+532)))
	if rL != 0 {
		goto b5
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	*(*uint8)(unsafe.Add(a, uint32(d+128))) = uint8(id)
	jL = id
	bn = ic
	goto K
bH:
	rB = *(*int32)(unsafe.Add(a, uint32(b+504)))
	rC = *(*int32)(unsafe.Add(a, uint32(b+280)))
	h8 = rB + rC
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if h9 != 44 {
		goto b6
	}
	e = c
	f = 2
	goto a
bI:
	rv = *(*int32)(unsafe.Add(a, uint32(b+504)))
	rw = *(*int32)(unsafe.Add(a, uint32(b+280)))
	h7 = rv + rw
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if rx != 124 {
		goto b7
	}
	e = c
	f = 2
	goto a
bD:
	rc = *(*int32)(unsafe.Add(a, uint32(b+280)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+508)))
	if uint32(a7) <= uint32(rc) {
		goto b8
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b+504)))
	cY = rd
Q:
	rg = *(*int32)(unsafe.Add(a, uint32(b+280)))
	rh = 0
	*(*uint8)(unsafe.Add(a, uint32(cY+rg))) = uint8(rh)
	a8 = 1
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if ri != a8 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+384)))
	rj = *(*int32)(unsafe.Add(a, uint32(t+184)))
	if rj != 0 {
		goto b9
	}
	hS = -1
	hT = *(*int32)(unsafe.Add(a, uint32(b+508)))
	if 1073741823 < uint32(hT) {
		G = hS
		goto i
	}
	cZ = Fn8870(m, b, hT<<2, 8688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+184))) = cZ
	if cZ == 0 {
		G = hS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	rk = *(*int32)(unsafe.Add(a, uint32(b+508)))
	*(*int32)(unsafe.Add(a, uint32(t+188))) = rk
b9:
	a9 = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(t+176)))
	if c0 < 0 {
		G = a9
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(t+164)))
	c2 = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if uint32(c2) <= uint32(c0) {
		goto ca
	}
	S = c0
	ba = c1
cb:
	*(*int32)(unsafe.Add(a, uint32(t+176))) = S + 1
	hX = ba + S*28
	hY = *(*int32)(unsafe.Add(a, uint32(t+180)))
	if hY == 0 {
		goto cc
	}
	rn = *(*int32)(unsafe.Add(a, uint32(t+184)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn+hY<<2+-4)))
	bb = ba + ro*28
	hZ = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	if hZ == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ba+hZ*28+24))) = S
cd:
	h0 = bb + 20
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if h1 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = S
ce:
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1 + 1
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = S
cc:
	kc = 0
	*(*int64)(unsafe.Add(a, uint32(hX+20))) = kc
	*(*int64)(unsafe.Add(a, uint32(hX+12))) = kc
	G = S
i:
	if G < 0 {
		e = c
		f = a8
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	bc = *(*int32)(unsafe.Add(a, uint32(d+188)))
	if uint32(bc) <= uint32(h2) {
		goto cf
	}
	rp = *(*int32)(unsafe.Add(a, uint32(d+184)))
	h4 = h2
	h5 = rp
cg:
	*(*int32)(unsafe.Add(a, uint32(h5+h4<<2))) = G
	rs = *(*int32)(unsafe.Add(a, uint32(d+164)))
	*(*int32)(unsafe.Add(a, uint32(rs+G*28))) = 6
	h6 = d + 180
	rt = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = rt + 1
	ru = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if ru == 0 {
		goto b
	}
	i = g
	goto c
bP:
	hE = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if hE == 0 {
		goto R
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(g+68))))
	if qV != 0 {
		goto ch
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if g == qW {
		hH = dC
		hI = dB
		goto S
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b+320)))
	hH = hG
	hI = hG + 4
S:
	hJ = b + 64
	qX = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(b+68)))
	qZ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	q0 = m.T0[qZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, hF, c+104, qY)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hI))) = q1
	a5 = b + 636
	q2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = q2 + hK
	q3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hL = *(*int32)(unsafe.Add(a, uint32(hJ)))
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	q5 = *(*int32)(unsafe.Add(a, uint32(b+100)))
	m.T0[q5].(func(*base.Module, int32, int32, int32))(m, q3, hL, q4-hL)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hH))) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = q7 + -1
	if uint32(hK) < uint32(q0) {
		goto S
	}
R:
	hM = Fn8963(m, b, g, c+100, Q, aA, dA)
	a = m.M
	if hM != 0 {
		e = c
		f = hM
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if rb != 0 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+300))) = 4471
	e = c
	f = 0
	goto a
a0:
	if R == 12 {
		goto ci
	}
	hC = 2
cj:
	if R == 28 {
		goto ck
	}
	hD = hC
cl:
	e = c
	f = hD
	goto a
bj:
	hu = 1
	qO = *(*int32)(unsafe.Add(a, uint32(b+368)))
	if qO == 0 {
		cR = hu
		goto T
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if hv == 0 {
		cR = hu
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	a4 = b + 636
	qP = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = qP + 1
	hw = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	qR = *(*int32)(unsafe.Add(a, uint32(b+364)))
	qS = *(*int32)(unsafe.Add(a, uint32(b+388)))
	qT = *(*int32)(unsafe.Add(a, uint32(b+368)))
	m.T0[hv].(func(*base.Module, int32, int32, int32, int32, int32))(m, qQ, qR, qS, hw, qT)
	a = m.M
	qU = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = qU + -1
	cR = hw
T:
	cS = *(*int32)(unsafe.Add(a, uint32(b+456)))
	hx = b + 460
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hy != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = cS
U:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = hB
	*(*int32)(unsafe.Add(a, uint32(b+456))) = hB
	*(*int64)(unsafe.Add(a, uint32(b+464))) = 0
	if cR != 0 {
		goto b
	}
	i = g
	goto c
bi:
	hi = 1
	qu = *(*int32)(unsafe.Add(a, uint32(b+364)))
	if qu == 0 {
		cN = hi
		goto A
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if qv == 0 {
		cN = hi
		goto A
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hj = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + hj
	qx = *(*int32)(unsafe.Add(a, uint32(k)))
	if qx != 0 {
		goto V
	}
	qy = Fn8878(m, j)
	a = m.M
	if qy == 0 {
		goto cn
	}
V:
	qz = *(*int32)(unsafe.Add(a, uint32(b+464)))
	qA = *(*int32)(unsafe.Add(a, uint32(g+56)))
	qB = m.T0[qA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, qw-hj, k, qz)
	a = m.M
	if uint32(qB) < 2 {
		goto co
	}
	qC = Fn8878(m, j)
	a = m.M
	if qC != 0 {
		goto V
	}
cn:
	e = c
	f = 1
	goto a
bk:
	qb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	qc = *(*int32)(unsafe.Add(a, uint32(g+52)))
	qd = m.T0[qc].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, h, qb, ah)
	a = m.M
	if qd != 0 {
		goto cp
	}
	e = c
	f = 32
	goto a
bh:
	*(*int64)(unsafe.Add(a, uint32(b+364))) = 0
	pY = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if pY == 0 {
		goto b
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	p0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if p0 != 0 {
		goto W
	}
	p1 = Fn8878(m, j)
	a = m.M
	if p1 == 0 {
		goto p
	}
W:
	p2 = *(*int32)(unsafe.Add(a, uint32(b+464)))
	p3 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	p4 = m.T0[p3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, pZ, k, p2)
	a = m.M
	if uint32(p4) < 2 {
		goto cq
	}
	p5 = Fn8878(m, j)
	a = m.M
	if p5 != 0 {
		goto W
	}
	goto p
bb:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if pE == 0 {
		goto cr
	}
	pF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	pG = *(*int32)(unsafe.Add(a, uint32(o)))
	if pG != 0 {
		goto X
	}
	pH = Fn8878(m, l)
	a = m.M
	if pH == 0 {
		goto cs
	}
X:
	pI = *(*int32)(unsafe.Add(a, uint32(d+88)))
	pJ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	pK = m.T0[pJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, pF, o, pI)
	a = m.M
	if uint32(pK) < 2 {
		goto ct
	}
	pL = Fn8878(m, l)
	a = m.M
	if pL != 0 {
		goto X
	}
cs:
	e = c
	f = 1
	goto a
ba:
	pj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	pk = *(*int32)(unsafe.Add(a, uint32(g+44)))
	pl = m.T0[pk].(func(*base.Module, int32, int32, int32) int32)(m, g, h, pj)
	a = m.M
	if pl == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b+344))) = 0
	goto b
bf:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if oP == 0 {
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b+344)))
	if oQ == 0 {
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	oS = *(*int32)(unsafe.Add(a, uint32(o)))
	if oS != 0 {
		goto Y
	}
	oT = Fn8878(m, l)
	a = m.M
	if oT == 0 {
		goto o
	}
Y:
	oU = *(*int32)(unsafe.Add(a, uint32(d+88)))
	oV = *(*int32)(unsafe.Add(a, uint32(g+56)))
	oW = m.T0[oV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, oR, o, oU)
	a = m.M
	if uint32(oW) < 2 {
		goto cv
	}
	oX = Fn8878(m, l)
	a = m.M
	if oX != 0 {
		goto Y
	}
	goto o
be:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if oG == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+344)))
	if ad == 0 {
		goto b
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if gG == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	a0 = b + 636
	oH = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = oH + 1
	oI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	oJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(ad+34))))
	cx = 0
	oL = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	oM = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	oN = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	m.T0[gG].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, oI, oJ, oK, cx, cx, oL, oM, oN, cx)
	a = m.M
	oO = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = oO + -1
	i = g
	goto c
y:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if oq == 0 {
		p = ac
		goto d
	}
	or = *(*int32)(unsafe.Add(a, uint32(b+344)))
	if or == 0 {
		p = ac
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+100))
	gy = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + gy
	ot = *(*int32)(unsafe.Add(a, uint32(o)))
	if ot != 0 {
		goto Z
	}
	ou = Fn8878(m, l)
	a = m.M
	if ou == 0 {
		goto n
	}
Z:
	ov = *(*int32)(unsafe.Add(a, uint32(d+88)))
	ow = *(*int32)(unsafe.Add(a, uint32(g+56)))
	ox = m.T0[ow].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, os-gy, o, ov)
	a = m.M
	if uint32(ox) < 2 {
		goto cw
	}
	oy = Fn8878(m, l)
	a = m.M
	if oy != 0 {
		goto Z
	}
	goto n
a6:
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(d+129))) = uint8(gn)
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(b+529))) = uint8(gp)
	n6 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if n6 == gp {
		goto cx
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	gq = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + gq
	n8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if n8 != 0 {
		goto aa
	}
	n9 = Fn8878(m, j)
	a = m.M
	if n9 == 0 {
		goto m
	}
aa:
	oa = *(*int32)(unsafe.Add(a, uint32(b+464)))
	ob = *(*int32)(unsafe.Add(a, uint32(g+56)))
	oc = m.T0[ob].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, n7-gq, k, oa)
	a = m.M
	if uint32(oc) < 2 {
		goto cy
	}
	od = Fn8878(m, j)
	a = m.M
	if od != 0 {
		goto aa
	}
	goto m
bd:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if nF == 0 {
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fR = *(*int32)(unsafe.Add(a, uint32(g+64)))
	fS = h + fR
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fS
	fT = nG - fR
	aW = fS
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b+328)))
	if aq == 0 {
		goto cz
	}
	fU = 12
	A = *(*int32)(unsafe.Add(a, uint32(aq+fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(A+8)))
	fW = *(*int32)(unsafe.Add(a, uint32(A+4)))
	nH = *(*int32)(unsafe.Add(a, uint32(A+fU)))
	fX = fW + nH
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fX
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(A+33))))
	if nI != 0 {
		goto cA
	}
	J = b
cB:
	fY = *(*int32)(unsafe.Add(a, uint32(J+516)))
	if fY != 0 {
		J = fY
		goto cB
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(J+628)))
	if fZ == 0 {
		f8 = aq
		goto cC
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(J+616)))
	nK = *(*int32)(unsafe.Add(a, uint32(J+624)))
	f0 = *(*int32)(unsafe.Add(a, uint32(J+620)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(A+34))))
	nM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c+92))) = 7345
	*(*int32)(unsafe.Add(a, uint32(c+88))) = fV
	*(*int32)(unsafe.Add(a, uint32(c+84))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(c+80))) = nM
	*(*int32)(unsafe.Add(a, uint32(c+68))) = 17038680
	if nL != 0 {
		goto cD
	}
	f1 = 17031053
cE:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = f1
	f2 = f0 + -1
	f3 = base.B2i32(fZ == 1) & base.B2i32(10 < f2)
	if f3 != 0 {
		goto cF
	}
	f4 = 17038680
cG:
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f4
	if f3 != 0 {
		goto cH
	}
	f5 = f2 << 1
cI:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = f5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nK
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	f6 = c + 48
	nN = m.G0
	f7 = 16
	cq = nN - f7
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = f6
	nO = Fn9572(m, kl, 17038006, f6)
	a = m.M
	m.G0 = cq + f7
	nP = *(*int32)(unsafe.Add(a, uint32(b+328)))
	f8 = nP
cC:
	nQ = 0
	*(*uint8)(unsafe.Add(a, uint32(A+32))) = uint8(nQ)
	f9 = 8
	ga = *(*int32)(unsafe.Add(a, uint32(f8+f9)))
	gb = b + 332
	nR = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(aq+f9))) = nR
	*(*int32)(unsafe.Add(a, uint32(b+328))) = ga
	*(*int32)(unsafe.Add(a, uint32(gb))) = aq
	gc = J + 620
	nS = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = nS + -1
	gh = ga
	aX = aW
cJ:
	if gh != 0 {
		aW = aX
		goto r
	}
	if fT != aX {
		aW = aX
		goto r
	}
	ab = 0
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(b+344)))
	if ar == 0 {
		goto cK
	}
	gi = *(*int32)(unsafe.Add(a, uint32(d+116)))
	gj = d + 120
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cr = gi - gk
	if 0 <= cr {
		goto cL
	}
	e = c
	f = 1
	goto a
by:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if m7 == 0 {
		goto b
	}
	fr = b + 380
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	fs = *(*int32)(unsafe.Add(a, uint32(g+64)))
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ft = Fn8961(m, b, g, m8, h+fs, m9-fs, l, 2)
	a = m.M
	if ft != 0 {
		e = c
		f = ft
		goto a
	}
	fu = d + 96
	cc = *(*int32)(unsafe.Add(a, uint32(fu)))
	na = *(*int32)(unsafe.Add(a, uint32(d+92)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = na
	fv = 1
	E = *(*int32)(unsafe.Add(a, uint32(b+372)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+376)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if cc == 0 {
		goto ac
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aR)))
	fx = 0
	nc = Fn8879(m, b, E+24, nb, fx)
	a = m.M
	if nc == fx {
		goto ac
	}
	cg = 1
ad:
	if cg == 0 {
		e = c
		f = fv
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if ch == 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+360)))
	if ci == 0 {
		goto b
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if fF == 40 {
		goto cM
	}
	if fF != 78 {
		cm = ch
		goto ae
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if nl != 79 {
		cm = ch
		goto ae
	}
cM:
	cj = b + 468
	fG = *(*int32)(unsafe.Add(a, uint32(cj)))
	fH = b + 464
	nm = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fG != nm {
		ck = fG
		goto cN
	}
	nn = Fn8878(m, j)
	a = m.M
	if nn == 0 {
		e = c
		f = fv
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(k)))
	ck = no
cN:
	fI = 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck + fI
	np = 41
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(np)
	fJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	nq = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fJ != nq {
		cl = fJ
		goto cO
	}
	nr = Fn8878(m, j)
	a = m.M
	if nr == 0 {
		e = c
		f = fI
		goto a
	}
	ns = *(*int32)(unsafe.Add(a, uint32(k)))
	cl = ns
cO:
	fK = b + 468
	*(*int32)(unsafe.Add(a, uint32(fK))) = cl + 1
	nt = 0
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(nt)
	fL = b + 472
	nu = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(b+360))) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(b+152)))
	cm = nw
ae:
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	aV = b + 636
	nx = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = nx + 1
	ny = *(*int32)(unsafe.Add(a, uint32(b+4)))
	nz = *(*int32)(unsafe.Add(a, uint32(b+372)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(b+376)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(b+360)))
	m.T0[cm].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, ny, nA, nC, nD, cc, base.B2i32(w == 38))
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = nE + -1
	cn = *(*int32)(unsafe.Add(a, uint32(b+456)))
	fM = b + 460
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = cn
af:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = fQ
	*(*int32)(unsafe.Add(a, uint32(b+456))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b+464))) = 0
	i = g
	goto c
bx:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if mA != 0 {
		goto cQ
	}
	aQ = 1
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(b+456)))
	fm = b + 460
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = b9
ag:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = fq
	*(*int32)(unsafe.Add(a, uint32(b+456))) = fq
	*(*int64)(unsafe.Add(a, uint32(b+464))) = 0
	if aQ != 0 {
		goto b
	}
	i = g
	goto c
bu:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if mn == 0 {
		goto b
	}
	mo = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if mo == 0 {
		goto b
	}
	if w == 32 {
		goto cS
	}
	eY = 19543366
cT:
	mp = *(*int32)(unsafe.Add(a, uint32(b+360)))
	if mp != 0 {
		goto cU
	}
	bY = eY
cV:
	aK = Fn9540(m, bY)
	a = m.M
cW:
	mq = *(*int32)(unsafe.Add(a, uint32(b+464)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b+468)))
	if uint32(aK) <= uint32(mq-eZ) {
		goto cX
	}
	mr = Fn8878(m, j)
	a = m.M
	if mr != 0 {
		goto cW
	}
	e = c
	f = 1
	goto a
e:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if ml == 0 {
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if mm == 0 {
		goto b
	}
	i = g
	goto c
bt:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543416
	goto e
bs:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543408
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543399
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543392
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543385
	goto e
bo:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543379
	goto e
bn:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543376
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(b+381))) = uint8(mk)
	goto e
bm:
	*(*int32)(unsafe.Add(a, uint32(b+360))) = 19543370
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(b+380))) = uint8(mj)
	goto e
bl:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eW = Fn8959(m, b, g, h, mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+376))) = eW
	if eW != 0 {
		goto cY
	}
	e = c
	f = 1
	goto a
bw:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eV = Fn8958(m, b, g, h, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+372))) = eV
	if eV != 0 {
		goto e
	}
	e = c
	f = 1
	goto a
a3:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(b+529))))
	if lK == 0 {
		goto f
	}
	eB = d + 129
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	lM = 1
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(lM)
	lN = *(*int32)(unsafe.Add(a, uint32(b+532)))
	if lN == 0 {
		goto f
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b+132)))
	if lO == 0 {
		goto f
	}
	aH = Fn8879(m, b, X, 19543364, 36)
	a = m.M
	if aH != 0 {
		goto cZ
	}
	e = c
	f = 1
	goto a
a9:
	if kk != 0 {
		goto c0
	}
	e = c
	f = 4
	goto a
M:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+100))
	le = *(*int32)(unsafe.Add(a, uint32(g+52)))
	lf = m.T0[le].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, h, ld, ah)
	a = m.M
	if lf != 0 {
		ay = 1
		goto I
	}
	e = c
	f = 32
	goto a
a7:
	kT = 0
	*(*uint8)(unsafe.Add(a, uint32(b+529))) = uint8(kT)
	d9 = Fn8879(m, b, X, 19543364, 36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+344))) = d9
	if d9 != 0 {
		goto c1
	}
	e = c
	f = 1
	goto a
bO:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d8 = Fn8956(m, b, 1, h, kR)
	a = m.M
	if d8 != 0 {
		e = c
		f = d8
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b+164)))
	i = kS
	goto c
a8:
	d0 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if d0 == 0 {
		goto b
	}
	aD = b + 636
	kL = *(*int32)(unsafe.Add(a, uint32(aD)))
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kL + d1
	kM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d2 = b + 348
	kN = *(*int32)(unsafe.Add(a, uint32(d2)))
	kO = *(*int32)(unsafe.Add(a, uint32(b+352)))
	kP = *(*int32)(unsafe.Add(a, uint32(b+356)))
	m.T0[d0].(func(*base.Module, int32, int32, int32, int32, int32))(m, kM, kN, kO, kP, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = kQ + -1
	bD = *(*int32)(unsafe.Add(a, uint32(b+456)))
	d3 = b + 460
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = bD
ah:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = d7
	*(*int32)(unsafe.Add(a, uint32(b+456))) = d7
	*(*int64)(unsafe.Add(a, uint32(b+464))) = 0
	i = g
	goto c
a5:
	ky = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if ky != 0 {
		goto c3
	}
	dZ = 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b+352))) = 0
	if dZ != 0 {
		goto b
	}
	i = g
	goto c
a2:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dT = Fn8956(m, b, 0, h, kw)
	a = m.M
	if dT != 0 {
		e = c
		f = dT
		goto a
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b+164)))
	i = kx
	goto c
c3:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	kA = *(*int32)(unsafe.Add(a, uint32(k)))
	if kA != 0 {
		goto ai
	}
	kB = Fn8878(m, j)
	a = m.M
	if kB == 0 {
		goto l
	}
ai:
	kC = *(*int32)(unsafe.Add(a, uint32(b+464)))
	kD = *(*int32)(unsafe.Add(a, uint32(g+56)))
	kE = m.T0[kD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, kz, k, kC)
	a = m.M
	if uint32(kE) < 2 {
		goto c5
	}
	kF = Fn8878(m, j)
	a = m.M
	if kF != 0 {
		goto ai
	}
	goto l
c5:
	kG = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if kG == 0 {
		goto l
	}
	dU = b + 468
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	kH = *(*int32)(unsafe.Add(a, uint32(b+464)))
	if dV != kH {
		bB = dV
		goto c6
	}
	kI = Fn8878(m, j)
	a = m.M
	if kI == 0 {
		goto l
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = kJ
c6:
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = bB + dW
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(bC)
	dX = b + 472
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = dY
	if dY == bC {
		e = c
		f = dW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+356))) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(b+468)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = kK
	dZ = bC
	goto c4
c2:
	if bD == 0 {
		goto ah
	}
	bE = bD
	bF = d4
	aj = bE
	d5 = bF
c7:
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = d5
	*(*int32)(unsafe.Add(a, uint32(b+460))) = aj
	if d6 != 0 {
		bE = d6
		bF = aj
		aj = bE
		d5 = bF
		goto c7
	}
	goto ah
c1:
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(d+129))) = uint8(kU)
	kV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if kV == 0 {
		goto M
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kX = *(*int32)(unsafe.Add(a, uint32(g+52)))
	kY = m.T0[kX].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, h, kW, ah)
	a = m.M
	if kY == 0 {
		e = c
		f = 32
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ea = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + ea
	k0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if k0 != 0 {
		goto aj
	}
	k1 = Fn8878(m, j)
	a = m.M
	if k1 == 0 {
		goto c8
	}
aj:
	k2 = *(*int32)(unsafe.Add(a, uint32(b+464)))
	k3 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	k4 = m.T0[k3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, kZ-ea, k, k2)
	a = m.M
	if uint32(k4) < 2 {
		goto c9
	}
	k5 = Fn8878(m, j)
	a = m.M
	if k5 != 0 {
		goto aj
	}
c8:
	e = c
	f = 1
	goto a
c9:
	eb = 1
	k6 = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if k6 == 0 {
		e = c
		f = eb
		goto a
	}
	ec = b + 468
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	k7 = *(*int32)(unsafe.Add(a, uint32(b+464)))
	if ed != k7 {
		bG = ed
		goto da
	}
	k8 = Fn8878(m, j)
	a = m.M
	if k8 == 0 {
		e = c
		f = eb
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = k9
da:
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bG + ee
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(ef)
	I = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if I == ef {
		e = c
		f = ee
		goto a
	}
	C = I
	bH = I
db:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	switch eg {
	case 0:
		goto dc
	default:
		ei = eg
	case 10, 13, 32:
		goto dd
	}
de:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ei)
	bI = C + 1
ak:
	C = bI
	bH = bH + 1
	goto db
dc:
	if C == I {
		el = I
		goto df
	}
	ej = C + -1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if lb == 32 {
		goto dg
	}
	ek = C
dh:
	el = ek
df:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(b+356))) = I
	lc = *(*int32)(unsafe.Add(a, uint32(b+468)))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = lc
	ay = em
	goto I
dd:
	if C == I {
		bI = I
		goto ak
	}
	eh = 32
	la = int32(*(*uint8)(unsafe.Add(a, uint32(C+-1))))
	if la != eh {
		ei = eh
		goto de
	}
	bI = C
	goto ak
dg:
	ek = ej
	goto dh
c0:
	en = *(*int32)(unsafe.Add(a, uint32(b+348)))
	if en != 0 {
		goto di
	}
	es = 1
dj:
	lm = *(*int32)(unsafe.Add(a, uint32(b+352)))
	if lm != 0 {
		goto dk
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(b+529))))
	if ln == 0 {
		goto al
	}
dk:
	et = d + 129
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(lp)
	lq = *(*int32)(unsafe.Add(a, uint32(b+532)))
	if lq == 0 {
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b+132)))
	if lr == 0 {
		goto g
	}
	al = Fn8879(m, b, X, 19543364, 36)
	a = m.M
	if al != 0 {
		goto dl
	}
	e = c
	f = 1
	goto a
di:
	aE = b + 636
	lg = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = lg + 1
	lh = *(*int32)(unsafe.Add(a, uint32(b+4)))
	li = *(*int32)(unsafe.Add(a, uint32(b+352)))
	lj = *(*int32)(unsafe.Add(a, uint32(b+356)))
	lk = *(*int32)(unsafe.Add(a, uint32(b+104)))
	m.T0[lk].(func(*base.Module, int32, int32, int32, int32, int32))(m, lh, en, li, lj, 0)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ll + -1
	bJ = *(*int32)(unsafe.Add(a, uint32(b+456)))
	eo = b + 460
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = bJ
am:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = bM
	*(*int32)(unsafe.Add(a, uint32(b+456))) = bM
	*(*int64)(unsafe.Add(a, uint32(b+464))) = 0
	es = bM
	goto dj
dm:
	if bJ == 0 {
		goto am
	}
	bK = bJ
	bL = ep
	ak = bK
	eq = bL
dn:
	er = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	*(*int32)(unsafe.Add(a, uint32(b+460))) = ak
	if er != 0 {
		bK = er
		bL = ak
		ak = bK
		eq = bL
		goto dn
	}
	goto am
al:
	eA = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if eA == 0 {
		p = es
		goto d
	}
	aG = b + 636
	lH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = lH + 1
	lI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[eA].(func(*base.Module, int32))(m, lI)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = lJ + -1
	i = g
	goto c
g:
	lG = 0
	*(*uint8)(unsafe.Add(a, uint32(b+529))) = uint8(lG)
	goto al
dl:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(b+529))))
	if ls != 0 {
		goto do
	}
	lt = *(*int32)(unsafe.Add(a, uint32(al+20)))
	ev = lt
dp:
	ew = d + 131
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(ex)
	aF = b + 636
	lu = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = lu + 1
	lv = *(*int32)(unsafe.Add(a, uint32(b+136)))
	lw = *(*int32)(unsafe.Add(a, uint32(al+16)))
	lx = *(*int32)(unsafe.Add(a, uint32(al+24)))
	ly = *(*int32)(unsafe.Add(a, uint32(b+132)))
	lz = m.T0[ly].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, lv, ex, ev, lw, lx)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey + -1
	if lz != 0 {
		goto dq
	}
	e = c
	f = 21
	goto a
do:
	eu = *(*int32)(unsafe.Add(a, uint32(b+388)))
	*(*int32)(unsafe.Add(a, uint32(al+20))) = eu
	ev = eu
	goto dp
dq:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if lA != 1 {
		goto dr
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	if lB != 0 {
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if ez == 0 {
		goto g
	}
	bN = b + 636
	*(*int32)(unsafe.Add(a, uint32(bN))) = ey
	lC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	lD = m.T0[ez].(func(*base.Module, int32) int32)(m, lC)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = lE + -1
	if lD != 0 {
		goto g
	}
	e = c
	f = 22
	goto a
dr:
	lF = *(*int32)(unsafe.Add(a, uint32(b+352)))
	if lF != 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d+129))) = uint8(lo)
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = 4470
	bP = 0
	ma = *(*int32)(unsafe.Add(a, uint32(b+516)))
	mb = *(*int32)(unsafe.Add(a, uint32(b+164)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(b+524))))
	eH = Fn8976(m, b, base.B2i32(ma != bP), mb, h, Q, aA, base.B2i32(mc == bP), bP)
	a = m.M
	if eH != 0 {
		aJ = eH
		goto C
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b+392)))
	if eI == 0 {
		goto an
	}
	D = eI
ds:
	bQ = D + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = D + 36
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	eK = *(*int32)(unsafe.Add(a, uint32(D+24)))
	bT = eK + 1
	eL = bS + bT
	if eJ == eL {
		goto an
	}
	eM = 1
	eN = D + 8
	bU = *(*int32)(unsafe.Add(a, uint32(eN)))
	if uint32(-2-eK) < uint32(bU) {
		aJ = eM
		goto C
	}
	bV = bU + bT
	eO = D + 40
	md = *(*int32)(unsafe.Add(a, uint32(eO)))
	if uint32(bV) <= uint32(md-bS) {
		bW = eL
		bX = bU
		eT = eJ
		goto dt
	}
	Z = Fn8965(m, b, bS, bV, 3418)
	a = m.M
	if Z == 0 {
		aJ = eM
		goto C
	}
	eP = D + 12
	me = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if me != eQ {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = Z
du:
	eR = D + 16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = Z + (eS - eQ)
dv:
	*(*int32)(unsafe.Add(a, uint32(eO))) = Z + bV
	*(*int32)(unsafe.Add(a, uint32(bR))) = Z
	mf = *(*int32)(unsafe.Add(a, uint32(eN)))
	mg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bW = Z + bT
	bX = mf
	eT = mg
dt:
	if bX == 0 {
		goto dw
	}
	base.MemoryCopy(m, bW, eT, bX)
dw:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bW
	eU = *(*int32)(unsafe.Add(a, uint32(D)))
	if eU != 0 {
		D = eU
		goto ds
	}
an:
	aJ = 0
C:
	e = c
	f = aJ
	goto a
cZ:
	eC = d + 131
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(b+388)))
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = eE
	aI = b + 636
	lP = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = lP + 1
	lQ = *(*int32)(unsafe.Add(a, uint32(b+136)))
	lR = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	lS = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	lT = *(*int32)(unsafe.Add(a, uint32(b+132)))
	lU = m.T0[lT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, lQ, eD, eE, lR, lS)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF + -1
	if lU == 0 {
		e = c
		f = 21
		goto a
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if lV != 1 {
		goto dx
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	if lW != 0 {
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if eG == 0 {
		goto f
	}
	bO = b + 636
	*(*int32)(unsafe.Add(a, uint32(bO))) = eF
	lX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	lY = m.T0[eG].(func(*base.Module, int32) int32)(m, lX)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = lZ + -1
	if lY != 0 {
		goto f
	}
	e = c
	f = 22
	goto a
dx:
	*(*uint8)(unsafe.Add(a, uint32(d+129))) = uint8(lL)
	goto f
cY:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b+360))) = eX
	*(*uint16)(unsafe.Add(a, uint32(b+380))) = uint16(eX)
	goto e
cS:
	eY = 19543425
	goto cT
cU:
	bY = 19543368
	goto cV
cX:
	if aK == 0 {
		goto dy
	}
	base.MemoryCopy(m, eZ, bY, aK)
dy:
	e0 = b + 468
	ms = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = ms + aK
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	aL = 1
	mt = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if mt == 0 {
		e = c
		f = aL
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	if e1 != 0 {
		goto ao
	}
	mv = Fn8878(m, j)
	a = m.M
	if mv == 0 {
		e = c
		f = aL
		goto a
	}
ao:
	mw = *(*int32)(unsafe.Add(a, uint32(b+464)))
	mx = *(*int32)(unsafe.Add(a, uint32(g+56)))
	my = m.T0[mx].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, mu, k, mw)
	a = m.M
	if uint32(my) < 2 {
		goto dz
	}
	mz = Fn8878(m, j)
	a = m.M
	if mz != 0 {
		goto ao
	}
	e = c
	f = aL
	goto a
dz:
	e2 = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if e2 == 0 {
		e = c
		f = aL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+360))) = e2
	i = g
	goto c
cQ:
	y = *(*int32)(unsafe.Add(a, uint32(b+372)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+376)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+380))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+381))))
	if e4 != 0 {
		goto dA
	}
s:
	am = *(*int32)(unsafe.Add(a, uint32(y+12)))
	mF = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if am == mF {
		goto dB
	}
	mG = *(*int32)(unsafe.Add(a, uint32(y+20)))
	e7 = am
	e8 = mG
dC:
	b0 = e8 + e7*12
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = 0
	*(*uint8)(unsafe.Add(a, uint32(b0+4))) = uint8(e3)
	if e3 != 0 {
		goto dD
	}
	mJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+8))) = uint8(mJ)
dD:
	mK = *(*int32)(unsafe.Add(a, uint32(aa)))
	b1 = Fn8879(m, b, y+24, mK, 12)
	a = m.M
	if b1 != 0 {
		goto dE
	}
	b2 = 0
ap:
	if b2 == 0 {
		e = c
		f = 1
		goto a
	}
	fd = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if b3 == 0 {
		aQ = fd
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+360)))
	if b4 == 0 {
		aQ = fd
		goto B
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fe == 40 {
		goto dF
	}
	if fe != 78 {
		b8 = b3
		goto D
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(b4+1))))
	if mN != 79 {
		b8 = b3
		goto D
	}
dF:
	b5 = b + 468
	ff = *(*int32)(unsafe.Add(a, uint32(b5)))
	fg = b + 464
	mO = *(*int32)(unsafe.Add(a, uint32(fg)))
	if ff != mO {
		b6 = ff
		goto aq
	}
	mP = Fn8878(m, j)
	a = m.M
	if mP != 0 {
		goto dG
	}
	e = c
	f = 1
	goto a
dA:
	mB = *(*int32)(unsafe.Add(a, uint32(aa)))
	e5 = 0
	mC = Fn8879(m, b, y+24, mB, e5)
	a = m.M
	if mC != e5 {
		b2 = 1
		goto ap
	}
	if e4 == 0 {
		goto s
	}
	mD = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if mD != 0 {
		goto s
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aa+9))))
	if mE != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aa
	goto s
t:
	b2 = aO
	goto ap
dB:
	aM = 0
	if am < aM {
		aO = aM
		goto t
	}
	if am != 0 {
		goto dH
	}
	aN = 8
dI:
	if 357913941 < uint32(aN) {
		aO = aM
		goto t
	}
	e6 = y + 20
	mH = *(*int32)(unsafe.Add(a, uint32(e6)))
	bZ = Fn8965(m, b, mH, aN*12, 7556)
	a = m.M
	if bZ == 0 {
		aO = aM
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = bZ
	*(*int32)(unsafe.Add(a, uint32(y+16))) = aN
	mI = *(*int32)(unsafe.Add(a, uint32(y+12)))
	e7 = mI
	e8 = bZ
	goto dC
dH:
	aN = am << 1
	goto dI
dE:
	e9 = y + 12
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = b1 + 8
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if mL != 0 {
		goto dJ
	}
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(mM)
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = fa
dJ:
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa + fc
	aO = fc
	goto t
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	aP = b + 636
	mZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = mZ + 1
	fl = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m1 = *(*int32)(unsafe.Add(a, uint32(b+372)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(b+376)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(b+360)))
	m.T0[b8].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, m0, m2, m4, m5, fl, base.B2i32(w == 36))
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = m6 + -1
	aQ = fl
	goto B
aq:
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + fh
	mR = 41
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(mR)
	fi = *(*int32)(unsafe.Add(a, uint32(b5)))
	mS = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fi != mS {
		b7 = fi
		goto dK
	}
	mT = Fn8878(m, j)
	a = m.M
	if mT == 0 {
		e = c
		f = fh
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(k)))
	b7 = mU
dK:
	fj = b + 468
	*(*int32)(unsafe.Add(a, uint32(fj))) = b7 + 1
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(mV)
	fk = b + 472
	mW = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(b+360))) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(b+152)))
	b8 = mY
	goto D
dG:
	mQ = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = mQ
	goto aq
cR:
	if b9 == 0 {
		goto ag
	}
	ca = b9
	cb = fn
	an = ca
	fo = cb
dL:
	fp = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = fo
	*(*int32)(unsafe.Add(a, uint32(b+460))) = an
	if fp != 0 {
		ca = fp
		cb = an
		an = ca
		fo = cb
		goto dL
	}
	goto ag
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(E+12)))
	nd = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if ao == nd {
		goto dM
	}
	ne = *(*int32)(unsafe.Add(a, uint32(E+20)))
	fz = ao
	fA = ne
dN:
	ce = fA + fz*12
	*(*int32)(unsafe.Add(a, uint32(ce))) = aR
	*(*int32)(unsafe.Add(a, uint32(ce+8))) = cc
	*(*uint8)(unsafe.Add(a, uint32(ce+4))) = uint8(fw)
	if fw != 0 {
		goto dO
	}
	nh = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+8))) = uint8(nh)
dO:
	ni = *(*int32)(unsafe.Add(a, uint32(aR)))
	cf = Fn8879(m, b, E+24, ni, 12)
	a = m.M
	if cf != 0 {
		goto dP
	}
	cg = 0
	goto ad
u:
	cg = aU
	goto ad
dM:
	aS = 0
	if ao < aS {
		aU = aS
		goto u
	}
	if ao != 0 {
		goto dQ
	}
	aT = 8
dR:
	if 357913941 < uint32(aT) {
		aU = aS
		goto u
	}
	fy = E + 20
	nf = *(*int32)(unsafe.Add(a, uint32(fy)))
	cd = Fn8965(m, b, nf, aT*12, 7556)
	a = m.M
	if cd == 0 {
		aU = aS
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = cd
	*(*int32)(unsafe.Add(a, uint32(E+16))) = aT
	ng = *(*int32)(unsafe.Add(a, uint32(E+12)))
	fz = ng
	fA = cd
	goto dN
dQ:
	aT = ao << 1
	goto dR
dP:
	fB = E + 12
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = cf + 8
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if nj != 0 {
		goto dS
	}
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(nk)
	*(*int32)(unsafe.Add(a, uint32(cf+4))) = fC
dS:
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC + fE
	aU = fE
	goto u
cP:
	if cn == 0 {
		goto af
	}
	co = cn
	cp = fN
	ap = co
	fO = cp
dT:
	fP = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO
	*(*int32)(unsafe.Add(a, uint32(b+460))) = ap
	if fP != 0 {
		co = fP
		cp = ap
		ap = co
		fO = cp
		goto dT
	}
	goto af
cz:
	gg = Fn8962(m, b, g, aW, fT, 2, c+108)
	a = m.M
	if gg != 0 {
		ab = gg
		goto ab
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b+328)))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gh = nW
	aX = nX
	goto cJ
cA:
	nT = *(*int32)(unsafe.Add(a, uint32(b+244)))
	gd = fW + fV
	ge = Fn8962(m, b, nT, fX, gd, 1, c+104)
	a = m.M
	if ge != 0 {
		ab = ge
		goto ab
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if gd == gf {
		goto dU
	}
	nU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = gf - nU
	goto r
cD:
	f1 = 17031056
	goto cE
cF:
	f4 = 17031706
	goto cG
cH:
	f5 = 16
	goto cI
dU:
	nV = 0
	*(*uint8)(unsafe.Add(a, uint32(A+33))) = uint8(nV)
	goto r
ar:
	if ab == 0 {
		p = 1
		goto d
	}
	e = c
	f = ab
	goto a
cK:
	n5 = *(*int32)(unsafe.Add(a, uint32(d+120)))
	*(*int32)(unsafe.Add(a, uint32(d+116))) = n5
	goto ar
cL:
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = cr
	gl = ar + 4
	*(*int32)(unsafe.Add(a, uint32(gl))) = gk
	*(*int32)(unsafe.Add(a, uint32(gj))) = gi
	gm = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if gm == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	aY = b + 636
	nY = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = nY + 1
	as = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+34))))
	n2 = *(*int32)(unsafe.Add(a, uint32(gl)))
	n3 = *(*int32)(unsafe.Add(a, uint32(b+388)))
	m.T0[gm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, nZ, n0, n1, n2, cr, n3, as, as, as)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = n4 + -1
	if ab == as {
		p = as
		goto d
	}
	e = c
	f = ab
	goto a
as:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	if oj != 0 {
		goto v
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b+532)))
	if ok != 0 {
		goto v
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if gw == 0 {
		goto v
	}
	aZ = b + 636
	ol = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ol + 1
	om = *(*int32)(unsafe.Add(a, uint32(b+4)))
	on = m.T0[gw].(func(*base.Module, int32) int32)(m, om)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = oo + -1
	if on != 0 {
		goto v
	}
	e = c
	f = 22
	goto a
cx:
	*(*int32)(unsafe.Add(a, uint32(b+352))) = 19543364
	cu = gn
	goto as
cy:
	oe = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if oe == 0 {
		goto m
	}
	gr = b + 468
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	of = *(*int32)(unsafe.Add(a, uint32(b+464)))
	if gs != of {
		cs = gs
		goto dV
	}
	og = Fn8878(m, j)
	a = m.M
	if og == 0 {
		goto m
	}
	oh = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = oh
dV:
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(gr))) = cs + gt
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ct)
	gu = b + 472
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = gv
	if gv == ct {
		e = c
		f = gt
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b+468)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = oi
	cu = ct
	goto as
v:
	gx = b + 344
	op = *(*int32)(unsafe.Add(a, uint32(gx)))
	if op != 0 {
		ac = cu
		goto y
	}
	cv = Fn8879(m, b, X, 19543364, 36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx))) = cv
	if cv == 0 {
		e = c
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cv+24))) = 0
	ac = cu
	goto y
cw:
	oz = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if oz == 0 {
		goto n
	}
	gz = d + 92
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	oA = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if gA != oA {
		cw = gA
		goto dW
	}
	oB = Fn8878(m, l)
	a = m.M
	if oB == 0 {
		goto n
	}
	oC = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = oC
dW:
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(gz))) = cw + gB
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(b+344)))
	gE = d + 96
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD+16))) = gF
	if gF == gC {
		e = c
		f = gB
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b+388)))
	*(*int32)(unsafe.Add(a, uint32(gD+20))) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(d+92)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = oE
	if w != 13 {
		p = ac
		goto d
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if oF == 0 {
		p = ac
		goto d
	}
	i = g
	goto c
cv:
	oY = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if oY == 0 {
		goto o
	}
	gH = d + 92
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	oZ = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if gI != oZ {
		cy = gI
		goto dX
	}
	o0 = Fn8878(m, l)
	a = m.M
	if o0 == 0 {
		goto o
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(o)))
	cy = o1
dX:
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(gH))) = cy + gJ
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(gK)
	z = *(*int32)(unsafe.Add(a, uint32(b+344)))
	gL = d + 96
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(z+28))) = gM
	if gM == gK {
		e = c
		f = gJ
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d+92)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = o2
	gN = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if gN != 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = h
		a1 = b + 636
		o3 = *(*int32)(unsafe.Add(a, uint32(a1)))
		*(*int32)(unsafe.Add(a, uint32(a1))) = o3 + 1
		o4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
		o5 = *(*int32)(unsafe.Add(a, uint32(z)))
		o6 = *(*int32)(unsafe.Add(a, uint32(z+20)))
		o7 = *(*int32)(unsafe.Add(a, uint32(z+16)))
		o8 = *(*int32)(unsafe.Add(a, uint32(z+24)))
		o9 = *(*int32)(unsafe.Add(a, uint32(z+28)))
		m.T0[gN].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, o4, o5, o6, o7, o8, o9)
		a = m.M
		pa = *(*int32)(unsafe.Add(a, uint32(a1)))
		*(*int32)(unsafe.Add(a, uint32(a1))) = pa + -1
		i = g
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if gO == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	a2 = b + 636
	pb = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = pb + 1
	pc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	pd = *(*int32)(unsafe.Add(a, uint32(z)))
	cz = 0
	pe = *(*int32)(unsafe.Add(a, uint32(z+20)))
	pf = *(*int32)(unsafe.Add(a, uint32(z+16)))
	pg = *(*int32)(unsafe.Add(a, uint32(z+24)))
	ph = *(*int32)(unsafe.Add(a, uint32(z+28)))
	m.T0[gO].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, pc, pd, cz, cz, cz, pe, pf, pg, ph)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = pi + -1
	i = g
	goto c
cu:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if pm == 0 {
		goto bR
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	po = *(*int32)(unsafe.Add(a, uint32(o)))
	if po != 0 {
		goto at
	}
	pp = Fn8878(m, l)
	a = m.M
	if pp == 0 {
		goto dY
	}
at:
	pq = *(*int32)(unsafe.Add(a, uint32(d+88)))
	pr = *(*int32)(unsafe.Add(a, uint32(g+56)))
	ps = m.T0[pr].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, pn, o, pq)
	a = m.M
	if uint32(ps) < 2 {
		goto dZ
	}
	pt = Fn8878(m, l)
	a = m.M
	if pt != 0 {
		goto at
	}
dY:
	e = c
	f = 1
	goto a
dZ:
	gP = 1
	pu = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if pu == 0 {
		e = c
		f = gP
		goto a
	}
	gQ = d + 92
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	pv = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if gR != pv {
		cA = gR
		goto d0
	}
	pw = Fn8878(m, l)
	a = m.M
	if pw == 0 {
		e = c
		f = gP
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(o)))
	cA = px
d0:
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cA + cB
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(gS)
	cC = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cC == gS {
		e = c
		f = cB
		goto a
	}
	ae = Fn8879(m, b, d, cC, 36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+344))) = ae
	if ae == 0 {
		e = c
		f = cB
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(ae)))
	if py != cC {
		*(*int32)(unsafe.Add(a, uint32(b+344))) = 0
		pz = *(*int32)(unsafe.Add(a, uint32(d+96)))
		*(*int32)(unsafe.Add(a, uint32(d+92))) = pz
		goto b
	}
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+34))) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(ae+24))) = cD
	pA = *(*int32)(unsafe.Add(a, uint32(d+92)))
	*(*int32)(unsafe.Add(a, uint32(d+96))) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(b+516)))
	if pB != 0 {
		gT = cD
		goto d1
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b+320)))
	gT = base.B2i32(pC == 0)
d1:
	*(*uint8)(unsafe.Add(a, uint32(ae+35))) = uint8(gT)
	pD = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if pD == 0 {
		goto b
	}
	i = g
	goto c
cr:
	*(*int32)(unsafe.Add(a, uint32(b+344))) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(d+96)))
	*(*int32)(unsafe.Add(a, uint32(d+92))) = pX
	goto b
ct:
	gU = 1
	pM = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if pM == 0 {
		e = c
		f = gU
		goto a
	}
	gV = d + 92
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	pN = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if gW != pN {
		cE = gW
		goto d2
	}
	pO = Fn8878(m, l)
	a = m.M
	if pO == 0 {
		e = c
		f = gU
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(o)))
	cE = pP
d2:
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(gV))) = cE + cF
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(gX)
	cG = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cG == gX {
		e = c
		f = cF
		goto a
	}
	af = Fn8879(m, b, X, cG, 36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+344))) = af
	if af == 0 {
		e = c
		f = cF
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if pQ != cG {
		*(*int32)(unsafe.Add(a, uint32(b+344))) = 0
		pR = *(*int32)(unsafe.Add(a, uint32(d+96)))
		*(*int32)(unsafe.Add(a, uint32(d+92))) = pR
		goto b
	}
	pS = 1
	*(*uint8)(unsafe.Add(a, uint32(af+34))) = uint8(pS)
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(af+24))) = gY
	pT = *(*int32)(unsafe.Add(a, uint32(d+92)))
	*(*int32)(unsafe.Add(a, uint32(d+96))) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(b+516)))
	if pU != 0 {
		gZ = gY
		goto d3
	}
	pV = *(*int32)(unsafe.Add(a, uint32(b+320)))
	gZ = base.B2i32(pV == 0)
d3:
	*(*uint8)(unsafe.Add(a, uint32(af+35))) = uint8(gZ)
	pW = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if pW == 0 {
		goto b
	}
	i = g
	goto c
cq:
	p6 = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if p6 == 0 {
		goto p
	}
	g0 = b + 468
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	p7 = *(*int32)(unsafe.Add(a, uint32(b+464)))
	if g1 != p7 {
		cH = g1
		goto d4
	}
	p8 = Fn8878(m, j)
	a = m.M
	if p8 == 0 {
		goto p
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(k)))
	cH = p9
d4:
	g2 = 1
	*(*int32)(unsafe.Add(a, uint32(g0))) = cH + g2
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(g3)
	g4 = b + 472
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(b+364))) = g5
	if g5 == g3 {
		e = c
		f = g2
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, uint32(b+468)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = qa
	i = g
	goto c
cp:
	qe = *(*int32)(unsafe.Add(a, uint32(b+364)))
	if qe == 0 {
		goto b
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	g6 = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + g6
	qg = *(*int32)(unsafe.Add(a, uint32(k)))
	if qg != 0 {
		goto au
	}
	qh = Fn8878(m, j)
	a = m.M
	if qh == 0 {
		goto d5
	}
au:
	qi = *(*int32)(unsafe.Add(a, uint32(b+464)))
	qj = *(*int32)(unsafe.Add(a, uint32(g+56)))
	qk = m.T0[qj].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, qf-g6, k, qi)
	a = m.M
	if uint32(qk) < 2 {
		goto d6
	}
	ql = Fn8878(m, j)
	a = m.M
	if ql != 0 {
		goto au
	}
d5:
	e = c
	f = 1
	goto a
d6:
	g7 = 1
	qm = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if qm == 0 {
		e = c
		f = g7
		goto a
	}
	g8 = b + 468
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	qn = *(*int32)(unsafe.Add(a, uint32(b+464)))
	if g9 != qn {
		cI = g9
		goto d7
	}
	qo = Fn8878(m, j)
	a = m.M
	if qo == 0 {
		e = c
		f = g7
		goto a
	}
	qp = *(*int32)(unsafe.Add(a, uint32(k)))
	cI = qp
d7:
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = cI + ha
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(hb)
	K = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if K == hb {
		e = c
		f = ha
		goto a
	}
	F = K
	cJ = K
d8:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	switch hc {
	case 0:
		goto d9
	default:
		he = hc
	case 10, 13, 32:
		goto ea
	}
eb:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(he)
	cK = F + 1
av:
	F = cK
	cJ = cJ + 1
	goto d8
d9:
	if F == K {
		hh = K
		goto ec
	}
	hf = F + -1
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	if qr == 32 {
		goto ed
	}
	hg = F
ee:
	hh = hg
ec:
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(qs)
	*(*int32)(unsafe.Add(a, uint32(b+368))) = K
	qt = *(*int32)(unsafe.Add(a, uint32(b+468)))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = qt
	i = g
	goto c
ea:
	if F == K {
		cK = K
		goto av
	}
	hd = 32
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(F+-1))))
	if qq != hd {
		he = hd
		goto eb
	}
	cK = F
	goto av
ed:
	hg = hf
	goto ee
A:
	cO = *(*int32)(unsafe.Add(a, uint32(b+456)))
	hp = b + 460
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if hq != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = cO
aw:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = ht
	*(*int32)(unsafe.Add(a, uint32(b+456))) = ht
	*(*int64)(unsafe.Add(a, uint32(b+464))) = 0
	if cN != 0 {
		goto b
	}
	i = g
	goto c
co:
	hk = 1
	qD = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if qD == 0 {
		e = c
		f = hk
		goto a
	}
	hl = b + 468
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	qE = *(*int32)(unsafe.Add(a, uint32(b+464)))
	if hm != qE {
		cL = hm
		goto eg
	}
	qF = Fn8878(m, j)
	a = m.M
	if qF == 0 {
		e = c
		f = hk
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = qG
eg:
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = cL + hn
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	ho = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if ho == cM {
		e = c
		f = hn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	a3 = b + 636
	qH = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = qH + 1
	qI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	qJ = *(*int32)(unsafe.Add(a, uint32(b+364)))
	qK = *(*int32)(unsafe.Add(a, uint32(b+388)))
	qL = *(*int32)(unsafe.Add(a, uint32(b+368)))
	qM = *(*int32)(unsafe.Add(a, uint32(b+116)))
	m.T0[qM].(func(*base.Module, int32, int32, int32, int32, int32))(m, qI, qJ, qK, ho, qL)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = qN + -1
	cN = cM
	goto A
ef:
	if cO == 0 {
		goto aw
	}
	cP = cO
	cQ = hq
	at = cP
	hr = cQ
eh:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = hr
	*(*int32)(unsafe.Add(a, uint32(b+460))) = at
	if hs != 0 {
		cP = hs
		cQ = at
		at = cP
		hr = cQ
		goto eh
	}
	goto aw
cm:
	if cS == 0 {
		goto U
	}
	cT = cS
	cU = hy
	au = cT
	hz = cU
ei:
	hA = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = hz
	*(*int32)(unsafe.Add(a, uint32(b+460))) = au
	if hA != 0 {
		cT = hA
		cU = au
		au = cT
		hz = cU
		goto ei
	}
	goto U
ci:
	hC = 17
	goto cj
ck:
	hD = 10
	goto cl
ch:
	a6 = b + 636
	q8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = q8 + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[hE].(func(*base.Module, int32, int32, int32))(m, q9, h, hF-h)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ra + -1
	goto R
b8:
	if a7 == 0 {
		goto ej
	}
	hN = 1
	if a7 < 0 {
		e = c
		f = hN
		goto a
	}
	cV = b + 508
	hO = a7 << 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hO
	hP = b + 504
	re = *(*int32)(unsafe.Add(a, uint32(hP)))
	cW = Fn8965(m, b, re, hO, 6251)
	a = m.M
	if cW == 0 {
		rf = *(*int32)(unsafe.Add(a, uint32(cV)))
		*(*int32)(unsafe.Add(a, uint32(cV))) = int32(uint32(rf) >> 1)
		e = c
		f = hN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = cW
	cY = cW
	goto Q
ej:
	hQ = b + 508
	hR = 32
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	cX = Fn8870(m, b, hR, 6258)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+504))) = cX
	if cX != 0 {
		cY = cX
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	e = c
	f = 1
	goto a
ca:
	if c1 == 0 {
		goto ek
	}
	if 76695844 < uint32(c2) {
		G = a9
		goto i
	}
	hU = Fn8965(m, b, c1, c2*56, 8718)
	a = m.M
	if hU == 0 {
		G = a9
		goto i
	}
	rl = *(*int32)(unsafe.Add(a, uint32(t+172)))
	c3 = hU
	hW = rl << 1
el:
	*(*int32)(unsafe.Add(a, uint32(t+164))) = c3
	*(*int32)(unsafe.Add(a, uint32(t+172))) = hW
	rm = *(*int32)(unsafe.Add(a, uint32(t+176)))
	S = rm
	ba = c3
	goto cb
ek:
	hV = Fn8870(m, b, 896, 8723)
	a = m.M
	if hV == 0 {
		G = a9
		goto i
	}
	c3 = hV
	hW = 32
	goto el
cf:
	if 536870911 < uint32(bc) {
		e = c
		f = a8
		goto a
	}
	h3 = d + 184
	rq = *(*int32)(unsafe.Add(a, uint32(h3)))
	c4 = Fn8965(m, b, rq, bc<<3, 6279)
	a = m.M
	if c4 == 0 {
		e = c
		f = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+188))) = bc << 1
	*(*int32)(unsafe.Add(a, uint32(h3))) = c4
	rr = *(*int32)(unsafe.Add(a, uint32(d+180)))
	h4 = rr
	h5 = c4
	goto cg
b7:
	ry = 44
	*(*uint8)(unsafe.Add(a, uint32(h7))) = uint8(ry)
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if rz != 1 {
		goto b
	}
	rA = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if rA == 0 {
		goto b
	}
	i = g
	goto c
b6:
	ia = 1
	if h9 != 0 {
		bd = ia
		goto E
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	if rD&1 == 0 {
		bd = ia
		goto E
	}
	rE = *(*int32)(unsafe.Add(a, uint32(d+164)))
	rF = *(*int32)(unsafe.Add(a, uint32(d+184)))
	rG = *(*int32)(unsafe.Add(a, uint32(d+180)))
	rH = *(*int32)(unsafe.Add(a, uint32(rF+rG<<2+-4)))
	ib = rE + rH*28
	rI = *(*int32)(unsafe.Add(a, uint32(ib)))
	if rI == 3 {
		bd = 1
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = 5
	rJ = *(*int32)(unsafe.Add(a, uint32(b+148)))
	bd = base.B2i32(rJ == 0)
E:
	rK = 124
	*(*uint8)(unsafe.Add(a, uint32(h8))) = uint8(rK)
	if bd != 0 {
		goto b
	}
	i = g
	goto c
b5:
	rM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ie = *(*int32)(unsafe.Add(a, uint32(g+64)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + ie
	rN = *(*int32)(unsafe.Add(a, uint32(o)))
	if rN != 0 {
		goto ax
	}
	rO = Fn8878(m, l)
	a = m.M
	if rO == 0 {
		goto em
	}
ax:
	rP = *(*int32)(unsafe.Add(a, uint32(d+88)))
	rQ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	rR = m.T0[rQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+108, rM-ie, o, rP)
	a = m.M
	if uint32(rR) < 2 {
		goto en
	}
	rS = Fn8878(m, l)
	a = m.M
	if rS != 0 {
		goto ax
	}
em:
	e = c
	f = 1
	goto a
en:
	ig = 1
	rT = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if rT == 0 {
		e = c
		f = ig
		goto a
	}
	ih = d + 92
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	rU = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if ii != rU {
		c5 = ii
		goto eo
	}
	rV = Fn8878(m, l)
	a = m.M
	if rV == 0 {
		e = c
		f = ig
		goto a
	}
	rW = *(*int32)(unsafe.Add(a, uint32(o)))
	c5 = rW
eo:
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(ih))) = c5 + c6
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(ij)
	ik = d + 96
	c7 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if c7 == ij {
		e = c
		f = c6
		goto a
	}
	il = 0
	n = Fn8879(m, b, X, c7, il)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(d+92))) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(b+292)))
	if rY == il {
		goto x
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	if rZ == 0 {
		goto ep
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if r0 != 0 {
		goto x
	}
eq:
	if n != 0 {
		goto er
	}
	e = c
	f = 11
	goto a
ep:
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+129))))
	if r1 != 0 {
		goto x
	}
	goto eq
er:
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+35))))
	if r2 != 0 {
		goto L
	}
	e = c
	f = 24
	goto a
b4:
	*(*int64)(unsafe.Add(a, uint32(d+176))) = 0
	r5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d+160))) = uint8(r5)
	i = g
	goto c
P:
	sf = 0
	*(*uint8)(unsafe.Add(a, uint32(d+160))) = uint8(sf)
	if ip != 0 {
		goto b
	}
	i = g
	goto c
b3:
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(av+12))) = kd
	*(*int64)(unsafe.Add(a, uint32(av+4))) = kd
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	if w == 41 {
		goto es
	}
	io = 1
et:
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	be = b + 636
	r9 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = r9 + 1
	sa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	sb = *(*int32)(unsafe.Add(a, uint32(b+372)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(b+148)))
	m.T0[sd].(func(*base.Module, int32, int32, int32))(m, sa, sc, av)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = se + -1
	ip = 0
	goto P
es:
	io = 2
	goto et
bY:
	if db == 0 {
		goto eu
	}
	if 76695844 < uint32(dc) {
		L = bf
		goto h
	}
	iv = Fn8965(m, b, db, dc*56, 8718)
	a = m.M
	if iv == 0 {
		L = bf
		goto h
	}
	st = *(*int32)(unsafe.Add(a, uint32(u+172)))
	dd = iv
	ix = st << 1
ev:
	*(*int32)(unsafe.Add(a, uint32(u+164))) = dd
	*(*int32)(unsafe.Add(a, uint32(u+172))) = ix
	su = *(*int32)(unsafe.Add(a, uint32(u+176)))
	T = su
	bg = dd
	goto bZ
eu:
	iw = Fn8870(m, b, 896, 8723)
	a = m.M
	if iw == 0 {
		L = bf
		goto h
	}
	dd = iw
	ix = 32
	goto ev
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(B+8))) = dj
	*(*int32)(unsafe.Add(a, uint32(B+16))) = aw
	iX = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iX
	if iX == dj {
		dl = aw
		dm = ag
		goto N
	}
	dk = aw
	iY = dj
	iZ = ax + 12
ew:
	i0 = 12
	i1 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(dk+i0))) = i1
	i2 = dk + 20
	i3 = iY + 1
	sL = *(*int32)(unsafe.Add(a, uint32(B+i0)))
	if uint32(i3) < uint32(sL) {
		dk = i2
		iY = i3
		iZ = iS + i1*28 + 24
		goto ew
	}
	dl = i2
	dm = ag
	goto N
aU:
	s9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if s9 == 0 {
		goto ex
	}
	i8 = 0
	ta = Fn8969(m, b, n, base.B2i32(w == 60), i8)
	a = m.M
	if ta == i8 {
		i = g
		goto c
	}
	e = c
	f = c6
	goto a
ex:
	i9 = b + 132
	tb = *(*int32)(unsafe.Add(a, uint32(i9)))
	if tb == 0 {
		goto ey
	}
	dn = n + 32
	tc = 1
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(tc)
	ja = 0
	jb = d + 131
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(ja)
	td = m.G0
	q = td - 48
	m.G0 = q
	V = b
ez:
	jc = *(*int32)(unsafe.Add(a, uint32(V+516)))
	if jc != 0 {
		V = jc
		goto ez
	}
	jd = V + 616
	te = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = 1
	jf = te + je
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf
	jg = V + 620
	do = *(*int32)(unsafe.Add(a, uint32(jg)))
	dp = do + je
	*(*int32)(unsafe.Add(a, uint32(jg))) = dp
	jh = V + 624
	dq = *(*int32)(unsafe.Add(a, uint32(jh)))
	if uint32(dp) <= uint32(dq) {
		jj = dq
		goto eA
	}
	ji = dq + 1
	*(*int32)(unsafe.Add(a, uint32(jh))) = ji
	jj = ji
eA:
	jk = *(*int32)(unsafe.Add(a, uint32(V+628)))
	if jk == 0 {
		goto eB
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(n+34))))
	tg = *(*int32)(unsafe.Add(a, uint32(n+8)))
	th = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 6387
	*(*int32)(unsafe.Add(a, uint32(q+40))) = tg
	*(*int32)(unsafe.Add(a, uint32(q+36))) = 17031713
	*(*int32)(unsafe.Add(a, uint32(q+32))) = th
	*(*int32)(unsafe.Add(a, uint32(q+20))) = 17038680
	if tf != 0 {
		goto eC
	}
	jl = 17031053
eD:
	*(*int32)(unsafe.Add(a, uint32(q+28))) = jl
	jm = base.B2i32(10 < do) & base.B2i32(jk == 1)
	if jm != 0 {
		goto eE
	}
	jn = 17038680
eF:
	*(*int32)(unsafe.Add(a, uint32(q+24))) = jn
	jo = 16
	if jm != 0 {
		goto eG
	}
	jp = do << 1
eH:
	*(*int32)(unsafe.Add(a, uint32(q+jo))) = jp
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = jj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	ti = *(*int32)(unsafe.Add(a, _consts[19]))
	tj = Fn9489(m, ti, 17038006, q)
	a = m.M
eB:
	m.G0 = q + 48
	bm = b + 636
	tk = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = tk + 1
	tl = *(*int32)(unsafe.Add(a, uint32(b+136)))
	tm = *(*int32)(unsafe.Add(a, uint32(n+20)))
	tn = *(*int32)(unsafe.Add(a, uint32(n+16)))
	to = *(*int32)(unsafe.Add(a, uint32(n+24)))
	tp = *(*int32)(unsafe.Add(a, uint32(i9)))
	tq = m.T0[tp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, tl, 0, tm, tn, to)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = tr + -1
	if tq != 0 {
		goto eI
	}
	ts = m.G0
	r = ts - 48
	m.G0 = r
	N = b
eJ:
	jq = *(*int32)(unsafe.Add(a, uint32(N+516)))
	if jq != 0 {
		N = jq
		goto eJ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(N+628)))
	if jr == 0 {
		goto eK
	}
	tt = *(*int32)(unsafe.Add(a, uint32(N+616)))
	tu = *(*int32)(unsafe.Add(a, uint32(N+624)))
	js = *(*int32)(unsafe.Add(a, uint32(N+620)))
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(n+34))))
	tw = *(*int32)(unsafe.Add(a, uint32(n+8)))
	tx = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(r+44))) = 6394
	*(*int32)(unsafe.Add(a, uint32(r+40))) = tw
	*(*int32)(unsafe.Add(a, uint32(r+36))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(r+32))) = tx
	*(*int32)(unsafe.Add(a, uint32(r+20))) = 17038680
	if tv != 0 {
		goto eL
	}
	jt = 17031053
eM:
	*(*int32)(unsafe.Add(a, uint32(r+28))) = jt
	ju = js + -1
	jv = base.B2i32(jr == 1) & base.B2i32(10 < ju)
	if jv != 0 {
		goto eN
	}
	jw = 17038680
eO:
	*(*int32)(unsafe.Add(a, uint32(r+24))) = jw
	jx = 16
	if jv != 0 {
		goto eP
	}
	jy = ju << 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(r+jx))) = jy
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = tu
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = js
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = tt
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	ty = *(*int32)(unsafe.Add(a, _consts[19]))
	tz = Fn9489(m, ty, 17038006, r)
	a = m.M
eK:
	jz = N + 620
	tA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = tA + -1
	m.G0 = r + 48
	tB = 0
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(tB)
	e = c
	f = 21
	goto a
ey:
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	*(*uint8)(unsafe.Add(a, uint32(d+128))) = uint8(tN)
	goto b
eC:
	jl = 17031056
	goto eD
eE:
	jn = 17031706
	goto eF
eG:
	jp = jo
	goto eH
eI:
	tC = m.G0
	s = tC - 48
	m.G0 = s
	O = b
eR:
	jA = *(*int32)(unsafe.Add(a, uint32(O+516)))
	if jA != 0 {
		O = jA
		goto eR
	}
	jB = *(*int32)(unsafe.Add(a, uint32(O+628)))
	if jB == 0 {
		goto eS
	}
	tD = *(*int32)(unsafe.Add(a, uint32(O+616)))
	tE = *(*int32)(unsafe.Add(a, uint32(O+624)))
	jC = *(*int32)(unsafe.Add(a, uint32(O+620)))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(n+34))))
	tG = *(*int32)(unsafe.Add(a, uint32(n+8)))
	tH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(s+44))) = 6398
	*(*int32)(unsafe.Add(a, uint32(s+40))) = tG
	*(*int32)(unsafe.Add(a, uint32(s+36))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(s+32))) = tH
	*(*int32)(unsafe.Add(a, uint32(s+20))) = 17038680
	if tF != 0 {
		goto eT
	}
	jD = 17031053
eU:
	*(*int32)(unsafe.Add(a, uint32(s+28))) = jD
	jE = jC + -1
	jF = base.B2i32(jB == 1) & base.B2i32(10 < jE)
	if jF != 0 {
		goto eV
	}
	jG = 17038680
eW:
	*(*int32)(unsafe.Add(a, uint32(s+24))) = jG
	jH = 16
	if jF != 0 {
		goto eX
	}
	jI = jE << 1
eY:
	*(*int32)(unsafe.Add(a, uint32(s+jH))) = jI
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = tE
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = tD
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	tI = *(*int32)(unsafe.Add(a, _consts[19]))
	tJ = Fn9489(m, tI, 17038006, s)
	a = m.M
eS:
	jJ = O + 620
	tK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = tK + -1
	m.G0 = s + 48
	tL = 0
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(tL)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d+130))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	if tM != 0 {
		jL = jK
		bn = ja
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(d+128))) = uint8(jK)
	i = g
	goto c
eL:
	jt = 17031056
	goto eM
eN:
	jw = 17031706
	goto eO
eP:
	jy = jx
	goto eQ
eT:
	jD = 17031056
	goto eU
eV:
	jG = 17031706
	goto eW
eX:
	jI = jH
	goto eY
aT:
	jO = 1
	t3 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if t3 == 0 {
		e = c
		f = jO
		goto a
	}
	jP = d + 92
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	t4 = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if jQ != t4 {
		dr = jQ
		goto eZ
	}
	t5 = Fn8878(m, l)
	a = m.M
	if t5 == 0 {
		e = c
		f = jO
		goto a
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(o)))
	dr = t6
eZ:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(jP))) = dr + jR
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(jS)
	P = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if P == jS {
		e = c
		f = jR
		goto a
	}
	H = P
	ds = P
e0:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	switch jT {
	case 0:
		goto e1
	default:
		jV = jT
	case 10, 13, 32:
		goto e2
	}
e3:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(jV)
	dt = H + 1
ay:
	H = dt
	ds = ds + 1
	goto e0
e1:
	if H == P {
		jY = P
		goto e4
	}
	jW = H + -1
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	if t8 == 32 {
		goto e5
	}
	jX = H
e6:
	jY = jX
e4:
	t9 = 0
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, uint32(d+92)))
	*(*int32)(unsafe.Add(a, uint32(d+96))) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(b+344)))
	*(*int32)(unsafe.Add(a, uint32(ub+24))) = P
	if w != 14 {
		p = ay
		goto d
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uc != 0 {
		i = g
		goto c
	}
	p = ay
	goto d
e2:
	if H == P {
		dt = P
		goto ay
	}
	jU = 32
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(H+-1))))
	if t7 != jU {
		jV = jU
		goto e3
	}
	dt = H
	goto ay
e5:
	jX = jW
	goto e6
aR:
	bq = b + 636
	uq = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = uq + 1
	ur = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[jZ].(func(*base.Module, int32, int32, int32))(m, ur, h, j0-h)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = us + -1
	i = g
	goto c
aO:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(b+632))))
	if uv != 0 {
		br = j7
		bs = c
		goto k
	}
	du = j7
	goto aQ
aP:
	uu = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(aA))) = uu
	e = c
	f = 0
	goto a
}
