//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p21"
	"unsafe"
)

func Fn818(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn819(m, l0)
	return a
}
func Fn1012(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var jf, b, bW, ds, N, jg, dt, du, dv, jh, dw, bX, bY, O, dx, bZ int32
	var dy, dz, dA, dB, dC, a5, a6, ji, dD, jj, jk, jl, dE, jm, jn, jo int32
	var dF, jp, dG, dH, dI, dJ, dK, b0, dL, c, dM, G, jq, b1, jr, b2 int32
	var js, u, jt, dN, dO, ju, dP, dQ, jv, dR, dS, jw, dT, dU, dV, jx int32
	var jy, dW, P, jz, jA, jB, dX, dY, aq, ar, y, dZ, d, b3, as, at int32
	var d0, jC, d1, d2, jD, jE, jF, aC, jG, d3, au, aD, jH, aE, d4, b4 int32
	var jI, jJ, jK, d5, jL, d6, d7, b5, a7, ac, aF, jM, jN, d8, d9, av int32
	var aG, jO, aH, ea, b6, jP, jQ, jR, eb, jS, ec, ed, b7, a8, ad, aI int32
	var jT, jU, ee, ef, jV, jW, eg, Q, jX, jY, aw, b8, F, jZ, aJ, eh int32
	var b9, j0, j1, j2, ei, j3, a9, ae, aK, j4, j5, ej, ek, el, j6, j7 int32
	var em, ca, en, eo, aL, j8, j9, ka, kb, ep, R, cb, cc, eq, ax, er int32
	var es, et, eu, cd, kc, kd, ev, S, ce, cf, ay, ew, ex, ey, ez, eA int32
	var ke, cg, T, w, eB, eC, aM, ba, eD, eE, eF, kf, ch, eG, eH, eI int32
	var eJ, kg, ci, eK, cj, eL, ck, eM, eN, eO, eP, eQ, kh, cl, eR, eS int32
	var az, K, U, bb, eT, eU, eV, eW, eX, eY, eZ, e0, e1, af, e2, e3 int32
	var e4, e5, e6, e7, e8, bc, e9, fa, cm, bd, C, be, ki, x, fb, cn int32
	var co, fc, fd, fe, ff, fg, fh, fi, fj, H, I, fk, bf, kj, D, bg int32
	var fl, fm, fn, fo, fp, aN, bh, fq, fr, fs, kk, ft, cp, fu, fv, fw int32
	var fx, kl, cq, fy, cr, fz, cs, fA, fB, fC, fD, fE, km, ct, fF, bi int32
	var cu, z, bj, fG, fH, fI, fJ, fK, aO, bk, fL, fM, fN, kn, fO, cv int32
	var fP, fQ, fR, fS, ko, cw, fT, cx, fU, cy, fV, fW, fX, fY, fZ, kp int32
	var cz, f0, bl, cA, A, bm, f1, f2, f3, f4, f5, aP, bn, f6, f7, f8 int32
	var kq, f9, cB, ga, gb, gc, gd, kr, cC, ge, cD, gf, cE, gg, gh, gi int32
	var gj, gk, ks, cF, gl, cG, bo, B, bp, gm, gn, gp, gq, gr, aQ, bq int32
	var gs, gt, gu, kt, gv, cH, gw, gx, gy, gz, ku, cI, gA, cJ, gB, cK int32
	var gC, gD, gE, gF, gG, kv, cL, gH, aA, gI, kw, gJ, gK, gL, gM, gN int32
	var ag, gO, gP, gQ, gR, gS, gT, gU, br, gV, gW, aR, kx, ky, gX, V int32
	var kz, kA, gY, gZ, cM, kB, cN, kC, i, kD, kE, kF, kG, kH, g0, g1 int32
	var cO, kI, cP, kJ, j, kK, kL, kM, kN, kO, g2, cQ, kP, cR, kQ, k int32
	var kR, kS, kT, kU, kV, g3, kW, kX, g4, W, kY, kZ, g5, cS, k0, cT int32
	var k1, l, k2, k3, k4, k5, k6, g6, k7, k8, g7, X, k9, la, g8, cU int32
	var lb, cV, lc, n, ld, le, lf, lg, lh, g9, cW, li, cX, lj, o, lk int32
	var ll, lm, ln, lo, ha, cY, lp, cZ, lq, p, lr, ls, lt, lu, lv, hb int32
	var c0, lw, c1, lx, q, ly, lz, lA, lB, lC, hc, c2, lD, c3, lE, r int32
	var lF, lG, lH, lI, lJ, hd, lK, lL, he, Y, lM, lN, lO, bs, lP, e int32
	var lQ, lR, lS, lT, lU, lV, lW, hf, hg, hh, hi, c4, c5, t, hj, hk int32
	var hl, hm, hn, ah, ho, hp, hq, hr, hs, ht, hu, bt, hv, hw, aS, Z int32
	var aT, c6, c7, c8, lX, aU, c9, lY, hx, lZ, l4, hy, l5, l6, hz, aa int32
	var l7, l8, bu, l9, bv, ma, f, mb, mc, md, me, mf, mg, mh, mi, hA int32
	var hB, da, db, hC, mj, mk, hD, ab, ml, mm, hE, dc, mn, dd, mo, s int32
	var mp, mq, mr, ms, mt, E, ai, bw, mu, bx, mv, g, mw, mx, my, mz int32
	var mA, mB, mC, aV, aW, aX, L, by, hF, mD, hG, hH, bz, bA, hI, h int32
	var mE, mF, de, aY, mG, hJ, hK, mH, hL, hM, hN, mI, mJ, hO, df, mK int32
	var dg, mL, aZ, hP, hQ, mM, mN, hR, hS, mO, mP, mQ, aj, ak, al, am int32
	var mR int32
	var J, dh, an, hT, hU, hV, ao, hW, hX, mS, di, hY, v, hZ, mT, mU int64
	var dj, dk, h0, bB, dl, h1, h2, h3, ap, aB, h4, h5, a0, a1, h6, h7 int64
	var h8, a2, a3, h9, ia, ib, ic, mV, id, bC, ie, mW, ig, ih, ii, ij int64
	var mX, mY, a4, ik, il, mZ, im, in, m0, io, ip, iq, ir, m1, m2, is int64
	var m3, bD, it, m4, bE, iu, m5, iv, m6, iw, dm, ix, iy, m7, iz, iA int64
	var dn, iB, m8, bF, iC, m9, bG, iD, na, iE, nb, iF, do, iG, iH, nc int64
	var iI, iJ, dp, iK, bH, iL, bI, iM, bJ, iN, iO, bK, iP, iQ, bL, iR int64
	var bM, iS, bN, iT, bO, iU, bP, iV, iW, bQ, iX, iY, iZ, nd, bR, i0 int64
	var ne, bS, i1, nf, i2, ng, i3, dq, i4, i5, nh, i6, i7, dr, i8, bT int64
	var i9, ja, jb, bU, jc, bV, jd, je int64
	_, _, _, _, _, _, _, _, _, _, _ = jh, jt, ju, jv, jB, j8, j9, ka, kb, ki, mD
	jf = m.G0
	b = jf - 1904
	m.G0 = b
	J = base.I64_reinterpret_f64(l1)
	dh = J & 4503599627370495
	bW = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if bW != 0 {
		goto W
	}
	an = J << 1 & 9007199254740990
X:
	hT = an & 1
	ds = 2
	N = l3 & 65535
	jg = base.B2i32(dh == 0)
	if dh == 0 {
		goto Y
	}
	dt = 3
Z:
	hU = J & 9218868437227405312
	if hU == 0 {
		goto aa
	}
	du = 4
ab:
	if hU == 9218868437227405312 {
		goto ac
	}
	dv = du
ad:
	switch dv {
	default:
		bX = ds
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	}
s:
	dx = bX + -2
	bZ = base.I32_wrap_i64(int64(uint64(J) >> 63))
ai:
	dy = dx & 255
	if dy == 0 {
		goto aj
	}
	dz = m.G1
	dA = dz + 473874
	if bZ != 0 {
		goto ak
	}
	dB = dz + 75024
al:
	if bZ != 0 {
		goto am
	}
	dC = 1
an:
	if l2 != 0 {
		goto ao
	}
	a5 = dC
ap:
	if l2 != 0 {
		goto aq
	}
	a6 = base.I32_wrap_i64(int64(uint64(J) >> 63))
ar:
	if dy != 2 {
		goto as
	}
	ji = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(ji)
	if l3&65535 != 0 {
		goto at
	}
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = dD
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = jj + 75031
	aj = a6
	ak = dD
	al = a5
	am = b + 1740
a:
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1580)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1576)) = al
	mR = Fn2811(m, l0, b+1576)
	a = m.M
	m.G0 = b + 1904
	return mR
W:
	an = dh | 4503599627370496
	goto X
au:
	dG = m.G1
	if O < 0 {
		goto av
	}
	dH = 5
aw:
	dI = dH * O
	if 16064 <= uint32(dI) {
		goto ax
	}
	if ao == 0 {
		goto ay
	}
	hX = base.I64_clz(ao)
	dJ = O - base.I32_wrap_i64(hX)
	dK = 80
	b0 = base.I32_div_s((-96-dJ)*dK+86960, int32(2126))
	if uint32(dK) < uint32(b0) {
		goto az
	}
	dL = int32(uint32(dI) >> 4)
	c = dL + 21
	if -1 < base.I32_extend16_s(l3) {
		goto aA
	}
	dM = -32768
aB:
	G = base.I32_extend16_s(dM)
	jq = m.G1
	b1 = jq + 83992 + b0<<4
	mS = *(*int64)(unsafe.Add(a, uint32(b1)))
	di = 0
	m.Env.X__multi3(m, b+16, mS, di, ao<<(uint(hX)%64), di)
	a = m.M
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+8)))
	b2 = -64 - (dJ + jr)
	hY = base.I64_extend_i32_u(b2)
	v = int64(1) << (uint(hY) % 64)
	hZ = v + -1
	mT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dj = int64(uint64(mT)>>63) + mU
	dk = hZ & dj
	if dk == di {
		goto t
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+10)))
	u = base.I32_wrap_i64(int64(uint64(dj) >> (uint(hY) % 64)))
	if uint32(u) < 10000 {
		goto aC
	}
	if uint32(u) < 1000000 {
		goto aD
	}
	if uint32(u) < 100000000 {
		goto aE
	}
	jt = base.B2i32(uint32(u) < 1000000000)
	if uint32(u) < 1000000000 {
		goto aF
	}
	dN = 9
aG:
	if uint32(u) < 1000000000 {
		goto aH
	}
	dO = 1000000000
aI:
	aq = dO
	ar = dN
d:
	bB = base.I64_extend_i32_u(b2 & 63)
	y = base.I32_extend16_s(ar - js + 1)
	if y <= G {
		goto aJ
	}
	dZ = y - G
	if uint32(dZ) < uint32(c) {
		goto aK
	}
	d = c
aL:
	b3 = u
	as = aq
	at = 0
aM:
	d0 = base.I32_div_u_s(b3, as)
	jC = d0 + 48
	*(*uint8)(unsafe.Add(a, uint32(b+44+at))) = uint8(jC)
	d1 = b3 - d0*as
	if d+-1 == at {
		goto aN
	}
	if ar == at {
		goto aO
	}
	d2 = 10
	jD = base.I32_div_u_s(as, d2)
	if base.B2i32(uint32(as) < uint32(d2)) == 0 {
		b3 = d1
		as = jD
		at = at + 1
		goto aM
	}
	jE = m.G1
	jF = m.G1
	Fn217(m, jF+203491, 51, jE+522272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hW = int64(uint64(J) >> 63)
	if uint32(bY&255) <= 1 {
		goto au
	}
	dx = bY + -2
	bZ = base.I32_wrap_i64(hW)
	goto ai
ag:
	ao = an
	bY = base.I32_wrap_i64(hT) ^ 1
	O = bW + -1075
	goto u
ae:
	bX = 3
	goto s
ah:
	jh = base.B2i32(an == 4503599627370496)
	if an == 4503599627370496 {
		goto aP
	}
	hV = an << 1
aQ:
	if an == 4503599627370496 {
		goto aR
	}
	dw = -1076
aS:
	ao = hV
	bY = base.I32_wrap_i64(hT) ^ 1
	O = dw + bW
	goto u
af:
	bX = 4
	goto s
Y:
	dt = ds
	goto Z
aa:
	du = dt
	goto ab
ac:
	dv = jg
	goto ad
aP:
	hV = 18014398509481984
	goto aQ
aR:
	dw = -1077
	goto aS
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1756)) = N
	jo = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1752)) = uint16(jo)
	dF = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = dF
	jp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = jp + 75032
	aj = a6
	ak = dF
	al = a5
	am = b + 1740
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = 3
	jm = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(jm)
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = jn + 75028
	aj = a6
	ak = 1
	al = a5
	am = b + 1740
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = 3
	jk = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(jk)
	jl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = jl + 75025
	dE = 1
	aj = 0
	ak = dE
	al = dE
	am = b + 1740
	goto a
ak:
	dB = dA
	goto al
am:
	dC = dA
	goto an
ao:
	a5 = dB
	goto ap
aq:
	a6 = 1
	goto ar
v:
	hF = dG + 473874
	mD = base.B2i32(J < 0)
	if J < 0 {
		goto aT
	}
	hG = dG + 75024
aU:
	if J < 0 {
		goto aV
	}
	hH = 1
aW:
	if l2 != 0 {
		goto aX
	}
	bz = hH
aY:
	if l2 != 0 {
		goto aZ
	}
	bA = base.I32_wrap_i64(hW)
a0:
	if base.I32_extend16_s(by) <= G {
		goto a1
	}
	hI = b + 8
	h = b + 1740
	if L == 0 {
		goto a2
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32(mE) <= 48 {
		goto a3
	}
	mF = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(mF)
	de = base.I32_extend16_s(by)
	if de < 1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aX
	aY = by & 65535
	if uint32(aY) < uint32(L) {
		goto a5
	}
	mG = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(mG)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY - L
	if N != 0 {
		goto a6
	}
	aZ = 2
e:
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(hI))) = h
	mM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = bA
	ak = mM
	al = bz
	am = mN
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	if uint64(ao) < 4294967296 {
		goto a7
	}
	em = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = em
	ca = 0
	base.MemoryFill(m, b+1088, ca, int32(152))
	base.MemoryFill(m, b+1252, ca, int32(156))
	en = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = en
	eo = base.I32_wrap_i64(int64(uint64((base.I64_extend_i32_s(O)-base.I64_clz(ao+-1))*1292913986+82746495104) >> 32))
	aL = base.I32_extend16_s(eo)
	if O < ca {
		goto a9
	}
	j8 = Fn2780(m, b+1080, O)
	a = m.M
ba:
	if -1 < aL {
		goto bb
	}
	ka = Fn2801(m, b+1080, (0-aL)&65535)
	a = m.M
bc:
	base.MemoryCopy(m, b+1740, b+1248, int32(164))
	ep = c
bd:
	R = *(*int32)(unsafe.Add(a, uint32(b)+1900))
	if 41 <= uint32(R) {
		goto be
	}
	if R == 0 {
		goto x
	}
	cb = R << 2
	cc = cb + -4
	if cc != 0 {
		goto bf
	}
	ij = 0
	et = b + 1740 + cb
bg:
	eu = et + -4
	mX = int64(*(*uint32)(unsafe.Add(a, uint32(eu))))
	mY = base.I64_div_u_s(ij<<32|mX, int64(1000000000))
	*(*uint32)(unsafe.Add(a, uint32(eu))) = uint32(mY)
x:
	cd = ep + -9
	if 9 < uint32(cd) {
		ep = cd
		goto bd
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc+85528+cd<<2)))
	ev = kd << 1
	if ev == 0 {
		goto bh
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1900))
	if 41 <= uint32(S) {
		goto bi
	}
	if S != 0 {
		goto bj
	}
	cg = 0
bk:
	T = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if uint32(T) < uint32(cg) {
		goto bl
	}
	w = T
bm:
	if 40 < uint32(w) {
		goto bn
	}
	if w != 0 {
		goto bo
	}
	az = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = az
	K = *(*int32)(unsafe.Add(a, uint32(b)+1408))
	if uint32(K) < uint32(az) {
		goto bp
	}
	U = K
bq:
	if 41 <= uint32(U) {
		goto br
	}
	bb = U << 2
bs:
	if bb == 0 {
		goto y
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+1736+bb)))
	eU = bb + -4
	eV = *(*int32)(unsafe.Add(a, uint32(eU+(b+1248))))
	if eT == eV {
		bb = eU
		goto bs
	}
	if uint32(eV) <= uint32(eT) {
		goto y
	}
	if T != 0 {
		goto bt
	}
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = eW
	bd = eW
	C = aL
z:
	be = base.I32_extend16_s(C)
	ki = base.B2i32(be < G)
	if be < G {
		goto bu
	}
	if uint32(be-G) < uint32(c) {
		goto bv
	}
	x = c
bw:
	if x != 0 {
		goto bx
	}
bu:
	c4 = bd
	c5 = 1
	t = 0
by:
	if K == 0 {
		aS = 0
		goto A
	}
	hj = 2
	hk = K << (uint(hj) % 32)
	hl = hk + -4
	hm = int32(uint32(hl)>>(uint(hj)%32)) + 1
	hn = hm & 3
	if 12 <= uint32(hl) {
		goto bz
	}
	i4 = 0
	hu = b + 1248
bA:
	i5 = i4
	bt = hu
	hv = hn << 2
bB:
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(bt))))
	i6 = nh*5 + i5
	*(*uint32)(unsafe.Add(a, uint32(bt))) = uint32(i6)
	i7 = int64(uint64(i6) >> 32)
	hw = hv + -4
	if hw != 0 {
		i5 = i7
		bt = bt + 4
		hv = hw
		goto bB
	}
	dr = i7
bC:
	if base.B2i32(dr == 0) == 0 {
		goto bD
	}
	aS = K
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = aS
	if uint32(aS) < uint32(c4) {
		goto bE
	}
	Z = aS
bF:
	if 41 <= uint32(Z) {
		goto bG
	}
	aT = Z << 2
bH:
	if aT == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+1076+aT)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b+1244+aT)))
	if c6 == c7 {
		aT = aT + -4
		goto bH
	}
	switch (base.B2i32(uint32(c7) < uint32(c6)) - base.B2i32(uint32(c6) < uint32(c7))) & 255 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		E = t
		ai = C
	}
b:
	if uint32(E) <= uint32(c) {
		aV = E
		aW = ai
		goto c
	}
	bw = 0
	mu = m.G1
	bx = mu + 522464
	mv = m.G0
	g = mv - 32
	m.G0 = g
	if uint32(c) < uint32(bw) {
		goto bI
	}
	if uint32(c) < uint32(E) {
		goto bJ
	}
	mw = m.G2
	bV = base.I64_extend_i32_u(mw+32) << 32
	if uint32(bw) <= uint32(E) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bV | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bV | base.I64_extend_i32_u(g+8)
	mx = m.G1
	Fn217(m, mx+1206, g+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	el = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if el == 0 {
		goto w
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1076)))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	aX = el
	L = j7
	by = j6
	goto v
aJ:
	aw = b + 1068
	b8 = b + 44
	F = 0
	a2 = base.I64_div_u_s(dj, int64(10))
	a3 = base.I64_extend_i32_u(aq) << (uint(bB) % 64)
	if uint64(a3) <= uint64(v) {
		goto bL
	}
	if uint64(a3-v) <= uint64(v) {
		goto bM
	}
	if uint64(a3-a2) <= uint64(a2) {
		goto bN
	}
	h9 = 1
	if uint64(v<<(uint(h9)%64)) <= uint64(a3-a2<<(uint(h9)%64)) {
		goto bO
	}
bN:
	if uint64(a2) <= uint64(v) {
		goto D
	}
	ia = a2 - v
	if uint64(ia) < uint64(a3-ia) {
		goto D
	}
	if uint32(F) <= uint32(c) {
		goto bP
	}
	jZ = m.G1
	Fn241(m, 0, F, c, jZ+522656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	jV = m.G1
	jW = m.G0
	eg = 32
	Q = jW - eg
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aC
	jX = m.G2
	h8 = base.I64_extend_i32_u(jX+eg) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = h8 | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = h8 | base.I64_extend_i32_u(Q+12)
	jY = m.G1
	Fn217(m, jY+1375, Q+16, jV+522288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	av = b + 1068
	aG = b + 44
	a0 = base.I64_extend_i32_u(d1)<<(uint(bB)%64) + dk
	a1 = base.I64_extend_i32_u(as) << (uint(bB) % 64)
	if uint64(a1) <= uint64(v) {
		goto bR
	}
	if uint64(a1-v) <= uint64(v) {
		goto bS
	}
	if uint64(a1-a0) <= uint64(a0) {
		goto bT
	}
	h6 = 1
	if uint64(v<<(uint(h6)%64)) <= uint64(a1-a0<<(uint(h6)%64)) {
		goto bU
	}
bT:
	if uint64(a0) <= uint64(v) {
		goto E
	}
	h7 = a0 - v
	if uint64(h7) < uint64(a1-h7) {
		goto E
	}
	if uint32(d) <= uint32(c) {
		goto bV
	}
	jO = m.G1
	Fn241(m, 0, d, c, jO+522656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	goto w
aD:
	jB = base.B2i32(uint32(u) < 100000)
	if uint32(u) < 100000 {
		goto bW
	}
	dX = 5
bX:
	if uint32(u) < 100000 {
		goto bY
	}
	dY = 100000
bZ:
	aq = dY
	ar = dX
	goto d
az:
	jx = m.G1
	jy = m.G0
	dW = 32
	P = jy - dW
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 81
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b0
	jz = m.G2
	h0 = base.I64_extend_i32_u(jz+dW) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = h0 | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = h0 | base.I64_extend_i32_u(P+12)
	jA = m.G1
	Fn217(m, jA+1375, P+16, jx+522256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dV = m.G1
	Fn217(m, dV+85288, 57, dV+522240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dU = m.G1
	Fn217(m, dU+75037, 75, dU+521676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dH = -12
	goto aw
aA:
	dM = 0 - l3
	goto aB
aC:
	if uint32(u) < 100 {
		goto b0
	}
	jv = base.B2i32(uint32(u) < 1000)
	if uint32(u) < 1000 {
		goto b1
	}
	dR = 3
b2:
	if uint32(u) < 1000 {
		goto b3
	}
	dS = 1000
b4:
	aq = dS
	ar = dR
	goto d
aE:
	ju = base.B2i32(uint32(u) < 10000000)
	if uint32(u) < 10000000 {
		goto b5
	}
	dP = 7
b6:
	if uint32(u) < 10000000 {
		goto b7
	}
	dQ = 10000000
b8:
	aq = dQ
	ar = dP
	goto d
aF:
	dN = 8
	goto aG
aH:
	dO = 100000000
	goto aI
b5:
	dP = 6
	goto b6
b7:
	dQ = 1000000
	goto b8
b0:
	jw = base.B2i32(9 < uint32(u))
	if 9 < uint32(u) {
		goto b9
	}
	dT = 1
ca:
	aq = dT
	ar = jw
	goto d
b1:
	dR = 2
	goto b2
b3:
	dS = 100
	goto b4
b9:
	dT = 10
	goto ca
bW:
	dX = 4
	goto bX
bY:
	dY = 10000
	goto bZ
aK:
	d = base.I32_extend16_s(dZ)
	goto aL
aO:
	dl = 1
	h1 = dk
	aC = at + 1
cb:
	if int64(uint64(dl)>>(uint(base.I64_extend_i32_u((b2&65535+-1)&63))%64)) != 0 {
		goto t
	}
	if -20-dL+aC == 1 {
		goto bQ
	}
	h2 = 10
	h3 = h1 * h2
	jG = base.I32_wrap_i64(int64(uint64(h3)>>(uint(bB)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(b+44+aC))) = uint8(jG)
	ap = dl * h2
	aB = h3 & hZ
	d3 = aC + 1
	if d != d3 {
		dl = ap
		h1 = aB
		aC = d3
		goto cb
	}
	au = b + 1068
	aD = b + 44
	if uint64(v) <= uint64(ap) {
		goto cc
	}
	if uint64(v-ap) <= uint64(ap) {
		goto cd
	}
	if uint64(v-aB) <= uint64(aB) {
		goto ce
	}
	h4 = 1
	if uint64(ap<<(uint(h4)%64)) <= uint64(v-aB<<(uint(h4)%64)) {
		goto cf
	}
ce:
	if uint64(aB) <= uint64(ap) {
		goto F
	}
	h5 = aB - ap
	if uint64(h5) < uint64(v-h5) {
		goto F
	}
	if uint32(d) <= uint32(c) {
		goto cg
	}
	jH = m.G1
	Fn241(m, 0, d, c, jH+522656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto f
G:
	*(*uint16)(unsafe.Add(a, uint32(au)+8)) = uint16(d9)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(au))) = aD
	goto f
ch:
	jN = m.G1
	Fn241(m, 0, ac, c, jN+522640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto f
cf:
	if uint32(d) <= uint32(c) {
		d8 = d
		d9 = y
		goto G
	}
	jM = m.G1
	Fn241(m, 0, d, c, jM+522672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	aE = d
ci:
	if aE == 0 {
		goto cj
	}
	d4 = aE + -1
	b4 = d4 + aD
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if jI == 57 {
		aE = d4
		goto ci
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	jK = jJ + 1
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(jK)
	d5 = d - aE
	if d5 == 0 {
		ac = d
		aF = y
		goto g
	}
	base.MemoryFill(m, aD+aE, int32(48), d5)
	ac = d
	aF = y
g:
	if uint32(c) < uint32(ac) {
		goto ch
	}
	d8 = ac
	d9 = aF
	goto G
cc:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto f
cj:
	if d != 0 {
		goto ck
	}
	b5 = 49
H:
	a7 = base.I32_extend16_s(y + 1)
	if a7 <= base.I32_extend16_s(G) {
		ac = d
		aF = a7
		goto g
	}
	if uint32(c) <= uint32(d) {
		ac = d
		aF = a7
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(aD+d))) = uint8(b5)
	ac = d + 1
	aF = a7
	goto g
ck:
	jL = 49
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(jL)
	d6 = 48
	d7 = d + -1
	if d7 == 0 {
		b5 = d6
		goto H
	}
	base.MemoryFill(m, b+45, int32(48), d7)
	b5 = d6
	goto H
h:
	goto m
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto h
I:
	*(*uint16)(unsafe.Add(a, uint32(av)+8)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(av))) = aG
	goto h
cl:
	jU = m.G1
	Fn241(m, 0, ad, c, jU+522640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto h
bU:
	if uint32(d) <= uint32(c) {
		ee = d
		ef = y
		goto I
	}
	jT = m.G1
	Fn241(m, 0, d, c, jT+522672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	aH = d
cm:
	if aH == 0 {
		goto cn
	}
	ea = aH + -1
	b6 = ea + aG
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if jP == 57 {
		aH = ea
		goto cm
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	jR = jQ + 1
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(jR)
	eb = d - aH
	if eb == 0 {
		ad = d
		aI = y
		goto i
	}
	base.MemoryFill(m, aG+aH, int32(48), eb)
	ad = d
	aI = y
i:
	if uint32(c) < uint32(ad) {
		goto cl
	}
	ee = ad
	ef = aI
	goto I
bR:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto h
cn:
	if d != 0 {
		goto co
	}
	b7 = 49
J:
	a8 = base.I32_extend16_s(y + 1)
	if a8 <= base.I32_extend16_s(G) {
		ad = d
		aI = a8
		goto i
	}
	if uint32(c) <= uint32(d) {
		ad = d
		aI = a8
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(aG+d))) = uint8(b7)
	ad = d + 1
	aI = a8
	goto i
co:
	jS = 49
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(jS)
	ec = 48
	ed = d + -1
	if ed == 0 {
		b7 = ec
		goto J
	}
	base.MemoryFill(m, b+45, int32(48), ed)
	b7 = ec
	goto J
j:
	goto m
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto j
K:
	*(*uint16)(unsafe.Add(a, uint32(aw)+8)) = uint16(ek)
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8
	goto j
cp:
	j5 = m.G1
	Fn241(m, 0, ae, c, j5+522640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto j
bO:
	if uint32(F) <= uint32(c) {
		ej = F
		ek = y
		goto K
	}
	j4 = m.G1
	Fn241(m, 0, F, c, j4+522672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	aJ = F
cq:
	if aJ == 0 {
		goto cr
	}
	eh = aJ + -1
	b9 = eh + b8
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if j0 == 57 {
		aJ = eh
		goto cq
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	j2 = j1 + 1
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(j2)
	ei = F - aJ
	if ei == 0 {
		ae = F
		aK = y
		goto k
	}
	base.MemoryFill(m, b8+aJ, int32(48), ei)
	ae = F
	aK = y
k:
	if uint32(c) < uint32(ae) {
		goto cp
	}
	ej = ae
	ek = aK
	goto K
bL:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto j
cr:
	j3 = 49
	a9 = base.I32_extend16_s(y + 1)
	if a9 <= base.I32_extend16_s(G) {
		ae = F
		aK = a9
		goto k
	}
	if uint32(c) <= uint32(F) {
		ae = F
		aK = a9
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b+44))) = uint8(j3)
	ae = 1
	aK = a9
	goto k
a7:
	em = 1
	goto a8
a9:
	j9 = Fn2780(m, b+1248, (0-O)&65535)
	a = m.M
	goto ba
bb:
	kb = Fn2801(m, b+1248, eo&32767)
	a = m.M
	goto bc
c:
	aX = b + 44
	L = aV
	by = aW
	goto v
L:
	hi = m.G1
	Fn217(m, hi+75248, 53, hi+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	hh = m.G1
	Fn217(m, hh+75248, 53, hh+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	hg = m.G1
	Fn217(m, hg+75248, 53, hg+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	hf = m.G1
	Fn217(m, hf+75248, 53, hf+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	lO = m.G1
	bs = lO + 522496
	lP = m.G0
	e = lP - 32
	m.G0 = e
	if uint32(c) < uint32(I) {
		goto ct
	}
	if uint32(c) < uint32(x) {
		goto cu
	}
	lQ = m.G2
	bQ = base.I64_extend_i32_u(lQ+32) << 32
	if uint32(I) <= uint32(x) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bQ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ | base.I64_extend_i32_u(e+8)
	lR = m.G1
	Fn217(m, lR+1206, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	hd = 40
	lK = m.G1
	lL = m.G0
	he = 32
	Y = lL - he
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hd
	lM = m.G2
	iW = base.I64_extend_i32_u(lM+he) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = iW | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = iW | base.I64_extend_i32_u(Y+12)
	lN = m.G1
	Fn217(m, lN+1375, Y+16, lK+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	hc = 0
	c2 = 40
	lD = m.G1
	c3 = lD + 521740
	lE = m.G0
	r = lE - 32
	m.G0 = r
	if uint32(c2) < uint32(B) {
		goto cy
	}
	lF = m.G2
	bP = base.I64_extend_i32_u(lF+32) << 32
	if uint32(hc) <= uint32(B) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = hc
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bP | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bP | base.I64_extend_i32_u(r+8)
	lG = m.G1
	Fn217(m, lG+1206, r+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	hb = 0
	c0 = 40
	lw = m.G1
	c1 = lw + 521740
	lx = m.G0
	q = lx - 32
	m.G0 = q
	if uint32(c0) < uint32(A) {
		goto cB
	}
	ly = m.G2
	bO = base.I64_extend_i32_u(ly+32) << 32
	if uint32(hb) <= uint32(A) {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = hb
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bO | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bO | base.I64_extend_i32_u(q+8)
	lz = m.G1
	Fn217(m, lz+1206, q+16, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	ha = 0
	cY = 40
	lp = m.G1
	cZ = lp + 521740
	lq = m.G0
	p = lq - 32
	m.G0 = p
	if uint32(cY) < uint32(z) {
		goto cE
	}
	lr = m.G2
	bN = base.I64_extend_i32_u(lr+32) << 32
	if uint32(ha) <= uint32(z) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bN | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bN | base.I64_extend_i32_u(p+8)
	ls = m.G1
	Fn217(m, ls+1206, p+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	g9 = 0
	cW = 40
	li = m.G1
	cX = li + 521740
	lj = m.G0
	o = lj - 32
	m.G0 = o
	if uint32(cW) < uint32(D) {
		goto cH
	}
	lk = m.G2
	bM = base.I64_extend_i32_u(lk+32) << 32
	if uint32(g9) <= uint32(D) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bM | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bM | base.I64_extend_i32_u(o+8)
	ll = m.G1
	Fn217(m, ll+1206, o+16, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	g8 = 0
	cU = 40
	lb = m.G1
	cV = lb + 521740
	lc = m.G0
	n = lc - 32
	m.G0 = n
	if uint32(cU) < uint32(H) {
		goto cK
	}
	ld = m.G2
	bL = base.I64_extend_i32_u(ld+32) << 32
	if uint32(g8) <= uint32(H) {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g8
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bL | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bL | base.I64_extend_i32_u(n+8)
	le = m.G1
	Fn217(m, le+1206, n+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	g6 = 40
	k7 = m.G1
	k8 = m.G0
	g7 = 32
	X = k8 - g7
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = g6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = g6
	k9 = m.G2
	iQ = base.I64_extend_i32_u(k9+g7) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = iQ | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = iQ | base.I64_extend_i32_u(X+12)
	la = m.G1
	Fn217(m, la+1375, X+16, k7+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	g5 = 0
	cS = 40
	k0 = m.G1
	cT = k0 + 521740
	k1 = m.G0
	l = k1 - 32
	m.G0 = l
	if uint32(cS) < uint32(U) {
		goto cN
	}
	k2 = m.G2
	bK = base.I64_extend_i32_u(k2+32) << 32
	if uint32(g5) <= uint32(U) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bK | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bK | base.I64_extend_i32_u(l+8)
	k3 = m.G1
	Fn217(m, k3+1206, l+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	g3 = 40
	kW = m.G1
	kX = m.G0
	g4 = 32
	W = kX - g4
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = g3
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = g3
	kY = m.G2
	iO = base.I64_extend_i32_u(kY+g4) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = iO | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = iO | base.I64_extend_i32_u(W+12)
	kZ = m.G1
	Fn217(m, kZ+1375, W+16, kW+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	g2 = 0
	cQ = 40
	kP = m.G1
	cR = kP + 521740
	kQ = m.G0
	k = kQ - 32
	m.G0 = k
	if uint32(cQ) < uint32(w) {
		goto cQ
	}
	kR = m.G2
	bJ = base.I64_extend_i32_u(kR+32) << 32
	if uint32(g2) <= uint32(w) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bJ | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bJ | base.I64_extend_i32_u(k+8)
	kS = m.G1
	Fn217(m, kS+1206, k+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	g1 = 0
	cO = 40
	kI = m.G1
	cP = kI + 521740
	kJ = m.G0
	j = kJ - 32
	m.G0 = j
	if uint32(cO) < uint32(S) {
		goto cS
	}
	kK = m.G2
	bI = base.I64_extend_i32_u(kK+32) << 32
	if uint32(g1) <= uint32(S) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bI | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bI | base.I64_extend_i32_u(j+8)
	kL = m.G1
	Fn217(m, kL+1206, j+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	g0 = m.G1
	Fn217(m, g0+75221, 55, g0+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	gZ = 0
	cM = 40
	kB = m.G1
	cN = kB + 521740
	kC = m.G0
	i = kC - 32
	m.G0 = i
	if uint32(cM) < uint32(R) {
		goto cU
	}
	kD = m.G2
	bH = base.I64_extend_i32_u(kD+32) << 32
	if uint32(gZ) <= uint32(R) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bH | base.I64_extend_i32_u(i+8)
	kE = m.G1
	Fn217(m, kE+1206, i+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	eq = (int32(uint32(cc)>>2) + 1) & 2147483646
	ib = 0
	ax = b + 1732 + cb
cW:
	er = ax + 4
	ic = 32
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(er))))
	id = ib<<(uint(ic)%64) | mV
	bC = 1000000000
	ie = base.I64_div_u_s(id, bC)
	*(*uint32)(unsafe.Add(a, uint32(er))) = uint32(ie)
	mW = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	ig = (id-ie*bC)<<(uint(ic)%64) | mW
	ih = base.I64_div_u_s(ig, bC)
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(ih)
	ii = ig - ih*bC
	es = eq + -2
	if es != 0 {
		eq = es
		ib = ii
		ax = ax + -8
		goto cW
	}
	if cc&4 != 0 {
		goto x
	}
	ij = ii
	et = ax
	goto bg
bj:
	a4 = base.I64_extend_i32_u(ev)
	ce = S << 2
	cf = ce + -4
	if cf != 0 {
		goto cX
	}
	ir = 0
	ez = b + 1740 + ce
cY:
	eA = ez + -4
	m1 = int64(*(*uint32)(unsafe.Add(a, uint32(eA))))
	m2 = base.I64_div_u_s(ir<<32|m1, a4)
	*(*uint32)(unsafe.Add(a, uint32(eA))) = uint32(m2)
cZ:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+1900))
	cg = ke
	goto bk
cX:
	ik = 0
	ay = ce + (b + 1740) + -8
	ew = (int32(uint32(cf)>>2) + 1) & 2147483646
c0:
	ex = ay + 4
	il = 32
	mZ = int64(*(*uint32)(unsafe.Add(a, uint32(ex))))
	im = ik<<(uint(il)%64) | mZ
	in = base.I64_div_u_s(im, a4)
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(in)
	m0 = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	io = (im-in*a4)<<(uint(il)%64) | m0
	ip = base.I64_div_u_s(io, a4)
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(ip)
	iq = io - ip*a4
	ey = ew + -2
	if ey != 0 {
		ik = iq
		ay = ay + -8
		ew = ey
		goto c0
	}
	if cf&4 != 0 {
		goto cZ
	}
	ir = iq
	ez = ay
	goto cY
bl:
	w = cg
	goto bm
bo:
	eB = 0
	if w == 1 {
		eM = eB
		eN = eB
		goto c1
	}
	eC = 0
	aM = b + 1740
	ba = b + 1080
	eD = eC
	eE = eC
c2:
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	kf = *(*int32)(unsafe.Add(a, uint32(aM)))
	ch = eF + kf
	eG = ch + eE&1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	eH = 4
	eI = aM + eH
	eJ = *(*int32)(unsafe.Add(a, uint32(ba+eH)))
	kg = *(*int32)(unsafe.Add(a, uint32(eI)))
	ci = eJ + kg
	eK = ci + (base.B2i32(uint32(ch) < uint32(eF)) | base.B2i32(uint32(eG) < uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK
	cj = base.B2i32(uint32(ci) < uint32(eJ)) | base.B2i32(uint32(eK) < uint32(ci))
	eL = 8
	ck = eD + 2
	if w&62 != ck {
		aM = aM + eL
		ba = ba + eL
		eD = ck
		eE = cj
		goto c2
	}
	if w&1 == 0 {
		goto c3
	}
	eM = ck
	eN = cj
c1:
	eO = eM << 2
	eP = b + 1740 + eO
	eQ = *(*int32)(unsafe.Add(a, uint32(b+1080+eO)))
	kh = *(*int32)(unsafe.Add(a, uint32(eP)))
	cl = eQ + kh
	eR = cl + eN
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR
	if uint32(cl) < uint32(eQ) {
		goto P
	}
	if !(uint32(eR) < uint32(cl)) {
		az = w
		goto l
	}
P:
	if w == 40 {
		goto cP
	}
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(b+1740+w<<2))) = eS
	az = w + eS
	goto l
c3:
	if cj == 0 {
		az = w
		goto l
	}
	goto P
bp:
	U = az
	goto bq
y:
	bd = T
	C = aL + 1
	goto z
bt:
	eX = 2
	eY = T << (uint(eX) % 32)
	eZ = eY + -4
	e0 = int32(uint32(eZ)>>(uint(eX)%32)) + 1
	e1 = e0 & 3
	if 12 <= uint32(eZ) {
		goto c4
	}
	ix = 0
	e8 = b + 1080
c5:
	iy = ix
	bc = e8
	e9 = e1 << 2
c6:
	m7 = int64(*(*uint32)(unsafe.Add(a, uint32(bc))))
	iz = m7*10 + iy
	*(*uint32)(unsafe.Add(a, uint32(bc))) = uint32(iz)
	iA = int64(uint64(iz) >> 32)
	fa = e9 + -4
	if fa != 0 {
		iy = iA
		bc = bc + 4
		e9 = fa
		goto c6
	}
	dn = iA
c7:
	if dn == 0 {
		cm = T
		goto c8
	}
	if T == 40 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b+1080+eY))) = base.I32_wrap_i64(dn)
	cm = T + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = cm
	bd = cm
	C = aL
	goto z
c4:
	is = 0
	af = b + 1080
	e2 = e0 & 2147483644
c9:
	m3 = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	bD = 10
	it = m3*bD + is
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(it)
	e3 = af + 4
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(e3))))
	bE = 32
	iu = m4*bD + int64(uint64(it)>>(uint(bE)%64))
	*(*uint32)(unsafe.Add(a, uint32(e3))) = uint32(iu)
	e4 = af + 8
	m5 = int64(*(*uint32)(unsafe.Add(a, uint32(e4))))
	iv = m5*bD + int64(uint64(iu)>>(uint(bE)%64))
	*(*uint32)(unsafe.Add(a, uint32(e4))) = uint32(iv)
	e5 = af + 12
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(e5))))
	iw = m6*bD + int64(uint64(iv)>>(uint(bE)%64))
	*(*uint32)(unsafe.Add(a, uint32(e5))) = uint32(iw)
	dm = int64(uint64(iw) >> (uint(bE) % 64))
	e6 = af + 16
	e7 = e2 + -4
	if e7 != 0 {
		is = dm
		af = e6
		e2 = e7
		goto c9
	}
	if e1 == 0 {
		dn = dm
		goto c7
	}
	ix = dm
	e8 = e6
	goto c5
bx:
	fb = b + 1412
	cn = b + 1248
	co = 164
	base.MemoryCopy(m, fb, cn, co)
	fc = Fn2780(m, fb, 1)
	a = m.M
	fd = b + 1576
	base.MemoryCopy(m, fd, cn, co)
	fe = Fn2780(m, fd, 2)
	a = m.M
	ff = b + 1740
	base.MemoryCopy(m, ff, cn, co)
	fg = Fn2780(m, ff, 3)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(fc)+160))
	fi = *(*int32)(unsafe.Add(a, uint32(fe)+160))
	fj = *(*int32)(unsafe.Add(a, uint32(fg)+160))
	H = bd
	I = 0
da:
	if 41 <= uint32(H) {
		goto cJ
	}
	fk = I + 1
	bf = 0
db:
	if H<<2 == bf {
		goto dc
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b+1080+bf)))
	if kj == 0 {
		bf = bf + 4
		goto db
	}
	if uint32(fj) < uint32(H) {
		goto dd
	}
	D = fj
de:
	if 41 <= uint32(D) {
		goto cG
	}
	bg = D << 2
df:
	if bg == 0 {
		goto dg
	}
	fl = bg + -4
	fm = *(*int32)(unsafe.Add(a, uint32(fl+(b+1080))))
	fn = *(*int32)(unsafe.Add(a, uint32(b+1736+bg)))
	if fm == fn {
		bg = fl
		goto df
	}
	if uint32(fm) < uint32(fn) {
		bi = H
		cu = 0
		goto Q
	}
dg:
	fo = 1
	if D == fo {
		fA = 0
		fB = fo
		goto dh
	}
	fp = 1
	aN = b + 1080
	bh = b + 1740
	fq = 0
	fr = fp
di:
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	kk = *(*int32)(unsafe.Add(a, uint32(bh)))
	ft = -1
	cp = fs + (kk ^ ft)
	fu = cp + fr&1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu
	fv = 4
	fw = aN + fv
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	kl = *(*int32)(unsafe.Add(a, uint32(bh+fv)))
	cq = fx + (kl ^ ft)
	fy = cq + (base.B2i32(uint32(cp) < uint32(fs)) | base.B2i32(uint32(fu) < uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy
	cr = base.B2i32(uint32(cq) < uint32(fx)) | base.B2i32(uint32(fy) < uint32(cq))
	fz = 8
	cs = fq + 2
	if D&62 != cs {
		aN = aN + fz
		bh = bh + fz
		fq = cs
		fr = cr
		goto di
	}
	if D&fp == 0 {
		goto dj
	}
	fA = cs
	fB = cr
dh:
	fC = fA << 2
	fD = b + 1080 + fC
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	km = *(*int32)(unsafe.Add(a, uint32(fg+fC)))
	ct = fE + (km ^ -1)
	fF = ct + fB
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF
	if uint32(ct) < uint32(fE) {
		goto n
	}
	if uint32(fF) < uint32(ct) {
		goto n
	}
	goto L
bv:
	x = base.I32_extend16_s(C - G)
	goto bw
dc:
	if uint32(c) < uint32(x) {
		goto cs
	}
	if x == I {
		aV = x
		aW = C
		goto c
	}
	gY = x - I
	if gY == 0 {
		aV = x
		aW = C
		goto c
	}
	base.MemoryFill(m, b+44+I, int32(48), gY)
	aV = x
	aW = C
	goto c
dk:
	kx = m.G1
	ky = m.G0
	gX = 32
	V = ky - gX
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	kz = m.G2
	iK = base.I64_extend_i32_u(kz+gX) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = iK | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = iK | base.I64_extend_i32_u(V+12)
	kA = m.G1
	Fn217(m, kA+1375, V+16, kx+522480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	c4 = aR
	c5 = 0
	t = x
	goto by
dd:
	D = H
	goto de
Q:
	if uint32(fi) < uint32(bi) {
		goto dm
	}
	z = fi
dn:
	if 41 <= uint32(z) {
		goto cD
	}
	bj = z << 2
do:
	if bj == 0 {
		goto R
	}
	fG = bj + -4
	fH = *(*int32)(unsafe.Add(a, uint32(fG+(b+1080))))
	fI = *(*int32)(unsafe.Add(a, uint32(b+1572+bj)))
	if fH == fI {
		bj = fG
		goto do
	}
	if uint32(fI) <= uint32(fH) {
		goto R
	}
	bl = bi
	cA = cu
dp:
	if uint32(fh) < uint32(bl) {
		goto dq
	}
	A = fh
dr:
	if 41 <= uint32(A) {
		goto cA
	}
	bm = A << 2
ds:
	if bm == 0 {
		goto S
	}
	f1 = bm + -4
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+(b+1080))))
	f3 = *(*int32)(unsafe.Add(a, uint32(b+1408+bm)))
	if f2 == f3 {
		bm = f1
		goto ds
	}
	if uint32(f3) <= uint32(f2) {
		goto S
	}
	cG = cA
	bo = bl
dt:
	if uint32(K) < uint32(bo) {
		goto du
	}
	B = K
dv:
	if 41 <= uint32(B) {
		goto cx
	}
	bp = B << 2
dw:
	if bp == 0 {
		goto T
	}
	gm = bp + -4
	gn = *(*int32)(unsafe.Add(a, uint32(gm+(b+1080))))
	gp = *(*int32)(unsafe.Add(a, uint32(b+1244+bp)))
	if gn == gp {
		bp = gm
		goto dw
	}
	if uint32(gp) <= uint32(gn) {
		goto T
	}
	aA = bo
	gI = cG
dx:
	if I == c {
		goto dk
	}
	kw = gI + 48
	*(*uint8)(unsafe.Add(a, uint32(b+44+I))) = uint8(kw)
	if aA != 0 {
		goto dy
	}
	aR = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = aR
	if fk != x {
		H = aR
		I = fk
		goto da
	}
	goto dl
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = D
	bi = D
	cu = 8
	goto Q
dj:
	if cr == 0 {
		goto L
	}
	goto n
dm:
	z = bi
	goto dn
R:
	if z == 0 {
		goto o
	}
	fJ = 1
	if z == fJ {
		fV = 0
		fW = fJ
		goto dz
	}
	fK = 1
	aO = b + 1080
	bk = b + 1576
	fL = 0
	fM = fK
dA:
	fN = *(*int32)(unsafe.Add(a, uint32(aO)))
	kn = *(*int32)(unsafe.Add(a, uint32(bk)))
	fO = -1
	cv = fN + (kn ^ fO)
	fP = cv + fM&1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fP
	fQ = 4
	fR = aO + fQ
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ko = *(*int32)(unsafe.Add(a, uint32(bk+fQ)))
	cw = fS + (ko ^ fO)
	fT = cw + (base.B2i32(uint32(cv) < uint32(fN)) | base.B2i32(uint32(fP) < uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT
	cx = base.B2i32(uint32(cw) < uint32(fS)) | base.B2i32(uint32(fT) < uint32(cw))
	fU = 8
	cy = fL + 2
	if z&62 != cy {
		aO = aO + fU
		bk = bk + fU
		fL = cy
		fM = cx
		goto dA
	}
	if z&fK == 0 {
		goto dB
	}
	fV = cy
	fW = cx
dz:
	fX = fV << 2
	fY = b + 1080 + fX
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	kp = *(*int32)(unsafe.Add(a, uint32(fe+fX)))
	cz = fZ + (kp ^ -1)
	f0 = cz + fW
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0
	if uint32(cz) < uint32(fZ) {
		goto o
	}
	if !(uint32(f0) < uint32(cz)) {
		goto M
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = z
	bl = z
	cA = cu | 4
	goto dp
dB:
	if cx == 0 {
		goto M
	}
	goto o
dq:
	A = bl
	goto dr
S:
	if A == 0 {
		goto p
	}
	f4 = 1
	if A == f4 {
		gg = 0
		gh = f4
		goto dC
	}
	f5 = 1
	aP = b + 1080
	bn = b + 1412
	f6 = 0
	f7 = f5
dD:
	f8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	kq = *(*int32)(unsafe.Add(a, uint32(bn)))
	f9 = -1
	cB = f8 + (kq ^ f9)
	ga = cB + f7&1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ga
	gb = 4
	gc = aP + gb
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	kr = *(*int32)(unsafe.Add(a, uint32(bn+gb)))
	cC = gd + (kr ^ f9)
	ge = cC + (base.B2i32(uint32(cB) < uint32(f8)) | base.B2i32(uint32(ga) < uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge
	cD = base.B2i32(uint32(cC) < uint32(gd)) | base.B2i32(uint32(ge) < uint32(cC))
	gf = 8
	cE = f6 + 2
	if A&62 != cE {
		aP = aP + gf
		bn = bn + gf
		f6 = cE
		f7 = cD
		goto dD
	}
	if A&f5 == 0 {
		goto dE
	}
	gg = cE
	gh = cD
dC:
	gi = gg << 2
	gj = b + 1080 + gi
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ks = *(*int32)(unsafe.Add(a, uint32(fc+gi)))
	cF = gk + (ks ^ -1)
	gl = cF + gh
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl
	if uint32(cF) < uint32(gk) {
		goto p
	}
	if !(uint32(gl) < uint32(cF)) {
		goto N
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = A
	cG = cA + 2
	bo = A
	goto dt
dE:
	if cD == 0 {
		goto N
	}
	goto p
du:
	B = bo
	goto dv
T:
	if B == 0 {
		goto q
	}
	gq = 1
	if B == gq {
		gC = 0
		gD = gq
		goto dF
	}
	gr = 1
	aQ = b + 1080
	bq = b + 1248
	gs = 0
	gt = gr
dG:
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kt = *(*int32)(unsafe.Add(a, uint32(bq)))
	gv = -1
	cH = gu + (kt ^ gv)
	gw = cH + gt&1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw
	gx = 4
	gy = aQ + gx
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	ku = *(*int32)(unsafe.Add(a, uint32(bq+gx)))
	cI = gz + (ku ^ gv)
	gA = cI + (base.B2i32(uint32(cH) < uint32(gu)) | base.B2i32(uint32(gw) < uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA
	cJ = base.B2i32(uint32(cI) < uint32(gz)) | base.B2i32(uint32(gA) < uint32(cI))
	gB = 8
	cK = gs + 2
	if B&62 != cK {
		aQ = aQ + gB
		bq = bq + gB
		gs = cK
		gt = cJ
		goto dG
	}
	if B&gr == 0 {
		goto dH
	}
	gC = cK
	gD = cJ
dF:
	gE = gC << 2
	gF = b + 1080 + gE
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	kv = *(*int32)(unsafe.Add(a, uint32(b+1248+gE)))
	cL = gG + (kv ^ -1)
	gH = cL + gD
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH
	if uint32(cL) < uint32(gG) {
		goto q
	}
	if !(uint32(gH) < uint32(cL)) {
		goto O
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = B
	aA = B
	gI = cG + 1
	goto dx
dH:
	if cJ == 0 {
		goto O
	}
	goto q
dy:
	gJ = 2
	gK = aA << (uint(gJ) % 32)
	gL = gK + -4
	gM = int32(uint32(gL)>>(uint(gJ)%32)) + 1
	gN = gM & 3
	if 12 <= uint32(gL) {
		goto dI
	}
	iG = 0
	gU = b + 1080
dJ:
	iH = iG
	br = gU
	gV = gN << 2
dK:
	nc = int64(*(*uint32)(unsafe.Add(a, uint32(br))))
	iI = nc*10 + iH
	*(*uint32)(unsafe.Add(a, uint32(br))) = uint32(iI)
	iJ = int64(uint64(iI) >> 32)
	gW = gV + -4
	if gW != 0 {
		iH = iJ
		br = br + 4
		gV = gW
		goto dK
	}
	dp = iJ
dL:
	if dp == 0 {
		aR = aA
		goto U
	}
	if aA == 40 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b+1080+gK))) = base.I32_wrap_i64(dp)
	aR = aA + 1
	goto U
dI:
	iB = 0
	ag = b + 1080
	gO = gM & 2147483644
dM:
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	bF = 10
	iC = m8*bF + iB
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(iC)
	gP = ag + 4
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(gP))))
	bG = 32
	iD = m9*bF + int64(uint64(iC)>>(uint(bG)%64))
	*(*uint32)(unsafe.Add(a, uint32(gP))) = uint32(iD)
	gQ = ag + 8
	na = int64(*(*uint32)(unsafe.Add(a, uint32(gQ))))
	iE = na*bF + int64(uint64(iD)>>(uint(bG)%64))
	*(*uint32)(unsafe.Add(a, uint32(gQ))) = uint32(iE)
	gR = ag + 12
	nb = int64(*(*uint32)(unsafe.Add(a, uint32(gR))))
	iF = nb*bF + int64(uint64(iE)>>(uint(bG)%64))
	*(*uint32)(unsafe.Add(a, uint32(gR))) = uint32(iF)
	do = int64(uint64(iF) >> (uint(bG) % 64))
	gS = ag + 16
	gT = gO + -4
	if gT != 0 {
		iB = do
		ag = gS
		gO = gT
		goto dM
	}
	if gN == 0 {
		dp = do
		goto dL
	}
	iG = do
	gU = gS
	goto dJ
cV:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cM
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bH | base.I64_extend_i32_u(i+8)
	kH = m.G1
	Fn217(m, kH+1881, i+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cM
	kF = m.G2
	iL = base.I64_extend_i32_u(kF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = iL | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iL | base.I64_extend_i32_u(i+8)
	kG = m.G1
	Fn217(m, kG+1881, i+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cO
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bI | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bI | base.I64_extend_i32_u(j+8)
	kO = m.G1
	Fn217(m, kO+1881, j+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cO
	kM = m.G2
	iM = base.I64_extend_i32_u(kM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = iM | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = iM | base.I64_extend_i32_u(j+8)
	kN = m.G1
	Fn217(m, kN+1881, j+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cQ
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bJ | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bJ | base.I64_extend_i32_u(k+8)
	kV = m.G1
	Fn217(m, kV+1881, k+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cQ
	kT = m.G2
	iN = base.I64_extend_i32_u(kT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iN | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iN | base.I64_extend_i32_u(k+8)
	kU = m.G1
	Fn217(m, kU+1881, k+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cS
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bK | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bK | base.I64_extend_i32_u(l+8)
	k6 = m.G1
	Fn217(m, k6+1881, l+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cS
	k4 = m.G2
	iP = base.I64_extend_i32_u(k4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = iP | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = iP | base.I64_extend_i32_u(l+8)
	k5 = m.G1
	Fn217(m, k5+1881, l+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cU
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bL | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bL | base.I64_extend_i32_u(n+8)
	lh = m.G1
	Fn217(m, lh+1881, n+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cU
	lf = m.G2
	iR = base.I64_extend_i32_u(lf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iR | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = iR | base.I64_extend_i32_u(n+8)
	lg = m.G1
	Fn217(m, lg+1881, n+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cW
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bM | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bM | base.I64_extend_i32_u(o+8)
	lo = m.G1
	Fn217(m, lo+1881, o+16, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cW
	lm = m.G2
	iS = base.I64_extend_i32_u(lm+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iS | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iS | base.I64_extend_i32_u(o+8)
	ln = m.G1
	Fn217(m, ln+1881, o+16, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bN | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bN | base.I64_extend_i32_u(p+8)
	lv = m.G1
	Fn217(m, lv+1881, p+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cY
	lt = m.G2
	iT = base.I64_extend_i32_u(lt+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = iT | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = iT | base.I64_extend_i32_u(p+8)
	lu = m.G1
	Fn217(m, lu+1881, p+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bO | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bO | base.I64_extend_i32_u(q+8)
	lC = m.G1
	Fn217(m, lC+1881, q+16, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c0
	lA = m.G2
	iU = base.I64_extend_i32_u(lA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = iU | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = iU | base.I64_extend_i32_u(q+8)
	lB = m.G1
	Fn217(m, lB+1881, q+16, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bP | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bP | base.I64_extend_i32_u(r+8)
	lJ = m.G1
	Fn217(m, lJ+1881, r+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c2
	lH = m.G2
	iV = base.I64_extend_i32_u(lH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = iV | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = iV | base.I64_extend_i32_u(r+8)
	lI = m.G1
	Fn217(m, lI+1881, r+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bQ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ | base.I64_extend_i32_u(e+8)
	lW = m.G1
	Fn217(m, lW+1881, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	lU = m.G2
	iY = base.I64_extend_i32_u(lU+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iY | base.I64_extend_i32_u(e+8)
	lV = m.G1
	Fn217(m, lV+1881, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	lS = m.G2
	iX = base.I64_extend_i32_u(lS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iX | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iX | base.I64_extend_i32_u(e+8)
	lT = m.G1
	Fn217(m, lT+1824, e+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	hE = 0
	dc = 40
	mn = m.G1
	dd = mn + 521740
	mo = m.G0
	s = mo - 32
	m.G0 = s
	if uint32(dc) < uint32(Z) {
		goto dN
	}
	mp = m.G2
	bU = base.I64_extend_i32_u(mp+32) << 32
	if uint32(hE) <= uint32(Z) {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bU | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bU | base.I64_extend_i32_u(s+8)
	mq = m.G1
	Fn217(m, mq+1206, s+16, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	hC = 40
	mj = m.G1
	mk = m.G0
	hD = 32
	ab = mk - hD
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = hC
	ml = m.G2
	jb = base.I64_extend_i32_u(ml+hD) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = jb | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = jb | base.I64_extend_i32_u(ab+12)
	mm = m.G1
	Fn217(m, mm+1375, ab+16, mj+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	iZ = 0
	ah = b + 1248
	ho = hm & 2147483644
dQ:
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	bR = 5
	i0 = nd*bR + iZ
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(i0)
	hp = ah + 4
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(hp))))
	bS = 32
	i1 = ne*bR + int64(uint64(i0)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(hp))) = uint32(i1)
	hq = ah + 8
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(hq))))
	i2 = nf*bR + int64(uint64(i1)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(hq))) = uint32(i2)
	hr = ah + 12
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(hr))))
	i3 = ng*bR + int64(uint64(i2)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(hr))) = uint32(i3)
	dq = int64(uint64(i3) >> (uint(bS) % 64))
	hs = ah + 16
	ht = ho + -4
	if ht != 0 {
		iZ = dq
		ah = hs
		ho = ht
		goto dQ
	}
	if hn == 0 {
		dr = dq
		goto bC
	}
	i4 = dq
	hu = hs
	goto bA
bD:
	if K == 40 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b+1248+hk))) = base.I32_wrap_i64(dr)
	aS = K + 1
	goto A
bE:
	Z = c4
	goto bF
dR:
	if c5 != 0 {
		da = 49
		goto V
	}
	mi = 49
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(mi)
	hA = 48
	hB = t + -1
	if hB == 0 {
		da = hA
		goto V
	}
	base.MemoryFill(m, b+45, int32(48), hB)
	da = hA
V:
	db = C + 1
	if be < G {
		E = t
		ai = db
		goto b
	}
	if uint32(c) <= uint32(t) {
		E = t
		ai = db
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b+44+t))) = uint8(da)
	E = t + 1
	ai = db
	goto b
dS:
	bu = 0
	l9 = m.G1
	bv = l9 + 522448
	ma = m.G0
	f = ma - 32
	m.G0 = f
	if uint32(c) < uint32(bu) {
		goto dT
	}
	if uint32(c) < uint32(t) {
		goto dU
	}
	mb = m.G2
	bT = base.I64_extend_i32_u(mb+32) << 32
	if uint32(bu) <= uint32(t) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bT | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bT | base.I64_extend_i32_u(f+8)
	mc = m.G1
	Fn217(m, mc+1206, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	l5 = m.G1
	l6 = m.G0
	hz = 32
	aa = l6 - hz
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = c8
	l7 = m.G2
	i8 = base.I64_extend_i32_u(l7+hz) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = i8 | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = i8 | base.I64_extend_i32_u(aa+12)
	l8 = m.G1
	Fn217(m, l8+1375, aa+16, l5+522432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if uint32(c) < uint32(t) {
		goto dS
	}
	aU = t
dX:
	if aU == 0 {
		goto dR
	}
	c9 = aU + -1
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c9+(b+44)))))
	if lY == 57 {
		aU = c9
		goto dX
	}
	hx = b + 44 + c9
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	l4 = lZ + 1
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(l4)
	hy = t - aU
	if hy == 0 {
		E = t
		ai = C
		goto b
	}
	base.MemoryFill(m, b+44+aU, int32(48), hy)
	E = t
	ai = C
	goto b
B:
	if c5 != 0 {
		aV = 0
		aW = C
		goto c
	}
	c8 = t + -1
	if uint32(c) <= uint32(c8) {
		goto dW
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(b+44+c8))))
	if lX&1 == 0 {
		E = t
		ai = C
		goto b
	}
	goto C
dV:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bT | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bT | base.I64_extend_i32_u(f+8)
	mh = m.G1
	Fn217(m, mh+1881, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	mf = m.G2
	ja = base.I64_extend_i32_u(mf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ja | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ja | base.I64_extend_i32_u(f+8)
	mg = m.G1
	Fn217(m, mg+1881, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	md = m.G2
	i9 = base.I64_extend_i32_u(md+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i9 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i9 | base.I64_extend_i32_u(f+8)
	me = m.G1
	Fn217(m, me+1824, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dc
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bU | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bU | base.I64_extend_i32_u(s+8)
	mt = m.G1
	Fn217(m, mt+1881, s+16, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dc
	mr = m.G2
	jc = base.I64_extend_i32_u(mr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jc | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jc | base.I64_extend_i32_u(s+8)
	ms = m.G1
	Fn217(m, ms+1881, s+16, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bV | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bV | base.I64_extend_i32_u(g+8)
	mC = m.G1
	Fn217(m, mC+1881, g+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	mA = m.G2
	je = base.I64_extend_i32_u(mA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = je | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = je | base.I64_extend_i32_u(g+8)
	mB = m.G1
	Fn217(m, mB+1881, g+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	my = m.G2
	jd = base.I64_extend_i32_u(my+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = jd | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = jd | base.I64_extend_i32_u(g+8)
	mz = m.G1
	Fn217(m, mz+1824, g+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	hG = hF
	goto aU
aV:
	hH = hF
	goto aW
aX:
	bz = hG
	goto aY
aZ:
	bA = 1
	goto a0
a1:
	hR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(hR)
	if l3&65535 != 0 {
		goto dY
	}
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = hS
	mO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = mO + 75031
	aj = bA
	ak = hS
	al = bz
	am = b + 1740
	goto a
a3:
	hQ = m.G1
	Fn296(m, hQ+76596, 31, hQ+522016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	hP = m.G1
	Fn296(m, hP+76563, 33, hP+522000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = dg
	mL = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+36)) = uint16(mL)
	aZ = 4
	goto e
a5:
	hO = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aY
	df = L - aY
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = df
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aX + aY
	mK = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = mK + 76200
	if uint32(df) < uint32(N) {
		goto dZ
	}
	aZ = 3
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	mI = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(mI)
	mJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = mJ + 76200
	dg = N
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aX
	hJ = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hJ)
	hK = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hK)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hJ
	mH = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mH + 75032
	hL = hK - de
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hL
	hM = 3
	if uint32(N) <= uint32(L) {
		aZ = hM
		goto e
	}
	hN = N - L
	if uint32(hN) <= uint32(hL) {
		aZ = hM
		goto e
	}
	dg = hN + de
	goto r
dZ:
	dg = N - df
	goto r
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+1756)) = N
	mP = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1752)) = uint16(mP)
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = 2
	mQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = mQ + 75032
	aj = bA
	ak = hR
	al = bz
	am = b + 1740
	goto a
}
func Fn1295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, gD, q, dI, cQ, dJ, dK, dL, gE, bL, H, x, b, cR, I, y int32
	var J, r, c, s, t, u, v, p, k, l, n, w, h, i, ci, cS int32
	var z, A, B, C, D, E, F, S, gF, e, cT, dM, dN, K, gG, gH int32
	var gI, dO, gJ, gK, cU, cj, gL, gM, cV, gN, gO, gP, dP, gQ, dQ, dR int32
	var j, gR, gS, gT, bM, gU, gV, gW, dS, gX, ck, gY, gZ, g0, g1, g2 int32
	var dT, g3, dU, L, g4, g5, g6, dV, g7, g8, g9, ha, hb, cl, dW, dX int32
	var dY, dZ, hc, d0, bu, cm, hd, he, hf, d1, d2, d3, hg, d4, hh, hi int32
	var d5, bv, cn, hj, hk, hl, d6, co, bN, cp, d7, d8, cW, hm, hn, ho int32
	var d9, hp, hq, hr, hs, ea, ht, hu, hv, hw, hx, bO, eb, hy, hz, bP int32
	var cq, cr, cs, ct, cu, cv, ec, ed, hA, ee, hB, hC, ef, hD, hE, hF int32
	var hG, hH, hI, eg, P, hJ, cw, cx, Q, hK, cy, aJ, R, hL, hM, eh int32
	var ei, cz, cX, cA, cY, ej, hN, hO, hP, hQ, hR, hS, ek, el, a0, hT int32
	var bQ, cZ, c0, hU, hV, em, cB, hW, hX, hY, hZ, h0, en, h1, eo, N int32
	var h2, h3, d, ep, eq, h4, h5, h6, h7, h8, h9, ia, ib, ic, cC, id int32
	var bR, ie, ig, ih, ii, ij, cD, ik, bS, il, im, in, a1, c1, er, es int32
	var a2, bw, et, eu, ev, ew, io, c2, cE, ex, c3, ey, ez, eA, cF, c4 int32
	var ip, iq, ir, a3, is, c5, eB, bT, c6, c7, eC, bx, eD, eE, eF, it int32
	var eG, cG, iu, cH, eH, eI, eJ, eK, iv, a4, c8, eL, c9, eM, iw, eN int32
	var da, db, ix, iy, iz, iA, iB, dc, dd, iC, bU, eO, eP, eQ, by, de int32
	var eR, eS, aP, iD, bz, eT, eU, eV, eW, iE, df, cI, eX, dg, eY, eZ int32
	var e0, cJ, dh, iF, iG, iH, a5, iI, e1, e2, e3, bV, di, dj, e4, iJ int32
	var bA, e5, e6, e7, iK, e8, bW, iL, cK, e9, fa, fb, fc, iM, a6, dk int32
	var fd, dl, fe, iN, ff, dm, dn, iO, iP, iQ, iR, iS, do, dp, iT, fg int32
	var fh, fi, bX, bY, fj, iU, iV, dq, dr, fk, fl, iW, iX, fm, fn, fo int32
	var bZ, fp, fq, fr, bB, ds, fs, ft, b0, b1, fu, fv, fw, fx, fy, iY int32
	var dt, fz, fA, cL, iZ, b2, fB, du, i0, fC, cM, i1, i2, i3, i4, i5 int32
	var fD, i6, fE, O, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, a7, bC int32
	var bD, bE, bF, bG, bH, fF, fG, jh, ji, fH, fI, fJ, b3, jj, cN, dv int32
	var dw, dx, dy, dz, dA, dB, fK, fL, b4, b5, bI, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, dC, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, f, a8, o, aQ, aK, aR, aL, g, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, aM, aS, aT, aU, aN, aV, aW, aO int32
	var bm, bn, bo, bp, bq, br, bs, aX, gr, gs, jk, bJ, dD, gt, jl, jm int32
	var jn, gu, gv, jo, jp, jq, gw, gx, dE, dF, jr, gy int32
	var gz, G, T, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, cO int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int64
	var jU, jV, jW, jX, cP, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, bK, kc, dG, dH, cg, ch, aG, aH, aI, gA, gB, gC, aY int64
	var bt, aZ, kd, ke, kf int64
	U = 0
	gz = 0
	gD = m.G0
	q = gD - 336
	m.G0 = q
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	if uint32(cQ) < uint32(dK) {
		goto R
	}
	dL = dK
S:
	if uint32(dL) <= uint32(dI) {
		dE = l0
		dF = q
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = 4
	H = l0
	x = l1
	b = q
	cR = dI
	I = cQ
	y = dJ
	J = gE
	r = q + 189
	c = q + 296
	s = q + 221
	t = q + 69
	u = q + 285
	v = q + 157
	p = q + 120 | bL
	k = q + 288 | bL
	l = q + 256 | bL
	n = q + 325
	w = q + 117
	h = q + 40 | bL
	i = q + 80 | bL
	ci = U
	cS = U
	z = U
	A = U
	B = U
	G = gz
	C = U
	D = U
	E = U
	F = U
	S = U
	T = gz
T:
	gF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = *(*int32)(unsafe.Add(a, uint32(gF+cR<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		dN = cT
		goto U
	}
	dM = cT + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	dN = dM
U:
	K = cR + 1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+87)))
	if gH&32 != 0 {
		goto V
	}
	gI = m.G14
	dO = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < dO {
		cU = dN
		goto W
	}
	gJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dO + 1
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = gK
W:
	if 1073741823 < cU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
X:
	cj = m.Env.Malloc(m, int32(8))
	a = m.M
	if cj == 0 {
		goto Y
	}
	gL = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(cj))) = e
	gM = m.G1
	dX = cj
	dY = gM + 526372
Z:
	dZ = 0
	f = H
	a8 = x
	o = b
	aQ = K
	aK = I
	aR = y
	aL = e
	g = J
	a9 = r
	ba = c
	bb = s
	bc = t
	bd = u
	be = v
	bf = p
	bg = k
	bh = l
	bi = n
	bj = w
	bk = h
	bl = i
	aM = -2
	aS = dX
	aT = dY
	aU = dZ
	aN = ci
	aV = dZ
	aW = 1
	aY = 0
	aO = cS
	bm = z
	bn = A
	bo = B
	bt = G
	bp = C
	bq = D
	br = E
	bs = F
	aX = S
	aZ = T
c:
	gr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gr {
		goto r
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs
	if gs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
r:
	if aM != -2 {
		goto aa
	}
	kd = *(*int64)(unsafe.Add(a, uint32(g)))
	if kd == 0 {
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if jk == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dD == 0 {
		goto ab
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gt == 0 {
		goto ac
	}
	m.T0[gt].(func(*base.Module, int32))(m, dD)
	a = m.M
ac:
	jl = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if jl == 0 {
		goto b
	}
	m.Env.Free(m, dD)
	a = m.M
b:
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(o)+24)))
	*(*uint16)(unsafe.Add(a, uint32(g)+37)) = uint16(jo)
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+26)))
	*(*uint8)(unsafe.Add(a, uint32(g)+39)) = uint8(jp)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN<<8 | aU&255
	dE = f
	dF = o
q:
	*(*int32)(unsafe.Add(a, uint32(dE)+44)) = -2
	gy = dF
ad:
	m.G0 = gy + 336
	return
ae:
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	kf = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+29)) = kf
	jr = *(*int32)(unsafe.Add(a, uint32(o)+15))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jr
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = aN<<8 | aU&255
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aM
	gy = o
	goto ad
R:
	dL = cQ
	goto S
af:
	dE = f
	dF = o
	goto q
s:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	f = fO
	a8 = fP
	o = fQ
	aQ = fR
	aK = fS
	aR = fT
	aL = fU
	g = fV
	a9 = fW
	ba = fX
	bb = fY
	bc = fZ
	bd = f0
	be = f1
	bf = f2
	bg = f3
	bh = f4
	bi = f5
	bj = f6
	bk = f7
	bl = f8
	aM = f9
	aS = ga
	aT = gb
	aU = gd
	aN = ge
	aV = gf
	aW = gg
	aY = gA
	aO = gh
	bm = gi
	bn = gj
	bo = gk
	bt = gB
	bp = gl
	bq = gm
	br = gn
	bs = gp
	aX = gq
	aZ = gC
	goto c
a:
	dC = -2
	fM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fM {
		f = V
		a8 = W
		o = X
		aQ = Y
		aK = Z
		aR = aa
		aL = ab
		g = ac
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		bd = ah
		be = ai
		bf = aj
		bg = ak
		bh = al
		bi = am
		bj = an
		bk = ao
		bl = ap
		aM = dC
		aS = aq
		aT = ar
		aU = at
		aN = au
		aV = av
		aW = aw
		aY = aG
		aO = ax
		bm = ay
		bn = az
		bo = aA
		bt = aH
		bp = aB
		bq = aC
		br = aD
		bs = aE
		aX = aF
		aZ = aI
		goto c
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fN
	if fN != 0 {
		f = V
		a8 = W
		o = X
		aQ = Y
		aK = Z
		aR = aa
		aL = ab
		g = ac
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		bd = ah
		be = ai
		bf = aj
		bg = ak
		bh = al
		bi = am
		bj = an
		bk = ao
		bl = ap
		aM = dC
		aS = aq
		aT = ar
		aU = at
		aN = au
		aV = av
		aW = aw
		aY = aG
		aO = ax
		bm = ay
		bn = az
		bo = aA
		bt = aH
		bp = aB
		bq = aC
		br = aD
		bs = aE
		aX = aF
		aZ = aI
		goto c
	}
	fO = V
	fP = W
	fQ = X
	fR = Y
	fS = Z
	fT = aa
	fU = ab
	fV = ac
	fW = ad
	fX = ae
	fY = af
	fZ = ag
	f0 = ah
	f1 = ai
	f2 = aj
	f3 = ak
	f4 = al
	f5 = am
	f6 = an
	f7 = ao
	f8 = ap
	f9 = dC
	ga = aq
	gb = ar
	gc = as
	gd = at
	ge = au
	gf = av
	gg = aw
	gA = aG
	gh = ax
	gi = ay
	gj = az
	gk = aA
	gB = aH
	gl = aB
	gm = aC
	gn = aD
	gp = aE
	gq = aF
	gC = aI
	goto s
d:
	hT = m.G1
	bQ = m.Env.PyUnicode_FromStringAndSize(m, hT+42133, int32(3))
	a = m.M
	if bQ == 0 {
		goto ag
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = m.Env.PyDict_GetItemRef(m, e, bQ, b+256)
	a = m.M
	hU = base.B2i32(c0 < cZ)
	if c0 < cZ {
		goto ah
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c0 != 0 {
		goto ai
	}
	em = 0
aj:
	d = em
t:
	ep = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	if hU == 0 {
		goto ak
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(h4)
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(h5)
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+220)))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	jR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b4 = h8
	b5 = h7
	bI = ib
	b6 = h6
	b7 = h9
	cg = jR
	b8 = ia
	b9 = z
	ca = A
	cb = B
	ch = G
	cc = C
	cd = D
	ce = E
	cf = F
f:
	Fn979(m, b+40)
	a = m.M
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = p
	ak = k
	al = l
	am = n
	an = w
	ao = h
	ap = i
	aq = b4
	ar = b5
	as = j
	at = bI
	au = int32(uint32(bI) >> 8)
	av = b6
	aw = b7
	aG = cg
	ax = b8
	ay = b9
	az = ca
	aA = cb
	aH = ch
	aB = cc
	aC = cd
	aD = ce
	aE = cf
	aF = S
	aI = T
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483588
	if P == 0 {
		goto al
	}
	m.Env.Free(m, cx)
	a = m.M
al:
	if Q == 0 {
		goto am
	}
	m.Env.Free(m, aJ)
	a = m.M
am:
	if R == 0 {
		a0 = aJ
		goto d
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[0])))
	if 0 < hS {
		goto an
	}
	Fn224(m, R)
	a = m.M
	a0 = aJ
	goto d
ao:
	Fn194(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn194(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hP = m.G1
	hQ = m.G1
	Fn217(m, hQ+206009, 145, hP+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn194(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn194(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	hO = m.G1
	Fn225(m, b+296, hO+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	hN = m.G1
	Fn225(m, b+296, hN+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn193(m, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eg = 1
	P = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if P == 0 {
		cx = eg
		goto w
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j+40)))
	cw = m.Env.Malloc(m, P)
	a = m.M
	if cw == 0 {
		goto as
	}
	if P == 0 {
		cx = cw
		goto w
	}
	base.MemoryCopy(m, cw, hJ, P)
	cx = cw
w:
	Q = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if Q == 0 {
		aJ = eg
		goto x
	}
	hK = *(*int32)(unsafe.Add(a, uint32(j+52)))
	cy = m.Env.Malloc(m, Q)
	a = m.M
	if cy == 0 {
		goto ar
	}
	if Q == 0 {
		aJ = cy
		goto x
	}
	base.MemoryCopy(m, cy, hK, Q)
	aJ = cy
x:
	R = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if R == 0 {
		goto y
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[0])))
	if hM <= 0 {
		goto aq
	}
	eh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eh {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eh + 1
y:
	ei = 1
	if P == 0 {
		cX = ei
		goto z
	}
	cz = m.Env.Malloc(m, P)
	a = m.M
	if cz == 0 {
		goto ap
	}
	if P == 0 {
		cX = cz
		goto z
	}
	base.MemoryCopy(m, cz, cx, P)
	cX = cz
z:
	if Q == 0 {
		cY = ei
		goto A
	}
	cA = m.Env.Malloc(m, Q)
	a = m.M
	if cA == 0 {
		goto ao
	}
	if Q == 0 {
		cY = cA
		goto A
	}
	base.MemoryCopy(m, cA, aJ, Q)
	cY = cA
A:
	if R == 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= ej {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ej + 1
	goto j
ay:
	cW = m.G1
	jC = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = jC
	hm = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 335
	if hm != 2 {
		goto az
	}
	d9 = cW + 508628
aA:
	hp = *(*int32)(unsafe.Add(a, uint32(d9)))
	Fn960(m, b+288, e, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hq != 1 {
		goto aB
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(hr)
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(hs)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = p
	ak = k
	al = l
	am = n
	an = w
	ao = h
	ap = i
	aq = hv
	ar = hu
	as = j
	at = ea
	au = int32(uint32(ea) >> 8)
	av = ht
	aw = hw
	aG = jD
	ax = hx
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
B:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 == d3 {
		goto v
	}
	hg = m.Env.PyType_IsSubtype(m, d2, d3)
	a = m.M
	if hg != 0 {
		goto v
	}
	d4 = m.G1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[3]))))
	if hh != 3 {
		goto aC
	}
	d6 = d4 + 513660
aD:
	co = *(*int32)(unsafe.Add(a, uint32(d6)))
	bN = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741824 <= bN {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = bN + 1
	if bN == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
k:
	cp = m.Env.Malloc(m, int32(8))
	a = m.M
	if cp == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = 49
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp))) = d7 + 63562
	d8 = 0
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = p
	ak = k
	al = l
	am = n
	an = w
	ao = h
	ap = i
	aq = cp
	ar = d7 + 493472
	as = j
	at = d8
	au = ci
	av = d8
	aw = 1
	aG = 0
	ax = cS
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
aE:
	hc = m.G0
	d0 = 16
	bu = hc - d0
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 0
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cm + 514680
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cm + 67804
	hd = m.G2
	Fn196(m, b+288, cm+513620, hd+5, cm+40840, 19, bu+4)
	a = m.M
	m.G0 = bu + d0
	he = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if he != 0 {
		goto av
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d1 = hf
	goto B
V:
	cV = m.G1
	js = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = js
	gN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if gN != 2 {
		goto aF
	}
	dP = cV + 508612
aG:
	gQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dQ
	dR = m.Env.PyDict_GetItemRef(m, e, gQ, b+40)
	a = m.M
	if dR < dQ {
		goto aH
	}
	if dR == 0 {
		goto aI
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+87)))
	if gS&16 != 0 {
		goto ay
	}
	gT = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741824 <= bM {
		goto l
	}
	gU = m.G6
	*(*int32)(unsafe.Add(a, uint32(gU))) = bM + 1
	if bM == 1073741823 {
		goto l
	}
	gV = m.G6
	*(*int32)(unsafe.Add(a, uint32(gV))) = bM
	if bM != 0 {
		goto l
	}
	gW = m.G6
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
l:
	dS = m.G1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[3]))))
	if gX != 3 {
		goto aE
	}
	d1 = dS + 513660
	goto B
aF:
	gO = m.G1
	gP = Fn272(m, gO+508608, b+288)
	a = m.M
	dP = gP
	goto aG
aI:
	cl = m.Env.Malloc(m, int32(8))
	a = m.M
	if cl == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = 4
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl))) = dW + 204689
	dX = cl
	dY = dW + 493440
	goto Z
aH:
	ck = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ck == 0 {
		goto aJ
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[6])))
	if g0 == 2 {
		goto aK
	}
	Fn187(m, b+335)
	a = m.M
aK:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[7])))
	if gZ == g2 {
		goto ax
	}
	dT = 0
	g3 = m.G0
	dU = 48
	L = g3 - dU
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(dT)
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+47)) = uint8(g4)
	Fn3039(m, L+36, L+47)
	a = m.M
	jt = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = jw
	m.G0 = L + dU
	jx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jA
aL:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g5)
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(g6)
	dV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+188)))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	f = H
	a8 = x
	o = b
	aQ = K
	aK = I
	aR = y
	aL = e
	g = J
	a9 = r
	ba = c
	bb = s
	bc = t
	bd = u
	be = v
	bf = p
	bg = k
	bh = l
	bi = n
	bj = w
	bk = h
	bl = i
	aM = -2
	aS = g9
	aT = g8
	aU = dV
	aN = int32(uint32(dV) >> 8)
	aV = g7
	aW = ha
	aY = jB
	aO = hb
	bm = z
	bn = A
	bo = B
	bt = G
	bp = C
	bq = D
	br = E
	bs = F
	aX = S
	aZ = T
	goto c
aJ:
	Fn189(m, b+160)
	a = m.M
	goto aL
aC:
	hi = m.G0
	d5 = 16
	bv = hi - d5
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 0
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cn + 514680
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cn + 67804
	hj = m.G2
	Fn196(m, b+288, cn+513620, hj+5, cn+40840, 19, bv+4)
	a = m.M
	m.G0 = bv + d5
	hk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hk != 0 {
		goto au
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d6 = hl
	goto aD
az:
	hn = m.G1
	ho = Fn272(m, hn+508624, b+256)
	a = m.M
	d9 = ho
	goto aA
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	eb = m.Env.PyUnicode_AsUTF8AndSize(m, j, b+256)
	a = m.M
	if eb != 0 {
		goto aM
	}
	Fn239(m, c)
	a = m.M
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(hy)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(hz)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	cq = int32(uint32(bP) >> 8)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	if bO == 0 {
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = p
		ak = k
		al = l
		am = n
		an = w
		ao = h
		ap = i
		aq = ct
		ar = cu
		as = j
		at = bP
		au = cq
		av = cv
		aw = cs
		aG = cO
		ax = cr
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ec {
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = p
		ak = k
		al = l
		am = n
		an = w
		ao = h
		ap = i
		aq = ct
		ar = cu
		as = j
		at = bP
		au = cq
		av = cv
		aw = cs
		aG = cO
		ax = cr
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ed
	if ed != 0 {
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = p
		ak = k
		al = l
		am = n
		an = w
		ao = h
		ap = i
		aq = ct
		ar = cu
		as = j
		at = bP
		au = cq
		av = cv
		aw = cs
		aG = cO
		ax = cr
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	V = H
	W = x
	X = b
	Y = K
	Z = I
	aa = y
	ab = e
	ac = J
	ad = r
	ae = c
	af = s
	ag = t
	ah = u
	ai = v
	aj = p
	ak = k
	al = l
	am = n
	an = w
	ao = h
	ap = i
	aq = ct
	ar = cu
	as = j
	at = bP
	au = cq
	av = cv
	aw = cs
	aG = cO
	ax = cr
	ay = z
	az = A
	aA = B
	aH = G
	aB = C
	aC = D
	aD = E
	aE = F
	aF = S
	aI = T
	goto a
aM:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn1311(m, b+80, eb, hA, bO)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ee == -1 {
		hB = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
		*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(hB)
		hC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(hC)
		ef = *(*int32)(unsafe.Add(a, uint32(b)+88))
		hD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
		hE = *(*int32)(unsafe.Add(a, uint32(b)+112))
		hF = *(*int32)(unsafe.Add(a, uint32(b)+108))
		hG = *(*int32)(unsafe.Add(a, uint32(b)+104))
		jE = *(*int64)(unsafe.Add(a, uint32(b)+96))
		hH = *(*int32)(unsafe.Add(a, uint32(b)+92))
		V = H
		W = x
		X = b
		Y = K
		Z = I
		aa = y
		ab = e
		ac = J
		ad = r
		ae = c
		af = s
		ag = t
		ah = u
		ai = v
		aj = p
		ak = k
		al = l
		am = n
		an = w
		ao = h
		ap = i
		aq = hF
		ar = hE
		as = j
		at = ef
		au = int32(uint32(ef) >> 8)
		av = hD
		aw = hG
		aG = jE
		ax = hH
		ay = z
		az = A
		aA = B
		aH = G
		aB = C
		aC = D
		aD = E
		aE = F
		aF = S
		aI = T
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = hI
	jF = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = jI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	a0 = ci
	goto d
an:
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		a0 = aJ
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		a0 = aJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	a0 = aJ
	goto d
aN:
	Fn193(m, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	h3 = m.G1
	Fn167(m, h3+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cB = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cB == 0 {
		goto aO
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[6])))
	if hY == 2 {
		goto aP
	}
	Fn187(m, b+335)
	a = m.M
aP:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[7])))
	if hX == h0 {
		goto aN
	}
	en = 0
	h1 = m.G0
	eo = 48
	N = h1 - eo
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(en)
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(en)
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+47)) = uint8(h2)
	Fn3039(m, N+36, N+47)
	a = m.M
	jJ = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = jM
	m.G0 = N + eo
	jN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jQ
	d = a0
	goto t
ai:
	em = hV
	goto aj
aO:
	Fn189(m, b+192)
	a = m.M
	d = a0
	goto t
ak:
	if d == 0 {
		goto aQ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ic)+84))
	if cC&67108864 != 0 {
		goto aR
	}
	id = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < bR {
		cD = cC
		goto m
	}
	ie = m.G16
	*(*int32)(unsafe.Add(a, uint32(ie))) = bR + 1
	if bR == 1073741823 {
		cD = cC
		goto m
	}
	ig = m.G16
	*(*int32)(unsafe.Add(a, uint32(ig))) = bR
	if bR != 0 {
		cD = cC
		goto m
	}
	ih = m.G16
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+84))
	cD = ij
m:
	if cD&33554432 != 0 {
		goto aS
	}
	ik = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741824 <= bS {
		goto n
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = bS + 1
	if bS == 1073741823 {
		goto n
	}
	im = m.G5
	*(*int32)(unsafe.Add(a, uint32(im))) = bS
	if bS != 0 {
		goto n
	}
	in = m.G5
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
n:
	a1 = m.Env.Malloc(m, int32(8))
	a = m.M
	if a1 != 0 {
		goto aT
	}
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iZ = m.G1
	b2 = m.Env.PyUnicode_FromStringAndSize(m, iZ+42139, int32(5))
	a = m.M
	if b2 == 0 {
		goto aU
	}
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fB
	du = m.Env.PyDict_GetItemRef(m, e, b2, b+240)
	a = m.M
	if du < fB {
		goto aV
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if du != 0 {
		goto aW
	}
	fC = 0
aX:
	a7 = fC
	bC = A
	bD = B
	bK = G
	bE = C
	bF = D
	bG = E
	bH = F
aY:
	fF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fF {
		goto C
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fG
	if fG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
C:
	if -1 < du {
		goto aZ
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+230)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(jh)
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ji)
	if cL == -1 {
		goto a0
	}
	Fn980(m, p)
	a = m.M
a0:
	b4 = bF
	b5 = bG
	bI = bC
	b6 = bH
	b7 = bE
	cg = bK
	b8 = bD
	b9 = a7
	ca = bC
	cb = bD
	ch = bK
	cc = bE
	cd = bF
	ce = bG
	cf = bH
	goto f
D:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fz {
		cL = dt
		goto g
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fA
	if fA != 0 {
		cL = dt
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cL = dt
	goto g
E:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4294967296
	Fn980(m, b+228)
	a = m.M
	goto D
F:
	fs = int32(uint32(ds) >> 1)
	if fs == 0 {
		goto a1
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+232))
	b0 = ft
	b1 = ft + ds<<4 + -16
	fu = fs
a2:
	jY = *(*int64)(unsafe.Add(a, uint32(b0)))
	jZ = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b0))) = jZ
	*(*int64)(unsafe.Add(a, uint32(b1))) = jY
	fv = 8
	fw = b0 + fv
	j0 = *(*int64)(unsafe.Add(a, uint32(fw)))
	fx = b1 + fv
	j1 = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(fw))) = j1
	*(*int64)(unsafe.Add(a, uint32(fx))) = j0
	fy = fu + -1
	if fy != 0 {
		b0 = b0 + 16
		b1 = b1 + -16
		fu = fy
		goto a2
	}
a1:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = iY
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(p))) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto D
e:
	if bB == 0 {
		goto E
	}
	ds = bB
	goto F
G:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bB = fr
	goto e
o:
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		bB = bZ
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		bB = bZ
		goto e
	}
	fr = bZ
	goto G
H:
	Fn194(m, 8, fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn194(m, 8, fn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fm = m.G1
	Fn217(m, fm+201954, 35, fm+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	iX = m.G1
	b4 = a1
	b5 = iX + 493472
	bI = dr
	b6 = bX
	b7 = bY
	cg = cP
	b8 = dq
	b9 = z
	ca = A
	cb = B
	ch = G
	cc = C
	cd = D
	ce = E
	cf = F
	goto f
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4294967296
	cL = -1
	goto g
aT:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 52
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi + 66553
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bY
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	fj = fi + 493472
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fj
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(iU)
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(iV)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fk {
		b4 = a1
		b5 = fj
		bI = dr
		b6 = bX
		b7 = bY
		cg = cP
		b8 = dq
		b9 = z
		ca = A
		cb = B
		ch = G
		cc = C
		cd = D
		ce = E
		cf = F
		goto f
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fl
	iW = m.G1
	if fl == 0 {
		goto a3
	}
	b4 = a1
	b5 = iW + 493472
	bI = dr
	b6 = bX
	b7 = bY
	cg = cP
	b8 = dq
	b9 = z
	ca = A
	cb = B
	ch = G
	cc = C
	cd = D
	ce = E
	cf = F
	goto f
aS:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		eS = de
		goto a4
	}
	eR = de + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	eS = eR
a4:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 0 {
		df = eS
		goto a5
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(iD)))
	eT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eT + 1
a6:
	Fn1312(m, b+256, bz)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eU {
		goto J
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eV
	if eV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
J:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eW != -1 {
		goto a7
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	df = iE
a5:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 34359738368
	if 1073741823 < df {
		bB = cI
		goto e
	}
	eX = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eX
	if eX != 0 {
		bB = cI
		goto e
	}
	fr = cI
	goto G
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		es = c1
		goto a8
	}
	er = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	es = er
a8:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 == 0 {
		c2 = es
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	et = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < et {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = et + 1
ba:
	Fn1312(m, b+256, bw)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eu {
		goto K
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ev
	if ev != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ew != -1 {
		goto bb
	}
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = io
a9:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 34359738368
	if 1073741823 < c2 {
		by = cE
		goto i
	}
	ex = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex == 0 {
		eQ = cE
		goto L
	}
	by = cE
i:
	if by != 0 {
		ds = by
		goto F
	}
	goto E
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	by = eQ
	goto i
bb:
	c3 = a2 + -1
	if 268435454 < uint32(c3) {
		goto h
	}
	ey = 3
	if uint32(ey) < uint32(c3) {
		goto bc
	}
	ez = ey
bd:
	eA = ez + 1
	cF = eA << 4
	if 2147483641 <= uint32(cF) {
		goto h
	}
	if cF != 0 {
		goto be
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c4
	ip = m.Env.Posix_memalign(m, b+288, int32(8), c4)
	a = m.M
	if ip != 0 {
		fn = c4
		goto I
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a3 = iq
bf:
	if a3 == 0 {
		fn = cF
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ew
	jS = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = jS
	is = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = is
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eA
	if a2 == c5 {
		bU = c5
		goto p
	}
	eB = 20
	bT = 1
	c6 = eB
	c7 = d + eB
	eC = a3
bg:
	bx = *(*int32)(unsafe.Add(a, uint32(c7)))
	eD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eD + 1
bh:
	Fn1312(m, b+288, bx)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eE {
		goto M
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eF
	if eF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
M:
	jT = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jT
	it = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = it
	eG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eG == -1 {
		bU = bT
		goto p
	}
	cG = bT + 1
	iu = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bT != iu {
		dc = eC
		goto N
	}
	cH = b + 228
	eH = a2 - cG
	if uint32(a2) < uint32(eH) {
		goto bi
	}
	eI = eH
bj:
	eJ = eI + 1
	eK = 16
	iv = m.G0
	a4 = iv - eK
	m.G0 = a4
	c8 = eJ + bT
	if uint32(eJ) <= uint32(c8) {
		goto bk
	}
	eL = 0
	Fn257(m, eL, eL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ez = c3
	goto bd
be:
	ir = m.Env.Malloc(m, cF)
	a = m.M
	a3 = ir
	goto bf
p:
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		by = bU
		goto i
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		by = bU
		goto i
	}
	eQ = bU
	goto L
bl:
	bU = a2
	goto p
N:
	dd = dc + c6
	*(*int32)(unsafe.Add(a, uint32(dd+-4))) = eG
	jU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(dd))) = jU
	iC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cG
	if a2 != cG {
		bT = cG
		c6 = c6 + 16
		c7 = c7 + 4
		eC = dc
		goto bg
	}
	goto bl
bi:
	eI = 0
	goto bj
bm:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dc = iB
	goto N
bk:
	c9 = 4
	eM = *(*int32)(unsafe.Add(a, uint32(cH)))
	iw = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	eN = eM << 1
	if uint32(c8) < uint32(eN) {
		goto bn
	}
	da = c8
bo:
	if uint32(da) < uint32(c9) {
		goto bp
	}
	db = da
bq:
	Fn259(m, a4+c9, eM, iw, db, 8, eK)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if ix != 1 {
		goto br
	}
	iy = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, iy, iz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	da = eN
	goto bo
bp:
	db = c9
	goto bq
br:
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(cH))) = db
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = iA
	m.G0 = a4 + 16
	goto bm
a7:
	dg = aP + -1
	if 268435454 < uint32(dg) {
		goto h
	}
	eY = 3
	if uint32(eY) < uint32(dg) {
		goto bs
	}
	eZ = eY
bt:
	e0 = eZ + 1
	cJ = e0 << 4
	if 2147483641 <= uint32(cJ) {
		goto h
	}
	if cJ != 0 {
		goto bu
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dh
	iF = m.Env.Posix_memalign(m, b+288, int32(8), dh)
	a = m.M
	if iF != 0 {
		fo = dh
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a5 = iG
bv:
	if a5 == 0 {
		fo = cJ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eW
	jV = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = jV
	iI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = iI
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e0
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aP) < uint32(e2) {
		goto bw
	}
	e3 = e2
bx:
	if uint32(e3) < 2 {
		bZ = e1
		goto o
	}
	bV = 1
	di = 4
	dj = 20
	e4 = a5
by:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(iJ+di)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = e5 + 1
bz:
	Fn1312(m, b+288, bA)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e6 {
		goto O
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = e7
	if e7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
O:
	jW = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jW
	iK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iK
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if e8 != -1 {
		goto bA
	}
	bZ = bV
	goto o
bs:
	eZ = dg
	goto bt
bu:
	iH = m.Env.Malloc(m, cJ)
	a = m.M
	a5 = iH
	goto bv
bw:
	e3 = aP
	goto bx
bA:
	bW = bV + 1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bV != iL {
		do = e4
		goto P
	}
	cK = b + 228
	e9 = aP - bW
	if uint32(aP) < uint32(e9) {
		goto bB
	}
	fa = e9
bC:
	fb = fa + 1
	fc = 16
	iM = m.G0
	a6 = iM - fc
	m.G0 = a6
	dk = fb + bV
	if uint32(fb) <= uint32(dk) {
		goto bD
	}
	fd = 0
	Fn257(m, fd, fd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dp = do + dj
	*(*int32)(unsafe.Add(a, uint32(dp+-4))) = e8
	jX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(dp))) = jX
	iT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aP) < uint32(fg) {
		goto bE
	}
	fh = fg
bF:
	if uint32(bW) < uint32(fh) {
		bV = bW
		di = di + 4
		dj = dj + 16
		e4 = do
		goto by
	}
	bZ = bW
	goto o
bB:
	fa = 0
	goto bC
bG:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	do = iS
	goto P
bD:
	dl = 4
	fe = *(*int32)(unsafe.Add(a, uint32(cK)))
	iN = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ff = fe << 1
	if uint32(dk) < uint32(ff) {
		goto bH
	}
	dm = dk
bI:
	if uint32(dm) < uint32(dl) {
		goto bJ
	}
	dn = dm
bK:
	Fn259(m, a6+dl, fe, iN, dn, 8, fc)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if iO != 1 {
		goto bL
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, iP, iQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	dm = ff
	goto bI
bJ:
	dn = dl
	goto bK
bL:
	iR = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cK))) = dn
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = iR
	m.G0 = a6 + 16
	goto bG
bE:
	fh = aP
	goto bF
bM:
	Fn193(m, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	jg = m.G1
	Fn167(m, jg+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cM = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cM == 0 {
		goto bN
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6])))
	if i3 == 2 {
		goto bO
	}
	Fn187(m, b+335)
	a = m.M
bO:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[7])))
	if i2 == i5 {
		goto bM
	}
	fD = 0
	i6 = m.G0
	fE = 48
	O = i6 - fE
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = cM
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(fD)
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(fD)
	i7 = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+47)) = uint8(i7)
	Fn3039(m, O+36, O+47)
	a = m.M
	j3 = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = j6
	m.G0 = O + fE
	j7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ka
bP:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(i8)
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+230)) = uint8(i9)
	ja = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+260))
	kb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+272))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+276))
	je = *(*int32)(unsafe.Add(a, uint32(b)+280))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	a7 = z
	bC = ja
	bD = jb
	bK = kb
	bE = jc
	bF = jd
	bG = je
	bH = jf
	goto aY
aW:
	fC = i0
	goto aX
bN:
	Fn189(m, b+256)
	a = m.M
	goto bP
aZ:
	if a7 != 0 {
		b3 = a7
		goto Q
	}
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < fI {
		b3 = fH
		goto Q
	}
	fJ = m.G15
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fI + 1
	b3 = fJ
Q:
	kc = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kc
	jj = *(*int32)(unsafe.Add(a, uint32(t)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+31)) = jj
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dv = int32(uint32(cN) >> 8)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		f = H
		a8 = x
		o = b
		aQ = K
		aK = I
		aR = y
		aL = e
		g = J
		a9 = r
		ba = c
		bb = s
		bc = t
		bd = u
		be = v
		bf = p
		bg = k
		bh = l
		bi = n
		bj = w
		bk = h
		bl = i
		aM = dB
		aS = dy
		aT = dx
		aU = cN
		aN = dv
		aV = dw
		aW = dz
		aY = dG
		aO = dA
		bm = a7
		bn = bC
		bo = bD
		bt = bK
		bp = bE
		bq = bF
		br = bG
		bs = bH
		aX = b3
		aZ = dH
		goto c
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		f = H
		a8 = x
		o = b
		aQ = K
		aK = I
		aR = y
		aL = e
		g = J
		a9 = r
		ba = c
		bb = s
		bc = t
		bd = u
		be = v
		bf = p
		bg = k
		bh = l
		bi = n
		bj = w
		bk = h
		bl = i
		aM = dB
		aS = dy
		aT = dx
		aU = cN
		aN = dv
		aV = dw
		aW = dz
		aY = dG
		aO = dA
		bm = a7
		bn = bC
		bo = bD
		bt = bK
		bp = bE
		bq = bF
		br = bG
		bs = bH
		aX = b3
		aZ = dH
		goto c
	}
	fO = H
	fP = x
	fQ = b
	fR = K
	fS = I
	fT = y
	fU = e
	fV = J
	fW = r
	fX = c
	fY = s
	fZ = t
	f0 = u
	f1 = v
	f2 = p
	f3 = k
	f4 = l
	f5 = n
	f6 = w
	f7 = h
	f8 = i
	f9 = dB
	ga = dy
	gb = dx
	gc = j
	gd = cN
	ge = dv
	gf = dw
	gg = dz
	gA = dG
	gh = dA
	gi = a7
	gj = bC
	gk = bD
	gB = bK
	gl = bE
	gm = bF
	gn = bG
	gp = bH
	gq = b3
	gC = dH
	goto s
aa:
	jq = *(*int32)(unsafe.Add(a, uint32(o)+31))
	*(*int32)(unsafe.Add(a, uint32(o)+15)) = jq
	ke = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ke
	if aM != -3 {
		goto ae
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(aK) < uint32(gw) {
		goto bQ
	}
	gx = gw
bR:
	if uint32(aQ) < uint32(gx) {
		H = f
		x = a8
		b = o
		cR = aQ
		I = aK
		y = aR
		J = g
		r = a9
		c = ba
		s = bb
		t = bc
		u = bd
		v = be
		p = bf
		k = bg
		l = bh
		n = bi
		w = bj
		h = bk
		i = bl
		ci = aN
		cS = aO
		z = bm
		A = bn
		B = bo
		G = bt
		C = bp
		D = bq
		E = br
		F = bs
		S = aX
		T = aZ
		goto T
	}
	goto af
ab:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[0])))
	if !(0 < jn) {
		Fn224(m, bJ)
		a = m.M
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gu {
		goto b
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gv
	if gv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto b
bQ:
	gx = aK
	goto bR
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, cL, b, cM, X, aN, cN, cO, cP, aO, cQ, D, aP, aQ, h, cR int32
	var aR, aS, E, cS, cT, cU, cV, cW, F, aT, cX, aU, e, cY, G, aV int32
	var H, I, aW, aX, c, Y, cZ, c0, c1, aY, c2, aZ, a0, a1, a2, a3 int32
	var i, J, Z, a4, c3, a5, aa, K, ab, a6, ac, a7, ad, a8, a9, ba int32
	var bb, bc, bd, c4, d, be, c5, c6, c7, bf, c8, c9, ae, da, db, dc int32
	var bg, dd, f, bh, bi, de, df, bj, bk, dg, af, dh, di, dj, bl, dk int32
	var j, dl, bm, bn, dm, g, dn, do, ag, dp, dq, dr, bo, ds, dt, du int32
	var dv, ah, x, dw, dx, dy, bp, dz, dA, dB, dC, bq, ai, aj, ak, L int32
	var N, al, y, am, an, dD, dE, br, bs, z, bt, bu, bv, bw, bx, by int32
	var bz, ao, ap, aq, ar, as, at, O, au, dF, av, dG, dH, dI, bA, dJ int32
	var dK, bB, bC, aw, bD, dL, dM, dN, bE, dO, dP, bF, bG, ax, bH, dQ int32
	var dR, dS, bI, dT, dU, bJ, bK, dV, ay, az, aA, dW, bL, aB, aC, dX int32
	var P, dY, k, aD, bM, dZ, bN, aE, d0, d1, d2, d3, bO, l, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, d4, d5, b2, b3, b4 int32
	var b5, b6, d6, Q, d7, b7, b8, b9, ca, cb, cc, cd, ce, cf, aF, A int32
	var cg, ch, R, d8, n, d9, ea, ci, eb, ec, ed, cj, ck, cl, cm, o int32
	var cn, ee, ef, eg, eh, aG, aH, co, cp, cq, aI, cr, ei, cs, ct, cu int32
	var aJ, aK, S, ej, p, ek, el, cv, em, cw, aL, B, en, C, T, U int32
	var eo, ep, q, eq, er, cx, aM, es, et, cy, V, cz, eu, r, ev, ew int32
	var cA, ex, ey, cB, W, ez, eA, s, eB, eC, cC, eD, eE, cD, eF, cE int32
	var t, eG, u, eH, eI, eJ, v, eK, eL, cF, cG, cH, cI, eM, eN, cJ int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, cK, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD int64
	_, _, _ = dV, eI, eL
	w = 0
	cL = m.G0
	b = cL - 720
	m.G0 = b
	Fn1108(m, b+272, l1, l2, 2)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if cM != 1 {
		goto B
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 720
	return
B:
	X = m.G1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	eS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eS
	cN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 719
	if cN != 2 {
		goto C
	}
	aO = X + 506332
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = m.Env.PyDict_GetItemRef(m, D, cQ, b+152)
	a = m.M
	if aQ < aP {
		goto E
	}
	if aQ == 0 {
		goto F
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aN&255 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	Fn1426(m, b+152, b+80, l2, l3)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cR == 0 {
		goto H
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
C:
	cO = m.G1
	cP = Fn272(m, cO+506328, b+152)
	a = m.M
	aO = cP
	goto D
e:
	Fn1424(m, b+260)
	a = m.M
	goto a
k:
	if c == 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + -1
	if cJ != 1 {
		goto a
	}
	Fn1372(m, b+8)
	a = m.M
	goto a
c:
	Fn1424(m, b+260)
	a = m.M
	goto k
l:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	R = m.G1
	d8 = m.G0
	n = d8 - 16
	m.G0 = n
	gb = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = gb
	d9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if d9 != 2 {
		goto I
	}
	ci = R + 506460
J:
	m.G0 = n + 16
	eb = *(*int32)(unsafe.Add(a, uint32(ci)))
	Fn971(m, b+472, D, eb)
	a = m.M
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if ec == 0 {
		goto K
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
d:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
f:
	d6 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[0])))
	if 0 < d7 {
		goto L
	}
	Fn224(m, Q)
	a = m.M
	goto b
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b4 + -1
	if b4 != 1 {
		goto j
	}
	Fn1372(m, b+28)
	a = m.M
	goto j
h:
	Fn1528(m, b+80)
	a = m.M
	Fn683(m, b+64)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
M:
	d4 = m.G1
	d5 = m.G1
	Fn217(m, d5+206009, 145, d4+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 4, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b1 = m.G1
	Fn217(m, b1+201954, 35, b1+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 28256364 <= uint32(J) {
		goto O
	}
	Z = J * 76
	if Z != 0 {
		goto R
	}
	a5 = 0
	aa = 4
	K = J
S:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a5
	if K != 0 {
		goto T
	}
	cf = 0
	aF = aa
	A = 0
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 54
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 59412
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1 + 493408
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
i:
	Y = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = e5
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if cZ != 2 {
		goto V
	}
	aY = Y + 506508
W:
	Fn1090(m, b+152, D, aY)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c2 == 0 {
		goto Q
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto k
H:
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		c = I
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		c = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = I
	goto i
G:
	H = m.Env.Malloc(m, int32(8))
	a = m.M
	if H != 0 {
		goto U
	}
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	c = aV
	goto i
E:
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto X
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[6])))
	if cU == 2 {
		goto Y
	}
	Fn187(m, b+719)
	a = m.M
Y:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[7])))
	if cT == cW {
		goto P
	}
	F = b + 640
	aT = 0
	cX = m.G0
	aU = 48
	e = cX - aU
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aT)
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cY)
	Fn3039(m, e+36, e+47)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = e0
	m.G0 = e + aU
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = b + 640
	e1 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	goto a
X:
	Fn189(m, b+640)
	a = m.M
	goto Z
V:
	c0 = m.G1
	c1 = Fn272(m, c0+506504, b+80)
	a = m.M
	aY = c1
	goto W
R:
	a4 = m.Env.Malloc(m, Z)
	a = m.M
	if a4 == 0 {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = J
	aa = a4
	K = c3
	goto S
T:
	ab = b + 688
	a6 = b + 208
	ac = 0
	a7 = ac
	ad = ac
	a8 = ac
	a9 = w
	ba = w
	bb = w
	bc = w
	bd = w
aa:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c4+ad)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = be + 1
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+87)))
	if c6&32 != 0 {
		goto ac
	}
	c7 = m.G14
	bf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bf {
		goto ad
	}
	c8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(c8))) = bf + 1
ad:
	c9 = m.G14
	Fn274(m, b+152, d, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
	goto d
ac:
	ae = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = fe
	da = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if da != 2 {
		goto ae
	}
	bg = ae + 506348
af:
	Fn966(m, b+152, d, bg)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dd != 1 {
		goto ag
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
ae:
	db = m.G1
	dc = Fn272(m, db+506344, b+80)
	a = m.M
	bg = dc
	goto af
ag:
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bi = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+152)
	a = m.M
	if bi != 0 {
		goto ai
	}
	Fn239(m, b+680)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+684))
	df = *(*int32)(unsafe.Add(a, uint32(b)+680))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fj = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fl
	goto b
ai:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	af = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = fm
	dh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if dh != 2 {
		goto aj
	}
	bl = af + 506364
ak:
	Fn1112(m, b+152, d, bl)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dk != 1 {
		goto al
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
aj:
	di = m.G1
	dj = Fn272(m, di+506360, b+80)
	a = m.M
	bl = dj
	goto ak
al:
	j = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1426(m, b+152, b+24, l2, l3)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dl == 1 {
		fr = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ft
		fu = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fu
		bm = m.G2
		cK = 32
		bn = b + 32
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(bm+59)<<(uint(cK)%64) | base.I64_extend_i32_u(bn)
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(bm+33)<<(uint(cK)%64) | base.I64_extend_i32_u(b+12)
		dm = m.G1
		Fn973(m, b+80, dm+3798, b+64)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		fv = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
		Fn656(m, bn)
		a = m.M
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dn != 55 {
		goto am
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g+42))))
	if do == 1 {
		goto an
	}
am:
	ag = m.G1
	fz = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = fz
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 719
	if dp != 2 {
		goto ao
	}
	bo = ag + 506380
ap:
	ds = *(*int32)(unsafe.Add(a, uint32(bo)))
	Fn971(m, b+312, d, ds)
	a = m.M
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if dt != 0 {
		fA = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fD
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto g
	}
	ah = m.G1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	fI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = fI
	dw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if dw != 2 {
		goto aq
	}
	bp = ah + 506396
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn1688(m, b+152, d, dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dA != 1 {
		goto as
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fM
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
an:
	du = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(du+33)<<32 | base.I64_extend_i32_u(b+12)
	dv = m.G1
	Fn973(m, b+152, dv+4162, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	goto g
ao:
	dq = m.G1
	dr = Fn272(m, dq+506376, b+152)
	a = m.M
	bo = dr
	goto ap
aq:
	dx = m.G1
	dy = Fn272(m, dx+506392, b+80)
	a = m.M
	bp = dy
	goto ar
as:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[0])))
	if dC <= 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+172))
	L = *(*int32)(unsafe.Add(a, uint32(b)+168))
	N = *(*int32)(unsafe.Add(a, uint32(b)+164))
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
at:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != -1 {
		goto au
	}
	bt = 0
	bu = an
	bv = a9
	bw = ba
	bx = bb
	by = bc
	bz = bd
av:
	ao = bt
	ap = bu
	aq = bv
	ar = bw
	as = bx
	at = by
	O = bz
	au = 0
p:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dF
	fN = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	av = m.G1
	fO = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fO
	dG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 719
	if dG != 2 {
		goto aw
	}
	bA = av + 506412
ax:
	dJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	Fn971(m, b+352, d, dJ)
	a = m.M
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if dK != 1 {
		goto ay
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + -1
	if bC != bB {
		goto h
	}
q:
	Fn1372(m, b+136)
	a = m.M
	goto h
au:
	br = 1
	bs = 2
	if uint32(y) < uint32(bs) {
		goto az
	}
	z = y + -2
aA:
	switch z {
	default:
		ao = br
		ap = z
		aq = 4
		ar = L
		as = N
		at = al
		O = z
		au = z
		goto p
	case 1:
		goto aB
	case 2:
		goto aC
	}
az:
	z = bs
	goto aA
aB:
	bt = br
	bu = L
	bv = N
	bw = ai
	bx = aj
	by = ak
	bz = al
	goto av
aC:
	if y != 2 {
		ao = bq
		ap = L
		aq = N
		ar = ai
		as = aj
		at = ak
		O = al
		au = y
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
aw:
	dH = m.G1
	dI = Fn272(m, dH+506408, b+32)
	a = m.M
	bA = dI
	goto ax
aD:
	dV = base.B2i32(x == 2)
	if x == 2 {
		goto aE
	}
	ay = x
aF:
	if bD == 2 {
		goto aG
	}
	az = bD
aH:
	if bH == 2 {
		goto aI
	}
	aA = bH
aJ:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(a6))) = f3
	dW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dW
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ga
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if bL == 2 {
		goto aK
	}
	aB = bL
aL:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if aC != dX {
		goto r
	}
	P = b + 260
	dY = m.G0
	k = dY - 16
	m.G0 = k
	aD = 4
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bN = bM << 1
	if uint32(aD) < uint32(bN) {
		goto aM
	}
	aE = aD
aN:
	Fn259(m, k+aD, bM, dZ, aE, 4, 76)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if d0 != 1 {
		goto aO
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, d1, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aw = m.G1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	fT = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fT
	dL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 719
	if dL != 2 {
		goto aP
	}
	bE = aw + 506428
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)))
	Fn971(m, b+392, d, dO)
	a = m.M
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if dP != 1 {
		goto aR
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + -1
	if bG == bF {
		goto q
	}
	goto h
aP:
	dM = m.G1
	dN = Fn272(m, dM+506424, b+32)
	a = m.M
	bE = dN
	goto aQ
aR:
	ax = m.G1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	fY = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fY
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 719
	if dQ != 2 {
		goto aS
	}
	bI = ax + 506444
aT:
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn971(m, b+432, d, dT)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if dU != 1 {
		goto aD
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f2
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + -1
	if bK != bJ {
		goto h
	}
	goto q
aS:
	dR = m.G1
	dS = Fn272(m, dR+506440, b+32)
	a = m.M
	bI = dS
	goto aT
aE:
	ay = 1
	goto aF
aG:
	az = 1
	goto aH
aI:
	aA = 0
	goto aJ
aK:
	aB = 0
	goto aL
r:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	l = bO + aC*76
	base.MemoryCopy(m, l, b+152, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(l)+75)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l)+74)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(l)+72)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = g
	bP = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if x == 2 {
		goto aU
	}
	bU = x ^ 1
aV:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bX = a7 + bU
	bY = a8 + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(K) < uint32(bZ) {
		goto aW
	}
	b0 = bZ
aX:
	if uint32(b0) <= uint32(bY) {
		cf = bX
		aF = bO
		A = bP
		goto l
	}
	a7 = bX
	ad = ad + 4
	a8 = bY
	a9 = aB
	ba = ay
	bb = az
	bc = aA
	bd = O
	goto aa
aM:
	aE = bN
	goto aN
aO:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = d3
	m.G0 = k + 16
	goto r
aU:
	bU = 0
	goto aV
aW:
	b0 = K
	goto aX
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
I:
	ea = Fn272(m, R+506456, n)
	a = m.M
	ci = ea
	goto J
K:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	if ed&1 != 0 {
		goto aY
	}
	aJ = l3
	aK = 0
v:
	S = m.G1
	ej = m.G0
	p = ej - 16
	m.G0 = p
	gg = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = gg
	ek = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 15
	if ek != 2 {
		goto aZ
	}
	cv = S + 506476
a0:
	m.G0 = p + 16
	Fn1091(m, b+152, D, cv)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if em != 1 {
		goto a1
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	goto c
aY:
	if A != 0 {
		goto a2
	}
	cu = 0
a3:
	aJ = cu
	aK = 1
	goto v
a2:
	cj = A & 3
	ck = 0
	if uint32(A) < 4 {
		co = ck
		cp = ck
		goto a4
	}
	cl = 0
	cm = cl
	o = aF + 302
	cn = cl
a5:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(o+-228))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o+-152))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(o+-76))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aG = cm + ee + ef + eg + eh
	aH = cn + 4
	if A&-4 != aH {
		cm = aG
		o = o + 304
		cn = aH
		goto a5
	}
	if cj == 0 {
		aJ = aG
		aK = 1
		goto v
	}
	co = aG
	cp = aH
a4:
	cq = co
	aI = cp*76 + aF + 74
	cr = cj
a6:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cs = cq + ei
	ct = cr + -1
	if ct != 0 {
		cq = cs
		aI = aI + 76
		cr = ct
		goto a6
	}
	cu = cs
	goto a3
aZ:
	el = Fn272(m, S+506472, p)
	a = m.M
	cv = el
	goto a0
a1:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	B = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	en = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(en+33)<<32 | base.I64_extend_i32_u(b+80)
	C = m.G1
	Fn835(m, b+140, C+30279, b+152)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	U = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ep = m.G0
	q = ep - 16
	m.G0 = q
	gl = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gl
	eq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 15
	if eq != 2 {
		goto a7
	}
	cx = C + 506492
a8:
	m.G0 = q + 16
	if l2 == 0 {
		goto a9
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	Fn971(m, b+512, aM, es)
	a = m.M
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if et != 1 {
		goto ba
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + -1
	if cy != 1 {
		goto w
	}
	Fn1372(m, b+32)
	a = m.M
w:
	if T == 0 {
		goto bb
	}
	m.Env.Free(m, U)
	a = m.M
bb:
	if B == 0 {
		goto e
	}
x:
	m.Env.Free(m, aL)
	a = m.M
	goto e
a7:
	er = Fn272(m, C+506488, q)
	a = m.M
	cx = er
	goto a8
y:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eM
	gD = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = gD
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(b)+210)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(b)+209)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 9
	eN = Fn1052(m, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eN
	goto a
a9:
	t = m.G1
	eG = m.G0
	u = eG - 16
	m.G0 = u
	gB = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = gB
	eH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 15
	if eH != 2 {
		goto bc
	}
bd:
	m.G0 = u + 16
	eJ = m.G0
	v = eJ - 16
	m.G0 = v
	gC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = gC
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if eK != 2 {
		goto be
	}
bf:
	m.G0 = v + 16
	cF = 2
	cG = 1
	cH = cF
	cI = cF
	goto y
ba:
	V = m.G1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	eu = m.G0
	r = eu - 16
	m.G0 = r
	gr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = gr
	ev = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 15
	if ev != 2 {
		goto bg
	}
	cA = V + 506524
bh:
	m.G0 = r + 16
	ex = *(*int32)(unsafe.Add(a, uint32(cA)))
	Fn971(m, b+552, aM, ex)
	a = m.M
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if ey != 1 {
		goto bi
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + -1
	if cB != 1 {
		goto z
	}
	Fn1372(m, b+32)
	a = m.M
z:
	if T == 0 {
		goto bj
	}
	m.Env.Free(m, U)
	a = m.M
bj:
	if B != 0 {
		goto x
	}
	goto e
bg:
	ew = Fn272(m, V+506520, r)
	a = m.M
	cA = ew
	goto bh
bi:
	W = m.G1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	eA = m.G0
	s = eA - 16
	m.G0 = s
	gw = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = gw
	eB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 15
	if eB != 2 {
		goto bk
	}
	cC = W + 506540
bl:
	m.G0 = s + 16
	eD = *(*int32)(unsafe.Add(a, uint32(cC)))
	Fn971(m, b+592, aM, eD)
	a = m.M
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+592)))
	if eE != 0 {
		goto bm
	}
	if cz == 2 {
		goto bn
	}
	cD = cz
bo:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+593)))
	cG = cD
	cH = ez
	cI = eF
	goto y
bk:
	eC = Fn272(m, W+506536, s)
	a = m.M
	cC = eC
	goto bl
bm:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + -1
	if cE != 1 {
		goto A
	}
	Fn1372(m, b+32)
	a = m.M
A:
	if T == 0 {
		goto bp
	}
	m.Env.Free(m, U)
	a = m.M
bp:
	if B == 0 {
		goto e
	}
	goto x
bn:
	cD = 1
	goto bo
bc:
	eI = Fn272(m, t+506520, u)
	a = m.M
	goto bd
be:
	eL = Fn272(m, t+506536, v)
	a = m.M
	goto bf
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, du, b, aQ, dv, dw, dx, bi, Q, dy, c, aR, aS, bj, bk, bl int32
	var aT, bm, bn, aU, aq, aV, bo, dz, dA, dB, Z, R, bp, aW, bq, aX int32
	var aa, ab, br, ar, as, at, au, av, aw, ax, ac, ad, ae, dC, h, bs int32
	var dD, dE, dF, bt, dG, dH, aY, dI, dJ, dK, bu, dL, d, bv, bw, dM int32
	var dN, bx, by, dO, aZ, dP, dQ, dR, bz, dS, dT, ay, dU, f, bA, k int32
	var bB, a0, az, a1, dV, dW, af, bC, bD, dX, bE, aA, a2, a3, a4, ag int32
	var ah, ai, aj, ak, al, a5, dY, dZ, d0, bF, d1, d2, bG, bH, bI, bJ int32
	var bK, bL, bM, d3, d4, bN, a6, a7, a8, am, an, aB, ao, S, bO, a9 int32
	var aC, aD, bP, bQ, bR, ap, bS, d5, d6, t, u, v, w, o, J, x int32
	var K, j, y, z, A, B, C, D, E, F, G, H, ba, d7, d8, d9 int32
	var bT, ea, L, eb, bU, ec, ed, T, bb, bV, ee, ef, eg, bW, bX, N int32
	var eh, ei, ej, bY, bZ, b0, ek, bc, el, aE, em, O, bd, b1, en, b2 int32
	var be, eo, ep, eq, er, es, aF, b3, b4, b5, b6, et, eu, b7, b8, b9 int32
	var ca, cb, cc, cd, ev, ew, ce, cf, cg, ex, ey, ch, ci, ez, cj, ck int32
	var cl, bf, cm, cn, co, cp, eA, aG, eB, cq, cr, cs, ct, eC, aH, eD int32
	var cu, cv, cw, cx, cy, cz, cA, cB, eE, bg, cC, cD, bh, eF, eG, eH int32
	var cE, eI, eJ, cF, eK, cG, l, P, eL, eM, cH, eN, eO, eP, eQ, aI int32
	var eR, cI, eS, eT, cJ, cK, aJ, eU, U, eV, eW, cL, eX, eY, i, eZ int32
	var cM, cN, aK, cO, cP, cQ, e0, g, cR, aL, e1, V, e2, e3, cS, e4 int32
	var e5, I, e6, cT, cU, cV, aM, cW, cX, e, aN, e7, W, e8, e9, cY int32
	var fa, fb, fc, cZ, c0, c1, c2, c3, fd, c4, c5, aO, fe, p, ff, X int32
	var fg, fh, c6, c7, fi, q, fj, fk, c8, fl, fm, fn, fo, c9, da, aP int32
	var fp, r, fq, Y, fr, fs, db, dc, ft, s, fu, fv, dd, fw, fx, fy int32
	var fz, de, df, fA, fB, fC, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, dr, ds, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, dt, gl int64
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF int64
	n = 0
	du = m.G0
	b = du - 528
	m.G0 = b
	aQ = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = fD
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 527
	if dv != 2 {
		goto U
	}
	bi = aQ + 510812
V:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+160, Q, bi)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dy != 1 {
		goto W
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	m.G0 = b + 528
	return
U:
	dw = m.G1
	dx = Fn272(m, dw+510808, b+16)
	a = m.M
	bi = dx
	goto V
W:
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 26843546 <= uint32(aR) {
		goto X
	}
	aS = aR * 80
	if aS != 0 {
		goto Y
	}
	bk = 0
	bl = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bk
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		bn = aT
		goto aa
	}
	bm = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = bm
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU != 0 {
		goto ab
	}
	bg = bn
	cC = 0
ac:
	if 1073741823 < bg {
		goto x
	}
	cD = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bh = m.G1
	gG = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = gG
	eF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 527
	if eF != 2 {
		goto ad
	}
	cE = bh + 510876
ae:
	eI = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn961(m, b+160, Q, eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eJ == 0 {
		goto af
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	Fn1411(m, b+268)
	a = m.M
o:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto h
	}
y:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = u
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = eE
	cC = t
	goto ac
c:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
d:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
e:
	eC = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[0])))
	if 0 < eD {
		goto ah
	}
	Fn224(m, aH)
	a = m.M
	goto d
p:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
j:
	if j == 0 {
		goto k
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[0])))
	if 0 < ey {
		goto ai
	}
	Fn224(m, j)
	a = m.M
k:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ez == 2 {
		goto q
	}
	Fn507(m, b+48)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 1 < uint32(cj) {
		goto aj
	}
	if cj == 0 {
		goto q
	}
	Fn507(m, b+20)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	eA = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[0])))
	if 0 < eB {
		goto ak
	}
	Fn224(m, aG)
	a = m.M
s:
	if x == 0 {
		goto c
	}
	goto d
a:
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto j
A:
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ce + -1
	if ce != 1 {
		goto a
	}
	Fn1372(m, b+76)
	a = m.M
	goto a
B:
	ev = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(ev+33)<<32 | base.I64_extend_i32_u(b+4)
	ew = m.G1
	Fn973(m, b+160, ew+3995, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	goto A
X:
	cd = m.G1
	Fn217(m, cd+201954, 35, cd+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn194(m, 4, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bj = m.Env.Malloc(m, aS)
	a = m.M
	if bj == 0 {
		goto al
	}
	bk = aR
	bl = bj
	goto Z
ab:
	aq = b + 292
	aV = b + 496
	bo = b + 216
	dz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Z = 0
	R = Z
	bp = dz
	aW = dA
	bq = dB
	aX = Z
	aa = Z
	ab = Z
	br = Z
	ar = n
	as = n
	at = n
	au = n
	av = n
	aw = n
	ax = n
	ac = n
	ad = n
	ae = n
am:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(dC+aX)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
an:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+87)))
	if dE&32 != 0 {
		goto ao
	}
	dF = m.G14
	bt = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bt {
		goto ap
	}
	dG = m.G14
	*(*int32)(unsafe.Add(a, uint32(dG))) = bt + 1
ap:
	dH = m.G14
	Fn274(m, b+160, h, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	goto c
ao:
	aY = m.G1
	fM = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = fM
	dI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 527
	if dI != 2 {
		goto aq
	}
	bu = aY + 510972
ar:
	Fn966(m, b+160, h, bu)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dL != 1 {
		goto as
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
aq:
	dJ = m.G1
	dK = Fn272(m, dJ+510968, b+16)
	a = m.M
	bu = dK
	goto ar
as:
	d = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bw = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+160)
	a = m.M
	if bw != 0 {
		goto au
	}
	Fn239(m, b+488)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+492))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fR = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fT
	goto d
au:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aZ = m.G1
	fU = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = fU
	dP = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 527
	if dP != 2 {
		goto av
	}
	bz = aZ + 510828
aw:
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	Fn961(m, b+160, h, dS)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dT != 1 {
		goto ax
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
av:
	dQ = m.G1
	dR = Fn272(m, dQ+510824, b+16)
	a = m.M
	bz = dR
	goto aw
ax:
	ay = br + 1
	dU = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if f != 0 {
		goto ay
	}
	aA = dU + 59523
	a2 = bp
	a3 = aW
	a4 = bq
az:
	f4 = *(*int64)(unsafe.Add(a, uint32(aA)))
	f5 = *(*int64)(unsafe.Add(a, uint32(aA+8)))
	f6 = *(*int64)(unsafe.Add(a, uint32(aA+13)))
	if f4^7957695015293251440|(f5^7308039765438196833)|(f6^7237970110066289503) == 0 {
		goto aA
	}
	bG = R
	bH = a2
	bI = a3
	bJ = a4
	bK = 2
	bL = 1
	bM = 0
aB:
	t = bG
	u = bH
	v = bI
	w = bJ
	o = ab
	J = bK
	x = bL
	K = bM
	j = 0
	y = ar
	z = as
	A = at
	B = au
	C = av
	D = aw
	E = ax
	F = ac
	G = ad
	H = ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	ba = m.G1
	gc = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = gc
	d7 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 527
	if d7 != 2 {
		goto aC
	}
	bT = ba + 510860
aD:
	Fn1112(m, b+160, h, bT)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ea == 0 {
		goto aE
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto j
aF:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[0])))
	if d4 <= 0 {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	am = *(*int32)(unsafe.Add(a, uint32(b)+176))
	an = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+164))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bO + 1
aH:
	a9 = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != -1 {
		goto aI
	}
	bP = 0
	t = ag
	u = ah
	v = ai
	w = aj
	o = al
	J = bP
	x = a9
	K = ak
	j = d
	y = am
	z = an
	A = aB
	B = S
	C = aC
	D = aD
	E = bP
	F = ac
	G = ad
	H = ae
	goto f
D:
	a5 = m.G1
	f7 = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = f7
	dY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 527
	if dY != 2 {
		goto aJ
	}
	bF = a5 + 510844
aK:
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	Fn1688(m, b+160, h, d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d2 == 0 {
		goto aF
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+184))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gb
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f9
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if f != 0 {
		goto p
	}
	goto e
ay:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	k = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+160)
	a = m.M
	if k == bA {
		goto aL
	}
	bB = 1
	a0 = 2
	az = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch a1 + -12 {
	case 0:
		goto aM
	default:
		t = R
		u = az
		v = a1
		w = k
		o = ab
		J = a0
		x = bB
		K = az
		j = az
		y = ar
		z = as
		A = at
		B = au
		C = av
		D = aw
		E = ax
		F = ac
		G = ad
		H = ae
		goto f
	case 3:
	case 9:
		aA = k
		a2 = az
		a3 = a1
		a4 = k
		goto az
	}
	dr = *(*int64)(unsafe.Add(a, uint32(k)))
	ds = *(*int64)(unsafe.Add(a, uint32(k+7)))
	dX = base.B2i32(dr^7957695015293251440|(ds^8749489600695394670) == 0)
	if dr^7957695015293251440|(ds^8749489600695394670) == 0 {
		goto aN
	}
	bE = R
aO:
	bG = bE
	bH = 0
	bI = 15
	bJ = k
	bK = a0
	bL = bB
	bM = dX
	goto aB
aM:
	af = 0
	bC = 1
	bD = 12
	f2 = *(*int64)(unsafe.Add(a, uint32(k)))
	f3 = int64(*(*uint32)(unsafe.Add(a, uint32(k+8))))
	if f2^6873744754345600363|(f3^2037149295) == 0 {
		ag = R
		ah = af
		ai = bD
		aj = k
		ak = af
		al = bC
		goto D
	}
	t = R
	u = af
	v = bD
	w = k
	o = ab
	J = a0
	x = bC
	K = af
	j = af
	y = ar
	z = as
	A = at
	B = au
	C = av
	D = aw
	E = ax
	F = ac
	G = ad
	H = ae
	goto f
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn239(m, b+288)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fZ = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f1
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dW
	goto p
aN:
	bE = ay
	goto aO
aA:
	ag = ay
	ah = a2
	ai = a3
	aj = a4
	ak = 1
	al = ab
	goto D
aJ:
	dZ = m.G1
	d0 = Fn272(m, dZ+510840, b+16)
	a = m.M
	bF = d0
	goto aK
aG:
	d5 = m.G1
	d6 = m.G1
	Fn217(m, d6+206009, 145, d5+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bQ = 1
	bR = 2
	if uint32(ao) < uint32(bR) {
		goto aP
	}
	ap = ao + -2
aQ:
	switch ap {
	default:
		t = ag
		u = ah
		v = ai
		w = aj
		o = al
		J = ap
		x = a9
		K = ak
		j = d
		y = am
		z = an
		A = aB
		B = S
		C = aC
		D = aD
		E = bQ
		F = 4
		G = ap
		H = ap
		goto f
	case 1:
		goto aR
	case 2:
		goto aS
	}
aP:
	ap = bR
	goto aQ
aS:
	if ao == 2 {
		goto aT
	}
	t = ag
	u = ah
	v = ai
	w = aj
	o = al
	J = ao
	x = a9
	K = ak
	j = d
	y = a6
	z = a7
	A = a8
	B = S
	C = aC
	D = aD
	E = bN
	F = an
	G = aB
	H = am
	goto f
aR:
	bS = 0
	t = ag
	u = ah
	v = ai
	w = aj
	o = al
	J = bS
	x = bS
	K = ak
	j = d
	y = a6
	z = a7
	A = a8
	B = S
	C = aC
	D = aD
	E = bQ
	F = an
	G = aB
	H = am
	goto f
aT:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if f != 0 {
		goto p
	}
	goto e
aC:
	d8 = m.G1
	d9 = Fn272(m, d8+510856, b+112)
	a = m.M
	bT = d9
	goto aD
aE:
	L = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	Fn1426(m, b+160, b+72, l2, l3)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eb != 1 {
		goto aU
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	bU = m.G2
	dt = 32
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(bU+59)<<(uint(dt)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(bU+33)<<(uint(dt)%64) | base.I64_extend_i32_u(b+4)
	ec = m.G1
	Fn973(m, b+112, ec+3777, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gp
	ed = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ed == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bb == 0 {
		goto aV
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if bV == 0 {
		goto aW
	}
	m.T0[bV].(func(*base.Module, int32))(m, bb)
	a = m.M
aW:
	ee = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ee == 0 {
		goto a
	}
	m.Env.Free(m, bb)
	a = m.M
	goto a
aU:
	N = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	eh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if eh != 55 {
		goto aX
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(N+42))))
	if ei == 1 {
		goto aY
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(N+24))))
	bY = 0
	bZ = base.B2i32(ej != bY)
	if (bZ|(aa^-1)|o)&1 == bY {
		goto B
	}
	b0 = bZ | aa
aZ:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ek
	gq = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(bo))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gx
	bc = *(*int32)(unsafe.Add(a, uint32(b)+276))
	el = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bc != el {
		goto E
	}
	aE = b + 268
	em = m.G0
	O = em - 16
	m.G0 = O
	bd = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	en = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b2 = b1 << 1
	if uint32(bd) < uint32(b2) {
		goto a0
	}
	be = bd
a1:
	Fn259(m, O+bd, b1, en, be, 4, 80)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if eo != 1 {
		goto a2
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, ep, eq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[0])))
	if !(0 < eg) {
		Fn224(m, T)
		a = m.M
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto a
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto F
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aU) < uint32(cb) {
		goto a3
	}
	cc = cb
a4:
	if uint32(cc) <= uint32(ay) {
		goto ag
	}
	R = t
	bp = u
	aW = v
	bq = w
	aX = aX + 4
	aa = b0
	ab = o
	br = ay
	ar = y
	as = z
	at = A
	au = B
	av = C
	aw = D
	ax = E
	ac = F
	ad = G
	ae = H
	goto am
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto l
aY:
	et = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(et+33)<<32 | base.I64_extend_i32_u(b+4)
	eu = m.G1
	Fn973(m, b+160, eu+4219, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gy = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	goto A
aX:
	if (aa^-1|o)&1 == 0 {
		goto B
	}
	b0 = aa
	goto aZ
E:
	es = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aF = es + bc*80
	base.MemoryCopy(m, aF, b+160, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(aF)+76)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(aF)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bc + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto G
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if f == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if x != 0 {
		goto a5
	}
	goto l
a0:
	be = b2
	goto a1
a2:
	er = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = be
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = er
	m.G0 = O + 16
	goto E
a3:
	cc = aU
	goto a4
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cl == 0 {
		goto a6
	}
	bf = ck
	cm = cl
a7:
	Fn507(m, bf)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		bf = bf + 24
		cm = cn
		goto a7
	}
a6:
	m.Env.Free(m, ck)
	a = m.M
	goto q
ak:
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto s
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
ad:
	eG = m.G1
	eH = Fn272(m, eG+510872, b+16)
	a = m.M
	cE = eH
	goto ae
af:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cF != 0 {
		l = cF
		goto a8
	}
	eK = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, eK+43262, int32(7))
	a = m.M
	if cG == 0 {
		goto a9
	}
	l = cG
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	P = m.Env.PyUnicode_AsUTF8AndSize(m, l, b+16)
	a = m.M
	if P != 0 {
		goto ba
	}
	Fn239(m, b+168)
	a = m.M
	gL = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gN
	eL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eM
bb:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	if do != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
H:
	aJ = m.G1
	eU = m.G0
	U = eU - 16
	m.G0 = U
	gS = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = gS
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(U))) = U + 15
	if eV != 2 {
		goto bc
	}
	cL = aJ + 510892
bd:
	m.G0 = U + 16
	eX = *(*int32)(unsafe.Add(a, uint32(cL)))
	Fn1103(m, b+160, Q, eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eY != 1 {
		goto be
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
bf:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eT = m.G1
	Fn167(m, eT+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cH + -7 {
	case 0:
		goto bg
	default:
	case 12:
		goto bh
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	eP = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(eP+8)<<32 | base.I64_extend_i32_u(b+112)
	eQ = m.G1
	Fn214(m, b+160, eQ+29673, b+16)
	a = m.M
	aI = m.Env.Malloc(m, int32(12))
	a = m.M
	if aI == 0 {
		goto bf
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eR
	gR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(aI))) = gR
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cI)
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eS + 493424
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cI)
	goto bb
bh:
	gO = *(*int64)(unsafe.Add(a, uint32(P)))
	gP = *(*int64)(unsafe.Add(a, uint32(P+8)))
	gQ = *(*int64)(unsafe.Add(a, uint32(P+11)))
	if base.B2i32(gO^7234306451021262453|(gP^7218536164586255405)|(gQ^8386662810073195888) == 0) == 0 {
		goto I
	}
	cJ = 0
	cK = 1
	goto H
bg:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	eO = *(*int32)(unsafe.Add(a, uint32(P+3)))
	if eN^1718185589|(eO^1836216166) != 0 {
		goto I
	}
	cJ = 1
	cK = 0
	goto H
bc:
	eW = Fn272(m, aJ+510888, U)
	a = m.M
	cL = eW
	goto bd
be:
	i = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if i == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1426(m, b+160, b+16, l2, l3)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eZ == 0 {
		goto bj
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
m:
	cR = 16
	aL = m.G1
	e1 = m.G0
	V = e1 - cR
	m.G0 = V
	g5 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = g5
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(V))) = V + 15
	if e2 != 2 {
		goto bk
	}
	cS = aL + 510908
bl:
	m.G0 = V + 16
	e4 = *(*int32)(unsafe.Add(a, uint32(cS)))
	Fn1103(m, b+cR, Q, e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e5 == 0 {
		goto bm
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
u:
	Fn1411(m, b+268)
	a = m.M
	if i == 0 {
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dk + -1
	if dk != 1 {
		goto g
	}
	Fn1372(m, b+144)
	a = m.M
g:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto o
bi:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	if cJ != 0 {
		g = cQ
		goto m
	}
	e0 = m.G1
	Fn973(m, b+160, e0+66715, 175)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g4
	goto i
bj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		g = aK
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		g = aK
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aK
	goto m
bk:
	e3 = Fn272(m, aL+510904, V)
	a = m.M
	cS = e3
	goto bl
bm:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	Fn1426(m, b+16, b+112, l2, l3)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e6 == 0 {
		goto bo
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	aN = m.G1
	e7 = m.G0
	W = e7 - 16
	m.G0 = W
	he = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = he
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(W))) = W + 15
	if e8 != 2 {
		goto bp
	}
	cY = aN + 510924
bq:
	m.G0 = W + 16
	if l2 == 0 {
		goto J
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	Fn971(m, b+320, fa, fb)
	a = m.M
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if fc == 0 {
		goto br
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if i == 0 {
		goto K
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ + -1
	if cZ != 1 {
		goto K
	}
	Fn1372(m, b+16)
	a = m.M
K:
	if e == 0 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + -1
	if c0 != 1 {
		goto L
	}
	Fn1372(m, b+80)
	a = m.M
L:
	Fn1411(m, b+268)
	a = m.M
	goto g
bo:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		e = aM
		goto n
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		e = aM
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = aM
	goto n
bn:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	e = cV
	goto n
bp:
	e9 = Fn272(m, aN+510920, W)
	a = m.M
	cY = e9
	goto bq
M:
	c3 = 1
	Fn1108(m, b+360, l1, l2, c3)
	a = m.M
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if fd != c3 {
		goto bs
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if i == 0 {
		goto N
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + -1
	if c4 != 1 {
		goto N
	}
	Fn1372(m, b+16)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + -1
	if c5 != 1 {
		goto O
	}
	Fn1372(m, b+80)
	a = m.M
O:
	Fn1411(m, b+268)
	a = m.M
	goto g
J:
	c2 = 1
	goto M
br:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	if c1 != 2 {
		c2 = c1
		goto M
	}
	goto J
bs:
	aO = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	p = b + 400
	ff = m.G0
	X = ff - 16
	m.G0 = X
	hn = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = hn
	fg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(X))) = X + 15
	if fg != 2 {
		goto bt
	}
	c6 = aO + 510940
bu:
	m.G0 = X + 16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	fi = m.G0
	q = fi - 48
	m.G0 = q
	Fn971(m, q+8, Q, c7)
	a = m.M
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if fj != 1 {
		goto bv
	}
	ho = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = hr
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(fk)
v:
	m.G0 = q + 48
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if fo != 1 {
		goto bw
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if i == 0 {
		goto P
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c9 + -1
	if c9 != 1 {
		goto P
	}
	Fn1372(m, b+16)
	a = m.M
P:
	if e == 0 {
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = da + -1
	if da != 1 {
		goto Q
	}
	Fn1372(m, b+80)
	a = m.M
Q:
	Fn1411(m, b+268)
	a = m.M
	goto g
bt:
	fh = Fn272(m, aO+510936, X)
	a = m.M
	c6 = fh
	goto bu
bv:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if c8 != 2 {
		fl = 0
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(fl)
		*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(c8)
		goto v
	}
	if l2 != 0 {
		fm = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn971(m, p, fm, c7)
		a = m.M
		goto v
	}
	fn = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fn)
	goto v
bw:
	aP = m.G1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	r = b + 440
	fq = m.G0
	Y = fq - 16
	m.G0 = Y
	hw = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = hw
	fr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Y + 15
	if fr != 2 {
		goto bx
	}
	db = aP + 510956
by:
	m.G0 = Y + 16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ft = m.G0
	s = ft - 48
	m.G0 = s
	Fn971(m, s+8, Q, dc)
	a = m.M
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if fu != 1 {
		goto bz
	}
	hx = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hA
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fv)
w:
	m.G0 = s + 48
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if fz != 1 {
		goto bA
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if i == 0 {
		goto R
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = de + -1
	if de != 1 {
		goto R
	}
	Fn1372(m, b+16)
	a = m.M
R:
	if e == 0 {
		goto S
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = df + -1
	if df != 1 {
		goto S
	}
	Fn1372(m, b+80)
	a = m.M
S:
	Fn1411(m, b+268)
	a = m.M
	goto g
bx:
	fs = Fn272(m, aP+510952, Y)
	a = m.M
	db = fs
	goto by
bz:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if dd != 2 {
		fw = 0
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fw)
		*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(dd)
		goto w
	}
	if l2 != 0 {
		fx = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn971(m, r, fx, dc)
		a = m.M
		goto w
	}
	fy = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(fy)
	goto w
bA:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = hF
	fA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(fB)
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(b)+189)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 53
	fC = Fn1052(m, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fC
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto h
	}
	goto y
	goto y
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, en, b, bB, eo, A, ap, bC, ep, eq, y, aq, J, bD, j, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bE, k int32
	var bF, z, eW, eX, eY, eZ, e0, bG, e1, g, bH, K, bI, e2, c, bJ int32
	var e3, bK, L, ar, d, bL, e4, e5, e6, e7, e8, e9, fa, bM, N, as int32
	var fb, bN, bO, fc, fd, at, bP, e, f, fe, ff, fg, fh, fi, fj, fk int32
	var bQ, O, au, fl, bR, bS, P, bT, bU, fm, l, bV, fn, bW, bX, av int32
	var aw, fo, fp, fq, fr, fs, bY, ax, ay, ft, bZ, b0, b1, b2, fu, B int32
	var fv, b3, b4, fw, i, fx, b5, b6, Q, b7, b8, b9, ca, cb, cc, az int32
	var C, aA, fy, cd, fz, aB, R, ce, cf, fA, n, aC, cg, ch, fB, ci int32
	var cj, aD, aE, fC, fD, fE, fF, fG, aF, fH, aG, aH, fI, ck, cl, cm int32
	var cn, S, fJ, fK, co, fL, fM, fN, fO, cp, fP, fQ, cq, fR, fS, fT int32
	var fU, fV, cr, T, cs, ct, fW, o, cu, fX, cv, cw, aI, aJ, fY, fZ int32
	var f0, f1, f2, f3, aK, U, aL, V, W, f4, p, aM, cx, cy, f5, cz int32
	var cA, aN, aO, f6, f7, f8, f9, ga, cB, gb, gc, cC, cD, gd, ge, aP int32
	var X, cE, cF, gf, q, aQ, cG, cH, gg, cI, cJ, aR, aS, gh, gi, gj int32
	var gk, gl, aT, gm, aU, D, gn, gp, gq, cK, cL, gr, cM, gs, cN, aV int32
	var cO, gt, aW, E, aX, cP, cQ, aY, gu, gv, gw, Y, gx, r, aZ, cR int32
	var gy, cS, a0, gz, gA, gB, gC, gD, a1, cT, gE, a2, cU, cV, cW, gF int32
	var gG, gH, gI, cX, gJ, gK, gL, cY, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, cZ, c0, c1, Z, gV, gW, c2, gX, gY, gZ, c3, c4, c5, aa, g0 int32
	var g1, c6, g2, g3, g4, c7, c8, ab, c9, da, db, dc, dd, de, a3, F int32
	var a4, g5, df, g6, a5, ac, dg, dh, g7, s, a6, di, dj, g8, dk, dl int32
	var a7, a8, g9, ha, hb, hc, hd, a9, he, ba, bb, hf, dm, dn, do, dp int32
	var ad, hg, hh, dq, hi, hj, hk, hl, dr, hm, hn, ds, ho, hp, hq, hr int32
	var hs, dt, ae, du, dv, ht, t, dw, hu, dx, dy, bc, bd, hv, hw, hx int32
	var hy, hz, hA, be, af, bf, ag, ah, hB, u, bg, dz, dA, hC, dB, dC int32
	var bh, bi, hD, hE, hF, hG, hH, dD, hI, hJ, dE, dF, hK, hL, bj, ai int32
	var dG, dH, hM, v, bk, dI, dJ, hN, dK, dL, bl, bm, hO, hP, hQ, hR int32
	var hS, bn, hT, bo, G, hU, hV, hW, dM, dN, hX, dO, hY, dP, bp, dQ int32
	var hZ, bq, H, br, dR, dS, bs, h0, h1, h2, aj, h3, w, bt, dT, h4 int32
	var dU, bu, h5, h6, h7, h8, h9, bv, dV, ia, bw, dW, dX, dY, ib, ic int32
	var id, ie, dZ, ig, ih, ii, d0, ij, ik, il, im, in, io, ip, iq, ir int32
	var d1, d2, d3, ak, is, it, d4, iu, iv, iw, bx, ix, h, d5, d6, iy int32
	var d7, d8, d9, al, iz, iA, ea, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var I, iK, eb, ec, ed, ee, am, iL, iM, ef, iN, eg, by, eh, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, bz, ei, an, ej, i9, ja, jb, jc, jd, je, jf, bA int64
	var ek, ao, el, jg, jh, em, ji int64
	x = 0
	en = m.G0
	b = en - 496
	m.G0 = b
	Fn3118(m, b, base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(l1))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	if bB != 1 {
		goto L
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if A == 2 {
		y = x
		aq = x
		J = x
		goto u
	}
	if A == 255 {
		y = x
		aq = x
		J = x
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
	if bC <= -1 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = ap
	aq = ep
	J = eq
u:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 2147483637 <= uint32(j) {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+40))
	es = *(*int32)(unsafe.Add(a, uint32(b)+32))
	et = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b)))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	bE = (j + 11) & 2147483644
	k = m.Env.Malloc(m, bE)
	a = m.M
	if k == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	bF = k + 8
	if j == 0 {
		goto P
	}
	base.MemoryCopy(m, bF, ev, j)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 250
	*(*int64)(unsafe.Add(a, uint32(b)+222)) = 144680345676153089
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*uint8)(unsafe.Add(a, uint32(b)+230)) = uint8(eV)
	*(*uint8)(unsafe.Add(a, uint32(b)+221)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(eJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint32(b)+229)) = uint8(eK)
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(b)+227)) = uint8(eM)
	*(*uint8)(unsafe.Add(a, uint32(b)+226)) = uint8(eP)
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(eQ)
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(eo)
	*(*uint8)(unsafe.Add(a, uint32(b)+245)) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eF
	z = 2
	eW = z - eA
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(eW)
	eX = z - eC
	*(*uint8)(unsafe.Add(a, uint32(b)+234)) = uint8(eX)
	eY = z - eD
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(eY)
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(eE)
	eZ = z - eB
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(eZ)
	e0 = z - ez
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(e0)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(bG)
	e1 = ex << (uint(bG) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(e1)
	Fn3124(m, b+248, b+156, bF, j)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	K = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if K == z {
		goto Q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + -1
	iP = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iU
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e2
	c = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bI != 1 {
		goto R
	}
	Fn1414(m, k, j)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bH
	iV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = i0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = K
	bK = b + 256
	if K != 1 {
		goto v
	}
	if g != 38 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
S:
	bZ = 33
	if bZ < g {
		goto T
	}
	b0 = bZ
U:
	switch b0 + -33 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
X:
	if A == 2 {
		goto o
	}
	if A == 255 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = eb + -1
	if eb != 1 {
		goto o
	}
	Fn3133(m, y, J)
	a = m.M
o:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ed == 0 {
		goto Y
	}
	ee = ed
	am = ec
Z:
	iL = *(*int32)(unsafe.Add(a, uint32(am)))
	if iL == 0 {
		goto aa
	}
	iM = *(*int32)(unsafe.Add(a, uint32(am+4)))
	m.Env.Free(m, iM)
	a = m.M
aa:
	ef = ee + -1
	if ef != 0 {
		ee = ef
		am = am + 12
		goto Z
	}
Y:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if iN == 0 {
		goto ab
	}
	m.Env.Free(m, ec)
	a = m.M
ab:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if eg == 2 {
		goto p
	}
	if eg == 255 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eh = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eh + -1
	if eh != 1 {
		goto p
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3133(m, by, iO)
	a = m.M
p:
	m.G0 = b + 496
	return
f:
	iK = *(*int32)(unsafe.Add(a, uint32(bK+I)))
	m.Env.Free(m, iK)
	a = m.M
	goto e
g:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = iH
	ji = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(L))) = ji
	if g == -1 {
		goto ac
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iI == 0 {
		goto e
	}
	I = 32
	goto f
V:
	if g == -1 {
		goto ad
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iF == 0 {
		goto e
	}
	I = 32
	goto f
W:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if iE < 1 {
		goto e
	}
	I = 12
	goto f
h:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if d8 == 0 {
		goto ae
	}
	d9 = d8
	al = d7
af:
	iz = *(*int32)(unsafe.Add(a, uint32(al)))
	if iz == 0 {
		goto ag
	}
	iA = *(*int32)(unsafe.Add(a, uint32(al+4)))
	m.Env.Free(m, iA)
	a = m.M
ag:
	ea = d9 + -1
	if ea != 0 {
		d9 = ea
		al = al + 12
		goto af
	}
ae:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if iB == 0 {
		goto ah
	}
	m.Env.Free(m, d7)
	a = m.M
ah:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if iC == 0 {
		goto g
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.Env.Free(m, iD)
	a = m.M
	goto g
i:
	bx = m.G1
	ix = m.G0
	h = ix - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bx + 526556
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 495
	d5 = m.G2
	em = 32
	d6 = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(d5+28)<<(uint(em)%64) | base.I64_extend_i32_u(h+d6)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(d5+d6)<<(uint(em)%64) | base.I64_extend_i32_u(h)
	iy = m.G1
	Fn217(m, iy+3518, h+16, bx+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if d2 == 0 {
		goto ai
	}
	d3 = d2
	ak = d1
aj:
	is = *(*int32)(unsafe.Add(a, uint32(ak)))
	if is == 0 {
		goto ak
	}
	it = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	m.Env.Free(m, it)
	a = m.M
ak:
	d4 = d3 + -1
	if d4 != 0 {
		d3 = d4
		ak = ak + 12
		goto aj
	}
ai:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if iu == 0 {
		goto al
	}
	m.Env.Free(m, d1)
	a = m.M
al:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if iv == 0 {
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.Env.Free(m, iw)
	a = m.M
	goto i
c:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967296
	ae = b + 456
	du = 79
	dv = 1
	ht = m.G0
	t = ht - 16
	m.G0 = t
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	hu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dx = 8
	dy = dw << 1
	if uint32(du) < uint32(dy) {
		goto am
	}
	bc = du
an:
	if uint32(bc) < uint32(dx) {
		goto ao
	}
	bd = bc
ap:
	Fn3691(m, t+4, dw, hu, bd, dv, dv)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hv != 1 {
		goto aq
	}
	hw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, hw, hx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(g6-a5) {
		a9 = a5
		goto w
	}
	ac = b + 324
	dg = 19
	dh = 1
	g7 = m.G0
	s = g7 - 16
	m.G0 = s
	a6 = dg + a5
	if uint32(dg) <= uint32(a6) {
		goto ar
	}
	di = 0
	Fn257(m, di, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if d == F {
		goto a
	}
	a4 = 0
as:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+F+a4))))
	if g5 == 10 {
		goto c
	}
	df = a4 + 1
	if d-F != df {
		a4 = df
		goto as
	}
	goto a
x:
	ab = c7
at:
	c9 = 16843008
	da = c + ab
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = 168430090
	dd = *(*int32)(unsafe.Add(a, uint32(da+4)))
	de = -2139062144
	if (c9-(db^dc)|db)&(c9-(dd^dc)|dd)&de != de {
		F = ab
		goto q
	}
	a3 = ab + 8
	if uint32(a3) <= uint32(c8) {
		ab = a3
		goto at
	}
	F = a3
	goto q
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if c4 == 0 {
		goto au
	}
	c5 = c4
	aa = c3
av:
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if g0 == 0 {
		goto aw
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	m.Env.Free(m, g1)
	a = m.M
aw:
	c6 = c5 + -1
	if c6 != 0 {
		c5 = c6
		aa = aa + 12
		goto av
	}
au:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if g2 == 0 {
		goto ax
	}
	m.Env.Free(m, c3)
	a = m.M
ax:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if g3 == 0 {
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.Env.Free(m, g4)
	a = m.M
	goto g
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if c0 == 0 {
		goto ay
	}
	c1 = c0
	Z = cZ
az:
	gV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gV == 0 {
		goto aA
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	m.Env.Free(m, gW)
	a = m.M
aA:
	c2 = c1 + -1
	if c2 != 0 {
		c1 = c2
		Z = Z + 12
		goto az
	}
ay:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if gX == 0 {
		goto aB
	}
	m.Env.Free(m, cZ)
	a = m.M
aB:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if gY == 0 {
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.Env.Free(m, gZ)
	a = m.M
	goto i
d:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967296
	T = b + 456
	cs = 79
	ct = 1
	fW = m.G0
	o = fW - 16
	m.G0 = o
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	fX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cv = 8
	cw = cu << 1
	if uint32(cs) < uint32(cw) {
		goto aC
	}
	aI = cs
aD:
	if uint32(aI) < uint32(cv) {
		goto aE
	}
	aJ = aI
aF:
	Fn3691(m, o+4, cu, fX, aJ, ct, ct)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fY != 1 {
		goto aG
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, fZ, f0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(fz-aB) {
		aF = aB
		goto y
	}
	R = b + 324
	ce = 19
	cf = 1
	fA = m.G0
	n = fA - 16
	m.G0 = n
	aC = ce + aB
	if uint32(ce) <= uint32(aC) {
		goto aH
	}
	cg = 0
	Fn257(m, cg, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if f == C {
		goto b
	}
	aA = 0
aI:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(e+C+aA))))
	if fy == 10 {
		goto d
	}
	cd = aA + 1
	if f-C != cd {
		aA = cd
		goto aI
	}
	goto b
z:
	Q = b5
aJ:
	b7 = 16843008
	b8 = e + Q
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = 168430090
	cb = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	cc = -2139062144
	if (b7-(b9^ca)|b9)&(b7-(cb^ca)|cb)&cc != cc {
		C = Q
		goto r
	}
	az = Q + 8
	if uint32(az) <= uint32(b6) {
		Q = az
		goto aJ
	}
	C = az
	goto r
aK:
	b5 = 0
	b6 = f + -8
	goto z
aL:
	c7 = 0
	c8 = d + -8
	goto x
O:
	Fn2746(m, bE, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b4 = m.G1
	fw = m.G0
	i = fw - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b4 + 201954
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b4 + 521300
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b1 = 0
	b2 = m.G1
	fu = m.G0
	B = fu - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b2 + 461716
	fv = m.G1
	b3 = fv + 521628
	Fn781(m, b1, B+8, b3, B+12, b3, b1, b, b2+526516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH
	goto X
v:
	L = l0 + 4
	if K&1 != 0 {
		goto aM
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 4294967296
	if g != -1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 296
	bL = b + 344
	Fn3125(m, b+356, b+336)
	a = m.M
	if 7 < uint32(d) {
		goto aO
	}
	if d == 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e4 == 10 {
		goto c
	}
	if d == 1 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if e5 == 10 {
		goto c
	}
	if d == 2 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if e6 == 10 {
		goto c
	}
	if d == 3 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if e7 == 10 {
		goto c
	}
	if d == 4 {
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if e8 == 10 {
		goto c
	}
	if d == 5 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if e9 == 10 {
		goto c
	}
	if d == 6 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if fa != 10 {
		goto a
	}
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967296
	P = b + 456
	bT = 18
	bU = 1
	fm = m.G0
	l = fm - 16
	m.G0 = l
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	fn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = 8
	bX = bV << 1
	if uint32(bT) < uint32(bX) {
		goto aP
	}
	av = bT
aQ:
	if uint32(av) < uint32(bW) {
		goto aR
	}
	aw = av
aS:
	Fn3120(m, l+4, bV, fn, aw, bU, bU)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if fo != 1 {
		goto aT
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, fp, fq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if 17 < uint32(g) {
		at = ar
		goto A
	}
	if int32(1)<<(uint(g)%32)&155648 == 0 {
		at = ar
		goto A
	}
	at = b + 260
A:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 296
	Fn3125(m, b+356, b+336)
	a = m.M
	bP = b + 344
	e = *(*int32)(unsafe.Add(a, uint32(b)+336))
	f = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if 7 < uint32(f) {
		goto aU
	}
	if f == 0 {
		goto b
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fe == 10 {
		goto d
	}
	if f == 1 {
		goto b
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ff == 10 {
		goto d
	}
	if f == 2 {
		goto b
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fg == 10 {
		goto d
	}
	if f == 3 {
		goto b
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if fh == 10 {
		goto d
	}
	if f == 4 {
		goto b
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fi == 10 {
		goto d
	}
	if f == 5 {
		goto b
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if fj == 10 {
		goto d
	}
	if f == 6 {
		goto b
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if fk != 10 {
		goto b
	}
	goto d
aO:
	bM = (c + 3) & -4
	if bM == c {
		goto aL
	}
	N = bM - c
	as = 0
aV:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	if fb == 10 {
		goto c
	}
	bN = as + 1
	if N != bN {
		as = bN
		goto aV
	}
	bO = d + -8
	if uint32(bO) < uint32(N) {
		F = N
		goto q
	}
	c7 = N
	c8 = bO
	goto x
aU:
	bQ = (e + 3) & -4
	if bQ == e {
		goto aK
	}
	O = bQ - e
	au = 0
aW:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(e+au))))
	if fl == 10 {
		goto d
	}
	bR = au + 1
	if O != bR {
		au = bR
		goto aW
	}
	bS = f + -8
	if uint32(bS) < uint32(O) {
		C = O
		goto r
	}
	b5 = O
	b6 = bS
	goto z
aX:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(L))) = i1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+460))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+464))
	ax = fs + bY
	ay = m.G1
	i2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(ax))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = i3
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[60]))))
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bY + 18
	goto S
aP:
	av = bX
	goto aQ
aR:
	aw = bW
	goto aS
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fr
	m.G0 = l + 16
	goto aX
T:
	b0 = g
	goto U
y:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aG = fH + aF
	aH = m.G1
	i4 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(aG))) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = i5
	fI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(aG)+15)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aF + 19
	ck = b + 456
	Fn3125(m, ck, b+336)
	a = m.M
	Fn3126(m, b+440, ck)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if cm == 0 {
		goto aY
	}
	cn = cm
	S = cl
aZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if fJ == 0 {
		goto a0
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	m.Env.Free(m, fK)
	a = m.M
a0:
	co = cn + -1
	if co != 0 {
		cn = co
		S = S + 12
		goto aZ
	}
aY:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if fL == 0 {
		goto a1
	}
	m.Env.Free(m, cl)
	a = m.M
a1:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if fM == 0 {
		goto a2
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+472))
	m.Env.Free(m, fN)
	a = m.M
a2:
	fO = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(fO+33)<<32 | base.I64_extend_i32_u(b+440)
	cp = m.G1
	fP = Fn421(m, b+324, cp+526532, cp+3861, b+456)
	a = m.M
	if fP != 0 {
		goto B
	}
	fQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(fQ+293)<<32 | base.I64_extend_i32_u(bP)
	cq = m.G1
	fR = Fn421(m, b+324, cq+526532, cq+2768, b+456)
	a = m.M
	if fR != 0 {
		goto B
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if fS == 0 {
		goto k
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, fT)
	a = m.M
	goto k
a3:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aF = fG
	goto y
aH:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	fB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ci = 8
	cj = ch << 1
	if uint32(aC) < uint32(cj) {
		goto a4
	}
	aD = aC
a5:
	if uint32(aD) < uint32(ci) {
		goto a6
	}
	aE = aD
a7:
	Fn3120(m, n+4, ch, fB, aE, cf, cf)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fC != 1 {
		goto a8
	}
	fD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, fD, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aD = cj
	goto a5
a6:
	aE = ci
	goto a7
a8:
	fF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = fF
	m.G0 = n + 16
	goto a3
B:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if fU == 0 {
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, fV)
	a = m.M
	goto l
a9:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	aK = cr
	U = f2
ba:
	aL = f3 + aK
	if aL != U {
		cB = U
		goto C
	}
	V = b + 456
	W = 1
	f4 = m.G0
	p = f4 - 16
	m.G0 = p
	aM = W + U
	if uint32(W) <= uint32(aM) {
		goto bb
	}
	cx = 0
	Fn257(m, cx, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aI = cw
	goto aD
aE:
	aJ = cv
	goto aF
aG:
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f1
	m.G0 = o + 16
	goto a9
bc:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gd
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i6
	ge = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(ge-aP) {
		aT = aP
		goto D
	}
	X = b + 324
	cE = 19
	cF = 1
	gf = m.G0
	q = gf - 16
	m.G0 = q
	aQ = cE + aP
	if uint32(cE) <= uint32(aQ) {
		goto bd
	}
	cG = 0
	Fn257(m, cG, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+460))
	gc = 126
	*(*uint8)(unsafe.Add(a, uint32(aL+gb))) = uint8(gc)
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aL + cC
	cD = aK + cC
	if cD != 79 {
		aK = cD
		U = cB
		goto ba
	}
	goto bc
be:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cB = ga
	goto C
bb:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	f5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cz = 8
	cA = cy << 1
	if uint32(aM) < uint32(cA) {
		goto bf
	}
	aN = aM
bg:
	if uint32(aN) < uint32(cz) {
		goto bh
	}
	aO = aN
bi:
	Fn3691(m, p+4, cy, f5, aO, W, W)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f6 != 1 {
		goto bj
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, f7, f8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	aN = cA
	goto bg
bh:
	aO = cz
	goto bi
bj:
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aO
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f9
	m.G0 = p + 16
	goto be
D:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aU = gm + aT
	D = m.G1
	i7 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(aU))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = i8
	gn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(aU)+15)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aT + 19
	gp = m.G2
	bz = base.I64_extend_i32_u(gp+33) << 32
	ei = bz | base.I64_extend_i32_u(b+392)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	gq = Fn421(m, b+324, D+526532, D+38900, b+456)
	a = m.M
	if gq != 0 {
		goto s
	}
	cK = b + 404
	Fn3126(m, cK, b+356)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz | base.I64_extend_i32_u(cK)
	cL = m.G1
	gr = Fn421(m, b+324, cL+526532, cL+3861, b+456)
	a = m.M
	if gr != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	cM = m.G1
	gs = Fn421(m, b+324, cM+526532, cM+38900, b+456)
	a = m.M
	if gs != 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cN == 0 {
		goto E
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	cO = *(*int32)(unsafe.Add(a, uint32(b)+372))
	gt = m.G2
	an = base.I64_extend_i32_u(gt+32) << 32
	ej = base.I64_extend_i32_u(b + 440)
	aW = aV
	E = cO + 16
	aX = cO + 20
	cP = cN * 24
	cQ = 4
	aY = aV
bk:
	gu = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = gu + -1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an | ej
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an | base.I64_extend_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an | base.I64_extend_i32_u(E+-8)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an | base.I64_extend_i32_u(E+-12)
	gv = m.G1
	Fn214(m, b+428, gv+33138, b+456)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if aW != gw {
		a1 = cQ
		goto F
	}
	Y = b + 416
	gx = m.G0
	r = gx - 16
	m.G0 = r
	aZ = 4
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	gy = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cS = cR << 1
	if uint32(aZ) < uint32(cS) {
		goto bl
	}
	a0 = aZ
bm:
	Fn3691(m, r+aZ, cR, gy, a0, 4, 12)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if gz != 1 {
		goto bn
	}
	gA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, gA, gB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aT = gl
	goto D
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	gg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cI = 8
	cJ = cH << 1
	if uint32(aQ) < uint32(cJ) {
		goto bp
	}
	aR = aQ
bq:
	if uint32(aR) < uint32(cI) {
		goto br
	}
	aS = aR
bs:
	Fn3120(m, q+4, cH, gg, aS, cF, cF)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gh != 1 {
		goto bt
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, gi, gj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	aR = cJ
	goto bq
br:
	aS = cI
	goto bs
bt:
	gk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = gk
	m.G0 = q + 16
	goto bo
bu:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if gR == 0 {
		goto bv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.Env.Free(m, gS)
	a = m.M
bv:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gT == 0 {
		goto k
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	m.Env.Free(m, gU)
	a = m.M
	goto k
s:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gP == 0 {
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	m.Env.Free(m, gQ)
	a = m.M
	goto l
m:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if gN == 0 {
		goto s
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.Env.Free(m, gO)
	a = m.M
	goto s
E:
	gL = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(gL+293)<<32 | base.I64_extend_i32_u(bP)
	cY = m.G1
	gM = Fn421(m, b+324, cY+526532, cY+2768, b+456)
	a = m.M
	if gM == 0 {
		goto bu
	}
	goto m
bw:
	cW = b + 456
	gF = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn3129(m, cW, gF, a2)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gG
	ja = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz | ej
	gH = m.G1
	gI = Fn3130(m, b+324, gH+526532, cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gI == 0 {
		goto bx
	}
	if cX == 0 {
		goto by
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, gJ)
	a = m.M
by:
	Fn3131(m, b+416)
	a = m.M
	goto m
F:
	cT = a1 + aY
	gE = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = gE
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(cT))) = i9
	a2 = aW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a2
	cU = 24
	cV = cP + -24
	if cV != 0 {
		aW = a2
		E = E + cU
		aX = aX + cU
		cP = cV
		cQ = a1
		aY = aY + 12
		goto bk
	}
	goto bw
bz:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+420))
	a1 = gD
	goto F
bl:
	a0 = cS
	goto bm
bn:
	gC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gC
	m.G0 = r + 16
	goto bz
bx:
	if cX == 0 {
		goto bA
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, gK)
	a = m.M
bA:
	Fn3131(m, b+416)
	a = m.M
	goto E
w:
	he = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ba = he + a9
	bb = m.G1
	jb = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(ba))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = jc
	hf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(ba)+15)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a9 + 19
	dm = b + 456
	Fn3125(m, dm, b+336)
	a = m.M
	Fn3126(m, b+440, dm)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+460))
	do = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if do == 0 {
		goto bB
	}
	dp = do
	ad = dn
bC:
	hg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if hg == 0 {
		goto bD
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	m.Env.Free(m, hh)
	a = m.M
bD:
	dq = dp + -1
	if dq != 0 {
		dp = dq
		ad = ad + 12
		goto bC
	}
bB:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if hi == 0 {
		goto bE
	}
	m.Env.Free(m, dn)
	a = m.M
bE:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if hj == 0 {
		goto bF
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+472))
	m.Env.Free(m, hk)
	a = m.M
bF:
	hl = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(hl+33)<<32 | base.I64_extend_i32_u(b+440)
	dr = m.G1
	hm = Fn421(m, b+324, dr+526532, dr+3861, b+456)
	a = m.M
	if hm != 0 {
		goto G
	}
	hn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(hn+294)<<32 | base.I64_extend_i32_u(bL)
	ds = m.G1
	ho = Fn421(m, b+324, ds+526532, ds+2768, b+456)
	a = m.M
	if ho != 0 {
		goto G
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if hp == 0 {
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, hq)
	a = m.M
	goto h
bG:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+332))
	a9 = hd
	goto w
ar:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dk = 8
	dl = dj << 1
	if uint32(a6) < uint32(dl) {
		goto bH
	}
	a7 = a6
bI:
	if uint32(a7) < uint32(dk) {
		goto bJ
	}
	a8 = a7
bK:
	Fn3120(m, s+4, dj, g8, a8, dh, dh)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g9 != 1 {
		goto bL
	}
	ha = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, ha, hb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	a7 = dl
	goto bI
bJ:
	a8 = dk
	goto bK
bL:
	hc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = hc
	m.G0 = s + 16
	goto bG
G:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if hr == 0 {
		goto j
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, hs)
	a = m.M
	goto j
bM:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+456))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+464))
	be = dt
	af = hz
bN:
	bf = hA + be
	if bf != af {
		dD = af
		goto H
	}
	ag = b + 456
	ah = 1
	hB = m.G0
	u = hB - 16
	m.G0 = u
	bg = ah + af
	if uint32(ah) <= uint32(bg) {
		goto bO
	}
	dz = 0
	Fn257(m, dz, dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bc = dy
	goto an
ao:
	bd = dx
	goto ap
aq:
	hy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = hy
	m.G0 = t + 16
	goto bM
bP:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hK
	jd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jd
	hL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if 18 < uint32(hL-bj) {
		bn = bj
		goto I
	}
	ai = b + 324
	dG = 19
	dH = 1
	hM = m.G0
	v = hM - 16
	m.G0 = v
	bk = dG + bj
	if uint32(dG) <= uint32(bk) {
		goto bQ
	}
	dI = 0
	Fn257(m, dI, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+460))
	hJ = 126
	*(*uint8)(unsafe.Add(a, uint32(bf+hI))) = uint8(hJ)
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bf + dE
	dF = be + dE
	if dF != 79 {
		be = dF
		af = dD
		goto bN
	}
	goto bP
bR:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dD = hH
	goto H
bO:
	dA = *(*int32)(unsafe.Add(a, uint32(ag)))
	hC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dB = 8
	dC = dA << 1
	if uint32(bg) < uint32(dC) {
		goto bS
	}
	bh = bg
bT:
	if uint32(bh) < uint32(dB) {
		goto bU
	}
	bi = bh
bV:
	Fn3691(m, u+4, dA, hC, bi, ah, ah)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hD != 1 {
		goto bW
	}
	hE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, hE, hF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	bh = dC
	goto bT
bU:
	bi = dB
	goto bV
bW:
	hG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = hG
	m.G0 = u + 16
	goto bR
I:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bo = hT + bn
	G = m.G1
	je = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(bo))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = jf
	hU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(bo)+15)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bn + 19
	hV = m.G2
	bA = base.I64_extend_i32_u(hV+33) << 32
	ek = bA | base.I64_extend_i32_u(b+392)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ek
	hW = Fn421(m, b+324, G+526532, G+38900, b+456)
	a = m.M
	if hW != 0 {
		goto t
	}
	dM = b + 404
	Fn3126(m, dM, b+356)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA | base.I64_extend_i32_u(dM)
	dN = m.G1
	hX = Fn421(m, b+324, dN+526532, dN+3861, b+456)
	a = m.M
	if hX != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ek
	dO = m.G1
	hY = Fn421(m, b+324, dO+526532, dO+38900, b+456)
	a = m.M
	if hY != 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if dP == 0 {
		goto J
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	hZ = m.G2
	ao = base.I64_extend_i32_u(hZ+32) << 32
	el = base.I64_extend_i32_u(b + 440)
	bq = bp
	H = dQ + 16
	br = dQ + 20
	dR = dP * 24
	dS = 4
	bs = bp
bX:
	h0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = h0 + -1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao | el
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao | base.I64_extend_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao | base.I64_extend_i32_u(H+-8)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao | base.I64_extend_i32_u(H+-12)
	h1 = m.G1
	Fn214(m, b+428, h1+33138, b+456)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bq != h2 {
		bv = dS
		goto K
	}
	aj = b + 416
	h3 = m.G0
	w = h3 - 16
	m.G0 = w
	bt = 4
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dU = dT << 1
	if uint32(bt) < uint32(dU) {
		goto bY
	}
	bu = bt
bZ:
	Fn3691(m, w+bt, dT, h4, bu, 4, 12)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if h5 != 1 {
		goto b0
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, h6, h7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bn = hS
	goto I
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	hN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dK = 8
	dL = dJ << 1
	if uint32(bk) < uint32(dL) {
		goto b2
	}
	bl = bk
b3:
	if uint32(bl) < uint32(dK) {
		goto b4
	}
	bm = bl
b5:
	Fn3120(m, v+4, dJ, hN, bm, dH, dH)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if hO != 1 {
		goto b6
	}
	hP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, hP, hQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	bl = dL
	goto b3
b4:
	bm = dK
	goto b5
b6:
	hR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = hR
	m.G0 = v + 16
	goto b1
b7:
	io = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if io == 0 {
		goto b8
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.Env.Free(m, ip)
	a = m.M
b8:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iq == 0 {
		goto h
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+396))
	m.Env.Free(m, ir)
	a = m.M
	goto h
t:
	im = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if im == 0 {
		goto j
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+396))
	m.Env.Free(m, in)
	a = m.M
	goto j
n:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if ik == 0 {
		goto t
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.Env.Free(m, il)
	a = m.M
	goto t
J:
	ii = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(ii+294)<<32 | base.I64_extend_i32_u(bL)
	d0 = m.G1
	ij = Fn421(m, b+324, d0+526532, d0+2768, b+456)
	a = m.M
	if ij == 0 {
		goto b7
	}
	goto n
b9:
	dY = b + 456
	ib = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn3129(m, dY, ib, bw)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ic
	jh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA | el
	id = m.G1
	ie = Fn3130(m, b+324, id+526532, dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ie == 0 {
		goto ca
	}
	if dZ == 0 {
		goto cb
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, ig)
	a = m.M
cb:
	Fn3131(m, b+416)
	a = m.M
	goto n
K:
	dV = bv + bs
	ia = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = ia
	jg = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(dV))) = jg
	bw = bq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bw
	dW = 24
	dX = dR + -24
	if dX != 0 {
		bq = bw
		H = H + dW
		br = br + dW
		dR = dX
		dS = bv
		bs = bs + 12
		goto bX
	}
	goto b9
cc:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bv = h9
	goto K
bY:
	bu = dU
	goto bZ
b0:
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = h8
	m.G0 = w + 16
	goto cc
ca:
	if dZ == 0 {
		goto cd
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+444))
	m.Env.Free(m, ih)
	a = m.M
cd:
	Fn3131(m, b+416)
	a = m.M
	goto J
ad:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if iG == 0 {
		goto e
	}
	I = 8
	goto f
ac:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if iJ == 0 {
		goto e
	}
	I = 8
	goto f
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, bF, U, V, D, c, W, bG, X, Y, bH, E, bI, bJ, bK int32
	var Z, l, aa, g, t, bL, bM, bN, bO, bP, u, ab, bQ, ac, d, bR int32
	var ad, ae, bS, bT, bU, af, ag, v, bV, ah, F, h, ai, aj, q, ak int32
	var bW, bX, bY, bZ, b0, al, r, w, b1, b2, b3, b4, b5, x, am, b6 int32
	var an, e, b7, s, G, y, b8, b9, ca, cb, cc, z, ao, cd, ap, f int32
	var ce, cf, aq, ar, as, at, H, cg, ch, ci, cj, ck, au, cl, cm, cn int32
	var k, av, aw, co, cp, ax, ay, cq, az, aA, cr, cs, aB, ct, n, aC int32
	var cu, aD, aE, A, cv, cw, o, I, aF, cx, cy, cz, aG, aH, cA, cB int32
	var cC, p, J, aI, cD, cE, cF, aJ, aK, cG, aL, aM, aN, aO, aP, aQ int32
	var aR, cH, cI, aS, cJ, cK, aT, aU, cL, cM, cN, cO, K, i, aV, aW int32
	var L, cP, j, aX, aY, cQ, cR, N, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, O, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, P int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, Q, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, aZ, a0 int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, a1, a2 int64
	var a3, a4, a5, R, a6, S, a7, a8, T, B, a9, ba, bb, bc, C, bd int64
	var be, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, bf, bg, bh, bi, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, bj, bk, bl, bm, eQ, eR, eS, eT, bn, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bo, bp int64
	var bq, br, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var bs, bt, bu, bv, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, bw, bx, by, bz, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, bA, bB, bC, bD, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj int64
	bE = m.G0
	b = bE - 592
	m.G0 = b
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if U == 2 {
		goto A
	}
	V = U
B:
	Fn1807(m, b+456, l2, V&3)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+460))
	W = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if W == -1 {
		goto C
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+481))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+473))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+465))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = dD
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
d:
	m.G0 = b + 592
	return
A:
	V = bF
	goto B
C:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bG {
	default:
	case 1:
		goto D
	case 2:
		X = D
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if bH != 1 {
		goto E
	}
	if Y&1 == 0 {
		goto c
	}
E:
	E = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = dE
	bI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b + 591
	if bI != 2 {
		goto F
	}
	Z = E + 510796
G:
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = c
	g = m.Env.PyObject_VectorcallMethod(m, l, b+456, int32(-2147483647), int32(0))
	a = m.M
	if g != 0 {
		goto g
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto I
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[6])))
	if bN == 2 {
		goto J
	}
	Fn187(m, b+591)
	a = m.M
J:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[7])))
	if bM == bP {
		goto K
	}
	u = b + 464
	ab = 0
	bQ = m.G0
	ac = 48
	d = bQ - ac
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ab)
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bR)
	Fn3039(m, d+36, d+47)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = dI
	m.G0 = d + ac
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dM
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if g != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dU
	bS = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bS
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(X)
	goto f
D:
	if D&255 != 0 {
		goto f
	}
	X = 0
	goto e
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if al == 0 {
		goto i
	}
	r = m.Env.PyNumber_TrueDivide(m, c, al)
	a = m.M
	if r != 0 {
		goto M
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto N
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[6])))
	if b3 == 2 {
		goto O
	}
	Fn187(m, b+591)
	a = m.M
O:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[7])))
	if b2 == b5 {
		goto P
	}
	x = b + 464
	am = 0
	b6 = m.G0
	an = 48
	e = b6 - an
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b7)
	Fn3039(m, e+36, e+47)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = d7
	m.G0 = e + an
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eb
Q:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 7
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = H + 202844
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H + 54480
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = b + 536
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 591
	if cg != 2 {
		goto S
	}
	ch = m.G1
	au = ch + 604228
T:
	cl = *(*int32)(unsafe.Add(a, uint32(au)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+580)))
	if cm == 3 {
		goto U
	}
	cn = Fn612(m, b+552)
	a = m.M
	aB = cn
V:
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	n = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
W:
	cu = m.Env.PyErr_GivenExceptionMatches(m, n, cl)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if cu != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = b + 552
	eA = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eH
	cv = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cv
	goto a
F:
	bJ = m.G1
	bK = Fn272(m, bJ+510792, b+456)
	a = m.M
	Z = bK
	goto G
K:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn189(m, b+424)
	a = m.M
	goto g
L:
	Fn310(m, b+24, g)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bT != 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d2
	bU = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bU
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
Y:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bV != 0 {
		goto Z
	}
	if 1073741823 < v {
		goto k
	}
	ah = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d3
	q = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aa:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if 1073741823 < v {
		goto l
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if Y&1 == 0 {
		goto c
	}
	Fn2008(m, b+544, b+4)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if bW != -1 {
		Fn1259(m, b+544)
		a = m.M
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+576))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	S = *(*int64)(unsafe.Add(a, uint32(b)+560))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if a8 != 1 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(S) <= uint64(T) {
		goto m
	}
	if uint64(T) < uint64(R) {
		goto ac
	}
m:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bX == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if uint64(a7) <= uint64(B) {
		goto ad
	}
	if uint64(B) < uint64(a6) {
		goto ae
	}
ad:
	if base.I32_wrap_i64(a8) != 0 {
		goto af
	}
	goto c
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483542
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+456, b0)
	a = m.M
	goto a
af:
	a9 = S - a7
	if uint64(S) < uint64(a9) {
		goto ag
	}
	ba = a9
ah:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = bb - B
	if uint64(bb) < uint64(bc) {
		goto ai
	}
	C = bc
aj:
	if uint64(ba) <= uint64(C) {
		goto c
	}
	bd = R - a6
	if uint64(R) < uint64(bd) {
		goto ak
	}
	be = bd
al:
	if uint64(be) <= uint64(C) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483540
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+456, bZ)
	a = m.M
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483541
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+456, bY)
	a = m.M
	goto a
ag:
	ba = 0
	goto ah
ai:
	C = 0
	goto aj
ak:
	be = 0
	goto al
i:
	cR = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(cR)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N == 0 {
		goto n
	}
	Fn2011(m, b+104, b+536, c)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if cS == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e1
	cT = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cT
	goto a
b:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 4294967296
	aN = Fn439(m)
	a = m.M
	aO = l1 + 32
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyObject_Str(m, aP)
	a = m.M
	if aQ != 0 {
		goto an
	}
	Fn239(m, b+464)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eP
	aR = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aR
	cH = m.G1
	cI = Fn422(m, aP, b+544, b+504, cH+517956)
	a = m.M
	if aN == 2 {
		goto ap
	}
	m.Env.PyGILState_Release(m, aN)
	a = m.M
ap:
	aS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[0]))) = cJ + -1
	if cI != 0 {
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+512))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+508))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 11
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cL + 42389
	Fn2010(m, b+456, b+544)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if cM == 0 {
		goto ar
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = bm
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = bl
	eR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = bk
	eS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = bj
	eT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eT
	cN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cN
	if aU == 0 {
		goto a
	}
	m.Env.Free(m, aT)
	a = m.M
	goto a
o:
	aL = m.G1
	Fn217(m, aL+211140, 81, aL+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cG = m.G1
	Fn167(m, cG+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = bi
	eI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = bh
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = bg
	eK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = bf
	eL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eL
	cA = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if cB == 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if cC == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+576))
	J = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if J == 0 {
		goto au
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if aI == 0 {
		goto av
	}
	m.T0[aI].(func(*base.Module, int32))(m, J)
	a = m.M
av:
	cD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cD == 0 {
		goto a
	}
	m.Env.Free(m, J)
	a = m.M
	goto a
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if cr != 1 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if cs != 0 {
		goto o
	}
	aB = b + 576
	goto V
aw:
	k = *(*int32)(unsafe.Add(a, uint32(b)+548))
	av = 0
	aw = m.Env.PyLong_FromLong(m, av)
	a = m.M
	if aw == av {
		goto as
	}
	Fn2009(m, b+64, k, aw)
	a = m.M
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if co != 1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	es = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ez
	cp = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cp
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if G != 0 {
		goto aw
	}
	goto R
ay:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cf = m.G1
	Fn167(m, cf+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	s = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if s == 0 {
		goto az
	}
	G = m.Env.PyNumber_Remainder(m, r, s)
	a = m.M
	if G == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = G
	goto p
N:
	Fn189(m, b+504)
	a = m.M
	goto Q
aA:
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto aB
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[6])))
	if ca == 2 {
		goto aC
	}
	Fn187(m, b+591)
	a = m.M
aC:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[7])))
	if b9 == cc {
		goto ay
	}
	z = b + 464
	ao = 0
	cd = m.G0
	ap = 48
	f = cd - ap
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ao)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ce)
	Fn3039(m, f+36, f+47)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = ej
	m.G0 = f + ap
	ek = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = en
aD:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 1
	goto p
aB:
	Fn189(m, b+504)
	a = m.M
	goto aD
S:
	ci = m.G1
	Fn446(m, b+456, ci+604224, b+504)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if cj != 0 {
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+460))
	au = ck
	goto T
ax:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if cq&1 != 0 {
		goto i
	}
	goto b
X:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if cw == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+576))
	I = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if I == 0 {
		goto aE
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF == 0 {
		goto aF
	}
	m.T0[aF].(func(*base.Module, int32))(m, I)
	a = m.M
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cx == 0 {
		goto b
	}
	m.Env.Free(m, I)
	a = m.M
	goto b
aE:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[0])))
	if !(0 < cz) {
		Fn224(m, o)
		a = m.M
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
au:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[0])))
	if !(0 < cF) {
		Fn224(m, p)
		a = m.M
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aQ
	aR = aM
	goto ao
aG:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	L = m.G1
	cP = m.G0
	j = cP - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 461777
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L + 495332
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 591
	aX = m.G2
	bn = 32
	aY = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(aX+28)<<(uint(bn)%64) | base.I64_extend_i32_u(j+aY)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aX+aY)<<(uint(bn)%64) | base.I64_extend_i32_u(j)
	cQ = m.G1
	Fn217(m, cQ+3518, j+16, L+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+460))
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto aG
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aH:
	aW = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cO
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cK
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if O == 0 {
		goto t
	}
	Fn2011(m, b+184, b+536, c)
	a = m.M
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if c3 != 0 {
		goto aI
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if c4 != 0 {
		goto u
	}
	Fn2014(m, b+224, c, O)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if c5 != 1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fg = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fn
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c6
	goto a
am:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if cU != 0 {
		goto v
	}
	Fn2012(m, b+144, c, N)
	a = m.M
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if cV != 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e9
	cW = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cW
	goto a
v:
	Fn2013(m, b+8|4, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 36
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cY + 330745
	Fn2010(m, b+456, b+504)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if cZ != 1 {
		goto aL
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = br
	fa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = bq
	fb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = bp
	fc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = bo
	fd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fd
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c0
	Fn982(m, b+8)
	a = m.M
	goto a
aK:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if cX != 0 {
		goto n
	}
	goto v
aL:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = c1
	fe = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483626
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+544, c2)
	a = m.M
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if P == 0 {
		goto w
	}
	Fn2011(m, b+264, b+536, c)
	a = m.M
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if de == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fJ
	df = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = df
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fB
	dd = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dd
	goto a
u:
	Fn2013(m, b+8|4, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	c8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c8 + 326518
	Fn2010(m, b+456, b+504)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if c9 != 1 {
		goto aN
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = bv
	fo = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = bu
	fp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = bt
	fq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = bs
	fr = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fr
	da = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = da
	Fn982(m, b+8)
	a = m.M
	goto a
aJ:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if c7 != 0 {
		goto t
	}
	goto u
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = db
	fs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483627
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+544, dc)
	a = m.M
	goto a
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Q == 0 {
		goto x
	}
	Fn2011(m, b+344, b+536, c)
	a = m.M
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if dp != 0 {
		goto aO
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	if dq != 0 {
		goto y
	}
	Fn2016(m, b+384, c, Q)
	a = m.M
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if dr != 1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f5
	ds = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ds
	goto a
aM:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	if dg != 0 {
		goto z
	}
	Fn2015(m, b+304, c, P)
	a = m.M
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if dh != 1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fR
	di = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = di
	goto a
z:
	Fn2013(m, b+8|4, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dk + 42400
	Fn2010(m, b+456, b+504)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if dl != 1 {
		goto aR
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = bz
	fS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = by
	fT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = bx
	fU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = bw
	fV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fV
	dm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dm
	Fn982(m, b+8)
	a = m.M
	goto a
aQ:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if dj != 0 {
		goto w
	}
	goto z
aR:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dn
	fW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483628
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+544, do)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gj
	dz = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dz
	goto a
y:
	Fn2013(m, b+8|4, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = du + 42402
	Fn2010(m, b+456, b+504)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if dv != 1 {
		goto aS
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = bD
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = bC
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = bB
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = bA
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f9
	dw = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dw
	Fn982(m, b+8)
	a = m.M
	goto a
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if dt != 0 {
		goto x
	}
	goto y
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dx
	ga = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483629
	dy = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+544, dy)
	a = m.M
	goto a
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dL, b, dM, aK, bo, dN, e, d, dO, bp, aL, dP, aM, ax, bq, aN int32
	var br, bs, ac, dQ, bt, aO, dR, bu, dS, E, Q, q, r, aP, ad, dT int32
	var bv, aQ, dU, bw, dV, F, R, bx, by, bz, bA, ae, bB, aR, aS, bC int32
	var bD, af, bE, bF, G, ay, h, bG, aT, bH, s, bI, ag, dW, bJ, aU int32
	var bK, dX, bL, dY, w, ah, bM, S, T, az, bN, j, U, l, dZ, d0 int32
	var H, d1, ai, bO, aA, bP, bQ, bR, bS, d2, bT, bU, bV, d3, aV, aW int32
	var bW, bX, d4, f, aj, d5, bY, aX, d6, bZ, d7, V, I, b0, t, aY int32
	var ak, d8, b1, aZ, d9, b2, ea, W, J, b3, eb, b4, n, X, c, ec int32
	var ed, al, b5, b6, a0, a1, am, ee, ef, eg, eh, ei, b7, ej, ek, el int32
	var em, b8, Y, o, en, eo, b9, an, ao, u, g, ca, v, ap, aq, ep int32
	var cb, a2, cc, eq, cd, er, x, ar, ce, as, at, aB, a3, es, et, eu int32
	var ev, ew, cf, ex, ey, ez, eA, cg, Z, p, eB, eC, eD, aC, eE, K int32
	var a4, ch, eF, ci, a5, eG, eH, eI, eJ, eK, a6, cj, ck, au, av, aD int32
	var i, y, eL, eM, cl, cm, cn, eN, co, z, cp, cq, eO, cr, cs, ct int32
	var eP, A, B, eQ, eR, eS, cu, aE, cv, a7, cw, eT, cx, eU, cy, cz int32
	var cA, eV, cB, C, cC, cD, eW, cE, cF, cG, eX, k, L, a8, eY, eZ int32
	var e0, e1, e2, e3, e4, cH, e5, e6, e7, e8, cI, N, cJ, e9, cK, cL int32
	var fa, cM, fb, cN, fc, a9, ba, fd, cO, cP, cQ, fe, cR, D, cS, cT int32
	var ff, cU, cV, cW, fg, cX, fh, fi, fj, fk, fl, bb, fm, fn, fo, fp int32
	var aw, cY, cZ, c0, fq, fr, aa, bc, fs, ft, fu, fv, fw, c1, fx, fy int32
	var fz, c2, fA, fB, fC, fD, c3, fE, O, fF, aF, bd, be, c4, c5, bf int32
	var c6, c7, fG, bg, c8, c9, fH, da, ab, aG, fI, fJ, fK, db, fL, fM int32
	var fN, dc, fO, fP, dd, fQ, aH, de, df, fR, P, dg, fS, dh, di, bh int32
	var bi, fT, fU, fV, fW, fX, dj, aI, aJ, fY, bj, dk, dl, fZ, dm, dn int32
	var do, dp, dq, dr, bk, bl, bm, bn int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ds, ge int64
	var gf, gg, gh, gi, dt, du, dv, dw, dx, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, dI, dJ, dK int64
	_ = d1
	dL = m.G0
	b = dL - 688
	m.G0 = b
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dM == -2147483643 {
		goto W
	}
	aK = m.Env.Malloc(m, int32(72))
	a = m.M
	if aK != 0 {
		goto X
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 688
	return
k:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = dK
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dI
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	goto a
v:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g8
	bk = do
	bl = dp
	bm = dq
	bn = dr
	goto k
w:
	dn = 1
	do = dn
	dp = dm
	dq = dn
	dr = 0
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+676)) = 4294967296
	aH = b + 676
	de = 27
	df = 1
	fR = m.G0
	P = fR - 16
	m.G0 = P
	dg = *(*int32)(unsafe.Add(a, uint32(aH)))
	fS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dh = 8
	di = dg << 1
	if uint32(de) < uint32(di) {
		goto Z
	}
	bh = de
aa:
	if uint32(bh) < uint32(dh) {
		goto ab
	}
	bi = bh
ac:
	Fn259(m, P+4, dg, fS, bi, df, df)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fT != 1 {
		goto ad
	}
	fU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, fU, fV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 128 <= uint32(G) {
		goto ae
	}
	aT = 1
y:
	bH = aT + h
	if uint32(G&2097119+-65) < 26 {
		goto l
	}
	if uint32(G+-48) < 10 {
		goto l
	}
	switch G + -43 {
	case 0, 2, 3:
		goto l
	default:
		goto c
	case 15:
		j = ay
		U = bH
		goto z
	}
A:
	bk = 1
	bl = bE
	bm = bF
	bn = 0
	goto k
af:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bz = b + 144
	Fn2181(m, bz, l2)
	a = m.M
	bA = b + 496
	Fn2182(m, bA, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	ae = m.G1
	f2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f6
	bB = 72
	base.MemoryCopy(m, aK, bA, bB)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	Fn1259(m, b+104)
	a = m.M
	aS = m.Env.Malloc(m, bB)
	a = m.M
	if aS == 0 {
		goto af
	}
	bC = b + 144
	Fn2181(m, bC, l2)
	a = m.M
	bD = b + 496
	Fn2182(m, bD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	af = m.G1
	f7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gb
	base.MemoryCopy(m, aS, bD, int32(72))
	bE = aS
	bF = aR
	goto A
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dO != 1 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(e) <= uint32(bp) {
		goto B
	}
	aL = m.Env.Malloc(m, int32(72))
	a = m.M
	if aL != 0 {
		goto ai
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bx = b + 144
	Fn2181(m, bx, l2)
	a = m.M
	by = b + 496
	Fn2182(m, by, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 2147483747
	base.MemoryCopy(m, aL, by, int32(72))
	bE = aL
	bF = 1
	goto A
B:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	if bo == 2 {
		goto aj
	}
	aM = bo
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+251)) = uint8(aM)
	if e != 0 {
		goto al
	}
	ax = m.Env.Malloc(m, int32(14))
	a = m.M
	if ax == 0 {
		goto ah
	}
	bq = m.G1
	f0 = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(ax)+6)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(ax))) = f1
	aN = m.Env.Malloc(m, int32(72))
	a = m.M
	if aN == 0 {
		goto ag
	}
	br = b + 344
	Fn2181(m, br, l2)
	a = m.M
	bs = b + 496
	Fn2182(m, bs, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 62277025889
	base.MemoryCopy(m, aN, bs, int32(72))
	dm = aN
	goto w
aj:
	aM = dN
	goto ak
al:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -1 < ac {
		goto am
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bt = dQ & 63
	aO = ac & 31
	if 4294967264 <= uint32(ac) {
		goto an
	}
	E = aO<<6 | bt
	Q = d + 2
m:
	q = d + e
	if 13 < uint32(E) {
		goto ao
	}
	if int32(1)<<(uint(E)%32)&9728 != 0 {
		goto ap
	}
ao:
	if 32 < uint32(E) {
		G = E
		ay = Q
		h = 0
		goto x
	}
ap:
	if Q == q {
		goto c
	}
	r = Q
	aP = 1
aq:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if ad <= -1 {
		goto ar
	}
	F = ad & 255
	R = r + 1
n:
	if 13 < uint32(F) {
		goto as
	}
	if int32(1)<<(uint(F)%32)&9728 != 0 {
		goto at
	}
as:
	if 32 < uint32(F) {
		G = F
		ay = R
		h = aP
		goto x
	}
at:
	if R != q {
		r = R
		aP = aP + 1
		goto aq
	}
	goto c
am:
	E = ac & 255
	Q = d + 1
	goto m
an:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bu = bt<<6 | dR&63
	if !(4294967280 <= uint32(ac)) {
		E = bu | aO<<12
		Q = d + 3
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	E = bu<<6 | dS&63 | aO<<18&1835008
	Q = d + 4
	goto m
ar:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bv = dT & 63
	aQ = ad & 31
	if !(4294967263 < uint32(ad)) {
		F = aQ<<6 | bv
		R = r + 2
		goto n
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bw = bv<<6 | dU&63
	if !(4294967280 <= uint32(ad)) {
		F = bw | aQ<<12
		R = r + 3
		goto n
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	F = bw<<6 | dV&63 | aQ<<18&1835008
	R = r + 4
	goto n
ae:
	if !(2048 <= uint32(G)) {
		aT = 2
		goto y
	}
	if uint32(G) < 65536 {
		goto au
	}
	bG = 4
av:
	aT = bG
	goto y
au:
	bG = 3
	goto av
z:
	l = U + -1
	if uint32(l) <= uint32(h) {
		goto c
	}
	if uint32(e) < uint32(l) {
		goto o
	}
	if h == e {
		goto C
	}
	if h == 0 {
		goto aw
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(d+h))))
	if dZ <= -65 {
		goto o
	}
aw:
	if l == e {
		goto C
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(d+l))))
	if d0 <= -65 {
		goto o
	}
C:
	H = l - h
	if H <= -1 {
		goto ax
	}
	d1 = base.B2i32(l == h)
	if l == h {
		f = 1
		goto D
	}
	ai = Fn252(m, H, 1)
	a = m.M
	if ai == 0 {
		goto ay
	}
	bO = d + h
	if U+-2 == h {
		aW = 0
		goto az
	}
	aA = 0
aA:
	bP = ai + aA
	bQ = bO + aA
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if uint32((bR+-65)&255) < 26 {
		goto aB
	}
	bS = 0
aC:
	d2 = bS | bR
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(d2)
	bT = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+bT))))
	if uint32((bU+-65)&255) < 26 {
		goto aD
	}
	bV = 0
aE:
	d3 = bV | bU
	*(*uint8)(unsafe.Add(a, uint32(bP+bT))) = uint8(d3)
	aV = aA + 2
	if H&2147483646 != aV {
		aA = aV
		goto aA
	}
	if H&1 == 0 {
		f = ai
		goto D
	}
	aW = aV
az:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aW))))
	if uint32((bW+-65)&255) < 26 {
		goto aF
	}
	bX = 0
aG:
	d4 = bX | bW
	*(*uint8)(unsafe.Add(a, uint32(ai+aW))) = uint8(d4)
	f = ai
D:
	if j != q {
		goto aH
	}
	n = -1
	X = j
	c = U
h:
	if c == 0 {
		goto E
	}
	if uint32(c) < uint32(e) {
		goto aI
	}
	if c != e {
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	al = m.Env.Malloc(m, int32(24))
	a = m.M
	if al != 0 {
		goto aJ
	}
	Fn194(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if ay == q {
		goto c
	}
	s = ay
	bI = bH
aK:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if -1 < ag {
		goto aL
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bJ = dW & 63
	aU = ag & 31
	if 4294967263 < uint32(ag) {
		goto aM
	}
	w = aU<<6 | bJ
	ah = s + 2
G:
	if 128 <= uint32(w) {
		goto aN
	}
	S = w
	T = ah
	az = 1
p:
	bN = az + bI
	if uint32(S&2097119+-65) < 26 {
		goto q
	}
	if uint32(S+-48) < 10 {
		goto q
	}
	switch S + -43 {
	case 0, 2, 3:
		goto q
	default:
		goto c
	case 15:
		j = T
		U = bN
		goto z
	}
aM:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bL = bJ<<6 | dX&63
	if 4294967280 <= uint32(ag) {
		goto aO
	}
	w = bL | aU<<12
	ah = s + 3
	goto G
aL:
	bK = 1
	S = ag & 255
	T = s + bK
	az = bK
	goto p
aO:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	w = bL<<6 | dY&63 | aU<<18&1835008
	ah = s + 4
	goto G
aN:
	if !(2048 <= uint32(w)) {
		S = w
		T = ah
		az = 2
		goto p
	}
	if uint32(w) < 65536 {
		goto aP
	}
	bM = 4
aQ:
	S = w
	T = ah
	az = bM
	goto p
aP:
	bM = 3
	goto aQ
q:
	if T != q {
		s = T
		bI = bN
		goto aK
	}
	goto c
ay:
	Fn194(m, 1, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	b4 = m.G1
	Fn217(m, b4+201954, 35, b4+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eb = m.G1
	Fn2784(m, d, e, h, l, eb+493640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bS = 32
	goto aC
aD:
	bV = 32
	goto aE
aF:
	bX = 32
	goto aG
aH:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if -1 < aj {
		goto aR
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bY = d5 & 63
	aX = aj & 31
	if 4294967264 <= uint32(aj) {
		goto aS
	}
	V = aX<<6 | bY
	I = j + 2
r:
	if V == 92 {
		goto aT
	}
	if V != 47 {
		n = V
		X = I
		c = U
		goto h
	}
aT:
	b0 = U + 1
	if I != q {
		goto aU
	}
	n = -1
	X = I
	c = b0
	goto h
aR:
	V = aj & 255
	I = j + 1
	goto r
aS:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bZ = bY<<6 | d6&63
	if !(4294967280 <= uint32(aj)) {
		V = bZ | aX<<12
		I = j + 3
		goto r
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	V = bZ<<6 | d7&63 | aX<<18&1835008
	I = j + 4
	goto r
aU:
	t = I
	aY = b0
aV:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if ak <= -1 {
		goto aW
	}
	W = ak & 255
	J = t + 1
s:
	if W == 47 {
		goto aX
	}
	if W != 92 {
		n = W
		X = J
		c = aY
		goto h
	}
aX:
	b3 = aY + 1
	if J != q {
		t = J
		aY = b3
		goto aV
	}
	n = -1
	X = J
	c = b3
	goto h
aW:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	b1 = d8 & 63
	aZ = ak & 31
	if !(4294967263 < uint32(ak)) {
		W = aZ<<6 | b1
		J = t + 2
		goto s
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	b2 = b1<<6 | d9&63
	if !(4294967280 <= uint32(ak)) {
		W = b2 | aZ<<12
		J = t + 3
		goto s
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	W = b2<<6 | ea&63 | aZ<<18&1835008
	J = t + 4
	goto s
F:
	ed = m.G1
	Fn2784(m, d, e, 0, c, ed+493656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ec = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if -65 < ec {
		goto E
	}
	goto F
aJ:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 3
	if n == -1 {
		i = c
		y = b5
		goto d
	}
	if 128 <= uint32(n) {
		goto aY
	}
	a0 = 1
H:
	a1 = a0 + c
	am = 0
	switch n + -35 {
	case 0, 12, 28:
		i = c
		y = am
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		an = c
		ao = am
		goto i
	case 9:
		goto aZ
	default:
	}
	if n != 92 {
		an = c
		ao = am
		goto i
	}
	switch H + -2 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	default:
		b8 = 0
	}
a4:
	Y = b8
e:
	if Y == 0 {
		an = c
		ao = am
		goto i
	}
	i = c
	y = am
d:
	if i == 0 {
		goto I
	}
	if uint32(i) < uint32(e) {
		goto a5
	}
	if e != i {
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e - i
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d + i
	eR = m.G2
	ds = base.I64_extend_i32_u(eR+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds | base.I64_extend_i32_u(b+272)
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ds | base.I64_extend_i32_u(b+252)
	eS = m.G1
	Fn214(m, b+344, eS+300, b+496)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+348))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn2231(m, b+600, aE, cv, l2, aM&1)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if a7 != 2 {
		goto a6
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
a7:
	if cu == 0 {
		goto K
	}
	m.Env.Free(m, aE)
	a = m.M
K:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fk == 0 {
		goto a8
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+264))
	m.Env.Free(m, fl)
	a = m.M
a8:
	if l == h {
		goto L
	}
a9:
	m.Env.Free(m, f)
	a = m.M
L:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 2 {
		goto ba
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	do = fm
	dp = fn
	dq = fo
	dr = fp
	goto v
b:
	eQ = m.G1
	Fn2784(m, d, e, B, A, eQ+493672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cl = 4
	cm = b + 496 | cl
	cn = 0
	eN = m.G0
	co = 16
	z = eN - co
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 4294967296
	cp = 10
	cq = 1
	Fn255(m, z+cl, cn, cp, cq, cq)
	a = m.M
	gc = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(cm))) = gc
	eO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cs = eO + cr
	ct = m.G1
	gd = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(cs))) = gd
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(cs)+8)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = cr + cp
	m.G0 = z + co
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	Fn2202(m, b+152, b+496, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	goto K
aY:
	if !(2048 <= uint32(n)) {
		a0 = 2
		goto H
	}
	if uint32(n) < 65536 {
		goto bb
	}
	b6 = 4
bc:
	a0 = b6
	goto H
bb:
	b6 = 3
	goto bc
i:
	if X == q {
		i = an
		y = ao
		goto d
	}
	u = X
	g = an
	ca = a1
	v = ao
	ap = al
bd:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if -1 < aq {
		goto be
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	cb = ep & 63
	a2 = aq & 31
	if 4294967263 < uint32(aq) {
		goto bf
	}
	x = a2<<6 | cb
	ar = u + 2
N:
	if 128 <= uint32(x) {
		goto bg
	}
	as = x
	at = ar
	aB = 1
t:
	a3 = aB + ca
	switch as + -35 {
	case 0, 12, 28:
		i = g
		y = v
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		au = g
		av = v
		aD = ap
		goto j
	case 9:
		goto bh
	default:
	}
	if as != 92 {
		au = g
		av = v
		aD = ap
		goto j
	}
	switch H + -2 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	default:
		cg = 0
	}
bm:
	Z = cg
f:
	if Z == 0 {
		au = g
		av = v
		aD = ap
		goto j
	}
	i = g
	y = v
	goto d
aZ:
	o = a1 + -1
	if o == c {
		goto M
	}
	if uint32(o) < uint32(c) {
		A = o
		B = c
		goto b
	}
	if uint32(e) < uint32(o) {
		A = o
		B = c
		goto b
	}
	if c == e {
		goto O
	}
	if c == 0 {
		goto bn
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if en < -64 {
		A = o
		B = c
		goto b
	}
bn:
	if o == e {
		goto O
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(d+o))))
	if eo < -64 {
		A = o
		B = c
		goto b
	}
O:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = o - c
	*(*int32)(unsafe.Add(a, uint32(al))) = d + c
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b9
	an = a1
	ao = b9
	goto i
bo:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	b8 = base.B2i32(em == 1701603686)
	goto a4
a1:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	b7 = f + 2
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if (ei^29559|(ej^115))&65535 != 0 {
		goto bp
	}
	Y = 1
	goto e
a0:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	Y = base.B2i32(eh == 29559)
	goto e
a3:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	Y = base.B2i32(ef^1886680168|(eg^115) == 0)
	goto e
a2:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee != 1886680168 {
		goto bo
	}
	Y = 1
	goto e
bp:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	Y = base.B2i32((ek^29798|(el^112))&65535 == 0)
	goto e
bq:
	i = au
	y = av
	goto d
bf:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	cd = cb<<6 | eq&63
	if 4294967280 <= uint32(aq) {
		goto br
	}
	x = cd | a2<<12
	ar = u + 3
	goto N
be:
	cc = 1
	as = aq & 255
	at = u + cc
	aB = cc
	goto t
br:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	x = cd<<6 | er&63 | a2<<18&1835008
	ar = u + 4
	goto N
bg:
	if !(2048 <= uint32(x)) {
		as = x
		at = ar
		aB = 2
		goto t
	}
	if uint32(x) < 65536 {
		goto bs
	}
	ce = 4
bt:
	as = x
	at = ar
	aB = ce
	goto t
bs:
	ce = 3
	goto bt
j:
	if at != q {
		u = at
		g = au
		ca = a3
		v = av
		ap = aD
		goto bd
	}
	goto bq
bh:
	p = a3 + -1
	if p == g {
		goto M
	}
	if uint32(p) < uint32(g) {
		A = p
		B = g
		goto b
	}
	if uint32(e) < uint32(p) {
		A = p
		B = g
		goto b
	}
	if g == e {
		goto P
	}
	if g == 0 {
		goto bu
	}
	eB = int32(*(*int8)(unsafe.Add(a, uint32(d+g))))
	if eB <= -65 {
		A = p
		B = g
		goto b
	}
bu:
	if p == e {
		goto P
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	if eC <= -65 {
		A = p
		B = g
		goto b
	}
P:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if v != eD {
		a6 = ap
		goto Q
	}
	aC = b + 260
	eE = m.G0
	K = eE - 16
	m.G0 = K
	a4 = 4
	ch = *(*int32)(unsafe.Add(a, uint32(aC)))
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ci = ch << 1
	if uint32(a4) < uint32(ci) {
		goto bv
	}
	a5 = a4
bw:
	Fn2967(m, K+a4, ch, eF, a5, 4, 8)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if eG != 1 {
		goto bx
	}
	eH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, eH, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = base.B2i32(eA == 1701603686)
	goto bm
bj:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	cf = f + 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if (ew^29559|(ex^115))&65535 != 0 {
		goto bz
	}
	Z = 1
	goto f
bi:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	Z = base.B2i32(ev == 29559)
	goto f
bl:
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	Z = base.B2i32(et^1886680168|(eu^115) == 0)
	goto f
bk:
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if es != 1886680168 {
		goto by
	}
	Z = 1
	goto f
bz:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	Z = base.B2i32((ey^29798|(ez^112))&65535 == 0)
	goto f
Q:
	cj = a6 + v<<3
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = p - g
	*(*int32)(unsafe.Add(a, uint32(cj))) = d + g
	ck = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	au = a3
	av = ck
	aD = a6
	goto j
bA:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a6 = eK
	goto Q
bv:
	a5 = ci
	goto bw
bx:
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = eJ
	m.G0 = K + 16
	goto bA
J:
	eM = m.G1
	Fn2784(m, d, e, i, e, eM+493688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(d+i))))
	if -65 < eL {
		goto I
	}
	goto J
a6:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cw
	dt = *(*int64)(unsafe.Add(a, uint32(b)+636))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+604))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cw
	gj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gl
	eT = Fn2086(m, b+272, aE, cv, dP&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = a7
	*(*uint8)(unsafe.Add(a, uint32(b)+432)) = uint8(eT)
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(cx)
	gm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gp
	if y == cx {
		goto bB
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if eU != 0 {
		goto bC
	}
	cy = 4
	cz = b + 496 | cy
	cA = 0
	eV = m.G0
	cB = 16
	C = eV - cB
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cA
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 4294967296
	cC = 10
	cD = 1
	Fn255(m, C+cy, cA, cC, cD, cD)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(C)+4))
	*(*int64)(unsafe.Add(a, uint32(cz))) = gq
	eW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cF = eW + cE
	cG = m.G1
	gr = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(cF))) = gr
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(cF)+8)) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cE + cC
	m.G0 = C + cB
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	Fn2202(m, b+152, b+496, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
R:
	Fn2092(m, b+344)
	a = m.M
	goto a7
S:
	if cu == 0 {
		goto bD
	}
	m.Env.Free(m, aE)
	a = m.M
bD:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fi == 0 {
		goto bE
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	m.Env.Free(m, fj)
	a = m.M
bE:
	if l == h {
		goto L
	}
	goto a9
u:
	switch L + -2 {
	case 0:
		goto bF
	case 1:
		goto bG
	case 2:
		goto bH
	case 3:
		goto bI
	default:
		cI = 0
	}
bJ:
	N = cI
g:
	if N != 0 {
		goto bK
	}
	cJ = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cJ
	e9 = m.G1
	if N != 0 {
		goto bM
	}
	cK = e9 + 40958
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = l2
	cL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cL + y<<3
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b + 251
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = b + 440
	Fn2232(m, b+496, b+476)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gs
	fa = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fa
	cM = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if cM == -1 {
		goto bO
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = gw
	fb = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	goto R
bB:
	base.MemoryCopy(m, b+144, b+344, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = -1
	goto S
bC:
	k = *(*int32)(unsafe.Add(a, uint32(b)+364))
	L = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if L == 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(L) < uint32(a8) {
		goto bP
	}
	if L == a8 {
		goto u
	}
bQ:
	eZ = m.G1
	Fn2784(m, k, a8, 0, L, eZ+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(k+L))))
	if -65 < eY {
		goto u
	}
	goto bQ
bR:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	cI = base.B2i32(e8 == 1701603686)
	goto bJ
bG:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	cH = k + 2
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if (e4^29559|(e5^115))&65535 != 0 {
		goto bS
	}
	N = 1
	goto g
bF:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	N = base.B2i32(e3 == 29559)
	goto g
bI:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	N = base.B2i32(e1^1886680168|(e2^115) == 0)
	goto g
bH:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e0 != 1886680168 {
		goto bR
	}
	N = 1
	goto g
bS:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	N = base.B2i32((e6^29798|(e7^112))&65535 == 0)
	goto g
bK:
	cJ = L
	goto bL
bM:
	cK = k
	goto bN
bO:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gx
	cN = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cN
	fc = *(*int32)(unsafe.Add(a, uint32(b)+452))
	a9 = fc
	ba = cN * 72
bT:
	if ba == 0 {
		goto bU
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(a9+52))))
	if fd != 0 {
		a9 = a9 + 72
		ba = ba + -72
		goto bT
	}
	cO = 4
	cP = b + 496 | cO
	cQ = 0
	fe = m.G0
	cR = 16
	D = fe - cR
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cQ
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 4294967296
	cS = 10
	cT = 1
	Fn255(m, D+cO, cQ, cS, cT, cT)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(D)+4))
	*(*int64)(unsafe.Add(a, uint32(cP))) = gy
	ff = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cV = ff + cU
	cW = m.G1
	gz = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(cV))) = gz
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(cW)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(cV)+8)) = uint16(fg)
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = cU + cS
	m.G0 = D + cR
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	Fn2202(m, b+152, b+496, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	Fn2091(m, b+448)
	a = m.M
	goto R
bU:
	cX = b + 496
	base.MemoryCopy(m, cX, b+344, int32(92))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fh
	gA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gA
	base.MemoryCopy(m, b+144, cX, int32(104))
	goto S
ba:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gK
	aw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bb == -1 {
		bk = aw
		bl = cY
		bm = cZ
		bn = c0
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if fr == -1 {
		goto bV
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aa == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(aa) < uint32(bc) {
		goto bW
	}
	if aa != bc {
		goto U
	}
T:
	fu = Fn606(m, l1+8, aw, aa)
	a = m.M
	if fu == 0 {
		goto bX
	}
bV:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if fw == -1 {
		goto bY
	}
	c1 = l1 + 84
bZ:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if fz == -1 {
		goto b0
	}
	c2 = l1 + 96
b1:
	Fn2094(m, b+600, b+144, fv, c1, fx, fy, c2)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if fA != -1 {
		goto b2
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((fB+-1)&255) {
		goto b3
	}
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(fC)
b3:
	base.MemoryCopy(m, b+496, b+144, int32(104))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if fD == 2 {
		goto b4
	}
	c3 = m.G1
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[86]))))
	if fE != 3 {
		goto b5
	}
	db = c3 + 513064
b6:
	fL = *(*int32)(unsafe.Add(a, uint32(db)))
	fM = m.G8
	Fn222(m, b+344, fM, fL)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if fN != 0 {
		goto b7
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	base.MemoryCopy(m, dc+8, b+496, int32(104))
	dd = dc
b8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dd
	goto a
b9:
	fQ = m.G1
	Fn225(m, b+352, fQ+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn194(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+500))
	dd = fP
	goto b8
b5:
	fH = m.G0
	da = 16
	ab = fH - da
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aG + 514036
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aG + 67804
	fI = m.G2
	Fn196(m, b+344, aG+513024, fI+2, aG+40634, 12, ab+4)
	a = m.M
	m.G0 = ab + da
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if fJ != 0 {
		goto b9
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+348))
	db = fK
	goto b6
b2:
	bf = m.Env.Malloc(m, int32(72))
	a = m.M
	if bf == 0 {
		goto ca
	}
	c6 = b + 344
	Fn2181(m, c6, l2)
	a = m.M
	c7 = b + 496
	Fn2182(m, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	gL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gP
	base.MemoryCopy(m, bf, c7, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	fG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fG != 2 {
		goto cd
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c8 {
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = c9
	if c9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto a
bX:
	O = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if O != 0 {
		goto ce
	}
	bd = 1
V:
	be = m.Env.Malloc(m, int32(72))
	a = m.M
	if be == 0 {
		goto cb
	}
	c4 = b + 344
	Fn2181(m, c4, l2)
	a = m.M
	c5 = b + 496
	Fn2182(m, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = -2147483548
	base.MemoryCopy(m, be, c5, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn2095(m, b+144)
	a = m.M
	goto a
U:
	ft = m.G1
	Fn2784(m, aw, bc, 0, aa, ft+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	fs = int32(*(*int8)(unsafe.Add(a, uint32(aw+aa))))
	if -65 < fs {
		goto T
	}
	goto U
bY:
	c1 = 0
	goto bZ
b0:
	c2 = 0
	goto b1
ce:
	fF = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	aF = m.Env.Malloc(m, O)
	a = m.M
	if aF == 0 {
		goto cc
	}
	if O == 0 {
		bd = aF
		goto V
	}
	base.MemoryCopy(m, aF, fF, O)
	bd = aF
	goto V
cd:
	Fn2095(m, b+144)
	a = m.M
	goto a
b7:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gT
	Fn2095(m, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g1
	fO = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fO
	goto a
cf:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+680))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aI = fX + dj
	aJ = m.G1
	g2 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(aI))) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = g4
	fY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(aI)+23)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dj + 27
	bj = m.Env.Malloc(m, int32(72))
	a = m.M
	if bj == 0 {
		goto Y
	}
	dk = b + 344
	Fn2181(m, dk, l2)
	a = m.M
	dl = b + 496
	Fn2182(m, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = g5
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fZ
	base.MemoryCopy(m, bj, dl, int32(72))
	dm = bj
	goto w
Z:
	bh = di
	goto aa
ab:
	bi = dh
	goto ac
ad:
	fW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fW
	m.G0 = P + 16
	goto cf
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bY, b, bZ, V, f, al, am, y, t, b0, b1, b2, z, b3, b4, b5 int32
	var b6, g, an, ao, A, W, b7, b8, b9, ca, cb, ap, cc, j, I, cd int32
	var ce, cf, cg, ch, J, aq, ci, ar, c, cj, ck, cl, cm, as, u, at int32
	var cn, co, cp, cq, au, cr, v, av, cs, aw, ax, ay, az, ct, X, aA int32
	var cu, Y, aB, cv, Z, aC, cw, cx, cy, aa, h, aD, aE, B, cz, ab int32
	var i, aF, aG, C, o, s, K, cA, w, ac, aH, cB, D, cC, cD, aI int32
	var aJ, cE, x, ad, aK, cF, cG, cH, aL, aM, cI, cJ, L, k, N, cK int32
	var cL, cM, cN, cO, O, aN, cP, aO, d, cQ, P, cR, cS, cT, aP, aQ int32
	var Q, cU, aR, aS, aT, aU, aV, cV, cW, aW, cX, cY, cZ, c0, c1, aX int32
	var R, c2, c3, E, S, c4, c5, c6, c7, c8, T, aY, c9, aZ, e, da int32
	var U, a0, a1, db, dc, dd, a2, a3, de, df, a4, dg, dh, di, dj, dk int32
	var dl, dm, a5, ae, dn, l, a6, a7, do, af, dp, n, a8, a9, dq, ag int32
	var F, ba, bb, dr, ds, dt, du, dv, dw, dx, dy, ah, G, bc, bd, dz int32
	var dA, dB, dC, dD, dE, dF, dG, ai, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var be, bf, dP, dQ, p, q, r, bg, dR, bh, aj, H, ak, dS, dT int32
	var dU, bi, bj, bk, bl, bm, dV, bn, bo, bp, bq, br, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, bs, bt, bu, bv int64
	var bw, ec, bx, by, bz, bA, bB, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var bC, bD, bE, bF, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bG, bH, bI, bJ, eZ int64
	var e0, e1, e2, e3, e4, bK, bL, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, bM, bN, bO, bP, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, bQ, bR, bS, bT, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, bU, bV, bW, bX, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8 int64
	bY = m.G0
	b = bY - 448
	m.G0 = b
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ != 1 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
v:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	am = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	dU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dU
	y = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = am
	bh = f
w:
	aj = 0
	H = bh
	ak = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f8
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	dS = int32(uint32(H) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(dS)
	dT = int32(uint32(H) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(dT)
e:
	m.G0 = b + 448
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 43632
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = W + 43641
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 447
	if b7 != 2 {
		goto x
	}
	b8 = m.G1
	ap = b8 + 604244
y:
	cc = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = m.Env.PyObject_CallOneArg(m, cc, t)
	a = m.M
	if j != 0 {
		goto z
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto A
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[6])))
	if cf == 2 {
		goto B
	}
	Fn187(m, b+447)
	a = m.M
B:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[7])))
	if ce == ch {
		goto C
	}
	J = b + 400
	aq = 0
	ci = m.G0
	ar = 48
	c = ci - ar
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aq)
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cj)
	Fn3039(m, c+36, c+47)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = dZ
	m.G0 = c + ar
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d3
D:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l2
	cm = m.G7
	as = Fn439(m)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
E:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	if cn == 3 {
		goto F
	}
	co = Fn612(m, b+352)
	a = m.M
	au = co
G:
	cr = *(*int32)(unsafe.Add(a, uint32(au)))
	v = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
H:
	cs = m.Env.PyErr_GivenExceptionMatches(m, v, u)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if cs != 0 {
		goto I
	}
	ct = m.G9
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
J:
	cu = m.G39
	Y = *(*int32)(unsafe.Add(a, uint32(cu)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
K:
	cv = m.G40
	Z = *(*int32)(unsafe.Add(a, uint32(cv)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
	Fn1806(m, b+392, b+352, b+320)
	a = m.M
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if cw != 0 {
		goto M
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	if cx != 0 {
		goto N
	}
b:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f5
	dP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	p = 1
	q = dQ
	r = dP
c:
	if as == 2 {
		goto O
	}
	m.Env.PyGILState_Release(m, as)
	a = m.M
O:
	bg = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0]))) = dR + -1
	aj = p
	H = q
	ak = r
	goto g
P:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if b1&16 != 0 {
		goto Q
	}
	b2 = m.G6
	z = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < z {
		goto d
	}
	b3 = m.G6
	*(*int32)(unsafe.Add(a, uint32(b3))) = z + 1
	if z == 1073741823 {
		goto d
	}
	b4 = m.G6
	*(*int32)(unsafe.Add(a, uint32(b4))) = z
	if z != 0 {
		goto d
	}
	b5 = m.G6
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto d
Q:
	b6 = Fn1805(m, t)
	a = m.M
	if b6 == 0 {
		goto d
	}
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	dV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dV
	A = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ao
	bh = g
	goto w
a:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto k
	}
	F = m.Env.PyObject_RichCompare(m, j, ag, int32(0))
	a = m.M
	if F != 0 {
		goto S
	}
	Fn286(m, b+392)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if e5 != 1 {
		goto T
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e9
U:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fd
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fe = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fl
	ds = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ds
	goto a
W:
	af = m.G1
	dp = m.G0
	n = dp - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 461777
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af + 495332
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 447
	a8 = m.G2
	bL = 32
	a9 = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(a8+28)<<(uint(bL)%64) | base.I64_extend_i32_u(n+a9)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(a8+a9)<<(uint(bL)%64) | base.I64_extend_i32_u(n)
	dq = m.G1
	Fn217(m, dq+3518, n+16, af+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn193(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ae = m.G1
	dn = m.G0
	l = dn - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 461777
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae + 495332
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 447
	a6 = m.G2
	bK = 32
	a7 = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(a6+28)<<(uint(bK)%64) | base.I64_extend_i32_u(l+a7)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(a6+a7)<<(uint(bK)%64) | base.I64_extend_i32_u(l)
	do = m.G1
	Fn217(m, do+3518, l+16, ae+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn193(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a5 = m.G1
	Fn217(m, a5+211140, 81, a5+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cI != 2 {
		goto ac
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cJ)
ac:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		goto f
	}
	k = m.Env.PyNumber_Remainder(m, j, L)
	a = m.M
	if k != 0 {
		goto ad
	}
	N = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if N == 0 {
		goto ae
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[6])))
	if cM == 2 {
		goto af
	}
	Fn187(m, b+447)
	a = m.M
af:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[7])))
	if cL == cO {
		goto Z
	}
	O = b + 224
	aN = 0
	cP = m.G0
	aO = 48
	d = cP - aO
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aN)
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cQ)
	Fn3039(m, d+36, d+47)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = eg
	m.G0 = d + aO
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = b + 224
	eh = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = em
	en = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eo
	cR = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cR
	goto a
A:
	Fn189(m, b+320)
	a = m.M
	goto D
ah:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d6
	ck = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+400))
	aj = 1
	H = cl
	ak = ck
	goto g
x:
	b9 = m.G1
	Fn446(m, b+392, b9+604240, b+352)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ca != 0 {
		goto ah
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ap = cb
	goto y
F:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cp != 1 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if cq != 0 {
		goto l
	}
	au = b + 376
	goto G
M:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if cE == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if ad == 0 {
		goto ai
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if aK == 0 {
		goto aj
	}
	m.T0[aK].(func(*base.Module, int32))(m, ad)
	a = m.M
aj:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cF == 0 {
		goto b
	}
	m.Env.Free(m, ad)
	a = m.M
	goto b
m:
	s = 1
	K = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cA == K {
		p = K
		q = o
		r = s
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if ac == 0 {
		goto ak
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if aH == 0 {
		goto al
	}
	m.T0[aH].(func(*base.Module, int32))(m, ac)
	a = m.M
al:
	cB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cB == 0 {
		p = K
		q = o
		r = s
		goto c
	}
	m.Env.Free(m, ac)
	a = m.M
	p = K
	q = o
	r = s
	goto c
N:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ab = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	aG = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	ec = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ec
	C = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aG
	o = i
	goto m
I:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aa = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto ab
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	eb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eb
	B = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aE
	o = h
	goto m
ak:
	D = 0
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[0])))
	if !(D < cD) {
		Fn224(m, w)
		a = m.M
		p = D
		q = o
		r = s
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		p = D
		q = o
		r = s
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		p = D
		q = o
		r = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = D
	q = o
	r = s
	goto c
ai:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[0])))
	if !(0 < cH) {
		Fn224(m, x)
		a = m.M
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
ao:
	E = m.Env.PyObject_RichCompare(m, j, R, int32(1))
	a = m.M
	if E != 0 {
		goto ap
	}
	S = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if S == 0 {
		goto aq
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[6])))
	if c6 == 2 {
		goto ar
	}
	Fn187(m, b+447)
	a = m.M
ar:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[7])))
	if c5 == c8 {
		goto X
	}
	T = b + 264
	aY = 0
	c9 = m.G0
	aZ = 48
	e = c9 - aZ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aY)
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(da)
	Fn3039(m, e+36, e+47)
	a = m.M
	eI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = eL
	m.G0 = e + aZ
as:
	U = b + 264
	eM = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
at:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eX
	dc = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dc
	goto a
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c2
	eG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483625
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, l0, b+352, c3)
	a = m.M
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R != 0 {
		goto ao
	}
	goto j
ad:
	Fn2017(m, b+16, k)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cS != 1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ep = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ew
	cT = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cT
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
ae:
	Fn189(m, b+224)
	a = m.M
	goto ag
av:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if cU != 0 {
		goto aw
	}
	if 1073741823 < Q {
		goto n
	}
	aR = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	aT = Fn439(m)
	a = m.M
	aU = m.Env.PyObject_Str(m, L)
	a = m.M
	if aU != 0 {
		goto ax
	}
	Fn239(m, b+400)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eA
	aV = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aV
	cV = m.G1
	cW = Fn422(m, L, b+352, b, cV+517956)
	a = m.M
	if aT == 2 {
		goto az
	}
	m.Env.PyGILState_Release(m, aT)
	a = m.M
az:
	aW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0]))) = cX + -1
	if cW != 0 {
		goto Y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cY
	eB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 11
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cZ + 42389
	Fn2010(m, b+392, b+352)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if c0 == 0 {
		goto au
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = bF
	eC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = bE
	eD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bC
	eF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eF
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c1
	Fn982(m, b+320)
	a = m.M
	goto a
aw:
	if 1073741823 < Q {
		goto f
	}
	aX = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aU
	aV = aS
	goto ay
aA:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if dd != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4294967296
	a2 = Fn439(m)
	a = m.M
	a3 = b + 392
	Fn341(m, a3, R)
	a = m.M
	de = m.G1
	df = Fn422(m, R, a3, b+320, de+517956)
	a = m.M
	if a2 == 2 {
		goto aB
	}
	m.Env.PyGILState_Release(m, a2)
	a = m.M
aB:
	a4 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0]))) = dg + -1
	if df != 0 {
		goto W
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	eY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di + 330745
	Fn2010(m, b+392, b+320)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dj != 1 {
		goto aC
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = bJ
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = bI
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bH
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bG
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e2
	dk = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dk
	Fn982(m, b)
	a = m.M
	goto a
ap:
	Fn602(m, b+56, E)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if db == 0 {
		goto aA
	}
	goto at
aq:
	Fn189(m, b+264)
	a = m.M
	goto as
aC:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dl
	e3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483626
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, l0, b+352, dm)
	a = m.M
	goto a
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah == 0 {
		goto p
	}
	G = m.Env.PyObject_RichCompare(m, j, ah, int32(5))
	a = m.M
	if G != 0 {
		goto aD
	}
	Fn286(m, b+392)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if fs != 1 {
		goto aE
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fw
aF:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fA
aG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fI
	dA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dA
	goto a
aH:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if dt != 0 {
		goto k
	}
	Fn2013(m, b|4, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = du + 326518
	Fn2010(m, b+392, b+320)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dv != 1 {
		goto aI
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = bP
	fm = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = bO
	fn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bN
	fo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bM
	fp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fp
	dw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dw
	Fn982(m, b)
	a = m.M
	goto a
S:
	Fn602(m, b+96, F)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if dr == 0 {
		goto aH
	}
	goto V
T:
	Fn189(m, b+352)
	a = m.M
	goto U
aI:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dx
	fq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483627
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, l0, b+352, dy)
	a = m.M
	goto a
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ai == 0 {
		goto r
	}
	Fn2016(m, b+176, j, ai)
	a = m.M
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dH == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fW
	dI = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dI
	goto a
aK:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if dB != 0 {
		goto p
	}
	Fn2013(m, b|4, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dC + 42400
	Fn2010(m, b+392, b+320)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dD != 1 {
		goto aL
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = bT
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = bS
	fK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = bR
	fL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = bQ
	fM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fM
	dE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dE
	Fn982(m, b)
	a = m.M
	goto a
aD:
	Fn602(m, b+136, G)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if dz == 0 {
		goto aK
	}
	goto aG
aE:
	Fn189(m, b+352)
	a = m.M
	goto aF
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dF
	fN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483628
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, l0, b+352, dG)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto e
aJ:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if dJ != 0 {
		goto r
	}
	Fn2013(m, b|4, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dK + 42402
	Fn2010(m, b+392, b+320)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dL == 1 {
		bU = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
		bX = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+396)) = bX
		fX = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fX
		*(*int64)(unsafe.Add(a, uint32(b)+404)) = bW
		fY = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fY
		*(*int64)(unsafe.Add(a, uint32(b)+412)) = bV
		fZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fZ
		*(*int64)(unsafe.Add(a, uint32(b)+420)) = bU
		f0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f0
		dM = *(*int32)(unsafe.Add(a, uint32(b)+424))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dM
		Fn982(m, b)
		a = m.M
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dN
	f1 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483629
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, l0, b+352, dO)
	a = m.M
	goto a
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var is, b, at, aa, cN, cO, cP, bi, cQ, cR, af, it, iu, iv, iw, bj int32
	var ix, iy, iz, iA, cS, y, q, cT, cU, ag, au, cV, cW, cX, iB, bk int32
	var cY, cZ, c0, c1, iC, bl, c2, bm, c3, bn, c4, c5, c6, c7, c8, iD int32
	var bo, c9, da, ab, A, B, av, db, bp, bq, dc, v, dd, de, df, dg int32
	var dh, T, di, dj, dk, dl, dm, dn, do, aw, dp, dq, ah, w, br, dr int32
	var ds, dt, du, dv, U, dw, dx, dy, dz, dA, dB, dC, ax, dD, dE, bs int32
	var dF, dG, dH, dI, dJ, V, dK, dL, dM, dN, dO, dP, dQ, ay, dR, dS int32
	var bt, iE, az, ai, bu, dT, bv, bw, dU, dV, dW, dX, dY, aA, aB, dZ int32
	var d0, d1, C, D, z, aC, d2, d3, d4, d5, d6, aj, aD, d7, d8, d9 int32
	var iF, ea, bx, eb, ec, ed, ee, iG, by, ef, bz, eg, bA, eh, ei, ej int32
	var ek, el, iH, bB, em, aE, bC, s, aF, en, eo, ep, eq, er, ak, aG int32
	var es, et, eu, iI, ev, bD, ew, ex, ey, ez, iJ, bE, eA, bF, eB, bG int32
	var eC, eD, eE, eF, eG, iK, bH, eH, aH, bI, t, aI, eI, eJ, eK, eL int32
	var eM, al, aJ, eN, eO, eP, iL, eQ, bJ, eR, eS, eT, eU, iM, bK, eV int32
	var bL, eW, bM, eX, eY, eZ, e0, e1, iN, bN, e2, bO, aK, u, bP, bQ int32
	var e3, e4, e5, e6, am, aL, e7, e8, e9, iO, fa, bR, fb, fc, fd, fe int32
	var iP, bS, ff, bT, fg, bU, fh, fi, fj, fk, fl, iQ, bV, fm, E, fn int32
	var iR, W, F, x, bW, bX, bY, bZ, fo, fp, r, fq, fr, an, aM, fs int32
	var ft, fu, iS, b0, fv, fw, fx, fy, iT, b1, fz, b2, fA, b3, fB, fC int32
	var fD, fE, fF, iU, b4, fG, fH, ac, G, ao, b5, b6, b7, b8, fI, fJ int32
	var fK, fL, fM, X, fN, fO, fP, fQ, fR, fS, fT, aN, fU, fV, ad, fW int32
	var fX, fY, fZ, f0, Y, f1, f2, f3, f4, f5, f6, f7, aO, f8, f9, b9 int32
	var ga, gb, gc, gd, ge, Z, gf, gg, gh, gi, gj, gk, gl, aP, gm, gn int32
	var aQ, aR, ae, gp, ca, iV, cb, iW, c, iX, iY, iZ, i0, i1, i2, gq int32
	var H, ap, gr, gs, aq, gt, cc, i3, i4, i5, gu, i6, i7, i8, i9, gv int32
	var I, ja, jb, gw, gx, gy, gz, gA, gB, cd, jc, ce, jd, d, je, jf int32
	var jg, jh, ji, gC, jj, jk, gD, J, jl, jm, gE, cf, jn, cg, jo, e int32
	var jp, jq, jr, js, jt, gF, ch, ju, ci, jv, f, jw, jx, jy, jz, jA int32
	var gG, jB, jC, gH, K, jD, jE, gI, cj, jF, ck, jG, g, jH, jI, jJ int32
	var jK, jL, gJ, jM, jN, gK, L, jO, jP, gL, jQ, jR, gM, N, jS, jT int32
	var gN, cl, jU, cm, jV, h, jW, jX, jY, jZ, j0, gO, cn, j1, co, j2 int32
	var i, j3, j4, j5, j6, j7, gP, cp, j8, cq, j9, j, ka, kb, kc, kd int32
	var ke, gQ, cr, kf, cs, kg, k, kh, ki, kj, kk, kl, gR, ct, km, cu int32
	var kn, l, ko, kp, kq, kr, ks, gS, kt, ku, gT, O, kv, kw, gU, cv int32
	var kx, cw, ky, n, kz, kA, kB, kC, kD, gV, kE, kF, gW, P, kG, kH int32
	var gX, kI, kJ, gY, Q, kK, kL, gZ, kM, kN, g0, R, kO, kP, g1, kQ int32
	var kR, g2, S, kS, kT, g3, cx, kU, cy, kV, o, kW, kX, kY, kZ, k0 int32
	var g4, cz, k1, cA, k2, p, k3, k4, k5, k6, k7, g5, g6, g7, g8, g9 int32
	var ha int32
	var ar, aS, as, hb, hc, k8, aT, hd, k9, aU, he, la, hf, lb, hg, cB int64
	var hh, hi, lc, hj, hk, cC, hl, ld, aV, hm, le, aW, hn, lf, ho, lg int64
	var hp, cD, hq, hr, lh, hs, ht, cE, hu, li, aX, hv, lj, aY, hw, lk int64
	var hx, ll, hy, cF, hz, hA, lm, hB, hC, cG, hD, ln, aZ, hE, lo, a0 int64
	var hF, lp, hG, lq, hH, cH, hI, hJ, lr, hK, hL, cI, hM, ls, a1, hN int64
	var lt, a2, hO, lu, hP, lv, hQ, cJ, hR, hS, lw, hT, hU, cK, hV, lx int64
	var a3, hW, ly, a4, hX, lz, hY, lA, hZ, cL, h0, h1, lB, h2, h3, cM int64
	var a5, h4, h5, a6, h6, h7, a7, h8, a8, h9, ia, a9, ib, ic, id, ba int64
	var ie, bb, ig, bc, ih, bd, ii, be, ij, ik, bf, il, im, in, io, ip int64
	var bg, iq, bh, ir int64
	_, _, _, _, _, _, _, _, _ = it, iu, iv, iw, ix, iy, iz, iA, i2
	is = m.G0
	b = is - 1328
	m.G0 = b
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto A
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 0 {
		goto B
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if as == 0 {
		goto C
	}
	hb = as + ar
	if uint64(hb) < uint64(as) {
		goto D
	}
	if uint64(ar) < uint64(aS) {
		goto E
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l1)+26)))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l1)+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	if uint64(ar) < 4294967296 {
		goto F
	}
	cN = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	base.MemoryFill(m, b+16, int32(0), int32(152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	if uint64(aS) < 4294967296 {
		goto H
	}
	cO = 2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cO
	base.MemoryFill(m, b+184, int32(0), int32(152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	if uint64(as) < 4294967296 {
		goto J
	}
	cP = 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cP
	bi = 0
	base.MemoryFill(m, b+352, bi, int32(152))
	base.MemoryFill(m, b+512, bi, int32(156))
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cQ
	cR = base.I32_wrap_i64(int64(uint64((base.I64_extend_i32_s(aa)-base.I64_clz(hb+-1))*1292913986+82746495104) >> 32))
	af = base.I32_extend16_s(cR)
	if aa < bi {
		goto L
	}
	it = Fn2780(m, b+8, aa)
	a = m.M
	iu = Fn2780(m, b+176, aa)
	a = m.M
	iv = Fn2780(m, b+344, aa)
	a = m.M
M:
	if -1 < af {
		goto N
	}
	bj = (0 - af) & 65535
	ix = Fn2801(m, b+8, bj)
	a = m.M
	iy = Fn2801(m, b+176, bj)
	a = m.M
	iz = Fn2801(m, b+344, bj)
	a = m.M
O:
	base.MemoryCopy(m, b+1164, b+8, int32(164))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	y = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if uint32(y) < uint32(cS) {
		goto P
	}
	q = y
Q:
	if 40 < uint32(q) {
		goto R
	}
	if q != 0 {
		goto S
	}
	ab = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = ab
	A = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if uint32(ab) < uint32(A) {
		goto T
	}
	B = ab
U:
	if 41 <= uint32(B) {
		goto V
	}
	av = B << 2
W:
	if av != 0 {
		goto X
	}
	dc = 0
Y:
	if dc < at {
		goto Z
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if 41 <= uint32(v) {
		goto aa
	}
	if v != 0 {
		goto ab
	}
	ah = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	w = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if 41 <= uint32(w) {
		goto ac
	}
	br = 0
	if w == br {
		bs = br
		goto j
	}
	dr = 2
	ds = w << (uint(dr) % 32)
	dt = ds + -4
	du = int32(uint32(dt)>>(uint(dr)%32)) + 1
	dv = du & 3
	if 12 <= uint32(dt) {
		goto ad
	}
	dC = b + 176
	hq = 0
ae:
	ax = dC
	hr = hq
	dD = dv << 2
af:
	lh = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	hs = lh*10 + hr
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(hs)
	ht = int64(uint64(hs) >> 32)
	dE = dD + -4
	if dE != 0 {
		ax = ax + 4
		hr = ht
		dD = dE
		goto af
	}
	cE = ht
ag:
	if base.B2i32(cE == 0) == 0 {
		goto ah
	}
	bs = w
j:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bs
	if y == 0 {
		bt = br
		goto k
	}
	dF = 2
	dG = y << (uint(dF) % 32)
	dH = dG + -4
	dI = int32(uint32(dH)>>(uint(dF)%32)) + 1
	dJ = dI & 3
	if 12 <= uint32(dH) {
		goto ai
	}
	dQ = b + 344
	hz = 0
aj:
	ay = dQ
	hA = hz
	dR = dJ << 2
ak:
	lm = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	hB = lm*10 + hA
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(hB)
	hC = int64(uint64(hB) >> 32)
	dS = dR + -4
	if dS != 0 {
		ay = ay + 4
		hA = hC
		dR = dS
		goto ak
	}
	cG = hC
al:
	if base.B2i32(cG == 0) == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = y
	az = af
	ai = ah
	bu = y
l:
	dT = b + 672
	bv = b + 508
	bw = 164
	base.MemoryCopy(m, dT, bv, bw)
	dU = Fn2780(m, dT, 1)
	a = m.M
	dV = b + 836
	base.MemoryCopy(m, dV, bv, bw)
	dW = Fn2780(m, dV, 2)
	a = m.M
	dX = b + 1000
	base.MemoryCopy(m, dX, bv, bw)
	dY = Fn2780(m, dX, 3)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(dY)+160))
	if uint32(aA) < uint32(ai) {
		goto an
	}
	aB = aA
ao:
	if 40 < uint32(aB) {
		ae = aB
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dU)+160))
	d0 = *(*int32)(unsafe.Add(a, uint32(dW)+160))
	d1 = ai
	C = bu
	D = aB
	z = 0
ap:
	aC = D << 2
aq:
	if aC == 0 {
		goto ar
	}
	d2 = aC + -4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+(b+8))))
	d4 = *(*int32)(unsafe.Add(a, uint32(b+996+aC)))
	if d3 == d4 {
		aC = d2
		goto aq
	}
	if uint32(d3) < uint32(d4) {
		aE = d1
		bC = 0
		goto n
	}
ar:
	if D == 0 {
		goto a
	}
	d5 = 1
	if D == d5 {
		eh = d5
		ei = 0
		goto as
	}
	d6 = 1
	aj = b + 8
	aD = b + 1000
	d7 = d6
	d8 = 0
at:
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	iF = *(*int32)(unsafe.Add(a, uint32(aD)))
	ea = -1
	bx = d9 + (iF ^ ea)
	eb = bx + d7&1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	ec = 4
	ed = aj + ec
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	iG = *(*int32)(unsafe.Add(a, uint32(aD+ec)))
	by = ee + (iG ^ ea)
	ef = by + (base.B2i32(uint32(bx) < uint32(d9)) | base.B2i32(uint32(eb) < uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef
	bz = base.B2i32(uint32(by) < uint32(ee)) | base.B2i32(uint32(ef) < uint32(by))
	eg = 8
	bA = d8 + 2
	if D&62 != bA {
		aj = aj + eg
		aD = aD + eg
		d7 = bz
		d8 = bA
		goto at
	}
	if D&d6 == 0 {
		goto au
	}
	eh = bz
	ei = bA
as:
	ej = ei << 2
	ek = b + 8 + ej
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	iH = *(*int32)(unsafe.Add(a, uint32(dY+ej)))
	bB = el + (iH ^ -1)
	em = bB + eh
	*(*int32)(unsafe.Add(a, uint32(ek))) = em
	if uint32(bB) < uint32(el) {
		goto a
	}
	if uint32(em) < uint32(bB) {
		goto a
	}
av:
	ha = m.G1
	Fn217(m, ha+75248, 53, ha+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g9 = m.G1
	Fn217(m, g9+75248, 53, g9+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g8 = m.G1
	Fn217(m, g8+75248, 53, g8+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g7 = m.G1
	Fn217(m, g7+75248, 53, g7+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.G0 = b + 1328
	return
b:
	if uint32(z) <= 16 {
		g5 = az
		g6 = x
		goto r
	}
	g4 = 0
	cz = 17
	k1 = m.G1
	cA = k1 + 522592
	k2 = m.G0
	p = k2 - 32
	m.G0 = p
	if uint32(cz) < uint32(x) {
		goto aw
	}
	k3 = m.G2
	bh = base.I64_extend_i32_u(k3+32) << 32
	if uint32(g4) <= uint32(x) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bh | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh | base.I64_extend_i32_u(p+8)
	k4 = m.G1
	Fn217(m, k4+1206, p+16, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	g3 = 0
	cx = 40
	kU = m.G1
	cy = kU + 521740
	kV = m.G0
	o = kV - 32
	m.G0 = o
	if uint32(cx) < uint32(H) {
		goto az
	}
	kW = m.G2
	bg = base.I64_extend_i32_u(kW+32) << 32
	if uint32(g3) <= uint32(H) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bg | base.I64_extend_i32_u(o+8)
	kX = m.G1
	Fn217(m, kX+1206, o+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	g1 = 40
	kQ = m.G1
	kR = m.G0
	g2 = 32
	S = kR - g2
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = g1
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g1
	kS = m.G2
	ip = base.I64_extend_i32_u(kS+g2) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = ip | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ip | base.I64_extend_i32_u(S+12)
	kT = m.G1
	Fn217(m, kT+1375, S+16, kQ+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gZ = 40
	kM = m.G1
	kN = m.G0
	g0 = 32
	R = kN - g0
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gZ
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gZ
	kO = m.G2
	io = base.I64_extend_i32_u(kO+g0) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = io | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = io | base.I64_extend_i32_u(R+12)
	kP = m.G1
	Fn217(m, kP+1375, R+16, kM+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	gX = 40
	kI = m.G1
	kJ = m.G0
	gY = 32
	Q = kJ - gY
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = gX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gX
	kK = m.G2
	in = base.I64_extend_i32_u(kK+gY) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = in | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = in | base.I64_extend_i32_u(Q+12)
	kL = m.G1
	Fn217(m, kL+1375, Q+16, kI+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gV = 17
	kE = m.G1
	kF = m.G0
	gW = 32
	P = kF - gW
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gV
	kG = m.G2
	im = base.I64_extend_i32_u(kG+gW) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = im | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = im | base.I64_extend_i32_u(P+12)
	kH = m.G1
	Fn217(m, kH+1375, P+16, kE+522560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	gU = 0
	cv = 40
	kx = m.G1
	cw = kx + 521740
	ky = m.G0
	n = ky - 32
	m.G0 = n
	if uint32(cv) < uint32(G) {
		goto aG
	}
	kz = m.G2
	bf = base.I64_extend_i32_u(kz+32) << 32
	if uint32(gU) <= uint32(G) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bf | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bf | base.I64_extend_i32_u(n+8)
	kA = m.G1
	Fn217(m, kA+1206, n+16, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	gS = 40
	kt = m.G1
	ku = m.G0
	gT = 32
	O = ku - gT
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gS
	kv = m.G2
	ik = base.I64_extend_i32_u(kv+gT) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = ik | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ik | base.I64_extend_i32_u(O+12)
	kw = m.G1
	Fn217(m, kw+1375, O+16, kt+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gR = 0
	ct = 40
	km = m.G1
	cu = km + 521740
	kn = m.G0
	l = kn - 32
	m.G0 = l
	if uint32(ct) < uint32(r) {
		goto aK
	}
	ko = m.G2
	be = base.I64_extend_i32_u(ko+32) << 32
	if uint32(gR) <= uint32(r) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = be | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = be | base.I64_extend_i32_u(l+8)
	kp = m.G1
	Fn217(m, kp+1206, l+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gQ = 0
	cr = 40
	kf = m.G1
	cs = kf + 521740
	kg = m.G0
	k = kg - 32
	m.G0 = k
	if uint32(cr) < uint32(F) {
		goto aN
	}
	kh = m.G2
	bd = base.I64_extend_i32_u(kh+32) << 32
	if uint32(gQ) <= uint32(F) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bd | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bd | base.I64_extend_i32_u(k+8)
	ki = m.G1
	Fn217(m, ki+1206, k+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	gP = 0
	cp = 40
	j8 = m.G1
	cq = j8 + 521740
	j9 = m.G0
	j = j9 - 32
	m.G0 = j
	if uint32(cp) < uint32(u) {
		goto aQ
	}
	ka = m.G2
	bc = base.I64_extend_i32_u(ka+32) << 32
	if uint32(gP) <= uint32(u) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bc | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bc | base.I64_extend_i32_u(j+8)
	kb = m.G1
	Fn217(m, kb+1206, j+16, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	gO = 0
	cn = 40
	j1 = m.G1
	co = j1 + 521740
	j2 = m.G0
	i = j2 - 32
	m.G0 = i
	if uint32(cn) < uint32(t) {
		goto aT
	}
	j3 = m.G2
	bb = base.I64_extend_i32_u(j3+32) << 32
	if uint32(gO) <= uint32(t) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bb | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bb | base.I64_extend_i32_u(i+8)
	j4 = m.G1
	Fn217(m, j4+1206, i+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	gN = 0
	cl = 40
	jU = m.G1
	cm = jU + 521740
	jV = m.G0
	h = jV - 32
	m.G0 = h
	if uint32(cl) < uint32(s) {
		goto aW
	}
	jW = m.G2
	ba = base.I64_extend_i32_u(jW+32) << 32
	if uint32(gN) <= uint32(s) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ba | base.I64_extend_i32_u(h+8)
	jX = m.G1
	Fn217(m, jX+1206, h+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	gL = 40
	jQ = m.G1
	jR = m.G0
	gM = 32
	N = jR - gM
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = gL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gL
	jS = m.G2
	id = base.I64_extend_i32_u(jS+gM) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = id | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = id | base.I64_extend_i32_u(N+12)
	jT = m.G1
	Fn217(m, jT+1375, N+16, jQ+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gJ = 40
	jM = m.G1
	jN = m.G0
	gK = 32
	L = jN - gK
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = gJ
	jO = m.G2
	ic = base.I64_extend_i32_u(jO+gK) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = ic | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = ic | base.I64_extend_i32_u(L+12)
	jP = m.G1
	Fn217(m, jP+1375, L+16, jM+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gI = 0
	cj = 40
	jF = m.G1
	ck = jF + 521740
	jG = m.G0
	g = jG - 32
	m.G0 = g
	if uint32(cj) < uint32(w) {
		goto a0
	}
	jH = m.G2
	a9 = base.I64_extend_i32_u(jH+32) << 32
	if uint32(gI) <= uint32(w) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a9 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a9 | base.I64_extend_i32_u(g+8)
	jI = m.G1
	Fn217(m, jI+1206, g+16, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gG = 40
	jB = m.G1
	jC = m.G0
	gH = 32
	K = jC - gH
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gG
	jD = m.G2
	ia = base.I64_extend_i32_u(jD+gH) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = ia | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ia | base.I64_extend_i32_u(K+12)
	jE = m.G1
	Fn217(m, jE+1375, K+16, jB+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gF = 0
	ch = 40
	ju = m.G1
	ci = ju + 521740
	jv = m.G0
	f = jv - 32
	m.G0 = f
	if uint32(ch) < uint32(v) {
		goto a3
	}
	jw = m.G2
	a8 = base.I64_extend_i32_u(jw+32) << 32
	if uint32(gF) <= uint32(v) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a8 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8 | base.I64_extend_i32_u(f+8)
	jx = m.G1
	Fn217(m, jx+1206, f+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gE = 0
	cf = 40
	jn = m.G1
	cg = jn + 521740
	jo = m.G0
	e = jo - 32
	m.G0 = e
	if uint32(cf) < uint32(B) {
		goto a5
	}
	jp = m.G2
	a7 = base.I64_extend_i32_u(jp+32) << 32
	if uint32(gE) <= uint32(B) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a7 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7 | base.I64_extend_i32_u(e+8)
	jq = m.G1
	Fn217(m, jq+1206, e+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	gC = 40
	jj = m.G1
	jk = m.G0
	gD = 32
	J = jk - gD
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gC
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gC
	jl = m.G2
	h7 = base.I64_extend_i32_u(jl+gD) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = h7 | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = h7 | base.I64_extend_i32_u(J+12)
	jm = m.G1
	Fn217(m, jm+1375, J+16, jj+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gB = 0
	cd = 40
	jc = m.G1
	ce = jc + 521740
	jd = m.G0
	d = jd - 32
	m.G0 = d
	if uint32(cd) < uint32(q) {
		goto a8
	}
	je = m.G2
	a6 = base.I64_extend_i32_u(je+32) << 32
	if uint32(gB) <= uint32(q) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a6 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6 | base.I64_extend_i32_u(d+8)
	jf = m.G1
	Fn217(m, jf+1206, d+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gA = m.G1
	Fn217(m, gA+85418, 111, gA+522608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gz = m.G1
	Fn217(m, gz+85473, 109, gz+522624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gy = m.G1
	Fn217(m, gy+85345, 57, gy+522544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gx = m.G1
	Fn217(m, gx+85316, 59, gx+522528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gw = m.G1
	Fn217(m, gw+85288, 57, gw+522512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cN = 1
	goto G
H:
	cO = 1
	goto I
J:
	cP = 1
	goto K
L:
	iw = Fn2780(m, b+508, base.I32_extend16_s(0-aa))
	a = m.M
	goto M
N:
	iA = Fn2801(m, b+508, cR&32767)
	a = m.M
	goto O
P:
	q = cS
	goto Q
S:
	cT = 0
	if q == 1 {
		c4 = cT
		c5 = cT
		goto ba
	}
	cU = 0
	ag = b + 1164
	au = b + 344
	cV = cU
	cW = cU
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	iB = *(*int32)(unsafe.Add(a, uint32(ag)))
	bk = cX + iB
	cY = bk + cV&1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	cZ = 4
	c0 = ag + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(au+cZ)))
	iC = *(*int32)(unsafe.Add(a, uint32(c0)))
	bl = c1 + iC
	c2 = bl + (base.B2i32(uint32(bk) < uint32(cX)) | base.B2i32(uint32(cY) < uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2
	bm = base.B2i32(uint32(bl) < uint32(c1)) | base.B2i32(uint32(c2) < uint32(bl))
	c3 = 8
	bn = cW + 2
	if q&62 != bn {
		ag = ag + c3
		au = au + c3
		cV = bm
		cW = bn
		goto bb
	}
	if q&1 == 0 {
		goto bc
	}
	c4 = bm
	c5 = bn
ba:
	c6 = c5 << 2
	c7 = b + 1164 + c6
	c8 = *(*int32)(unsafe.Add(a, uint32(b+344+c6)))
	iD = *(*int32)(unsafe.Add(a, uint32(c7)))
	bo = c8 + iD
	c9 = bo + c4
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	if uint32(bo) < uint32(c8) {
		goto s
	}
	if !(uint32(c9) < uint32(bo)) {
		ab = q
		goto c
	}
s:
	if q == 40 {
		goto a7
	}
	da = 1
	*(*int32)(unsafe.Add(a, uint32(b+1164+q<<2))) = da
	ab = q + da
	goto c
bc:
	if bm == 0 {
		ab = q
		goto c
	}
	goto s
T:
	B = A
	goto U
bd:
	dc = base.B2i32(uint32(bq) < uint32(bp)) - base.B2i32(uint32(bp) < uint32(bq))
	goto Y
X:
	db = av + -4
	bp = *(*int32)(unsafe.Add(a, uint32(db+(b+508))))
	bq = *(*int32)(unsafe.Add(a, uint32(b+1160+av)))
	if bp == bq {
		av = db
		goto W
	}
	goto bd
Z:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	az = af + 1
	ai = iE
	bu = y
	goto l
ab:
	dd = 2
	de = v << (uint(dd) % 32)
	df = de + -4
	dg = int32(uint32(df)>>(uint(dd)%32)) + 1
	dh = dg & 3
	if 12 <= uint32(df) {
		goto be
	}
	do = b + 8
	hh = 0
bf:
	aw = do
	hi = hh
	dp = dh << 2
bg:
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	hj = lc*10 + hi
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(hj)
	hk = int64(uint64(hj) >> 32)
	dq = dp + -4
	if dq != 0 {
		aw = aw + 4
		hi = hk
		dp = dq
		goto bg
	}
	cC = hk
bh:
	if cC == 0 {
		ah = v
		goto i
	}
	if v == 40 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+de))) = base.I32_wrap_i64(cC)
	ah = v + 1
	goto i
be:
	T = b + 8
	hc = 0
	di = dg & 2147483644
bi:
	k8 = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	aT = 10
	hd = k8*aT + hc
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(hd)
	dj = T + 4
	k9 = int64(*(*uint32)(unsafe.Add(a, uint32(dj))))
	aU = 32
	he = k9*aT + int64(uint64(hd)>>(uint(aU)%64))
	*(*uint32)(unsafe.Add(a, uint32(dj))) = uint32(he)
	dk = T + 8
	la = int64(*(*uint32)(unsafe.Add(a, uint32(dk))))
	hf = la*aT + int64(uint64(he)>>(uint(aU)%64))
	*(*uint32)(unsafe.Add(a, uint32(dk))) = uint32(hf)
	dl = T + 12
	lb = int64(*(*uint32)(unsafe.Add(a, uint32(dl))))
	hg = lb*aT + int64(uint64(hf)>>(uint(aU)%64))
	*(*uint32)(unsafe.Add(a, uint32(dl))) = uint32(hg)
	cB = int64(uint64(hg) >> (uint(aU) % 64))
	dm = T + 16
	dn = di + -4
	if dn != 0 {
		T = dm
		hc = cB
		di = dn
		goto bi
	}
	if dh == 0 {
		cC = cB
		goto bh
	}
	do = dm
	hh = cB
	goto bf
ad:
	U = b + 176
	hl = 0
	dw = du & 2147483644
bj:
	ld = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	aV = 10
	hm = ld*aV + hl
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(hm)
	dx = U + 4
	le = int64(*(*uint32)(unsafe.Add(a, uint32(dx))))
	aW = 32
	hn = le*aV + int64(uint64(hm)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(dx))) = uint32(hn)
	dy = U + 8
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(dy))))
	ho = lf*aV + int64(uint64(hn)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(dy))) = uint32(ho)
	dz = U + 12
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(dz))))
	hp = lg*aV + int64(uint64(ho)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(dz))) = uint32(hp)
	cD = int64(uint64(hp) >> (uint(aW) % 64))
	dA = U + 16
	dB = dw + -4
	if dB != 0 {
		U = dA
		hl = cD
		dw = dB
		goto bj
	}
	if dv == 0 {
		cE = cD
		goto ag
	}
	dC = dA
	hq = cD
	goto ae
ah:
	if w == 40 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+ds))) = base.I32_wrap_i64(cE)
	bs = w + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bt
	az = af
	ai = ah
	bu = bt
	goto l
ai:
	V = b + 344
	hu = 0
	dK = dI & 2147483644
bk:
	li = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	aX = 10
	hv = li*aX + hu
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(hv)
	dL = V + 4
	lj = int64(*(*uint32)(unsafe.Add(a, uint32(dL))))
	aY = 32
	hw = lj*aX + int64(uint64(hv)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(dL))) = uint32(hw)
	dM = V + 8
	lk = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	hx = lk*aX + int64(uint64(hw)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(dM))) = uint32(hx)
	dN = V + 12
	ll = int64(*(*uint32)(unsafe.Add(a, uint32(dN))))
	hy = ll*aX + int64(uint64(hx)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(dN))) = uint32(hy)
	cF = int64(uint64(hy) >> (uint(aY) % 64))
	dO = V + 16
	dP = dK + -4
	if dP != 0 {
		V = dO
		hu = cF
		dK = dP
		goto bk
	}
	if dJ == 0 {
		cG = cF
		goto al
	}
	dQ = dO
	hz = cF
	goto aj
am:
	if y == 40 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b+344+dG))) = base.I32_wrap_i64(cG)
	bt = y + 1
	goto k
d:
	aq = x
bl:
	if aq == 0 {
		goto bm
	}
	gt = aq + -1
	cc = gt + l2
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if i3 == 57 {
		aq = gt
		goto bl
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	i5 = i4 + 1
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(i5)
	gu = x - aq
	if gu == 0 {
		goto b
	}
	base.MemoryFill(m, l2+aq, int32(48), gu)
	goto b
bn:
	if at <= b7 {
		goto b
	}
	i2 = Fn2780(m, b+8, 1)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(A) < uint32(gq) {
		goto bo
	}
	H = A
bp:
	if 41 <= uint32(H) {
		goto ay
	}
	ap = H << 2
bq:
	if ap == 0 {
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b+4+ap)))
	gs = *(*int32)(unsafe.Add(a, uint32(b+504+ap)))
	if gr == gs {
		ap = ap + -4
		goto bq
	}
	if uint32(gr) < uint32(gs) {
		goto b
	}
	goto d
m:
	gp = 0
	ca = 40
	iV = m.G1
	cb = iV + 521740
	iW = m.G0
	c = iW - 32
	m.G0 = c
	if uint32(ca) < uint32(ae) {
		goto br
	}
	iX = m.G2
	a5 = base.I64_extend_i32_u(iX+32) << 32
	if uint32(gp) <= uint32(ae) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 | base.I64_extend_i32_u(c+8)
	iY = m.G1
	Fn217(m, iY+1206, c+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aB = ai
	goto ao
bt:
	ae = aR
	goto m
n:
	if uint32(d0) < uint32(aE) {
		goto bu
	}
	s = d0
bv:
	if 41 <= uint32(s) {
		goto aV
	}
	aF = s << 2
bw:
	if aF == 0 {
		goto t
	}
	en = aF + -4
	eo = *(*int32)(unsafe.Add(a, uint32(en+(b+8))))
	ep = *(*int32)(unsafe.Add(a, uint32(b+832+aF)))
	if eo == ep {
		aF = en
		goto bw
	}
	if uint32(ep) <= uint32(eo) {
		goto t
	}
	aH = aE
	bI = bC
bx:
	if uint32(dZ) < uint32(aH) {
		goto by
	}
	t = dZ
bz:
	if 41 <= uint32(t) {
		goto aS
	}
	aI = t << 2
bA:
	if aI == 0 {
		goto u
	}
	eI = aI + -4
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+(b+8))))
	eK = *(*int32)(unsafe.Add(a, uint32(b+668+aI)))
	if eJ == eK {
		aI = eI
		goto bA
	}
	if uint32(eK) <= uint32(eJ) {
		goto u
	}
	bO = bI
	aK = aH
bB:
	if uint32(A) < uint32(aK) {
		goto bC
	}
	u = A
bD:
	if 41 <= uint32(u) {
		goto aP
	}
	bP = u << 2
bE:
	if bP == 0 {
		goto v
	}
	bQ = bP + -4
	e3 = *(*int32)(unsafe.Add(a, uint32(bQ+(b+8))))
	e4 = *(*int32)(unsafe.Add(a, uint32(bQ+(b+508))))
	if e3 == e4 {
		bP = bQ
		goto bE
	}
	if uint32(e4) <= uint32(e3) {
		goto v
	}
	E = aK
	fn = bO
bF:
	if z == 17 {
		goto aE
	}
	iR = fn + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+z))) = uint8(iR)
	W = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(W) < uint32(E) {
		goto bG
	}
	F = W
bH:
	if 41 <= uint32(F) {
		goto aM
	}
	x = z + 1
	bW = F << 2
bI:
	if bW != 0 {
		goto bJ
	}
	fo = 0
bK:
	base.MemoryCopy(m, b+1164, b+8, int32(164))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	if uint32(C) < uint32(fp) {
		goto bL
	}
	r = C
bM:
	if 40 < uint32(r) {
		goto aJ
	}
	if r != 0 {
		goto bN
	}
	ac = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = ac
	if uint32(ac) < uint32(A) {
		goto bO
	}
	G = ac
bP:
	if 41 <= uint32(G) {
		goto aF
	}
	ao = G << 2
bQ:
	if ao != 0 {
		goto bR
	}
	b7 = 0
bS:
	if fo < at {
		goto bn
	}
	if b7 < at {
		goto d
	}
	b8 = 0
	if E == b8 {
		ad = b8
		goto w
	}
	fI = 2
	fJ = E << (uint(fI) % 32)
	fK = fJ + -4
	fL = int32(uint32(fK)>>(uint(fI)%32)) + 1
	fM = fL & 3
	if 12 <= uint32(fK) {
		goto bT
	}
	fT = b + 8
	hI = 0
bU:
	aN = fT
	hJ = hI
	fU = fM << 2
bV:
	lr = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	hK = lr*10 + hJ
	*(*uint32)(unsafe.Add(a, uint32(aN))) = uint32(hK)
	hL = int64(uint64(hK) >> 32)
	fV = fU + -4
	if fV != 0 {
		aN = aN + 4
		hJ = hL
		fU = fV
		goto bV
	}
	cI = hL
bW:
	if base.B2i32(cI == 0) == 0 {
		goto bX
	}
	ad = E
w:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	if W == 0 {
		b9 = b8
		goto x
	}
	fW = 2
	fX = W << (uint(fW) % 32)
	fY = fX + -4
	fZ = int32(uint32(fY)>>(uint(fW)%32)) + 1
	f0 = fZ & 3
	if 12 <= uint32(fY) {
		goto bY
	}
	f7 = b + 176
	hR = 0
bZ:
	aO = f7
	hS = hR
	f8 = f0 << 2
b0:
	lw = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	hT = lw*10 + hS
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(hT)
	hU = int64(uint64(hT) >> 32)
	f9 = f8 + -4
	if f9 != 0 {
		aO = aO + 4
		hS = hU
		f8 = f9
		goto b0
	}
	cK = hU
b1:
	if base.B2i32(cK == 0) == 0 {
		goto b2
	}
	b9 = W
x:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b9
	if C != 0 {
		goto b3
	}
	aQ = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aQ
	if uint32(aA) < uint32(ad) {
		goto b4
	}
	aR = aA
b5:
	if uint32(aR) < 41 {
		d1 = ad
		C = aQ
		D = aR
		z = x
		goto ap
	}
	goto bt
a:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	aE = D
	bC = 8
	goto n
au:
	if bz == 0 {
		goto av
	}
	goto a
bu:
	s = aE
	goto bv
t:
	if s == 0 {
		goto f
	}
	eq = 1
	if s == eq {
		eC = eq
		eD = 0
		goto b6
	}
	er = 1
	ak = b + 8
	aG = b + 836
	es = er
	et = 0
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	iI = *(*int32)(unsafe.Add(a, uint32(aG)))
	ev = -1
	bD = eu + (iI ^ ev)
	ew = bD + es&1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ew
	ex = 4
	ey = ak + ex
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	iJ = *(*int32)(unsafe.Add(a, uint32(aG+ex)))
	bE = ez + (iJ ^ ev)
	eA = bE + (base.B2i32(uint32(bD) < uint32(eu)) | base.B2i32(uint32(ew) < uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA
	bF = base.B2i32(uint32(bE) < uint32(ez)) | base.B2i32(uint32(eA) < uint32(bE))
	eB = 8
	bG = et + 2
	if s&62 != bG {
		ak = ak + eB
		aG = aG + eB
		es = bF
		et = bG
		goto b7
	}
	if s&er == 0 {
		goto b8
	}
	eC = bF
	eD = bG
b6:
	eE = eD << 2
	eF = b + 8 + eE
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	iK = *(*int32)(unsafe.Add(a, uint32(dW+eE)))
	bH = eG + (iK ^ -1)
	eH = bH + eC
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH
	if uint32(bH) < uint32(eG) {
		goto f
	}
	if !(uint32(eH) < uint32(bH)) {
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	aH = s
	bI = bC | 4
	goto bx
b8:
	if bF == 0 {
		goto o
	}
	goto f
by:
	t = aH
	goto bz
u:
	if t == 0 {
		goto g
	}
	eL = 1
	if t == eL {
		eX = eL
		eY = 0
		goto b9
	}
	eM = 1
	al = b + 8
	aJ = b + 672
	eN = eM
	eO = 0
ca:
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	iL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eQ = -1
	bJ = eP + (iL ^ eQ)
	eR = bJ + eN&1
	*(*int32)(unsafe.Add(a, uint32(al))) = eR
	eS = 4
	eT = al + eS
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	iM = *(*int32)(unsafe.Add(a, uint32(aJ+eS)))
	bK = eU + (iM ^ eQ)
	eV = bK + (base.B2i32(uint32(bJ) < uint32(eP)) | base.B2i32(uint32(eR) < uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV
	bL = base.B2i32(uint32(bK) < uint32(eU)) | base.B2i32(uint32(eV) < uint32(bK))
	eW = 8
	bM = eO + 2
	if t&62 != bM {
		al = al + eW
		aJ = aJ + eW
		eN = bL
		eO = bM
		goto ca
	}
	if t&eM == 0 {
		goto cb
	}
	eX = bL
	eY = bM
b9:
	eZ = eY << 2
	e0 = b + 8 + eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	iN = *(*int32)(unsafe.Add(a, uint32(dU+eZ)))
	bN = e1 + (iN ^ -1)
	e2 = bN + eX
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2
	if uint32(bN) < uint32(e1) {
		goto g
	}
	if !(uint32(e2) < uint32(bN)) {
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	bO = bI + 2
	aK = t
	goto bB
cb:
	if bL == 0 {
		goto p
	}
	goto g
bC:
	u = aK
	goto bD
v:
	if u == 0 {
		goto h
	}
	e5 = 1
	if u == e5 {
		fh = e5
		fi = 0
		goto cc
	}
	e6 = 1
	am = b + 8
	aL = b + 508
	e7 = e6
	e8 = 0
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(am)))
	iO = *(*int32)(unsafe.Add(a, uint32(aL)))
	fa = -1
	bR = e9 + (iO ^ fa)
	fb = bR + e7&1
	*(*int32)(unsafe.Add(a, uint32(am))) = fb
	fc = 4
	fd = am + fc
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	iP = *(*int32)(unsafe.Add(a, uint32(aL+fc)))
	bS = fe + (iP ^ fa)
	ff = bS + (base.B2i32(uint32(bR) < uint32(e9)) | base.B2i32(uint32(fb) < uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff
	bT = base.B2i32(uint32(bS) < uint32(fe)) | base.B2i32(uint32(ff) < uint32(bS))
	fg = 8
	bU = e8 + 2
	if u&62 != bU {
		am = am + fg
		aL = aL + fg
		e7 = bT
		e8 = bU
		goto cd
	}
	if u&e6 == 0 {
		goto ce
	}
	fh = bT
	fi = bU
cc:
	fj = fi << 2
	fk = b + 8 + fj
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	iQ = *(*int32)(unsafe.Add(a, uint32(b+508+fj)))
	bV = fl + (iQ ^ -1)
	fm = bV + fh
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm
	if uint32(bV) < uint32(fl) {
		goto h
	}
	if !(uint32(fm) < uint32(bV)) {
		goto q
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	E = u
	fn = bO + 1
	goto bF
ce:
	if bT == 0 {
		goto q
	}
	goto h
bG:
	F = E
	goto bH
cf:
	fo = base.B2i32(uint32(bZ) < uint32(bY)) - base.B2i32(uint32(bY) < uint32(bZ))
	goto bK
bJ:
	bX = bW + -4
	bY = *(*int32)(unsafe.Add(a, uint32(bX+(b+8))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+(b+176))))
	if bY == bZ {
		bW = bX
		goto bI
	}
	goto cf
bL:
	r = fp
	goto bM
bN:
	fq = 0
	if r == 1 {
		fB = fq
		fC = fq
		goto cg
	}
	fr = 0
	an = b + 1164
	aM = b + 344
	fs = fr
	ft = fr
ch:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	iS = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = fu + iS
	fv = b0 + fs&1
	*(*int32)(unsafe.Add(a, uint32(an))) = fv
	fw = 4
	fx = an + fw
	fy = *(*int32)(unsafe.Add(a, uint32(aM+fw)))
	iT = *(*int32)(unsafe.Add(a, uint32(fx)))
	b1 = fy + iT
	fz = b1 + (base.B2i32(uint32(b0) < uint32(fu)) | base.B2i32(uint32(fv) < uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz
	b2 = base.B2i32(uint32(b1) < uint32(fy)) | base.B2i32(uint32(fz) < uint32(b1))
	fA = 8
	b3 = ft + 2
	if r&62 != b3 {
		an = an + fA
		aM = aM + fA
		fs = b2
		ft = b3
		goto ch
	}
	if r&1 == 0 {
		goto ci
	}
	fB = b2
	fC = b3
cg:
	fD = fC << 2
	fE = b + 1164 + fD
	fF = *(*int32)(unsafe.Add(a, uint32(b+344+fD)))
	iU = *(*int32)(unsafe.Add(a, uint32(fE)))
	b4 = fF + iU
	fG = b4 + fB
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG
	if uint32(b4) < uint32(fF) {
		goto z
	}
	if !(uint32(fG) < uint32(b4)) {
		ac = r
		goto e
	}
z:
	if r == 40 {
		goto aI
	}
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(b+1164+r<<2))) = fH
	ac = r + fH
	goto e
ci:
	if b2 == 0 {
		ac = r
		goto e
	}
	goto z
bO:
	G = A
	goto bP
cj:
	b7 = base.B2i32(uint32(b6) < uint32(b5)) - base.B2i32(uint32(b5) < uint32(b6))
	goto bS
bR:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+504+ao)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+1160+ao)))
	if b5 == b6 {
		ao = ao + -4
		goto bQ
	}
	goto cj
bT:
	X = b + 8
	hD = 0
	fN = fL & 2147483644
ck:
	ln = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	aZ = 10
	hE = ln*aZ + hD
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(hE)
	fO = X + 4
	lo = int64(*(*uint32)(unsafe.Add(a, uint32(fO))))
	a0 = 32
	hF = lo*aZ + int64(uint64(hE)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(fO))) = uint32(hF)
	fP = X + 8
	lp = int64(*(*uint32)(unsafe.Add(a, uint32(fP))))
	hG = lp*aZ + int64(uint64(hF)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(fP))) = uint32(hG)
	fQ = X + 12
	lq = int64(*(*uint32)(unsafe.Add(a, uint32(fQ))))
	hH = lq*aZ + int64(uint64(hG)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(fQ))) = uint32(hH)
	cH = int64(uint64(hH) >> (uint(a0) % 64))
	fR = X + 16
	fS = fN + -4
	if fS != 0 {
		X = fR
		hD = cH
		fN = fS
		goto ck
	}
	if fM == 0 {
		cI = cH
		goto bW
	}
	fT = fR
	hI = cH
	goto bU
bX:
	if E == 40 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+fJ))) = base.I32_wrap_i64(cI)
	ad = E + 1
	goto w
bY:
	Y = b + 176
	hM = 0
	f1 = fZ & 2147483644
cl:
	ls = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	a1 = 10
	hN = ls*a1 + hM
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(hN)
	f2 = Y + 4
	lt = int64(*(*uint32)(unsafe.Add(a, uint32(f2))))
	a2 = 32
	hO = lt*a1 + int64(uint64(hN)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(f2))) = uint32(hO)
	f3 = Y + 8
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(f3))))
	hP = lu*a1 + int64(uint64(hO)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(f3))) = uint32(hP)
	f4 = Y + 12
	lv = int64(*(*uint32)(unsafe.Add(a, uint32(f4))))
	hQ = lv*a1 + int64(uint64(hP)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(f4))) = uint32(hQ)
	cJ = int64(uint64(hQ) >> (uint(a2) % 64))
	f5 = Y + 16
	f6 = f1 + -4
	if f6 != 0 {
		Y = f5
		hM = cJ
		f1 = f6
		goto cl
	}
	if f0 == 0 {
		cK = cJ
		goto b1
	}
	f7 = f5
	hR = cJ
	goto bZ
b2:
	if W == 40 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+fX))) = base.I32_wrap_i64(cK)
	b9 = W + 1
	goto x
b3:
	ga = 2
	gb = C << (uint(ga) % 32)
	gc = gb + -4
	gd = int32(uint32(gc)>>(uint(ga)%32)) + 1
	ge = gd & 3
	if 12 <= uint32(gc) {
		goto cm
	}
	gl = b + 344
	h0 = 0
cn:
	aP = gl
	h1 = h0
	gm = ge << 2
co:
	lB = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	h2 = lB*10 + h1
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(h2)
	h3 = int64(uint64(h2) >> 32)
	gn = gm + -4
	if gn != 0 {
		aP = aP + 4
		h1 = h3
		gm = gn
		goto co
	}
	cM = h3
cp:
	if cM == 0 {
		aQ = C
		goto y
	}
	if C == 40 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b+344+gb))) = base.I32_wrap_i64(cM)
	aQ = C + 1
	goto y
cm:
	Z = b + 344
	hV = 0
	gf = gd & 2147483644
cq:
	lx = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	a3 = 10
	hW = lx*a3 + hV
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(hW)
	gg = Z + 4
	ly = int64(*(*uint32)(unsafe.Add(a, uint32(gg))))
	a4 = 32
	hX = ly*a3 + int64(uint64(hW)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(gg))) = uint32(hX)
	gh = Z + 8
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(gh))))
	hY = lz*a3 + int64(uint64(hX)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(gh))) = uint32(hY)
	gi = Z + 12
	lA = int64(*(*uint32)(unsafe.Add(a, uint32(gi))))
	hZ = lA*a3 + int64(uint64(hY)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(gi))) = uint32(hZ)
	cL = int64(uint64(hZ) >> (uint(a4) % 64))
	gj = Z + 16
	gk = gf + -4
	if gk != 0 {
		Z = gj
		hV = cL
		gf = gk
		goto cq
	}
	if ge == 0 {
		cM = cL
		goto cp
	}
	gl = gj
	h0 = cL
	goto cn
b4:
	aR = ad
	goto b5
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 | base.I64_extend_i32_u(c+8)
	i1 = m.G1
	Fn217(m, i1+1881, c+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	iZ = m.G2
	h4 = base.I64_extend_i32_u(iZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h4 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h4 | base.I64_extend_i32_u(c+8)
	i0 = m.G1
	Fn217(m, i0+1881, c+16, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	H = gq
	goto bp
bm:
	i6 = 49
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i6)
	if z == 0 {
		goto cr
	}
	base.MemoryFill(m, l2+1, int32(48), z)
cr:
	if !(15 < uint32(z)) {
		i7 = 48
		*(*uint8)(unsafe.Add(a, uint32(l2+x))) = uint8(i7)
		g5 = az + 1
		g6 = z + 2
		goto r
	}
	i8 = m.G1
	i9 = m.G0
	gv = 32
	I = i9 - gv
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 17
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = x
	ja = m.G2
	h5 = base.I64_extend_i32_u(ja+gv) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = h5 | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = h5 | base.I64_extend_i32_u(I+12)
	jb = m.G1
	Fn217(m, jb+1375, I+16, i8+522576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a6 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6 | base.I64_extend_i32_u(d+8)
	ji = m.G1
	Fn217(m, ji+1881, d+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	jg = m.G2
	h6 = base.I64_extend_i32_u(jg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h6 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h6 | base.I64_extend_i32_u(d+8)
	jh = m.G1
	Fn217(m, jh+1881, d+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a7 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7 | base.I64_extend_i32_u(e+8)
	jt = m.G1
	Fn217(m, jt+1881, e+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	jr = m.G2
	h8 = base.I64_extend_i32_u(jr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h8 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h8 | base.I64_extend_i32_u(e+8)
	js = m.G1
	Fn217(m, js+1881, e+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ch
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a8 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8 | base.I64_extend_i32_u(f+8)
	jA = m.G1
	Fn217(m, jA+1881, f+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ch
	jy = m.G2
	h9 = base.I64_extend_i32_u(jy+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h9 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h9 | base.I64_extend_i32_u(f+8)
	jz = m.G1
	Fn217(m, jz+1881, f+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a9 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a9 | base.I64_extend_i32_u(g+8)
	jL = m.G1
	Fn217(m, jL+1881, g+16, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cj
	jJ = m.G2
	ib = base.I64_extend_i32_u(jJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ib | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ib | base.I64_extend_i32_u(g+8)
	jK = m.G1
	Fn217(m, jK+1881, g+16, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cl
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ba | base.I64_extend_i32_u(h+8)
	j0 = m.G1
	Fn217(m, j0+1881, h+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cl
	jY = m.G2
	ie = base.I64_extend_i32_u(jY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ie | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ie | base.I64_extend_i32_u(h+8)
	jZ = m.G1
	Fn217(m, jZ+1881, h+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bb | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bb | base.I64_extend_i32_u(i+8)
	j7 = m.G1
	Fn217(m, j7+1881, i+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cn
	j5 = m.G2
	ig = base.I64_extend_i32_u(j5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ig | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ig | base.I64_extend_i32_u(i+8)
	j6 = m.G1
	Fn217(m, j6+1881, i+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cp
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bc | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bc | base.I64_extend_i32_u(j+8)
	ke = m.G1
	Fn217(m, ke+1881, j+16, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cp
	kc = m.G2
	ih = base.I64_extend_i32_u(kc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ih | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ih | base.I64_extend_i32_u(j+8)
	kd = m.G1
	Fn217(m, kd+1881, j+16, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bd | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bd | base.I64_extend_i32_u(k+8)
	kl = m.G1
	Fn217(m, kl+1881, k+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	kj = m.G2
	ii = base.I64_extend_i32_u(kj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ii | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ii | base.I64_extend_i32_u(k+8)
	kk = m.G1
	Fn217(m, kk+1881, k+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ct
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = be | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = be | base.I64_extend_i32_u(l+8)
	ks = m.G1
	Fn217(m, ks+1881, l+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ct
	kq = m.G2
	ij = base.I64_extend_i32_u(kq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ij | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ij | base.I64_extend_i32_u(l+8)
	kr = m.G1
	Fn217(m, kr+1881, l+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cv
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bf | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bf | base.I64_extend_i32_u(n+8)
	kD = m.G1
	Fn217(m, kD+1881, n+16, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cv
	kB = m.G2
	il = base.I64_extend_i32_u(kB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = il | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = il | base.I64_extend_i32_u(n+8)
	kC = m.G1
	Fn217(m, kC+1881, n+16, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bg | base.I64_extend_i32_u(o+8)
	k0 = m.G1
	Fn217(m, k0+1881, o+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cx
	kY = m.G2
	iq = base.I64_extend_i32_u(kY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iq | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iq | base.I64_extend_i32_u(o+8)
	kZ = m.G1
	Fn217(m, kZ+1881, o+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cz
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bh | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh | base.I64_extend_i32_u(p+8)
	k7 = m.G1
	Fn217(m, k7+1881, p+16, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cz
	k5 = m.G2
	ir = base.I64_extend_i32_u(k5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ir | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ir | base.I64_extend_i32_u(p+8)
	k6 = m.G1
	Fn217(m, k6+1881, p+16, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cG, f5, b, c, h, f6, p, f7, f8, f9, aS, ga, gb, q, gc, gd int32
	var ge, aT, gf, gg, cH, gh, ay, be, bf, bg, gi, gj, gk, cI, gl, aU int32
	var cJ, bh, az, cK, gm, gn, cL, u, gp, gq, gr, cM, gs, gt, Z, bi int32
	var gu, gv, bj, bk, cN, cO, cP, ae, aA, k, af, cQ, aB, v, bl, aV int32
	var gw, gx, aW, cR, gy, gz, aX, gA, gB, aY, gC, gD, aZ, bm, gE, cS int32
	var gF, ag, gG, cT, gH, gI, gJ, cU, w, gK, gL, cV, gM, bn, cW, gN int32
	var cX, gO, gP, cY, cZ, gQ, gR, gS, c0, x, gT, gU, y, aC, aD, gV int32
	var c1, gW, bo, c2, gX, gY, c3, c4, gZ, c5, g0, ah, g1, c6, g2, g3 int32
	var g4, c7, z, g5, g6, f, r, g7, g8, bp, c8, g9, ha, hb, hc, c9 int32
	var A, hd, he, hf, da, hg, ai, hh, db, hi, hj, hk, hl, hm, dc, bq int32
	var dd, aE, de, hn, df, ho, br, dg, hp, hq, hr, hs, dh, ht, di, hu int32
	var aj, hv, dj, hw, dk, hx, B, hy, dl, hz, ak, hA, dm, hB, bs, dn int32
	var hC, do, bt, hD, dp, a0, s, hE, hF, a1, dq, dr, ds, hG, C, hH int32
	var dt, bu, du, hI, dv, hJ, hK, hL, dw, dx, hM, hN, aF, dy, dz, hO int32
	var D, dA, hP, bv, dB, hQ, dC, dD, hR, hS, dE, dF, hT, hU, bw, hV int32
	var dG, hW, al, hX, dH, hY, hZ, bx, by, dI, dJ, dK, h0, h1, h2, h3 int32
	var dL, bz, dM, aG, dN, h4, dO, h5, bA, dP, h6, h7, h8, h9, dQ, bB int32
	var bC, bD, ia, ib, dR, E, ic, id, ie, dS, bE, bF, ig, dT, ih, ii int32
	var bG, bH, ij, aH, ik, il, dU, F, im, in, bI, io, ip, dV, G, iq int32
	var ir, is, bJ, it, bK, dW, iu, dX, dY, iv, iw, a2, bL, ix, iy, bM int32
	var dZ, d0, iz, iA, iB, iC, d1, bN, d2, aI, d3, iD, d4, iE, bO, d5 int32
	var iF, iG, iH, iI, d6, bP, bQ, bR, iJ, iK, d7, H, iL, iM, d8, l int32
	var bS, d9, ea, iN, iO, iP, bT, bU, eb, iQ, aJ, bV, bW, bX, iR, iS int32
	var iT, ec, iU, a3, ed, bY, aK, ee, iV, iW, ef, I, iX, iY, iZ, eg int32
	var i0, i1, aa, bZ, i2, i3, b0, b1, eh, ei, ej, am, aL, ek, el, n int32
	var an, ao, ap, aq, em, aM, J, b2, a4, i4, i5, a5, en, i6, i7, a6 int32
	var i8, i9, a7, ja, jb, a8, b3, jc, eo, jd, ar, je, ep, jf, jg, jh int32
	var eq, K, ji, jj, er, jk, b4, es, jl, et, jm, jn, eu, ev, jo, jp int32
	var jq, ew, L, jr, js, N, aN, aO, jt, ex, ju, b5, ey, jv, jw, ez int32
	var eA, jx, eB, jy, as, jz, eC, jA, jB, jC, eD, O, jD, jE, g, j int32
	var eE, jF, P, jG, eF, jH, b6, eG, jI, eH, i, eI, jJ, at, jK, b7 int32
	var eJ, au, t, ab, ac, ad, jL, jM, b8, eK, eL, jN, Q, jO, eM, b9 int32
	var eN, jP, eO, jQ, jR, jS, eP, eQ, jT, jU, a9, jV, ba, jW, d, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, eR, R, j6, j7, j8, j9, ca, eS int32
	var ka, kb, kc, kd, eT, S, ke, kf, kg, eU, kh, av, ki, eV, kj, eW int32
	var bb, eX, eY, kk, T, eZ, kl, cb, e0, km, e1, e2, kn, ko, e3, e4 int32
	var kp, kq, cc, kr, e5, ks, aw, kt, e6, ku, kv, cd, e7, kw, kx, e8 int32
	var U, ky, kz, e9, ce, kA, cf, kB, e, kC, kD, kE, kF, kG, kH, fa int32
	var kI, ax, kJ, fb, kK, kL, kM, fc, V, kN, kO, fd, fe, ff, kP, kQ int32
	var fg, cg, fh, aP, fi, kR, fj, kS, ch, fk, kT, kU, kV, kW, fl, ci int32
	var cj, ck, cl, kX, fm, kY, fn, cm, cn, kZ, fo, k0, k1, co, cp, k2 int32
	var aQ, k3, k4, fp, W, k5, k6, cq, k7, k8, fq, X, k9, la, lb, cr int32
	var lc, cs, fr, ld, fs, le, lf, bc, ct, lg, lh, cu, ft, fu, fv, li int32
	var lj, lk, ll, fw, cv, fx, aR, fy, lm, fz, ln, cw, fA, lo, lp, lq int32
	var lr, fB, cx, cy, cz, cA, ls, lt, fC, Y, lu, lv, fD, o, cB, fE int32
	var fF, lw, lx, ly, cC, cD int32
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, cE, lK, lL, lM, fP, fQ, fR, fS, bd, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, cF int64
	cG = 0
	f5 = m.G0
	b = f5 - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(c) {
		goto J
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if f6 != 0 {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(h) < uint32(p) {
		goto L
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = f7
	bV = f8
	bW = 2
M:
	bX = bW & 255
	switch bV {
	default:
		aK = bX
	case 1:
		goto N
	case 2:
		goto O
	}
p:
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(aK) < uint32(ee) {
		goto P
	}
	iV = m.G1
	iW = m.G0
	ef = 32
	I = iW - ef
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aK
	iX = m.G2
	fP = base.I64_extend_i32_u(iX+ef) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = fP | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = fP | base.I64_extend_i32_u(I+12)
	iY = m.G1
	Fn217(m, iY+1375, I+16, iV+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 144
	return
e:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	fD = base.I32_wrap_i64(int64(uint64(cF) >> 32))
	o = m.Env.Malloc(m, int32(12))
	a = m.M
	cB = base.I32_wrap_i64(cF)
	fE = 2
	if uint32(fE) < uint32(cB) {
		goto T
	}
	fF = fE
U:
	switch fF {
	default:
	case 1:
		goto V
	case 2:
		goto W
	}
	if o == 0 {
		goto S
	}
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(lw)
	cC = h
	cD = 4
q:
	*(*int32)(unsafe.Add(a, uint32(o+cD))) = cC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
X:
	ls = m.G1
	lt = m.G0
	fC = 32
	Y = lt - fC
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cs
	lu = m.G2
	f4 = base.I64_extend_i32_u(lu+fC) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = f4 | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = f4 | base.I64_extend_i32_u(Y+12)
	lv = m.G1
	Fn217(m, lv+1375, Y+16, ls+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA
	goto a
r:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS)+96)))
	aJ = ga
	bV = gb
	bW = iQ
	goto M
Y:
	eb = l1 + 608 + int32(uint32(aS)>>3)&16
	lK = *(*int64)(unsafe.Add(a, uint32(eb)))
	lL = *(*int64)(unsafe.Add(a, uint32(eb+8)))
	m.Env.X__lshrti3(m, b+112, lK, lL, aS&127)
	a = m.M
	lM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if lM&1 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	goto e
g:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	d8 = base.I32_wrap_i64(int64(uint64(cE) >> 32))
	l = m.Env.Malloc(m, int32(12))
	a = m.M
	bS = base.I32_wrap_i64(cE)
	d9 = 2
	if uint32(d9) < uint32(bS) {
		goto Z
	}
	ea = d9
aa:
	switch ea {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
	if l == 0 {
		goto ad
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iN)
	bT = h
	bU = 4
s:
	*(*int32)(unsafe.Add(a, uint32(l+bU))) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto a
t:
	bg = bf & 255
	switch be {
	default:
		az = bg
	case 1:
		goto ae
	case 2:
		goto af
	}
u:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(az) < uint32(cK) {
		goto ag
	}
	gm = m.G1
	gn = m.G0
	cL = 32
	u = gn - cL
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = az
	gp = m.G2
	fG = base.I64_extend_i32_u(gp+cL) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fG | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fG | base.I64_extend_i32_u(u+12)
	gq = m.G1
	Fn217(m, gq+1375, u+16, gm+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aT)+96)))
	ay = gf
	be = gg
	bf = gh
	goto t
ah:
	cH = l1 + 608 + int32(uint32(aT)>>3)&16
	lH = *(*int64)(unsafe.Add(a, uint32(cH)))
	lI = *(*int64)(unsafe.Add(a, uint32(cH+8)))
	m.Env.X__lshrti3(m, b+48, lH, lI, aT&127)
	a = m.M
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if lJ&1 == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
K:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(h) < uint32(q) {
		goto ai
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = gc
	be = gd
	bf = 2
	goto t
L:
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f9+h))))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l3)))
	lz = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	lA = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	lB = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	lC = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(lz|lA|(lB|lC) == 0) == 0 {
		goto Y
	}
	goto r
ai:
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ge+h))))
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(l3)))
	lD = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	lE = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	lF = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	lG = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(lD|lE|(lF|lG) == 0) == 0 {
		goto ah
	}
	goto v
h:
	if c == h {
		goto aj
	}
	bi = h + -1
	gu = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if gu&1 == 0 {
		goto ak
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(bk) < uint32(bj) {
		goto al
	}
	cN = bk - bj
am:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = gv + cN
ak:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = bi
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = bi
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	cO = c + 3
	if uint32(cO) < uint32(c) {
		goto an
	}
	cP = cO
ao:
	ae = l1 + 352
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = bi
	af = Z
ap:
	if 134217727 < uint32(af) {
		goto aq
	}
	if uint32(c) <= uint32(k) {
		goto ar
	}
	a0 = k
	s = af
w:
	if a0 != c {
		k = a0 + -1
		af = s
		goto ap
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if hE != 1 {
		goto as
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(c) < uint32(a1) {
		goto at
	}
	dq = c - a1
au:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = hF + dq
	if c != 0 {
		goto av
	}
	dr = 16
	ds = b + dr
	hG = m.G0
	C = hG - dr
	m.G0 = C
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	dt = hH + 1
	bu = dt + s&134217727
	du = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(du) <= uint32(bu) {
		goto aw
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dv = *(*int32)(unsafe.Add(a, uint32(hI+bu<<2)))
	if dv <= -1 {
		goto ax
	}
	dw = 0
	dx = dv
ay:
	*(*int32)(unsafe.Add(a, uint32(ds))) = dw
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = dx
	m.G0 = C + 16
	hM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hM&1 == 0 {
		goto az
	}
	hN = Fn3167(m, 0)
	a = m.M
	bx = hN
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	goto a
af:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if gi == 1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	goto g
ae:
	az = bg + 6
	goto u
aA:
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+348))
	if !(uint32(gk) <= uint32(ay)) {
		az = ay*6 + bg + 12
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	gl = m.G0
	aU = gl - 16
	m.G0 = aU
	cJ = int32(1) << (uint(cI) % 32)
	if !(26 < uint32(cI&31)) {
		m.G0 = aU + 16
		Z = int32(int64(cJ) | int64(int32(1073741824)))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = base.I64_extend_i32_u(cJ)
	bh = m.G1
	Fn223(m, bh+475794, 43, aU+8, bh+530088, bh+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	cM = *(*int32)(unsafe.Add(a, uint32(gr+az<<2)))
	if -1 < cM {
		Z = cM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3163(m, b+128, b+136, be, ay, bf)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gs != -1 {
		goto g
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Z = gt
	goto h
aj:
	if c != 0 {
		goto aB
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	dS = ie + 1
	bE = dS + Z&134217727
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bF) <= uint32(bE) {
		goto aC
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dT = *(*int32)(unsafe.Add(a, uint32(ig+bE<<2)))
	if dT <= -1 {
		goto aD
	}
	bG = dT
	bH = 0
aE:
	if bH&1 == 0 {
		goto aF
	}
	ij = Fn3167(m, 0)
	a = m.M
	bM = ij
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	goto a
al:
	cN = bj - bk
	goto am
an:
	cP = -1
	goto ao
i:
	if uint32(r) < 134217728 {
		goto z
	}
	if r&268435456 != 0 {
		goto z
	}
	if r&134217728 != 0 {
		goto aG
	}
	if r&1073741824 != 0 {
		goto aH
	}
	if r&536870912 == 0 {
		goto aI
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if g7 != 1 {
		goto aJ
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(f) < uint32(bp) {
		goto aK
	}
	c8 = f - bp
aL:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = g8 + c8
	if uint32(q) <= uint32(f) {
		goto aM
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+f))))
	ha = Fn3169(m, g9, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ha
	goto a
b:
	if -1 < aD {
		f = y
		r = aD
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if gV != 1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = y
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+y))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ae+c1))))
	bo = aC + gW
	if uint32(cQ) <= uint32(bo) {
		goto aO
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aB+bo<<2)))
	if c2 <= -1 {
		goto aP
	}
	c3 = 0
	c4 = c2
aQ:
	if c3 != 1 {
		f = y
		r = c4
		goto i
	}
	gZ = Fn3167(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gZ
	goto a
A:
	y = v
	aC = bl
	aD = aW
	goto b
aR:
	y = v + -2
	aC = aX
	aD = aY
	goto b
aS:
	y = v + -3
	aC = aY
	aD = aZ
	goto b
aT:
	y = v + -1
	aC = aW
	aD = aX
	goto b
aq:
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if gE != 0 {
		goto aU
	}
	cS = m.G1
	gF = m.G0
	ag = gF - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS + 208436
	gG = m.G2
	cT = 8
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(gG+cT)<<32 | base.I64_extend_i32_u(ag)
	gH = m.G1
	Fn217(m, gH+3861, ag+cT, cS+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	v = k
	bl = af
aV:
	aV = aA + -3 + v
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gw))))
	aW = *(*int32)(unsafe.Add(a, uint32(aB+(bl+gx)<<2)))
	if uint32(v) <= uint32(cP) {
		goto A
	}
	if 134217728 <= uint32(aW) {
		goto A
	}
	cR = 2
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aV+cR))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gy))))
	aX = *(*int32)(unsafe.Add(a, uint32(aB+(aW+gz)<<(uint(cR)%32))))
	if 134217727 < uint32(aX) {
		goto aT
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gA))))
	aY = *(*int32)(unsafe.Add(a, uint32(aB+(aX+gB)<<2)))
	if 134217727 < uint32(aY) {
		goto aR
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+gC))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB+(aY+gD)<<2)))
	if 134217727 < uint32(aZ) {
		goto aS
	}
	bm = v + -4
	if uint32(c) <= uint32(bm) {
		v = bm
		bl = aZ
		goto aV
	}
	a0 = bm
	s = aZ
	goto w
aU:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = k
	if uint32(k) < uint32(q) {
		goto aW
	}
	gI = m.G1
	gJ = m.G0
	cU = 32
	w = gJ - cU
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	gK = m.G2
	fH = base.I64_extend_i32_u(gK+cU) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fH | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fH | base.I64_extend_i32_u(w+12)
	gL = m.G1
	Fn217(m, gL+1375, w+16, gI+532672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aA+k))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cV))))
	bn = af&134217727 + gM
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(cW) <= uint32(bn) {
		goto aX
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(gN+bn<<2)))
	if cX <= -1 {
		goto aY
	}
	cY = 0
	cZ = cX
aZ:
	if cY&1 == 0 {
		f = k
		r = cZ
		goto i
	}
	gQ = Fn3167(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gQ
	goto a
aX:
	gR = m.G1
	gS = m.G0
	c0 = 32
	x = gS - c0
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bn
	gT = m.G2
	fI = base.I64_extend_i32_u(gT+c0) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fI | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fI | base.I64_extend_i32_u(x+12)
	gU = m.G1
	Fn217(m, gU+1375, x+16, gR+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b+32, b+136, af, cV<<8)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cY = gP
	cZ = gO
	goto aZ
aO:
	g3 = m.G1
	g4 = m.G0
	c7 = 32
	z = g4 - c7
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bo
	g5 = m.G2
	fJ = base.I64_extend_i32_u(g5+c7) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fJ | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fJ | base.I64_extend_i32_u(z+12)
	g6 = m.G1
	Fn217(m, g6+1375, z+16, g3+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	c5 = m.G1
	g0 = m.G0
	ah = g0 - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 208436
	g1 = m.G2
	c6 = 8
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(g1+c6)<<32 | base.I64_extend_i32_u(ah)
	g2 = m.G1
	Fn217(m, g2+3861, ah+c6, c5+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b+40, b+136, aC, c1<<8)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = gY
	c4 = gX
	goto aQ
z:
	a0 = f
	s = r
	goto w
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(f) < uint32(bt) {
		goto a1
	}
	dp = f - bt
a2:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = hD + dp
	goto a
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + dn
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(f) < uint32(bs) {
		goto a4
	}
	do = f - bs
a5:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = hC + do
	goto a
aJ:
	dl = m.G1
	hz = m.G0
	ak = hz - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ak))) = dl + 208405
	hA = m.G2
	dm = 8
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(hA+dm)<<32 | base.I64_extend_i32_u(ak)
	hB = m.G1
	Fn217(m, hB+3861, ak+dm, dl+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dk = m.G1
	hx = m.G0
	B = hx - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dk + 208467
	hy = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(hy)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = dk + 532688
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2771(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	hk = *(*int32)(unsafe.Add(a, uint32(hj+348)))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	hm = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if hk == 1 {
		goto a6
	}
	bq = int32(uint32(r&134217727) >> (uint(hl) % 32))
	if uint32(dc) <= uint32(bq) {
		goto a7
	}
	dd = hm + bq<<3
	aE = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if aE == 0 {
		goto a8
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(de+8))))
	if hn&2 != 0 {
		goto a9
	}
a6:
	dh = 0
ba:
	ht = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if ht&1 != 0 {
		goto a3
	}
	di = m.G1
	hu = m.G0
	aj = hu - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aj))) = di + 208405
	hv = m.G2
	dj = 8
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(hv+dj)<<32 | base.I64_extend_i32_u(aj)
	hw = m.G1
	Fn217(m, hw+3861, aj+dj, di+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hf = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if hf&1 != 0 {
		goto a0
	}
	da = m.G1
	hg = m.G0
	ai = hg - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 208405
	hh = m.G2
	db = 8
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(hh+db)<<32 | base.I64_extend_i32_u(ai)
	hi = m.G1
	Fn217(m, hi+3861, ai+db, da+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	c8 = bp - f
	goto aL
aM:
	hb = m.G1
	hc = m.G0
	c9 = 32
	A = hc - c9
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	hd = m.G2
	fK = base.I64_extend_i32_u(hd+c9) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = fK | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = fK | base.I64_extend_i32_u(A+12)
	he = m.G1
	Fn217(m, he+1375, A+16, hb+532704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	hs = m.G1
	Fn241(m, 0, 4, dg, hs+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	hr = m.G1
	Fn234(m, bq, dc, hr+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	br = 13
	if uint32(aE) < uint32(br) {
		goto bc
	}
	dg = aE - br
	if uint32(dg) <= 3 {
		goto bb
	}
	hp = *(*int32)(unsafe.Add(a, uint32(de+21)))
	dh = hp
	goto ba
a8:
	df = 0
	ho = m.G1
	Fn234(m, df, df, ho+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	hq = m.G1
	Fn241(m, br, aE, aE, hq+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	do = bs - f
	goto a5
a1:
	dp = bt - f
	goto a2
bd:
	ia = m.G1
	ib = m.G0
	dR = 32
	E = ib - dR
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aF
	ic = m.G2
	fL = base.I64_extend_i32_u(ic+dR) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = fL | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = fL | base.I64_extend_i32_u(E+12)
	id = m.G1
	Fn217(m, id+1375, E+16, ia+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD
	cA = bB
	goto f
B:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+348)))
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if h1 == 1 {
		goto be
	}
	bz = int32(uint32(dK&134217727) >> (uint(h2) % 32))
	if uint32(dL) <= uint32(bz) {
		goto bf
	}
	dM = h3 + bz<<3
	aG = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if aG == 0 {
		goto bg
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dN+8))))
	if h4&2 != 0 {
		goto bh
	}
be:
	dQ = 0
bi:
	bB = 1
	bC = dJ
	bD = dQ
	goto j
az:
	by = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dI&134217728 == by {
		bB = by
		bC = a1
		bD = s
		goto j
	}
	dJ = by
	dK = dI
	goto B
bj:
	hZ = Fn3167(m, c)
	a = m.M
	bx = hZ
	goto x
as:
	dG = m.G1
	hW = m.G0
	al = hW - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(al))) = dG + 208405
	hX = m.G2
	dH = 8
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(hX+dH)<<32 | base.I64_extend_i32_u(al)
	hY = m.G1
	Fn217(m, hY+3861, al+dH, dG+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dq = a1 - c
	goto au
av:
	aF = c + -1
	if uint32(q) <= uint32(aF) {
		goto bd
	}
	dy = b + 24
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aF))))
	hO = m.G0
	D = hO - 16
	m.G0 = D
	dA = dz & 255
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+dA)+352)))
	bv = s&134217727 + hP
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(dB) <= uint32(bv) {
		goto bk
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dC = *(*int32)(unsafe.Add(a, uint32(hQ+bv<<2)))
	if dC <= -1 {
		goto bl
	}
	dE = 0
	dF = dC
bm:
	*(*int32)(unsafe.Add(a, uint32(dy))) = dE
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dF
	m.G0 = D + 16
	hU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hU&1 != 0 {
		goto bj
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bw&134217728 != 0 {
		dJ = c
		dK = bw
		goto B
	}
	if bw&536870912 != 0 {
		goto bn
	}
	bB = 0
	bC = aF
	bD = s
	goto j
aw:
	hL = m.G1
	Fn234(m, bu, du, hL+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l1
	Fn3166(m, C, C+8, s, dt<<16|1)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(C)))
	dw = hK
	dx = hJ
	goto ay
bk:
	hT = m.G1
	Fn234(m, bv, dB, hT+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l1
	dD = 8
	Fn3166(m, D, D+dD, s, dA<<(uint(dD)%32))
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(D)))
	dE = hS
	dF = hR
	goto bm
bn:
	hV = Fn3169(m, dz, aF)
	a = m.M
	bx = hV
	goto x
bo:
	h9 = m.G1
	Fn241(m, 0, 4, dP, h9+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	h8 = m.G1
	Fn234(m, bz, dL, h8+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bA = 13
	if uint32(aG) < uint32(bA) {
		goto bp
	}
	dP = aG - bA
	if uint32(dP) <= 3 {
		goto bo
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dN+21)))
	dQ = h6
	goto bi
bg:
	dO = 0
	h5 = m.G1
	Fn234(m, dO, dO, h5+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	h7 = m.G1
	Fn241(m, bA, aG, aG, h7+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	iJ = m.G1
	iK = m.G0
	d7 = 32
	H = iK - d7
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bK
	iL = m.G2
	fO = base.I64_extend_i32_u(iL+d7) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = fO | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = fO | base.I64_extend_i32_u(H+12)
	iM = m.G1
	Fn217(m, iM+1375, H+16, iJ+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	cA = bP
	goto f
C:
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+348)))
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	iC = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if iA == 1 {
		goto br
	}
	bN = int32(uint32(d0&134217727) >> (uint(iB) % 32))
	if uint32(d1) <= uint32(bN) {
		goto bs
	}
	d2 = iC + bN<<3
	aI = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if aI == 0 {
		goto bt
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(d3+8))))
	if iD&2 != 0 {
		goto bu
	}
br:
	d6 = 0
bv:
	bP = 1
	bQ = d6
	bR = dZ
	goto k
bw:
	is = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(is+aH))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bJ)+352)))
	bK = Z&134217727 + it
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(dW) <= uint32(bK) {
		goto bq
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	dX = *(*int32)(unsafe.Add(a, uint32(iu+bK<<2)))
	if dX <= -1 {
		goto bx
	}
	a2 = dX
	bL = 0
by:
	if bL&1 == 0 {
		goto bz
	}
	ix = Fn3167(m, c)
	a = m.M
	bM = ix
	goto y
aC:
	io = m.G1
	ip = m.G0
	dV = 32
	G = ip - dV
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bE
	iq = m.G2
	fN = base.I64_extend_i32_u(iq+dV) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fN | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fN | base.I64_extend_i32_u(G+12)
	ir = m.G1
	Fn217(m, ir+1375, G+16, io+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bI = 0
	if bG&134217728 == bI {
		bP = bI
		bQ = bF
		bR = bH
		goto k
	}
	dZ = bI
	d0 = bG
	goto C
aB:
	aH = c + -1
	if uint32(aH) < uint32(q) {
		goto bw
	}
	ik = m.G1
	il = m.G0
	dU = 32
	F = il - dU
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aH
	im = m.G2
	fM = base.I64_extend_i32_u(im+dU) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = fM | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = fM | base.I64_extend_i32_u(F+12)
	in = m.G1
	Fn217(m, in+1375, F+16, ik+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b, b+136, Z, dS<<16|1)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(b)))
	bG = ih
	bH = ii
	goto aE
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	dY = 8
	Fn3166(m, b+dY, b+136, Z, bJ<<(uint(dY)%32))
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = iv
	bL = iw
	goto by
bz:
	if a2&134217728 != 0 {
		dZ = c
		d0 = a2
		goto C
	}
	if a2&536870912 == 0 {
		bP = 0
		bQ = aH
		bR = bL
		goto k
	}
	iy = Fn3169(m, bJ, aH)
	a = m.M
	bM = iy
	goto y
bA:
	iI = m.G1
	Fn241(m, 0, 4, d5, iI+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	iH = m.G1
	Fn234(m, bN, d1, iH+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	bO = 13
	if uint32(aI) < uint32(bO) {
		goto bB
	}
	d5 = aI - bO
	if uint32(d5) <= 3 {
		goto bA
	}
	iF = *(*int32)(unsafe.Add(a, uint32(d3+21)))
	d6 = iF
	goto bv
bt:
	d4 = 0
	iE = m.G1
	Fn234(m, d4, d4, iE+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	iG = m.G1
	Fn241(m, bO, aI, aI, iG+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if l == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bS
	iP = 3
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iP)
	bT = base.I32_wrap_i64(int64(uint64(cE)>>32))&-256 | d8&255
	bU = 8
	goto s
ab:
	if l == 0 {
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(d8)
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iO)
	bT = h
	bU = 4
	goto s
Z:
	ea = bS + -3
	goto aa
l:
	if c == h {
		goto bE
	}
	bZ = h + -1
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if i2&1 == 0 {
		goto bF
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(b1) < uint32(b0) {
		goto bG
	}
	eh = b1 - b0
bH:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = i3 + eh
bF:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	ei = c + 3
	if uint32(ei) < uint32(c) {
		goto bI
	}
	ej = ei
bJ:
	am = l1 + 352
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	el = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	n = bZ
	an = aa
	ao = 0
	ap = cG
	aq = cG
bK:
	if 134217727 < uint32(an) {
		goto bL
	}
	if uint32(c) <= uint32(n) {
		goto bM
	}
	au = n
	t = an
	ab = ao
	ac = ap
	ad = aq
c:
	if au != c {
		n = au + -1
		an = t
		ao = ab
		ap = ac
		aq = ad
		goto bK
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if jL != 1 {
		goto bN
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(c) < uint32(b8) {
		goto bO
	}
	eK = c - b8
bP:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = jM + eK
	if c != 0 {
		goto bQ
	}
	eL = b + 80
	jN = m.G0
	Q = jN - 16
	m.G0 = Q
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	eM = jO + 1
	b9 = eM + t&134217727
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(eN) <= uint32(b9) {
		goto bR
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	eO = *(*int32)(unsafe.Add(a, uint32(jP+b9<<2)))
	if eO <= -1 {
		goto bS
	}
	eP = 0
	eQ = eO
bT:
	*(*int32)(unsafe.Add(a, uint32(eL))) = eP
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eQ
	m.G0 = Q + 16
	jT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if jT&1 == 0 {
		goto bU
	}
	jU = Fn3167(m, 0)
	a = m.M
	cd = jU
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
O:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if iR == 1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	goto e
N:
	aK = bX + 6
	goto p
bV:
	iS = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+348))
	if !(uint32(iT) <= uint32(aJ)) {
		aK = aJ*6 + bX + 12
		goto p
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	iU = m.G0
	a3 = iU - 16
	m.G0 = a3
	ed = int32(1) << (uint(ec) % 32)
	if !(26 < uint32(ec&31)) {
		m.G0 = a3 + 16
		aa = int32(int64(ed) | int64(int32(1073741824)))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = base.I64_extend_i32_u(ed)
	bY = m.G1
	Fn223(m, bY+475794, 43, a3+8, bY+530088, bY+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	eg = *(*int32)(unsafe.Add(a, uint32(iZ+aK<<2)))
	if -1 < eg {
		aa = eg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3163(m, b+128, b+136, bV, aJ, bW)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i0 != -1 {
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aa = i1
	goto l
bE:
	if c != 0 {
		goto bW
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	fn = kY + 1
	cm = fn + aa&134217727
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(cn) <= uint32(cm) {
		goto bX
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	fo = *(*int32)(unsafe.Add(a, uint32(kZ+cm<<2)))
	if fo <= -1 {
		goto bY
	}
	co = fo
	cp = 0
bZ:
	if cp&1 == 0 {
		goto b0
	}
	k2 = Fn3167(m, 0)
	a = m.M
	cu = k2
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cu
	goto a
bG:
	eh = b0 - b1
	goto bH
bI:
	ej = -1
	goto bJ
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	kX = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(g) < uint32(cl) {
		goto b2
	}
	fm = g - cl
b3:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = kX + fm
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
	goto a
F:
	ff = 1
	kP = *(*int32)(unsafe.Add(a, uint32(el+348)))
	kQ = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if kP == ff {
		goto b4
	}
	cg = int32(uint32(fd&134217727) >> (uint(ek) % 32))
	if uint32(fg) <= uint32(cg) {
		goto b5
	}
	fh = kQ + cg<<3
	aP = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if aP == 0 {
		goto b6
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(fi+8))))
	if kR&2 != 0 {
		goto b7
	}
b4:
	fl = 0
b8:
	ci = ff
	cj = fl
	ck = fe
	goto m
b9:
	kL = m.G1
	kM = m.G0
	fc = 32
	V = kM - fc
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bb
	kN = m.G2
	f1 = base.I64_extend_i32_u(kN+fc) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = f1 | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = f1 | base.I64_extend_i32_u(V+12)
	kO = m.G1
	Fn217(m, kO+1375, V+16, kL+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	fa = m.G1
	kI = m.G0
	ax = kI - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa + 208405
	kJ = m.G2
	fb = 8
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(kJ+fb)<<32 | base.I64_extend_i32_u(ax)
	kK = m.G1
	Fn217(m, kK+3861, ax+fb, fa+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	e9 = 0
	ce = 4
	kA = m.G1
	cf = kA + 532576
	kB = m.G0
	e = kB - 32
	m.G0 = e
	if uint32(at) < uint32(e9) {
		goto cc
	}
	if uint32(at) < uint32(ce) {
		goto cd
	}
	kC = m.G2
	fY = base.I64_extend_i32_u(kC+32) << 32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fY | base.I64_extend_i32_u(e+8)
	kH = m.G1
	Fn217(m, kH+1881, e+16, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	e7 = 0
	kw = m.G1
	kx = m.G0
	e8 = 32
	U = kx - e8
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = e7
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e7
	ky = m.G2
	fX = base.I64_extend_i32_u(ky+e8) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = fX | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fX | base.I64_extend_i32_u(U+12)
	kz = m.G1
	Fn217(m, kz+1375, U+16, kw+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	kv = Fn3167(m, c)
	a = m.M
	cd = kv
	goto D
bN:
	e5 = m.G1
	ks = m.G0
	aw = ks - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aw))) = e5 + 208405
	kt = m.G2
	e6 = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(kt+e6)<<32 | base.I64_extend_i32_u(aw)
	ku = m.G1
	Fn217(m, ku+3861, aw+e6, e5+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	bb = c + -1
	if uint32(p) <= uint32(bb) {
		goto b9
	}
	eX = b + 88
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aL+bb))))
	kk = m.G0
	T = kk - 16
	m.G0 = T
	eZ = eY & 255
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eZ)+352)))
	cb = t&134217727 + kl
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(e0) <= uint32(cb) {
		goto cg
	}
	km = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	e1 = *(*int32)(unsafe.Add(a, uint32(km+cb<<2)))
	if e1 <= -1 {
		goto ch
	}
	e3 = 0
	e4 = e1
ci:
	*(*int32)(unsafe.Add(a, uint32(eX))) = e3
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = e4
	m.G0 = T + 16
	kq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if kq&1 != 0 {
		goto cf
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cc&134217728 == 0 {
		goto cj
	}
	fd = cc
	fe = c
	goto F
bU:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if eW&134217728 == 0 {
		ci = ab
		cj = ac
		ck = ad
		goto m
	}
	fd = eW
	fe = 0
	goto F
ck:
	kg = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if kg&1 != 0 {
		goto b1
	}
	eU = m.G1
	kh = m.G0
	av = kh - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(av))) = eU + 208405
	ki = m.G2
	eV = 8
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(ki+eV)<<32 | base.I64_extend_i32_u(av)
	kj = m.G1
	Fn217(m, kj+3861, av+eV, eU+532592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	j8 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if j8 != 1 {
		goto ca
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(g) < uint32(ca) {
		goto cm
	}
	eS = g - ca
cn:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = j9 + eS
	if uint32(p) <= uint32(g) {
		goto co
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aL+g))))
	kb = Fn3169(m, ka, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kb
	goto a
cp:
	j4 = m.G1
	j5 = m.G0
	eR = 32
	R = j5 - eR
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b6
	j6 = m.G2
	fV = base.I64_extend_i32_u(j6+eR) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fV | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fV | base.I64_extend_i32_u(R+12)
	j7 = m.G1
	Fn217(m, j7+1375, R+16, j4+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	a9 = 13
	jV = m.G1
	ba = jV + 530840
	jW = m.G0
	d = jW - 32
	m.G0 = d
	if uint32(i) < uint32(a9) {
		goto cr
	}
	if uint32(i) < uint32(i) {
		goto cs
	}
	jX = m.G2
	bd = base.I64_extend_i32_u(jX+32) << 32
	if uint32(a9) <= uint32(i) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bd | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bd | base.I64_extend_i32_u(d+8)
	jY = m.G1
	Fn217(m, jY+1206, d+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(j) < 134217728 {
		au = g
		t = j
		ab = ao
		ac = ap
		ad = aq
		goto c
	}
	if j&268435456 != 0 {
		au = g
		t = j
		ab = ao
		ac = ap
		ad = aq
		goto c
	}
	if j&134217728 != 0 {
		goto cu
	}
	if j&1073741824 != 0 {
		goto ck
	}
	if j&536870912 != 0 {
		goto cl
	}
	eE = m.G1
	jF = m.G0
	P = jF - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = eE + 208467
	jG = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(jG)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = eE + 532688
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = P + 12
	Fn2771(m, P+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if aO <= -1 {
		goto cv
	}
	g = N
	j = aO
	goto n
G:
	N = J
	aN = b2
	aO = a5
	goto d
cw:
	N = J + -2
	aN = a6
	aO = a7
	goto d
cx:
	N = J + -3
	aN = a7
	aO = a8
	goto d
cy:
	N = J + -1
	aN = a5
	aO = a6
	goto d
bL:
	jc = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if jc != 0 {
		goto cz
	}
	eo = m.G1
	jd = m.G0
	ar = jd - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ar))) = eo + 208436
	je = m.G2
	ep = 8
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(je+ep)<<32 | base.I64_extend_i32_u(ar)
	jf = m.G1
	Fn217(m, jf+3861, ar+ep, eo+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	J = n
	b2 = an
cA:
	a4 = aL + -3 + J
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+3))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(am+i4))))
	a5 = *(*int32)(unsafe.Add(a, uint32(aM+(b2+i5)<<2)))
	if uint32(J) <= uint32(ej) {
		goto G
	}
	if 134217728 <= uint32(a5) {
		goto G
	}
	en = 2
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+en))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(am+i6))))
	a6 = *(*int32)(unsafe.Add(a, uint32(aM+(a5+i7)<<(uint(en)%32))))
	if 134217727 < uint32(a6) {
		goto cy
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(am+i8))))
	a7 = *(*int32)(unsafe.Add(a, uint32(aM+(a6+i9)<<2)))
	if 134217727 < uint32(a7) {
		goto cw
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(am+ja))))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM+(a7+jb)<<2)))
	if 134217727 < uint32(a8) {
		goto cx
	}
	b3 = J + -4
	if uint32(c) <= uint32(b3) {
		J = b3
		b2 = a8
		goto cA
	}
	au = b3
	t = a8
	ab = ao
	ac = ap
	ad = aq
	goto c
cz:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = n
	if uint32(n) < uint32(p) {
		goto cB
	}
	jg = m.G1
	jh = m.G0
	eq = 32
	K = jh - eq
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = n
	ji = m.G2
	fQ = base.I64_extend_i32_u(ji+eq) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = fQ | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = fQ | base.I64_extend_i32_u(K+12)
	jj = m.G1
	Fn217(m, jj+1375, K+16, jg+532672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aL+n))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(am+er))))
	b4 = an&134217727 + jk
	es = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(es) <= uint32(b4) {
		goto cC
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	et = *(*int32)(unsafe.Add(a, uint32(jl+b4<<2)))
	if et <= -1 {
		goto cD
	}
	eu = et
	ev = 0
cE:
	if ev&1 == 0 {
		goto cF
	}
	jo = Fn3167(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jo
	goto a
cC:
	jp = m.G1
	jq = m.G0
	ew = 32
	L = jq - ew
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b4
	jr = m.G2
	fR = base.I64_extend_i32_u(jr+ew) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = fR | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fR | base.I64_extend_i32_u(L+12)
	js = m.G1
	Fn217(m, js+1375, L+16, jp+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b+96, b+136, an, er<<8)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = jm
	ev = jn
	goto cE
cF:
	g = n
	j = eu
	goto n
cv:
	jt = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if jt != 1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = N
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aL+N))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(am+ex))))
	b5 = aN + ju
	if uint32(em) <= uint32(b5) {
		goto cH
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM+b5<<2)))
	if ey <= -1 {
		goto cI
	}
	ez = 0
	eA = ey
cJ:
	if ez != 1 {
		g = N
		j = eA
		goto n
	}
	jx = Fn3167(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jx
	goto a
cH:
	jB = m.G1
	jC = m.G0
	eD = 32
	O = jC - eD
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b5
	jD = m.G2
	fS = base.I64_extend_i32_u(jD+eD) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fS | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fS | base.I64_extend_i32_u(O+12)
	jE = m.G1
	Fn217(m, jE+1375, O+16, jB+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	eB = m.G1
	jy = m.G0
	as = jy - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(as))) = eB + 208436
	jz = m.G2
	eC = 8
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(jz+eC)<<32 | base.I64_extend_i32_u(as)
	jA = m.G1
	Fn217(m, jA+3861, as+eC, eB+532608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b+104, b+136, aN, ex<<8)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ez = jw
	eA = jv
	goto cJ
cu:
	eF = 0
	jH = *(*int32)(unsafe.Add(a, uint32(el+348)))
	if jH == 1 {
		b7 = eF
		goto H
	}
	b6 = int32(uint32(j&134217727) >> (uint(ek&31) % 32))
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(eG) <= uint32(b6) {
		goto cp
	}
	jI = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	eH = jI + b6<<3
	i = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if i == 0 {
		goto ce
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+8)))
	if jJ&2 == 0 {
		b7 = eF
		goto H
	}
	if uint32(i) < 13 {
		goto cq
	}
	at = i + -13
	if uint32(at) <= 3 {
		goto cb
	}
	jK = *(*int32)(unsafe.Add(a, uint32(eI)+21))
	b7 = jK
H:
	eJ = 1
	au = g
	t = j
	ab = eJ
	ac = b7
	ad = g + eJ
	goto c
bO:
	eK = b8 - c
	goto bP
bR:
	jS = m.G1
	Fn234(m, b9, eN, jS+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l1
	Fn3166(m, Q, Q+8, t, eM<<16|1)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(Q)))
	eP = jR
	eQ = jQ
	goto bT
ct:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bd | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bd | base.I64_extend_i32_u(d+8)
	j3 = m.G1
	Fn217(m, j3+1881, d+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	j1 = m.G2
	fU = base.I64_extend_i32_u(j1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fU | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fU | base.I64_extend_i32_u(d+8)
	j2 = m.G1
	Fn217(m, j2+1881, d+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	jZ = m.G2
	fT = base.I64_extend_i32_u(jZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fT | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fT | base.I64_extend_i32_u(d+8)
	j0 = m.G1
	Fn217(m, j0+1824, d+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	eS = ca - g
	goto cn
co:
	kc = m.G1
	kd = m.G0
	eT = 32
	S = kd - eT
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	ke = m.G2
	fW = base.I64_extend_i32_u(ke+eT) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fW | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fW | base.I64_extend_i32_u(S+12)
	kf = m.G1
	Fn217(m, kf+1375, S+16, kc+532704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	kp = m.G1
	Fn234(m, cb, e0, kp+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l1
	e2 = 8
	Fn3166(m, T, T+e2, t, eZ<<(uint(e2)%32))
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(T)))
	e3 = ko
	e4 = kn
	goto ci
cj:
	if cc&536870912 == 0 {
		ci = ab
		cj = ac
		ck = ad
		goto m
	}
	kr = Fn3169(m, eY, bb)
	a = m.M
	cd = kr
	goto D
cd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	kF = m.G2
	f0 = base.I64_extend_i32_u(kF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f0 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f0 | base.I64_extend_i32_u(e+8)
	kG = m.G1
	Fn217(m, kG+1881, e+16, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	kD = m.G2
	fZ = base.I64_extend_i32_u(kD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fZ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fZ | base.I64_extend_i32_u(e+8)
	kE = m.G1
	Fn217(m, kE+1824, e+16, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	kW = m.G1
	Fn241(m, 0, 4, fk, kW+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	kV = m.G1
	Fn234(m, cg, fg, kV+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	ch = 13
	if uint32(aP) < uint32(ch) {
		goto cL
	}
	fk = aP - ch
	if uint32(fk) <= 3 {
		goto cK
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fi+21)))
	fl = kT
	goto b8
b6:
	fj = 0
	kS = m.G1
	Fn234(m, fj, fj, kS+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	kU = m.G1
	Fn241(m, ch, aP, aP, kU+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	fm = cl - g
	goto b3
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cz
	cA = cx
	goto f
I:
	fv = 1
	li = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	lj = *(*int32)(unsafe.Add(a, uint32(li+348)))
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	fw = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if lj == fv {
		goto cM
	}
	cv = int32(uint32(fu&134217727) >> (uint(lk) % 32))
	if uint32(fw) <= uint32(cv) {
		goto cN
	}
	fx = ll + cv<<3
	aR = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	if aR == 0 {
		goto cO
	}
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(fy+8))))
	if lm&2 != 0 {
		goto cP
	}
cM:
	fB = 0
cQ:
	cx = fv
	cy = ft
	cz = fB
	goto o
cR:
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(lb+aQ))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cr)+352)))
	cs = aa&134217727 + lc
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(fr) <= uint32(cs) {
		goto X
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	fs = *(*int32)(unsafe.Add(a, uint32(ld+cs<<2)))
	if fs <= -1 {
		goto cS
	}
	bc = fs
	ct = 0
cT:
	if ct&1 == 0 {
		goto cU
	}
	lg = Fn3167(m, c)
	a = m.M
	cu = lg
	goto E
bX:
	k7 = m.G1
	k8 = m.G0
	fq = 32
	X = k8 - fq
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cm
	k9 = m.G2
	f3 = base.I64_extend_i32_u(k9+fq) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = f3 | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = f3 | base.I64_extend_i32_u(X+12)
	la = m.G1
	Fn217(m, la+1375, X+16, k7+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	cq = 0
	if co&134217728 == cq {
		cx = cq
		cy = cn
		cz = cp
		goto o
	}
	ft = cq
	fu = co
	goto I
bW:
	aQ = c + -1
	if uint32(aQ) < uint32(p) {
		goto cR
	}
	k3 = m.G1
	k4 = m.G0
	fp = 32
	W = k4 - fp
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aQ
	k5 = m.G2
	f2 = base.I64_extend_i32_u(k5+fp) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = f2 | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = f2 | base.I64_extend_i32_u(W+12)
	k6 = m.G1
	Fn217(m, k6+1375, W+16, k3+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b+64, b+136, aa, fn<<16|1)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	co = k0
	cp = k1
	goto bZ
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	Fn3166(m, b+72, b+136, aa, cr<<8)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = le
	ct = lf
	goto cT
cU:
	if bc&134217728 != 0 {
		ft = c
		fu = bc
		goto I
	}
	if bc&536870912 == 0 {
		cx = 0
		cy = aQ
		cz = ct
		goto o
	}
	lh = Fn3169(m, cr, aQ)
	a = m.M
	cu = lh
	goto E
cV:
	lr = m.G1
	Fn241(m, 0, 4, fA, lr+532576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	lq = m.G1
	Fn234(m, cv, fw, lq+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	cw = 13
	if uint32(aR) < uint32(cw) {
		goto cW
	}
	fA = aR - cw
	if uint32(fA) <= 3 {
		goto cV
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fy+21)))
	fB = lo
	goto cQ
cO:
	fz = 0
	ln = m.G1
	Fn234(m, fz, fz, ln+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	lp = m.G1
	Fn241(m, cw, aR, aR, lp+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if o == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cB
	ly = 3
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ly)
	cC = base.I32_wrap_i64(int64(uint64(cF)>>32))&-256 | fD&255
	cD = 8
	goto q
V:
	if o == 0 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fD)
	lx = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(lx)
	cC = h
	cD = 4
	goto q
T:
	fF = cB + -3
	goto U
}
