//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p10"
	"math"
	"unsafe"
)

func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 16937540
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 629
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	g6 = Fn4459(m, g4, g5, 16855515, aZ)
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
	Fn4467(m, g8, 16984571)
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
	if a1 == 19573120 {
		O = 0
		goto j
	}
	if ce&268435456 != 0 {
		O = 0
		goto j
	}
	dh = 19573120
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
	Fn2323(m, u)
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
	Fn2323(m, B)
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
	kM = Fn776(m, c, aY-c7)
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
	db = Fn670(m, 0, l1)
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
	da = Fn2579(m, 272)
	a = m.M
	if da != 0 {
		v = da
		goto a2
	}
	hc = Fn4493(m)
	a = m.M
	goto T
a4:
	dc = Fn770(m, 0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+256))) = dc
	if dc != 0 {
		goto y
	}
	goto a5
a6:
	Fn2582(m, v)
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
	Fn2323(m, h)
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
	Fn2323(m, b9)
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
	Fn2323(m, j)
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
	kH = Fn4454(m, kG, 17013961, bp)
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
	ku = Fn673(m, b4, bj)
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
	Fn2323(m, b5)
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
	kl = Fn4454(m, kk, 17013815, b+304)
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
	Fn2323(m, an)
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
	hw = Fn4454(m, hv, 16952837, b+16)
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
	ke = Fn4454(m, kd, 16915316, b+176)
	a = m.M
	j = d
	f = b
	g = c
	k = i
	h = e
	goto a
bN:
	kb = Fn785(m, l, t, e, b+603)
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
	fR = Fn784(m, l, t, e, p, -1, n, 0, c, D)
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
	if fC != 19610276 {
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
	jR = Fn1827(m, l, fE, fE, c, aT+12)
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
	as = Fn2334(m, l)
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
	ja = Fn4454(m, i9, 16915598, b+112)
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
	Fn4503(m, 16937735, 107)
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
	ir = Fn4454(m, iq, 16915252, b+400)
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
	im = Fn4454(m, il, 16914854, b+32)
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
	ij = Fn4454(m, ii, 16914904, b+592)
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
	Fn4467(m, hz, 16883995)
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
	Fn2323(m, w)
	a = m.M
H:
	dP = Fn506(m, O, aa)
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
		aa = hA*24 + 19690980
		goto r
	}
ct:
	if x == 0 {
		aa = 19690960
		goto r
	}
	if !(uint32(x) < 2147483631) {
		hB = 0
		hC = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, hC, 16905618)
		a = m.M
		aa = hB
		goto r
	}
	ao = Fn2589(m, x+17)
	a = m.M
	if ao == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = 19575216
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < dL {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dL + 1
cv:
	Fn2386(m, ao)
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
	dM = Fn4493(m)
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
	hF = Fn4454(m, hE, 16914964, b+416)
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
	hH = Fn4454(m, hG, 17013815, b+576)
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
	Fn4503(m, 16937735, 107)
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
	hR = Fn4454(m, hQ, 16950256, b+464)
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
	Fn4467(m, hM, 16906327)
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
	Fn4503(m, 16937622, 714)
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
	h6 = Fn4470(m, eb, h3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 17038680
	h7 = *(*int32)(unsafe.Add(a, _consts[9]))
	h8 = Fn4454(m, h7, 16832386, b+512)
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
		hS = Fn4454(m, dX, 16950212, b+432)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = dW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = y
	hT = Fn4454(m, dX, 16950172, b+448)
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
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 17038680
	ib = *(*int32)(unsafe.Add(a, _consts[9]))
	ic = Fn4454(m, ib, 16832386, b+560)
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
		Fn4467(m, hW, 16928100)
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
	Fn4467(m, h0, 16800745)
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
		*(*int32)(unsafe.Add(a, uint32(b)+484)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+480)) = bH
		h9 = Fn4454(m, ed, 16832345, b+480)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = ec
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 17038680
	ia = Fn4454(m, ed, 16832308, b+496)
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
		*(*int32)(unsafe.Add(a, uint32(b)+532)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+528)) = bH
		id = Fn4454(m, ef, 16832345, b+528)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = ee
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 17038680
	ie = Fn4454(m, ef, 16832308, b+544)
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
	i1 = Fn4454(m, i0, 16915218, b+384)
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
	it = Fn4454(m, is, 16914964, b+48)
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
	iv = Fn4454(m, iu, 17013815, b+368)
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
	Fn4503(m, 16937735, 107)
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
	iF = Fn4454(m, iE, 16950256, b+96)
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
	Fn4467(m, iA, 16906327)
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
	iJ = Fn1789(m, af, bO+12)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if iK == 0 {
		bP = iJ
		goto de
	}
	iL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, iL, 16788227)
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
	iR = Fn4470(m, eI, iO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 17038680
	iS = *(*int32)(unsafe.Add(a, _consts[9]))
	iT = Fn4454(m, iS, 16832217, b+352)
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
		iG = Fn4454(m, eC, 16950212, b+64)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = eB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	iH = Fn4454(m, eC, 16950172, b+80)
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
		*(*int32)(unsafe.Add(a, uint32(b)+324)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = cw
		iU = Fn4454(m, eK, 16832172, b+320)
		a = m.M
		j = d
		f = b
		g = c
		k = i
		h = eJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 17038680
	iV = Fn4454(m, eK, 16832131, b+336)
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
	Fn4467(m, i7, 16906327)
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
	aN = Fn3367(m, as, 16913536)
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
	Fn2323(m, as)
	a = m.M
aq:
	if aN == 0 {
		bf = cA
		goto p
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	cB = Fn3342(m, aN+16, jc, 0)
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
	Fn2323(m, aN)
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
	if bV == 19573120 {
		goto dm
	}
	e5 = 19573120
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
	z = Fn2867(m, l, 19699428)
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
	jj = Fn889(m, aO, z, cI, cI, cI)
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
	Fn2323(m, z)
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
	ju = Fn4454(m, jt, 16951077, b+240)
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
	Fn2323(m, S)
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
	jA = Fn524(m, l, aj+4, 284)
	a = m.M
	if jA < ft {
		aQ = ft
		goto at
	}
	cL = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	T = Fn774(m, jB, cL)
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
	jF = Fn2171(m, cN, aj+4, jE, 67)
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
	Fn2323(m, bX)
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
	Fn519(m, aj+4)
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
	jm = Fn4459(m, aO, fg, 16854222, R+16)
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
	Fn2323(m, aP)
	a = m.M
aw:
	cK = 0
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == cK {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = z
	jp = Fn4489(m, aO, fj, 16794399, R+48)
	a = m.M
	au = cK
	goto h
dI:
	*(*int32)(unsafe.Add(a, uint32(R))) = bg
	jn = Fn4459(m, aO, fg, 16854176, R)
	a = m.M
	au = cJ
	goto h
dJ:
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = bg
	jq = Fn4489(m, aO, fj, 16794356, R+32)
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
	jM = Fn4454(m, jL, 16954198, b+224)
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
	Fn2582(m, T)
	a = m.M
	goto au
dE:
	Fn519(m, aj+4)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(T+260)))
	jJ = Fn776(m, T, jI)
	a = m.M
	aQ = jJ
	goto at
dK:
	fw = *(*int32)(unsafe.Add(a, _consts[6]))
	if !(J < -1) {
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
		jN = Fn4454(m, fw, 16954096, b+192)
		a = m.M
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	jO = Fn4454(m, fw, 16953998, b+208)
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
	jV = Fn3225(m, l, p&8, q, n)
	a = m.M
	U = jV
	goto u
bQ:
	fF = 0
	jS = Fn1828(m, l, fD, p&8, fF, fF, c, aT+12)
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
	if cQ == 19579228 {
		av = b0
		goto i
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bZ+72)))
	if jY != 0 {
		av = b0
		goto i
	}
	jZ = Fn2866(m, cQ, 19579228)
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
	j0 = Fn509(m, l)
	a = m.M
	aU = j0
dN:
	if aU == 0 {
		goto dO
	}
	cR = Fn3225(m, aU, p&8, q, n)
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
	Fn2323(m, aU)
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
	fN = 16846025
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
	cS = 16847702
az:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	j7 = Fn4454(m, j6, 16951208, b+288)
	a = m.M
	goto v
ay:
	j1 = Fn577(m, l)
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
	j5 = Fn4470(m, fM, j2)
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
	fP = 16846025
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
	cT = 16847702
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = t
	j8 = Fn4454(m, fO, 16951162, b+256)
	a = m.M
	goto v
dS:
	fQ = 16846025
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
	cU = 16847702
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	j9 = Fn4454(m, fO, 16951120, b+272)
	a = m.M
	goto v
F:
	fS = 0
	ka = Fn784(m, l, t, e, p, q, n, b+604, fS, D)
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
		kg = Fn4454(m, kf, 16915623, b+128)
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
		kh = Fn4454(m, f0, 16915521, b+144)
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
	ki = Fn4454(m, f0, 16915030, b+160)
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
	Fn4467(m, kE, 16876974)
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
	Fn2323(m, b6)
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
	Fn4467(m, kr, 16883831)
	a = m.M
	ay = -1
	goto g
bn:
	kq = Fn4493(m)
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
	c1 = Fn670(m, 0, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3))) = c1
	if c1 != 0 {
		goto d8
	}
	ay = -1
	goto g
bu:
	kv = Fn816(m, b3, bj)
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
	c2 = Fn770(m, 0, bj)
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
	Fn2323(m, b7)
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
	Fn2582(m, g)
	a = m.M
	goto bb
a0:
	c7 = c6 + 16
	goto S
}
func Fn1502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, aa, c, q, ab, ac, C, j, k, ad, ae, D, d, E, F, G int32
	var H, r, I, af, J, ag, b, s, K, L, l, t, u, ah, ai, f int32
	var aj, N, ak, v, O, P, g, n, al, h, am, an, Q, ao, R, w int32
	var ap, aq, x, ar, o, S, T, as, y, at, au, i, av, aw, U, ax int32
	var V, z, ay, az, A, W, X, B, Y, Z, e int32
	p = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if k == C {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = ae + -1
	Fn2386(m, k)
	a = m.M
	d = k
m:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = d + -4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	J = E + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	b = d
n:
	if b == 0 {
		e = p
		goto a
	}
	s = ac & -2
	K = s + 48
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L < 1 {
		goto o
	}
	l = 40
	t = 0
	u = L
p:
	ah = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+l)))
	f = ai & -2
	if f == 0 {
		o = u
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s+76)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aj+t+16))))
	if N == 128 {
		goto q
	}
	if N&64 == 0 {
		goto d
	}
q:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ak != 19576648 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if v == 0 {
		o = u
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O < 1073741824 {
		g = O
		n = v
		goto e
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(s+72)))
	h = *(*int32)(unsafe.Add(a, uint32(al+l+-24)))
	if h == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+84)))
	if an&33554432 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao <= w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = w + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+w<<2))) = h
	x = 0
g:
	if x < 0 {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ar
c:
	S = t + 1
	if S < o {
		l = l + 4
		t = S
		u = o
		goto p
	}
o:
	T = q + 28
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if as == 0 {
		goto h
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
u:
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	au = Fn1938(m, at, c+12, c+8, c+4, 0)
	a = m.M
	if au == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if aw&33554432 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax <= z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
	ay = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ay+z<<2))) = i
	A = 0
j:
	if -1 < A {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	e = 0
a:
	m.G0 = c + 16
	return e
x:
	b = C
	goto n
l:
	D = Fn4588(m, 19608672)
	a = m.M
	if D == 0 {
		goto x
	}
	d = D
	goto m
h:
	e = b
	goto a
t:
	B = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		e = B
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		e = B
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = B
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = g + 1
	if 1073741822 < g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
	goto b
d:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto b
	}
	g = P
	n = f
	goto e
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto g
s:
	aq = Fn1700(m, b, h)
	a = m.M
	x = aq
	goto g
i:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto j
w:
	az = Fn1700(m, b, i)
	a = m.M
	A = az
	goto j
}
func Fn3226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var jk, b, jl, jm, ea, aD, jn, jo, jp, jq, jr, js, jt, ju, cg, eb int32
	var jv, ec, ed, jw, h, jx, jy, ee, jz, jA, ef, jB, jC, jD, eg, eh int32
	var ei, bi, jE, ej, jF, ch, jG, jH, ci, ek, cj, ck, bj, f, p, jI int32
	var bk, jJ, jK, jL, cl, bl, cm, el, cn, co, cp, cq, bm, jM, jN, jO int32
	var cr, em, en, eo, ep, jP, aE, bn, jQ, jR, eq, er, es, et, eu, ev int32
	var bo, ew, ex, cs, jS, ey, jT, ez, eA, jU, jV, eB, jW, eC, jX, ct int32
	var jY, jZ, j0, an, j1, j2, eD, j3, j4, ao, cu, j5, j6, j7, j8, cv int32
	var eE, j9, ka, kb, kc, D, eF, eG, E, cw, cx, cy, cz, kd, ke, kf int32
	var aF, eH, eI, eJ, eK, eL, ap, bp, kg, cA, kh, ki, eM, aG, bq, kj int32
	var eN, eO, eP, eQ, eR, aq, eS, eT, kk, eU, eV, eW, kl, eX, km, br int32
	var x, kn, cB, eY, eZ, ko, e0, kp, e1, kq, kr, ks, kt, e2, cC, e int32
	var ar, cD, e3, cE, cF, ku, bs, cG, cH, cI, cJ, kv, kw, kx, aH, e4 int32
	var cK, ky, e5, e6, e7, e8, cL, bt, bu, aI, kz, kA, aJ, e9, kB, kC int32
	var cM, fa, kD, kE, kF, kG, kH, kI, q, kJ, kK, kL, kM, kN, fb, fc int32
	var kO, kP, kQ, kR, kS, bv, kT, fd, fe, ff, fg, kU, cN, cO, fh, kV int32
	var bw, fi, fj, kW, fk, K, fl, kX, fm, kY, fn, fo, kZ, k0, fp, k1 int32
	var fq, k2, k3, k4, k5, fr, fs, k6, k7, k8, k9, la, ft, fu, lb, lc int32
	var fv, fw, fx, fy, ld, cP, bx, cQ, le, lf, lg, lh, by, cR, fz, cS int32
	var cT, li, as, bz, cU, cV, cW, lj, lk, ll, F, fA, lm, ln, lo, fB int32
	var fC, bA, y, S, r, cX, fD, T, at, lp, fE, lq, lr, ls, au, lt int32
	var lu, lv, lw, bB, cY, aK, lx, ly, fF, fG, lz, lA, U, lB, lC, lD int32
	var lE, lF, fH, fI, lG, lH, lI, bC, lJ, lK, lL, aL, fJ, lM, fK, lN int32
	var fL, fM, lO, lP, fN, lQ, fO, lR, lS, lT, lU, fP, fQ, lV, lW, fR int32
	var fS, lX, cZ, bD, c0, lY, lZ, l2, l3, bE, c1, fT, c2, bF, bG, av int32
	var c3, c4, l4, l5, l6, G, l7, l8, l9, fU, fV, fW, fX, V, W, l int32
	var fY, bH, c5, ma, mb, mc, md, bI, d, c6, me, aM, bJ, bK, fZ, mf int32
	var mg, mh, mi, mj, mk, c7, c, ml, mm, f0, c8, mn, f1, mo, c9, X int32
	var mp, aw, f2, f3, mq, da, f4, f5, aN, f6, db, dc, bL, bM, mr, ms int32
	var mt, mu, Y, f7, f8, mv, mw, mx, dd, my, f9, L, ga, gb, de, mz int32
	var df, mA, gc, gd, ge, dg, gf, gg, gh, mB, mC, gi, mD, gj, mE, mF int32
	var mG, mH, gk, gl, mI, mJ, mK, mL, mM, gm, gn, mN, mO, dh, mP, n int32
	var mQ, bN, mR, mS, mT, gp, mU, mV, mW, gq, mX, gr, gs, mY, mZ, gt int32
	var m0, gu, gv, m1, gw, Z, gx, gy, m2, gz, N, di, m3, o, m4, bO int32
	var m5, m6, m7, gA, m8, m9, na, gB, nb, gC, gD, nc, nd, gE, ne, gF int32
	var gG, nf, gH, aO, ng, gI, aa, gJ, gK, gL, gM, nh, ni, bP, aP, dj int32
	var gN, nj, nk, nl, gO, nm, nn, no, gP, np, nq, nr, ns, nt, nu, gQ int32
	var gR, nv, nw, gS, nx, ny, gT, gU, ab, bQ, nz, gV, gW, gX, gY, gZ int32
	var nA, dk, dl, g0, nB, bR, g1, g2, bS, g3, g4, aQ, g5, nC, g6, nD int32
	var g7, bT, g8, nE, nF, g9, nG, ha, nH, nI, nJ, nK, hb, hc, nL, nM int32
	var nN, nO, nP, hd, he, nQ, nR, H, j, nS, nT, hf, nU, nV, ax, dm int32
	var nW, nX, dn, hg, nY, nZ, hh, z, aR, hi, n0, hj, n1, ac, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, hk, od, oe, hl, of, hm, og int32
	var oh, oi, ay, hn, ho, i, hp, O, P, bU, ad, ae, hq, hr, hs, ht int32
	var hu, do, oj, ok, hv, ol, om, on, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, oo, hG, hH, op, oq, hI, hJ, hK, or, hL, os, ot, hM, hN int32
	var ou, hO, ov, hP, dp, hQ, hR, hS, af, aS, hT, ow, bV, bW, hU, ox int32
	var oy, oz, bX, aT, k, az, ag, A, B, I, Q, hV, hW, hX, hY, hZ int32
	var aA, h0, h1, h2, h3, h4, h5, dq, oA, h6, h7, h8, h9, ia, dr, ib int32
	var ds, oB, dt, du, J, dv, ah, aU, aV, ic, oC, dw, oD, id, ie, aB int32
	var aW, oE, oF, oG, oH, dx, ig, bY, bZ, dy, dz, dA, ih, ii, dB, b0 int32
	var ij, dC, ik, b1, dD, il, im, b2, in, s, aX, oI, oJ, oK, oL, io int32
	var dE, dF, ip, iq, dG, oM, oN, oO, oP, b3, dH, b4, dI, aY, aZ, b5 int32
	var ir, dJ, b6, is, dK, it, b7, dL, iu, iv, C, v, iw, oQ, dM, a0 int32
	var ix, b8, oR, oS, oT, iy, oU, oV, b9, a1, dN, oW, oX, dO, iz, aC int32
	var iA, a2, a3, oY, oZ, o0, o1, o2, a4, a5, dP, o3, o4, dQ, iB, iC int32
	var iD, iE, dR, ai, t, R, a6, aj, dS, o5, o6, iF, dT, iG, dU, iH int32
	var iI, dV, iJ, dW, iK, a7, ca, a8, dX, o7, o8, dY, a9, ba, o9, pa int32
	var pb, pc, pd, bb, bc, dZ, pe, pf, d0, iL, bd, pg, ph, pi, pj, iM int32
	var be, ak, d1, pk, pl, iN, d2, iO, d3, pm, iP, iQ, d4, iR, d5, iS int32
	var bf, cb, iT, iU, pn, po, pp, pq, iV, iW, u, iX, iY, iZ, i0, d6 int32
	var pr, i1, i2, bg, cc, ps, i3, i4, pt, pu, g, cd, i5, i6, bh, pv int32
	var d7, i7, i8, pw, d8, i9, ja, w, d9, jb, jc, px, jd, py, pz, je int32
	var jf, jg, jh, pA, ce, al, am int32
	var cf int64
	var ji, jj float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, jp, ju, kc, kr, kt, kA, kC, kM, kO, kP, k4, k6, k7, k9, lb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lc, lo, lv, lA, lE, lG, lH, lT, lV, lW, l9, mm, mG, mI, mJ, mL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mN, mO, mW, mY, mZ, na, nc, nd, nt, nv, nw, nJ, nL, nM, nO, nQ
	_, _, _, _, _, _, _, _, _, _ = nR, n4, n7, oa, og, oh, oV, pi, ps, pu
	jk = m.G0
	b = jk - 864
	m.G0 = b
	if l0 == 0 {
		goto bf
	}
	if l1 != 0 {
		goto bg
	}
bf:
	jl = 0
	jm = m.G0
	ea = 16
	aD = jm - ea
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = 16937975
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1036
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	jp = Fn4459(m, jn, jo, 16855515, aD)
	a = m.M
	m.G0 = aD + ea
	al = 0
	am = b
i:
	m.G0 = am + 864
	return al
bg:
	jq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+87))))
	if jr&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		js = 0
		jt = *(*int32)(unsafe.Add(a, _consts[6]))
		ju = Fn4454(m, jt, 16951421, b)
		a = m.M
		al = js
		am = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = l0
	cg = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cg&32 == 0 {
		goto bh
	}
	if cg&64 != 0 {
		goto bi
	}
	eb = 28
bj:
	ec = l0 + eb
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = ec
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = int32(uint32(cg)>>2) & 7
	jw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = jw
	h = b + 792
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ed
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(h))) = cf
	*(*int32)(unsafe.Add(a, uint32(b+820))) = 127
	jx = *(*int32)(unsafe.Add(a, uint32(b)+776))
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = jx + 100
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+824)) = uint8(jy)
	ee = 4
	jz = *(*int32)(unsafe.Add(a, uint32(l1+ee)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+87))))
	if jA&ee != 0 {
		goto bl
	}
	eh = -2
	ei = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = ei
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = bi
	if l1 == bi {
		ch = bi
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(jE+56)))
	if ej == 0 {
		ch = bi
		goto T
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ej+4)))
	ch = base.B2i32(jF != 0)
T:
	if ch == 0 {
		goto bn
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG+87))))
	if jH&20 == 0 {
		ci = l1
		goto bo
	}
bn:
	ci = 0
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = ci
	ek = *(*int32)(unsafe.Add(a, uint32(b)+776))
	cj = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cj
	if cj < 0 {
		i1 = ci
		goto bp
	}
	ck = cj
	bj = ek
bq:
	f = *(*int32)(unsafe.Add(a, uint32(b)+780))
	p = *(*int32)(unsafe.Add(a, uint32(b)+784))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+772))
	bk = jI + -1
	switch bk {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	jL = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
	cl = jL
U:
	bl = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bl
	if cl == 37 {
		goto bt
	}
	cm = 1
	el = 2
	cn = ck + cm
	co = p + cm
	cp = p + f<<(uint(cm)%32) + el
	cq = p + f<<(uint(el)%32) + 4
	bm = 0
bu:
	switch bk {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = jO
V:
	if cr == 37 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cn + -2
	em = 2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = f + bm + em
	en = 1
	eo = bm + en
	ep = cn + -1
	if 0 < ep {
		cn = ep
		co = co + en
		cp = cp + em
		cq = cq + 4
		bm = eo
		goto bu
	}
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+824)) = uint8(jP)
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = f + eo
bx:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+788))
	bn = f + bm + 1
	if f != 0 {
		goto W
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if bn != jQ {
		goto W
	}
	jR = Fn3254(m, h, aE)
	a = m.M
	ct = jR
X:
	if ct < 0 {
		g = b
		goto b
	}
m:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+776))
	i0 = -1
	d6 = iZ + i0
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = d6
	if i0 < d6 {
		ck = d6
		bj = iZ
		goto bq
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+768))
	i1 = pr
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+764))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bg <= i2 {
		goto Y
	}
	if i1 != 0 {
		goto Y
	}
	cc = 0
	ps = base.B2i32(bg < cc)
	if bg < cc {
		goto by
	}
	i3 = i2
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i3
	if bg < cc {
		goto bA
	}
	i4 = bg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i4
	pt = *(*int32)(unsafe.Add(a, _consts[6]))
	pu = Fn4454(m, pt, 17014037, b+16)
	a = m.M
	g = b
b:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i6
	if i6 != 0 {
		goto C
	}
	Fn2323(m, cd)
	a = m.M
C:
	bh = 0
	pv = *(*int32)(unsafe.Add(a, uint32(g)+756))
	if pv == bh {
		al = bh
		am = g
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+752))
	i7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < i7 {
		al = bh
		am = g
		goto i
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = i8
	if i8 != 0 {
		al = bh
		am = g
		goto i
	}
	Fn2323(m, d7)
	a = m.M
	al = bh
	am = g
	goto i
bh:
	jv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ec = jv
	goto bk
bi:
	eb = 20
	goto bj
bl:
	ef = 4
	jB = *(*int32)(unsafe.Add(a, uint32(l1+ef)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+87))))
	if jC&ef != 0 {
		goto bC
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	eg = -1
bD:
	eh = 0
	ei = eg
	goto bm
bC:
	jD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eg = jD
	goto bD
Y:
	pw = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if pw == 0 {
		goto D
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	i9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < i9 {
		goto D
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ja
	if ja != 0 {
		goto D
	}
	Fn2323(m, d8)
	a = m.M
D:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d9 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if d9 != 0 {
		goto bE
	}
	if w == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jb {
		goto E
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jc
	if jc != 0 {
		goto E
	}
	Fn2323(m, w)
	a = m.M
E:
	px = Fn3290(m)
	a = m.M
	ce = px
F:
	al = ce
	am = b
	goto i
bs:
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(p+f<<1))))
	cl = jK
	goto U
br:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
	cl = jJ
	goto U
bt:
	switch bk {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(p+bl<<2)))
	an = j0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = an
	if an != 37 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bj + -2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = f + 2
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+804))
	if uint32(j1) < 37 {
		goto bI
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+812))
	if 0 < j2-eD {
		ao = eD
		goto bJ
	}
bI:
	j3 = Fn3247(m, h, 1, 37)
	a = m.M
	if j3 < 0 {
		g = b
		goto b
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	ao = j4
bJ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+796))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch j5 + -1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu+ao<<2))) = 37
	cv = ao
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = cv + 1
	goto m
bw:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = jN
	goto V
bv:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(co+f))))
	cr = jM
	goto V
W:
	if bn == f {
		goto ab
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	if eq&64 != 0 {
		ev = 127
		goto bM
	}
	er = 2
	es = int32(uint32(eq)>>(uint(er)%32)) & 7
	if es == er {
		goto bN
	}
	et = 1114111
bO:
	if es == 1 {
		goto bP
	}
	eu = et
bQ:
	ev = eu
bM:
	bo = bn - f
	ew = b + 804
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if uint32(ev) <= uint32(ex) {
		ey = ex
		goto bR
	}
	cs = Fn3319(m, aE, f, bn)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if uint32(jS) < uint32(cs) {
		eA = cs
		goto bS
	}
	ey = cs
bR:
	jT = *(*int32)(unsafe.Add(a, uint32(b+808)))
	ez = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if bo <= jT-ez {
		eB = ez
		goto ac
	}
	eA = ey
bS:
	jU = Fn3247(m, h, bo, eA)
	a = m.M
	if 0 <= jU {
		goto bT
	}
	ct = -1
	goto X
ab:
	ct = 0
	goto X
bN:
	et = 65535
	goto bO
bP:
	eu = 255
	goto bQ
ac:
	jW = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn3299(m, jW, eB, aE, f, bo)
	a = m.M
	eC = b + 812
	jX = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = jX + bo
	goto ab
bT:
	jV = *(*int32)(unsafe.Add(a, uint32(b+812)))
	eB = jV
	goto ac
bG:
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(p+bl<<1))))
	an = jZ
	goto Z
bF:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(p+bl))))
	an = jY
	goto Z
bH:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = eE
	if an != 40 {
		goto bU
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if j9 != 0 {
		goto bV
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	kb = *(*int32)(unsafe.Add(a, _consts[6]))
	kc = Fn4454(m, kb, 16952837, b+32)
	a = m.M
	g = b
	goto b
bL:
	j8 = 37
	*(*uint16)(unsafe.Add(a, uint32(cu+ao<<1))) = uint16(j8)
	cv = ao
	goto aa
bK:
	j6 = 37
	*(*uint8)(unsafe.Add(a, uint32(cu+ao))) = uint8(j6)
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	cv = j7
	goto aa
ad:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iX {
		g = b
		goto b
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iY
	if iY != 0 {
		g = b
		goto b
	}
	Fn2323(m, u)
	a = m.M
	g = b
	goto b
ae:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cD
	e3 = 0
	if cD < e3 {
		bt = e2
		bu = cD
		aI = e3
		goto bW
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+784))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+772))
	bs = cC
	cG = cE
	cH = cE << 1
	cI = cF + cE<<2
	cJ = 0
bX:
	switch ku + -1 {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cI)))
	aH = kx
af:
	e4 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = e4
	cK = aH + -32
	if 16 < uint32(cK) {
		goto ag
	}
	if int32(base.Ui32(int32(75785))>>(uint(cK)%32))&1 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bs + -2
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[14]))))
	e5 = cJ | ky
	e6 = -1
	e7 = bs + e6
	if 0 < e7 {
		bs = e7
		cG = e4
		cH = cH + 2
		cI = cI + 4
		cJ = e5
		goto bX
	}
	e8 = e6
	cL = e5
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = aH
	bt = aH
	bu = e8
	aI = cL
bW:
	if bt != 42 {
		goto b1
	}
	if -2 < ar {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	kz = *(*int32)(unsafe.Add(a, _consts[2]))
	kA = Fn4454(m, kz, 16914964, b+64)
	a = m.M
a:
	if e == 0 {
		g = b
		goto b
	}
	u = e
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	ks = *(*int32)(unsafe.Add(a, _consts[2]))
	kt = Fn4454(m, ks, 16914854, b+48)
	a = m.M
	g = b
	goto b
bU:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if -2 < e1 {
		e2 = an
		cC = ck
		e = 0
		ar = e1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = f
	kq = *(*int32)(unsafe.Add(a, _consts[2]))
	kr = Fn4454(m, kq, 16914904, b+736)
	a = m.M
	g = b
	goto b
bV:
	D = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = D
	eF = bj + -3
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = eF
	if eF < 0 {
		goto ah
	}
	eG = 1
	E = D
	cw = bj + -2
	cx = f<<(uint(eG)%32) + 4
	cy = p + f<<2 + 8
	cz = eG
b3:
	switch bk {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = kf
ai:
	switch aF + -40 {
	case 0:
		goto b6
	case 1:
		eH = -1
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = E + 1
	eJ = cz
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cw + -2
	eK = 1
	eL = cw + -1
	if eL < eK {
		goto ah
	}
	E = E + eK
	cw = eL
	cx = cx + 2
	cy = cy + 4
	cz = eJ
	goto b3
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = aF
	ap = *(*int32)(unsafe.Add(a, uint32(b)+788))
	bp = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if D != 0 {
		goto ak
	}
	if E < bp {
		goto ak
	}
	kg = Fn3457(m, ap)
	a = m.M
	x = kg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = x
	if x == 0 {
		g = b
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if kn == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+752))
	eY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = eZ
	if eZ != 0 {
		goto G
	}
	Fn2323(m, cB)
	a = m.M
G:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+768))
	e0 = Fn506(m, ko, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = e0
	if e0 == 0 {
		u = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = -4
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = -12884901887
	kp = *(*int32)(unsafe.Add(a, uint32(b)+776))
	e2 = aF
	cC = kp
	e = x
	ar = -3
	goto ae
b5:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(p+cx))))
	aF = ke
	goto ai
b4:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(p+E))))
	aF = kd
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = E + 1
	eI = eH + cz
	if eI <= 0 {
		goto b8
	}
	eJ = eI
	goto b7
b6:
	eH = 1
	goto aj
ak:
	if D < 0 {
		goto b9
	}
	if E < bp {
		goto ca
	}
	cA = bp
cb:
	if -1 < cA {
		goto cc
	}
b9:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ki, 16906276)
	a = m.M
	x = kh
	goto n
cc:
	eM = 19697544
	if E < D {
		br = eM
		goto r
	}
	if bp <= D {
		br = eM
		goto r
	}
	aG = cA - D
	bq = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	if bq&64 == 0 {
		goto cd
	}
	if bq&32 == 0 {
		goto ce
	}
	eN = ap + 20
cf:
	eO = eN + D
	if aG != 1 {
		goto cg
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	eQ = eP & 255
	if eP < 0 {
		goto ch
	}
	eR = eQ*24 + 19724404
ci:
	x = eR
	goto n
ca:
	cA = E
	goto cb
r:
	x = br
	goto n
cd:
	eV = ap + 28
	eW = int32(uint32(bq)>>2) & 7
	if bq&32 != 0 {
		eX = eV
		goto cj
	}
	kl = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = kl
cj:
	km = Fn3316(m, eW, eX+eW*D, aG)
	a = m.M
	br = km
	goto r
ce:
	kj = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	eN = kj
	goto cf
cg:
	aq = Fn3297(m, aG, 127)
	a = m.M
	if aq != 0 {
		goto ck
	}
	x = 0
	goto n
ch:
	eR = eQ<<5 + 19723380
	goto ci
ck:
	eS = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if eS&32 == 0 {
		goto cl
	}
	if eS&64 != 0 {
		goto cm
	}
	eT = 28
cn:
	eU = aq + eT
co:
	if aG == 0 {
		br = aq
		goto r
	}
	base.MemoryCopy(m, eU, eO, aG)
	x = aq
	goto n
cl:
	kk = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	eU = kk
	goto co
cm:
	eT = 20
	goto cn
cp:
	e8 = bs + -1
	cL = cJ
	goto b0
bZ:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(cF+cH))))
	aH = kw
	goto af
bY:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cF+cG))))
	aH = kv
	goto af
ag:
	goto cp
o:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if pn == 0 {
		goto al
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+764))
	pp = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if pp <= po {
		goto al
	}
	pq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, pq, 16877026)
	a = m.M
	goto a
s:
	iT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iT {
		goto am
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iU
	if iU != 0 {
		goto am
	}
	Fn2323(m, i)
	a = m.M
am:
	if cb != 0 {
		goto a
	}
	goto o
t:
	if b9 == 0 {
		aC = I
		goto an
	}
	if bU != 0 {
		goto cq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+796))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch oW + -1 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dN+a1<<2))) = B
	dO = a1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = dO + 1
cq:
	if I <= k {
		aC = I
		goto an
	}
	iz = I + -1
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = iz
	aC = iz
an:
	iA = r & 8
	if iA == 0 {
		ai = aC
		t = k
		R = A
		goto H
	}
	switch d + -111 {
	case 0, 9:
		goto ct
	case 1, 2, 3, 4, 5, 6, 7, 8:
		ai = aC
		t = k
		R = A
		goto H
	default:
	}
	if d != 88 {
		ai = aC
		t = k
		R = A
		goto H
	}
ct:
	if bU != 0 {
		iC = A
		goto cu
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+796))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch oY + -1 {
	case 0:
		goto cv
	case 1:
		goto cw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a3+a2<<2))) = 48
	a4 = a2
	a5 = a3
ap:
	dP = a4 + 1
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o3 + -1 {
	case 0:
		goto cx
	case 1:
		goto cy
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a5+dP<<2))) = d
	dQ = a4
aq:
	iB = 2
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = dQ + iB
	iC = A | iB
cu:
	iD = aC + -2
	iE = 0
	if iE < iD {
		goto cz
	}
	dR = iE
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = dR
	ai = dR
	t = k + -2
	R = iC
H:
	if ai <= t {
		ca = ai
		goto ar
	}
	if hV != 0 {
		ca = ai
		goto ar
	}
	a6 = ai - t
	aj = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+796))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o5 + -1 {
	default:
	case 1:
		goto cB
	case 2:
		goto ad
	case 3:
		goto cC
	}
	if a6 == 0 {
		goto cD
	}
	base.MemoryFill(m, dS+aj, O, a6)
cD:
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	a7 = o6
u:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = a7 + a6
	ca = t
ar:
	if bU == 0 {
		bd = R
		goto v
	}
	if ag == 0 {
		goto cE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+796))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o7 + -1 {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dX+a8<<2))) = B
	dY = a8
as:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = dY + 1
cE:
	if iA == 0 {
		bd = R
		goto v
	}
	switch d + -111 {
	case 0, 9:
		goto cH
	case 1, 2, 3, 4, 5, 6, 7, 8:
		bd = R
		goto v
	default:
	}
	if d != 88 {
		bd = R
		goto v
	}
cH:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+796))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o9 + -1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ba+a9<<2))) = 48
	bb = ba
	bc = a9
at:
	dZ = bc + 1
	pe = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch pe + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bb+dZ<<2))) = d
	d0 = bc
au:
	iL = 2
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = d0 + iL
	bd = R + iL
v:
	if t == 0 {
		goto cM
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+792))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+812))
	pi = Fn3298(m, pg, ph, i, bd, t, 0)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(b)+812))
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = pj + t
cM:
	iM = 0
	if ca <= t {
		cb = iM
		goto s
	}
	be = ca - t
	ak = *(*int32)(unsafe.Add(a, uint32(b)+812))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+796))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch pk + -1 {
	default:
	case 1:
		goto cN
	case 2:
		goto ad
	case 3:
		goto cO
	}
	if be == 0 {
		goto cP
	}
	base.MemoryFill(m, d1+ak, int32(32), be)
cP:
	pl = *(*int32)(unsafe.Add(a, uint32(b)+812))
	bf = pl
w:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = bf + be
	cb = iM
	goto s
cQ:
	if bJ < 0 {
		goto cR
	}
	iy = bJ
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iy
	oU = *(*int32)(unsafe.Add(a, _consts[6]))
	oV = Fn4454(m, oU, 17013815, b+512)
	a = m.M
	goto a
av:
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y == -1 {
		goto cT
	}
	if ad < y {
		goto I
	}
cT:
	if base.B2i32(l == -1)|base.B2i32(ad <= l) != 1 {
		goto I
	}
	if r&6 != 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ae != 0 {
		goto cU
	}
	dp = 0
aw:
	cb = base.B2i32(dp == -1)
	goto s
ax:
	ho = 1
	i = hn
	hp = ho
	O = 32
	P = 0
	bU = ho
	goto av
x:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ay
	if ay == 0 {
		goto a
	}
	hn = ay
	goto ax
cV:
	oi = Fn2333(m, c)
	a = m.M
	ay = oi
	goto x
cW:
	if 127 < uint32(d) {
		goto J
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[7]))))
	if n2&3 == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f
	n3 = *(*int32)(unsafe.Add(a, _consts[2]))
	n4 = Fn4454(m, n3, 16915316, b+256)
	a = m.M
	goto a
cY:
	nh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+87))))
	if ni&16 == 0 {
		goto cZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bP != 1 {
		goto c0
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dj = aP & 32
	switch int32(uint32(aP)>>2)&7 + -1 {
	case 0:
		goto c1
	case 1:
		goto c2
	default:
	}
	if dj == 0 {
		goto c3
	}
	if aP&64 != 0 {
		goto c4
	}
	gP = 28
c5:
	np = *(*int32)(unsafe.Add(a, uint32(c+gP)))
	H = np
g:
	if H == -1 {
		goto a
	}
	j = H
y:
	if y != -1 {
		goto ay
	}
	if l != -1 {
		goto ay
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b+804)))
	if uint32(nS) < uint32(j) {
		goto c6
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b+808)))
	hf = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if 0 < nT-hf {
		ax = hf
		goto az
	}
c6:
	nU = Fn3247(m, h, 1, j)
	a = m.M
	if 0 <= nU {
		goto c7
	}
	hg = -1
c8:
	if -1 < hg {
		goto o
	}
	goto a
aA:
	gL = r & 16
	gM = 0
	i = gK
	hp = gM
	O = gL | 32
	P = 1
	bU = base.B2i32(gL == gM)
	goto av
c9:
	if y != -1 {
		goto K
	}
	if l != -1 {
		goto K
	}
	if r&6 != 0 {
		goto K
	}
	dh = b + 832
	mP = m.G0
	n = mP - 48
	m.G0 = n
	ji = Fn1450(m, c)
	a = m.M
	if base.F64_ne(ji, float64(-1)) != 0 {
		goto aB
	}
	mQ = Fn4469(m)
	a = m.M
	if mQ == 0 {
		goto aB
	}
	bN = -1
	mR = 0
	mS = *(*int32)(unsafe.Add(a, _consts[6]))
	mT = Fn4474(m, mS)
	a = m.M
	if mT == mR {
		N = bN
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b+856)))
	if gp == 0 {
		goto da
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = gp
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = mU
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = c
	mV = *(*int32)(unsafe.Add(a, _consts[6]))
	mW = Fn4454(m, mV, 16952509, n+32)
	a = m.M
	N = bN
h:
	m.G0 = n + 48
	if N != -1 {
		goto o
	}
	goto a
db:
	db = 0
	if c == db {
		Y = db
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(dc+48)))
	if bL == 0 {
		Y = db
		goto j
	}
	bM = 1
	mr = *(*int32)(unsafe.Add(a, uint32(bL+132)))
	if mr != 0 {
		Y = bM
		goto j
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bL+64)))
	if ms != 0 {
		Y = bM
		goto j
	}
	if dc == 19579228 {
		Y = bM
		goto j
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bL+72)))
	if mt != 0 {
		Y = bM
		goto j
	}
	mu = Fn2866(m, dc, 19579228)
	a = m.M
	Y = base.B2i32(mu != 0)
j:
	if Y == 0 {
		goto aC
	}
	f7 = c + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(f8+87))))
	if mv&1 != 0 {
		goto dc
	}
	if d == 111 {
		goto dd
	}
	if d&223 != 88 {
		goto de
	}
dd:
	mw = Fn509(m, c)
	a = m.M
	dd = mw
df:
	if dd == 0 {
		goto dg
	}
	my = *(*int32)(unsafe.Add(a, uint32(f7)))
	L = dd
	ga = my
dh:
	if ga != 19610276 {
		goto p
	}
	if y != -1 {
		goto p
	}
	if l != -1 {
		goto p
	}
	if r&6 != 0 {
		goto p
	}
	if d == 88 {
		goto p
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	if gb != 10 {
		goto di
	}
	de = 0
	mz = Fn1827(m, c, de, h, de, de)
	a = m.M
	gc = mz
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gd {
		goto aD
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ge
	if ge != 0 {
		goto aD
	}
	Fn2323(m, L)
	a = m.M
aD:
	if gc != -1 {
		goto o
	}
	goto a
dk:
	f0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f0 != 19610276 {
		goto dl
	}
	if y != -1 {
		goto z
	}
	if l != -1 {
		goto z
	}
	c8 = 0
	mn = Fn1827(m, c, c8, h, c8, c8)
	a = m.M
	if mn != -1 {
		goto o
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f
	ml = *(*int32)(unsafe.Add(a, _consts[2]))
	mm = Fn4454(m, ml, 16915598, b+528)
	a = m.M
	goto a
A:
	switch V + -104 {
	case 0, 4:
		goto dm
	case 1, 2, 3:
		d = V
		c6 = W
		goto aE
	default:
	}
	if V != 76 {
		d = V
		c6 = W
		goto aE
	}
dm:
	fY = W + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fY
	if W == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+780))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+784))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+772))
	switch ma + -1 {
	case 0:
		goto dn
	case 1:
		goto do
	default:
	}
	md = *(*int32)(unsafe.Add(a, uint32(c5+bH<<2)))
	bI = md
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bH + 1
	d = bI
	c6 = fY
aE:
	if c6 != 0 {
		goto dp
	}
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+824)) = uint8(me)
dp:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+764))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bJ <= aM {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aM + 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if bJ < 0 {
		c = bK
		goto dq
	}
	fZ = 4
	mf = *(*int32)(unsafe.Add(a, uint32(bK+fZ)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf+87))))
	if mg&fZ != 0 {
		goto dr
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	c7 = 0
aG:
	c = c7
dq:
	if c == 0 {
		goto a
	}
	switch d + -69 {
	case 0, 1, 2, 32, 33, 34:
		goto c9
	default:
		goto cW
	case 19, 31, 36, 42, 48, 51:
		goto db
	case 28, 45, 46:
		goto dk
	case 30:
		goto cY
	}
ds:
	fX = -1
	if S <= fX {
		goto f
	}
	V = bA
	W = S
	l = fX
	goto A
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = fW
	goto f
L:
	if bA != 46 {
		goto ds
	}
	cX = S + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cX
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = fD
	if cX < fD {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+780))
	at = *(*int32)(unsafe.Add(a, uint32(b)+784))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+772))
	fE = lp + -1
	switch fE {
	case 0:
		goto dt
	case 1:
		goto du
	default:
	}
	ls = *(*int32)(unsafe.Add(a, uint32(at+T<<2)))
	au = ls
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = au
	if au != 42 {
		goto dv
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if -2 < lt {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	lu = *(*int32)(unsafe.Add(a, _consts[2]))
	lv = Fn4454(m, lu, 16914964, b+128)
	a = m.M
	goto a
b1:
	cR = bt + -48
	if uint32(cR) <= 9 {
		goto dx
	}
	bA = bt
	y = -1
	S = bu
	r = aI
	goto L
b2:
	if ar == -1 {
		goto dy
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if aJ < ar {
		goto dz
	}
dy:
	if ar == -1 {
		goto dA
	}
	e9 = ar
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e9
	kB = *(*int32)(unsafe.Add(a, _consts[6]))
	kC = Fn4454(m, kB, 17013815, b+704)
	a = m.M
	goto a
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aJ + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+752))
	fa = 4
	kD = *(*int32)(unsafe.Add(a, uint32(cM+fa)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+87))))
	if kE&fa != 0 {
		goto dC
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	q = 0
aJ:
	if q == 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+87))))
	if kK&1 != 0 {
		goto dD
	}
	if e == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kL = *(*int32)(unsafe.Add(a, _consts[6]))
	kM = Fn4454(m, kL, 16950256, b+112)
	a = m.M
	u = e
	goto c
dA:
	e9 = 1
	goto dB
dC:
	if aJ < 0 {
		goto dF
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	if aJ < kF {
		goto dG
	}
dF:
	kG = 0
	kH = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, kH, 16906327)
	a = m.M
	q = kG
	goto aJ
dG:
	kI = *(*int32)(unsafe.Add(a, uint32(cM+aJ<<2+16)))
	q = kI
	goto aJ
dD:
	if q != 0 {
		goto dH
	}
	Fn4503(m, 16937622, 714)
	a = m.M
aK:
	fk = -1
dI:
	K = fk
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = K
	if K != -1 {
		goto dJ
	}
	fl = 0
	kX = *(*int32)(unsafe.Add(a, _consts[0]))
	fm = *(*int32)(unsafe.Add(a, uint32(kX+88)))
	if fm == fl {
		fn = fl
		goto dK
	}
	kY = *(*int32)(unsafe.Add(a, uint32(fm+4)))
	fn = kY
dK:
	if fn == 0 {
		goto aM
	}
	fo = 0
	kZ = *(*int32)(unsafe.Add(a, _consts[9]))
	k0 = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = *(*int32)(unsafe.Add(a, uint32(k0+88)))
	if fp == fo {
		fq = fo
		goto dL
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	fq = k1
dL:
	k2 = Fn4470(m, fq, kZ)
	a = m.M
	if k2 == 0 {
		goto a
	}
	if e == 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 17038680
	k3 = *(*int32)(unsafe.Add(a, _consts[9]))
	k4 = Fn4454(m, k3, 16832386, b+640)
	a = m.M
	u = e
	goto c
dE:
	kN = 0
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fc < kN) {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
		kO = Fn4454(m, fb, 16950212, b+80)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	kP = Fn4454(m, fb, 16950172, b+96)
	a = m.M
	g = b
	goto b
dH:
	kQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ+87))))
	if kR&1 == 0 {
		kS = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, kS, 16928100)
		a = m.M
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if !(15 < uint32(bv)) {
		kT = *(*int32)(unsafe.Add(a, uint32(q+12)))
		K = kT * (1 - bv&3)
		goto aL
	}
	fd = 3
	fe = int32(uint32(bv) >> (uint(fd) % 32))
	ff = bv & fd
	fg = fe<<2 + q
	kU = *(*int32)(unsafe.Add(a, uint32(fg+8)))
	cN = kU
	cO = fg + 4
	fh = fe + -1
dN:
	if 3 < uint32(cN) {
		goto M
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cO)))
	bw = kV | cN<<30
	fi = fh + -1
	if 0 < fi {
		cN = bw
		cO = cO + -4
		fh = fi
		goto dN
	}
	if bw < 0 {
		goto dO
	}
	K = bw * (1 - ff)
	goto aL
M:
	kW = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, kW, 16800745)
	a = m.M
	goto aK
dO:
	if uint32(ff) < 2 {
		goto M
	}
	fj = -2147483648
	if bw == fj {
		fk = fj
		goto dI
	}
	goto M
aN:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+776))
	cP = ld + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cP
	if cP < 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+784))
	le = *(*int32)(unsafe.Add(a, uint32(b)+772))
	switch le + -1 {
	case 0:
		goto dP
	case 1:
		goto dQ
	default:
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cQ+bx<<2)))
	by = lh
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bx + 1
	bA = by
	y = fx
	S = cP
	r = fy
	goto L
aM:
	fv = 0 - K
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = fv
	fw = aI | 1
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = fw
	fx = fv
	fy = fw
	goto aN
dJ:
	if -1 < K {
		fx = K
		fy = aI
		goto aN
	}
	if K != -2147483648 {
		goto aM
	}
	if e == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 17038680
	k8 = *(*int32)(unsafe.Add(a, _consts[9]))
	k9 = Fn4454(m, k8, 16832386, b+688)
	a = m.M
	u = e
	goto c
dM:
	k5 = 0
	fr = *(*int32)(unsafe.Add(a, _consts[9]))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fs < k5) {
		*(*int32)(unsafe.Add(a, uint32(b)+612)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+608)) = fs
		k6 = Fn4454(m, fr, 16832345, b+608)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 17038680
	k7 = Fn4454(m, fr, 16832308, b+624)
	a = m.M
	g = b
	goto b
dR:
	la = 0
	ft = *(*int32)(unsafe.Add(a, _consts[9]))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fu < la) {
		*(*int32)(unsafe.Add(a, uint32(b)+660)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+656)) = fu
		lb = Fn4454(m, ft, 16832345, b+656)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 17038680
	lc = Fn4454(m, ft, 16832308, b+672)
	a = m.M
	g = b
	goto b
dQ:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(cQ+bx<<1))))
	by = lg
	goto aO
dP:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+bx))))
	by = lf
	goto aO
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = cR
	fz = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fz
	if fz < 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+784))
	li = *(*int32)(unsafe.Add(a, uint32(b)+772))
	as = cR
	bz = bu
	cU = cS
	cV = cS << 1
	cW = cT + cS<<2
dS:
	switch li + -1 {
	case 0:
		goto dT
	case 1:
		goto dU
	default:
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cW)))
	F = ll
aP:
	fA = cU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = fA
	if uint32(F+-58) < 4294967286 {
		goto dV
	}
	lm = base.I32_div_u_s(-2147483601-F, int32(10))
	if as <= lm {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = f
	ln = *(*int32)(unsafe.Add(a, _consts[2]))
	lo = Fn4454(m, ln, 16915252, b+720)
	a = m.M
	goto a
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = fB
	fW = F
	goto aH
dU:
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(cT+cV))))
	F = lk
	goto aP
dT:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU))))
	F = lj
	goto aP
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bz + -2
	fB = as*10 + F + -48
	fC = bz + -1
	if 0 < fC {
		as = fB
		bz = fC
		cU = fA
		cV = cV + 2
		cW = cW + 4
		goto dS
	}
	goto dX
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = F
	bA = F
	y = as
	S = bz + -1
	r = aI
	goto L
du:
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(at+T<<1))))
	au = lr
	goto aI
dt:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(at+T))))
	au = lq
	goto aI
dv:
	c1 = au + -48
	if 9 < uint32(c1) {
		V = au
		W = cX
		l = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = c1
	fT = S + -2
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fT
	if fT < 0 {
		goto f
	}
	c2 = 2
	bF = T + c2
	bG = S + -1
	av = c1
	c3 = T<<1 + c2
	c4 = at + T<<(uint(c2)%32) + 4
dY:
	switch fE {
	case 0:
		goto dZ
	case 1:
		goto d0
	default:
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c4)))
	G = l6
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bF
	if uint32(G+-58) < 4294967286 {
		goto d1
	}
	l7 = base.I32_div_u_s(-2147483601-G, int32(10))
	if av <= l7 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = f
	l8 = *(*int32)(unsafe.Add(a, _consts[2]))
	l9 = Fn4454(m, l8, 16915218, b+592)
	a = m.M
	goto a
dw:
	lw = m.G0
	bB = lw - 16
	m.G0 = bB
	cY = *(*int32)(unsafe.Add(a, uint32(b+764)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+760)))
	if aK <= cY {
		goto N
	}
	if aK < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+764))) = cY + 1
	if aK < 0 {
		goto N
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b+752)))
	ly = Fn2794(m, lx, cY)
	a = m.M
	U = ly
d3:
	m.G0 = bB + 16
	if U == 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(U+4)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(lB+87))))
	if lC&1 != 0 {
		goto d4
	}
	if e == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = U
	lD = *(*int32)(unsafe.Add(a, _consts[6]))
	lE = Fn4454(m, lD, 16950256, b+176)
	a = m.M
	u = e
	goto c
N:
	fF = 0
	if aK < fF {
		goto d6
	}
	fG = aK
d7:
	*(*int32)(unsafe.Add(a, uint32(bB))) = fG
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	lA = Fn4454(m, lz, 17013815, bB)
	a = m.M
	U = fF
	goto d3
d6:
	fG = 1
	goto d7
d4:
	lI = m.G0
	bC = lI - 16
	m.G0 = bC
	lJ = Fn1789(m, U, bC+12)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if lK == 0 {
		aL = lJ
		goto d8
	}
	lL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, lL, 16788227)
	a = m.M
	aL = -1
d8:
	m.G0 = bC + 16
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = aL
	if aL != -1 {
		goto d9
	}
	fJ = 0
	lM = *(*int32)(unsafe.Add(a, _consts[0]))
	fK = *(*int32)(unsafe.Add(a, uint32(lM+88)))
	if fK == fJ {
		fL = fJ
		goto ea
	}
	lN = *(*int32)(unsafe.Add(a, uint32(fK+4)))
	fL = lN
ea:
	if fL == 0 {
		goto aR
	}
	fM = 0
	lO = *(*int32)(unsafe.Add(a, _consts[9]))
	lP = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(lP+88)))
	if fN == fM {
		fO = fM
		goto eb
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fN+4)))
	fO = lQ
eb:
	lR = Fn4470(m, fO, lO)
	a = m.M
	if lR == 0 {
		goto a
	}
	if e == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 17038680
	lS = *(*int32)(unsafe.Add(a, _consts[9]))
	lT = Fn4454(m, lS, 16832217, b+576)
	a = m.M
	u = e
	goto c
d5:
	lF = 0
	fH = *(*int32)(unsafe.Add(a, _consts[6]))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fI < lF) {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fI
		lG = Fn4454(m, fH, 16950212, b+144)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	lH = Fn4454(m, fH, 16950172, b+160)
	a = m.M
	g = b
	goto b
aS:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+776))
	cZ = lX + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cZ
	if cZ < 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+780))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+784))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+772))
	switch lY + -1 {
	case 0:
		goto ed
	case 1:
		goto ee
	default:
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c0+bD<<2)))
	bE = l3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bD + 1
	V = bE
	W = cZ
	l = fS
	goto A
aR:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = fR
	fS = fR
	goto aS
d9:
	if -1 < aL {
		fS = aL
		goto aS
	}
	goto aR
ec:
	lU = 0
	fP = *(*int32)(unsafe.Add(a, _consts[9]))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fQ < lU) {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+544)) = fQ
		lV = Fn4454(m, fP, 16832172, b+544)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 17038680
	lW = Fn4454(m, fP, 16832131, b+560)
	a = m.M
	g = b
	goto b
ee:
	l2 = int32(*(*uint16)(unsafe.Add(a, uint32(c0+bD<<1))))
	bE = l2
	goto aT
ed:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c0+bD))))
	bE = lZ
	goto aT
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = fU
	fW = G
	goto aH
d0:
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(at+c3))))
	G = l5
	goto aQ
dZ:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+bF+-1))))
	G = l4
	goto aQ
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bG + -2
	fU = av*10 + G + -48
	fV = bG + -1
	if 0 < fV {
		bF = bF + 1
		bG = fV
		av = fU
		c3 = c3 + 2
		c4 = c4 + 4
		goto dY
	}
	goto ef
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = G
	V = G
	W = bG + -1
	l = av
	goto A
do:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(c5+bH<<1))))
	bI = mc
	goto aF
dn:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(c5+bH))))
	bI = mb
	goto aF
dr:
	if aM < 0 {
		goto eg
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	if aM < mh {
		goto eh
	}
eg:
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, mj, 16906327)
	a = m.M
	c7 = mi
	goto aG
eh:
	mk = *(*int32)(unsafe.Add(a, uint32(bK+aM<<2+16)))
	c7 = mk
	goto aG
z:
	switch d + -114 {
	case 0:
		goto ei
	case 1:
		goto cV
	default:
	}
	c9 = 0
	X = Fn2334(m, c)
	a = m.M
	if X == c9 {
		aN = c9
		goto q
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if mp&64 == 0 {
		goto ej
	}
	f6 = X
ek:
	ay = f6
	goto x
dl:
	if d != 115 {
		goto z
	}
	if f0 != 19646544 {
		goto z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = c
	hn = c
	goto ax
ei:
	mo = Fn2334(m, c)
	a = m.M
	ay = mo
	goto x
q:
	f6 = aN
	goto ek
ej:
	aw = Fn3367(m, X, 16913536)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto aU
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto aU
	}
	Fn2323(m, X)
	a = m.M
aU:
	if aw == 0 {
		aN = c9
		goto q
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	da = Fn3342(m, aw+16, mq, 0)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f4 {
		aN = da
		goto q
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f5
	if f5 != 0 {
		aN = da
		goto q
	}
	Fn2323(m, aw)
	a = m.M
	aN = da
	goto q
aC:
	switch d + -111 {
	case 0, 9:
		goto em
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aV
	default:
	}
	if d != 88 {
		goto aV
	}
em:
	if e == 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	mF = *(*int32)(unsafe.Add(a, _consts[6]))
	mG = Fn4454(m, mF, 16952314, b+352)
	a = m.M
	u = e
	goto c
dg:
	gh = 0
	mB = *(*int32)(unsafe.Add(a, _consts[6]))
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	gi = *(*int32)(unsafe.Add(a, uint32(mC+88)))
	if gi == gh {
		gj = gh
		goto eo
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gi+4)))
	gj = mD
eo:
	mE = Fn4470(m, gj, mB)
	a = m.M
	if mE == 0 {
		goto a
	}
	goto aC
dc:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f9 + 1
ep:
	L = c
	ga = f8
	goto dh
de:
	mx = Fn577(m, c)
	a = m.M
	dd = mx
	goto df
p:
	dg = Fn3225(m, L, r&8, l, d)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gf {
		goto aW
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gg
	if gg != 0 {
		goto aW
	}
	Fn2323(m, L)
	a = m.M
aW:
	if dg == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = dg
	gK = dg
	goto aA
di:
	df = 0
	mA = Fn1828(m, c, gb, r&8, df, h, df, df)
	a = m.M
	gc = mA
	goto dj
aV:
	if e == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c
	mK = *(*int32)(unsafe.Add(a, _consts[6]))
	mL = Fn4454(m, mK, 16952509, b+304)
	a = m.M
	u = e
	goto c
en:
	mH = 0
	gk = *(*int32)(unsafe.Add(a, _consts[6]))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(gl < mH) {
		*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = gl
		mI = Fn4454(m, gk, 16952260, b+320)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	mJ = Fn4454(m, gk, 16952210, b+336)
	a = m.M
	g = b
	goto b
eq:
	mM = 0
	gm = *(*int32)(unsafe.Add(a, _consts[6]))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(gn < mM) {
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = gn
		mN = Fn4454(m, gm, 16952452, b+272)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	mO = Fn4454(m, gm, 16952399, b+288)
	a = m.M
	g = b
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 1
	di = b + 832
	m3 = m.G0
	o = m3 - 48
	m.G0 = o
	jj = Fn1450(m, c)
	a = m.M
	if base.F64_ne(jj, float64(-1)) != 0 {
		goto aX
	}
	m4 = Fn4469(m)
	a = m.M
	if m4 == 0 {
		goto aX
	}
	bO = -1
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[6]))
	m7 = Fn4474(m, m6)
	a = m.M
	if m7 == m5 {
		aa = bO
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+856)))
	if gA == 0 {
		goto er
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = gA
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = m8
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = c
	m9 = *(*int32)(unsafe.Add(a, _consts[6]))
	na = Fn4454(m, m9, 16952509, o+32)
	a = m.M
	aa = bO
k:
	m.G0 = o + 48
	if aa == -1 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if gJ == 0 {
		goto a
	}
	gK = gJ
	goto aA
aB:
	gt = -1
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	gu = *(*int32)(unsafe.Add(a, uint32(b+844)))
	if gu < 0 {
		goto es
	}
	gv = gu
et:
	m1 = *(*int32)(unsafe.Add(a, uint32(b+836)))
	gw = 0
	Z = Fn5795(m, ji, m0, gv, int32(uint32(m1)>>1)&4, gw)
	a = m.M
	if Z == gw {
		N = gt
		goto h
	}
	gx = Fn9540(m, Z)
	a = m.M
	if h == 0 {
		goto eu
	}
	gy = -1
	m2 = Fn3257(m, h, Z, gx)
	a = m.M
	if gy < m2 {
		goto aY
	}
	Fn2582(m, Z)
	a = m.M
	N = gy
	goto h
da:
	gq = *(*int32)(unsafe.Add(a, uint32(dh)))
	mX = 0
	gr = *(*int32)(unsafe.Add(a, _consts[6]))
	gs = *(*int32)(unsafe.Add(a, uint32(b+764)))
	if !(gs < mX) {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = gq
		*(*int32)(unsafe.Add(a, uint32(n))) = gs
		mY = Fn4454(m, gr, 16952452, n)
		a = m.M
		N = bN
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gq
	mZ = Fn4454(m, gr, 16952399, n+16)
	a = m.M
	N = bN
	goto h
es:
	gv = 6
	goto et
aY:
	Fn2582(m, Z)
	a = m.M
	N = 0
	goto h
eu:
	gz = Fn3314(m, Z, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, 0)) = gz
	if gz != 0 {
		goto aY
	}
	Fn2582(m, Z)
	a = m.M
	N = gt
	goto h
aX:
	gE = -1
	ne = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	gF = *(*int32)(unsafe.Add(a, uint32(b+844)))
	if gF < 0 {
		goto ev
	}
	gG = gF
ew:
	nf = *(*int32)(unsafe.Add(a, uint32(b+836)))
	gH = 0
	aO = Fn5795(m, jj, ne, gG, int32(uint32(nf)>>1)&4, gH)
	a = m.M
	if aO == gH {
		aa = gE
		goto k
	}
	ng = Fn9540(m, aO)
	a = m.M
	gI = Fn3314(m, aO, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+828))) = gI
	if gI != 0 {
		goto ex
	}
	Fn2582(m, aO)
	a = m.M
	aa = gE
	goto k
er:
	gB = *(*int32)(unsafe.Add(a, uint32(di)))
	nb = 0
	gC = *(*int32)(unsafe.Add(a, _consts[6]))
	gD = *(*int32)(unsafe.Add(a, uint32(b+764)))
	if !(gD < nb) {
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = gB
		*(*int32)(unsafe.Add(a, uint32(o))) = gD
		nc = Fn4454(m, gC, 16952452, o)
		a = m.M
		aa = bO
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gB
	nd = Fn4454(m, gC, 16952399, o+16)
	a = m.M
	aa = bO
	goto k
ev:
	gG = 6
	goto ew
ex:
	Fn2582(m, aO)
	a = m.M
	aa = 0
	goto k
cZ:
	gS = b + 860
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	if c != 0 {
		goto ey
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	aQ = -1
aZ:
	if aQ != -1 {
		goto ez
	}
	g5 = 0
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = *(*int32)(unsafe.Add(a, uint32(nC+88)))
	if g6 == g5 {
		g7 = g5
		goto eA
	}
	nD = *(*int32)(unsafe.Add(a, uint32(g6+4)))
	g7 = nD
eA:
	if g7 == 0 {
		goto a0
	}
	bT = -1
	g8 = 0
	nE = *(*int32)(unsafe.Add(a, _consts[6]))
	nF = *(*int32)(unsafe.Add(a, _consts[0]))
	g9 = *(*int32)(unsafe.Add(a, uint32(nF+88)))
	if g9 == g8 {
		ha = g8
		goto eB
	}
	nG = *(*int32)(unsafe.Add(a, uint32(g9+4)))
	ha = nG
eB:
	nH = Fn4470(m, ha, nE)
	a = m.M
	if nH == 0 {
		H = bT
		goto g
	}
	if e == 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = c
	nI = *(*int32)(unsafe.Add(a, _consts[6]))
	nJ = Fn4454(m, nI, 16952047, b+448)
	a = m.M
	H = bT
	goto g
c0:
	if e == 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bP
	ns = *(*int32)(unsafe.Add(a, _consts[6]))
	nt = Fn4454(m, ns, 16917264, b+496)
	a = m.M
	u = e
	goto c
c2:
	if dj == 0 {
		goto eE
	}
	if aP&64 != 0 {
		goto eF
	}
	gO = 28
eG:
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(c+gO))))
	j = nm
	goto y
c1:
	if dj == 0 {
		goto eH
	}
	if aP&64 != 0 {
		goto eI
	}
	gN = 28
eJ:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c+gN))))
	j = nj
	goto y
eH:
	nk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	j = nl
	goto y
eI:
	gN = 20
	goto eJ
eE:
	nn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	no = int32(*(*uint16)(unsafe.Add(a, uint32(nn))))
	j = no
	goto y
eF:
	gO = 20
	goto eG
c3:
	nq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	H = nr
	goto g
c4:
	gP = 20
	goto c5
eD:
	nu = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[6]))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(gR < nu) {
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = gR
		nv = Fn4454(m, gQ, 16917168, b+464)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bP
	nw = Fn4454(m, gQ, 16917076, b+480)
	a = m.M
	g = b
	goto b
a0:
	if e == 0 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 17038680
	nN = *(*int32)(unsafe.Add(a, _consts[9]))
	nO = Fn4454(m, nN, 16832983, b+400)
	a = m.M
a1:
	H = -1
	goto g
ez:
	if uint32(aQ) < 1114112 {
		H = aQ
		goto g
	}
	goto a0
ey:
	nx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx+84)))
	gT = ny & 16777216
	if gT != 0 {
		ab = c
		goto a2
	}
	gU = Fn509(m, c)
	a = m.M
	if gU != 0 {
		ab = gU
		goto a2
	}
	aQ = -1
	goto aZ
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if 15 < uint32(bQ) {
		goto eL
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	bS = nz * (1 - bQ&3)
O:
	if gT != 0 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g4
	if g4 != 0 {
		goto P
	}
	Fn2323(m, ab)
	a = m.M
P:
	aQ = bS
	goto aZ
eL:
	gV = 3
	gW = int32(uint32(bQ) >> (uint(gV) % 32))
	gX = bQ & gV
	gY = 1 - gX
	gZ = gW<<2 + ab
	nA = *(*int32)(unsafe.Add(a, uint32(gZ+8)))
	dk = nA
	dl = gZ + 4
	g0 = gW + -1
eM:
	if 4 <= uint32(dk) {
		goto Q
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dl)))
	bR = nB | dk<<30
	g1 = g0 + -1
	if 0 < g1 {
		dk = bR
		dl = dl + -4
		g0 = g1
		goto eM
	}
	if bR < 0 {
		goto eN
	}
	bS = bR * gY
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(gS))) = gY
	bS = -1
	goto O
eN:
	if uint32(gX) < 2 {
		goto Q
	}
	g2 = -2147483648
	if bR == g2 {
		bS = g2
		goto O
	}
	goto Q
eC:
	nK = 0
	hb = *(*int32)(unsafe.Add(a, _consts[6]))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(hc < nK) {
		*(*int32)(unsafe.Add(a, uint32(b)+420)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = hc
		nL = Fn4454(m, hb, 16951971, b+416)
		a = m.M
		H = bT
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = c
	nM = Fn4454(m, hb, 16951899, b+432)
	a = m.M
	H = bT
	goto g
eK:
	nP = 0
	hd = *(*int32)(unsafe.Add(a, _consts[9]))
	he = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(he < nP) {
		*(*int32)(unsafe.Add(a, uint32(b)+372)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = he
		nQ = Fn4454(m, hd, 16832924, b+368)
		a = m.M
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 17038680
	nR = Fn4454(m, hd, 16832869, b+384)
	a = m.M
	goto a1
ay:
	if uint32(j) < 1114112 {
		goto eO
	}
	nY = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, nZ, 17019090)
	a = m.M
	ac = nY
l:
	ay = ac
	goto x
az:
	dm = *(*int32)(unsafe.Add(a, uint32(b+796)))
	nW = *(*int32)(unsafe.Add(a, uint32(b+800)))
	switch nW + -1 {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dm+ax<<2))) = j
	dn = ax
a3:
	*(*int32)(unsafe.Add(a, uint32(b+812))) = dn + 1
	hg = 0
	goto c8
c7:
	nV = *(*int32)(unsafe.Add(a, uint32(b+812)))
	ax = nV
	goto az
eQ:
	*(*uint16)(unsafe.Add(a, uint32(dm+ax<<1))) = uint16(j)
	dn = ax
	goto a3
eP:
	*(*uint8)(unsafe.Add(a, uint32(dm+ax))) = uint8(j)
	nX = *(*int32)(unsafe.Add(a, uint32(b+812)))
	dn = nX
	goto a3
eO:
	if 255 < uint32(j) {
		goto eR
	}
	if uint32(j) < 128 {
		goto eS
	}
	hh = j<<5 + 19723380
eT:
	ac = hh
	goto l
eR:
	z = Fn3297(m, 1, j)
	a = m.M
	if z != 0 {
		goto eU
	}
	ac = 0
	goto l
eS:
	hh = j*24 + 19724404
	goto eT
eU:
	aR = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if aR&28 != 8 {
		goto eV
	}
	if aR&32 == 0 {
		goto eW
	}
	if aR&64 != 0 {
		goto eX
	}
	hi = 28
eY:
	*(*uint16)(unsafe.Add(a, uint32(z+hi))) = uint16(j)
	ac = z
	goto l
eV:
	if aR&32 == 0 {
		goto eZ
	}
	if aR&64 != 0 {
		goto e0
	}
	hj = 28
e1:
	*(*int32)(unsafe.Add(a, uint32(z+hj))) = j
	ac = z
	goto l
eW:
	n0 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*uint16)(unsafe.Add(a, uint32(n0))) = uint16(j)
	ac = z
	goto l
eX:
	hi = 20
	goto eY
eZ:
	n1 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = j
	ac = z
	goto l
e0:
	hj = 20
	goto e1
J:
	if 1114111 < uint32(d) {
		hk = 0
		goto e2
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[16]))))
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(ob<<8|d&127<<1)+uint32(_consts[17]))))
	hk = oc
e2:
	od = int32(*(*uint16)(unsafe.Add(a, uint32(hk<<4)+uint32(_consts[18]))))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+780))
	hl = oe + -1
	of = 0
	hm = *(*int32)(unsafe.Add(a, _consts[2]))
	if int32(uint32(od)>>10)&1 == of {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	og = Fn4454(m, hm, 16915435, b+240)
	a = m.M
	goto a
cX:
	if d == 39 {
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
		n5 = *(*int32)(unsafe.Add(a, uint32(b)+780))
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = n5 + -1
		n6 = *(*int32)(unsafe.Add(a, _consts[2]))
		n7 = Fn4454(m, n6, 16915623, b+192)
		a = m.M
		goto a
	}
	if uint32(d) < 32 {
		goto J
	}
	if d == 127 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+780))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = n8 + -1
	n9 = *(*int32)(unsafe.Add(a, _consts[2]))
	oa = Fn4454(m, n9, 16915521, b+208)
	a = m.M
	goto a
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f
	oh = Fn4454(m, hm, 16915356, b+224)
	a = m.M
	goto a
I:
	hQ = d + -97
	if 18 < uint32(hQ) {
		af = ad
		goto a4
	}
	if int32(1)<<(uint(hQ)%32)&393217 == 0 {
		af = ad
		goto a4
	}
	if ad < l {
		goto e4
	}
	hR = l
e5:
	if l < 0 {
		goto e6
	}
	hS = hR
e7:
	af = hS
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aS&32 == 0 {
		goto e8
	}
	if aS&64 != 0 {
		goto e9
	}
	hT = 28
fa:
	bV = i + hT
fb:
	bW = 0
	if hp == bW {
		goto fc
	}
	hU = 0
	k = af
	az = hU
	ag = P
	A = bW
	B = hU
B:
	if k <= y {
		I = y
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = k
	I = k
fd:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+804))
	hV = r & 1
	if hV != 0 {
		aA = Q
		goto a5
	}
	if az == 0 {
		goto fe
	}
	if uint32(O) < uint32(Q) {
		goto ff
	}
	hW = O
fg:
	if k < I+-1 {
		goto fh
	}
	hX = Q
fi:
	aA = hX
a5:
	if aS&64 != 0 {
		h4 = 127
		goto fj
	}
	h0 = 2
	h1 = int32(uint32(aS)>>(uint(h0)%32)) & 7
	if h1 == h0 {
		goto fk
	}
	h2 = 1114111
fl:
	if h1 == 1 {
		goto fm
	}
	h3 = h2
fn:
	h4 = h3
fj:
	if uint32(h4) <= uint32(aA) {
		dM = aA
		a0 = az
		ix = Q
		goto fo
	}
	h5 = 0
	dq = k + A
	oA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if dq != oA {
		goto fp
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if h6&64 == 0 {
		goto fq
	}
	v = 127
e:
	if uint32(v) < uint32(aA) {
		goto fr
	}
	iw = v
fs:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+804))
	dM = iw
	a0 = ag
	ix = oQ
fo:
	b8 = I + a0&base.B2i32(k == I)
	if uint32(ix) < uint32(dM) {
		goto ft
	}
	if b8 == 0 {
		b9 = a0
		goto t
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+808))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+812))
	if oR-oS < b8 {
		goto a6
	}
	b9 = a0
	goto t
cU:
	hq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if hq&64 != 0 {
		do = 127
		goto fu
	}
	hr = 2
	hs = int32(uint32(hq)>>(uint(hr)%32)) & 7
	if hs == hr {
		goto fv
	}
	ht = 1114111
fw:
	if hs == 1 {
		goto fx
	}
	hu = ht
fy:
	do = hu
fu:
	oj = *(*int32)(unsafe.Add(a, uint32(b+804)))
	if uint32(oj) < uint32(do) {
		goto fz
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b+808)))
	hv = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if ae <= ok-hv {
		hM = hv
		goto a7
	}
fz:
	ol = *(*int32)(unsafe.Add(a, uint32(h)))
	if ol != 0 {
		goto a8
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(b+824))))
	if om != 0 {
		goto a8
	}
	on = 1
	*(*uint8)(unsafe.Add(a, uint32(b+825))) = uint8(on)
	hw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hw {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hw + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	hx = i + 16
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hy&64 != 0 {
		hD = 127
		goto fB
	}
	hz = 2
	hA = int32(uint32(hy)>>(uint(hz)%32)) & 7
	if hA == hz {
		goto fC
	}
	hB = 1114111
fD:
	if hA == 1 {
		goto fE
	}
	hC = hB
fF:
	hD = hC
fB:
	*(*int32)(unsafe.Add(a, uint32(b+804))) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hE&32 == 0 {
		goto fG
	}
	if hE&64 != 0 {
		goto fH
	}
	hF = 28
fI:
	hG = i + hF
fJ:
	*(*int32)(unsafe.Add(a, uint32(b+796))) = hG
	hH = 0
	op = int32(*(*uint8)(unsafe.Add(a, uint32(b+825))))
	if op != 0 {
		hI = hH
		hJ = hH
		goto fK
	}
	oq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hI = int32(uint32(oq)>>2) & 7
	hJ = ae
fK:
	*(*int32)(unsafe.Add(a, uint32(b+808))) = hJ
	*(*int32)(unsafe.Add(a, uint32(b+800))) = hI
	hK = b + 812
	or = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = or + ae
	dp = 0
	goto aw
fv:
	ht = 65535
	goto fw
fx:
	hu = 255
	goto fy
a9:
	dp = hP
	goto aw
a7:
	hN = 0
	ou = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn3299(m, ou, hM, i, hN, ae)
	a = m.M
	hO = b + 812
	ov = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ov + ae
	hP = hN
	goto a9
a8:
	hL = -1
	os = Fn3247(m, h, ae, do)
	a = m.M
	if os == hL {
		hP = hL
		goto a9
	}
	ot = *(*int32)(unsafe.Add(a, uint32(b+812)))
	hM = ot
	goto a7
fC:
	hB = 65535
	goto fD
fE:
	hC = 255
	goto fF
fG:
	oo = *(*int32)(unsafe.Add(a, uint32(i+28)))
	hG = oo
	goto fJ
fH:
	hF = 20
	goto fI
e4:
	hR = ad
	goto e5
e6:
	hS = ad
	goto e7
e8:
	ow = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bV = ow
	goto fb
e9:
	hT = 20
	goto fa
fc:
	switch int32(uint32(aS)>>2)&7 + -1 {
	case 0:
		goto fL
	case 1:
		goto fM
	default:
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = oz
ba:
	switch bX + -43 {
	case 0, 2:
		goto fN
	default:
	}
	if r&2 == 0 {
		goto fO
	}
	k = af
	az = P
	ag = P
	A = bW
	B = 43
	goto B
fM:
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	bX = oy
	goto ba
fL:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bX = ox
	goto ba
fN:
	k = af + -1
	az = P
	ag = P
	A = 1
	B = bX
	goto B
fO:
	if r&4 != 0 {
		k = af
		az = P
		ag = P
		A = bW
		B = 32
		goto B
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = aT
	k = af
	az = aT
	ag = aT
	A = aT
	B = aT
	goto B
fe:
	if uint32(O) < uint32(Q) {
		goto fP
	}
	hY = O
fQ:
	if k < I {
		goto fR
	}
	hZ = Q
fS:
	aA = hZ
	goto a5
ff:
	hW = Q
	goto fg
fh:
	hX = hW
	goto fi
fP:
	hY = Q
	goto fQ
fR:
	hZ = hY
	goto fS
fk:
	h2 = 65535
	goto fl
fm:
	h3 = 255
	goto fn
fp:
	if h5 != dq {
		goto fT
	}
	v = 127
	goto e
fq:
	h7 = 2
	h8 = int32(uint32(h6)>>(uint(h7)%32)) & 7
	if h8 == h7 {
		goto fU
	}
	h9 = 1114111
fV:
	if h8 == 1 {
		goto fW
	}
	ia = h9
fX:
	v = ia
	goto e
fU:
	h9 = 65535
	goto fV
fW:
	ia = 255
	goto fX
fT:
	dr = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if dr&64 != 0 {
		v = 127
		goto e
	}
	ib = i + 28
	ds = int32(uint32(dr)>>2) & 7
	if dr&32 != 0 {
		dt = ib
		goto fY
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ib)))
	dt = oB
fY:
	du = ds * h5
	J = dt + du
	dv = ds * dq
	ah = dt + dv
	switch ds + -1 {
	default:
	case 1:
		goto fZ
	case 2:
		goto f0
	case 3:
		goto f1
	}
	aU = J
f2:
	if uint32(aU) < uint32(ah) {
		goto f3
	}
	v = 127
	goto e
d:
	v = C
	goto e
fZ:
	b2 = J + (dv-du)&-8
	if uint32(J) < uint32(b2) {
		goto f4
	}
	aY = 127
	aZ = J
	b5 = -128
R:
	if uint32(ah) <= uint32(aZ) {
		C = aY
		goto d
	}
	ir = aY
	dJ = aZ
	b6 = b5
f5:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	if b6&is == 0 {
		dL = ir
		iu = b6
		goto bb
	}
	dK = b6
f6:
	if dK != -128 {
		goto f7
	}
	it = 255
	b7 = -256
f8:
	if b7&is == 0 {
		dL = it
		iu = b7
		goto bb
	}
	dK = b7
	goto f6
f1:
	id = J + (dv-du)&-16
	if uint32(J) < uint32(id) {
		goto f9
	}
	dz = 127
	dA = J
	ih = -128
ga:
	if uint32(ah) <= uint32(dA) {
		C = dz
		goto d
	}
	ii = dz
	dB = dA
	b0 = ih
gb:
	ij = *(*int32)(unsafe.Add(a, uint32(dB)))
	if ij&b0 == 0 {
		dD = ii
		il = b0
		goto bc
	}
	dC = b0
gc:
	if dC != -128 {
		goto gd
	}
	ik = 255
	b1 = -256
ge:
	if b1&ij == 0 {
		dD = ik
		il = b1
		goto bc
	}
	dC = b1
	goto gc
f0:
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	if aU&3 == 0 {
		goto gf
	}
	dw = aU
gg:
	oD = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	if -1 < oD {
		aU = dw + 1
		goto f2
	}
	C = 255
	goto d
gf:
	aV = aU
gh:
	ic = aV + 4
	if uint32(ah) < uint32(ic) {
		goto gi
	}
	oC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if oC&-2139062144 == 0 {
		aV = ic
		goto gh
	}
	v = 255
	goto e
gi:
	if aV != ah {
		dw = aV
		goto gg
	}
	v = 127
	goto e
f9:
	ie = 127
	aB = J
	aW = -128
gj:
	oE = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	oF = *(*int32)(unsafe.Add(a, uint32(aB)))
	oG = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	oH = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dx = oE | oF | oG | oH
	if dx&aW == 0 {
		bY = ie
		bZ = aW
		goto bd
	}
	ig = 1114111
	if aW == -128 {
		goto gk
	}
	if aW == -65536 {
		C = ig
		goto d
	}
gl:
	if 65536 <= uint32(dx) {
		C = ig
		goto d
	}
	bY = 65535
	bZ = -65536
bd:
	dy = aB + 16
	if uint32(dy) < uint32(id) {
		ie = bY
		aB = dy
		aW = bZ
		goto gj
	}
	dz = bY
	dA = dy
	ih = bZ
	goto ga
gk:
	if 256 <= uint32(dx) {
		goto gl
	}
	bY = 255
	bZ = -256
	goto bd
bc:
	im = dB + 4
	if uint32(ah) <= uint32(im) {
		C = dD
		goto d
	}
	ii = dD
	dB = im
	b0 = il
	goto gb
gm:
	C = 1114111
	goto d
gd:
	if dC == -65536 {
		goto gm
	}
	ik = 65535
	b1 = -65536
	goto ge
f4:
	in = 127
	s = J
	aX = -128
gn:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(s+4))))
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	io = oI | oJ | oK | oL
	if io&aX&65535 == 0 {
		b3 = in
		dH = s
		b4 = aX
		goto S
	}
	if aX == -128 {
		goto gp
	}
	if aX != -256 {
		goto gq
	}
	v = 65535
	goto e
gr:
	aY = b3
	aZ = dI
	b5 = b4
	goto R
S:
	dI = dH + 8
	if uint32(dI) < uint32(b2) {
		in = b3
		s = dI
		aX = b4
		goto gn
	}
	goto gr
gs:
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(s+10))))
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(s+8))))
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(s+12))))
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(s+14))))
	if 256 <= uint32(oM|oN|oO|oP) {
		C = dE
		goto d
	}
	b3 = 255
	dH = dF
	b4 = -256
	goto S
gq:
	ip = 65535
	iq = -65536
	dG = s + 8
	if uint32(b2) <= uint32(dG) {
		aY = ip
		aZ = dG
		b5 = iq
		goto R
	}
	b3 = ip
	dH = dG
	b4 = iq
	goto S
gp:
	dE = 65535
	if 256 <= uint32(io&dE) {
		C = dE
		goto d
	}
	dF = s + 8
	if uint32(dF) < uint32(b2) {
		goto gs
	}
	aY = 255
	aZ = dF
	b5 = -256
	goto R
gt:
	C = dL
	goto d
bb:
	iv = dJ + 2
	if uint32(iv) < uint32(ah) {
		ir = dL
		dJ = iv
		b6 = iu
		goto f5
	}
	goto gt
gu:
	v = 65535
	goto e
f7:
	if dK == -256 {
		goto gu
	}
	it = 65535
	b7 = -65536
	goto f8
fr:
	iw = aA
	goto fs
a6:
	oT = Fn3247(m, h, b8, dM)
	a = m.M
	if oT != -1 {
		b9 = ag
		goto t
	}
	cb = 1
	goto s
ft:
	if b8 == 0 {
		b9 = a0
		goto t
	}
	goto a6
cR:
	iy = 1
	goto cS
cs:
	*(*uint16)(unsafe.Add(a, uint32(dN+a1<<1))) = uint16(B)
	dO = a1
	goto ao
cr:
	*(*uint8)(unsafe.Add(a, uint32(dN+a1))) = uint8(B)
	oX = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dO = oX
	goto ao
cw:
	o2 = 48
	*(*uint16)(unsafe.Add(a, uint32(a3+a2<<1))) = uint16(o2)
	a4 = a2
	a5 = a3
	goto ap
cv:
	oZ = 48
	*(*uint8)(unsafe.Add(a, uint32(a3+a2))) = uint8(oZ)
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+796))
	a4 = o0
	a5 = o1
	goto ap
cy:
	*(*uint16)(unsafe.Add(a, uint32(a5+dP<<1))) = uint16(d)
	dQ = a4
	goto aq
cx:
	*(*uint8)(unsafe.Add(a, uint32(a5+dP))) = uint8(d)
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dQ = o4
	goto aq
cz:
	dR = iD
	goto cA
cC:
	iI = 2
	dV = dS + aj<<(uint(iI)%32)
	iJ = dV + a6<<(uint(iI)%32)
	if uint32(iJ) <= uint32(dV) {
		a7 = aj
		goto u
	}
	dW = dV
gv:
	*(*int32)(unsafe.Add(a, uint32(dW))) = O
	iK = dW + 4
	if uint32(iK) < uint32(iJ) {
		dW = iK
		goto gv
	}
	a7 = aj
	goto u
cB:
	iF = 1
	dT = dS + aj<<(uint(iF)%32)
	iG = dT + a6<<(uint(iF)%32)
	if uint32(iG) <= uint32(dT) {
		a7 = aj
		goto u
	}
	dU = dT
gw:
	*(*uint16)(unsafe.Add(a, uint32(dU))) = uint16(O)
	iH = dU + 2
	if uint32(iH) < uint32(iG) {
		dU = iH
		goto gw
	}
	a7 = aj
	goto u
cG:
	*(*uint16)(unsafe.Add(a, uint32(dX+a8<<1))) = uint16(B)
	dY = a8
	goto as
cF:
	*(*uint8)(unsafe.Add(a, uint32(dX+a8))) = uint8(B)
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dY = o8
	goto as
cJ:
	pd = 48
	*(*uint16)(unsafe.Add(a, uint32(ba+a9<<1))) = uint16(pd)
	bb = ba
	bc = a9
	goto at
cI:
	pa = 48
	*(*uint8)(unsafe.Add(a, uint32(ba+a9))) = uint8(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(b)+812))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+796))
	bb = pc
	bc = pb
	goto at
cL:
	*(*uint16)(unsafe.Add(a, uint32(bb+dZ<<1))) = uint16(d)
	d0 = bc
	goto au
cK:
	*(*uint8)(unsafe.Add(a, uint32(bb+dZ))) = uint8(d)
	pf = *(*int32)(unsafe.Add(a, uint32(b)+812))
	d0 = pf
	goto au
cO:
	iQ = 2
	d4 = d1 + ak<<(uint(iQ)%32)
	iR = d4 + be<<(uint(iQ)%32)
	if uint32(iR) <= uint32(d4) {
		bf = ak
		goto w
	}
	d5 = d4
gx:
	*(*int32)(unsafe.Add(a, uint32(d5))) = 32
	iS = d5 + 4
	if uint32(iS) < uint32(iR) {
		d5 = iS
		goto gx
	}
	bf = ak
	goto w
cN:
	iN = 1
	d2 = d1 + ak<<(uint(iN)%32)
	iO = d2 + be<<(uint(iN)%32)
	if uint32(iO) <= uint32(d2) {
		bf = ak
		goto w
	}
	d3 = d2
gy:
	pm = 32
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(pm)
	iP = d3 + 2
	if uint32(iP) < uint32(iO) {
		d3 = iP
		goto gy
	}
	bf = ak
	goto w
al:
	if e == 0 {
		goto m
	}
	iV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iV {
		goto m
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iW
	if iW != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
	goto m
by:
	i3 = cc
	goto bz
bA:
	i4 = 1
	goto bB
bE:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = jd
	py = int32(*(*uint8)(unsafe.Add(a, uint32(h+33))))
	if py != jd {
		ce = w
		goto F
	}
	pz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if pz != d9 {
		goto gz
	}
	jh = w
gA:
	pA = Fn3295(m, jh)
	a = m.M
	ce = pA
	goto F
gz:
	je = Fn3296(m, w, d9)
	a = m.M
	if je != 0 {
		jh = je
		goto gA
	}
	jf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jf {
		goto be
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jg
	if jg != 0 {
		goto be
	}
	Fn2323(m, w)
	a = m.M
be:
	ce = 0
	goto F
}
func Fn3822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b0, b1, ft, s, Y, b2, fu, bj, b3, fv, fw, fx, fy, fz, bL, fA int32
	var fB, b4, fC, fD, bk, fE, h, b5, G, b6, fF, fG, b7, b8, fH, Z int32
	var fI, fJ, b9, ca, fK, aa, fL, fM, cb, cc, fN, ab, fO, fP, cd, ce int32
	var fQ, ac, fR, fS, cf, cg, ch, H, ci, fT, fU, cj, ck, fV, ad, fW int32
	var fX, cl, cm, bl, fY, i, cn, I, co, fZ, f0, cp, cq, f1, ae, f2 int32
	var f3, cr, cs, f4, af, f5, f6, ct, cu, f7, ag, f8, f9, cv, cw, ga int32
	var ah, gb, gc, cx, cy, cz, J, cA, gd, ge, cB, cC, gf, ai, gg, gh int32
	var cD, cE, bm, gi, j, cF, K, cG, gj, gk, cH, cI, gl, aj, gm, gn int32
	var cJ, cK, gp, ak, gq, gr, cL, cM, gs, al, gt, gu, cN, cO, gv, am int32
	var gw, gx, cP, cQ, gy, an, gz, gA, cR, cS, bn, gB, S, gC, ao, gD int32
	var gE, cT, cU, bo, gF, T, gG, ap, gH, gI, cV, cW, bp, gJ, z, gK int32
	var aq, gL, gM, cX, cY, gN, ar, gO, gP, cZ, c0, c1, L, c2, gQ, gR int32
	var c3, c4, bq, gS, u, gT, as, gU, gV, c5, c6, gW, at, gX, gY, c7 int32
	var c8, gZ, au, g0, g1, c9, da, br, g2, v, g3, av, g4, g5, db, dc int32
	var g6, bM, dd, bN, de, bO, df, bP, dg, bQ, dh, bR, di, bS, dj, bT int32
	var dk, bU, dl, bV, dm, bW, dn, bX, do, bY, dp, t, w, k, g7, g8 int32
	var dq, dr, g9, aw, ha, hb, ds, dt, bs, hc, o, hd, ax, he, hf, du int32
	var dv, hg, ay, hh, hi, dw, dx, hj, az, hk, hl, dy, dz, hm, aA, hn int32
	var ho, dA, dB, bt, hp, l, hq, aB, hr, hs, dC, dD, ht, aC, hu, hv int32
	var dE, dF, hw, aD, hx, hy, dG, dH, hz, aE, hA, hB, dI, dJ, dK, N int32
	var dL, hC, hD, dM, dN, bu, hE, n, hF, aF, hG, hH, dO, dP, hI, aG int32
	var hJ, hK, dQ, dR, hL, aH, hM, hN, dS, dT, hO, aI, hP, hQ, dU, dV int32
	var dW, O, dX, hR, hS, dY, dZ, bv, hT, x, hU, aJ, hV, hW, d0, d1 int32
	var hX, aK, hY, hZ, d2, d3, h0, aL, h1, h2, d4, d5, bw, h3, y, h4 int32
	var aM, h5, h6, d6, d7, h7, aN, h8, h9, d8, d9, ia, aO, ib, ic, ea int32
	var eb, bx, id, A, ie, aP, ig, ih, ec, ed, ii, aQ, ij, ik, ee, ef int32
	var eg, P, eh, il, im, ei, ej, by, in, B, io, aR, ip, iq, ek, el int32
	var ir, aS, is, it, em, en, eo, Q, ep, iu, iv, eq, er, bz, iw, C int32
	var ix, aT, iy, iz, es, et, iA, aU, iB, iC, eu, ev, bA, iD, D, iE int32
	var aV, iF, iG, ew, ex, iH, aW, iI, iJ, ey, ez, bB, iK, p, iL, aX int32
	var iM, iN, eA, eB, iO, aY, iP, iQ, eC, eD, iR, aZ, iS, iT, eE, eF int32
	var iU, a0, iV, iW, eG, eH, bC, iX, q, iY, a1, iZ, i0, eI, eJ, i1 int32
	var a2, i2, i3, eK, eL, i4, a3, i5, i6, eM, eN, i7, a4, i8, i9, eO int32
	var eP, bD, ja, E, jb, a5, jc, jd, eQ, eR, je, a6, jf, jg, eS, eT int32
	var bE, jh, F, ji, a7, jj, jk, eU, eV, jl, a8, jm, jn, eW, eX, bF int32
	var jo, r, eY, R, eZ, jp, jq, e0, e1, jr, a9, js, jt, e2, e3, ju int32
	var ba, jv, jw, e4, e5, jx, bb, jy, jz, e6, e7, bG, jA, U, jB, bc int32
	var jC, jD, e8, e9, bH, jE, V, jF, bd, jG, jH, fa, fb, bI, jI, W int32
	var jJ, be, jK, jL, fc, fd, f, g, bZ, jM, fe, bJ, jN, ff, bK, jO int32
	var fg, e, jP, bf, jQ, jR, fh, fi, jS, bg, jT, jU, fj, fk, jV, bh int32
	var jW, jX, fl, fm, jY, bi, jZ, j0, fn, fo, b, c, d, fp, fq, X int32
	var fr, fs int32
	_, _ = fy, fC
	if l1 == 0 {
		return 19619644
	}
	b0 = 16855291
	b1 = 0
	ft = m.G0
	s = ft - 112
	m.G0 = s
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y+788)))
	if uint32(b2) <= uint32(s) {
		bL = b1
		goto i
	}
	if uint32(s) < uint32(b2+-16384) {
		bL = b1
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Y+792)))
	if uint32(s) < uint32(fu) {
		goto aq
	}
	bj = Y + 44
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if b3 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 1
	fv = *(*int32)(unsafe.Add(a, uint32(Y+784)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b0
	fw = base.I32_div_s(fv-s, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, _consts[19]))
	fy = Fn4459(m, Y, fx, 16832682, s+16)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + -1
ar:
	bL = base.B2i32(b3 == 0)
i:
	m.G0 = s + 112
	if bL != 0 {
		return 0
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch fD + -1 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	case 11:
		goto aD
	case 12:
		goto aE
	case 13:
		goto aF
	case 14:
		goto aG
	case 15:
		goto aH
	case 16:
		goto aI
	case 17:
		goto aJ
	case 18:
		goto aK
	case 19:
		goto aL
	case 20:
		goto aM
	case 21:
		goto aN
	case 22:
		goto aO
	case 23:
		goto aP
	case 24:
		goto aQ
	case 25:
		goto aR
	case 26:
		goto aS
	case 27:
		goto aT
	default:
		e = 0
	}
c:
	jP = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bf = Fn1784(m, jP)
	a = m.M
	if bf != 0 {
		goto aU
	}
	b = e
a:
	X = b
g:
	if X == 0 {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fr {
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fs
	if fs != 0 {
		goto h
	}
	Fn2323(m, X)
	a = m.M
h:
	return 0
aq:
	fA = *(*int32)(unsafe.Add(a, uint32(Y+784)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b0
	fB = base.I32_div_s(fA-s, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	b4 = s + 32
	fC = Fn9512(m, b4, 80, 16832638, s)
	a = m.M
	Fn5245(m, 16868904, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		X = c
		goto g
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		X = c
		goto g
	}
	Fn2323(m, d)
	a = m.M
	X = c
	goto g
aR:
	bK = 0
	jO = *(*int32)(unsafe.Add(a, uint32(l0+432)))
	fg = Fn2865(m, jO, bK, bK)
	a = m.M
	if fg == bK {
		b = bK
		goto a
	}
	e = fg
	goto c
aT:
	bJ = 0
	jN = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	ff = Fn2865(m, jN, bJ, bJ)
	a = m.M
	if ff == bJ {
		b = bJ
		goto a
	}
	e = ff
	goto c
aS:
	bZ = 0
	jM = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	fe = Fn2865(m, jM, bZ, bZ)
	a = m.M
	if fe != 0 {
		e = fe
		goto c
	}
	b = bZ
	goto a
d:
	Fn2323(m, g)
	a = m.M
	e = f
	goto c
aQ:
	bI = 0
	jI = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	W = Fn2865(m, jI, bI, bI)
	a = m.M
	if W == bI {
		b = bI
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	be = Fn3825(m, l0, jJ)
	a = m.M
	if be != 0 {
		goto aV
	}
	b = W
	goto a
aP:
	bH = 0
	jE = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	V = Fn2865(m, jE, bH, bH)
	a = m.M
	if V == bH {
		b = bH
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bd = Fn3824(m, l0, jF, 1599)
	a = m.M
	if bd != 0 {
		goto aW
	}
	b = V
	goto a
aO:
	bG = 0
	jA = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	U = Fn2865(m, jA, bG, bG)
	a = m.M
	if U == bG {
		b = bG
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = Fn3824(m, l0, jB, 1599)
	a = m.M
	if bc != 0 {
		goto aX
	}
	b = U
	goto a
aN:
	bF = 0
	jo = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	r = Fn2865(m, jo, bF, bF)
	a = m.M
	if r == bF {
		b = bF
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if eY != 0 {
		goto aY
	}
	R = 19619644
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eZ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eZ + 1
a0:
	jp = *(*int32)(unsafe.Add(a, uint32(l0+844)))
	jq = Fn2355(m, r, jp, R)
	a = m.M
	if jq == -1 {
		c = r
		d = R
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e0 {
		goto j
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e1
	if e1 != 0 {
		goto j
	}
	Fn2323(m, R)
	a = m.M
j:
	jr = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a9 = Fn3824(m, l0, jr, 1598)
	a = m.M
	if a9 != 0 {
		goto a1
	}
	b = r
	goto a
aM:
	bE = 0
	jh = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	F = Fn2865(m, jh, bE, bE)
	a = m.M
	if F == bE {
		b = bE
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a7 = Fn3824(m, l0, ji, 1598)
	a = m.M
	if a7 != 0 {
		goto a2
	}
	b = F
	goto a
aL:
	bD = 0
	ja = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	E = Fn2865(m, ja, bD, bD)
	a = m.M
	if E == bD {
		b = bD
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a5 = Fn3825(m, l0, jb)
	a = m.M
	if a5 != 0 {
		goto a3
	}
	b = E
	goto a
aK:
	bC = 0
	iX = *(*int32)(unsafe.Add(a, uint32(l0+500)))
	q = Fn2865(m, iX, bC, bC)
	a = m.M
	if q == bC {
		b = bC
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = Fn3824(m, l0, iY, 1591)
	a = m.M
	if a1 != 0 {
		goto a4
	}
	b = q
	goto a
aJ:
	bB = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l0+504)))
	p = Fn2865(m, iK, bB, bB)
	a = m.M
	if p == bB {
		b = bB
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = Fn3824(m, l0, iL, 1591)
	a = m.M
	if aX != 0 {
		goto a5
	}
	b = p
	goto a
aI:
	bA = 0
	iD = *(*int32)(unsafe.Add(a, uint32(l0+452)))
	D = Fn2865(m, iD, bA, bA)
	a = m.M
	if D == bA {
		b = bA
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aV = Fn3825(m, l0, iE)
	a = m.M
	if aV != 0 {
		goto a6
	}
	b = D
	goto a
aH:
	bz = 0
	iw = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	C = Fn2865(m, iw, bz, bz)
	a = m.M
	if C == bz {
		b = bz
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aT = Fn3825(m, l0, ix)
	a = m.M
	if aT != 0 {
		goto a7
	}
	b = C
	goto a
aG:
	by = 0
	in = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = Fn2865(m, in, by, by)
	a = m.M
	if B == by {
		b = by
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aR = Fn3824(m, l0, io, 1595)
	a = m.M
	if aR != 0 {
		goto a8
	}
	b = B
	goto a
aF:
	bx = 0
	id = *(*int32)(unsafe.Add(a, uint32(l0+552)))
	A = Fn2865(m, id, bx, bx)
	a = m.M
	if A == bx {
		b = bx
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = Fn3824(m, l0, ie, 1595)
	a = m.M
	if aP != 0 {
		goto a9
	}
	b = A
	goto a
aE:
	bw = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	y = Fn2865(m, h3, bw, bw)
	a = m.M
	if y == bw {
		b = bw
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aM = Fn3825(m, l0, h4)
	a = m.M
	if aM != 0 {
		goto ba
	}
	b = y
	goto a
aD:
	bv = 0
	hT = *(*int32)(unsafe.Add(a, uint32(l0+548)))
	x = Fn2865(m, hT, bv, bv)
	a = m.M
	if x == bv {
		b = bv
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = Fn3825(m, l0, hU)
	a = m.M
	if aJ != 0 {
		goto bb
	}
	b = x
	goto a
aC:
	bu = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	n = Fn2865(m, hE, bu, bu)
	a = m.M
	if n == bu {
		b = bu
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aF = Fn3825(m, l0, hF)
	a = m.M
	if aF != 0 {
		goto bc
	}
	b = n
	goto a
aB:
	bt = 0
	hp = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	l = Fn2865(m, hp, bt, bt)
	a = m.M
	if l == bt {
		b = bt
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = Fn3825(m, l0, hq)
	a = m.M
	if aB != 0 {
		goto bd
	}
	b = l
	goto a
aA:
	bs = 0
	hc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	o = Fn2865(m, hc, bs, bs)
	a = m.M
	if o == bs {
		b = bs
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ax = Fn3825(m, l0, hd)
	a = m.M
	if ax != 0 {
		goto be
	}
	b = o
	goto a
az:
	br = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	v = Fn2865(m, g2, br, br)
	a = m.M
	if v == br {
		b = br
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = Fn3825(m, l0, g3)
	a = m.M
	if av != 0 {
		goto bf
	}
	b = v
	goto a
ay:
	bq = 0
	gS = *(*int32)(unsafe.Add(a, uint32(l0+512)))
	u = Fn2865(m, gS, bq, bq)
	a = m.M
	if u == bq {
		b = bq
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = Fn3825(m, l0, gT)
	a = m.M
	if as != 0 {
		goto bg
	}
	b = u
	goto a
ax:
	bp = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	z = Fn2865(m, gJ, bp, bp)
	a = m.M
	if z == bp {
		b = bp
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = Fn3824(m, l0, gK, 1592)
	a = m.M
	if aq != 0 {
		goto bh
	}
	b = z
	goto a
aw:
	bo = 0
	gF = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	T = Fn2865(m, gF, bo, bo)
	a = m.M
	if T == bo {
		b = bo
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = Fn3824(m, l0, gG, 1592)
	a = m.M
	if ap != 0 {
		goto bi
	}
	b = T
	goto a
av:
	bn = 0
	gB = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	S = Fn2865(m, gB, bn, bn)
	a = m.M
	if S == bn {
		b = bn
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ao = Fn3825(m, l0, gC)
	a = m.M
	if ao != 0 {
		goto bj
	}
	b = S
	goto a
au:
	bm = 0
	gi = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	j = Fn2865(m, gi, bm, bm)
	a = m.M
	if j == bm {
		b = bm
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cF != 0 {
		goto bk
	}
	K = 19619644
bl:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cG + 1
bm:
	gj = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	gk = Fn2355(m, j, gj, K)
	a = m.M
	if gk == -1 {
		c = j
		d = K
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cI
	if cI != 0 {
		goto k
	}
	Fn2323(m, K)
	a = m.M
k:
	gl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = Fn3824(m, l0, gl, 1592)
	a = m.M
	if aj != 0 {
		goto bn
	}
	b = j
	goto a
at:
	bl = 0
	fY = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i = Fn2865(m, fY, bl, bl)
	a = m.M
	if i == bl {
		b = bl
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cn != 0 {
		goto bo
	}
	I = 19619644
bp:
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = co + 1
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	f0 = Fn2355(m, i, fZ, I)
	a = m.M
	if f0 == -1 {
		c = i
		d = I
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto l
	}
	Fn2323(m, I)
	a = m.M
l:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = Fn3849(m, l0, f1)
	a = m.M
	if ae != 0 {
		goto br
	}
	b = i
	goto a
as:
	bk = 0
	fE = *(*int32)(unsafe.Add(a, uint32(l0+184)))
	h = Fn2865(m, fE, bk, bk)
	a = m.M
	if h == bk {
		b = bk
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b5 != 0 {
		goto bs
	}
	G = 19619644
bt:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b6 + 1
bu:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	fG = Fn2355(m, h, fF, G)
	a = m.M
	if fG == -1 {
		c = h
		d = G
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto m
	}
	Fn2323(m, G)
	a = m.M
m:
	fH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Z = Fn3849(m, l0, fH)
	a = m.M
	if Z != 0 {
		goto bv
	}
	b = h
	goto a
bs:
	G = b5
	goto bt
bv:
	fI = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	fJ = Fn2355(m, h, fI, Z)
	a = m.M
	if fJ == -1 {
		c = h
		d = Z
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto n
	}
	Fn2323(m, Z)
	a = m.M
n:
	fK = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aa = Fn3824(m, l0, fK, 1591)
	a = m.M
	if aa == 0 {
		b = h
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	fM = Fn2355(m, h, fL, aa)
	a = m.M
	if fM == -1 {
		c = h
		d = aa
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto o
	}
	Fn2323(m, aa)
	a = m.M
o:
	fN = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ab = Fn3824(m, l0, fN, 1592)
	a = m.M
	if ab == 0 {
		b = h
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	fP = Fn2355(m, h, fO, ab)
	a = m.M
	if fP == -1 {
		c = h
		d = ab
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto p
	}
	Fn2323(m, ab)
	a = m.M
p:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = Fn3825(m, l0, fQ)
	a = m.M
	if ac == 0 {
		b = h
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0+904)))
	fS = Fn2355(m, h, fR, ac)
	a = m.M
	if fS == -1 {
		c = h
		d = ac
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto q
	}
	Fn2323(m, ac)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ch != 0 {
		goto bw
	}
	H = 19619644
bx:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ci + 1
by:
	fT = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	fU = Fn2355(m, h, fT, H)
	a = m.M
	if fU == -1 {
		c = h
		d = H
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ck
	if ck != 0 {
		goto r
	}
	Fn2323(m, H)
	a = m.M
r:
	fV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ad = Fn3824(m, l0, fV, 1593)
	a = m.M
	if ad != 0 {
		goto bz
	}
	b = h
	goto a
bw:
	H = ch
	goto bx
bz:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	fX = Fn2355(m, h, fW, ad)
	a = m.M
	if fX == -1 {
		c = h
		d = ad
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		e = h
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm == 0 {
		f = h
		g = ad
		goto d
	}
	e = h
	goto c
bo:
	I = cn
	goto bp
br:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	f3 = Fn2355(m, i, f2, ae)
	a = m.M
	if f3 == -1 {
		c = i
		d = ae
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto s
	}
	Fn2323(m, ae)
	a = m.M
s:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	af = Fn3824(m, l0, f4, 1591)
	a = m.M
	if af == 0 {
		b = i
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	f6 = Fn2355(m, i, f5, af)
	a = m.M
	if f6 == -1 {
		c = i
		d = af
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto t
	}
	Fn2323(m, af)
	a = m.M
t:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ag = Fn3824(m, l0, f7, 1592)
	a = m.M
	if ag == 0 {
		b = i
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	f9 = Fn2355(m, i, f8, ag)
	a = m.M
	if f9 == -1 {
		c = i
		d = ag
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		goto u
	}
	Fn2323(m, ag)
	a = m.M
u:
	ga = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ah = Fn3825(m, l0, ga)
	a = m.M
	if ah == 0 {
		b = i
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0+904)))
	gc = Fn2355(m, i, gb, ah)
	a = m.M
	if gc == -1 {
		c = i
		d = ah
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto v
	}
	Fn2323(m, ah)
	a = m.M
v:
	cz = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cz != 0 {
		goto bA
	}
	J = 19619644
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
bC:
	gd = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	ge = Fn2355(m, i, gd, J)
	a = m.M
	if ge == -1 {
		c = i
		d = J
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto w
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto w
	}
	Fn2323(m, J)
	a = m.M
w:
	gf = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ai = Fn3824(m, l0, gf, 1593)
	a = m.M
	if ai != 0 {
		goto bD
	}
	b = i
	goto a
bA:
	J = cz
	goto bB
bD:
	gg = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	gh = Fn2355(m, i, gg, ai)
	a = m.M
	if gh == -1 {
		c = i
		d = ai
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		e = i
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE == 0 {
		f = i
		g = ai
		goto d
	}
	e = i
	goto c
bk:
	K = cF
	goto bl
bn:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+632)))
	gn = Fn2355(m, j, gm, aj)
	a = m.M
	if gn == -1 {
		c = j
		d = aj
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		goto x
	}
	Fn2323(m, aj)
	a = m.M
x:
	gp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ak = Fn3824(m, l0, gp, 1594)
	a = m.M
	if ak == 0 {
		b = j
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	gr = Fn2355(m, j, gq, ak)
	a = m.M
	if gr == -1 {
		c = j
		d = ak
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM
	if cM != 0 {
		goto y
	}
	Fn2323(m, ak)
	a = m.M
y:
	gs = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	al = Fn3824(m, l0, gs, 1591)
	a = m.M
	if al == 0 {
		b = j
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	gu = Fn2355(m, j, gt, al)
	a = m.M
	if gu == -1 {
		c = j
		d = al
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto z
	}
	Fn2323(m, al)
	a = m.M
z:
	gv = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	am = Fn3824(m, l0, gv, 1592)
	a = m.M
	if am == 0 {
		b = j
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	gx = Fn2355(m, j, gw, am)
	a = m.M
	if gx == -1 {
		c = j
		d = am
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		goto A
	}
	Fn2323(m, am)
	a = m.M
A:
	gy = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	an = Fn3824(m, l0, gy, 1593)
	a = m.M
	if an == 0 {
		b = j
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	gA = Fn2355(m, j, gz, an)
	a = m.M
	if gA == -1 {
		c = j
		d = an
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cR {
		e = j
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cS
	if cS == 0 {
		f = j
		g = an
		goto d
	}
	e = j
	goto c
bj:
	gD = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	gE = Fn2355(m, S, gD, ao)
	a = m.M
	if gE == -1 {
		c = S
		d = ao
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		e = S
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU == 0 {
		f = S
		g = ao
		goto d
	}
	e = S
	goto c
bi:
	gH = *(*int32)(unsafe.Add(a, uint32(l0+944)))
	gI = Fn2355(m, T, gH, ap)
	a = m.M
	if gI == -1 {
		c = T
		d = ap
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		e = T
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW == 0 {
		f = T
		g = ap
		goto d
	}
	e = T
	goto c
bh:
	gL = *(*int32)(unsafe.Add(a, uint32(l0+944)))
	gM = Fn2355(m, z, gL, aq)
	a = m.M
	if gM == -1 {
		c = z
		d = aq
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto B
	}
	Fn2323(m, aq)
	a = m.M
B:
	gN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn3825(m, l0, gN)
	a = m.M
	if ar == 0 {
		b = z
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	gP = Fn2355(m, z, gO, ar)
	a = m.M
	if gP == -1 {
		c = z
		d = ar
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto C
	}
	Fn2323(m, ar)
	a = m.M
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c1 != 0 {
		goto bE
	}
	L = 19619644
bF:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c2 + 1
bG:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	gR = Fn2355(m, z, gQ, L)
	a = m.M
	if gR == -1 {
		c = z
		d = L
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		e = z
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 == 0 {
		f = z
		g = L
		goto d
	}
	e = z
	goto c
bE:
	L = c1
	goto bF
bg:
	gU = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	gV = Fn2355(m, u, gU, as)
	a = m.M
	if gV == -1 {
		c = u
		d = as
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto D
	}
	Fn2323(m, as)
	a = m.M
D:
	gW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	at = Fn3824(m, l0, gW, 1593)
	a = m.M
	if at == 0 {
		b = u
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	gY = Fn2355(m, u, gX, at)
	a = m.M
	if gY == -1 {
		c = u
		d = at
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto E
	}
	Fn2323(m, at)
	a = m.M
E:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	au = Fn3825(m, l0, gZ)
	a = m.M
	if au == 0 {
		b = u
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	g1 = Fn2355(m, u, g0, au)
	a = m.M
	if g1 == -1 {
		c = u
		d = au
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		e = u
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da == 0 {
		f = u
		g = au
		goto d
	}
	e = u
	goto c
bf:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	g5 = Fn2355(m, v, g4, av)
	a = m.M
	if g5 == -1 {
		c = v
		d = av
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dc
	if dc != 0 {
		goto F
	}
	Fn2323(m, av)
	a = m.M
F:
	g6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch g6 + -1 {
	default:
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 9:
		goto bP
	case 10:
		goto bQ
	case 11:
		goto bR
	case 12:
		goto bS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if dd < 1073741824 {
		t = bM
		w = dd
		goto e
	}
	k = bM
f:
	if k == 0 {
		b = v
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	g8 = Fn2355(m, v, g7, k)
	a = m.M
	if g8 == -1 {
		c = v
		d = k
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		goto G
	}
	Fn2323(m, k)
	a = m.M
G:
	g9 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aw = Fn3825(m, l0, g9)
	a = m.M
	if aw != 0 {
		goto bT
	}
	b = v
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
	k = t
	goto f
bS:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	dp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dp {
		k = bY
		goto f
	}
	t = bY
	w = dp
	goto e
bR:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	do = *(*int32)(unsafe.Add(a, uint32(bX)))
	if do < 1073741824 {
		t = bX
		w = do
		goto e
	}
	k = bX
	goto f
bQ:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	dn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dn < 1073741824 {
		t = bW
		w = dn
		goto e
	}
	k = bW
	goto f
bP:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dm < 1073741824 {
		t = bV
		w = dm
		goto e
	}
	k = bV
	goto f
bO:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	dl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dl < 1073741824 {
		t = bU
		w = dl
		goto e
	}
	k = bU
	goto f
bN:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+276)))
	dk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dk < 1073741824 {
		t = bT
		w = dk
		goto e
	}
	k = bT
	goto f
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+436)))
	dj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dj < 1073741824 {
		t = bS
		w = dj
		goto e
	}
	k = bS
	goto f
bL:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	di = *(*int32)(unsafe.Add(a, uint32(bR)))
	if di < 1073741824 {
		t = bR
		w = di
		goto e
	}
	k = bR
	goto f
bK:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	dh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dh < 1073741824 {
		t = bQ
		w = dh
		goto e
	}
	k = bQ
	goto f
bJ:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	dg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dg < 1073741824 {
		t = bP
		w = dg
		goto e
	}
	k = bP
	goto f
bI:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+376)))
	df = *(*int32)(unsafe.Add(a, uint32(bO)))
	if df < 1073741824 {
		t = bO
		w = df
		goto e
	}
	k = bO
	goto f
bH:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+484)))
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if de < 1073741824 {
		t = bN
		w = de
		goto e
	}
	k = bN
	goto f
bT:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	hb = Fn2355(m, v, ha, aw)
	a = m.M
	if hb == -1 {
		c = v
		d = aw
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		e = v
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt == 0 {
		f = v
		g = aw
		goto d
	}
	e = v
	goto c
be:
	he = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	hf = Fn2355(m, o, he, ax)
	a = m.M
	if hf == -1 {
		c = o
		d = ax
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto H
	}
	Fn2323(m, ax)
	a = m.M
H:
	hg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ay = Fn3825(m, l0, hg)
	a = m.M
	if ay == 0 {
		b = o
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	hi = Fn2355(m, o, hh, ay)
	a = m.M
	if hi == -1 {
		c = o
		d = ay
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		goto I
	}
	Fn2323(m, ay)
	a = m.M
I:
	hj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	az = Fn3825(m, l0, hj)
	a = m.M
	if az == 0 {
		b = o
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	hl = Fn2355(m, o, hk, az)
	a = m.M
	if hl == -1 {
		c = o
		d = az
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto J
	}
	Fn2323(m, az)
	a = m.M
J:
	hm = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aA = Fn1784(m, hm)
	a = m.M
	if aA == 0 {
		b = o
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0+912)))
	ho = Fn2355(m, o, hn, aA)
	a = m.M
	if ho == -1 {
		c = o
		d = aA
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		e = o
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB == 0 {
		f = o
		g = aA
		goto d
	}
	e = o
	goto c
bd:
	hr = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	hs = Fn2355(m, l, hr, aB)
	a = m.M
	if hs == -1 {
		c = l
		d = aB
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto K
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto K
	}
	Fn2323(m, aB)
	a = m.M
K:
	ht = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = Fn3825(m, l0, ht)
	a = m.M
	if aC == 0 {
		b = l
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	hv = Fn2355(m, l, hu, aC)
	a = m.M
	if hv == -1 {
		c = l
		d = aC
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto L
	}
	Fn2323(m, aC)
	a = m.M
L:
	hw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aD = Fn3824(m, l0, hw, 1591)
	a = m.M
	if aD == 0 {
		b = l
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hy = Fn2355(m, l, hx, aD)
	a = m.M
	if hy == -1 {
		c = l
		d = aD
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto M
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto M
	}
	Fn2323(m, aD)
	a = m.M
M:
	hz = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aE = Fn3824(m, l0, hz, 1591)
	a = m.M
	if aE == 0 {
		b = l
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	hB = Fn2355(m, l, hA, aE)
	a = m.M
	if hB == -1 {
		c = l
		d = aE
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto N
	}
	Fn2323(m, aE)
	a = m.M
N:
	dK = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if dK != 0 {
		goto bU
	}
	N = 19619644
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dL {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dL + 1
bW:
	hC = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	hD = Fn2355(m, l, hC, N)
	a = m.M
	if hD == -1 {
		c = l
		d = N
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		e = l
		goto c
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN == 0 {
		f = l
		g = N
		goto d
	}
	e = l
	goto c
bU:
	N = dK
	goto bV
bc:
	hG = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	hH = Fn2355(m, n, hG, aF)
	a = m.M
	if hH == -1 {
		c = n
		d = aF
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP
	if dP != 0 {
		goto O
	}
	Fn2323(m, aF)
	a = m.M
O:
	hI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aG = Fn3825(m, l0, hI)
	a = m.M
	if aG == 0 {
		b = n
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	hK = Fn2355(m, n, hJ, aG)
	a = m.M
	if hK == -1 {
		c = n
		d = aG
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dQ {
		goto P
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dR
	if dR != 0 {
		goto P
	}
	Fn2323(m, aG)
	a = m.M
P:
	hL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aH = Fn3824(m, l0, hL, 1591)
	a = m.M
	if aH == 0 {
		b = n
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hN = Fn2355(m, n, hM, aH)
	a = m.M
	if hN == -1 {
		c = n
		d = aH
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		goto Q
	}
	Fn2323(m, aH)
	a = m.M
Q:
	hO = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aI = Fn3824(m, l0, hO, 1591)
	a = m.M
	if aI == 0 {
		b = n
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	hQ = Fn2355(m, n, hP, aI)
	a = m.M
	if hQ == -1 {
		c = n
		d = aI
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dV
	if dV != 0 {
		goto R
	}
	Fn2323(m, aI)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if dW != 0 {
		goto bX
	}
	O = 19619644
bY:
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dX {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dX + 1
bZ:
	hR = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	hS = Fn2355(m, n, hR, O)
	a = m.M
	if hS == -1 {
		c = n
		d = O
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dY {
		e = n
		goto c
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dZ
	if dZ == 0 {
		f = n
		g = O
		goto d
	}
	e = n
	goto c
bX:
	O = dW
	goto bY
bb:
	hV = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	hW = Fn2355(m, x, hV, aJ)
	a = m.M
	if hW == -1 {
		c = x
		d = aJ
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1
	if d1 != 0 {
		goto S
	}
	Fn2323(m, aJ)
	a = m.M
S:
	hX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aK = Fn3824(m, l0, hX, 1591)
	a = m.M
	if aK == 0 {
		b = x
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hZ = Fn2355(m, x, hY, aK)
	a = m.M
	if hZ == -1 {
		c = x
		d = aK
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3
	if d3 != 0 {
		goto T
	}
	Fn2323(m, aK)
	a = m.M
T:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aL = Fn3824(m, l0, h0, 1591)
	a = m.M
	if aL == 0 {
		b = x
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	h2 = Fn2355(m, x, h1, aL)
	a = m.M
	if h2 == -1 {
		c = x
		d = aL
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		e = x
		goto c
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 == 0 {
		f = x
		g = aL
		goto d
	}
	e = x
	goto c
ba:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	h6 = Fn2355(m, y, h5, aM)
	a = m.M
	if h6 == -1 {
		c = y
		d = aM
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto U
	}
	Fn2323(m, aM)
	a = m.M
U:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aN = Fn3824(m, l0, h7, 1591)
	a = m.M
	if aN == 0 {
		b = y
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	h9 = Fn2355(m, y, h8, aN)
	a = m.M
	if h9 == -1 {
		c = y
		d = aN
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d8 {
		goto V
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d9
	if d9 != 0 {
		goto V
	}
	Fn2323(m, aN)
	a = m.M
V:
	ia = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aO = Fn3824(m, l0, ia, 1591)
	a = m.M
	if aO == 0 {
		b = y
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	ic = Fn2355(m, y, ib, aO)
	a = m.M
	if ic == -1 {
		c = y
		d = aO
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ea {
		e = y
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb
	if eb == 0 {
		f = y
		g = aO
		goto d
	}
	e = y
	goto c
a9:
	ig = *(*int32)(unsafe.Add(a, uint32(l0+772)))
	ih = Fn2355(m, A, ig, aP)
	a = m.M
	if ih == -1 {
		c = A
		d = aP
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto W
	}
	Fn2323(m, aP)
	a = m.M
W:
	ii = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aQ = Fn3824(m, l0, ii, 1591)
	a = m.M
	if aQ == 0 {
		b = A
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	ik = Fn2355(m, A, ij, aQ)
	a = m.M
	if ik == -1 {
		c = A
		d = aQ
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ef
	if ef != 0 {
		goto X
	}
	Fn2323(m, aQ)
	a = m.M
X:
	eg = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if eg != 0 {
		goto b0
	}
	P = 19619644
b1:
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eh + 1
b2:
	il = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	im = Fn2355(m, A, il, P)
	a = m.M
	if im == -1 {
		c = A
		d = P
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ei {
		e = A
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ej
	if ej == 0 {
		f = A
		g = P
		goto d
	}
	e = A
	goto c
b0:
	P = eg
	goto b1
a8:
	ip = *(*int32)(unsafe.Add(a, uint32(l0+772)))
	iq = Fn2355(m, B, ip, aR)
	a = m.M
	if iq == -1 {
		c = B
		d = aR
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto Y
	}
	Fn2323(m, aR)
	a = m.M
Y:
	ir = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aS = Fn3824(m, l0, ir, 1591)
	a = m.M
	if aS == 0 {
		b = B
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	it = Fn2355(m, B, is, aS)
	a = m.M
	if it == -1 {
		c = B
		d = aS
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto Z
	}
	Fn2323(m, aS)
	a = m.M
Z:
	eo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if eo != 0 {
		goto b3
	}
	Q = 19619644
b4:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ep + 1
b5:
	iu = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	iv = Fn2355(m, B, iu, Q)
	a = m.M
	if iv == -1 {
		c = B
		d = Q
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		e = B
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er == 0 {
		f = B
		g = Q
		goto d
	}
	e = B
	goto c
b3:
	Q = eo
	goto b4
a7:
	iy = *(*int32)(unsafe.Add(a, uint32(l0+932)))
	iz = Fn2355(m, C, iy, aT)
	a = m.M
	if iz == -1 {
		c = C
		d = aT
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		goto aa
	}
	Fn2323(m, aT)
	a = m.M
aa:
	iA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aU = Fn3824(m, l0, iA, 1596)
	a = m.M
	if aU == 0 {
		b = C
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0+648)))
	iC = Fn2355(m, C, iB, aU)
	a = m.M
	if iC == -1 {
		c = C
		d = aU
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eu {
		e = C
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ev
	if ev == 0 {
		f = C
		g = aU
		goto d
	}
	e = C
	goto c
a6:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+716)))
	iG = Fn2355(m, D, iF, aV)
	a = m.M
	if iG == -1 {
		c = D
		d = aV
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ex
	if ex != 0 {
		goto ab
	}
	Fn2323(m, aV)
	a = m.M
ab:
	iH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aW = Fn3825(m, l0, iH)
	a = m.M
	if aW == 0 {
		b = D
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0+652)))
	iJ = Fn2355(m, D, iI, aW)
	a = m.M
	if iJ == -1 {
		c = D
		d = aW
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ey {
		e = D
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ez
	if ez == 0 {
		f = D
		g = aW
		goto d
	}
	e = D
	goto c
a5:
	iM = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	iN = Fn2355(m, p, iM, aX)
	a = m.M
	if iN == -1 {
		c = p
		d = aX
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eA {
		goto ac
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eB
	if eB != 0 {
		goto ac
	}
	Fn2323(m, aX)
	a = m.M
ac:
	iO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aY = Fn3824(m, l0, iO, 1597)
	a = m.M
	if aY == 0 {
		b = p
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	iQ = Fn2355(m, p, iP, aY)
	a = m.M
	if iQ == -1 {
		c = p
		d = aY
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eC {
		goto ad
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eD
	if eD != 0 {
		goto ad
	}
	Fn2323(m, aY)
	a = m.M
ad:
	iR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aZ = Fn3824(m, l0, iR, 1591)
	a = m.M
	if aZ == 0 {
		b = p
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	iT = Fn2355(m, p, iS, aZ)
	a = m.M
	if iT == -1 {
		c = p
		d = aZ
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eE {
		goto ae
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eF
	if eF != 0 {
		goto ae
	}
	Fn2323(m, aZ)
	a = m.M
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	a0 = Fn3824(m, l0, iU, 1591)
	a = m.M
	if a0 == 0 {
		b = p
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+732)))
	iW = Fn2355(m, p, iV, a0)
	a = m.M
	if iW == -1 {
		c = p
		d = a0
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		e = p
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH == 0 {
		f = p
		g = a0
		goto d
	}
	e = p
	goto c
a4:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	i0 = Fn2355(m, q, iZ, a1)
	a = m.M
	if i0 == -1 {
		c = q
		d = a1
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eI {
		goto af
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eJ
	if eJ != 0 {
		goto af
	}
	Fn2323(m, a1)
	a = m.M
af:
	i1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a2 = Fn3824(m, l0, i1, 1597)
	a = m.M
	if a2 == 0 {
		b = q
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	i3 = Fn2355(m, q, i2, a2)
	a = m.M
	if i3 == -1 {
		c = q
		d = a2
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto ag
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	if eL != 0 {
		goto ag
	}
	Fn2323(m, a2)
	a = m.M
ag:
	i4 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	a3 = Fn3824(m, l0, i4, 1591)
	a = m.M
	if a3 == 0 {
		b = q
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	i6 = Fn2355(m, q, i5, a3)
	a = m.M
	if i6 == -1 {
		c = q
		d = a3
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		goto ah
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		goto ah
	}
	Fn2323(m, a3)
	a = m.M
ah:
	i7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	a4 = Fn3824(m, l0, i7, 1591)
	a = m.M
	if a4 == 0 {
		b = q
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+732)))
	i9 = Fn2355(m, q, i8, a4)
	a = m.M
	if i9 == -1 {
		c = q
		d = a4
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		e = q
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP == 0 {
		f = q
		g = a4
		goto d
	}
	e = q
	goto c
a3:
	jc = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	jd = Fn2355(m, E, jc, a5)
	a = m.M
	if jd == -1 {
		c = E
		d = a5
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eQ {
		goto ai
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eR
	if eR != 0 {
		goto ai
	}
	Fn2323(m, a5)
	a = m.M
ai:
	je = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a6 = Fn3825(m, l0, je)
	a = m.M
	if a6 == 0 {
		b = E
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0+848)))
	jg = Fn2355(m, E, jf, a6)
	a = m.M
	if jg == -1 {
		c = E
		d = a6
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eS {
		e = E
		goto c
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eT
	if eT == 0 {
		f = E
		g = a6
		goto d
	}
	e = E
	goto c
a2:
	jj = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jk = Fn2355(m, F, jj, a7)
	a = m.M
	if jk == -1 {
		c = F
		d = a7
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eV
	if eV != 0 {
		goto aj
	}
	Fn2323(m, a7)
	a = m.M
aj:
	jl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a8 = Fn1784(m, jl)
	a = m.M
	if a8 == 0 {
		b = F
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0+768)))
	jn = Fn2355(m, F, jm, a8)
	a = m.M
	if jn == -1 {
		c = F
		d = a8
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eW {
		e = F
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eX
	if eX == 0 {
		f = F
		g = a8
		goto d
	}
	e = F
	goto c
aY:
	R = eY
	goto aZ
a1:
	js = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jt = Fn2355(m, r, js, a9)
	a = m.M
	if jt == -1 {
		c = r
		d = a9
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		goto ak
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e3
	if e3 != 0 {
		goto ak
	}
	Fn2323(m, a9)
	a = m.M
ak:
	ju = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ba = Fn1784(m, ju)
	a = m.M
	if ba == 0 {
		b = r
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0+824)))
	jw = Fn2355(m, r, jv, ba)
	a = m.M
	if jw == -1 {
		c = r
		d = ba
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e4 {
		goto al
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e5
	if e5 != 0 {
		goto al
	}
	Fn2323(m, ba)
	a = m.M
al:
	jx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bb = Fn1784(m, jx)
	a = m.M
	if bb == 0 {
		b = r
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l0+768)))
	jz = Fn2355(m, r, jy, bb)
	a = m.M
	if jz == -1 {
		c = r
		d = bb
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e6 {
		e = r
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	if e7 == 0 {
		f = r
		g = bb
		goto d
	}
	e = r
	goto c
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jD = Fn2355(m, U, jC, bc)
	a = m.M
	if jD == -1 {
		c = U
		d = bc
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		e = U
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 == 0 {
		f = U
		g = bc
		goto d
	}
	e = U
	goto c
aW:
	jG = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jH = Fn2355(m, V, jG, bd)
	a = m.M
	if jH == -1 {
		c = V
		d = bd
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		e = V
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb == 0 {
		f = V
		g = bd
		goto d
	}
	e = V
	goto c
aV:
	jK = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jL = Fn2355(m, W, jK, be)
	a = m.M
	if jL == -1 {
		c = W
		d = be
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fc {
		e = W
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fd
	if fd != 0 {
		e = W
		goto c
	}
	f = W
	g = be
	goto d
aU:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	jR = Fn2355(m, e, jQ, bf)
	a = m.M
	if jR < 0 {
		c = e
		d = bf
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fi
	if fi != 0 {
		goto am
	}
	Fn2323(m, bf)
	a = m.M
am:
	jS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bg = Fn1784(m, jS)
	a = m.M
	if bg == 0 {
		b = e
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	jU = Fn2355(m, e, jT, bg)
	a = m.M
	if jU < 0 {
		c = e
		d = bg
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fj {
		goto an
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fk
	if fk != 0 {
		goto an
	}
	Fn2323(m, bg)
	a = m.M
an:
	jV = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	bh = Fn1784(m, jV)
	a = m.M
	if bh == 0 {
		b = e
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	jX = Fn2355(m, e, jW, bh)
	a = m.M
	if jX < 0 {
		c = e
		d = bh
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fl {
		goto ao
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fm
	if fm != 0 {
		goto ao
	}
	Fn2323(m, bh)
	a = m.M
ao:
	jY = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	bi = Fn1784(m, jY)
	a = m.M
	if bi == 0 {
		b = e
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	j0 = Fn2355(m, e, jZ, bi)
	a = m.M
	if j0 < 0 {
		c = e
		d = bi
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto ap
	}
	Fn2323(m, bi)
	a = m.M
ap:
	return e
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cT, cU, gx, k, am, cV, gy, bf, cW, gz, gA, gB, gC, gD, bX, gE int32
	var gF, cX, gG, gH, bg, gI, N, gJ, bY, cY, bZ, cZ, c0, b0, ab, gK int32
	var gL, c1, c2, gM, an, gN, gO, c3, c4, bh, gP, A, gQ, ao, gR, gS int32
	var c5, c6, gT, ap, gU, gV, c7, c8, bi, gW, o, gX, aq, gY, gZ, c9 int32
	var da, g0, b1, db, b2, dc, b3, dd, b4, de, b5, df, b6, dg, b7, dh int32
	var b8, di, b9, dj, ca, dk, cb, dl, cc, dm, cd, dn, l, p, i, g1 int32
	var g2, do, dp, g3, ar, g4, g5, dq, dr, bj, g6, B, g7, ce, ds, cf int32
	var dt, cg, du, ch, dv, bk, be, C, g8, g9, dw, dx, ha, as, hb, hc int32
	var dy, dz, bl, hd, D, he, at, hf, hg, dA, dB, hh, au, hi, hj, dC int32
	var dD, bm, hk, q, hl, av, hm, hn, dE, dF, ho, aw, hp, hq, dG, dH int32
	var hr, ax, hs, ht, dI, dJ, bn, hu, E, hv, ay, hw, hx, dK, dL, hy int32
	var az, hz, hA, dM, dN, bo, hB, ac, hC, aA, hD, hE, dO, dP, bp, hF int32
	var F, hG, aB, hH, hI, dQ, dR, hJ, aC, hK, hL, dS, dT, bq, hM, G int32
	var hN, aD, hO, hP, dU, dV, hQ, aE, hR, hS, dW, dX, br, hT, r, hU int32
	var aF, hV, hW, dY, dZ, hX, aG, hY, hZ, d0, d1, h0, aH, h1, h2, d2 int32
	var d3, bs, h3, H, h4, aI, h5, h6, d4, d5, h7, aJ, h8, h9, d6, d7 int32
	var bt, ia, ad, ib, aK, ic, id, d8, d9, bu, ie, ae, ig, aL, ih, ii int32
	var ea, eb, bv, ij, af, ik, aM, il, im, ec, ed, bw, in, n, io, aN int32
	var ip, iq, ee, ef, eg, ag, eh, bx, by, ir, is, ei, x, ej, ek, el int32
	var it, em, en, eo, ep, eq, ci, er, iu, es, iv, aO, bz, et, iw, ix int32
	var cj, eu, ck, ev, cl, ew, cm, ex, cn, ey, co, ez, cp, eA, cq, eB int32
	var cr, eC, cs, eD, y, I, z, iy, eE, bA, iz, s, iA, aP, iB, iC int32
	var eF, eG, iD, aQ, iE, iF, eH, eI, iG, aR, iH, iI, eJ, eK, bB, iJ int32
	var t, iK, aS, iL, iM, eL, eM, iN, aT, iO, iP, eN, eO, iQ, aU, iR int32
	var iS, eP, eQ, bC, iT, j, iU, aV, iV, iW, eR, eS, eT, V, eU, iX int32
	var iY, eV, eW, iZ, aW, i0, i1, eX, eY, i2, aX, i3, i4, eZ, e0, bD int32
	var i5, ah, i6, aY, i7, i8, e1, e2, bE, i9, ai, ja, aZ, jb, jc, e3 int32
	var e4, bF, jd, W, e5, X, e6, je, jf, e7, e8, e9, Y, fa, jg, jh int32
	var fb, fc, bG, ji, w, jj, a0, jk, jl, fd, fe, ff, Z, fg, jm, jn int32
	var fh, fi, jo, ct, fj, cu, fk, cv, fl, cw, bH, O, jp, jq, fm, fn int32
	var bI, jr, u, js, a1, jt, ju, fo, fp, jv, a2, jw, jx, fq, fr, jy int32
	var cx, fs, cy, ft, cz, fu, cA, bJ, P, jz, jA, fv, fw, bK, jB, J int32
	var jC, a3, jD, jE, fx, fy, jF, cB, fz, cC, fA, cD, fB, cE, bL, Q int32
	var jG, jH, fC, fD, bM, jI, R, fE, aa, fF, jJ, jK, fG, fH, jL, cF int32
	var fI, cG, fJ, cH, fK, cI, bN, S, jM, jN, fL, fM, bO, jO, K, jP int32
	var a4, jQ, jR, fN, fO, jS, cJ, fP, cK, fQ, cL, fR, cM, bP, T, jT int32
	var jU, fS, fT, bQ, jV, L, jW, a5, jX, jY, fU, fV, jZ, cN, fW, cO int32
	var fX, cP, fY, cQ, bR, U, j0, j1, fZ, f0, bS, j2, v, j3, a6, j4 int32
	var j5, f1, f2, j6, a7, j7, j8, f3, f4, j9, a8, ka, kb, f5, f6, f7 int32
	var f8, bT, bU, kc, kd, f9, aj, ga, gb, gc, gd, cR, ge, ke, gf, kf int32
	var cS, ak, kg, kh, gg, gh, ki, a9, kj, kk, gi, gj, g, h, b, kl int32
	var ba, km, kn, gk, gl, ko, bb, kp, kq, gm, gn, kr, bc, ks, kt, gp int32
	var gq, ku, bd, kv, kw, gr, gs, c, d, gt, gu, e, f, al, bV, gv int32
	var gw, bW int32
	_, _ = gC, gG
	if l1 == 0 {
		return 19619644
	}
	cT = 16855291
	cU = 0
	gx = m.G0
	k = gx - 112
	m.G0 = k
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = *(*int32)(unsafe.Add(a, uint32(am+788)))
	if uint32(cV) <= uint32(k) {
		bX = cU
		goto A
	}
	if uint32(k) < uint32(cV+-16384) {
		bX = cU
		goto A
	}
	gy = *(*int32)(unsafe.Add(a, uint32(am+792)))
	if uint32(k) < uint32(gy) {
		goto as
	}
	bf = am + 44
	cW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cW != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 1
	gz = *(*int32)(unsafe.Add(a, uint32(am+784)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cT
	gA = base.I32_div_s(gz-k, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = gA
	gB = *(*int32)(unsafe.Add(a, _consts[19]))
	gC = Fn4459(m, am, gB, 16832682, k+16)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = gD + -1
at:
	bX = base.B2i32(cW == 0)
A:
	m.G0 = k + 112
	if bX != 0 {
		return 0
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch gH + -1 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto aB
	case 8:
		goto aC
	case 9:
		goto aD
	case 10:
		goto aE
	case 11:
		goto aF
	case 12:
		goto aG
	case 13:
		goto aH
	case 14:
		goto aI
	case 15:
		goto aJ
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28:
		goto aW
	default:
		b = 0
	}
c:
	kl = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ba = Fn1784(m, kl)
	a = m.M
	if ba == 0 {
		e = b
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	kn = Fn2355(m, b, km, ba)
	a = m.M
	if kn < 0 {
		c = b
		d = ba
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gk {
		goto B
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gl
	if gl != 0 {
		goto B
	}
	Fn2323(m, ba)
	a = m.M
B:
	ko = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bb = Fn1784(m, ko)
	a = m.M
	if bb == 0 {
		e = b
		goto b
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	kq = Fn2355(m, b, kp, bb)
	a = m.M
	if kq < 0 {
		c = b
		d = bb
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gm {
		goto C
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gn
	if gn != 0 {
		goto C
	}
	Fn2323(m, bb)
	a = m.M
C:
	kr = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bc = Fn1784(m, kr)
	a = m.M
	if bc == 0 {
		e = b
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	kt = Fn2355(m, b, ks, bc)
	a = m.M
	if kt < 0 {
		c = b
		d = bc
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gp {
		goto D
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gq
	if gq != 0 {
		goto D
	}
	Fn2323(m, bc)
	a = m.M
D:
	ku = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bd = Fn1784(m, ku)
	a = m.M
	if bd == 0 {
		e = b
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	kw = Fn2355(m, b, kv, bd)
	a = m.M
	if kw < 0 {
		c = b
		d = bd
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gs
	if gs != 0 {
		goto E
	}
	Fn2323(m, bd)
	a = m.M
E:
	bW = b
m:
	return bW
as:
	gE = *(*int32)(unsafe.Add(a, uint32(am+784)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cT
	gF = base.I32_div_s(gE-k, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(k))) = gF
	cX = k + 32
	gG = Fn9512(m, cX, 80, 16832638, k)
	a = m.M
	Fn5245(m, 16868904, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bV = 0
	if al == bV {
		bW = bV
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gv {
		bW = bV
		goto m
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gw
	if gw != 0 {
		bW = bV
		goto m
	}
	Fn2323(m, al)
	a = m.M
	return 0
d:
	al = f
	goto j
b:
	f = e
	goto d
a:
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		al = c
		goto j
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		al = c
		goto j
	}
	Fn2323(m, d)
	a = m.M
	al = c
	goto j
e:
	Fn2323(m, h)
	a = m.M
	b = g
	goto c
n:
	kg = *(*int32)(unsafe.Add(a, uint32(l0+872)))
	kh = Fn2355(m, n, kg, ak)
	a = m.M
	if kh == -1 {
		c = n
		d = ak
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gg {
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gh
	if gh != 0 {
		goto F
	}
	Fn2323(m, ak)
	a = m.M
F:
	ki = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	a9 = Fn3824(m, l0, ki, 1592)
	a = m.M
	if a9 == 0 {
		e = n
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0+668)))
	kk = Fn2355(m, n, kj, a9)
	a = m.M
	if kk == -1 {
		c = n
		d = a9
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gi {
		b = n
		goto c
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gj
	if gj != 0 {
		b = n
		goto c
	}
	g = n
	h = a9
	goto e
aX:
	f7 = 0
	f8 = 0
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12])))
	if bU == f8 {
		goto aY
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12]))) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[13]))) = kd + -1
	Fn2386(m, bU)
	a = m.M
	aj = bU
aZ:
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = 0
	ga = *(*int32)(unsafe.Add(a, _consts[3]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+3836)))
	gc = gb + 4
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cR = aj + -8
	*(*int32)(unsafe.Add(a, uint32(gd))) = cR
	ge = aj + -4
	ke = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd | ke&3
	*(*int32)(unsafe.Add(a, uint32(aj+16))) = f7
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = f7
	gf = ga + 3824
	kf = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = kf + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gb
	*(*int32)(unsafe.Add(a, uint32(gc))) = cR
	cS = aj
a0:
	if cS == 0 {
		e = n
		goto b
	}
	ak = cS
	goto n
aW:
	bS = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	v = Fn2865(m, j2, bS, bS)
	a = m.M
	if v == bS {
		f = bS
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a6 = Fn3825(m, l0, j3)
	a = m.M
	if a6 == 0 {
		e = v
		goto b
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0+832)))
	j5 = Fn2355(m, v, j4, a6)
	a = m.M
	if j5 == -1 {
		c = v
		d = a6
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f2
	if f2 != 0 {
		goto G
	}
	Fn2323(m, a6)
	a = m.M
G:
	j6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a7 = Fn3825(m, l0, j6)
	a = m.M
	if a7 == 0 {
		e = v
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+980)))
	j8 = Fn2355(m, v, j7, a7)
	a = m.M
	if j8 == -1 {
		c = v
		d = a7
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto H
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4
	if f4 != 0 {
		goto H
	}
	Fn2323(m, a7)
	a = m.M
H:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	a8 = Fn3825(m, l0, j9)
	a = m.M
	if a8 == 0 {
		e = v
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0+920)))
	kb = Fn2355(m, v, ka, a8)
	a = m.M
	if kb == -1 {
		c = v
		d = a8
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		b = v
		goto c
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		b = v
		goto c
	}
	g = v
	h = a8
	goto e
aV:
	bQ = 0
	jV = *(*int32)(unsafe.Add(a, uint32(l0+508)))
	L = Fn2865(m, jV, bQ, bQ)
	a = m.M
	if L == bQ {
		f = bQ
		goto d
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a5 = Fn3824(m, l0, jW, 1592)
	a = m.M
	if a5 == 0 {
		e = L
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	jY = Fn2355(m, L, jX, a5)
	a = m.M
	if jY == -1 {
		c = L
		d = a5
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto I
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto I
	}
	Fn2323(m, a5)
	a = m.M
I:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch jZ + -1 {
	default:
	case 1:
		goto a1
	case 2:
		goto a2
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	fW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if fW < 1073741824 {
		cQ = fW
		bR = cN
		goto o
	}
	U = cN
p:
	if U == 0 {
		e = L
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	j1 = Fn2355(m, L, j0, U)
	a = m.M
	if j1 == -1 {
		c = L
		d = U
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fZ {
		b = L
		goto c
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f0
	if f0 == 0 {
		g = L
		h = U
		goto e
	}
	b = L
	goto c
aU:
	bO = 0
	jO = *(*int32)(unsafe.Add(a, uint32(l0+292)))
	K = Fn2865(m, jO, bO, bO)
	a = m.M
	if K == bO {
		f = bO
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a4 = Fn3824(m, l0, jP, 1592)
	a = m.M
	if a4 == 0 {
		e = K
		goto b
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	jR = Fn2355(m, K, jQ, a4)
	a = m.M
	if jR == -1 {
		c = K
		d = a4
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fN {
		goto J
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fO
	if fO != 0 {
		goto J
	}
	Fn2323(m, a4)
	a = m.M
J:
	jS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch jS + -1 {
	default:
	case 1:
		goto a3
	case 2:
		goto a4
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	fP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if fP < 1073741824 {
		cM = fP
		bP = cJ
		goto q
	}
	T = cJ
r:
	if T == 0 {
		e = K
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	jU = Fn2355(m, K, jT, T)
	a = m.M
	if jU == -1 {
		c = K
		d = T
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		b = K
		goto c
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT == 0 {
		g = K
		h = T
		goto e
	}
	b = K
	goto c
aT:
	bM = 0
	jI = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	R = Fn2865(m, jI, bM, bM)
	a = m.M
	if R == bM {
		f = bM
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fE != 0 {
		goto a5
	}
	aa = 19619644
a6:
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fF + 1
a7:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	jK = Fn2355(m, R, jJ, aa)
	a = m.M
	if jK == -1 {
		c = R
		d = aa
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto K
	}
	Fn2323(m, aa)
	a = m.M
K:
	jL = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch jL + -1 {
	default:
	case 1:
		goto a8
	case 2:
		goto a9
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	fI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fI < 1073741824 {
		cI = fI
		bN = cF
		goto s
	}
	S = cF
t:
	if S == 0 {
		e = R
		goto b
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	jN = Fn2355(m, R, jM, S)
	a = m.M
	if jN == -1 {
		c = R
		d = S
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fL {
		b = R
		goto c
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fM
	if fM == 0 {
		g = R
		h = S
		goto e
	}
	b = R
	goto c
aS:
	bK = 0
	jB = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	J = Fn2865(m, jB, bK, bK)
	a = m.M
	if J == bK {
		f = bK
		goto d
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a3 = Fn3825(m, l0, jC)
	a = m.M
	if a3 == 0 {
		e = J
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jE = Fn2355(m, J, jD, a3)
	a = m.M
	if jE == -1 {
		c = J
		d = a3
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fy
	if fy != 0 {
		goto L
	}
	Fn2323(m, a3)
	a = m.M
L:
	jF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch jF + -1 {
	default:
	case 1:
		goto ba
	case 2:
		goto bb
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	fz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if fz < 1073741824 {
		cE = fz
		bL = cB
		goto u
	}
	Q = cB
v:
	if Q == 0 {
		e = J
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	jH = Fn2355(m, J, jG, Q)
	a = m.M
	if jH == -1 {
		c = J
		d = Q
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		b = J
		goto c
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD == 0 {
		g = J
		h = Q
		goto e
	}
	b = J
	goto c
aR:
	bI = 0
	jr = *(*int32)(unsafe.Add(a, uint32(l0+492)))
	u = Fn2865(m, jr, bI, bI)
	a = m.M
	if u == bI {
		f = bI
		goto d
	}
	js = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = Fn3825(m, l0, js)
	a = m.M
	if a1 == 0 {
		e = u
		goto b
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ju = Fn2355(m, u, jt, a1)
	a = m.M
	if ju == -1 {
		c = u
		d = a1
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fo {
		goto M
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fp
	if fp != 0 {
		goto M
	}
	Fn2323(m, a1)
	a = m.M
M:
	jv = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a2 = Fn3825(m, l0, jv)
	a = m.M
	if a2 == 0 {
		e = u
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0+916)))
	jx = Fn2355(m, u, jw, a2)
	a = m.M
	if jx == -1 {
		c = u
		d = a2
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fr
	if fr != 0 {
		goto N
	}
	Fn2323(m, a2)
	a = m.M
N:
	jy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	switch jy + -1 {
	default:
	case 1:
		goto bc
	case 2:
		goto bd
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	fs = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fs < 1073741824 {
		cA = fs
		bJ = cx
		goto w
	}
	P = cx
x:
	if P == 0 {
		e = u
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	jA = Fn2355(m, u, jz, P)
	a = m.M
	if jA == -1 {
		c = u
		d = P
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		b = u
		goto c
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw == 0 {
		g = u
		h = P
		goto e
	}
	b = u
	goto c
aQ:
	bG = 0
	ji = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	w = Fn2865(m, ji, bG, bG)
	a = m.M
	if w == bG {
		f = bG
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a0 = Fn3825(m, l0, jj)
	a = m.M
	if a0 == 0 {
		e = w
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jl = Fn2355(m, w, jk, a0)
	a = m.M
	if jl == -1 {
		c = w
		d = a0
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto O
	}
	Fn2323(m, a0)
	a = m.M
O:
	ff = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ff != 0 {
		goto be
	}
	Z = 19619644
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg + 1
bg:
	jm = *(*int32)(unsafe.Add(a, uint32(l0+628)))
	jn = Fn2355(m, w, jm, Z)
	a = m.M
	if jn == -1 {
		c = w
		d = Z
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto P
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto P
	}
	Fn2323(m, Z)
	a = m.M
P:
	jo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	switch jo + -1 {
	default:
	case 1:
		goto bh
	case 2:
		goto bi
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	fj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if fj < 1073741824 {
		cw = fj
		bH = ct
		goto y
	}
	O = ct
z:
	if O == 0 {
		e = w
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	jq = Fn2355(m, w, jp, O)
	a = m.M
	if jq == -1 {
		c = w
		d = O
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		b = w
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn == 0 {
		g = w
		h = O
		goto e
	}
	b = w
	goto c
aP:
	bF = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	W = Fn2865(m, jd, bF, bF)
	a = m.M
	if W == bF {
		f = bF
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e5 != 0 {
		goto bj
	}
	X = 19619644
bk:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
bl:
	je = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jf = Fn2355(m, W, je, X)
	a = m.M
	if jf == -1 {
		c = W
		d = X
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e8
	if e8 != 0 {
		goto Q
	}
	Fn2323(m, X)
	a = m.M
Q:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e9 != 0 {
		goto bm
	}
	Y = 19619644
bn:
	fa = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fa {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa + 1
bo:
	jg = *(*int32)(unsafe.Add(a, uint32(l0+796)))
	jh = Fn2355(m, W, jg, Y)
	a = m.M
	if jh == -1 {
		c = W
		d = Y
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		b = W
		goto c
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc == 0 {
		g = W
		h = Y
		goto e
	}
	b = W
	goto c
aO:
	bE = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+496)))
	ai = Fn2865(m, i9, bE, bE)
	a = m.M
	if ai == bE {
		f = bE
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = Fn3824(m, l0, ja, 1592)
	a = m.M
	if aZ == 0 {
		e = ai
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	jc = Fn2355(m, ai, jb, aZ)
	a = m.M
	if jc == -1 {
		c = ai
		d = aZ
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		b = ai
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 == 0 {
		g = ai
		h = aZ
		goto e
	}
	b = ai
	goto c
aN:
	bD = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	ah = Fn2865(m, i5, bD, bD)
	a = m.M
	if ah == bD {
		f = bD
		goto d
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = Fn3824(m, l0, i6, 1592)
	a = m.M
	if aY == 0 {
		e = ah
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	i8 = Fn2355(m, ah, i7, aY)
	a = m.M
	if i8 == -1 {
		c = ah
		d = aY
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e1 {
		b = ah
		goto c
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e2
	if e2 == 0 {
		g = ah
		h = aY
		goto e
	}
	b = ah
	goto c
aM:
	bC = 0
	iT = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	j = Fn2865(m, iT, bC, bC)
	a = m.M
	if j == bC {
		f = bC
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aV = Fn3825(m, l0, iU)
	a = m.M
	if aV == 0 {
		e = j
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	iW = Fn2355(m, j, iV, aV)
	a = m.M
	if iW == -1 {
		c = j
		d = aV
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eS
	if eS != 0 {
		goto R
	}
	Fn2323(m, aV)
	a = m.M
R:
	eT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eT != 0 {
		goto bp
	}
	V = 19619644
bq:
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eU + 1
br:
	iX = *(*int32)(unsafe.Add(a, uint32(l0+928)))
	iY = Fn2355(m, j, iX, V)
	a = m.M
	if iY == -1 {
		c = j
		d = V
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eV {
		goto S
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eW
	if eW != 0 {
		goto S
	}
	Fn2323(m, V)
	a = m.M
S:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aW = Fn1784(m, iZ)
	a = m.M
	if aW == 0 {
		e = j
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+680)))
	i1 = Fn2355(m, j, i0, aW)
	a = m.M
	if i1 == -1 {
		c = j
		d = aW
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eY
	if eY != 0 {
		goto T
	}
	Fn2323(m, aW)
	a = m.M
T:
	i2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aX = Fn3825(m, l0, i2)
	a = m.M
	if aX == 0 {
		e = j
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0+736)))
	i4 = Fn2355(m, j, i3, aX)
	a = m.M
	if i4 == -1 {
		c = j
		d = aX
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		b = j
		goto c
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 == 0 {
		g = j
		h = aX
		goto e
	}
	b = j
	goto c
aL:
	bB = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	t = Fn2865(m, iJ, bB, bB)
	a = m.M
	if t == bB {
		f = bB
		goto d
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aS = Fn3825(m, l0, iK)
	a = m.M
	if aS == 0 {
		e = t
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	iM = Fn2355(m, t, iL, aS)
	a = m.M
	if iM == -1 {
		c = t
		d = aS
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eM
	if eM != 0 {
		goto U
	}
	Fn2323(m, aS)
	a = m.M
U:
	iN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = Fn1784(m, iN)
	a = m.M
	if aT == 0 {
		e = t
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+680)))
	iP = Fn2355(m, t, iO, aT)
	a = m.M
	if iP == -1 {
		c = t
		d = aT
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eO
	if eO != 0 {
		goto V
	}
	Fn2323(m, aT)
	a = m.M
V:
	iQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aU = Fn3825(m, l0, iQ)
	a = m.M
	if aU == 0 {
		e = t
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0+736)))
	iS = Fn2355(m, t, iR, aU)
	a = m.M
	if iS == -1 {
		c = t
		d = aU
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eP {
		b = t
		goto c
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ
	if eQ == 0 {
		g = t
		h = aU
		goto e
	}
	b = t
	goto c
aK:
	bA = 0
	iz = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	s = Fn2865(m, iz, bA, bA)
	a = m.M
	if s == bA {
		f = bA
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = Fn3825(m, l0, iA)
	a = m.M
	if aP == 0 {
		e = s
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0+740)))
	iC = Fn2355(m, s, iB, aP)
	a = m.M
	if iC == -1 {
		c = s
		d = aP
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eG
	if eG != 0 {
		goto W
	}
	Fn2323(m, aP)
	a = m.M
W:
	iD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aQ = Fn3824(m, l0, iD, 1592)
	a = m.M
	if aQ == 0 {
		e = s
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	iF = Fn2355(m, s, iE, aQ)
	a = m.M
	if iF == -1 {
		c = s
		d = aQ
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eI
	if eI != 0 {
		goto X
	}
	Fn2323(m, aQ)
	a = m.M
X:
	iG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aR = Fn3824(m, l0, iG, 1594)
	a = m.M
	if aR == 0 {
		e = s
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	iI = Fn2355(m, s, iH, aR)
	a = m.M
	if iI == -1 {
		c = s
		d = aR
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eJ {
		b = s
		goto c
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eK
	if eK == 0 {
		g = s
		h = aR
		goto e
	}
	b = s
	goto c
aJ:
	bw = 0
	in = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	n = Fn2865(m, in, bw, bw)
	a = m.M
	if n == bw {
		f = bw
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aN = Fn3825(m, l0, io)
	a = m.M
	if aN == 0 {
		e = n
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0+820)))
	iq = Fn2355(m, n, ip, aN)
	a = m.M
	if iq == -1 {
		c = n
		d = aN
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto Y
	}
	Fn2323(m, aN)
	a = m.M
Y:
	eg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eg == 0 {
		goto aX
	}
	ag = *(*int32)(unsafe.Add(a, uint32(eg)))
	if -1 < ag {
		goto bs
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	aO = 0
Z:
	if aO == 0 {
		e = n
		goto b
	}
	if ag < 1 {
		ak = aO
		goto n
	}
	bz = 8
	et = ag
bt:
	iw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+bz)))
	switch ix + -1 {
	default:
	case 1:
		goto bu
	case 2:
		goto bv
	case 3:
		goto bw
	case 4:
		goto bx
	case 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8:
		goto bB
	case 9:
		goto bC
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	eu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if eu < 1073741824 {
		y = cj
		I = eu
		goto h
	}
	z = cj
i:
	iy = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	*(*int32)(unsafe.Add(a, uint32(iy+bz+-8))) = z
	eE = et + -1
	if eE != 0 {
		bz = bz + 4
		et = eE
		goto bt
	}
	ak = aO
	goto n
aI:
	bv = 0
	ij = *(*int32)(unsafe.Add(a, uint32(l0+556)))
	af = Fn2865(m, ij, bv, bv)
	a = m.M
	if af == bv {
		f = bv
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aM = Fn3825(m, l0, ik)
	a = m.M
	if aM == 0 {
		e = af
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	im = Fn2355(m, af, il, aM)
	a = m.M
	if im == -1 {
		c = af
		d = aM
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ec {
		b = af
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed
	if ed == 0 {
		g = af
		h = aM
		goto e
	}
	b = af
	goto c
aH:
	bu = 0
	ie = *(*int32)(unsafe.Add(a, uint32(l0+560)))
	ae = Fn2865(m, ie, bu, bu)
	a = m.M
	if ae == bu {
		f = bu
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aL = Fn3825(m, l0, ig)
	a = m.M
	if aL == 0 {
		e = ae
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ii = Fn2355(m, ae, ih, aL)
	a = m.M
	if ii == -1 {
		c = ae
		d = aL
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ea {
		b = ae
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eb
	if eb == 0 {
		g = ae
		h = aL
		goto e
	}
	b = ae
	goto c
aG:
	bt = 0
	ia = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ad = Fn2865(m, ia, bt, bt)
	a = m.M
	if ad == bt {
		f = bt
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aK = Fn3825(m, l0, ib)
	a = m.M
	if aK == 0 {
		e = ad
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	id = Fn2355(m, ad, ic, aK)
	a = m.M
	if id == -1 {
		c = ad
		d = aK
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d8 {
		b = ad
		goto c
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d9
	if d9 == 0 {
		g = ad
		h = aK
		goto e
	}
	b = ad
	goto c
aF:
	bs = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	H = Fn2865(m, h3, bs, bs)
	a = m.M
	if H == bs {
		f = bs
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aI = Fn3825(m, l0, h4)
	a = m.M
	if aI == 0 {
		e = H
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	h6 = Fn2355(m, H, h5, aI)
	a = m.M
	if h6 == -1 {
		c = H
		d = aI
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		goto aa
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d5
	if d5 != 0 {
		goto aa
	}
	Fn2323(m, aI)
	a = m.M
aa:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aJ = Fn3824(m, l0, h7, 1600)
	a = m.M
	if aJ == 0 {
		e = H
		goto b
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	h9 = Fn2355(m, H, h8, aJ)
	a = m.M
	if h9 == -1 {
		c = H
		d = aJ
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d6 {
		b = H
		goto c
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d7
	if d7 == 0 {
		g = H
		h = aJ
		goto e
	}
	b = H
	goto c
aE:
	br = 0
	hT = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	r = Fn2865(m, hT, br, br)
	a = m.M
	if r == br {
		f = br
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aF = Fn3825(m, l0, hU)
	a = m.M
	if aF == 0 {
		e = r
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0+780)))
	hW = Fn2355(m, r, hV, aF)
	a = m.M
	if hW == -1 {
		c = r
		d = aF
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dZ
	if dZ != 0 {
		goto ab
	}
	Fn2323(m, aF)
	a = m.M
ab:
	hX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aG = Fn3825(m, l0, hX)
	a = m.M
	if aG == 0 {
		e = r
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	hZ = Fn2355(m, r, hY, aG)
	a = m.M
	if hZ == -1 {
		c = r
		d = aG
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		goto ac
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		goto ac
	}
	Fn2323(m, aG)
	a = m.M
ac:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aH = Fn3824(m, l0, h0, 1600)
	a = m.M
	if aH == 0 {
		e = r
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	h2 = Fn2355(m, r, h1, aH)
	a = m.M
	if h2 == -1 {
		c = r
		d = aH
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d2 {
		b = r
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d3
	if d3 == 0 {
		g = r
		h = aH
		goto e
	}
	b = r
	goto c
aD:
	bq = 0
	hM = *(*int32)(unsafe.Add(a, uint32(l0+460)))
	G = Fn2865(m, hM, bq, bq)
	a = m.M
	if G == bq {
		f = bq
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aD = Fn3825(m, l0, hN)
	a = m.M
	if aD == 0 {
		e = G
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	hP = Fn2355(m, G, hO, aD)
	a = m.M
	if hP == -1 {
		c = G
		d = aD
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dU {
		goto ad
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV
	if dV != 0 {
		goto ad
	}
	Fn2323(m, aD)
	a = m.M
ad:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aE = Fn3824(m, l0, hQ, 1600)
	a = m.M
	if aE == 0 {
		e = G
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	hS = Fn2355(m, G, hR, aE)
	a = m.M
	if hS == -1 {
		c = G
		d = aE
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dW {
		b = G
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX
	if dX == 0 {
		g = G
		h = aE
		goto e
	}
	b = G
	goto c
aC:
	bp = 0
	hF = *(*int32)(unsafe.Add(a, uint32(l0+288)))
	F = Fn2865(m, hF, bp, bp)
	a = m.M
	if F == bp {
		f = bp
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = Fn3825(m, l0, hG)
	a = m.M
	if aB == 0 {
		e = F
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	hI = Fn2355(m, F, hH, aB)
	a = m.M
	if hI == -1 {
		c = F
		d = aB
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		goto ae
	}
	Fn2323(m, aB)
	a = m.M
ae:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = Fn3824(m, l0, hJ, 1600)
	a = m.M
	if aC == 0 {
		e = F
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	hL = Fn2355(m, F, hK, aC)
	a = m.M
	if hL == -1 {
		c = F
		d = aC
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		b = F
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT == 0 {
		g = F
		h = aC
		goto e
	}
	b = F
	goto c
aB:
	bo = 0
	hB = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ac = Fn2865(m, hB, bo, bo)
	a = m.M
	if ac == bo {
		f = bo
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aA = Fn3824(m, l0, hC, 1592)
	a = m.M
	if aA == 0 {
		e = ac
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	hE = Fn2355(m, ac, hD, aA)
	a = m.M
	if hE == -1 {
		c = ac
		d = aA
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		b = ac
		goto c
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP == 0 {
		g = ac
		h = aA
		goto e
	}
	b = ac
	goto c
aA:
	bn = 0
	hu = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	E = Fn2865(m, hu, bn, bn)
	a = m.M
	if E == bn {
		f = bn
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ay = Fn3824(m, l0, hv, 1592)
	a = m.M
	if ay == 0 {
		e = E
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	hx = Fn2355(m, E, hw, ay)
	a = m.M
	if hx == -1 {
		c = E
		d = ay
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto af
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto af
	}
	Fn2323(m, ay)
	a = m.M
af:
	hy = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	az = Fn3824(m, l0, hy, 1592)
	a = m.M
	if az == 0 {
		e = E
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	hA = Fn2355(m, E, hz, az)
	a = m.M
	if hA == -1 {
		c = E
		d = az
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dM {
		b = E
		goto c
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dN
	if dN == 0 {
		g = E
		h = az
		goto e
	}
	b = E
	goto c
az:
	bm = 0
	hk = *(*int32)(unsafe.Add(a, uint32(l0+216)))
	q = Fn2865(m, hk, bm, bm)
	a = m.M
	if q == bm {
		f = bm
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = Fn3825(m, l0, hl)
	a = m.M
	if av == 0 {
		e = q
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	hn = Fn2355(m, q, hm, av)
	a = m.M
	if hn == -1 {
		c = q
		d = av
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto ag
	}
	Fn2323(m, av)
	a = m.M
ag:
	ho = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aw = Fn3825(m, l0, ho)
	a = m.M
	if aw == 0 {
		e = q
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hq = Fn2355(m, q, hp, aw)
	a = m.M
	if hq == -1 {
		c = q
		d = aw
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto ah
	}
	Fn2323(m, aw)
	a = m.M
ah:
	hr = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ax = Fn3825(m, l0, hr)
	a = m.M
	if ax == 0 {
		e = q
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	ht = Fn2355(m, q, hs, ax)
	a = m.M
	if ht == -1 {
		c = q
		d = ax
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		b = q
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ == 0 {
		g = q
		h = ax
		goto e
	}
	b = q
	goto c
ay:
	bl = 0
	hd = *(*int32)(unsafe.Add(a, uint32(l0+284)))
	D = Fn2865(m, hd, bl, bl)
	a = m.M
	if D == bl {
		f = bl
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = Fn3849(m, l0, he)
	a = m.M
	if at == 0 {
		e = D
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	hg = Fn2355(m, D, hf, at)
	a = m.M
	if hg == -1 {
		c = D
		d = at
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto ai
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto ai
	}
	Fn2323(m, at)
	a = m.M
ai:
	hh = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	au = Fn3825(m, l0, hh)
	a = m.M
	if au == 0 {
		e = D
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hj = Fn2355(m, D, hi, au)
	a = m.M
	if hj == -1 {
		c = D
		d = au
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		b = D
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD == 0 {
		g = D
		h = au
		goto e
	}
	b = D
	goto c
ax:
	bj = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+544)))
	B = Fn2865(m, g6, bj, bj)
	a = m.M
	if B == bj {
		f = bj
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	switch g7 + -1 {
	default:
	case 1:
		goto bD
	case 2:
		goto bE
	case 3:
		goto bF
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+248)))
	ds = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ds < 1073741824 {
		bk = ds
		be = ce
		goto k
	}
	C = ce
l:
	if C == 0 {
		e = B
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	g9 = Fn2355(m, B, g8, C)
	a = m.M
	if g9 == -1 {
		c = B
		d = C
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto aj
	}
	Fn2323(m, C)
	a = m.M
aj:
	ha = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	as = Fn3825(m, l0, ha)
	a = m.M
	if as == 0 {
		e = B
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0+864)))
	hc = Fn2355(m, B, hb, as)
	a = m.M
	if hc == -1 {
		c = B
		d = as
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		b = B
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz == 0 {
		g = B
		h = as
		goto e
	}
	b = B
	goto c
aw:
	bi = 0
	gW = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	o = Fn2865(m, gW, bi, bi)
	a = m.M
	if o == bi {
		f = bi
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = Fn3825(m, l0, gX)
	a = m.M
	if aq == 0 {
		e = o
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+820)))
	gZ = Fn2355(m, o, gY, aq)
	a = m.M
	if gZ == -1 {
		c = o
		d = aq
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto ak
	}
	Fn2323(m, aq)
	a = m.M
ak:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch g0 + -1 {
	default:
	case 1:
		goto bG
	case 2:
		goto bH
	case 3:
		goto bI
	case 4:
		goto bJ
	case 5:
		goto bK
	case 6:
		goto bL
	case 7:
		goto bM
	case 8:
		goto bN
	case 9:
		goto bO
	case 10:
		goto bP
	case 11:
		goto bQ
	case 12:
		goto bR
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	db = *(*int32)(unsafe.Add(a, uint32(b1)))
	if db < 1073741824 {
		l = b1
		p = db
		goto f
	}
	i = b1
g:
	if i == 0 {
		e = o
		goto b
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	g2 = Fn2355(m, o, g1, i)
	a = m.M
	if g2 == -1 {
		c = o
		d = i
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	if dp != 0 {
		goto al
	}
	Fn2323(m, i)
	a = m.M
al:
	g3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ar = Fn3825(m, l0, g3)
	a = m.M
	if ar == 0 {
		e = o
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+908)))
	g5 = Fn2355(m, o, g4, ar)
	a = m.M
	if g5 == -1 {
		c = o
		d = ar
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		b = o
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr == 0 {
		g = o
		h = ar
		goto e
	}
	b = o
	goto c
av:
	bh = 0
	gP = *(*int32)(unsafe.Add(a, uint32(l0+388)))
	A = Fn2865(m, gP, bh, bh)
	a = m.M
	if A == bh {
		f = bh
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ao = Fn3825(m, l0, gQ)
	a = m.M
	if ao == 0 {
		e = A
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	gS = Fn2355(m, A, gR, ao)
	a = m.M
	if gS == -1 {
		c = A
		d = ao
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto am
	}
	Fn2323(m, ao)
	a = m.M
am:
	gT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ap = Fn3825(m, l0, gT)
	a = m.M
	if ap == 0 {
		e = A
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	gV = Fn2355(m, A, gU, ap)
	a = m.M
	if gV == -1 {
		c = A
		d = ap
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		b = A
		goto c
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 == 0 {
		g = A
		h = ap
		goto e
	}
	b = A
	goto c
au:
	bg = 0
	gI = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	N = Fn2865(m, gI, bg, bg)
	a = m.M
	if N == bg {
		f = bg
		goto d
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if gJ != 1 {
		goto bS
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if cY < 1073741824 {
		c0 = cY
		b0 = bY
		goto an
	}
	ab = bY
ao:
	gK = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	gL = Fn2355(m, N, gK, ab)
	a = m.M
	if gL == -1 {
		c = N
		d = ab
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		goto ap
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2
	if c2 != 0 {
		goto ap
	}
	Fn2323(m, ab)
	a = m.M
ap:
	gM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	an = Fn3824(m, l0, gM, 1592)
	a = m.M
	if an == 0 {
		e = N
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	gO = Fn2355(m, N, gN, an)
	a = m.M
	if gO == -1 {
		c = N
		d = an
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		b = N
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 == 0 {
		g = N
		h = an
		goto e
	}
	b = N
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b0))) = c0 + 1
	ab = b0
	goto ao
bS:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cZ {
		ab = bZ
		goto ao
	}
	c0 = cZ
	b0 = bZ
	goto an
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	i = l
	goto g
bR:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	dn = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= dn {
		i = cd
		goto g
	}
	l = cd
	p = dn
	goto f
bQ:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	dm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if dm < 1073741824 {
		l = cc
		p = dm
		goto f
	}
	i = cc
	goto g
bP:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	dl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dl < 1073741824 {
		l = cb
		p = dl
		goto f
	}
	i = cb
	goto g
bO:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	dk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dk < 1073741824 {
		l = ca
		p = dk
		goto f
	}
	i = ca
	goto g
bN:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	dj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dj < 1073741824 {
		l = b9
		p = dj
		goto f
	}
	i = b9
	goto g
bM:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+276)))
	di = *(*int32)(unsafe.Add(a, uint32(b8)))
	if di < 1073741824 {
		l = b8
		p = di
		goto f
	}
	i = b8
	goto g
bL:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+436)))
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dh < 1073741824 {
		l = b7
		p = dh
		goto f
	}
	i = b7
	goto g
bK:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	dg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dg < 1073741824 {
		l = b6
		p = dg
		goto f
	}
	i = b6
	goto g
bJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	df = *(*int32)(unsafe.Add(a, uint32(b5)))
	if df < 1073741824 {
		l = b5
		p = df
		goto f
	}
	i = b5
	goto g
bI:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	de = *(*int32)(unsafe.Add(a, uint32(b4)))
	if de < 1073741824 {
		l = b4
		p = de
		goto f
	}
	i = b4
	goto g
bH:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+376)))
	dd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if dd < 1073741824 {
		l = b3
		p = dd
		goto f
	}
	i = b3
	goto g
bG:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+484)))
	dc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dc < 1073741824 {
		l = b2
		p = dc
		goto f
	}
	i = b2
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(be))) = bk + 1
	C = be
	goto l
bF:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+536)))
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= dv {
		C = ch
		goto l
	}
	bk = dv
	be = ch
	goto k
bE:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+528)))
	du = *(*int32)(unsafe.Add(a, uint32(cg)))
	if du < 1073741824 {
		bk = du
		be = cg
		goto k
	}
	C = cg
	goto l
bD:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+412)))
	dt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dt < 1073741824 {
		bk = dt
		be = cf
		goto k
	}
	C = cf
	goto l
bs:
	eh = 0
	bx = *(*int32)(unsafe.Add(a, _consts[3]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	if by == eh {
		goto bT
	}
	ir = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12]))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13]))) = is + -1
	Fn2386(m, by)
	a = m.M
	x = by
bU:
	if ag != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
bW:
	en = *(*int32)(unsafe.Add(a, _consts[3]))
	eo = *(*int32)(unsafe.Add(a, uint32(en+3836)))
	ep = eo + 4
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ci = x + -8
	*(*int32)(unsafe.Add(a, uint32(eq))) = ci
	er = x + -4
	iu = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = eq | iu&3
	*(*int32)(unsafe.Add(a, uint32(x+16))) = ag
	*(*int32)(unsafe.Add(a, uint32(x+8))) = ag
	es = en + 3824
	iv = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = iv + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = eo
	*(*int32)(unsafe.Add(a, uint32(ep))) = ci
	aO = x
	goto Z
aq:
	aO = em
	goto Z
bT:
	ei = Fn4588(m, 19608672)
	a = m.M
	if ei == 0 {
		em = eh
		goto aq
	}
	x = ei
	goto bU
bV:
	ej = Fn2580(m, ag, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+12))) = ej
	if ej != 0 {
		goto bW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = el
	if el != 0 {
		goto ar
	}
	Fn2323(m, x)
	a = m.M
ar:
	it = Fn4493(m)
	a = m.M
	em = it
	goto aq
h:
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
	z = y
	goto i
bC:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+404)))
	eD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741824 <= eD {
		z = cs
		goto i
	}
	y = cs
	I = eD
	goto h
bB:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	eC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if eC < 1073741824 {
		y = cr
		I = eC
		goto h
	}
	z = cr
	goto i
bA:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	eB = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eB < 1073741824 {
		y = cq
		I = eB
		goto h
	}
	z = cq
	goto i
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	eA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if eA < 1073741824 {
		y = cp
		I = eA
		goto h
	}
	z = cp
	goto i
by:
	co = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	ez = *(*int32)(unsafe.Add(a, uint32(co)))
	if ez < 1073741824 {
		y = co
		I = ez
		goto h
	}
	z = co
	goto i
bx:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+208)))
	ey = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ey < 1073741824 {
		y = cn
		I = ey
		goto h
	}
	z = cn
	goto i
bw:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+304)))
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	if ex < 1073741824 {
		y = cm
		I = ex
		goto h
	}
	z = cm
	goto i
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+312)))
	ew = *(*int32)(unsafe.Add(a, uint32(cl)))
	if ew < 1073741824 {
		y = cl
		I = ew
		goto h
	}
	z = cl
	goto i
bu:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+396)))
	ev = *(*int32)(unsafe.Add(a, uint32(ck)))
	if ev < 1073741824 {
		y = ck
		I = ev
		goto h
	}
	z = ck
	goto i
bp:
	V = eT
	goto bq
bj:
	X = e5
	goto bk
bm:
	Y = e9
	goto bn
be:
	Z = ff
	goto bf
y:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cw + 1
	O = bH
	goto z
bi:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	fl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741824 <= fl {
		O = cv
		goto z
	}
	cw = fl
	bH = cv
	goto y
bh:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	fk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fk < 1073741824 {
		cw = fk
		bH = cu
		goto y
	}
	O = cu
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cA + 1
	P = bJ
	goto x
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	fu = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741824 <= fu {
		P = cz
		goto x
	}
	cA = fu
	bJ = cz
	goto w
bc:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	ft = *(*int32)(unsafe.Add(a, uint32(cy)))
	if ft < 1073741824 {
		cA = ft
		bJ = cy
		goto w
	}
	P = cy
	goto x
u:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cE + 1
	Q = bL
	goto v
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	fB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741824 <= fB {
		Q = cD
		goto v
	}
	cE = fB
	bL = cD
	goto u
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	fA = *(*int32)(unsafe.Add(a, uint32(cC)))
	if fA < 1073741824 {
		cE = fA
		bL = cC
		goto u
	}
	Q = cC
	goto v
a5:
	aa = fE
	goto a6
s:
	*(*int32)(unsafe.Add(a, uint32(bN))) = cI + 1
	S = bN
	goto t
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	fK = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741824 <= fK {
		S = cH
		goto t
	}
	cI = fK
	bN = cH
	goto s
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if fJ < 1073741824 {
		cI = fJ
		bN = cG
		goto s
	}
	S = cG
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + 1
	T = bP
	goto r
a4:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	fR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= fR {
		T = cL
		goto r
	}
	cM = fR
	bP = cL
	goto q
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if fQ < 1073741824 {
		cM = fQ
		bP = cK
		goto q
	}
	T = cK
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cQ + 1
	U = bR
	goto p
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741824 <= fY {
		U = cP
		goto p
	}
	cQ = fY
	bR = cP
	goto o
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	fX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fX < 1073741824 {
		cQ = fX
		bR = cO
		goto o
	}
	U = cO
	goto p
bX:
	cS = f8
	goto a0
aY:
	f9 = Fn4588(m, 19608672)
	a = m.M
	if f9 == 0 {
		goto bX
	}
	aj = f9
	goto aZ
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, bf, b, p, T, bg, v, U, bh, bi, bj, bk, bl, G, bm int32
	var bn, V, bo, bp, H, c, I, i, W, w, x, bq, br, X, d, Y int32
	var Z, aa, bs, ab, ac, ad, ae, af, J, ag, bt, ah, bu, f, ai, y int32
	var bv, bw, aj, ak, al, bx, am, an, ao, z, A, by, bz, ap, j, aq int32
	var ar, as, at, K, au, bA, av, bB, L, k, bC, bD, aw, ax, N, l int32
	var ay, B, C, bE, bF, az, e, aA, aB, aC, bG, aD, aE, aF, aG, aH int32
	var O, aI, bH, aJ, bI, g, aK, D, bJ, bK, aL, aM, aN, bL, aO, aP int32
	var aQ, E, F, bM, bN, aR, n, aS, aT, aU, aV, P, aW, bO, aX, bP int32
	var Q, o, bQ, bR, aY, aZ, bS, q, bT, bU, a0, a1, bV, r, bW, bX int32
	var a2, a3, bY, s, bZ, b0, a4, a5, b1, t, b2, b3, a6, a7, b4, u int32
	var b5, b6, a8, a9, h, ba, bb, bc, bd, be int32
	_, _ = bk, bo
	if l1 == 0 {
		return 19619644
	}
	R = 16855291
	S = 0
	bf = m.G0
	b = bf - 112
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(p+788)))
	if uint32(T) <= uint32(b) {
		G = S
		goto g
	}
	if uint32(b) < uint32(T+-16384) {
		G = S
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if uint32(b) < uint32(bg) {
		goto u
	}
	v = p + 44
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	bh = *(*int32)(unsafe.Add(a, uint32(p+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	bi = base.I32_div_s(bh-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[19]))
	bk = Fn4459(m, p, bj, 16832682, b+16)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + -1
v:
	G = base.B2i32(U == 0)
g:
	m.G0 = b + 112
	if G != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	H = 0
	c = Fn2865(m, bp, H, H)
	a = m.M
	if c == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < i {
		goto x
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto a
	}
	if i < 1 {
		k = f
		goto e
	}
	ai = i
	y = 0
y:
	bv = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+y)))
	aj = Fn3861(m, l0, bw)
	a = m.M
	if aj != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto a
	}
	bc = f
A:
	Fn2323(m, bc)
	a = m.M
d:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return 0
u:
	bm = *(*int32)(unsafe.Add(a, uint32(p+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	bn = base.I32_div_s(bm-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	V = b + 32
	bo = Fn9512(m, V, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto d
e:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+896)))
	bD = Fn2355(m, c, bC, k)
	a = m.M
	if bD == -1 {
		h = k
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 0 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < l {
		goto C
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	g = 0
j:
	if g == 0 {
		goto a
	}
	if l < 1 {
		o = g
		goto f
	}
	aK = l
	D = 0
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+D)))
	aL = Fn3861(m, l0, bK)
	a = m.M
	if aL != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN == 0 {
		bc = g
		goto A
	}
	goto a
w:
	an = 0
	ao = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	if A == ao {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))) = bz + -1
	Fn2386(m, A)
	a = m.M
	j = A
G:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	K = j + -8
	*(*int32)(unsafe.Add(a, uint32(at))) = K
	au = j + -4
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | bA&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = an
	*(*int32)(unsafe.Add(a, uint32(j+8))) = an
	av = aq + 3824
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bB + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = K
	L = j
H:
	if L == 0 {
		goto a
	}
	k = L
	goto e
x:
	W = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	if x == W {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))) = br + -1
	Fn2386(m, x)
	a = m.M
	d = x
J:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
L:
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = d + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = J
	ag = d + -4
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | bt&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = i
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	ah = ac + 3824
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = J
	f = d
	goto h
k:
	f = ab
	goto h
I:
	X = Fn4588(m, 19608672)
	a = m.M
	if X == 0 {
		ab = W
		goto k
	}
	d = X
	goto J
K:
	Y = Fn2580(m, i, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Y
	if Y != 0 {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	bs = Fn4493(m)
	a = m.M
	ab = bs
	goto k
z:
	bx = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(bx+y))) = aj
	am = ai + -1
	if am != 0 {
		ai = am
		y = y + 4
		goto y
	}
	k = f
	goto e
M:
	L = ao
	goto H
F:
	ap = Fn4588(m, 19608672)
	a = m.M
	if ap == 0 {
		goto M
	}
	j = ap
	goto G
b:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
	goto d
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	bR = Fn2355(m, c, bQ, o)
	a = m.M
	if bR == -1 {
		h = o
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto m
	}
	Fn2323(m, o)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = Fn3861(m, l0, bS)
	a = m.M
	if q == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+992)))
	bU = Fn2355(m, c, bT, q)
	a = m.M
	if bU == -1 {
		h = q
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = Fn3824(m, l0, bV, 1601)
	a = m.M
	if r == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+816)))
	bX = Fn2355(m, c, bW, r)
	a = m.M
	if bX == -1 {
		h = r
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto o
	}
	Fn2323(m, r)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = Fn3824(m, l0, bY, 1592)
	a = m.M
	if s == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+800)))
	b0 = Fn2355(m, c, bZ, s)
	a = m.M
	if b0 == -1 {
		h = s
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 != 0 {
		goto p
	}
	Fn2323(m, s)
	a = m.M
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = Fn3861(m, l0, b1)
	a = m.M
	if t == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+804)))
	b3 = Fn2355(m, c, b2, t)
	a = m.M
	if b3 == -1 {
		h = t
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto q
	}
	Fn2323(m, t)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	u = Fn3824(m, l0, b4, 1592)
	a = m.M
	if u == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+696)))
	b6 = Fn2355(m, c, b5, u)
	a = m.M
	if b6 == -1 {
		h = u
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto r
	}
	Fn2323(m, u)
	a = m.M
r:
	return c
B:
	aP = 0
	aQ = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	if F == aQ {
		goto N
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = bN + -1
	Fn2386(m, F)
	a = m.M
	n = F
O:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+3836)))
	aU = aT + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	P = n + -8
	*(*int32)(unsafe.Add(a, uint32(aV))) = P
	aW = n + -4
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV | bO&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aP
	aX = aS + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	Q = n
P:
	if Q == 0 {
		goto a
	}
	o = Q
	goto f
C:
	ay = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	if C == ay {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13]))) = bF + -1
	Fn2386(m, C)
	a = m.M
	e = C
R:
	if l != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
T:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = e + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = O
	aI = e + -4
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bH&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	aJ = aE + 3824
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = O
	g = e
	goto j
s:
	g = aD
	goto j
Q:
	az = Fn4588(m, 19608672)
	a = m.M
	if az == 0 {
		aD = ay
		goto s
	}
	e = az
	goto R
S:
	aA = Fn2580(m, l, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aA
	if aA != 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	Fn2323(m, e)
	a = m.M
t:
	bG = Fn4493(m)
	a = m.M
	aD = bG
	goto s
E:
	bL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(bL+D))) = aL
	aO = aK + -1
	if aO != 0 {
		aK = aO
		D = D + 4
		goto D
	}
	o = g
	goto f
U:
	Q = aQ
	goto P
N:
	aR = Fn4588(m, 19608672)
	a = m.M
	if aR == 0 {
		goto U
	}
	n = aR
	goto O
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, S, b, g, s, T, n, t, U, V, W, X, Y, o, Z int32
	var aa, u, ab, ac, p, c, v, e, w, ad, ae, x, y, af, h, ag int32
	var ah, z, A, B, f, C, ai, aj, D, E, ak, i, al, am, F, G int32
	var an, j, ao, ap, H, I, aq, k, ar, as, J, K, at, l, au, av int32
	var L, N, d, O, P, Q, R int32
	_, _ = X, ab
	if l1 == 0 {
		return 19619644
	}
	q = 16855291
	r = 0
	S = m.G0
	b = S - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(s) <= uint32(b) {
		o = r
		goto e
	}
	if uint32(b) < uint32(s+-16384) {
		o = r
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(b) < uint32(T) {
		goto m
	}
	n = g + 44
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	U = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	V = base.I32_div_s(U-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	X = Fn4459(m, g, W, 16832682, b+16)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + -1
n:
	o = base.B2i32(t == 0)
e:
	m.G0 = b + 112
	if o != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+604)))
	p = 0
	c = Fn2865(m, ac, p, p)
	a = m.M
	if c == p {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto o
	}
	e = 19619644
p:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	ae = Fn2355(m, c, ad, e)
	a = m.M
	if ae == -1 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = Fn3825(m, l0, af)
	a = m.M
	if h == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	ah = Fn2355(m, c, ag, h)
	a = m.M
	if ah == -1 {
		d = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if B != 0 {
		goto r
	}
	f = 19619644
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	aj = Fn2355(m, c, ai, f)
	a = m.M
	if aj == -1 {
		d = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Fn1784(m, ak)
	a = m.M
	if i == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	am = Fn2355(m, c, al, i)
	a = m.M
	if am < 0 {
		d = i
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = Fn1784(m, an)
	a = m.M
	if j == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	ap = Fn2355(m, c, ao, j)
	a = m.M
	if ap < 0 {
		d = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = Fn1784(m, aq)
	a = m.M
	if k == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	as = Fn2355(m, c, ar, k)
	a = m.M
	if as < 0 {
		d = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = Fn1784(m, at)
	a = m.M
	if l == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	av = Fn2355(m, c, au, l)
	a = m.M
	if av < 0 {
		d = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	Fn2323(m, l)
	a = m.M
l:
	return c
b:
	return 0
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	aa = base.I32_div_s(Z-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	u = b + 32
	ab = Fn9512(m, u, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e = v
	goto p
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
a:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
	goto d
c:
	goto d
r:
	f = B
	goto s
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if l1 != 19619644 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = c1
b:
	m.G0 = b + 160
	return c
aA:
	iu = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	iv = Fn2340(m, l1, iu, b+156)
	a = m.M
	if !(0 <= iv) {
		c = -1
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == 0 {
		iw = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, iw, 16852682)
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
	c3 = 16908871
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
	iC = *(*int32)(unsafe.Add(a, _consts[19]))
	iD = Fn4459(m, P, iC, 16832682, d+16)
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
	iM = Fn4454(m, iL, 16962100, b)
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
	iH = Fn9512(m, c6, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	iN = m.G0
	ay = iN - 16
	m.G0 = ay
	iO = Fn1789(m, ap, ay+12)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if iP == 0 {
		i = iO
		goto aF
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, iQ, 16788227)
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
	Fn2323(m, az)
	a = m.M
m:
	iT = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	iU = Fn2340(m, l1, iT, b+156)
	a = m.M
	if !(0 <= iU) {
		c = -1
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bw == 0 {
		iV = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, iV, 16852584)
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
	dd = 16908871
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
	i1 = *(*int32)(unsafe.Add(a, _consts[19]))
	i2 = Fn4459(m, Q, i1, 16832682, e+16)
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
	jc = Fn4454(m, jb, 16962100, aB)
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
	Fn2323(m, aC)
	a = m.M
n:
	je = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	jf = Fn2340(m, l1, je, b+156)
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
	i6 = Fn9512(m, dg, 80, 16832638, e)
	a = m.M
	Fn5245(m, 16868904, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dh = -1
	di = Fn1791(m, aq)
	a = m.M
	if di != dh {
		goto aM
	}
	jd = Fn4469(m)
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
		Fn4467(m, jh, 16852633)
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
	ji = Fn4010(m, dm, 16908871)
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
	jn = Fn4454(m, jm, 16962100, aD)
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
	Fn2323(m, aE)
	a = m.M
o:
	jp = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	jq = Fn2340(m, l1, jp, b+156)
	a = m.M
	if 0 <= jq {
		goto aO
	}
	c = -1
	goto b
aN:
	do = -1
	dp = Fn1791(m, bA)
	a = m.M
	if dp != do {
		goto aP
	}
	jo = Fn4469(m)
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
		Fn4467(m, js, 16852531)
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
	jt = Fn4010(m, dt, 16908871)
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
	jy = Fn4454(m, jx, 16962100, aF)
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
	Fn2323(m, aG)
	a = m.M
p:
	jA = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = Fn614(m, jB, l1, jA)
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
	jD = Fn2340(m, l1, jC, b+156)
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
	Fn4467(m, jF, 16888417)
	a = m.M
	c = dA
	goto b
aQ:
	dv = -1
	dw = Fn1791(m, bE)
	a = m.M
	if dw != dv {
		goto aT
	}
	jz = Fn4469(m)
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
	dI = Fn614(m, jP, l1, jO)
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
	jR = Fn2340(m, l1, jQ, b+156)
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
	jG = Fn4010(m, dC, 16909738)
	a = m.M
	bH = base.B2i32(jG != 0)
R:
	m.G0 = bG
	if bH != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jI = Fn3831(m, l0, jH, b+140, l3)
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
	Fn2323(m, aH)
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
	Fn4467(m, jN, 16888376)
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
	t = Fn5197(m, l3, 36)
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
	dT = Fn614(m, j2, l1, j1)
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
	j4 = Fn2340(m, l1, j3, b+156)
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
		Fn4467(m, jT, 16853244)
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
	jU = Fn4010(m, dK, 16908904)
	a = m.M
	bJ = base.B2i32(jU != 0)
T:
	m.G0 = bI
	if bJ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jV = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	dM = Fn1701(m, jV, u)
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
	Fn2323(m, u)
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
	Fn2323(m, aJ)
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
	Fn4467(m, j0, 16853199)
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
	v = Fn5197(m, l3, 36)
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
	eu = Fn614(m, kt, l1, ks)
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
	kv = Fn2340(m, l1, ku, b+156)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
	if aR == ex {
		goto a3
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12]))) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13]))) = kx + -1
	Fn2386(m, aR)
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
	eH = Fn9547(m, eG, 46)
	a = m.M
	if eH != 0 {
		goto a7
	}
	eI = eG
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	kC = Fn4454(m, kB, 16827751, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	if aM == dW {
		goto ba
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12]))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13]))) = j6 + -1
	Fn2386(m, aM)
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
	d6 = Fn9547(m, d5, 46)
	a = m.M
	if d6 != 0 {
		goto be
	}
	d7 = d5
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	kb = Fn4454(m, ka, 16828896, b+16)
	a = m.M
	goto a
bg:
	aN = dW
	goto bc
ba:
	dX = Fn4588(m, 19608672)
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
	kc = Fn4493(m)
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
	kg = Fn4010(m, ec, 16910217)
	a = m.M
	bQ = base.B2i32(kg != 0)
V:
	m.G0 = bP
	if bQ != 0 {
		goto a
	}
	kh = Fn3879(m, l0, T, b+140, l3)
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
	Fn2323(m, T)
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
	kj = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, kj, 16859370)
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
		kd = Fn4493(m)
		a = m.M
		S = 0
		goto t
	}
	bN = bM + 12
	R = Fn5197(m, l3, bN)
	a = m.M
	if R != 0 {
		goto bo
	}
	ke = Fn4493(m)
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
	kq = Fn4493(m)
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
	Fn2323(m, aP)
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
	k = Fn2579(m, 8208)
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
	fE = Fn614(m, lk, l1, lj)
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
	lm = Fn2340(m, l1, ll, b+156)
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
	Fn4467(m, lo, 16807287)
	a = m.M
	c = w
	goto b
bz:
	aS = ex
	goto a5
a3:
	ey = Fn4588(m, 19608672)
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
	kD = Fn4493(m)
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
	kH = Fn4010(m, eN, 16909522)
	a = m.M
	b0 = base.B2i32(kH != 0)
Y:
	m.G0 = bZ
	if b0 != 0 {
		goto a
	}
	kI = Fn3831(m, l0, W, b+136, l3)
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
	Fn2323(m, W)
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
	kK = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, kK, 16858204)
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
		kE = Fn4493(m)
		a = m.M
		V = 0
		goto u
	}
	bX = bW + 12
	U = Fn5197(m, l3, bX)
	a = m.M
	if U != 0 {
		goto bH
	}
	kF = Fn4493(m)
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
	kN = Fn2340(m, l1, kM, b+156)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	if aW == eW {
		goto bK
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12]))) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13]))) = kP + -1
	Fn2386(m, aW)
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
	e6 = Fn9547(m, e5, 46)
	a = m.M
	if e6 != 0 {
		goto bO
	}
	e7 = e5
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	kU = Fn4454(m, kT, 16828837, b+48)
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
	Fn2323(m, aU)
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
	eX = Fn4588(m, 19608672)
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
	kV = Fn4493(m)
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
	kZ = Fn4010(m, fc, 16909522)
	a = m.M
	b8 = base.B2i32(kZ != 0)
ab:
	m.G0 = b7
	if b8 != 0 {
		goto a
	}
	k0 = Fn3879(m, l0, Z, b+136, l3)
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
	Fn2323(m, Z)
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
	k2 = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, k2, 16859310)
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
		kW = Fn4493(m)
		a = m.M
		Y = 0
		goto v
	}
	b5 = b4 + 12
	X = Fn5197(m, l3, b5)
	a = m.M
	if X != 0 {
		goto bY
	}
	kX = Fn4493(m)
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
	k5 = Fn2340(m, l1, k4, b+156)
	a = m.M
	if k5 < 0 {
		c = as
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aa == 0 {
		goto b0
	}
	if aa != 19619644 {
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
	Fn2323(m, aa)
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
	lh = Fn4493(m)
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
	Fn2323(m, aZ)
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
	k6 = Fn4010(m, fm, 16909522)
	a = m.M
	cb = base.B2i32(k6 != 0)
ae:
	m.G0 = ca
	if cb != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cc = b + 140
	k7 = base.B2i32(D == 19619644)
	if D == 19619644 {
		goto af
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if k8 == 19646544 {
		goto af
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, k9, 16835296)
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
	Fn2323(m, a1)
	a = m.M
	goto f
af:
	if k7 != 0 {
		fo = 0
		*(*int32)(unsafe.Add(a, uint32(cc))) = fo
		a0 = fo
		goto x
	}
	la = Fn5198(m, l3, D)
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
	n = Fn2579(m, 8208)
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
	g1 = Fn614(m, mz, l1, my)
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
	mB = Fn2340(m, l1, mA, b+156)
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
	lp = Fn4010(m, fG, 16907996)
	a = m.M
	cg = base.B2i32(lp != 0)
ag:
	m.G0 = cf
	if cg != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lr = Fn3831(m, l0, lq, b+140, l3)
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
	Fn2323(m, a2)
	a = m.M
y:
	ls = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	lt = Fn2340(m, l1, ls, b+156)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[12])))
	if a4 == fM {
		goto cd
	}
	lu = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[12]))) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13]))) = lv + -1
	Fn2386(m, a4)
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
	fW = Fn9547(m, fV, 46)
	a = m.M
	if fW != 0 {
		goto ch
	}
	fX = fV
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fX
	lA = Fn4454(m, lz, 16828726, b+64)
	a = m.M
	goto a
cj:
	a5 = fM
	goto cf
cd:
	fN = Fn4588(m, 19608672)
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
	lB = Fn4493(m)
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
	lF = Fn4010(m, f2, 16907996)
	a = m.M
	cn = base.B2i32(lF != 0)
ah:
	m.G0 = cm
	if cn != 0 {
		goto a
	}
	lG = Fn3879(m, l0, ad, b+136, l3)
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
	Fn2323(m, ad)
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
	lI = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, lI, 16859197)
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
		lC = Fn4493(m)
		a = m.M
		ac = 0
		goto z
	}
	ck = cj + 12
	ab = Fn5197(m, l3, ck)
	a = m.M
	if ab != 0 {
		goto cr
	}
	lD = Fn4493(m)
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
	lL = Fn2340(m, l1, lK, b+156)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12])))
	if a9 == gb {
		goto cu
	}
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12]))) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[13]))) = lN + -1
	Fn2386(m, a9)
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
	gl = Fn9547(m, gk, 46)
	a = m.M
	if gl != 0 {
		goto cy
	}
	gm = gk
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gm
	lS = Fn4454(m, lR, 16828166, b+80)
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
	Fn2323(m, a7)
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
	gc = Fn4588(m, 19608672)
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
	lT = Fn4493(m)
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
	lY = Fn4010(m, gr, 16907996)
	a = m.M
	cu = base.B2i32(lY != 0)
al:
	m.G0 = ct
	if cu != 0 {
		goto a
	}
	cv = b + 136
	lZ = base.B2i32(f == 19619644)
	if f == 19619644 {
		goto am
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l4 == 19646544 {
		goto am
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, l5, 16835296)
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
	Fn2323(m, f)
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
	l9 = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, l9, 16858627)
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
		lU = Fn4493(m)
		a = m.M
		af = 0
		goto A
	}
	cs = cr + 12
	ae = Fn5197(m, l3, cs)
	a = m.M
	if ae != 0 {
		goto cH
	}
	lV = Fn4493(m)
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
	Fn2323(m, bd)
	a = m.M
C:
	mb = *(*int32)(unsafe.Add(a, uint32(l0+812)))
	mc = Fn2340(m, l1, mb, b+156)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[12])))
	if bf == gC {
		goto cK
	}
	md = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[12]))) = md
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13]))) = me + -1
	Fn2386(m, bf)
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
	gM = Fn9547(m, gL, 46)
	a = m.M
	if gM != 0 {
		goto cO
	}
	gN = gL
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gN
	mj = Fn4454(m, mi, 16828665, b+96)
	a = m.M
	goto a
am:
	if lZ != 0 {
		gt = 0
		*(*int32)(unsafe.Add(a, uint32(cv))) = gt
		bc = gt
		goto B
	}
	l6 = Fn5198(m, l3, f)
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
	gD = Fn4588(m, 19608672)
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
	mk = Fn4493(m)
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
	mo = Fn4010(m, gS, 16907996)
	a = m.M
	cC = base.B2i32(mo != 0)
ao:
	m.G0 = cB
	if cC != 0 {
		goto a
	}
	mp = Fn3879(m, l0, ai, b+136, l3)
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
	Fn2323(m, ai)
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
	mr = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, mr, 16859135)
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
		ml = Fn4493(m)
		a = m.M
		ah = 0
		goto D
	}
	cz = cy + 12
	ag = Fn5197(m, l3, cz)
	a = m.M
	if ag != 0 {
		goto cZ
	}
	mm = Fn4493(m)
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
	Fn4467(m, mx, 16807248)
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
	Fn2323(m, bi)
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
	h = Fn5197(m, l3, 36)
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
	hm = Fn614(m, mQ, l1, mP)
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
	mS = Fn2340(m, l1, mR, b+156)
	a = m.M
	if mS < 0 {
		c = hn
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ak == 0 {
		goto c3
	}
	if ak != 19619644 {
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
	Fn2323(m, ak)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
i:
	mW = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	mX = Fn2340(m, l1, mW, b+156)
	a = m.M
	if mX < 0 {
		c = hn
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if al == 0 {
		goto c5
	}
	if al != 19619644 {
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
	Fn2323(m, al)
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
	na = Fn4493(m)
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
	if aj != 19619644 {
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
	Fn2323(m, aj)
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
	mN = Fn4493(m)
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
	mC = Fn4010(m, g5, 16908472)
	a = m.M
	cF = base.B2i32(mC != 0)
as:
	m.G0 = cE
	if cF != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cG = b + 140
	mD = base.B2i32(K == 19619644)
	if K == 19619644 {
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if mE == 19646544 {
		goto at
	}
	mF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, mF, 16835296)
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
	Fn2323(m, bl)
	a = m.M
	goto k
at:
	if mD != 0 {
		g7 = 0
		*(*int32)(unsafe.Add(a, uint32(cG))) = g7
		bk = g7
		goto H
	}
	mG = Fn5198(m, l3, K)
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
	o = Fn2579(m, 8208)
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
	hP = Fn614(m, nd, l1, nc)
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
	nf = Fn2340(m, l1, ne, b+156)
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
	mT = Fn4010(m, hr, 16908098)
	a = m.M
	cK = base.B2i32(mT != 0)
au:
	m.G0 = cJ
	if cK != 0 {
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mV = Fn3879(m, l0, mU, b+140, l3)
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
	Fn2323(m, bm)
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
	mY = Fn4010(m, hy, 16908098)
	a = m.M
	cM = base.B2i32(mY != 0)
av:
	m.G0 = cL
	if cM != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cN = b + 136
	mZ = base.B2i32(L == 19619644)
	if L == 19619644 {
		goto aw
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if m0 == 19646544 {
		goto aw
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, m1, 16835296)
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
	Fn2323(m, bo)
	a = m.M
	goto j
aw:
	if mZ != 0 {
		hA = 0
		*(*int32)(unsafe.Add(a, uint32(cN))) = hA
		bn = hA
		goto I
	}
	m2 = Fn5198(m, l3, L)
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
	q = Fn2579(m, 8208)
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
	nE = Fn4454(m, nD, 16959159, b+128)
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	if bq == hS {
		goto ds
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12]))) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13]))) = nh + -1
	Fn2386(m, bq)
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
	h2 = Fn9547(m, h1, 46)
	a = m.M
	if h2 != 0 {
		goto dw
	}
	h3 = h1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h3
	nm = Fn4454(m, nl, 16828783, b+112)
	a = m.M
	goto a
dy:
	br = hS
	goto du
ds:
	hT = Fn4588(m, 19608672)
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
	nn = Fn4493(m)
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
	nr = Fn4010(m, h8, 16908540)
	a = m.M
	cW = base.B2i32(nr != 0)
ax:
	m.G0 = cV
	if cW != 0 {
		goto a
	}
	ns = Fn3879(m, l0, ao, b+140, l3)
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
	Fn2323(m, ao)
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
	nu = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, nu, 16859255)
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
		no = Fn4493(m)
		a = m.M
		an = 0
		goto J
	}
	cT = cS + 12
	am = Fn5197(m, l3, cT)
	a = m.M
	if am != 0 {
		goto dG
	}
	np = Fn4493(m)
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
	nB = Fn4493(m)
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
	Fn2323(m, bt)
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
	r = Fn2579(m, 8208)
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
	Fn2323(m, bu)
	a = m.M
	c = c0
	goto b
}
func Fn5089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bs, bt, b, bu, W, bv, X, Y, i, bw, Z, aa, ab, ac, j, bx int32
	var c, r, ad, s, ae, af, t, ag, ah, by, u, ai, bz, v, bA, k int32
	var bB, aj, ak, bC, w, al, am, an, ao, ap, aq, bD, ar, bE, as, bF int32
	var d, x, y, at, bG, au, bH, av, z, aw, l, bI, A, bJ, bK, ax int32
	var ay, bL, B, az, aA, aB, aC, aD, aE, bM, aF, bN, aG, bO, e, C int32
	var D, aH, bP, aI, bQ, aJ, E, aK, n, bR, F, bS, aL, aM, bT, G int32
	var aN, aO, aP, aQ, aR, aS, bU, aT, bV, aU, bW, f, H, I, aV, bX int32
	var aW, bY, aX, J, aY, o, bZ, K, b0, aZ, a0, b1, L, a1, a2, a3 int32
	var a4, a5, a6, b2, a7, b3, a8, b4, g, N, O, a9, b5, ba, b6, bb int32
	var P, bc, p, b7, Q, b8, bd, be, b9, R, bf, bg, bh, bi, bj, bk int32
	var ca, bl, cb, bm, cc, h, S, T, bn, cd, bo, ce, bp, U, bq, q int32
	var cf, V, cg, ch, ci, br, cj int32
	_, _, _, _, _, _ = bz, bD, bM, bU, b2, ca
	bs = 0
	bt = m.G0
	b = bt - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bs)
	bu = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bu != 0 {
		goto n
	}
	W = l1 + 8
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bv + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X < 1501 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 2
a:
	br = l1 + 8
	cj = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cj + -1
n:
	m.G0 = b + 16
	return
o:
	if l0 != 0 {
		goto p
	}
	Y = l1 + 16
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if i != bw {
		k = i
		goto b
	}
	if i == 0 {
		goto a
	}
	Z = l1 + 24
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = i - aa
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac != 0 {
		goto q
	}
	j = l1 + 12
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	if 16777216 < c {
		goto r
	}
	r = c + 1024
s:
	ad = 1
	if ad < r {
		goto t
	}
	s = ad
u:
	if s <= c^2147483647 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	goto a
p:
	if l0 != 19619644 {
		goto w
	}
	aj = l1 + 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ak != bC {
		A = ak
		goto x
	}
	w = 1
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if am == al {
		aw = al
		goto i
	}
	an = l1 + 24
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = am - ao
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 0 {
		goto y
	}
	bD = Fn9501(m, ao, 1, ap, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = ar
	bE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	l = base.B2i32(w <= bE-ar)
c:
	if l == 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	A = bI
x:
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	bJ = 78
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bJ)
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = k + 1
	bB = 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bB)
	goto a
q:
	ai = 1
	bz = Fn9501(m, aa, ai, ab, ac)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = v
	bA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if bA-v < ai {
		goto a
	}
	k = v
	goto b
v:
	ae = s + c
	af = Fn816(m, j, ae)
	a = m.M
	if -1 < af {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto d
	}
	Fn2323(m, t)
	a = m.M
d:
	if af == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	goto a
r:
	r = int32(uint32(c) >> 3)
	goto s
t:
	s = r
	goto u
z:
	by = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	u = by + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = u
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = u + ae
	k = u + ab
	goto b
w:
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	if l0 != bK {
		goto A
	}
	ax = l1 + 16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ay != bL {
		F = ay
		goto B
	}
	B = 1
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aA == az {
		aK = az
		goto j
	}
	aB = l1 + 24
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = aA - aC
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 0 {
		goto C
	}
	bM = Fn9501(m, aC, 1, aD, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = aF
	bN = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	n = base.B2i32(B <= bN-aF)
e:
	if n == 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	F = bR
B:
	*(*int32)(unsafe.Add(a, uint32(ax))) = F + 1
	bS = 83
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bS)
	goto a
i:
	l = aw
	goto c
y:
	as = l1 + 12
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	d = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	if 16777216 < d {
		goto D
	}
	x = d + 1024
E:
	if w < x {
		goto F
	}
	y = w
G:
	if !(y <= d^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
		l = 0
		goto c
	}
	at = y + d
	bG = Fn817(m, as, at)
	a = m.M
	if bG == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = au
	l = au
	goto c
D:
	x = int32(uint32(d) >> 3)
	goto E
F:
	y = x
	goto G
H:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	av = 16
	z = bH + av
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = z
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = z + at
	*(*int32)(unsafe.Add(a, uint32(l1+av))) = z + ap
	aw = 1
	goto i
A:
	if l0 != 19635908 {
		goto I
	}
	aL = l1 + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if aM != bT {
		K = aM
		goto J
	}
	G = 1
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aO == aN {
		aY = aN
		goto k
	}
	aP = l1 + 24
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = aO - aQ
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS == 0 {
		goto K
	}
	bU = Fn9501(m, aQ, 1, aR, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = aT
	bV = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	o = base.B2i32(G <= bV-aT)
f:
	if o == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	K = bZ
J:
	*(*int32)(unsafe.Add(a, uint32(aL))) = K + 1
	b0 = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b0)
	goto a
j:
	n = aK
	goto e
C:
	aG = l1 + 12
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if 16777216 < e {
		goto L
	}
	C = e + 1024
M:
	if B < C {
		goto N
	}
	D = B
O:
	if !(D <= e^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
		n = 0
		goto e
	}
	aH = D + e
	bP = Fn817(m, aG, aH)
	a = m.M
	if bP == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = aI
	n = aI
	goto e
L:
	C = int32(uint32(e) >> 3)
	goto M
N:
	D = C
	goto O
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aJ = 16
	E = bQ + aJ
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = E
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = E + aH
	*(*int32)(unsafe.Add(a, uint32(l1+aJ))) = E + aD
	aK = 1
	goto j
I:
	if l0 != 19571624 {
		goto Q
	}
	aZ = l1 + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if a0 != b1 {
		Q = a0
		goto R
	}
	L = 1
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if a2 == a1 {
		bc = a1
		goto l
	}
	a3 = l1 + 24
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = a2 - a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a6 == 0 {
		goto S
	}
	b2 = Fn9501(m, a4, 1, a5, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = a7
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	p = base.B2i32(L <= b3-a7)
g:
	if p == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = b7
R:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q + 1
	b8 = 70
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(b8)
	goto a
k:
	o = aY
	goto f
K:
	aU = l1 + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	if 16777216 < f {
		goto T
	}
	H = f + 1024
U:
	if G < H {
		goto V
	}
	I = G
W:
	if !(I <= f^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
		o = 0
		goto f
	}
	aV = I + f
	bX = Fn817(m, aU, aV)
	a = m.M
	if bX == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = aW
	o = aW
	goto f
T:
	H = int32(uint32(f) >> 3)
	goto U
V:
	I = H
	goto W
X:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aX = 16
	J = bY + aX
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = J
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = J + aV
	*(*int32)(unsafe.Add(a, uint32(l1+aX))) = J + aR
	aY = 1
	goto k
Q:
	if l0 != 19571608 {
		goto Y
	}
	bd = l1 + 16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if be != b9 {
		V = be
		goto Z
	}
	R = 1
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bg == bf {
		bq = bf
		goto m
	}
	bh = l1 + 24
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = bg - bi
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bk == 0 {
		goto aa
	}
	ca = Fn9501(m, bi, 1, bj, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = bl
	cb = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	q = base.B2i32(R <= cb-bl)
h:
	if q == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	V = cf
Z:
	*(*int32)(unsafe.Add(a, uint32(bd))) = V + 1
	cg = 84
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cg)
	goto a
l:
	p = bc
	goto g
S:
	a8 = l1 + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	if 16777216 < g {
		goto ab
	}
	N = g + 1024
ac:
	if L < N {
		goto ad
	}
	O = L
ae:
	if !(O <= g^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
		p = 0
		goto g
	}
	a9 = O + g
	b5 = Fn817(m, a8, a9)
	a = m.M
	if b5 == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ba
	p = ba
	goto g
ab:
	N = int32(uint32(g) >> 3)
	goto ac
ad:
	O = N
	goto ae
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bb = 16
	P = b6 + bb
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = P
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = P + a9
	*(*int32)(unsafe.Add(a, uint32(l1+bb))) = P + a5
	bc = 1
	goto l
Y:
	ch = Fn5091(m, l0, b+15, l1)
	a = m.M
	if ch != 0 {
		goto a
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	Fn5092(m, l0, ci, l1)
	a = m.M
	goto a
m:
	q = bq
	goto h
aa:
	bm = l1 + 12
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	if 16777216 < h {
		goto ag
	}
	S = h + 1024
ah:
	if R < S {
		goto ai
	}
	T = R
aj:
	if !(T <= h^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
		q = 0
		goto h
	}
	bn = T + h
	cd = Fn817(m, bm, bn)
	a = m.M
	if cd == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = bo
	q = bo
	goto h
ag:
	S = int32(uint32(h) >> 3)
	goto ah
ai:
	T = S
	goto aj
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bp = 16
	U = ce + bp
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = U
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = U + bn
	*(*int32)(unsafe.Add(a, uint32(l1+bp))) = U + bj
	bq = 1
	goto m
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var rl, b, h, gu, rm, rn, gv, gw, D, a4, ro, gx, gy, gz, gA, gB int32
	var rp, cu, cv, gC, rq, a5, gD, gE, a6, gF, gG, U, gH, t, rr, gI int32
	var gJ, gK, gL, a7, rs, V, cw, gM, cx, gN, gO, cy, gP, gQ, rt, cz int32
	var gR, ru, cA, rv, a8, rw, rx, W, ry, G, rz, rA, rB, rC, rD, gS int32
	var gT, gU, gV, gW, gX, gY, cB, gZ, g0, rE, rF, g1, g2, g3, rG, E int32
	var cC, cD, g4, g5, a9, rH, g6, rI, g7, g8, cE, g9, ha, cF, rJ, cG int32
	var hb, hc, hd, rK, cH, he, hf, rL, hg, cI, cJ, hh, cK, rM, cL, hi int32
	var hj, hk, rN, ba, hl, bb, hm, hn, ho, hp, hq, hr, bc, rO, X, cM int32
	var hs, cN, ht, hu, cO, hv, hw, rP, cP, hx, rQ, cQ, rR, bd, rS, hy int32
	var u, rT, hz, hA, hB, hC, be, rU, Y, cR, hD, cS, hE, hF, cT, hG int32
	var hH, rV, cU, hI, rW, cV, rX, bf, rY, cW, v, H, rZ, cX, hJ, hK int32
	var r0, hL, hM, hN, r1, r2, r3, r4, hO, r5, Z, cY, hP, cZ, r6, hQ int32
	var r7, r8, hR, c0, hS, hT, hU, r9, hV, hW, hX, hY, bg, sa, aa, c1 int32
	var hZ, c2, h0, h1, c3, h2, h3, sb, c4, h4, sc, c5, sd, bh, se, h5 int32
	var e, sf, bi, sg, bj, sh, h6, bk, si, c6, I, h7, h8, h9, ia, c7 int32
	var ib, ic, id, c8, ie, ig, sj, ab, ac, ih, bl, sk, ii, ij, ik, il int32
	var im, sl, ad, c9, in, da, io, sm, sn, db, ip, so, dc, sp, bm, iq int32
	var bn, sq, dd, ir, is, it, iu, iv, iw, sr, ix, ss, iy, st, ae, de int32
	var df, iz, su, iA, sv, iB, dg, iC, bo, sw, dh, sx, iD, sy, af, iE int32
	var iF, sz, di, w, J, sA, dj, iG, iH, sB, iI, iJ, iK, sC, sD, sE int32
	var sF, iL, sG, ag, dk, iM, dl, sH, iN, sI, sJ, iO, dm, iP, iQ, iR int32
	var sK, iS, sL, ah, iT, iU, sM, sN, dn, x, K, sO, do, iV, iW, sP int32
	var iX, iY, iZ, sQ, sR, sS, sT, i0, sU, ai, dp, i1, dq, sV, i2, sW int32
	var sX, i3, dr, i4, i5, i6, sY, ds, i7, i8, i9, ja, jb, jc, sZ, jd int32
	var s0, je, s1, aj, dt, du, jf, s2, jg, s3, jh, dv, ji, bp, s4, dw int32
	var s5, jj, s6, ak, jk, jl, s7, jm, f, s8, bq, s9, br, ta, jn, bs int32
	var tb, dx, L, jo, jp, jq, jr, dy, js, jt, ju, dz, jv, jw, tc, al int32
	var am, jx, bt, td, jy, jz, jA, jB, jC, te, an, dA, jD, dB, jE, tf int32
	var tg, dC, jF, th, dD, ti, bu, jG, tj, ao, jH, jI, tk, tl, jJ, g int32
	var tm, bv, tn, bw, to, jK, bx, tp, dE, N, jL, jM, jN, jO, dF, jP int32
	var jQ, jR, dG, jS, jT, tq, ap, aq, jU, by, tr, jV, jW, jX, jY, jZ int32
	var ts, ar, dH, j0, dI, j1, tt, tu, dJ, j2, tv, dK, tw, bz, j3, j4 int32
	var tx, dL, j5, j6, j7, j8, j9, ka, ty, kb, tz, kc, tA, as, dM, dN int32
	var kd, tB, ke, tC, kf, dO, kg, bA, tD, dP, tE, j, dQ, O, tF, dR int32
	var kh, ki, tG, kj, kk, kl, tH, tI, tJ, tK, km, tL, at, dS, kn, dT int32
	var tM, ko, tN, tO, kp, dU, kq, kr, ks, tP, tQ, kt, ku, bB, y, tR int32
	var dV, kv, kw, kx, ky, kz, kA, tS, kB, tT, kC, tU, au, dW, dX, kD int32
	var tV, kE, tW, kF, dY, kG, bC, dZ, kH, kI, kJ, kK, kL, kM, tX, kN int32
	var tY, kO, tZ, av, d0, d1, kP, t0, kQ, t1, kR, d2, kS, bD, kT, t2 int32
	var bE, d3, t3, kU, kV, t4, bF, bG, kW, bH, t5, kX, kY, kZ, k0, k1 int32
	var t6, aw, d4, k2, d5, k3, t7, t8, d6, k4, t9, d7, ua, bI, d8, k5 int32
	var k6, k7, k8, k9, la, ub, lb, uc, lc, ud, ax, d9, ea, ld, ue, le int32
	var uf, lf, eb, lg, bJ, ec, lh, li, lj, lk, ll, lm, ug, ln, uh, lo int32
	var ui, ay, ed, ee, lp, uj, lq, uk, lr, ef, ls, bK, lt, ul, bL, eg int32
	var um, lu, lv, un, bM, k, P, uo, eh, lw, lx, up, ly, lz, lA, uq int32
	var ur, us, ut, lB, uu, az, ei, lC, ej, uv, lD, uw, ux, lE, ek, lF int32
	var lG, lH, uy, Q, lI, uz, uA, uB, lJ, uC, el, lK, lL, lM, lN, lO int32
	var lP, uD, lQ, uE, lR, uF, aA, em, en, lS, uG, lT, uH, lU, eo, lV int32
	var bN, uI, ep, uJ, lW, lX, uK, eq, lY, lZ, l3, l4, l5, l6, uL, l7 int32
	var uM, l8, uN, aB, er, es, l9, uO, ma, uP, mb, et, mc, bO, uQ, eu int32
	var uR, l, ev, R, uS, ew, md, me, uT, mf, mg, mh, uU, uV, uW, uX int32
	var mi, uY, aC, ex, mj, ey, uZ, mk, u0, u1, ml, ez, mm, mn, mo, u2 int32
	var mp, mq, mr, bP, aD, u3, eA, ms, mt, mu, mv, mw, mx, u4, my, u5 int32
	var mz, u6, aE, eB, eC, mA, u7, mB, u8, mC, eD, mD, bQ, u9, eE, va int32
	var mE, mF, vb, eF, mG, mH, mI, mJ, mK, mL, vc, mM, vd, mN, ve, aF int32
	var eG, eH, mO, vf, mP, vg, mQ, eI, mR, bR, vh, eJ, eK, mS, mT, mU int32
	var mV, mW, mX, vi, mY, vj, mZ, vk, aG, eL, eM, m0, vl, m1, vm, m2 int32
	var eN, m3, bS, vn, eO, vo, eP, m4, vp, m5, m6, m7, vq, eQ, m8, m9 int32
	var na, nb, nc, nd, vr, ne, vs, nf, vt, aH, eR, eS, ng, vu, nh, vv int32
	var ni, eT, nj, bT, vw, eU, vx, eV, nk, eW, vy, vz, nl, nm, bU, vA int32
	var eX, nn, no, np, nq, nr, ns, vB, nt, vC, nu, vD, aI, eY, eZ, nv int32
	var vE, nw, vF, nx, e0, ny, bV, vG, e1, vH, e2, nz, nA, nB, nC, nD int32
	var nE, vI, nF, vJ, nG, vK, aJ, e3, e4, nH, vL, nI, vM, nJ, e5, nK int32
	var bW, vN, e6, vO, nL, nM, vP, e7, nN, nO, nP, nQ, nR, nS, vQ, nT int32
	var vR, nU, vS, aK, e8, e9, nV, vT, nW, vU, nX, fa, nY, bX, vV, fb int32
	var vW, nZ, vX, vY, vZ, v0, v1, n0, bY, fc, n1, n2, n3, n4, n5, n6 int32
	var v2, n7, v3, n8, v4, aL, fd, fe, n9, v5, oa, v6, ob, ff, oc, bZ int32
	var fg, od, oe, of, og, oh, oi, v7, oj, v8, ok, v9, aM, fh, fi, ol int32
	var wa, om, wb, on, fj, oo, b0, op, wc, fk, b1, wd, i, oq, b2, b3 int32
	var we, wf, or, o, os, ot, ou, wg, ov, ow, ox, oy, oz, fl, oA, wh int32
	var oB, wi, c, fm, fn, wj, wk, wl, b4, oC, wm, b5, fo, aN, fp, oD int32
	var oE, wn, fq, oF, oG, oH, d, fr, wo, wp, aO, b6, fs, oI, oJ, wq int32
	var b7, b8, wr, ws, aP, wt, oK, b9, oL, oM, S, wu, oN, oO, ft, fu int32
	var oP, q, wv, oQ, ww, aQ, wx, ca, cb, wy, wz, oR, F, oS, fv, oT int32
	var oU, oV, cc, wA, wB, fw, oW, oX, oY, oZ, o0, o1, fx, o2, wC, o3 int32
	var wD, aR, o4, o5, aS, o6, o7, fy, o8, o9, wE, fz, fA, wF, wG, wH int32
	var cd, pa, wI, ce, fB, aT, fC, pb, pc, wJ, fD, pd, pe, pf, cf, fE int32
	var pg, ph, r, s, wK, pi, pj, pk, pl, wL, wM, pm, cg, pn, po, fF int32
	var fG, pp, wN, wO, pq, pr, ps, pt, pu, pv, wP, pw, wQ, aU, fH, aV int32
	var wR, aW, px, py, pz, wS, z, pA, ch, wT, pB, wU, fI, pC, pD, pE int32
	var p, pF, pG, wV, fJ, pH, pI, pJ, pK, pL, pM, wW, pN, wX, pO, wY int32
	var aX, fK, fL, pP, wZ, pQ, w0, pR, fM, pS, ci, w1, fN, w2, w3, w4 int32
	var w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, pT, pU, xi int32
	var pV, xj, pW, pX, xk, pY, cj, fO, pZ, p0, p1, p2, p3, p4, xl, p5 int32
	var xm, p6, xn, aY, fP, fQ, p7, xo, p8, xp, p9, fR, qa, ck, xq, fS int32
	var xr, qb, xs, fT, qc, qd, qe, qf, qg, qh, xt, qi, xu, qj, xv, aZ int32
	var fU, fV, qk, xw, ql, xx, qm, fW, qn, cl, xy, fX, xz, fY, n, T int32
	var xA, fZ, qo, qp, xB, qq, qr, qs, xC, xD, xE, xF, qt, xG, a0, f0 int32
	var qu, f1, xH, qv, xI, xJ, qw, f2, qx, qy, qz, xK, xL, qA, cm, xM int32
	var f3, qB, qC, qD, qE, qF, qG, xN, qH, xO, qI, xP, a1, f4, f5, qJ int32
	var xQ, qK, xR, qL, f6, qM, cn, xS, f7, xT, f8, qN, qO, qP, qQ, qR int32
	var qS, xU, qT, xV, qU, xW, a2, f9, ga, qV, xX, qW, xY, qX, gb, qY int32
	var co, xZ, gc, x0, x1, x2, x3, qZ, q0, x4, gd, q1, q2, q3, q4, q5 int32
	var q6, x5, q7, x6, q8, x7, a3, ge, gf, q9, x8, ra, x9, rb, gg, rc int32
	var cp, ya, gh, yb int32
	var gi, yc, gj, rd, re, rf, rg, gk, rh, A, yd, ye, yf, yg, yh, yi int64
	var yj, B, yk, yl, ym, yn, yo, yp, yq, C, yr, ys, yt, yu, yv, yw int64
	var yx, ri int64
	var yy, yz, yA, gl, yB, cq, gm, yC, gn, yD, rj, cr, gp, yE, gq, yF float64
	var cs, gr, yG, gs, yH, rk, ct, gt float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ru, rC, rQ, rW, r1, r4, sc, so, sr, sC, sF, sQ, sT, sZ, th, tv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ty, tH, tK, tS, tX, t9, ub, ug, uq, ut, uD, uL, uU, uX, u4, vc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vi, vr, vB, vI, vQ, v2, v7, wt, wu, wR, wW, xl, xt, xC, xF, xN
	_, _, _, _ = xU, x5, yD, yH
	rl = m.G0
	b = rl - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 19610276 {
		goto bL
	}
	gu = b + 76
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	if l0 != 0 {
		goto bM
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	U = -1
aA:
	gH = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	t = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	rr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if rr == 0 {
		goto bN
	}
	if t != gH {
		a8 = t
		goto B
	}
	if t == 0 {
		goto j
	}
	gI = l2 + 24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = t - gJ
	gL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gL != 0 {
		goto bO
	}
	a7 = l2 + 12
	rs = *(*int32)(unsafe.Add(a, uint32(a7)))
	V = *(*int32)(unsafe.Add(a, uint32(rs+8)))
	if 16777216 < V {
		goto bP
	}
	cw = V + 1024
bQ:
	gM = 1
	if gM < cw {
		goto bR
	}
	cx = gM
bS:
	if cx <= V^2147483647 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
j:
	rx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if rx&3 != 1 {
		goto bU
	}
	Fn5086(m, 0, l2)
	a = m.M
a:
	m.G0 = b + 80
	return
bL:
	if h != 19603868 {
		goto bV
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	u = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	rT = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if rT < 2 {
		goto bW
	}
	if u != hy {
		bf = u
		goto C
	}
	if u == 0 {
		goto k
	}
	hz = l2 + 24
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = u - hA
	hC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hC != 0 {
		goto bX
	}
	be = l2 + 12
	rU = *(*int32)(unsafe.Add(a, uint32(be)))
	Y = *(*int32)(unsafe.Add(a, uint32(rU+8)))
	if 16777216 < Y {
		goto bY
	}
	cR = Y + 1024
bZ:
	hD = 1
	if hD < cR {
		goto b0
	}
	cS = hD
b1:
	if cS <= Y^2147483647 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
k:
	yy = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	A = base.I64_reinterpret_f64(yy)
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(A)
	yd = int64(uint64(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(yd)
	ye = int64(uint64(A) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(ye)
	yf = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(yf)
	yg = int64(uint64(A) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(yg)
	yh = int64(uint64(A) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(yh)
	yi = int64(uint64(A) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(yi)
	yj = int64(uint64(A) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(yj)
	cW = b + 24
	v = 8
	H = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if H == 0 {
		goto aB
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	cX = rZ - H
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hJ == 0 {
		goto b3
	}
	if cX < v {
		goto b4
	}
	base.MemoryCopy(m, H, cW, v)
	hK = l2 + 16
	r0 = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = r0 + v
l:
	goto a
bM:
	rm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+84)))
	gv = rn & 16777216
	if gv != 0 {
		D = l0
		goto aC
	}
	gw = Fn509(m, l0)
	a = m.M
	if gw != 0 {
		D = gw
		goto aC
	}
	U = -1
	goto aA
aC:
	a4 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if 15 < uint32(a4) {
		goto b5
	}
	ro = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a6 = ro * (1 - a4&3)
D:
	if gv != 0 {
		goto E
	}
	gF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gF {
		goto E
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gG
	if gG != 0 {
		goto E
	}
	Fn2323(m, D)
	a = m.M
E:
	U = a6
	goto aA
b5:
	gx = 3
	gy = int32(uint32(a4) >> (uint(gx) % 32))
	gz = a4 & gx
	gA = 1 - gz
	gB = gy<<2 + D
	rp = *(*int32)(unsafe.Add(a, uint32(gB+8)))
	cu = rp
	cv = gB + 4
	gC = gy + -1
b6:
	if 4 <= uint32(cu) {
		goto F
	}
	rq = *(*int32)(unsafe.Add(a, uint32(cv)))
	a5 = rq | cu<<30
	gD = gC + -1
	if 0 < gD {
		cu = a5
		cv = cv + -4
		gC = gD
		goto b6
	}
	if a5 < 0 {
		goto b7
	}
	a6 = a5 * gA
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(gu))) = gA
	a6 = -1
	goto D
b7:
	if uint32(gz) < 2 {
		goto F
	}
	gE = -2147483648
	if a5 == gE {
		a6 = gE
		goto D
	}
	goto F
bN:
	if t != gH {
		bd = t
		goto G
	}
	if t == 0 {
		goto H
	}
	ho = l2 + 24
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = t - hp
	hr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hr != 0 {
		goto b8
	}
	bc = l2 + 12
	rO = *(*int32)(unsafe.Add(a, uint32(bc)))
	X = *(*int32)(unsafe.Add(a, uint32(rO+8)))
	if 16777216 < X {
		goto b9
	}
	cM = X + 1024
ca:
	hs = 1
	if hs < cM {
		goto cb
	}
	cN = hs
cc:
	if cN <= X^2147483647 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	Fn5086(m, U, l2)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = a8 + 1
	rw = l1 | 108
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(rw)
	goto j
bO:
	gR = 1
	ru = Fn9501(m, gJ, gR, gK, gL)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = cA
	rv = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if rv-cA < gR {
		goto j
	}
	a8 = cA
	goto B
bT:
	gN = cx + V
	gO = Fn816(m, a7, gN)
	a = m.M
	if -1 < gO {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gP {
		goto I
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gQ
	if gQ != 0 {
		goto I
	}
	Fn2323(m, cy)
	a = m.M
I:
	if gO == 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto j
bP:
	cw = int32(uint32(V) >> 3)
	goto bQ
bR:
	cx = cw
	goto bS
ce:
	rt = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	cz = rt + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cz
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = cz + gN
	a8 = cz + gK
	goto B
bU:
	W = b + 24
	ry = m.G0
	G = ry - 16
	m.G0 = G
	rz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(rz+87))))
	if rA&1 != 0 {
		goto cf
	}
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gi
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(W))) = gi
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	rB = *(*int32)(unsafe.Add(a, _consts[6]))
	rC = Fn4454(m, rB, 16954299, G)
	a = m.M
	gZ = -1
cg:
	m.G0 = G + 16
	if !(-1 < gZ) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 1
		g0 = l2 + 8
		rE = *(*int32)(unsafe.Add(a, uint32(g0)))
		*(*int32)(unsafe.Add(a, uint32(g0))) = rE + -1
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if rF != 0 {
		goto ch
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if gj < 0 {
		goto ci
	}
	g1 = 1
cj:
	rd = gj >> 63
	re = gj ^ rd - rd
	g2 = 0
	rf = re
ck:
	g3 = g2 + g1
	rg = int64(uint64(rf) >> 15)
	if rg != 0 {
		g2 = g3
		rf = rg
		goto ck
	}
	Fn5086(m, g3, l2)
	a = m.M
	gk = re
cl:
	Fn5105(m, base.I32_wrap_i64(gk)&32767, l2)
	a = m.M
	rh = int64(uint64(gk) >> 15)
	if base.B2i32(rh == 0) == 0 {
		gk = rh
		goto cl
	}
	goto a
cf:
	yc = Fn1816(m, l0, G+12)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if rD != 0 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(W))) = yc
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(gS)
	cB = gS
aD:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = cB
	gZ = 0
	goto cg
cm:
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l0 + 12
	gT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gU = 3
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(base.B2i32(gT&gU == 2))
	gV = int32(uint32(gT) >> (uint(gU) % 32))
	gW = 1
	if uint32(gW) < uint32(gV) {
		goto cn
	}
	gX = gW
co:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gY {
		cB = l0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gY + 1
	cB = l0
	goto aD
cn:
	gX = gV
	goto co
ch:
	rG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = rG + -1
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	cD = base.I32_div_u_s(cC, int32(15))
	g4 = E * cD
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rH = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if rH != 4 {
		goto cp
	}
	g6 = a9 + E<<2
	rI = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = g4
	g8 = rI
cq:
	cE = g7 + 1
	g9 = int32(uint32(g8) >> 15)
	if g9 != 0 {
		g7 = cE
		g8 = g9
		goto cq
	}
	if g5&255 != 0 {
		goto cr
	}
	ha = cE
cs:
	Fn5086(m, ha, l2)
	a = m.M
	if uint32(cC) < 15 {
		goto aE
	}
	if E < 1 {
		goto aE
	}
	cF = 0
ct:
	rJ = *(*int32)(unsafe.Add(a, uint32(a9+cF<<2)))
	cG = rJ
	hb = cD
cu:
	Fn5105(m, cG&32767, l2)
	a = m.M
	hc = hb + -1
	if hc != 0 {
		cG = int32(uint32(cG) >> 15)
		hb = hc
		goto cu
	}
	hd = cF + 1
	if hd != E {
		cF = hd
		goto ct
	}
aE:
	rK = *(*int32)(unsafe.Add(a, uint32(g6)))
	cH = rK
cv:
	Fn5105(m, cH&32767, l2)
	a = m.M
	he = int32(uint32(cH) >> 15)
	if he != 0 {
		cH = he
		goto cv
	}
cw:
	hl = b + 44
	bb = *(*int32)(unsafe.Add(a, uint32(hl)))
	if bb == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hm {
		goto J
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hn
	if hn != 0 {
		goto J
	}
	Fn2323(m, bb)
	a = m.M
J:
	goto a
ci:
	g1 = -1
	goto cj
cp:
	hf = a9 + E<<1
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(hf))))
	hg = g4
	cI = rL
cx:
	cJ = hg + 1
	if base.I32_extend16_s(cI) < 0 {
		hg = cJ
		cI = int32(uint32(cI&32768) >> 15)
		goto cx
	}
	if g5&255 != 0 {
		goto cy
	}
	hh = cJ
cz:
	Fn5086(m, hh, l2)
	a = m.M
	if uint32(cC) < 15 {
		goto aF
	}
	if E < 1 {
		goto aF
	}
	cK = 0
cA:
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(a9+cK<<1))))
	cL = rM
	hi = cD
cB:
	Fn5105(m, cL&32767, l2)
	a = m.M
	hj = hi + -1
	if hj != 0 {
		cL = int32(uint32(cL&32768) >> 15)
		hi = hj
		goto cB
	}
	hk = cK + 1
	if hk != E {
		cK = hk
		goto cA
	}
aF:
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(hf))))
	ba = rN
cC:
	Fn5105(m, ba&32767, l2)
	a = m.M
	if base.I32_extend16_s(ba) < 0 {
		ba = int32(uint32(ba&32768) >> 15)
		goto cC
	}
	goto cw
cr:
	ha = 0 - cE
	goto cs
cy:
	hh = 0 - cJ
	goto cz
H:
	Fn5086(m, U, l2)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bd + 1
	rS = l1 | 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rS)
	goto H
b8:
	hx = 1
	rQ = Fn9501(m, hp, hx, hq, hr)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = cQ
	rR = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if rR-cQ < hx {
		goto H
	}
	bd = cQ
	goto G
cd:
	ht = cN + X
	hu = Fn816(m, bc, ht)
	a = m.M
	if -1 < hu {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hv {
		goto K
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hw
	if hw != 0 {
		goto K
	}
	Fn2323(m, cO)
	a = m.M
K:
	if hu == 0 {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	Fn5086(m, U, l2)
	a = m.M
	goto a
b9:
	cM = int32(uint32(X) >> 3)
	goto ca
cb:
	cN = cM
	goto cc
cD:
	rP = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	cP = rP + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cP
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = cP + ht
	bd = cP + hq
	goto G
bV:
	if h != 19579228 {
		goto cE
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bn = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	sq = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if sq < 2 {
		goto cF
	}
	if bn != iq {
		dh = bn
		goto cG
	}
	dd = 1
	ir = 0
	is = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if is == ir {
		iC = ir
		goto aG
	}
	it = l2 + 24
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = is - iu
	iw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iw == 0 {
		goto cH
	}
	sr = Fn9501(m, iu, 1, iv, iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ix
	ss = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bo = base.B2i32(dd <= ss-ix)
L:
	if bo == 0 {
		goto cI
	}
	sw = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	dh = sw
cG:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = dh + 1
	sx = l1 | 121
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(sx)
cI:
	iD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iD == 19579228 {
		goto cJ
	}
	sy = Fn2866(m, iD, 19579228)
	a = m.M
	if sy == 0 {
		goto cK
	}
cJ:
	yA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	gm = yA
aH:
	B = base.I64_reinterpret_f64(gm)
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(B)
	yk = int64(uint64(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(yk)
	yl = int64(uint64(B) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(yl)
	ym = int64(uint64(B) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(ym)
	yn = int64(uint64(B) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(yn)
	yo = int64(uint64(B) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(yo)
	yp = int64(uint64(B) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(yp)
	yq = int64(uint64(B) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(yq)
	di = b + 24
	w = 8
	J = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if J == 0 {
		goto aI
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	dj = sA - J
	iG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iG == 0 {
		goto cL
	}
	if dj < w {
		goto cM
	}
	base.MemoryCopy(m, J, di, w)
	iH = l2 + 16
	sB = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = sB + w
m:
	iS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iS == 19579228 {
		goto cN
	}
	sL = Fn2866(m, iS, 19579228)
	a = m.M
	if sL == 0 {
		goto cO
	}
cN:
	yC = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	gp = yC
aJ:
	C = base.I64_reinterpret_f64(gp)
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(C)
	yr = int64(uint64(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(yr)
	ys = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(ys)
	yt = int64(uint64(C) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(yt)
	yu = int64(uint64(C) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(yu)
	yv = int64(uint64(C) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(yv)
	yw = int64(uint64(C) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(yw)
	yx = int64(uint64(C) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(yx)
	dn = b + 24
	x = 8
	K = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if K == 0 {
		goto aK
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	do = sO - K
	iV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iV == 0 {
		goto cP
	}
	if do < x {
		goto cQ
	}
	base.MemoryCopy(m, K, dn, x)
	iW = l2 + 16
	sP = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = sP + x
n:
	goto a
bW:
	if u != hy {
		bh = u
		goto M
	}
	if u == 0 {
		goto o
	}
	hV = l2 + 24
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = u - hW
	hY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hY != 0 {
		goto cR
	}
	bg = l2 + 12
	sa = *(*int32)(unsafe.Add(a, uint32(bg)))
	aa = *(*int32)(unsafe.Add(a, uint32(sa+8)))
	if 16777216 < aa {
		goto cS
	}
	c1 = aa + 1024
cT:
	hZ = 1
	if hZ < c1 {
		goto cU
	}
	c2 = hZ
cV:
	if c2 <= aa^2147483647 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
o:
	yz = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	h5 = 0
	e = Fn5795(m, yz, 103, 17, h5, h5)
	a = m.M
	if e != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bf + 1
	rY = l1 | 103
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(rY)
	goto k
bX:
	hI = 1
	rW = Fn9501(m, hA, hI, hB, hC)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = cV
	rX = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if rX-cV < hI {
		goto k
	}
	bf = cV
	goto C
b2:
	hE = cS + Y
	hF = Fn816(m, be, hE)
	a = m.M
	if -1 < hF {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hG {
		goto N
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = hH
	if hH != 0 {
		goto N
	}
	Fn2323(m, cT)
	a = m.M
N:
	if hF == 0 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto k
bY:
	cR = int32(uint32(Y) >> 3)
	goto bZ
b0:
	cS = cR
	goto b1
cY:
	rV = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	cU = rV + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cU
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = cU + hE
	bf = cU + hB
	goto C
aB:
	goto l
b3:
	if v <= cX {
		hT = H
		goto aL
	}
	hO = l2 + 12
	r5 = *(*int32)(unsafe.Add(a, uint32(hO)))
	Z = *(*int32)(unsafe.Add(a, uint32(r5+8)))
	if 16777216 < Z {
		goto cZ
	}
	cY = Z + 1024
c0:
	hP = v - cX
	if hP < cY {
		goto c1
	}
	cZ = hP
c2:
	if cZ <= Z^2147483647 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto l
b4:
	hL = l2 + 24
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = 1
	r1 = Fn9501(m, hM, hN, H-hM, hJ)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r4 = Fn9501(m, cW, hN, v, r3)
	a = m.M
	goto l
aL:
	base.MemoryCopy(m, hT, cW, v)
	hU = l2 + 16
	r9 = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = r9 + v
	goto aB
c3:
	r6 = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	hQ = cZ + Z
	r7 = Fn817(m, hO, hQ)
	a = m.M
	if r7 == 0 {
		goto c4
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto l
cZ:
	cY = int32(uint32(Z) >> 3)
	goto c0
c1:
	cZ = cY
	goto c2
c4:
	r8 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	hR = 16
	c0 = r8 + hR
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = c0
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = c0 + hQ
	hS = c0 + (H - r6)
	*(*int32)(unsafe.Add(a, uint32(l2+hR))) = hS
	hT = hS
	goto aL
M:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bh + 1
	se = l1 | 102
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(se)
	goto o
cR:
	h4 = 1
	sc = Fn9501(m, hW, h4, hX, hY)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = c5
	sd = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if sd-c5 < h4 {
		goto o
	}
	bh = c5
	goto M
cW:
	h0 = c2 + aa
	h1 = Fn816(m, bg, h0)
	a = m.M
	if -1 < h1 {
		goto O
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h2 {
		goto O
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h3
	if h3 != 0 {
		goto O
	}
	Fn2323(m, c3)
	a = m.M
O:
	if h1 == 0 {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto o
cS:
	c1 = int32(uint32(aa) >> 3)
	goto cT
cU:
	c2 = c1
	goto cV
c5:
	sb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	c4 = sb + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = c4
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = c4 + h0
	bh = c4 + hX
	goto M
cX:
	if e&3 == 0 {
		I = e
		goto c
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if sf != 0 {
		goto c6
	}
	ac = e - e
c7:
	ih = l2 + 16
	bl = *(*int32)(unsafe.Add(a, uint32(ih)))
	sk = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if bl != sk {
		bm = bl
		goto P
	}
	if bl == 0 {
		goto Q
	}
	ii = l2 + 24
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = bl - ij
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	if il != 0 {
		goto c8
	}
	im = l2 + 12
	sl = *(*int32)(unsafe.Add(a, uint32(im)))
	ad = *(*int32)(unsafe.Add(a, uint32(sl+8)))
	if 16777216 < ad {
		goto c9
	}
	c9 = ad + 1024
da:
	in = 1
	if in < c9 {
		goto db
	}
	da = in
dc:
	if da <= ad^2147483647 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	Fn5106(m, e, ac, l2)
	a = m.M
aM:
	Fn2582(m, e)
	a = m.M
	goto a
d:
	ac = ab - e
	goto c7
c:
	h7 = I + -5
	h8 = I + -4
de:
	h9 = 4
	ia = h7 + h9
	c7 = h8 + h9
	ib = *(*int32)(unsafe.Add(a, uint32(c7)))
	ic = -2139062144
	if (16843008-ib|ib)&ic == ic {
		h7 = ia
		h8 = c7
		goto de
	}
	id = ia
	c8 = c7
df:
	ie = 1
	ig = id + ie
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if sj != 0 {
		id = ig
		c8 = c8 + ie
		goto df
	}
	ab = ig
	goto d
c6:
	bi = e + 1
	if bi&3 == 0 {
		I = bi
		goto c
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if sg == 0 {
		ab = bi
		goto d
	}
	bj = e + 2
	if bj&3 == 0 {
		I = bj
		goto c
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if sh == 0 {
		ab = bj
		goto d
	}
	h6 = 3
	bk = e + h6
	if bk&h6 == 0 {
		I = bk
		goto c
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if si == 0 {
		ab = bk
		goto d
	}
	c6 = e + 4
	if c6&3 != 0 {
		ab = c6
		goto d
	}
	I = c6
	goto c
Q:
	Fn5106(m, e, ac, l2)
	a = m.M
	goto aM
P:
	*(*int32)(unsafe.Add(a, uint32(ih))) = bm + 1
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(ac)
	goto Q
c8:
	ip = 1
	so = Fn9501(m, ij, ip, ik, il)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = dc
	sp = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if sp-dc < ip {
		goto Q
	}
	bm = dc
	goto P
dd:
	io = da + ad
	sm = Fn817(m, im, io)
	a = m.M
	if sm == 0 {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	Fn5106(m, e, ac, l2)
	a = m.M
	goto aM
c9:
	c9 = int32(uint32(ad) >> 3)
	goto da
db:
	da = c9
	goto dc
dg:
	sn = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	db = sn + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = db
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = db + io
	bm = db + ik
	goto P
cE:
	if h != 19575216 {
		goto dh
	}
	j3 = l2 + 16
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	tx = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if j4 != tx {
		dP = j4
		goto di
	}
	dL = 1
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if j6 == j5 {
		kg = j5
		goto aN
	}
	j7 = l2 + 24
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = j6 - j8
	ka = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ka == 0 {
		goto dj
	}
	ty = Fn9501(m, j8, 1, j9, ka)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = kb
	tz = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bA = base.B2i32(dL <= tz-kb)
R:
	if bA == 0 {
		goto dk
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	dP = tD
di:
	*(*int32)(unsafe.Add(a, uint32(j3))) = dP + 1
	tE = l1 | 115
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(tE)
dk:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn5086(m, j, l2)
	a = m.M
	dQ = l0 + 16
	if j == 0 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if O == 0 {
		goto S
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	dR = tF - O
	kh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if kh == 0 {
		goto dl
	}
	if dR < j {
		goto dm
	}
	if j == 0 {
		goto dn
	}
	base.MemoryCopy(m, O, dQ, j)
dn:
	ki = l2 + 16
	tG = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = tG + j
p:
	goto a
cF:
	if bn != iq {
		dw = bn
		goto do
	}
	ds = 1
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if i8 == i7 {
		ji = i7
		goto aO
	}
	i9 = l2 + 24
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = i8 - ja
	jc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jc == 0 {
		goto dp
	}
	sZ = Fn9501(m, ja, 1, jb, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = jd
	s0 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bp = base.B2i32(ds <= s0-jd)
T:
	if bp == 0 {
		goto dq
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	dw = s4
do:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = dw + 1
	s5 = l1 | 120
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(s5)
dq:
	jj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if jj == 19579228 {
		goto dr
	}
	s6 = Fn2866(m, jj, 19579228)
	a = m.M
	if s6 == 0 {
		goto ds
	}
dr:
	yE = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	gr = yE
aP:
	jm = 0
	f = Fn5795(m, gr, 103, 17, jm, jm)
	a = m.M
	if f != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
du:
	jG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if jG == 19579228 {
		goto dv
	}
	tj = Fn2866(m, jG, 19579228)
	a = m.M
	if tj == 0 {
		goto dw
	}
dv:
	yG = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	gt = yG
aQ:
	jJ = 0
	g = Fn5795(m, gt, 103, 17, jJ, jJ)
	a = m.M
	if g != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto a
aG:
	bo = iC
	goto L
cH:
	iy = l2 + 12
	st = *(*int32)(unsafe.Add(a, uint32(iy)))
	ae = *(*int32)(unsafe.Add(a, uint32(st+8)))
	if 16777216 < ae {
		goto dy
	}
	de = ae + 1024
dz:
	if dd < de {
		goto dA
	}
	df = dd
dB:
	if !(df <= ae^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bo = 0
		goto L
	}
	iz = df + ae
	su = Fn817(m, iy, iz)
	a = m.M
	if su == 0 {
		goto dC
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = iA
	bo = iA
	goto L
dy:
	de = int32(uint32(ae) >> 3)
	goto dz
dA:
	df = de
	goto dB
dC:
	sv = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	iB = 16
	dg = sv + iB
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dg
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dg + iz
	*(*int32)(unsafe.Add(a, uint32(l2+iB))) = dg + iv
	iC = 1
	goto aG
cK:
	af = Fn1056(m, l0)
	a = m.M
	if af == 0 {
		goto dD
	}
	gl = *(*float64)(unsafe.Add(a, uint32(af+8)))
	iE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iE {
		cq = gl
		goto q
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iF
	if iF != 0 {
		cq = gl
		goto q
	}
	Fn2323(m, af)
	a = m.M
	gm = gl
	goto aH
q:
	gm = cq
	goto aH
dD:
	sz = Fn4469(m)
	a = m.M
	if sz != 0 {
		cq = float64(-1)
		goto q
	}
	yB = Fn1450(m, l0)
	a = m.M
	cq = yB
	goto q
aI:
	goto m
cL:
	if w <= dj {
		iQ = J
		goto aR
	}
	iL = l2 + 12
	sG = *(*int32)(unsafe.Add(a, uint32(iL)))
	ag = *(*int32)(unsafe.Add(a, uint32(sG+8)))
	if 16777216 < ag {
		goto dE
	}
	dk = ag + 1024
dF:
	iM = w - dj
	if iM < dk {
		goto dG
	}
	dl = iM
dH:
	if dl <= ag^2147483647 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto m
cM:
	iI = l2 + 24
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = 1
	sC = Fn9501(m, iJ, iK, J-iJ, iG)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(l2)))
	sF = Fn9501(m, di, iK, w, sE)
	a = m.M
	goto m
aR:
	base.MemoryCopy(m, iQ, di, w)
	iR = l2 + 16
	sK = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = sK + w
	goto aI
dI:
	sH = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	iN = dl + ag
	sI = Fn817(m, iL, iN)
	a = m.M
	if sI == 0 {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto m
dE:
	dk = int32(uint32(ag) >> 3)
	goto dF
dG:
	dl = dk
	goto dH
dJ:
	sJ = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	iO = 16
	dm = sJ + iO
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dm
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dm + iN
	iP = dm + (J - sH)
	*(*int32)(unsafe.Add(a, uint32(l2+iO))) = iP
	iQ = iP
	goto aR
cO:
	ah = Fn1056(m, l0)
	a = m.M
	if ah == 0 {
		goto dK
	}
	gn = *(*float64)(unsafe.Add(a, uint32(ah+16)))
	iT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iT {
		cr = gn
		goto r
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iU
	if iU != 0 {
		cr = gn
		goto r
	}
	Fn2323(m, ah)
	a = m.M
	gp = gn
	goto aJ
r:
	gp = cr
	goto aJ
dK:
	sM = Fn4469(m)
	a = m.M
	if sM != 0 {
		cr = float64(-1)
		goto r
	}
	yD = Fn1450(m, l0)
	a = m.M
	sN = Fn4469(m)
	a = m.M
	if sN != 0 {
		goto dL
	}
	rj = float64(0)
dM:
	cr = rj
	goto r
dL:
	rj = float64(-1)
	goto dM
aK:
	goto n
cP:
	if x <= do {
		i5 = K
		goto aS
	}
	i0 = l2 + 12
	sU = *(*int32)(unsafe.Add(a, uint32(i0)))
	ai = *(*int32)(unsafe.Add(a, uint32(sU+8)))
	if 16777216 < ai {
		goto dN
	}
	dp = ai + 1024
dO:
	i1 = x - do
	if i1 < dp {
		goto dP
	}
	dq = i1
dQ:
	if dq <= ai^2147483647 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto n
cQ:
	iX = l2 + 24
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = 1
	sQ = Fn9501(m, iY, iZ, K-iY, iV)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(l2)))
	sT = Fn9501(m, dn, iZ, x, sS)
	a = m.M
	goto n
aS:
	base.MemoryCopy(m, i5, dn, x)
	i6 = l2 + 16
	sY = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = sY + x
	goto aK
dR:
	sV = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	i2 = dq + ai
	sW = Fn817(m, i0, i2)
	a = m.M
	if sW == 0 {
		goto dS
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto n
dN:
	dp = int32(uint32(ai) >> 3)
	goto dO
dP:
	dq = dp
	goto dQ
dS:
	sX = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	i3 = 16
	dr = sX + i3
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dr
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dr + i2
	i4 = dr + (K - sV)
	*(*int32)(unsafe.Add(a, uint32(l2+i3))) = i4
	i5 = i4
	goto aS
aO:
	bp = ji
	goto T
dp:
	je = l2 + 12
	s1 = *(*int32)(unsafe.Add(a, uint32(je)))
	aj = *(*int32)(unsafe.Add(a, uint32(s1+8)))
	if 16777216 < aj {
		goto dT
	}
	dt = aj + 1024
dU:
	if ds < dt {
		goto dV
	}
	du = ds
dW:
	if !(du <= aj^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bp = 0
		goto T
	}
	jf = du + aj
	s2 = Fn817(m, je, jf)
	a = m.M
	if s2 == 0 {
		goto dX
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = jg
	bp = jg
	goto T
dT:
	dt = int32(uint32(aj) >> 3)
	goto dU
dV:
	du = dt
	goto dW
dX:
	s3 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	jh = 16
	dv = s3 + jh
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dv
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dv + jf
	*(*int32)(unsafe.Add(a, uint32(l2+jh))) = dv + jb
	ji = 1
	goto aO
dt:
	if f&3 == 0 {
		L = f
		goto e
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s8 != 0 {
		goto dY
	}
	am = f - f
dZ:
	jx = l2 + 16
	bt = *(*int32)(unsafe.Add(a, uint32(jx)))
	td = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if bt != td {
		bu = bt
		goto U
	}
	if bt == 0 {
		goto V
	}
	jy = l2 + 24
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = bt - jz
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jB != 0 {
		goto d0
	}
	jC = l2 + 12
	te = *(*int32)(unsafe.Add(a, uint32(jC)))
	an = *(*int32)(unsafe.Add(a, uint32(te+8)))
	if 16777216 < an {
		goto d1
	}
	dA = an + 1024
d2:
	jD = 1
	if jD < dA {
		goto d3
	}
	dB = jD
d4:
	if dB <= an^2147483647 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	Fn5106(m, f, am, l2)
	a = m.M
aT:
	Fn2582(m, f)
	a = m.M
	goto du
ds:
	ak = Fn1056(m, l0)
	a = m.M
	if ak == 0 {
		goto d6
	}
	gq = *(*float64)(unsafe.Add(a, uint32(ak+8)))
	jk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jk {
		cs = gq
		goto s
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jl
	if jl != 0 {
		cs = gq
		goto s
	}
	Fn2323(m, ak)
	a = m.M
	gr = gq
	goto aP
s:
	gr = cs
	goto aP
d6:
	s7 = Fn4469(m)
	a = m.M
	if s7 != 0 {
		cs = float64(-1)
		goto s
	}
	yF = Fn1450(m, l0)
	a = m.M
	cs = yF
	goto s
f:
	am = al - f
	goto dZ
e:
	jo = L + -5
	jp = L + -4
d7:
	jq = 4
	jr = jo + jq
	dy = jp + jq
	js = *(*int32)(unsafe.Add(a, uint32(dy)))
	jt = -2139062144
	if (16843008-js|js)&jt == jt {
		jo = jr
		jp = dy
		goto d7
	}
	ju = jr
	dz = dy
d8:
	jv = 1
	jw = ju + jv
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if tc != 0 {
		ju = jw
		dz = dz + jv
		goto d8
	}
	al = jw
	goto f
dY:
	bq = f + 1
	if bq&3 == 0 {
		L = bq
		goto e
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if s9 == 0 {
		al = bq
		goto f
	}
	br = f + 2
	if br&3 == 0 {
		L = br
		goto e
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ta == 0 {
		al = br
		goto f
	}
	jn = 3
	bs = f + jn
	if bs&jn == 0 {
		L = bs
		goto e
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if tb == 0 {
		al = bs
		goto f
	}
	dx = f + 4
	if dx&3 != 0 {
		al = dx
		goto f
	}
	L = dx
	goto e
V:
	Fn5106(m, f, am, l2)
	a = m.M
	goto aT
U:
	*(*int32)(unsafe.Add(a, uint32(jx))) = bu + 1
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(am)
	goto V
d0:
	jF = 1
	th = Fn9501(m, jz, jF, jA, jB)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = dD
	ti = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ti-dD < jF {
		goto V
	}
	bu = dD
	goto U
d5:
	jE = dB + an
	tf = Fn817(m, jC, jE)
	a = m.M
	if tf == 0 {
		goto d9
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	Fn5106(m, f, am, l2)
	a = m.M
	goto aT
d1:
	dA = int32(uint32(an) >> 3)
	goto d2
d3:
	dB = dA
	goto d4
d9:
	tg = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	dC = tg + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dC
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dC + jE
	bu = dC + jA
	goto U
dx:
	if g&3 == 0 {
		N = g
		goto g
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if tm != 0 {
		goto ea
	}
	aq = g - g
eb:
	jU = l2 + 16
	by = *(*int32)(unsafe.Add(a, uint32(jU)))
	tr = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if by != tr {
		bz = by
		goto W
	}
	if by == 0 {
		goto X
	}
	jV = l2 + 24
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = by - jW
	jY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jY != 0 {
		goto ec
	}
	jZ = l2 + 12
	ts = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ar = *(*int32)(unsafe.Add(a, uint32(ts+8)))
	if 16777216 < ar {
		goto ed
	}
	dH = ar + 1024
ee:
	j0 = 1
	if j0 < dH {
		goto ef
	}
	dI = j0
eg:
	if dI <= ar^2147483647 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	Fn5106(m, g, aq, l2)
	a = m.M
aU:
	Fn2582(m, g)
	a = m.M
	goto a
dw:
	ao = Fn1056(m, l0)
	a = m.M
	if ao == 0 {
		goto ei
	}
	gs = *(*float64)(unsafe.Add(a, uint32(ao+16)))
	jH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jH {
		ct = gs
		goto t
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jI
	if jI != 0 {
		ct = gs
		goto t
	}
	Fn2323(m, ao)
	a = m.M
	gt = gs
	goto aQ
t:
	gt = ct
	goto aQ
ei:
	tk = Fn4469(m)
	a = m.M
	if tk != 0 {
		ct = float64(-1)
		goto t
	}
	yH = Fn1450(m, l0)
	a = m.M
	tl = Fn4469(m)
	a = m.M
	if tl != 0 {
		goto ej
	}
	rk = float64(0)
ek:
	ct = rk
	goto t
ej:
	rk = float64(-1)
	goto ek
h:
	aq = ap - g
	goto eb
g:
	jL = N + -5
	jM = N + -4
el:
	jN = 4
	jO = jL + jN
	dF = jM + jN
	jP = *(*int32)(unsafe.Add(a, uint32(dF)))
	jQ = -2139062144
	if (16843008-jP|jP)&jQ == jQ {
		jL = jO
		jM = dF
		goto el
	}
	jR = jO
	dG = dF
em:
	jS = 1
	jT = jR + jS
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if tq != 0 {
		jR = jT
		dG = dG + jS
		goto em
	}
	ap = jT
	goto h
ea:
	bv = g + 1
	if bv&3 == 0 {
		N = bv
		goto g
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if tn == 0 {
		ap = bv
		goto h
	}
	bw = g + 2
	if bw&3 == 0 {
		N = bw
		goto g
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if to == 0 {
		ap = bw
		goto h
	}
	jK = 3
	bx = g + jK
	if bx&jK == 0 {
		N = bx
		goto g
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if tp == 0 {
		ap = bx
		goto h
	}
	dE = g + 4
	if dE&3 != 0 {
		ap = dE
		goto h
	}
	N = dE
	goto g
X:
	Fn5106(m, g, aq, l2)
	a = m.M
	goto aU
W:
	*(*int32)(unsafe.Add(a, uint32(jU))) = bz + 1
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(aq)
	goto X
ec:
	j2 = 1
	tv = Fn9501(m, jW, j2, jX, jY)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = dK
	tw = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if tw-dK < j2 {
		goto X
	}
	bz = dK
	goto W
eh:
	j1 = dI + ar
	tt = Fn817(m, jZ, j1)
	a = m.M
	if tt == 0 {
		goto en
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	Fn5106(m, g, aq, l2)
	a = m.M
	goto aU
ed:
	dH = int32(uint32(ar) >> 3)
	goto ee
ef:
	dI = dH
	goto eg
en:
	tu = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	dJ = tu + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dJ
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dJ + j1
	bz = dJ + jX
	goto W
dh:
	if h != 19646544 {
		goto eo
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if tQ < 4 {
		goto aV
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if kt&64 == 0 {
		goto aV
	}
	ku = kt & 3
	bB = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	y = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	tR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 255 < tR {
		goto ep
	}
	if ku == 0 {
		goto eq
	}
	if y == bB {
		goto er
	}
	bE = y
	d3 = 90
aW:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bE + 1
	t3 = l1 | d3
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(t3)
aX:
	kU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if kU&32 == 0 {
		goto es
	}
	if kU&64 != 0 {
		goto et
	}
	kV = 28
eu:
	bF = l0 + kV
ev:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	kW = l2 + 16
	bH = *(*int32)(unsafe.Add(a, uint32(kW)))
	t5 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if bH != t5 {
		bI = bH
		goto Y
	}
	if bH == 0 {
		goto Z
	}
	kX = l2 + 24
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = bH - kY
	k0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k0 != 0 {
		goto ew
	}
	k1 = l2 + 12
	t6 = *(*int32)(unsafe.Add(a, uint32(k1)))
	aw = *(*int32)(unsafe.Add(a, uint32(t6+8)))
	if 16777216 < aw {
		goto ex
	}
	d4 = aw + 1024
ey:
	k2 = 1
	if k2 < d4 {
		goto ez
	}
	d5 = k2
eA:
	if d5 <= aw^2147483647 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	Fn5106(m, bF, bG, l2)
	a = m.M
aY:
	goto a
aN:
	bA = kg
	goto R
dj:
	kc = l2 + 12
	tA = *(*int32)(unsafe.Add(a, uint32(kc)))
	as = *(*int32)(unsafe.Add(a, uint32(tA+8)))
	if 16777216 < as {
		goto eC
	}
	dM = as + 1024
eD:
	if dL < dM {
		goto eE
	}
	dN = dL
eF:
	if !(dN <= as^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bA = 0
		goto R
	}
	kd = dN + as
	tB = Fn817(m, kc, kd)
	a = m.M
	if tB == 0 {
		goto eG
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ke
	bA = ke
	goto R
eC:
	dM = int32(uint32(as) >> 3)
	goto eD
eE:
	dN = dM
	goto eF
eG:
	tC = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	kf = 16
	dO = tC + kf
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dO
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dO + kd
	*(*int32)(unsafe.Add(a, uint32(l2+kf))) = dO + j9
	kg = 1
	goto aN
S:
	goto p
dl:
	if j <= dR {
		kr = O
		goto aZ
	}
	km = l2 + 12
	tL = *(*int32)(unsafe.Add(a, uint32(km)))
	at = *(*int32)(unsafe.Add(a, uint32(tL+8)))
	if 16777216 < at {
		goto eH
	}
	dS = at + 1024
eI:
	kn = j - dR
	if kn < dS {
		goto eJ
	}
	dT = kn
eK:
	if dT <= at^2147483647 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto p
dm:
	kj = l2 + 24
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = 1
	tH = Fn9501(m, kk, kl, O-kk, kh)
	a = m.M
	tI = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = tI
	tJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	tK = Fn9501(m, dQ, kl, j, tJ)
	a = m.M
	goto p
aZ:
	if j == 0 {
		goto eM
	}
	base.MemoryCopy(m, kr, dQ, j)
eM:
	ks = l2 + 16
	tP = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = tP + j
	goto S
eL:
	tM = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ko = dT + at
	tN = Fn817(m, km, ko)
	a = m.M
	if tN == 0 {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto p
eH:
	dS = int32(uint32(at) >> 3)
	goto eI
eJ:
	dT = dS
	goto eK
eN:
	tO = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	kp = 16
	dU = tO + kp
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dU
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dU + ko
	kq = dU + (O - tM)
	*(*int32)(unsafe.Add(a, uint32(l2+kp))) = kq
	kr = kq
	goto aZ
eo:
	if h != 19637168 {
		goto eO
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u3 = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if u3 < 4 {
		goto a0
	}
	if 255 < aD {
		goto a0
	}
	if bP != mr {
		eE = bP
		goto eP
	}
	eA = 1
	ms = 0
	mt = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if mt == ms {
		mD = ms
		goto a1
	}
	mu = l2 + 24
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = mt - mv
	mx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mx == 0 {
		goto eQ
	}
	u4 = Fn9501(m, mv, 1, mw, mx)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = my
	u5 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bQ = base.B2i32(eA <= u5-my)
aa:
	if bQ == 0 {
		goto eR
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	eE = u9
eP:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = eE + 1
	va = l1 | 41
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(va)
eR:
	mE = l2 + 16
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	vb = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if mF != vb {
		eJ = mF
		goto eS
	}
	eF = 1
	mG = 0
	mH = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if mH == mG {
		mR = mG
		goto a2
	}
	mI = l2 + 24
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = mH - mJ
	mL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mL == 0 {
		goto eT
	}
	vc = Fn9501(m, mJ, 1, mK, mL)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = mM
	vd = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bR = base.B2i32(eF <= vd-mM)
ab:
	if bR == 0 {
		goto a3
	}
	vh = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	eJ = vh
eS:
	*(*int32)(unsafe.Add(a, uint32(mE))) = eJ + 1
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(aD)
a3:
	if aD < 1 {
		goto a
	}
	eP = l0 + 16
	m4 = aD
eU:
	vp = *(*int32)(unsafe.Add(a, uint32(eP)))
	Fn5089(m, vp, l2)
	a = m.M
	m5 = m4 + -1
	if m5 != 0 {
		eP = eP + 4
		m4 = m5
		goto eU
	}
	goto a
aV:
	Q = Fn3357(m, l0, 16980318, 16806747)
	a = m.M
	if Q != 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 1
	lI = l2 + 8
	uz = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = uz + -1
	goto a
ep:
	if ku == 0 {
		goto eW
	}
	if y == bB {
		goto eX
	}
	bL = y
	eg = 65
a4:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bL + 1
	um = l1 | eg
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(um)
a5:
	lu = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if lu&32 == 0 {
		goto eY
	}
	if lu&64 != 0 {
		goto eZ
	}
	lv = 28
e0:
	bM = l0 + lv
e1:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn5086(m, k, l2)
	a = m.M
	if k == 0 {
		goto ac
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if P == 0 {
		goto ac
	}
	uo = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	eh = uo - P
	lw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lw == 0 {
		goto e2
	}
	if eh < k {
		goto e3
	}
	if k == 0 {
		goto e4
	}
	base.MemoryCopy(m, P, bM, k)
e4:
	lx = l2 + 16
	up = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = up + k
u:
	goto a
a6:
	t2 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bE = t2
	d3 = kT
	goto aW
eq:
	if y == bB {
		goto e5
	}
	bE = y
	d3 = 122
	goto aW
er:
	dV = 1
	kv = 0
	kw = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if kw == kv {
		kG = kv
		goto a7
	}
	kx = l2 + 24
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = kw - ky
	kA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if kA == 0 {
		goto e6
	}
	tS = Fn9501(m, ky, 1, kz, kA)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = kB
	tT = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bC = base.B2i32(dV <= tT-kB)
ad:
	if bC == 0 {
		goto aX
	}
	kT = 90
	goto a6
a7:
	bC = kG
	goto ad
e6:
	kC = l2 + 12
	tU = *(*int32)(unsafe.Add(a, uint32(kC)))
	au = *(*int32)(unsafe.Add(a, uint32(tU+8)))
	if 16777216 < au {
		goto e7
	}
	dW = au + 1024
e8:
	if dV < dW {
		goto e9
	}
	dX = dV
fa:
	if !(dX <= au^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bC = 0
		goto ad
	}
	kD = dX + au
	tV = Fn817(m, kC, kD)
	a = m.M
	if tV == 0 {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = kE
	bC = kE
	goto ad
e7:
	dW = int32(uint32(au) >> 3)
	goto e8
e9:
	dX = dW
	goto fa
fb:
	tW = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	kF = 16
	dY = tW + kF
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = dY
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = dY + kD
	*(*int32)(unsafe.Add(a, uint32(l2+kF))) = dY + kz
	kG = 1
	goto a7
e5:
	dZ = 1
	kH = 0
	kI = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if kI == kH {
		kS = kH
		goto a8
	}
	kJ = l2 + 24
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = kI - kK
	kM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if kM == 0 {
		goto fc
	}
	tX = Fn9501(m, kK, 1, kL, kM)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = kN
	tY = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bD = base.B2i32(dZ <= tY-kN)
ae:
	if bD == 0 {
		goto aX
	}
	kT = 122
	goto a6
a8:
	bD = kS
	goto ae
fc:
	kO = l2 + 12
	tZ = *(*int32)(unsafe.Add(a, uint32(kO)))
	av = *(*int32)(unsafe.Add(a, uint32(tZ+8)))
	if 16777216 < av {
		goto fd
	}
	d0 = av + 1024
fe:
	if dZ < d0 {
		goto ff
	}
	d1 = dZ
fg:
	if !(d1 <= av^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bD = 0
		goto ae
	}
	kP = d1 + av
	t0 = Fn817(m, kO, kP)
	a = m.M
	if t0 == 0 {
		goto fh
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = kQ
	bD = kQ
	goto ae
fd:
	d0 = int32(uint32(av) >> 3)
	goto fe
ff:
	d1 = d0
	goto fg
fh:
	t1 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	kR = 16
	d2 = t1 + kR
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = d2
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = d2 + kP
	*(*int32)(unsafe.Add(a, uint32(l2+kR))) = d2 + kL
	kS = 1
	goto a8
es:
	t4 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bF = t4
	goto ev
et:
	kV = 20
	goto eu
Z:
	Fn5106(m, bF, bG, l2)
	a = m.M
	goto aY
Y:
	*(*int32)(unsafe.Add(a, uint32(kW))) = bI + 1
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bG)
	goto Z
ew:
	k4 = 1
	t9 = Fn9501(m, kY, k4, kZ, k0)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = d7
	ua = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ua-d7 < k4 {
		goto Z
	}
	bI = d7
	goto Y
eB:
	k3 = d5 + aw
	t7 = Fn817(m, k1, k3)
	a = m.M
	if t7 == 0 {
		goto fi
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	Fn5106(m, bF, bG, l2)
	a = m.M
	goto aY
ex:
	d4 = int32(uint32(aw) >> 3)
	goto ey
ez:
	d5 = d4
	goto eA
fi:
	t8 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	d6 = t8 + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = d6
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = d6 + k3
	bI = d6 + kZ
	goto Y
a9:
	ul = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bL = ul
	eg = lt
	goto a4
eW:
	if y == bB {
		goto fj
	}
	bL = y
	eg = 97
	goto a4
eX:
	d8 = 1
	k5 = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if k6 == k5 {
		lg = k5
		goto ba
	}
	k7 = l2 + 24
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = k6 - k8
	la = *(*int32)(unsafe.Add(a, uint32(l2)))
	if la == 0 {
		goto fk
	}
	ub = Fn9501(m, k8, 1, k9, la)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = lb
	uc = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bJ = base.B2i32(d8 <= uc-lb)
af:
	if bJ == 0 {
		goto a5
	}
	lt = 65
	goto a9
ba:
	bJ = lg
	goto af
fk:
	lc = l2 + 12
	ud = *(*int32)(unsafe.Add(a, uint32(lc)))
	ax = *(*int32)(unsafe.Add(a, uint32(ud+8)))
	if 16777216 < ax {
		goto fl
	}
	d9 = ax + 1024
fm:
	if d8 < d9 {
		goto fn
	}
	ea = d8
fo:
	if !(ea <= ax^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bJ = 0
		goto af
	}
	ld = ea + ax
	ue = Fn817(m, lc, ld)
	a = m.M
	if ue == 0 {
		goto fp
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	le = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = le
	bJ = le
	goto af
fl:
	d9 = int32(uint32(ax) >> 3)
	goto fm
fn:
	ea = d9
	goto fo
fp:
	uf = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	lf = 16
	eb = uf + lf
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = eb
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = eb + ld
	*(*int32)(unsafe.Add(a, uint32(l2+lf))) = eb + k9
	lg = 1
	goto ba
fj:
	ec = 1
	lh = 0
	li = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if li == lh {
		ls = lh
		goto bb
	}
	lj = l2 + 24
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = li - lk
	lm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lm == 0 {
		goto fq
	}
	ug = Fn9501(m, lk, 1, ll, lm)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ln
	uh = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bK = base.B2i32(ec <= uh-ln)
ag:
	if bK == 0 {
		goto a5
	}
	lt = 97
	goto a9
bb:
	bK = ls
	goto ag
fq:
	lo = l2 + 12
	ui = *(*int32)(unsafe.Add(a, uint32(lo)))
	ay = *(*int32)(unsafe.Add(a, uint32(ui+8)))
	if 16777216 < ay {
		goto fr
	}
	ed = ay + 1024
fs:
	if ec < ed {
		goto ft
	}
	ee = ec
fu:
	if !(ee <= ay^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bK = 0
		goto ag
	}
	lp = ee + ay
	uj = Fn817(m, lo, lp)
	a = m.M
	if uj == 0 {
		goto fv
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = lq
	bK = lq
	goto ag
fr:
	ed = int32(uint32(ay) >> 3)
	goto fs
ft:
	ee = ed
	goto fu
fv:
	uk = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	lr = 16
	ef = uk + lr
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ef
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ef + lp
	*(*int32)(unsafe.Add(a, uint32(l2+lr))) = ef + ll
	ls = 1
	goto bb
eY:
	un = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bM = un
	goto e1
eZ:
	lv = 20
	goto e0
ac:
	goto u
e2:
	if k <= eh {
		lG = P
		goto bc
	}
	lB = l2 + 12
	uu = *(*int32)(unsafe.Add(a, uint32(lB)))
	az = *(*int32)(unsafe.Add(a, uint32(uu+8)))
	if 16777216 < az {
		goto fw
	}
	ei = az + 1024
fx:
	lC = k - eh
	if lC < ei {
		goto fy
	}
	ej = lC
fz:
	if ej <= az^2147483647 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto u
e3:
	ly = l2 + 24
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = 1
	uq = Fn9501(m, lz, lA, P-lz, lw)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ur
	us = *(*int32)(unsafe.Add(a, uint32(l2)))
	ut = Fn9501(m, bM, lA, k, us)
	a = m.M
	goto u
bc:
	if k == 0 {
		goto fB
	}
	base.MemoryCopy(m, lG, bM, k)
fB:
	lH = l2 + 16
	uy = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = uy + k
	goto ac
fA:
	uv = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	lD = ej + az
	uw = Fn817(m, lB, lD)
	a = m.M
	if uw == 0 {
		goto fC
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto u
fw:
	ei = int32(uint32(az) >> 3)
	goto fx
fy:
	ej = ei
	goto fz
fC:
	ux = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	lE = 16
	ek = ux + lE
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ek
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ek + lD
	lF = ek + (P - uv)
	*(*int32)(unsafe.Add(a, uint32(l2+lE))) = lF
	lG = lF
	goto bc
eV:
	uA = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if uA < 3 {
		goto bd
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if uB&3 == 0 {
		goto bd
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	uC = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if lJ != uC {
		ep = lJ
		goto fD
	}
	el = 1
	lK = 0
	lL = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if lL == lK {
		lV = lK
		goto be
	}
	lM = l2 + 24
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = lL - lN
	lP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lP == 0 {
		goto fE
	}
	uD = Fn9501(m, lN, 1, lO, lP)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = lQ
	uE = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bN = base.B2i32(el <= uE-lQ)
ah:
	if bN == 0 {
		goto ai
	}
	uI = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ep = uI
fD:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ep + 1
	uJ = l1 | 116
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(uJ)
ai:
	l = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	Fn5086(m, l, l2)
	a = m.M
	ev = Q + 16
	if l == 0 {
		goto aj
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if R == 0 {
		goto aj
	}
	uS = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	ew = uS - R
	md = *(*int32)(unsafe.Add(a, uint32(l2)))
	if md == 0 {
		goto fF
	}
	if ew < l {
		goto fG
	}
	if l == 0 {
		goto fH
	}
	base.MemoryCopy(m, R, ev, l)
fH:
	me = l2 + 16
	uT = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(me))) = uT + l
v:
	mp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mp {
		goto a
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mq
	if mq != 0 {
		goto a
	}
	Fn2323(m, Q)
	a = m.M
	goto a
bd:
	lW = l2 + 16
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	uK = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if lX != uK {
		eu = lX
		goto fI
	}
	eq = 1
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if lZ == lY {
		mc = lY
		goto bf
	}
	l3 = l2 + 24
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = lZ - l4
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l6 == 0 {
		goto fJ
	}
	uL = Fn9501(m, l4, 1, l5, l6)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l7
	uM = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bO = base.B2i32(eq <= uM-l7)
ak:
	if bO == 0 {
		goto ai
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	eu = uQ
fI:
	*(*int32)(unsafe.Add(a, uint32(lW))) = eu + 1
	uR = l1 | 117
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(uR)
	goto ai
be:
	bN = lV
	goto ah
fE:
	lR = l2 + 12
	uF = *(*int32)(unsafe.Add(a, uint32(lR)))
	aA = *(*int32)(unsafe.Add(a, uint32(uF+8)))
	if 16777216 < aA {
		goto fK
	}
	em = aA + 1024
fL:
	if el < em {
		goto fM
	}
	en = el
fN:
	if !(en <= aA^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bN = 0
		goto ah
	}
	lS = en + aA
	uG = Fn817(m, lR, lS)
	a = m.M
	if uG == 0 {
		goto fO
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = lT
	bN = lT
	goto ah
fK:
	em = int32(uint32(aA) >> 3)
	goto fL
fM:
	en = em
	goto fN
fO:
	uH = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	lU = 16
	eo = uH + lU
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = eo
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = eo + lS
	*(*int32)(unsafe.Add(a, uint32(l2+lU))) = eo + lO
	lV = 1
	goto be
bf:
	bO = mc
	goto ak
fJ:
	l8 = l2 + 12
	uN = *(*int32)(unsafe.Add(a, uint32(l8)))
	aB = *(*int32)(unsafe.Add(a, uint32(uN+8)))
	if 16777216 < aB {
		goto fP
	}
	er = aB + 1024
fQ:
	if eq < er {
		goto fR
	}
	es = eq
fS:
	if !(es <= aB^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bO = 0
		goto ak
	}
	l9 = es + aB
	uO = Fn817(m, l8, l9)
	a = m.M
	if uO == 0 {
		goto fT
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ma
	bO = ma
	goto ak
fP:
	er = int32(uint32(aB) >> 3)
	goto fQ
fR:
	es = er
	goto fS
fT:
	uP = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	mb = 16
	et = uP + mb
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = et
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = et + l9
	*(*int32)(unsafe.Add(a, uint32(l2+mb))) = et + l5
	mc = 1
	goto bf
aj:
	goto v
fF:
	if l <= ew {
		mn = R
		goto bg
	}
	mi = l2 + 12
	uY = *(*int32)(unsafe.Add(a, uint32(mi)))
	aC = *(*int32)(unsafe.Add(a, uint32(uY+8)))
	if 16777216 < aC {
		goto fU
	}
	ex = aC + 1024
fV:
	mj = l - ew
	if mj < ex {
		goto fW
	}
	ey = mj
fX:
	if ey <= aC^2147483647 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto v
fG:
	mf = l2 + 24
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = 1
	uU = Fn9501(m, mg, mh, R-mg, md)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(l2)))
	uX = Fn9501(m, ev, mh, l, uW)
	a = m.M
	goto v
bg:
	if l == 0 {
		goto fZ
	}
	base.MemoryCopy(m, mn, ev, l)
fZ:
	mo = l2 + 16
	u2 = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = u2 + l
	goto aj
fY:
	uZ = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	mk = ey + aC
	u0 = Fn817(m, mi, mk)
	a = m.M
	if u0 == 0 {
		goto f0
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto v
fU:
	ex = int32(uint32(aC) >> 3)
	goto fV
fW:
	ey = ex
	goto fX
f0:
	u1 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ml = 16
	ez = u1 + ml
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ez
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ez + mk
	mm = ez + (R - uZ)
	*(*int32)(unsafe.Add(a, uint32(l2+ml))) = mm
	mn = mm
	goto bg
eO:
	if h != 19608672 {
		goto f1
	}
	m6 = l2 + 16
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	vq = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if m7 != vq {
		eU = m7
		goto f2
	}
	eQ = 1
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if m9 == m8 {
		nj = m8
		goto bh
	}
	na = l2 + 24
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m9 - nb
	nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if nd == 0 {
		goto f3
	}
	vr = Fn9501(m, nb, 1, nc, nd)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ne
	vs = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bT = base.B2i32(eQ <= vs-ne)
al:
	if bT == 0 {
		goto f4
	}
	vw = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	eU = vw
f2:
	*(*int32)(unsafe.Add(a, uint32(m6))) = eU + 1
	vx = l1 | 91
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(vx)
f4:
	eV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn5086(m, eV, l2)
	a = m.M
	if eV < 1 {
		goto a
	}
	nk = eV
	eW = 0
f5:
	vy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy+eW)))
	Fn5089(m, vz, l2)
	a = m.M
	nl = nk + -1
	if nl != 0 {
		nk = nl
		eW = eW + 4
		goto f5
	}
	goto a
a0:
	if bP != mr {
		eO = bP
		goto f6
	}
	eK = 1
	mS = 0
	mT = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if mT == mS {
		m3 = mS
		goto bi
	}
	mU = l2 + 24
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = mT - mV
	mX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mX == 0 {
		goto f7
	}
	vi = Fn9501(m, mV, 1, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = mY
	vj = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bS = base.B2i32(eK <= vj-mY)
am:
	if bS == 0 {
		goto f8
	}
	vn = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	eO = vn
f6:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = eO + 1
	vo = l1 | 40
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(vo)
f8:
	Fn5086(m, aD, l2)
	a = m.M
	goto a3
a1:
	bQ = mD
	goto aa
eQ:
	mz = l2 + 12
	u6 = *(*int32)(unsafe.Add(a, uint32(mz)))
	aE = *(*int32)(unsafe.Add(a, uint32(u6+8)))
	if 16777216 < aE {
		goto f9
	}
	eB = aE + 1024
ga:
	if eA < eB {
		goto gb
	}
	eC = eA
gc:
	if !(eC <= aE^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bQ = 0
		goto aa
	}
	mA = eC + aE
	u7 = Fn817(m, mz, mA)
	a = m.M
	if u7 == 0 {
		goto gd
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = mB
	bQ = mB
	goto aa
f9:
	eB = int32(uint32(aE) >> 3)
	goto ga
gb:
	eC = eB
	goto gc
gd:
	u8 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	mC = 16
	eD = u8 + mC
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = eD
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = eD + mA
	*(*int32)(unsafe.Add(a, uint32(l2+mC))) = eD + mw
	mD = 1
	goto a1
a2:
	bR = mR
	goto ab
eT:
	mN = l2 + 12
	ve = *(*int32)(unsafe.Add(a, uint32(mN)))
	aF = *(*int32)(unsafe.Add(a, uint32(ve+8)))
	if 16777216 < aF {
		goto ge
	}
	eG = aF + 1024
gf:
	if eF < eG {
		goto gg
	}
	eH = eF
gh:
	if !(eH <= aF^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bR = 0
		goto ab
	}
	mO = eH + aF
	vf = Fn817(m, mN, mO)
	a = m.M
	if vf == 0 {
		goto gi
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = mP
	bR = mP
	goto ab
ge:
	eG = int32(uint32(aF) >> 3)
	goto gf
gg:
	eH = eG
	goto gh
gi:
	vg = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	mQ = 16
	eI = vg + mQ
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = eI
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = eI + mO
	*(*int32)(unsafe.Add(a, uint32(l2+mQ))) = eI + mK
	mR = 1
	goto a2
bi:
	bS = m3
	goto am
f7:
	mZ = l2 + 12
	vk = *(*int32)(unsafe.Add(a, uint32(mZ)))
	aG = *(*int32)(unsafe.Add(a, uint32(vk+8)))
	if 16777216 < aG {
		goto gj
	}
	eL = aG + 1024
gk:
	if eK < eL {
		goto gl
	}
	eM = eK
gm:
	if !(eM <= aG^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bS = 0
		goto am
	}
	m0 = eM + aG
	vl = Fn817(m, mZ, m0)
	a = m.M
	if vl == 0 {
		goto gn
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = m1
	bS = m1
	goto am
gj:
	eL = int32(uint32(aG) >> 3)
	goto gk
gl:
	eM = eL
	goto gm
gn:
	vm = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	m2 = 16
	eN = vm + m2
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = eN
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = eN + m0
	*(*int32)(unsafe.Add(a, uint32(l2+m2))) = eN + mW
	m3 = 1
	goto bi
f1:
	if h == 19611248 {
		goto gp
	}
	if h != 19614240 {
		goto gq
	}
gp:
	if h != 19614240 {
		goto gr
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	vA = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if 5 < vA {
		goto gs
	}
	if bU != nm {
		e1 = bU
		goto gt
	}
	eX = 1
	nn = 0
	no = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if no == nn {
		ny = nn
		goto bj
	}
	np = l2 + 24
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = no - nq
	ns = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ns == 0 {
		goto gu
	}
	vB = Fn9501(m, nq, 1, nr, ns)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nt
	vC = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bV = base.B2i32(eX <= vC-nt)
an:
	if bV == 0 {
		goto gv
	}
	vG = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	e1 = vG
gt:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = e1 + 1
	vH = 63
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(vH)
gv:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 1
	goto a
bh:
	bT = nj
	goto al
f3:
	nf = l2 + 12
	vt = *(*int32)(unsafe.Add(a, uint32(nf)))
	aH = *(*int32)(unsafe.Add(a, uint32(vt+8)))
	if 16777216 < aH {
		goto gw
	}
	eR = aH + 1024
gx:
	if eQ < eR {
		goto gy
	}
	eS = eQ
gz:
	if !(eS <= aH^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bT = 0
		goto al
	}
	ng = eS + aH
	vu = Fn817(m, nf, ng)
	a = m.M
	if vu == 0 {
		goto gA
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nh
	bT = nh
	goto al
gw:
	eR = int32(uint32(aH) >> 3)
	goto gx
gy:
	eS = eR
	goto gz
gA:
	vv = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ni = 16
	eT = vv + ni
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = eT
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = eT + ng
	*(*int32)(unsafe.Add(a, uint32(l2+ni))) = eT + nc
	nj = 1
	goto bh
gq:
	if h == 19634640 {
		goto gB
	}
	if h != 19635216 {
		goto gC
	}
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if h != 19635216 {
		goto gD
	}
	if bY == n0 {
		goto gE
	}
	fk = 62
	b1 = bY
bk:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = b1 + 1
	wd = l1 | fk
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(wd)
bl:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn5086(m, i, l2)
	a = m.M
	if -1 < i {
		goto gF
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
bm:
	if c == 0 {
		goto gG
	}
	fm = b + 76
	fn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fn == 19634640 {
		goto w
	}
	if fn == 19635216 {
		goto w
	}
	wj = Fn2866(m, fn, 19634640)
	a = m.M
	if wj != 0 {
		goto w
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	wl = Fn2866(m, wk, 19635216)
	a = m.M
	if wl != 0 {
		goto w
	}
	Fn4503(m, 16937459, 3147)
	a = m.M
	fq = -1
bn:
	if fq != 0 {
		goto gH
	}
	r = 1
	s = 0
b:
	wK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	switch wK + -1 {
	case 0, 2:
		goto gI
	default:
	}
	if r&base.B2i32(s == i) != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 5
	pk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pk {
		goto a
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pl
	if pl != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nZ
	vX = Fn1938(m, l0, b+24, b+76, b+72, nZ)
	a = m.M
	if vX == 0 {
		goto gK
	}
gL:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5089(m, vY, l2)
	a = m.M
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5089(m, vZ, l2)
	a = m.M
	v0 = Fn1938(m, l0, b+24, b+76, b+72, 0)
	a = m.M
	if v0 != 0 {
		goto gL
	}
gK:
	Fn5089(m, 0, l2)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v1 != 19614240 {
		goto a
	}
	Fn5108(m, l0, l2)
	a = m.M
	goto a
gr:
	nL = l2 + 16
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	vP = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if nM != vP {
		fb = nM
		goto gM
	}
	e7 = 1
	nN = 0
	nO = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if nO == nN {
		nY = nN
		goto bo
	}
	nP = l2 + 24
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = nO - nQ
	nS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if nS == 0 {
		goto gN
	}
	vQ = Fn9501(m, nQ, 1, nR, nS)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nT
	vR = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bX = base.B2i32(e7 <= vR-nT)
ao:
	if bX == 0 {
		goto x
	}
	vV = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	fb = vV
gM:
	*(*int32)(unsafe.Add(a, uint32(nL))) = fb + 1
	vW = l1 | 123
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(vW)
	goto x
gs:
	if bU != nm {
		e6 = bU
		goto gO
	}
	e2 = 1
	nz = 0
	nA = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if nA == nz {
		nK = nz
		goto bp
	}
	nB = l2 + 24
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = nA - nC
	nE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if nE == 0 {
		goto gP
	}
	vI = Fn9501(m, nC, 1, nD, nE)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nF
	vJ = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bW = base.B2i32(e2 <= vJ-nF)
ap:
	if bW == 0 {
		goto x
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	e6 = vN
gO:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = e6 + 1
	vO = l1 | 125
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(vO)
	goto x
bj:
	bV = ny
	goto an
gu:
	nu = l2 + 12
	vD = *(*int32)(unsafe.Add(a, uint32(nu)))
	aI = *(*int32)(unsafe.Add(a, uint32(vD+8)))
	if 16777216 < aI {
		goto gQ
	}
	eY = aI + 1024
gR:
	if eX < eY {
		goto gS
	}
	eZ = eX
gT:
	if !(eZ <= aI^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bV = 0
		goto an
	}
	nv = eZ + aI
	vE = Fn817(m, nu, nv)
	a = m.M
	if vE == 0 {
		goto gU
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nw
	bV = nw
	goto an
gQ:
	eY = int32(uint32(aI) >> 3)
	goto gR
gS:
	eZ = eY
	goto gT
gU:
	vF = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	nx = 16
	e0 = vF + nx
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = e0
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = e0 + nv
	*(*int32)(unsafe.Add(a, uint32(l2+nx))) = e0 + nr
	ny = 1
	goto bj
bp:
	bW = nK
	goto ap
gP:
	nG = l2 + 12
	vK = *(*int32)(unsafe.Add(a, uint32(nG)))
	aJ = *(*int32)(unsafe.Add(a, uint32(vK+8)))
	if 16777216 < aJ {
		goto gV
	}
	e3 = aJ + 1024
gW:
	if e2 < e3 {
		goto gX
	}
	e4 = e2
gY:
	if !(e4 <= aJ^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bW = 0
		goto ap
	}
	nH = e4 + aJ
	vL = Fn817(m, nG, nH)
	a = m.M
	if vL == 0 {
		goto gZ
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nI
	bW = nI
	goto ap
gV:
	e3 = int32(uint32(aJ) >> 3)
	goto gW
gX:
	e4 = e3
	goto gY
gZ:
	vM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	nJ = 16
	e5 = vM + nJ
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = e5
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = e5 + nH
	*(*int32)(unsafe.Add(a, uint32(l2+nJ))) = e5 + nD
	nK = 1
	goto bp
bo:
	bX = nY
	goto ao
gN:
	nU = l2 + 12
	vS = *(*int32)(unsafe.Add(a, uint32(nU)))
	aK = *(*int32)(unsafe.Add(a, uint32(vS+8)))
	if 16777216 < aK {
		goto g0
	}
	e8 = aK + 1024
g1:
	if e7 < e8 {
		goto g2
	}
	e9 = e7
g3:
	if !(e9 <= aK^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bX = 0
		goto ao
	}
	nV = e9 + aK
	vT = Fn817(m, nU, nV)
	a = m.M
	if vT == 0 {
		goto g4
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nW
	bX = nW
	goto ao
g0:
	e8 = int32(uint32(aK) >> 3)
	goto g1
g2:
	e9 = e8
	goto g3
g4:
	vU = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	nX = 16
	fa = vU + nX
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = fa
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = fa + nV
	*(*int32)(unsafe.Add(a, uint32(l2+nX))) = fa + nR
	nY = 1
	goto bo
gC:
	if h != 19578504 {
		goto g5
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if wP != 0 {
		goto g6
	}
	pw = 4
	*(*int32)(unsafe.Add(a, uint32(l2+pw))) = pw
	goto a
bq:
	wc = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	fk = op
	b1 = wc
	goto bk
gD:
	if bY == n0 {
		goto g7
	}
	fk = 60
	b1 = bY
	goto bk
gE:
	fc = 1
	n1 = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if n2 == n1 {
		oc = n1
		goto br
	}
	n3 = l2 + 24
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = n2 - n4
	n6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n6 == 0 {
		goto g8
	}
	v2 = Fn9501(m, n4, 1, n5, n6)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = n7
	v3 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bZ = base.B2i32(fc <= v3-n7)
aq:
	if bZ == 0 {
		goto bl
	}
	op = 62
	goto bq
br:
	bZ = oc
	goto aq
g8:
	n8 = l2 + 12
	v4 = *(*int32)(unsafe.Add(a, uint32(n8)))
	aL = *(*int32)(unsafe.Add(a, uint32(v4+8)))
	if 16777216 < aL {
		goto g9
	}
	fd = aL + 1024
ha:
	if fc < fd {
		goto hb
	}
	fe = fc
hc:
	if !(fe <= aL^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		bZ = 0
		goto aq
	}
	n9 = fe + aL
	v5 = Fn817(m, n8, n9)
	a = m.M
	if v5 == 0 {
		goto hd
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = oa
	bZ = oa
	goto aq
g9:
	fd = int32(uint32(aL) >> 3)
	goto ha
hb:
	fe = fd
	goto hc
hd:
	v6 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ob = 16
	ff = v6 + ob
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ff
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ff + n9
	*(*int32)(unsafe.Add(a, uint32(l2+ob))) = ff + n5
	oc = 1
	goto br
g7:
	fg = 1
	od = 0
	oe = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if oe == od {
		oo = od
		goto bs
	}
	of = l2 + 24
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = oe - og
	oi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if oi == 0 {
		goto he
	}
	v7 = Fn9501(m, og, 1, oh, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = oj
	v8 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	b0 = base.B2i32(fg <= v8-oj)
ar:
	if b0 == 0 {
		goto bl
	}
	op = 60
	goto bq
bs:
	b0 = oo
	goto ar
he:
	ok = l2 + 12
	v9 = *(*int32)(unsafe.Add(a, uint32(ok)))
	aM = *(*int32)(unsafe.Add(a, uint32(v9+8)))
	if 16777216 < aM {
		goto hf
	}
	fh = aM + 1024
hg:
	if fg < fh {
		goto hh
	}
	fi = fg
hi:
	if !(fi <= aM^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		b0 = 0
		goto ar
	}
	ol = fi + aM
	wa = Fn817(m, ok, ol)
	a = m.M
	if wa == 0 {
		goto hj
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	om = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = om
	b0 = om
	goto ar
hf:
	fh = int32(uint32(aM) >> 3)
	goto hg
hh:
	fi = fh
	goto hi
hj:
	wb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	on = 16
	fj = wb + on
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = fj
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = fj + ol
	*(*int32)(unsafe.Add(a, uint32(l2+on))) = fj + oh
	oo = 1
	goto bs
gG:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto a
gF:
	oq = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12])))
	if b3 == oq {
		goto hk
	}
	we = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12]))) = we
	wf = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[13]))) = wf + -1
	Fn2386(m, b3)
	a = m.M
	o = b3
hl:
	if i != 0 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
hn:
	ow = *(*int32)(unsafe.Add(a, _consts[3]))
	ox = *(*int32)(unsafe.Add(a, uint32(ow+3836)))
	oy = ox + 4
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	fl = o + -8
	*(*int32)(unsafe.Add(a, uint32(oz))) = fl
	oA = o + -4
	wh = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oz | wh&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = i
	*(*int32)(unsafe.Add(a, uint32(o+8))) = i
	oB = ow + 3824
	wi = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = wi + 1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ox
	*(*int32)(unsafe.Add(a, uint32(oy))) = fl
	c = o
	goto bm
bt:
	c = ov
	goto bm
hk:
	or = Fn4588(m, 19608672)
	a = m.M
	if or == 0 {
		ov = oq
		goto bt
	}
	o = or
	goto hl
hm:
	os = Fn2580(m, i, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = os
	if os != 0 {
		goto hn
	}
	ot = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ot {
		goto bu
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ou
	if ou != 0 {
		goto bu
	}
	Fn2323(m, o)
	a = m.M
bu:
	wg = Fn4493(m)
	a = m.M
	ov = wg
	goto bt
gH:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		cf = oF
		goto bv
	}
	oG = 0
	oH = oF
	d = oG
	fr = oG
ho:
	wo = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	wp = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	aO = Fn5102(m, oH, wo, wp)
	a = m.M
	if aO != 0 {
		goto hp
	}
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = b6
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	oI = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < oI {
		r = b6
		s = d
		goto b
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = oJ
	if oJ != 0 {
		r = b6
		s = d
		goto b
	}
	Fn2323(m, fs)
	a = m.M
	r = b6
	s = d
	goto b
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(fm)))
	oC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if oC < b4 {
		oD = b4
		goto hq
	}
	wm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b5 = wm + b4<<3
	fo = b4
hr:
	aN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if aN == 0 {
		goto hs
	}
	if aN != 19635428 {
		goto ht
	}
hs:
	fp = fo + 1
	if fp <= oC {
		b5 = b5 + 8
		fo = fp
		goto hr
	}
	oD = fp
hq:
	*(*int32)(unsafe.Add(a, uint32(fm))) = oD + 1
	fq = 0
	goto bn
ht:
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 1
	oE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < oE {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = oE + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aN
	wn = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = wn
	fq = 1
	goto bn
bv:
	fE = 0
	pg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if pg <= 1073741823 {
		goto hv
	}
	r = fE
	s = i
	goto b
hw:
	cf = pe
	goto bv
hp:
	if 1029 < uint32(d+5) {
		goto hx
	}
	q = d<<4 + 19674560
y:
	if q != 0 {
		goto hy
	}
	aS = 0
as:
	o6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o6 {
		goto bw
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o7
	if o7 != 0 {
		goto bw
	}
	Fn2323(m, aO)
	a = m.M
bw:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o8 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < o8 {
		goto bx
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = o9
	if o9 != 0 {
		goto bx
	}
	Fn2323(m, fy)
	a = m.M
bx:
	if aS != 0 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	r = 1
	s = d
	goto b
hy:
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	wv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = wv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	oQ = 3
	ww = m.G0
	aQ = ww - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = b
	wx = 0
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	if cb == wx {
		goto hA
	}
	wy = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24]))) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[25]))) = wz + -1
	Fn2386(m, cb)
	a = m.M
	F = cb
hB:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	oS = oQ
	fv = F + 16
	oT = 0
hC:
	oU = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = oU + 4
	oV = 1
	cc = *(*int32)(unsafe.Add(a, uint32(oU)))
	if oT&oV != 0 {
		fw = oV
		goto hD
	}
	wA = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(wA+85))))
	fw = int32(uint32(wB&64) >> 6)
hD:
	oW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < oW {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = oW + 1
hE:
	*(*int32)(unsafe.Add(a, uint32(fv))) = cc
	oX = oS + -1
	if oX != 0 {
		oS = oX
		fv = fv + 4
		oT = fw
		goto hC
	}
	if fw == 0 {
		aR = F
		goto by
	}
	oY = *(*int32)(unsafe.Add(a, _consts[3]))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY+3836)))
	o0 = oZ + 4
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	fx = F + -8
	*(*int32)(unsafe.Add(a, uint32(o1))) = fx
	o2 = F + -4
	wC = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o1 | wC&3
	o3 = oY + 3824
	wD = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = wD + 1
	*(*int32)(unsafe.Add(a, uint32(fx))) = oZ
	*(*int32)(unsafe.Add(a, uint32(o0))) = fx
	aR = F
by:
	m.G0 = aQ + 16
	o4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < o4 {
		aS = aR
		goto as
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = o5
	if o5 != 0 {
		aS = aR
		goto as
	}
	Fn2323(m, q)
	a = m.M
	aS = aR
	goto as
hx:
	if 2147483646 < uint32(d+1073741823) {
		goto hF
	}
	wq = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26])))
	if b8 == wq {
		goto hG
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26]))) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27]))) = ws + -1
	Fn2386(m, b8)
	a = m.M
	b9 = b8
hH:
	oL = d >> 31
	*(*int32)(unsafe.Add(a, uint32(b9+12))) = d ^ oL - oL
	oM = 8
	*(*int32)(unsafe.Add(a, uint32(b9+oM))) = int32(uint32(d)>>30)&2 | oM
	q = b9
	goto y
hF:
	S = Fn2589(m, 20)
	a = m.M
	if S != 0 {
		goto hI
	}
	wu = Fn4493(m)
	a = m.M
	q = 0
	goto y
hG:
	aP = Fn2589(m, 16)
	a = m.M
	if aP == 0 {
		wt = Fn4493(m)
		a = m.M
		q = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 19610276
	oK = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < oK {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = oK + 1
hJ:
	Fn2386(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = 1
	b9 = aP
	goto hH
hI:
	oN = d >> 31
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 19610276
	oO = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < oO {
		goto hK
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = oO + 1
hK:
	Fn2386(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S+8))) = int32(uint32(d)>>30)&2 | 16
	ft = S + 12
	fu = d ^ oN - oN
hL:
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu & 1073741823
	oP = int32(uint32(fu) >> 30)
	if oP != 0 {
		ft = ft + 4
		fu = oP
		goto hL
	}
	q = S
	goto y
hM:
	aR = 0
	goto by
hA:
	oR = Fn4590(m, 19637168, oQ)
	a = m.M
	if oR != 0 {
		F = oR
		goto hB
	}
	goto hM
hz:
	wE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(wE+fr))) = aS
	fz = b + 76
	fA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fA == 19634640 {
		goto z
	}
	if fA == 19635216 {
		goto z
	}
	wF = Fn2866(m, fA, 19634640)
	a = m.M
	if wF != 0 {
		goto z
	}
	wG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	wH = Fn2866(m, wG, 19635216)
	a = m.M
	if wH != 0 {
		goto z
	}
	Fn4503(m, 16937459, 3147)
	a = m.M
	fD = -1
bz:
	if fD == 0 {
		pd = 1
		r = pd
		s = d + pd
		goto b
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+24))
	pf = d + 1
	if i != pf {
		oH = pe
		d = pf
		fr = fr + 4
		goto ho
	}
	goto hw
z:
	cd = *(*int32)(unsafe.Add(a, uint32(fz)))
	pa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if pa < cd {
		pb = cd
		goto hN
	}
	wI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ce = wI + cd<<3
	fB = cd
hO:
	aT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aT == 0 {
		goto hP
	}
	if aT != 19635428 {
		goto hQ
	}
hP:
	fC = fB + 1
	if fC <= pa {
		ce = ce + 8
		fB = fC
		goto hO
	}
	pb = fC
hN:
	*(*int32)(unsafe.Add(a, uint32(fz))) = pb + 1
	fD = 0
	goto bz
hQ:
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 1
	pc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pc {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = pc + 1
hR:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aT
	wJ = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = wJ
	fD = 1
	goto bz
hv:
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ph
	if ph != 0 {
		r = fE
		s = i
		goto b
	}
	Fn2323(m, cf)
	a = m.M
	r = fE
	s = i
	goto b
gI:
	pi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pi {
		goto a
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pj
	if pj != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
gJ:
	if c == 0 {
		goto hS
	}
	wL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(wL+87))))
	if wM&2 != 0 {
		goto hT
	}
hS:
	Fn4503(m, 16937432, 3235)
	a = m.M
	fF = -1
bA:
	if fF != 0 {
		goto hU
	}
	if i < 1 {
		goto hV
	}
	fG = 0
	pp = i
hW:
	wN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	wO = *(*int32)(unsafe.Add(a, uint32(wN+fG)))
	pq = *(*int32)(unsafe.Add(a, uint32(wO+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pq
	Fn5089(m, pq, l2)
	a = m.M
	pr = pp + -1
	if pr != 0 {
		fG = fG + 4
		pp = pr
		goto hW
	}
hV:
	ps = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ps {
		goto a
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pt
	if pt != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
hU:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	pu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pu {
		goto a
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pv
	if pv != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
hT:
	pm = 0
	cg = Fn1720(m, c, pm, pm)
	a = m.M
	if cg == 0 {
		fF = -1
		goto bA
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pn {
		goto bB
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = po
	if po != 0 {
		goto bB
	}
	Fn2323(m, cg)
	a = m.M
bB:
	fF = 0
	goto bA
g5:
	xi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pV = *(*int32)(unsafe.Add(a, uint32(xi+80)))
	if pV != 0 {
		goto hX
	}
	pW = 0
hY:
	if pW == 0 {
		goto hZ
	}
	pX = 0
	xk = Fn524(m, l0, b+24, pX)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	cj = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if xk == pX {
		goto h0
	}
	if cj != pY {
		fS = cj
		goto h1
	}
	fO = 1
	pZ = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if p0 == pZ {
		qa = pZ
		goto bC
	}
	p1 = l2 + 24
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = p0 - p2
	p4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p4 == 0 {
		goto h2
	}
	xl = Fn9501(m, p2, 1, p3, p4)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = p5
	xm = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	ck = base.B2i32(fO <= xm-p5)
at:
	if ck == 0 {
		goto h3
	}
	xq = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	fS = xq
h1:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = fS + 1
	xr = 63
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(xr)
h3:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 1
	qb = l2 + 8
	xs = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = xs + -1
	goto a
g6:
	wQ = m.G0
	aU = wQ - 16
	m.G0 = aU
	fH = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if fH != 0 {
		goto h4
	}
	aV = Fn2579(m, 16)
	a = m.M
	if aV == 0 {
		goto h5
	}
	ri = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = ri
	*(*int64)(unsafe.Add(a, uint32(aV))) = ri
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = aV
	py = aV
h6:
	pz = l0 + 8
	wS = *(*int32)(unsafe.Add(a, uint32(pz)))
	z = Fn770(m, l0+128, wS<<1)
	a = m.M
	if z != 0 {
		goto h7
	}
	p = 0
i:
	m.G0 = aU + 16
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		goto a
	}
	pF = l2 + 16
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	wV = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if pG != wV {
		fN = pG
		goto h8
	}
	fJ = 1
	pH = 0
	pI = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if pI == pH {
		pS = pH
		goto bD
	}
	pJ = l2 + 24
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = pI - pK
	pM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if pM == 0 {
		goto h9
	}
	wW = Fn9501(m, pK, 1, pL, pM)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = pN
	wX = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	ci = base.B2i32(fJ <= wX-pN)
au:
	if ci == 0 {
		goto ia
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	fN = w1
h8:
	*(*int32)(unsafe.Add(a, uint32(pF))) = fN + 1
	w2 = l1 | 99
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(w2)
ia:
	w3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Fn5086(m, w3, l2)
	a = m.M
	w4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	Fn5086(m, w4, l2)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Fn5086(m, w5, l2)
	a = m.M
	w6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn5086(m, w6, l2)
	a = m.M
	w7 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	Fn5086(m, w7, l2)
	a = m.M
	Fn5089(m, p, l2)
	a = m.M
	w8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn5089(m, w8, l2)
	a = m.M
	w9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn5089(m, w9, l2)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	Fn5089(m, xa, l2)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Fn5089(m, xb, l2)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	Fn5089(m, xc, l2)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	Fn5089(m, xd, l2)
	a = m.M
	xe = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	Fn5089(m, xe, l2)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	Fn5086(m, xf, l2)
	a = m.M
	xg = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	Fn5089(m, xg, l2)
	a = m.M
	xh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn5089(m, xh, l2)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pT {
		goto bE
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pU
	if pU != 0 {
		goto bE
	}
	Fn2323(m, p)
	a = m.M
bE:
	Fn5108(m, l0, l2)
	a = m.M
	goto a
h4:
	aW = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aW == 0 {
		py = fH
		goto h6
	}
	px = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < px {
		p = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = px + 1
	p = aW
	goto i
h5:
	wR = Fn4493(m)
	a = m.M
	p = 0
	goto i
h7:
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	if pA < 1 {
		goto ib
	}
	ch = 0
ic:
	Fn4939(m, aU+14, l0, ch)
	a = m.M
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+14)))
	pB = ch << 1
	wU = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+14)))
	*(*uint16)(unsafe.Add(a, uint32(z+16+pB))) = uint16(wU)
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(wT)+uint32(_consts[29]))))
	if fI == 0 {
		goto bF
	}
	pC = fI << 1
	if pC == 0 {
		goto bF
	}
	base.MemoryFill(m, z+18+pB, int32(0), pC)
bF:
	pD = ch + fI + 1
	if pD < pA {
		ch = pD
		goto ic
	}
ib:
	*(*int32)(unsafe.Add(a, uint32(py))) = z
	pE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pE {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = pE + 1
	p = z
	goto i
bD:
	ci = pS
	goto au
h9:
	pO = l2 + 12
	wY = *(*int32)(unsafe.Add(a, uint32(pO)))
	aX = *(*int32)(unsafe.Add(a, uint32(wY+8)))
	if 16777216 < aX {
		goto id
	}
	fK = aX + 1024
ie:
	if fJ < fK {
		goto ig
	}
	fL = fJ
ih:
	if !(fL <= aX^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		ci = 0
		goto au
	}
	pP = fL + aX
	wZ = Fn817(m, pO, pP)
	a = m.M
	if wZ == 0 {
		goto ii
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	pQ = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = pQ
	ci = pQ
	goto au
id:
	fK = int32(uint32(aX) >> 3)
	goto ie
ig:
	fL = fK
	goto ih
ii:
	w0 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	pR = 16
	fM = w0 + pR
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = fM
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = fM + pP
	*(*int32)(unsafe.Add(a, uint32(l2+pR))) = fM + pL
	pS = 1
	goto bD
hZ:
	xL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if xL != 19636064 {
		goto ij
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	cm = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	xM = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if 4 < xM {
		goto ik
	}
	if cm != qA {
		f7 = cm
		goto il
	}
	f3 = 1
	qB = 0
	qC = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if qC == qB {
		qM = qB
		goto bG
	}
	qD = l2 + 24
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = qC - qE
	qG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if qG == 0 {
		goto im
	}
	xN = Fn9501(m, qE, 1, qF, qG)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qH
	xO = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	cn = base.B2i32(f3 <= xO-qH)
av:
	if cn == 0 {
		goto in
	}
	xS = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	f7 = xS
il:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = f7 + 1
	xT = 63
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(xT)
in:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 1
	goto a
hX:
	xj = *(*int32)(unsafe.Add(a, uint32(pV)))
	pW = base.B2i32(xj != 0)
	goto hY
h0:
	if cj != pY {
		fX = cj
		goto io
	}
	fT = 1
	qc = 0
	qd = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if qd == qc {
		qn = qc
		goto bH
	}
	qe = l2 + 24
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = qd - qf
	qh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if qh == 0 {
		goto ip
	}
	xt = Fn9501(m, qf, 1, qg, qh)
	a = m.M
	qi = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qi
	xu = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	cl = base.B2i32(fT <= xu-qi)
aw:
	if cl == 0 {
		goto iq
	}
	xy = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	fX = xy
io:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = fX + 1
	xz = l1 | 115
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(xz)
iq:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5086(m, n, l2)
	a = m.M
	if n == 0 {
		goto ax
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if T == 0 {
		goto ax
	}
	xA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	fZ = xA - T
	qo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if qo == 0 {
		goto ir
	}
	if fZ < n {
		goto is
	}
	if n == 0 {
		goto it
	}
	base.MemoryCopy(m, T, fY, n)
it:
	qp = l2 + 16
	xB = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = xB + n
A:
	Fn519(m, b+24)
	a = m.M
	goto a
bC:
	ck = qa
	goto at
h2:
	p6 = l2 + 12
	xn = *(*int32)(unsafe.Add(a, uint32(p6)))
	aY = *(*int32)(unsafe.Add(a, uint32(xn+8)))
	if 16777216 < aY {
		goto iu
	}
	fP = aY + 1024
iv:
	if fO < fP {
		goto iw
	}
	fQ = fO
ix:
	if !(fQ <= aY^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		ck = 0
		goto at
	}
	p7 = fQ + aY
	xo = Fn817(m, p6, p7)
	a = m.M
	if xo == 0 {
		goto iy
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = p8
	ck = p8
	goto at
iu:
	fP = int32(uint32(aY) >> 3)
	goto iv
iw:
	fQ = fP
	goto ix
iy:
	xp = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	p9 = 16
	fR = xp + p9
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = fR
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = fR + p7
	*(*int32)(unsafe.Add(a, uint32(l2+p9))) = fR + p3
	qa = 1
	goto bC
bH:
	cl = qn
	goto aw
ip:
	qj = l2 + 12
	xv = *(*int32)(unsafe.Add(a, uint32(qj)))
	aZ = *(*int32)(unsafe.Add(a, uint32(xv+8)))
	if 16777216 < aZ {
		goto iz
	}
	fU = aZ + 1024
iA:
	if fT < fU {
		goto iB
	}
	fV = fT
iC:
	if !(fV <= aZ^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		cl = 0
		goto aw
	}
	qk = fV + aZ
	xw = Fn817(m, qj, qk)
	a = m.M
	if xw == 0 {
		goto iD
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	ql = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ql
	cl = ql
	goto aw
iz:
	fU = int32(uint32(aZ) >> 3)
	goto iA
iB:
	fV = fU
	goto iC
iD:
	xx = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	qm = 16
	fW = xx + qm
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = fW
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = fW + qk
	*(*int32)(unsafe.Add(a, uint32(l2+qm))) = fW + qg
	qn = 1
	goto bH
ax:
	goto A
ir:
	if n <= fZ {
		qy = T
		goto bI
	}
	qt = l2 + 12
	xG = *(*int32)(unsafe.Add(a, uint32(qt)))
	a0 = *(*int32)(unsafe.Add(a, uint32(xG+8)))
	if 16777216 < a0 {
		goto iE
	}
	f0 = a0 + 1024
iF:
	qu = n - fZ
	if qu < f0 {
		goto iG
	}
	f1 = qu
iH:
	if f1 <= a0^2147483647 {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto A
is:
	qq = l2 + 24
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = 1
	xC = Fn9501(m, qr, qs, T-qr, qo)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xD
	xE = *(*int32)(unsafe.Add(a, uint32(l2)))
	xF = Fn9501(m, fY, qs, n, xE)
	a = m.M
	goto A
bI:
	if n == 0 {
		goto iJ
	}
	base.MemoryCopy(m, qy, fY, n)
iJ:
	qz = l2 + 16
	xK = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = xK + n
	goto ax
iI:
	xH = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	qv = f1 + a0
	xI = Fn817(m, qt, qv)
	a = m.M
	if xI == 0 {
		goto iK
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto A
iE:
	f0 = int32(uint32(a0) >> 3)
	goto iF
iG:
	f1 = f0
	goto iH
iK:
	xJ = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	qw = 16
	f2 = xJ + qw
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = f2
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = f2 + qv
	qx = f2 + (T - xH)
	*(*int32)(unsafe.Add(a, uint32(l2+qw))) = qx
	qy = qx
	goto bI
ij:
	qZ = l2 + 16
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	x4 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if q0 != x4 {
		gh = q0
		goto iL
	}
	gd = 1
	q1 = 0
	q2 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if q2 == q1 {
		rc = q1
		goto bJ
	}
	q3 = l2 + 24
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = q2 - q4
	q6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q6 == 0 {
		goto iM
	}
	x5 = Fn9501(m, q4, 1, q5, q6)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = q7
	x6 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	cp = base.B2i32(gd <= x6-q7)
ay:
	if cp == 0 {
		goto iN
	}
	ya = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	gh = ya
iL:
	*(*int32)(unsafe.Add(a, uint32(qZ))) = gh + 1
	yb = l1 | 63
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(yb)
iN:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 1
	goto a
ik:
	if cm != qA {
		gc = cm
		goto iO
	}
	f8 = 1
	qN = 0
	qO = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if qO == qN {
		qY = qN
		goto bK
	}
	qP = l2 + 24
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = qO - qQ
	qS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if qS == 0 {
		goto iP
	}
	xU = Fn9501(m, qQ, 1, qR, qS)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qT
	xV = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	co = base.B2i32(f8 <= xV-qT)
az:
	if co == 0 {
		goto iQ
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	gc = xZ
iO:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = gc + 1
	x0 = l1 | 58
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(x0)
iQ:
	x1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn5089(m, x1, l2)
	a = m.M
	x2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn5089(m, x2, l2)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn5089(m, x3, l2)
	a = m.M
	Fn5108(m, l0, l2)
	a = m.M
	goto a
bG:
	cn = qM
	goto av
im:
	qI = l2 + 12
	xP = *(*int32)(unsafe.Add(a, uint32(qI)))
	a1 = *(*int32)(unsafe.Add(a, uint32(xP+8)))
	if 16777216 < a1 {
		goto iR
	}
	f4 = a1 + 1024
iS:
	if f3 < f4 {
		goto iT
	}
	f5 = f3
iU:
	if !(f5 <= a1^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		cn = 0
		goto av
	}
	qJ = f5 + a1
	xQ = Fn817(m, qI, qJ)
	a = m.M
	if xQ == 0 {
		goto iV
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	qK = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = qK
	cn = qK
	goto av
iR:
	f4 = int32(uint32(a1) >> 3)
	goto iS
iT:
	f5 = f4
	goto iU
iV:
	xR = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	qL = 16
	f6 = xR + qL
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = f6
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = f6 + qJ
	*(*int32)(unsafe.Add(a, uint32(l2+qL))) = f6 + qF
	qM = 1
	goto bG
bK:
	co = qY
	goto az
iP:
	qU = l2 + 12
	xW = *(*int32)(unsafe.Add(a, uint32(qU)))
	a2 = *(*int32)(unsafe.Add(a, uint32(xW+8)))
	if 16777216 < a2 {
		goto iW
	}
	f9 = a2 + 1024
iX:
	if f8 < f9 {
		goto iY
	}
	ga = f8
iZ:
	if !(ga <= a2^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		co = 0
		goto az
	}
	qV = ga + a2
	xX = Fn817(m, qU, qV)
	a = m.M
	if xX == 0 {
		goto i0
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = qW
	co = qW
	goto az
iW:
	f9 = int32(uint32(a2) >> 3)
	goto iX
iY:
	ga = f9
	goto iZ
i0:
	xY = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	qX = 16
	gb = xY + qX
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = gb
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = gb + qV
	*(*int32)(unsafe.Add(a, uint32(l2+qX))) = gb + qR
	qY = 1
	goto bK
bJ:
	cp = rc
	goto ay
iM:
	q8 = l2 + 12
	x7 = *(*int32)(unsafe.Add(a, uint32(q8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(x7+8)))
	if 16777216 < a3 {
		goto i1
	}
	ge = a3 + 1024
i2:
	if gd < ge {
		goto i3
	}
	gf = gd
i4:
	if !(gf <= a3^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
		cp = 0
		goto ay
	}
	q9 = gf + a3
	x8 = Fn817(m, q8, q9)
	a = m.M
	if x8 == 0 {
		goto i5
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ra
	cp = ra
	goto ay
i1:
	ge = int32(uint32(a3) >> 3)
	goto i2
i3:
	gf = ge
	goto i4
i5:
	x9 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	rb = 16
	gg = x9 + rb
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = gg
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = gg + q9
	*(*int32)(unsafe.Add(a, uint32(l2+rb))) = gg + q5
	rc = 1
	goto bJ
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, b, G, n, h, H, I, e, o, J, p, q, d, i, K int32
	var r, s, L, N, j, t, u, v, w, k, O, x, l, y, z, f int32
	var A, B, C, P, D, Q, R, S, T, U, V, W, X, Y, Z, c int32
	var g int64
	_, _ = N, R
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	G = m.G0
	n = 16
	h = G - n
	m.G0 = h
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	I = Fn5582(m, H, 16809883, 16873797, b)
	a = m.M
	m.G0 = h + n
	if I < 0 {
		c = E
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	e = Fn2589(m, 67)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = o + 1
f:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 50
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+66))) = uint8(J)
	q = e
g:
	d = q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	K = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	if l1 < 3 {
		goto c
	}
	r = 0
	s = Fn4726(m, 1777, 1778, 1906, r, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn1228(m, L)
	a = m.M
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		c = j
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		c = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = j
a:
	m.G0 = b + 48
	return c
e:
	p = Fn4493(m)
	a = m.M
	if p != 0 {
		q = p
		goto g
	}
	d = 0
	goto h
c:
	Fn5089(m, l0, b+8)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto i
	}
	Fn4730(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		goto j
	}
	k = b + 20
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = Fn816(m, k, O-w+-16)
	a = m.M
	if -1 < x {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	if x < 0 {
		c = 0
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A == 0 {
		c = f
		goto a
	}
	if f == 0 {
		D = A
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = P
k:
	switch D + -2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Z, 16797886)
	a = m.M
	c = Y
	goto a
o:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, X, 16857053)
	a = m.M
	c = W
	goto a
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, V, 16924016)
	a = m.M
	c = U
	goto a
l:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, 16870570)
	a = m.M
	c = S
	goto a
m:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn1228(m, Q)
	a = m.M
	c = 0
	goto a
}
func Fn5812(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30]))) = kO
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
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	if cY == kQ {
		goto aJ
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30]))) = kR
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
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30]))) = kP
	a2 = aA
	goto I
aC:
	cW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	f4 = 3
	if !(288 < uint32((cW-K+-6224)>>(uint(f4)%32)+f4)) {
		*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31]))) = cW + 24
		fp = cW
		goto H
	}
	f5 = Fn2579(m, 24)
	a = m.M
	if f5 != 0 {
		fp = f5
		goto H
	}
	return 0
aM:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	f6 = 3
	if !(288 < uint32((cX-K+-6224)>>(uint(f6)%32)+f6)) {
		*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31]))) = cX + 24
		fm = cX
		goto J
	}
	f7 = Fn2579(m, 24)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	if c0 == kS {
		goto aN
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32]))) = kT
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
	kJ = *(*float64)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[33])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[30])))
	if dy == kZ {
		goto bc
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[30]))) = k0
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
	Fn2582(m, aY)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	f8 = 3
	if !(288 < uint32((cZ-a5+-6224)>>(uint(f8)%32)+f8)) {
		*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31]))) = cZ + 24
		fj = cZ
		goto K
	}
	f9 = Fn2579(m, 24)
	a = m.M
	if f9 != 0 {
		fj = f9
		goto K
	}
	return 0
aN:
	c1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	if 288 < uint32((c1-a6+-6224)>>3+4) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31]))) = c1 + 32
	c2 = c1
bi:
	*(*int64)(unsafe.Add(a, uint32(c2+4))) = 8589934593
	b = c2
	goto aO
bh:
	ga = Fn2579(m, 32)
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
	Fn2582(m, h)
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
	Fn2582(m, ag)
	a = m.M
u:
	kr = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if kr < 8 {
		goto cr
	}
	Fn2582(m, af)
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
	Fn2582(m, bJ)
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
	gY = Fn2579(m, gT&-8)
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
	dz = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[31]))) = dz + gQ<<3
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
	fM = *(*float64)(unsafe.Add(a, uint32(d&15<<(uint(g6)%32))+uint32(_consts[33])))
	if dD == 0 {
		fN = fM
		g8 = dE
		goto cJ
	}
	cM = fM
	dF = dD
	dG = 17480016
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
	lb = *(*int32)(unsafe.Add(a, uint32(hx<<2)+uint32(_consts[34])))
	hy = Fn5801(m, X, lb, d0)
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
	hE = Fn5803(m, bm, b)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hF < 8 {
		goto cV
	}
	Fn2582(m, b)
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
	ed = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32])))
	if ed == ln {
		goto cY
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32]))) = lo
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
	lp = *(*int32)(unsafe.Add(a, uint32(hP<<2)+uint32(_consts[34])))
	hQ = Fn5801(m, aM, lp, eg)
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
	h4 = Fn5804(m, aL, h3)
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
	Fn2582(m, C)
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
	Fn2582(m, s)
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
	Fn2582(m, bI)
	a = m.M
	aW = e
	aX = fb
	goto i
dv:
	k9 = 0
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[32])))
	if dV == k9 {
		goto dw
	}
	la = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[32]))) = la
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
	ai = *(*float64)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[33])))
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
	kL = *(*float64)(unsafe.Add(a, uint32(hb&15<<3)+uint32(_consts[33])))
	fO = base.F64_mul(D, kL)
	hc = hb >> 4
	if hc == ha {
		az = fO
		bk = g9
		goto v
	}
	cO = fO
	dJ = hc
	dK = 17480016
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
	fQ = *(*float64)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[35])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	if 288 < uint32((dW-bl+-6224)>>3+4) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31]))) = dW + 32
	dX = dW
dU:
	*(*int64)(unsafe.Add(a, uint32(dX+4))) = 8589934593
	cl = dX
	goto dx
dT:
	hw = Fn2579(m, 32)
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
	li = *(*int32)(unsafe.Add(a, uint32(hH<<2)+uint32(_consts[34])))
	hI = Fn5801(m, b, li, d6)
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
	hA = Fn5803(m, Y, ld)
	a = m.M
	if Y == 0 {
		goto af
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if hB < 8 {
		goto d1
	}
	Fn2582(m, Y)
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
	lf = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = lf
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[30]))) = Y
	goto af
cV:
	lg = *(*int32)(unsafe.Add(a, _consts[3]))
	hG = lg + hF<<2
	lh = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lh
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[30]))) = b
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
	hK = Fn5803(m, Z, lk)
	a = m.M
	if Z == 0 {
		goto ag
	}
	hL = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if hL < 8 {
		goto d5
	}
	Fn2582(m, Z)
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
	lm = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(Z))) = lm
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[30]))) = Z
	goto ag
cY:
	ee = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	if 288 < uint32((ee-bn+-6224)>>3+4) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31]))) = ee + 32
	ef = ee
d7:
	*(*int64)(unsafe.Add(a, uint32(ef+4))) = 8589934593
	aM = ef
	goto cZ
d6:
	hO = Fn2579(m, 32)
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
	hS = Fn5803(m, aa, lr)
	a = m.M
	if aa == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hT < 8 {
		goto eb
	}
	Fn2582(m, aa)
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
	lt = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[30]))) = aa
	goto ah
ab:
	h5 = es + ap
	if h5 < 1 {
		c = bo
		goto ec
	}
	h6 = Fn5804(m, bo, h5)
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
	co = Fn5801(m, ab, 10, eu)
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
	ig = Fn5801(m, E, 10, ie)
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
	ac = Fn5801(m, c, 5, ih)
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
	P = Fn5804(m, j2, 1)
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
	eK = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[30])))
	if eK == lH {
		goto eF
	}
	lI = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[30]))) = lI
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
	iP = Fn5801(m, z, 10, eJ)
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
	iR = Fn5804(m, k, iQ)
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
	ae = Fn5805(m, c, l)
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
	Fn2582(m, ae)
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
	i3 = Fn5804(m, cv, 1)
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
	iZ = Fn2579(m, iX&-8)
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
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[31])))
	iU = 3
	iV = int32(int64(int32(4)<<(uint(ar)%32)) + int64(int32(24)))
	iW = int32(uint32(iV) >> (uint(iU) % 32))
	if 288 < uint32((eL-ct+-6224)>>(uint(iU)%32)+iW) {
		iX = iV
		iY = iT
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[31]))) = eL + iW<<3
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
	lU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = lU
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[30]))) = ae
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
	H = Fn5804(m, f, 1)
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
	bD = Fn5801(m, f, 10, jX)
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
	e5 = Fn5801(m, l, 10, jY)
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
	e6 = Fn5801(m, r, 10, 0)
	a = m.M
	if e6 == 0 {
		w = l
		B = bD
		C = c
		s = 0
		goto e
	}
	jZ = Fn5801(m, l, 10, 0)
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
	ma = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(C))) = ma
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[30]))) = C
	goto dr
ds:
	mb = *(*int32)(unsafe.Add(a, _consts[3]))
	kh = mb + kg<<2
	mc = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(s))) = mc
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[30]))) = s
	I = w
	J = B
	goto c
du:
	md = *(*int32)(unsafe.Add(a, _consts[3]))
	kj = md + ki<<2
	me = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(bI))) = me
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[30]))) = bI
	aW = e
	aX = fb
	goto i
bf:
	mf = *(*int32)(unsafe.Add(a, _consts[3]))
	kl = mf + kk<<2
	mg = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(aY))) = mg
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[30]))) = aY
	aZ = cD
	goto S
bg:
	cE = aZ + -4
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = int32(1) << (uint(cF) % 32)
	if !(cF < 8) {
		Fn2582(m, cE)
		a = m.M
		return 0
	}
	mh = 0
	mi = *(*int32)(unsafe.Add(a, _consts[3]))
	km = mi + cF<<2
	mj = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(cE))) = mj
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[30]))) = cE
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
	mm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mm
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[30]))) = bJ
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
	mo = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(ag))) = mo
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[30]))) = ag
	goto u
cr:
	mp = *(*int32)(unsafe.Add(a, _consts[3]))
	ks = mp + kr<<2
	mq = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(af))) = mq
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[30]))) = af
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
	mv = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h))) = mv
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[30]))) = h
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
func Fn9573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, j0, b, V, bp, fh, p, fi, fj, fk, fl, f, i, j, k, cv int32
	var e, fm, ag, fn, fo, bq, cw, j1, fp, cx, j2, G, cy, br, fq, j3 int32
	var j4, fr, fs, cz, ft, j5, j6, aU, aV, ah, aW, fu, fv, fw, fx, aX int32
	var fy, cA, cB, fz, fA, fB, A, aY, H, j7, cC, j8, j9, fC, fD, fE int32
	var fF, ka, cD, cE, bs, fG, fH, ai, aj, bt, bu, kb, cF, kc, fI, fJ int32
	var kd, fK, fL, ke, fM, fN, fO, fP, fQ, fR, fS, fT, fU, B, cG, kf int32
	var fV, n, g, W, c, kg, fW, kh, cH, ki, fX, fY, fZ, f0, f1, f2 int32
	var f3, cI, cJ, f4, f5, cK, f6, cL, kj, f7, X, d, C, bv, bw, f8 int32
	var l, ak, f9, bx, by, h, ga, cM, gb, q, I, kk, kl, km, kn, ko int32
	var kp, kq, gc, gd, bz, aZ, cN, cO, ge, gf, bA, kr, ks, gg, cP, kt int32
	var bB, cQ, gh, gi, gj, gk, gl, a0, a1, gm, cR, ku, cS, gn, gp, bC int32
	var cT, gq, cU, kv, cV, cW, gr, kw, J, K, v, L, N, cX, gs, gt int32
	var kx, ky, gu, gv, gw, gx, gy, kz, kA, kB, gz, gA, al, gB, cY, gC int32
	var bD, cZ, gD, gE, kC, kD, c0, kE, a2, am, bE, kF, c1, gF, kG, kH int32
	var c2, gG, kI, kJ, gH, c3, c4, a3, c5, gI, gJ, kK, bF, c6, r, kL int32
	var a4, an, bG, kM, c7, gK, kN, kO, c8, gL, kP, kQ, gM, c9, gN, gO int32
	var kR, da, db, kS, kT, O, kU, a5, ao, bH, kV, dc, gP, kW, kX, dd int32
	var gQ, kY, kZ, gR, k0, de, gS, D, df, ap, aq, ar, bI, k1, dg, gT int32
	var k2, k3, dh, k4, gU, di, k5, k6, a6, k7, k8, gV, gW, gX, gY, gZ int32
	var k9, as, bJ, la, dj, g0, lb, lc, dk, g1, ld, le, g2, a7, g3, dl int32
	var lf, g4, g5, g6, g7, lg, g8, g9, Y, Z, at, bK, lh, ha, s, dm int32
	var hb, dn, do, au, dp, hc, dq, hd, bL, he, hf, a8, a9, hg, li, lj int32
	var bM, dr, ds, dt, lk, hh, ll, aa, av, hi, hj, hk, ba, lm, hl, hm int32
	var bN, hn, ho, du, hp, ln, dv, bO, dw, lo, dx, dy, dz, hq, dA, P int32
	var w, hr, hs, ht, hu, hv, hw, hx, aw, hy, lp, hz, dB, hA, hB, hC int32
	var hD, E, dC, hE, hF, hG, hH, hI, dD, hJ, hK, hL, hM, hN, hO, ab int32
	var hP, dE, dF, bP, lq, hQ, lr, hR, hS, ac, bQ, hT, dG, ls, hU, bb int32
	var dH, hV, hW, hX, hY, hZ, h0, bR, bS, bT, h1, h2, dI, x, t, h3 int32
	var y, dJ, lt, h4, h5, lu, h6, dK, h7, h8, bc, h9, bU, ia, ib, dL int32
	var lv, ic, id, ie, ig, lw, bd, ih, dM, ii, dN, ij, dO, ik, dP, il int32
	var o, be, ad, dQ, im, dR, lx, in, io, ip, dS, iq, bV, dT, ir, dU int32
	var ly, dV, dW, is, lz, bW, it, dX, dY, iu, iv, iw, bX, ix, Q, dZ int32
	var ax, bY, lA, d0, iy, lB, lC, d1, iz, lD, lE, lF, lG, ay, bZ, lH int32
	var d2, iA, lI, lJ, d3, iB, lK, lL, d4, b0, d5, iC, b1, d6, iD, d7 int32
	var lM, d8, d9, iE, lN, az, ea, eb, iF, bf, iG, iH, lO, aA, lP, lQ int32
	var b2, lR, lS, ec, bg, ed, iI, b3, ee, iJ, ef, lT, eg, eh, iK, lU int32
	var b4, iL, iM, lV, iN, iO, lW, ei, iP, b5, ej, iQ, lX, bh, aB, b6 int32
	var lY, ek, iR, lZ, l5, el, iS, l6, l7, iT, bi, b7, em, iU, b8, en int32
	var iV, eo, l8, ep, eq, iW, l9, er, iX, iY, ma, aC, iZ, mb, mc, es int32
	var md, me, aD, et, mf, i0, mg, b9, i1, eu, ev, i2, mh, bj, aE, ca int32
	var mi, ew, i3, mj, mk, ex, i4, ml, mm, mn, mo, aF, cb, mp, ey, i5 int32
	var mq, mr, ez, i6, ms, mt, i7, i8, u, i9, ja, jb, jc, bk, mu, eA int32
	var jd, eB, je, cc, eC, jf, eD, mv, eE, eF, jg, mw, eG, jh, ji, mx int32
	var eH, jj, eI, my, jk, bl, jl, mz, mA, jm, eJ, mB, cd, eK, bm, jn int32
	var eL, R, eM, aG, ce, mC, eN, jo, mD, mE, eO, jp, mF, mG, mH, mI int32
	var aH, cf, mJ, eP, jq, mK, mL, eQ, jr, mM, mN, mO, mP, ae, cg, mQ int32
	var eR, js, mR, mS, eS, jt, mT, mU, mV, mW, aI, ch, mX, eT, ju, mY int32
	var mZ, eU, jv, m0, m1, jw, jx, aJ, af, S, T, aK, aL, bn, ci, U int32
	var F, eV, aM, cj, m2, eW, jy, m3, m4, eX, jz, m5, m6, m7, m8, aN int32
	var ck, m9, eY, jA, jB, na, nb, eZ, jC, nc, nd, aO, cl, ne, e0, jD int32
	var jE, nf, ng, e1, jF, nh, ni, nj, nk, aP, cm, nl, e2, jG, nm, nn int32
	var e3, jH, no, np, aQ int32
	var nq, nr, jI, e4, jJ, jK, e5, jL, cn, jM, aR, co, jN, e6, e7, jO int64
	var jP, jQ, jR, ns, e8, jS, e9, nt int64
	var cp, z, nu, jT, cq, aS, jU, fa, jV, fb, aT, jW, jX, cr, cs, fc float64
	var fd, jY, jZ, bo, ct, fe, ff, fg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j4, kb, ky, kF, kH, kJ, kM, kO, kQ, kT, kV, kX, kZ, k1, k3, k5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k7, k9, la, lc, le, lh, lt, lx, lA, lC, lE, lG, lH, lJ, lL, lQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lS, lW, lY, l5, l7, mc, me, mg, mi, mk, mm, mo, mp, mr, mt, mC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mE, mG, mI, mJ, mL, mN, mP, mQ, mS, mU, mW, mX, mZ, m1, m2, m4
	_, _, _, _, _, _, _, _, _, _, _, _ = m6, m8, m9, nb, nd, ne, ng, ni, nk, nl, nn, np
	cu = 0
	j0 = m.G0
	b = j0 - 864
	m.G0 = b
	V = b + 576
	bp = V | 9
	fh = b + 574
	p = b + 40
	fi = l1
	fj = cu
	fk = cu
	fl = cu
ao:
	f = fi
	i = fj
	j = fk
	k = 0
	cv = fl
a:
	if j^2147483647 < k {
		goto b
	}
	e = k + j
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fm == 0 {
		goto ap
	}
	ag = f
	fn = fm
aq:
	fo = fn & 255
	if fo == 0 {
		goto ar
	}
	if fo != 37 {
		goto as
	}
	bq = ag
	cw = ag
at:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if j1 != 37 {
		G = bq
		cy = cw
		goto J
	}
	fp = cw + 1
	cx = bq + 2
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if j2 == 37 {
		bq = cx
		cw = fp
		goto at
	}
	G = cx
	cy = fp
J:
	br = cy - f
	fq = e ^ 2147483647
	if fq < br {
		goto b
	}
	if l0 == 0 {
		goto K
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j3&32 != 0 {
		goto K
	}
	j4 = Fn9500(m, f, br, l0)
	a = m.M
K:
	if br != 0 {
		f = G
		j = e
		k = br
		goto a
	}
	fr = G + 1
	fs = -1
	cz = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	ft = cz + -48
	if 9 < uint32(ft) {
		aU = i
		aV = fr
		ah = fs
		aW = cz
		goto L
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if j5 != 36 {
		aU = i
		aV = fr
		ah = fs
		aW = cz
		goto L
	}
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	aU = 1
	aV = G + 3
	ah = ft
	aW = j6
L:
	fu = 0
	fv = aW + -32
	if uint32(fv) <= 31 {
		goto au
	}
	A = aV
	aY = aW
	H = fu
p:
	if aY != 42 {
		goto av
	}
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	cC = j7 + -48
	if 9 < uint32(cC) {
		goto M
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if j8 != 36 {
		goto M
	}
	if l0 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l4+cC<<2))) = 10
	fC = 0
ax:
	cD = A + 3
	cE = 1
	bs = fC
ay:
	if -1 < bs {
		n = cD
		g = cE
		W = H
		c = bs
		goto j
	}
	n = cD
	g = cE
	W = H | 8192
	c = 0 - bs
j:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kg == 46 {
		goto az
	}
	X = n
	d = -1
	C = 0
e:
	bv = X
	bw = 0
aA:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if uint32(f8+-123) < 4294967238 {
		goto f
	}
	l = bv + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bw*58+f8)+uint32(_consts[36]))))
	if uint32((ak+-1)&255) < 8 {
		bv = l
		bw = ak
		goto aA
	}
	if ak == 27 {
		goto aB
	}
	if ak == 0 {
		goto f
	}
	if ah < 0 {
		goto aC
	}
	if l0 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ah<<2))) = ak
	fi = l
	fj = g
	fk = e
	fl = cv
	goto ao
g:
	m.G0 = b + 864
	return aQ
k:
	aQ = -1
	goto g
aE:
	*(*int32)(unsafe.Add(a, _consts[37])) = 61
	goto k
b:
	goto aE
h:
	bn = aJ - af
	if bn < T {
		goto aF
	}
	ci = bn
aG:
	if S^2147483647 < ci {
		goto b
	}
	U = S + ci
	if U < c {
		goto aH
	}
	F = U
aI:
	if uint32(fq) < uint32(F) {
		goto b
	}
	eV = aK & 73728
	if eV != 0 {
		goto q
	}
	if c <= U {
		goto q
	}
	aM = F - U
	cj = 256
	m2 = base.B2i32(uint32(aM) < uint32(cj))
	if uint32(aM) < uint32(cj) {
		goto aJ
	}
	eW = cj
aK:
	if eW == 0 {
		goto aL
	}
	base.MemoryFill(m, b+48, int32(32), eW)
aL:
	if uint32(aM) < uint32(cj) {
		jz = aM
		goto aM
	}
	jy = aM
aN:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m3&32 != 0 {
		goto aO
	}
	m4 = Fn9500(m, b+48, 256, l0)
	a = m.M
aO:
	eX = jy + -256
	if 255 < uint32(eX) {
		jy = eX
		goto aN
	}
	jz = eX
aM:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m5&32 != 0 {
		goto q
	}
	m6 = Fn9500(m, b+48, jz, l0)
	a = m.M
q:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m7&32 != 0 {
		goto aP
	}
	m8 = Fn9500(m, aL, S, l0)
	a = m.M
aP:
	if eV != 65536 {
		goto r
	}
	if c <= U {
		goto r
	}
	aN = F - U
	ck = 256
	m9 = base.B2i32(uint32(aN) < uint32(ck))
	if uint32(aN) < uint32(ck) {
		goto aQ
	}
	eY = ck
aR:
	if eY == 0 {
		goto aS
	}
	jA = 48
	base.MemoryFill(m, b+jA, jA, eY)
aS:
	if uint32(aN) < uint32(ck) {
		jC = aN
		goto aT
	}
	jB = aN
aU:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if na&32 != 0 {
		goto aV
	}
	nb = Fn9500(m, b+48, 256, l0)
	a = m.M
aV:
	eZ = jB + -256
	if 255 < uint32(eZ) {
		jB = eZ
		goto aU
	}
	jC = eZ
aT:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nc&32 != 0 {
		goto r
	}
	nd = Fn9500(m, b+48, jC, l0)
	a = m.M
r:
	if T <= bn {
		goto N
	}
	aO = ci - bn
	cl = 256
	ne = base.B2i32(uint32(aO) < uint32(cl))
	if uint32(aO) < uint32(cl) {
		goto aW
	}
	e0 = cl
aX:
	if e0 == 0 {
		goto aY
	}
	jD = 48
	base.MemoryFill(m, b+jD, jD, e0)
aY:
	if uint32(aO) < uint32(cl) {
		jF = aO
		goto aZ
	}
	jE = aO
a0:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nf&32 != 0 {
		goto a1
	}
	ng = Fn9500(m, b+48, 256, l0)
	a = m.M
a1:
	e1 = jE + -256
	if 255 < uint32(e1) {
		jE = e1
		goto a0
	}
	jF = e1
aZ:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nh&32 != 0 {
		goto N
	}
	ni = Fn9500(m, b+48, jF, l0)
	a = m.M
N:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nj&32 != 0 {
		goto a2
	}
	nk = Fn9500(m, af, bn, l0)
	a = m.M
a2:
	if eV != 8192 {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	if c <= U {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	aP = F - U
	cm = 256
	nl = base.B2i32(uint32(aP) < uint32(cm))
	if uint32(aP) < uint32(cm) {
		goto a3
	}
	e2 = cm
a4:
	if e2 == 0 {
		goto a5
	}
	base.MemoryFill(m, b+48, int32(32), e2)
a5:
	if uint32(aP) < uint32(cm) {
		jH = aP
		goto a6
	}
	jG = aP
a7:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nm&32 != 0 {
		goto a8
	}
	nn = Fn9500(m, b+48, 256, l0)
	a = m.M
a8:
	e3 = jG + -256
	if 255 < uint32(e3) {
		jG = e3
		goto a7
	}
	jH = e3
a6:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if no&32 != 0 {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	np = Fn9500(m, b+48, jH, l0)
	a = m.M
	f = l
	i = g
	j = e
	k = F
	goto a
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(jx)
	aJ = p
	af = b + 39
	S = 0
	T = 1
	aK = by
	aL = 16782220
	goto h
P:
	i8 = ap + q<<26>>31&9
	if 12 < uint32(d) {
		fe = aS
		goto Q
	}
	fd = float64(1)
	u = 52 - d<<2
	if u < 1024 {
		goto a9
	}
	jY = base.F64_mul(fd, float64(8.98846567431158e+307))
	if 2047 <= uint32(u) {
		goto ba
	}
	bo = jY
	bk = u + -1023
l:
	ct = base.F64_mul(bo, base.F64_reinterpret_i64(base.I64_extend_i32_u(bk+1023)<<52))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	if mu != 45 {
		goto bb
	}
	fe = base.F64_neg(base.F64_add(ct, base.F64_sub(base.F64_neg(aS), ct)))
Q:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	jd = eA >> 31
	eB = eA ^ jd - jd
	if uint32(eB) < 10 {
		eE = 12
		eF = eB
		goto bc
	}
	je = 12
	cc = eB
bd:
	eC = je + -1
	jf = 10
	eD = base.I32_div_u_s(cc, jf)
	mv = cc - eD*jf | 48
	*(*uint8)(unsafe.Add(a, uint32(eC+(b+564)))) = uint8(mv)
	if 99 < uint32(cc) {
		je = eC
		cc = eD
		goto bd
	}
	eE = eC
	eF = eD
bc:
	if eF == 0 {
		eG = eE
		goto be
	}
	jg = eE + -1
	mw = eF | 48
	*(*uint8)(unsafe.Add(a, uint32(b+564+jg))) = uint8(mw)
	eG = jg
be:
	jh = b + 564 + eG
	if eG != 12 {
		eH = jh
		goto bf
	}
	ji = jh + -1
	mx = 48
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(mx)
	eH = ji
bf:
	jj = D | 2
	eI = eH + -2
	my = q + 15
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(my)
	if eA < 0 {
		goto bg
	}
	jk = 43
bh:
	*(*uint8)(unsafe.Add(a, uint32(eH+-1))) = uint8(jk)
	bl = b + 576
	ff = fe
bi:
	jl = base.I32_trunc_sat_f64_s(ff)
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[38]))))
	mA = mz | q&32
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mA)
	fg = base.F64_mul(base.F64_sub(ff, base.F64_convert_i32_s(jl)), float64(16))
	jm = 1
	eJ = bl + jm
	if eJ-(b+576) != jm {
		cd = eJ
		goto R
	}
	if base.B2i32(h&8 == 0)&base.B2i32(d < 1)&base.F64_eq(fg, float64(0)) != 0 {
		cd = eJ
		goto R
	}
	mB = 46
	*(*uint8)(unsafe.Add(a, uint32(bl)+1)) = uint8(mB)
	cd = bl + 2
R:
	if base.F64_ne(fg, float64(0)) != 0 {
		bl = cd
		ff = fg
		goto bi
	}
	eK = V - eI
	if 2147483643-(D+eK) < d {
		goto b
	}
	bm = cd - (b + 576)
	if bm+-2 < d {
		goto bj
	}
	jn = bm
bk:
	if d != 0 {
		goto bl
	}
	eL = bm
bm:
	R = eK + jj + eL
	eM = h & 73728
	if eM != 0 {
		goto s
	}
	if c <= R {
		goto s
	}
	aG = c - R
	ce = 256
	mC = base.B2i32(uint32(aG) < uint32(ce))
	if uint32(aG) < uint32(ce) {
		goto bn
	}
	eN = ce
bo:
	if eN == 0 {
		goto bp
	}
	base.MemoryFill(m, b+608, int32(32), eN)
bp:
	if uint32(aG) < uint32(ce) {
		jp = aG
		goto bq
	}
	jo = aG
br:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mD&32 != 0 {
		goto bs
	}
	mE = Fn9500(m, b+608, 256, l0)
	a = m.M
bs:
	eO = jo + -256
	if 255 < uint32(eO) {
		jo = eO
		goto br
	}
	jp = eO
bq:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mF&32 != 0 {
		goto s
	}
	mG = Fn9500(m, b+608, jp, l0)
	a = m.M
s:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mH&32 != 0 {
		goto bt
	}
	mI = Fn9500(m, i8, jj, l0)
	a = m.M
bt:
	if eM != 65536 {
		goto t
	}
	if c <= R {
		goto t
	}
	aH = c - R
	cf = 256
	mJ = base.B2i32(uint32(aH) < uint32(cf))
	if uint32(aH) < uint32(cf) {
		goto bu
	}
	eP = cf
bv:
	if eP == 0 {
		goto bw
	}
	base.MemoryFill(m, b+608, int32(48), eP)
bw:
	if uint32(aH) < uint32(cf) {
		jr = aH
		goto bx
	}
	jq = aH
by:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mK&32 != 0 {
		goto bz
	}
	mL = Fn9500(m, b+608, 256, l0)
	a = m.M
bz:
	eQ = jq + -256
	if 255 < uint32(eQ) {
		jq = eQ
		goto by
	}
	jr = eQ
bx:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mM&32 != 0 {
		goto t
	}
	mN = Fn9500(m, b+608, jr, l0)
	a = m.M
t:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mO&32 != 0 {
		goto bA
	}
	mP = Fn9500(m, b+576, bm, l0)
	a = m.M
bA:
	ae = eL - bm
	if ae < 1 {
		goto S
	}
	cg = 256
	mQ = base.B2i32(uint32(ae) < uint32(cg))
	if uint32(ae) < uint32(cg) {
		goto bB
	}
	eR = cg
bC:
	if eR == 0 {
		goto bD
	}
	base.MemoryFill(m, b+608, int32(48), eR)
bD:
	if uint32(ae) < uint32(cg) {
		jt = ae
		goto bE
	}
	js = ae
bF:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mR&32 != 0 {
		goto bG
	}
	mS = Fn9500(m, b+608, 256, l0)
	a = m.M
bG:
	eS = js + -256
	if 255 < uint32(eS) {
		js = eS
		goto bF
	}
	jt = eS
bE:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mT&32 != 0 {
		goto S
	}
	mU = Fn9500(m, b+608, jt, l0)
	a = m.M
S:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mV&32 != 0 {
		goto bH
	}
	mW = Fn9500(m, eI, eK, l0)
	a = m.M
bH:
	if eM != 8192 {
		goto u
	}
	if c <= R {
		goto u
	}
	aI = c - R
	ch = 256
	mX = base.B2i32(uint32(aI) < uint32(ch))
	if uint32(aI) < uint32(ch) {
		goto bI
	}
	eT = ch
bJ:
	if eT == 0 {
		goto bK
	}
	base.MemoryFill(m, b+608, int32(32), eT)
bK:
	if uint32(aI) < uint32(ch) {
		jv = aI
		goto bL
	}
	ju = aI
bM:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mY&32 != 0 {
		goto bN
	}
	mZ = Fn9500(m, b+608, 256, l0)
	a = m.M
bN:
	eU = ju + -256
	if 255 < uint32(eU) {
		ju = eU
		goto bM
	}
	jv = eU
bL:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m0&32 != 0 {
		goto u
	}
	m1 = Fn9500(m, b+608, jv, l0)
	a = m.M
u:
	if R < c {
		goto bO
	}
	jw = R
bP:
	f = l
	i = g
	j = e
	k = jw
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[37])) = 28
	goto k
ap:
	if l0 != 0 {
		aQ = e
		goto g
	}
	if i != 0 {
		goto bQ
	}
	aQ = 0
	goto g
as:
	fL = ag + 1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	ag = fL
	fn = ke
	goto aq
ar:
	G = ag
	cy = ag
	goto J
au:
	fw = int32(1) << (uint(fv) % 32)
	if fw&75913 == 0 {
		A = aV
		aY = aW
		H = fu
		goto p
	}
	fx = fw
	aX = aV + 1
	fy = 0
bR:
	cA = fx | fy
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	fz = cB + -32
	if 32 <= uint32(fz) {
		A = aX
		aY = cB
		H = cA
		goto p
	}
	fA = 1
	fB = fA << (uint(fz) % 32)
	if fB&75913 != 0 {
		fx = fB
		aX = aX + fA
		fy = cA
		goto bR
	}
	A = aX
	aY = cB
	H = cA
	goto p
av:
	fG = 0
	fH = aY + -48
	if 9 < uint32(fH) {
		n = A
		g = aU
		W = H
		c = fG
		goto j
	}
	ai = A
	aj = fH
	bt = fG
T:
	if 214748364 < uint32(bt) {
		goto bS
	}
	bu = bt * 10
	kb = base.B2i32(uint32(bu^2147483647) < uint32(aj))
	if uint32(bu^2147483647) < uint32(aj) {
		goto bT
	}
	cF = bu + aj
bU:
	kc = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fI = ai + 1
	fJ = kc + -48
	if uint32(fJ) < 10 {
		ai = fI
		aj = fJ
		bt = cF
		goto T
	}
	if uint32(bu^2147483647) < uint32(aj) {
		goto b
	}
	n = fI
	g = aU
	W = H
	c = cF
	goto j
M:
	if aU != 0 {
		goto f
	}
	fD = A + 1
	if l0 != 0 {
		goto bV
	}
	fE = 0
	n = fD
	g = fE
	W = H
	c = fE
	goto j
aw:
	j9 = *(*int32)(unsafe.Add(a, uint32(l3+cC<<3)))
	fC = j9
	goto ax
bV:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF + 4
	ka = *(*int32)(unsafe.Add(a, uint32(fF)))
	cD = fD
	cE = 0
	bs = ka
	goto ay
bS:
	kd = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fK = kd + -48
	if uint32(fK) < 10 {
		ai = ai + 1
		aj = fK
		bt = -1
		goto T
	}
	goto b
bT:
	cF = -1
	goto bU
bQ:
	fM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if fM != 0 {
		goto bW
	}
	B = 1
c:
	cG = B << 2
bX:
	kf = *(*int32)(unsafe.Add(a, uint32(l4+cG)))
	if kf != 0 {
		goto f
	}
	fV = cG + 4
	if fV != 40 {
		cG = fV
		goto bX
	}
	aQ = 1
	goto g
bW:
	Fn9574(m, l3+8, fM, l2)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fN == 0 {
		B = 2
		goto c
	}
	Fn9574(m, l3+16, fN, l2)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if fO == 0 {
		B = 3
		goto c
	}
	Fn9574(m, l3+24, fO, l2)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if fP == 0 {
		B = 4
		goto c
	}
	Fn9574(m, l3+32, fP, l2)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if fQ == 0 {
		B = 5
		goto c
	}
	Fn9574(m, l3+40, fQ, l2)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if fR == 0 {
		B = 6
		goto c
	}
	Fn9574(m, l3+48, fR, l2)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if fS == 0 {
		B = 7
		goto c
	}
	Fn9574(m, l3+56, fS, l2)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if fT == 0 {
		B = 8
		goto c
	}
	Fn9574(m, l3+64, fT, l2)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if fU == 0 {
		B = 9
		goto c
	}
	Fn9574(m, l3+72, fU, l2)
	a = m.M
	aQ = 1
	goto g
az:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if fW != 42 {
		goto bY
	}
	kh = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	cH = kh + -48
	if 9 < uint32(cH) {
		goto U
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if ki != 36 {
		goto U
	}
	if l0 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l4+cH<<2))) = 10
	X = n + 4
	d = 0
	C = 1
	goto e
bY:
	f1 = n + 1
	f2 = fW + -48
	if uint32(f2) <= 9 {
		goto b0
	}
	X = f1
	d = 0
	C = 1
	goto e
U:
	if g != 0 {
		goto f
	}
	fY = n + 2
	if l0 != 0 {
		goto b1
	}
	X = fY
	d = 0
	C = 1
	goto e
bZ:
	fX = *(*int32)(unsafe.Add(a, uint32(l3+cH<<3)))
	X = n + 4
	d = fX
	C = base.B2i32(-1 < fX)
	goto e
b1:
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fZ + 4
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	X = fY
	d = f0
	C = base.B2i32(-1 < f0)
	goto e
b0:
	f3 = f1
	cI = 0
	cJ = f2
b2:
	if 214748364 < uint32(cI) {
		cK = -1
		goto b3
	}
	f4 = cI * 10
	if uint32(f4^2147483647) < uint32(cJ) {
		goto b4
	}
	f5 = f4 + cJ
b5:
	cK = f5
b3:
	f6 = 1
	cL = f3 + f6
	kj = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	f7 = kj + -48
	if uint32(f7) < 10 {
		f3 = cL
		cI = cK
		cJ = f7
		goto b2
	}
	X = cL
	d = cK
	C = f6
	goto e
b4:
	f5 = -1
	goto b5
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx&32 != 0 {
		goto k
	}
	by = W & -65537
	if W&8192 != 0 {
		goto b6
	}
	h = W
b7:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bv+0))))
	cM = base.I32_extend8_s(ga)
	if ga&15 == 3 {
		goto b8
	}
	gb = cM
b9:
	if bw != 0 {
		goto ca
	}
	q = cM
cb:
	switch q + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cc
	default:
	case 2:
		goto cd
	case 18:
		goto ce
	case 23, 55:
		bz = d
		aZ = h
		cN = q
		goto V
	case 34:
		goto cf
	case 35, 40:
		goto cg
	case 44:
		goto ch
	case 45:
		goto ci
	case 46:
		goto cj
	case 47:
		goto ck
	case 50:
		goto cl
	case 52:
		goto cm
	}
	aJ = p
	af = f
	S = 0
	T = d
	aK = h
	aL = 16782220
	goto h
aB:
	if -1 < ah {
		goto f
	}
	f9 = 0
	if l0 == f9 {
		f = l
		i = g
		j = e
		k = f9
		goto a
	}
	goto v
aC:
	if l0 != 0 {
		goto cn
	}
	aQ = 0
	goto g
aD:
	nq = *(*int64)(unsafe.Add(a, uint32(l3+ah<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nq
	goto v
cn:
	Fn9574(m, b+40, ak, l2)
	a = m.M
	goto v
b6:
	h = by
	goto b7
cc:
	k0 = base.B2i32(d < 0)
	if C&k0 != 0 {
		goto b
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	if -1 < base.I64_reinterpret_f64(cp) {
		goto co
	}
	z = base.F64_neg(cp)
	D = 1
	df = 0
	ap = 16782252
W:
	if base.F64_lt(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cp
	}
	aq = D + 3
	if h&8192 != 0 {
		a6 = bx
		goto w
	}
	if uint32(c) <= uint32(aq) {
		a6 = bx
		goto w
	}
	ar = c - aq
	bI = 256
	k1 = base.B2i32(uint32(ar) < uint32(bI))
	if uint32(ar) < uint32(bI) {
		goto cq
	}
	dg = bI
cr:
	if dg == 0 {
		goto cs
	}
	base.MemoryFill(m, b+608, int32(32), dg)
cs:
	if uint32(ar) < uint32(bI) {
		gU = ar
		di = bx
		goto ct
	}
	gT = ar
cu:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k2&32 != 0 {
		goto cv
	}
	k3 = Fn9500(m, b+608, 256, l0)
	a = m.M
cv:
	dh = gT + -256
	if 255 < uint32(dh) {
		gT = dh
		goto cu
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = dh
	di = k4
ct:
	if di&32 != 0 {
		a6 = di
		goto w
	}
	k5 = Fn9500(m, b+608, gU, l0)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = k6
w:
	if a6&32 != 0 {
		gV = a6
		goto cw
	}
	k7 = Fn9500(m, ap, D, l0)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = k8
cw:
	if gV&32 != 0 {
		goto cx
	}
	gW = q & 32
	if gW != 0 {
		goto cy
	}
	gX = 16964604
cz:
	if gW != 0 {
		goto cA
	}
	gY = 16968617
cB:
	if base.F64_ne(z, z) != 0 {
		goto cC
	}
	gZ = gY
cD:
	k9 = Fn9500(m, gZ, 3, l0)
	a = m.M
cx:
	if h&73728 != 8192 {
		goto x
	}
	if uint32(c) <= uint32(aq) {
		goto x
	}
	as = c - aq
	bJ = 256
	la = base.B2i32(uint32(as) < uint32(bJ))
	if uint32(as) < uint32(bJ) {
		goto cE
	}
	dj = bJ
cF:
	if dj == 0 {
		goto cG
	}
	base.MemoryFill(m, b+608, int32(32), dj)
cG:
	if uint32(as) < uint32(bJ) {
		g1 = as
		goto cH
	}
	g0 = as
cI:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lb&32 != 0 {
		goto cJ
	}
	lc = Fn9500(m, b+608, 256, l0)
	a = m.M
cJ:
	dk = g0 + -256
	if 255 < uint32(dk) {
		g0 = dk
		goto cI
	}
	g1 = dk
cH:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ld&32 != 0 {
		goto x
	}
	le = Fn9500(m, b+608, g1, l0)
	a = m.M
x:
	if uint32(aq) < uint32(c) {
		goto cK
	}
	g2 = aq
cL:
	f = l
	i = g
	j = e
	k = g2
	goto a
i:
	kU = m.G0
	a5 = kU - 256
	m.G0 = a5
	if c <= O {
		goto y
	}
	if (h^8192)&73728 != 0 {
		goto y
	}
	ao = c - O
	bH = 256
	kV = base.B2i32(uint32(ao) < uint32(bH))
	if uint32(ao) < uint32(bH) {
		goto cM
	}
	dc = bH
cN:
	if dc == 0 {
		goto cO
	}
	base.MemoryFill(m, a5, int32(32), dc)
cO:
	if uint32(ao) < uint32(bH) {
		gQ = ao
		goto cP
	}
	gP = ao
cQ:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kW&32 != 0 {
		goto cR
	}
	kX = Fn9500(m, a5, 256, l0)
	a = m.M
cR:
	dd = gP + -256
	if 255 < uint32(dd) {
		gP = dd
		goto cQ
	}
	gQ = dd
cP:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kY&32 != 0 {
		goto y
	}
	kZ = Fn9500(m, a5, gQ, l0)
	a = m.M
y:
	m.G0 = a5 + 256
	if O < c {
		goto cS
	}
	gR = O
cT:
	f = l
	i = g
	j = e
	k = gR
	goto a
X:
	a3 = 0
	c5 = c3
cU:
	gI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gI == 0 {
		r = a3
		goto Y
	}
	gJ = b + 4
	if gJ != 0 {
		goto cV
	}
	bF = 0
cW:
	if bF < 0 {
		goto k
	}
	if uint32(c4-a3) < uint32(bF) {
		r = a3
		goto Y
	}
	c6 = bF + a3
	if uint32(c6) < uint32(c4) {
		a3 = c6
		c5 = c5 + 4
		goto cU
	}
	r = c6
Y:
	if r < 0 {
		goto b
	}
	kL = m.G0
	a4 = kL - 256
	m.G0 = a4
	if c <= r {
		goto z
	}
	if h&73728 != 0 {
		goto z
	}
	an = c - r
	bG = 256
	kM = base.B2i32(uint32(an) < uint32(bG))
	if uint32(an) < uint32(bG) {
		goto cX
	}
	c7 = bG
cY:
	if c7 == 0 {
		goto cZ
	}
	base.MemoryFill(m, a4, int32(32), c7)
cZ:
	if uint32(an) < uint32(bG) {
		gL = an
		goto c0
	}
	gK = an
c1:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kN&32 != 0 {
		goto c2
	}
	kO = Fn9500(m, a4, 256, l0)
	a = m.M
c2:
	c8 = gK + -256
	if 255 < uint32(c8) {
		gK = c8
		goto c1
	}
	gL = c8
c0:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kP&32 != 0 {
		goto z
	}
	kQ = Fn9500(m, a4, gL, l0)
	a = m.M
z:
	m.G0 = a4 + 256
	if r != 0 {
		goto c3
	}
	O = 0
	goto i
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(jP)
	gH = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gH
	c3 = gH
	c4 = -1
	goto X
ce:
	if d == 0 {
		goto c5
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = kD
	c4 = d
	goto X
cd:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(jP == 0) == 0 {
		goto c4
	}
	jx = 0
	goto O
Z:
	gB = 2147483647
	if uint32(d) < uint32(gB) {
		goto c6
	}
	cY = gB
c7:
	gC = Fn9529(m, al, 0, cY)
	a = m.M
	if gC != 0 {
		goto c8
	}
	bD = cY
c9:
	cZ = al + bD
	gD = 0
	gE = 16782220
	if -1 < d {
		aJ = cZ
		af = al
		S = gD
		T = bD
		aK = by
		aL = gE
		goto h
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if kC == 0 {
		aJ = cZ
		af = al
		S = gD
		T = bD
		aK = by
		aL = gE
		goto h
	}
	goto b
cl:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gz != 0 {
		goto da
	}
	gA = 17010679
db:
	al = gA
	goto Z
ch:
	ky = 0
	gu = *(*int32)(unsafe.Add(a, _consts[37]))
	gv = *(*int32)(unsafe.Add(a, _consts[39]))
	if gv != 0 {
		gx = gv
		goto dc
	}
	gw = 19950300
	*(*int32)(unsafe.Add(a, _consts[39])) = gw
	gx = gw
dc:
	if 76 < uint32(gu) {
		goto dd
	}
	gy = gu
de:
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1)+uint32(_consts[40]))))
	kA = *(*int32)(unsafe.Add(a, uint32(gx)+20))
	kB = Fn9396(m, kz+19551316, kA)
	a = m.M
	al = kB
	goto Z
cf:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	jx = kx
	goto O
d:
	if C&base.B2i32(v < 0) != 0 {
		goto b
	}
	if C != 0 {
		goto df
	}
	cX = L
dg:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jO != 0 {
		goto aa
	}
	if v != 0 {
		goto aa
	}
	aJ = p
	af = p
	S = K
	T = 0
	aK = cX
	aL = N
	goto h
m:
	if 4294967296 <= uint64(aR) {
		goto dh
	}
	cS = p
	e7 = aR
di:
	gn = base.I32_wrap_i64(e7)
	if uint64(e7) < 10 {
		cV = cS
		cW = gn
		goto dj
	}
	gp = cS
	bC = gn
dk:
	cT = gp + -1
	gq = 10
	cU = base.I32_div_u_s(bC, gq)
	kv = bC - cU*gq | 48
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(kv)
	if 99 < uint32(bC) {
		gp = cT
		bC = cU
		goto dk
	}
	cV = cT
	cW = cU
dj:
	if cW == 0 {
		J = cV
		K = a0
		v = d
		L = h
		N = a1
		goto d
	}
	gr = cV + -1
	kw = cW | 48
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(kw)
	J = gr
	K = a0
	v = d
	L = h
	N = a1
	goto d
cg:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if -1 < cn {
		goto dl
	}
	jM = 0 - cn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jM
	a0 = 1
	a1 = 16782220
	aR = jM
	goto m
cj:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jK == 0 {
		bB = p
		goto dm
	}
	gg = p
	e5 = jK
dn:
	cP = gg + -1
	kt = base.I32_wrap_i64(e5)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(kt)
	jL = int64(uint64(e5) >> 3)
	if jL != 0 {
		gg = cP
		e5 = jL
		goto dn
	}
	bB = cP
dm:
	cQ = 0
	gh = 16782220
	if h&8 == cQ {
		J = bB
		K = cQ
		v = d
		L = h
		N = gh
		goto d
	}
	gi = b + 41 - bB
	if gi < d {
		goto do
	}
	gj = gi
dp:
	J = bB
	K = cQ
	v = gj
	L = h
	N = gh
	goto d
V:
	cO = 0
	ge = 16782220
	jI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(jI == 0) == cO {
		goto dq
	}
	J = p
	K = cO
	v = bz
	L = aZ
	N = ge
	goto d
ck:
	gc = 8
	if uint32(gc) < uint32(d) {
		goto dr
	}
	gd = gc
ds:
	bz = gd
	aZ = h | 8
	cN = 120
	goto V
ci:
	I = 0
	switch bw {
	case 0:
		goto dt
	case 1:
		goto du
	case 2:
		goto dv
	case 3:
		goto dw
	case 4:
		goto dx
	default:
		f = l
		i = g
		j = e
		k = I
		goto a
	case 6:
		goto dy
	case 7:
		goto dz
	}
cm:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a0 = 0
	a1 = 16782220
	aR = nr
	goto m
b8:
	gb = cM & -45
	goto b9
ca:
	q = gb
	goto cb
dz:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(kq))) = base.I64_extend_i32_s(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dy:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kp))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dx:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint8)(unsafe.Add(a, uint32(ko))) = uint8(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dw:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint16)(unsafe.Add(a, uint32(kn))) = uint16(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dv:
	km = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(km))) = base.I64_extend_i32_s(e)
	f = l
	i = g
	j = e
	k = I
	goto a
du:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kl))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dt:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kk))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dr:
	gd = d
	goto ds
dq:
	gf = p
	e4 = jI
dA:
	bA = gf + -1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(e4)&15)+uint32(_consts[38]))))
	ks = kr | cN&32
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(ks)
	jJ = int64(uint64(e4) >> 4)
	if jJ != 0 {
		gf = bA
		e4 = jJ
		goto dA
	}
	if aZ&8 == 0 {
		J = bA
		K = cO
		v = bz
		L = aZ
		N = ge
		goto d
	}
	J = bA
	K = 2
	v = bz
	L = aZ
	N = int32(uint32(cN)>>4) + 16782220
	goto d
do:
	gj = d
	goto dp
dl:
	if h&2048 != 0 {
		a0 = 1
		a1 = 16782221
		aR = cn
		goto m
	}
	gk = h & 1
	if gk != 0 {
		goto dB
	}
	gl = 16782220
dC:
	a0 = gk
	a1 = gl
	aR = cn
	goto m
dB:
	gl = 16782222
	goto dC
dh:
	gm = p
	co = aR
dD:
	cR = gm + -1
	jN = 10
	e6 = base.I64_div_u_s(co, jN)
	ku = base.I32_wrap_i64(co-e6*jN) | 48
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(ku)
	if 42949672959 < uint64(co) {
		gm = cR
		co = e6
		goto dD
	}
	cS = cR
	e7 = e6
	goto di
df:
	cX = L & -65537
	goto dg
aa:
	gs = p - J + base.B2i32(jO == 0)
	if gs < v {
		goto dE
	}
	gt = gs
dF:
	aJ = p
	af = J
	S = K
	T = gt
	aK = cX
	aL = N
	goto h
dE:
	gt = v
	goto dF
dd:
	gy = 0
	goto de
da:
	gA = gz
	goto db
c6:
	cY = d
	goto c7
c8:
	bD = gC - al
	goto c9
c5:
	c0 = 0
	kE = m.G0
	a2 = kE - 256
	m.G0 = a2
	if c <= c0 {
		goto A
	}
	if h&73728 != 0 {
		goto A
	}
	am = c - c0
	bE = 256
	kF = base.B2i32(uint32(am) < uint32(bE))
	if uint32(am) < uint32(bE) {
		goto dG
	}
	c1 = bE
dH:
	if c1 == 0 {
		goto dI
	}
	base.MemoryFill(m, a2, int32(32), c1)
dI:
	if uint32(am) < uint32(bE) {
		gG = am
		goto dJ
	}
	gF = am
dK:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kG&32 != 0 {
		goto dL
	}
	kH = Fn9500(m, a2, 256, l0)
	a = m.M
dL:
	c2 = gF + -256
	if 255 < uint32(c2) {
		gF = c2
		goto dK
	}
	gG = c2
dJ:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kI&32 != 0 {
		goto A
	}
	kJ = Fn9500(m, a2, gG, l0)
	a = m.M
A:
	m.G0 = a2 + 256
	O = c0
	goto i
dG:
	c1 = am
	goto dH
cV:
	kK = Fn9459(m, gJ, gI, 0)
	a = m.M
	bF = kK
	goto cW
cX:
	c7 = an
	goto cY
c3:
	gM = 0
	c9 = c3
dM:
	gN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gN == 0 {
		O = r
		goto i
	}
	gO = b + 4
	if gO != 0 {
		goto dN
	}
	da = 0
dO:
	db = da + gM
	if uint32(r) < uint32(db) {
		O = r
		goto i
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kS&32 != 0 {
		goto dP
	}
	kT = Fn9500(m, b+4, da, l0)
	a = m.M
dP:
	if uint32(db) < uint32(r) {
		gM = db
		c9 = c9 + 4
		goto dM
	}
	O = r
	goto i
dN:
	kR = Fn9459(m, gO, gN, 0)
	a = m.M
	da = kR
	goto dO
cM:
	dc = ao
	goto cN
cS:
	gR = c
	goto cT
co:
	if h&2048 != 0 {
		z = cp
		D = 1
		df = 0
		ap = 16782255
		goto W
	}
	de = h & 1
	if de != 0 {
		goto dQ
	}
	gS = 16782253
dR:
	z = cp
	D = de
	df = base.B2i32(de == 0)
	ap = gS
	goto W
dQ:
	gS = 16782258
	goto dR
cp:
	a7 = b + 604
	jQ = base.I64_reinterpret_f64(z)
	g3 = 2047
	dl = base.I32_wrap_i64(int64(uint64(jQ)>>52)) & g3
	if dl == g3 {
		jT = z
		goto ab
	}
	if dl != 0 {
		goto dS
	}
	if base.F64_ne(z, float64(0)) != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	cq = z
ac:
	aS = base.F64_add(cq, cq)
	if base.F64_eq(aS, float64(0)) != 0 {
		goto dU
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g4 + -1
	g5 = q | 32
	if g5 != 97 {
		goto dV
	}
	goto P
cq:
	dg = ar
	goto cr
cy:
	gX = 16865812
	goto cz
cA:
	gY = 16882045
	goto cB
cC:
	gZ = gX
	goto cD
cE:
	dj = as
	goto cF
cK:
	g2 = c
	goto cL
ad:
	bK = 0
	lh = base.B2i32(Y < bK)
	if Y < bK {
		goto dW
	}
	ha = 488
dX:
	s = b + 48 + ha
	dm = s
	fa = jU
dY:
	hb = base.I32_trunc_sat_f64_u(fa)
	*(*int32)(unsafe.Add(a, uint32(dm))) = hb
	dn = dm + 4
	jV = base.F64_mul(base.F64_sub(fa, base.F64_convert_i32_u(hb)), float64(1e+09))
	if base.F64_ne(jV, float64(0)) != 0 {
		dm = dn
		fa = jV
		goto dY
	}
	if 1 <= Y {
		goto dZ
	}
	dr = dn
	ds = s
	dt = Y
d0:
	if -1 < dt {
		P = dr
		w = ds
		hr = cv
		goto d1
	}
	lk = base.I32_div_u_s(Z+25, int32(9))
	hh = lk + 1
	ll = base.B2i32(at == 102)
	aa = dr
	av = ds
	hi = dt
d2:
	hj = 0 - hi
	hk = 9
	if uint32(hj) < uint32(hk) {
		goto d3
	}
	ba = hk
d4:
	if uint32(av) < uint32(aa) {
		goto d5
	}
	lm = *(*int32)(unsafe.Add(a, uint32(av)))
	if lm != 0 {
		goto d6
	}
	hl = 4
d7:
	bO = aa
	dw = hl
ae:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dx = lo + ba
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = dx
	dy = av + dw
	if at == 102 {
		goto d8
	}
	dz = dy
d9:
	hq = 2
	if hh < (bO-dz)>>(uint(hq)%32) {
		goto ea
	}
	dA = bO
eb:
	if dx < 0 {
		aa = dA
		av = dy
		hi = dx
		goto d2
	}
	P = dA
	w = dy
	hr = ll
d1:
	if uint32(P) <= uint32(w) {
		aw = 0
		goto af
	}
	hs = (s - w) >> 2 * 9
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ht) < 10 {
		aw = hs
		goto af
	}
	hu = 10
	hv = hs
ec:
	hw = hv + 1
	hx = hu * 10
	if uint32(hx) <= uint32(ht) {
		hu = hx
		hv = hw
		goto ec
	}
	aw = hw
af:
	if at == 102 {
		goto ed
	}
	hy = aw
ee:
	lp = base.B2i32(at == 103)
	hz = Z - hy - base.B2i32(Z != 0)&lp
	if (P-s)>>2*9+-9 <= hz {
		dI = P
		x = w
		t = aw
		h3 = hr
		goto ef
	}
	if Y < bK {
		goto eg
	}
	dB = -3604
eh:
	hA = hz + 9216
	hB = 9
	hC = base.I32_div_s(hA, hB)
	hD = hC << 2
	E = b + 48 + dB + hD
	dC = hA - hC*hB
	if 7 < dC {
		ab = 10
		goto ag
	}
	hE = 8 - dC
	hF = 7
	hG = hE & hF
	if uint32(dC+-1) < uint32(hF) {
		hK = 10
		goto ei
	}
	hH = 10
	hI = hE & -8
ej:
	dD = hH * 100000000
	hJ = hI + -8
	if hJ != 0 {
		hH = dD
		hI = hJ
		goto ej
	}
	if hG == 0 {
		ab = dD
		goto ag
	}
	hK = dD
ei:
	hL = hK
	hM = hG
ek:
	hN = hL * 10
	hO = hM + -1
	if hO != 0 {
		hL = hN
		hM = hO
		goto ek
	}
	ab = hN
ag:
	hP = E + 4
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	dF = base.I32_div_u_s(dE, ab)
	bP = dE - dF*ab
	if bP != 0 {
		goto el
	}
	if hP == P {
		bR = w
		bS = aw
		bT = E
		goto B
	}
el:
	if dF&1 != 0 {
		goto em
	}
	fb = float64(9.007199254740992e+15)
	if ab != 1000000000 {
		aT = fb
		goto C
	}
	if uint32(E) <= uint32(w) {
		aT = fb
		goto C
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if lq&1 == 0 {
		aT = fb
		goto C
	}
em:
	aT = float64(9.007199254740994e+15)
C:
	if hP == P {
		goto en
	}
	jW = float64(1.5)
eo:
	hQ = int32(uint32(ab) >> 1)
	if bP == hQ {
		goto ep
	}
	jX = float64(1.5)
eq:
	if uint32(bP) < uint32(hQ) {
		goto er
	}
	cr = jX
es:
	if df != 0 {
		cs = aT
		fc = cr
		goto ah
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if lr != 45 {
		cs = aT
		fc = cr
		goto ah
	}
	cs = base.F64_neg(aT)
	fc = base.F64_neg(cr)
ah:
	hR = dE - bP
	*(*int32)(unsafe.Add(a, uint32(E))) = hR
	if base.F64_eq(base.F64_add(cs, fc), cs) != 0 {
		bR = w
		bS = aw
		bT = E
		goto B
	}
	hS = hR + ab
	*(*int32)(unsafe.Add(a, uint32(E))) = hS
	if uint32(hS) < 1000000000 {
		bb = w
		dH = E
		goto et
	}
	ac = b + 44 + (dB + hD)
	bQ = w
eu:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 0
	if uint32(bQ) <= uint32(ac) {
		dG = bQ
		goto ev
	}
	hT = bQ + -4
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	dG = hT
ev:
	ls = *(*int32)(unsafe.Add(a, uint32(ac)))
	hU = ls + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hU
	if 999999999 < uint32(hU) {
		ac = ac + -4
		bQ = dG
		goto eu
	}
	bb = dG
	dH = ac + 0
et:
	hV = (s - bb) >> 2 * 9
	hW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(hW) < 10 {
		bR = bb
		bS = hV
		bT = dH
		goto B
	}
	hX = 10
	hY = hV
ew:
	hZ = hY + 1
	h0 = hX * 10
	if uint32(h0) <= uint32(hW) {
		hX = h0
		hY = hZ
		goto ew
	}
	bR = bb
	bS = hZ
	bT = dH
B:
	h1 = bT + 4
	if uint32(h1) < uint32(P) {
		goto ex
	}
	h2 = P
ey:
	dI = h2
	x = bR
	t = bS
	h3 = dF
ef:
	y = dI
	dJ = dI - s
ez:
	lt = base.B2i32(uint32(y) <= uint32(x))
	if uint32(y) <= uint32(x) {
		goto eA
	}
	h4 = -4
	h5 = y + h4
	lu = *(*int32)(unsafe.Add(a, uint32(h5)))
	if lu == 0 {
		y = h5
		dJ = dJ + h4
		goto ez
	}
eA:
	if at == 103 {
		goto eB
	}
	o = Z
	be = h & 8
	ad = q
D:
	dQ = o | be
	if dQ != 0 {
		goto eC
	}
	im = 2147483646
eD:
	if im < o {
		goto b
	}
	dR = o + base.B2i32(dQ != 0) + 1
	lx = base.B2i32(ad&-33 != 70)
	if ad&-33 != 70 {
		goto eE
	}
	if dR^2147483647 < t {
		goto b
	}
	in = 0
	if in < t {
		goto eF
	}
	io = in
eG:
	iw = io
	bX = h3
eH:
	ix = iw + dR
	if D^2147483647 < ix {
		goto b
	}
	Q = ix + D
	dZ = h & 73728
	if dZ != 0 {
		goto E
	}
	if c <= Q {
		goto E
	}
	ax = c - Q
	bY = 256
	lA = base.B2i32(uint32(ax) < uint32(bY))
	if uint32(ax) < uint32(bY) {
		goto eI
	}
	d0 = bY
eJ:
	if d0 == 0 {
		goto eK
	}
	base.MemoryFill(m, b+608, int32(32), d0)
eK:
	if uint32(ax) < uint32(bY) {
		iz = ax
		goto eL
	}
	iy = ax
eM:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lB&32 != 0 {
		goto eN
	}
	lC = Fn9500(m, b+608, 256, l0)
	a = m.M
eN:
	d1 = iy + -256
	if 255 < uint32(d1) {
		iy = d1
		goto eM
	}
	iz = d1
eL:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lD&32 != 0 {
		goto E
	}
	lE = Fn9500(m, b+608, iz, l0)
	a = m.M
E:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lF&32 != 0 {
		goto eO
	}
	lG = Fn9500(m, ap, D, l0)
	a = m.M
eO:
	if dZ != 65536 {
		goto F
	}
	if c <= Q {
		goto F
	}
	ay = c - Q
	bZ = 256
	lH = base.B2i32(uint32(ay) < uint32(bZ))
	if uint32(ay) < uint32(bZ) {
		goto eP
	}
	d2 = bZ
eQ:
	if d2 == 0 {
		goto eR
	}
	base.MemoryFill(m, b+608, int32(48), d2)
eR:
	if uint32(ay) < uint32(bZ) {
		iB = ay
		goto eS
	}
	iA = ay
eT:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lI&32 != 0 {
		goto eU
	}
	lJ = Fn9500(m, b+608, 256, l0)
	a = m.M
eU:
	d3 = iA + -256
	if 255 < uint32(d3) {
		iA = d3
		goto eT
	}
	iB = d3
eS:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lK&32 != 0 {
		goto F
	}
	lL = Fn9500(m, b+608, iB, l0)
	a = m.M
F:
	if ad&-33 != 70 {
		goto eV
	}
	if uint32(s) < uint32(x) {
		goto eW
	}
	d4 = x
eX:
	b0 = d4
eY:
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(d5) < 10 {
		d8 = 9
		d9 = d5
		goto eZ
	}
	iC = 9
	b1 = d5
e0:
	d6 = iC + -1
	iD = 10
	d7 = base.I32_div_u_s(b1, iD)
	lM = b1 - d7*iD | 48
	*(*uint8)(unsafe.Add(a, uint32(d6+(b+576)))) = uint8(lM)
	if 99 < uint32(b1) {
		iC = d6
		b1 = d7
		goto e0
	}
	d8 = d6
	d9 = d7
eZ:
	if d9 == 0 {
		az = d8
		goto e1
	}
	iE = d8 + -1
	lN = d9 | 48
	*(*uint8)(unsafe.Add(a, uint32(b+576+iE))) = uint8(lN)
	az = iE
e1:
	ea = b + 576 + az
	if b0 == d4 {
		goto e2
	}
	if az < 1 {
		aA = ea
		goto n
	}
	eb = b + 576
	iF = b + 575 + az
	if uint32(eb) < uint32(iF) {
		goto e3
	}
	bf = iF
e4:
	iG = az + eb - bf
	if iG == 0 {
		aA = bf
		goto n
	}
	base.MemoryFill(m, bf, int32(48), iG)
	aA = bf
n:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lP&32 != 0 {
		goto e5
	}
	lQ = Fn9500(m, aA, bp-aA, l0)
	a = m.M
e5:
	b2 = b0 + 4
	if uint32(b2) <= uint32(s) {
		b0 = b2
		goto eY
	}
	if dQ == 0 {
		goto ai
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lR&32 != 0 {
		goto ai
	}
	lS = Fn9500(m, 17002941, 1, l0)
	a = m.M
ai:
	if 1 <= o {
		goto e6
	}
	b5 = o
G:
	ej = 9
	iQ = b5 + ej
	lX = m.G0
	bh = lX - 256
	m.G0 = bh
	if iQ <= ej {
		goto aj
	}
	aB = iQ - ej
	b6 = 256
	lY = base.B2i32(uint32(aB) < uint32(b6))
	if uint32(aB) < uint32(b6) {
		goto e7
	}
	ek = b6
e8:
	if ek == 0 {
		goto e9
	}
	base.MemoryFill(m, bh, int32(48), ek)
e9:
	if uint32(aB) < uint32(b6) {
		iS = aB
		goto fa
	}
	iR = aB
fb:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lZ&32 != 0 {
		goto fc
	}
	l5 = Fn9500(m, bh, 256, l0)
	a = m.M
fc:
	el = iR + -256
	if 255 < uint32(el) {
		iR = el
		goto fb
	}
	iS = el
fa:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l6&32 != 0 {
		goto aj
	}
	l7 = Fn9500(m, bh, iS, l0)
	a = m.M
aj:
	m.G0 = bh + 256
ak:
	if dZ != 8192 {
		goto H
	}
	if c <= Q {
		goto H
	}
	aF = c - Q
	cb = 256
	mp = base.B2i32(uint32(aF) < uint32(cb))
	if uint32(aF) < uint32(cb) {
		goto fd
	}
	ey = cb
fe:
	if ey == 0 {
		goto ff
	}
	base.MemoryFill(m, b+608, int32(32), ey)
ff:
	if uint32(aF) < uint32(cb) {
		i6 = aF
		goto fg
	}
	i5 = aF
fh:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mq&32 != 0 {
		goto fi
	}
	mr = Fn9500(m, b+608, 256, l0)
	a = m.M
fi:
	ez = i5 + -256
	if 255 < uint32(ez) {
		i5 = ez
		goto fh
	}
	i6 = ez
fg:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ms&32 != 0 {
		goto H
	}
	mt = Fn9500(m, b+608, i6, l0)
	a = m.M
H:
	if Q < c {
		goto fj
	}
	i7 = Q
fk:
	f = l
	i = g
	j = e
	k = i7
	cv = bX
	goto a
dV:
	g8 = g4 + -29
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g8
	if d < 0 {
		goto fl
	}
	g9 = d
fm:
	Y = g8
	Z = g9
	jU = base.F64_mul(aS, float64(2.68435456e+08))
	at = g5
	goto ad
dU:
	g6 = q | 32
	if g6 == 97 {
		goto P
	}
	if d < 0 {
		goto fn
	}
	g7 = d
fo:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+604))
	Y = lg
	Z = g7
	jU = aS
	at = g6
	goto ad
ab:
	cq = jT
	goto ac
dS:
	*(*int32)(unsafe.Add(a, uint32(a7))) = dl + -1022
	jT = base.F64_reinterpret_i64(jQ&-9218868437227405313 | 4602678819172646912)
	goto ab
dT:
	nu = Fn9435(m, base.F64_mul(z, float64(1.8446744073709552e+19)), a7)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = lf + -64
	cq = nu
	goto ac
fn:
	g7 = 6
	goto fo
fl:
	g9 = 6
	goto fm
dW:
	ha = bK
	goto dX
dZ:
	do = dn
	au = s
	dp = Y
fp:
	hc = 29
	if uint32(dp) < uint32(hc) {
		goto fq
	}
	dq = hc
fr:
	hd = do + -4
	if uint32(hd) < uint32(au) {
		a8 = au
		goto al
	}
	bL = hd
	jR = 0
fs:
	ns = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	e8 = ns<<(uint(base.I64_extend_i32_u(dq))%64) + jR
	jS = 1000000000
	e9 = base.I64_div_u_s(e8, jS)
	nt = e8 - e9*jS
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(nt)
	he = bL + -4
	if uint32(au) <= uint32(he) {
		bL = he
		jR = e9
		goto fs
	}
	if uint64(e8) < 1000000000 {
		a8 = au
		goto al
	}
	hf = au + -4
	*(*uint32)(unsafe.Add(a, uint32(hf))) = uint32(e9)
	a8 = hf
al:
	a9 = do
ft:
	if uint32(a9) <= uint32(a8) {
		goto fu
	}
	hg = a9 + -4
	li = *(*int32)(unsafe.Add(a, uint32(hg)))
	if li == 0 {
		a9 = hg
		goto ft
	}
fu:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bM = lj - dq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bM
	if 0 < bM {
		do = a9
		au = a8
		dp = bM
		goto fp
	}
	dr = a9
	ds = a8
	dt = bM
	goto d0
fq:
	dq = dp
	goto fr
d3:
	ba = hj
	goto d4
d5:
	hm = -1
	bN = av
	hn = 0
fv:
	ho = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = int32(uint32(ho)>>(uint(ba)%32)) + hn
	du = ho & int32(int64(hm<<(uint(ba)%32))^int64(hm)) * int32(base.Ui32(int32(1000000000))>>(uint(ba)%32))
	hp = bN + 4
	if uint32(hp) < uint32(aa) {
		bN = hp
		hn = du
		goto fv
	}
	ln = *(*int32)(unsafe.Add(a, uint32(av)))
	if ln != 0 {
		goto fw
	}
	dv = 4
fx:
	if du == 0 {
		bO = aa
		dw = dv
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	bO = aa + 4
	dw = dv
	goto ae
d6:
	hl = 0
	goto d7
fw:
	dv = 0
	goto fx
d8:
	dz = s
	goto d9
ea:
	dA = dz + hh<<(uint(hq)%32)
	goto eb
ed:
	hy = 0
	goto ee
eg:
	dB = -4092
	goto eh
en:
	jW = float64(1)
	goto eo
ep:
	jX = jW
	goto eq
er:
	cr = float64(0.5)
	goto es
ex:
	h2 = h1
	goto ey
eB:
	h6 = -1
	if Z != 0 {
		goto fy
	}
	dK = 1
fz:
	h7 = base.B2i32(t < dK) & base.B2i32(-5 < t)
	if h7 != 0 {
		goto fA
	}
	h8 = h6
fB:
	bc = h8 + dK
	if h7 != 0 {
		goto fC
	}
	h9 = -2
fD:
	bU = h9 + q
	ia = h & 8
	if ia != 0 {
		o = bc
		be = ia
		ad = bU
		goto D
	}
	ib = -9
	if uint32(y) <= uint32(x) {
		bd = ib
		goto I
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	if dL == 0 {
		bd = ib
		goto I
	}
	lv = base.I32_rem_u_s(dL, int32(10))
	if lv != 0 {
		bd = 0
		goto I
	}
	ic = 0
	id = 10
fE:
	ie = ic + -1
	ig = id * 10
	lw = base.I32_rem_u_s(dL, ig)
	if lw == 0 {
		ic = ie
		id = ig
		goto fE
	}
	bd = ie
I:
	ih = dJ >> 2 * 9
	if bU&-33 != 70 {
		goto fF
	}
	dM = 0
	ii = ih + bd + -9
	if dM < ii {
		goto fG
	}
	dN = dM
fH:
	if bc < dN {
		goto fI
	}
	ij = dN
fJ:
	o = ij
	be = dM
	ad = bU
	goto D
fy:
	dK = Z
	goto fz
fA:
	h8 = t ^ h6
	goto fB
fC:
	h9 = -1
	goto fD
fF:
	dO = 0
	ik = t + ih + bd + -9
	if dO < ik {
		goto fK
	}
	dP = dO
fL:
	if bc < dP {
		goto fM
	}
	il = dP
fN:
	o = il
	be = dO
	ad = bU
	goto D
fG:
	dN = ii
	goto fH
fI:
	ij = bc
	goto fJ
fK:
	dP = ik
	goto fL
fM:
	il = bc
	goto fN
eC:
	im = 2147483645
	goto eD
eE:
	ip = t >> 31
	dS = t ^ ip - ip
	if 10 <= uint32(dS) {
		goto fO
	}
	dV = V
	dW = dS
fP:
	if dW == 0 {
		bW = dV
		goto fQ
	}
	is = dV + -1
	lz = dW | 48
	*(*uint8)(unsafe.Add(a, uint32(is))) = uint8(lz)
	bW = is
fQ:
	if 1 < V-bW {
		dX = bW
		goto fR
	}
	it = bW + (-10 - (b + 564))
	if it == 0 {
		goto fS
	}
	base.MemoryFill(m, fh, int32(48), it)
fS:
	dX = fh
fR:
	dY = dX + -2
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(ad)
	if t < 0 {
		goto fT
	}
	iu = 43
fU:
	*(*uint8)(unsafe.Add(a, uint32(dX+-1))) = uint8(iu)
	iv = V - dY
	if dR^2147483647 < iv {
		goto b
	}
	iw = iv
	bX = dY
	goto eH
eF:
	io = t
	goto eG
fO:
	iq = V
	bV = dS
fV:
	dT = iq + -1
	ir = 10
	dU = base.I32_div_u_s(bV, ir)
	ly = bV - dU*ir | 48
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(ly)
	if 99 < uint32(bV) {
		iq = dT
		bV = dU
		goto fV
	}
	dV = dT
	dW = dU
	goto fP
fT:
	iu = 45
	goto fU
eI:
	d0 = ax
	goto eJ
eP:
	d2 = ay
	goto eQ
eV:
	if o < 0 {
		eu = o
		goto am
	}
	if uint32(x) < uint32(y) {
		goto fW
	}
	iT = x + 4
fX:
	bi = o
	b7 = x
fY:
	em = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(em) < 10 {
		ep = 9
		eq = em
		goto fZ
	}
	iU = 9
	b8 = em
f0:
	en = iU + -1
	iV = 10
	eo = base.I32_div_u_s(b8, iV)
	l8 = b8 - eo*iV | 48
	*(*uint8)(unsafe.Add(a, uint32(en+(b+576)))) = uint8(l8)
	if 99 < uint32(b8) {
		iU = en
		b8 = eo
		goto f0
	}
	ep = en
	eq = eo
fZ:
	if eq == 0 {
		er = ep
		goto f1
	}
	iW = ep + -1
	l9 = eq | 48
	*(*uint8)(unsafe.Add(a, uint32(b+576+iW))) = uint8(l9)
	er = iW
f1:
	iX = b + 576 + er
	if er != 9 {
		aC = iX
		goto f2
	}
	iY = iX + -1
	ma = 48
	*(*uint8)(unsafe.Add(a, uint32(iY))) = uint8(ma)
	aC = iY
f2:
	if b7 == x {
		goto f3
	}
	if uint32(aC) <= uint32(b+576) {
		aD = aC
		goto o
	}
	iZ = aC - (b + 576)
	if iZ == 0 {
		goto f4
	}
	base.MemoryFill(m, b+576, int32(48), iZ)
f4:
	aD = b + 576
o:
	et = bp - aD
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mf&32 != 0 {
		goto f5
	}
	if et < bi {
		goto f6
	}
	i0 = bi
f7:
	mg = Fn9500(m, aD, i0, l0)
	a = m.M
f5:
	b9 = bi - et
	i1 = b7 + 4
	if uint32(iT) <= uint32(i1) {
		eu = b9
		goto am
	}
	if -1 < b9 {
		bi = b9
		b7 = i1
		goto fY
	}
	eu = b9
am:
	ev = 18
	i2 = eu + ev
	mh = m.G0
	bj = mh - 256
	m.G0 = bj
	if i2 <= ev {
		goto an
	}
	aE = i2 - ev
	ca = 256
	mi = base.B2i32(uint32(aE) < uint32(ca))
	if uint32(aE) < uint32(ca) {
		goto f8
	}
	ew = ca
f9:
	if ew == 0 {
		goto ga
	}
	base.MemoryFill(m, bj, int32(48), ew)
ga:
	if uint32(aE) < uint32(ca) {
		i4 = aE
		goto gb
	}
	i3 = aE
gc:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mj&32 != 0 {
		goto gd
	}
	mk = Fn9500(m, bj, 256, l0)
	a = m.M
gd:
	ex = i3 + -256
	if 255 < uint32(ex) {
		i3 = ex
		goto gc
	}
	i4 = ex
gb:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ml&32 != 0 {
		goto an
	}
	mm = Fn9500(m, bj, i4, l0)
	a = m.M
an:
	m.G0 = bj + 256
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mn&32 != 0 {
		goto ak
	}
	mo = Fn9500(m, bX, V-bX, l0)
	a = m.M
	goto ak
eW:
	d4 = s
	goto eX
e2:
	if az != 9 {
		aA = ea
		goto n
	}
	iH = ea + -1
	lO = 48
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(lO)
	aA = iH
	goto n
e3:
	bf = eb
	goto e4
e6:
	if !(uint32(b2) < uint32(y)) {
		b5 = o
		goto G
	}
	ec = b2
	bg = o
ge:
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 10 <= uint32(ed) {
		goto gf
	}
	eg = bp
	eh = ed
gg:
	if eh == 0 {
		b4 = eg
		goto gh
	}
	iK = eg + -1
	lU = eh | 48
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(lU)
	b4 = iK
gh:
	if uint32(b4) <= uint32(b+576) {
		iM = b4
		goto gi
	}
	iL = b4 - (b + 576)
	if iL == 0 {
		goto gj
	}
	base.MemoryFill(m, b+576, int32(48), iL)
gj:
	iM = b + 576
gi:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lV&32 != 0 {
		goto gk
	}
	iN = 9
	if uint32(bg) < uint32(iN) {
		goto gl
	}
	iO = iN
gm:
	lW = Fn9500(m, iM, iO, l0)
	a = m.M
gk:
	ei = bg + -9
	iP = ec + 4
	if uint32(y) <= uint32(iP) {
		b5 = ei
		goto G
	}
	if 9 < bg {
		ec = iP
		bg = ei
		goto ge
	}
	b5 = ei
	goto G
gf:
	iI = bp
	b3 = ed
gn:
	ee = iI + -1
	iJ = 10
	ef = base.I32_div_u_s(b3, iJ)
	lT = b3 - ef*iJ | 48
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(lT)
	if 99 < uint32(b3) {
		iI = ee
		b3 = ef
		goto gn
	}
	eg = ee
	eh = ef
	goto gg
gl:
	iO = bg
	goto gm
e7:
	ek = aB
	goto e8
fW:
	iT = y
	goto fX
f3:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mb&32 != 0 {
		goto gp
	}
	mc = Fn9500(m, aC, 1, l0)
	a = m.M
gp:
	es = aC + 1
	if bi|be == 0 {
		aD = es
		goto o
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if md&32 != 0 {
		aD = es
		goto o
	}
	me = Fn9500(m, 17002941, 1, l0)
	a = m.M
	aD = es
	goto o
f6:
	i0 = et
	goto f7
f8:
	ew = aE
	goto f9
fd:
	ey = aF
	goto fe
fj:
	i7 = c
	goto fk
a9:
	if -1023 < u {
		bo = fd
		bk = u
		goto l
	}
	jZ = base.F64_mul(fd, float64(2.004168360008973e-292))
	if uint32(u) <= 4294965304 {
		goto gq
	}
	bo = jZ
	bk = u + 969
	goto l
ba:
	i9 = 3069
	if uint32(u) < uint32(i9) {
		goto gr
	}
	ja = i9
gs:
	bo = base.F64_mul(jY, float64(8.98846567431158e+307))
	bk = ja + -2046
	goto l
gr:
	ja = u
	goto gs
gq:
	jb = -2960
	if uint32(jb) < uint32(u) {
		goto gt
	}
	jc = jb
gu:
	bo = base.F64_mul(jZ, float64(2.004168360008973e-292))
	bk = jc + 1938
	goto l
gt:
	jc = u
	goto gu
bb:
	fe = base.F64_sub(base.F64_add(aS, ct), ct)
	goto Q
bg:
	jk = 45
	goto bh
bj:
	jn = d + 2
	goto bk
bl:
	eL = jn
	goto bm
bn:
	eN = aG
	goto bo
bu:
	eP = aH
	goto bv
bB:
	eR = ae
	goto bC
bI:
	eT = aI
	goto bJ
bO:
	jw = c
	goto bP
aF:
	ci = T
	goto aG
aH:
	F = c
	goto aI
aJ:
	eW = aM
	goto aK
aQ:
	eY = aN
	goto aR
aW:
	e0 = aO
	goto aX
a3:
	e2 = aP
	goto a4
}
