//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p31"
	"unsafe"
)

func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g1, b, g2, g3, c8, aZ, g4, g5, g6, c9, cb, g7, g8, g9, bs, cc int32
	var ha, hb, da, hc, v, db, dc, bt, hd, he, dd, c, cd, hf, hg, a0 int32
	var a1, ce, hh, bu, bv, de, df, dg, hi, dh, cf, cg, di, dj, dk, ch int32
	var dl, hj, dm, ci, cj, dn, O, do, dp, dq, dr, aF, w, P, r, D int32
	var a2, bw, Z, an, hk, bx, ds, hl, a3, dt, du, a4, hm, a5, dv, dw int32
	var a6, hn, a7, dx, dy, a8, ho, dz, ad, E, F, hp, by, ck, hq, dA int32
	var dB, dC, cl, cm, bz, aG, aH, bA, dD, hr, dE, cn, aI, s, dF, hs int32
	var dG, dH, ht, dI, hu, hv, hw, bB, x, bC, bD, dJ, hx, bE, dK, hy int32
	var hz, hA, hB, hC, ao, dL, hD, dM, a9, co, aa, dN, dO, dP, dQ, d int32
	var ap, bF, o, G, i, e, dR, dS, aJ, aK, bG, cp, hE, hF, dT, hG int32
	var hH, dU, hI, hJ, hK, hL, hM, hN, y, dV, bH, hO, hP, hQ, hR, dW int32
	var dX, hS, hT, hU, hV, hW, bI, hX, dY, dZ, d0, d1, hY, cq, cr, d2 int32
	var hZ, bJ, d3, d4, h0, d5, aq, d6, h1, d7, h2, d8, d9, h3, h4, ea int32
	var h5, eb, h6, h7, h8, ec, ed, h9, ia, ib, ic, ee, ef, id, ie, eg int32
	var eh, ig, ei, ej, ek, cs, ba, bb, el, em, ih, ii, ij, ik, il, im int32
	var aL, bc, aM, ct, in, en, cu, bK, bL, bM, io, ip, iq, ir, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ae, ar, cv, bd, be, H, ex, bN, is int32
	var it, ey, iu, iv, ez, iw, ix, iy, iz, iA, iB, af, eA, cw, iC, iD int32
	var iE, iF, eB, eC, iG, iH, iI, bO, iJ, iK, iL, bP, eD, iM, eE, iN int32
	var eF, eG, iO, iP, eH, iQ, eI, iR, iS, iT, eJ, eK, iU, iV, eL, eM int32
	var iW, eN, eO, cx, bQ, iX, cy, eP, eQ, eR, bR, bS, bT, bU, iY, iZ int32
	var i0, i1, ag, ah, ai, p, q, I, J, i2, Q, K, n, eS, i3, i4 int32
	var i5, i6, i7, i8, cz, l, t, i9, ja, cA, as, jb, aN, eT, eU, jc int32
	var cB, eV, eW, bf, at, eX, eY, jd, eZ, cC, e0, e1, bV, je, e2, e3 int32
	var e4, e5, cD, cE, e6, e7, e8, cF, e9, jf, fa, cG, cH, fb, fc, fd int32
	var z, jg, aO, fe, jh, ji, ff, cI, jj, bg, aP, jk, R, bW, jl, cJ int32
	var fg, jm, jn, jo, fh, fi, cK, fj, jp, jq, au, S, fk, fl, jr, js int32
	var jt, ju, fm, fn, fo, jv, fp, jw, fq, jx, fr, jy, fs, ft, jz, aj int32
	var jA, cL, jB, T, cM, jC, jD, cN, jE, jF, bX, fu, fv, bY, jG, jH int32
	var jI, jJ, aQ, jK, jL, jM, fw, jN, jO, jP, aR, ak, aS, fx, fy, fz int32
	var fA, fB, fC, fD, jQ, aT, fE, jR, fF, jS, fG, jT, fH, cO, jU, jV int32
	var cP, cQ, bZ, b0, jW, jX, jY, jZ, av, j0, j1, aU, cR, fI, fJ, fK int32
	var j2, j3, fL, j4, fM, j5, j6, fN, cS, j7, fO, fP, cT, j8, fQ, cU int32
	var j9, fR, fS, ka, fT, kb, fU, fV, kc, kd, ke, fW, kf, kg, fX, fY int32
	var fZ, f0, kh, ki, kj, f1, f2, f3, f4, f5, f6, f7, f8, kk, kl, U int32
	var f9, ga, km, cV, aV, gb, b1, cW, cX, gc, A, ab, aw, L, bh, kn int32
	var b2, gd, bi, cY, ko, kp, cZ, c0, kq, ge, kr, ax, gf, b3, b4, ks int32
	var gg, kt, gh, gi, bj, gj, ku, kv, c1, kw, c2, gk, ay, c3, kx, ky int32
	var c4, gl, b5, gm, gn, bk, gp, al, bl, gq, kz, gr, kA, gs, gt, gu int32
	var gv, gw, gx, N, az, aA, V, c5, aW, bm, aB, kB, gy, kC, gz, aC int32
	var bn, gA, gB, bo, kD, kE, b6, gC, gD, b7, gE, gF, ac, B, am, C int32
	var W, X, Y, u, gG, gH, gI, gJ, gK, gL, gM, gN, bp, gO, bq, gP int32
	var gQ, gR, b8, kF, gS, gT, kG, kH, j, f, g, k, h, gU, gV, b9 int32
	var gW, gX, ca, kI, kJ, br, gY, gZ, aX, aY, c6, kK, kL, c7, kM, aD int32
	var aE, g0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g2, g6, hc, hw, hF, hH, hR, hS, hT, h8, h9, ia, ic, id, ie, ij
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = im, ir, it, iv, iF, iG, iH, iT, iU, iV, i1, ja, jm, jn, jp, jq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ju, jM, jN, jO, j7, j8, j9, ke, kg, kh, ki, kl, kq, kF, kH
	g1 = m.G0
	b = g1 - 608
	m.G0 = b
	if l2 != 0 {
		goto aF
	}
	g2 = 0
	g3 = m.G0
	c8 = 16
	aZ = g3 - c8
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 16960689
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 629
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	g6 = Fn4108(m, g4, g5, 16879944, aZ)
	a = m.M
	m.G0 = aZ + c8
	aD = b
	aE = 0
f:
	m.G0 = aD + 608
	return aE
aF:
	c9 = 0
	cb = base.B2i32(l3 != c9)
	if -1 < l1 {
		goto aG
	}
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, g8, 17003519)
	a = m.M
	c = g7
N:
	if c == 0 {
		aD = b
		aE = c9
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if cd == 0 {
		a0 = c
		goto O
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if hf == 0 {
		goto aH
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	a0 = hg
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(a1+84)))
	if ce&67108864 != 0 {
		goto aI
	}
	bu = -1
	bv = -2
aJ:
	de = 0
	df = *(*int32)(unsafe.Add(a, uint32(a1+56)))
	if df == de {
		O = de
		goto j
	}
	if ce&201326592 != 0 {
		O = 0
		goto j
	}
	dg = 0
	hi = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if hi == dg {
		O = dg
		goto j
	}
	if a1 == 20152128 {
		O = 0
		goto j
	}
	if ce&268435456 != 0 {
		O = 0
		goto j
	}
	dh = 20152128
	cf = *(*int32)(unsafe.Add(a, uint32(a1+172)))
	if cf != 0 {
		goto aK
	}
	cg = a1
aL:
	if cg != dh {
		goto aM
	}
	cj = 1
P:
	if cj != 0 {
		goto aN
	}
	dn = l2
aO:
	O = dn
j:
	do = l1 + -1
	if do < 0 {
		goto aP
	}
	dp = c + 256
	dq = c + 264
	dr = 0
	aF = l1
	w = l2
	P = do
	r = l0
	D = a0
	a2 = bu
	bw = bv
	Z = dr
	an = dr
aQ:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if hk == 37 {
		goto aR
	}
	bx = r + 1
	ds = 0
	if bx&3 == ds {
		goto Q
	}
	if P == 0 {
		goto Q
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if hl != 37 {
		goto aS
	}
	aG = bx
	aH = P
k:
	bA = aG
	dD = aH
aT:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if hr != 37 {
		goto aU
	}
	cn = bA
aV:
	if cn != 0 {
		goto aW
	}
	aI = aF
aX:
	if aI == 0 {
		goto aY
	}
	base.MemoryCopy(m, D, r, aI)
aY:
	ac = aF - aI
	B = w
	am = r + aI
	C = D + aI
	W = a2
	X = bw
	Y = Z
	u = an
d:
	gG = -1
	gH = ac + gG
	if gG < gH {
		aF = ac
		w = B
		P = gH
		r = am
		D = C
		a2 = W
		bw = X
		Z = Y
		an = u
		goto aQ
	}
	if O != 0 {
		goto aZ
	}
	if X < W {
		gN = B
		bp = b
		gO = c
		bq = W
		gP = X
		gQ = Y
		gR = u
		goto R
	}
aZ:
	if u == 0 {
		goto x
	}
	gI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gI {
		goto x
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gJ
	if gJ != 0 {
		goto x
	}
	Fn2144(m, u)
	a = m.M
x:
	if Y == 0 {
		aX = b
		aY = C
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gK {
		aX = b
		aY = C
		goto l
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gL
	if gL != 0 {
		aX = b
		aY = C
		goto l
	}
	Fn2144(m, B)
	a = m.M
	aX = b
	aY = C
l:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if c6 == 0 {
		c7 = c
		goto S
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if kK == 0 {
		goto a0
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c6+20)))
	c7 = kL
S:
	kM = Fn744(m, c, aY-c7)
	a = m.M
	aD = aX
	aE = kM
	goto f
aG:
	g9 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	if cc == g9 {
		goto a1
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4]))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5]))) = hb + -1
	v = cc
a2:
	*(*int32)(unsafe.Add(a, uint32(v+268))) = cb ^ 1
	*(*int32)(unsafe.Add(a, uint32(v+264))) = cb
	*(*int64)(unsafe.Add(a, uint32(v+256))) = 0
	if l1 == 0 {
		dd = v
		goto a3
	}
	if uint32(l1) < 257 {
		goto y
	}
	if cb == 0 {
		goto a4
	}
	db = Fn640(m, 0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+256))) = db
	if db != 0 {
		goto y
	}
a5:
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	hd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5])))
	if hd != 0 {
		goto a6
	}
	he = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(v))) = he
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4]))) = v
T:
	dd = 0
a3:
	c = dd
	goto N
y:
	*(*int32)(unsafe.Add(a, uint32(v+260))) = l1
	c = v
	goto N
a1:
	da = Fn2362(m, 272)
	a = m.M
	if da != 0 {
		v = da
		goto a2
	}
	hc = Fn4137(m)
	a = m.M
	goto T
a4:
	dc = Fn740(m, 0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+256))) = dc
	if dc != 0 {
		goto y
	}
	goto a5
a6:
	Fn2365(m, v)
	a = m.M
	goto T
aH:
	a0 = cd + 16
	goto O
aI:
	hh = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bu = hh
	bv = 0
	goto aJ
z:
	cj = ci
	goto P
aK:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if dk < 1 {
		ci = dj
		goto z
	}
	ch = cf + 16
	dl = dk
a7:
	hj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if hj == dh {
		goto a8
	}
	dm = dl + -1
	if dm == 0 {
		ci = dj
		goto z
	}
	ch = ch + 4
	dl = dm
	goto a7
a9:
	ci = 0
	goto z
aM:
	di = *(*int32)(unsafe.Add(a, uint32(cg+128)))
	if di != 0 {
		cg = di
		goto aL
	}
	goto a9
a8:
	cj = 1
	goto P
aN:
	dn = 0
	goto aO
a:
	if h == 0 {
		goto A
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gU {
		goto A
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gV
	if gV != 0 {
		goto A
	}
	Fn2144(m, h)
	a = m.M
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(g+256)))
	if b9 == 0 {
		goto B
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gW {
		goto B
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gX
	if gX != 0 {
		goto B
	}
	Fn2144(m, b9)
	a = m.M
B:
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	kI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[5])))
	if kI != 0 {
		goto ba
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(g))) = kJ
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[5]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[4]))) = g
bb:
	br = 0
	if k == br {
		aD = f
		aE = br
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gY {
		aD = f
		aE = br
		goto f
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gZ
	if gZ != 0 {
		aD = f
		aE = br
		goto f
	}
	Fn2144(m, j)
	a = m.M
	aD = f
	aE = br
	goto f
R:
	b8 = 0
	kF = base.B2i32(bq < b8)
	if bq < b8 {
		goto bc
	}
	gS = gP
bd:
	*(*int32)(unsafe.Add(a, uint32(bp))) = gS
	if bq < b8 {
		goto be
	}
	gT = bq
bf:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = gT
	kG = *(*int32)(unsafe.Add(a, _consts[6]))
	kH = Fn4103(m, kG, 17033598, bp)
	a = m.M
	j = gN
	f = bp
	g = gO
	k = gQ
	h = gR
	goto a
aP:
	if O != 0 {
		aX = b
		aY = a0
		goto l
	}
	gM = 0
	if bu <= bv {
		aX = b
		aY = a0
		goto l
	}
	gN = l2
	bp = b
	gO = c
	bq = bu
	gP = bv
	gQ = gM
	gR = gM
	goto R
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	s = r + 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dF != 37 {
		goto bg
	}
	hs = 37
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(hs)
	f1 = aF + -2
	f2 = w
	f3 = r + 2
	f4 = a2
	f5 = bw
	f6 = Z
	f7 = an
bh:
	ac = f1
	B = f2
	am = f3
	C = D + 1
	W = f4
	X = f5
	Y = f6
	u = f7
	goto d
C:
	cn = 0
	goto aV
b:
	if ad == 0 {
		goto C
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if hp == 37 {
		cm = E
		bz = F
		goto U
	}
	if uint32(F) < 4 {
		cm = E
		bz = F
		goto U
	}
	by = E
	ck = F
bi:
	hq = *(*int32)(unsafe.Add(a, uint32(by)))
	dA = hq ^ 623191333
	dB = -2139062144
	if (16843008-dA|dA)&dB != dB {
		aG = by
		aH = ck
		goto k
	}
	dC = by + 4
	cl = ck + -4
	if 3 < uint32(cl) {
		by = dC
		ck = cl
		goto bi
	}
	cm = dC
	bz = cl
U:
	if bz == 0 {
		goto C
	}
	aG = cm
	aH = bz
	goto k
Q:
	ad = base.B2i32(P != ds)
	E = bx
	F = P
	goto b
aS:
	a3 = P + -1
	dt = 0
	du = base.B2i32(a3 != dt)
	a4 = r + 2
	if a4&3 == dt {
		ad = du
		E = a4
		F = a3
		goto b
	}
	if a3 == 0 {
		ad = du
		E = a4
		F = a3
		goto b
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hm == 37 {
		aG = a4
		aH = a3
		goto k
	}
	a5 = P + -2
	dv = 0
	dw = base.B2i32(a5 != dv)
	g0 = 3
	a6 = r + g0
	if a6&g0 == dv {
		ad = dw
		E = a6
		F = a5
		goto b
	}
	if a5 == 0 {
		ad = dw
		E = a6
		F = a5
		goto b
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hn == 37 {
		aG = a6
		aH = a5
		goto k
	}
	a7 = P + -3
	dx = 0
	dy = base.B2i32(a7 != dx)
	a8 = r + 4
	if a8&3 == dx {
		ad = dy
		E = a8
		F = a7
		goto b
	}
	if a7 == 0 {
		ad = dy
		E = a8
		F = a7
		goto b
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ho == 37 {
		aG = a8
		aH = a7
		goto k
	}
	dz = P + -4
	ad = base.B2i32(dz != 0)
	E = r + 5
	F = dz
	goto b
aU:
	dE = dD + -1
	if dE != 0 {
		bA = bA + 1
		dD = dE
		goto aT
	}
	goto C
aW:
	aI = cn - r
	goto aX
m:
	kn = base.B2i32(A < I)
	if A < I {
		goto bj
	}
	b2 = A
bk:
	gd = b2 + base.B2i32(ab != 0)&base.B2i32(I <= A)
	if gd < 3 {
		bk = D
		goto V
	}
	bi = gd + -2
	cY = *(*int32)(unsafe.Add(a, uint32(dp)))
	if cY == 0 {
		cZ = c
		goto W
	}
	ko = *(*int32)(unsafe.Add(a, uint32(dq)))
	if ko == 0 {
		goto bl
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cY+20)))
	cZ = kp
W:
	if bi == 0 {
		goto X
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if bi < 0 {
		goto bm
	}
	if c0^2147483647 < bi {
		goto bn
	}
	ax = c0 + bi
bo:
	gf = 256
	b3 = c + gf
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 0 {
		gg = gf
		goto bp
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	gg = ks
bp:
	if ax <= gg {
		goto t
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if kt == 0 {
		bj = ax
		goto bq
	}
	gh = base.I32_div_s(ax, int32(4))
	if gh^2147483647 < ax {
		goto br
	}
	gi = gh
bs:
	bj = gi + ax
bq:
	gj = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if b4 == 0 {
		goto bt
	}
	if gj == 0 {
		goto bu
	}
	ku = Fn643(m, b4, bj)
	a = m.M
	if ku == 0 {
		goto t
	}
	ay = -1
g:
	if ay < 0 {
		goto bv
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if c3 == 0 {
		c4 = c
		goto Y
	}
	kx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if kx == 0 {
		goto bw
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c3+20)))
	c4 = ky
Y:
	gl = c4 + (D - cZ)
	if gl != 0 {
		bk = gl
		goto V
	}
bv:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if b5 == 0 {
		goto D
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gn
	if gn != 0 {
		goto D
	}
	Fn2144(m, b5)
	a = m.M
D:
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
E:
	gb = p & 16
	if gb != 0 {
		goto bx
	}
	b1 = 32
by:
	cW = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	cX = base.B2i32(gb == 0)
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	switch gc + -43 {
	case 0, 2:
		goto bz
	default:
	}
	if p&2 == 0 {
		goto bA
	}
	A = cW
	ab = 43
	aw = cX
	L = aV
	bh = b1
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = U
	if U == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if f9&32 == 0 {
		goto bB
	}
	if f9&64 != 0 {
		goto bC
	}
	ga = 28
bD:
	cV = U
	aV = U + ga
	goto E
bE:
	if o < 0 {
		goto bF
	}
	f8 = o
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f8
	kk = *(*int32)(unsafe.Add(a, _consts[6]))
	kl = Fn4103(m, kk, 17033452, b+304)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
bg:
	if an == 0 {
		dI = dF
		goto bH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dH
	if dH != 0 {
		goto Z
	}
	Fn2144(m, an)
	a = m.M
Z:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dI = ht
bH:
	if dI&255 != 40 {
		goto bI
	}
	if O != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[6]))
	hw = Fn4103(m, hv, 16975465, b+16)
	a = m.M
	j = w
	f = b
	g = c
	k = Z
	h = hu
	goto a
bK:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+603)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(kj)
	f1 = Q
	f2 = d
	f3 = K
	f4 = o
	f5 = t
	f6 = i
	f7 = e
	goto bh
bL:
	fV = n & 255
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(fV<<2)+uint32(_consts[7]))))
	if kc&3 == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s + (l0 ^ -1)
	kd = *(*int32)(unsafe.Add(a, _consts[2]))
	ke = Fn4103(m, kd, 16938599, b+176)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
bN:
	kb = Fn752(m, l, t, e, b+603)
	a = m.M
	if kb == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	if I == -1 {
		goto bK
	}
	fU = 1
	A = fU
	ab = 0
	aw = fU
	L = b + 603
	bh = 32
	goto m
bO:
	if I != -1 {
		goto F
	}
	if q != -1 {
		goto F
	}
	if p&6 != 0 {
		goto F
	}
	fR = Fn751(m, l, t, e, p, -1, n, 0, c, D)
	a = m.M
	if fR != 0 {
		ac = Q
		B = d
		am = K
		C = fR
		W = o
		X = t
		Y = i
		u = e
		goto d
	}
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
bP:
	fC = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if fC != 20189268 {
		goto n
	}
	if I != -1 {
		goto n
	}
	if q != -1 {
		goto n
	}
	if p&6 != 0 {
		goto n
	}
	if n == 88 {
		goto n
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))))
	jQ = m.G0
	aT = jQ - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = D
	if fD != 10 {
		goto bQ
	}
	fE = 0
	jR = Fn1682(m, l, fE, fE, c, aT+12)
	a = m.M
	fG = jR
bR:
	jT = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	m.G0 = aT + 16
	fH = 0
	if fG < fH {
		goto bS
	}
	cO = jT
bT:
	if cO != 0 {
		ac = Q
		B = d
		am = K
		C = cO
		W = o
		X = t
		Y = i
		u = e
		goto d
	}
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
aa:
	A = fz
	ab = fA
	aw = 1
	L = fB
	bh = 32
	goto m
bU:
	bV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if je&8 == 0 {
		goto bV
	}
	e2 = l + 16
	e3 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e4 {
		aR = l
		ak = e3
		aS = e2
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e4 + 1
	aR = l
	ak = e3
	aS = e2
o:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aR
	if ak < q {
		goto bW
	}
	fx = q
bX:
	if q < 0 {
		goto bY
	}
	fy = fx
bZ:
	fz = fy
	fA = 0
	fB = aS
	goto aa
b0:
	cA = 0
	as = Fn2153(m, l)
	a = m.M
	if as == cA {
		bf = cA
		goto p
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if jb&64 == 0 {
		goto b1
	}
	at = as
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = at
	if at == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(at+16)))
	if eX&32 == 0 {
		goto b3
	}
	if eX&64 != 0 {
		goto b4
	}
	eY = 28
b5:
	eZ = at + eY
b6:
	cC = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if cC < q {
		goto b7
	}
	e0 = q
b8:
	if q < 0 {
		goto b9
	}
	e1 = e0
ca:
	fz = e1
	fA = 0
	fB = eZ
	goto aa
e:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s + (l0 ^ -1)
	i9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ja = Fn4103(m, i9, 16938881, b+112)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
q:
	switch ai + -104 {
	case 0, 4:
		goto cb
	case 1, 2, 3:
		Q = ag
		K = ah
		n = ai
		goto ab
	default:
	}
	if ai != 76 {
		Q = ag
		K = ah
		n = ai
		goto ab
	}
cb:
	if ag == 0 {
		goto e
	}
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	Q = ag + -1
	K = ah + 1
	n = i2
ab:
	if o <= J {
		goto bE
	}
	if o < 0 {
		l = d
		goto cc
	}
	eS = 4
	i3 = *(*int32)(unsafe.Add(a, uint32(d+eS)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3+87))))
	if i4&eS != 0 {
		goto cd
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	cz = 0
ac:
	l = cz
cc:
	if l == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	if Q != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c+268))) = 0
ce:
	t = J + 1
	switch n + -69 {
	case 0, 1, 2, 32, 33, 34:
		goto bO
	default:
		goto bL
	case 19, 31, 36, 42, 48, 51:
		goto bP
	case 28, 45:
		goto b0
	case 29, 46:
		goto bU
	case 30:
		goto bN
	}
ad:
	if cv == 46 {
		goto cf
	}
	cy = ae
	eP = ar
	eQ = cv
	eR = -1
cg:
	if -1 < cy {
		ag = cy
		ah = eP
		ai = eQ
		p = bd
		q = eR
		I = be
		J = H
		goto q
	}
	goto e
G:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[7]))))
	if in&4 == 0 {
		et = aL
		eu = bc
		ev = aM
		ew = -1
		goto ae
	}
	en = aM + -48
	if aL < 1 {
		ep = aL
		eq = bc
		er = aM
		es = en
		goto af
	}
	cu = aL
	bK = bc
	bL = en
ch:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[7]))))
	if io&4 == 0 {
		goto ci
	}
	ip = base.I32_div_s(-2147483601-bM, int32(10))
	if bL <= ip {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = s + (l0 ^ -1)
	iq = *(*int32)(unsafe.Add(a, _consts[2]))
	ir = Fn4103(m, iq, 16938535, b+400)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + (l0 ^ -1)
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[2]))
	im = Fn4103(m, il, 16938137, b+32)
	a = m.M
	j = w
	f = b
	g = c
	k = Z
	h = ik
	goto a
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = s + (l0 ^ -1)
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[2]))
	ij = Fn4103(m, ii, 16938187, b+592)
	a = m.M
	j = w
	f = b
	g = c
	k = Z
	h = ih
	goto a
ah:
	if ap != 0 {
		goto cl
	}
	dR = 0
	aL = -1
	bc = bF
	aM = dR
	ct = dR
	goto G
bI:
	if a2 <= -2 {
		goto ck
	}
	d = w
	ap = P
	bF = s
	o = a2
	G = bw
	i = Z
	e = 0
	goto ah
bJ:
	if aF+-2 < 1 {
		goto ag
	}
	bB = r + 2
	x = 0
	bC = aF + -3
	bD = 1
cm:
	dJ = r + x
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+2))))
	switch hx + -40 {
	case 0:
		goto cn
	case 1:
		goto co
	default:
		bE = bD
	}
ai:
	if bE <= 0 {
		goto cp
	}
	dK = 1
	if bC < dK {
		goto ag
	}
	x = x + dK
	bC = bC + -1
	bD = bE
	goto cm
cp:
	if -1 < x {
		goto cq
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, hz, 16907759)
	a = m.M
	aa = hy
r:
	if aa != 0 {
		goto cr
	}
	j = w
	f = b
	g = c
	k = Z
	h = 0
	goto a
cn:
	bE = bD + 1
	goto ai
co:
	bE = bD + -1
	goto ai
cr:
	if Z == 0 {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	if dO != 0 {
		goto H
	}
	Fn2144(m, w)
	a = m.M
H:
	dP = Fn504(m, O, aa)
	a = m.M
	if dP == 0 {
		goto cs
	}
	d = dP
	ap = bC
	bF = dJ + 3
	o = -3
	G = -4
	i = 1
	e = aa
	goto ah
cq:
	if bB == 0 {
		goto ct
	}
	if x == 1 {
		hA = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
		aa = hA*24 + 20268852
		goto r
	}
ct:
	if x == 0 {
		aa = 20268832
		goto r
	}
	if !(uint32(x) < 2147483631) {
		hB = 0
		hC = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, hC, 16928966)
		a = m.M
		aa = hB
		goto r
	}
	ao = Fn2372(m, x+17)
	a = m.M
	if ao == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = 20154224
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < dL {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dL + 1
cv:
	Fn2197(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = x
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+x+16))) = uint8(hD)
	a9 = ao
cw:
	if bB == 0 {
		co = a9
		goto I
	}
	if x == 0 {
		co = a9
		goto I
	}
	base.MemoryCopy(m, a9+16, bB, x)
	aa = a9
	goto r
I:
	aa = co
	goto r
cu:
	dM = Fn4137(m)
	a = m.M
	if dM != 0 {
		a9 = dM
		goto cw
	}
	co = 0
	goto I
cs:
	dQ = 0
	j = dQ
	f = b
	g = c
	k = dQ
	h = aa
	goto a
cl:
	dS = 0
	aJ = dS
	aK = dS
cx:
	bG = bF + aJ
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	switch cp + -32 {
	case 0:
		goto cy
	default:
	case 3:
		goto cz
	case 10:
		goto cA
	case 11:
		ba = cp
		bb = 2
		goto s
	case 13:
		goto cB
	case 16:
		goto cC
	}
	ei = -1
	ej = aJ ^ ei + ap
	ek = bG + 1
	cs = base.I32_extend8_s(cp)
	if 0 <= cs {
		aL = ej
		bc = ek
		aM = cs
		ct = aK
		goto G
	}
	ag = ej
	ah = ek
	ai = cs
	p = aK
	q = ei
	I = -1
	J = G
	goto q
cD:
	aL = -1
	bc = bF + ap
	aM = ba
	ct = el
	goto G
s:
	el = aK | bb
	em = aJ + 1
	if ap != em {
		aJ = em
		aK = el
		goto cx
	}
	goto cD
cA:
	if -2 < o {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = s + (l0 ^ -1)
	hE = *(*int32)(unsafe.Add(a, _consts[2]))
	hF = Fn4103(m, hE, 16938247, b+416)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
cC:
	ba = 48
	bb = 16
	goto s
cz:
	ba = 35
	bb = 8
	goto s
cy:
	ba = 32
	bb = 4
	goto s
cB:
	ba = 45
	bb = 1
	goto s
cE:
	if o <= G {
		goto cF
	}
	if -1 < o {
		goto cG
	}
cF:
	if o == -1 {
		goto cH
	}
	dT = o
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = dT
	hG = *(*int32)(unsafe.Add(a, _consts[6]))
	hH = Fn4103(m, hG, 17033452, b+576)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
cG:
	dU = 4
	hI = *(*int32)(unsafe.Add(a, uint32(d+dU)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+87))))
	if hJ&dU != 0 {
		goto cJ
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	y = 0
aj:
	if y == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	dV = 1
	bH = G + dV
	hO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO+87))))
	if hP&dV != 0 {
		goto cK
	}
	if e == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = y
	hQ = *(*int32)(unsafe.Add(a, _consts[6]))
	hR = Fn4103(m, hQ, 16972988, b+464)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
cH:
	dT = 1
	goto cI
cJ:
	if G < 0 {
		goto cM
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if G < hK {
		goto cN
	}
cM:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, hM, 16929500)
	a = m.M
	y = hL
	goto aj
cN:
	hN = *(*int32)(unsafe.Add(a, uint32(d+G<<2+16)))
	y = hN
	goto aj
cK:
	if y != 0 {
		goto cO
	}
	Fn4147(m, 16960771, 714)
	a = m.M
ak:
	d5 = -1
cP:
	aq = d5
al:
	if aq != -1 {
		goto cQ
	}
	d6 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*int32)(unsafe.Add(a, uint32(h1+88)))
	if d7 == d6 {
		d8 = d6
		goto cR
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	d8 = h2
cR:
	if d8 == 0 {
		goto am
	}
	d9 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[9]))
	h4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = *(*int32)(unsafe.Add(a, uint32(h4+88)))
	if ea == d9 {
		eb = d9
		goto cS
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	eb = h5
cS:
	h6 = Fn4118(m, eb, h3)
	a = m.M
	if h6 == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	if e == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 17063712
	h7 = *(*int32)(unsafe.Add(a, _consts[9]))
	h8 = Fn4103(m, h7, 16856896, b+512)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
cL:
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[6]))
	if !(G < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+436)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+432)) = bH
		hS = Fn4103(m, dX, 16972944, b+432)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = dW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = y
	hT = Fn4103(m, dX, 16972904, b+448)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = dW
	goto a
an:
	if ap+-1 == aJ {
		goto e
	}
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bG+1))))
	ae = ap - aJ + -2
	ar = bG + 2
	cv = ig
	bd = eg
	be = eh
	H = bH
	goto ad
am:
	eg = aK | 1
	eh = 0 - aq
	goto an
cQ:
	if -1 < aq {
		eg = aK
		eh = aq
		goto an
	}
	if aq != -2147483648 {
		goto am
	}
	if e == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 17063712
	ib = *(*int32)(unsafe.Add(a, _consts[9]))
	ic = Fn4103(m, ib, 16856896, b+560)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
cO:
	hU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+87))))
	if hV&1 == 0 {
		hW = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, hW, 16951298)
		a = m.M
		goto ak
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if !(15 < uint32(bI)) {
		hX = *(*int32)(unsafe.Add(a, uint32(y+12)))
		aq = hX * (1 - bI&3)
		goto al
	}
	dY = 3
	dZ = int32(uint32(bI) >> (uint(dY) % 32))
	d0 = bI & dY
	d1 = dZ<<2 + y
	hY = *(*int32)(unsafe.Add(a, uint32(d1+8)))
	cq = hY
	cr = d1 + 4
	d2 = dZ + -1
cV:
	if 3 < uint32(cq) {
		goto J
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	bJ = hZ | cq<<30
	d3 = d2 + -1
	if 0 < d3 {
		cq = bJ
		cr = cr + -4
		d2 = d3
		goto cV
	}
	if bJ < 0 {
		goto cW
	}
	aq = bJ * (1 - d0)
	goto al
J:
	h0 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, h0, 16803312)
	a = m.M
	goto ak
cW:
	if uint32(d0) < 2 {
		goto J
	}
	d4 = -2147483648
	if bJ == d4 {
		d5 = d4
		goto cP
	}
	goto J
cT:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(G < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+484)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+480)) = bH
		h9 = Fn4103(m, ed, 16856855, b+480)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = ec
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 17063712
	ia = Fn4103(m, ed, 16856818, b+496)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = ec
	goto a
cU:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(G < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+532)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+528)) = bH
		id = Fn4103(m, ef, 16856855, b+528)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = ee
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 17063712
	ie = Fn4103(m, ef, 16856818, b+544)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = ee
	goto a
ae:
	ae = et
	ar = eu
	cv = ev
	bd = ct
	be = ew
	H = G
	goto ad
af:
	et = ep + -1
	eu = eq
	ev = er
	ew = es
	goto ae
cj:
	eo = cu + -1
	if 0 < eo {
		cu = eo
		bK = bK + 1
		bL = bL*10 + bM + -48
		goto ch
	}
	goto e
ci:
	ep = cu
	eq = bK + 1
	er = bM
	es = bL
	goto af
cX:
	if ae < 2 {
		goto e
	}
	bR = ae + -2
	bS = cx
	bT = bQ + -48
cY:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[7]))))
	if iY&4 == 0 {
		goto cZ
	}
	iZ = base.I32_div_s(-2147483601-bU, int32(10))
	if bT <= iZ {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = s + (l0 ^ -1)
	i0 = *(*int32)(unsafe.Add(a, _consts[2]))
	i1 = Fn4103(m, i0, 16938501, b+384)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
cf:
	ex = ae + -1
	if 1 <= ae {
		goto c1
	}
	cx = ar
	bQ = 46
c2:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[7]))))
	if iX&4 != 0 {
		goto cX
	}
	cy = ex
	eP = cx
	eQ = bQ
	eR = 0
	goto cg
c1:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if bN != 42 {
		goto c3
	}
	if -2 < o {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + (l0 ^ -1)
	is = *(*int32)(unsafe.Add(a, _consts[2]))
	it = Fn4103(m, is, 16938247, b+48)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
c3:
	eN = ar + 1
	eO = 0
	if eO <= bN {
		cx = eN
		bQ = bN
		goto c2
	}
	ag = ex
	ah = eN
	ai = bN
	p = bd
	q = eO
	I = be
	J = H
	goto q
c4:
	if o <= H {
		goto c5
	}
	if -1 < o {
		goto c6
	}
c5:
	if o == -1 {
		goto c7
	}
	ey = o
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ey
	iu = *(*int32)(unsafe.Add(a, _consts[6]))
	iv = Fn4103(m, iu, 17033452, b+368)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
c6:
	ez = 4
	iw = *(*int32)(unsafe.Add(a, uint32(d+ez)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw+87))))
	if ix&ez != 0 {
		goto c9
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	af = 0
ao:
	if af == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	eA = 1
	cw = H + eA
	iC = *(*int32)(unsafe.Add(a, uint32(af+4)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+87))))
	if iD&eA != 0 {
		goto da
	}
	if e == 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	iE = *(*int32)(unsafe.Add(a, _consts[6]))
	iF = Fn4103(m, iE, 16972988, b+96)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
c7:
	ey = 1
	goto c8
c9:
	if H < 0 {
		goto dc
	}
	iy = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if H < iy {
		goto dd
	}
dc:
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, iA, 16929500)
	a = m.M
	af = iz
	goto ao
dd:
	iB = *(*int32)(unsafe.Add(a, uint32(d+H<<2+16)))
	af = iB
	goto ao
da:
	iI = m.G0
	bO = iI - 16
	m.G0 = bO
	iJ = Fn1653(m, af, bO+12)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if iK == 0 {
		bP = iJ
		goto de
	}
	iL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, iL, 16791302)
	a = m.M
	bP = -1
de:
	m.G0 = bO + 16
	if bP != -1 {
		goto ap
	}
	eD = 0
	iM = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = *(*int32)(unsafe.Add(a, uint32(iM+88)))
	if eE == eD {
		eF = eD
		goto df
	}
	iN = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	eF = iN
df:
	if eF == 0 {
		goto ap
	}
	eG = 0
	iO = *(*int32)(unsafe.Add(a, _consts[9]))
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*int32)(unsafe.Add(a, uint32(iP+88)))
	if eH == eG {
		eI = eG
		goto dg
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	eI = iQ
dg:
	iR = Fn4118(m, eI, iO)
	a = m.M
	if iR == 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	if e == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 17063712
	iS = *(*int32)(unsafe.Add(a, _consts[9]))
	iT = Fn4103(m, iS, 16856727, b+352)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
db:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[6]))
	if !(H < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
		iG = Fn4103(m, eC, 16972944, b+64)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = eB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	iH = Fn4103(m, eC, 16972904, b+80)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = eB
	goto a
ap:
	if ae == 1 {
		goto e
	}
	eL = 0
	if eL < bP {
		goto di
	}
	eM = eL
dj:
	iW = int32(*(*int8)(unsafe.Add(a, uint32(ar+1))))
	ag = ae + -2
	ah = ar + 2
	ai = iW
	p = bd
	q = eM
	I = be
	J = cw
	goto q
dh:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(H < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+324)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = cw
		iU = Fn4103(m, eK, 16856682, b+320)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = eJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 17063712
	iV = Fn4103(m, eK, 16856641, b+336)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = eJ
	goto a
di:
	eM = bP
	goto dj
cZ:
	ag = bR
	ah = bS + 1
	ai = bU
	p = bd
	q = bT
	I = be
	J = H
	goto q
c0:
	if 0 < bR {
		bR = bR + -1
		bS = bS + 1
		bT = bT*10 + bU + -48
		goto cY
	}
	goto e
cd:
	if J < 0 {
		goto dk
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if J < i5 {
		goto dl
	}
dk:
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, i7, 16929500)
	a = m.M
	cz = i6
	goto ac
dl:
	i8 = *(*int32)(unsafe.Add(a, uint32(d+J<<2+16)))
	cz = i8
	goto ac
p:
	at = bf
	goto b2
b1:
	aN = Fn3103(m, as, 16936819)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eT {
		goto aq
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eU
	if eU != 0 {
		goto aq
	}
	Fn2144(m, as)
	a = m.M
aq:
	if aN == 0 {
		bf = cA
		goto p
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	cB = Fn3082(m, aN+16, jc, 0)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eV {
		bf = cB
		goto p
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eW
	if eW != 0 {
		bf = cB
		goto p
	}
	Fn2144(m, aN)
	a = m.M
	bf = cB
	goto p
b3:
	jd = *(*int32)(unsafe.Add(a, uint32(at+28)))
	eZ = jd
	goto b6
b4:
	eY = 20
	goto b5
b7:
	e0 = cC
	goto b8
b9:
	e1 = cC
	goto ca
bV:
	if bV == 20152128 {
		goto dm
	}
	e5 = 20152128
	cD = *(*int32)(unsafe.Add(a, uint32(bV+172)))
	if cD != 0 {
		goto dn
	}
	cE = bV
do:
	if cE != e5 {
		goto dp
	}
	cH = 1
ar:
	if cH == 0 {
		goto dq
	}
dm:
	fb = *(*int32)(unsafe.Add(a, uint32(l+8)))
	fc = *(*int32)(unsafe.Add(a, uint32(l+20)))
	fd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fd {
		aR = l
		ak = fb
		aS = fc
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fd + 1
	aR = l
	ak = fb
	aS = fc
	goto o
dq:
	z = Fn2628(m, l, 20277300)
	a = m.M
	if z == 0 {
		goto dr
	}
	jg = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	fe = *(*int32)(unsafe.Add(a, uint32(z+4)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(fe+85))))
	if jh&8 == jg {
		goto ds
	}
	ji = *(*int32)(unsafe.Add(a, uint32(fe+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(z+ji)))
	if ff != 0 {
		goto dt
	}
ds:
	cI = 0
	jj = Fn850(m, aO, z, cI, cI, cI)
	a = m.M
	S = jj
du:
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto as
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto as
	}
	Fn2144(m, z)
	a = m.M
as:
	if S == 0 {
		goto c
	}
	jr = *(*int32)(unsafe.Add(a, uint32(S+4)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(jr+87))))
	if js&8 != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = S
	jt = *(*int32)(unsafe.Add(a, _consts[6]))
	ju = Fn4103(m, jt, 16973809, b+240)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto c
	}
	Fn2144(m, S)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
K:
	cH = cG
	goto ar
dn:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if e8 < 1 {
		cG = e7
		goto K
	}
	cF = cD + 16
	e9 = e8
dw:
	jf = *(*int32)(unsafe.Add(a, uint32(cF)))
	if jf == e5 {
		goto dx
	}
	fa = e9 + -1
	if fa == 0 {
		cG = e7
		goto K
	}
	cF = cF + 4
	e9 = fa
	goto dw
dy:
	cG = 0
	goto K
dp:
	e6 = *(*int32)(unsafe.Add(a, uint32(cE+128)))
	if e6 != 0 {
		cE = e6
		goto do
	}
	goto dy
dx:
	cH = 1
	goto ar
dv:
	jP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	aR = S
	ak = jP
	aS = S + 16
	goto o
dr:
	fo = 0
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = *(*int32)(unsafe.Add(a, uint32(jv+88)))
	if fp == fo {
		fq = fo
		goto dz
	}
	jw = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	fq = jw
dz:
	if fq != 0 {
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l+4)))
	fr = *(*int32)(unsafe.Add(a, uint32(jx+80)))
	if fr != 0 {
		goto dA
	}
	fs = 0
dB:
	if fs == 0 {
		goto dC
	}
	ft = 0
	jz = m.G0
	aj = jz - 48
	m.G0 = aj
	jA = Fn516(m, l, aj+4, 284)
	a = m.M
	if jA < ft {
		aQ = ft
		goto at
	}
	cL = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	T = Fn743(m, jB, cL)
	a = m.M
	if T == cL {
		goto au
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T+256)))
	if cM == 0 {
		cN = T
		goto av
	}
	jC = *(*int32)(unsafe.Add(a, uint32(T+264)))
	if jC == 0 {
		goto dD
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cM+20)))
	cN = jD
av:
	jE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jF = Fn2004(m, cN, aj+4, jE, 67)
	a = m.M
	if -1 < jF {
		goto dE
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T+256)))
	if bX == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fv
	if fv != 0 {
		goto L
	}
	Fn2144(m, bX)
	a = m.M
L:
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	jG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[5])))
	if jG != 0 {
		goto dF
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(T))) = jH
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[5]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[4]))) = T
au:
	Fn515(m, aj+4)
	a = m.M
	aQ = cL
at:
	m.G0 = aj + 48
	if aQ == 0 {
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	aR = aQ
	ak = jK
	aS = aQ + 16
	goto o
dt:
	bg = 0
	aP = m.T0[ff].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, bg, bg, bg)
	a = m.M
	jk = m.G0
	R = jk - 64
	m.G0 = R
	bW = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if aP != 0 {
		goto dG
	}
	if bW == 0 {
		goto dH
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if jl != 0 {
		au = 0
		goto h
	}
dH:
	cJ = 0
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == cJ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = z
	jm = Fn4108(m, aO, fg, 16878702, R+16)
	a = m.M
	au = cJ
h:
	m.G0 = R + 64
	S = au
	goto du
dG:
	if bW == 0 {
		au = aP
		goto h
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if jo == 0 {
		au = aP
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fh {
		goto aw
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fi
	if fi != 0 {
		goto aw
	}
	Fn2144(m, aP)
	a = m.M
aw:
	cK = 0
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == cK {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = z
	jp = Fn4133(m, aO, fj, 16797469, R+48)
	a = m.M
	au = cK
	goto h
dI:
	*(*int32)(unsafe.Add(a, uint32(R))) = bg
	jn = Fn4108(m, aO, fg, 16878656, R)
	a = m.M
	au = cJ
	goto h
dJ:
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = bg
	jq = Fn4133(m, aO, fj, 16797426, R+32)
	a = m.M
	au = cK
	goto h
dC:
	if e == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	jL = *(*int32)(unsafe.Add(a, _consts[6]))
	jM = Fn4103(m, jL, 16976826, b+224)
	a = m.M
	goto c
dA:
	jy = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = base.B2i32(jy != 0)
	goto dB
dD:
	cN = cM + 16
	goto av
dF:
	Fn2365(m, T)
	a = m.M
	goto au
dE:
	Fn515(m, aj+4)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(T+260)))
	jJ = Fn744(m, T, jI)
	a = m.M
	aQ = jJ
	goto at
dK:
	fw = *(*int32)(unsafe.Add(a, _consts[6]))
	if !(J < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
		jN = Fn4103(m, fw, 16976724, b+192)
		a = m.M
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	jO = Fn4103(m, fw, 16976626, b+208)
	a = m.M
	goto c
bW:
	fx = ak
	goto bX
bY:
	fy = ak
	goto bZ
n:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(fC+87))))
	if jU&1 == 0 {
		goto dL
	}
	jV = Fn2974(m, l, p&8, q, n)
	a = m.M
	U = jV
	goto u
bQ:
	fF = 0
	jS = Fn1683(m, l, fD, p&8, fF, fF, c, aT+12)
	a = m.M
	fG = jS
	goto bR
bS:
	cO = fH
	goto bT
dL:
	cP = 0
	if l == cP {
		av = cP
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(cQ+48)))
	if bZ == 0 {
		av = cP
		goto i
	}
	b0 = 1
	jW = *(*int32)(unsafe.Add(a, uint32(bZ+132)))
	if jW != 0 {
		av = b0
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bZ+64)))
	if jX != 0 {
		av = b0
		goto i
	}
	if cQ == 20158236 {
		av = b0
		goto i
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bZ+72)))
	if jY != 0 {
		av = b0
		goto i
	}
	jZ = Fn2627(m, cQ, 20158236)
	a = m.M
	av = base.B2i32(jZ != 0)
i:
	if av == 0 {
		goto ax
	}
	switch n + -111 {
	case 0, 9:
		goto dM
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ay
	default:
	}
	if n != 88 {
		goto ay
	}
dM:
	j0 = Fn507(m, l)
	a = m.M
	aU = j0
dN:
	if aU == 0 {
		goto dO
	}
	cR = Fn2974(m, aU, p&8, q, n)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fI {
		U = cR
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fJ
	if fJ != 0 {
		U = cR
		goto u
	}
	Fn2144(m, aU)
	a = m.M
	U = cR
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
ax:
	if e == 0 {
		goto dP
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[6]))
	fN = 16870471
	switch n + -111 {
	case 0, 9:
		cS = fN
		goto az
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto dQ
	default:
	}
	if n == 88 {
		cS = fN
		goto az
	}
dQ:
	cS = 16872242
az:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	j7 = Fn4103(m, j6, 16973940, b+288)
	a = m.M
	goto v
ay:
	j1 = Fn561(m, l)
	a = m.M
	aU = j1
	goto dN
dO:
	fK = 0
	j2 = *(*int32)(unsafe.Add(a, _consts[6]))
	j3 = *(*int32)(unsafe.Add(a, _consts[0]))
	fL = *(*int32)(unsafe.Add(a, uint32(j3+88)))
	if fL == fK {
		fM = fK
		goto dR
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(fL+4)))
	fM = j4
dR:
	j5 = Fn4118(m, fM, j2)
	a = m.M
	if j5 == 0 {
		goto v
	}
	goto ax
dP:
	fO = *(*int32)(unsafe.Add(a, _consts[6]))
	if J < -1 {
		goto dS
	}
	fP = 16870471
	switch n + -111 {
	case 0, 9:
		cT = fP
		goto aA
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto dT
	default:
	}
	if n == 88 {
		cT = fP
		goto aA
	}
dT:
	cT = 16872242
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = t
	j8 = Fn4103(m, fO, 16973894, b+256)
	a = m.M
	goto v
dS:
	fQ = 16870471
	switch n + -111 {
	case 0, 9:
		cU = fQ
		goto aB
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto dU
	default:
	}
	if n == 88 {
		cU = fQ
		goto aB
	}
dU:
	cU = 16872242
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	j9 = Fn4103(m, fO, 16973852, b+272)
	a = m.M
	goto v
F:
	fS = 0
	ka = Fn751(m, l, t, e, p, q, n, b+604, fS, D)
	a = m.M
	if ka == fS {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+604))
	cV = fT
	aV = fT + 16
	goto E
bM:
	if n == 39 {
		fW = l0 ^ -1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = s + fW
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = K + fW
		kf = *(*int32)(unsafe.Add(a, _consts[2]))
		kg = Fn4103(m, kf, 16938906, b+128)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	fX = l0 ^ -1
	fY = K + fX
	fZ = s + fX
	f0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if !(94 < uint32(n+-32)) {
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = fY
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fZ
		kh = Fn4103(m, f0, 16938804, b+144)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fZ
	ki = Fn4103(m, f0, 16938313, b+160)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
bF:
	f8 = 1
	goto bG
bB:
	km = *(*int32)(unsafe.Add(a, uint32(U+28)))
	cV = U
	aV = km
	goto E
bC:
	ga = 20
	goto bD
bx:
	b1 = 48
	goto by
bz:
	A = cW + -1
	ab = gc
	aw = cX
	L = aV + 1
	bh = b1
	goto m
bA:
	A = cW
	ab = p << 3 & 32
	aw = cX
	L = aV
	bh = b1
	goto m
V:
	if ab == 0 {
		al = bk
		bl = b2
		goto dV
	}
	if aw != 0 {
		gp = bk
		goto dW
	}
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(ab)
	gp = bk + 1
dW:
	al = gp
	bl = b2 - kn
dV:
	gq = p & 8
	if gq == 0 {
		N = A
		az = al
		aA = bl
		V = L
		goto M
	}
	switch n + -111 {
	case 0, 9:
		goto dX
	case 1, 2, 3, 4, 5, 6, 7, 8:
		N = A
		az = al
		aA = bl
		V = L
		goto M
	default:
	}
	if n != 88 {
		N = A
		az = al
		aA = bl
		V = L
		goto M
	}
dX:
	if aw != 0 {
		gt = al
		gu = L
		goto dY
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(kz)
	gr = 1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(L+gr))))
	*(*uint8)(unsafe.Add(a, uint32(al+gr))) = uint8(kA)
	gs = 2
	gt = al + gs
	gu = L + gs
dY:
	gv = bl + -2
	gw = 0
	if gw < gv {
		goto dZ
	}
	gx = gw
d0:
	N = A + -2
	az = gt
	aA = gx
	V = gu
M:
	if aA <= N {
		aW = az
		bm = aA
		goto aC
	}
	if p&1 != 0 {
		aW = az
		bm = aA
		goto aC
	}
	c5 = aA - N
	if c5 == 0 {
		goto d1
	}
	base.MemoryFill(m, az, bh, c5)
d1:
	aW = az + c5
	bm = N
aC:
	if aw == 0 {
		aC = aW
		bn = V
		goto w
	}
	if ab == 0 {
		aB = aW
		goto d2
	}
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ab)
	aB = aW + 1
d2:
	if gq == 0 {
		aC = aB
		bn = V
		goto w
	}
	switch n + -111 {
	case 0, 9:
		goto d3
	case 1, 2, 3, 4, 5, 6, 7, 8:
		aC = aB
		bn = V
		goto w
	default:
	}
	if n != 88 {
		aC = aB
		bn = V
		goto w
	}
d3:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(kB)
	gy = 1
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(V+gy))))
	*(*uint8)(unsafe.Add(a, uint32(aB+gy))) = uint8(kC)
	gz = 2
	aC = aB + gz
	bn = V + gz
w:
	if N == 0 {
		goto d4
	}
	base.MemoryCopy(m, aC, bn, N)
d4:
	gA = aC + N
	if N < bm {
		goto d5
	}
	bo = gA
d6:
	if O == 0 {
		goto aD
	}
	if o <= t {
		goto aD
	}
	kD = 0
	kE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, kE, 16901136)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if b6 == kD {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gC {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gD
	if gD != 0 {
		j = d
		f = b
		g = c
		k = i
		h = e
		goto a
	}
	Fn2144(m, b6)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
bj:
	b2 = I
	goto bk
bl:
	cZ = cY + 16
	goto W
X:
	ay = 0
	goto g
bm:
	ge = c0 + bi
	if -1 < ge {
		ax = ge
		goto bo
	}
	kr = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, kr, 16907595)
	a = m.M
	ay = -1
	goto g
bn:
	kq = Fn4137(m)
	a = m.M
	ay = -1
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = ax
	goto X
br:
	gi = 0
	goto bs
bt:
	if gj == 0 {
		goto d7
	}
	c1 = Fn640(m, 0, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3))) = c1
	if c1 != 0 {
		goto d8
	}
	ay = -1
	goto g
bu:
	kv = Fn779(m, b3, bj)
	a = m.M
	if kv == 0 {
		goto t
	}
	ay = -1
	goto g
aE:
	base.MemoryCopy(m, gk, c, int32(256))
	goto t
d7:
	c2 = Fn740(m, 0, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3))) = c2
	if c2 != 0 {
		goto d9
	}
	ay = -1
	goto g
d8:
	kw = *(*int32)(unsafe.Add(a, uint32(c1+20)))
	gk = kw
	goto aE
d9:
	gk = c2 + 16
	goto aE
bw:
	c4 = c3 + 16
	goto Y
dZ:
	gx = gv
	goto d0
d5:
	gB = bm - N
	if gB == 0 {
		goto ea
	}
	base.MemoryFill(m, gA, int32(32), gB)
ea:
	bo = aC + bm
	goto d6
aD:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if b7 == 0 {
		ac = Q
		B = d
		am = K
		C = bo
		W = o
		X = t
		Y = i
		u = e
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gE {
		ac = Q
		B = d
		am = K
		C = bo
		W = o
		X = t
		Y = i
		u = e
		goto d
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gF
	if gF != 0 {
		ac = Q
		B = d
		am = K
		C = bo
		W = o
		X = t
		Y = i
		u = e
		goto d
	}
	Fn2144(m, b7)
	a = m.M
	ac = Q
	B = d
	am = K
	C = bo
	W = o
	X = t
	Y = i
	u = e
	goto d
bc:
	gS = b8
	goto bd
be:
	gT = 1
	goto bf
ba:
	Fn2365(m, g)
	a = m.M
	goto bb
a0:
	c7 = c6 + 16
	goto S
}
func Fn3594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, it, b, iu, iv, bv, iw, P, c2, c3, ix, d, iy, ax, iz, iA int32
	var iB, iC, iD, c4, iE, c5, iF, iG, c6, iH, iI, ap, iJ, iK, iL, iM int32
	var iN, ay, iO, iP, iQ, i, c7, iR, c8, iS, c9, az, da, db, iT, iU int32
	var bw, iV, Q, dc, dd, iW, e, iX, aA, iY, iZ, i0, i1, i2, de, i3 int32
	var df, i4, i5, dg, i6, i7, aq, i8, aB, i9, ja, jb, jc, dh, di, jd int32
	var bx, aC, dj, dk, je, jf, jg, jh, dl, by, dm, dn, ji, bz, bA, jj int32
	var aD, jk, jl, jm, jn, do, dp, jo, bB, aE, dq, dr, jp, jq, jr, js int32
	var ds, bC, dt, du, jt, bD, bE, ju, aF, jv, jw, jx, jy, dv, dw, jz int32
	var bF, aG, dx, dy, jA, jB, dz, dA, jC, jD, jE, jF, dB, bG, dC, dD int32
	var jG, bH, jH, jI, aH, dE, dF, dG, jJ, jK, jL, jM, jN, t, aI, dH int32
	var jO, jP, dI, jQ, jR, jS, jT, dJ, bI, dK, dL, jU, bJ, u, jV, dM int32
	var dN, dO, dP, aJ, dQ, dR, jW, jX, jY, jZ, j0, v, aK, dS, j1, j2 int32
	var dT, j3, j4, dU, dV, dW, aL, aM, j5, j6, dX, x, dY, dZ, d0, d1 int32
	var bK, d2, j7, d3, j8, aN, bL, d4, j9, ka, d5, d6, d7, kb, y, kc int32
	var bM, kd, bN, R, ke, S, bO, d8, aO, d9, kf, T, ea, eb, bP, ec int32
	var ed, kg, bQ, kh, ee, ef, bR, ki, kj, kk, eg, aP, eh, ei, kl, km int32
	var kn, ej, ar, ek, el, em, ko, kp, k, en, bS, bT, eo, ep, eq, er int32
	var es, kq, kr, et, l, ks, kt, eu, as, ku, kv, ev, ew, ex, aQ, aR int32
	var kw, kx, ey, z, ez, eA, eB, eC, bU, eD, ky, eE, kz, aS, bV, eF int32
	var kA, kB, eG, eH, eI, kC, A, kD, bW, kE, bX, U, kF, V, bY, eJ int32
	var aT, eK, kG, W, eL, eM, bZ, eN, eO, kH, b0, kI, eP, eQ, b1, kJ int32
	var kK, kL, eR, aU, eS, eT, kM, kN, eU, eV, eW, aV, aW, kO, kP, eX int32
	var B, eY, eZ, e0, e1, b2, e2, kQ, e3, kR, aX, b3, e4, kS, kT, e5 int32
	var e6, e7, kU, C, kV, b4, kW, b5, X, kX, Y, b6, e8, aY, e9, kY int32
	var Z, fa, fb, b7, fc, fd, kZ, b8, k0, fe, ff, b9, k1, k2, k3, fg int32
	var aZ, fh, fi, k4, k5, aa, fj, fk, fl, ca, fm, fn, k6, cb, D, cc int32
	var k7, k8, k9, fo, la, fp, a0, a1, fq, fr, lb, lc, ld, le, fs, at int32
	var ft, fu, fv, lf, lg, n, fw, cd, ce, fx, fy, fz, fA, fB, lh, li int32
	var fC, g, fD, lj, lk, fE, w, ll, lm, ln, lo, fF, cf, fG, fH, lp int32
	var cg, lq, lr, a2, fI, fJ, ls, lt, fK, fL, fM, a3, a4, lu, lv, fN int32
	var E, fO, fP, fQ, fR, ch, fS, lw, fT, lx, a5, ci, fU, ly, lz, fV int32
	var fW, fX, lA, F, lB, cj, lC, ck, ab, lD, ac, cl, fY, a6, fZ, lE int32
	var ad, f0, f1, cm, f2, f3, lF, cn, lG, f4, f5, co, lH, lI, lJ, f6 int32
	var a7, f7, f8, lK, lL, f9, ga, gb, a8, a9, lM, lN, gc, G, gd, ge int32
	var gf, gg, cp, gh, lO, gi, lP, ba, cq, gj, lQ, lR, gk, gl, gm, lS int32
	var H, lT, cr, lU, cs, ae, lV, af, bb, gn, lW, lX, f, gp, gq, ct int32
	var gr, gs, lY, cu, cv, lZ, l4, l5, gt, l6, gu, bc, gv, gw, l7, l8 int32
	var l9, ma, gx, bd, gy, gz, mb, mc, gA, gB, gC, be, bf, md, me, gD int32
	var I, gE, gF, gG, gH, cw, gI, mf, gJ, mg, bg, cx, gK, mh, mi, gL int32
	var gM, gN, mj, J, mk, cy, ml, cz, ag, mm, ah, cA, gO, bh, gP, mn int32
	var ai, gQ, gR, cB, gS, gT, mo, cC, mp, gU, gV, cD, mq, mr, ms, gW int32
	var bi, gX, gY, gZ, mt, mu, mv, mw, mx, h, bj, g0, my, mz, g1, mA int32
	var mB, aj, g2, g3, g4, cE, g5, g6, mC, cF, K, cG, mD, mE, mF, g7 int32
	var mG, g8, bk, bl, g9, ha, mH, mI, mJ, mK, hb, au, hc, hd, he, mL int32
	var mM, o, hf, cH, cI, hg, hh, hi, hj, hk, mN, mO, hl, p, mP, mQ int32
	var hm, hn, mR, mS, ak, ho, hp, hq, cJ, hr, hs, mT, cK, mU, mV, bm int32
	var ht, hu, mW, mX, al, hv, hw, hx, cL, hy, hz, mY, cM, L, cN, mZ int32
	var m0, m1, hA, m2, hB, bn, bo, hC, hD, m3, m4, m5, m6, m7, hE, av int32
	var hF, hG, hH, m8, m9, q, hI, cO, cP, hJ, hK, hL, hM, hN, na, nb int32
	var hO, j, nc, nd, hP, ne, nf, hQ, hR, hS, bp, bq, ng, nh, hT, N int32
	var hU, hV, hW, hX, cQ, hY, ni, hZ, nj, br, cR, h0, nk, nl, h1, h2 int32
	var h3, nm, O, nn, cS, no, cT, am, np, an, cU, h4, bs, h5, nq, ao int32
	var h6, h7, cV, h8, h9, nr, cW, ns, ia, ib, cX, nt, nu, nv, ic, bt int32
	var id, ie, nw, nx, ny, ig, aw, ih, ii, ij, nz, nA, r, ik, cY, cZ int32
	var il, im, in, io, ip, nB, nC, iq, s, nD, nE, bu, ir, c0, is, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iD, iH, iM, i2, i6, jc, jn, jy, kb, kc, kd, ke, kC, kD, kE, kF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kU, kV, kW, kX, lA, lB, lC, lD, lS, lT, lU, lV, mj, mk, ml, mm
	_, _, _, _, _ = nm, nn, no, np, nE
	c1 = 0
	it = m.G0
	b = it - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	if l1 != 20198636 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = c1
b:
	m.G0 = b + 160
	return c
aA:
	iu = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	iv = Fn2158(m, l1, iu, b+156)
	a = m.M
	if !(0 <= iv) {
		c = -1
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == 0 {
		iw = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, iw, 16877181)
		a = m.M
		c = -1
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = *(*int32)(unsafe.Add(a, uint32(P+788)))
	if uint32(c2) <= uint32(b) {
		ap = bv
		goto K
	}
	if uint32(b) < uint32(c2+-16384) {
		ap = bv
		goto K
	}
	c3 = 16932060
	ix = m.G0
	d = ix - 112
	m.G0 = d
	iy = *(*int32)(unsafe.Add(a, uint32(P+792)))
	if uint32(d) < uint32(iy) {
		goto aB
	}
	ax = P + 44
	iz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if iz != 0 {
		c5 = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	iA = *(*int32)(unsafe.Add(a, uint32(P+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c3
	iB = base.I32_div_s(iA-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iB
	iC = *(*int32)(unsafe.Add(a, _consts[12]))
	iD = Fn4108(m, P, iC, 16857192, d+16)
	a = m.M
	c4 = -1
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE + c4
	c5 = c4
aC:
	m.G0 = d + 112
	if c5 != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ap = iI
K:
	iJ = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ+87))))
	if iK&1 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	iL = *(*int32)(unsafe.Add(a, _consts[2]))
	iM = Fn4103(m, iL, 16983642, b)
	a = m.M
a:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bu != 0 {
		goto aE
	}
	c = -1
	goto b
aB:
	iF = *(*int32)(unsafe.Add(a, uint32(P+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c3
	iG = base.I32_div_s(iF-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = iG
	c6 = d + 32
	iH = Fn12657(m, c6, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	iN = m.G0
	ay = iN - 16
	m.G0 = ay
	iO = Fn1653(m, ap, ay+12)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if iP == 0 {
		i = iO
		goto aF
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, iQ, 16791302)
	a = m.M
	i = -1
aF:
	m.G0 = ay + 16
	if i != -1 {
		goto aG
	}
	c7 = 0
	iR = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*int32)(unsafe.Add(a, uint32(iR+88)))
	if c8 == c7 {
		c9 = c7
		goto aH
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	c9 = iS
aH:
	if c9 != 0 {
		goto a
	}
aG:
	az = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if az == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < da {
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = db
	if db != 0 {
		goto m
	}
	Fn2144(m, az)
	a = m.M
m:
	iT = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	iU = Fn2158(m, l1, iT, b+156)
	a = m.M
	if !(0 <= iU) {
		c = -1
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bw == 0 {
		iV = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, iV, 16877083)
		a = m.M
		c = -1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*int32)(unsafe.Add(a, uint32(Q+788)))
	if uint32(dc) <= uint32(b) {
		aq = bw
		goto L
	}
	if uint32(b) < uint32(dc+-16384) {
		aq = bw
		goto L
	}
	dd = 16932060
	iW = m.G0
	e = iW - 112
	m.G0 = e
	iX = *(*int32)(unsafe.Add(a, uint32(Q+792)))
	if uint32(e) < uint32(iX) {
		goto aI
	}
	aA = Q + 44
	iY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if iY != 0 {
		df = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	iZ = *(*int32)(unsafe.Add(a, uint32(Q+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dd
	i0 = base.I32_div_s(iZ-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i0
	i1 = *(*int32)(unsafe.Add(a, _consts[12]))
	i2 = Fn4108(m, Q, i1, 16857192, e+16)
	a = m.M
	de = -1
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = i3 + de
	df = de
aJ:
	m.G0 = e + 112
	if df != 0 {
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aq = i7
L:
	i8 = m.G0
	aB = i8 - 16
	m.G0 = aB
	i9 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+87))))
	if ja&1 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aq
	jb = *(*int32)(unsafe.Add(a, _consts[2]))
	jc = Fn4103(m, jb, 16983642, aB)
	a = m.M
	bx = -1
M:
	m.G0 = aB + 16
	if bx != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aC == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dk
	if dk != 0 {
		goto n
	}
	Fn2144(m, aC)
	a = m.M
n:
	je = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	jf = Fn2158(m, l1, je, b+156)
	a = m.M
	if 0 <= jf {
		goto aL
	}
	c = -1
	goto b
aI:
	i4 = *(*int32)(unsafe.Add(a, uint32(Q+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dd
	i5 = base.I32_div_s(i4-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = i5
	dg = e + 32
	i6 = Fn12657(m, dg, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dh = -1
	di = Fn1655(m, aq)
	a = m.M
	if di != dh {
		goto aM
	}
	jd = Fn4117(m)
	a = m.M
	if jd != 0 {
		bx = dh
		goto M
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+152))) = di
	bx = 0
	goto M
aL:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jg == 0 {
		jh = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, jh, 16877132)
		a = m.M
		c = -1
		goto b
	}
	dl = 0
	by = m.G0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+788)))
	if uint32(dn) <= uint32(by) {
		bz = dl
		goto N
	}
	if uint32(by) < uint32(dn+-16384) {
		bz = dl
		goto N
	}
	ji = Fn3723(m, dm, 16932060)
	a = m.M
	bz = base.B2i32(ji != 0)
N:
	m.G0 = by
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jj = m.G0
	aD = jj - 16
	m.G0 = aD
	jk = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+87))))
	if jl&1 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA
	jm = *(*int32)(unsafe.Add(a, _consts[2]))
	jn = Fn4103(m, jm, 16983642, aD)
	a = m.M
	bB = -1
O:
	m.G0 = aD + 16
	if bB != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aE == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dr
	if dr != 0 {
		goto o
	}
	Fn2144(m, aE)
	a = m.M
o:
	jp = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	jq = Fn2158(m, l1, jp, b+156)
	a = m.M
	if 0 <= jq {
		goto aO
	}
	c = -1
	goto b
aN:
	do = -1
	dp = Fn1655(m, bA)
	a = m.M
	if dp != do {
		goto aP
	}
	jo = Fn4117(m)
	a = m.M
	if jo != 0 {
		bB = do
		goto O
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = dp
	bB = 0
	goto O
aO:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jr == 0 {
		js = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, js, 16877030)
		a = m.M
		c = -1
		goto b
	}
	ds = 0
	bC = m.G0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*int32)(unsafe.Add(a, uint32(dt+788)))
	if uint32(du) <= uint32(bC) {
		bD = ds
		goto P
	}
	if uint32(bC) < uint32(du+-16384) {
		bD = ds
		goto P
	}
	jt = Fn3723(m, dt, 16932060)
	a = m.M
	bD = base.B2i32(jt != 0)
P:
	m.G0 = bC
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ju = m.G0
	aF = ju - 16
	m.G0 = aF
	jv = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+87))))
	if jw&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bE
	jx = *(*int32)(unsafe.Add(a, _consts[2]))
	jy = Fn4103(m, jx, 16983642, aF)
	a = m.M
	bF = -1
Q:
	m.G0 = aF + 16
	if bF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	if dy != 0 {
		goto p
	}
	Fn2144(m, aG)
	a = m.M
p:
	jA = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = Fn586(m, jB, l1, jA)
	a = m.M
	switch dz + 1 {
	case 0:
		c = dz
		goto b
	case 1:
		goto aR
	default:
	}
	dA = -1
	jC = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jD = Fn2158(m, l1, jC, b+156)
	a = m.M
	if jD < 0 {
		c = dA
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jE != 0 {
		goto aS
	}
	jF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, jF, 16912187)
	a = m.M
	c = dA
	goto b
aQ:
	dv = -1
	dw = Fn1655(m, bE)
	a = m.M
	if dw != dv {
		goto aT
	}
	jz = Fn4117(m)
	a = m.M
	if jz != 0 {
		bF = dv
		goto Q
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = dw
	bF = 0
	goto Q
aR:
	jO = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = Fn586(m, jP, l1, jO)
	a = m.M
	switch dI + 1 {
	case 0:
		c = dI
		goto b
	case 1:
		goto aU
	default:
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jR = Fn2158(m, l1, jQ, b+156)
	a = m.M
	if 0 <= jR {
		goto aV
	}
	c = -1
	goto b
aS:
	dB = 0
	bG = m.G0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+788)))
	if uint32(dD) <= uint32(bG) {
		bH = dB
		goto R
	}
	if uint32(bG) < uint32(dD+-16384) {
		bH = dB
		goto R
	}
	jG = Fn3723(m, dC, 16932927)
	a = m.M
	bH = base.B2i32(jG != 0)
R:
	m.G0 = bG
	if bH != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jI = Fn3546(m, l0, jH, b+140, l3)
	a = m.M
	if jI != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	if dF != 0 {
		goto q
	}
	Fn2144(m, aH)
	a = m.M
q:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dG != 0 {
		goto aW
	}
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, jN, 16912146)
	a = m.M
	aI = jM
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	dH = 0
	if aI == dH {
		goto a
	}
	c = dH
	goto b
aW:
	t = Fn4698(m, l3, 36)
	a = m.M
	if t == 0 {
		aI = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int32)(unsafe.Add(a, uint32(t+32))) = jL
	*(*int32)(unsafe.Add(a, uint32(t+28))) = jK
	*(*int32)(unsafe.Add(a, uint32(t+24))) = jJ
	*(*int32)(unsafe.Add(a, uint32(t+20))) = i
	*(*int32)(unsafe.Add(a, uint32(t+4))) = dG
	aI = t
	goto S
aU:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	j2 = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = Fn586(m, j2, l1, j1)
	a = m.M
	switch dT + 1 {
	case 0:
		c = dT
		goto b
	case 1:
		goto aX
	default:
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	j4 = Fn2158(m, l1, j3, b+156)
	a = m.M
	if 0 <= j4 {
		goto aY
	}
	c = -1
	goto b
aV:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jS == 0 {
		jT = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, jT, 16877722)
		a = m.M
		c = -1
		goto b
	}
	dJ = 0
	bI = m.G0
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+788)))
	if uint32(dL) <= uint32(bI) {
		bJ = dJ
		goto T
	}
	if uint32(bI) < uint32(dL+-16384) {
		bJ = dJ
		goto T
	}
	jU = Fn3723(m, dK, 16932093)
	a = m.M
	bJ = base.B2i32(jU != 0)
T:
	m.G0 = bI
	if bJ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jV = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	dM = Fn1567(m, jV, u)
	a = m.M
	if dM < 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		goto r
	}
	Fn2144(m, u)
	a = m.M
r:
	if dM < 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dP + 1
aZ:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto s
	}
	Fn2144(m, aJ)
	a = m.M
s:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if u != 0 {
		goto a0
	}
	jZ = 0
	j0 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, j0, 16877677)
	a = m.M
	aK = jZ
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	dS = 0
	if aK == dS {
		goto a
	}
	c = dS
	goto b
a0:
	v = Fn4698(m, l3, 36)
	a = m.M
	if v == 0 {
		aK = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(v+32))) = jY
	*(*int32)(unsafe.Add(a, uint32(v+28))) = jX
	*(*int32)(unsafe.Add(a, uint32(v+24))) = jW
	*(*int32)(unsafe.Add(a, uint32(v+20))) = i
	*(*int32)(unsafe.Add(a, uint32(v+4))) = u
	aK = v
	goto U
aX:
	ks = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	kt = *(*int32)(unsafe.Add(a, _consts[0]))
	eu = Fn586(m, kt, l1, ks)
	a = m.M
	switch eu + 1 {
	case 0:
		c = eu
		goto b
	case 1:
		goto a1
	default:
	}
	as = -1
	ku = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	kv = Fn2158(m, l1, ku, b+156)
	a = m.M
	if kv < 0 {
		c = as
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ev != 0 {
		bV = ev
		goto a2
	}
	ew = 0
	ex = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13])))
	if aR == ex {
		goto a3
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13]))) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14]))) = kx + -1
	Fn2197(m, aR)
	a = m.M
	z = aR
a4:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = 0
	ez = *(*int32)(unsafe.Add(a, _consts[3]))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+3836)))
	eB = eA + 4
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bU = z + -8
	*(*int32)(unsafe.Add(a, uint32(eC))) = bU
	eD = z + -4
	ky = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC | ky&3
	*(*int32)(unsafe.Add(a, uint32(z+16))) = ew
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ew
	eE = ez + 3824
	kz = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = kz + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eA
	*(*int32)(unsafe.Add(a, uint32(eB))) = bU
	aS = z
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	if aS == 0 {
		c = as
		goto b
	}
	bV = aS
a2:
	eF = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(eF+87))))
	if kA&2 != 0 {
		goto a6
	}
	kB = *(*int32)(unsafe.Add(a, _consts[6]))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+12)))
	eH = Fn12692(m, eG, 46)
	a = m.M
	if eH != 0 {
		goto a7
	}
	eI = eG
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	kC = Fn4103(m, kB, 16852261, b+32)
	a = m.M
	goto a
aY:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dU != 0 {
		bL = dU
		goto a9
	}
	dV = 0
	dW = 0
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	if aM == dW {
		goto ba
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13]))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14]))) = j6 + -1
	Fn2197(m, aM)
	a = m.M
	x = aM
bb:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[3]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+3836)))
	d0 = dZ + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bK = x + -8
	*(*int32)(unsafe.Add(a, uint32(d1))) = bK
	d2 = x + -4
	j7 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 | j7&3
	*(*int32)(unsafe.Add(a, uint32(x+16))) = dV
	*(*int32)(unsafe.Add(a, uint32(x+8))) = dV
	d3 = dY + 3824
	j8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = j8 + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = dZ
	*(*int32)(unsafe.Add(a, uint32(d0))) = bK
	aN = x
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	if aN == 0 {
		c = -1
		goto b
	}
	bL = aN
a9:
	d4 = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+87))))
	if j9&2 != 0 {
		goto bd
	}
	ka = *(*int32)(unsafe.Add(a, _consts[6]))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+12)))
	d6 = Fn12692(m, d5, 46)
	a = m.M
	if d6 != 0 {
		goto be
	}
	d7 = d5
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	kb = Fn4103(m, ka, 16853406, b+16)
	a = m.M
	goto a
bg:
	aN = dW
	goto bc
ba:
	dX = Fn4220(m, 20187664)
	a = m.M
	if dX == 0 {
		goto bg
	}
	x = dX
	goto bb
bd:
	y = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	if uint32(y) < 1073741825 {
		goto bh
	}
	kc = Fn4137(m)
	a = m.M
	S = 0
t:
	if S == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y < 1 {
		goto bi
	}
	d8 = bO
	aO = 0
	d9 = y
bj:
	kf = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	T = *(*int32)(unsafe.Add(a, uint32(kf+aO)))
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ea + 1
bk:
	eb = 0
	bP = m.G0
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+788)))
	if uint32(ed) <= uint32(bP) {
		bQ = eb
		goto V
	}
	if uint32(bP) < uint32(ed+-16384) {
		bQ = eb
		goto V
	}
	kg = Fn3723(m, ec, 16933406)
	a = m.M
	bQ = base.B2i32(kg != 0)
V:
	m.G0 = bP
	if bQ != 0 {
		goto a
	}
	kh = Fn3594(m, l0, T, b+140, l3)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto W
	}
	Fn2144(m, T)
	a = m.M
W:
	if kh != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ki = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	if y == ki {
		goto bl
	}
	kj = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, kj, 16883825)
	a = m.M
	goto a
be:
	d7 = d6 + 1
	goto bf
bh:
	if y != 0 {
		goto bm
	}
	bM = 0
bn:
	if !(uint32(bM) < 4294967284) {
		kd = Fn4137(m)
		a = m.M
		S = 0
		goto t
	}
	bN = bM + 12
	R = Fn4698(m, l3, bN)
	a = m.M
	if R != 0 {
		goto bo
	}
	ke = Fn4137(m)
	a = m.M
	S = 0
	goto t
bm:
	bM = y<<2 + -4
	goto bn
bo:
	if bN == 0 {
		goto bp
	}
	base.MemoryFill(m, R, int32(0), bN)
bp:
	*(*int32)(unsafe.Add(a, uint32(R+4))) = R + 8
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	S = R
	goto t
c:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	km = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ej = 4
	ar = *(*int32)(unsafe.Add(a, uint32(l3+ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ar+ej)))
	el = 40
	em = ek + el
	ko = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(ko) < uint32(em) {
		goto bq
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	eo = ar
	ep = ek
	eq = em
	er = kp
br:
	*(*int32)(unsafe.Add(a, uint32(eo+4))) = eq
	es = er + ep
	if es != 0 {
		goto bs
	}
bt:
	kq = Fn4137(m)
	a = m.M
	l = kq
bu:
	if l == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = S
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	*(*int32)(unsafe.Add(a, uint32(l+32))) = kl
	*(*int32)(unsafe.Add(a, uint32(l+28))) = km
	*(*int32)(unsafe.Add(a, uint32(l+24))) = kn
	*(*int32)(unsafe.Add(a, uint32(l+20))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	c = 0
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto c
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto c
	}
	Fn2144(m, aP)
	a = m.M
	goto c
bi:
	if bO == 0 {
		goto c
	}
	aP = bO
	goto X
bl:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(S+8+aO))) = kk
	eg = d9 + -1
	if eg != 0 {
		d8 = bR
		aO = aO + 4
		d9 = eg
		goto bj
	}
	aP = bR
	goto X
bv:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
bs:
	kr = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	et = *(*int32)(unsafe.Add(a, uint32(kr+8)))
	if et == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = et
bw:
	l = es
	goto bu
bq:
	k = Fn2362(m, 8208)
	a = m.M
	if k == 0 {
		goto bt
	}
	en = 8
	*(*int32)(unsafe.Add(a, uint32(k+en))) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 8192
	bS = k + 16
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS
	*(*int32)(unsafe.Add(a, uint32(ar+en))) = k
	bT = (k+23)&-8 - bS
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bT
	eo = k
	ep = bT
	eq = bT + el
	er = bS
	goto br
a1:
	lj = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	lk = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = Fn586(m, lk, l1, lj)
	a = m.M
	switch fE + 1 {
	case 0:
		c = fE
		goto b
	case 1:
		goto bx
	default:
	}
	w = -1
	ll = *(*int32)(unsafe.Add(a, uint32(l0+656)))
	lm = Fn2158(m, l1, ll, b+156)
	a = m.M
	if lm < 0 {
		c = w
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ln != 0 {
		goto by
	}
	lo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, lo, 16809618)
	a = m.M
	c = w
	goto b
bz:
	aS = ex
	goto a5
a3:
	ey = Fn4220(m, 20187664)
	a = m.M
	if ey == 0 {
		goto bz
	}
	z = ey
	goto a4
a6:
	A = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	if uint32(A) < 1073741825 {
		goto bA
	}
	kD = Fn4137(m)
	a = m.M
	V = 0
u:
	if V == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if A < 1 {
		goto bB
	}
	eJ = bY
	aT = 0
	eK = A
bC:
	kG = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	W = *(*int32)(unsafe.Add(a, uint32(kG+aT)))
	eL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eL {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eL + 1
bD:
	eM = 0
	bZ = m.G0
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+788)))
	if uint32(eO) <= uint32(bZ) {
		b0 = eM
		goto Y
	}
	if uint32(bZ) < uint32(eO+-16384) {
		b0 = eM
		goto Y
	}
	kH = Fn3723(m, eN, 16932711)
	a = m.M
	b0 = base.B2i32(kH != 0)
Y:
	m.G0 = bZ
	if b0 != 0 {
		goto a
	}
	kI = Fn3546(m, l0, W, b+136, l3)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eQ
	if eQ != 0 {
		goto Z
	}
	Fn2144(m, W)
	a = m.M
Z:
	if kI != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kJ = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if A == kJ {
		goto bE
	}
	kK = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, kK, 16882659)
	a = m.M
	goto a
a7:
	eI = eH + 1
	goto a8
bA:
	if A != 0 {
		goto bF
	}
	bW = 0
bG:
	if !(uint32(bW) < 4294967284) {
		kE = Fn4137(m)
		a = m.M
		V = 0
		goto u
	}
	bX = bW + 12
	U = Fn4698(m, l3, bX)
	a = m.M
	if U != 0 {
		goto bH
	}
	kF = Fn4137(m)
	a = m.M
	V = 0
	goto u
bF:
	bW = A<<2 + -4
	goto bG
bH:
	if bX == 0 {
		goto bI
	}
	base.MemoryFill(m, U, int32(0), bX)
bI:
	*(*int32)(unsafe.Add(a, uint32(U+4))) = U + 8
	*(*int32)(unsafe.Add(a, uint32(U))) = A
	V = U
	goto u
d:
	kM = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	kN = Fn2158(m, l1, kM, b+156)
	a = m.M
	if kN < 0 {
		c = as
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eU != 0 {
		b3 = eU
		goto bJ
	}
	eV = 0
	eW = 0
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
	if aW == eW {
		goto bK
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13]))) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14]))) = kP + -1
	Fn2197(m, aW)
	a = m.M
	B = aW
bL:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = 0
	eY = *(*int32)(unsafe.Add(a, _consts[3]))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+3836)))
	e0 = eZ + 4
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	b2 = B + -8
	*(*int32)(unsafe.Add(a, uint32(e1))) = b2
	e2 = B + -4
	kQ = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 | kQ&3
	*(*int32)(unsafe.Add(a, uint32(B+16))) = eV
	*(*int32)(unsafe.Add(a, uint32(B+8))) = eV
	e3 = eY + 3824
	kR = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = kR + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eZ
	*(*int32)(unsafe.Add(a, uint32(e0))) = b2
	aX = B
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	if aX == 0 {
		c = as
		goto b
	}
	b3 = aX
bJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(e4+87))))
	if kS&2 != 0 {
		goto bN
	}
	kT = *(*int32)(unsafe.Add(a, _consts[6]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+12)))
	e6 = Fn12692(m, e5, 46)
	a = m.M
	if e6 != 0 {
		goto bO
	}
	e7 = e5
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	kU = Fn4103(m, kT, 16853347, b+48)
	a = m.M
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eS {
		goto d
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eT
	if eT != 0 {
		goto d
	}
	Fn2144(m, aU)
	a = m.M
	goto d
bB:
	if bY == 0 {
		goto d
	}
	aU = bY
	goto aa
bE:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(V+8+aT))) = kL
	eR = eK + -1
	if eR != 0 {
		eJ = b1
		aT = aT + 4
		eK = eR
		goto bC
	}
	aU = b1
	goto aa
bQ:
	aX = eW
	goto bM
bK:
	eX = Fn4220(m, 20187664)
	a = m.M
	if eX == 0 {
		goto bQ
	}
	B = eX
	goto bL
bN:
	C = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	if uint32(C) < 1073741825 {
		goto bR
	}
	kV = Fn4137(m)
	a = m.M
	Y = 0
v:
	if Y == 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C < 1 {
		goto bS
	}
	e8 = b6
	aY = 0
	e9 = C
bT:
	kY = *(*int32)(unsafe.Add(a, uint32(e8+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(kY+aY)))
	fa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fa {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa + 1
bU:
	fb = 0
	b7 = m.G0
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+788)))
	if uint32(fd) <= uint32(b7) {
		b8 = fb
		goto ab
	}
	if uint32(b7) < uint32(fd+-16384) {
		b8 = fb
		goto ab
	}
	kZ = Fn3723(m, fc, 16932711)
	a = m.M
	b8 = base.B2i32(kZ != 0)
ab:
	m.G0 = b7
	if b8 != 0 {
		goto a
	}
	k0 = Fn3594(m, l0, Z, b+136, l3)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fe {
		goto ac
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff
	if ff != 0 {
		goto ac
	}
	Fn2144(m, Z)
	a = m.M
ac:
	if k0 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	k1 = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	if C == k1 {
		goto bV
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, k2, 16883765)
	a = m.M
	goto a
bO:
	e7 = e6 + 1
	goto bP
bR:
	if C != 0 {
		goto bW
	}
	b4 = 0
bX:
	if !(uint32(b4) < 4294967284) {
		kW = Fn4137(m)
		a = m.M
		Y = 0
		goto v
	}
	b5 = b4 + 12
	X = Fn4698(m, l3, b5)
	a = m.M
	if X != 0 {
		goto bY
	}
	kX = Fn4137(m)
	a = m.M
	Y = 0
	goto v
bW:
	b4 = C<<2 + -4
	goto bX
bY:
	if b5 == 0 {
		goto bZ
	}
	base.MemoryFill(m, X, int32(0), b5)
bZ:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = X + 8
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	Y = X
	goto v
e:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+900)))
	k5 = Fn2158(m, l1, k4, b+156)
	a = m.M
	if k5 < 0 {
		c = as
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aa == 0 {
		goto b0
	}
	if aa != 20198636 {
		goto b1
	}
b0:
	if aa == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fk
	if fk != 0 {
		goto w
	}
	Fn2144(m, aa)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
f:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+152))
	le = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fs = 4
	at = *(*int32)(unsafe.Add(a, uint32(l3+fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(at+fs)))
	fu = 40
	fv = ft + fu
	lf = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(lf) < uint32(fv) {
		goto b2
	}
	lg = *(*int32)(unsafe.Add(a, uint32(at+12)))
	fx = at
	fy = ft
	fz = fv
	fA = lg
b3:
	*(*int32)(unsafe.Add(a, uint32(fx+4))) = fz
	fB = fA + fy
	if fB != 0 {
		goto b4
	}
b5:
	lh = Fn4137(m)
	a = m.M
	g = lh
b6:
	if g == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = le
	*(*int32)(unsafe.Add(a, uint32(g+8))) = Y
	fD = 4
	*(*int32)(unsafe.Add(a, uint32(g+fD))) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = fD
	*(*int32)(unsafe.Add(a, uint32(g+32))) = lb
	*(*int32)(unsafe.Add(a, uint32(g+28))) = lc
	*(*int32)(unsafe.Add(a, uint32(g+24))) = ld
	*(*int32)(unsafe.Add(a, uint32(g+20))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	c = 0
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fh {
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fi
	if fi != 0 {
		goto e
	}
	Fn2144(m, aZ)
	a = m.M
	goto e
bS:
	if b6 == 0 {
		goto e
	}
	aZ = b6
	goto ad
bV:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(Y+8+aY))) = k3
	fg = e9 + -1
	if fg != 0 {
		e8 = b9
		aY = aY + 4
		e9 = fg
		goto bT
	}
	aZ = b9
	goto ad
b1:
	fl = 0
	ca = m.G0
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+788)))
	if uint32(fn) <= uint32(ca) {
		cb = fl
		goto ae
	}
	if uint32(ca) < uint32(fn+-16384) {
		cb = fl
		goto ae
	}
	k6 = Fn3723(m, fm, 16932711)
	a = m.M
	cb = base.B2i32(k6 != 0)
ae:
	m.G0 = ca
	if cb != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cc = b + 140
	k7 = base.B2i32(D == 20198636)
	if D == 20198636 {
		goto af
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if k8 == 20225472 {
		goto af
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, k9, 16859658)
	a = m.M
	a0 = -1
x:
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fq {
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fr
	if fr != 0 {
		goto f
	}
	Fn2144(m, a1)
	a = m.M
	goto f
af:
	if k7 != 0 {
		fo = 0
		*(*int32)(unsafe.Add(a, uint32(cc))) = fo
		a0 = fo
		goto x
	}
	la = Fn4699(m, l3, D)
	a = m.M
	if !(0 <= la) {
		*(*int32)(unsafe.Add(a, uint32(cc))) = 0
		a0 = -1
		goto x
	}
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fp {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fp + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(cc))) = D
	a0 = 0
	goto x
b7:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
b4:
	li = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	fC = *(*int32)(unsafe.Add(a, uint32(li+8)))
	if fC == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = fC
b9:
	g = fB
	goto b6
b2:
	n = Fn2362(m, 8208)
	a = m.M
	if n == 0 {
		goto b5
	}
	fw = 8
	*(*int32)(unsafe.Add(a, uint32(n+fw))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 8192
	cd = n + 16
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cd
	*(*int32)(unsafe.Add(a, uint32(at+fw))) = n
	ce = (n+23)&-8 - cd
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ce
	fx = n
	fy = ce
	fz = ce + fu
	fA = cd
	goto b3
bx:
	my = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	mz = *(*int32)(unsafe.Add(a, _consts[0]))
	g1 = Fn586(m, mz, l1, my)
	a = m.M
	switch g1 + 1 {
	case 0:
		c = g1
		goto b
	case 1:
		goto ca
	default:
	}
	mA = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	mB = Fn2158(m, l1, mA, b+156)
	a = m.M
	if 0 <= mB {
		goto cb
	}
	c = -1
	goto b
by:
	fF = 0
	cf = m.G0
	fG = *(*int32)(unsafe.Add(a, _consts[0]))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+788)))
	if uint32(fH) <= uint32(cf) {
		cg = fF
		goto ag
	}
	if uint32(cf) < uint32(fH+-16384) {
		cg = fF
		goto ag
	}
	lp = Fn3723(m, fG, 16931185)
	a = m.M
	cg = base.B2i32(lp != 0)
ag:
	m.G0 = cf
	if cg != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lr = Fn3546(m, l0, lq, b+140, l3)
	a = m.M
	if lr != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a2 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ
	if fJ != 0 {
		goto y
	}
	Fn2144(m, a2)
	a = m.M
y:
	ls = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	lt = Fn2158(m, l1, ls, b+156)
	a = m.M
	if lt < 0 {
		c = w
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fK != 0 {
		ci = fK
		goto cc
	}
	fL = 0
	fM = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13])))
	if a4 == fM {
		goto cd
	}
	lu = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13]))) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[14]))) = lv + -1
	Fn2197(m, a4)
	a = m.M
	E = a4
ce:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = 0
	fO = *(*int32)(unsafe.Add(a, _consts[3]))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+3836)))
	fQ = fP + 4
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ch = E + -8
	*(*int32)(unsafe.Add(a, uint32(fR))) = ch
	fS = E + -4
	lw = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fR | lw&3
	*(*int32)(unsafe.Add(a, uint32(E+16))) = fL
	*(*int32)(unsafe.Add(a, uint32(E+8))) = fL
	fT = fO + 3824
	lx = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = lx + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fP
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ch
	a5 = E
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a5
	if a5 == 0 {
		c = w
		goto b
	}
	ci = a5
cc:
	fU = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fU+87))))
	if ly&2 != 0 {
		goto cg
	}
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+12)))
	fW = Fn12692(m, fV, 46)
	a = m.M
	if fW != 0 {
		goto ch
	}
	fX = fV
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fX
	lA = Fn4103(m, lz, 16853236, b+64)
	a = m.M
	goto a
cj:
	a5 = fM
	goto cf
cd:
	fN = Fn4220(m, 20187664)
	a = m.M
	if fN == 0 {
		goto cj
	}
	E = fN
	goto ce
cg:
	F = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	if uint32(F) < 1073741825 {
		goto ck
	}
	lB = Fn4137(m)
	a = m.M
	ac = 0
z:
	if ac == 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if F < 1 {
		goto cl
	}
	fY = cl
	a6 = 0
	fZ = F
cm:
	lE = *(*int32)(unsafe.Add(a, uint32(fY+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(lE+a6)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = f0 + 1
cn:
	f1 = 0
	cm = m.G0
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+788)))
	if uint32(f3) <= uint32(cm) {
		cn = f1
		goto ah
	}
	if uint32(cm) < uint32(f3+-16384) {
		cn = f1
		goto ah
	}
	lF = Fn3723(m, f2, 16931185)
	a = m.M
	cn = base.B2i32(lF != 0)
ah:
	m.G0 = cm
	if cn != 0 {
		goto a
	}
	lG = Fn3594(m, l0, ad, b+136, l3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto ai
	}
	Fn2144(m, ad)
	a = m.M
ai:
	if lG != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lH = *(*int32)(unsafe.Add(a, uint32(co+8)))
	if F == lH {
		goto co
	}
	lI = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, lI, 16883652)
	a = m.M
	goto a
ch:
	fX = fW + 1
	goto ci
ck:
	if F != 0 {
		goto cp
	}
	cj = 0
cq:
	if !(uint32(cj) < 4294967284) {
		lC = Fn4137(m)
		a = m.M
		ac = 0
		goto z
	}
	ck = cj + 12
	ab = Fn4698(m, l3, ck)
	a = m.M
	if ab != 0 {
		goto cr
	}
	lD = Fn4137(m)
	a = m.M
	ac = 0
	goto z
cp:
	cj = F<<2 + -4
	goto cq
cr:
	if ck == 0 {
		goto cs
	}
	base.MemoryFill(m, ab, int32(0), ck)
cs:
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ab + 8
	*(*int32)(unsafe.Add(a, uint32(ab))) = F
	ac = ab
	goto z
g:
	lK = *(*int32)(unsafe.Add(a, uint32(l0+808)))
	lL = Fn2158(m, l1, lK, b+156)
	a = m.M
	if lL < 0 {
		c = w
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f9 != 0 {
		cq = f9
		goto ct
	}
	ga = 0
	gb = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[13])))
	if a9 == gb {
		goto cu
	}
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[13]))) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[14]))) = lN + -1
	Fn2197(m, a9)
	a = m.M
	G = a9
cv:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	gd = *(*int32)(unsafe.Add(a, _consts[3]))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+3836)))
	gf = ge + 4
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cp = G + -8
	*(*int32)(unsafe.Add(a, uint32(gg))) = cp
	gh = G + -4
	lO = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg | lO&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = ga
	*(*int32)(unsafe.Add(a, uint32(G+8))) = ga
	gi = gd + 3824
	lP = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = lP + 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ge
	*(*int32)(unsafe.Add(a, uint32(gf))) = cp
	ba = G
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ba
	if ba == 0 {
		c = w
		goto b
	}
	cq = ba
ct:
	gj = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj+87))))
	if lQ&2 != 0 {
		goto cx
	}
	lR = *(*int32)(unsafe.Add(a, _consts[6]))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+12)))
	gl = Fn12692(m, gk, 46)
	a = m.M
	if gl != 0 {
		goto cy
	}
	gm = gk
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gm
	lS = Fn4103(m, lR, 16852676, b+80)
	a = m.M
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		goto g
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		goto g
	}
	Fn2144(m, a7)
	a = m.M
	goto g
cl:
	if cl == 0 {
		goto g
	}
	a7 = cl
	goto aj
co:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(ac+8+a6))) = lJ
	f6 = fZ + -1
	if f6 != 0 {
		fY = co
		a6 = a6 + 4
		fZ = f6
		goto cm
	}
	a7 = co
	goto aj
cA:
	ba = gb
	goto cw
cu:
	gc = Fn4220(m, 20187664)
	a = m.M
	if gc == 0 {
		goto cA
	}
	G = gc
	goto cv
cx:
	H = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	if uint32(H) < 1073741825 {
		goto cB
	}
	lT = Fn4137(m)
	a = m.M
	af = 0
A:
	if af == 0 {
		goto a
	}
	if H < 1 {
		goto ak
	}
	bb = 0
	gn = H
cC:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lX = *(*int32)(unsafe.Add(a, uint32(lW+12)))
	f = *(*int32)(unsafe.Add(a, uint32(lX+bb)))
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gp + 1
cD:
	gq = 0
	ct = m.G0
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+788)))
	if uint32(gs) <= uint32(ct) {
		cu = gq
		goto al
	}
	if uint32(ct) < uint32(gs+-16384) {
		cu = gq
		goto al
	}
	lY = Fn3723(m, gr, 16931185)
	a = m.M
	cu = base.B2i32(lY != 0)
al:
	m.G0 = ct
	if cu != 0 {
		goto a
	}
	cv = b + 136
	lZ = base.B2i32(f == 20198636)
	if f == 20198636 {
		goto am
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l4 == 20225472 {
		goto am
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, l5, 16859658)
	a = m.M
	bc = -1
B:
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gv {
		goto an
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gw
	if gw != 0 {
		goto an
	}
	Fn2144(m, f)
	a = m.M
an:
	if bc != 0 {
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7+8)))
	if H == l8 {
		goto cE
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, l9, 16883082)
	a = m.M
	goto a
cy:
	gm = gl + 1
	goto cz
cB:
	if H != 0 {
		goto cF
	}
	cr = 0
cG:
	if !(uint32(cr) < 4294967284) {
		lU = Fn4137(m)
		a = m.M
		af = 0
		goto A
	}
	cs = cr + 12
	ae = Fn4698(m, l3, cs)
	a = m.M
	if ae != 0 {
		goto cH
	}
	lV = Fn4137(m)
	a = m.M
	af = 0
	goto A
cF:
	cr = H<<2 + -4
	goto cG
cH:
	if cs == 0 {
		goto cI
	}
	base.MemoryFill(m, ae, int32(0), cs)
cI:
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = ae + 8
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	af = ae
	goto A
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bd == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gy {
		goto C
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gz
	if gz != 0 {
		goto C
	}
	Fn2144(m, bd)
	a = m.M
C:
	mb = *(*int32)(unsafe.Add(a, uint32(l0+812)))
	mc = Fn2158(m, l1, mb, b+156)
	a = m.M
	if mc < 0 {
		c = w
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gA != 0 {
		cx = gA
		goto cJ
	}
	gB = 0
	gC = 0
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13])))
	if bf == gC {
		goto cK
	}
	md = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13]))) = md
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14]))) = me + -1
	Fn2197(m, bf)
	a = m.M
	I = bf
cL:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = 0
	gE = *(*int32)(unsafe.Add(a, _consts[3]))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+3836)))
	gG = gF + 4
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	cw = I + -8
	*(*int32)(unsafe.Add(a, uint32(gH))) = cw
	gI = I + -4
	mf = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gH | mf&3
	*(*int32)(unsafe.Add(a, uint32(I+16))) = gB
	*(*int32)(unsafe.Add(a, uint32(I+8))) = gB
	gJ = gE + 3824
	mg = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mg + 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = gF
	*(*int32)(unsafe.Add(a, uint32(gG))) = cw
	bg = I
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	if bg == 0 {
		c = w
		goto b
	}
	cx = bg
cJ:
	gK = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(gK+87))))
	if mh&2 != 0 {
		goto cN
	}
	mi = *(*int32)(unsafe.Add(a, _consts[6]))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+12)))
	gM = Fn12692(m, gL, 46)
	a = m.M
	if gM != 0 {
		goto cO
	}
	gN = gL
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gN
	mj = Fn4103(m, mi, 16853175, b+96)
	a = m.M
	goto a
am:
	if lZ != 0 {
		gt = 0
		*(*int32)(unsafe.Add(a, uint32(cv))) = gt
		bc = gt
		goto B
	}
	l6 = Fn4699(m, l3, f)
	a = m.M
	if !(0 <= l6) {
		*(*int32)(unsafe.Add(a, uint32(cv))) = 0
		bc = -1
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gu {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gu + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(cv))) = f
	bc = 0
	goto B
cE:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(af+8+bb))) = ma
	gx = gn + -1
	if gx != 0 {
		bb = bb + 4
		gn = gx
		goto cC
	}
	goto ak
cR:
	bg = gC
	goto cM
cK:
	gD = Fn4220(m, 20187664)
	a = m.M
	if gD == 0 {
		goto cR
	}
	I = gD
	goto cL
cN:
	J = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	if uint32(J) < 1073741825 {
		goto cS
	}
	mk = Fn4137(m)
	a = m.M
	ah = 0
D:
	if ah == 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if J < 1 {
		goto cT
	}
	gO = cA
	bh = 0
	gP = J
cU:
	mn = *(*int32)(unsafe.Add(a, uint32(gO+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(mn+bh)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gQ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gQ + 1
cV:
	gR = 0
	cB = m.G0
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+788)))
	if uint32(gT) <= uint32(cB) {
		cC = gR
		goto ao
	}
	if uint32(cB) < uint32(gT+-16384) {
		cC = gR
		goto ao
	}
	mo = Fn3723(m, gS, 16931185)
	a = m.M
	cC = base.B2i32(mo != 0)
ao:
	m.G0 = cB
	if cC != 0 {
		goto a
	}
	mp = Fn3594(m, l0, ai, b+136, l3)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto ap
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto ap
	}
	Fn2144(m, ai)
	a = m.M
ap:
	if mp != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mq = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if J == mq {
		goto cW
	}
	mr = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, mr, 16883590)
	a = m.M
	goto a
cO:
	gN = gM + 1
	goto cP
cS:
	if J != 0 {
		goto cX
	}
	cy = 0
cY:
	if !(uint32(cy) < 4294967284) {
		ml = Fn4137(m)
		a = m.M
		ah = 0
		goto D
	}
	cz = cy + 12
	ag = Fn4698(m, l3, cz)
	a = m.M
	if ag != 0 {
		goto cZ
	}
	mm = Fn4137(m)
	a = m.M
	ah = 0
	goto D
cX:
	cy = J<<2 + -4
	goto cY
cZ:
	if cz == 0 {
		goto c0
	}
	base.MemoryFill(m, ag, int32(0), cz)
c0:
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = ag + 8
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	ah = ag
	goto D
h:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gZ != 0 {
		goto c1
	}
	mw = 0
	mx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, mx, 16809579)
	a = m.M
	bj = mw
aq:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj
	g0 = 0
	if bj == g0 {
		goto a
	}
	c = g0
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gX {
		goto h
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gY
	if gY != 0 {
		goto h
	}
	Fn2144(m, bi)
	a = m.M
	goto h
cT:
	if cA == 0 {
		goto h
	}
	bi = cA
	goto ar
cW:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(ah+8+bh))) = ms
	gW = gP + -1
	if gW != 0 {
		gO = cD
		bh = bh + 4
		gP = gW
		goto cU
	}
	bi = cD
	goto ar
c1:
	h = Fn4698(m, l3, 36)
	a = m.M
	if h == 0 {
		bj = 0
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	*(*int32)(unsafe.Add(a, uint32(h+32))) = mv
	*(*int32)(unsafe.Add(a, uint32(h+28))) = mu
	*(*int32)(unsafe.Add(a, uint32(h+24))) = mt
	*(*int32)(unsafe.Add(a, uint32(h+20))) = i
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(h+12))) = af
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(h+4))) = gZ
	bj = h
	goto aq
ca:
	mP = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	mQ = *(*int32)(unsafe.Add(a, _consts[0]))
	hm = Fn586(m, mQ, l1, mP)
	a = m.M
	switch hm + 1 {
	case 0:
		c = hm
		goto b
	case 1:
		goto c2
	default:
	}
	hn = -1
	mR = *(*int32)(unsafe.Add(a, uint32(l0+884)))
	mS = Fn2158(m, l1, mR, b+156)
	a = m.M
	if mS < 0 {
		c = hn
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ak == 0 {
		goto c3
	}
	if ak != 20198636 {
		goto c4
	}
c3:
	if ak == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto E
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto E
	}
	Fn2144(m, ak)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
i:
	mW = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	mX = Fn2158(m, l1, mW, b+156)
	a = m.M
	if mX < 0 {
		c = hn
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if al == 0 {
		goto c5
	}
	if al != 20198636 {
		goto c6
	}
c5:
	if al == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hv {
		goto F
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hw
	if hw != 0 {
		goto F
	}
	Fn2144(m, al)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
j:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hE = 4
	av = *(*int32)(unsafe.Add(a, uint32(l3+hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(av+hE)))
	hG = 40
	hH = hF + hG
	m8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(m8) < uint32(hH) {
		goto c7
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(av+12)))
	hJ = av
	hK = hF
	hL = hH
	hM = m9
c8:
	*(*int32)(unsafe.Add(a, uint32(hJ+4))) = hL
	hN = hM + hK
	if hN != 0 {
		goto c9
	}
da:
	na = Fn4137(m)
	a = m.M
	j = na
db:
	if j == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(j+8))) = m6
	*(*int32)(unsafe.Add(a, uint32(j+4))) = m7
	*(*int32)(unsafe.Add(a, uint32(j))) = 7
	*(*int32)(unsafe.Add(a, uint32(j+32))) = m3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = m4
	*(*int32)(unsafe.Add(a, uint32(j+24))) = m5
	*(*int32)(unsafe.Add(a, uint32(j+20))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	c = 0
	goto b
cb:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto dd
	}
	if aj != 20198636 {
		goto de
	}
dd:
	if aj == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g2 {
		goto G
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g3
	if g3 != 0 {
		goto G
	}
	Fn2144(m, aj)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
k:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hb = 4
	au = *(*int32)(unsafe.Add(a, uint32(l3+hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(au+hb)))
	hd = 40
	he = hc + hd
	mL = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(mL) < uint32(he) {
		goto df
	}
	mM = *(*int32)(unsafe.Add(a, uint32(au+12)))
	hg = au
	hh = hc
	hi = he
	hj = mM
dg:
	*(*int32)(unsafe.Add(a, uint32(hg+4))) = hi
	hk = hj + hh
	if hk != 0 {
		goto dh
	}
di:
	mN = Fn4137(m)
	a = m.M
	p = mN
dj:
	if p == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = mK
	*(*int32)(unsafe.Add(a, uint32(p))) = 6
	*(*int32)(unsafe.Add(a, uint32(p+32))) = mH
	*(*int32)(unsafe.Add(a, uint32(p+28))) = mI
	*(*int32)(unsafe.Add(a, uint32(p+24))) = mJ
	*(*int32)(unsafe.Add(a, uint32(p+20))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	c = 0
	goto b
de:
	g4 = 0
	cE = m.G0
	g5 = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+788)))
	if uint32(g6) <= uint32(cE) {
		cF = g4
		goto as
	}
	if uint32(cE) < uint32(g6+-16384) {
		cF = g4
		goto as
	}
	mC = Fn3723(m, g5, 16931661)
	a = m.M
	cF = base.B2i32(mC != 0)
as:
	m.G0 = cE
	if cF != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cG = b + 140
	mD = base.B2i32(K == 20198636)
	if K == 20198636 {
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if mE == 20225472 {
		goto at
	}
	mF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, mF, 16859658)
	a = m.M
	bk = -1
H:
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bl == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g9 {
		goto k
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ha
	if ha != 0 {
		goto k
	}
	Fn2144(m, bl)
	a = m.M
	goto k
at:
	if mD != 0 {
		g7 = 0
		*(*int32)(unsafe.Add(a, uint32(cG))) = g7
		bk = g7
		goto H
	}
	mG = Fn4699(m, l3, K)
	a = m.M
	if !(0 <= mG) {
		*(*int32)(unsafe.Add(a, uint32(cG))) = 0
		bk = -1
		goto H
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(cG))) = K
	bk = 0
	goto H
dk:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
dh:
	mO = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	hl = *(*int32)(unsafe.Add(a, uint32(mO+8)))
	if hl == 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = hl
dm:
	p = hk
	goto dj
df:
	o = Fn2362(m, 8208)
	a = m.M
	if o == 0 {
		goto di
	}
	hf = 8
	*(*int32)(unsafe.Add(a, uint32(o+hf))) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 8192
	cH = o + 16
	*(*int32)(unsafe.Add(a, uint32(o+12))) = cH
	*(*int32)(unsafe.Add(a, uint32(au+hf))) = o
	cI = (o+23)&-8 - cH
	*(*int32)(unsafe.Add(a, uint32(o+4))) = cI
	hg = o
	hh = cI
	hi = cI + hd
	hj = cH
	goto dg
c2:
	nc = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	nd = *(*int32)(unsafe.Add(a, _consts[0]))
	hP = Fn586(m, nd, l1, nc)
	a = m.M
	switch hP + 1 {
	case 0:
		c = hP
		goto b
	case 1:
		goto dn
	default:
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	nf = Fn2158(m, l1, ne, b+156)
	a = m.M
	if 0 <= nf {
		goto do
	}
	c = -1
	goto b
c4:
	hq = 0
	cJ = m.G0
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	hs = *(*int32)(unsafe.Add(a, uint32(hr+788)))
	if uint32(hs) <= uint32(cJ) {
		cK = hq
		goto au
	}
	if uint32(cJ) < uint32(hs+-16384) {
		cK = hq
		goto au
	}
	mT = Fn3723(m, hr, 16931287)
	a = m.M
	cK = base.B2i32(mT != 0)
au:
	m.G0 = cJ
	if cK != 0 {
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mV = Fn3594(m, l0, mU, b+140, l3)
	a = m.M
	if mV != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bm == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ht {
		goto i
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hu
	if hu != 0 {
		goto i
	}
	Fn2144(m, bm)
	a = m.M
	goto i
c6:
	hx = 0
	cL = m.G0
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	hz = *(*int32)(unsafe.Add(a, uint32(hy+788)))
	if uint32(hz) <= uint32(cL) {
		cM = hx
		goto av
	}
	if uint32(cL) < uint32(hz+-16384) {
		cM = hx
		goto av
	}
	mY = Fn3723(m, hy, 16931287)
	a = m.M
	cM = base.B2i32(mY != 0)
av:
	m.G0 = cL
	if cM != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cN = b + 136
	mZ = base.B2i32(L == 20198636)
	if L == 20198636 {
		goto aw
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if m0 == 20225472 {
		goto aw
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, m1, 16859658)
	a = m.M
	bn = -1
I:
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bo == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hC {
		goto j
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hD
	if hD != 0 {
		goto j
	}
	Fn2144(m, bo)
	a = m.M
	goto j
aw:
	if mZ != 0 {
		hA = 0
		*(*int32)(unsafe.Add(a, uint32(cN))) = hA
		bn = hA
		goto I
	}
	m2 = Fn4699(m, l3, L)
	a = m.M
	if !(0 <= m2) {
		*(*int32)(unsafe.Add(a, uint32(cN))) = 0
		bn = -1
		goto I
	}
	hB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hB {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hB + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	bn = 0
	goto I
dc:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
c9:
	nb = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	hO = *(*int32)(unsafe.Add(a, uint32(nb+8)))
	if hO == 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = hO
dq:
	j = hN
	goto db
c7:
	q = Fn2362(m, 8208)
	a = m.M
	if q == 0 {
		goto da
	}
	hI = 8
	*(*int32)(unsafe.Add(a, uint32(q+hI))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 8192
	cO = q + 16
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cO
	*(*int32)(unsafe.Add(a, uint32(av+hI))) = q
	cP = (q+23)&-8 - cO
	*(*int32)(unsafe.Add(a, uint32(q+4))) = cP
	hJ = q
	hK = cP
	hL = cP + hG
	hM = cO
	goto c8
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	nD = *(*int32)(unsafe.Add(a, _consts[6]))
	nE = Fn4103(m, nD, 16980701, b+128)
	a = m.M
	goto a
do:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hQ != 0 {
		cR = hQ
		goto dr
	}
	hR = 0
	hS = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	if bq == hS {
		goto ds
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13]))) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[14]))) = nh + -1
	Fn2197(m, bq)
	a = m.M
	N = bq
dt:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = 0
	hU = *(*int32)(unsafe.Add(a, _consts[3]))
	hV = *(*int32)(unsafe.Add(a, uint32(hU+3836)))
	hW = hV + 4
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	cQ = N + -8
	*(*int32)(unsafe.Add(a, uint32(hX))) = cQ
	hY = N + -4
	ni = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hX | ni&3
	*(*int32)(unsafe.Add(a, uint32(N+16))) = hR
	*(*int32)(unsafe.Add(a, uint32(N+8))) = hR
	hZ = hU + 3824
	nj = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = nj + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hV
	*(*int32)(unsafe.Add(a, uint32(hW))) = cQ
	br = N
du:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	if br == 0 {
		c = -1
		goto b
	}
	cR = br
dr:
	h0 = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(h0+87))))
	if nk&2 != 0 {
		goto dv
	}
	nl = *(*int32)(unsafe.Add(a, _consts[6]))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+12)))
	h2 = Fn12692(m, h1, 46)
	a = m.M
	if h2 != 0 {
		goto dw
	}
	h3 = h1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h3
	nm = Fn4103(m, nl, 16853293, b+112)
	a = m.M
	goto a
dy:
	br = hS
	goto du
ds:
	hT = Fn4220(m, 20187664)
	a = m.M
	if hT == 0 {
		goto dy
	}
	N = hT
	goto dt
dv:
	O = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	if uint32(O) < 1073741825 {
		goto dz
	}
	nn = Fn4137(m)
	a = m.M
	an = 0
J:
	if an == 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if O < 1 {
		goto dA
	}
	h4 = cU
	bs = 0
	h5 = O
dB:
	nq = *(*int32)(unsafe.Add(a, uint32(h4+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(nq+bs)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h6 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = h6 + 1
dC:
	h7 = 0
	cV = m.G0
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+788)))
	if uint32(h9) <= uint32(cV) {
		cW = h7
		goto ax
	}
	if uint32(cV) < uint32(h9+-16384) {
		cW = h7
		goto ax
	}
	nr = Fn3723(m, h8, 16931729)
	a = m.M
	cW = base.B2i32(nr != 0)
ax:
	m.G0 = cV
	if cW != 0 {
		goto a
	}
	ns = Fn3594(m, l0, ao, b+140, l3)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ia {
		goto ay
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ib
	if ib != 0 {
		goto ay
	}
	Fn2144(m, ao)
	a = m.M
ay:
	if ns != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nt = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	if O == nt {
		goto dD
	}
	nu = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, nu, 16883710)
	a = m.M
	goto a
dw:
	h3 = h2 + 1
	goto dx
dz:
	if O != 0 {
		goto dE
	}
	cS = 0
dF:
	if !(uint32(cS) < 4294967284) {
		no = Fn4137(m)
		a = m.M
		an = 0
		goto J
	}
	cT = cS + 12
	am = Fn4698(m, l3, cT)
	a = m.M
	if am != 0 {
		goto dG
	}
	np = Fn4137(m)
	a = m.M
	an = 0
	goto J
dE:
	cS = O<<2 + -4
	goto dF
dG:
	if cT == 0 {
		goto dH
	}
	base.MemoryFill(m, am, int32(0), cT)
dH:
	*(*int32)(unsafe.Add(a, uint32(am+4))) = am + 8
	*(*int32)(unsafe.Add(a, uint32(am))) = O
	an = am
	goto J
l:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ig = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l3+ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(aw+ig)))
	ii = 40
	ij = ih + ii
	nz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(nz) < uint32(ij) {
		goto dI
	}
	nA = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	il = aw
	im = ih
	in = ij
	io = nA
dJ:
	*(*int32)(unsafe.Add(a, uint32(il+4))) = in
	ip = io + im
	if ip != 0 {
		goto dK
	}
dL:
	nB = Fn4137(m)
	a = m.M
	s = nB
dM:
	if s == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = an
	*(*int32)(unsafe.Add(a, uint32(s))) = 8
	*(*int32)(unsafe.Add(a, uint32(s+32))) = nw
	*(*int32)(unsafe.Add(a, uint32(s+28))) = nx
	*(*int32)(unsafe.Add(a, uint32(s+24))) = ny
	*(*int32)(unsafe.Add(a, uint32(s+20))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	c = 0
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < id {
		goto l
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ie
	if ie != 0 {
		goto l
	}
	Fn2144(m, bt)
	a = m.M
	goto l
dA:
	if cU == 0 {
		goto l
	}
	bt = cU
	goto az
dD:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(an+8+bs))) = nv
	ic = h5 + -1
	if ic != 0 {
		h4 = cX
		bs = bs + 4
		h5 = ic
		goto dB
	}
	bt = cX
	goto az
dN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
dK:
	nC = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	iq = *(*int32)(unsafe.Add(a, uint32(nC+8)))
	if iq == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = iq
dO:
	s = ip
	goto dM
dI:
	r = Fn2362(m, 8208)
	a = m.M
	if r == 0 {
		goto dL
	}
	ik = 8
	*(*int32)(unsafe.Add(a, uint32(r+ik))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 8192
	cY = r + 16
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cY
	*(*int32)(unsafe.Add(a, uint32(aw+ik))) = r
	cZ = (r+23)&-8 - cY
	*(*int32)(unsafe.Add(a, uint32(r+4))) = cZ
	il = r
	im = cZ
	in = cZ + ii
	io = cY
	goto dJ
aE:
	ir = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ir {
		c = -1
		goto b
	}
	c0 = -1
	is = ir + c0
	*(*int32)(unsafe.Add(a, uint32(bu))) = is
	if is != 0 {
		c = c0
		goto b
	}
	Fn2144(m, bu)
	a = m.M
	c = c0
	goto b
}
func Fn5214(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a3, kA, ay, ft, fu, fv, fw, kB, kC, fx, fy, fz, fA, kD, kE, fB int64
	var fC, fD, fE, kF, kG, fF, fG, fH, fI, kH, kI, fJ int64
	var fK, D, bS, kJ, fL, fM, cM, kK, cN, fN, kL, fO, cO, kM, cP, az float64
	var ah, bT, fP, fQ, fR, fS, cQ, cR, fT, fU, fV, fW, fX, bU, fY, fZ float64
	var cS, bV, ai, cT, f0, f1, cU, cV, f2 float64
	var kN, a4, f3, K, aA, kO, cW, f4, f5, kP, cX, f6, f7, kQ, a5, cY int32
	var kR, cZ, f8, f9, kS, a6, c0, kT, c1, ga, c2, b, c3, a7, q, c4 int32
	var j, gb, c5, gc, c6, bW, gd, c7, bX, ge, c8, bY, gf, bZ, aj, gg int32
	var gh, a8, c9, gi, da, gj, db, gk, dc, gl, dd, b0, gm, de, b1, gn int32
	var df, b2, gp, dg, aB, gq, gr, b3, b4, gs, b5, dh, gt, a9, kU, di int32
	var aC, kV, dj, aD, kW, dk, aE, kX, dl, dm, gu, gv, gw, ba, gx, dn int32
	var do, b6, ak, d, gy, b7, bb, kY, dp, gz, dq, bc, b8, x, aF, gA int32
	var dr, ds, bd, al, gB, gC, be, gD, gE, dt, gF, du, gG, dv, dw, gH int32
	var dx, b9, ca, cb, cc, gI, gJ, gK, aG, gL, W, bf, bg, bh, bi, kZ int32
	var cd, gM, dy, k0, gN, dz, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, ce, dA, g0, g1, g2, g3, i, g4, bj, dB, dC, L, e, g5 int32
	var g6, dD, dE, dF, dG, dH, dI, g7, g8, g9, ha, hb, hc, dJ, dK, dL int32
	var dM, hd, bk, he, aH, aI, hf, hg, cf, hh, k1, cg, dN, hi, k2, hj int32
	var hk, k3, ch, hl, hm, k4, hn, ho, dO, ci, dP, hp, k5, hq, dQ, hr int32
	var dR, k6, dS, cj, hs, dT, k7, ht, hu, aJ, hv, dU, ck, k8, k9, bl int32
	var dV, la, dW, hw, dX, cl, dY, aK, X, am, N, cm, an, ao, dZ, hx int32
	var d0, lb, hy, d1, hz, lc, Y, d2, d3, ld, hA, hB, le, hC, lf, d4 int32
	var hD, d5, bm, hE, hF, lg, hG, lh, hH, d6, li, hI, d7, hJ, lj, Z int32
	var d8, d9, lk, hK, hL, ll, hM, lm, ea, hN, eb, ec, E, aL, ln, bn int32
	var ed, lo, ee, hO, ef, aM, aN, hP, eg, lp, hQ, eh, hR, lq, aa, ei int32
	var ej, lr, hS, hT, ls, hU, lt, ek, hV, el, em, bo, hW, bp, ap, bq int32
	var hX, hY, lu, br, lv, en, aO, lw, eo, aP, lx, ep, aQ, ly, eq, er int32
	var hZ, h0, h1, h2, es, h3, h4, ab, h5, h6, c, h7, et, h8, h9, cn int32
	var ia, ib, ic, eu, co, id, ie, ig, k, y, g, aq, ih, ac, ii, ev int32
	var ij, cp, ik, il, im, in, io, ip, bs, z, ew, iq, ir, is, it, F int32
	var bt, iu, ex, iv, ey, ez, lz, iw, cq, cr, eA, ix, iy, lA, lB, iz int32
	var eB, eC, lC, iA, iB, bu, bv, bw, iC, iD, iE, eD, eE, iF, iG, cs int32
	var eF, iH, iI, iJ, iK, lD, iL, eG, eH, lE, iM, iN, eI, bx, iO, lF int32
	var lG, eJ, iP, iQ, iR, ad, ar, lH, ct, iS, eK, lI, iT, eL, iU, iV int32
	var iW, iX, iY, iZ, i0, cu, eM, cv, lJ, i1, i2, i3, i4, i5, i6, l int32
	var f, r, A, eN, i7, i8, i9, ja, G, by, jb, eO, jc, eP, eQ, lK int32
	var jd, cw, cx, eR, je, jf, lL, lM, jg, eS, eT, lN, jh, ji, bz, bA int32
	var bB, jj, jk, jl, eU, eV, jm, jn, cy, eW, jo, jp, jq, jr, lO, js int32
	var eX, eY, lP, jt, ju, eZ, O, jv, jw, lQ, jx, jy, jz, jA, jB, e0 int32
	var e1, jC, jD, jE, bC, ae, lR, lS, jF, jG, jH, jI, jJ, e2, e3, jK int32
	var jL, jM, as, jN, lT, jO, lU, v, lV, jP, lW, lX, H, jQ, e4, jR int32
	var jS, cz, jT, jU, jV, lY, jW, jX, bD, jY, e5, e6, jZ, j0, j1, aR int32
	var j2, j3, aS, bE, P, j4, e7, j5, j6, cA, j7, j8, j9, e8, ka, lZ int32
	var at, au, e9, l6, bF, bG, bH, cB, cC, fa, kb, l7, l8, kc, kd, aT int32
	var aU, aV, w, B, C, s, ke, l9, kf, ma, kg, mb, kh, mc, I, J int32
	var bI, fb, ki, md, kj, me, aW, aX, cD, aY, kk, mf, kl, mg, aZ, cE int32
	var cF, mh, mi, km, mj, cG, fc, av, aw, ax, cH, cI, cJ, cK, mk, Q int32
	var R, S, T, U, V, fd, fe, ff, fg, bJ, fh, kn, ml, ko, mm, bK int32
	var bL, bM, bN, af, bO, bP, ag, kp, mn, kq, mo, kr, mp, ks, mq, kt int32
	var fi, cL, ku, a0, kv, mr, ms, kw, mt, n, t, o, p, u, h, kx int32
	var mu, ky, mv, kz, fj, a1, fk, fl, mw, fm, a2, fn, fo, fp, bQ, fq int32
	var fr, fs, mx, bR int32
	_, _, _, _, _, _, _, _, _, _, _ = kN, kU, kV, kW, kX, kY, lv, lw, lx, ly, lV
	a3 = base.I64_reinterpret_f64(l0)
	kA = int64(uint64(a3) >> 63)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(kA)
	fK = base.F64_abs(l0)
	kN = base.B2i32(a3 < 0)
	if a3 < 0 {
		goto az
	}
	ay = a3
aA:
	a4 = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	f3 = 2146435072
	if a4&f3 != f3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	if base.I32_wrap_i64(ay) != 0 {
		goto G
	}
	if a4&1048575 != 0 {
		goto G
	}
	if aA == 0 {
		goto aC
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))) = kO
	bQ = aA
aD:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fq
	fr = bQ + 12
	*(*int64)(unsafe.Add(a, uint32(fr))) = 0
	fs = bQ + 4
	if fs == fq {
		bR = fq
		goto g
	}
	mx = 0
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(mx)
	*(*int64)(unsafe.Add(a, uint32(bQ+4))) = 8751735898823355977
	if l5 != 0 {
		goto aE
	}
	return fs
g:
	return bR
H:
	*(*int64)(unsafe.Add(a, uint32(fp+4))) = 4294967296
	bQ = fp
	goto aD
I:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	*(*int64)(unsafe.Add(a, uint32(a2+12))) = 0
	fo = a2 + 4
	if fo == fn {
		bR = fn
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = 5136718
	if l5 != 0 {
		goto aF
	}
	return fo
J:
	*(*int64)(unsafe.Add(a, uint32(fm+4))) = 4294967296
	a2 = fm
	goto I
aB:
	if a3 < 0 {
		goto aG
	}
	D = l0
aH:
	if base.F64_ne(D, float64(0)) != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	kQ = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	if cY == kQ {
		goto aJ
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16]))) = kR
	a1 = cY
aK:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	*(*int64)(unsafe.Add(a, uint32(a1+12))) = 0
	fl = a1 + 4
	if fl == fk {
		bR = fk
		goto g
	}
	mw = 48
	*(*uint16)(unsafe.Add(a, uint32(a1+4))) = uint16(mw)
	if l5 != 0 {
		goto aL
	}
	return fl
az:
	ay = base.I64_reinterpret_f64(fK)
	goto aA
G:
	if aA == 0 {
		goto aM
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))) = kP
	a2 = aA
	goto I
aC:
	cW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	f4 = 3
	if !(288 < uint32((cW-K+-6224)>>(uint(f4)%32)+f4)) {
		*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17]))) = cW + 24
		fp = cW
		goto H
	}
	f5 = Fn2362(m, 24)
	a = m.M
	if f5 != 0 {
		fp = f5
		goto H
	}
	return 0
aM:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	f6 = 3
	if !(288 < uint32((cX-K+-6224)>>(uint(f6)%32)+f6)) {
		*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17]))) = cX + 24
		fm = cX
		goto J
	}
	f7 = Fn2362(m, 24)
	a = m.M
	if f7 != 0 {
		fm = f7
		goto J
	}
	return 0
K:
	*(*int64)(unsafe.Add(a, uint32(fj+4))) = 4294967296
	a1 = fj
	goto aK
aI:
	kS = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	if c0 == kS {
		goto aN
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18]))) = kT
	b = c0
aO:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	c3 = a4 & 1048575
	a7 = int32(uint32(a4)>>20) & 2047
	if a7 != 0 {
		goto aP
	}
	q = c3
aQ:
	c4 = b + 20
	j = base.I32_wrap_i64(ay)
	if j == 0 {
		goto aR
	}
	if j&7 == 0 {
		goto aS
	}
	if j&1 != 0 {
		gi = j
		goto L
	}
	gb = 2
	if j&gb == 0 {
		c5 = gb
		goto aT
	}
	c5 = 1
aT:
	a8 = c5
	c9 = int32(uint32(j) >> (uint(c5) % 32))
M:
	*(*int32)(unsafe.Add(a, uint32(c4))) = int32(int64(q<<(uint(32-a8)%32)) | int64(c9))
	da = int32(uint32(q) >> (uint(a8) % 32))
	gj = a8
aU:
	if da != 0 {
		goto aV
	}
	db = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = db
	*(*int32)(unsafe.Add(a, uint32(b+24))) = da
	b5 = gj
	dh = db
aX:
	if a7 == 0 {
		goto aY
	}
	dn = a7 + -1023
	do = 53 - b5
	ft = ay&4503599627370495 | 4607182418800017408
	b6 = a7 + b5 + -1075
aZ:
	bS = base.F64_add(base.F64_mul(base.F64_convert_i32_s(dn), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(ft), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	ak = base.I32_trunc_sat_f64_s(bS) - base.F64_lt(bS, float64(0))&base.F64_ne(bS, base.F64_trunc(bS))
	if 22 < uint32(ak) {
		d = ak
		goto N
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[19])))
	if base.F64_lt(D, kJ) == 0 {
		d = ak
		goto N
	}
	d = ak + -1
N:
	gy = 0
	b7 = -1
	bb = do + (dn ^ b7)
	kY = base.B2i32(b7 < bb)
	if b7 < bb {
		goto a0
	}
	dp = gy
a1:
	gz = 0
	if b7 < bb {
		goto a2
	}
	dq = gz - bb
a3:
	if d < 0 {
		goto a4
	}
	bc = d + dp
	b8 = d
	x = dq
	aF = 0
a5:
	gA = -1
	dr = 1
	ds = 0
	if 9 < uint32(l1) {
		goto a6
	}
	bd = l1
a7:
	if uint32(bd) < 6 {
		goto a8
	}
	al = bd + -4
a9:
	switch al {
	default:
		W = ds
		bf = gA
		bg = dr
		bh = ds
		bi = gA
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		gB = dr
		goto O
	case 5:
		gD = dr
		goto P
	}
Q:
	kZ = 0
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	gM = cd + W<<2
	dy = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[16])))
	if dy == kZ {
		goto bc
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[16]))) = k0
	i = dy
	g4 = W
	bj = bf
	dB = bg
	dC = bh
	L = bi
bd:
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 0
	e = i + 4
	if e != 0 {
		goto be
	}
	cD = 0
	aY = b
R:
	kk = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if kk < 8 {
		goto bf
	}
	Fn2365(m, aY)
	a = m.M
	aZ = cD
S:
	if aZ != 0 {
		goto bg
	}
	return 0
aG:
	D = fK
	goto aH
aJ:
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	f8 = 3
	if !(288 < uint32((cZ-a5+-6224)>>(uint(f8)%32)+f8)) {
		*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17]))) = cZ + 24
		fj = cZ
		goto K
	}
	f9 = Fn2362(m, 24)
	a = m.M
	if f9 != 0 {
		fj = f9
		goto K
	}
	return 0
aN:
	c1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
	if 288 < uint32((c1-a6+-6224)>>3+4) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17]))) = c1 + 32
	c2 = c1
bi:
	*(*int64)(unsafe.Add(a, uint32(c2+4))) = 8589934593
	b = c2
	goto aO
bh:
	ga = Fn2362(m, 32)
	a = m.M
	if ga != 0 {
		c2 = ga
		goto bi
	}
	return 0
aP:
	q = c3 | 1048576
	goto aQ
aR:
	if q&7 == 0 {
		goto bj
	}
	if q&1 != 0 {
		b3 = q
		b4 = 0
		goto r
	}
	gk = 2
	if q&gk == 0 {
		dc = gk
		goto bk
	}
	dc = 1
bk:
	b3 = int32(uint32(q) >> (uint(dc) % 32))
	b4 = dc
r:
	gs = 1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = gs
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b3
	b5 = b4 + 32
	dh = gs
	goto aX
L:
	*(*int32)(unsafe.Add(a, uint32(c4))) = gi
	da = q
	gj = 0
	goto aU
aS:
	gc = j & 65528
	if gc != 0 {
		goto bl
	}
	c6 = 16
bm:
	if gc != 0 {
		goto bn
	}
	bW = int32(uint32(j) >> 16)
bo:
	gd = bW & 255
	if gd != 0 {
		goto bp
	}
	c7 = c6 | 8
bq:
	if gd != 0 {
		goto br
	}
	bX = int32(uint32(bW) >> 8)
bs:
	ge = bX & 15
	if ge != 0 {
		goto bt
	}
	c8 = c7 | 4
bu:
	if ge != 0 {
		goto bv
	}
	bY = int32(uint32(bX) >> 4)
bw:
	gf = bY & 3
	if gf != 0 {
		goto bx
	}
	bZ = c8 | 2
by:
	if gf != 0 {
		goto bz
	}
	aj = int32(uint32(bY) >> 2)
bA:
	if aj&1 != 0 {
		goto bB
	}
	if aj != 0 {
		goto bC
	}
	gg = 32
bD:
	if aj != 0 {
		goto bE
	}
	gh = j
bF:
	a8 = gg
	c9 = gh
	goto M
bl:
	c6 = 0
	goto bm
bn:
	bW = j
	goto bo
bp:
	c7 = c6
	goto bq
br:
	bX = bW
	goto bs
bt:
	c8 = c7
	goto bu
bv:
	bY = bX
	goto bw
bx:
	bZ = c8
	goto by
bB:
	if bZ == 0 {
		gi = aj
		goto L
	}
	a8 = bZ
	c9 = aj
	goto M
bz:
	aj = bY
	goto bA
bC:
	gg = bZ + 1
	goto bD
bE:
	gh = int32(uint32(aj) >> 1)
	goto bF
aV:
	db = 2
	goto aW
bj:
	gl = q & 65528
	if gl != 0 {
		goto bG
	}
	dd = 16
bH:
	if gl != 0 {
		goto bI
	}
	b0 = int32(uint32(q) >> 16)
bJ:
	gm = b0 & 255
	if gm != 0 {
		goto bK
	}
	de = dd | 8
bL:
	if gm != 0 {
		goto bM
	}
	b1 = int32(uint32(b0) >> 8)
bN:
	gn = b1 & 15
	if gn != 0 {
		goto bO
	}
	df = de | 4
bP:
	if gn != 0 {
		goto bQ
	}
	b2 = int32(uint32(b1) >> 4)
bR:
	gp = b2 & 3
	if gp != 0 {
		goto bS
	}
	dg = df | 2
bT:
	if gp != 0 {
		goto bU
	}
	aB = int32(uint32(b2) >> 2)
bV:
	if aB&1 == 0 {
		goto bW
	}
	b3 = aB
	b4 = dg
	goto r
bG:
	dd = 0
	goto bH
bI:
	b0 = q
	goto bJ
bK:
	de = dd
	goto bL
bM:
	b1 = b0
	goto bN
bO:
	df = de
	goto bP
bQ:
	b2 = b1
	goto bR
bS:
	dg = df
	goto bT
bW:
	if aB != 0 {
		goto bX
	}
	gq = 32
bY:
	if aB != 0 {
		goto bZ
	}
	gr = q
b0:
	b3 = gr
	b4 = gq
	goto r
bU:
	aB = b2
	goto bV
bX:
	gq = dg + 1
	goto bY
bZ:
	gr = int32(uint32(aB) >> 1)
	goto b0
aY:
	gt = b5 + -1074
	a9 = *(*int32)(unsafe.Add(a, uint32(c4+dh<<2+-4)))
	kU = base.B2i32(uint32(a9) < 65536)
	if uint32(a9) < 65536 {
		goto b1
	}
	di = 0
b2:
	if uint32(a9) < 65536 {
		goto b3
	}
	aC = a9
b4:
	kV = base.B2i32(uint32(aC) < 16777216)
	if uint32(aC) < 16777216 {
		goto b5
	}
	dj = di
b6:
	if uint32(aC) < 16777216 {
		goto b7
	}
	aD = aC
b8:
	kW = base.B2i32(uint32(aD) < 268435456)
	if uint32(aD) < 268435456 {
		goto b9
	}
	dk = dj
ca:
	if uint32(aD) < 268435456 {
		goto cb
	}
	aE = aD
cc:
	kX = base.B2i32(uint32(aE) < 1073741824)
	if uint32(aE) < 1073741824 {
		goto cd
	}
	dl = dk
ce:
	if uint32(aE) < 1073741824 {
		goto cf
	}
	dm = aE
cg:
	if uint32(dm) < 1073741824 {
		goto ch
	}
	gu = dl + 1
ci:
	if dm < 0 {
		goto cj
	}
	gv = gu
ck:
	gw = dh<<5 - gv
	ba = gt + gw
	if uint32(ba) < 4294966255 {
		goto cl
	}
	gx = int32(int64(a4<<(uint(-1010-ba)%32)) | int64(int32(uint32(j)>>(uint(ba+1042)%32))))
cm:
	dn = ba + -1
	do = gw
	ft = base.I64_reinterpret_f64(base.F64_convert_i32_u(gx)) + -139611588448485376
	b6 = gt
	goto aZ
cl:
	gx = j << (uint(-1042-ba) % 32)
	goto cm
b1:
	di = 16
	goto b2
b3:
	aC = a9 << 16
	goto b4
b5:
	dj = di | 8
	goto b6
b7:
	aD = aC << 8
	goto b8
b9:
	dk = dj | 4
	goto ca
cb:
	aE = aD << 4
	goto cc
cd:
	dl = dk | 2
	goto ce
cf:
	dm = aE << 2
	goto cg
ch:
	gu = 32
	goto ci
cj:
	gv = dl
	goto ck
a0:
	dp = bb
	goto a1
a2:
	dq = gz
	goto a3
a4:
	bc = dp
	b8 = gy
	x = dq - d
	aF = 0 - d
	goto a5
a:
	if h == 0 {
		goto T
	}
	kx = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if kx < 8 {
		goto cn
	}
	Fn2365(m, h)
	a = m.M
T:
	kz = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if p == kz {
		bR = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	return n
s:
	ku = i + 4
	a0 = fi + -1
co:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if kv != 57 {
		goto cp
	}
	if a0 != e {
		a0 = a0 + -1
		goto co
	}
	mr = 48
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(mr)
	ms = 49
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(ms)
	n = e
	t = l3
	o = i + 5
	p = l5
	u = cL + 1
	h = b
	goto a
U:
	fi = kt
	cL = aI
	goto s
t:
	if af == 0 {
		n = bK
		t = bL
		o = bM
		p = bN
		u = bO
		h = bP
		goto a
	}
	if ag == 0 {
		goto u
	}
	if ag == af {
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if kp < 8 {
		goto cq
	}
	Fn2365(m, ag)
	a = m.M
u:
	kr = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if kr < 8 {
		goto cr
	}
	Fn2365(m, af)
	a = m.M
	n = bK
	t = bL
	o = bM
	p = bN
	u = bO
	h = bP
	goto a
V:
	kn = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if kn < 8 {
		goto cs
	}
	Fn2365(m, bJ)
	a = m.M
	bK = e
	bL = l3
	bM = fd
	bN = l5
	af = fe
	bO = ff
	bP = fg
	ag = fh
	goto t
b:
	if U == 0 {
		bK = e
		bL = l3
		bM = Q
		bN = l5
		af = R
		bO = S
		bP = T
		ag = V
		goto t
	}
	fd = Q
	fe = R
	ff = S
	fg = T
	bJ = U
	fh = V
	goto V
k:
	mk = 49
	*(*uint8)(unsafe.Add(a, uint32(i+4))) = uint8(mk)
	Q = i + 5
	R = cH
	S = cI + 1
	T = cJ
	U = cK
	V = 0
	goto b
d:
	Q = e
	R = av
	S = dC ^ -1
	T = aw
	U = ax
	V = 0
	goto b
ct:
	cG = 0
	if cG <= L {
		goto cu
	}
	av = cG
	aw = b
	ax = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(ce+8))) = gZ
	*(*int32)(unsafe.Add(a, uint32(ce+4))) = dA
	i = ce
	g4 = dA
	bj = g0
	dB = g1
	dC = g2
	L = g3
	goto bd
X:
	gY = Fn2362(m, gT&-8)
	a = m.M
	if gY != 0 {
		gZ = gR
		ce = gY
		dA = gS
		g0 = gU
		g1 = gV
		g2 = gW
		g3 = gX
		goto W
	}
	cD = 0
	aY = b
	goto R
cv:
	gR = int32(1) << (uint(aG) % 32)
	gS = aG
	gT = int32(int64(int32(4)<<(uint(aG)%32)) + int64(int32(24)))
	gU = b9
	gV = ca
	gW = cb
	gX = cc
	goto X
Y:
	if 20 <= uint32(dx) {
		goto cw
	}
	W = 0
	bf = b9
	bg = ca
	bh = cb
	bi = cc
	goto Q
P:
	gE = -2147482623
	if gE < l2 {
		goto cx
	}
	dt = gE
cy:
	gF = 2147482623
	if dt < gF {
		goto cz
	}
	du = gF
cA:
	gG = d + du
	dv = 1
	dw = gG + dv
	if dv < dw {
		goto cB
	}
	gH = dv
cC:
	dx = gH
	b9 = gG
	ca = gD
	cb = du
	cc = dw
	goto Y
bb:
	gD = 0
	goto P
O:
	gC = 1
	if gC < l2 {
		goto cD
	}
	be = gC
cE:
	dx = be
	b9 = be
	ca = gB
	cb = be
	cc = be
	goto Y
ba:
	gB = 0
	goto O
a6:
	bd = ds
	goto a7
a8:
	al = bd
	goto a9
cD:
	be = l2
	goto cE
cx:
	dt = l2
	goto cy
cz:
	du = dt
	goto cA
cB:
	gH = dw
	goto cC
cw:
	gI = 0
	gJ = 4
cF:
	gK = 1
	aG = gI + gK
	gL = gJ << (uint(gK) % 32)
	if uint32(gL+16) <= uint32(dx) {
		gI = aG
		gJ = gL
		goto cF
	}
	if 7 < aG {
		goto cv
	}
	W = aG
	bf = b9
	bg = ca
	bh = cb
	bi = cc
	goto Q
bc:
	gN = int32(1) << (uint(W) % 32)
	dz = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[17])))
	gO = 3
	gP = int32(int64(int32(4)<<(uint(W)%32)) + int64(int32(24)))
	gQ = int32(uint32(gP) >> (uint(gO) % 32))
	if 288 < uint32((dz-cd+-6224)>>(uint(gO)%32)+gQ) {
		gR = gN
		gS = W
		gT = gP
		gU = bf
		gV = bg
		gW = bh
		gX = bi
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[17]))) = dz + gQ<<3
	gZ = gN
	ce = dz
	dA = W
	g0 = bf
	g1 = bg
	g2 = bh
	g3 = bi
	goto W
be:
	if 5 < uint32(bd) {
		goto h
	}
	if 14 < uint32(L) {
		goto h
	}
	if d < 1 {
		goto cG
	}
	g5 = int32(uint32(d) >> 4)
	g6 = 3
	if d&256 != 0 {
		goto cH
	}
	dD = g5
	dE = 2
	fL = D
cI:
	fM = *(*float64)(unsafe.Add(a, uint32(d&15<<(uint(g6)%32))+uint32(_consts[19])))
	if dD == 0 {
		fN = fM
		g8 = dE
		goto cJ
	}
	cM = fM
	dF = dD
	dG = 17504240
	dH = dE
cK:
	if dF&1 == 0 {
		cN = cM
		dI = dH
		goto cL
	}
	kK = *(*float64)(unsafe.Add(a, uint32(dG)))
	cN = base.F64_mul(cM, kK)
	dI = dH + 1
cL:
	g7 = int32(uint32(dF) >> 1)
	if g7 != 0 {
		cM = cN
		dF = g7
		dG = dG + 8
		dH = dI
		goto cK
	}
	fN = cN
	g8 = dI
cJ:
	az = base.F64_div(fL, fN)
	bk = g8
v:
	if uint32(ak) < 23 {
		goto w
	}
	if base.F64_lt(az, float64(1)) == 0 {
		goto w
	}
	if L < 1 {
		goto w
	}
	if bj < 1 {
		goto h
	}
	ah = base.F64_mul(az, float64(10))
	he = bk + 1
	aH = bj
	aI = d + -1
cM:
	bT = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(base.F64_convert_i32_s(he), ah), float64(7))) + -234187180623265792)
	if aH != 0 {
		goto cN
	}
	hf = 0
	fP = base.F64_add(ah, float64(-5))
	if base.F64_gt(fP, bT) == hf {
		goto cO
	}
	cH = hf
	cI = aI
	cJ = b
	cK = 0
	goto k
i:
	if aX == 0 {
		aZ = aW
		goto S
	}
	cD = aW
	aY = aX
	goto R
l:
	if x < 1 {
		an = aK
		ao = N
		dZ = x
		goto Z
	}
	if N < 1 {
		an = aK
		ao = N
		dZ = x
		goto Z
	}
	if uint32(x) < uint32(N) {
		goto cP
	}
	cm = N
cQ:
	an = aK - cm
	ao = N - cm
	dZ = x - cm
Z:
	if aF < 1 {
		E = X
		aL = b
		goto aa
	}
	if am != 0 {
		goto cR
	}
	hx = aF & 3
	if hx == 0 {
		d1 = X
		goto cS
	}
	d0 = 0
	lb = *(*int32)(unsafe.Add(a, uint32(hx<<2)+uint32(_consts[20])))
	hy = Fn5203(m, X, lb, d0)
	a = m.M
	if hy == d0 {
		d5 = d0
		goto x
	}
	d1 = hy
cS:
	hz = aF >> 2
	if hz != 0 {
		goto cT
	}
	bm = d1
cU:
	if bm == 0 {
		aW = e
		aX = b
		goto i
	}
	hE = Fn5205(m, bm, b)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hF < 8 {
		goto cV
	}
	Fn2365(m, b)
	a = m.M
cW:
	if hE == 0 {
		goto cX
	}
	E = bm
	aL = hE
aa:
	ln = 0
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	ed = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	if ed == ln {
		goto cY
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18]))) = lo
	aM = ed
cZ:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aM+20))) = aN
	*(*int64)(unsafe.Add(a, uint32(aM+12))) = 4294967296
	if b8 < aN {
		bo = aM
		goto c0
	}
	hP = b8 & 3
	if hP == 0 {
		eh = aM
		goto c1
	}
	eg = 0
	lp = *(*int32)(unsafe.Add(a, uint32(hP<<2)+uint32(_consts[20])))
	hQ = Fn5203(m, aM, lp, eg)
	a = m.M
	if hQ == eg {
		el = eg
		goto y
	}
	eh = hQ
c1:
	hR = b8 >> 2
	if hR != 0 {
		goto c2
	}
	em = eh
c3:
	if em == 0 {
		I = E
		J = aL
		goto c
	}
	bo = em
c0:
	if j != 0 {
		bp = an
		ap = ao
		bq = aN
		goto m
	}
	if base.B2i32(1 < al)&am != 0 {
		bp = an
		ap = ao
		bq = aN
		goto m
	}
	if uint64(ay) < 9007199254740992 {
		bp = an
		ap = ao
		bq = aN
		goto m
	}
	if c3 != 0 {
		bp = an
		ap = ao
		bq = aN
		goto m
	}
	hW = 1
	bp = an + hW
	ap = ao + hW
	bq = 0
m:
	hX = 16
	hY = bo + hX
	lu = *(*int32)(unsafe.Add(a, uint32(hY)))
	br = *(*int32)(unsafe.Add(a, uint32(hY+lu<<2)))
	lv = base.B2i32(uint32(br) < 65536)
	if uint32(br) < 65536 {
		goto c4
	}
	en = 0
c5:
	if uint32(br) < 65536 {
		goto c6
	}
	aO = br
c7:
	lw = base.B2i32(uint32(aO) < 16777216)
	if uint32(aO) < 16777216 {
		goto c8
	}
	eo = en
c9:
	if uint32(aO) < 16777216 {
		goto da
	}
	aP = aO
db:
	lx = base.B2i32(uint32(aP) < 268435456)
	if uint32(aP) < 268435456 {
		goto dc
	}
	ep = eo
dd:
	if uint32(aP) < 268435456 {
		goto de
	}
	aQ = aP
df:
	ly = base.B2i32(uint32(aQ) < 1073741824)
	if uint32(aQ) < 1073741824 {
		goto dg
	}
	eq = ep
dh:
	if uint32(aQ) < 1073741824 {
		goto di
	}
	er = aQ
dj:
	if uint32(er) < 1073741824 {
		goto dk
	}
	hZ = eq + 1
dl:
	if er < 0 {
		goto dm
	}
	h0 = hZ
dn:
	h1 = 0
	if h1 < ap {
		goto do
	}
	h2 = h1
dp:
	es = (h0 - h2 + 28) & 31
	h3 = es + bp
	if h3 < 1 {
		ab = aL
		goto ab
	}
	h4 = Fn5206(m, aL, h3)
	a = m.M
	if h4 != 0 {
		ab = h4
		goto ab
	}
	aT = E
	aU = bo
	aV = 0
j:
	w = aT
	B = 0
	C = aU
	s = aV
e:
	ke = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if ke < 8 {
		goto dq
	}
	Fn2365(m, C)
	a = m.M
dr:
	if s == 0 {
		I = w
		J = B
		goto c
	}
	if s == w {
		I = w
		J = B
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if kg < 8 {
		goto ds
	}
	Fn2365(m, s)
	a = m.M
	I = w
	J = B
c:
	if I == 0 {
		aW = e
		aX = J
		goto i
	}
	bI = I
	fb = J
dt:
	ki = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if ki < 8 {
		goto du
	}
	Fn2365(m, bI)
	a = m.M
	aW = e
	aX = fb
	goto i
dv:
	k9 = 0
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18])))
	if dV == k9 {
		goto dw
	}
	la = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18]))) = la
	cl = dV
dx:
	if a7 != 0 {
		goto dy
	}
	dY = b6 + 1075
dz:
	*(*int32)(unsafe.Add(a, uint32(cl+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(cl+12))) = 4294967296
	aK = x + dY
	X = cl
	am = 0
	N = bc + dY
	goto l
ac:
	ai = *(*float64)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[19])))
	if -1 < dC {
		goto dA
	}
	if L < 1 {
		goto ct
	}
dA:
	dR = base.I32_trunc_sat_f64_s(base.F64_div(D, ai))
	k6 = dR + 48
	*(*uint8)(unsafe.Add(a, uint32(i+4))) = uint8(k6)
	dS = i + 5
	cT = base.F64_sub(D, base.F64_mul(base.F64_convert_i32_s(dR), ai))
	if base.F64_eq(cT, float64(0)) != 0 {
		n = e
		t = l3
		o = dS
		p = l5
		u = d
		h = b
		goto a
	}
	if L == 1 {
		aJ = dS
		cV = cT
		hv = dR
		goto ad
	}
	cj = dS
	f0 = cT
	hs = L + -1
dB:
	f1 = base.F64_mul(f0, float64(10))
	dT = base.I32_trunc_sat_f64_s(base.F64_div(f1, ai))
	k7 = dT + 48
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(k7)
	cU = base.F64_sub(f1, base.F64_mul(base.F64_convert_i32_s(dT), ai))
	if base.F64_ne(cU, float64(0)) != 0 {
		goto dC
	}
	n = e
	t = l3
	o = cj + 1
	p = l5
	u = d
	h = b
	goto a
dD:
	dQ = 0
	hr = 1
	if dQ <= b6 {
		goto dE
	}
	aK = x
	X = dQ
	am = hr
	N = bc
	goto l
h:
	hq = 0
	if b6 < hq {
		goto dF
	}
	if d < 15 {
		goto ac
	}
dF:
	if dB != 0 {
		goto dv
	}
	aK = x
	X = hq
	am = 1
	N = bc
	goto l
cG:
	g9 = 2
	if d != 0 {
		goto dG
	}
	az = D
	bk = g9
	goto v
cH:
	dD = g5 & 15
	dE = g6
	fL = base.F64_div(D, float64(1e+256))
	goto cI
dG:
	ha = 0
	hb = ha - d
	kL = *(*float64)(unsafe.Add(a, uint32(hb&15<<3)+uint32(_consts[19])))
	fO = base.F64_mul(D, kL)
	hc = hb >> 4
	if hc == ha {
		az = fO
		bk = g9
		goto v
	}
	cO = fO
	dJ = hc
	dK = 17504240
	dL = 2
dH:
	if dJ&1 == 0 {
		cP = cO
		dM = dL
		goto dI
	}
	kM = *(*float64)(unsafe.Add(a, uint32(dK)))
	cP = base.F64_mul(cO, kM)
	dM = dL + 1
dI:
	hd = dJ >> 1
	if hd != 0 {
		cO = cP
		dJ = hd
		dK = dK + 8
		dL = dM
		goto dH
	}
	az = cP
	bk = dM
	goto v
w:
	ah = az
	he = bk
	aH = L
	aI = d
	goto cM
cN:
	cf = i + 5
	fQ = *(*float64)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[21])))
	if dB == 0 {
		goto dJ
	}
	hh = base.I32_trunc_sat_f64_s(ah)
	k1 = hh + 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k1)
	fR = base.F64_sub(ah, base.F64_convert_i32_s(hh))
	fS = base.F64_sub(base.F64_div(float64(0.5), fQ), bT)
	if base.F64_lt(fR, fS) == 0 {
		goto dK
	}
	n = e
	t = l3
	o = cf
	p = l5
	u = aI
	h = b
	goto a
cO:
	hg = 0
	if base.F64_lt(fP, base.F64_neg(bT)) == hg {
		goto h
	}
	av = hg
	aw = b
	ax = 0
	goto d
dJ:
	hk = base.I32_trunc_sat_f64_s(ah)
	k3 = hk + 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k3)
	fX = base.F64_mul(fQ, bT)
	bU = base.F64_sub(ah, base.F64_convert_i32_s(hk))
	if base.F64_eq(bU, float64(0)) != 0 {
		bV = bU
		ci = cf
		goto ae
	}
	if aH == 1 {
		bV = bU
		ci = cf
		goto ae
	}
	fY = bU
	ch = 5
	hl = aH
dL:
	fZ = base.F64_mul(fY, float64(10))
	hm = base.I32_trunc_sat_f64_s(fZ)
	k4 = hm + 48
	*(*uint8)(unsafe.Add(a, uint32(i+ch))) = uint8(k4)
	hn = ch + -3
	ho = ch + 1
	cS = base.F64_sub(fZ, base.F64_convert_i32_s(hm))
	if base.F64_ne(cS, float64(0)) != 0 {
		goto dM
	}
	dO = hn
dN:
	if hn != dO {
		fY = cS
		ch = ho
		hl = dO
		goto dL
	}
	bV = cS
	ci = i + ho
ae:
	if base.F64_gt(bV, base.F64_add(fX, float64(0.5))) != 0 {
		kt = ci
		goto U
	}
	if base.F64_lt(bV, base.F64_sub(float64(0.5), fX)) == 0 {
		goto dD
	}
	dP = ci + 1
dO:
	hp = dP + -1
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(dP+-2))))
	if k5 == 48 {
		dP = hp
		goto dO
	}
	n = e
	t = l3
	o = hp
	p = l5
	u = aI
	h = b
	goto a
dK:
	cQ = fR
	cg = cf
	dN = aH + -1
	cR = fS
dP:
	if base.F64_lt(base.F64_sub(float64(1), cQ), cR) != 0 {
		kt = cg
		goto U
	}
	if dN == 0 {
		goto h
	}
	fT = float64(10)
	fU = base.F64_mul(cQ, fT)
	hi = base.I32_trunc_sat_f64_s(fU)
	k2 = hi + 48
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(k2)
	hj = cg + 1
	fV = base.F64_sub(fU, base.F64_convert_i32_s(hi))
	fW = base.F64_mul(cR, fT)
	if base.F64_lt(fV, fW) == 0 {
		cQ = fV
		cg = hj
		dN = dN + -1
		cR = fW
		goto dP
	}
	n = e
	t = l3
	o = hj
	p = l5
	u = aI
	h = b
	goto a
dM:
	dO = hl
	goto dN
dE:
	if 14 < d {
		aK = x
		X = dQ
		am = hr
		N = bc
		goto l
	}
	goto ac
ad:
	f2 = base.F64_add(cV, cV)
	if base.F64_gt(f2, ai) != 0 {
		fi = aJ
		cL = d
		goto s
	}
	if base.F64_ne(f2, ai) != 0 {
		goto dQ
	}
	if hv&1 != 0 {
		fi = aJ
		cL = d
		goto s
	}
dQ:
	if uint32(aJ) <= uint32(e) {
		n = e
		t = l3
		o = aJ
		p = l5
		u = d
		h = b
		goto a
	}
	dU = aJ
dR:
	ck = dU + -1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if k8 != 48 {
		n = e
		t = l3
		o = dU
		p = l5
		u = d
		h = b
		goto a
	}
	if uint32(e) < uint32(ck) {
		dU = ck
		goto dR
	}
	n = e
	t = l3
	o = ck
	p = l5
	u = d
	h = b
	goto a
dS:
	aJ = ht
	cV = cU
	hv = dT
	goto ad
dC:
	ht = cj + 1
	hu = hs + -1
	if hu != 0 {
		cj = ht
		f0 = cU
		hs = hu
		goto dB
	}
	goto dS
dw:
	dW = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17])))
	if 288 < uint32((dW-bl+-6224)>>3+4) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17]))) = dW + 32
	dX = dW
dU:
	*(*int64)(unsafe.Add(a, uint32(dX+4))) = 8589934593
	cl = dX
	goto dx
dT:
	hw = Fn2362(m, 32)
	a = m.M
	if hw == 0 {
		aW = e
		aX = b
		goto i
	}
	dX = hw
	goto dU
dy:
	dY = 54 - do
	goto dz
cP:
	cm = x
	goto cQ
cR:
	hH = aF & 3
	if hH == 0 {
		d7 = b
		goto dV
	}
	d6 = 0
	li = *(*int32)(unsafe.Add(a, uint32(hH<<2)+uint32(_consts[20])))
	hI = Fn5203(m, b, li, d6)
	a = m.M
	if hI == d6 {
		eb = d6
		goto z
	}
	d7 = hI
dV:
	hJ = aF >> 2
	if hJ != 0 {
		goto dW
	}
	ec = d7
dX:
	if ec != 0 {
		E = X
		aL = ec
		goto aa
	}
	I = X
	J = 0
	goto c
x:
	bm = d5
	goto cU
cT:
	lc = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = d1
	d2 = hz
	d3 = lc + 6160
dY:
	if d2&1 != 0 {
		goto dZ
	}
	d4 = Y
d0:
	hD = d2 >> 1
	if hD != 0 {
		Y = d4
		d2 = hD
		d3 = d3 + 4
		goto dY
	}
	d5 = d4
	goto x
dZ:
	ld = *(*int32)(unsafe.Add(a, uint32(d3)))
	hA = Fn5205(m, Y, ld)
	a = m.M
	if Y == 0 {
		goto af
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if hB < 8 {
		goto d1
	}
	Fn2365(m, Y)
	a = m.M
af:
	if hA != 0 {
		d4 = hA
		goto d0
	}
	d5 = 0
	goto x
d1:
	le = *(*int32)(unsafe.Add(a, _consts[3]))
	hC = le + hB<<2
	lf = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = lf
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[16]))) = Y
	goto af
cV:
	lg = *(*int32)(unsafe.Add(a, _consts[3]))
	hG = lg + hF<<2
	lh = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lh
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[16]))) = b
	goto cW
cX:
	bI = bm
	fb = 0
	goto dt
z:
	ec = eb
	goto dX
dW:
	lj = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = d7
	d8 = hJ
	d9 = lj + 6160
d2:
	if d8&1 != 0 {
		goto d3
	}
	ea = Z
d4:
	hN = d8 >> 1
	if hN != 0 {
		Z = ea
		d8 = hN
		d9 = d9 + 4
		goto d2
	}
	eb = ea
	goto z
d3:
	lk = *(*int32)(unsafe.Add(a, uint32(d9)))
	hK = Fn5205(m, Z, lk)
	a = m.M
	if Z == 0 {
		goto ag
	}
	hL = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if hL < 8 {
		goto d5
	}
	Fn2365(m, Z)
	a = m.M
ag:
	if hK != 0 {
		ea = hK
		goto d4
	}
	eb = 0
	goto z
d5:
	ll = *(*int32)(unsafe.Add(a, _consts[3]))
	hM = ll + hL<<2
	lm = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(Z))) = lm
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[16]))) = Z
	goto ag
cY:
	ee = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	if 288 < uint32((ee-bn+-6224)>>3+4) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17]))) = ee + 32
	ef = ee
d7:
	*(*int64)(unsafe.Add(a, uint32(ef+4))) = 8589934593
	aM = ef
	goto cZ
d6:
	hO = Fn2362(m, 32)
	a = m.M
	if hO == 0 {
		I = E
		J = aL
		goto c
	}
	ef = hO
	goto d7
y:
	em = el
	goto c3
c2:
	lq = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = eh
	ei = hR
	ej = lq + 6160
d8:
	if ei&1 != 0 {
		goto d9
	}
	ek = aa
ea:
	hV = ei >> 1
	if hV != 0 {
		aa = ek
		ei = hV
		ej = ej + 4
		goto d8
	}
	el = ek
	goto y
d9:
	lr = *(*int32)(unsafe.Add(a, uint32(ej)))
	hS = Fn5205(m, aa, lr)
	a = m.M
	if aa == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hT < 8 {
		goto eb
	}
	Fn2365(m, aa)
	a = m.M
ah:
	if hS != 0 {
		ek = hS
		goto ea
	}
	el = 0
	goto y
eb:
	ls = *(*int32)(unsafe.Add(a, _consts[3]))
	hU = ls + hT<<2
	lt = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[16]))) = aa
	goto ah
ab:
	h5 = es + ap
	if h5 < 1 {
		c = bo
		goto ec
	}
	h6 = Fn5206(m, bo, h5)
	a = m.M
	if h6 == 0 {
		I = E
		J = ab
		goto c
	}
	c = h6
ec:
	if uint32(ak) < 23 {
		goto n
	}
	h7 = 16
	et = *(*int32)(unsafe.Add(a, uint32(ab+h7)))
	h8 = c + h7
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if et != h9 {
		goto ed
	}
	cn = et << 2
ee:
	ia = *(*int32)(unsafe.Add(a, uint32(ab+cn+16)))
	ib = *(*int32)(unsafe.Add(a, uint32(h8+cn)))
	if ia == ib {
		goto ef
	}
	if uint32(ib) <= uint32(ia) {
		goto n
	}
eg:
	eu = 0
	co = Fn5203(m, ab, 10, eu)
	a = m.M
	if co == eu {
		aT = E
		aU = c
		aV = eu
		goto j
	}
	id = d + -1
	if am != 0 {
		k = E
		y = id
		g = co
		aq = bj
		goto A
	}
	ie = 0
	ig = Fn5203(m, E, 10, ie)
	a = m.M
	if ig != 0 {
		k = ig
		y = id
		g = co
		aq = bj
		goto A
	}
	w = 0
	B = co
	C = c
	s = ie
	goto e
c4:
	en = hX
	goto c5
c6:
	aO = br << 16
	goto c7
c8:
	eo = en | 8
	goto c9
da:
	aP = aO << 8
	goto db
dc:
	ep = eo | 4
	goto dd
de:
	aQ = aP << 4
	goto df
dg:
	eq = ep | 2
	goto dh
di:
	er = aQ << 2
	goto dj
dk:
	hZ = 1073741824
	goto dl
dm:
	h0 = eq
	goto dn
do:
	h2 = ap
	goto dp
A:
	if 0 < aq {
		goto eh
	}
	switch al + -3 {
	case 0, 2:
		goto ei
	default:
	}
eh:
	if am == 0 {
		goto ej
	}
	io = 1
	if io < aq {
		goto ek
	}
	ip = io
el:
	bs = e
	z = g
	ew = ip + -1
em:
	iq = 16
	ir = *(*int32)(unsafe.Add(a, uint32(z+iq)))
	is = *(*int32)(unsafe.Add(a, uint32(c+iq)))
	if ir < is {
		bx = 0
		goto o
	}
	it = 20
	F = z + it
	bt = is + -1
	iu = bt << 2
	ex = F + iu
	iv = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = c + it
	ez = ey + iu
	lz = *(*int32)(unsafe.Add(a, uint32(ez)))
	iw = lz + 1
	cq = base.I32_div_u_s(iv, iw)
	if uint32(iv) < uint32(iw) {
		bv = ir
		bw = bt
		goto ai
	}
	fu = 0
	cr = F
	eA = ey
	fv = fu
	fw = fu
en:
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(eA))))
	fx = kC*base.I64_extend_i32_u(cq) + fw
	fy = kB - (fv + fx&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cr))) = uint32(fy)
	ix = 4
	fz = 32
	iy = eA + ix
	if uint32(iy) <= uint32(ez) {
		cr = cr + ix
		eA = iy
		fv = int64(uint64(fy)>>(uint(fz)%64)) & 1
		fw = int64(uint64(fx) >> (uint(fz) % 64))
		goto en
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ex)))
	if lA == 0 {
		goto eo
	}
	lB = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bv = lB
	bw = bt
ai:
	iC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv != iC {
		goto ep
	}
	iD = bv << 2
	iE = F + iD
	eD = iD + c + 16
eq:
	eE = iE + -4
	iF = *(*int32)(unsafe.Add(a, uint32(eE)))
	iG = *(*int32)(unsafe.Add(a, uint32(eD)))
	if iF == iG {
		goto er
	}
	if uint32(iG) <= uint32(iF) {
		goto B
	}
	bx = cq
o:
	iO = bx + 48
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(iO)
	lF = *(*int32)(unsafe.Add(a, uint32(z+20)))
	if lF != 0 {
		goto aj
	}
	lG = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if 2 <= lG {
		goto aj
	}
	fd = bs + 1
	fe = k
	ff = y
	fg = z
	bJ = c
	fh = 0
	goto V
n:
	k = E
	y = d
	g = ab
	aq = L
	goto A
ed:
	if -1 < et-h9 {
		goto n
	}
	goto eg
ef:
	ic = cn + -4
	if uint32(ab+ic+20) <= uint32(ab+20) {
		goto n
	}
	cn = ic
	goto ee
ei:
	if aq <= -1 {
		av = k
		aw = g
		ax = c
		goto d
	}
	ih = 0
	ac = Fn5203(m, c, 5, ih)
	a = m.M
	if ac == ih {
		I = k
		J = g
		goto c
	}
	ii = 16
	ev = *(*int32)(unsafe.Add(a, uint32(g+ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(ac+ii)))
	if ev != ij {
		goto es
	}
	cp = ev << 2
et:
	ik = 16
	il = *(*int32)(unsafe.Add(a, uint32(g+cp+ik)))
	im = *(*int32)(unsafe.Add(a, uint32(ac+cp+ik)))
	if il == im {
		goto eu
	}
	if uint32(il) < uint32(im) {
		av = k
		aw = g
		ax = ac
		goto d
	}
	cH = k
	cI = y
	cJ = g
	cK = ac
	goto k
es:
	if ev-ij < 1 {
		av = k
		aw = g
		ax = ac
		goto d
	}
	cH = k
	cI = y
	cJ = g
	cK = ac
	goto k
eu:
	in = cp + -4
	if uint32(g+in+20) <= uint32(g+20) {
		av = k
		aw = g
		ax = ac
		goto d
	}
	cp = in
	goto et
ak:
	kd = 0
	w = kd
	B = kc
	C = c
	s = kd
	goto e
p:
	cC = cB
ev:
	fa = cC + -1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if kb != 57 {
		goto ew
	}
	if fa != e {
		cC = fa
		goto ev
	}
	l7 = 49
	*(*uint8)(unsafe.Add(a, uint32(i+4))) = uint8(l7)
	Q = i + 5
	R = bF
	S = y + 1
	T = bG
	U = c
	V = bH
	goto b
C:
	l6 = 57
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(l6)
	bF = l
	bG = e9
	bH = r
	cB = A + 1
	goto p
f:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(au)
	Q = A + 1
	R = l
	S = y
	T = at
	U = c
	V = r
	goto b
D:
	if v == 57 {
		e9 = H
		goto C
	}
	at = H
	au = O + 49
	goto f
ex:
	if e4-jS <= 0 {
		at = H
		au = v
		goto f
	}
	goto D
al:
	P = Fn5206(m, j2, 1)
	a = m.M
	if P == 0 {
		aT = aR
		aU = c
		aV = aS
		goto j
	}
	j4 = 16
	e7 = *(*int32)(unsafe.Add(a, uint32(P+j4)))
	j5 = c + j4
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	if e7 != j6 {
		goto ey
	}
	cA = e7 << 2
ez:
	j7 = *(*int32)(unsafe.Add(a, uint32(P+cA+16)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j5+cA)))
	if j7 == j8 {
		goto eA
	}
	if uint32(j8) <= uint32(j7) {
		bF = aR
		bG = P
		bH = aS
		cB = bE
		goto p
	}
am:
	e8 = bE + 1
eB:
	ka = e8 + -1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e8+-2))))
	if lZ == 48 {
		e8 = ka
		goto eB
	}
	Q = ka
	R = aR
	S = y
	T = P
	U = c
	V = aS
	goto b
ej:
	iQ = es + dZ
	if 1 <= iQ {
		goto eC
	}
	ad = k
eD:
	if bq != 0 {
		i4 = ad
		goto an
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if 7 < ar {
		goto eE
	}
	lH = 0
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	iS = ct + ar<<2
	eK = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[16])))
	if eK == lH {
		goto eF
	}
	lI = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[16]))) = lI
	eM = eK
eG:
	*(*int64)(unsafe.Add(a, uint32(eM+12))) = 0
	cv = eM
eH:
	if cv != 0 {
		goto eI
	}
	w = 0
	B = g
	C = c
	s = ad
	goto e
ek:
	ip = aq
	goto el
eJ:
	aR = k
	j2 = z
	j3 = iO
	aS = 0
	bE = bs + 1
	goto al
eo:
	iz = ex + -4
	if uint32(F) < uint32(iz) {
		goto eK
	}
	bu = bt
ao:
	*(*int32)(unsafe.Add(a, uint32(z+16))) = bu
	bv = bu
	bw = bu
	goto ai
eK:
	eB = bt
	eC = iz
eL:
	lC = *(*int32)(unsafe.Add(a, uint32(eC)))
	if lC != 0 {
		bu = eB
		goto ao
	}
	iA = eB + -1
	iB = eC + -4
	if uint32(F) < uint32(iB) {
		eB = iA
		eC = iB
		goto eL
	}
	bu = iA
	goto ao
B:
	cs = F
	eF = ey
	fA = 0
eM:
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(cs))))
	kE = int64(*(*uint32)(unsafe.Add(a, uint32(eF))))
	fB = kD - (fA + kE)
	*(*uint32)(unsafe.Add(a, uint32(cs))) = uint32(fB)
	iH = 4
	iI = eF + iH
	if uint32(iI) <= uint32(ez) {
		cs = cs + iH
		eF = iI
		fA = int64(uint64(fB)>>32) & 1
		goto eM
	}
	iJ = cq + 1
	iK = F + bw<<2
	lD = *(*int32)(unsafe.Add(a, uint32(iK)))
	if lD != 0 {
		bx = iJ
		goto o
	}
	iL = iK + -4
	if uint32(iL) <= uint32(F) {
		eI = bw
		goto ap
	}
	eG = iL
	eH = bw
eN:
	lE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if lE != 0 {
		eI = eH
		goto ap
	}
	iM = eH + -1
	iN = eG + -4
	if uint32(F) < uint32(iN) {
		eG = iN
		eH = iM
		goto eN
	}
	eI = iM
ap:
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eI
	bx = iJ
	goto o
ep:
	if bv-iC < 0 {
		bx = cq
		goto o
	}
	goto B
er:
	if uint32(F) < uint32(eE) {
		iE = eE
		eD = eD + -4
		goto eq
	}
	goto B
aj:
	if ew == 0 {
		goto eJ
	}
	eJ = 0
	iP = Fn5203(m, z, 10, eJ)
	a = m.M
	if iP == eJ {
		aT = k
		aU = c
		aV = eJ
		goto j
	}
	bs = bs + 1
	z = iP
	ew = ew + -1
	goto em
eC:
	iR = Fn5206(m, k, iQ)
	a = m.M
	if iR == 0 {
		kc = g
		goto ak
	}
	ad = iR
	goto eD
an:
	i5 = 1
	i6 = j & i5
	l = i4
	f = g
	r = ad
	A = e
	eN = i5
eO:
	i7 = 16
	i8 = *(*int32)(unsafe.Add(a, uint32(f+i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(c+i7)))
	if i8 < i9 {
		O = 0
		goto q
	}
	ja = 20
	G = f + ja
	by = i9 + -1
	jb = by << 2
	eO = G + jb
	jc = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = c + ja
	eQ = eP + jb
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	jd = lK + 1
	cw = base.I32_div_u_s(jc, jd)
	if uint32(jc) < uint32(jd) {
		bA = i8
		bB = by
		goto aq
	}
	fC = 0
	cx = G
	eR = eP
	fD = fC
	fE = fC
eP:
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(cx))))
	kG = int64(*(*uint32)(unsafe.Add(a, uint32(eR))))
	fF = kG*base.I64_extend_i32_u(cw) + fE
	fG = kF - (fD + fF&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cx))) = uint32(fG)
	je = 4
	fH = 32
	jf = eR + je
	if uint32(jf) <= uint32(eQ) {
		cx = cx + je
		eR = jf
		fD = int64(uint64(fG)>>(uint(fH)%64)) & 1
		fE = int64(uint64(fF) >> (uint(fH) % 64))
		goto eP
	}
	lL = *(*int32)(unsafe.Add(a, uint32(eO)))
	if lL == 0 {
		goto eQ
	}
	lM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bA = lM
	bB = by
aq:
	jj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bA != jj {
		goto eR
	}
	jk = bA << 2
	jl = G + jk
	eU = jk + c + 16
eS:
	eV = jl + -4
	jm = *(*int32)(unsafe.Add(a, uint32(eV)))
	jn = *(*int32)(unsafe.Add(a, uint32(eU)))
	if jm == jn {
		goto eT
	}
	if uint32(jn) <= uint32(jm) {
		goto E
	}
	O = cw
q:
	jv = 16
	jw = f + jv
	lQ = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(r+jv)))
	jy = lQ - jx
	if jy != 0 {
		bC = jy
		goto ar
	}
	jz = f + 20
	jA = jx << 2
	jB = jz + jA
	e0 = r + jA + 16
eU:
	e1 = jB + -4
	jC = *(*int32)(unsafe.Add(a, uint32(e1)))
	jD = *(*int32)(unsafe.Add(a, uint32(e0)))
	if jC == jD {
		goto eV
	}
	if uint32(jC) < uint32(jD) {
		goto eW
	}
	jE = 1
eX:
	bC = jE
ar:
	ae = Fn5207(m, c, l)
	a = m.M
	if ae == 0 {
		w = l
		B = f
		C = c
		s = r
		goto e
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if lR == 0 {
		goto eY
	}
	as = 1
F:
	jN = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if jN < 8 {
		goto eZ
	}
	Fn2365(m, ae)
	a = m.M
e0:
	v = O + 48
	lV = base.B2i32(al == 1)
	if al == 1 {
		goto as
	}
	if as|i6 != 0 {
		goto as
	}
	if v == 57 {
		e9 = f
		goto C
	}
	if 0 < bC {
		goto e1
	}
	jP = v
e2:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(jP)
	Q = A + 1
	R = l
	S = y
	T = f
	U = c
	V = r
	goto b
eI:
	lJ = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	i1 = lJ<<2 + 8
	if i1 == 0 {
		goto e3
	}
	i2 = 12
	base.MemoryCopy(m, cv+i2, ad+i2, i1)
e3:
	i3 = Fn5206(m, cv, 1)
	a = m.M
	if i3 != 0 {
		i4 = i3
		goto an
	}
	w = 0
	B = g
	C = c
	s = ad
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = i0
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = ar
	eM = cu
	goto eG
au:
	iZ = Fn2362(m, iX&-8)
	a = m.M
	if iZ != 0 {
		i0 = iY
		cu = iZ
		goto at
	}
	cv = 0
	goto eH
eE:
	iX = int32(int64(int32(4)<<(uint(ar)%32)) + int64(int32(24)))
	iY = int32(1) << (uint(ar) % 32)
	goto au
eF:
	iT = int32(1) << (uint(ar) % 32)
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[17])))
	iU = 3
	iV = int32(int64(int32(4)<<(uint(ar)%32)) + int64(int32(24)))
	iW = int32(uint32(iV) >> (uint(iU) % 32))
	if 288 < uint32((eL-ct+-6224)>>(uint(iU)%32)+iW) {
		iX = iV
		iY = iT
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[17]))) = eL + iW<<3
	i0 = iT
	cu = eL
	goto at
eQ:
	jg = eO + -4
	if uint32(G) < uint32(jg) {
		goto e4
	}
	bz = by
av:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bz
	bA = bz
	bB = bz
	goto aq
e4:
	eS = by
	eT = jg
e5:
	lN = *(*int32)(unsafe.Add(a, uint32(eT)))
	if lN != 0 {
		bz = eS
		goto av
	}
	jh = eS + -1
	ji = eT + -4
	if uint32(G) < uint32(ji) {
		eS = jh
		eT = ji
		goto e5
	}
	bz = jh
	goto av
E:
	cy = G
	eW = eP
	fI = 0
e6:
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(cy))))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(eW))))
	fJ = kH - (fI + kI)
	*(*uint32)(unsafe.Add(a, uint32(cy))) = uint32(fJ)
	jo = 4
	jp = eW + jo
	if uint32(jp) <= uint32(eQ) {
		cy = cy + jo
		eW = jp
		fI = int64(uint64(fJ)>>32) & 1
		goto e6
	}
	jq = cw + 1
	jr = G + bB<<2
	lO = *(*int32)(unsafe.Add(a, uint32(jr)))
	if lO != 0 {
		O = jq
		goto q
	}
	js = jr + -4
	if uint32(js) <= uint32(G) {
		eZ = bB
		goto aw
	}
	eX = js
	eY = bB
e7:
	lP = *(*int32)(unsafe.Add(a, uint32(eX)))
	if lP != 0 {
		eZ = eY
		goto aw
	}
	jt = eY + -1
	ju = eX + -4
	if uint32(G) < uint32(ju) {
		eX = ju
		eY = jt
		goto e7
	}
	eZ = jt
aw:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = eZ
	O = jq
	goto q
eR:
	if bA-jj < 0 {
		O = cw
		goto q
	}
	goto E
eT:
	if uint32(G) < uint32(eV) {
		jl = eV
		eU = eU + -4
		goto eS
	}
	goto E
e8:
	bC = 0
	goto ar
eV:
	if uint32(jz) < uint32(e1) {
		jB = e1
		e0 = e0 + -4
		goto eU
	}
	goto e8
eW:
	jE = -1
	goto eX
eY:
	lS = *(*int32)(unsafe.Add(a, uint32(jw)))
	jF = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	jG = lS - jF
	if jG != 0 {
		as = jG
		goto F
	}
	jH = f + 20
	jI = jF << 2
	jJ = jH + jI
	e2 = ae + jI + 16
e9:
	e3 = jJ + -4
	jK = *(*int32)(unsafe.Add(a, uint32(e3)))
	jL = *(*int32)(unsafe.Add(a, uint32(e2)))
	if jK == jL {
		goto fa
	}
	if uint32(jK) < uint32(jL) {
		goto fb
	}
	jM = 1
fc:
	as = jM
	goto F
fd:
	as = 0
	goto F
fa:
	if uint32(jH) < uint32(e3) {
		jJ = e3
		e2 = e2 + -4
		goto e9
	}
	goto fd
fb:
	jM = -1
	goto fc
eZ:
	lT = *(*int32)(unsafe.Add(a, _consts[3]))
	jO = lT + jN<<2
	lU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = lU
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[16]))) = ae
	goto e0
as:
	if bC < 0 {
		goto fe
	}
	if al == 1 {
		goto ax
	}
	if bC|i6 != 0 {
		goto ax
	}
fe:
	lW = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if lW != 0 {
		goto ff
	}
	if as < 1 {
		at = f
		au = v
		goto f
	}
	lX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if 1 < lX {
		goto ay
	}
	at = f
	au = v
	goto f
e1:
	jP = O + 49
	goto e2
ax:
	if as < 1 {
		goto fg
	}
	if v == 57 {
		e9 = f
		goto C
	}
	lY = O + 49
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(lY)
	Q = A + 1
	R = l
	S = y
	T = f
	U = c
	V = r
	goto b
ay:
	H = Fn5206(m, f, 1)
	a = m.M
	if H == 0 {
		aT = l
		aU = c
		aV = r
		goto j
	}
	jQ = 16
	e4 = *(*int32)(unsafe.Add(a, uint32(H+jQ)))
	jR = c + jQ
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	if e4 != jS {
		goto ex
	}
	cz = e4 << 2
fh:
	jT = *(*int32)(unsafe.Add(a, uint32(H+cz+16)))
	jU = *(*int32)(unsafe.Add(a, uint32(jR+cz)))
	if jT == jU {
		goto fi
	}
	if uint32(jU) <= uint32(jT) {
		goto D
	}
	at = H
	au = v
	goto f
ff:
	if as < 1 {
		at = f
		au = v
		goto f
	}
	goto ay
fj:
	if O&1 == 0 {
		at = H
		au = v
		goto f
	}
	goto D
fi:
	jV = cz + -4
	if uint32(H+20) < uint32(H+jV+20) {
		cz = jV
		goto fh
	}
	goto fj
fg:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(v)
	jW = A + 1
	if eN == aq {
		aR = l
		j2 = f
		j3 = v
		aS = r
		bE = jW
		goto al
	}
	jX = 0
	bD = Fn5203(m, f, 10, jX)
	a = m.M
	if bD == jX {
		aT = l
		aU = c
		aV = r
		goto j
	}
	if r != l {
		goto fk
	}
	jY = 0
	e5 = Fn5203(m, l, 10, jY)
	a = m.M
	if e5 == jY {
		kc = bD
		goto ak
	}
	j0 = e5
	j1 = e5
fl:
	l = j0
	f = bD
	r = j1
	A = jW
	eN = eN + 1
	goto eO
fk:
	e6 = Fn5203(m, r, 10, 0)
	a = m.M
	if e6 == 0 {
		w = l
		B = bD
		C = c
		s = 0
		goto e
	}
	jZ = Fn5203(m, l, 10, 0)
	a = m.M
	if jZ != 0 {
		j0 = jZ
		j1 = e6
		goto fl
	}
	w = 0
	B = bD
	C = c
	s = e6
	goto e
ey:
	if 0 < e7-j6 {
		bF = aR
		bG = P
		bH = aS
		cB = bE
		goto p
	}
	goto am
fm:
	if j3&1 != 0 {
		bF = aR
		bG = P
		bH = aS
		cB = bE
		goto p
	}
	goto am
eA:
	j9 = cA + -4
	if uint32(P+20) < uint32(P+j9+20) {
		cA = j9
		goto ez
	}
	goto fm
ew:
	l8 = kb + 1
	*(*uint8)(unsafe.Add(a, uint32(cC+-1))) = uint8(l8)
	Q = cC
	R = bF
	S = y
	T = bG
	U = c
	V = bH
	goto b
dq:
	l9 = *(*int32)(unsafe.Add(a, _consts[3]))
	kf = l9 + ke<<2
	ma = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(C))) = ma
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[16]))) = C
	goto dr
ds:
	mb = *(*int32)(unsafe.Add(a, _consts[3]))
	kh = mb + kg<<2
	mc = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(s))) = mc
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[16]))) = s
	I = w
	J = B
	goto c
du:
	md = *(*int32)(unsafe.Add(a, _consts[3]))
	kj = md + ki<<2
	me = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(bI))) = me
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[16]))) = bI
	aW = e
	aX = fb
	goto i
bf:
	mf = *(*int32)(unsafe.Add(a, _consts[3]))
	kl = mf + kk<<2
	mg = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(aY))) = mg
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[16]))) = aY
	aZ = cD
	goto S
bg:
	cE = aZ + -4
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = int32(1) << (uint(cF) % 32)
	if !(cF < 8) {
		Fn2365(m, cE)
		a = m.M
		return 0
	}
	mh = 0
	mi = *(*int32)(unsafe.Add(a, _consts[3]))
	km = mi + cF<<2
	mj = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(cE))) = mj
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[16]))) = cE
	bR = mh
	goto g
cu:
	fc = 0
	if base.F64_le(D, base.F64_mul(ai, float64(5))) == fc {
		cH = cG
		cI = d
		cJ = b
		cK = fc
		goto k
	}
	av = cG
	aw = b
	ax = fc
	goto d
cs:
	ml = *(*int32)(unsafe.Add(a, _consts[3]))
	ko = ml + kn<<2
	mm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mm
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[16]))) = bJ
	bK = e
	bL = l3
	bM = fd
	bN = l5
	af = fe
	bO = ff
	bP = fg
	ag = fh
	goto t
cq:
	mn = *(*int32)(unsafe.Add(a, _consts[3]))
	kq = mn + kp<<2
	mo = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(ag))) = mo
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[16]))) = ag
	goto u
cr:
	mp = *(*int32)(unsafe.Add(a, _consts[3]))
	ks = mp + kr<<2
	mq = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(af))) = mq
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[16]))) = af
	n = bK
	t = bL
	o = bM
	p = bN
	u = bO
	h = bP
	goto a
cp:
	kw = 1
	mt = kv + kw
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(mt)
	n = e
	t = l3
	o = a0 + kw
	p = l5
	u = cL
	h = b
	goto a
cn:
	mu = *(*int32)(unsafe.Add(a, _consts[3]))
	ky = mu + kx<<2
	mv = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(h))) = mv
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[16]))) = h
	goto T
aL:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a1 + 5
	return fl
aF:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a2 + 7
	return fo
aE:
	*(*int32)(unsafe.Add(a, uint32(l5))) = fr
	return fs
}
func Fn6801(m *base.Module, l0 int32, l1 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) {
	e := m.M
	var ab, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int64
	var v, mY, ac, mZ, ad, m0, a, ae, af, b, ag, ah, c, ai, aj, d int64
	var ak, m1, al, m2, am, m3, an, ao, ap, aq, ar, m4, as, m5, at, m6 int64
	var au, av, aw, ax, ay, az, m7, aA, m8, aB, m9, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int64
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int64
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int64
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li int64
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly int64
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l7, l8, l9, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, mt, mu, mv, mw, mx, my, mz, w, mA, mB, mC, mD, mE, mF, mG int64
	var mH, na, mI, nb, nc, mJ, nd, ne, mK, nf, ng, mL, nh, ni, nj, nk int64
	var nl, nm, mM, nn, no, mN, np, nq, mO, nr, ns, mP, nt, nu, nv, nw int64
	var mQ, mR, mS, mT, mU, mV, mW, x, y, mX, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa int32
	ab = 0
	mQ = 64
	f = *(*int64)(unsafe.Add(e, uint32(l6+mQ)))
	mR = 72
	g = *(*int64)(unsafe.Add(e, uint32(l6+mR)))
	mS = 104
	h = *(*int64)(unsafe.Add(e, uint32(l6+mS)))
	mT = 96
	i = *(*int64)(unsafe.Add(e, uint32(l6+mT)))
	mU = 88
	j = *(*int64)(unsafe.Add(e, uint32(l6+mU)))
	mV = 80
	k = *(*int64)(unsafe.Add(e, uint32(l6+mV)))
	mW = 120
	l = *(*int64)(unsafe.Add(e, uint32(l6+mW)))
	x = 24
	n = *(*int64)(unsafe.Add(e, uint32(l6+x)))
	y = 16
	o = *(*int64)(unsafe.Add(e, uint32(l6+y)))
	mX = 112
	p = *(*int64)(unsafe.Add(e, uint32(l6+mX)))
	z = 8
	q = *(*int64)(unsafe.Add(e, uint32(l6+z)))
	A = 56
	r = *(*int64)(unsafe.Add(e, uint32(l6+A)))
	B = 48
	s = *(*int64)(unsafe.Add(e, uint32(l6+B)))
	C = 40
	t = *(*int64)(unsafe.Add(e, uint32(l6+C)))
	D = 32
	u = *(*int64)(unsafe.Add(e, uint32(l6+D)))
	v = *(*int64)(unsafe.Add(e, uint32(l6)))
	base.MemoryCopy(m, l0, l1, int32(128))
	E = l0 + x
	F = l0 + mU
	mY = *(*int64)(unsafe.Add(e, uint32(F)))
	G = l0 + A
	ac = *(*int64)(unsafe.Add(e, uint32(G)))
	mZ = *(*int64)(unsafe.Add(e, uint32(E)))
	ad = s + (ac + mZ)
	H = l0 + mW
	m0 = *(*int64)(unsafe.Add(e, uint32(H)))
	a = 32
	ae = base.I64_rotl(ad^(m0^(ab-base.I64_extend_i32_u(l3))), a)
	af = mY + ae
	b = 40
	ag = base.I64_rotl(af^ac, b)
	ah = r + (ag + ad)
	c = 48
	ai = base.I64_rotl(ah^ae, c)
	aj = ai + af
	d = 1
	ak = base.I64_rotl(aj^ag, d)
	I = l0 + mV
	m1 = *(*int64)(unsafe.Add(e, uint32(I)))
	J = l0 + B
	al = *(*int64)(unsafe.Add(e, uint32(J)))
	K = l0 + y
	m2 = *(*int64)(unsafe.Add(e, uint32(K)))
	am = u + (al + m2)
	L = l0 + mX
	m3 = *(*int64)(unsafe.Add(e, uint32(L)))
	an = base.I64_rotl(am^(m3^(ab-base.I64_extend_i32_u(l2))), a)
	ao = m1 + an
	ap = base.I64_rotl(ao^al, b)
	aq = t + (ap + am)
	ar = i + (ak + aq)
	N = l0 + mR
	m4 = *(*int64)(unsafe.Add(e, uint32(N)))
	O = l0 + C
	as = *(*int64)(unsafe.Add(e, uint32(O)))
	P = l0 + z
	m5 = *(*int64)(unsafe.Add(e, uint32(P)))
	at = o + (as + m5)
	Q = l0 + mS
	m6 = *(*int64)(unsafe.Add(e, uint32(Q)))
	au = base.I64_rotl(at^(m6^l5), a)
	av = m4 + au
	aw = base.I64_rotl(av^as, b)
	ax = n + (aw + at)
	ay = base.I64_rotl(ax^au, c)
	az = base.I64_rotl(ar^ay, a)
	R = l0 + mQ
	m7 = *(*int64)(unsafe.Add(e, uint32(R)))
	S = l0 + D
	aA = *(*int64)(unsafe.Add(e, uint32(S)))
	m8 = *(*int64)(unsafe.Add(e, uint32(l0)))
	aB = v + (aA + m8)
	T = l0 + mT
	m9 = *(*int64)(unsafe.Add(e, uint32(T)))
	aC = base.I64_rotl(aB^(m9^l4), a)
	aD = m7 + aC
	aE = base.I64_rotl(aD^aA, b)
	aF = q + (aE + aB)
	aG = base.I64_rotl(aF^aC, c)
	aH = aG + aD
	aI = az + aH
	aJ = base.I64_rotl(aI^ak, b)
	aK = h + (aJ + ar)
	aL = base.I64_rotl(aK^az, c)
	aM = aL + aI
	aN = base.I64_rotl(aM^aJ, d)
	aO = base.I64_rotl(aH^aE, d)
	aP = p + (ah + aO)
	aQ = base.I64_rotl(aq^an, c)
	aR = base.I64_rotl(aP^aQ, a)
	aS = ay + av
	aT = aR + aS
	aU = base.I64_rotl(aT^aO, b)
	aV = l + (aU + aP)
	aW = h + (aN + aV)
	aX = base.I64_rotl(aS^aw, d)
	aY = f + (aX + aF)
	aZ = base.I64_rotl(aY^ai, a)
	a0 = aQ + ao
	a1 = aZ + a0
	a2 = base.I64_rotl(a1^aX, b)
	a3 = g + (a2 + aY)
	a4 = base.I64_rotl(a3^aZ, c)
	a5 = base.I64_rotl(aW^a4, a)
	a6 = base.I64_rotl(a0^ap, d)
	a7 = k + (a6 + ax)
	a8 = base.I64_rotl(a7^aG, a)
	a9 = a8 + aj
	ba = base.I64_rotl(a9^a6, b)
	bb = j + (ba + a7)
	bc = base.I64_rotl(bb^a8, c)
	bd = bc + a9
	be = a5 + bd
	bf = base.I64_rotl(be^aN, b)
	bg = s + (bf + aW)
	bh = base.I64_rotl(bg^a5, c)
	bi = bh + be
	bj = base.I64_rotl(bi^bf, d)
	bk = base.I64_rotl(bd^ba, d)
	bl = g + (bk + aK)
	bm = base.I64_rotl(aV^aR, c)
	bn = base.I64_rotl(bl^bm, a)
	bo = a4 + a1
	bp = bn + bo
	bq = base.I64_rotl(bp^bk, b)
	br = l + (bq + bl)
	bs = j + (bj + br)
	bt = base.I64_rotl(bo^a2, d)
	bu = u + (bt + bb)
	bv = base.I64_rotl(bu^aL, a)
	bw = bm + aT
	bx = bv + bw
	by = base.I64_rotl(bx^bt, b)
	bz = f + (by + bu)
	bA = base.I64_rotl(bz^bv, c)
	bB = base.I64_rotl(bs^bA, a)
	bC = base.I64_rotl(bw^aU, d)
	bD = p + (bC + a3)
	bE = base.I64_rotl(bD^bc, a)
	bF = bE + aM
	bG = base.I64_rotl(bF^bC, b)
	bH = k + (bG + bD)
	bI = base.I64_rotl(bH^bE, c)
	bJ = bI + bF
	bK = bB + bJ
	bL = base.I64_rotl(bK^bj, b)
	bM = r + (bL + bs)
	bN = base.I64_rotl(bM^bB, c)
	bO = bN + bK
	bP = base.I64_rotl(bO^bL, d)
	bQ = base.I64_rotl(bJ^bG, d)
	bR = t + (bg + bQ)
	bS = base.I64_rotl(br^bn, c)
	bT = base.I64_rotl(bR^bS, a)
	bU = bA + bx
	bV = bT + bU
	bW = base.I64_rotl(bV^bQ, b)
	bX = n + (bW + bR)
	bY = l + (bP + bX)
	bZ = base.I64_rotl(bU^by, d)
	b0 = q + (bZ + bH)
	b1 = base.I64_rotl(b0^bh, a)
	b2 = bS + bp
	b3 = b1 + b2
	b4 = base.I64_rotl(b3^bZ, b)
	b5 = i + (b4 + b0)
	b6 = base.I64_rotl(b5^b1, c)
	b7 = base.I64_rotl(bY^b6, a)
	b8 = base.I64_rotl(b2^bq, d)
	b9 = v + (b8 + bz)
	ca = base.I64_rotl(b9^bI, a)
	cb = ca + bi
	cc = base.I64_rotl(cb^b8, b)
	cd = o + (cc + b9)
	ce = base.I64_rotl(cd^ca, c)
	cf = ce + cb
	cg = b7 + cf
	ch = base.I64_rotl(cg^bP, b)
	ci = h + (ch + bY)
	cj = base.I64_rotl(bX^bT, c)
	ck = cj + bV
	cl = base.I64_rotl(ck^bW, d)
	cm = j + (cl + b5)
	cn = base.I64_rotl(cm^ce, a)
	co = cn + bO
	cp = base.I64_rotl(co^cl, b)
	cq = f + (cp + cm)
	cr = base.I64_rotl(cq^cn, c)
	cs = cr + co
	ct = base.I64_rotl(cs^cp, d)
	cu = g + (ci + ct)
	cv = base.I64_rotl(cf^cc, d)
	cw = t + (cv + bM)
	cx = base.I64_rotl(cw^cj, a)
	cy = b6 + b3
	cz = cx + cy
	cA = base.I64_rotl(cz^cv, b)
	cB = o + (cA + cw)
	cC = base.I64_rotl(cB^cx, c)
	cD = base.I64_rotl(cu^cC, a)
	cE = base.I64_rotl(cy^b4, d)
	cF = i + (cE + cd)
	cG = base.I64_rotl(cF^bN, a)
	cH = cG + ck
	cI = base.I64_rotl(cH^cE, b)
	cJ = v + (cI + cF)
	cK = base.I64_rotl(cJ^cG, c)
	cL = cK + cH
	cM = cD + cL
	cN = base.I64_rotl(cM^ct, b)
	cO = u + (cN + cu)
	cP = base.I64_rotl(cO^cD, c)
	cQ = cP + cM
	cR = base.I64_rotl(cQ^cN, d)
	cS = base.I64_rotl(cL^cI, d)
	cT = k + (cS + cq)
	cU = base.I64_rotl(ci^b7, c)
	cV = base.I64_rotl(cT^cU, a)
	cW = cC + cz
	cX = cV + cW
	cY = base.I64_rotl(cX^cS, b)
	cZ = p + (cY + cT)
	c0 = r + (cR + cZ)
	c1 = base.I64_rotl(cW^cA, d)
	c2 = n + (c1 + cJ)
	c3 = base.I64_rotl(c2^cr, a)
	c4 = cU + cg
	c5 = c3 + c4
	c6 = base.I64_rotl(c5^c1, b)
	c7 = s + (c6 + c2)
	c8 = base.I64_rotl(c7^c3, c)
	c9 = base.I64_rotl(c0^c8, a)
	da = base.I64_rotl(c4^ch, d)
	db = r + (da + cB)
	dc = base.I64_rotl(db^cK, a)
	dd = dc + cs
	de = base.I64_rotl(dd^da, b)
	df = q + (de + db)
	dg = base.I64_rotl(df^dc, c)
	dh = dg + dd
	di = c9 + dh
	dj = base.I64_rotl(di^cR, b)
	dk = g + (dj + c0)
	dl = base.I64_rotl(dk^c9, c)
	dm = dl + di
	dn = base.I64_rotl(dm^dj, d)
	do = base.I64_rotl(dh^de, d)
	dp = j + (do + cO)
	dq = base.I64_rotl(cZ^cV, c)
	dr = base.I64_rotl(dp^dq, a)
	ds = c8 + c5
	dt = dr + ds
	du = base.I64_rotl(dt^do, b)
	dv = p + (du + dp)
	dw = l + (dn + dv)
	dx = base.I64_rotl(ds^c6, d)
	dy = h + (dx + df)
	dz = base.I64_rotl(dy^cP, a)
	dA = dq + cX
	dB = dz + dA
	dC = base.I64_rotl(dB^dx, b)
	dD = i + (dC + dy)
	dE = base.I64_rotl(dD^dz, c)
	dF = base.I64_rotl(dw^dE, a)
	dG = base.I64_rotl(dA^cY, d)
	dH = n + (dG + c7)
	dI = base.I64_rotl(dH^dg, a)
	dJ = dI + cQ
	dK = base.I64_rotl(dJ^dG, b)
	dL = q + (dK + dH)
	dM = base.I64_rotl(dL^dI, c)
	dN = dM + dJ
	dO = dF + dN
	dP = base.I64_rotl(dO^dn, b)
	dQ = f + (dP + dw)
	dR = base.I64_rotl(dQ^dF, c)
	dS = dR + dO
	dT = base.I64_rotl(dS^dP, d)
	dU = base.I64_rotl(dN^dK, d)
	dV = o + (dU + dk)
	dW = base.I64_rotl(dv^dr, c)
	dX = base.I64_rotl(dV^dW, a)
	dY = dE + dB
	dZ = dX + dY
	d0 = base.I64_rotl(dZ^dU, b)
	d1 = s + (d0 + dV)
	d2 = g + (dT + d1)
	d3 = base.I64_rotl(dY^dC, d)
	d4 = t + (d3 + dL)
	d5 = base.I64_rotl(d4^dl, a)
	d6 = dW + dt
	d7 = d5 + d6
	d8 = base.I64_rotl(d7^d3, b)
	d9 = k + (d8 + d4)
	ea = base.I64_rotl(d9^d5, c)
	eb = base.I64_rotl(d2^ea, a)
	ec = base.I64_rotl(d6^du, d)
	ed = u + (ec + dD)
	ee = base.I64_rotl(ed^dM, a)
	ef = ee + dm
	eg = base.I64_rotl(ef^ec, b)
	eh = v + (eg + ed)
	ei = base.I64_rotl(eh^ee, c)
	ej = ei + ef
	ek = eb + ej
	el = base.I64_rotl(ek^dT, b)
	em = v + (el + d2)
	en = base.I64_rotl(em^eb, c)
	eo = en + ek
	ep = base.I64_rotl(eo^el, d)
	eq = base.I64_rotl(ej^eg, d)
	er = k + (eq + dQ)
	es = base.I64_rotl(d1^dX, c)
	et = base.I64_rotl(er^es, a)
	eu = ea + d7
	ev = et + eu
	ew = base.I64_rotl(ev^eq, b)
	ex = l + (ew + er)
	ey = n + (ep + ex)
	ez = base.I64_rotl(eu^d8, d)
	eA = o + (ez + eh)
	eB = base.I64_rotl(eA^dR, a)
	eC = es + dZ
	eD = eB + eC
	eE = base.I64_rotl(eD^ez, b)
	eF = u + (eE + eA)
	eG = base.I64_rotl(eF^eB, c)
	eH = base.I64_rotl(ey^eG, a)
	eI = base.I64_rotl(eC^d0, d)
	eJ = t + (eI + d9)
	eK = base.I64_rotl(eJ^ei, a)
	eL = eK + dS
	eM = base.I64_rotl(eL^eI, b)
	eN = r + (eM + eJ)
	eO = base.I64_rotl(eN^eK, c)
	eP = eO + eL
	eQ = eH + eP
	eR = base.I64_rotl(eQ^ep, b)
	eS = h + (eR + ey)
	eT = base.I64_rotl(eS^eH, c)
	eU = eT + eQ
	eV = base.I64_rotl(eU^eR, d)
	eW = base.I64_rotl(eP^eM, d)
	eX = p + (eW + em)
	eY = base.I64_rotl(ex^et, c)
	eZ = base.I64_rotl(eX^eY, a)
	e0 = eG + eD
	e1 = eZ + e0
	e2 = base.I64_rotl(e1^eW, b)
	e3 = q + (e2 + eX)
	e4 = o + (eV + e3)
	e5 = base.I64_rotl(e0^eE, d)
	e6 = j + (e5 + eN)
	e7 = base.I64_rotl(e6^en, a)
	e8 = eY + ev
	e9 = e7 + e8
	fa = base.I64_rotl(e9^e5, b)
	fb = i + (fa + e6)
	fc = base.I64_rotl(fb^e7, c)
	fd = base.I64_rotl(e4^fc, a)
	fe = base.I64_rotl(e8^ew, d)
	ff = s + (fe + eF)
	fg = base.I64_rotl(ff^eO, a)
	fh = fg + eo
	fi = base.I64_rotl(fh^fe, b)
	fj = f + (fi + ff)
	fk = base.I64_rotl(fj^fg, c)
	fl = fk + fh
	fm = fd + fl
	fn = base.I64_rotl(fm^eV, b)
	fo = i + (fn + e4)
	fp = base.I64_rotl(fo^fd, c)
	fq = fp + fm
	fr = base.I64_rotl(fq^fn, d)
	fs = base.I64_rotl(fl^fi, d)
	ft = f + (fs + eS)
	fu = base.I64_rotl(e3^eZ, c)
	fv = base.I64_rotl(ft^fu, a)
	fw = fc + e9
	fx = fv + fw
	fy = base.I64_rotl(fx^fs, b)
	fz = n + (fy + ft)
	fA = q + (fr + fz)
	fB = base.I64_rotl(fw^fa, d)
	fC = v + (fB + fj)
	fD = base.I64_rotl(fC^eT, a)
	fE = fu + e1
	fF = fD + fE
	fG = base.I64_rotl(fF^fB, b)
	fH = j + (fG + fC)
	fI = base.I64_rotl(fH^fD, c)
	fJ = base.I64_rotl(fA^fI, a)
	fK = base.I64_rotl(fE^e2, d)
	fL = s + (fK + fb)
	fM = base.I64_rotl(fL^fk, a)
	fN = fM + eU
	fO = base.I64_rotl(fN^fK, b)
	fP = k + (fO + fL)
	fQ = base.I64_rotl(fP^fM, c)
	fR = fQ + fN
	fS = fJ + fR
	fT = base.I64_rotl(fS^fr, b)
	fU = g + (fT + fA)
	fV = base.I64_rotl(fU^fJ, c)
	fW = fV + fS
	fX = base.I64_rotl(fW^fT, d)
	fY = base.I64_rotl(fR^fO, d)
	fZ = u + (fY + fo)
	f0 = base.I64_rotl(fz^fv, c)
	f1 = base.I64_rotl(fZ^f0, a)
	f2 = fI + fF
	f3 = f1 + f2
	f4 = base.I64_rotl(f3^fY, b)
	f5 = h + (f4 + fZ)
	f6 = i + (fX + f5)
	f7 = base.I64_rotl(f2^fG, d)
	f8 = r + (f7 + fP)
	f9 = base.I64_rotl(f8^fp, a)
	ga = f0 + fx
	gb = f9 + ga
	gc = base.I64_rotl(gb^f7, b)
	gd = t + (gc + f8)
	ge = base.I64_rotl(gd^f9, c)
	gf = base.I64_rotl(f6^ge, a)
	gg = base.I64_rotl(ga^fy, d)
	gh = l + (gg + fH)
	gi = base.I64_rotl(gh^fQ, a)
	gj = gi + fq
	gk = base.I64_rotl(gj^gg, b)
	gl = p + (gk + gh)
	gm = base.I64_rotl(gl^gi, c)
	gn = gm + gj
	gp = gf + gn
	gq = base.I64_rotl(gp^fX, b)
	gr = t + (gq + f6)
	gs = base.I64_rotl(gr^gf, c)
	gt = gs + gp
	gu = base.I64_rotl(gt^gq, d)
	gv = base.I64_rotl(gn^gk, d)
	gw = u + (gv + fU)
	gx = base.I64_rotl(f5^f1, c)
	gy = base.I64_rotl(gw^gx, a)
	gz = ge + gb
	gA = gy + gz
	gB = base.I64_rotl(gA^gv, b)
	gC = k + (gB + gw)
	gD = f + (gu + gC)
	gE = base.I64_rotl(gz^gc, d)
	gF = p + (gE + gl)
	gG = base.I64_rotl(gF^fV, a)
	gH = gx + f3
	gI = gG + gH
	gJ = base.I64_rotl(gI^gE, b)
	gK = h + (gJ + gF)
	gL = base.I64_rotl(gK^gG, c)
	gM = base.I64_rotl(gD^gL, a)
	gN = base.I64_rotl(gH^f4, d)
	gO = q + (gN + gd)
	gP = base.I64_rotl(gO^gm, a)
	gQ = gP + fW
	gR = base.I64_rotl(gQ^gN, b)
	gS = l + (gR + gO)
	gT = base.I64_rotl(gS^gP, c)
	gU = gT + gQ
	gV = gM + gU
	gW = base.I64_rotl(gV^gu, b)
	gX = j + (gW + gD)
	gY = base.I64_rotl(gX^gM, c)
	gZ = gY + gV
	g0 = base.I64_rotl(gZ^gW, d)
	g1 = base.I64_rotl(gU^gR, d)
	g2 = v + (g1 + gr)
	g3 = base.I64_rotl(gC^gy, c)
	g4 = base.I64_rotl(g2^g3, a)
	g5 = gL + gI
	g6 = g4 + g5
	g7 = base.I64_rotl(g6^g1, b)
	g8 = r + (g7 + g2)
	g9 = h + (g0 + g8)
	ha = base.I64_rotl(g5^gJ, d)
	hb = s + (ha + gS)
	hc = base.I64_rotl(hb^gs, a)
	hd = g3 + gA
	he = hc + hd
	hf = base.I64_rotl(he^ha, b)
	hg = n + (hf + hb)
	hh = base.I64_rotl(hg^hc, c)
	hi = base.I64_rotl(g9^hh, a)
	hj = base.I64_rotl(hd^gB, d)
	hk = g + (hj + gK)
	hl = base.I64_rotl(hk^gT, a)
	hm = hl + gt
	hn = base.I64_rotl(hm^hj, b)
	ho = o + (hn + hk)
	hp = base.I64_rotl(ho^hl, c)
	hq = hp + hm
	hr = hi + hq
	hs = base.I64_rotl(hr^g0, b)
	ht = j + (hs + g9)
	hu = base.I64_rotl(ht^hi, c)
	hv = hu + hr
	hw = base.I64_rotl(hv^hs, d)
	hx = base.I64_rotl(hq^hn, d)
	hy = n + (hx + gX)
	hz = base.I64_rotl(g8^g4, c)
	hA = base.I64_rotl(hy^hz, a)
	hB = hh + he
	hC = hA + hB
	hD = base.I64_rotl(hC^hx, b)
	hE = g + (hD + hy)
	hF = o + (hw + hE)
	hG = base.I64_rotl(hB^hf, d)
	hH = i + (hG + ho)
	hI = base.I64_rotl(hH^gY, a)
	hJ = hz + g6
	hK = hI + hJ
	hL = base.I64_rotl(hK^hG, b)
	hM = q + (hL + hH)
	hN = base.I64_rotl(hM^hI, c)
	hO = base.I64_rotl(hF^hN, a)
	hP = base.I64_rotl(hJ^g7, d)
	hQ = r + (hP + hg)
	hR = base.I64_rotl(hQ^hp, a)
	hS = hR + gZ
	hT = base.I64_rotl(hS^hP, b)
	hU = p + (hT + hQ)
	hV = base.I64_rotl(hU^hR, c)
	hW = hV + hS
	hX = hO + hW
	hY = base.I64_rotl(hX^hw, b)
	hZ = k + (hY + hF)
	h0 = base.I64_rotl(hZ^hO, c)
	h1 = h0 + hX
	h2 = base.I64_rotl(h1^hY, d)
	h3 = base.I64_rotl(hW^hT, d)
	h4 = t + (h3 + ht)
	h5 = base.I64_rotl(hE^hA, c)
	h6 = base.I64_rotl(h4^h5, a)
	h7 = hN + hK
	h8 = h6 + h7
	h9 = base.I64_rotl(h8^h3, b)
	ia = v + (h9 + h4)
	ib = s + (h2 + ia)
	ic = base.I64_rotl(h7^hL, d)
	id = l + (ic + hU)
	ie = base.I64_rotl(id^hu, a)
	ig = h5 + hC
	ih = ie + ig
	ii = base.I64_rotl(ih^ic, b)
	ij = u + (ii + id)
	ik = base.I64_rotl(ij^ie, c)
	il = base.I64_rotl(ib^ik, a)
	im = base.I64_rotl(ig^hD, d)
	in = f + (im + hM)
	io = base.I64_rotl(in^hV, a)
	ip = io + hv
	iq = base.I64_rotl(ip^im, b)
	ir = s + (iq + in)
	is = base.I64_rotl(ir^io, c)
	it = is + ip
	iu = il + it
	iv = base.I64_rotl(iu^h2, b)
	iw = l + (iv + ib)
	ix = base.I64_rotl(iw^il, c)
	iy = ix + iu
	iz = base.I64_rotl(iy^iv, d)
	iA = base.I64_rotl(it^iq, d)
	iB = v + (iA + hZ)
	iC = base.I64_rotl(ia^h6, c)
	iD = base.I64_rotl(iB^iC, a)
	iE = ik + ih
	iF = iD + iE
	iG = base.I64_rotl(iF^iA, b)
	iH = f + (iG + iB)
	iI = k + (iz + iH)
	iJ = base.I64_rotl(iE^ii, d)
	iK = j + (iJ + ir)
	iL = base.I64_rotl(iK^h0, a)
	iM = iC + h8
	iN = iL + iM
	iO = base.I64_rotl(iN^iJ, b)
	iP = n + (iO + iK)
	iQ = base.I64_rotl(iP^iL, c)
	iR = base.I64_rotl(iI^iQ, a)
	iS = base.I64_rotl(iM^h9, d)
	iT = p + (iS + ij)
	iU = base.I64_rotl(iT^is, a)
	iV = iU + h1
	iW = base.I64_rotl(iV^iS, b)
	iX = g + (iW + iT)
	iY = base.I64_rotl(iX^iU, c)
	iZ = iY + iV
	i0 = iR + iZ
	i1 = base.I64_rotl(i0^iz, b)
	i2 = t + (i1 + iI)
	i3 = base.I64_rotl(i2^iR, c)
	i4 = i3 + i0
	i5 = base.I64_rotl(i4^i1, d)
	i6 = base.I64_rotl(iZ^iW, d)
	i7 = i + (i6 + iw)
	i8 = base.I64_rotl(iH^iD, c)
	i9 = base.I64_rotl(i7^i8, a)
	ja = iQ + iN
	jb = i9 + ja
	jc = base.I64_rotl(jb^i6, b)
	jd = o + (jc + i7)
	je = k + (i5 + jd)
	jf = base.I64_rotl(ja^iO, d)
	jg = h + (jf + iX)
	jh = base.I64_rotl(jg^ix, a)
	ji = i8 + iF
	jj = jh + ji
	jk = base.I64_rotl(jj^jf, b)
	jl = r + (jk + jg)
	jm = base.I64_rotl(jl^jh, c)
	jn = base.I64_rotl(je^jm, a)
	jo = base.I64_rotl(ji^iG, d)
	jp = q + (jo + iP)
	jq = base.I64_rotl(jp^iY, a)
	jr = jq + iy
	js = base.I64_rotl(jr^jo, b)
	jt = u + (js + jp)
	ju = base.I64_rotl(jt^jq, c)
	jv = ju + jr
	jw = jn + jv
	jx = base.I64_rotl(jw^i5, b)
	jy = o + (jx + je)
	jz = base.I64_rotl(jy^jn, c)
	jA = jz + jw
	jB = base.I64_rotl(jA^jx, d)
	jC = base.I64_rotl(jv^js, d)
	jD = q + (jC + i2)
	jE = base.I64_rotl(jd^i9, c)
	jF = base.I64_rotl(jD^jE, a)
	jG = jm + jj
	jH = jF + jG
	jI = base.I64_rotl(jH^jC, b)
	jJ = t + (jI + jD)
	jK = h + (jB + jJ)
	jL = base.I64_rotl(jG^jk, d)
	jM = r + (jL + jt)
	jN = base.I64_rotl(jM^i3, a)
	jO = jE + jb
	jP = jN + jO
	jQ = base.I64_rotl(jP^jL, b)
	jR = s + (jQ + jM)
	jS = base.I64_rotl(jR^jN, c)
	jT = base.I64_rotl(jK^jS, a)
	jU = base.I64_rotl(jO^jc, d)
	jV = f + (jU + jl)
	jW = base.I64_rotl(jV^ju, a)
	jX = jW + i4
	jY = base.I64_rotl(jX^jU, b)
	jZ = u + (jY + jV)
	j0 = base.I64_rotl(jZ^jW, c)
	j1 = j0 + jX
	j2 = jT + j1
	j3 = base.I64_rotl(j2^jB, b)
	j4 = v + (j3 + jK)
	j5 = base.I64_rotl(j4^jT, c)
	j6 = j5 + j2
	j7 = base.I64_rotl(j6^j3, d)
	j8 = base.I64_rotl(j1^jY, d)
	j9 = l + (j8 + jy)
	ka = base.I64_rotl(jJ^jF, c)
	kb = base.I64_rotl(j9^ka, a)
	kc = jS + jP
	kd = kb + kc
	ke = base.I64_rotl(kd^j8, b)
	kf = j + (ke + j9)
	kg = v + (j7 + kf)
	kh = base.I64_rotl(kc^jQ, d)
	ki = g + (kh + jZ)
	kj = base.I64_rotl(ki^jz, a)
	kk = ka + jH
	kl = kj + kk
	km = base.I64_rotl(kl^kh, b)
	kn = p + (km + ki)
	ko = base.I64_rotl(kn^kj, c)
	kp = base.I64_rotl(kg^ko, a)
	kq = base.I64_rotl(kk^jI, d)
	kr = n + (kq + jR)
	ks = base.I64_rotl(kr^j0, a)
	kt = ks + jA
	ku = base.I64_rotl(kt^kq, b)
	kv = i + (ku + kr)
	kw = base.I64_rotl(kv^ks, c)
	kx = kw + kt
	ky = kp + kx
	kz = base.I64_rotl(ky^j7, b)
	kA = q + (kz + kg)
	kB = base.I64_rotl(kA^kp, c)
	kC = kB + ky
	kD = base.I64_rotl(kC^kz, d)
	kE = base.I64_rotl(kx^ku, d)
	kF = s + (kE + j4)
	kG = base.I64_rotl(kf^kb, c)
	kH = base.I64_rotl(kF^kG, a)
	kI = ko + kl
	kJ = kH + kI
	kK = base.I64_rotl(kJ^kE, b)
	kL = r + (kK + kF)
	kM = p + (kD + kL)
	kN = base.I64_rotl(kI^km, d)
	kO = u + (kN + kv)
	kP = base.I64_rotl(kO^j5, a)
	kQ = kG + kd
	kR = kP + kQ
	kS = base.I64_rotl(kR^kN, b)
	kT = t + (kS + kO)
	kU = base.I64_rotl(kT^kP, c)
	kV = base.I64_rotl(kM^kU, a)
	kW = base.I64_rotl(kQ^ke, d)
	kX = o + (kW + kn)
	kY = base.I64_rotl(kX^kw, a)
	kZ = kY + j6
	k0 = base.I64_rotl(kZ^kW, b)
	k1 = n + (k0 + kX)
	k2 = base.I64_rotl(k1^kY, c)
	k3 = k2 + kZ
	k4 = kV + k3
	k5 = base.I64_rotl(k4^kD, b)
	k6 = l + (k5 + kM)
	k7 = base.I64_rotl(k6^kV, c)
	k8 = k7 + k4
	k9 = base.I64_rotl(k8^k5, d)
	la = base.I64_rotl(k3^k0, d)
	lb = f + (la + kA)
	lc = base.I64_rotl(kL^kH, c)
	ld = base.I64_rotl(lb^lc, a)
	le = kU + kR
	lf = ld + le
	lg = base.I64_rotl(lf^la, b)
	lh = g + (lg + lb)
	li = p + (k9 + lh)
	lj = base.I64_rotl(le^kS, d)
	lk = k + (lj + k1)
	ll = base.I64_rotl(lk^kB, a)
	lm = lc + kJ
	ln = ll + lm
	lo = base.I64_rotl(ln^lj, b)
	lp = j + (lo + lk)
	lq = base.I64_rotl(lp^ll, c)
	lr = base.I64_rotl(li^lq, a)
	ls = base.I64_rotl(lm^kK, d)
	lt = i + (ls + kT)
	lu = base.I64_rotl(lt^k2, a)
	lv = lu + kC
	lw = base.I64_rotl(lv^ls, b)
	lx = h + (lw + lt)
	ly = base.I64_rotl(lx^lu, c)
	lz = ly + lv
	lA = lr + lz
	lB = base.I64_rotl(lA^k9, b)
	lC = k + (lB + li)
	lD = base.I64_rotl(lC^lr, c)
	lE = lD + lA
	lF = base.I64_rotl(lE^lB, d)
	lG = base.I64_rotl(lz^lw, d)
	lH = h + (lG + k6)
	lI = base.I64_rotl(lh^ld, c)
	lJ = base.I64_rotl(lH^lI, a)
	lK = lq + ln
	lL = lJ + lK
	lM = base.I64_rotl(lL^lG, b)
	lN = s + (lM + lH)
	lO = t + (lF + lN)
	lP = base.I64_rotl(lK^lo, d)
	lQ = g + (lP + lx)
	lR = base.I64_rotl(lQ^k7, a)
	lS = lI + lf
	lT = lR + lS
	lU = base.I64_rotl(lT^lP, b)
	lV = l + (lU + lQ)
	lW = base.I64_rotl(lV^lR, c)
	lX = base.I64_rotl(lO^lW, a)
	lY = base.I64_rotl(lS^lg, d)
	lZ = u + (lY + lp)
	l7 = base.I64_rotl(lZ^ly, a)
	l8 = l7 + k8
	l9 = base.I64_rotl(l8^lY, b)
	ma = f + (l9 + lZ)
	mb = base.I64_rotl(ma^l7, c)
	mc = mb + l8
	md = lX + mc
	me = base.I64_rotl(md^lF, b)
	mf = n + (me + lO)
	*(*int64)(unsafe.Add(e, uint32(E))) = mf
	mg = base.I64_rotl(lN^lJ, c)
	mh = mg + lL
	mi = base.I64_rotl(mh^lM, d)
	mj = j + (mi + lV)
	mk = base.I64_rotl(mj^mb, a)
	ml = mk + lE
	mm = base.I64_rotl(ml^mi, b)
	mn = r + (mm + mj)
	*(*int64)(unsafe.Add(e, uint32(K))) = mn
	mo = lW + lT
	mp = base.I64_rotl(mo^lU, d)
	mq = v + (mp + ma)
	mr = base.I64_rotl(mq^lD, a)
	ms = mr + mh
	mt = base.I64_rotl(ms^mp, b)
	mu = o + (mt + mq)
	*(*int64)(unsafe.Add(e, uint32(P))) = mu
	mv = base.I64_rotl(mc^l9, d)
	mw = q + (mv + lC)
	mx = base.I64_rotl(mw^mg, a)
	my = mx + mo
	mz = base.I64_rotl(my^mv, b)
	w = i + (mz + mw)
	*(*int64)(unsafe.Add(e, uint32(l0))) = w
	mA = base.I64_rotl(w^mx, c)
	*(*int64)(unsafe.Add(e, uint32(H))) = mA
	mB = base.I64_rotl(mf^lX, c)
	*(*int64)(unsafe.Add(e, uint32(L))) = mB
	mC = base.I64_rotl(mn^mk, c)
	*(*int64)(unsafe.Add(e, uint32(Q))) = mC
	mD = base.I64_rotl(mu^mr, c)
	*(*int64)(unsafe.Add(e, uint32(T))) = mD
	mE = mD + ms
	*(*int64)(unsafe.Add(e, uint32(F))) = mE
	mF = mA + my
	*(*int64)(unsafe.Add(e, uint32(I))) = mF
	mG = mB + md
	*(*int64)(unsafe.Add(e, uint32(N))) = mG
	mH = mC + ml
	*(*int64)(unsafe.Add(e, uint32(R))) = mH
	*(*int64)(unsafe.Add(e, uint32(G))) = base.I64_rotl(mH^mm, d)
	*(*int64)(unsafe.Add(e, uint32(J))) = base.I64_rotl(mE^mt, d)
	*(*int64)(unsafe.Add(e, uint32(O))) = base.I64_rotl(mF^mz, d)
	*(*int64)(unsafe.Add(e, uint32(S))) = base.I64_rotl(mG^me, d)
	na = *(*int64)(unsafe.Add(e, uint32(l1)))
	mI = w ^ na
	*(*int64)(unsafe.Add(e, uint32(l1))) = mI
	U = l1 + z
	nb = *(*int64)(unsafe.Add(e, uint32(P)))
	nc = *(*int64)(unsafe.Add(e, uint32(U)))
	mJ = nb ^ nc
	*(*int64)(unsafe.Add(e, uint32(U))) = mJ
	V = l1 + y
	nd = *(*int64)(unsafe.Add(e, uint32(K)))
	ne = *(*int64)(unsafe.Add(e, uint32(V)))
	mK = nd ^ ne
	*(*int64)(unsafe.Add(e, uint32(V))) = mK
	W = l1 + x
	nf = *(*int64)(unsafe.Add(e, uint32(E)))
	ng = *(*int64)(unsafe.Add(e, uint32(W)))
	mL = nf ^ ng
	*(*int64)(unsafe.Add(e, uint32(W))) = mL
	nh = *(*int64)(unsafe.Add(e, uint32(R)))
	*(*int64)(unsafe.Add(e, uint32(l1))) = nh ^ mI
	ni = *(*int64)(unsafe.Add(e, uint32(N)))
	*(*int64)(unsafe.Add(e, uint32(U))) = ni ^ mJ
	nj = *(*int64)(unsafe.Add(e, uint32(I)))
	*(*int64)(unsafe.Add(e, uint32(V))) = nj ^ mK
	nk = *(*int64)(unsafe.Add(e, uint32(F)))
	*(*int64)(unsafe.Add(e, uint32(W))) = nk ^ mL
	X = l1 + D
	nl = *(*int64)(unsafe.Add(e, uint32(S)))
	nm = *(*int64)(unsafe.Add(e, uint32(X)))
	mM = nl ^ nm
	*(*int64)(unsafe.Add(e, uint32(X))) = mM
	Y = l1 + C
	nn = *(*int64)(unsafe.Add(e, uint32(O)))
	no = *(*int64)(unsafe.Add(e, uint32(Y)))
	mN = nn ^ no
	*(*int64)(unsafe.Add(e, uint32(Y))) = mN
	Z = l1 + B
	np = *(*int64)(unsafe.Add(e, uint32(J)))
	nq = *(*int64)(unsafe.Add(e, uint32(Z)))
	mO = np ^ nq
	*(*int64)(unsafe.Add(e, uint32(Z))) = mO
	aa = l1 + A
	nr = *(*int64)(unsafe.Add(e, uint32(G)))
	ns = *(*int64)(unsafe.Add(e, uint32(aa)))
	mP = nr ^ ns
	*(*int64)(unsafe.Add(e, uint32(aa))) = mP
	nt = *(*int64)(unsafe.Add(e, uint32(T)))
	*(*int64)(unsafe.Add(e, uint32(X))) = nt ^ mM
	nu = *(*int64)(unsafe.Add(e, uint32(Q)))
	*(*int64)(unsafe.Add(e, uint32(Y))) = nu ^ mN
	nv = *(*int64)(unsafe.Add(e, uint32(L)))
	*(*int64)(unsafe.Add(e, uint32(Z))) = nv ^ mO
	nw = *(*int64)(unsafe.Add(e, uint32(H)))
	*(*int64)(unsafe.Add(e, uint32(aa))) = nw ^ mP
	return
}
func Fn9390(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var i6, b, bY, dv, N, i7, dw, dx, dy, i8, dz, bZ, b0, O, dA, b1 int32
	var dB, dC, dD, a6, a7, i9, dE, ja, dF, jb, jc, dG, dH, dI, dJ, dK int32
	var b2, dL, c, dM, G, dN, b3, jd, b4, je, u, jf, dO, dP, jg, dQ int32
	var dR, jh, dS, dT, ji, dU, jj, P, jk, dV, dW, aq, ar, y, dX, d int32
	var b5, as, at, dY, jl, dZ, d0, jm, aD, jn, d1, au, aE, aF, d2, b6 int32
	var jo, jp, jq, d3, jr, d4, d5, b7, a8, ac, aG, d6, d7, av, aH, aI int32
	var d8, b8, js, jt, ju, d9, jv, ea, eb, b9, a9, ad, aJ, ec, ed, jw int32
	var Q, aw, ca, F, aK, ee, cb, jx, jy, jz, ef, jA, ba, ae, aL, eg int32
	var eh, ei, jB, jC, ej, cc, ek, el, aM, jD, jE, jF, jG, em, R, cd int32
	var ce, en, ax, eo, ep, eq, er, cf, jH, es, S, cg, ch, ay, et, eu int32
	var ev, ew, ex, jI, ci, T, w, ey, ez, aN, bb, eA, eB, eC, jJ, cj int32
	var eD, eE, eF, eG, jK, ck, eH, cl, eI, cm, eJ, eK, eL, eM, eN, jL int32
	var cn, eO, eP, az, K, U, bc, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var af, eZ, e0, e1, e2, e3, e4, e5, bd, e6, e7, co, be, C, bf, jM int32
	var x, e8, cp, cq, e9, fa, fb, fc, fd, fe, ff, fg, H, I, fh, bg int32
	var jN, D, bh, fi, fj, fk, fl, fm, aO, bi, fn, fo, fp, jO, fq, cr int32
	var fr, fs, ft, fu, jP, cs, fv, ct, fw, cu, fx, fy, fz, fA, fB, jQ int32
	var cv, fC, bj, cw, z, bk, fD, fE, fF, fG, fH, aP, bl, fI, fJ, fK int32
	var jR, fL, cx, fM, fN, fO, fP, jS, cy, fQ, cz, fR, cA, fS, fT, fU int32
	var fV, fW, jT, cB, fX, bm, cC, A, bn, fY, fZ, f0, f1, f2, aQ, bo int32
	var f3, f4, f5, jU, f6, cD, f7, f8, f9, ga, jV, cE, gb, cF, gc, cG int32
	var gd, ge, gf, gg, gh, jW, cH, gi, cI, bp, B, bq, gj, gk, gl, gm int32
	var gn, aR, br, gp, gq, gr, jX, gs, cJ, gt, gu, gv, gw, jY, cK, gx int32
	var cL, gy, cM, gz, gA, gB, gC, gD, jZ, cN, gE, aA, gF, j0, gG, gH int32
	var gI, gJ, gK, ag, gL, gM, gN, gO, gP, gQ, gR, bs, gS, gT, aS, j1 int32
	var V, gU, gV, cO, cP, j2, i, gW, cQ, cR, j3, j, gX, cS, cT, j4 int32
	var k, gY, j5, W, gZ, cU, cV, j6, l, g0, j7, X, g1, cW, cX, j8 int32
	var n, g2, cY, cZ, j9, o, g3, c0, c1, ka, p, g4, c2, c3, kb, q int32
	var g5, c4, c5, kc, r, g6, kd, Y, bt, ke, e, c6, c7, t, g7, g8 int32
	var g9, ha, hb, ah, hc, hd, he, hf, hg, hh, hi, bu, hj, hk, aT, Z int32
	var aU, c8, c9, da, kf, aV, db, kg, hl, kh, ki, hm, kj, aa, bv, bw int32
	var kk, f, kl, hn, ho, dc, dd, hp, km, ab, hq, de, df, kn, s, E int32
	var ai, bx, by, ko, g, aW, aX, aY, L, bz, kp, hr, hs, bA, bB, ht int32
	var h, kq, kr, dg, aZ, ks, hu, hv, hw, hx, hy, kt, hz, dh, di, ku int32
	var a0, kv, kw, hA, hB, kx, aj, ak, al, am, ky int32
	var J, dj, an, hC, hD, hE, ao, hF, hG, dk, hH, dl, aB, hI, hJ, bC int64
	var hK, hL, hM, hN, hO, hP, v, hQ, kz, kA, dm, dn, hR, bD, do, hS int64
	var hT, hU, ap, aC, hV, hW, a1, a2, hX, hY, hZ, a3, a4, h0, h1, h2 int64
	var h3, kB, h4, bE, h5, kC, h6, h7, h8, h9, kD, kE, a5, ia, ib, kF int64
	var ic, id, kG, ie, ig, ih, ii, kH, kI, ij, kJ, bF, ik, kK, bG, il int64
	var kL, im, kM, in, dp, io, ip, kN, iq, ir, dq, is, kO, bH, it, kP int64
	var bI, iu, kQ, iv, kR, iw, dr, ix, iy, kS, iz, iA, ds, iB, bJ, iC int64
	var bK, iD, bL, iE, iF, bM, iG, iH, bN, iI, bO, iJ, bP, iK, bQ, iL int64
	var bR, iM, iN, bS, iO, iP, iQ, kT, bT, iR, kU, bU, iS, kV, iT, kW int64
	var iU, dt, iV, iW, kX, iX, iY, du, iZ, bV, i0, i1, i2, bW, i3, bX int64
	var i4, i5 int64
	_, _, _, _, _, _, _, _, _, _, _ = i8, jf, jg, jh, jk, jD, jE, jF, jG, jM, kp
	i6 = m.G0
	b = i6 - 1904
	m.G0 = b
	J = base.I64_reinterpret_f64(l1)
	dj = J & 4503599627370495
	bY = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if bY != 0 {
		goto W
	}
	an = J << 1 & 9007199254740990
X:
	hC = an & 1
	dv = 2
	N = l3 & 65535
	i7 = base.B2i32(dj == 0)
	if dj == 0 {
		goto Y
	}
	dw = 3
Z:
	hD = J & 9218868437227405312
	if hD == 0 {
		goto aa
	}
	dx = 4
ab:
	if hD == 9218868437227405312 {
		goto ac
	}
	dy = dx
ad:
	switch dy {
	default:
		bZ = dv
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
	dA = bZ + -2
	b1 = base.I32_wrap_i64(int64(uint64(J) >> 63))
ai:
	dB = dA & 255
	if dB == 0 {
		goto aj
	}
	if b1 != 0 {
		goto ak
	}
	dC = 19630216
al:
	if b1 != 0 {
		goto am
	}
	dD = 1
an:
	if l2 != 0 {
		goto ao
	}
	a6 = dD
ap:
	if l2 != 0 {
		goto aq
	}
	a7 = base.I32_wrap_i64(int64(uint64(J) >> 63))
ar:
	if dB != 2 {
		goto as
	}
	i9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(i9)
	if l3&65535 != 0 {
		goto at
	}
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 19630223
	aj = a7
	ak = dE
	al = a6
	am = b + 1740
a:
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1580)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1576)) = al
	ky = Fn11185(m, l0, b+1576)
	a = m.M
	m.G0 = b + 1904
	return ky
W:
	an = dj | 4503599627370496
	goto X
au:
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
	hG = base.I64_clz(ao)
	dJ = O - base.I32_wrap_i64(hG)
	dK = 80
	b2 = base.I32_div_s((-96-dJ)*dK+86960, int32(2126))
	if uint32(dK) < uint32(b2) {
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
	dN = b + 16
	b3 = b2 << 4
	dk = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[22])))
	hH = 0
	dl = ao << (uint(hG) % 64)
	aB = 32
	hI = int64(uint64(dl) >> (uint(aB) % 64))
	hJ = int64(uint64(dk) >> (uint(aB) % 64))
	bC = 4294967295
	hK = dl & bC
	hL = dk & bC
	hM = hK * hL
	hN = int64(uint64(hM)>>(uint(aB)%64)) + hK*hJ
	hO = hN&bC + hI*hL
	*(*int64)(unsafe.Add(a, uint32(dN)+8)) = hH*dk + hH*dl + hI*hJ + int64(uint64(hN)>>(uint(aB)%64)) + int64(uint64(hO)>>(uint(aB)%64))
	*(*int64)(unsafe.Add(a, uint32(dN))) = hO<<(uint(aB)%64) | hM&bC
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[23]))))
	b4 = -64 - (dJ + jd)
	hP = base.I64_extend_i32_u(b4)
	v = int64(1) << (uint(hP) % 64)
	hQ = v + -1
	kz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dm = int64(uint64(kz)>>63) + kA
	dn = hQ & dm
	if dn == 0 {
		goto t
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[24]))))
	u = base.I32_wrap_i64(int64(uint64(dm) >> (uint(hP) % 64)))
	if uint32(u) < 10000 {
		goto aC
	}
	if uint32(u) < 1000000 {
		goto aD
	}
	if uint32(u) < 100000000 {
		goto aE
	}
	jf = base.B2i32(uint32(u) < 1000000000)
	if uint32(u) < 1000000000 {
		goto aF
	}
	dO = 9
aG:
	if uint32(u) < 1000000000 {
		goto aH
	}
	dP = 1000000000
aI:
	aq = dP
	ar = dO
d:
	bD = base.I64_extend_i32_u(b4 & 63)
	y = base.I32_extend16_s(ar - je + 1)
	if y <= G {
		goto aJ
	}
	dX = y - G
	if uint32(dX) < uint32(c) {
		goto aK
	}
	d = c
aL:
	b5 = u
	as = aq
	at = 0
aM:
	dY = base.I32_div_u_s(b5, as)
	jl = dY + 48
	*(*uint8)(unsafe.Add(a, uint32(b+44+at))) = uint8(jl)
	dZ = b5 - dY*as
	if d+-1 == at {
		goto aN
	}
	if ar == at {
		goto aO
	}
	d0 = 10
	jm = base.I32_div_u_s(as, d0)
	if base.B2i32(uint32(as) < uint32(d0)) == 0 {
		b5 = dZ
		as = jm
		at = at + 1
		goto aM
	}
	Fn8594(m, 19762028, 51, 19641116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hF = int64(uint64(J) >> 63)
	if uint32(b0&255) <= 1 {
		goto au
	}
	dA = b0 + -2
	b1 = base.I32_wrap_i64(hF)
	goto ai
ag:
	ao = an
	b0 = base.I32_wrap_i64(hC) ^ 1
	O = bY + -1075
	goto u
ae:
	bZ = 3
	goto s
ah:
	i8 = base.B2i32(an == 4503599627370496)
	if an == 4503599627370496 {
		goto aP
	}
	hE = an << 1
aQ:
	if an == 4503599627370496 {
		goto aR
	}
	dz = -1076
aS:
	ao = hE
	b0 = base.I32_wrap_i64(hC) ^ 1
	O = dz + bY
	goto u
af:
	bZ = 4
	goto s
Y:
	dw = dv
	goto Z
aa:
	dx = dw
	goto ab
ac:
	dy = i7
	goto ad
aP:
	hE = 18014398509481984
	goto aQ
aR:
	dz = -1077
	goto aS
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1756)) = N
	jc = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1752)) = uint16(jc)
	dG = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 19630224
	aj = a7
	ak = dG
	al = a6
	am = b + 1740
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 19630220
	jb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(jb)
	aj = a7
	ak = 1
	al = a6
	am = b + 1740
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 19630217
	ja = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(ja)
	dF = 1
	aj = 0
	ak = dF
	al = dF
	am = b + 1740
	goto a
ak:
	dC = 20102501
	goto al
am:
	dD = 20102501
	goto an
ao:
	a6 = dC
	goto ap
aq:
	a7 = 1
	goto ar
v:
	kp = base.B2i32(J < 0)
	if J < 0 {
		goto aT
	}
	hr = 19630216
aU:
	if J < 0 {
		goto aV
	}
	hs = 1
aW:
	if l2 != 0 {
		goto aX
	}
	bA = hs
aY:
	if l2 != 0 {
		goto aZ
	}
	bB = base.I32_wrap_i64(hF)
a0:
	if base.I32_extend16_s(bz) <= G {
		goto a1
	}
	ht = b + 8
	h = b + 1740
	if L == 0 {
		goto a2
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if uint32(kq) <= 48 {
		goto a3
	}
	kr = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(kr)
	dg = base.I32_extend16_s(bz)
	if dg < 1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aY
	aZ = bz & 65535
	if uint32(aZ) < uint32(L) {
		goto a5
	}
	ks = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(ks)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aZ - L
	if N != 0 {
		goto a6
	}
	a0 = 2
e:
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ht))) = h
	kv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = bB
	ak = kv
	al = bA
	am = kw
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	if uint64(ao) < 4294967296 {
		goto a7
	}
	ej = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = ej
	cc = 0
	base.MemoryFill(m, b+1088, cc, int32(152))
	base.MemoryFill(m, b+1252, cc, int32(156))
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = ek
	el = base.I32_wrap_i64(int64(uint64((base.I64_extend_i32_s(O)-base.I64_clz(ao+-1))*1292913986+82746495104) >> 32))
	aM = base.I32_extend16_s(el)
	if O < cc {
		goto a9
	}
	jD = Fn11154(m, b+1080, O)
	a = m.M
ba:
	if -1 < aM {
		goto bb
	}
	jF = Fn11175(m, b+1080, (0-aM)&65535)
	a = m.M
bc:
	base.MemoryCopy(m, b+1740, b+1248, int32(164))
	em = c
bd:
	R = *(*int32)(unsafe.Add(a, uint32(b)+1900))
	if 41 <= uint32(R) {
		goto be
	}
	if R == 0 {
		goto x
	}
	cd = R << 2
	ce = cd + -4
	if ce != 0 {
		goto bf
	}
	h9 = 0
	eq = b + 1740 + cd
bg:
	er = eq + -4
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(er))))
	kE = base.I64_div_u_s(h9<<32|kD, int64(1000000000))
	*(*uint32)(unsafe.Add(a, uint32(er))) = uint32(kE)
x:
	cf = em + -9
	if 9 < uint32(cf) {
		em = cf
		goto bd
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[25])))
	es = jH << 1
	if es == 0 {
		goto bh
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1900))
	if 41 <= uint32(S) {
		goto bi
	}
	if S != 0 {
		goto bj
	}
	ci = 0
bk:
	T = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if uint32(T) < uint32(ci) {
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
	bc = U << 2
bs:
	if bc == 0 {
		goto y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b+1736+bc)))
	eR = bc + -4
	eS = *(*int32)(unsafe.Add(a, uint32(eR+(b+1248))))
	if eQ == eS {
		bc = eR
		goto bs
	}
	if uint32(eS) <= uint32(eQ) {
		goto y
	}
	if T != 0 {
		goto bt
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = eT
	be = eT
	C = aM
z:
	bf = base.I32_extend16_s(C)
	jM = base.B2i32(bf < G)
	if bf < G {
		goto bu
	}
	if uint32(bf-G) < uint32(c) {
		goto bv
	}
	x = c
bw:
	if x != 0 {
		goto bx
	}
bu:
	c6 = be
	c7 = 1
	t = 0
by:
	if K == 0 {
		aT = 0
		goto A
	}
	g7 = 2
	g8 = K << (uint(g7) % 32)
	g9 = g8 + -4
	ha = int32(uint32(g9)>>(uint(g7)%32)) + 1
	hb = ha & 3
	if 12 <= uint32(g9) {
		goto bz
	}
	iV = 0
	hi = b + 1248
bA:
	iW = iV
	bu = hi
	hj = hb << 2
bB:
	kX = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	iX = kX*5 + iW
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(iX)
	iY = int64(uint64(iX) >> 32)
	hk = hj + -4
	if hk != 0 {
		iW = iY
		bu = bu + 4
		hj = hk
		goto bB
	}
	du = iY
bC:
	if base.B2i32(du == 0) == 0 {
		goto bD
	}
	aT = K
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = aT
	if uint32(aT) < uint32(c6) {
		goto bE
	}
	Z = aT
bF:
	if 41 <= uint32(Z) {
		goto bG
	}
	aU = Z << 2
bH:
	if aU == 0 {
		goto B
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+1076+aU)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b+1244+aU)))
	if c8 == c9 {
		aU = aU + -4
		goto bH
	}
	switch (base.B2i32(uint32(c9) < uint32(c8)) - base.B2i32(uint32(c8) < uint32(c9))) & 255 {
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
		aW = E
		aX = ai
		goto c
	}
	bx = 0
	by = 19641528
	ko = m.G0
	g = ko - 32
	m.G0 = g
	if uint32(c) < uint32(bx) {
		goto bI
	}
	if uint32(c) < uint32(E) {
		goto bJ
	}
	bX = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bx) <= uint32(E) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bX | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bX | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if ei == 0 {
		goto w
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1076)))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	aY = ei
	L = jC
	bz = jB
	goto v
aJ:
	aw = b + 1068
	ca = b + 44
	F = 0
	a3 = base.I64_div_u_s(dm, int64(10))
	a4 = base.I64_extend_i32_u(aq) << (uint(bD) % 64)
	if uint64(a4) <= uint64(v) {
		goto bL
	}
	if uint64(a4-v) <= uint64(v) {
		goto bM
	}
	if uint64(a4-a3) <= uint64(a3) {
		goto bN
	}
	h0 = 1
	if uint64(v<<(uint(h0)%64)) <= uint64(a4-a3<<(uint(h0)%64)) {
		goto bO
	}
bN:
	if uint64(a3) <= uint64(v) {
		goto D
	}
	h1 = a3 - v
	if uint64(h1) < uint64(a4-h1) {
		goto D
	}
	if uint32(F) <= uint32(c) {
		goto bP
	}
	Fn8618(m, 0, F, c, 19641916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	jw = m.G0
	Q = jw - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aD
	hZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = hZ | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = hZ | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19641132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	av = b + 1068
	aH = b + 44
	a1 = base.I64_extend_i32_u(dZ)<<(uint(bD)%64) + dn
	a2 = base.I64_extend_i32_u(as) << (uint(bD) % 64)
	if uint64(a2) <= uint64(v) {
		goto bR
	}
	if uint64(a2-v) <= uint64(v) {
		goto bS
	}
	if uint64(a2-a1) <= uint64(a1) {
		goto bT
	}
	hX = 1
	if uint64(v<<(uint(hX)%64)) <= uint64(a2-a1<<(uint(hX)%64)) {
		goto bU
	}
bT:
	if uint64(a1) <= uint64(v) {
		goto E
	}
	hY = a1 - v
	if uint64(hY) < uint64(a2-hY) {
		goto E
	}
	if uint32(d) <= uint32(c) {
		goto bV
	}
	Fn8618(m, 0, d, c, 19641916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	goto w
aD:
	jk = base.B2i32(uint32(u) < 100000)
	if uint32(u) < 100000 {
		goto bW
	}
	dV = 5
bX:
	if uint32(u) < 100000 {
		goto bY
	}
	dW = 100000
bZ:
	aq = dW
	ar = dV
	goto d
az:
	jj = m.G0
	P = jj - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 81
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b2
	hR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = hR | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = hR | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19641100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8594(m, 19641056, 57, 19641084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8594(m, 19630229, 75, 19630268)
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
	jh = base.B2i32(uint32(u) < 1000)
	if uint32(u) < 1000 {
		goto b1
	}
	dS = 3
b2:
	if uint32(u) < 1000 {
		goto b3
	}
	dT = 1000
b4:
	aq = dT
	ar = dS
	goto d
aE:
	jg = base.B2i32(uint32(u) < 10000000)
	if uint32(u) < 10000000 {
		goto b5
	}
	dQ = 7
b6:
	if uint32(u) < 10000000 {
		goto b7
	}
	dR = 10000000
b8:
	aq = dR
	ar = dQ
	goto d
aF:
	dO = 8
	goto aG
aH:
	dP = 100000000
	goto aI
b5:
	dQ = 6
	goto b6
b7:
	dR = 1000000
	goto b8
b0:
	ji = base.B2i32(9 < uint32(u))
	if 9 < uint32(u) {
		goto b9
	}
	dU = 1
ca:
	aq = dU
	ar = ji
	goto d
b1:
	dS = 2
	goto b2
b3:
	dT = 100
	goto b4
b9:
	dU = 10
	goto ca
bW:
	dV = 4
	goto bX
bY:
	dW = 10000
	goto bZ
aK:
	d = base.I32_extend16_s(dX)
	goto aL
aO:
	do = 1
	hS = dn
	aD = at + 1
cb:
	if int64(uint64(do)>>(uint(base.I64_extend_i32_u((b4&65535+-1)&63))%64)) != 0 {
		goto t
	}
	if -20-dL+aD == 1 {
		goto bQ
	}
	hT = 10
	hU = hS * hT
	jn = base.I32_wrap_i64(int64(uint64(hU)>>(uint(bD)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(b+44+aD))) = uint8(jn)
	ap = do * hT
	aC = hU & hQ
	d1 = aD + 1
	if d != d1 {
		do = ap
		hS = aC
		aD = d1
		goto cb
	}
	au = b + 1068
	aE = b + 44
	if uint64(v) <= uint64(ap) {
		goto cc
	}
	if uint64(v-ap) <= uint64(ap) {
		goto cd
	}
	if uint64(v-aC) <= uint64(aC) {
		goto ce
	}
	hV = 1
	if uint64(ap<<(uint(hV)%64)) <= uint64(v-aC<<(uint(hV)%64)) {
		goto cf
	}
ce:
	if uint64(aC) <= uint64(ap) {
		goto F
	}
	hW = aC - ap
	if uint64(hW) < uint64(v-hW) {
		goto F
	}
	if uint32(d) <= uint32(c) {
		goto cg
	}
	Fn8618(m, 0, d, c, 19641916)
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
	*(*uint16)(unsafe.Add(a, uint32(au)+8)) = uint16(d7)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(au))) = aE
	goto f
ch:
	Fn8618(m, 0, ac, c, 19641900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto f
cf:
	if uint32(d) <= uint32(c) {
		d6 = d
		d7 = y
		goto G
	}
	Fn8618(m, 0, d, c, 19641932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	aF = d
ci:
	if aF == 0 {
		goto cj
	}
	d2 = aF + -1
	b6 = d2 + aE
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if jo == 57 {
		aF = d2
		goto ci
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	jq = jp + 1
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(jq)
	d3 = d - aF
	if d3 == 0 {
		ac = d
		aG = y
		goto g
	}
	base.MemoryFill(m, aE+aF, int32(48), d3)
	ac = d
	aG = y
g:
	if uint32(c) < uint32(ac) {
		goto ch
	}
	d6 = ac
	d7 = aG
	goto G
cc:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto f
cj:
	if d != 0 {
		goto ck
	}
	b7 = 49
H:
	a8 = base.I32_extend16_s(y + 1)
	if a8 <= base.I32_extend16_s(G) {
		ac = d
		aG = a8
		goto g
	}
	if uint32(c) <= uint32(d) {
		ac = d
		aG = a8
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(aE+d))) = uint8(b7)
	ac = d + 1
	aG = a8
	goto g
ck:
	jr = 49
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(jr)
	d4 = 48
	d5 = d + -1
	if d5 == 0 {
		b7 = d4
		goto H
	}
	base.MemoryFill(m, b+45, int32(48), d5)
	b7 = d4
	goto H
h:
	goto m
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto h
I:
	*(*uint16)(unsafe.Add(a, uint32(av)+8)) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(av))) = aH
	goto h
cl:
	Fn8618(m, 0, ad, c, 19641900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto h
bU:
	if uint32(d) <= uint32(c) {
		ec = d
		ed = y
		goto I
	}
	Fn8618(m, 0, d, c, 19641932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	aI = d
cm:
	if aI == 0 {
		goto cn
	}
	d8 = aI + -1
	b8 = d8 + aH
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if js == 57 {
		aI = d8
		goto cm
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	ju = jt + 1
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(ju)
	d9 = d - aI
	if d9 == 0 {
		ad = d
		aJ = y
		goto i
	}
	base.MemoryFill(m, aH+aI, int32(48), d9)
	ad = d
	aJ = y
i:
	if uint32(c) < uint32(ad) {
		goto cl
	}
	ec = ad
	ed = aJ
	goto I
bR:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto h
cn:
	if d != 0 {
		goto co
	}
	b9 = 49
J:
	a9 = base.I32_extend16_s(y + 1)
	if a9 <= base.I32_extend16_s(G) {
		ad = d
		aJ = a9
		goto i
	}
	if uint32(c) <= uint32(d) {
		ad = d
		aJ = a9
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(aH+d))) = uint8(b9)
	ad = d + 1
	aJ = a9
	goto i
co:
	jv = 49
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(jv)
	ea = 48
	eb = d + -1
	if eb == 0 {
		b9 = ea
		goto J
	}
	base.MemoryFill(m, b+45, int32(48), eb)
	b9 = ea
	goto J
j:
	goto m
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto j
K:
	*(*uint16)(unsafe.Add(a, uint32(aw)+8)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(aw))) = ca
	goto j
cp:
	Fn8618(m, 0, ae, c, 19641900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto j
bO:
	if uint32(F) <= uint32(c) {
		eg = F
		eh = y
		goto K
	}
	Fn8618(m, 0, F, c, 19641932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	aK = F
cq:
	if aK == 0 {
		goto cr
	}
	ee = aK + -1
	cb = ee + ca
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if jx == 57 {
		aK = ee
		goto cq
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	jz = jy + 1
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(jz)
	ef = F - aK
	if ef == 0 {
		ae = F
		aL = y
		goto k
	}
	base.MemoryFill(m, ca+aK, int32(48), ef)
	ae = F
	aL = y
k:
	if uint32(c) < uint32(ae) {
		goto cp
	}
	eg = ae
	eh = aL
	goto K
bL:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto j
cr:
	jA = 49
	ba = base.I32_extend16_s(y + 1)
	if ba <= base.I32_extend16_s(G) {
		ae = F
		aL = ba
		goto k
	}
	if uint32(c) <= uint32(F) {
		ae = F
		aL = ba
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b+44))) = uint8(jA)
	ae = 1
	aL = ba
	goto k
a7:
	ej = 1
	goto a8
a9:
	jE = Fn11154(m, b+1248, (0-O)&65535)
	a = m.M
	goto ba
bb:
	jG = Fn11175(m, b+1248, el&32767)
	a = m.M
	goto bc
c:
	aY = b + 44
	L = aW
	bz = aX
	goto v
L:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8594(m, 19630507, 53, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	bt = 19641560
	ke = m.G0
	e = ke - 32
	m.G0 = e
	if uint32(c) < uint32(I) {
		goto ct
	}
	if uint32(c) < uint32(x) {
		goto cu
	}
	bS = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(I) <= uint32(x) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bS | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bS | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	g6 = 40
	kd = m.G0
	Y = kd - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = g6
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = g6
	iN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = iN | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = iN | base.I64_extend_i32_u(Y+12)
	Fn8594(m, 16778292, Y+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	g5 = 0
	c4 = 40
	c5 = 19630536
	kc = m.G0
	r = kc - 32
	m.G0 = r
	if uint32(c4) < uint32(B) {
		goto cy
	}
	bR = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g5) <= uint32(B) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bR | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778123, r+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	g4 = 0
	c2 = 40
	c3 = 19630536
	kb = m.G0
	q = kb - 32
	m.G0 = q
	if uint32(c2) < uint32(A) {
		goto cB
	}
	bQ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g4) <= uint32(A) {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bQ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bQ | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778123, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	g3 = 0
	c0 = 40
	c1 = 19630536
	ka = m.G0
	p = ka - 32
	m.G0 = p
	if uint32(c0) < uint32(z) {
		goto cE
	}
	bP = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g3) <= uint32(z) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bP | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bP | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778123, p+16, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	g2 = 0
	cY = 40
	cZ = 19630536
	j9 = m.G0
	o = j9 - 32
	m.G0 = o
	if uint32(cY) < uint32(D) {
		goto cH
	}
	bO = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g2) <= uint32(D) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bO | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bO | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778123, o+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	g1 = 0
	cW = 40
	cX = 19630536
	j8 = m.G0
	n = j8 - 32
	m.G0 = n
	if uint32(cW) < uint32(H) {
		goto cK
	}
	bN = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g1) <= uint32(H) {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bN | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bN | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778123, n+16, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	g0 = 40
	j7 = m.G0
	X = j7 - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = g0
	iH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = iH | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = iH | base.I64_extend_i32_u(X+12)
	Fn8594(m, 16778292, X+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	gZ = 0
	cU = 40
	cV = 19630536
	j6 = m.G0
	l = j6 - 32
	m.G0 = l
	if uint32(cU) < uint32(U) {
		goto cN
	}
	bM = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gZ) <= uint32(U) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bM | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bM | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778123, l+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	gY = 40
	j5 = m.G0
	W = j5 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = gY
	iF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = iF | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = iF | base.I64_extend_i32_u(W+12)
	Fn8594(m, 16778292, W+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	gX = 0
	cS = 40
	cT = 19630536
	j4 = m.G0
	k = j4 - 32
	m.G0 = k
	if uint32(cS) < uint32(w) {
		goto cQ
	}
	bL = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gX) <= uint32(w) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bL | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bL | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778123, k+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	gW = 0
	cQ = 40
	cR = 19630536
	j3 = m.G0
	j = j3 - 32
	m.G0 = j
	if uint32(cQ) < uint32(S) {
		goto cS
	}
	bK = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gW) <= uint32(S) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bK | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bK | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778123, j+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8594(m, 19630480, 55, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	gV = 0
	cO = 40
	cP = 19630536
	j2 = m.G0
	i = j2 - 32
	m.G0 = i
	if uint32(cO) < uint32(R) {
		goto cU
	}
	bJ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(gV) <= uint32(R) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bJ | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bJ | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778123, i+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	en = (int32(uint32(ce)>>2) + 1) & 2147483646
	h2 = 0
	ax = b + 1732 + cd
cW:
	eo = ax + 4
	h3 = 32
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(eo))))
	h4 = h2<<(uint(h3)%64) | kB
	bE = 1000000000
	h5 = base.I64_div_u_s(h4, bE)
	*(*uint32)(unsafe.Add(a, uint32(eo))) = uint32(h5)
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	h6 = (h4-h5*bE)<<(uint(h3)%64) | kC
	h7 = base.I64_div_u_s(h6, bE)
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(h7)
	h8 = h6 - h7*bE
	ep = en + -2
	if ep != 0 {
		en = ep
		h2 = h8
		ax = ax + -8
		goto cW
	}
	if ce&4 != 0 {
		goto x
	}
	h9 = h8
	eq = ax
	goto bg
bj:
	a5 = base.I64_extend_i32_u(es)
	cg = S << 2
	ch = cg + -4
	if ch != 0 {
		goto cX
	}
	ii = 0
	ew = b + 1740 + cg
cY:
	ex = ew + -4
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(ex))))
	kI = base.I64_div_u_s(ii<<32|kH, a5)
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(kI)
cZ:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+1900))
	ci = jI
	goto bk
cX:
	ia = 0
	ay = cg + (b + 1740) + -8
	et = (int32(uint32(ch)>>2) + 1) & 2147483646
c0:
	eu = ay + 4
	ib = 32
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(eu))))
	ic = ia<<(uint(ib)%64) | kF
	id = base.I64_div_u_s(ic, a5)
	*(*uint32)(unsafe.Add(a, uint32(eu))) = uint32(id)
	kG = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	ie = (ic-id*a5)<<(uint(ib)%64) | kG
	ig = base.I64_div_u_s(ie, a5)
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(ig)
	ih = ie - ig*a5
	ev = et + -2
	if ev != 0 {
		ia = ih
		ay = ay + -8
		et = ev
		goto c0
	}
	if ch&4 != 0 {
		goto cZ
	}
	ii = ih
	ew = ay
	goto cY
bl:
	w = ci
	goto bm
bo:
	ey = 0
	if w == 1 {
		eJ = ey
		eK = ey
		goto c1
	}
	ez = 0
	aN = b + 1740
	bb = b + 1080
	eA = ez
	eB = ez
c2:
	eC = *(*int32)(unsafe.Add(a, uint32(bb)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	cj = eC + jJ
	eD = cj + eB&1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eD
	eE = 4
	eF = aN + eE
	eG = *(*int32)(unsafe.Add(a, uint32(bb+eE)))
	jK = *(*int32)(unsafe.Add(a, uint32(eF)))
	ck = eG + jK
	eH = ck + (base.B2i32(uint32(cj) < uint32(eC)) | base.B2i32(uint32(eD) < uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH
	cl = base.B2i32(uint32(ck) < uint32(eG)) | base.B2i32(uint32(eH) < uint32(ck))
	eI = 8
	cm = eA + 2
	if w&62 != cm {
		aN = aN + eI
		bb = bb + eI
		eA = cm
		eB = cl
		goto c2
	}
	if w&1 == 0 {
		goto c3
	}
	eJ = cm
	eK = cl
c1:
	eL = eJ << 2
	eM = b + 1740 + eL
	eN = *(*int32)(unsafe.Add(a, uint32(b+1080+eL)))
	jL = *(*int32)(unsafe.Add(a, uint32(eM)))
	cn = eN + jL
	eO = cn + eK
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO
	if uint32(cn) < uint32(eN) {
		goto P
	}
	if !(uint32(eO) < uint32(cn)) {
		az = w
		goto l
	}
P:
	if w == 40 {
		goto cP
	}
	eP = 1
	*(*int32)(unsafe.Add(a, uint32(b+1740+w<<2))) = eP
	az = w + eP
	goto l
c3:
	if cl == 0 {
		az = w
		goto l
	}
	goto P
bp:
	U = az
	goto bq
y:
	be = T
	C = aM + 1
	goto z
bt:
	eU = 2
	eV = T << (uint(eU) % 32)
	eW = eV + -4
	eX = int32(uint32(eW)>>(uint(eU)%32)) + 1
	eY = eX & 3
	if 12 <= uint32(eW) {
		goto c4
	}
	io = 0
	e5 = b + 1080
c5:
	ip = io
	bd = e5
	e6 = eY << 2
c6:
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(bd))))
	iq = kN*10 + ip
	*(*uint32)(unsafe.Add(a, uint32(bd))) = uint32(iq)
	ir = int64(uint64(iq) >> 32)
	e7 = e6 + -4
	if e7 != 0 {
		ip = ir
		bd = bd + 4
		e6 = e7
		goto c6
	}
	dq = ir
c7:
	if dq == 0 {
		co = T
		goto c8
	}
	if T == 40 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b+1080+eV))) = base.I32_wrap_i64(dq)
	co = T + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = co
	be = co
	C = aM
	goto z
c4:
	ij = 0
	af = b + 1080
	eZ = eX & 2147483644
c9:
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	bF = 10
	ik = kJ*bF + ij
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(ik)
	e0 = af + 4
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(e0))))
	bG = 32
	il = kK*bF + int64(uint64(ik)>>(uint(bG)%64))
	*(*uint32)(unsafe.Add(a, uint32(e0))) = uint32(il)
	e1 = af + 8
	kL = int64(*(*uint32)(unsafe.Add(a, uint32(e1))))
	im = kL*bF + int64(uint64(il)>>(uint(bG)%64))
	*(*uint32)(unsafe.Add(a, uint32(e1))) = uint32(im)
	e2 = af + 12
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(e2))))
	in = kM*bF + int64(uint64(im)>>(uint(bG)%64))
	*(*uint32)(unsafe.Add(a, uint32(e2))) = uint32(in)
	dp = int64(uint64(in) >> (uint(bG) % 64))
	e3 = af + 16
	e4 = eZ + -4
	if e4 != 0 {
		ij = dp
		af = e3
		eZ = e4
		goto c9
	}
	if eY == 0 {
		dq = dp
		goto c7
	}
	io = dp
	e5 = e3
	goto c5
bx:
	e8 = b + 1412
	cp = b + 1248
	cq = 164
	base.MemoryCopy(m, e8, cp, cq)
	e9 = Fn11154(m, e8, 1)
	a = m.M
	fa = b + 1576
	base.MemoryCopy(m, fa, cp, cq)
	fb = Fn11154(m, fa, 2)
	a = m.M
	fc = b + 1740
	base.MemoryCopy(m, fc, cp, cq)
	fd = Fn11154(m, fc, 3)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(e9)+160))
	ff = *(*int32)(unsafe.Add(a, uint32(fb)+160))
	fg = *(*int32)(unsafe.Add(a, uint32(fd)+160))
	H = be
	I = 0
da:
	if 41 <= uint32(H) {
		goto cJ
	}
	fh = I + 1
	bg = 0
db:
	if H<<2 == bg {
		goto dc
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b+1080+bg)))
	if jN == 0 {
		bg = bg + 4
		goto db
	}
	if uint32(fg) < uint32(H) {
		goto dd
	}
	D = fg
de:
	if 41 <= uint32(D) {
		goto cG
	}
	bh = D << 2
df:
	if bh == 0 {
		goto dg
	}
	fi = bh + -4
	fj = *(*int32)(unsafe.Add(a, uint32(fi+(b+1080))))
	fk = *(*int32)(unsafe.Add(a, uint32(b+1736+bh)))
	if fj == fk {
		bh = fi
		goto df
	}
	if uint32(fj) < uint32(fk) {
		bj = H
		cw = 0
		goto Q
	}
dg:
	fl = 1
	if D == fl {
		fx = 0
		fy = fl
		goto dh
	}
	fm = 1
	aO = b + 1080
	bi = b + 1740
	fn = 0
	fo = fm
di:
	fp = *(*int32)(unsafe.Add(a, uint32(aO)))
	jO = *(*int32)(unsafe.Add(a, uint32(bi)))
	fq = -1
	cr = fp + (jO ^ fq)
	fr = cr + fo&1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fr
	fs = 4
	ft = aO + fs
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	jP = *(*int32)(unsafe.Add(a, uint32(bi+fs)))
	cs = fu + (jP ^ fq)
	fv = cs + (base.B2i32(uint32(cr) < uint32(fp)) | base.B2i32(uint32(fr) < uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv
	ct = base.B2i32(uint32(cs) < uint32(fu)) | base.B2i32(uint32(fv) < uint32(cs))
	fw = 8
	cu = fn + 2
	if D&62 != cu {
		aO = aO + fw
		bi = bi + fw
		fn = cu
		fo = ct
		goto di
	}
	if D&fm == 0 {
		goto dj
	}
	fx = cu
	fy = ct
dh:
	fz = fx << 2
	fA = b + 1080 + fz
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	jQ = *(*int32)(unsafe.Add(a, uint32(fd+fz)))
	cv = fB + (jQ ^ -1)
	fC = cv + fy
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC
	if uint32(cv) < uint32(fB) {
		goto n
	}
	if uint32(fC) < uint32(cv) {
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
		aW = x
		aX = C
		goto c
	}
	gU = x - I
	if gU == 0 {
		aW = x
		aX = C
		goto c
	}
	base.MemoryFill(m, b+44+I, int32(48), gU)
	aW = x
	aX = C
	goto c
dk:
	j1 = m.G0
	V = j1 - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	iB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = iB | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = iB | base.I64_extend_i32_u(V+12)
	Fn8594(m, 16778292, V+16, 19641544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	c6 = aS
	c7 = 0
	t = x
	goto by
dd:
	D = H
	goto de
Q:
	if uint32(ff) < uint32(bj) {
		goto dm
	}
	z = ff
dn:
	if 41 <= uint32(z) {
		goto cD
	}
	bk = z << 2
do:
	if bk == 0 {
		goto R
	}
	fD = bk + -4
	fE = *(*int32)(unsafe.Add(a, uint32(fD+(b+1080))))
	fF = *(*int32)(unsafe.Add(a, uint32(b+1572+bk)))
	if fE == fF {
		bk = fD
		goto do
	}
	if uint32(fF) <= uint32(fE) {
		goto R
	}
	bm = bj
	cC = cw
dp:
	if uint32(fe) < uint32(bm) {
		goto dq
	}
	A = fe
dr:
	if 41 <= uint32(A) {
		goto cA
	}
	bn = A << 2
ds:
	if bn == 0 {
		goto S
	}
	fY = bn + -4
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+(b+1080))))
	f0 = *(*int32)(unsafe.Add(a, uint32(b+1408+bn)))
	if fZ == f0 {
		bn = fY
		goto ds
	}
	if uint32(f0) <= uint32(fZ) {
		goto S
	}
	cI = cC
	bp = bm
dt:
	if uint32(K) < uint32(bp) {
		goto du
	}
	B = K
dv:
	if 41 <= uint32(B) {
		goto cx
	}
	bq = B << 2
dw:
	if bq == 0 {
		goto T
	}
	gj = bq + -4
	gk = *(*int32)(unsafe.Add(a, uint32(gj+(b+1080))))
	gl = *(*int32)(unsafe.Add(a, uint32(b+1244+bq)))
	if gk == gl {
		bq = gj
		goto dw
	}
	if uint32(gl) <= uint32(gk) {
		goto T
	}
	aA = bp
	gF = cI
dx:
	if I == c {
		goto dk
	}
	j0 = gF + 48
	*(*uint8)(unsafe.Add(a, uint32(b+44+I))) = uint8(j0)
	if aA != 0 {
		goto dy
	}
	aS = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = aS
	if fh != x {
		H = aS
		I = fh
		goto da
	}
	goto dl
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = D
	bj = D
	cw = 8
	goto Q
dj:
	if ct == 0 {
		goto L
	}
	goto n
dm:
	z = bj
	goto dn
R:
	if z == 0 {
		goto o
	}
	fG = 1
	if z == fG {
		fS = 0
		fT = fG
		goto dz
	}
	fH = 1
	aP = b + 1080
	bl = b + 1576
	fI = 0
	fJ = fH
dA:
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	jR = *(*int32)(unsafe.Add(a, uint32(bl)))
	fL = -1
	cx = fK + (jR ^ fL)
	fM = cx + fJ&1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fM
	fN = 4
	fO = aP + fN
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	jS = *(*int32)(unsafe.Add(a, uint32(bl+fN)))
	cy = fP + (jS ^ fL)
	fQ = cy + (base.B2i32(uint32(cx) < uint32(fK)) | base.B2i32(uint32(fM) < uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ
	cz = base.B2i32(uint32(cy) < uint32(fP)) | base.B2i32(uint32(fQ) < uint32(cy))
	fR = 8
	cA = fI + 2
	if z&62 != cA {
		aP = aP + fR
		bl = bl + fR
		fI = cA
		fJ = cz
		goto dA
	}
	if z&fH == 0 {
		goto dB
	}
	fS = cA
	fT = cz
dz:
	fU = fS << 2
	fV = b + 1080 + fU
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	jT = *(*int32)(unsafe.Add(a, uint32(fb+fU)))
	cB = fW + (jT ^ -1)
	fX = cB + fT
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX
	if uint32(cB) < uint32(fW) {
		goto o
	}
	if !(uint32(fX) < uint32(cB)) {
		goto M
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = z
	bm = z
	cC = cw | 4
	goto dp
dB:
	if cz == 0 {
		goto M
	}
	goto o
dq:
	A = bm
	goto dr
S:
	if A == 0 {
		goto p
	}
	f1 = 1
	if A == f1 {
		gd = 0
		ge = f1
		goto dC
	}
	f2 = 1
	aQ = b + 1080
	bo = b + 1412
	f3 = 0
	f4 = f2
dD:
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jU = *(*int32)(unsafe.Add(a, uint32(bo)))
	f6 = -1
	cD = f5 + (jU ^ f6)
	f7 = cD + f4&1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f7
	f8 = 4
	f9 = aQ + f8
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	jV = *(*int32)(unsafe.Add(a, uint32(bo+f8)))
	cE = ga + (jV ^ f6)
	gb = cE + (base.B2i32(uint32(cD) < uint32(f5)) | base.B2i32(uint32(f7) < uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb
	cF = base.B2i32(uint32(cE) < uint32(ga)) | base.B2i32(uint32(gb) < uint32(cE))
	gc = 8
	cG = f3 + 2
	if A&62 != cG {
		aQ = aQ + gc
		bo = bo + gc
		f3 = cG
		f4 = cF
		goto dD
	}
	if A&f2 == 0 {
		goto dE
	}
	gd = cG
	ge = cF
dC:
	gf = gd << 2
	gg = b + 1080 + gf
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	jW = *(*int32)(unsafe.Add(a, uint32(e9+gf)))
	cH = gh + (jW ^ -1)
	gi = cH + ge
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi
	if uint32(cH) < uint32(gh) {
		goto p
	}
	if !(uint32(gi) < uint32(cH)) {
		goto N
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = A
	cI = cC + 2
	bp = A
	goto dt
dE:
	if cF == 0 {
		goto N
	}
	goto p
du:
	B = bp
	goto dv
T:
	if B == 0 {
		goto q
	}
	gm = 1
	if B == gm {
		gz = 0
		gA = gm
		goto dF
	}
	gn = 1
	aR = b + 1080
	br = b + 1248
	gp = 0
	gq = gn
dG:
	gr = *(*int32)(unsafe.Add(a, uint32(aR)))
	jX = *(*int32)(unsafe.Add(a, uint32(br)))
	gs = -1
	cJ = gr + (jX ^ gs)
	gt = cJ + gq&1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gt
	gu = 4
	gv = aR + gu
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	jY = *(*int32)(unsafe.Add(a, uint32(br+gu)))
	cK = gw + (jY ^ gs)
	gx = cK + (base.B2i32(uint32(cJ) < uint32(gr)) | base.B2i32(uint32(gt) < uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx
	cL = base.B2i32(uint32(cK) < uint32(gw)) | base.B2i32(uint32(gx) < uint32(cK))
	gy = 8
	cM = gp + 2
	if B&62 != cM {
		aR = aR + gy
		br = br + gy
		gp = cM
		gq = cL
		goto dG
	}
	if B&gn == 0 {
		goto dH
	}
	gz = cM
	gA = cL
dF:
	gB = gz << 2
	gC = b + 1080 + gB
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	jZ = *(*int32)(unsafe.Add(a, uint32(b+1248+gB)))
	cN = gD + (jZ ^ -1)
	gE = cN + gA
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE
	if uint32(cN) < uint32(gD) {
		goto q
	}
	if !(uint32(gE) < uint32(cN)) {
		goto O
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = B
	aA = B
	gF = cI + 1
	goto dx
dH:
	if cL == 0 {
		goto O
	}
	goto q
dy:
	gG = 2
	gH = aA << (uint(gG) % 32)
	gI = gH + -4
	gJ = int32(uint32(gI)>>(uint(gG)%32)) + 1
	gK = gJ & 3
	if 12 <= uint32(gI) {
		goto dI
	}
	ix = 0
	gR = b + 1080
dJ:
	iy = ix
	bs = gR
	gS = gK << 2
dK:
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	iz = kS*10 + iy
	*(*uint32)(unsafe.Add(a, uint32(bs))) = uint32(iz)
	iA = int64(uint64(iz) >> 32)
	gT = gS + -4
	if gT != 0 {
		iy = iA
		bs = bs + 4
		gS = gT
		goto dK
	}
	ds = iA
dL:
	if ds == 0 {
		aS = aA
		goto U
	}
	if aA == 40 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b+1080+gH))) = base.I32_wrap_i64(ds)
	aS = aA + 1
	goto U
dI:
	is = 0
	ag = b + 1080
	gL = gJ & 2147483644
dM:
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	bH = 10
	it = kO*bH + is
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(it)
	gM = ag + 4
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(gM))))
	bI = 32
	iu = kP*bH + int64(uint64(it)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(gM))) = uint32(iu)
	gN = ag + 8
	kQ = int64(*(*uint32)(unsafe.Add(a, uint32(gN))))
	iv = kQ*bH + int64(uint64(iu)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(gN))) = uint32(iv)
	gO = ag + 12
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(gO))))
	iw = kR*bH + int64(uint64(iv)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(gO))) = uint32(iw)
	dr = int64(uint64(iw) >> (uint(bI) % 64))
	gP = ag + 16
	gQ = gL + -4
	if gQ != 0 {
		is = dr
		ag = gP
		gL = gQ
		goto dM
	}
	if gK == 0 {
		ds = dr
		goto dL
	}
	ix = dr
	gR = gP
	goto dJ
cV:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cO
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bJ | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bJ | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cO
	iC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = iC | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iC | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cQ
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bK | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bK | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cQ
	iD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = iD | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = iD | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cS
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bL | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bL | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cS
	iE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iE | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iE | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cU
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bM | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bM | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cU
	iG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = iG | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = iG | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cW
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bN | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bN | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cW
	iI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iI | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = iI | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cY
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bO | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bO | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cY
	iJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iJ | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iJ | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bP | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bP | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c0
	iK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = iK | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = iK | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bQ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bQ | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c2
	iL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = iL | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = iL | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c4
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bR | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c4
	iM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = iM | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = iM | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bS | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bS | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	iP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iP | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iP | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	iO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iO | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iO | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	hq = 0
	de = 40
	df = 19630536
	kn = m.G0
	s = kn - 32
	m.G0 = s
	if uint32(de) < uint32(Z) {
		goto dN
	}
	bW = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(hq) <= uint32(Z) {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bW | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bW | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778123, s+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	hp = 40
	km = m.G0
	ab = km - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = hp
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = hp
	i2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = i2 | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = i2 | base.I64_extend_i32_u(ab+12)
	Fn8594(m, 16778292, ab+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	iQ = 0
	ah = b + 1248
	hc = ha & 2147483644
dQ:
	kT = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	bT = 5
	iR = kT*bT + iQ
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(iR)
	hd = ah + 4
	kU = int64(*(*uint32)(unsafe.Add(a, uint32(hd))))
	bU = 32
	iS = kU*bT + int64(uint64(iR)>>(uint(bU)%64))
	*(*uint32)(unsafe.Add(a, uint32(hd))) = uint32(iS)
	he = ah + 8
	kV = int64(*(*uint32)(unsafe.Add(a, uint32(he))))
	iT = kV*bT + int64(uint64(iS)>>(uint(bU)%64))
	*(*uint32)(unsafe.Add(a, uint32(he))) = uint32(iT)
	hf = ah + 12
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(hf))))
	iU = kW*bT + int64(uint64(iT)>>(uint(bU)%64))
	*(*uint32)(unsafe.Add(a, uint32(hf))) = uint32(iU)
	dt = int64(uint64(iU) >> (uint(bU) % 64))
	hg = ah + 16
	hh = hc + -4
	if hh != 0 {
		iQ = dt
		ah = hg
		hc = hh
		goto dQ
	}
	if hb == 0 {
		du = dt
		goto bC
	}
	iV = dt
	hi = hg
	goto bA
bD:
	if K == 40 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b+1248+g8))) = base.I32_wrap_i64(du)
	aT = K + 1
	goto A
bE:
	Z = c6
	goto bF
dR:
	if c7 != 0 {
		dc = 49
		goto V
	}
	kl = 49
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(kl)
	hn = 48
	ho = t + -1
	if ho == 0 {
		dc = hn
		goto V
	}
	base.MemoryFill(m, b+45, int32(48), ho)
	dc = hn
V:
	dd = C + 1
	if bf < G {
		E = t
		ai = dd
		goto b
	}
	if uint32(c) <= uint32(t) {
		E = t
		ai = dd
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b+44+t))) = uint8(dc)
	E = t + 1
	ai = dd
	goto b
dS:
	bv = 0
	bw = 19641512
	kk = m.G0
	f = kk - 32
	m.G0 = f
	if uint32(c) < uint32(bv) {
		goto dT
	}
	if uint32(c) < uint32(t) {
		goto dU
	}
	bV = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bv) <= uint32(t) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bV | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bV | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	kj = m.G0
	aa = kj - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = da
	iZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = iZ | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = iZ | base.I64_extend_i32_u(aa+12)
	Fn8594(m, 16778292, aa+16, 19641496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if uint32(c) < uint32(t) {
		goto dS
	}
	aV = t
dX:
	if aV == 0 {
		goto dR
	}
	db = aV + -1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(db+(b+44)))))
	if kg == 57 {
		aV = db
		goto dX
	}
	hl = b + 44 + db
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	ki = kh + 1
	*(*uint8)(unsafe.Add(a, uint32(hl))) = uint8(ki)
	hm = t - aV
	if hm == 0 {
		E = t
		ai = C
		goto b
	}
	base.MemoryFill(m, b+44+aV, int32(48), hm)
	E = t
	ai = C
	goto b
B:
	if c7 != 0 {
		aW = 0
		aX = C
		goto c
	}
	da = t + -1
	if uint32(c) <= uint32(da) {
		goto dW
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(b+44+da))))
	if kf&1 == 0 {
		E = t
		ai = C
		goto b
	}
	goto C
dV:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bV | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bV | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	i1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i1 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i1 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	i0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i0 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i0 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = de
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bW | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bW | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = de
	i3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = i3 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = i3 | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bX | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bX | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	i5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i5 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i5 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	i4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i4 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i4 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	hr = 20102501
	goto aU
aV:
	hs = 20102501
	goto aW
aX:
	bA = hr
	goto aY
aZ:
	bB = 1
	goto a0
a1:
	hA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(hA)
	if l3&65535 != 0 {
		goto dY
	}
	hB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 19630223
	aj = bB
	ak = hB
	al = bA
	am = b + 1740
	goto a
a3:
	Fn8672(m, 19632144, 31, 19632176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn8672(m, 19632092, 33, 19632128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = di
	ku = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+36)) = uint16(ku)
	a0 = 4
	goto e
a5:
	hz = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hz)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19631681
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hz)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	dh = L - aZ
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dh
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aY + aZ
	if uint32(dh) < uint32(N) {
		goto dZ
	}
	a0 = 3
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 19631681
	kt = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(kt)
	di = N
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aY
	hu = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hu)
	hv = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19630224
	hw = hv - dg
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hw
	hx = 3
	if uint32(N) <= uint32(L) {
		a0 = hx
		goto e
	}
	hy = N - L
	if uint32(hy) <= uint32(hw) {
		a0 = hx
		goto e
	}
	di = hy + dg
	goto r
dZ:
	di = N - dh
	goto r
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+1756)) = N
	kx = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1752)) = uint16(kx)
	*(*int32)(unsafe.Add(a, uint32(b)+1748)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 19630224
	aj = bB
	ak = hA
	al = bA
	am = b + 1740
	goto a
}
func Fn9803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fj, fk, b, bm, fl, fm, fn, fo, aK, bn, b8, fp, b9, ca, cb, cc int32
	var cd, ce, fq, bo, bp, cf, cg, ch, fr, ci, fs, ft, fu, v, cj, ab int32
	var fv, fw, ck, al, cl, aL, cm, fx, fy, fz, n, cn, co, fA, cp, fB int32
	var fC, cq, cr, fD, bq, fE, fF, cs, fG, ac, fH, ct, cu, fI, fJ, fK int32
	var fL, fM, aM, br, cv, bs, cw, bt, bu, cx, bv, cy, cz, bw, cA, bx int32
	var cB, cC, cD, fN, cE, cF, cG, fO, cH, cI, cJ, fP, cK, cL, fQ, aw int32
	var cM, by, bz, bA, cN, bB, cO, cP, cQ, cR, bC, cS, bD, fR, fS, aN int32
	var fT, aO, bE, cT, bF, cU, bG, bH, cV, bI, cW, cX, bJ, cY, bK, cZ int32
	var c0, c1, fU, c2, c3, c4, fV, c5, c6, c7, fW, c8, c9, fX, da, db int32
	var bL, fY, fZ, f0, f1, dc, K, f2, dd, ax, de, w, bM, f3, ad, bN int32
	var f4, f5, f6, df, dg, am, f7, dh, di, f8, dj, f9, dk, dl, ga, dm int32
	var dn, do, gb, ay, dp, dq, dr, aP, aQ, az, gc, ds, gd, ge, dt, aR int32
	var du, gf, gg, gh, an, dv, dw, gi, gj, gk, gl, aS, dx, gm, dy, l int32
	var gn, ao, aT, dz, gp, gq, gr, gs, bO, gt, L, gu, aU, bP, aV, aW int32
	var gv, gw, gx, dA, dB, dC, bQ, gy, gz, dD, gA, gB, gC, aA, dE, ap int32
	var aq, gD, gE, gF, dF, gG, gH, ae, dG, dH, gI, gJ, gK, gL, dI, gM int32
	var o, gN, gO, dJ, gP, j, dK, aX, gQ, aY, gR, gS, gT, gU, aZ, gV int32
	var gW, dL, dM, dN, gX, dO, dP, gY, gZ, g0, dQ, g1, g2, af, dR, dS int32
	var g3, g4, g5, g6, dT, g7, p, g8, g9, dU, ha, k, dV, a0, hb, a1 int32
	var hc, hd, he, hf, a2, hg, hh, dW, dX, dY, hi, hj, hk, hl, dZ, bR int32
	var d0, hm, hn, d1, ho, hp, ag, d2, d3, hq, hr, hs, ht, d4, bS, ar int32
	var bT, hu, ah, bU, hv, hw, hx, d5, d6, as, hy, d7, d8, hz, d9, hA int32
	var ea, eb, hB, ec, ed, ee, hC, aB, ef, eg, eh, a3, a4, aC, a5, ei int32
	var hD, hE, hF, hG, bV, a6, hH, hI, hJ, at, a7, ej, hK, hL, hM, hN int32
	var ek, el, em, en, eo, ep, bW, eq, er, es, hO, hP, hQ, et, hR, hS int32
	var hT, au, eu, ev, a8, hU, hV, ew, ex, aD, hW, hX, ey, hY, ez, eA int32
	var hZ, h0, a9, eB, eC, h1, h2, h3, ai, aj, ak, h4, h5, eD, eE, aE int32
	var aF, aG, x, h6, h7, eF, eG, h8, h9, eH, eI, ba, bX, eJ, bY, eK int32
	var bZ, b0, eL, b1, eM, eN, b2, eO, b3, eP, eQ, eR, ia, eS, eT, eU int32
	var ib, eV, eW, eX, ic, eY, eZ, id, bb, bc, bd, e0, aH, e1, N, q int32
	var y, ie, ig, e2, be, e3, e4, ih, av, ii, ij, e5, ik, il int32
	var im, aI, z, in, io, e6, e7, e8, aJ, c, d, e, f, g, h, i int64
	var A, O, B, bf, e9, C, P, D, Q, r, bg, R, bh, E, S, F int64
	var T, s, U, G, V, H, W, t, X, I, Y, J, Z, u, aa, ip int64
	var b4, iq, fa, fb, bi, ir, is, it, iu, iv, iw, ix, iy, b5, iz, fc int64
	var fd, bj, iA, iB, b6, iC, fe, ff, bk, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int64
	var fg, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, b7, jr, fh, fi int64
	var bl int64
	_, _, _, _, _, _, _ = fp, fI, ga, gD, gY, hB, ik
	fj = 0
	fk = m.G0
	b = fk - 512
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, _consts[26]))
	if bm <= -1 {
		goto S
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = bm + 1
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if fm == fl {
		goto T
	}
	fn = 0
	fo = m.G0
	aK = fo - 16
	m.G0 = aK
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bn == 1 {
		goto U
	}
	b8 = bn
V:
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(b8)
	if bn != 1 {
		goto f
	}
	fp = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ca = 1
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(aK)+15)) = uint8(b9)
	if b9 == ca {
		goto W
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[29]))
	if cc == cb {
		goto X
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[30]))
	fq = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, _consts[31])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[29])) = cd
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(cd)
	bo = cb
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(ce+bo)))
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg
	if cg != 0 {
		goto x
	}
	Fn2144(m, bp)
	a = m.M
x:
	ch = bo + 4
	if cc<<2 != ch {
		bo = ch
		goto Y
	}
	if fq == 0 {
		goto f
	}
	Fn12725(m, ce)
	a = m.M
f:
	m.G0 = aK + 16
T:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn8609(m, b+48, 19595804, l1, l2, b+16, 3)
	a = m.M
	im = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if im != 1 {
		goto Z
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = fu
	q = fs
	y = ft
a:
	if N != 1 {
		goto aa
	}
	if y != 0 {
		goto ab
	}
	ie = 0
	ig = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = ig + 88
	be = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = q
	if be == ie {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e3 {
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e4
	if e4 != 0 {
		goto c
	}
	Fn2144(m, be)
	a = m.M
c:
	e5 = 0
ac:
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = il + -1
	m.G0 = b + 512
	return e5
g:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = e0 + -1
	if e0 != 1 {
		N = bb
		q = bc
		y = bd
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+260)))
	Fn9752(m, aH+8)
	a = m.M
	if aH == -1 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = e1 + -1
	if e1 != 1 {
		goto y
	}
	Fn12725(m, aH)
	a = m.M
y:
	N = bb
	q = bc
	y = bd
	goto a
b:
	if x == 0 {
		goto h
	}
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if h6 < h7 {
		goto ad
	}
	Fn8601(m, x)
	a = m.M
h:
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if h8 < h9 {
		goto z
	}
	Fn8601(m, v)
	a = m.M
i:
	ba = b + 264
	bX = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bX == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if eJ == 0 {
		goto ae
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ba)))
	jq = *(*int64)(unsafe.Add(a, uint32(bY)))
	eK = eJ
	bZ = bY
	b0 = bY + 8
	b7 = (jq ^ -1) & -9187201950435737472
af:
	if b7 != 0 {
		b2 = bZ
		eO = b0
		bl = b7
		goto ag
	}
	eL = bZ
	b1 = b0
ah:
	eM = b1 + 8
	eN = eL + -96
	jr = *(*int64)(unsafe.Add(a, uint32(b1)))
	fh = -9187201950435737472
	fi = jr & fh
	if fi == fh {
		eL = eN
		b1 = eM
		goto ah
	}
	b2 = eN
	eO = eM
	bl = fi ^ -9187201950435737472
ag:
	b3 = b2 + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bl)))>>3))*12
	eP = b3 + -12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR + -1
	if eR != 1 {
		goto ai
	}
	ia = *(*int32)(unsafe.Add(a, uint32(eP)))
	Fn8877(m, ia)
	a = m.M
ai:
	eS = b3 + -8
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU + -1
	if eU != 1 {
		goto aj
	}
	ib = *(*int32)(unsafe.Add(a, uint32(eS)))
	Fn9754(m, ib)
	a = m.M
aj:
	eV = b3 + -4
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX + -1
	if eX != 1 {
		goto ak
	}
	ic = *(*int32)(unsafe.Add(a, uint32(eV)))
	Fn8878(m, ic)
	a = m.M
ak:
	eY = eK + -1
	if eY != 0 {
		eK = eY
		bZ = b2
		b0 = eO
		b7 = (bl + -1) & bl
		goto af
	}
ae:
	eZ = bX * 12 & -8
	if eZ+bX == -25 {
		goto A
	}
	id = *(*int32)(unsafe.Add(a, uint32(ba)))
	Fn12725(m, id-eZ+-16)
	a = m.M
A:
	bb = aE
	bc = aF
	bd = aG
	goto g
B:
	gD = 0
	iU = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iU
	gE = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 511
	if gE == 2 {
		dI = 20506132
		goto al
	}
	gF = 20506128
	dF = b + 48
	gG = 0
	gH = m.G0
	ae = gH - 32
	m.G0 = ae
	dG = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gG
	dH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = dH
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = dG
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = gI
	iV = *(*int64)(unsafe.Add(a, uint32(dF)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = iV
	gJ = *(*int32)(unsafe.Add(a, _consts[33]))
	if gJ != 2 {
		goto am
	}
	Fn4273(m, dH)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dG
	gL = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if gL == gK {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = ae + 32
	dI = 20506132
al:
	if n != 0 {
		goto an
	}
	gM = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(gM)
ao:
	dP = 0
ap:
	gY = 0
	i4 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = i4
	gZ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 511
	if gZ == 2 {
		dT = 20506164
		goto aq
	}
	g0 = 20506160
	dQ = b + 48
	g1 = 0
	g2 = m.G0
	af = g2 - 32
	m.G0 = af
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = g1
	dS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = dS
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dR
	g3 = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = g3
	i5 = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = i5
	g4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if g4 != 2 {
		goto ar
	}
	Fn4273(m, dS)
	a = m.M
	g5 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dR
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if g6 == g5 {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = af + 32
	dT = 20506164
aq:
	if n != 0 {
		goto as
	}
	g7 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(g7)
at:
	bR = 0
au:
	d0 = 0
	je = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = je
	hm = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 511
	if hm == 2 {
		d4 = 20506148
		goto av
	}
	hn = 20506144
	d1 = b + 48
	ho = 0
	hp = m.G0
	ag = hp - 32
	m.G0 = ag
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ho
	d3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = d3
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = d2
	hq = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = hq
	jf = *(*int64)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = jf
	hr = *(*int32)(unsafe.Add(a, _consts[37]))
	if hr != 2 {
		goto aw
	}
	Fn4273(m, d3)
	a = m.M
	hs = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = d2
	ht = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ht == hs {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = ag + 32
	d4 = 20506148
av:
	if n == 0 {
		bW = d0
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	bT = b + 468
	hu = m.G0
	ah = hu - 16
	m.G0 = ah
	bU = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if bU == 20193232 {
		goto k
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bU+84)))
	if hv&536870912 != 0 {
		goto k
	}
	hw = Fn2627(m, bU, 20193232)
	a = m.M
	if hw != 0 {
		goto k
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	aC = -1
F:
	m.G0 = ah + 16
	if aC < 0 {
		goto ax
	}
	if aC == 0 {
		goto ay
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn9634(m, b+424, a5)
	a = m.M
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if ei == 0 {
		goto az
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ek = hF
	el = hD
	em = hE
	en = d0
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		goto G
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep
	if ep != 0 {
		goto G
	}
	Fn2144(m, a5)
	a = m.M
G:
	if ei == 0 {
		bW = en
		goto j
	}
	ai = ek
	aj = el
	ak = em
l:
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if h4 < h5 {
		goto aB
	}
	Fn8601(m, aq)
	a = m.M
	aE = ai
	aF = aj
	aG = ak
	x = ap
	goto b
H:
	Fn9805(m, b, aw+8)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < bQ {
		goto aC
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gz, 16907809)
	a = m.M
	aA = gy
m:
	if aA != 0 {
		dE = dA
		ap = dB
		aq = aA
		goto B
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		aW = bP
		goto I
	}
	aV = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		aW = aV
		goto I
	}
	Fn2144(m, w)
	a = m.M
	aW = aV
I:
	if -1 < az {
		goto aD
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+412))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aE = gx
	aF = gv
	aG = gw
	x = ax
	goto b
aE:
	Fn8570(m, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gt = m.G0
	L = gt - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 19759420
	gu = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+28)) = uint16(gu)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = L + 12
	Fn11145(m, L+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gs = m.G0
	bO = gs - 16
	m.G0 = bO
	if bm != -1 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, bO+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b8 = fn
	goto V
X:
	fr = 0
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(fr)
	goto f
W:
	Fn10203(m, aK+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	cj = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == cj {
		n = cj
		goto o
	}
	if ab == 20198636 {
		n = 0
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+87)))
	if fw&32 != 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < ck {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = ck + 1
aK:
	al = b + 48
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl + 1
aL:
	aL = Fn12722(m, 8)
	a = m.M
	if aL != 0 {
		goto aM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if co == cn {
		goto aN
	}
	Fn8690(m, b+48, co)
	a = m.M
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fA != 0 {
		goto aO
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(cp)
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(fB)
	cq = cp
aP:
	cr = *(*int32)(unsafe.Add(a, _consts[39]))
	if cr != 0 {
		bq = cr
		goto aQ
	}
	fD = Fn8643(m)
	a = m.M
	bq = fD
aQ:
	fE = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(bq)))
	cs = *(*int32)(unsafe.Add(a, _consts[40]))
	if cs != 0 {
		ac = cs
		goto aR
	}
	fG = Fn8644(m)
	a = m.M
	ac = fG
aR:
	fH = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	ct = m.T0[fH].(func(*base.Module, int32) int32)(m, fF)
	a = m.M
	cu = 8
	aI = *(*int64)(unsafe.Add(a, uint32(ac+cu)))
	z = *(*int64)(unsafe.Add(a, uint32(ac)))
	fI = 0
	in = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = in
	io = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = io
	e6 = *(*int64)(unsafe.Add(a, uint32(ac)+40))
	e7 = *(*int64)(unsafe.Add(a, uint32(ac)+48))
	e8 = *(*int64)(unsafe.Add(a, uint32(ac)+32))
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(cq)
	aJ = aI ^ base.I64_extend_i32_u(ct)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	O = (aJ<<(uint(c)%64) | aJ&d<<(uint(e)%64) | (aJ&f<<(uint(g)%64) | aJ&h<<(uint(i)%64)) | (int64(uint64(aI)>>(uint(i)%64))&h | int64(uint64(aI)>>(uint(g)%64))&f | (int64(uint64(aI)>>(uint(e)%64))&d | int64(uint64(aI)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bf = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ aJ*B
	e9 = *(*int64)(unsafe.Add(a, uint32(ac)+56))
	C = bf ^ e9
	P = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	D = e8 ^ (C*B ^ (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))))
	Q = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	r = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ D*B
	bg = z ^ -1
	R = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * bg
	bh = z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_rotl(R<<(uint(c)%64)|R&d<<(uint(e)%64)|(R&f<<(uint(g)%64)|R&h<<(uint(i)%64))|(int64(uint64(R)>>(uint(i)%64))&h|int64(uint64(R)>>(uint(g)%64))&f|(int64(uint64(R)>>(uint(e)%64))&d|int64(uint64(R)>>(uint(c)%64))))^r*bh, r)
	E = bf ^ e7
	S = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * A
	F = e6 ^ (E*B ^ (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))))
	T = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	s = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64)))) ^ F*B
	U = (s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))) * bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_rotl(U<<(uint(c)%64)|U&d<<(uint(e)%64)|(U&f<<(uint(g)%64)|U&h<<(uint(i)%64))|(int64(uint64(U)>>(uint(i)%64))&h|int64(uint64(U)>>(uint(g)%64))&f|(int64(uint64(U)>>(uint(e)%64))&d|int64(uint64(U)>>(uint(c)%64))))^s*bh, s)
	G = bf ^ e6
	V = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	H = e9 ^ (G*B ^ (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))))
	W = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	t = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ H*B
	X = (t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))) * bg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_rotl(X<<(uint(c)%64)|X&d<<(uint(e)%64)|(X&f<<(uint(g)%64)|X&h<<(uint(i)%64))|(int64(uint64(X)>>(uint(i)%64))&h|int64(uint64(X)>>(uint(g)%64))&f|(int64(uint64(X)>>(uint(e)%64))&d|int64(uint64(X)>>(uint(c)%64))))^t*bh, t)
	I = bf ^ e8
	Y = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	J = e7 ^ (I*B ^ (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))))
	Z = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	u = Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64)))) ^ J*B
	aa = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_rotl(aa<<(uint(c)%64)|aa&d<<(uint(e)%64)|(aa&f<<(uint(g)%64)|aa&h<<(uint(i)%64))|(int64(uint64(aa)>>(uint(i)%64))&h|int64(uint64(aa)>>(uint(g)%64))&f|(int64(uint64(aa)>>(uint(e)%64))&d|int64(uint64(aa)>>(uint(c)%64))))^u*bh, u)
	Fn9804(m, b+48, b+cu, n, b+200)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if fJ != 1 {
		goto aS
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = b + 200
	br = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if br == 0 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if cv == 0 {
		goto aT
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	ip = *(*int64)(unsafe.Add(a, uint32(bs)))
	cw = cv
	bt = bs
	bu = bs + 8
	b4 = (ip ^ -1) & -9187201950435737472
aU:
	if b4 != 0 {
		bw = bt
		cA = bu
		bi = b4
		goto aV
	}
	cx = bt
	bv = bu
aW:
	cy = bv + 8
	cz = cx + -96
	iq = *(*int64)(unsafe.Add(a, uint32(bv)))
	fa = -9187201950435737472
	fb = iq & fa
	if fb == fa {
		cx = cz
		bv = cy
		goto aW
	}
	bw = cz
	cA = cy
	bi = fb ^ -9187201950435737472
aV:
	bx = bw + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bi)))>>3))*12
	cB = bx + -12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD + -1
	if cD != 1 {
		goto aX
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cB)))
	Fn8877(m, fN)
	a = m.M
aX:
	cE = bx + -8
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG + -1
	if cG != 1 {
		goto aY
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn9754(m, fO)
	a = m.M
aY:
	cH = bx + -4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ + -1
	if cJ != 1 {
		goto aZ
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cH)))
	Fn8878(m, fP)
	a = m.M
aZ:
	cK = cw + -1
	if cK != 0 {
		cw = cK
		bt = bw
		bu = cA
		b4 = (bi + -1) & bi
		goto aU
	}
aT:
	cL = br * 12 & -8
	if cL+br == -25 {
		goto J
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn12725(m, fQ-cL+-16)
	a = m.M
J:
	N = fM
	q = fK
	y = fL
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	n = b + 12
	goto o
a0:
	Fn8641(m, b+128, 19776964, 6, b+48)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	N = fz
	q = fx
	y = fy
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+28)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cm)
	goto a0
aO:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iT
	Fn8641(m, b+168, 19592849, 13, b+200)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	N = gr
	q = gp
	y = gq
	goto a
aN:
	fC = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(fC)
	cq = 1
	goto aP
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aw
	ir = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ix
	cM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cM == 0 {
		db = ct
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iy = *(*int64)(unsafe.Add(a, uint32(by)))
	bz = by + 8
	bA = by
	cN = cM
	b5 = (iy ^ -1) & -9187201950435737472
a1:
	if b5 != 0 {
		cR = bz
		bC = bA
		bj = b5
		goto a2
	}
	bB = bz
	cO = bA
a3:
	cP = bB + 8
	cQ = cO + -96
	iz = *(*int64)(unsafe.Add(a, uint32(bB)))
	fc = -9187201950435737472
	fd = iz & fc
	if fd == fc {
		bB = cP
		cO = cQ
		goto a3
	}
	cR = cP
	bC = cQ
	bj = fd ^ -9187201950435737472
a2:
	cS = 3
	bD = bC + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bj)))>>(uint(cS)%32)))*12
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bD + -12
	fR = *(*int32)(unsafe.Add(a, uint32(bD+-8)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+12)))
	if fS == cS {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(int32(4679))<<32 | base.I64_extend_i32_u(b+468)
	Fn8591(m, b+424, 16952208, b+472)
	a = m.M
	aN = Fn12723(m, 12)
	a = m.M
	if aN == 0 {
		goto aG
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = fT
	iA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(aN))) = iA
	aO = b + 48
	bE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bE == 0 {
		goto L
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if cT == 0 {
		goto a5
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aO)))
	iB = *(*int64)(unsafe.Add(a, uint32(bF)))
	cU = cT
	bG = bF
	bH = bF + 8
	b6 = (iB ^ -1) & -9187201950435737472
a6:
	if b6 != 0 {
		bJ = bG
		cY = bH
		bk = b6
		goto a7
	}
	cV = bG
	bI = bH
a8:
	cW = bI + 8
	cX = cV + -96
	iC = *(*int64)(unsafe.Add(a, uint32(bI)))
	fe = -9187201950435737472
	ff = iC & fe
	if ff == fe {
		cV = cX
		bI = cW
		goto a8
	}
	bJ = cX
	cY = cW
	bk = ff ^ -9187201950435737472
a7:
	bK = bJ + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bk)))>>3))*12
	cZ = bK + -12
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1 + -1
	if c1 != 1 {
		goto a9
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	Fn8877(m, fU)
	a = m.M
a9:
	c2 = bK + -8
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4 + -1
	if c4 != 1 {
		goto ba
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c2)))
	Fn9754(m, fV)
	a = m.M
ba:
	c5 = bK + -4
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7 + -1
	if c7 != 1 {
		goto bb
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c5)))
	Fn8878(m, fW)
	a = m.M
bb:
	c8 = cU + -1
	if c8 != 0 {
		cU = c8
		bG = bJ
		bH = cY
		b6 = (bk + -1) & bk
		goto a6
	}
a5:
	c9 = bE * 12 & -8
	if c9+bE == -25 {
		goto L
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	Fn12725(m, fX-c9+-16)
	a = m.M
L:
	bb = 1
	bc = 19578024
	bd = aN
	goto g
K:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bL != 0 {
		goto bc
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bb = f0
	bc = fY
	bd = fZ
	goto g
bd:
	db = bD
	goto K
a4:
	da = cN + -1
	if da != 0 {
		bz = cR
		bA = bC
		cN = da
		b5 = (bj + -1) & bj
		goto a1
	}
	goto bd
bc:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f1
	iE = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bL
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dc + 1
be:
	if n == 0 {
		dA = db
		dB = 0
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	f2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if f2 != 0 {
		goto bf
	}
	ax = 0
M:
	de = 0
	w = Fn3050(m, 19594444, 5, 1, de, de)
	a = m.M
	if w == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	bM = b + 424
	f3 = m.G0
	ad = f3 - 16
	m.G0 = ad
	bN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if bN == 20193232 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bN+84)))
	if f4&536870912 != 0 {
		goto p
	}
	f5 = Fn2627(m, bN, 20193232)
	a = m.M
	if f5 != 0 {
		goto p
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	az = -1
N:
	m.G0 = ad + 16
	if az < 0 {
		goto bg
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if az != 0 {
		goto bh
	}
	ds = 0
bi:
	aU = ds
	goto n
bf:
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		ax = K
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dd + 1
	ax = K
	goto M
bg:
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = ge + 88
	aR = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = gd
	if aR == 0 {
		goto bj
	}
	du = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gf = *(*int32)(unsafe.Add(a, _consts[43]))
	if gf == 2 {
		goto bk
	}
	gg = 0
	gh = m.G0
	an = gh - 16
	m.G0 = an
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gg
	dw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b + 511
	gi = *(*int32)(unsafe.Add(a, _consts[43]))
	if gi != 2 {
		goto bl
	}
	Fn4273(m, dw)
	a = m.M
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dv
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if gk == gj {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = an + 16
bk:
	gl = *(*int32)(unsafe.Add(a, _consts[44]))
	if du == gl {
		goto aE
	}
	aS = b + 56
	dx = 0
	gm = m.G0
	dy = 48
	l = gm - dy
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(dx)
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(gn)
	Fn11411(m, l+36, l+47)
	a = m.M
	iI = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(aS))) = iL
	m.G0 = l + dy
	iM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iP
	aU = du
	goto n
p:
	f6 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if f6 != 20225472 {
		goto bm
	}
	df = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if df != -1 {
		do = df
		goto P
	}
bm:
	dg = Fn2165(m, w)
	a = m.M
	if dg != -1 {
		do = dg
		goto P
	}
	am = Fn4125(m)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	if f7 == dh {
		goto bn
	}
	Fn4105(m, am)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	az = -1
	goto N
P:
	gb = Fn1781(m, K, w, do, ad+12)
	a = m.M
	if gb != -3 {
		goto bo
	}
	aP = 0
	aQ = -1
r:
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP
	az = aQ
	goto N
bn:
	di = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if di != 20193232 {
		goto bp
	}
	dk = 17036955
	dl = dh
bq:
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = am
	ga = Fn4103(m, dl, dk, ad)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto q
	}
	Fn2144(m, am)
	a = m.M
	goto q
bp:
	f8 = Fn2627(m, di, 20193232)
	a = m.M
	if f8 != 0 {
		goto br
	}
	dj = 17036996
bs:
	f9 = *(*int32)(unsafe.Add(a, _consts[6]))
	dk = dj
	dl = f9
	goto bq
br:
	dj = 17036955
	goto bs
bo:
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ay == 0 {
		dp = 0
		aP = dp
		aQ = dp
		goto r
	}
	dq = 1
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		aP = ay
		aQ = dq
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr + 1
	aP = ay
	aQ = dq
	goto r
bh:
	ds = gc
	goto bi
bj:
	ao = b + 392
	aT = Fn12722(m, 8)
	a = m.M
	if aT != 0 {
		goto bt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn11406(m, an+4)
	a = m.M
	goto O
bu:
	aU = fj
	goto n
bt:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aT))) = 19765396
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+28)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(dz)
	goto bu
aI:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if aU != 0 {
		dE = aW
		ap = ax
		aq = aU
		goto B
	}
	dA = aW
	dB = ax
	goto H
aC:
	if dC != 0 {
		dD = 0
		gA = Fn3050(m, dC, bQ, 1, dD, dD)
		a = m.M
		aA = gA
		goto m
	}
	if bQ == 0 {
		aA = 20275416
		goto m
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gC, 16907861)
	a = m.M
	aA = gB
	goto m
am:
	Fn8670(m, gF, ae+8)
	a = m.M
	goto C
bv:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ai = h3
	aj = h1
	ak = h2
	goto l
an:
	o = b + 312
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	gO = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = 0
	gP = m.G0
	j = gP - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = dJ
	dK = Fn1799(m, gN, gO, j+44)
	a = m.M
	if dK < dJ {
		goto bw
	}
	if dK == 0 {
		goto bx
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, aX)
	a = m.M
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gQ == 0 {
		goto by
	}
	iW = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = iZ
	dL = 1
bz:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dN
	if dN != 0 {
		goto d
	}
	Fn2144(m, aX)
	a = m.M
d:
	m.G0 = j + 96
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if gX != 0 {
		goto bv
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	if dO != 2 {
		dP = dO
		goto ap
	}
	goto ao
bA:
	Fn8570(m, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(gW)
	dL = 0
	goto bz
bx:
	gV = 512
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(gV)
	goto d
bw:
	aY = Fn4125(m)
	a = m.M
	if aY == 0 {
		goto bB
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	gS = *(*int32)(unsafe.Add(a, _consts[43]))
	if gS == 2 {
		goto bC
	}
	Fn8564(m, j+95)
	a = m.M
bC:
	gT = *(*int32)(unsafe.Add(a, _consts[44]))
	if gR == gT {
		goto bA
	}
	Fn8565(m, j+56, aY)
	a = m.M
bD:
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(gU)
	aZ = j + 56
	i0 = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = i3
	goto d
bB:
	Fn8566(m, j+56)
	a = m.M
	goto bD
ar:
	Fn8670(m, g0, af+8)
	a = m.M
	goto D
as:
	p = b + 352
	g8 = *(*int32)(unsafe.Add(a, uint32(n)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = 0
	ha = m.G0
	k = ha - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dU
	dV = Fn1799(m, g8, g9, k+44)
	a = m.M
	if dV < dU {
		goto bE
	}
	if dV == 0 {
		goto bF
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn8690(m, k, a0)
	a = m.M
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if hb == 0 {
		goto bG
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = i9
	dW = 1
bH:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dX {
		goto e
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dY
	if dY != 0 {
		goto e
	}
	Fn2144(m, a0)
	a = m.M
e:
	m.G0 = k + 96
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if hi != 1 {
		goto bI
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+380))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ai = hl
	aj = hj
	ak = hk
	goto l
bJ:
	Fn8570(m, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(hh)
	dW = 0
	goto bH
bF:
	hg = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(hg)
	goto e
bE:
	a1 = Fn4125(m)
	a = m.M
	if a1 == 0 {
		goto bK
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hd = *(*int32)(unsafe.Add(a, _consts[43]))
	if hd == 2 {
		goto bL
	}
	Fn8564(m, k+95)
	a = m.M
bL:
	he = *(*int32)(unsafe.Add(a, _consts[44]))
	if hc == he {
		goto bJ
	}
	Fn8565(m, k+56, a1)
	a = m.M
bM:
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(hf)
	a2 = k + 56
	ja = *(*int64)(unsafe.Add(a, uint32(a2)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = jd
	goto e
bK:
	Fn8566(m, k+56)
	a = m.M
	goto bM
bI:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	if dZ != 2 {
		bR = dZ
		goto au
	}
	goto at
aw:
	Fn8670(m, hn, ag+8)
	a = m.M
	goto E
j:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jm
	eq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	er = *(*int32)(unsafe.Add(a, uint32(b)+284))
	es = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bR == 2 {
		N = es
		q = eq
		y = er
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	jo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jp
	*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn8599(m, b+200, 20217688, l0)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hQ != 0 {
		goto bN
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+204))
	base.MemoryCopy(m, et+8, b+48, int32(72))
	e5 = et
	goto ac
ay:
	bW = 0
	goto j
az:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	ek = dE
	el = ar
	em = aC
	en = hN
	goto aA
ax:
	hG = m.G0
	bV = hG - 16
	m.G0 = bV
	a6 = Fn4125(m)
	a = m.M
	if a6 == 0 {
		fg = 0
		goto bO
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hI = *(*int32)(unsafe.Add(a, _consts[43]))
	if hI == 2 {
		goto bP
	}
	Fn8564(m, bV+15)
	a = m.M
bP:
	hJ = *(*int32)(unsafe.Add(a, _consts[44]))
	if hH == hJ {
		goto bQ
	}
	Fn8565(m, b+56, a6)
	a = m.M
	fg = 1
bO:
	*(*int64)(unsafe.Add(a, uint32(b+48))) = fg
	m.G0 = bV + 16
	jg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if jg != 1 {
		goto bR
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jk
bS:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+492))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ai = hK
	aj = hM
	ak = hL
	goto l
k:
	hx = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if hx != 20225472 {
		goto bT
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if d5 != -1 {
		ee = d5
		goto Q
	}
bT:
	d6 = Fn2165(m, ar)
	a = m.M
	if d6 != -1 {
		ee = d6
		goto Q
	}
	as = Fn4125(m)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(as+4)))
	d7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if hy == d7 {
		goto bU
	}
	Fn4105(m, as)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	aC = -1
	goto F
Q:
	hC = Fn1781(m, bS, ar, ee, ah+12)
	a = m.M
	if hC != -3 {
		goto bV
	}
	a3 = 0
	a4 = -1
t:
	*(*int32)(unsafe.Add(a, uint32(bT))) = a3
	aC = a4
	goto F
bU:
	d8 = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if d8 != 20193232 {
		goto bW
	}
	ea = 17036955
	eb = d7
bX:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ar
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = as
	hB = Fn4103(m, eb, ea, ah)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ed
	if ed != 0 {
		goto s
	}
	Fn2144(m, as)
	a = m.M
	goto s
bW:
	hz = Fn2627(m, d8, 20193232)
	a = m.M
	if hz != 0 {
		goto bY
	}
	d9 = 17036996
bZ:
	hA = *(*int32)(unsafe.Add(a, _consts[6]))
	ea = d9
	eb = hA
	goto bX
bY:
	d9 = 17036955
	goto bZ
bV:
	aB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aB == 0 {
		ef = 0
		a3 = ef
		a4 = ef
		goto t
	}
	eg = 1
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eh {
		a3 = aB
		a4 = eg
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eh + 1
	a3 = aB
	a4 = eg
	goto t
bQ:
	Fn8570(m, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	at = b + 472
	a7 = Fn12722(m, 8)
	a = m.M
	if a7 != 0 {
		goto b0
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	goto bS
b0:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a7))) = 19765396
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+28)) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ej)
	goto b1
bN:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+224))
	au = b + 48
	eu = *(*int32)(unsafe.Add(a, uint32(au)+52))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev + -1
	if ev != 1 {
		goto b2
	}
	Fn9750(m, b+100)
	a = m.M
b2:
	Fn9751(m, au)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+56))
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[26]))
	if hU < hV {
		goto b3
	}
	Fn8601(m, a8)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if aD == 0 {
		goto v
	}
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[26]))
	if hW < hX {
		goto b4
	}
	Fn8601(m, aD)
	a = m.M
v:
	eA = *(*int32)(unsafe.Add(a, uint32(au)+60))
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if hZ < h0 {
		a9 = eA
		goto R
	}
	Fn8601(m, eA)
	a = m.M
w:
	N = hT
	q = hR
	y = hS
	goto a
b3:
	ew = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ew {
		goto u
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ex
	if ex != 0 {
		goto u
	}
	Fn2144(m, a8)
	a = m.M
	goto u
R:
	eB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eC
	if eC != 0 {
		goto w
	}
	Fn2144(m, a9)
	a = m.M
	goto w
b4:
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	if !(ey < 1073741824) {
		hY = *(*int32)(unsafe.Add(a, uint32(au)+60))
		a9 = hY
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ez
	if ez != 0 {
		goto v
	}
	Fn2144(m, aD)
	a = m.M
	goto v
aB:
	eD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eD {
		aE = ai
		aF = aj
		aG = ak
		x = ap
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eE
	if eE != 0 {
		aE = ai
		aF = aj
		aG = ak
		x = ap
		goto b
	}
	Fn2144(m, aq)
	a = m.M
	aE = ai
	aF = aj
	aG = ak
	x = ap
	goto b
z:
	eH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eH {
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eI
	if eI != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
	goto i
ad:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
	goto h
ab:
	ii = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ij = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8567(m, y, ii, ij)
	a = m.M
	goto c
aa:
	ih = m.G0
	av = ih - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(av))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(av)
	Fn8594(m, 16780778, av+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gE, b, gF, cg, ch, bG, g, ci, gG, cj, ck, gH, gI, gJ, gK, cl int32
	var gL, gM, L, cm, cn, gN, gO, gP, gQ, co, V, cp, l, gR, gS, cq int32
	var aZ, gT, gU, gV, gW, W, cr, cs, gX, gY, gZ, g0, a0, ct, g1, cu int32
	var h, g2, X, a1, cv, cw, cx, g3, g4, g5, cy, cz, a2, g6, cA, bH int32
	var n, cB, cC, g7, cD, g8, g9, cE, aC, bI, ha, C, o, cF, cG, cH int32
	var aD, bJ, hb, D, p, cI, cJ, cK, aE, bK, hc, E, q, cL, cM, bL int32
	var hd, Y, cN, he, cO, cP, cQ, hf, cR, hg, hh, hi, hj, hk, N, hl int32
	var hm, cS, a3, hn, ho, hp, hq, Z, cT, cU, hr, hs, ht, hu, a4, cV int32
	var hv, cW, i, hw, aa, a5, cX, ab, hx, ac, cY, hy, cZ, c0, c1, hz int32
	var c2, hA, hB, hC, hD, hE, a6, hF, hG, c3, a7, hH, hI, hJ, hK, ad int32
	var c4, c5, hL, hM, hN, hO, a8, c6, hP, c7, j, hQ, ae, a9, c8, c9 int32
	var da, db, dc, hR, A, hS, dd, hT, hU, k, de, df, hV, dg, hW, dh int32
	var hX, di, hY, dj, hZ, h0, dk, O, h1, x, h2, y, h3, dl, h4, h5 int32
	var h6, dm, dn, h7, h8, bM, h9, bN, do, aF, dp, dq, ia, ib, ic, id int32
	var ie, ig, ih, P, dr, aG, af, ii, ag, ah, ba, ij, ik, il, ds, dt int32
	var im, bb, du, dv, in, io, dw, dx, ip, dy, dz, iq, ir, dA, is, B int32
	var dB, bO, it, dC, bP, bQ, iu, bc, iv, dD, iw, aH, dE, dF, aI, bd int32
	var dG, dH, dI, bR, dJ, ix, iy, dK, dL, iz, aJ, iA, iB, iC, iD, iE int32
	var F, be, dM, dN, bf, iF, iG, ai, bS, dO, iH, iI, iJ, dP, dQ, iK int32
	var iL, iM, aj, bT, dR, iN, iO, iP, dS, dT, bU, iQ, G, bV, iR, iS int32
	var dU, iT, iU, iV, dV, iW, iX, iY, iZ, aK, dW, dX, dY, dZ, i0, bW int32
	var bg, i1, i2, i3, d0, i4, i5, i6, bh, r, i7, aL, d1, d2, i8, bX int32
	var d3, i9, ja, jb, jc, d4, d5, Q, bY, jd, ak, al, je, jf, jg, jh int32
	var aM, d6, bi, ji, jj, jk, d7, d8, bj, d9, ea, jl, jm, jn, bZ, s int32
	var eb, ec, jo, z, jp, bk, jq, jr, js, am, jt, an, aN, bl, ju, jv int32
	var jw, jx, bm, ed, ee, jy, jz, jA, ef, eg, jB, c, eh, ei, ej, jC int32
	var jD, jE, jF, R, b0, jG, ao, ap, jH, jI, jJ, jK, aO, ek, bn, jL int32
	var jM, jN, el, em, bo, en, eo, jO, ep, jP, eq, b1, er, jQ, es, jR int32
	var jS, aP, b2, jT, H, t, et, eu, bp, jU, jV, aq, jW, ar, aQ, bq int32
	var jX, jY, jZ, j0, br, ev, ew, j1, j2, j3, ex, ey, j4, d, ez, eA int32
	var eB, j5, j6, j7, j8, S, b3, j9, as, at, ka, kb, kc, kd, aR, eC int32
	var bs, ke, kf, kg, eD, eE, bt, eF, eG, kh, eH, ki, eI, b4, eJ, kj int32
	var eK, kk, kl, aS, b5, km, I, u, eL, eM, kn, bu, ko, kp, kq, au int32
	var kr, av, aT, bv, ks, kt, ku, kv, bw, eN, eO, kw, kx, ky, eP, eQ int32
	var kz, e, eR, eS, eT, kA, kB, kC, kD, T, b6, kE, aw, ax, kF, kG int32
	var kH, kI, aU, eU, bx, kJ, kK, kL, eV, eW, by, eX, eY, kM, eZ, kN int32
	var e0, b7, e1, kO, e2, kP, kQ, aV, b8, kR, J, v, e3, e4, bz, kS int32
	var kT, ay, kU, az, aW, bA, kV, kW, kX, kY, bB, e5, e6, kZ, k0, k1 int32
	var e7, e8, k2, f, e9, fa, fb, k3, k4, k5, k6, fc, U, b9, k7, aA int32
	var aB, k8, k9, la, lb, aX, fd, bC, lc, ld, le, fe, ff, bD, fg, fh int32
	var lf, fi, lg, fj, ca, fk, lh, fl, li, lj, aY, cb, lk, K, w, fm int32
	var fn, ll, fo, fp int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int64
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, fq int64
	var fr, fs, ft, fu, cc, fv, cd, fw, fx, ce, bE, lR, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, bF, fH, fI, lS, fJ, fK, fL, fM, fN, lT, fO int64
	var fP, fQ, fR, fS, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9 int64
	var ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp int64
	var mq, mr, cf, fT, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, fU, fV, fW, fX, mM, mN, mO, mP int64
	var mQ, mR, mS, mT, mU, mV, mW, mX, fY, fZ, f0, f1, mY, mZ, m0, m1 int64
	var f2, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, f3, f4 int64
	var f5, f6, nv, nw, nx, ny, nz, nA, nB, f7, f8, f9, ga, gb, nC, nD int64
	var nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int64
	var nU, nV, nW, gc, gd, ge, gf, nX, nY, nZ, n0, n1, n2, n3, gg, gh int64
	var gi, gj, gk, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og int64
	var oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow int64
	var ox, oy, oz, oA, oB, oC, oD, oE, gl, gm, gn, gp, oF, oG, oH, oI int64
	var oJ, oK, oL, gq, gr, gs, gt, gu, oM, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, gv, gw, gx int64
	var gy, o7, o8, o9, pa, pb, pc, pd, gz, gA, gB, gC, gD, pe, pf, pg int64
	var ph, pi, pj, pk, pl int64
	_, _, _, _, _, _ = gI, g7, hk, hE, i9, ja
	gE = m.G0
	b = gE - 592
	m.G0 = b
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if cg == 2 {
		goto aq
	}
	ch = cg
ar:
	Fn10185(m, b+456, l2, ch&3)
	a = m.M
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ci == -1 {
		goto as
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+481))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+473))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+465))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = lp
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
e:
	m.G0 = b + 592
	return
aq:
	ch = gF
	goto ar
as:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch gG {
	default:
	case 1:
		goto at
	case 2:
		cj = bG
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if gH != 1 {
		goto au
	}
	if ck&1 == 0 {
		goto d
	}
au:
	gI = 0
	lq = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = lq
	gJ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b + 591
	if gJ == 2 {
		co = 20513828
		goto av
	}
	gK = 20513824
	cl = b + 456
	gL = 0
	gM = m.G0
	L = gM - 32
	m.G0 = L
	cm = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gL
	cn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = cm
	gN = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = gN
	lr = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = lr
	gO = *(*int32)(unsafe.Add(a, _consts[46]))
	if gO != 2 {
		goto aw
	}
	Fn4273(m, cn)
	a = m.M
	gP = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cm
	gQ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if gQ == gP {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = L + 32
	co = 20513828
av:
	V = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cp + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g
	l = Fn873(m, V, b+456, -2147483647, 0)
	a = m.M
	if l != 0 {
		goto H
	}
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = gS + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = gR
	if aZ == 0 {
		goto ay
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gU = *(*int32)(unsafe.Add(a, _consts[43]))
	if gU == 2 {
		goto az
	}
	gV = 0
	gW = m.G0
	W = gW - 16
	m.G0 = W
	cr = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gV
	cs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b + 591
	gX = *(*int32)(unsafe.Add(a, _consts[43]))
	if gX != 2 {
		goto aA
	}
	Fn4273(m, cs)
	a = m.M
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cr
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if gZ == gY {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = W + 16
az:
	g0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if gT == g0 {
		goto aB
	}
	a0 = b + 464
	ct = 0
	g1 = m.G0
	cu = 48
	h = g1 - cu
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aZ
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ct)
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(g2)
	Fn11411(m, h+36, h+47)
	a = m.M
	ls = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(a0))) = lv
	m.G0 = h + cu
	lw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lz
H:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto J
	}
	Fn2144(m, V)
	a = m.M
J:
	if l != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = lH
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g3
a:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto e
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fp
	if fp != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cj)
	goto F
at:
	if bG&255 != 0 {
		goto F
	}
	cj = 0
	goto E
d:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bL == 0 {
		goto K
	}
	hd = m.G0
	Y = hd - 16
	m.G0 = Y
	cN = Fn524(m, g, bL, 120)
	a = m.M
	if cN != 20199428 {
		N = cN
		goto aD
	}
	he = 0
	cO = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = cP
	if cP != 0 {
		goto L
	}
	Fn2144(m, 20199428)
	a = m.M
L:
	cQ = 4
	hf = *(*int32)(unsafe.Add(a, uint32(bL+cQ)))
	cR = 12
	hg = *(*int32)(unsafe.Add(a, uint32(hf+cR)))
	hh = *(*int32)(unsafe.Add(a, uint32(g+cQ)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh+cR)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 17003707
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hg
	hj = *(*int32)(unsafe.Add(a, _consts[6]))
	hk = Fn4103(m, hj, 17045799, Y)
	a = m.M
	N = he
aD:
	m.G0 = Y + 16
	if N != 0 {
		goto aE
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = hm + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = hl
	if a3 == 0 {
		goto aF
	}
	hn = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ho = *(*int32)(unsafe.Add(a, _consts[43]))
	if ho == 2 {
		goto aG
	}
	hp = 0
	hq = m.G0
	Z = hq - 16
	m.G0 = Z
	cT = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hp
	cU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b + 591
	hr = *(*int32)(unsafe.Add(a, _consts[43]))
	if hr != 2 {
		goto aH
	}
	Fn4273(m, cU)
	a = m.M
	hs = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cT
	ht = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ht == hs {
		goto M
	}
	Fn8563(m)
	a = m.M
M:
	m.G0 = Z + 16
aG:
	hu = *(*int32)(unsafe.Add(a, _consts[44]))
	if hn == hu {
		goto aI
	}
	a4 = b + 464
	cV = 0
	hv = m.G0
	cW = 48
	i = hv - cW
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cV)
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(hw)
	Fn11411(m, i+36, i+47)
	a = m.M
	lU = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(a4))) = lX
	m.G0 = i + cW
	lY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l5
aJ:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19598576
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = 19760452
	hR = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = b + 536
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 591
	if hR != 2 {
		goto aL
	}
	dk = 20539220
aM:
	O = *(*int32)(unsafe.Add(a, uint32(dk)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+580)))
	if h1 == 3 {
		goto aN
	}
	x = b + 552
	h2 = m.G0
	y = h2 - 16
	m.G0 = y
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(dl)
	if h3 != dl {
		goto N
	}
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = h4
	h6 = Fn4272(m)
	a = m.M
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(dm)
	if dm == dn {
		goto aO
	}
	Fn4273(m, h6)
	a = m.M
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = h5
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if h8 == h7 {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	cf = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if cf == 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = cf
	bM = *(*int32)(unsafe.Add(a, _consts[49]))
	if 2 < uint32(bM) {
		goto aQ
	}
	h9 = Fn11390(m, bM)
	a = m.M
	aF = h9
aR:
	dp = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp + -1
	fT = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if dp != 1 {
		goto aS
	}
	Fn11391(m, aF)
	a = m.M
aS:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = fT
	if cf == fT {
		goto aT
	}
aP:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(dq)
	ia = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = dq
	ib = Fn4272(m)
	a = m.M
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if ic == 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	Fn11404(m, b+580, y+8)
	a = m.M
aU:
	Fn4273(m, ib)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ia
	ie = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ie == id {
		goto aV
	}
	Fn8563(m)
	a = m.M
aV:
	ig = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ig != 1 {
		goto O
	}
	ih = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ih != 0 {
		goto O
	}
	m.G0 = y + 16
	dA = b + 576
aW:
	is = *(*int32)(unsafe.Add(a, uint32(dA)))
	B = *(*int32)(unsafe.Add(a, uint32(is)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dB + 1
aX:
	bO = 0
	if B == bO {
		F = bO
		goto b
	}
	if O == 0 {
		F = bO
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(it+84)))
	if dC&67108864 == 0 {
		goto aY
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	iu = Fn3721(m, bQ, 2)
	a = m.M
	if iu == bP {
		goto aZ
	}
	bc = bQ + 88
	iv = *(*int32)(unsafe.Add(a, uint32(bc)))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = dD
	iw = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = Fn3052(m, 16924155)
	a = m.M
	if aH == dD {
		goto g
	}
	Fn4107(m, bQ, iw, aH)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	if dF != 0 {
		goto g
	}
	Fn2144(m, aH)
	a = m.M
g:
	aI = 0
	Fn4119(m, 16924106, aI)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = iv
	if bd == aI {
		F = aI
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dG {
		F = aI
		goto b
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dH
	if dH != 0 {
		F = aI
		goto b
	}
	Fn2144(m, bd)
	a = m.M
	be = 0
h:
	dM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dM {
		goto P
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		goto P
	}
	Fn2144(m, B)
	a = m.M
P:
	if be != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bf = b + 552
	mE = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(bf)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mL
	iF = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iF
	goto a
aw:
	Fn8670(m, gK, L+8)
	a = m.M
	goto G
aB:
	Fn8570(m, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	X = b + 424
	a1 = Fn12722(m, 8)
	a = m.M
	if a1 != 0 {
		goto a1
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn11406(m, W+4)
	a = m.M
	goto I
a1:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a1))) = 19765396
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+28)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cv)
	goto H
aC:
	Fn8690(m, b+24, l)
	a = m.M
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g4 != 1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = lP
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g5
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if g6 != 0 {
		goto a3
	}
	if 1073741823 < a2 {
		goto Q
	}
	cA = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto Q
	}
	Fn2144(m, l)
	a = m.M
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto a4
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cB {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cB + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bH
	cC = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = lQ
	g7 = 0
	fq = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fq
	fr = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fq
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
a4:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if 1073741823 < a2 {
		goto R
	}
	cD = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		goto R
	}
	Fn2144(m, l)
	a = m.M
R:
	if ck&1 == 0 {
		goto d
	}
	Fn10386(m, b+544, b+4)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if g8 != -1 {
		Fn9637(m, b+544)
		a = m.M
		goto d
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	fv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	if fx != 1 {
		goto S
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(cd) <= uint64(ce) {
		goto S
	}
	if uint64(ce) < uint64(cc) {
		goto a6
	}
S:
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g9 == 0 {
		goto d
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if uint64(fw) <= uint64(bE) {
		goto a7
	}
	if uint64(bE) < uint64(fv) {
		goto a8
	}
a7:
	if base.I32_wrap_i64(fx) != 0 {
		goto a9
	}
	goto d
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483542
	aE = b + 456
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	hc = m.G0
	E = hc - 48
	m.G0 = E
	q = Fn12722(m, 72)
	a = m.M
	if q == cK {
		goto ba
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cL {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cL + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bK
	cM = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	lT = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = lT
	fO = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(aE)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = fS
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = fS
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = fR
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = fQ
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = fP
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = E + 48
	goto a
a9:
	fD = cd - fw
	if uint64(cd) < uint64(fD) {
		goto bc
	}
	fE = fD
bd:
	fF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fG = fF - bE
	if uint64(fF) < uint64(fG) {
		goto be
	}
	bF = fG
bf:
	if uint64(fE) <= uint64(bF) {
		goto d
	}
	fH = cc - fv
	if uint64(cc) < uint64(fH) {
		goto bg
	}
	fI = fH
bh:
	if uint64(fI) <= uint64(bF) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483540
	aD = b + 456
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hb = m.G0
	D = hb - 48
	m.G0 = D
	p = Fn12722(m, 72)
	a = m.M
	if p == cH {
		goto bi
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cI {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cI + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bJ
	cJ = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	lS = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = lS
	fJ = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(aD)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = fN
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = fN
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = fM
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = fL
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = D + 48
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bE
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483541
	aC = b + 456
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	ha = m.G0
	C = ha - 48
	m.G0 = C
	o = Fn12722(m, 72)
	a = m.M
	if o == cE {
		goto bk
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cF + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bI
	cG = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	lR = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = lR
	fy = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(aC)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = fC
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = fC
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = fB
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = fA
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = fz
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = C + 48
	goto a
bk:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	fE = 0
	goto bd
be:
	bF = 0
	goto bf
bg:
	fI = 0
	goto bh
bi:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	jp = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(jp)
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bk == 0 {
		goto T
	}
	Fn10389(m, b+104, b+536, g)
	a = m.M
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if jq == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = m9
	jr = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jr
	goto a
c:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 4294967296
	iQ = m.G0
	G = iQ - 16
	m.G0 = G
	bV = *(*int32)(unsafe.Add(a, _consts[26]))
	if bU < bV {
		goto bn
	}
	if bV == -1 {
		goto bo
	}
	iR = Fn4712(m)
	a = m.M
	iS = 0
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if iR == iS {
		goto bp
	}
	if dU&255 == 3 {
		goto bq
	}
	iT = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+14)) = uint8(iT)
	Fn11401(m, G+14)
	a = m.M
bq:
	iU = Fn4710(m)
	a = m.M
	if iU != 0 {
		goto br
	}
bs:
	iZ = Fn11403(m)
	a = m.M
	aK = iZ
i:
	m.G0 = G + 16
	dW = l1 + 32
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = Fn2152(m, dX)
	a = m.M
	if dY != 0 {
		goto bt
	}
	dZ = b + 464
	i0 = m.G0
	bW = i0 - 16
	m.G0 = bW
	bg = Fn4125(m)
	a = m.M
	if bg == 0 {
		goto bu
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	i2 = *(*int32)(unsafe.Add(a, _consts[43]))
	if i2 == 2 {
		goto bv
	}
	Fn8564(m, bW+15)
	a = m.M
bv:
	i3 = *(*int32)(unsafe.Add(a, _consts[44]))
	if i1 == i3 {
		goto bw
	}
	Fn8565(m, dZ, bg)
	a = m.M
bx:
	m.G0 = bW + 16
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mT
	d0 = 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = d0
	i4 = Fn8801(m, dX, b+544, b+504, 19618064)
	a = m.M
	if aK == 2 {
		goto bz
	}
	i5 = 0
	i6 = m.G0
	bh = i6 - 16
	m.G0 = bh
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	if r == i5 {
		goto bA
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != i7 {
		goto bB
	}
	aL = r + 100
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = d1
	Fn4760(m, r)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = i8 + -1
	bX = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = bX
	*(*int32)(unsafe.Add(a, _consts[3])) = bX
	Fn4763(m, r, 1, bX)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if r != d3+114856 {
		goto bD
	}
	base.MemoryCopy(m, r, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(d3+3700))) = r
j:
	m.G0 = bh + 16
bz:
	ja = 0
	jb = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = jb + -1
	if i4 != 0 {
		goto bE
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 19581032
	Q = b + 456
	bY = b + 544
	jd = m.G0
	ak = jd - 48
	m.G0 = ak
	al = Fn1776(m)
	a = m.M
	if al == 0 {
		goto bF
	}
	je = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(bY)))
	jh = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aM = Fn3049(m, jg, jh)
	a = m.M
	if aM == 0 {
		goto bG
	}
	d6 = Fn1807(m, al, aM, jf)
	a = m.M
	if -1 < d6 {
		goto k
	}
	bi = Fn4125(m)
	a = m.M
	if bi == 0 {
		goto bH
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	jj = *(*int32)(unsafe.Add(a, _consts[43]))
	if jj == 2 {
		goto bI
	}
	Fn8564(m, ak+47)
	a = m.M
bI:
	jk = *(*int32)(unsafe.Add(a, _consts[44]))
	if ji != jk {
		goto bJ
	}
	Fn8570(m, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = fX
	mM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = fW
	mN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = fV
	mO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = fU
	mP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mP
	iK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if iL == 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if iM == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+576))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if bT == 0 {
		goto bM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dR == 0 {
		goto bN
	}
	m.T0[dR].(func(*base.Module, int32))(m, bT)
	a = m.M
bN:
	iN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if iN == 0 {
		goto a
	}
	Fn12726(m, bT)
	a = m.M
	goto a
aN:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if iq != 1 {
		goto U
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if ir != 0 {
		goto U
	}
	dA = b + 576
	goto aW
bO:
	P = *(*int32)(unsafe.Add(a, uint32(b)+548))
	dr = 0
	aG = Fn1648(m, dr)
	a = m.M
	if aG == dr {
		goto bK
	}
	af = b + 64
	ii = m.G0
	ag = ii - 48
	m.G0 = ag
	ah = Fn2159(m, P, aG, 2)
	a = m.M
	if ah != 0 {
		goto V
	}
	ba = Fn4125(m)
	a = m.M
	if ba == 0 {
		goto bP
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ik = *(*int32)(unsafe.Add(a, _consts[43]))
	if ik == 2 {
		goto bQ
	}
	Fn8564(m, ag+47)
	a = m.M
bQ:
	il = *(*int32)(unsafe.Add(a, _consts[44]))
	if ij == il {
		goto bR
	}
	Fn8565(m, ag+8, ba)
	a = m.M
V:
	ds = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ds {
		goto W
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dt
	if dt != 0 {
		goto W
	}
	Fn2144(m, aG)
	a = m.M
W:
	if ah != 0 {
		goto bS
	}
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(im)
	bb = ag + 8
	ms = *(*int64)(unsafe.Add(a, uint32(bb)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = mv
l:
	m.G0 = ag + 48
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if in != 1 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mD
	io = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = io
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dw {
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dx
	if dx != 0 {
		goto a
	}
	Fn2144(m, P)
	a = m.M
	goto a
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto Y
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto Y
	}
	Fn2144(m, ab)
	a = m.M
Y:
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto Z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto Z
	}
	Fn2144(m, N)
	a = m.M
Z:
	if a6 != 0 {
		goto bO
	}
	goto aK
bU:
	Fn8570(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn8570(m, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ab = Fn1648(m, 1)
	a = m.M
	if ab == 0 {
		goto bV
	}
	hx = m.G0
	ac = hx - 16
	m.G0 = ac
	cY = Fn524(m, N, ab, 12)
	a = m.M
	if cY != 20199428 {
		a6 = cY
		goto bW
	}
	hy = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = c0
	if c0 != 0 {
		goto aa
	}
	Fn2144(m, 20199428)
	a = m.M
aa:
	c1 = 4
	hz = *(*int32)(unsafe.Add(a, uint32(ab+c1)))
	c2 = 12
	hA = *(*int32)(unsafe.Add(a, uint32(hz+c2)))
	hB = *(*int32)(unsafe.Add(a, uint32(N+c1)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB+c2)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = hA
	hD = *(*int32)(unsafe.Add(a, _consts[6]))
	hE = Fn4103(m, hD, 17045799, ac)
	a = m.M
	a6 = hy
bW:
	m.G0 = ac + 16
	if a6 == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	goto X
aF:
	aa = b + 504
	a5 = Fn12722(m, 8)
	a = m.M
	if a5 != 0 {
		goto bY
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn11406(m, Z+4)
	a = m.M
	goto M
bY:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a5))) = 19765396
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+28)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cX)
	goto aJ
bX:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = hG + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = hF
	if a7 == 0 {
		goto bZ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hI = *(*int32)(unsafe.Add(a, _consts[43]))
	if hI == 2 {
		goto b0
	}
	hJ = 0
	hK = m.G0
	ad = hK - 16
	m.G0 = ad
	c4 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hJ
	c5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b + 591
	hL = *(*int32)(unsafe.Add(a, _consts[43]))
	if hL != 2 {
		goto b1
	}
	Fn4273(m, c5)
	a = m.M
	hM = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = c4
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hN == hM {
		goto ab
	}
	Fn8563(m)
	a = m.M
ab:
	m.G0 = ad + 16
b0:
	hO = *(*int32)(unsafe.Add(a, _consts[44]))
	if hH == hO {
		goto bU
	}
	a8 = b + 464
	c6 = 0
	hP = m.G0
	c7 = 48
	j = hP - c7
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(c6)
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(hQ)
	Fn11411(m, j+36, j+47)
	a = m.M
	ma = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(a8))) = md
	m.G0 = j + c7
	me = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mh
b2:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 1
	goto X
bZ:
	ae = b + 504
	a9 = Fn12722(m, 8)
	a = m.M
	if a9 != 0 {
		goto b3
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn11406(m, ad+4)
	a = m.M
	goto ab
b3:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a9))) = 19765396
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+28)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(c8)
	goto b2
aL:
	A = b + 456
	hS = 20539216
	dd = b + 504
	hT = 0
	hU = m.G0
	k = hU - 64
	m.G0 = k
	de = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hT
	df = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = de
	mm = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(k))) = mm
	hV = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hV
	dg = 20539220
	hW = *(*int32)(unsafe.Add(a, _consts[48]))
	if hW != 2 {
		goto b4
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dg
	Fn4273(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = de
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hX == dh {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = k + 64
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if hZ != 0 {
		goto bL
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dk = h0
	goto aM
b4:
	Fn9145(m, k+24, hS, k)
	a = m.M
	mn = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if mn == 1 {
		mo = *(*int64)(unsafe.Add(a, uint32(k)+56))
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = mo
		mp = *(*int64)(unsafe.Add(a, uint32(k)+48))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = mp
		mq = *(*int64)(unsafe.Add(a, uint32(k)+40))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = mq
		mr = *(*int64)(unsafe.Add(a, uint32(k)+32))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = mr
		*(*int32)(unsafe.Add(a, uint32(A))) = 1
		goto m
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	hY = *(*int32)(unsafe.Add(a, _consts[57]))
	if hY != 0 {
		goto b5
	}
	dj = di
b6:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dj
	goto m
b5:
	dj = dg
	goto b6
O:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn11405(m, y, y+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn10203(m, y+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ac
aQ:
	bN = bM + -8
	do = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = do + 1
	if do <= -1 {
		goto ac
	}
	aF = bN
	goto aR
bR:
	Fn8570(m, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn8566(m, ag+8)
	a = m.M
	goto V
bS:
	Fn8981(m, af, ah)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto l
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto l
	}
	Fn2144(m, ah)
	a = m.M
	goto l
bT:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	dy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dz
	if dz != 0 {
		goto ad
	}
	Fn2144(m, P)
	a = m.M
ad:
	if ip&1 != 0 {
		goto K
	}
	goto c
b:
	be = F
	goto h
aY:
	dL = *(*int32)(unsafe.Add(a, uint32(B+4)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dL+87))))
	if iz&64 != 0 {
		goto b7
	}
	aJ = B
b8:
	iA = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA+84)))
	if -1 < iB {
		goto f
	}
	if -1 < dC {
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if iC&1073741824 == 0 {
		goto f
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if iD&64 == 0 {
		goto f
	}
	iE = Fn2627(m, aJ, O)
	a = m.M
	be = iE
	goto h
aZ:
	dI = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if dI < 1 {
		F = bP
		goto b
	}
	bR = O + 16
	dJ = dI
b9:
	ix = *(*int32)(unsafe.Add(a, uint32(bR)))
	iy = Fn4118(m, B, ix)
	a = m.M
	if iy != 0 {
		goto ca
	}
	dK = dJ + -1
	if dK == 0 {
		F = bP
		goto b
	}
	bR = bR + 4
	dJ = dK
	goto b9
ca:
	be = 1
	goto h
f:
	F = base.B2i32(aJ == O)
	goto b
b7:
	aJ = dL
	goto b8
a0:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if iG == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+576))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if bS == 0 {
		goto cb
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dO == 0 {
		goto cc
	}
	m.T0[dO].(func(*base.Module, int32))(m, bS)
	a = m.M
cc:
	iH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if iH == 0 {
		goto c
	}
	Fn12726(m, bS)
	a = m.M
	goto c
cb:
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(iI < iJ) {
		Fn8601(m, ai)
		a = m.M
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dP {
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dQ
	if dQ != 0 {
		goto c
	}
	Fn2144(m, ai)
	a = m.M
	goto c
bM:
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(iO < iP) {
		Fn8601(m, aj)
		a = m.M
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		goto a
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dT
	if dT != 0 {
		goto a
	}
	Fn2144(m, aj)
	a = m.M
	goto a
br:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if dU&255 == 3 {
		goto bs
	}
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(iX)
	Fn11402(m, G+15)
	a = m.M
	iY = Fn11403(m)
	a = m.M
	aK = iY
	goto i
bo:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, G, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	iV = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = bV + 1
	dV = 2
	iW = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if iW == iV {
		aK = dV
		goto i
	}
	Fn8563(m)
	a = m.M
	aK = dV
	goto i
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dY
	d0 = bU
	goto by
bw:
	Fn8570(m, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8566(m, dZ)
	a = m.M
	goto bx
bB:
	*(*int32)(unsafe.Add(a, uint32(bh))) = r
	Fn4738(m, 16915629, 16901368, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if aK != 1 {
		goto j
	}
	i9 = Fn4272(m)
	a = m.M
	goto j
bD:
	Fn2361(m, r)
	a = m.M
	goto j
cd:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	jo = m.G0
	z = jo - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(z))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 591
	f2 = 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f2)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f2)%64) | base.I64_extend_i32_u(z)
	Fn8594(m, 16780435, z+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if jl == 0 {
		goto cf
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = f1
	mY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = f0
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = fZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = fY
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = m1
	jm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jm
	if d5 == 0 {
		goto a
	}
	Fn12726(m, d4)
	a = m.M
	goto a
bG:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto ae
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto ae
	}
	Fn2144(m, aM)
	a = m.M
ae:
	if -1 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	bj = ak + 8
	mU = *(*int64)(unsafe.Add(a, uint32(bj)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = mX
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto n
	}
	Fn2144(m, al)
	a = m.M
n:
	m.G0 = ak + 48
	goto ce
bJ:
	Fn8565(m, ak+8, bi)
	a = m.M
	goto k
bH:
	Fn8566(m, ak+8)
	a = m.M
	goto k
cg:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = al
	goto n
cf:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+460))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = Fn12723(m, 72)
	a = m.M
	if s == 0 {
		goto cd
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eb + 1
ch:
	ec = -1
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = ec
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = jn
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = jc
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = d4
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = d5
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bp == 0 {
		goto af
	}
	Fn10389(m, b+184, b+536, g)
	a = m.M
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if jU != 0 {
		goto ci
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if jV != 0 {
		goto ag
	}
	aq = b + 224
	jW = m.G0
	ar = jW - 48
	m.G0 = ar
	aQ = Fn2159(m, g, bp, 0)
	a = m.M
	if aQ != 0 {
		goto cj
	}
	bq = Fn4125(m)
	a = m.M
	if bq == 0 {
		goto ck
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	jY = *(*int32)(unsafe.Add(a, _consts[43]))
	if jY == 2 {
		goto cl
	}
	Fn8564(m, ar+47)
	a = m.M
cl:
	jZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if jX == jZ {
		goto cm
	}
	Fn8565(m, ar+8, bq)
	a = m.M
cn:
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(j0)
	br = ar + 8
	nC = *(*int64)(unsafe.Add(a, uint32(br)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(br)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = nF
o:
	m.G0 = ar + 48
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if j1 != 1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nN
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j2
	goto a
bm:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if js != 0 {
		goto ah
	}
	am = b + 144
	jt = m.G0
	an = jt - 48
	m.G0 = an
	aN = Fn2159(m, g, bk, 1)
	a = m.M
	if aN != 0 {
		goto cp
	}
	bl = Fn4125(m)
	a = m.M
	if bl == 0 {
		goto cq
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jv = *(*int32)(unsafe.Add(a, _consts[43]))
	if jv == 2 {
		goto cr
	}
	Fn8564(m, an+47)
	a = m.M
cr:
	jw = *(*int32)(unsafe.Add(a, _consts[44]))
	if ju == jw {
		goto cs
	}
	Fn8565(m, an+8, bl)
	a = m.M
ct:
	jx = 1
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(jx)
	bm = an + 8
	na = *(*int64)(unsafe.Add(a, uint32(bm)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+32)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(bm)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = nd
p:
	m.G0 = an + 48
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jy != 1 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ne = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nl
	jz = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jz
	goto a
ah:
	ef = b + 8 | 4
	eg = 0
	jB = m.G0
	c = jB - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eg
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	eh = Fn8818(m)
	a = m.M
	ei = Fn2152(m, bk)
	a = m.M
	if ei != 0 {
		goto cv
	}
	Fn8616(m, c+72)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = no
	np = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = np
	ej = 1
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ej
	jC = Fn8801(m, bk, c+24, c+12, 19618064)
	a = m.M
	if eh == 2 {
		goto cx
	}
	Fn4821(m, eh)
	a = m.M
cx:
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = jE + -1
	if jC == jD {
		goto cy
	}
	Fn8600(m, 20089860, 55, c+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn8570(m, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn8981(m, am, aN)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee
	if ee != 0 {
		goto p
	}
	Fn2144(m, aN)
	a = m.M
	goto p
cq:
	Fn8566(m, an+8)
	a = m.M
	goto ct
cu:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if jA != 0 {
		goto T
	}
	goto ah
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 36
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 19949790
	R = b + 456
	b0 = b + 504
	jG = m.G0
	ao = jG - 48
	m.G0 = ao
	ap = Fn1776(m)
	a = m.M
	if ap == 0 {
		goto cA
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	jK = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aO = Fn3049(m, jJ, jK)
	a = m.M
	if aO == 0 {
		goto cB
	}
	ek = Fn1807(m, ap, aO, jI)
	a = m.M
	if -1 < ek {
		goto q
	}
	bn = Fn4125(m)
	a = m.M
	if bn == 0 {
		goto cC
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jM = *(*int32)(unsafe.Add(a, _consts[43]))
	if jM == 2 {
		goto cD
	}
	Fn8564(m, ao+47)
	a = m.M
cD:
	jN = *(*int32)(unsafe.Add(a, _consts[44]))
	if jL != jN {
		goto cE
	}
	Fn8570(m, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ei
	ej = eg
	goto cw
cy:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = jF
	nq = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(ef))) = nq
	m.G0 = c + 112
	goto cz
cF:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if jO != 1 {
		goto cG
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f6
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = f6
	nv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = f5
	nw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = f4
	nx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = f3
	ny = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ny
	jP = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jP
	eq = b + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if b1 < 0 {
		goto cH
	}
	er = ep
cI:
	switch er {
	case 0, 2:
		goto r
	case 1:
		goto cJ
	default:
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if jQ == 0 {
		goto r
	}
	es = b + 16
cK:
	jR = *(*int32)(unsafe.Add(a, uint32(es)))
	Fn12725(m, jR)
	a = m.M
r:
	goto a
cB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	el = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < el {
		goto ai
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = em
	if em != 0 {
		goto ai
	}
	Fn2144(m, aO)
	a = m.M
ai:
	if -1 < ek {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	bo = ao + 8
	nr = *(*int64)(unsafe.Add(a, uint32(bo)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = nu
	en = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < en {
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eo
	if eo != 0 {
		goto s
	}
	Fn2144(m, ap)
	a = m.M
s:
	m.G0 = ao + 48
	goto cF
cE:
	Fn8565(m, ao+8, bn)
	a = m.M
	goto q
cC:
	Fn8566(m, ao+8)
	a = m.M
	goto q
cL:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	goto s
cG:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jS
	nz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483626
	aP = b + 544
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	jT = m.G0
	H = jT - 48
	m.G0 = H
	t = Fn12722(m, 72)
	a = m.M
	if t == 0 {
		goto cM
	}
	et = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < et {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = et + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b2
	eu = -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	nB = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = nB
	f7 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aP)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = gb
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = gb
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = ga
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = f9
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = f8
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = f7
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = eu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = H + 48
	goto a
cJ:
	if b1 == 0 {
		goto r
	}
	es = b + 12
	goto cK
cH:
	er = b1 ^ -2147483648
	goto cI
cM:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bu == 0 {
		goto aj
	}
	Fn10389(m, b+264, b+536, g)
	a = m.M
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if ko == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oj
	kp = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kp
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ob
	kn = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kn
	goto a
ag:
	ex = b + 8 | 4
	ey = 0
	j4 = m.G0
	d = j4 - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ey
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	ez = Fn8818(m)
	a = m.M
	eA = Fn2152(m, bp)
	a = m.M
	if eA != 0 {
		goto cP
	}
	Fn8616(m, d+72)
	a = m.M
	nO = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = nR
	eB = 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eB
	j5 = Fn8801(m, bp, d+24, d+12, 19618064)
	a = m.M
	if ez == 2 {
		goto cR
	}
	Fn4821(m, ez)
	a = m.M
cR:
	j6 = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = j7 + -1
	if j5 == j6 {
		goto cS
	}
	Fn8600(m, 20089860, 55, d+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn8570(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn8981(m, aq, aQ)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ew
	if ew != 0 {
		goto o
	}
	Fn2144(m, aQ)
	a = m.M
	goto o
ck:
	Fn8566(m, ar+8)
	a = m.M
	goto cn
co:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if j3 != 0 {
		goto af
	}
	goto ag
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 19938421
	S = b + 456
	b3 = b + 504
	j9 = m.G0
	as = j9 - 48
	m.G0 = as
	at = Fn1776(m)
	a = m.M
	if at == 0 {
		goto cU
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(b3)))
	kd = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aR = Fn3049(m, kc, kd)
	a = m.M
	if aR == 0 {
		goto cV
	}
	eC = Fn1807(m, at, aR, kb)
	a = m.M
	if -1 < eC {
		goto t
	}
	bs = Fn4125(m)
	a = m.M
	if bs == 0 {
		goto cW
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	kf = *(*int32)(unsafe.Add(a, _consts[43]))
	if kf == 2 {
		goto cX
	}
	Fn8564(m, as+47)
	a = m.M
cX:
	kg = *(*int32)(unsafe.Add(a, _consts[44]))
	if ke != kg {
		goto cY
	}
	Fn8570(m, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eA
	eB = ey
	goto cQ
cS:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = j8
	nS = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(ex))) = nS
	m.G0 = d + 112
	goto cT
cZ:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if kh != 1 {
		goto c0
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gf
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = gf
	nX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = ge
	nY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = gd
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = gc
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n0
	ki = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ki
	eI = b + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if b4 < 0 {
		goto c1
	}
	eJ = eH
c2:
	switch eJ {
	case 0, 2:
		goto u
	case 1:
		goto c3
	default:
	}
	kj = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if kj == 0 {
		goto u
	}
	eK = b + 16
c4:
	kk = *(*int32)(unsafe.Add(a, uint32(eK)))
	Fn12725(m, kk)
	a = m.M
u:
	goto a
cV:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eD {
		goto ak
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto ak
	}
	Fn2144(m, aR)
	a = m.M
ak:
	if -1 < eC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	bt = as + 8
	nT = *(*int64)(unsafe.Add(a, uint32(bt)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = nW
	eF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eG
	if eG != 0 {
		goto v
	}
	Fn2144(m, at)
	a = m.M
v:
	m.G0 = as + 48
	goto cZ
cY:
	Fn8565(m, as+8, bs)
	a = m.M
	goto t
cW:
	Fn8566(m, as+8)
	a = m.M
	goto t
c5:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = at
	goto v
c0:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kl
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n2
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483627
	aS = b + 544
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	km = m.G0
	I = km - 48
	m.G0 = I
	u = Fn12722(m, 72)
	a = m.M
	if u == 0 {
		goto c6
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eL {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eL + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b5
	eM = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	n3 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = n3
	gg = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(aS)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = gk
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = gk
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = gj
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = gi
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = gh
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = I + 48
	goto a
c3:
	if b4 == 0 {
		goto u
	}
	eK = b + 12
	goto c4
c1:
	eJ = b4 ^ -2147483648
	goto c2
c6:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bz == 0 {
		goto al
	}
	Fn10389(m, b+344, b+536, g)
	a = m.M
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if kS != 0 {
		goto c8
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	if kT != 0 {
		goto am
	}
	ay = b + 384
	kU = m.G0
	az = kU - 48
	m.G0 = az
	aW = Fn2159(m, g, bz, 4)
	a = m.M
	if aW != 0 {
		goto c9
	}
	bA = Fn4125(m)
	a = m.M
	if bA == 0 {
		goto da
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kW = *(*int32)(unsafe.Add(a, _consts[43]))
	if kW == 2 {
		goto db
	}
	Fn8564(m, az+47)
	a = m.M
db:
	kX = *(*int32)(unsafe.Add(a, _consts[44]))
	if kV == kX {
		goto dc
	}
	Fn8565(m, az+8, bA)
	a = m.M
dd:
	kY = 1
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(kY)
	bB = az + 8
	oM = *(*int64)(unsafe.Add(a, uint32(bB)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = oP
w:
	m.G0 = az + 48
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if kZ != 1 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oX
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k0
	goto a
cO:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	if kq != 0 {
		goto an
	}
	au = b + 304
	kr = m.G0
	av = kr - 48
	m.G0 = av
	aT = Fn2159(m, g, bu, 5)
	a = m.M
	if aT != 0 {
		goto df
	}
	bv = Fn4125(m)
	a = m.M
	if bv == 0 {
		goto dg
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kt = *(*int32)(unsafe.Add(a, _consts[43]))
	if kt == 2 {
		goto dh
	}
	Fn8564(m, av+47)
	a = m.M
dh:
	ku = *(*int32)(unsafe.Add(a, _consts[44]))
	if ks == ku {
		goto di
	}
	Fn8565(m, av+8, bv)
	a = m.M
dj:
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(kv)
	bw = av + 8
	ok = *(*int64)(unsafe.Add(a, uint32(bw)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = om
	on = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = on
x:
	m.G0 = av + 48
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if kw != 1 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ov
	kx = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kx
	goto a
an:
	eP = b + 8 | 4
	eQ = 0
	kz = m.G0
	e = kz - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eQ
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	eR = Fn8818(m)
	a = m.M
	eS = Fn2152(m, bu)
	a = m.M
	if eS != 0 {
		goto dl
	}
	Fn8616(m, e+72)
	a = m.M
	ow = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = oz
	eT = 1
dm:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eT
	kA = Fn8801(m, bu, e+24, e+12, 19618064)
	a = m.M
	if eR == 2 {
		goto dn
	}
	Fn4821(m, eR)
	a = m.M
dn:
	kB = 0
	kC = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = kC + -1
	if kA == kB {
		goto do
	}
	Fn8600(m, 20089860, 55, e+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn8570(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn8981(m, au, aT)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eN {
		goto x
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eO
	if eO != 0 {
		goto x
	}
	Fn2144(m, aT)
	a = m.M
	goto x
dg:
	Fn8566(m, av+8)
	a = m.M
	goto dj
dk:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if ky != 0 {
		goto aj
	}
	goto an
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 19581043
	T = b + 456
	b6 = b + 504
	kE = m.G0
	aw = kE - 48
	m.G0 = aw
	ax = Fn1776(m)
	a = m.M
	if ax == 0 {
		goto dq
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(b6)))
	kI = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	aU = Fn3049(m, kH, kI)
	a = m.M
	if aU == 0 {
		goto dr
	}
	eU = Fn1807(m, ax, aU, kG)
	a = m.M
	if -1 < eU {
		goto y
	}
	bx = Fn4125(m)
	a = m.M
	if bx == 0 {
		goto ds
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	kK = *(*int32)(unsafe.Add(a, _consts[43]))
	if kK == 2 {
		goto dt
	}
	Fn8564(m, aw+47)
	a = m.M
dt:
	kL = *(*int32)(unsafe.Add(a, _consts[44]))
	if kJ != kL {
		goto du
	}
	Fn8570(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eS
	eT = eQ
	goto dm
do:
	kD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = kD
	oA = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(eP))) = oA
	m.G0 = e + 112
	goto dp
dv:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if kM != 1 {
		goto dw
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gp
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = gp
	oF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = oF
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = gn
	oG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = gm
	oH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = gl
	oI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oI
	kN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kN
	e0 = b + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if b7 < 0 {
		goto dx
	}
	e1 = eZ
dy:
	switch e1 {
	case 0, 2:
		goto z
	case 1:
		goto dz
	default:
	}
	kO = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	if kO == 0 {
		goto z
	}
	e2 = b + 16
dA:
	kP = *(*int32)(unsafe.Add(a, uint32(e2)))
	Fn12725(m, kP)
	a = m.M
z:
	goto a
dr:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		goto ao
	}
	Fn2144(m, aU)
	a = m.M
ao:
	if -1 < eU {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	by = aw + 8
	oB = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = oE
	eX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eY
	if eY != 0 {
		goto A
	}
	Fn2144(m, ax)
	a = m.M
A:
	m.G0 = aw + 48
	goto dv
du:
	Fn8565(m, aw+8, bx)
	a = m.M
	goto y
ds:
	Fn8566(m, aw+8)
	a = m.M
	goto y
dB:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ax
	goto A
dw:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kQ
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oK
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483628
	aV = b + 544
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	kR = m.G0
	J = kR - 48
	m.G0 = J
	v = Fn12722(m, 72)
	a = m.M
	if v == 0 {
		goto dC
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e3 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e3 + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b8
	e4 = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	oL = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = oL
	gq = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(aV)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = gu
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = gu
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = gt
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gs
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gr
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = e4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = J + 48
	goto a
dz:
	if b7 == 0 {
		goto z
	}
	e2 = b + 12
	goto dA
dx:
	e1 = b7 ^ -2147483648
	goto dy
dC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto e
c8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pe = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pl
	ll = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ll
	goto a
am:
	e7 = b + 8 | 4
	e8 = 0
	k2 = m.G0
	f = k2 - 112
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e8
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967296
	e9 = Fn8818(m)
	a = m.M
	fa = Fn2152(m, bz)
	a = m.M
	if fa != 0 {
		goto dE
	}
	Fn8616(m, f+72)
	a = m.M
	oY = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(f)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = o1
	fb = 1
dF:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fb
	k3 = Fn8801(m, bz, f+24, f+12, 19618064)
	a = m.M
	if e9 == 2 {
		goto dG
	}
	Fn4821(m, e9)
	a = m.M
dG:
	k4 = 0
	k5 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = k5 + -1
	if k3 == k4 {
		goto dH
	}
	Fn8600(m, 20089860, 55, f+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn8570(m, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn8981(m, ay, aW)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e6
	if e6 != 0 {
		goto w
	}
	Fn2144(m, aW)
	a = m.M
	goto w
da:
	Fn8566(m, az+8)
	a = m.M
	goto dd
de:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if k1 != 0 {
		goto al
	}
	goto am
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	fc = 48
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + fc
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 19581045
	U = b + 456
	b9 = b + 504
	k7 = m.G0
	aA = k7 - fc
	m.G0 = aA
	aB = Fn1776(m)
	a = m.M
	if aB == 0 {
		goto dJ
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(b9)))
	lb = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aX = Fn3049(m, la, lb)
	a = m.M
	if aX == 0 {
		goto dK
	}
	fd = Fn1807(m, aB, aX, k9)
	a = m.M
	if -1 < fd {
		goto B
	}
	bC = Fn4125(m)
	a = m.M
	if bC == 0 {
		goto dL
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ld = *(*int32)(unsafe.Add(a, _consts[43]))
	if ld == 2 {
		goto dM
	}
	Fn8564(m, aA+47)
	a = m.M
dM:
	le = *(*int32)(unsafe.Add(a, _consts[44]))
	if lc != le {
		goto dN
	}
	Fn8570(m, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = fa
	fb = e8
	goto dF
dH:
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = k6
	o2 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(e7))) = o2
	m.G0 = f + 112
	goto dI
dO:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if lf != 1 {
		goto dP
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gy
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = gy
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = gx
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = gw
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = gv
	pa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pa
	lg = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lg
	fj = b + 8
	ca = *(*int32)(unsafe.Add(a, uint32(fj)))
	if ca < 0 {
		goto dQ
	}
	fk = fi
dR:
	switch fk {
	case 0, 2:
		goto C
	case 1:
		goto dS
	default:
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	if lh == 0 {
		goto C
	}
	fl = b + 16
dT:
	li = *(*int32)(unsafe.Add(a, uint32(fl)))
	Fn12725(m, li)
	a = m.M
C:
	goto a
dK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fe = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fe {
		goto ap
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ff
	if ff != 0 {
		goto ap
	}
	Fn2144(m, aX)
	a = m.M
ap:
	if -1 < fd {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	bD = aA + 8
	o3 = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = o6
	fg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fg {
		goto D
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fh
	if fh != 0 {
		goto D
	}
	Fn2144(m, aB)
	a = m.M
D:
	m.G0 = aA + 48
	goto dO
dN:
	Fn8565(m, aA+8, bC)
	a = m.M
	goto B
dL:
	Fn8566(m, aA+8)
	a = m.M
	goto B
dU:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aB
	goto D
dP:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = lj
	pb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = -2147483629
	aY = b + 544
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	lk = m.G0
	K = lk - 48
	m.G0 = K
	w = Fn12722(m, 72)
	a = m.M
	if w == 0 {
		goto dV
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fm {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fm + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cb
	fn = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	pd = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = pd
	gz = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(aY)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = gD
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = gD
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = gC
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gB
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gA
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = fn
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = K + 48
	goto a
dS:
	if ca == 0 {
		goto C
	}
	fl = b + 12
	goto dT
dQ:
	fk = ca ^ -2147483648
	goto dR
dV:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gg, b, gh, bz, cW, gi, e, d, gj, cX, bA, gk, bB, aV, gl, bC int32
	var f, cY, cZ, gm, gn, aW, gp, aX, aY, bD, c0, T, c1, gq, bE, bF int32
	var bG, bH, c2, bI, c3, c4, ay, gr, c5, bJ, gs, c6, gt, ak, U, A int32
	var B, bK, az, gu, c7, bL, gv, c8, gw, al, V, g, c9, da, gx, gy int32
	var aZ, gz, a0, a1, bM, db, W, dc, gA, bN, bO, bP, bQ, dd, bR, de int32
	var df, dg, h, dh, di, gB, gC, a2, gD, a3, a4, bS, dj, X, dk, gE int32
	var bT, bU, bV, bW, dl, bX, dm, dn, gF, do, bY, bZ, i, dp, dq, gG int32
	var gH, a5, gI, a6, a7, b0, dr, Y, ds, gJ, b1, b2, b3, b4, dt, b5 int32
	var du, dv, gK, a8, Z, p, dw, b6, dx, C, dy, aA, gL, dz, b7, dA int32
	var gM, dB, gN, aB, H, dC, am, an, a9, dD, r, ao, t, gO, gP, D int32
	var gQ, gR, aC, gS, gT, dE, gU, ap, dF, ba, dG, dH, dI, dJ, gV, dK int32
	var dL, dM, gW, b8, b9, dN, dO, gX, j, aD, gY, dP, ca, gZ, dQ, g0 int32
	var aa, aq, dR, E, cb, aE, g1, dS, cc, g2, dT, g3, ab, ar, dU, as int32
	var u, c, g4, aF, dV, dW, cd, ce, aG, g5, g6, g7, g8, g9, dX, ha int32
	var hb, hc, hd, dY, at, v, he, hf, dZ, aH, aI, F, o, d0, G, aJ int32
	var aK, hg, d1, cf, d2, hh, d3, hi, aL, I, d4, aM, aN, bb, cg, hj int32
	var hk, hl, hm, hn, d5, ho, hp, hq, hr, d6, au, w, hs, ht, hu, bc int32
	var hv, ac, ch, d7, hw, d8, ci, hx, hy, hz, hA, hB, cj, d9, ea, aO int32
	var aP, bd, q, J, hC, eb, ec, ed, hD, ee, K, ef, eg, hE, eh, ei int32
	var hF, ck, aQ, hG, x, cl, ej, ek, L, N, el, be, em, cm, en, hH int32
	var eo, hI, ep, eq, er, hJ, es, O, et, eu, hK, ev, ew, hL, cn, aR int32
	var hM, y, co, ex, ey, s, ad, cp, hN, hO, hP, hQ, hR, hS, ez, hT int32
	var hU, hV, hW, eA, ae, eB, eC, eD, hX, eE, hY, eF, hZ, cq, cr, h0 int32
	var eG, eH, eI, h1, eJ, P, eK, eL, h2, eM, eN, h3, cs, aS, h4, z int32
	var ct, eO, eP, cu, eQ, eR, eS, bf, h5, h6, eT, h7, eU, h8, h9, ia int32
	var aT, ib, ic, eV, id, ie, ig, ih, cv, ii, ij, ik, il, aU, eW, eX int32
	var eY, im, in, av, cw, io, ip, iq, ir, eZ, is, it, iu, e0, iv, iw int32
	var ix, iy, iz, iA, e1, aw, iB, iC, e2, iD, iE, e3, af, iF, bg, cx int32
	var cy, k, e4, e5, iG, iH, bh, iI, bi, bj, cz, e6, ag, e7, iJ, cA int32
	var cB, cC, cD, e8, cE, e9, fa, fb, Q, iK, iL, fc, iM, iN, fd, fe int32
	var ff, bk, fg, iO, iP, fh, cF, l, fi, fj, iQ, iR, bl, iS, bm, bn int32
	var cG, fk, ah, fl, iT, cH, cI, cJ, cK, fm, cL, fn, fo, iU, cM, fp int32
	var fq, R, iV, iW, fr, iX, iY, fs, ft, fu, bo, fv, iZ, i0, fw, S int32
	var i1, i2, fx, i3, i4, fy, fz, fA, bp, fB, i5, i6, fC, i7, i8, fD int32
	var i9, ax, bq, fE, fF, ja, ai, fG, jb, fH, fI, cN, cO, jc, jd, je int32
	var jf, jg, fJ, br, jh, ji, cP, n, fK, fL, jj, jk, bs, jl, bt, bu int32
	var cQ, fM, aj, fN, jm, cR, cS, cT, cU, fO, cV, fP, fQ, jn, fR, fS int32
	var fT, fU, fV, fW, bv, bw, bx, by int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, fX, jL, jM, jN, jO, jP, fY, fZ, f0 int64
	var f1, f2, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int64
	var j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int64
	var kk, kl, km, kn, ko, kp, kq, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	var gc, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, gd, ge, gf int64
	var kS, kT, kU, kV, kW, kX, kY float64
	_, _, _, _ = gl, gK, gQ, jh
	gg = m.G0
	b = gg - 688
	m.G0 = b
	gh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gh == -2147483643 {
		goto aE
	}
	bz = Fn12723(m, 72)
	a = m.M
	if bz != 0 {
		goto aF
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 688
	return
o:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = gf
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gd
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ge
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gf
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx
	goto a
H:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kR
	bv = fT
	bw = fU
	bx = fV
	by = fW
	goto o
I:
	fS = 1
	fT = fR
	fU = fS
	fV = 0
	fW = fS
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+676)) = 4294967296
	bq = b + 676
	fE = 27
	fF = 1
	ja = m.G0
	ai = ja - 16
	m.G0 = ai
	fG = *(*int32)(unsafe.Add(a, uint32(bq)))
	jb = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fH = 8
	fI = fG << 1
	if uint32(fE) < uint32(fI) {
		goto aH
	}
	cN = fE
aI:
	if uint32(cN) < uint32(fH) {
		goto aJ
	}
	cO = cN
aK:
	Fn8635(m, ai+4, fG, jb, cO, fF, fF)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if jc != 1 {
		goto aL
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	je = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	Fn8633(m, jd, je)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if 128 <= uint32(Z) {
		goto aM
	}
	b6 = 1
K:
	dx = b6 + p
	if uint32(Z&2097119+-65) < 26 {
		goto s
	}
	if uint32(Z+-48) < 10 {
		goto s
	}
	switch Z + -43 {
	case 0, 2, 3:
		goto s
	default:
		goto c
	case 15:
		r = a8
		ao = dx
		goto L
	}
aN:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	h = b + 144
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dh < 0 {
		goto aQ
	}
	di = 3
aR:
	switch di {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483648
d:
	dn = b + 496
	Fn10560(m, dn, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	gF = 0
	jt = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jt
	ju = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ju
	jv = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jv
	jw = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jw
	jx = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jx
	do = 72
	base.MemoryCopy(m, bz, dn, do)
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	Fn9637(m, b+104)
	a = m.M
	bZ = Fn12723(m, do)
	a = m.M
	if bZ == 0 {
		goto aN
	}
	i = b + 144
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dp < 0 {
		goto aZ
	}
	dq = 3
a0:
	switch dq {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483648
e:
	dv = b + 496
	Fn10560(m, dv, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	gK = 0
	jz = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jz
	jA = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jA
	jB = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jB
	jC = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jC
	jD = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jD
	base.MemoryCopy(m, bZ, dv, int32(72))
	bv = bZ
	bw = 1
	bx = gF
	by = bY
	goto o
aE:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	gj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gj != 1 {
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(e) <= uint32(cX) {
		goto M
	}
	bA = Fn12723(m, 72)
	a = m.M
	if bA != 0 {
		goto a8
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	g = b + 144
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c9 < 0 {
		goto a9
	}
	da = 3
ba:
	switch da {
	default:
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	case 4:
		goto be
	case 5:
		goto bf
	case 6:
		goto bg
	case 7:
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
f:
	df = b + 496
	Fn10560(m, df, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 2147483747
	base.MemoryCopy(m, bA, df, int32(72))
	dg = 1
	bv = bA
	bw = dg
	bx = 0
	by = dg
	goto o
M:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	if cW == 2 {
		goto bi
	}
	bB = cW
bj:
	*(*uint8)(unsafe.Add(a, uint32(b)+251)) = uint8(bB)
	if e != 0 {
		goto bk
	}
	aV = Fn12723(m, 14)
	a = m.M
	if aV == 0 {
		goto aP
	}
	gl = 0
	jo = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(aV)+6)) = jo
	jp = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aV))) = jp
	bC = Fn12723(m, 72)
	a = m.M
	if bC == 0 {
		goto aO
	}
	f = b + 344
	cY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cY < 0 {
		goto bl
	}
	cZ = 3
bm:
	switch cZ {
	default:
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 6:
		goto bs
	case 7:
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
g:
	c4 = b + 496
	Fn10560(m, c4, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 62277025889
	base.MemoryCopy(m, bC, c4, int32(72))
	fR = bC
	goto I
bi:
	bB = gi
	goto bj
bk:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -1 < ay {
		goto bu
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	c5 = gr & 63
	bJ = ay & 31
	if 4294967264 <= uint32(ay) {
		goto bv
	}
	ak = d + 2
	U = bJ<<6 | c5
t:
	A = d + e
	if 13 < uint32(U) {
		goto bw
	}
	if int32(1)<<(uint(U)%32)&9728 != 0 {
		goto bx
	}
bw:
	if 32 < uint32(U) {
		a8 = ak
		Z = U
		p = 0
		goto J
	}
bx:
	if ak == A {
		goto c
	}
	B = ak
	bK = 1
by:
	az = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if az <= -1 {
		goto bz
	}
	al = B + 1
	V = az & 255
u:
	if 13 < uint32(V) {
		goto bA
	}
	if int32(1)<<(uint(V)%32)&9728 != 0 {
		goto bB
	}
bA:
	if 32 < uint32(V) {
		a8 = al
		Z = V
		p = bK
		goto J
	}
bB:
	if al != A {
		B = al
		bK = bK + 1
		goto by
	}
	goto c
bC:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bH
	goto g
N:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn8633(m, 1, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8633(m, 4, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = c3 + 1
	if c3 < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bI
	goto g
bs:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = c2 + 1
	if 0 <= c2 {
		goto bC
	}
	goto N
br:
	c0 = -1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gq != c0 {
		goto bF
	}
	bF = c1
	bG = c0
O:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto g
bq:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	kS = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = kS
	goto g
bp:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW != 0 {
		goto bG
	}
	bD = 4
P:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	goto g
bo:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jq
	goto g
bn:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(gm)
	goto g
bl:
	cZ = cY ^ -2147483648
	goto bm
bG:
	gp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = aW << 2
	aY = Fn12722(m, aX)
	a = m.M
	if aY == 0 {
		goto bE
	}
	if aX == 0 {
		bD = aY
		goto P
	}
	base.MemoryCopy(m, aY, gp, aX)
	bD = aY
	goto P
bF:
	if T == 0 {
		bF = 1
		bG = 0
		goto O
	}
	bE = Fn12722(m, T)
	a = m.M
	if bE == 0 {
		goto bD
	}
	if T == 0 {
		goto bH
	}
	base.MemoryCopy(m, bE, c1, T)
bH:
	bF = bE
	bG = T
	goto O
bu:
	ak = d + 1
	U = ay & 255
	goto t
bv:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c6 = c5<<6 | gs&63
	if !(4294967280 <= uint32(ay)) {
		ak = d + 3
		U = c6 | bJ<<12
		goto t
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ak = d + 4
	U = c6<<6 | gt&63 | bJ<<18&1835008
	goto t
bz:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	c7 = gu & 63
	bL = az & 31
	if !(4294967263 < uint32(az)) {
		al = B + 2
		V = bL<<6 | c7
		goto u
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	c8 = c7<<6 | gv&63
	if !(4294967280 <= uint32(az)) {
		al = B + 3
		V = c8 | bL<<12
		goto u
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	al = B + 4
	V = c8<<6 | gw&63 | bL<<18&1835008
	goto u
bI:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bQ
	goto f
Q:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn8633(m, 1, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8633(m, 4, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = de + 1
	if de < 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bR
	goto f
bg:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dd + 1
	if 0 <= dd {
		goto bI
	}
	goto Q
bf:
	db = -1
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gA != db {
		goto bL
	}
	bO = dc
	bP = db
R:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto f
be:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	kT = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = kT
	goto f
bd:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ != 0 {
		goto bM
	}
	bM = 4
S:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	goto f
bc:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	jr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jr
	goto f
bb:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(gx)
	goto f
a9:
	da = c9 ^ -2147483648
	goto ba
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = aZ << 2
	a1 = Fn12722(m, a0)
	a = m.M
	if a1 == 0 {
		goto bK
	}
	if a0 == 0 {
		bM = a1
		goto S
	}
	base.MemoryCopy(m, a1, gz, a0)
	bM = a1
	goto S
bL:
	if W == 0 {
		bO = 1
		bP = 0
		goto R
	}
	bN = Fn12722(m, W)
	a = m.M
	if bN == 0 {
		goto bJ
	}
	if W == 0 {
		goto bN
	}
	base.MemoryCopy(m, bN, dc, W)
bN:
	bO = bN
	bP = W
	goto R
bO:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bW
	goto d
T:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn8633(m, 1, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8633(m, 4, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dm + 1
	if dm < 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bX
	goto d
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dl + 1
	if 0 <= dl {
		goto bO
	}
	goto T
aW:
	dj = -1
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gE != dj {
		goto bR
	}
	bU = dk
	bV = dj
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	goto d
aV:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483644
	kU = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = kU
	goto d
aU:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 != 0 {
		goto bS
	}
	bS = 4
V:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483646
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = js
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483647
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(gB)
	goto d
aQ:
	di = dh ^ -2147483648
	goto aR
bS:
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = a2 << 2
	a4 = Fn12722(m, a3)
	a = m.M
	if a4 == 0 {
		goto bQ
	}
	if a3 == 0 {
		bS = a4
		goto V
	}
	base.MemoryCopy(m, a4, gD, a3)
	bS = a4
	goto V
bR:
	if X == 0 {
		bU = 1
		bV = 0
		goto U
	}
	bT = Fn12722(m, X)
	a = m.M
	if bT == 0 {
		goto bP
	}
	if X == 0 {
		goto bT
	}
	base.MemoryCopy(m, bT, dk, X)
bT:
	bU = bT
	bV = X
	goto U
bU:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b4
	goto e
W:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn8633(m, 1, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn8633(m, 4, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	du = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = du + 1
	if du < 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b5
	goto e
a6:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dt + 1
	if 0 <= dt {
		goto bU
	}
	goto W
a5:
	dr = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gJ != dr {
		goto bX
	}
	b2 = ds
	b3 = dr
X:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	goto e
a4:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483644
	kV = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = kV
	goto e
a3:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a5 != 0 {
		goto bY
	}
	b0 = 4
Y:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gH)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	goto e
a2:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483646
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = jy
	goto e
a1:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483647
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(gG)
	goto e
aZ:
	dq = dp ^ -2147483648
	goto a0
bY:
	gI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = a5 << 2
	a7 = Fn12722(m, a6)
	a = m.M
	if a7 == 0 {
		goto bW
	}
	if a6 == 0 {
		b0 = a7
		goto Y
	}
	base.MemoryCopy(m, a7, gI, a6)
	b0 = a7
	goto Y
bX:
	if Y == 0 {
		b2 = 1
		b3 = 0
		goto X
	}
	b1 = Fn12722(m, Y)
	a = m.M
	if b1 == 0 {
		goto bV
	}
	if Y == 0 {
		goto bZ
	}
	base.MemoryCopy(m, b1, ds, Y)
bZ:
	b2 = b1
	b3 = Y
	goto X
aM:
	if !(2048 <= uint32(Z)) {
		b6 = 2
		goto K
	}
	if uint32(Z) < 65536 {
		goto b0
	}
	dw = 4
b1:
	b6 = dw
	goto K
b0:
	dw = 3
	goto b1
L:
	t = ao + -1
	if uint32(t) <= uint32(p) {
		goto c
	}
	if uint32(e) < uint32(t) {
		goto v
	}
	if p == e {
		goto Z
	}
	if p == 0 {
		goto b2
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	if gO <= -65 {
		goto v
	}
b2:
	if t == e {
		goto Z
	}
	gP = int32(*(*int8)(unsafe.Add(a, uint32(d+t))))
	if gP <= -65 {
		goto v
	}
Z:
	D = t - p
	if D <= -1 {
		goto b3
	}
	gQ = base.B2i32(t == p)
	if t == p {
		j = 1
		goto aa
	}
	gR = m.G0
	aC = gR - 16
	m.G0 = aC
	if 1 <= uint32(D) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 0
	gS = Fn12730(m, aC+12, 4, D)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if gS != 0 {
		goto b5
	}
	dE = gT
b6:
	ap = dE
b7:
	m.G0 = aC + 16
	if ap == 0 {
		goto b8
	}
	dF = d + p
	if ao+-2 == p {
		b9 = 0
		goto b9
	}
	ba = 0
ca:
	dG = ap + ba
	dH = dF + ba
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if uint32((dI+-65)&255) < 26 {
		goto cb
	}
	dJ = 0
cc:
	gV = dJ | dI
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(gV)
	dK = 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dH+dK))))
	if uint32((dL+-65)&255) < 26 {
		goto cd
	}
	dM = 0
ce:
	gW = dM | dL
	*(*uint8)(unsafe.Add(a, uint32(dG+dK))) = uint8(gW)
	b8 = ba + 2
	if D&2147483646 != b8 {
		ba = b8
		goto ca
	}
	if D&1 == 0 {
		j = ap
		goto aa
	}
	b9 = b8
b9:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dF+b9))))
	if uint32((dN+-65)&255) < 26 {
		goto cf
	}
	dO = 0
cg:
	gX = dO | dN
	*(*uint8)(unsafe.Add(a, uint32(ap+b9))) = uint8(gX)
	j = ap
aa:
	if r != A {
		goto ch
	}
	as = r
	u = -1
	c = ao
p:
	if c == 0 {
		goto ab
	}
	if uint32(c) < uint32(e) {
		goto ci
	}
	if c != e {
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	aF = Fn12723(m, 24)
	a = m.M
	if aF != 0 {
		goto cj
	}
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if a8 == A {
		goto c
	}
	C = a8
	dy = dx
ck:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if -1 < aA {
		goto cl
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	dz = gL & 63
	b7 = aA & 31
	if 4294967263 < uint32(aA) {
		goto cm
	}
	aB = C + 2
	H = b7<<6 | dz
ad:
	if 128 <= uint32(H) {
		goto cn
	}
	am = aB
	an = H
	a9 = 1
w:
	dD = a9 + dy
	if uint32(an&2097119+-65) < 26 {
		goto x
	}
	if uint32(an+-48) < 10 {
		goto x
	}
	switch an + -43 {
	case 0, 2, 3:
		goto x
	default:
		goto c
	case 15:
		r = am
		ao = dD
		goto L
	}
cm:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	dB = dz<<6 | gM&63
	if 4294967280 <= uint32(aA) {
		goto co
	}
	aB = C + 3
	H = dB | b7<<12
	goto ad
cl:
	dA = 1
	am = C + dA
	an = aA & 255
	a9 = dA
	goto w
co:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	aB = C + 4
	H = dB<<6 | gN&63 | b7<<18&1835008
	goto ad
cn:
	if !(2048 <= uint32(H)) {
		am = aB
		an = H
		a9 = 2
		goto w
	}
	if uint32(H) < 65536 {
		goto cp
	}
	dC = 4
cq:
	am = aB
	an = H
	a9 = dC
	goto w
cp:
	dC = 3
	goto cq
x:
	if am != A {
		C = am
		dy = dD
		goto ck
	}
	goto c
b8:
	Fn8571(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11158(m, d, e, p, t, 19578240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gU = Fn12722(m, D)
	a = m.M
	ap = gU
	goto b7
b5:
	dE = 0
	goto b6
cb:
	dJ = 32
	goto cc
cd:
	dM = 32
	goto ce
cf:
	dO = 32
	goto cg
ch:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -1 < aD {
		goto cr
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	dP = gY & 63
	ca = aD & 31
	if 4294967264 <= uint32(aD) {
		goto cs
	}
	aa = r + 2
	aq = ca<<6 | dP
y:
	if aq == 92 {
		goto ct
	}
	if aq != 47 {
		as = aa
		u = aq
		c = ao
		goto p
	}
ct:
	dR = ao + 1
	if aa != A {
		goto cu
	}
	as = aa
	u = -1
	c = dR
	goto p
cr:
	aa = r + 1
	aq = aD & 255
	goto y
cs:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	dQ = dP<<6 | gZ&63
	if !(4294967280 <= uint32(aD)) {
		aa = r + 3
		aq = dQ | ca<<12
		goto y
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	aa = r + 4
	aq = dQ<<6 | g0&63 | ca<<18&1835008
	goto y
cu:
	E = aa
	cb = dR
cv:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if aE <= -1 {
		goto cw
	}
	ab = E + 1
	ar = aE & 255
z:
	if ar == 47 {
		goto cx
	}
	if ar != 92 {
		as = ab
		u = ar
		c = cb
		goto p
	}
cx:
	dU = cb + 1
	if ab != A {
		E = ab
		cb = dU
		goto cv
	}
	as = ab
	u = -1
	c = dU
	goto p
cw:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	dS = g1 & 63
	cc = aE & 31
	if !(4294967263 < uint32(aE)) {
		ab = E + 2
		ar = cc<<6 | dS
		goto z
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	dT = dS<<6 | g2&63
	if !(4294967280 <= uint32(aE)) {
		ab = E + 3
		ar = dT | cc<<12
		goto z
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	ab = E + 4
	ar = dT<<6 | g3&63 | cc<<18&1835008
	goto z
ac:
	Fn11158(m, d, e, 0, c, 19578256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if -65 < g4 {
		goto ab
	}
	goto ac
cj:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 3
	if u == -1 {
		q = c
		J = dV
		goto k
	}
	if 128 <= uint32(u) {
		goto cy
	}
	cd = 1
ae:
	ce = cd + c
	aG = 0
	switch u + -35 {
	case 0, 12, 28:
		q = c
		J = aG
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aH = c
		aI = aG
		goto q
	case 9:
		goto cz
	default:
	}
	if u != 92 {
		aH = c
		aI = aG
		goto q
	}
	switch D + -2 {
	case 0:
		goto cA
	case 1:
		goto cB
	case 2:
		goto cC
	case 3:
		goto cD
	default:
		dY = 0
	}
cE:
	at = dY
l:
	if at == 0 {
		aH = c
		aI = aG
		goto q
	}
	q = c
	J = aG
k:
	if q == 0 {
		goto af
	}
	if uint32(q) < uint32(e) {
		goto cF
	}
	if e != q {
		goto ag
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e - q
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d + q
	fX = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fX | base.I64_extend_i32_u(b+272)
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fX | base.I64_extend_i32_u(b+252)
	Fn8591(m, b+344, 16777217, b+496)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+344))
	be = *(*int32)(unsafe.Add(a, uint32(b)+348))
	em = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn10609(m, b+600, be, em, l2, bB&1)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if cm != 2 {
		goto cG
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
cH:
	if el != 0 {
		Fn12726(m, be)
		a = m.M
	}
cI:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ig != 0 {
		ih = *(*int32)(unsafe.Add(a, uint32(b)+264))
		Fn12726(m, ih)
		a = m.M
	}
	if t == p {
		goto ah
	}
cJ:
	Fn12726(m, j)
	a = m.M
ah:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 2 {
		goto cK
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+156))
	il = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fT = ij
	fU = ii
	fV = il
	fW = ik
	goto H
b:
	Fn11158(m, d, e, N, L, 19578272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eb = 4
	ec = b + 496 | eb
	ed = 0
	hD = m.G0
	ee = 16
	K = hD - ee
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ed
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 4294967296
	ef = 10
	eg = 1
	Fn8631(m, K+eb, ed, ef, eg, eg)
	a = m.M
	jE = *(*int64)(unsafe.Add(a, uint32(K)+4))
	*(*int64)(unsafe.Add(a, uint32(ec))) = jE
	hE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ei = hE + eh
	jF = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(ei))) = jF
	hF = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(ei)+8)) = uint16(hF)
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = eh + ef
	m.G0 = K + ee
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	ck = b + 152
	aQ = b + 496
	hG = m.G0
	x = hG - 96
	m.G0 = x
	cl = Fn12722(m, 72)
	a = m.M
	if cl != 0 {
		goto cL
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	if !(2048 <= uint32(u)) {
		cd = 2
		goto ae
	}
	if uint32(u) < 65536 {
		goto cM
	}
	dW = 4
cN:
	cd = dW
	goto ae
cM:
	dW = 3
	goto cN
q:
	if as == A {
		q = aH
		J = aI
		goto k
	}
	F = as
	o = aH
	d0 = ce
	G = aI
	aJ = aF
cO:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if -1 < aK {
		goto cP
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	d1 = hg & 63
	cf = aK & 31
	if 4294967263 < uint32(aK) {
		goto cQ
	}
	aL = F + 2
	I = cf<<6 | d1
aj:
	if 128 <= uint32(I) {
		goto cR
	}
	aM = aL
	aN = I
	bb = 1
A:
	cg = bb + d0
	switch aN + -35 {
	case 0, 12, 28:
		q = o
		J = G
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aO = o
		aP = G
		bd = aJ
		goto r
	case 9:
		goto cS
	default:
	}
	if aN != 92 {
		aO = o
		aP = G
		bd = aJ
		goto r
	}
	switch D + -2 {
	case 0:
		goto cT
	case 1:
		goto cU
	case 2:
		goto cV
	case 3:
		goto cW
	default:
		d6 = 0
	}
cX:
	au = d6
m:
	if au == 0 {
		aO = o
		aP = G
		bd = aJ
		goto r
	}
	q = o
	J = G
	goto k
cz:
	v = ce + -1
	if v == c {
		goto ai
	}
	if uint32(v) < uint32(c) {
		L = v
		N = c
		goto b
	}
	if uint32(e) < uint32(v) {
		L = v
		N = c
		goto b
	}
	if c == e {
		goto ak
	}
	if c == 0 {
		goto cY
	}
	he = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if he < -64 {
		L = v
		N = c
		goto b
	}
cY:
	if v == e {
		goto ak
	}
	hf = int32(*(*int8)(unsafe.Add(a, uint32(d+v))))
	if hf < -64 {
		L = v
		N = c
		goto b
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = v - c
	*(*int32)(unsafe.Add(a, uint32(aF))) = d + c
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
	aH = ce
	aI = dZ
	goto q
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = base.B2i32(hd == 1701603686)
	goto cE
cB:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	dX = j + 2
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if (g9^29559|(ha^115))&65535 != 0 {
		goto c0
	}
	at = 1
	goto l
cA:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	at = base.B2i32(g8 == 29559)
	goto l
cD:
	g6 = *(*int32)(unsafe.Add(a, uint32(j)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	at = base.B2i32(g6^1886680168|(g7^115) == 0)
	goto l
cC:
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if g5 != 1886680168 {
		goto cZ
	}
	at = 1
	goto l
c0:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	at = base.B2i32((hb^29798|(hc^112))&65535 == 0)
	goto l
c1:
	q = aO
	J = aP
	goto k
cQ:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	d3 = d1<<6 | hh&63
	if 4294967280 <= uint32(aK) {
		goto c2
	}
	aL = F + 3
	I = d3 | cf<<12
	goto aj
cP:
	d2 = 1
	aM = F + d2
	aN = aK & 255
	bb = d2
	goto A
c2:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	aL = F + 4
	I = d3<<6 | hi&63 | cf<<18&1835008
	goto aj
cR:
	if !(2048 <= uint32(I)) {
		aM = aL
		aN = I
		bb = 2
		goto A
	}
	if uint32(I) < 65536 {
		goto c3
	}
	d4 = 4
c4:
	aM = aL
	aN = I
	bb = d4
	goto A
c3:
	d4 = 3
	goto c4
r:
	if aM != A {
		F = aM
		o = aO
		d0 = cg
		G = aP
		aJ = bd
		goto cO
	}
	goto c1
cS:
	w = cg + -1
	if w == o {
		goto ai
	}
	if uint32(w) < uint32(o) {
		L = w
		N = o
		goto b
	}
	if uint32(e) < uint32(w) {
		L = w
		N = o
		goto b
	}
	if o == e {
		goto al
	}
	if o == 0 {
		goto c5
	}
	hs = int32(*(*int8)(unsafe.Add(a, uint32(d+o))))
	if hs <= -65 {
		L = w
		N = o
		goto b
	}
c5:
	if w == e {
		goto al
	}
	ht = int32(*(*int8)(unsafe.Add(a, uint32(d+w))))
	if ht <= -65 {
		L = w
		N = o
		goto b
	}
al:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if G != hu {
		cj = aJ
		goto am
	}
	bc = b + 260
	hv = m.G0
	ac = hv - 16
	m.G0 = ac
	ch = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	hw = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	d8 = d7 << 1
	if uint32(ch) < uint32(d8) {
		goto c6
	}
	ci = ch
c7:
	Fn11339(m, ac+ch, d7, hw, ci, 4, 8)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if hx != 1 {
		goto c8
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn8633(m, hy, hz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	hr = *(*int32)(unsafe.Add(a, uint32(j)))
	d6 = base.B2i32(hr == 1701603686)
	goto cX
cU:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	d5 = j + 2
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if (hn^29559|(ho^115))&65535 != 0 {
		goto da
	}
	au = 1
	goto m
cT:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	au = base.B2i32(hm == 29559)
	goto m
cW:
	hk = *(*int32)(unsafe.Add(a, uint32(j)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	au = base.B2i32(hk^1886680168|(hl^115) == 0)
	goto m
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if hj != 1886680168 {
		goto c9
	}
	au = 1
	goto m
da:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	au = base.B2i32((hp^29798|(hq^112))&65535 == 0)
	goto m
am:
	d9 = cj + G<<3
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = w - o
	*(*int32)(unsafe.Add(a, uint32(d9))) = d + o
	ea = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ea
	aO = cg
	aP = ea
	bd = cj
	goto r
db:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cj = hB
	goto am
c6:
	ci = d8
	goto c7
c8:
	hA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ci
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = hA
	m.G0 = ac + 16
	goto db
ag:
	Fn11158(m, d, e, q, e, 19578288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	hC = int32(*(*int8)(unsafe.Add(a, uint32(d+q))))
	if -65 < hC {
		goto af
	}
	goto ag
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	goto cI
cL:
	ej = x + 80
	Fn10559(m, ej, l2)
	a = m.M
	ek = x + 8
	Fn10560(m, ek, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = -1
	jG = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(aQ)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = jK
	base.MemoryCopy(m, cl, ek, int32(72))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(ck))) = 4294967296
	m.G0 = x + 96
	goto dc
cG:
	en = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = en
	fY = *(*int64)(unsafe.Add(a, uint32(b)+636))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+604))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = en
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jS
	hH = Fn10464(m, b+272, be, em, gk&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cm
	*(*uint8)(unsafe.Add(a, uint32(b)+432)) = uint8(hH)
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(eo)
	jT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jV
	if J == eo {
		goto dd
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if hI != 0 {
		goto de
	}
	ep = 4
	eq = b + 496 | ep
	er = 0
	hJ = m.G0
	es = 16
	O = hJ - es
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = er
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 4294967296
	et = 10
	eu = 1
	Fn8631(m, O+ep, er, et, eu, eu)
	a = m.M
	jW = *(*int64)(unsafe.Add(a, uint32(O)+4))
	*(*int64)(unsafe.Add(a, uint32(eq))) = jW
	hK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = hK + ev
	jX = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(ew))) = jX
	hL = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(ew)+8)) = uint16(hL)
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = ev + et
	m.G0 = O + es
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	cn = b + 152
	aR = b + 496
	hM = m.G0
	y = hM - 96
	m.G0 = y
	co = Fn12722(m, 72)
	a = m.M
	if co != 0 {
		goto df
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aT = b + 344
	ib = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if ib == 0 {
		goto dg
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Fn12725(m, ic)
	a = m.M
dg:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+84)))
	if uint32(eV) < 2 {
		goto C
	}
	switch eV + -2 {
	default:
	case 1:
		goto dh
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if el != 0 {
		Fn12726(m, be)
		a = m.M
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if h9 != 0 {
		ia = *(*int32)(unsafe.Add(a, uint32(b)+264))
		Fn12726(m, ia)
		a = m.M
	}
	if t == p {
		goto ah
	}
	goto cJ
D:
	switch ad + -2 {
	case 0:
		goto di
	case 1:
		goto dj
	case 2:
		goto dk
	case 3:
		goto dl
	default:
		eA = 0
	}
dm:
	ae = eA
n:
	if ae != 0 {
		goto dn
	}
	eB = 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eB
	if ae != 0 {
		goto dp
	}
	eC = 19578304
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = l2
	eD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eD + J<<3
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b + 251
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = b + 440
	Fn10610(m, b+496, b+476)
	a = m.M
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j3
	hX = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hX
	eE = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if eE == -1 {
		goto dr
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = j7
	hY = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	goto B
dd:
	base.MemoryCopy(m, b+144, b+344, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = -1
	goto an
de:
	s = *(*int32)(unsafe.Add(a, uint32(b)+364))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ad == 0 {
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(ad) < uint32(cp) {
		goto ds
	}
	if ad != cp {
		goto ao
	}
	goto D
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	goto B
df:
	ex = y + 80
	Fn10559(m, ex, l2)
	a = m.M
	ey = y + 8
	Fn10560(m, ey, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = -1
	jY = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(aR)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(aR)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+56)) = j2
	base.MemoryCopy(m, co, ey, int32(72))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(cn))) = 4294967296
	m.G0 = y + 96
	goto dt
ao:
	Fn11158(m, s, cp, 0, ad, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	hN = int32(*(*int8)(unsafe.Add(a, uint32(s+ad))))
	if -65 < hN {
		goto D
	}
	goto ao
du:
	hW = *(*int32)(unsafe.Add(a, uint32(s)))
	eA = base.B2i32(hW == 1701603686)
	goto dm
dj:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ez = s + 2
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if (hS^29559|(hT^115))&65535 != 0 {
		goto dv
	}
	ae = 1
	goto n
di:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ae = base.B2i32(hR == 29559)
	goto n
dl:
	hP = *(*int32)(unsafe.Add(a, uint32(s)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	ae = base.B2i32(hP^1886680168|(hQ^115) == 0)
	goto n
dk:
	hO = *(*int32)(unsafe.Add(a, uint32(s)))
	if hO != 1886680168 {
		goto du
	}
	ae = 1
	goto n
dv:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	ae = base.B2i32((hU^29798|(hV^112))&65535 == 0)
	goto n
dn:
	eB = ad
	goto do
dp:
	eC = s
	goto dq
dr:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j8
	eF = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eF
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+452))
	cq = eF * 72
	cr = hZ
dw:
	if cq == 0 {
		goto dx
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(cr+52))))
	if h0 != 0 {
		cq = cq + -72
		cr = cr + 72
		goto dw
	}
	eG = 4
	eH = b + 496 | eG
	eI = 0
	h1 = m.G0
	eJ = 16
	P = h1 - eJ
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = eI
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 4294967296
	eK = 10
	eL = 1
	Fn8631(m, P+eG, eI, eK, eL, eL)
	a = m.M
	j9 = *(*int64)(unsafe.Add(a, uint32(P)+4))
	*(*int64)(unsafe.Add(a, uint32(eH))) = j9
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eN = h2 + eM
	ka = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(eN))) = ka
	h3 = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(eN)+8)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = eM + eK
	m.G0 = P + eJ
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	cs = b + 152
	aS = b + 496
	h4 = m.G0
	z = h4 - 96
	m.G0 = z
	ct = Fn12722(m, 72)
	a = m.M
	if ct != 0 {
		goto dy
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	eU = b + 496
	base.MemoryCopy(m, eU, b+344, int32(92))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = h8
	kg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = kg
	base.MemoryCopy(m, b+144, eU, int32(104))
	goto an
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	cu = b + 448
	eQ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if eR == 0 {
		goto dA
	}
	eS = eR
	bf = eQ + 20
dB:
	h5 = *(*int32)(unsafe.Add(a, uint32(bf+-4)))
	if h5 == 0 {
		goto dC
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	Fn12725(m, h6)
	a = m.M
dC:
	eT = eS + -1
	if eT != 0 {
		eS = eT
		bf = bf + 72
		goto dB
	}
dA:
	h7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if h7 == 0 {
		goto dD
	}
	Fn12725(m, eQ)
	a = m.M
dD:
	goto B
dy:
	eO = z + 80
	Fn10559(m, eO, l2)
	a = m.M
	eP = z + 8
	Fn10560(m, eP, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = -1
	kb = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(aS)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = kf
	base.MemoryCopy(m, ct, eP, int32(72))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(cs))) = 4294967296
	m.G0 = z + 96
	goto dz
C:
	goto cH
dh:
	id = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if id == 0 {
		goto C
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	Fn12725(m, ie)
	a = m.M
	goto C
cK:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kq
	aU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cv == -1 {
		bv = eW
		bw = aU
		bx = eY
		by = eX
		goto o
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gc
	in = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if in == -1 {
		goto dE
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if av == 0 {
		goto ap
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(av) < uint32(cw) {
		goto dF
	}
	if av != cw {
		goto aq
	}
ap:
	ip = Fn8985(m, l1+8, aU, av)
	a = m.M
	if ip == 0 {
		goto dG
	}
dE:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ir == -1 {
		goto dH
	}
	eZ = l1 + 84
dI:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if iu == -1 {
		goto dJ
	}
	e0 = l1 + 96
dK:
	Fn10472(m, b+600, b+144, iq, eZ, is, it, e0)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if iv != -1 {
		goto dL
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((iw+-1)&255) {
		goto dM
	}
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ix)
dM:
	base.MemoryCopy(m, b+496, b+144, int32(104))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if iy == 2 {
		goto dN
	}
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if iz == 3 {
		e2 = 20514768
		goto dO
	}
	iA = m.G0
	e1 = 16
	aw = iA - e1
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	Fn8573(m, b+344, 20514728, 4600, 19579831, 12, aw+4)
	a = m.M
	m.G0 = aw + e1
	iB = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if iB != 0 {
		goto dP
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	e2 = iC
dO:
	iD = *(*int32)(unsafe.Add(a, uint32(e2)))
	Fn8599(m, b+344, 20217688, iD)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if iE != 0 {
		goto dQ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	base.MemoryCopy(m, e3+8, b+496, int32(104))
	fD = e3
dR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fD
	goto a
dP:
	i9 = m.G0
	ax = i9 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(ax))) = 19579831
	Fn11408(m, b+352)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ax)
	Fn8594(m, 16963262, ax+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn8571(m, 1, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	fD = i8
	goto dR
dQ:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kB
	S = b + 496
	i1 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if i1 == 0 {
		goto dV
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	Fn12725(m, i2)
	a = m.M
dV:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+84)))
	if uint32(fx) < 2 {
		goto E
	}
	switch fx + -2 {
	default:
	case 1:
		goto dW
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	cF = Fn12723(m, 72)
	a = m.M
	if cF == 0 {
		goto dS
	}
	l = b + 344
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fi < 0 {
		goto dX
	}
	fj = 3
dY:
	switch fj {
	default:
	case 1:
		goto dZ
	case 2:
		goto d0
	case 3:
		goto d1
	case 4:
		goto d2
	case 5:
		goto d3
	case 6:
		goto d4
	case 7:
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483648
h:
	fo = b + 496
	Fn10560(m, fo, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	kt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kx
	base.MemoryCopy(m, cF, fo, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	iU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if iU != 2 {
		goto d6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fp = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fp {
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq
	if fq != 0 {
		goto a
	}
	Fn2144(m, cM)
	a = m.M
	goto a
dG:
	af = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if af != 0 {
		goto d7
	}
	cx = 1
ar:
	cy = Fn12723(m, 72)
	a = m.M
	if cy == 0 {
		goto dT
	}
	k = b + 344
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e4 < 0 {
		goto d8
	}
	e5 = 3
d9:
	switch e5 {
	default:
	case 1:
		goto ea
	case 2:
		goto eb
	case 3:
		goto ec
	case 4:
		goto ed
	case 5:
		goto ee
	case 6:
		goto ef
	case 7:
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483648
i:
	fa = b + 496
	Fn10560(m, fa, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = -2147483548
	base.MemoryCopy(m, cy, fa, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Q = b + 144
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if iK == fb {
		goto eh
	}
	iL = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	Fn12725(m, iL)
	a = m.M
eh:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+84)))
	if uint32(fc) < 2 {
		goto F
	}
	switch fc + -2 {
	default:
	case 1:
		goto ei
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn11158(m, aU, cw, 0, av, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	io = int32(*(*int8)(unsafe.Add(a, uint32(aU+av))))
	if -65 < io {
		goto ap
	}
	goto aq
dH:
	eZ = 0
	goto dI
dJ:
	e0 = 0
	goto dK
d7:
	iF = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	bg = Fn12723(m, af)
	a = m.M
	if bg == 0 {
		goto dU
	}
	if af == 0 {
		cx = bg
		goto ar
	}
	base.MemoryCopy(m, bg, iF, af)
	cx = bg
	goto ar
ej:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cD
	goto i
as:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn8633(m, 1, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Fn8633(m, 4, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = e9 + 1
	if e9 < 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cE
	goto i
ef:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8 + 1
	if 0 <= e8 {
		goto ej
	}
	goto as
ee:
	e6 = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if iJ != e6 {
		goto em
	}
	cB = e7
	cC = e6
at:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	goto i
ed:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483644
	kW = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = kW
	goto i
ec:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh != 0 {
		goto en
	}
	cz = 4
au:
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	goto i
eb:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483646
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = kr
	goto i
ea:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483647
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(iG)
	goto i
d8:
	e5 = e4 ^ -2147483648
	goto d9
en:
	iI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bi = bh << 2
	bj = Fn12722(m, bi)
	a = m.M
	if bj == 0 {
		goto el
	}
	if bi == 0 {
		cz = bj
		goto au
	}
	base.MemoryCopy(m, bj, iI, bi)
	cz = bj
	goto au
em:
	if ag == 0 {
		cB = 1
		cC = 0
		goto at
	}
	cA = Fn12722(m, ag)
	a = m.M
	if cA == 0 {
		goto ek
	}
	if ag == 0 {
		goto eo
	}
	base.MemoryCopy(m, cA, e7, ag)
eo:
	cB = cA
	cC = ag
	goto at
F:
	fd = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if fd == -1 {
		goto av
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	ff = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	if ff == 0 {
		goto ep
	}
	bk = fe + 20
	fg = ff
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(bk+-4)))
	if iO == 0 {
		goto er
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bk)))
	Fn12725(m, iP)
	a = m.M
er:
	fh = fg + -1
	if fh != 0 {
		bk = bk + 72
		fg = fh
		goto eq
	}
ep:
	if fd == 0 {
		goto av
	}
	Fn12725(m, fe)
	a = m.M
av:
	goto a
ei:
	iM = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if iM == 0 {
		goto F
	}
	iN = *(*int32)(unsafe.Add(a, uint32(Q)+76))
	Fn12725(m, iN)
	a = m.M
	goto F
es:
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cK
	goto h
aw:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn8633(m, 1, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	Fn8633(m, 4, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fn + 1
	if fn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cL
	goto h
d4:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fm + 1
	if 0 <= fm {
		goto es
	}
	goto aw
d3:
	fk = -1
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if iT != fk {
		goto ev
	}
	cI = fl
	cJ = fk
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483643
	goto h
d2:
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483644
	kX = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = kX
	goto h
d1:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl != 0 {
		goto ew
	}
	cG = 4
ay:
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(iR)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	goto h
d0:
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483646
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ks
	goto h
dZ:
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483647
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(iQ)
	goto h
dX:
	fj = fi ^ -2147483648
	goto dY
ew:
	iS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = bl << 2
	bn = Fn12722(m, bm)
	a = m.M
	if bn == 0 {
		goto eu
	}
	if bm == 0 {
		cG = bn
		goto ay
	}
	base.MemoryCopy(m, bn, iS, bm)
	cG = bn
	goto ay
ev:
	if ah == 0 {
		cI = 1
		cJ = 0
		goto ax
	}
	cH = Fn12722(m, ah)
	a = m.M
	if cH == 0 {
		goto et
	}
	if ah == 0 {
		goto ex
	}
	base.MemoryCopy(m, cH, fl, ah)
ex:
	cI = cH
	cJ = ah
	goto ax
d6:
	R = b + 144
	iV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if iV == 0 {
		goto ey
	}
	iW = *(*int32)(unsafe.Add(a, uint32(R)+20))
	Fn12725(m, iW)
	a = m.M
ey:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+84)))
	if uint32(fr) < 2 {
		goto G
	}
	switch fr + -2 {
	default:
	case 1:
		goto ez
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	goto a
G:
	fs = *(*int32)(unsafe.Add(a, uint32(R)+92))
	if fs == -1 {
		goto az
	}
	ft = *(*int32)(unsafe.Add(a, uint32(R)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(R)+100))
	if fu == 0 {
		goto eB
	}
	bo = ft + 20
	fv = fu
eC:
	iZ = *(*int32)(unsafe.Add(a, uint32(bo+-4)))
	if iZ == 0 {
		goto eD
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	Fn12725(m, i0)
	a = m.M
eD:
	fw = fv + -1
	if fw != 0 {
		bo = bo + 72
		fv = fw
		goto eC
	}
eB:
	if fs == 0 {
		goto az
	}
	Fn12725(m, ft)
	a = m.M
az:
	goto eA
ez:
	iX = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if iX == 0 {
		goto G
	}
	iY = *(*int32)(unsafe.Add(a, uint32(R)+76))
	Fn12725(m, iY)
	a = m.M
	goto G
eE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	kC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kJ
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i7
	goto a
E:
	fy = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if fy == -1 {
		goto aA
	}
	fz = *(*int32)(unsafe.Add(a, uint32(S)+96))
	fA = *(*int32)(unsafe.Add(a, uint32(S)+100))
	if fA == 0 {
		goto eF
	}
	bp = fz + 20
	fB = fA
eG:
	i5 = *(*int32)(unsafe.Add(a, uint32(bp+-4)))
	if i5 == 0 {
		goto eH
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn12725(m, i6)
	a = m.M
eH:
	fC = fB + -1
	if fC != 0 {
		bp = bp + 72
		fB = fC
		goto eG
	}
eF:
	if fy == 0 {
		goto aA
	}
	Fn12725(m, fz)
	a = m.M
aA:
	goto eE
dW:
	i3 = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if i3 == 0 {
		goto E
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(S)+76))
	Fn12725(m, i4)
	a = m.M
	goto E
eI:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+680))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	br = jg + fJ
	jh = 0
	kK = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(br))) = kK
	kL = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = kL
	kM = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = kM
	ji = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(br)+23)) = ji
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fJ + 27
	cP = Fn12723(m, 72)
	a = m.M
	if cP == 0 {
		goto aG
	}
	n = b + 344
	fK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fK < 0 {
		goto eJ
	}
	fL = 3
eK:
	switch fL {
	default:
	case 1:
		goto eL
	case 2:
		goto eM
	case 3:
		goto eN
	case 4:
		goto eO
	case 5:
		goto eP
	case 6:
		goto eQ
	case 7:
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483648
j:
	fQ = b + 496
	Fn10560(m, fQ, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	kO = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = kO
	jn = *(*int32)(unsafe.Add(a, uint32(b)+684))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jn
	base.MemoryCopy(m, cP, fQ, int32(72))
	fR = cP
	goto I
aH:
	cN = fI
	goto aI
aJ:
	cO = fH
	goto aK
aL:
	jf = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cO
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = jf
	m.G0 = ai + 16
	goto eI
eS:
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cU
	goto j
aB:
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	Fn8633(m, 1, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	Fn8633(m, 4, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fP + 1
	if fP < 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cV
	goto j
eQ:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = fO + 1
	if 0 <= fO {
		goto eS
	}
	goto aB
eP:
	fM = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if jm != fM {
		goto eV
	}
	cS = fN
	cT = fM
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483643
	goto j
eO:
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483644
	kY = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = kY
	goto j
eN:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs != 0 {
		goto eW
	}
	cQ = 4
aD:
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(jk)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	goto j
eM:
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483646
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = kN
	goto j
eL:
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483647
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(jj)
	goto j
eJ:
	fL = fK ^ -2147483648
	goto eK
eW:
	jl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = bs << 2
	bu = Fn12722(m, bt)
	a = m.M
	if bu == 0 {
		goto eU
	}
	if bt == 0 {
		cQ = bu
		goto aD
	}
	base.MemoryCopy(m, bu, jl, bt)
	cQ = bu
	goto aD
eV:
	if aj == 0 {
		cS = 1
		cT = 0
		goto aC
	}
	cR = Fn12722(m, aj)
	a = m.M
	if cR == 0 {
		goto eT
	}
	if aj == 0 {
		goto eX
	}
	base.MemoryCopy(m, cR, fN, aj)
eX:
	cS = cR
	cT = aj
	goto aC
}
func Fn10850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g2, b, g3, b0, k, cH, cI, g4, ab, g5, g6, aK, g7, l, cJ, cK int32
	var g8, cL, cM, g9, D, ha, cN, hb, hc, i, cO, cP, hd, cQ, he, cR int32
	var hf, cS, hg, cT, hh, hi, cU, hj, n, hk, hl, cV, bd, hm, hn, ho int32
	var hp, ac, cW, cX, hq, hr, hs, ht, be, cY, hu, cZ, f, hv, hw, hx int32
	var ad, bf, c0, hy, hz, F, b1, hA, hB, c1, hC, hD, hE, c2, hF, hG int32
	var hH, hI, aL, j, c3, hJ, z, hK, A, hL, c4, hM, hN, hO, c5, c6 int32
	var hP, hQ, b2, hR, b3, c7, aM, c8, c9, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, da, h1, E, db, b4, h2, dc, b5, b6, h3, bg, h4, dd, h5 int32
	var aN, de, df, aO, bh, dg, dh, di, b7, dj, h6, h7, dk, dl, h8, aP int32
	var h9, ia, ib, ic, id, G, bi, dm, dn, do, dp, b8, dq, b9, dr, ca int32
	var ds, dt, bj, cb, ie, ig, ih, H, ii, ij, ik, il, du, im, ae, dv int32
	var in, dw, dx, dy, dz, dA, io, ip, iq, cc, o, dB, dC, ir, is, cd int32
	var p, dD, dE, it, I, U, bk, iu, af, ce, dF, iv, aQ, iw, dG, dH int32
	var ix, ag, cf, dI, iy, iz, iA, dJ, dK, iB, iC, aR, iD, ah, dL, iE int32
	var dM, dN, dO, iF, dP, iG, iH, iI, iJ, iK, q, iL, iM, dQ, bl, iN int32
	var iO, iP, iQ, ai, dR, dS, iR, iS, iT, iU, bm, dT, iV, dU, g, iW int32
	var aj, bn, dV, bo, iX, ak, dW, iY, al, aS, am, bp, iZ, i0, i1, dX int32
	var dY, i2, bq, dZ, d0, i3, i4, d1, d2, br, i5, d3, cg, i6, J, ch int32
	var i7, i8, d4, i9, ja, jb, d5, jc, jd, je, jf, aT, d6, d7, jg, ci int32
	var bs, jh, ji, jj, d8, jk, jl, jm, bt, r, jn, aU, d9, ea, jo, cj int32
	var eb, jp, jq, jr, js, V, ck, jt, an, ao, ju, jv, jw, jx, aV, ec int32
	var bu, jy, jz, jA, ed, ee, bv, ef, eg, jB, eh, jC, ei, cl, ej, jD int32
	var ek, jE, el, bw, jF, aW, cm, jG, K, s, em, en, aX, jH, jI, eo int32
	var bx, jJ, jK, jL, jM, ap, ep, eq, jN, jO, jP, jQ, by, er, jR, es int32
	var h, jS, aq, bz, et, bA, ar, jT, as, eu, bB, jU, jV, jW, bC, ev int32
	var ew, ex, ey, jX, jY, jZ, ez, j0, L, cn, j1, j2, eA, j3, j4, j5 int32
	var eB, j6, j7, j8, j9, aY, at, ka, W, eC, eD, kb, kc, kd, bD, t int32
	var ke, aZ, eE, eF, kf, co, eG, kg, kh, ki, kj, X, cp, kk, au, av int32
	var kl, km, kn, ko, a0, eH, bE, kp, kq, kr, eI, eJ, bF, eK, eL, ks int32
	var eM, kt, cq, eN, ku, eO, kv, kw, a1, cr, kx, N, u, eP, eQ, ky int32
	var B, kz, C, bG, a2, kA, cs, bH, kB, kC, kD, aw, bI, eR, ax, kE int32
	var ay, eS, bJ, kF, kG, kH, bK, eT, eU, eV, eW, kI, kJ, kK, eX, eY int32
	var kL, c, eZ, e0, e1, kM, kN, kO, kP, Y, ct, kQ, az, aA, kR, kS int32
	var kT, kU, a3, e2, bL, kV, kW, kX, e3, e4, bM, e5, e6, kY, e7, kZ int32
	var cu, e8, k0, e9, k1, k2, a4, cv, k3, O, v, fa, fb, bN, a5, k4 int32
	var cw, bO, k5, k6, k7, aB, bP, fc, aC, k8, aD, fd, bQ, k9, la, lb int32
	var bR, fe, ff, fg, fh, lc, ld, le, fi, fj, lf, d, fk, fl, fm, lg int32
	var lh, li, lj, Z, cx, lk, aE, aF, ll, lm, ln, lo, a6, fn, bS, lp int32
	var lq, lr, fo, fp, bT, fq, fr, ls, fs, lt, cy, ft, lu, fu, lv, lw int32
	var a7, cz, lx, P, w, fv, fw, bU, aG, ly, aH, a8, bV, lz, lA, lB int32
	var lC, bW, fx, fy, lD, lE, lF, fz, fA, lG, e, fB, fC, fD, lH, lI int32
	var lJ, lK, aa, cA, lL, aI, aJ, lM, lN, lO, lP, a9, fE, bX, lQ, lR int32
	var lS, fF, fG, bY, fH, fI, lT, fJ, lU, cB, fK, lV, fL, lW, lX, ba int32
	var cC, lY, Q, x, fM, fN, fO, fP, lZ, l4, R, S, T, l5, l6, bZ int32
	var y, l7, bb, fQ, fR, l8, cD, fS, l9, ma, mb, cE, bc, cF, mc, md int32
	var me, fT, fU, fV, fW, fX, mf, fY, fZ, f0, f1, f2, mg, mh, mi, mj int64
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz int64
	var mA, cG, f3, mB, f4, f5, f6, f7, f8, mC, f9, ga, gb, gc, gd, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT int64
	var mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 int64
	var ge, gf, gg, gh, na, nb, nc, nd, ne, nf, ng, gi, gj, gk, gl, gm int64
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, gn, gp, gq int64
	var gr, nK, nL, nM, nN, nO, nP, nQ, gs, gt, gu, gv, gw, gx, gy, gz int64
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int64
	var n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, gA, gB int64
	var gC, gD, ol, om, on, oo, op, oq, or, gE, gF, gG, gH, gI, gJ, os int64
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, gK, gL, gM int64
	var gN, oW, oX, oY, oZ, o0, o1, o2, gO, gP, gQ, gR, gS, o3, o4, o5 int64
	var o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int64
	var pm, pn, gT, gU, gV, gW, po, pp, pq, pr, ps, pt, pu, gX, gY, gZ int64
	var g0, g1, pv, pw, px, py, pz, pA int64
	_, _, _, _, _, _, _, _, _ = ir, it, iK, jp, jq, kg, kh, l9, ma
	g2 = m.G0
	b = g2 - 448
	m.G0 = b
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g3 != 1 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto an
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b0
	cI = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	me = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = me
	g4 = 0
	fT = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fU
	fV = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = fW
	fX = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fT
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = cI
	cL = g4
	cM = k
ap:
	cE = cL
	bc = cM
	cF = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cF
	py = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pA
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE
	mc = int32(uint32(bc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(mc)
	md = int32(uint32(bc) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(md)
f:
	m.G0 = b + 448
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 19582843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = 19582834
	g9 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 447
	if g9 != 2 {
		goto aq
	}
	cU = 20539236
ar:
	hj = *(*int32)(unsafe.Add(a, uint32(cU)))
	n = Fn862(m, hj, ab)
	a = m.M
	if n != 0 {
		goto as
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = hl + 88
	bd = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = hk
	if bd == 0 {
		goto at
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hn = *(*int32)(unsafe.Add(a, _consts[43]))
	if hn == 2 {
		goto au
	}
	ho = 0
	hp = m.G0
	ac = hp - 16
	m.G0 = ac
	cW = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ho
	cX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b + 447
	hq = *(*int32)(unsafe.Add(a, _consts[43]))
	if hq != 2 {
		goto av
	}
	Fn4273(m, cX)
	a = m.M
	hr = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cW
	hs = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hs == hr {
		goto J
	}
	Fn8563(m)
	a = m.M
J:
	m.G0 = ac + 16
au:
	ht = *(*int32)(unsafe.Add(a, _consts[44]))
	if hm == ht {
		goto aw
	}
	be = b + 400
	cY = 0
	hu = m.G0
	cZ = 48
	f = hu - cZ
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(cY)
	hv = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(hv)
	Fn11411(m, f+36, f+47)
	a = m.M
	mm = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(be)+24)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(be))) = mp
	m.G0 = f + cZ
	mq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mt
ax:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mA
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l2
	hy = 0
	hz = m.G0
	F = hz - 16
	m.G0 = F
	b1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if hy < b1 {
		goto ay
	}
	if b1 == -1 {
		goto az
	}
	hA = Fn4712(m)
	a = m.M
	hB = 0
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if hA == hB {
		goto aA
	}
	if c1&255 == 3 {
		goto aB
	}
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+14)) = uint8(hC)
	Fn11401(m, F+14)
	a = m.M
aB:
	hD = Fn4710(m)
	a = m.M
	if hD != 0 {
		goto aC
	}
aD:
	hI = Fn11403(m)
	a = m.M
	aL = hI
i:
	m.G0 = F + 16
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c3 + 1
aE:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	if hJ == 3 {
		goto aF
	}
	z = b + 352
	hK = m.G0
	A = hK - 16
	m.G0 = A
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(c4)
	if hL != c4 {
		goto K
	}
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hM
	hO = Fn4272(m)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(c5)
	if c5 == c6 {
		goto aG
	}
	Fn4273(m, hO)
	a = m.M
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = hN
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hQ == hP {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	cG = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if cG == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = cG
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if 2 < uint32(b2) {
		goto aI
	}
	hR = Fn11390(m, b2)
	a = m.M
	aM = hR
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = c8 + -1
	f3 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if c8 != 1 {
		goto aK
	}
	Fn11391(m, aM)
	a = m.M
aK:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = f3
	if cG == f3 {
		goto aL
	}
aH:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(c9)
	hS = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = c9
	hT = Fn4272(m)
	a = m.M
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if hU == 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	Fn11404(m, b+380, A+8)
	a = m.M
aM:
	Fn4273(m, hT)
	a = m.M
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = hS
	hW = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hW == hV {
		goto aN
	}
	Fn8563(m)
	a = m.M
aN:
	hX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if hX != 1 {
		goto L
	}
	hY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if hY != 0 {
		goto L
	}
	m.G0 = A + 16
	da = b + 376
aO:
	h1 = *(*int32)(unsafe.Add(a, uint32(da)))
	E = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < db {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = db + 1
aP:
	b4 = 0
	if E == b4 {
		G = b4
		goto b
	}
	if j == 0 {
		G = b4
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(h2+84)))
	if dc&67108864 == 0 {
		goto aQ
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	h3 = Fn3721(m, b6, 2)
	a = m.M
	if h3 == b5 {
		goto aR
	}
	bg = b6 + 88
	h4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = dd
	h5 = *(*int32)(unsafe.Add(a, _consts[12]))
	aN = Fn3052(m, 16924155)
	a = m.M
	if aN == dd {
		goto j
	}
	Fn4107(m, b6, h5, aN)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = df
	if df != 0 {
		goto j
	}
	Fn2144(m, aN)
	a = m.M
j:
	aO = 0
	Fn4119(m, 16924106, aO)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = h4
	if bh == aO {
		G = aO
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dg {
		G = aO
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dh
	if dh != 0 {
		G = aO
		goto b
	}
	Fn2144(m, bh)
	a = m.M
	bi = 0
k:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto M
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto M
	}
	Fn2144(m, E)
	a = m.M
M:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		goto N
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto N
	}
	Fn2144(m, j)
	a = m.M
N:
	if bi != 0 {
		goto aS
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	dq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= dq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dq + 1
aT:
	b9 = *(*int32)(unsafe.Add(a, _consts[83]))
	dr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dr + 1
aU:
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	ds = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ds {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ds + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b8
	dt = b + 392
	bj = b + 352
	cb = b + 320
	ie = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(cb)))
	H = Fn2567(m, 3)
	a = m.M
	if H == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = ie
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ig
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ih
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if ii == 3 {
		goto aX
	}
	ij = Fn8991(m, bj)
	a = m.M
	du = ij
aY:
	im = *(*int32)(unsafe.Add(a, uint32(du)))
	ae = *(*int32)(unsafe.Add(a, uint32(im)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv + 1
aZ:
	in = Fn4118(m, ae, H)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto O
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto O
	}
	Fn2144(m, ae)
	a = m.M
O:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(dy)
	*(*uint8)(unsafe.Add(a, uint32(dt)+1)) = uint8(base.B2i32(in != dy))
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto P
	}
	Fn2144(m, H)
	a = m.M
P:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if io != 0 {
		goto a0
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	if ip != 0 {
		goto a1
	}
c:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = px
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	R = 1
	S = l4
	T = lZ
d:
	if aL == 2 {
		goto a2
	}
	l5 = 0
	l6 = m.G0
	bZ = l6 - 16
	m.G0 = bZ
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	if y == l5 {
		goto a3
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != l7 {
		goto a4
	}
	bb = y + 100
	fQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fR
	if fR != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fQ
	Fn4760(m, y)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l8 + -1
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = cD
	*(*int32)(unsafe.Add(a, _consts[3])) = cD
	Fn4763(m, y, 1, cD)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if y != fS+114856 {
		goto a6
	}
	base.MemoryCopy(m, y, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(fS+3700))) = y
l:
	m.G0 = bZ + 16
a2:
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = mb + -1
	cE = R
	bc = S
	cF = T
	goto I
a7:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5)+87)))
	if g6&16 != 0 {
		goto a8
	}
	aK = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1073741823 < aK {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = aK + 1
	if aK == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = aK
	if aK != 0 {
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
	goto e
a8:
	g7 = Fn10183(m, ab)
	a = m.M
	if g7 == 0 {
		goto e
	}
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto a7
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	cK = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	mf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = mf
	g8 = 0
	fY = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = f1
	f2 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fY
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = cK
	cL = g8
	cM = l
	goto ap
a:
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fO {
		goto f
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	if fP != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
	goto f
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bG == 0 {
		goto R
	}
	a2 = Fn2159(m, n, bG, 0)
	a = m.M
	if a2 != 0 {
		goto ba
	}
	kA = m.G0
	cs = kA - 16
	m.G0 = cs
	bH = Fn4125(m)
	a = m.M
	if bH == 0 {
		gz = 0
		goto bb
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	kC = *(*int32)(unsafe.Add(a, _consts[43]))
	if kC == 2 {
		goto bc
	}
	Fn8564(m, cs+15)
	a = m.M
bc:
	kD = *(*int32)(unsafe.Add(a, _consts[44]))
	if kB == kD {
		goto bd
	}
	Fn8565(m, b+400, bH)
	a = m.M
	gz = 1
bb:
	*(*int64)(unsafe.Add(a, uint32(b+392))) = gz
	m.G0 = cs + 16
	nR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if nR != 1 {
		goto be
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nV
bf:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nZ
bg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ob
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kJ
	goto a
bh:
	kz = m.G0
	C = kz - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(C))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 447
	gy = 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(gy)%64) | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(gy)%64) | base.I64_extend_i32_u(C)
	Fn8594(m, 16780435, C+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8570(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ky = m.G0
	B = ky - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(B))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 447
	gx = 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(gx)%64) | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(gx)%64) | base.I64_extend_i32_u(B)
	Fn8594(m, 16780435, B+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8570(m, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8570(m, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if iB != 2 {
		goto bn
	}
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(iC)
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR == 0 {
		goto g
	}
	iD = m.G0
	ah = iD - 16
	m.G0 = ah
	dL = Fn524(m, n, aR, 12)
	a = m.M
	if dL != 20199428 {
		q = dL
		goto bo
	}
	iE = 0
	dM = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < dM {
		goto T
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = dN
	if dN != 0 {
		goto T
	}
	Fn2144(m, 20199428)
	a = m.M
T:
	dO = 4
	iF = *(*int32)(unsafe.Add(a, uint32(aR+dO)))
	dP = 12
	iG = *(*int32)(unsafe.Add(a, uint32(iF+dP)))
	iH = *(*int32)(unsafe.Add(a, uint32(n+dO)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH+dP)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = iG
	iJ = *(*int32)(unsafe.Add(a, _consts[6]))
	iK = Fn4103(m, iJ, 17045799, ah)
	a = m.M
	q = iE
bo:
	m.G0 = ah + 16
	if q != 0 {
		goto bp
	}
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[0]))
	dQ = iM + 88
	bl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iL
	if bl == 0 {
		goto bq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iO = *(*int32)(unsafe.Add(a, _consts[43]))
	if iO == 2 {
		goto br
	}
	iP = 0
	iQ = m.G0
	ai = iQ - 16
	m.G0 = ai
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = iP
	dS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b + 447
	iR = *(*int32)(unsafe.Add(a, _consts[43]))
	if iR != 2 {
		goto bs
	}
	Fn4273(m, dS)
	a = m.M
	iS = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dR
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if iT == iS {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = ai + 16
br:
	iU = *(*int32)(unsafe.Add(a, _consts[44]))
	if iN == iU {
		goto bk
	}
	bm = b + 224
	dT = 0
	iV = m.G0
	dU = 48
	g = iV - dU
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(dT)
	iW = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(iW)
	Fn11411(m, g+36, g+47)
	a = m.M
	mD = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(bm))) = mG
	m.G0 = g + dU
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bo = b + 224
	mH = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(bo)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mO
	iX = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iX
	goto a
at:
	ad = b + 320
	bf = Fn12722(m, 8)
	a = m.M
	if bf != 0 {
		goto bu
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mw
	hw = *(*int32)(unsafe.Add(a, uint32(b)+404))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+400))
	cE = 1
	bc = hx
	cF = hw
	goto I
aq:
	D = b + 392
	ha = 20539232
	cN = b + 352
	hb = 0
	hc = m.G0
	i = hc - 64
	m.G0 = i
	cO = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hb
	cP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cO
	mg = *(*int64)(unsafe.Add(a, uint32(cN)))
	*(*int64)(unsafe.Add(a, uint32(i))) = mg
	hd = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hd
	cQ = 20539236
	he = *(*int32)(unsafe.Add(a, _consts[82]))
	if he != 2 {
		goto bw
	}
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cQ
	Fn4273(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = cO
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hf == cR {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = i + 64
	hh = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if hh != 0 {
		goto bv
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cU = hi
	goto ar
bw:
	Fn9145(m, i+24, ha, i)
	a = m.M
	mh = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if mh == 1 {
		mi = *(*int64)(unsafe.Add(a, uint32(i)+56))
		*(*int64)(unsafe.Add(a, uint32(D)+32)) = mi
		mj = *(*int64)(unsafe.Add(a, uint32(i)+48))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = mj
		mk = *(*int64)(unsafe.Add(a, uint32(i)+40))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = mk
		ml = *(*int64)(unsafe.Add(a, uint32(i)+32))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = ml
		*(*int32)(unsafe.Add(a, uint32(D))) = 1
		goto m
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	hg = *(*int32)(unsafe.Add(a, _consts[90]))
	if hg != 0 {
		goto bx
	}
	cT = cS
by:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cT
	goto m
bx:
	cT = cQ
	goto by
av:
	Fn11406(m, ac+4)
	a = m.M
	goto J
bu:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bf))) = 19765396
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+28)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(c0)
	goto ax
aC:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if c1&255 == 3 {
		goto aD
	}
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+15)) = uint8(hG)
	Fn11402(m, F+15)
	a = m.M
	hH = Fn11403(m)
	a = m.M
	aL = hH
	goto i
az:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, F, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	hE = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = b1 + 1
	c2 = 2
	hF = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hF == hE {
		aL = c2
		goto i
	}
	Fn8563(m)
	a = m.M
	aL = c2
	goto i
aF:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hZ != 1 {
		goto S
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if h0 != 0 {
		goto S
	}
	da = b + 376
	goto aO
L:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn11405(m, A, A+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10203(m, A+8, 17063712, 20103702, 20103736)
	a = m.M
	goto V
aI:
	b3 = b2 + -8
	c7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = c7 + 1
	if c7 <= -1 {
		goto V
	}
	aM = b3
	goto aJ
b:
	bi = G
	goto k
aQ:
	dl = *(*int32)(unsafe.Add(a, uint32(E+4)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if h8&64 != 0 {
		goto bz
	}
	aP = E
bA:
	h9 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+84)))
	if -1 < ia {
		goto h
	}
	if -1 < dc {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	if ib&1073741824 == 0 {
		goto h
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if ic&64 == 0 {
		goto h
	}
	id = Fn2627(m, aP, j)
	a = m.M
	bi = id
	goto k
aR:
	di = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if di < 1 {
		G = b5
		goto b
	}
	b7 = j + 16
	dj = di
bB:
	h6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	h7 = Fn4118(m, E, h6)
	a = m.M
	if h7 != 0 {
		goto bC
	}
	dk = dj + -1
	if dk == 0 {
		G = b5
		goto b
	}
	b7 = b7 + 4
	dj = dk
	goto bB
bC:
	bi = 1
	goto k
h:
	G = base.B2i32(aP == j)
	goto b
bz:
	aP = dl
	goto bA
a0:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ix == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+424))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if cf == 0 {
		goto bD
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dI == 0 {
		goto bE
	}
	m.T0[dI].(func(*base.Module, int32))(m, cf)
	a = m.M
bE:
	iy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if iy == 0 {
		goto c
	}
	Fn12726(m, cf)
	a = m.M
	goto c
W:
	U = 1
	bk = 0
	iu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if iu == bk {
		R = bk
		S = I
		T = U
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if ce == 0 {
		goto bF
	}
	dF = *(*int32)(unsafe.Add(a, uint32(af)))
	if dF == 0 {
		goto bG
	}
	m.T0[dF].(func(*base.Module, int32))(m, ce)
	a = m.M
bG:
	iv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if iv == 0 {
		R = bk
		S = I
		T = U
		goto d
	}
	Fn12726(m, ce)
	a = m.M
	R = bk
	S = I
	T = U
	goto d
a1:
	is = *(*int32)(unsafe.Add(a, uint32(b)+384))
	cd = *(*int32)(unsafe.Add(a, uint32(is+4)))
	p = Fn12723(m, 72)
	a = m.M
	if p == 0 {
		goto bl
	}
	dD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dD + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cd
	dE = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	mC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = mC
	it = 0
	f9 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = gc
	gd = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f9
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = dE
	I = p
	goto W
aS:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+384))
	cc = *(*int32)(unsafe.Add(a, uint32(iq+4)))
	o = Fn12723(m, 72)
	a = m.M
	if o == 0 {
		goto bm
	}
	dB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dB + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cc
	dC = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	mB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = mB
	ir = 0
	f4 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = f6
	f7 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f4
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = dC
	I = o
	goto W
X:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ik = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if ik != 1 {
		goto X
	}
	il = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if il != 0 {
		goto X
	}
	du = b + 376
	goto aY
bF:
	aQ = 0
	iw = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(aQ < iw) {
		Fn8601(m, af)
		a = m.M
		R = aQ
		S = I
		T = U
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dG {
		R = aQ
		S = I
		T = U
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dH
	if dH != 0 {
		R = aQ
		S = I
		T = U
		goto d
	}
	Fn2144(m, af)
	a = m.M
	R = aQ
	S = I
	T = U
	goto d
bD:
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(iz < iA) {
		Fn8601(m, ag)
		a = m.M
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dJ {
		goto c
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dK
	if dK != 0 {
		goto c
	}
	Fn2144(m, ag)
	a = m.M
	goto c
bJ:
	aX = Fn2159(m, n, bw, 1)
	a = m.M
	if aX != 0 {
		goto bK
	}
	jH = 0
	jI = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = jI + 88
	bx = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = jH
	if bx == 0 {
		goto bL
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	jK = *(*int32)(unsafe.Add(a, _consts[43]))
	if jK == 2 {
		goto bM
	}
	jL = 0
	jM = m.G0
	ap = jM - 16
	m.G0 = ap
	ep = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = jL
	eq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b + 447
	jN = *(*int32)(unsafe.Add(a, _consts[43]))
	if jN != 2 {
		goto bN
	}
	Fn4273(m, eq)
	a = m.M
	jO = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ep
	jP = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if jP == jO {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	m.G0 = ap + 16
bM:
	jQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if jJ == jQ {
		goto bi
	}
	by = b + 264
	er = 0
	jR = m.G0
	es = 48
	h = jR - es
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(er)
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(jS)
	Fn11411(m, h+36, h+47)
	a = m.M
	nh = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(by)+24)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(by))) = nk
	m.G0 = h + es
bO:
	bA = b + 264
	nl = *(*int64)(unsafe.Add(a, uint32(bA)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = no
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nA
	jY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jY
	goto a
bQ:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = jF
	ne = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nf
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483625
	aW = b + 352
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jG = m.G0
	K = jG - 48
	m.G0 = K
	s = Fn12722(m, 72)
	a = m.M
	if s == 0 {
		goto bR
	}
	em = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < em {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = em + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	en = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	ng = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ng
	gi = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(aW)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = gm
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = gm
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = gl
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gk
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gj
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = en
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = K + 48
	goto a
g:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bw != 0 {
		goto bJ
	}
	goto Q
bp:
	ak = b + 16
	dW = 0
	iY = m.G0
	al = iY - 48
	m.G0 = al
	aS = Fn1648(m, dW)
	a = m.M
	if aS == dW {
		goto bT
	}
	am = Fn2159(m, q, aS, 2)
	a = m.M
	if am != 0 {
		goto Z
	}
	bp = Fn4125(m)
	a = m.M
	if bp == 0 {
		goto bU
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	i0 = *(*int32)(unsafe.Add(a, _consts[43]))
	if i0 == 2 {
		goto bV
	}
	Fn8564(m, al+47)
	a = m.M
bV:
	i1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if iZ == i1 {
		goto bW
	}
	Fn8565(m, al+8, bp)
	a = m.M
Z:
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		goto aa
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		goto aa
	}
	Fn2144(m, aS)
	a = m.M
aa:
	if am != 0 {
		goto bX
	}
	i2 = 1
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(i2)
	bq = al + 8
	mP = *(*int64)(unsafe.Add(a, uint32(bq)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(bq)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = mS
n:
	m.G0 = al + 48
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if i3 != 1 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = m0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i4
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
bq:
	aj = b + 224
	bn = Fn12722(m, 8)
	a = m.M
	if bn != 0 {
		goto bZ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn11406(m, ai+4)
	a = m.M
	goto U
bZ:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bn))) = 19765396
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+28)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(dV)
	goto bt
bW:
	Fn8570(m, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8566(m, al+8)
	a = m.M
	goto Z
bT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8981(m, ak, am)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d0
	if d0 != 0 {
		goto n
	}
	Fn2144(m, am)
	a = m.M
	goto n
bY:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if i5 != 0 {
		goto b0
	}
	if 1073741823 < br {
		goto ab
	}
	d3 = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	if d3 != 0 {
		goto ab
	}
	Fn2144(m, q)
	a = m.M
ab:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	i6 = m.G0
	J = i6 - 16
	m.G0 = J
	ch = *(*int32)(unsafe.Add(a, _consts[26]))
	if cg < ch {
		goto b1
	}
	if ch == -1 {
		goto b2
	}
	i7 = Fn4712(m)
	a = m.M
	i8 = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if i7 == i8 {
		goto b3
	}
	if d4&255 == 3 {
		goto b4
	}
	i9 = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+14)) = uint8(i9)
	Fn11401(m, J+14)
	a = m.M
b4:
	ja = Fn4710(m)
	a = m.M
	if ja != 0 {
		goto b5
	}
b6:
	jf = Fn11403(m)
	a = m.M
	aT = jf
o:
	m.G0 = J + 16
	d6 = Fn2152(m, aR)
	a = m.M
	if d6 != 0 {
		goto b7
	}
	d7 = b + 400
	jg = m.G0
	ci = jg - 16
	m.G0 = ci
	bs = Fn4125(m)
	a = m.M
	if bs == 0 {
		goto b8
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ji = *(*int32)(unsafe.Add(a, _consts[43]))
	if ji == 2 {
		goto b9
	}
	Fn8564(m, ci+15)
	a = m.M
b9:
	jj = *(*int32)(unsafe.Add(a, _consts[44]))
	if jh == jj {
		goto ca
	}
	Fn8565(m, d7, bs)
	a = m.M
cb:
	m.G0 = ci + 16
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = m4
	d8 = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d8
	jk = Fn8801(m, aR, b+352, b, 19618064)
	a = m.M
	if aT == 2 {
		goto cd
	}
	jl = 0
	jm = m.G0
	bt = jm - 16
	m.G0 = bt
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	if r == jl {
		goto ce
	}
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != jn {
		goto cf
	}
	aU = r + 100
	d9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea
	if ea != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	Fn4760(m, r)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = jo + -1
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = cj
	*(*int32)(unsafe.Add(a, _consts[3])) = cj
	Fn4763(m, r, 1, cj)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if r != eb+114856 {
		goto ch
	}
	base.MemoryCopy(m, r, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(eb+3700))) = r
p:
	m.G0 = bt + 16
cd:
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = jr + -1
	if jk != 0 {
		goto bj
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = js
	m5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = m5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 19581032
	V = b + 392
	ck = b + 352
	jt = m.G0
	an = jt - 48
	m.G0 = an
	ao = Fn1776(m)
	a = m.M
	if ao == 0 {
		goto ci
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(ck)))
	jx = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aV = Fn3049(m, jw, jx)
	a = m.M
	if aV == 0 {
		goto cj
	}
	ec = Fn1807(m, ao, aV, jv)
	a = m.M
	if -1 < ec {
		goto q
	}
	bu = Fn4125(m)
	a = m.M
	if bu == 0 {
		goto ck
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jz = *(*int32)(unsafe.Add(a, _consts[43]))
	if jz == 2 {
		goto cl
	}
	Fn8564(m, an+47)
	a = m.M
cl:
	jA = *(*int32)(unsafe.Add(a, _consts[44]))
	if jy != jA {
		goto cm
	}
	Fn8570(m, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	if 1073741823 < br {
		goto g
	}
	el = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
	goto g
b5:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	if d4&255 == 3 {
		goto b6
	}
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(jd)
	Fn11402(m, J+15)
	a = m.M
	je = Fn11403(m)
	a = m.M
	aT = je
	goto o
b2:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, J, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	jb = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ch + 1
	d5 = 2
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if jc == jb {
		aT = d5
		goto o
	}
	Fn8563(m)
	a = m.M
	aT = d5
	goto o
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d6
	d8 = cg
	goto cc
ca:
	Fn8570(m, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8566(m, d7)
	a = m.M
	goto cb
cf:
	*(*int32)(unsafe.Add(a, uint32(bt))) = r
	Fn4738(m, 16915629, 16901368, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	if aT != 1 {
		goto p
	}
	jp = Fn4272(m)
	a = m.M
	goto p
ch:
	Fn2361(m, r)
	a = m.M
	goto p
cn:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if jB == 0 {
		goto bQ
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gh
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = gh
	na = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gg
	nb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gf
	nc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = ge
	nd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nd
	jC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jC
	ei = b + 320
	cl = *(*int32)(unsafe.Add(a, uint32(ei)))
	if cl < 0 {
		goto co
	}
	ej = eh
cp:
	switch ej {
	case 0, 2:
		goto r
	case 1:
		goto cq
	default:
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if jD == 0 {
		goto r
	}
	ek = b + 328
cr:
	jE = *(*int32)(unsafe.Add(a, uint32(ek)))
	Fn12725(m, jE)
	a = m.M
r:
	goto a
cj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto ac
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		goto ac
	}
	Fn2144(m, aV)
	a = m.M
ac:
	if -1 < ec {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	bv = an + 8
	m6 = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = m9
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto s
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto s
	}
	Fn2144(m, ao)
	a = m.M
s:
	m.G0 = an + 48
	goto cn
cm:
	Fn8565(m, an+8, bu)
	a = m.M
	goto q
ck:
	Fn8566(m, an+8)
	a = m.M
	goto q
cs:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ao
	goto s
cq:
	if cl == 0 {
		goto r
	}
	ek = b + 324
	goto cr
co:
	ej = cl ^ -2147483648
	goto cp
bR:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if jZ != 0 {
		goto Q
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4294967296
	j0 = m.G0
	L = j0 - 16
	m.G0 = L
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
	if ez < cn {
		goto cu
	}
	if cn == -1 {
		goto cv
	}
	j1 = Fn4712(m)
	a = m.M
	j2 = 0
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if j1 == j2 {
		goto cw
	}
	if eA&255 == 3 {
		goto cx
	}
	j3 = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+14)) = uint8(j3)
	Fn11401(m, L+14)
	a = m.M
cx:
	j4 = Fn4710(m)
	a = m.M
	if j4 != 0 {
		goto cy
	}
cz:
	j9 = Fn11403(m)
	a = m.M
	aY = j9
t:
	m.G0 = L + 16
	at = b + 392
	ka = m.G0
	W = ka - 48
	m.G0 = W
	eC = Fn2152(m, bw)
	a = m.M
	if eC != 0 {
		goto cA
	}
	Fn8616(m, W+16)
	a = m.M
	nB = *(*int64)(unsafe.Add(a, uint32(W)+40))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(W)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = nE
	eD = 1
cB:
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	m.G0 = W + 48
	kb = Fn8801(m, bw, b+392, b+320, 19618064)
	a = m.M
	if aY == 2 {
		goto cC
	}
	kc = 0
	kd = m.G0
	bD = kd - 16
	m.G0 = bD
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	if t == kc {
		goto cD
	}
	ke = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != ke {
		goto cE
	}
	aZ = t + 100
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eF
	if eF != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	Fn4760(m, t)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kf + -1
	co = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = co
	*(*int32)(unsafe.Add(a, _consts[3])) = co
	Fn4763(m, t, 1, co)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if t != eG+114856 {
		goto cG
	}
	base.MemoryCopy(m, t, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(eG+3700))) = t
u:
	m.G0 = bD + 16
cC:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ki + -1
	if kb != 0 {
		goto bh
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kj
	nF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = nF
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 19949790
	X = b + 392
	cp = b + 320
	kk = m.G0
	au = kk - 48
	m.G0 = au
	av = Fn1776(m)
	a = m.M
	if av == 0 {
		goto cH
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(cp)))
	ko = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	a0 = Fn3049(m, kn, ko)
	a = m.M
	if a0 == 0 {
		goto cI
	}
	eH = Fn1807(m, av, a0, km)
	a = m.M
	if -1 < eH {
		goto v
	}
	bE = Fn4125(m)
	a = m.M
	if bE == 0 {
		goto cJ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	kq = *(*int32)(unsafe.Add(a, _consts[43]))
	if kq == 2 {
		goto cK
	}
	Fn8564(m, au+47)
	a = m.M
cK:
	kr = *(*int32)(unsafe.Add(a, _consts[44]))
	if kp != kr {
		goto cL
	}
	Fn8570(m, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ar = b + 56
	jT = m.G0
	as = jT - 48
	m.G0 = as
	eu = Fn2163(m, aX)
	a = m.M
	if -1 < eu {
		goto cM
	}
	bB = Fn4125(m)
	a = m.M
	if bB == 0 {
		goto cN
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	jV = *(*int32)(unsafe.Add(a, _consts[43]))
	if jV == 2 {
		goto cO
	}
	Fn8564(m, as+47)
	a = m.M
cO:
	jW = *(*int32)(unsafe.Add(a, _consts[44]))
	if jU == jW {
		goto cP
	}
	Fn8565(m, as+8, bB)
	a = m.M
cQ:
	bC = as + 8
	np = *(*int64)(unsafe.Add(a, uint32(bC)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = ns
	ew = 1
cR:
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(ew)
	m.G0 = as + 48
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto ad
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey
	if ey != 0 {
		goto ad
	}
	Fn2144(m, aX)
	a = m.M
ad:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if jX == 0 {
		goto ct
	}
	goto bP
bL:
	aq = b + 264
	bz = Fn12722(m, 8)
	a = m.M
	if bz != 0 {
		goto cS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn11406(m, ap+4)
	a = m.M
	goto Y
cS:
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bz))) = 19765396
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+28)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(et)
	goto bO
cP:
	Fn8570(m, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(base.B2i32(eu != ev))
	ew = ev
	goto cR
cN:
	Fn8566(m, as+8)
	a = m.M
	goto cQ
cy:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	if eA&255 == 3 {
		goto cz
	}
	j7 = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(j7)
	Fn11402(m, L+15)
	a = m.M
	j8 = Fn11403(m)
	a = m.M
	aY = j8
	goto t
cv:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, L, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	j5 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = cn + 1
	eB = 2
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if j6 == j5 {
		aY = eB
		goto t
	}
	Fn8563(m)
	a = m.M
	aY = eB
	goto t
cA:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eC
	eD = 0
	goto cB
cE:
	*(*int32)(unsafe.Add(a, uint32(bD))) = t
	Fn4738(m, 16915629, 16901368, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if aY != 1 {
		goto u
	}
	kg = Fn4272(m)
	a = m.M
	goto u
cG:
	Fn2361(m, t)
	a = m.M
	goto u
cT:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ks != 1 {
		goto cU
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gr
	eM = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = gr
	nK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gq
	nL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gp
	nM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gn
	nN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nN
	kt = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kt
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq < 0 {
		goto cV
	}
	eN = eM
cW:
	switch eN {
	case 0, 2:
		goto w
	case 1:
		goto cX
	default:
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ku == 0 {
		goto w
	}
	eO = b + 8
cY:
	kv = *(*int32)(unsafe.Add(a, uint32(eO)))
	Fn12725(m, kv)
	a = m.M
w:
	goto a
cI:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		goto ae
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eJ
	if eJ != 0 {
		goto ae
	}
	Fn2144(m, a0)
	a = m.M
ae:
	if -1 < eH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	bF = au + 8
	nG = *(*int64)(unsafe.Add(a, uint32(bF)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = nJ
	eK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eK {
		goto x
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eL
	if eL != 0 {
		goto x
	}
	Fn2144(m, av)
	a = m.M
x:
	m.G0 = au + 48
	goto cT
cL:
	Fn8565(m, au+8, bE)
	a = m.M
	goto v
cJ:
	Fn8566(m, au+8)
	a = m.M
	goto v
cZ:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = av
	goto x
cU:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = kw
	nO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nP
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483626
	a1 = b + 352
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kx = m.G0
	N = kx - 48
	m.G0 = N
	u = Fn12722(m, 72)
	a = m.M
	if u == 0 {
		goto c0
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eP {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eP + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cr
	eQ = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	nQ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = nQ
	gs = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(a1)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(a1)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = gw
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = gw
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = gv
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gu
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gt
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = N + 48
	goto a
cX:
	if cq == 0 {
		goto w
	}
	eO = b + 4
	goto cY
cV:
	eN = cq ^ -2147483648
	goto cW
c0:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bN == 0 {
		goto af
	}
	a5 = Fn2159(m, n, bN, 5)
	a = m.M
	if a5 != 0 {
		goto c2
	}
	k4 = m.G0
	cw = k4 - 16
	m.G0 = cw
	bO = Fn4125(m)
	a = m.M
	if bO == 0 {
		gJ = 0
		goto c3
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	k6 = *(*int32)(unsafe.Add(a, _consts[43]))
	if k6 == 2 {
		goto c4
	}
	Fn8564(m, cw+15)
	a = m.M
c4:
	k7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if k5 == k7 {
		goto c5
	}
	Fn8565(m, b+400, bO)
	a = m.M
	gJ = 1
c3:
	*(*int64)(unsafe.Add(a, uint32(b+392))) = gJ
	m.G0 = cw + 16
	os = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if os != 1 {
		goto c6
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ow
c7:
	ox = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oA
c8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oM
	ld = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ld
	goto a
c9:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if kK != 0 {
		goto R
	}
	eX = b | 4
	eY = 0
	kL = m.G0
	c = kL - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eY
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	eZ = Fn8818(m)
	a = m.M
	e0 = Fn2152(m, bG)
	a = m.M
	if e0 != 0 {
		goto da
	}
	Fn8616(m, c+72)
	a = m.M
	oc = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = of
	e1 = 1
db:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e1
	kM = Fn8801(m, bG, c+24, c+12, 19618064)
	a = m.M
	if eZ == 2 {
		goto dc
	}
	Fn4821(m, eZ)
	a = m.M
dc:
	kN = 0
	kO = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = kO + -1
	if kM == kN {
		goto dd
	}
	Fn8600(m, 20089860, 55, c+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ax = b + 96
	kE = m.G0
	ay = kE - 48
	m.G0 = ay
	eS = Fn2163(m, a2)
	a = m.M
	if -1 < eS {
		goto de
	}
	bJ = Fn4125(m)
	a = m.M
	if bJ == 0 {
		goto df
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	kG = *(*int32)(unsafe.Add(a, _consts[43]))
	if kG == 2 {
		goto dg
	}
	Fn8564(m, ay+47)
	a = m.M
dg:
	kH = *(*int32)(unsafe.Add(a, _consts[44]))
	if kF == kH {
		goto dh
	}
	Fn8565(m, ay+8, bJ)
	a = m.M
di:
	bK = ay + 8
	n0 = *(*int64)(unsafe.Add(a, uint32(bK)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(bK)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = n3
	eU = 1
dj:
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(eU)
	m.G0 = ay + 48
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto ag
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW
	if eW != 0 {
		goto ag
	}
	Fn2144(m, a2)
	a = m.M
ag:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if kI == 0 {
		goto c9
	}
	goto bg
bd:
	Fn8570(m, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aw = b + 352
	bI = Fn12722(m, 8)
	a = m.M
	if bI != 0 {
		goto dk
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	goto bf
dk:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bI))) = 19765396
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+28)) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(eR)
	goto dl
dh:
	Fn8570(m, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(base.B2i32(eS != eT))
	eU = eT
	goto dj
df:
	Fn8566(m, ay+8)
	a = m.M
	goto di
dm:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 19938421
	Y = b + 392
	ct = b + 320
	kQ = m.G0
	az = kQ - 48
	m.G0 = az
	aA = Fn1776(m)
	a = m.M
	if aA == 0 {
		goto dn
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(ct)))
	kU = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	a3 = Fn3049(m, kT, kU)
	a = m.M
	if a3 == 0 {
		goto do
	}
	e2 = Fn1807(m, aA, a3, kS)
	a = m.M
	if -1 < e2 {
		goto y
	}
	bL = Fn4125(m)
	a = m.M
	if bL == 0 {
		goto dp
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kW = *(*int32)(unsafe.Add(a, _consts[43]))
	if kW == 2 {
		goto dq
	}
	Fn8564(m, az+47)
	a = m.M
dq:
	kX = *(*int32)(unsafe.Add(a, _consts[44]))
	if kV != kX {
		goto dr
	}
	Fn8570(m, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e0
	e1 = eY
	goto db
dd:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = kP
	og = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(eX))) = og
	m.G0 = c + 112
	goto dm
ds:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if kY != 1 {
		goto dt
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = gD
	ol = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gC
	om = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = om
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gB
	on = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gA
	oo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oo
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kZ
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	if cu < 0 {
		goto du
	}
	e8 = e7
dv:
	switch e8 {
	case 0, 2:
		goto z
	case 1:
		goto dw
	default:
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k0 == 0 {
		goto z
	}
	e9 = b + 8
dx:
	k1 = *(*int32)(unsafe.Add(a, uint32(e9)))
	Fn12725(m, k1)
	a = m.M
z:
	goto a
do:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e3 {
		goto ah
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e4
	if e4 != 0 {
		goto ah
	}
	Fn2144(m, a3)
	a = m.M
ah:
	if -1 < e2 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	bM = az + 8
	oh = *(*int64)(unsafe.Add(a, uint32(bM)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ok
	e5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e5 {
		goto A
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e6
	if e6 != 0 {
		goto A
	}
	Fn2144(m, aA)
	a = m.M
A:
	m.G0 = az + 48
	goto ds
dr:
	Fn8565(m, az+8, bL)
	a = m.M
	goto y
dp:
	Fn8566(m, az+8)
	a = m.M
	goto y
dy:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aA
	goto A
dt:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = k2
	op = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oq
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483627
	a4 = b + 352
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k3 = m.G0
	O = k3 - 48
	m.G0 = O
	v = Fn12722(m, 72)
	a = m.M
	if v == 0 {
		goto dz
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fa {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fa + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cv
	fb = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	or = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = or
	gE = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(a4)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = gI
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = gI
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = gH
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = gG
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = gF
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = fb
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = O + 48
	goto a
dw:
	if cu == 0 {
		goto z
	}
	e9 = b + 4
	goto dx
du:
	e8 = cu ^ -2147483648
	goto dv
dz:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bU == 0 {
		goto ai
	}
	aG = b + 176
	ly = m.G0
	aH = ly - 48
	m.G0 = aH
	a8 = Fn2159(m, n, bU, 4)
	a = m.M
	if a8 != 0 {
		goto dB
	}
	bV = Fn4125(m)
	a = m.M
	if bV == 0 {
		goto dC
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	lA = *(*int32)(unsafe.Add(a, _consts[43]))
	if lA == 2 {
		goto dD
	}
	Fn8564(m, aH+47)
	a = m.M
dD:
	lB = *(*int32)(unsafe.Add(a, _consts[44]))
	if lz == lB {
		goto dE
	}
	Fn8565(m, aH+8, bV)
	a = m.M
dF:
	lC = 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(lC)
	bW = aH + 8
	o3 = *(*int64)(unsafe.Add(a, uint32(bW)+24))
	*(*int64)(unsafe.Add(a, uint32(aG)+32)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = o6
B:
	m.G0 = aH + 48
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if lD == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pe
	lE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lE
	goto a
dH:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if le != 0 {
		goto af
	}
	fi = b | 4
	fj = 0
	lf = m.G0
	d = lf - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fj
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	fk = Fn8818(m)
	a = m.M
	fl = Fn2152(m, bN)
	a = m.M
	if fl != 0 {
		goto dI
	}
	Fn8616(m, d+72)
	a = m.M
	oN = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = oQ
	fm = 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fm
	lg = Fn8801(m, bN, d+24, d+12, 19618064)
	a = m.M
	if fk == 2 {
		goto dK
	}
	Fn4821(m, fk)
	a = m.M
dK:
	lh = 0
	li = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = li + -1
	if lg == lh {
		goto dL
	}
	Fn8600(m, 20089860, 55, d+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	aC = b + 136
	k8 = m.G0
	aD = k8 - 48
	m.G0 = aD
	fd = Fn2163(m, a5)
	a = m.M
	if -1 < fd {
		goto dM
	}
	bQ = Fn4125(m)
	a = m.M
	if bQ == 0 {
		goto dN
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	la = *(*int32)(unsafe.Add(a, _consts[43]))
	if la == 2 {
		goto dO
	}
	Fn8564(m, aD+47)
	a = m.M
dO:
	lb = *(*int32)(unsafe.Add(a, _consts[44]))
	if k9 == lb {
		goto dP
	}
	Fn8565(m, aD+8, bQ)
	a = m.M
dQ:
	bR = aD + 8
	oB = *(*int64)(unsafe.Add(a, uint32(bR)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+32)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = oE
	ff = 1
dR:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(ff)
	m.G0 = aD + 48
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		goto aj
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fh
	if fh != 0 {
		goto aj
	}
	Fn2144(m, a5)
	a = m.M
aj:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if lc == 0 {
		goto dH
	}
	goto c8
c5:
	Fn8570(m, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	aB = b + 352
	bP = Fn12722(m, 8)
	a = m.M
	if bP != 0 {
		goto dS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	goto c7
dS:
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bP))) = 19765396
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+28)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(fc)
	goto dT
dP:
	Fn8570(m, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+1)) = uint8(base.B2i32(fd != fe))
	ff = fe
	goto dR
dN:
	Fn8566(m, aD+8)
	a = m.M
	goto dQ
dU:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 19581043
	Z = b + 392
	cx = b + 320
	lk = m.G0
	aE = lk - 48
	m.G0 = aE
	aF = Fn1776(m)
	a = m.M
	if aF == 0 {
		goto dV
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(cx)))
	lo = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	a6 = Fn3049(m, ln, lo)
	a = m.M
	if a6 == 0 {
		goto dW
	}
	fn = Fn1807(m, aF, a6, lm)
	a = m.M
	if -1 < fn {
		goto C
	}
	bS = Fn4125(m)
	a = m.M
	if bS == 0 {
		goto dX
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lq = *(*int32)(unsafe.Add(a, _consts[43]))
	if lq == 2 {
		goto dY
	}
	Fn8564(m, aE+47)
	a = m.M
dY:
	lr = *(*int32)(unsafe.Add(a, _consts[44]))
	if lp != lr {
		goto dZ
	}
	Fn8570(m, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fl
	fm = fj
	goto dJ
dL:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = lj
	oR = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(fi))) = oR
	m.G0 = d + 112
	goto dU
d0:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ls != 1 {
		goto d1
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gN
	fs = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = gN
	oW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gM
	oX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gL
	oY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gK
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oZ
	lt = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lt
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	if cy < 0 {
		goto d2
	}
	ft = fs
d3:
	switch ft {
	case 0, 2:
		goto D
	case 1:
		goto d4
	default:
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lu == 0 {
		goto D
	}
	fu = b + 8
d5:
	lv = *(*int32)(unsafe.Add(a, uint32(fu)))
	Fn12725(m, lv)
	a = m.M
D:
	goto a
dW:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fo {
		goto ak
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fp
	if fp != 0 {
		goto ak
	}
	Fn2144(m, a6)
	a = m.M
ak:
	if -1 < fn {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	bT = aE + 8
	oS = *(*int64)(unsafe.Add(a, uint32(bT)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = oV
	fq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fq {
		goto E
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fr
	if fr != 0 {
		goto E
	}
	Fn2144(m, aF)
	a = m.M
E:
	m.G0 = aE + 48
	goto d0
dZ:
	Fn8565(m, aE+8, bS)
	a = m.M
	goto C
dX:
	Fn8566(m, aE+8)
	a = m.M
	goto C
d6:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aF
	goto E
d1:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = lw
	o0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483628
	a7 = b + 352
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lx = m.G0
	P = lx - 48
	m.G0 = P
	w = Fn12722(m, 72)
	a = m.M
	if w == 0 {
		goto d7
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fv {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fv + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cz
	fw = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fw
	o2 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = o2
	gO = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(a7)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(a7)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(a7)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = gS
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = gS
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = gR
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = gQ
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = gP
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = P + 48
	goto a
d4:
	if cy == 0 {
		goto D
	}
	fu = b + 4
	goto d5
d2:
	ft = cy ^ -2147483648
	goto d3
d7:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto f
dE:
	Fn8570(m, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	Fn8981(m, aG, a8)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fx {
		goto B
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fy
	if fy != 0 {
		goto B
	}
	Fn2144(m, a8)
	a = m.M
	goto B
dC:
	Fn8566(m, aH+8)
	a = m.M
	goto dF
dG:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if lF != 0 {
		goto ai
	}
	fz = b | 4
	fA = 0
	lG = m.G0
	e = lG - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fA
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	fB = Fn8818(m)
	a = m.M
	fC = Fn2152(m, bU)
	a = m.M
	if fC != 0 {
		goto d9
	}
	Fn8616(m, e+72)
	a = m.M
	pf = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = pi
	fD = 1
ea:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fD
	lH = Fn8801(m, bU, e+24, e+12, 19618064)
	a = m.M
	if fB == 2 {
		goto eb
	}
	Fn4821(m, fB)
	a = m.M
eb:
	lI = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = lJ + -1
	if lH == lI {
		goto ec
	}
	Fn8600(m, 20089860, 55, e+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 19581045
	aa = b + 392
	cA = b + 320
	lL = m.G0
	aI = lL - 48
	m.G0 = aI
	aJ = Fn1776(m)
	a = m.M
	if aJ == 0 {
		goto ee
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(cA)))
	lP = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	a9 = Fn3049(m, lO, lP)
	a = m.M
	if a9 == 0 {
		goto ef
	}
	fE = Fn1807(m, aJ, a9, lN)
	a = m.M
	if -1 < fE {
		goto F
	}
	bX = Fn4125(m)
	a = m.M
	if bX == 0 {
		goto eg
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	lR = *(*int32)(unsafe.Add(a, _consts[43]))
	if lR == 2 {
		goto eh
	}
	Fn8564(m, aI+47)
	a = m.M
eh:
	lS = *(*int32)(unsafe.Add(a, _consts[44]))
	if lQ != lS {
		goto ei
	}
	Fn8570(m, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fC
	fD = fA
	goto ea
ec:
	lK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = lK
	pj = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(fz))) = pj
	m.G0 = e + 112
	goto ed
ej:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if lT != 1 {
		goto ek
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gW
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = gW
	po = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = po
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gV
	pp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gU
	pq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gT
	pr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pr
	lU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lU
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	if cB < 0 {
		goto el
	}
	fK = fJ
em:
	switch fK {
	case 0, 2:
		goto G
	case 1:
		goto en
	default:
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lV == 0 {
		goto G
	}
	fL = b + 8
eo:
	lW = *(*int32)(unsafe.Add(a, uint32(fL)))
	Fn12725(m, lW)
	a = m.M
G:
	goto a
ef:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fF {
		goto al
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fG
	if fG != 0 {
		goto al
	}
	Fn2144(m, a9)
	a = m.M
al:
	if -1 < fE {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	bY = aI + 8
	pk = *(*int64)(unsafe.Add(a, uint32(bY)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = pn
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fI
	if fI != 0 {
		goto H
	}
	Fn2144(m, aJ)
	a = m.M
H:
	m.G0 = aI + 48
	goto ej
ei:
	Fn8565(m, aI+8, bX)
	a = m.M
	goto F
eg:
	Fn8566(m, aI+8)
	a = m.M
	goto F
ep:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aJ
	goto H
ek:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = lX
	ps = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = -2147483629
	ba = b + 352
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lY = m.G0
	Q = lY - 48
	m.G0 = Q
	x = Fn12722(m, 72)
	a = m.M
	if x == 0 {
		goto eq
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fM + 1
er:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cC
	fN = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fN
	pu = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = pu
	gX = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(ba)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(ba)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = g1
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = g1
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = g0
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = gZ
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = gY
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = fN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = Q + 48
	goto a
en:
	if cB == 0 {
		goto G
	}
	fL = b + 4
	goto eo
el:
	fK = cB ^ -2147483648
	goto em
eq:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = y
	Fn4738(m, 16915629, 16901368, bZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if aL != 1 {
		goto l
	}
	l9 = Fn4272(m)
	a = m.M
	goto l
a6:
	Fn2361(m, y)
	a = m.M
	goto l
}
func Fn10891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fl, b, c, fm, k, bW, bX, fn, bY, l, bZ, b0, fo, b1, fp, b2 int32
	var b3, f, e, b4, fq, fr, fs, b5, X, bj, b6, b7, b8, b9, ft, bk int32
	var aZ, fu, Y, ca, az, fv, cb, bl, fw, cc, fx, ak, Z, n, z, bm int32
	var aA, fy, cd, bn, fz, ce, fA, al, aa, a0, ab, i, cf, bo, cg, A int32
	var ch, aB, fB, ci, bp, cj, fC, ck, fD, aC, G, cl, am, an, a1, cm int32
	var o, ao, v, fE, fF, B, fG, fH, aD, fI, fJ, cn, fK, ap, co, a2 int32
	var cp, cq, cr, cs, fL, ct, cu, cv, fM, bq, br, cw, cx, fN, g, aE int32
	var fO, cy, bs, fP, cz, fQ, ac, aq, cA, C, bt, aF, fR, cB, bu, fS int32
	var cC, fT, ad, ar, cD, as, w, d, fU, aG, cE, cF, bv, bw, aH, fV int32
	var fW, fX, fY, fZ, cG, f0, f1, f2, f3, cH, at, x, f4, f5, cI, aI int32
	var aJ, D, h, cJ, E, aK, aL, f6, cK, bx, cL, f7, cM, f8, aM, H int32
	var cN, aN, aO, a3, by, f9, ga, gb, gc, gd, cO, ge, gf, gg, gh, cP int32
	var au, y, gi, gj, gk, a4, gl, ae, bz, cQ, gm, cR, bA, gn, gp, gq int32
	var gr, gs, bB, cS, cT, aP, aQ, a5, j, I, gt, cU, cV, cW, gu, cX int32
	var J, cY, cZ, gv, c0, c1, gw, c2, bC, aR, gx, K, p, c3, c4, L int32
	var N, c5, O, c6, bD, c7, gy, c8, gz, c9, da, db, gA, dc, P, dd int32
	var de, gB, df, dg, gC, dh, bE, aS, gD, Q, q, di, dj, r, af, bF int32
	var gE, gF, gG, gH, gI, gJ, dk, gK, gL, gM, gN, dl, ag, dm, dn, do int32
	var gO, dp, gP, dq, gQ, bG, bH, gR, dr, ds, dt, gS, du, R, dv, dw int32
	var gT, dx, dy, gU, dz, bI, aT, gV, S, s, dA, dB, bJ, dC, dD, dE int32
	var a6, gW, gX, dF, gY, dG, gZ, g0, g1, aU, g2, g3, dH, g4, g5, a7 int32
	var g6, g7, dI, bK, dJ, g8, g9, ha, hb, hc, hd, he, hf, hg, a8, dK int32
	var dL, hh, ah, dM, hi, dN, dO, bL, bM, hj, hk, hl, hm, hn, dP, a9 int32
	var ho, hp, ai, dQ, hq, ba, dR, dS, dT, dU, dV, dW, dX, dY, bN, av int32
	var bO, bP, bQ, dZ, d0, d1, hr, aw, bR, hs, ht, hu, hv, d2, hw, hx int32
	var hy, d3, hz, hA, hB, hC, hD, hE, d4, ax, hF, hG, d5, hH, hI, d6 int32
	var bS, hJ, aj, bb, bT, F, d7, d8, hK, d9, T, hL, hM, ea, hN, hO int32
	var eb, ec, ed, bc, ee, hP, hQ, ef, t, eg, eh, hR, bU, ei, ej, U int32
	var hS, hT, ek, hU, hV, el, em, en, bd, eo, hW, hX, ep, V, hY, hZ int32
	var eq, h0, h1, er, es, et, be, eu, h2, h3, ev, h4, h5, ew, h6, ay int32
	var bf, bg, bh, bi, bV, ex, u, aV, aW, aX, aY, W int32
	var h7, ey, ez, eA, eB, eC, h8, eD, eE, eF, eG, eH, h9, ia, ib, ic int64
	var id, ie, ig, ih, eI, eJ, eK, eL, eM, eN, ii, ij, ik, il, im, eO int64
	var eP, eQ, eR, eS, in, io, ip, iq, ir, is, it, iu, iv, eT, eU, eV int64
	var eW, eX, iw, ix, iy, iz, iA, iB, iC, iD, iE, eY, eZ, e0, e1, e2 int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, iY, iZ, fd int64
	var fe, ff, fg, fh, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var fi, fj, fk int64
	_, _, _, _ = fn, fu, fG, ho
	fl = m.G0
	b = fl - 672
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fm != 1 {
		goto ai
	}
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	bX = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h7
	fn = 0
	ey = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eB
	eC = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ey
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(bY)
	Fn9637(m, b+104)
	a = m.M
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	b0 = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = h8
	fo = 0
	eD = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eD
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = b0
	b1 = 1
	u = b
	aV = fo
	aW = b1
	aX = l
	aY = b1
h:
	fi = *(*int64)(unsafe.Add(a, uint32(u)+96))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(u)+88))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(u)+80))
	*(*int64)(unsafe.Add(a, uint32(u))) = fk
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fi
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fj
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	W = u
b:
	m.G0 = W + 672
	return
A:
	if 1073741823 < bV {
		u = b
		aV = bf
		aW = bg
		aX = bh
		aY = bi
		goto h
	}
	ex = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		u = b
		aV = bf
		aW = bg
		aX = bh
		aY = bi
		goto h
	}
	Fn2144(m, c)
	a = m.M
	u = b
	aV = bf
	aW = bg
	aX = bh
	aY = bi
	goto h
an:
	h6 = m.G0
	ay = h6 - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(ay))) = 19579831
	Fn11408(m, b+352)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ay)
	Fn8594(m, 16963262, ay+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ew
	W = b
	goto b
aq:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	ew = h5
	goto B
ar:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i3
	V = b + 480
	hY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if hY == 0 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	Fn12725(m, hZ)
	a = m.M
as:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+84)))
	if uint32(eq) < 2 {
		goto l
	}
	switch eq + -2 {
	default:
	case 1:
		goto at
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	t = Fn12723(m, 72)
	a = m.M
	if t == 0 {
		goto ao
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
av:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	eh = -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = iZ
	fd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fd
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = eh
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	hR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hR != 2 {
		goto aw
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ei = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ei {
		W = b
		goto b
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ej
	if ej != 0 {
		W = b
		goto b
	}
	Fn2144(m, bU)
	a = m.M
	W = b
	goto b
ax:
	bS = b + 480
	hJ = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if aj != 0 {
		goto ay
	}
	bT = 1
C:
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bS))) = aj
	F = Fn12723(m, 72)
	a = m.M
	if F == 0 {
		goto ap
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	d8 = -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d8
	iY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = iY
	hK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = hK
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = d8
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	T = b + 144
	hL = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if hL == d9 {
		goto aA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)+20))
	Fn12725(m, hM)
	a = m.M
aA:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(T)+84)))
	if uint32(ea) < 2 {
		goto m
	}
	switch ea + -2 {
	default:
	case 1:
		goto aB
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if hv == -1 {
		goto aC
	}
	d2 = l1 + 84
aD:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if hy == -1 {
		goto aE
	}
	d3 = l1 + 96
aF:
	Fn10472(m, b+584, b+144, hu, d2, hw, hx, d3)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if hz != -1 {
		goto au
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((hA+-1)&255) {
		goto aG
	}
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(hB)
aG:
	base.MemoryCopy(m, b+480, b+144, int32(104))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if hC == 2 {
		goto aq
	}
	hD = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if hD == 3 {
		d5 = 20514768
		goto aH
	}
	hE = m.G0
	d4 = 16
	ax = hE - d4
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 0
	Fn8573(m, b+344, 20514728, 4600, 19579831, 12, ax+4)
	a = m.M
	m.G0 = ax + d4
	hF = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if hF != 0 {
		goto an
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+348))
	d5 = hG
aH:
	hH = *(*int32)(unsafe.Add(a, uint32(d5)))
	Fn8599(m, b+344, 20217688, hH)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if hI != 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	base.MemoryCopy(m, d6+8, b+480, int32(104))
	ew = d6
	goto B
n:
	ht = Fn8985(m, l1+8, av, aw)
	a = m.M
	if ht == 0 {
		goto ax
	}
	goto D
aI:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto F
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto F
	}
	Fn2144(m, c)
	a = m.M
F:
	if bQ == -1 {
		u = b
		aV = bN
		aW = av
		aX = bO
		aY = bP
		goto h
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if hr == -1 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(aw) < uint32(bR) {
		goto aJ
	}
	if aw != bR {
		goto G
	}
	goto n
H:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iX
	bN = dU
	av = dV
	bO = dW
	bP = dX
	bQ = -1
	dZ = dY
	goto E
I:
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = -1
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+32)) = dS
	dT = 1
	dU = dS
	dV = dT
	dW = ba
	dX = dT
	dY = dR
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4294967296
	a8 = b + 480
	dK = 27
	dL = 1
	hh = m.G0
	ah = hh - 16
	m.G0 = ah
	dM = *(*int32)(unsafe.Add(a, uint32(a8)))
	hi = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dN = 8
	dO = dM << 1
	if uint32(dK) < uint32(dO) {
		goto aK
	}
	bL = dK
aL:
	if uint32(bL) < uint32(dN) {
		goto aM
	}
	bM = bL
aN:
	Fn8635(m, ah+4, dM, hi, bM, dL, dL)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if hj != 1 {
		goto aO
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	Fn8633(m, hk, hl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if 128 <= uint32(ab) {
		goto aP
	}
	bo = 1
K:
	cg = bo + i
	if uint32(ab&2097119+-65) < 26 {
		goto o
	}
	if uint32(ab+-48) < 10 {
		goto o
	}
	switch ab + -43 {
	case 0, 2, 3:
		goto o
	default:
		goto c
	case 15:
		o = a0
		ao = cg
		goto L
	}
al:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aT:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -4294967297
	Fn9641(m, b+480, c)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+488))
	e = *(*int32)(unsafe.Add(a, uint32(b)+484))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if b4 != -1 {
		h9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
		ia = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = ib
		fq = *(*int32)(unsafe.Add(a, uint32(b)+492))
		fr = *(*int32)(unsafe.Add(a, uint32(c)))
		bf = b4
		bg = fq
		bh = f
		bi = e
		bV = fr
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fs != 1 {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(b5) {
		goto M
	}
	X = Fn12723(m, 72)
	a = m.M
	if X == 0 {
		goto aS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		b7 = bj
		goto aU
	}
	b6 = bj + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	b7 = b6
aU:
	b8 = -1
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = b8
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = b5
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	b9 = 1
	bf = 0
	bg = b9
	bh = X
	bi = b9
	bV = b7
	goto A
M:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	if b3 == 2 {
		goto aV
	}
	bk = b3
aW:
	*(*uint8)(unsafe.Add(a, uint32(b)+251)) = uint8(bk)
	if f != 0 {
		goto aX
	}
	aZ = Fn12723(m, 14)
	a = m.M
	if aZ == 0 {
		goto aR
	}
	fu = 0
	ic = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+6)) = ic
	id = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = id
	Y = Fn12723(m, 72)
	a = m.M
	if Y == 0 {
		goto aQ
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = -1
	ba = Y
	dR = 0
	goto I
aV:
	bk = fp
	goto aW
aX:
	az = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -1 < az {
		goto aZ
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cb = fv & 63
	bl = az & 31
	if 4294967264 <= uint32(az) {
		goto a0
	}
	ak = e + 2
	Z = bl<<6 | cb
p:
	n = e + f
	if 13 < uint32(Z) {
		goto a1
	}
	if int32(1)<<(uint(Z)%32)&9728 != 0 {
		goto a2
	}
a1:
	if 32 < uint32(Z) {
		a0 = ak
		ab = Z
		i = 0
		goto J
	}
a2:
	if ak == n {
		goto c
	}
	z = ak
	bm = 1
a3:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if aA <= -1 {
		goto a4
	}
	al = z + 1
	aa = aA & 255
q:
	if 13 < uint32(aa) {
		goto a5
	}
	if int32(1)<<(uint(aa)%32)&9728 != 0 {
		goto a6
	}
a5:
	if 32 < uint32(aa) {
		a0 = al
		ab = aa
		i = bm
		goto J
	}
a6:
	if al != n {
		z = al
		bm = bm + 1
		goto a3
	}
	goto c
aZ:
	ak = e + 1
	Z = az & 255
	goto p
a0:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cc = cb<<6 | fw&63
	if !(4294967280 <= uint32(az)) {
		ak = e + 3
		Z = cc | bl<<12
		goto p
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ak = e + 4
	Z = cc<<6 | fx&63 | bl<<18&1835008
	goto p
a4:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	cd = fy & 63
	bn = aA & 31
	if !(4294967263 < uint32(aA)) {
		al = z + 2
		aa = bn<<6 | cd
		goto q
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	ce = cd<<6 | fz&63
	if !(4294967280 <= uint32(aA)) {
		al = z + 3
		aa = ce | bn<<12
		goto q
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	al = z + 4
	aa = ce<<6 | fA&63 | bn<<18&1835008
	goto q
aP:
	if !(2048 <= uint32(ab)) {
		bo = 2
		goto K
	}
	if uint32(ab) < 65536 {
		goto a7
	}
	cf = 4
a8:
	bo = cf
	goto K
a7:
	cf = 3
	goto a8
L:
	v = ao + -1
	if uint32(v) <= uint32(i) {
		goto c
	}
	if uint32(f) < uint32(v) {
		goto r
	}
	if i == f {
		goto N
	}
	if i == 0 {
		goto a9
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(e+i))))
	if fE <= -65 {
		goto r
	}
a9:
	if v == f {
		goto N
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(e+v))))
	if fF <= -65 {
		goto r
	}
N:
	B = v - i
	if B <= -1 {
		goto ba
	}
	fG = base.B2i32(v == i)
	if v == i {
		g = 1
		goto O
	}
	fH = m.G0
	aD = fH - 16
	m.G0 = aD
	if 1 <= uint32(B) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 0
	fI = Fn12730(m, aD+12, 4, B)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if fI != 0 {
		goto bc
	}
	cn = fJ
bd:
	ap = cn
be:
	m.G0 = aD + 16
	if ap == 0 {
		goto bf
	}
	co = e + i
	if ao+-2 == i {
		br = 0
		goto bg
	}
	a2 = 0
bh:
	cp = ap + a2
	cq = co + a2
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if uint32((cr+-65)&255) < 26 {
		goto bi
	}
	cs = 0
bj:
	fL = cs | cr
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(fL)
	ct = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(cq+ct))))
	if uint32((cu+-65)&255) < 26 {
		goto bk
	}
	cv = 0
bl:
	fM = cv | cu
	*(*uint8)(unsafe.Add(a, uint32(cp+ct))) = uint8(fM)
	bq = a2 + 2
	if B&2147483646 != bq {
		a2 = bq
		goto bh
	}
	if B&1 == 0 {
		g = ap
		goto O
	}
	br = bq
bg:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(co+br))))
	if uint32((cw+-65)&255) < 26 {
		goto bm
	}
	cx = 0
bn:
	fN = cx | cw
	*(*uint8)(unsafe.Add(a, uint32(ap+br))) = uint8(fN)
	g = ap
O:
	if o != n {
		goto bo
	}
	as = o
	w = -1
	d = ao
i:
	if d == 0 {
		goto P
	}
	if uint32(d) < uint32(f) {
		goto bp
	}
	if d != f {
		goto Q
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	aG = Fn12723(m, 24)
	a = m.M
	if aG != 0 {
		goto bq
	}
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if a0 == n {
		goto c
	}
	A = a0
	ch = cg
br:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -1 < aB {
		goto bs
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	ci = fB & 63
	bp = aB & 31
	if 4294967263 < uint32(aB) {
		goto bt
	}
	aC = A + 2
	G = bp<<6 | ci
R:
	if 128 <= uint32(G) {
		goto bu
	}
	am = aC
	an = G
	a1 = 1
s:
	cm = a1 + ch
	if uint32(an&2097119+-65) < 26 {
		goto t
	}
	if uint32(an+-48) < 10 {
		goto t
	}
	switch an + -43 {
	case 0, 2, 3:
		goto t
	default:
		goto c
	case 15:
		o = am
		ao = cm
		goto L
	}
bt:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ck = ci<<6 | fC&63
	if 4294967280 <= uint32(aB) {
		goto bv
	}
	aC = A + 3
	G = ck | bp<<12
	goto R
bs:
	cj = 1
	am = A + cj
	an = aB & 255
	a1 = cj
	goto s
bv:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	aC = A + 4
	G = ck<<6 | fD&63 | bp<<18&1835008
	goto R
bu:
	if !(2048 <= uint32(G)) {
		am = aC
		an = G
		a1 = 2
		goto s
	}
	if uint32(G) < 65536 {
		goto bw
	}
	cl = 4
bx:
	am = aC
	an = G
	a1 = cl
	goto s
bw:
	cl = 3
	goto bx
t:
	if am != n {
		A = am
		ch = cm
		goto br
	}
	goto c
bf:
	Fn8571(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11158(m, e, f, i, v, 19578240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	fK = Fn12722(m, B)
	a = m.M
	ap = fK
	goto be
bc:
	cn = 0
	goto bd
bi:
	cs = 32
	goto bj
bk:
	cv = 32
	goto bl
bm:
	cx = 32
	goto bn
bo:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -1 < aE {
		goto by
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	cy = fO & 63
	bs = aE & 31
	if 4294967264 <= uint32(aE) {
		goto bz
	}
	ac = o + 2
	aq = bs<<6 | cy
u:
	if aq == 92 {
		goto bA
	}
	if aq != 47 {
		as = ac
		w = aq
		d = ao
		goto i
	}
bA:
	cA = ao + 1
	if ac != n {
		goto bB
	}
	as = ac
	w = -1
	d = cA
	goto i
by:
	ac = o + 1
	aq = aE & 255
	goto u
bz:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	cz = cy<<6 | fP&63
	if !(4294967280 <= uint32(aE)) {
		ac = o + 3
		aq = cz | bs<<12
		goto u
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	ac = o + 4
	aq = cz<<6 | fQ&63 | bs<<18&1835008
	goto u
bB:
	C = ac
	bt = cA
bC:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if aF <= -1 {
		goto bD
	}
	ad = C + 1
	ar = aF & 255
v:
	if ar == 47 {
		goto bE
	}
	if ar != 92 {
		as = ad
		w = ar
		d = bt
		goto i
	}
bE:
	cD = bt + 1
	if ad != n {
		C = ad
		bt = cD
		goto bC
	}
	as = ad
	w = -1
	d = cD
	goto i
bD:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	cB = fR & 63
	bu = aF & 31
	if !(4294967263 < uint32(aF)) {
		ad = C + 2
		ar = bu<<6 | cB
		goto v
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	cC = cB<<6 | fS&63
	if !(4294967280 <= uint32(aF)) {
		ad = C + 3
		ar = cC | bu<<12
		goto v
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	ad = C + 4
	ar = cC<<6 | fT&63 | bu<<18&1835008
	goto v
Q:
	Fn11158(m, e, f, 0, d, 19578256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if -65 < fU {
		goto P
	}
	goto Q
bq:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 3
	if w == -1 {
		j = d
		I = cE
		goto d
	}
	if 128 <= uint32(w) {
		goto bF
	}
	bv = 1
S:
	bw = bv + d
	aH = 0
	switch w + -35 {
	case 0, 12, 28:
		j = d
		I = aH
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aI = d
		aJ = aH
		goto j
	case 9:
		goto bG
	default:
	}
	if w != 92 {
		aI = d
		aJ = aH
		goto j
	}
	switch B + -2 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto bJ
	case 3:
		goto bK
	default:
		cH = 0
	}
bL:
	at = cH
e:
	if at == 0 {
		aI = d
		aJ = aH
		goto j
	}
	j = d
	I = aH
d:
	if j == 0 {
		goto T
	}
	if uint32(j) < uint32(f) {
		goto bM
	}
	if f != j {
		goto U
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f - j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e + j
	eN = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eN | base.I64_extend_i32_u(b+344)
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eN | base.I64_extend_i32_u(b+252)
	Fn8591(m, b+144, 16777217, b+480)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	O = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10915(m, b+584, O, c6, c, bk&1)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if bD != 2 {
		goto bN
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
bO:
	if c5 == 0 {
		a7 = O
		goto V
	}
	Fn12726(m, O)
	a = m.M
	a7 = O
V:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if g6 != 0 {
		g7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
		Fn12726(m, g7)
		a = m.M
	}
	if v == i {
		bK = a7
		goto W
	}
	dI = a7
bP:
	Fn12726(m, g)
	a = m.M
	bK = dI
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dJ != 2 {
		goto bQ
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dU = hb
	dV = g8
	dW = g9
	dX = ha
	dY = bK
	goto H
a:
	Fn11158(m, e, f, N, L, 19578272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cU = 4
	cV = b + 480 | cU
	cW = 0
	gu = m.G0
	cX = 16
	J = gu - cX
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cW
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 4294967296
	cY = 10
	cZ = 1
	Fn8631(m, J+cU, cW, cY, cZ, cZ)
	a = m.M
	ie = *(*int64)(unsafe.Add(a, uint32(J)+4))
	*(*int64)(unsafe.Add(a, uint32(cV))) = ie
	gv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c1 = gv + c0
	ig = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(c1))) = ig
	gw = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(c1)+8)) = uint16(gw)
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = c0 + cY
	m.G0 = J + cX
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = -2147483551
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = c2
	bC = b + 152
	aR = b + 480
	gx = m.G0
	K = gx - 48
	m.G0 = K
	p = Fn12722(m, 72)
	a = m.M
	if p == c2 {
		goto bR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	c4 = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	ih = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ih
	eI = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(aR)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aR)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = eM
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = eM
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = eL
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = eK
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = eJ
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = c4
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(bC))) = 4294967296
	m.G0 = K + 48
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	a7 = n
	goto V
bF:
	if !(2048 <= uint32(w)) {
		bv = 2
		goto S
	}
	if uint32(w) < 65536 {
		goto bT
	}
	cF = 4
bU:
	bv = cF
	goto S
bT:
	cF = 3
	goto bU
j:
	if as == n {
		j = aI
		I = aJ
		goto d
	}
	D = as
	h = aI
	cJ = bw
	E = aJ
	aK = aG
bV:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -1 < aL {
		goto bW
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	cK = f6 & 63
	bx = aL & 31
	if 4294967263 < uint32(aL) {
		goto bX
	}
	aM = D + 2
	H = bx<<6 | cK
Y:
	if 128 <= uint32(H) {
		goto bY
	}
	aN = aM
	aO = H
	a3 = 1
w:
	by = a3 + cJ
	switch aO + -35 {
	case 0, 12, 28:
		j = h
		I = E
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		aP = h
		aQ = E
		a5 = aK
		goto k
	case 9:
		goto bZ
	default:
	}
	if aO != 92 {
		aP = h
		aQ = E
		a5 = aK
		goto k
	}
	switch B + -2 {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	case 3:
		goto b3
	default:
		cP = 0
	}
b4:
	au = cP
f:
	if au == 0 {
		aP = h
		aQ = E
		a5 = aK
		goto k
	}
	j = h
	I = E
	goto d
bG:
	x = bw + -1
	if x == d {
		goto X
	}
	if uint32(x) < uint32(d) {
		L = x
		N = d
		goto a
	}
	if uint32(f) < uint32(x) {
		L = x
		N = d
		goto a
	}
	if d == f {
		goto Z
	}
	if d == 0 {
		goto b5
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if f4 < -64 {
		L = x
		N = d
		goto a
	}
b5:
	if x == f {
		goto Z
	}
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(e+x))))
	if f5 < -64 {
		L = x
		N = d
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = x - d
	*(*int32)(unsafe.Add(a, uint32(aG))) = e + d
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cI
	aI = bw
	aJ = cI
	goto j
b6:
	f3 = *(*int32)(unsafe.Add(a, uint32(g)))
	cH = base.B2i32(f3 == 1701603686)
	goto bL
bI:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	cG = g + 2
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if (fZ^29559|(f0^115))&65535 != 0 {
		goto b7
	}
	at = 1
	goto e
bH:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	at = base.B2i32(fY == 29559)
	goto e
bK:
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	at = base.B2i32(fW^1886680168|(fX^115) == 0)
	goto e
bJ:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if fV != 1886680168 {
		goto b6
	}
	at = 1
	goto e
b7:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	at = base.B2i32((f1^29798|(f2^112))&65535 == 0)
	goto e
b8:
	j = aP
	I = aQ
	goto d
bX:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	cM = cK<<6 | f7&63
	if 4294967280 <= uint32(aL) {
		goto b9
	}
	aM = D + 3
	H = cM | bx<<12
	goto Y
bW:
	cL = 1
	aN = D + cL
	aO = aL & 255
	a3 = cL
	goto w
b9:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	aM = D + 4
	H = cM<<6 | f8&63 | bx<<18&1835008
	goto Y
bY:
	if !(2048 <= uint32(H)) {
		aN = aM
		aO = H
		a3 = 2
		goto w
	}
	if uint32(H) < 65536 {
		goto ca
	}
	cN = 4
cb:
	aN = aM
	aO = H
	a3 = cN
	goto w
ca:
	cN = 3
	goto cb
k:
	if aN != n {
		D = aN
		h = aP
		cJ = by
		E = aQ
		aK = a5
		goto bV
	}
	goto b8
bZ:
	y = by + -1
	if y == h {
		goto X
	}
	if uint32(y) < uint32(h) {
		L = y
		N = h
		goto a
	}
	if uint32(f) < uint32(y) {
		L = y
		N = h
		goto a
	}
	if h == f {
		goto aa
	}
	if h == 0 {
		goto cc
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(e+h))))
	if gi <= -65 {
		L = y
		N = h
		goto a
	}
cc:
	if y == f {
		goto aa
	}
	gj = int32(*(*int8)(unsafe.Add(a, uint32(e+y))))
	if gj <= -65 {
		L = y
		N = h
		goto a
	}
aa:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if E != gk {
		bB = aK
		goto ab
	}
	a4 = b + 260
	gl = m.G0
	ae = gl - 16
	m.G0 = ae
	bz = 4
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	gm = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cR = cQ << 1
	if uint32(bz) < uint32(cR) {
		goto cd
	}
	bA = bz
ce:
	Fn11339(m, ae+bz, cQ, gm, bA, 4, 8)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if gn != 1 {
		goto cf
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn8633(m, gp, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	gh = *(*int32)(unsafe.Add(a, uint32(g)))
	cP = base.B2i32(gh == 1701603686)
	goto b4
b1:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	cO = g + 2
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if (gd^29559|(ge^115))&65535 != 0 {
		goto ch
	}
	au = 1
	goto f
b0:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	au = base.B2i32(gc == 29559)
	goto f
b3:
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	au = base.B2i32(ga^1886680168|(gb^115) == 0)
	goto f
b2:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if f9 != 1886680168 {
		goto cg
	}
	au = 1
	goto f
ch:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	au = base.B2i32((gf^29798|(gg^112))&65535 == 0)
	goto f
ab:
	cS = bB + E<<3
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = y - h
	*(*int32)(unsafe.Add(a, uint32(cS))) = e + h
	cT = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cT
	aP = by
	aQ = cT
	a5 = bB
	goto k
ci:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bB = gs
	goto ab
cd:
	bA = cR
	goto ce
cf:
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bA
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = gr
	m.G0 = ae + 16
	goto ci
U:
	Fn11158(m, e, f, j, f, 19578288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	gt = int32(*(*int8)(unsafe.Add(a, uint32(e+j))))
	if -65 < gt {
		goto T
	}
	goto U
bR:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c7
	eO = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+604))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c7
	in = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ip
	gy = Fn10464(m, b+272, O, c6, ft&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bD
	*(*uint8)(unsafe.Add(a, uint32(b)+432)) = uint8(gy)
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(c8)
	iq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = is
	if I == c8 {
		goto cj
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if gz != 0 {
		goto ck
	}
	c9 = 4
	da = b + 480 | c9
	db = 0
	gA = m.G0
	dc = 16
	P = gA - dc
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = db
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 4294967296
	dd = 10
	de = 1
	Fn8631(m, P+c9, db, dd, de, de)
	a = m.M
	it = *(*int64)(unsafe.Add(a, uint32(P)+4))
	*(*int64)(unsafe.Add(a, uint32(da))) = it
	gB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	df = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dg = gB + df
	iu = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(dg))) = iu
	gC = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(dg)+8)) = uint16(gC)
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = df + dd
	m.G0 = P + dc
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = -2147483551
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dh
	bE = b + 152
	aS = b + 480
	gD = m.G0
	Q = gD - 48
	m.G0 = Q
	q = Fn12722(m, 72)
	a = m.M
	if q == dh {
		goto cl
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	dj = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	iv = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = iv
	eT = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aS)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = eX
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = eX
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = eW
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = eV
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = eU
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dj
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(bE))) = 4294967296
	m.G0 = Q + 48
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
ac:
	aU = b + 344
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if g2 == 0 {
		goto cn
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	Fn12725(m, g3)
	a = m.M
cn:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+84)))
	if uint32(dH) < 2 {
		goto x
	}
	switch dH + -2 {
	default:
	case 1:
		goto co
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if c5 != 0 {
		Fn12726(m, O)
		a = m.M
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if g0 != 0 {
		g1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
		Fn12726(m, g1)
		a = m.M
	}
	if v == i {
		bK = O
		goto W
	}
	dI = O
	goto bP
y:
	switch af + -2 {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2:
		goto cr
	case 3:
		goto cs
	default:
		dl = 0
	}
ct:
	ag = dl
g:
	if ag != 0 {
		goto cu
	}
	dm = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dm
	if ag != 0 {
		goto cw
	}
	dn = 19578304
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l2
	do = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = do + I<<3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 251
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 440
	Fn10916(m, b+480, b+144)
	a = m.M
	iw = *(*int64)(unsafe.Add(a, uint32(b)+484))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iw
	gO = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gO
	dp = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dp == -1 {
		goto cy
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = iA
	gP = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	goto ac
cj:
	base.MemoryCopy(m, b+144, b+344, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = -1
	goto ad
ck:
	r = *(*int32)(unsafe.Add(a, uint32(b)+364))
	af = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if af == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(af) < uint32(bF) {
		goto cz
	}
	if af != bF {
		goto ae
	}
	goto y
cl:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn11158(m, r, bF, 0, af, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(r+af))))
	if -65 < gE {
		goto y
	}
	goto ae
cA:
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	dl = base.B2i32(gN == 1701603686)
	goto ct
cq:
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	dk = r + 2
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if (gJ^29559|(gK^115))&65535 != 0 {
		goto cB
	}
	ag = 1
	goto g
cp:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	ag = base.B2i32(gI == 29559)
	goto g
cs:
	gG = *(*int32)(unsafe.Add(a, uint32(r)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	ag = base.B2i32(gG^1886680168|(gH^115) == 0)
	goto g
cr:
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if gF != 1886680168 {
		goto cA
	}
	ag = 1
	goto g
cB:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	ag = base.B2i32((gL^29798|(gM^112))&65535 == 0)
	goto g
cu:
	dm = af
	goto cv
cw:
	dn = r
	goto cx
cy:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iB
	dq = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dq
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+452))
	bG = dq * 72
	bH = gQ
cC:
	if bG == 0 {
		goto cD
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bH+52))))
	if gR != 0 {
		bG = bG + -72
		bH = bH + 72
		goto cC
	}
	dr = 4
	ds = b + 480 | dr
	dt = 0
	gS = m.G0
	du = 16
	R = gS - du
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dt
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 4294967296
	dv = 10
	dw = 1
	Fn8631(m, R+dr, dt, dv, dw, dw)
	a = m.M
	iC = *(*int64)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(ds))) = iC
	gT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dy = gT + dx
	iD = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(dy))) = iD
	gU = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(dy)+8)) = uint16(gU)
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dx + dv
	m.G0 = R + du
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = -2147483551
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dz
	bI = b + 152
	aT = b + 480
	gV = m.G0
	S = gV - 48
	m.G0 = S
	s = Fn12722(m, 72)
	a = m.M
	if s == dz {
		goto cE
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	dB = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	iE = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = iE
	eY = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aT)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = e2
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = e2
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = e1
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = e0
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = eZ
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = dB
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(bI))) = 4294967296
	m.G0 = S + 48
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	bJ = b + 448
	dC = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if dD == 0 {
		goto cG
	}
	dE = dD
	a6 = dC + 20
cH:
	gW = *(*int32)(unsafe.Add(a, uint32(a6+-4)))
	if gW == 0 {
		goto cI
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a6)))
	Fn12725(m, gX)
	a = m.M
cI:
	dF = dE + -1
	if dF != 0 {
		dE = dF
		a6 = a6 + 72
		goto cH
	}
cG:
	gY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gY == 0 {
		goto cJ
	}
	Fn12725(m, dC)
	a = m.M
cJ:
	goto ac
cD:
	dG = b + 480
	base.MemoryCopy(m, dG, b+344, int32(92))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gZ
	iF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = iF
	base.MemoryCopy(m, b+144, dG, int32(104))
	goto ad
cE:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	goto bO
x:
	goto cK
co:
	g4 = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if g4 == 0 {
		goto x
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	Fn12725(m, g5)
	a = m.M
	goto x
bQ:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iP
	hc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	he = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bN = hf
	av = hc
	bO = hd
	bP = he
	bQ = dJ
	dZ = hg
	goto E
cL:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+488))
	a9 = hn + dP
	ho = 0
	iQ = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(a9))) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = iS
	hp = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(a9)+23)) = hp
	iT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dP + 27
	ai = Fn12723(m, 72)
	a = m.M
	if ai == 0 {
		goto aI
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	iU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(ai)+20)) = iU
	hq = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = hq
	ba = ai
	dR = n
	goto I
aK:
	bL = dO
	goto aL
aM:
	bM = dN
	goto aN
aO:
	hm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = hm
	m.G0 = ah + 16
	goto cL
G:
	Fn11158(m, av, bR, 0, aw, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	hs = int32(*(*int8)(unsafe.Add(a, uint32(av+aw))))
	if -65 < hs {
		goto n
	}
	goto G
aC:
	d2 = 0
	goto aD
aE:
	d3 = 0
	goto aF
cN:
	Fn8633(m, 1, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bb = Fn12722(m, aj)
	a = m.M
	if bb == 0 {
		goto cN
	}
	if aj == 0 {
		bT = bb
		goto C
	}
	base.MemoryCopy(m, bb, hJ, aj)
	bT = bb
	goto C
cO:
	W = b
	goto b
m:
	eb = *(*int32)(unsafe.Add(a, uint32(T)+92))
	if eb == -1 {
		goto af
	}
	ec = *(*int32)(unsafe.Add(a, uint32(T)+96))
	ed = *(*int32)(unsafe.Add(a, uint32(T)+100))
	if ed == 0 {
		goto cP
	}
	bc = ec + 20
	ee = ed
cQ:
	hP = *(*int32)(unsafe.Add(a, uint32(bc+-4)))
	if hP == 0 {
		goto cR
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	Fn12725(m, hQ)
	a = m.M
cR:
	ef = ee + -1
	if ef != 0 {
		bc = bc + 72
		ee = ef
		goto cQ
	}
cP:
	if eb == 0 {
		goto af
	}
	Fn12725(m, ec)
	a = m.M
af:
	goto cO
aB:
	hN = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if hN == 0 {
		goto m
	}
	hO = *(*int32)(unsafe.Add(a, uint32(T)+76))
	Fn12725(m, hO)
	a = m.M
	goto m
aw:
	U = b + 144
	hS = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if hS == 0 {
		goto cS
	}
	hT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	Fn12725(m, hT)
	a = m.M
cS:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(U)+84)))
	if uint32(ek) < 2 {
		goto z
	}
	switch ek + -2 {
	default:
	case 1:
		goto cT
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	W = b
	goto b
z:
	el = *(*int32)(unsafe.Add(a, uint32(U)+92))
	if el == -1 {
		goto ag
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)+96))
	en = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if en == 0 {
		goto cV
	}
	bd = em + 20
	eo = en
cW:
	hW = *(*int32)(unsafe.Add(a, uint32(bd+-4)))
	if hW == 0 {
		goto cX
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bd)))
	Fn12725(m, hX)
	a = m.M
cX:
	ep = eo + -1
	if ep != 0 {
		bd = bd + 72
		eo = ep
		goto cW
	}
cV:
	if el == 0 {
		goto ag
	}
	Fn12725(m, em)
	a = m.M
ag:
	goto cU
cT:
	hU = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if hU == 0 {
		goto z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(U)+76))
	Fn12725(m, hV)
	a = m.M
	goto z
cY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jb
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h4
	W = b
	goto b
l:
	er = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if er == -1 {
		goto ah
	}
	es = *(*int32)(unsafe.Add(a, uint32(V)+96))
	et = *(*int32)(unsafe.Add(a, uint32(V)+100))
	if et == 0 {
		goto cZ
	}
	be = es + 20
	eu = et
c0:
	h2 = *(*int32)(unsafe.Add(a, uint32(be+-4)))
	if h2 == 0 {
		goto c1
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(be)))
	Fn12725(m, h3)
	a = m.M
c1:
	ev = eu + -1
	if ev != 0 {
		be = be + 72
		eu = ev
		goto c0
	}
cZ:
	if er == 0 {
		goto ah
	}
	Fn12725(m, es)
	a = m.M
ah:
	goto cY
at:
	h0 = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if h0 == 0 {
		goto l
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(V)+76))
	Fn12725(m, h1)
	a = m.M
	goto l
}
