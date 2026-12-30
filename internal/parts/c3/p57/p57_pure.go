//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p56"
	"unsafe"
)

func Fn4578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, hq, hr, hs, ht, hu, cL, cM int64
	var hv, b, aV, hw, bR, bS, cN, bT, cO, bU, cP, hx, hy, cQ, hz, aW int32
	var cR, bV, cS, hA, cT, hB, cU, bW, cV, hC, cW, hD, cX, bX, cY, hE int32
	var cZ, hF, c0, bY, c1, hG, c2, hH, c3, bZ, hI, aX, hJ, hK, hL, aY int32
	var c4, c5, b0, aZ, c6, c7, a0, c8, b1, b2, b3, c9, hM, a1, da, db int32
	var hN, dc, hO, dd, de, hP, ag, hQ, df, hR, dg, hS, a2, v, q, d int32
	var b4, b5, W, dh, di, ah, ai, hT, dj, dk, dl, hU, hV, hW, a3, dm int32
	var dn, a4, do, dp, a5, dq, dr, a6, ds, dt, a7, du, dv, dw, dx, w int32
	var dy, hX, hY, hZ, dz, h0, h1, h2, b6, h3, h4, h5, x, h6, h7, h8 int32
	var h9, ia, b7, dA, dB, dC, dD, dE, dF, dG, ib, dH, a8, ic, id, ie int32
	var dI, G, dJ, ig, ih, ii, dK, ax, a9, dL, dM, ij, ik, ay, dN, dO int32
	var ba, dP, dQ, il, im, H, in, io, t, dR, dS, ip, iq, dT, az, b8 int32
	var dU, ir, is, bb, dV, dW, b9, c, it, iu, iv, iw, ix, dX, dY, dZ int32
	var d0, iy, iz, d1, aj, iA, iB, bc, iC, iD, g, d2, iE, ca, d3, iF int32
	var iG, d4, iH, iI, d5, iJ, d6, d7, d8, d9, iK, iL, ea, cb, eb, ec int32
	var iM, iN, ed, cc, ee, ef, eg, iO, cd, iP, aA, eh, ei, iQ, iR, iS int32
	var ej, y, iT, iU, ce, cf, ek, el, em, en, ak, aB, eo, ep, iV, e int32
	var eq, er, es, et, cg, iW, eu, iX, ev, iY, iZ, r, ew, i0, i1, al int32
	var ch, ex, ey, ez, i2, i3, i4, i5, i6, i7, i8, i9, eA, eB, ja, am int32
	var I, eC, eD, jb, eE, jc, eF, jd, je, eG, eH, eI, eJ, jf, jg, ci int32
	var eK, jh, ji, bd, jj, eL, jk, eM, jl, u, X, jm, jn, eN, eO, jo int32
	var cj, jp, aC, eP, eQ, jq, jr, js, eR, z, jt, eS, ju, eT, jv, jw int32
	var ck, eU, eV, eW, eX, f, jx, eY, eZ, jy, jz, jA, e0, jB, e1, cl int32
	var cm, jC, jD, jE, jF, aD, jG, be, e2, jH, e3, jI, jJ, bf, bg, e4 int32
	var jK, jL, e5, e6, jM, jN, jO, jP, J, jQ, e7, jR, e8, jS, jT, A int32
	var e9, fa, jU, jV, cn, co, fb, fc, fd, fe, cp, ff, fg, aE, fh, fi int32
	var fj, fk, fl, fm, fn, jW, jX, K, jY, fo, jZ, fp, j0, j1, B, fq int32
	var fr, j2, j3, cq, cr, fs, ft, fu, fv, aF, fw, fx, cs, fy, fz, fA int32
	var j4, j5, ct, j6, j7, j8, j9, L, ka, fB, kb, fC, kc, kd, C, fD int32
	var fE, ke, kf, cu, cv, fF, fG, fH, fI, cw, fJ, fK, aG, fL, fM, fN int32
	var s, fO, kg, kh, fP, ki, kj, kk, N, kl, fQ, km, fR, kn, ko, D int32
	var fS, fT, kp, kq, cx, cy, fU, fV, fW, fX, cz, aH, fY, fZ, an, f0 int32
	var f1, kr, f2, f3, f4, ks, kt, ku, O, kv, f5, kw, f6, kx, ky, E int32
	var kz, f7, f8, kA, kB, cA, cB, f9, ga, gb, gc, aI, cC, gd, ge, F int32
	var gf, gg, kC, kD, gh, kE, gi, kF, kG, gj, kH, gk, kI, kJ, gl, gm int32
	var gn, gp, bh, gq, gr, gs, gt, gu, gv, gw, gx, cD, cE, cF, cG, cH int32
	var cI, cJ, gy, gz, gA, cK, h, i, j, k, l, n, o, p, gB, P int32
	var gC, bi, bj, bk, bl, bm, bn, bo, bp, gD, gE, gF, aJ, gG, gH, bq int32
	var br, bs, bt, bu, bv, aK, bw, bx, by, bz, gI, gJ, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var Y, Z, aa, ab, ao, ac, ad, ae, gV, aL, ap, aq, ar, as, at, au int32
	var Q, av, aw, gW, gX, aM, aN, aO, aP, aQ, aR, aS, aT, gY, gZ, g0 int32
	var g1, R, S, T, af, U, V, bJ, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, bK, he, hf, bL, hg, hh, bM, hi, hj, bN, hk, hl int32
	var bO, hm, hn, bP, ho, hp, aU int32
	var kK, kL float64
	_, _, _ = hL, hT, hW
	bQ = 0
	hv = m.G0
	b = hv - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	aV = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	hq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hs
	if l3 == 0 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto l
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 56840
	hT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	dj = ai + 4790
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if l2 < 1 {
		goto a0
	}
	dk = 3
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if l2 < 1 {
		goto a2
	}
	dl = ai + 20997
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	hU = m.G15
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, ai+99579, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	dw = m.G1
	Fn4474(m, dw+56826, 308, dw+858)
	a = m.M
	aU = 0
i:
	m.G0 = b + 144
	return aU
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bJ == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		goto t
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g8 {
		goto u
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g9
	if g9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	ha = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ha {
		goto v
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hb
	if hb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	hc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
w:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bL == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
x:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bO == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bP == 0 {
		aU = S
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ho {
		aU = S
		goto i
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hp
	if hp != 0 {
		aU = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aU = S
	goto i
P:
	if aP == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	if aT == 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	R = aM
	S = aN
	T = aO
	af = aQ
	U = aR
	V = aS
	goto e
c:
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto Q
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	aM = ap
	aN = aw
	aO = aq
	aP = ar
	aQ = as
	aR = at
	aS = au
	aT = av
	goto P
d:
	gV = m.G1
	Fn4474(m, gV+56826, ao, gV+858)
	a = m.M
	aL = 0
	if ad == aL {
		aM = Y
		aN = aL
		aO = Z
		aP = aa
		aQ = ab
		aR = aL
		aS = ac
		aT = ae
		goto P
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = aL
	au = ac
	Q = ad
	av = ae
	aw = aL
	goto c
R:
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
	Y = gN
	Z = gO
	aa = gP
	ab = gQ
	ao = gR
	ac = gS
	ad = gT
	ae = gU
	goto d
S:
	gK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gK {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gL
	if gL != 0 {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gM = bA
	gN = bB
	gO = bC
	gP = bD
	gQ = bE
	gR = bF
	gS = bG
	gT = bH
	gU = bI
	goto R
C:
	gI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gI {
		goto T
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gJ
	if gJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if br == 0 {
		Y = bs
		Z = bt
		aa = bu
		ab = bv
		ao = bw
		ac = bx
		ad = by
		ae = bz
		goto d
	}
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	goto S
U:
	bq = 0
	br = gG
	bs = gH
	bt = q
	bu = bq
	bv = d
	aK = ah
	bw = 317
	bx = bq
	by = bq
	bz = bq
	goto C
f:
	gG = w
	gH = aJ
	goto U
V:
	gD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gD {
		Y = 0
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE
	gF = 0
	if gE != 0 {
		Y = gF
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gM = bj
	gN = gF
	gO = bk
	gP = bl
	gQ = d
	gR = bm
	gS = bn
	gT = bo
	gU = bp
	goto R
b:
	gC = m.G1
	Fn4474(m, gC+56826, P, gC+858)
	a = m.M
	bi = 0
	R = bi
	S = bi
	T = q
	af = d
	U = bi
	V = bi
	goto e
a4:
	dx = 0
	w = m.Env.PySet_New(m, dx)
	a = m.M
	if w != 0 {
		goto a5
	}
	gG = dx
	gH = 0
	goto U
D:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + 1
a6:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
a7:
	ah = m.Env.PySet_New(m, v)
	a = m.M
	if ah != 0 {
		goto a4
	}
	P = 317
	goto b
K:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto W
	case 1:
		c7 = b0
		goto X
	case 2:
		goto a8
	default:
		goto aX
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
L:
	hx = m.G1
	hy = Fn4553(m, l3, l1+l2<<2, b+64, b+96, l2, bR, hx+56840)
	a = m.M
	if hy < 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cQ != 0 {
		bV = cQ
		goto a9
	}
	hz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[4])))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	bV = aW
a9:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cS != 0 {
		bW = cS
		goto bb
	}
	hA = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < cT {
		goto bc
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = cT + 1
bc:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	bW = cU
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV != 0 {
		bX = cV
		goto bd
	}
	hC = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < cW {
		goto be
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = cW + 1
be:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	bX = cX
bd:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		bY = cY
		goto bf
	}
	hE = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cZ {
		goto bg
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cZ + 1
bg:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	bY = c0
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c1 != 0 {
		bZ = c1
		goto bh
	}
	hG = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < c2 {
		goto bi
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = c2 + 1
bi:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	bZ = c3
bh:
	if l2 != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hI != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 56840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 100125
	hJ = m.G15
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aX+99579, b+32)
	a = m.M
	goto l
M:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	goto L
N:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	goto M
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto N
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	if b1 != 0 {
		db = b1
		goto bn
	}
	hM = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[4])))
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	db = a1
bn:
	if b2 != 0 {
		de = b2
		goto bp
	}
	hN = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dc {
		goto bq
	}
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(hO))) = dc + 1
bq:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = dd
bp:
	hP = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(hP)))
	if ag < 1073741824 {
		goto br
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hQ
bs:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hR
Y:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	v = db
	q = de
	d = a2
	b4 = a2
	b5 = a2
	goto D
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	b1 = a0
	b2 = c7
	goto W
a8:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	c7 = aZ
	goto X
bv:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	if 1073741821 < ag {
		goto Y
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = ag + 3
	goto Y
br:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	if ag != 1073741823 {
		goto bv
	}
	goto bs
aY:
	dj = ai + 5543
	goto aZ
a0:
	dk = 1
	goto a1
a2:
	dl = ai + 100125
	goto a3
a5:
	dy = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[4])))
	hZ = m.Env.PySet_Add(m, w, hY)
	a = m.M
	if hZ < dy {
		aJ = dy
		goto f
	}
	dz = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[5])))
	h2 = m.Env.PySet_Add(m, w, h1)
	a = m.M
	if h2 < dz {
		aJ = dz
		goto f
	}
	b6 = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[6])))
	h5 = m.Env.PySet_Add(m, w, h4)
	a = m.M
	if h5 < b6 {
		aJ = b6
		goto f
	}
	x = m.Env.PyObject_RichCompare(m, ah, w, int32(1))
	a = m.M
	if x == 0 {
		aJ = b6
		goto f
	}
	h6 = m.G9
	if x == h6 {
		goto Z
	}
	h7 = m.G10
	if x == h7 {
		goto Z
	}
	h8 = m.G5
	if x != h8 {
		goto bw
	}
Z:
	h9 = m.G9
	b7 = base.B2i32(x == h9)
bx:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	dC = 0
	if b7 < dC {
		aJ = dC
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto ab
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if b7 != 0 {
		goto by
	}
	ib = m.G1
	dH = 318
	a8 = m.Env.PyObject_Repr(m, v)
	a = m.M
	if a8 == 0 {
		P = dH
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[7])))
	id = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ie = m.G14
	if id == ie {
		G = a8
		goto bz
	}
	dI = Fn4571(m, a8, ic)
	a = m.M
	if dI == 0 {
		P = dH
		goto b
	}
	G = dI
bz:
	dJ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ii = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ax = Fn4572(m, b+64, 3, ii+36, dK<<25>>31+int32(uint32(dK)>>2)&7)
	a = m.M
	if ax != 0 {
		goto bA
	}
	a9 = 0
	bj = G
	bk = q
	bl = a9
	bm = 318
	bn = a9
	bo = a9
	bp = a9
	goto V
bw:
	ia = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	b7 = ia
	goto bx
by:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[5])))
	H = m.Env.PySequence_Contains(m, v, im)
	a = m.M
	if 0 <= H {
		goto bB
	}
	P = 319
	goto b
bA:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ij = m.G26
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ay = Fn4480(m, ik, b+136, -2147483647)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	ba = 318
	if ay == 0 {
		P = ba
		goto b
	}
	Fn4573(m, ay, 0)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		P = ba
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		P = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	P = ba
	goto b
bB:
	in = m.G10
	io = m.G9
	if H == 1 {
		goto bC
	}
	t = in
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dR + 1
bE:
	dS = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[4])))
	dT = m.Env.PySequence_Contains(m, v, iq)
	a = m.M
	if dS <= dT {
		goto bF
	}
	az = 0
	h = az
	i = 320
	j = q
	k = az
	l = d
	n = az
	o = az
	p = az
a:
	gB = m.G1
	Fn4474(m, gB+56826, i, gB+858)
	a = m.M
	ap = h
	aq = j
	ar = k
	as = l
	at = n
	au = o
	Q = t
	av = p
	aw = dS
	goto c
bC:
	t = io
	goto bD
bF:
	if dT != 1 {
		goto bG
	}
	b8 = m.G9
	dU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dU < 1073741824 {
		dW = dU
		b9 = b8
		goto af
	}
	c = b8
ag:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[10])))
	if iu == 0 {
		goto E
	}
	iv = m.G9
	if c == iv {
		goto bH
	}
	iw = m.G10
	if c != iw {
		goto bI
	}
bH:
	ix = m.G9
	dZ = base.B2i32(c == ix)
bJ:
	if H == 1 {
		goto E
	}
	if dZ != 0 {
		goto E
	}
	d0 = 0
	iy = m.G37
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	Fn4573(m, iz, d0)
	a = m.M
	d1 = d0
bK:
	gz = 321
	gA = d1
bL:
	cK = 0
	h = cK
	i = gz
	j = q
	k = c
	l = d
	n = gA
	o = cK
	p = cK
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dW + 1
	c = b9
	goto ag
bG:
	ir = m.G9
	is = m.G10
	if H == 1 {
		goto bM
	}
	bb = ir
bN:
	dV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dV {
		c = bb
		goto ag
	}
	dW = dV
	b9 = bb
	goto af
bM:
	bb = is
	goto bN
E:
	aj = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[6])))
	bc = m.Env.PySequence_Contains(m, v, iB)
	a = m.M
	if aj <= bc {
		goto bO
	}
	gz = 322
	gA = aj
	goto bL
bI:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dY < dX {
		d1 = dX
		goto bK
	}
	dZ = dY
	goto bJ
bO:
	iC = m.G10
	iD = m.G9
	if bc == 1 {
		goto bP
	}
	g = iC
bQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d2 + 1
bR:
	iE = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[11])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		d4 = ca
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[11])))
	d4 = iG
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	iH = m.G10
	iI = m.G9
	d5 = base.B2i32(c == iI) | base.B2i32(c == iH)
	if d5 != 1 {
		goto bT
	}
	iJ = m.G9
	d9 = base.B2i32(c == iJ)
bU:
	if d9 == 0 {
		goto j
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[4])))
	ea = Fn4568(m, b+140, iL)
	a = m.M
	if ea != 0 {
		goto bV
	}
	cI = 325
	cJ = aj
ah:
	gy = 0
	h = gy
	i = cI
	j = q
	k = c
	l = d
	n = cJ
	o = gy
	p = g
	goto a
bP:
	g = iD
	goto bQ
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d6 <= d7 {
		d9 = d7
		goto bU
	}
	d8 = 0
	h = d6
	i = 324
	j = q
	k = c
	l = d
	n = d8
	o = d8
	p = g
	goto a
j:
	if H != 1 {
		goto k
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[5])))
	ed = Fn4568(m, b+140, iN)
	a = m.M
	if ed != 0 {
		goto bW
	}
	cI = 327
	cJ = aj
	goto ah
bV:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto j
k:
	eg = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[12])))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[13])))
	iP = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cd, iP)
	a = m.M
	if aA == 0 {
		goto bX
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		y = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh + 1
	y = aA
ai:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iU = m.G23
	if iT == iU {
		goto bY
	}
	ak = 0
	aB = y
	eo = b + 68
	ep = -2147483646
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	iV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iV
	e = Fn4480(m, aB, eo, ep)
	a = m.M
	if ak == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < es {
		goto aj
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = et
	if et != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	cg = 0
	if e == cg {
		cH = cg
		goto G
	}
	iW = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[14])))
	iX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ev == 0 {
		goto b0
	}
	iY = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, W, eu)
	a = m.M
	r = iY
b1:
	if r != 0 {
		goto b2
	}
	h = 0
	i = 329
	j = q
	k = c
	l = d
	n = cg
	o = e
	p = g
	goto a
bW:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ee {
		goto k
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ef
	if ef != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto k
G:
	cI = 328
	cJ = cH
	goto ah
bX:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto b3
	}
	iQ = m.G18
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ei, iR)
	a = m.M
	if iS == 0 {
		cH = aj
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	ej = Fn4498(m, cd)
	a = m.M
	if ej == 0 {
		cH = aj
		goto G
	}
	y = ej
	goto ai
bY:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
b4:
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < el {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = el + 1
b5:
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ak = cf
	aB = ce
	eo = b + 64
	ep = 3
	goto bZ
b0:
	iZ = m.Env.PyObject_GetAttr(m, W, eu)
	a = m.M
	r = iZ
	goto b1
b2:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i0 = m.G12
	i1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[15])))
	if ew != i0 {
		goto b6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ch&1 == 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		I = al
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
	I = al
al:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	jb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[14])))
	jc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if eF == 0 {
		goto b8
	}
	jd = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, W, eE, I)
	a = m.M
	eG = jd
b9:
	eH = 0
	if eH <= eG {
		goto ca
	}
	cD = eH
	cE = q
	cF = I
	cG = 329
an:
	br = cD
	bs = 0
	bt = cE
	bu = c
	bv = d
	aK = cF
	bw = cG
	bx = e
	by = t
	bz = g
	goto C
g:
	if am != 0 {
		I = am
		goto al
	}
	bA = r
	bB = 0
	bC = q
	bD = c
	bE = d
	bF = 329
	bG = e
	bH = t
	bI = g
	goto S
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ey != 0 {
		goto cc
	}
	eB = eA
cd:
	ja = m.Env.PyLong_FromLong(m, eB+1)
	a = m.M
	am = ja
	goto g
b6:
	i7 = m.G34
	if ew != i7 {
		goto ce
	}
	kK = *(*float64)(unsafe.Add(a, uint32(r)+8))
	i8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kK, float64(1)))
	a = m.M
	am = i8
	goto g
b7:
	ey = ch & 2
	ez = int32(uint32(ch) >> 3)
	if ez == 1 {
		goto cb
	}
	if ez != 2 {
		goto cf
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	cL = ht<<30 | hu
	if ey != 0 {
		goto cg
	}
	cM = cL
ch:
	i2 = m.Env.PyLong_FromLongLong(m, cM+1)
	a = m.M
	am = i2
	goto g
cf:
	i3 = m.G12
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, r, al)
	a = m.M
	am = i6
	goto g
cg:
	cM = 0 - cL
	goto ch
ce:
	i9 = m.Env.PyNumber_InPlaceAdd(m, r, al)
	a = m.M
	am = i9
	goto g
cc:
	eB = 0 - eA
	goto cd
b8:
	je = m.Env.PyObject_SetAttr(m, W, eE, I)
	a = m.M
	eG = je
	goto b9
ca:
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	jf = m.G5
	if q != jf {
		u = q
		goto H
	}
	jg = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[16])))
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eK {
		bd = ci
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eK + 1
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[16])))
	bd = ji
ci:
	jj = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eL {
		u = bd
		goto H
	}
	jk = m.G5
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = eM
	if eM != 0 {
		u = bd
		goto H
	}
	jl = m.G5
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	u = bd
H:
	X = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[17])))
	eN = Fn4579(m, u, jn)
	a = m.M
	if !(X <= eN) {
		h = 0
		i = 332
		j = u
		k = c
		l = d
		n = X
		o = e
		p = g
		goto a
	}
	if eN == 0 {
		f = u
		goto ap
	}
	eO = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[12])))
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[18])))
	jp = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cj, jp)
	a = m.M
	if aC == 0 {
		goto cj
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		z = aC
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eP + 1
	z = aC
aq:
	jt = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[19])))
	ju = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eT == 0 {
		goto ck
	}
	jv = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, z, eS)
	a = m.M
	ck = jv
cl:
	if ck != 0 {
		goto cm
	}
	cD = 0
	cE = u
	cF = z
	cG = 333
	goto an
ar:
	h = 0
	i = 333
	j = u
	k = c
	l = d
	n = X
	o = e
	p = g
	goto a
ap:
	jx = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[17])))
	if f == eY {
		goto cn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jy = m.G12
	if eZ != jy {
		goto co
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = jz & 1
as:
	if cl == 0 {
		goto cp
	}
cn:
	if bc == 1 {
		goto cq
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jD
	jE = m.G26
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aD = Fn4480(m, jF, b+68, -2147483647)
	a = m.M
	jG = m.G10
	if aD == cm {
		bf = cm
		bg = jG
		goto I
	}
	be = 0
	Fn4573(m, aD, be)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	jH = m.G10
	if 1073741823 < e2 {
		bf = be
		bg = jH
		goto I
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e3
	jI = m.G10
	if e3 != 0 {
		bf = be
		bg = jI
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	jJ = m.G10
	bf = be
	bg = jJ
I:
	h = 0
	i = 336
	j = f
	k = c
	l = d
	n = bf
	o = e
	p = bg
	goto a
cj:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto cr
	}
	jq = m.G18
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eQ, jr)
	a = m.M
	if js == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eR = Fn4498(m, cj)
	a = m.M
	if eR == 0 {
		goto ar
	}
	z = eR
	goto aq
ck:
	jw = m.Env.PyObject_GetAttr(m, z, eS)
	a = m.M
	ck = jw
	goto cl
cm:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto at
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto au
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	f = ck
	goto ap
av:
	ap = 0
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = gx
	aw = e
	goto c
cp:
	if d5 != 0 {
		goto cs
	}
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if e5 <= e6 {
		goto ct
	}
	h = e5
	i = 338
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
co:
	jA = m.G34
	if eZ == jA {
		kL = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cl = base.F64_eq(kL, float64(0))
		goto as
	}
	e0 = 0
	jB = m.Env.PyObject_RichCompare(m, f, eY, int32(2))
	a = m.M
	e1 = Fn4563(m, jB)
	a = m.M
	if e0 <= e1 {
		cl = e1
		goto as
	}
	h = e0
	i = 334
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	jK = m.G9
	if 1073741823 < e4 {
		gx = jK
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e4 + 1
	jL = m.G9
	gx = jL
	goto av
aw:
	h = 0
	i = 341
	j = f
	k = c
	l = d
	n = gw
	o = e
	p = g
	goto a
ax:
	gs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ay:
	gu = m.G1
	Fn4474(m, gu+56826, gr, gu+858)
	a = m.M
	gv = 0
	ap = gq
	aq = f
	ar = c
	as = d
	at = gv
	au = e
	Q = t
	av = g
	aw = gv
	goto c
az:
	h = 0
	i = 344
	j = f
	k = c
	l = d
	n = gp
	o = e
	p = g
	goto a
J:
	if bc != 1 {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	kg = m.G9
	if 1073741823 < fO {
		fP = kg
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fO + 1
	kh = m.G9
	fP = kh
cv:
	ap = s
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = fP
	aw = s
	goto c
aA:
	if fn == 0 {
		goto cw
	}
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[18])))
	K = Fn4477(m, jX)
	a = m.M
	if K == 0 {
		gw = X
		goto aw
	}
	jY = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[21])))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fp == 0 {
		goto cx
	}
	j0 = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, K, fo)
	a = m.M
	B = j0
cy:
	if B != 0 {
		goto cz
	}
	cD = 0
	cE = f
	cF = K
	cG = 341
	goto an
aB:
	h = 0
	i = 339
	j = f
	k = c
	l = d
	n = fm
	o = e
	p = g
	goto a
aC:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fk <= fl {
		fn = fl
		goto aA
	}
	h = fk
	i = 340
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
aD:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[18])))
	J = Fn4477(m, jP)
	a = m.M
	if J == 0 {
		fm = X
		goto aB
	}
	jQ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[22])))
	jR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if e8 == 0 {
		goto cA
	}
	jS = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	A = jS
cB:
	if A != 0 {
		goto cC
	}
	bh = J
	gq = 0
	gr = 339
	goto ax
ct:
	if H != 1 {
		goto aC
	}
	if e6 == 0 {
		goto aC
	}
	goto aD
cs:
	if H != 1 {
		goto cD
	}
	jM = m.G9
	if c == jM {
		goto aD
	}
cD:
	jN = m.G9
	fn = base.B2i32(c == jN)
	goto aA
cA:
	jT = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	A = jT
	goto cB
cC:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	jU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jV = m.G23
	if jU == jV {
		goto cE
	}
	cp = 0
	ff = b + 64 | 4
	fg = -2147483645
	aE = A
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	fh = Fn4480(m, aE, ff, fg)
	a = m.M
	Fn4460(m, cp)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	if fh != 0 {
		s = fh
		goto J
	}
	fm = 0
	goto aB
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	co = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cp = co
	ff = b + 64
	fg = 4
	aE = cn
	goto cF
cw:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[10])))
	if j5 == 0 {
		goto aH
	}
	if H == 1 {
		goto aH
	}
	ct = 0
	j6 = m.G37
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	Fn4573(m, j7, ct)
	a = m.M
	h = ct
	i = 343
	j = f
	k = c
	l = d
	n = ct
	o = e
	p = g
	goto a
cx:
	j1 = m.Env.PyObject_GetAttr(m, K, fo)
	a = m.M
	B = j1
	goto cy
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j3 = m.G23
	if j2 == j3 {
		goto cI
	}
	aF = B
	fw = b + 68
	fx = -2147483646
	cs = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	fy = Fn4480(m, aF, fw, fx)
	a = m.M
	Fn4460(m, cs)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if fy != 0 {
		s = fy
		goto J
	}
	gw = 0
	goto aw
cI:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fs + 1
cK:
	ft = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ft {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ft + 1
cL:
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aF = cq
	fw = b + 64
	fx = 3
	cs = cr
	goto cJ
aH:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[18])))
	L = Fn4477(m, j9)
	a = m.M
	if L == 0 {
		gp = X
		goto az
	}
	ka = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[23])))
	kb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fC == 0 {
		goto cM
	}
	kc = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, L, fB)
	a = m.M
	C = kc
cN:
	if C != 0 {
		goto cO
	}
	bj = L
	bk = f
	bl = c
	bm = 344
	bn = e
	bo = t
	bp = g
	goto V
cM:
	kd = m.Env.PyObject_GetAttr(m, L, fB)
	a = m.M
	C = kd
	goto cN
cO:
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ke = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kf = m.G23
	if ke == kf {
		goto cP
	}
	cw = 0
	fJ = b + 68
	fK = -2147483646
	aG = C
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	fL = Fn4480(m, aG, fJ, fK)
	a = m.M
	Fn4460(m, cw)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	if fL != 0 {
		s = fL
		goto J
	}
	gp = 0
	goto az
cP:
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fF {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fF + 1
cR:
	fG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fG + 1
cS:
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	cw = cv
	fJ = b + 64
	fK = 3
	aG = cu
	goto cQ
cu:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[18])))
	kk = m.G10
	N = Fn4477(m, kj)
	a = m.M
	if N == 0 {
		h = s
		i = 347
		j = f
		k = c
		l = d
		n = X
		o = e
		p = kk
		goto a
	}
	kl = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[24])))
	km = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if fR == 0 {
		goto cT
	}
	kn = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, N, fQ)
	a = m.M
	D = kn
cU:
	if D != 0 {
		goto cV
	}
	bh = N
	gq = s
	gr = 347
	goto ax
cT:
	ko = m.Env.PyObject_GetAttr(m, N, fQ)
	a = m.M
	D = ko
	goto cU
cV:
	fS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fS {
		goto aO
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fT
	if fT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aO:
	kp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kq = m.G23
	if kp == kq {
		goto cW
	}
	cz = 0
	aH = D
	fY = b + 68
	fZ = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	an = Fn4480(m, aH, fY, fZ)
	a = m.M
	Fn4460(m, cz)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	kr = m.G10
	f2 = 0
	if an != 0 {
		goto cY
	}
	h = s
	i = 347
	j = f
	k = c
	l = d
	n = f2
	o = e
	p = kr
	goto a
cW:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fU + 1
cZ:
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fV + 1
c0:
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	cz = cy
	aH = cx
	fY = b + 64
	fZ = 2
	goto cX
cY:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[18])))
	ku = m.G10
	O = Fn4477(m, kt)
	a = m.M
	if O == 0 {
		gm = f2
		gn = ku
		goto aS
	}
	kv = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[25])))
	kw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if f6 == 0 {
		goto c1
	}
	kx = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	E = kx
c2:
	kz = m.G10
	if E != 0 {
		goto c3
	}
	br = 0
	bs = s
	bt = f
	bu = c
	bv = an
	aK = O
	bw = 348
	bx = e
	by = t
	bz = kz
	goto C
aS:
	h = s
	i = 348
	j = f
	k = c
	l = an
	n = gm
	o = e
	p = gn
	goto a
c1:
	ky = m.Env.PyObject_GetAttr(m, O, f5)
	a = m.M
	E = ky
	goto c2
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kB = m.G23
	if kA == kB {
		goto c4
	}
	aI = E
	cC = 0
	gd = b + 64 | 4
	ge = -2147483644
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	F = Fn4480(m, aI, gd, ge)
	a = m.M
	Fn4460(m, cC)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	kC = m.G10
	if F != 0 {
		goto c6
	}
	gm = 0
	gn = kC
	goto aS
c4:
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f9 + 1
c7:
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c8:
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto aV
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	aI = cA
	cC = cB
	gd = b + 64
	ge = 5
	goto c5
c6:
	kD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[26])))
	kE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kE)+76))
	if gi == 0 {
		goto c9
	}
	kF = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, F, gh, v)
	a = m.M
	gj = kF
da:
	kH = m.G10
	if 0 <= gj {
		goto db
	}
	h = s
	i = 349
	j = f
	k = c
	l = an
	n = F
	o = e
	p = kH
	goto a
c9:
	kG = m.Env.PyObject_SetAttr(m, F, gh, v)
	a = m.M
	gj = kG
	goto da
db:
	gk = *(*int32)(unsafe.Add(a, uint32(F)))
	kI = m.G10
	if 1073741823 < gk {
		gl = kI
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gk + 1
	kJ = m.G10
	gl = kJ
dc:
	ap = s
	aq = f
	ar = c
	as = an
	at = F
	au = e
	Q = t
	av = gl
	aw = F
	goto c
}
func Fn6181(m *base.Module, l0 int32) int32 {
	a := m.M
	var fD, j, fE, bw, fF, fG, fH, bx, by, aK, aY, bz, bA, bB, bC, bD int32
	var bE, aZ, fI, fJ, fK, fL, a0, bF, a1, bG, fM, bH, a2, fN, bI, fO int32
	var bJ, bK, bL, bM, bN, bO, bP, a3, x, ao, bQ, bR, a4, fP, fQ, aa int32
	var aL, Q, fR, fS, bS, bT, fT, bU, bV, a5, ap, fU, fV, a6, aM, a7 int32
	var a8, aN, aO, a9, aP, ba, bb, fW, fX, bW, bX, aQ, fY, aR, bY, bZ int32
	var fZ, b0, b1, f0, R, b2, f1, b3, f2, b4, f3, b5, f4, b6, f5, b7 int32
	var f6, b8, b9, ca, bc, aS, aT, f7, f8, f9, cb, ga, cc, gb, cd, gc int32
	var ce, gd, ge, cf, aq, cg, ch, ci, cj, gf, gg, bd, gh, gi, gj, ck int32
	var cl, cm, cn, co, cp, cq, gk, gl, gm, gn, gp, be, gq, gr, gs, gt int32
	var bf, gu, gv, cr, gw, gx, gy, gz, gA, gB, gC, gD, S, gE, gF, gG int32
	var cs, ab, ct, cu, gH, gI, gJ, cv, cw, aU, gK, gL, ac, cx, gM, gN int32
	var gO, cy, cz, cA, gP, gQ, T, cB, gR, cC, ad, cD, gS, gT, gU, cE int32
	var cF, cG, cH, bg, gV, gW, gX, F, cI, cJ, aV, cK, ae, cL, gY, gZ int32
	var g0, cM, cN, af, cO, g1, g2, g3, cP, cQ, cR, cS, bh, g4, g5, g6 int32
	var G, cT, cU, aW, cV, ag, cW, g7, g8, g9, cX, cY, ah, cZ, ha, hb int32
	var hc, c0, c1, c2, c3, ar, hd, he, hf, hg, q, as, c4, c5, c6, c7 int32
	var H, c8, ai, c9, hh, hi, hj, da, db, aj, dc, hk, hl, hm, dd, de int32
	var ak, df, hn, ho, hp, dg, dh, al, di, hq, hr, hs, dj, dk, am, dl int32
	var ht, hu, hv, dm, dn, do, dp, bi, hw, hx, hy, hz, w, dq, at, hA int32
	var hB, hC, dr, hD, hE, hF, ds, hG, hH, hI, dt, hJ, hK, hL, bj, du int32
	var hM, hN, hO, dv, dw, dx, hP, hQ, b, y, k, dy, dz, hR, hS, hT int32
	var dA, dB, hU, hV, hW, dC, dD, hX, hY, hZ, dE, dF, h0, h1, h2, dG int32
	var dH, h3, h4, h5, dI, dJ, h6, h7, h8, dK, dL, h9, ia, ib, dM, dN int32
	var ic, id, ie, dO, dP, ig, ih, ii, dQ, dR, ij, ik, il, dS, au, im int32
	var in, io, ip, I, iq, ir, bk, dT, av, is, it, iu, dU, iv, iw, dV int32
	var dW, dX, dY, U, u, dZ, d0, ix, iy, iz, d1, d2, iA, iB, iC, d3 int32
	var d4, iD, iE, iF, bl, d5, iG, iH, iI, aw, iJ, iK, iL, iM, J, iN int32
	var ax, iO, iP, iQ, d6, iR, iS, d7, d8, d9, ea, ay, D, eb, ec, iT int32
	var iU, iV, ed, ee, iW, iX, iY, ef, az, iZ, i0, i1, i2, K, i3, aA int32
	var i4, i5, i6, eg, i7, i8, eh, ei, ej, ek, aB, E, el, em, i9, ja int32
	var jb, en, eo, jc, jd, je, bm, aC, jf, jg, jh, ji, L, jj, aD, jk int32
	var jl, jm, ep, jn, jo, eq, er, es, et, P, r, eu, ev, jp, jq, jr int32
	var ew, ex, js, jt, ju, ey, ez, jv, jw, jx, eA, eB, jy, jz, jA, bn int32
	var eC, jB, jC, jD, aE, jE, jF, jG, jH, N, jI, aF, jJ, jK, jL, eD int32
	var jM, jN, eE, eF, eG, eH, V, v, eI, eJ, jO, jP, jQ, eK, eL, jR int32
	var jS, jT, eM, eN, jU, jV, jW, bo, eO, jX, jY, jZ, aG, j0, j1, j2 int32
	var j3, O, j4, aH, j5, j6, j7, eP, j8, j9, eQ, eR, eS, eT, W, z int32
	var eU, eV, ka, kb, kc, eW, eX, kd, ke, kf, bp, eY, kg, kh, ki, aI int32
	var kj, kk, kl, km, X, kn, aJ, eZ, ko, kp, Y, e0, e1, kq, kr, ks int32
	var e2, kt, ku, e3, e4, e5, e6, e7, e8, kv, kw, Z, kx, e9, fa, ky int32
	var kz, kA, fb, fc, fd, fe, an, ff, fg, kB, kC, kD, fh, fi, s, t int32
	var A, B, C, l, n, o, p, g, c, d, e, f, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, bq, br, fs, ft, kE, kF, kG, bs, bt, fu, fv int32
	var fw, fx, h, i, kH, fy, kI, kJ, bu, fz, aX, kK, fA, fB, kL, kM int32
	var kN, kO, kP, kQ, fC, bv int32
	var kR int64
	_, _, _, _, _, _, _, _, _ = fM, iq, iN, i3, jj, jI, j4, kn, kx
	fD = m.G0
	j = fD - 256
	m.G0 = j
	fE = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[27])))
	if bw == 0 {
		goto aa
	}
	if bw != l0 {
		goto ab
	}
	bv = 0
r:
	m.G0 = j + 256
	return bv
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + 1
ac:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[27]))) = l0
	aK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28]))) = aK
	aY = 0
	if aK != 0 {
		goto ad
	}
	h = aY
	i = 1
b:
	kH = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[27])))
	if fy == 0 {
		goto ae
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[28])))
	if h^1|base.B2i32(kJ == 0) != 0 {
		aX = fy
		goto af
	}
	bu = m.G1
	Fn6196(m, bu+13964, i, bu+1207)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[27])))
	if fz == 0 {
		goto g
	}
	aX = fz
af:
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[27]))) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fA {
		goto g
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fB
	if fB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
g:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[27])))
	if kQ != 0 {
		goto ag
	}
	fC = -1
ah:
	bv = fC
	goto r
ab:
	fF = m.G1
	fG = m.G6
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+95455)
	a = m.M
	bv = -1
	goto r
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bz {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bz + 1
ai:
	bA = m.G1
	bB = m.Env.PyImport_AddModuleRef(m, bA+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[29]))) = bB
	if bB == 0 {
		h = aY
		i = 1
		goto b
	}
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[30]))) = bD
	if bD == 0 {
		h = aY
		i = 1
		goto b
	}
	bE = 0
	aZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[29])))
	fK = m.Env.PyObject_SetAttrString(m, fI, aZ+80526, fJ)
	a = m.M
	if !(bE <= fK) {
		h = bE
		i = 1
		goto b
	}
	fL = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if a0&-65536 == 51314688 {
		goto aj
	}
	bF = 16
	*(*int32)(unsafe.Add(a, uint32(j+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(j+36))) = int32(uint32(a0)>>(uint(bF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a1 + 13969
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a1 + 43845
	bG = j + 48
	fM = m.Env.PyOS_snprintf(m, bG, int32(200), a1+65154, j+bF)
	a = m.M
	bH = 1
	a2 = 0
	fN = m.Env.PyErr_WarnEx(m, a2, bG, bH)
	a = m.M
	if fN < a2 {
		h = a2
		i = bH
		goto b
	}
aj:
	bI = 0
	fO = m.G1
	bJ = m.Env.PyTuple_New(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[31]))) = bJ
	if bJ == 0 {
		h = bI
		i = 1
		goto b
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, bL+100125, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[32]))) = bM
	if bM == 0 {
		h = bK
		i = 1
		goto b
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyUnicode_FromStringAndSize(m, bO+100125, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[33]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto b
	}
	a3 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, a3, int32(2757))
	a = m.M
	if x == a3 {
		h = a3
		i = 1
		goto b
	}
	ao = x + 16
	bQ = 0
	bR = bQ
	a4 = bQ
ak:
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+424560+a4))))
	aa = bR
	aL = fQ | 65280
	Q = a4 + 1
al:
	if aL&1 == 0 {
		goto am
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+424560+Q))))
	*(*uint8)(unsafe.Add(a, uint32(ao+aa))) = uint8(fS)
	bS = 1
	aN = aa + bS
	aO = Q + bS
an:
	if 2757 <= uint32(aN) {
		goto ao
	}
	if aL&512 == 0 {
		bR = aN
		a4 = aO
		goto ak
	}
	aa = aN
	aL = int32(uint32(aL) >> 1)
	Q = aO
	goto al
ao:
	if aO != 1835 {
		goto ap
	}
	a9 = 0
	aP = a9
	ba = a9
	bb = a9
aq:
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+423952+aP))))
	bW = fX & 127
	bX = 0
	aQ = m.Env.PyUnicode_DecodeUTF8(m, ao+ba, bW, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aQ
	if aQ == bX {
		aR = aQ
		goto s
	}
	if uint32(bb) < 29 {
		aR = aQ
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, j+48)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aR = fY
s:
	if aR != 0 {
		goto ar
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	h = 0
	i = 1
	goto b
am:
	bT = Q + 2
	fT = m.G1
	bU = fT + 424560 + Q
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	a5 = bV & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	if bV <= -1 {
		goto as
	}
	a6 = bT
	aM = ap
	a7 = a5
u:
	a8 = aM + 3
	if a8 == 0 {
		goto at
	}
	base.MemoryCopy(m, ao+aa, ao+(aa-(a7+aM))+-3, a8)
at:
	aN = a8 + aa
	aO = a6
	goto an
as:
	if !(base.I32_extend8_s(ap) < 0) {
		a6 = bT
		aM = ap & 31
		a7 = ap<<2&384 + a5
		goto u
	}
	fU = m.G1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+424560+Q+2))))
	a6 = Q + 3
	aM = fV
	a7 = ap<<7&16256 + a5
	goto u
v:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = fw
	i = fx
	goto b
ap:
	kE = m.G1
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	m.Env.PyErr_SetString(m, kG, kE+64376)
	a = m.M
	bs = 0
	bt = 1
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		h = bs
		i = bt
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		h = bs
		i = bt
		goto b
	}
	fw = bs
	fx = bt
	goto v
au:
	f0 = m.G1
	R = ao + b0
	b2 = m.Env.PyBytes_FromStringAndSize(m, R, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[34]))) = b2
	if b2 == 0 {
		goto h
	}
	f1 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, R+44, int32(393))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[35]))) = b3
	if b3 == 0 {
		goto h
	}
	f2 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, R+437, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[36]))) = b4
	if b4 == 0 {
		goto h
	}
	f3 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, R+499, int32(310))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[37]))) = b5
	if b5 == 0 {
		goto h
	}
	f4 = m.G1
	b6 = m.Env.PyBytes_FromStringAndSize(m, R+809, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[38]))) = b6
	if b6 == 0 {
		goto h
	}
	f5 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, R+822, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[39]))) = b7
	if b7 == 0 {
		goto h
	}
	f6 = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, R+834, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[40]))) = b8
	if b8 == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	bc = 188
av:
	aS = 0
	aT = 1
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+889492+bc)))
	f9 = m.Env.PyObject_Hash(m, f8)
	a = m.M
	if f9 == -1 {
		h = aS
		i = aT
		goto b
	}
	cb = bc + 4
	if cb != 812 {
		bc = cb
		goto av
	}
	ga = m.G1
	cc = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[41]))) = cc
	if cc == 0 {
		h = aS
		i = aT
		goto b
	}
	gb = m.G1
	cd = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[42]))) = cd
	if cd == 0 {
		h = aS
		i = aT
		goto b
	}
	gc = m.G1
	ce = m.Env.PyLong_FromLong(m, int32(600))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[43]))) = ce
	if ce == 0 {
		h = aS
		i = aT
		goto b
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		goto e
	}
	ge = m.G8
	*(*int32)(unsafe.Add(a, uint32(j))) = ge
	cf = 1
	aq = m.Env.PyTuple_Pack(m, cf, j)
	a = m.M
	if aq == 0 {
		goto aw
	}
	cg = m.G1
	ch = Fn6182(m, 0, cg+742128, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[44]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		bd = ch
		goto ax
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[44])))
	bd = gg
ax:
	if bd != 0 {
		ck = bd
		goto x
	}
aw:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto az
	}
	h = 1
	i = cf
	goto b
ar:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+889492+aP+188))) = aR
	b0 = ba + bW
	b1 = bb + 1
	if b1 != 149 {
		aP = aP + 4
		ba = b0
		bb = b1
		goto aq
	}
	goto au
h:
	bq = 0
	br = 1
	fs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fs {
		h = bq
		i = br
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ft
	if ft == 0 {
		fw = bq
		fx = br
		goto v
	}
	h = bq
	i = br
	goto b
e:
	fr = 1
	h = fr
	i = fr
	goto b
x:
	cl = m.G1
	cm = 0
	cn = Fn6182(m, ck, cl+742216, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[45]))) = cn
	if cn == cm {
		goto aA
	}
	co = m.G1
	cp = 0
	cq = Fn6182(m, cp, co+742236, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[46]))) = cq
	if cq != 0 {
		goto aB
	}
aA:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto e
	}
aB:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		goto e
	}
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto e
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[47])))
	if gp == 0 {
		goto aC
	}
	be = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[27])))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[48])))
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[49])))
	gt = m.Env.PyObject_SetAttr(m, gq, gr, gs)
	a = m.M
	if gt < 0 {
		goto e
	}
aC:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto e
	}
	gu = m.G1
	gv = m.Env.PyDict_GetItemString(m, bf, gu+13969)
	a = m.M
	if gv != 0 {
		goto aD
	}
	cr = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[27])))
	gx = m.Env.PyDict_SetItemString(m, bf, cr+13969, gw)
	a = m.M
	if gx < 0 {
		goto e
	}
aD:
	gy = Fn6183(m)
	a = m.M
	if gy < 0 {
		goto e
	}
	gz = Fn6184(m)
	a = m.M
	if gz < 0 {
		goto e
	}
	gA = Fn6185(m)
	a = m.M
	if gA < 0 {
		goto e
	}
	gB = Fn6186(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn6187(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn6188(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	S = 1
	gE = Fn6189(m)
	a = m.M
	if 0 <= gE {
		goto aE
	}
	h = S
	i = 1
	goto b
az:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[44])))
	ck = gj
	goto x
aE:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[50])))
	cs = 0
	ab = Fn6190(m, gG, cs, cs)
	a = m.M
	if ab == 0 {
		h = S
		i = 3
		goto b
	}
	ct = 0
	cu = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[28])))
	gI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[50])))
	gJ = m.Env.PyDict_SetItem(m, gH, gI, ab)
	a = m.M
	if ct <= gJ {
		goto aF
	}
	A = ab
	B = 3
	C = ct
f:
	l = A
	n = B
	o = C
	p = 0
c:
	g = l
	c = n
	d = 0
	e = o
	f = p
a:
	fj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if d == 0 {
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto i
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fn {
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fo
	if fo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		h = S
		i = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		h = S
		i = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		h = S
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = S
	i = c
	goto b
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	aU = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[51])))
	ac = Fn6190(m, gL, aU, aU)
	a = m.M
	if ac == 0 {
		h = S
		i = 4
		goto b
	}
	cx = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[28])))
	gN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[51])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, ac)
	a = m.M
	if !(0 <= gO) {
		A = ac
		B = 4
		C = aU
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	cA = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[53])))
	T = Fn6190(m, gQ, j+48, 1)
	a = m.M
	if T == 0 {
		h = 1
		i = 5
		goto b
	}
	cB = 5
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[52])))
	ad = Fn6191(m, T, cC)
	a = m.M
	if ad == 0 {
		A = T
		B = cB
		C = aU
		goto f
	}
	cD = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[28])))
	gU = m.Env.PyDict_SetItem(m, gT, cC, ad)
	a = m.M
	if !(cD <= gU) {
		g = T
		c = cB
		d = ad
		e = cD
		f = 0
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bg = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[56])))
	F = Fn6190(m, gX, j+48, 2)
	a = m.M
	if F == 0 {
		h = 1
		i = 7
		goto b
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[55])))
	aV = 7
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[54])))
	ae = Fn6191(m, F, cK)
	a = m.M
	if ae == 0 {
		s = F
		t = aV
		goto d
	}
	cL = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[28])))
	g0 = m.Env.PyDict_SetItem(m, gZ, cK, ae)
	a = m.M
	if cL <= g0 {
		goto aG
	}
	g = F
	c = aV
	d = ae
	e = cL
	f = 0
	goto a
d:
	A = s
	B = t
	C = 0
	goto f
aG:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	af = Fn6191(m, F, cJ)
	a = m.M
	if af == 0 {
		s = F
		t = aV
		goto d
	}
	cO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[28])))
	g3 = m.Env.PyDict_SetItem(m, g2, cJ, af)
	a = m.M
	if !(cO <= g3) {
		g = F
		c = aV
		d = af
		e = cO
		f = 0
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	bh = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[59])))
	G = Fn6190(m, g6, j+48, 2)
	a = m.M
	if G == 0 {
		h = 1
		i = 8
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58])))
	aW = 8
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[57])))
	ag = Fn6191(m, G, cV)
	a = m.M
	if ag == 0 {
		s = G
		t = aW
		goto d
	}
	cW = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[28])))
	g9 = m.Env.PyDict_SetItem(m, g8, cV, ag)
	a = m.M
	if !(cW <= g9) {
		g = G
		c = aW
		d = ag
		e = cW
		f = 0
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto G
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	ah = Fn6191(m, G, cU)
	a = m.M
	if ah == 0 {
		s = G
		t = aW
		goto d
	}
	cZ = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[28])))
	hc = m.Env.PyDict_SetItem(m, hb, cU, ah)
	a = m.M
	if !(cZ <= hc) {
		g = G
		c = aW
		d = ah
		e = cZ
		f = 0
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	ar = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = hf
	kR = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = kR
	hg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[64])))
	q = Fn6190(m, hg, j+48, 5)
	a = m.M
	if q == 0 {
		h = 1
		i = 9
		goto b
	}
	as = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	c6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	H = 9
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	ai = Fn6191(m, q, c8)
	a = m.M
	if ai == 0 {
		s = q
		t = H
		goto d
	}
	c9 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[28])))
	hj = m.Env.PyDict_SetItem(m, hi, c8, ai)
	a = m.M
	if !(c9 <= hj) {
		g = q
		c = H
		d = ai
		e = c9
		f = 0
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	aj = Fn6191(m, q, c7)
	a = m.M
	if aj == 0 {
		s = q
		t = H
		goto d
	}
	dc = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[28])))
	hm = m.Env.PyDict_SetItem(m, hl, c7, aj)
	a = m.M
	if !(dc <= hm) {
		g = q
		c = H
		d = aj
		e = dc
		f = 0
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto K
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	ak = Fn6191(m, q, c6)
	a = m.M
	if ak == 0 {
		s = q
		t = H
		goto d
	}
	df = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[28])))
	hp = m.Env.PyDict_SetItem(m, ho, c6, ak)
	a = m.M
	if !(df <= hp) {
		g = q
		c = H
		d = ak
		e = df
		f = 0
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	al = Fn6191(m, q, c5)
	a = m.M
	if al == 0 {
		s = q
		t = H
		goto d
	}
	di = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[28])))
	hs = m.Env.PyDict_SetItem(m, hr, c5, al)
	a = m.M
	if !(di <= hs) {
		g = q
		c = H
		d = al
		e = di
		f = 0
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	am = Fn6191(m, q, c4)
	a = m.M
	if am == 0 {
		s = q
		t = H
		goto d
	}
	dl = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[28])))
	hv = m.Env.PyDict_SetItem(m, hu, c4, am)
	a = m.M
	if !(dl <= hv) {
		g = q
		c = H
		d = am
		e = dl
		f = 0
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bi = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[28])))
	hx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
	hy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	hz = m.Env.PyDict_SetItem(m, hw, hx, hy)
	a = m.M
	if !(0 <= hz) {
		h = 1
		i = 11
		goto b
	}
	w = m.Env.PySet_New(m, int32(0))
	a = m.M
	if w == 0 {
		h = 1
		i = 12
		goto b
	}
	dq = 0
	at = 12
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[68])))
	hC = m.Env.PySet_Add(m, w, hB)
	a = m.M
	if hC < dq {
		A = w
		B = at
		C = dq
		goto f
	}
	dr = 0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[69])))
	hF = m.Env.PySet_Add(m, w, hE)
	a = m.M
	if hF < dr {
		A = w
		B = at
		C = dr
		goto f
	}
	ds = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[70])))
	hI = m.Env.PySet_Add(m, w, hH)
	a = m.M
	if hI < ds {
		A = w
		B = at
		C = ds
		goto f
	}
	dt = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[71])))
	hL = m.Env.PySet_Add(m, w, hK)
	a = m.M
	if hL < dt {
		A = w
		B = at
		C = dt
		goto f
	}
	bj = 0
	du = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[28])))
	hN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[72])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, w)
	a = m.M
	if hO < bj {
		A = w
		B = at
		C = bj
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dx = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[73])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[74])))
	b = Fn6192(m, hP, hQ)
	a = m.M
	if b == 0 {
		h = 1
		i = 15
		goto b
	}
	y = 16
	k = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if k == 0 {
		A = b
		B = y
		C = bj
		goto f
	}
	dy = 0
	dz = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[75])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[60])))
	hT = m.Env.PyDict_SetItem(m, k, hR, hS)
	a = m.M
	if !(dy <= hT) {
		g = b
		c = y
		d = k
		e = dy
		f = 0
		goto a
	}
	dA = 0
	dB = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[76])))
	hV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[77])))
	hW = m.Env.PyDict_SetItem(m, k, hU, hV)
	a = m.M
	if !(dA <= hW) {
		g = b
		c = y
		d = k
		e = dA
		f = 0
		goto a
	}
	dC = 0
	dD = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[78])))
	hY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[77])))
	hZ = m.Env.PyDict_SetItem(m, k, hX, hY)
	a = m.M
	if !(dC <= hZ) {
		g = b
		c = y
		d = k
		e = dC
		f = 0
		goto a
	}
	dE = 0
	dF = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[79])))
	h1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[77])))
	h2 = m.Env.PyDict_SetItem(m, k, h0, h1)
	a = m.M
	if !(dE <= h2) {
		g = b
		c = y
		d = k
		e = dE
		f = 0
		goto a
	}
	dG = 0
	dH = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[80])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[81])))
	h5 = m.Env.PyDict_SetItem(m, k, h3, h4)
	a = m.M
	if !(dG <= h5) {
		g = b
		c = y
		d = k
		e = dG
		f = 0
		goto a
	}
	dI = 0
	dJ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[82])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[83])))
	h8 = m.Env.PyDict_SetItem(m, k, h6, h7)
	a = m.M
	if !(dI <= h8) {
		g = b
		c = y
		d = k
		e = dI
		f = 0
		goto a
	}
	dK = 0
	dL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[84])))
	ia = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[81])))
	ib = m.Env.PyDict_SetItem(m, k, h9, ia)
	a = m.M
	if !(dK <= ib) {
		g = b
		c = y
		d = k
		e = dK
		f = 0
		goto a
	}
	dM = 0
	dN = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[85])))
	id = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[77])))
	ie = m.Env.PyDict_SetItem(m, k, ic, id)
	a = m.M
	if !(dM <= ie) {
		g = b
		c = y
		d = k
		e = dM
		f = 0
		goto a
	}
	dO = 0
	dP = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[86])))
	ih = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[87])))
	ii = m.Env.PyDict_SetItem(m, k, ig, ih)
	a = m.M
	if !(dO <= ii) {
		g = b
		c = y
		d = k
		e = dO
		f = 0
		goto a
	}
	dQ = 0
	dR = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[88])))
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[89])))
	il = m.Env.PyDict_SetItem(m, k, ij, ik)
	a = m.M
	if !(dQ <= il) {
		g = b
		c = y
		d = k
		e = dQ
		f = 0
		goto a
	}
	dS = 0
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[90])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[28])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[91])))
	I = Fn6193(m, au+742016, dS, im, in, io, ip)
	a = m.M
	if I == 0 {
		g = b
		c = y
		d = k
		e = dS
		f = 0
		goto a
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	ir = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = k
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	if av == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	is = *(*int32)(unsafe.Add(a, uint32(b)+4))
	it = m.G11
	iu = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[93])))
	if is != it {
		goto aI
	}
	iv = m.Env.PyDict_SetItem(m, b, dU, I)
	a = m.M
	dV = iv
aJ:
	dW = 0
	if dV < dW {
		l = b
		n = y
		o = dW
		p = I
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dX {
		goto Q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	if dY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	U = 77
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		s = b
		t = U
		goto d
	}
	dZ = 0
	d0 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[94])))
	iy = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[63])))
	iz = m.Env.PyDict_SetItem(m, u, ix, iy)
	a = m.M
	if iz < dZ {
		l = b
		n = U
		o = dZ
		p = u
		goto c
	}
	d1 = 0
	d2 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[95])))
	iB = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[62])))
	iC = m.Env.PyDict_SetItem(m, u, iA, iB)
	a = m.M
	if iC < d1 {
		l = b
		n = U
		o = d1
		p = u
		goto c
	}
	d3 = 0
	d4 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[96])))
	iE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[65])))
	iF = m.Env.PyDict_SetItem(m, u, iD, iE)
	a = m.M
	if iF < d3 {
		l = b
		n = U
		o = d3
		p = u
		goto c
	}
	bl = 0
	d5 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[88])))
	iH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[89])))
	iI = m.Env.PyDict_SetItem(m, u, iG, iH)
	a = m.M
	if iI < bl {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	aw = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[74])))
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[98])))
	J = Fn6193(m, aw+742032, 8, iJ, iK, iL, iM)
	a = m.M
	if J == 0 {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G11
	iQ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[99])))
	if iO != iP {
		goto aK
	}
	iR = m.Env.PyDict_SetItem(m, b, d6, J)
	a = m.M
	d7 = iR
aL:
	d8 = 0
	if d8 <= d7 {
		goto aM
	}
	g = b
	c = U
	d = J
	e = d8
	f = 0
	goto a
aI:
	iw = m.Env.PyObject_SetItem(m, b, dU, I)
	a = m.M
	dV = iw
	goto aJ
aK:
	iS = m.Env.PyObject_SetItem(m, b, d6, J)
	a = m.M
	d7 = iS
	goto aL
aM:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	ay = 93
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		s = b
		t = ay
		goto d
	}
	eb = 0
	ec = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[100])))
	iU = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[101])))
	iV = m.Env.PyDict_SetItem(m, D, iT, iU)
	a = m.M
	if !(eb <= iV) {
		g = b
		c = ay
		d = D
		e = eb
		f = 0
		goto a
	}
	ed = 0
	ee = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[88])))
	iX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[81])))
	iY = m.Env.PyDict_SetItem(m, D, iW, iX)
	a = m.M
	if !(ed <= iY) {
		g = b
		c = ay
		d = D
		e = ed
		f = 0
		goto a
	}
	ef = 0
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[102])))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[74])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[103])))
	K = Fn6193(m, az+742048, ef, iZ, i0, i1, i2)
	a = m.M
	if K == 0 {
		g = b
		c = ay
		d = D
		e = ef
		f = 0
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = D
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G11
	i6 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[104])))
	if i4 != i5 {
		goto aN
	}
	i7 = m.Env.PyDict_SetItem(m, b, eg, K)
	a = m.M
	eh = i7
aO:
	ei = 0
	if eh < ei {
		l = b
		n = ay
		o = ei
		p = K
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	aB = 102
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		s = b
		t = aB
		goto d
	}
	el = 0
	em = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[105])))
	ja = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[54])))
	jb = m.Env.PyDict_SetItem(m, E, i9, ja)
	a = m.M
	if jb < el {
		l = b
		n = aB
		o = el
		p = E
		goto c
	}
	en = 0
	eo = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[88])))
	jd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[58])))
	je = m.Env.PyDict_SetItem(m, E, jc, jd)
	a = m.M
	if je < en {
		l = b
		n = aB
		o = en
		p = E
		goto c
	}
	bm = 0
	aC = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[106])))
	jg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[74])))
	jh = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[28])))
	ji = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[107])))
	L = Fn6193(m, aC+742064, bm, jf, jg, jh, ji)
	a = m.M
	if L == bm {
		l = b
		n = aB
		o = bm
		p = E
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G11
	jm = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[108])))
	if jk != jl {
		goto aP
	}
	jn = m.Env.PyDict_SetItem(m, b, ep, L)
	a = m.M
	eq = jn
aQ:
	er = 0
	if er <= eq {
		goto aR
	}
	g = b
	c = aB
	d = L
	e = er
	f = 0
	goto a
aN:
	i8 = m.Env.PyObject_SetItem(m, b, eg, K)
	a = m.M
	eh = i8
	goto aO
aP:
	jo = m.Env.PyObject_SetItem(m, b, ep, L)
	a = m.M
	eq = jo
	goto aQ
aR:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	P = 147
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		s = b
		t = P
		goto d
	}
	eu = 0
	ev = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[94])))
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[63])))
	jr = m.Env.PyDict_SetItem(m, r, jp, jq)
	a = m.M
	if !(eu <= jr) {
		g = b
		c = P
		d = r
		e = eu
		f = 0
		goto a
	}
	ew = 0
	ex = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[95])))
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[62])))
	ju = m.Env.PyDict_SetItem(m, r, js, jt)
	a = m.M
	if !(ew <= ju) {
		g = b
		c = P
		d = r
		e = ew
		f = 0
		goto a
	}
	ey = 0
	ez = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[96])))
	jw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[65])))
	jx = m.Env.PyDict_SetItem(m, r, jv, jw)
	a = m.M
	if !(ey <= jx) {
		g = b
		c = P
		d = r
		e = ey
		f = 0
		goto a
	}
	eA = 0
	eB = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[105])))
	jz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[54])))
	jA = m.Env.PyDict_SetItem(m, r, jy, jz)
	a = m.M
	if !(eA <= jA) {
		g = b
		c = P
		d = r
		e = eA
		f = 0
		goto a
	}
	bn = 0
	eC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[88])))
	jC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[89])))
	jD = m.Env.PyDict_SetItem(m, r, jB, jC)
	a = m.M
	if !(bn <= jD) {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	aE = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[109])))
	jF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[74])))
	jG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28])))
	jH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[110])))
	N = Fn6193(m, aE+742080, 8, jE, jF, jG, jH)
	a = m.M
	if N == 0 {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G11
	jL = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[111])))
	if jJ != jK {
		goto aS
	}
	jM = m.Env.PyDict_SetItem(m, b, eD, N)
	a = m.M
	eE = jM
aT:
	eF = 0
	if eE < eF {
		l = b
		n = P
		o = eF
		p = N
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	V = 151
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		s = b
		t = V
		goto d
	}
	eI = 0
	eJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[112])))
	jP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[61])))
	jQ = m.Env.PyDict_SetItem(m, v, jO, jP)
	a = m.M
	if jQ < eI {
		l = b
		n = V
		o = eI
		p = v
		goto c
	}
	eK = 0
	eL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[96])))
	jS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[65])))
	jT = m.Env.PyDict_SetItem(m, v, jR, jS)
	a = m.M
	if jT < eK {
		l = b
		n = V
		o = eK
		p = v
		goto c
	}
	eM = 0
	eN = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[105])))
	jV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[54])))
	jW = m.Env.PyDict_SetItem(m, v, jU, jV)
	a = m.M
	if jW < eM {
		l = b
		n = V
		o = eM
		p = v
		goto c
	}
	bo = 0
	eO = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[88])))
	jY = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[89])))
	jZ = m.Env.PyDict_SetItem(m, v, jX, jY)
	a = m.M
	if jZ < bo {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	aG = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[113])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[114])))
	O = Fn6193(m, aG+742096, 8, j0, j1, j2, j3)
	a = m.M
	if O == 0 {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	j4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = v
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	if aH == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j6 = m.G11
	j7 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[96])))
	if j5 != j6 {
		goto aU
	}
	j8 = m.Env.PyDict_SetItem(m, b, eP, O)
	a = m.M
	eQ = j8
aV:
	eR = 0
	if eR <= eQ {
		goto aW
	}
	g = b
	c = V
	d = O
	e = eR
	f = 0
	goto a
aS:
	jN = m.Env.PyObject_SetItem(m, b, eD, N)
	a = m.M
	eE = jN
	goto aT
aU:
	j9 = m.Env.PyObject_SetItem(m, b, eP, O)
	a = m.M
	eQ = j9
	goto aV
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	W = 174
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		s = b
		t = W
		goto d
	}
	eU = 0
	eV = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[115])))
	kb = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[55])))
	kc = m.Env.PyDict_SetItem(m, z, ka, kb)
	a = m.M
	if kc < eU {
		l = b
		n = W
		o = z
		p = eU
		goto c
	}
	eW = 0
	eX = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[100])))
	ke = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[101])))
	kf = m.Env.PyDict_SetItem(m, z, kd, ke)
	a = m.M
	if kf < eW {
		l = b
		n = W
		o = z
		p = eW
		goto c
	}
	bp = 0
	eY = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[88])))
	kh = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[89])))
	ki = m.Env.PyDict_SetItem(m, z, kg, kh)
	a = m.M
	if ki < bp {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	aI = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[116])))
	kk = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[74])))
	kl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[28])))
	km = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[117])))
	X = Fn6193(m, aI+742112, 1, kj, kk, kl, km)
	a = m.M
	if X == 0 {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	kn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = z
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eZ
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = X
	Y = Fn6194(m, kp, j+52, -2147483647)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if Y == 0 {
		A = b
		B = W
		C = eZ
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G11
	ks = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[119])))
	if kq != kr {
		goto aX
	}
	kt = m.Env.PyDict_SetItem(m, b, e2, Y)
	a = m.M
	e3 = kt
aY:
	e4 = 0
	if e4 <= e3 {
		goto aZ
	}
	g = b
	c = W
	d = Y
	e = e4
	f = 0
	goto a
aX:
	ku = m.Env.PyObject_SetItem(m, b, e2, Y)
	a = m.M
	e3 = ku
	goto aY
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	e7 = 15
	e8 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[73])))
	kw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[31])))
	Z = Fn6195(m, kv, kw, b)
	a = m.M
	if Z == 0 {
		s = b
		t = e7
		goto d
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	e9 = 0
	fa = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[28])))
	kz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[73])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, Z)
	a = m.M
	if !(e9 <= kA) {
		g = b
		c = e7
		d = Z
		e = e9
		f = 0
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fb {
		goto Y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fc
	if fc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	ff = 0
	fg = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[28])))
	kC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[120])))
	kD = m.Env.PyDict_SetItem(m, kB, kC, an)
	a = m.M
	if !(ff <= kD) {
		A = an
		B = 1
		C = ff
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
ae:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		goto g
	}
	kM = m.G1
	kN = m.G3
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+13964)
	a = m.M
	goto g
ag:
	fC = 0
	goto ah
}
func Fn7605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, fY, b, R, aH, aI, bF, aJ, bG, aK, bH, aL, bI, aM, bJ, aN int32
	var bK, aO, bL, aP, bM, aQ, bN, aR, bO, aS, bP, fZ, f0, f1, f2, aT int32
	var bQ, f3, f4, bR, f5, f6, f7, f8, bS, f9, ga, gb, gc, aU, bT, gd int32
	var ge, bU, gf, gg, gh, gi, bV, gj, gk, gl, gm, bW, gn, gp, bX, gq int32
	var aq, bY, ar, bZ, gr, b0, gs, b1, as, gt, aV, gu, aW, b2, aX, b3 int32
	var aY, b4, aZ, b5, a0, b6, a1, b7, a2, b8, a3, b9, a4, ca, a5, cb int32
	var a6, cc, gv, gw, a7, cd, gx, gy, ce, gz, gA, gB, gC, cf, gD, gE int32
	var gF, gG, a8, cg, gH, gI, ch, gJ, gK, gL, gM, ci, gN, gO, gP, gQ int32
	var cj, gR, gS, ck, gT, at, cl, a9, cm, gU, cn, gV, co, ab, gW, cp int32
	var cq, gX, gY, gZ, o, r, cr, ac, ad, cs, ct, au, cu, g0, d, ba int32
	var g1, bb, g2, ae, cv, cw, g3, g4, g5, cx, s, g6, cy, g7, cz, g8 int32
	var g9, p, bc, cA, cB, cC, cD, ha, hb, c, cE, bd, cF, cG, cH, cI int32
	var hc, hd, cJ, cK, cL, cM, he, hf, hg, hh, x, cN, hi, hj, hk, cO int32
	var cP, hl, cQ, hm, be, hn, af, cR, cS, ho, hp, hq, cT, H, cU, cV int32
	var cW, cX, hr, bf, hs, ag, cY, cZ, ht, hu, hv, c0, t, hw, hx, bg int32
	var bh, c1, c2, c3, c4, c5, S, c6, I, hy, hz, J, c7, K, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, hA, hB, hC, hD, y int32
	var dl, dm, hE, hF, hG, dn, do, dp, dq, dr, ds, dt, du, hH, hI, hJ int32
	var hK, z, dv, hL, hM, hN, dw, dx, dy, hO, dz, dA, dB, dC, hP, hQ int32
	var hR, hS, A, dD, hT, hU, hV, dE, dF, hW, dG, dH, dI, dJ, hX, hY int32
	var hZ, h0, B, dK, h1, h2, h3, dL, dM, h4, h5, h6, h7, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, h8, h9, ia, ib, C, dV, ic, id, ie, ig, dW int32
	var dX, ih, ii, ij, ik, dY, dZ, d0, d1, d2, d3, d4, il, im, in, io int32
	var D, d5, ip, iq, ir, is, d6, d7, it, iu, iv, d8, bi, iw, ix, i int32
	var d9, ea, eb, bj, iy, iz, ec, ed, iA, iB, ee, ef, iC, iD, eg, eh int32
	var ei, iE, iF, ej, iG, iH, ek, el, em, en, eo, ep, eq, iI, iJ, iK int32
	var iL, E, er, iM, iN, iO, es, et, iP, iQ, iR, iS, eu, ev, ew, ex int32
	var iT, bk, iU, ah, ey, ez, iV, iW, iX, eA, u, iY, eB, iZ, eC, i0 int32
	var i1, F, eD, eE, eF, bl, i2, i3, v, i4, i5, i6, i7, i8, bm, eG int32
	var eH, eI, eJ, eK, bn, i9, ja, av, jb, jc, ai, aj, eL, eM, eN, eO int32
	var eP, eQ, jd, je, jf, jg, G, eR, jh, ji, jj, jk, eS, eT, eU, eV int32
	var jl, L, eW, jm, jn, q, eX, eY, eZ, e0, e1, e2, bo, jo, jp, h int32
	var e3, bp, e4, e5, e6, jq, e7, jr, e8, js, jt, g, e9, fa, ju, jv int32
	var bq, br, fb, fc, fd, j, jw, bs, fe, jx, jy, ff, jz, jA, fg, aw int32
	var fh, jB, jC, jD, jE, ax, fi, fj, fk, fl, fm, fn, fo, fp, fq, bt int32
	var bu, bv, fr, e, f, fs, k, l, n, T, U, V, W, bw, ft, fu int32
	var ak, al, am, an, fv, fw, fx, fy, fz, fA, fB, fC, fD, ay, bx, by int32
	var bz, bA, fE, fF, az, aA, aB, aC, aD, fG, fH, N, O, X, w, fI int32
	var fJ, fK, bB, Y, Z, aa, fL, fM, P, Q, fN, fO, ao, bC, aE, fP int32
	var fQ, fR, fS, aF, jF, jG, jH, bD, aG, fT, fU, fV, fW, fX int32
	var ap, jI, jJ, jK, jL, jM, jN int64
	_, _, _ = gW, gZ, jH
	bE = 0
	fY = m.G0
	b = fY - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	R = m.G1
	jI = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jN
	if l3 == bE {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto r
	}
	if aH == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 58662
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 20997
	gW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a1
	}
	cp = ab + 4790
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto a3
	}
	cq = 11
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ab+99579, b)
	a = m.M
r:
	bD = 0
a5:
	aG = *(*int32)(unsafe.Add(a, uint32(b+112+bD)))
	if aG == 0 {
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		goto s
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	fV = bD + 4
	if fV != 44 {
		bD = fV
		goto a5
	}
	fW = m.G1
	Fn7374(m, fW+58633, 92, fW+1651)
	a = m.M
	fX = 0
a6:
	m.G0 = b + 160
	return fX
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 58662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 20997
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, aF+99579, b+32)
	a = m.M
	goto r
d:
	cr = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+132))
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[130])))
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bb, g2)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		s = ae
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	s = ae
P:
	g6 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[132])))
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if cz == 0 {
		goto a8
	}
	g8 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, s, cy)
	a = m.M
	p = g8
a9:
	if p != 0 {
		goto ba
	}
	bc = 0
	az = s
	aA = bc
	aB = bc
	aC = 105
	aD = bc
bb:
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fG {
		N = aA
		O = aB
		X = aC
		w = aD
		goto e
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fH
	if fH != 0 {
		N = aA
		O = aB
		X = aC
		w = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	N = aA
	O = aB
	X = aC
	w = aD
e:
	if w == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	fK = m.G1
	Fn7374(m, fK+58633, X, fK+1651)
	a = m.M
	bB = 0
	if N == bB {
		P = O
		Q = bB
		goto u
	}
	Y = N
	Z = O
	aa = bB
v:
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fL {
		P = Z
		Q = aa
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fM
	if fM != 0 {
		P = Z
		Q = aa
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = Z
	Q = aa
u:
	if P == 0 {
		ao = Q
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fN {
		ao = Q
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fO
	if fO != 0 {
		ao = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ao = Q
g:
	bC = 0
bc:
	aE = *(*int32)(unsafe.Add(a, uint32(b+112+bC)))
	if aE == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	fR = bC + 4
	if fR != 44 {
		bC = fR
		goto bc
	}
	fX = ao
	goto a6
C:
	switch l2 + -2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto bd
	default:
		goto a0
	}
D:
	fZ = m.G1
	f0 = Fn7584(m, l3, l1+l2<<2, b+64, b+112, l2, aH, fZ+58662)
	a = m.M
	if f0 < 0 {
		goto r
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f1 != 0 {
		goto be
	}
	f2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[127])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
be:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f3 != 0 {
		goto bg
	}
	f4 = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < bR {
		goto bh
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = bR + 1
bh:
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
bg:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if f7 != 0 {
		goto bi
	}
	f8 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < bS {
		goto bj
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = bS + 1
bj:
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ga
bi:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gb != 0 {
		goto bk
	}
	gc = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[128])))
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bT {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bT + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gd != 0 {
		goto bm
	}
	ge = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bU {
		goto bn
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = bU + 1
bn:
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gg
bm:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gh != 0 {
		goto bo
	}
	gi = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < bV {
		goto bp
	}
	gj = m.G10
	*(*int32)(unsafe.Add(a, uint32(gj))) = bV + 1
bp:
	gk = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gk
bo:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gl != 0 {
		goto bq
	}
	gm = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bW {
		goto br
	}
	gn = m.G10
	*(*int32)(unsafe.Add(a, uint32(gn))) = bW + 1
br:
	gp = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gp
bq:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bX != 0 {
		ar = bX
		goto bs
	}
	gq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[129])))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ar = aq
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bZ != 0 {
		as = bZ
		goto bu
	}
	gr = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < b0 {
		goto bv
	}
	gs = m.G10
	*(*int32)(unsafe.Add(a, uint32(gs))) = b0 + 1
bv:
	b1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	as = b1
bu:
	if 1 < uint32(l2) {
		o = ar
		r = as
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gt == 0 {
		fS = l2
		goto O
	}
	aV = l2 + 1
	if aV == 2 {
		o = ar
		r = as
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+112+aV<<2)))
	if gu == 0 {
		fS = aV
		goto O
	}
	o = ar
	r = as
	goto d
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	goto D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	goto E
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	goto G
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	goto H
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bK {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bK + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	goto I
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bJ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bJ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	goto J
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	goto K
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	goto L
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bG + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	goto M
aZ:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bF + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	goto N
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cb {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cb + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cc + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	gv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gv != 0 {
		goto bJ
	}
	gw = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[127])))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cd + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
bJ:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gx != 0 {
		goto bL
	}
	gy = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ce {
		goto bM
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = ce + 1
bM:
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gA
bL:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gB != 0 {
		goto bN
	}
	gC = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cf {
		goto bO
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cf + 1
bO:
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gF != 0 {
		goto bP
	}
	gG = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[128])))
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cg {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
bP:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gH != 0 {
		goto bR
	}
	gI = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < ch {
		goto bS
	}
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gJ))) = ch + 1
bS:
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gK
bR:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gL != 0 {
		goto bT
	}
	gM = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < ci {
		goto bU
	}
	gN = m.G10
	*(*int32)(unsafe.Add(a, uint32(gN))) = ci + 1
bU:
	gO = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gO
bT:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gP != 0 {
		goto bV
	}
	gQ = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cj {
		goto bW
	}
	gR = m.G10
	*(*int32)(unsafe.Add(a, uint32(gR))) = cj + 1
bW:
	gS = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gS
bV:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		a9 = ck
		goto bX
	}
	gT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[129])))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cl + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	a9 = at
bX:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		o = a9
		r = cm
		goto d
	}
	gU = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cn {
		goto bZ
	}
	gV = m.G10
	*(*int32)(unsafe.Add(a, uint32(gV))) = cn + 1
bZ:
	co = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	o = a9
	r = co
	goto d
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ca {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ca + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	goto Q
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	goto R
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b8 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b8 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	goto S
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b7 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a1
	goto T
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b6 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b6 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	goto U
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b5 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b4 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b3 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b3 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto X
bd:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b2 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto Y
a1:
	cp = ab + 5543
	goto a2
a3:
	cq = 2
	goto a4
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fE {
		goto aa
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF
	if fF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aa:
	if bx == 0 {
		N = c
		O = by
		X = bz
		w = bA
		goto e
	}
	az = bx
	aA = c
	aB = by
	aC = bz
	aD = bA
	goto bb
ab:
	ay = fz
	bx = fA
	by = fB
	bz = fC
	bA = fD
	goto Z
ac:
	fz = fv
	fA = 0
	fB = fw
	fC = fx
	fD = fy
	goto ab
h:
	if ak != 0 {
		fv = ak
		fw = al
		fx = am
		fy = an
		goto ac
	}
	N = c
	O = al
	X = am
	w = an
	goto e
i:
	bw = 0
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ft {
		ak = U
		al = V
		am = W
		an = bw
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fu
	if fu != 0 {
		ak = U
		al = V
		am = W
		an = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ak = U
	al = V
	am = W
	an = bw
	goto h
b:
	T = k
	U = l
	V = 0
	W = n
	goto i
a:
	fs = m.G1
	Fn7374(m, fs+58633, e, fs+1651)
	a = m.M
	Y = c
	Z = f
	aa = cI
	goto v
ad:
	e = 110
	f = 0
	goto a
ae:
	e = 111
	f = 0
	goto a
af:
	if dQ == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if dT == 0 {
		goto ag
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto ag
	}
	h8 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	C = h8
ah:
	if C != 0 {
		goto b9
	}
	e = 119
	f = 0
	goto a
x:
	dP = m.G1
	Fn7374(m, dP+58633, 105, dP+1651)
	a = m.M
	ao = 0
	goto g
a7:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto ca
	}
	g3 = m.G18
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, cw, g4)
	a = m.M
	if g5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	cx = Fn7381(m, bb)
	a = m.M
	if cx == 0 {
		goto x
	}
	s = cx
	goto P
a8:
	g9 = m.Env.PyObject_GetAttr(m, s, cy)
	a = m.M
	p = g9
	goto a9
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto ai
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cC + 1
cb:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = m.Env.PyObject_VectorcallMethod(m, hb, b+64, int32(-2147483647), cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cE {
		goto y
	}
	bd = cE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		cG = bd
		goto cc
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF
cc:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if c == 0 {
		goto x
	}
	cI = 0
	hc = m.Env.PyObject_SetItem(m, c, d, g0)
	a = m.M
	if !(cI <= hc) {
		e = 106
		f = 0
		goto a
	}
	hd = m.G5
	if cu == hd {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if cL == 0 {
		goto aj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM == 0 {
		goto aj
	}
	he = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	x = he
ak:
	if x != 0 {
		goto cd
	}
	e = 108
	f = 0
	goto a
k:
	hl = m.G5
	if au == hl {
		goto c
	}
	cQ = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[130])))
	be = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hm, be, hn)
	a = m.M
	if af == 0 {
		goto ce
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		H = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	H = af
al:
	cU = m.Env.PyObject_IsInstance(m, au, H)
	a = m.M
	if cU != -1 {
		goto cf
	}
	k = H
	l = 0
	n = 110
	goto b
aj:
	if cK == 0 {
		goto cg
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if hf != 0 {
		hg = Fn7382(m, c, d)
		a = m.M
		x = hg
		goto ak
	}
cg:
	hh = Fn7383(m, c, d)
	a = m.M
	x = hh
	goto ak
cd:
	cN = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[135])))
	hk = m.Env.PyObject_SetItem(m, x, hj, cu)
	a = m.M
	if !(cN <= hk) {
		k = x
		l = cN
		n = 108
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto k
c:
	hO = m.G5
	if ct == hO {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dB == 0 {
		goto am
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto am
	}
	hP = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	A = hP
an:
	if A != 0 {
		goto ch
	}
	e = 115
	f = 0
	goto a
ce:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ci
	}
	ho = m.G18
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cS, hp)
	a = m.M
	if hq == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cT = Fn7381(m, be)
	a = m.M
	if cT == 0 {
		goto ad
	}
	H = cT
	goto al
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	if cU == 0 {
		goto cj
	}
	cX = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[130])))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[136])))
	hs = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bf, hs)
	a = m.M
	if ag == 0 {
		goto ck
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		t = ag
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY + 1
	t = ag
ap:
	hw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hx = m.G23
	if hw == hx {
		goto cl
	}
	c5 = b + 68
	S = t
	c6 = -2147483647
	I = 0
cm:
	hy = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	hz = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[137])))
	if J == 0 {
		df = S
		dg = I
		goto cn
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c7 + 1
co:
	K = m.Env.PyObject_Vectorcall(m, S, c5, c6, J)
	a = m.M
	if I == 0 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto ar
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	if K != 0 {
		goto cp
	}
	de = 0
	df = de
	dg = de
cn:
	ak = df
	al = 0
	am = 111
	an = dg
	goto h
as:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto c
cj:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	if dt == 0 {
		goto at
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == 0 {
		goto at
	}
	hH = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = hH
au:
	if z != 0 {
		goto cq
	}
	e = 113
	f = 0
	goto a
ck:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto cr
	}
	ht = m.G18
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cZ, hu)
	a = m.M
	if hv == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	c0 = Fn7381(m, bf)
	a = m.M
	if c0 == 0 {
		goto ae
	}
	t = c0
	goto ap
cl:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
cs:
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
ct:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto av
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	c5 = b + 64
	S = bg
	c6 = 2
	I = bh
	goto cm
cp:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto aw
	}
	hA = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	y = hA
ax:
	dl = 111
	if y != 0 {
		goto cu
	}
	k = K
	l = 0
	n = dl
	goto b
aw:
	if di == 0 {
		goto cv
	}
	hB = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hB != 0 {
		hC = Fn7382(m, c, d)
		a = m.M
		y = hC
		goto ax
	}
cv:
	hD = Fn7383(m, c, d)
	a = m.M
	y = hD
	goto ax
cu:
	dm = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[138])))
	hG = m.Env.PyObject_SetItem(m, y, hF, K)
	a = m.M
	if hG < dm {
		T = K
		U = y
		V = dm
		W = dl
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto ay
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq == 0 {
		dy = K
		goto as
	}
	goto c
at:
	if ds == 0 {
		goto cw
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if hI != 0 {
		hJ = Fn7382(m, c, d)
		a = m.M
		z = hJ
		goto au
	}
cw:
	hK = Fn7383(m, c, d)
	a = m.M
	z = hK
	goto au
cq:
	dv = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[138])))
	hN = m.Env.PyObject_SetItem(m, z, hM, au)
	a = m.M
	if !(dv <= hN) {
		k = z
		l = dv
		n = 113
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto c
	}
	dy = z
	goto as
l:
	hW = m.G5
	if cs == hW {
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto az
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto az
	}
	hX = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = hX
aA:
	if B != 0 {
		goto cx
	}
	e = 117
	f = 0
	goto a
am:
	if dA == 0 {
		goto cy
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if hQ != 0 {
		hR = Fn7382(m, c, d)
		a = m.M
		A = hR
		goto an
	}
cy:
	hS = Fn7383(m, c, d)
	a = m.M
	A = hS
	goto an
ch:
	dD = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[139])))
	hV = m.Env.PyObject_SetItem(m, A, hU, ct)
	a = m.M
	if !(dD <= hV) {
		k = A
		l = dD
		n = 115
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto l
m:
	h4 = m.G9
	if ad == h4 {
		goto aB
	}
	h5 = m.G10
	if ad == h5 {
		goto aB
	}
	h6 = m.G5
	if ad != h6 {
		goto cz
	}
aB:
	h7 = m.G9
	dQ = base.B2i32(ad == h7)
	goto af
az:
	if dH == 0 {
		goto cA
	}
	hY = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if hY != 0 {
		hZ = Fn7382(m, c, d)
		a = m.M
		B = hZ
		goto aA
	}
cA:
	h0 = Fn7383(m, c, d)
	a = m.M
	B = h0
	goto aA
cx:
	dK = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[140])))
	h3 = m.Env.PyObject_SetItem(m, B, h2, cs)
	a = m.M
	if !(dK <= h3) {
		k = B
		l = dK
		n = 117
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto m
cz:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if dN <= dO {
		dQ = dO
		goto af
	}
	e = 118
	f = dN
	goto a
j:
	ih = m.G9
	if ac == ih {
		goto aC
	}
	ii = m.G10
	if ac == ii {
		goto aC
	}
	ij = m.G5
	if ac != ij {
		goto cB
	}
aC:
	ik = m.G9
	d0 = base.B2i32(ac == ik)
cC:
	if d0 == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto aD
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto aD
	}
	il = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	D = il
aE:
	if D != 0 {
		goto cD
	}
	e = 121
	f = 0
	goto a
ag:
	if dS == 0 {
		goto cE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if h9 != 0 {
		ia = Fn7382(m, c, d)
		a = m.M
		C = ia
		goto ah
	}
cE:
	ib = Fn7383(m, c, d)
	a = m.M
	C = ib
	goto ah
b9:
	dV = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[141])))
	ie = m.G9
	ig = m.Env.PyObject_SetItem(m, C, id, ie)
	a = m.M
	if !(dV <= ig) {
		k = C
		l = dV
		n = 119
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto j
cB:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto cC
	}
	e = 120
	f = dY
	goto a
n:
	it = m.G5
	if o == it {
		goto o
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[142])))
	if iv == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d8 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d8 + 1
cF:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	i = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483647), bi)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if i == 0 {
		ek = bi
		goto cG
	}
	eb = 0
	bj = 123
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[144])))
	ec = Fn7606(m, i, iz)
	a = m.M
	if ec < eb {
		k = i
		l = eb
		n = bj
		goto b
	}
	if ec != 0 {
		goto aG
	}
	ed = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[129])))
	ee = Fn7606(m, i, iB)
	a = m.M
	if ee < ed {
		k = i
		l = ed
		n = bj
		goto b
	}
	if ee != 0 {
		goto aG
	}
	ef = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[145])))
	eg = Fn7606(m, i, iD)
	a = m.M
	if eg < ef {
		k = i
		l = ef
		n = bj
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aH
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if eg != 0 {
		goto f
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[146])))
	ej = 0
	iG = m.G37
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	Fn7410(m, iH, iF, ej)
	a = m.M
	ek = ej
cG:
	e = 123
	f = ek
	goto a
aD:
	if d2 == 0 {
		goto cH
	}
	im = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if im != 0 {
		in = Fn7382(m, c, d)
		a = m.M
		D = in
		goto aE
	}
cH:
	io = Fn7383(m, c, d)
	a = m.M
	D = io
	goto aE
cD:
	d5 = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[147])))
	ir = m.G9
	is = m.Env.PyObject_SetItem(m, D, iq, ir)
	a = m.M
	if !(d5 <= is) {
		k = D
		l = d5
		n = 121
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto n
o:
	iP = m.G9
	if r == iP {
		goto aI
	}
	iQ = m.G10
	if r == iQ {
		goto aI
	}
	iR = m.G5
	if r != iR {
		goto cI
	}
aI:
	iS = m.G9
	ew = base.B2i32(r == iS)
cJ:
	if ew == 0 {
		goto p
	}
	ex = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[130])))
	bk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[148])))
	iU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, iT, bk, iU)
	a = m.M
	if ah == 0 {
		goto cK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ey {
		u = ah
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ey + 1
	u = ah
aJ:
	iY = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[149])))
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eC == 0 {
		goto cL
	}
	i0 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	F = i0
cM:
	if F != 0 {
		goto cN
	}
	k = u
	l = 0
	n = 130
	goto b
f:
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(en)+56))
	if ep == 0 {
		goto aK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if eq == 0 {
		goto aK
	}
	iI = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	E = iI
aL:
	if E != 0 {
		goto cO
	}
	e = 128
	f = 0
	goto a
aG:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
aK:
	if eo == 0 {
		goto cP
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if iJ != 0 {
		iK = Fn7382(m, c, d)
		a = m.M
		E = iK
		goto aL
	}
cP:
	iL = Fn7383(m, c, d)
	a = m.M
	E = iL
	goto aL
cO:
	er = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[150])))
	iO = m.Env.PyObject_SetItem(m, E, iN, o)
	a = m.M
	if !(er <= iO) {
		k = E
		l = er
		n = 128
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto o
cI:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cJ
	}
	e = 129
	f = eu
	goto a
aM:
	e = 130
	f = 0
	goto a
A:
	fr = 0
	ay = bt
	bx = bu
	by = fr
	bz = bv
	bA = fr
	goto Z
p:
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eV = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	L = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[151])))
	if L == 0 {
		e1 = c
		goto cR
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eW + 1
cS:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[152])))
	q = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483647), L)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aN
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto aO
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	if q != 0 {
		goto cT
	}
	e1 = 0
cR:
	N = c
	O = 0
	X = 134
	w = e1
	goto e
cK:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cU
	}
	iV = m.G18
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, ez, iW)
	a = m.M
	if iX == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eA = Fn7381(m, bk)
	a = m.M
	if eA == 0 {
		goto aM
	}
	u = eA
	goto aJ
cL:
	i1 = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	F = i1
	goto cM
cN:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto aP
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	eF = 130
	bl = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[153])))
	v = m.Env.PyObject_RichCompare(m, F, i3, bl)
	a = m.M
	if v == bl {
		bt = F
		bu = bl
		bv = eF
		goto A
	}
	i4 = m.G9
	if v == i4 {
		goto aQ
	}
	i5 = m.G10
	if v == i5 {
		goto aQ
	}
	i6 = m.G5
	if v != i6 {
		goto cV
	}
aQ:
	i7 = m.G9
	bm = base.B2i32(v == i7)
cW:
	eG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eG {
		goto aR
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eH
	if eH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	eI = 0
	if bm < eI {
		bt = F
		bu = eI
		bv = eF
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto aS
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	if bm == 0 {
		goto cX
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ja
	av = 131
	jb = m.G26
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ai = Fn7365(m, jc, b+68, -2147483647)
	a = m.M
	if ai == bn {
		e = av
		f = bn
		goto a
	}
	aj = 0
	Fn7410(m, ai, aj, aj)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eL {
		e = av
		f = aj
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		e = av
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = av
	f = aj
	goto a
cV:
	i8 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bm = i8
	goto cW
cX:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+56))
	if eP == 0 {
		goto aT
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if eQ == 0 {
		goto aT
	}
	jd = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	G = jd
aU:
	if G != 0 {
		goto cY
	}
	e = 132
	f = 0
	goto a
aT:
	if eO == 0 {
		goto cZ
	}
	je = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	if je != 0 {
		jf = Fn7382(m, c, d)
		a = m.M
		G = jf
		goto aU
	}
cZ:
	jg = Fn7383(m, c, d)
	a = m.M
	G = jg
	goto aU
cY:
	eR = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[155])))
	jj = m.G9
	jk = m.Env.PyObject_SetItem(m, G, ji, jj)
	a = m.M
	if !(eR <= jk) {
		bt = G
		bu = eR
		bv = 132
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto p
cT:
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e2 + 1
c0:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = m.Env.PyObject_VectorcallMethod(m, jp, b+64, int32(-2147483647), bo)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto B
	}
	bp = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		e5 = bp
		goto c1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e4 {
		goto B
	}
	e5 = e4
c1:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e6
	if e6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if h == 0 {
		e = 134
		f = bo
		goto a
	}
	jq = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[157])))
	jr = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if e8 == 0 {
		goto c2
	}
	js = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ba, e7)
	a = m.M
	g = js
c3:
	if g != 0 {
		goto c4
	}
	e = 135
	f = h
	goto a
c2:
	jt = m.Env.PyObject_GetAttr(m, ba, e7)
	a = m.M
	g = jt
	goto c3
c4:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e9 + 1
c5:
	fa = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bq = 0
	br = m.Env.PyObject_VectorcallMethod(m, jv, b+64, int32(-2147483646), bq)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto aV
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	fd = 135
	if br == 0 {
		fv = g
		fw = h
		fx = fd
		fy = bq
		goto ac
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		fz = g
		fA = br
		fB = h
		fC = fd
		fD = bq
		goto ab
	}
	jw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[160])))
	fe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fe {
		ff = bs
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fe + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[160])))
	ff = jy
c6:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ff
	jz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jA = m.G31
	if jz != jA {
		goto c7
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fg <= aw {
		goto aW
	}
	if aw <= fg>>1 {
		goto aW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fh + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw + 1
	jB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(jB+aw<<2))) = j
q:
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fk {
		goto aX
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fl
	if fl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp <= 1073741823 {
		goto c9
	}
	Y = c
	Z = h
	aa = fo
	goto v
c7:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, jE, b+64, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto da
	}
	T = j
	U = g
	V = h
	W = 135
	goto i
aW:
	jC = m.Env.PyList_Append(m, g, j)
	a = m.M
	if 0 <= jC {
		goto q
	}
	T = j
	U = g
	V = h
	W = 135
	goto i
da:
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto q
c9:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	Y = c
	Z = h
	aa = fq
	goto v
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, hd, b, cT, bi, cU, bS, cV, bT, cW, bU, cX, he, hf, bV, cY int32
	var bW, cZ, bX, c0, bj, hg, hh, hi, hj, hk, c1, c2, bY, bZ, hl, b0 int32
	var b1, ay, az, hm, hn, ho, hp, c3, k, aA, bk, d, c4, c5, hq, hr int32
	var c6, Q, c7, c8, c9, hs, ht, da, db, dc, dd, de, bl, aB, hu, df int32
	var aL, hv, b2, bm, bn, bo, dg, bp, g, aM, aC, n, p, i, j, f int32
	var e, hw, hx, dh, hy, b3, di, b4, dj, dk, b5, b6, b7, dl, hz, hA int32
	var hB, dm, dn, do, dp, S, V, dq, dr, ds, dt, hC, hD, c, du, dv int32
	var dw, dx, dy, hE, hF, hG, hH, b8, dz, dA, dB, dC, hI, aN, hJ, hK int32
	var hL, hM, aO, b9, dD, dE, hN, dF, hO, hP, hQ, hR, hS, dG, hT, dH int32
	var hU, aP, ca, hV, dI, dJ, dK, hW, hX, bq, aQ, dL, dM, dN, hY, dO int32
	var hZ, dP, h0, h1, Z, aD, h2, dQ, h3, dR, h4, h5, dS, cb, h6, h7 int32
	var h8, h9, dT, cc, dU, dV, A, dW, dX, dY, ia, ib, dZ, d0, br, d1 int32
	var ic, d2, cd, d3, d4, aR, id, ie, ig, ih, ce, d5, d6, d7, ii, ij int32
	var ik, aS, d8, cf, d9, cg, ea, eb, R, ec, ed, ch, il, ci, ac, ee int32
	var ef, eg, eh, ei, ej, im, ek, el, in, io, ip, iq, ir, em, en, eo int32
	var B, ep, eq, er, D, es, et, eu, ev, is, it, l, ew, ex, cj, ey int32
	var ez, eA, eB, eC, eD, iu, iv, h, eE, eF, ck, eG, eH, eI, eJ, aT int32
	var iw, cl, an, ix, eK, cm, eL, cn, eM, iy, ao, ap, aq, iz, iA, iB int32
	var eN, iC, eO, eP, eQ, iD, iE, eR, co, iF, iG, eS, cp, o, eT, iH int32
	var iI, eU, iJ, eV, eW, iK, iL, iM, iN, eX, eY, iO, iP, eZ, iQ, e0 int32
	var iR, e1, iS, iT, iU, iV, iW, e2, e3, iX, e4, e5, iY, e6, iZ, e7 int32
	var e8, i0, i1, e9, fa, i2, fb, i3, fc, i4, fd, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, fe, je, jf, jg, ad, cq, C, ff, fg, bs, cr, T int32
	var jh, cs, fh, ji, aU, ct, fi, cu, fj, fk, fl, fm, aV, fn, fo, cv int32
	var cw, cx, jj, jk, cy, fp, jl, jm, jn, jo, cz, jp, jq, aW, fq, bt int32
	var aX, fr, fs, cA, ft, fu, aY, fv, fw, fx, ar, fy, fz, cB, bu, U int32
	var fA, fB, fC, fD, jr, fE, fF, fG, js, jt, ju, jv, fH, fI, fJ, jw int32
	var jx, fK, cC, W, jy, cD, fL, jz, aZ, cE, fM, cF, fN, fO, fP, fQ int32
	var a0, fR, cG, cH, cI, jA, jB, cJ, fS, jC, jD, jE, jF, cK, fT, jG int32
	var jH, a1, fU, fV, as, fW, fX, fY, jI, jJ, fZ, jK, jL, ae, f0, jM int32
	var jN, f1, aa, aE, cL, f2, f3, f4, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var f5, f6, jW, a2, at, bv, cM, f7, f8, f9, ga, ab, gb, gc, X, gd int32
	var ge, gf, gg, bw, gh, jX, jY, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var bx, au, av, aw, aF, jZ, by, j0, j1, j2, j3, j4, gs, cN, gt, gu int32
	var cO, gv, gw, gx, j5, bz, bA, bB, gy, E, F, G, H, I, J, K int32
	var L, N, O, P, gz, gA, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var q, r, s, t, u, v, w, x, y, z, gB, gC, gD, gE, bd, aG int32
	var af, ag, aH, aI, ax, be, aJ, aK, bC, gF, gG, bD, gH, gI, gJ, gK int32
	var gL, j6, bE, cP, bF, bG, bH, bI, cQ, bJ, bK, gM, ah, ai, Y, aj int32
	var ak, al, am, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bL, gX, gY int32
	var bM, gZ, g0, bN, g1, g2, bf, bO, j7, j8, j9, bP, g3, g4, bQ, g5 int32
	var g6, bR, g7, g8, g9, bg, bh int32
	var ka, kb, kc, kd, ha, hb int64
	var hc, cR, ke, kf float64
	_, _, _, _, _, _ = hi, ih, ik, ip, jd, j9
	cS = 0
	hd = m.G0
	b = hd - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cT = m.G1
	ka = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kb
	if l3 == cS {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto i
	}
	if bi == 0 {
		goto ad
	}
	cU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj + 19726
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj + 20997
	hg = m.G15
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, bj+99579, b+64)
	a = m.M
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bQ == 0 {
		goto u
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		goto u
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bR == 0 {
		goto v
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g7 {
		goto v
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g8
	if g8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
v:
	g9 = m.G1
	Fn7374(m, g9+19693, 583, g9+1651)
	a = m.M
	bg = 0
	bh = b
k:
	m.G0 = bh + 176
	return bg
i:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bP == 0 {
		goto j
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g3 {
		goto j
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g4
	if g4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO + 19726
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO + 20997
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, bO+99579, b+96)
	a = m.M
	goto i
aY:
	bf = az + 2
	goto g
aZ:
	bf = az + 3
	goto g
a0:
	bf = l2 + bZ
	goto g
l:
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	d = m.Env.PyList_New(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if d != 0 {
		goto a1
	}
	gD = bk
	gE = 585
a2:
	bd = 0
	aG = bd
	af = gD
	ag = b
	aH = bd
	aI = bd
	ax = d
	be = gE
	aJ = bd
	aK = bd
m:
	bC = *(*int32)(unsafe.Add(a, uint32(ag)+168))
	if bC == 0 {
		goto w
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gF {
		goto w
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gG
	if gG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+164))
	if bD == 0 {
		goto x
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gH {
		goto x
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gI
	if gI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gJ {
		goto y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gK
	if gK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	gL = m.G1
	Fn7374(m, gL+19693, be, gL+1651)
	a = m.M
	if ax != 0 {
		goto a3
	}
	ah = aG
	ai = 0
	Y = ag
	aj = aH
	ak = aI
	al = aJ
	am = aK
n:
	if ah == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	if aj == 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	if ak == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gR {
		goto B
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gS
	if gS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto C
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if am == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+152))
	if bL == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)+156))
	if bM == 0 {
		goto F
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gZ {
		goto F
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g0
	if g0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
F:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+160))
	if bN == 0 {
		bg = ai
		bh = Y
		goto k
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		bg = ai
		bh = Y
		goto k
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		bg = ai
		bh = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	bg = ai
	bh = Y
	goto k
ag:
	c1 = 3
	c2 = l2 & c1
	if c2 == c1 {
		b1 = l2
		goto a4
	}
	bY = b + 152 + l2<<2
	bZ = 0
a5:
	hl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hl == 0 {
		goto a0
	}
	b0 = bZ + 1
	if c2^b0 != 3 {
		bY = bY + 4
		bZ = b0
		goto a5
	}
	b1 = l2 + b0
a4:
	if uint32(l2) < 3 {
		goto l
	}
	ay = b + 152 + b1<<2
	az = b1
a6:
	hm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hm == 0 {
		bf = az
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if hn != 0 {
		goto a7
	}
	bf = az + 1
	goto g
aV:
	hj = m.G1
	hk = Fn7584(m, l3, cU, b+128, b+152, l2, bi, hj+19726)
	a = m.M
	if hk < 0 {
		goto i
	}
	goto ag
ad:
	if l2 != 3 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cY + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cZ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cZ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	goto l
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cX {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cX + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	he = m.G1
	hf = Fn7584(m, l3, cU, b+128, b+152, l2, bi, he+19726)
	a = m.M
	if hf < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto ag
af:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	goto ae
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	goto af
a7:
	ho = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if ho == 0 {
		goto aY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if hp == 0 {
		goto aZ
	}
	c3 = az + 4
	if c3 != 3 {
		ay = ay + 16
		az = c3
		goto a6
	}
	goto l
ah:
	if 1073741823 < cP {
		ah = bE
		ai = bF
		Y = bG
		aj = bH
		ak = bI
		al = bJ
		am = bK
		goto n
	}
	gM = cP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gM
	if gM != 0 {
		ah = bE
		ai = bF
		Y = bG
		aj = bH
		ak = bI
		al = bJ
		am = bK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	ah = bE
	ai = bF
	Y = bG
	aj = bH
	ak = bI
	al = bJ
	am = bK
	goto n
a1:
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c4 + 1
be:
	c5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aA
	c6 = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hr, b+128, int32(-2147483646), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	if Q == 0 {
		gD = c6
		gE = 587
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hs = m.G31
	if c9 == hs {
		goto bf
	}
	ht = m.G32
	if c9 != ht {
		goto bg
	}
bf:
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if da <= 1073741823 {
		goto bh
	}
	bp = 0
	g = Q
	aM = 0
G:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	n = aC
	p = bp
	i = aC
	j = aC
	f = aC
	e = aC
c:
	if aM != 0 {
		goto bi
	}
	hw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G31
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hw != hx {
		goto bj
	}
	if dh <= p {
		goto o
	}
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(hy+p<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(b3)))
	if di < 1073741824 {
		dk = di
		b5 = b3
		goto aj
	}
	b6 = b3
ak:
	S = b6
	V = p + 1
bk:
	if n == 0 {
		goto H
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ds + 1
bl:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	c = m.Env.PyObject_VectorcallMethod(m, hD, b+128, int32(-2147483647), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	if c != 0 {
		goto bm
	}
	bz = S
	bA = dw
	bB = 588
am:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gy == 0 {
		q = bz
		r = bA
		s = b
		t = g
		u = i
		v = j
		w = d
		x = bB
		y = f
		z = e
		goto a
	}
	E = bz
	F = bA
	G = gy
	H = b
	I = g
	J = i
	K = j
	L = d
	N = bB
	O = f
	P = e
b:
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		a3 = E
		a4 = F
		a5 = H
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = O
		bc = P
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		a3 = E
		a4 = F
		a5 = H
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = O
		bc = P
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	a3 = E
	a4 = F
	a5 = H
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = O
	bc = P
I:
	if a6 == 0 {
		aG = a3
		af = a4
		ag = a5
		aH = a7
		aI = a8
		ax = a9
		be = ba
		aJ = bb
		aK = bc
		goto m
	}
	q = a3
	r = a4
	s = a5
	t = a6
	u = a7
	v = a8
	w = a9
	x = ba
	y = bb
	z = bc
a:
	gB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gB {
		aG = q
		af = r
		ag = s
		aH = u
		aI = v
		ax = w
		be = x
		aJ = y
		aK = z
		goto m
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gC
	if gC != 0 {
		aG = q
		af = r
		ag = s
		aH = u
		aI = v
		ax = w
		be = x
		aJ = y
		aK = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aG = q
	af = r
	ag = s
	aH = u
	aI = v
	ax = w
	be = x
	aJ = y
	aK = z
	goto m
an:
	if 1073741823 < b2 {
		bp = bm
		g = bn
		aM = bo
		goto G
	}
	dg = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		bp = bm
		g = bn
		aM = bo
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bp = bm
	g = bn
	aM = bo
	goto G
bg:
	dd = 587
	de = 0
	bl = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if bl != 0 {
		goto bn
	}
	aB = 0
	E = de
	F = aB
	G = Q
	H = b
	I = aB
	J = aB
	K = aB
	L = d
	N = dd
	O = aB
	P = aB
	goto b
bh:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	dc = 0
	b2 = db
	bm = dc
	bn = Q
	bo = dc
	goto an
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	df = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	if df == 0 {
		aL = 0
		E = de
		F = aL
		G = Q
		H = b
		I = bl
		J = aL
		K = aL
		L = d
		N = dd
		O = aL
		P = aL
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(Q)))
	b2 = hv
	bm = -1
	bn = bl
	bo = df
	goto an
bo:
	Fn7632(m, aT, ap, ao, aq)
	a = m.M
	a3 = c
	a4 = 0
	a5 = b
	a6 = g
	a7 = l
	a8 = h
	a9 = d
	ba = au
	bb = av
	bc = aw
	goto I
o:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if do <= 1073741823 {
		goto bp
	}
	ah = n
	ai = d
	Y = b
	aj = i
	ak = j
	al = f
	am = e
	goto n
bi:
	b7 = m.T0[aM].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	if b7 != 0 {
		S = b7
		V = p
		goto bk
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto o
	}
	hz = m.G27
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = Fn7411(m, dl, hA)
	a = m.M
	if hB != 0 {
		goto bq
	}
	q = n
	r = 0
	s = b
	t = g
	u = i
	v = j
	w = d
	x = 587
	y = f
	z = e
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dk + 1
	b6 = b5
	goto ak
bj:
	if dh <= p {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+16+p<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dj {
		b6 = b4
		goto ak
	}
	dk = dj
	b5 = b4
	goto aj
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bp:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	bE = n
	cP = dp
	bF = d
	bG = b
	bH = i
	bI = j
	cQ = d
	bJ = f
	bK = e
	goto ah
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hE = m.G9
	if c == hE {
		goto aq
	}
	hF = m.G10
	if c == hF {
		goto aq
	}
	hG = m.G5
	if c != hG {
		goto br
	}
aq:
	hH = m.G9
	dC = base.B2i32(c == hH)
bs:
	if dC == 0 {
		n = c
		p = V
		goto c
	}
	hI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[166])))
	if c == aN {
		n = c
		p = V
		goto c
	}
	hJ = m.G5
	if c == hJ {
		bq = aN
		goto J
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G14
	if hK != hL {
		goto bt
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hM != 1 {
		bq = aN
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = aO & 32
	dD = int32(uint32(aO)>>2) & 7
	if dD == 1 {
		goto bu
	}
	if dD != 2 {
		goto bv
	}
	if b9 == 0 {
		goto bw
	}
	if aO&64 != 0 {
		goto bx
	}
	dE = 28
by:
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(c+dE))))
	aP = hN
p:
	if aP == 45 {
		n = c
		p = V
		goto c
	}
	bq = aN
J:
	aQ = 0
	dL = m.Env.PySequence_Contains(m, c, bq)
	a = m.M
	if aQ <= dL {
		goto bz
	}
	dM = 595
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dN != 0 {
		E = c
		F = aQ
		G = dN
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dM
		O = f
		P = e
		goto b
	}
	q = c
	r = aQ
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dM
	y = f
	z = e
	goto a
br:
	b8 = 0
	dz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b8 <= dz {
		dC = dz
		goto bs
	}
	dA = 591
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dB != 0 {
		E = c
		F = b8
		G = dB
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dA
		O = f
		P = e
		goto b
	}
	q = c
	r = b8
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dA
	y = f
	z = e
	goto a
bt:
	ca = 0
	hV = m.Env.PyObject_RichCompare(m, c, aN, int32(2))
	a = m.M
	dI = Fn7596(m, hV)
	a = m.M
	if ca <= dI {
		goto bA
	}
	dJ = 591
	dK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dK != 0 {
		E = c
		F = ca
		G = dK
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dJ
		O = f
		P = e
		goto b
	}
	q = c
	r = ca
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dJ
	y = f
	z = e
	goto a
bv:
	if b9 == 0 {
		goto bB
	}
	if aO&64 != 0 {
		goto bC
	}
	dG = 28
bD:
	dH = c + dG
bE:
	hU = *(*int32)(unsafe.Add(a, uint32(dH)))
	aP = hU
	goto p
bw:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(hR))))
	aP = hS
	goto p
bu:
	if b9 == 0 {
		goto bF
	}
	if aO&64 != 0 {
		goto bG
	}
	dF = 28
bH:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c+dF))))
	aP = hO
	goto p
bx:
	dE = 20
	goto by
bF:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	aP = hQ
	goto p
bG:
	dF = 20
	goto bH
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = hT
	goto bE
bC:
	dG = 20
	goto bD
bA:
	if dI != 0 {
		n = c
		p = V
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[166])))
	bq = hX
	goto J
bz:
	if dL == 0 {
		n = c
		p = V
		goto c
	}
	hY = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[165])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dP == 0 {
		goto bI
	}
	h0 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	Z = h0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	aD = 598
	if Z == 0 {
		bz = c
		bA = aQ
		bB = aD
		goto am
	}
	h2 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[167])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	if dR == 0 {
		goto bK
	}
	h4 = m.G1
	h5 = m.Env.Py_EnterRecursiveCall(m, h4+10430)
	a = m.M
	if h5 != 0 {
		goto K
	}
	dS = 0
	cb = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, Z, dQ, dS)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb == dS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	A = cb
bM:
	dW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ia = m.G32
	if dY == ia {
		goto bN
	}
	ib = m.G31
	if dY != ib {
		goto bO
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dZ != 2 {
		aR = dZ
		goto as
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		d2 = d0
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
	ic = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = ic
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = br
	cd = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	cg = br
at:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	B = cg
L:
	if i == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == er {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eu + 1
bR:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = m.Env.PyObject_VectorcallMethod(m, it, b+128, int32(-2147483647), ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	if l != 0 {
		goto bS
	}
	ey = 599
	ez = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ez != 0 {
		E = c
		F = cj
		G = ez
		H = b
		I = g
		J = B
		K = D
		L = d
		N = ey
		O = f
		P = e
		goto b
	}
	q = c
	r = cj
	s = b
	t = g
	u = B
	v = D
	w = d
	x = ey
	y = f
	z = e
	goto a
bI:
	h1 = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	Z = h1
	goto bJ
bK:
	cc = m.Env.PyObject_Call(m, Z, dQ, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	if cc != 0 {
		A = cc
		goto bM
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV != 0 {
		E = c
		F = dU
		G = dV
		H = b
		I = g
		J = i
		K = j
		L = d
		N = aD
		O = f
		P = e
		goto b
	}
	q = c
	r = dU
	s = b
	t = g
	u = i
	v = j
	w = d
	x = aD
	y = f
	z = e
	goto a
K:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	E = c
	F = dT
	G = Z
	H = b
	I = g
	J = i
	K = j
	L = d
	N = 598
	O = f
	P = e
	goto b
bL:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 != 0 {
		goto K
	}
	h7 = m.G1
	h8 = m.G19
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.Env.PyErr_SetString(m, h9, h7+41256)
	a = m.M
	goto K
bO:
	R = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if R == 0 {
		bz = c
		bA = aQ
		bB = aD
		goto am
	}
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(il)+112))
	ac = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ac
	if ac == ch {
		ef = ch
		goto bT
	}
	ee = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ee
	if ee != 0 {
		goto bU
	}
	ef = 1
bT:
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ax
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	ei = 0
	ej = 598
	im = Fn7591(m)
	a = m.M
	if im != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	ek = m.G1
	if ac != 0 {
		goto bW
	}
	el = 20997
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek + el
	in = m.G26
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, ek+42843, b+48)
	a = m.M
bV:
	if ac != 0 {
		E = c
		F = ei
		G = ac
		H = b
		I = g
		J = i
		K = j
		L = d
		N = ej
		O = f
		P = e
		goto b
	}
	q = c
	r = ei
	s = b
	t = g
	u = i
	v = j
	w = d
	x = ej
	y = f
	z = e
	goto a
bY:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d8 + 1
bZ:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		cg = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
	cg = aS
	goto at
as:
	if aR < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	id = m.G1
	ie = m.G26
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+99663, b+16)
	a = m.M
	q = c
	r = 0
	s = b
	t = g
	u = i
	v = j
	w = d
	x = 598
	y = f
	z = e
	goto a
bN:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if d4 == 2 {
		goto bY
	}
	aR = d4
	goto as
b0:
	ce = 0
	d5 = 598
	if aR < ce {
		q = c
		r = ce
		s = b
		t = g
		u = i
		v = j
		w = d
		x = d5
		y = f
		z = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	d6 = m.G1
	if aR == 1 {
		goto b1
	}
	d7 = 20997
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6 + d7
	ii = m.G26
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, d6+42843, b+32)
	a = m.M
	q = c
	r = ce
	s = b
	t = g
	u = i
	v = j
	w = d
	x = d5
	y = f
	z = e
	goto a
b1:
	d7 = 100125
	goto b2
bU:
	iq = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ir = Fn7602(m, iq)
	a = m.M
	if 0 <= ir {
		goto b3
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if em != 0 {
		E = c
		F = R
		G = em
		H = b
		I = g
		J = i
		K = j
		L = d
		N = aD
		O = f
		P = e
		goto b
	}
	q = c
	r = R
	s = b
	t = g
	u = i
	v = j
	w = d
	x = aD
	y = f
	z = e
	goto a
bW:
	el = 100125
	goto bX
b3:
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		B = ac
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		B = ac
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = ac
	goto L
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eC + 1
b4:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	h = m.Env.PyObject_VectorcallMethod(m, iv, b+128, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	if h != 0 {
		goto b5
	}
	eG = 600
	eH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eH != 0 {
		E = c
		F = ck
		G = eH
		H = b
		I = g
		J = l
		K = D
		L = d
		N = eG
		O = f
		P = e
		goto b
	}
	q = c
	r = ck
	s = b
	t = g
	u = l
	v = D
	w = d
	x = eG
	y = f
	z = e
	goto a
b5:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	cl = iw
b6:
	an = *(*int32)(unsafe.Add(a, uint32(cl)))
	if an == 0 {
		goto b7
	}
	ix = m.G5
	if an != ix {
		goto b8
	}
b7:
	eK = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if eK != 0 {
		cl = eK
		goto b6
	}
	cm = 0
	ao = cm
	ap = cm
	aq = cm
b9:
	iz = m.G5
	iA = m.G10
	iB = m.G9
	eN = base.B2i32(l == iB) | (base.B2i32(l == iA) | base.B2i32(l == iz))
	if eN != 1 {
		goto ca
	}
	iC = m.G9
	eQ = base.B2i32(l == iC)
cb:
	if eQ == 0 {
		goto cc
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iE = m.G12
	if iD != iE {
		goto cd
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		bu = l
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eR + 1
	bu = l
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	U = bu
O:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	if f == fA {
		goto P
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fB {
		goto P
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fC
	if fC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	if eN == fD {
		goto ce
	}
	jr = m.G9
	fG = base.B2i32(l == jr)
cf:
	if fG == 0 {
		goto Q
	}
	js = m.G9
	if h == js {
		goto aC
	}
	jt = m.G10
	if h == jt {
		goto aC
	}
	ju = m.G5
	if h != ju {
		goto cg
	}
aC:
	jv = m.G9
	fJ = base.B2i32(h == jv)
ch:
	if fJ == 0 {
		goto Q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jx = m.G12
	if jw != jx {
		goto ci
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fK + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	W = h
ck:
	jy = m.G5
	if W == jy {
		goto aD
	}
	cD = 0
	if W == k {
		as = cD
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jz = m.G12
	if fL != jz {
		goto cl
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aZ != cE {
		goto cm
	}
	a0 = int32(uint32(aZ) >> 3)
cn:
	if a0 == 0 {
		as = cD
		goto d
	}
	if a0 == 1 {
		goto co
	}
	fR = a0 << 2
	cG = a0
	cH = W + fR + 8
	cI = k + 8 + fR
cp:
	jA = *(*int32)(unsafe.Add(a, uint32(cH)))
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = jA - jB
	if uint32(cG) < 2 {
		a1 = cJ
		goto aE
	}
	fS = -4
	if cJ == 0 {
		cG = cG + -1
		cH = cH + fS
		cI = cI + fS
		goto cp
	}
	a1 = cJ
aE:
	if a1 == 0 {
		as = cD
		goto d
	}
	if aZ&2 != 0 {
		goto cq
	}
	fU = a1
cr:
	fV = fU
cs:
	as = int32(uint32(fV) >> 31)
d:
	fW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fW {
		goto aF
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fX
	if fX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	if as == fY {
		goto Q
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G12
	if jI != jJ {
		goto ct
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fZ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[168])))
	aa = h
	aE = jL
cv:
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cL&1 == 0 {
		goto cw
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = f2 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	bv = aa
	cM = aE
cy:
	f7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f7 {
		goto aG
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f8
	if f8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f9
	ab = cM
cz:
	if e == 0 {
		goto R
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gb {
		goto R
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gc
	if gc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	gd = 0
	if X == gd {
		goto aH
	}
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ge {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ge + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = U
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gf + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = ab
	gg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gg <= bw {
		goto aI
	}
	if bw <= gg>>1 {
		goto aI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gh + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw + 1
	jX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jX+bw<<2))) = X
cD:
	gi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gi {
		goto aJ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gj
	if gj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	if ap == gk {
		goto S
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gl {
		goto S
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gm
	if gm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	if ao == 0 {
		goto T
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gn {
		goto T
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp
	if gp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	if aq == 0 {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gq {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gr
	if gr != 0 {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = c
	p = V
	i = l
	j = h
	f = U
	e = ab
	goto c
b8:
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eL + 1
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eM {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eM + 1
cF:
	iy = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	ap = cn
	aq = iy
	goto b9
e:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn7336(m, jZ)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn7336(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	Fn7336(m, aF)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn7336(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	j2 = m.G26
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = Fn7631(m, aT, j3)
	a = m.M
	if j4 == by {
		goto bo
	}
	gs = m.G1
	Fn7374(m, gs+19693, au, gs+1651)
	a = m.M
	Fn7616(m, aT, b+168, b+172, b+164)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gt = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gt {
		goto aK
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gu
	if gu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aL:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gx
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn7336(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gx
	Fn7632(m, aT, ap, ao, aq)
	a = m.M
	n = c
	p = V
	i = l
	j = h
	f = av
	e = aw
	goto c
U:
	au = 603
	av = f
	aw = e
	aF = cB
	goto e
ca:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eP < eO {
		cB = eO
		goto U
	}
	eQ = eP
	goto cb
V:
	cB = 0
	goto U
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iG = m.G12
	if iF != iG {
		goto cG
	}
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eS + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	o = h
cI:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iH = m.G34
	if eT != iH {
		goto cJ
	}
	iI = m.G5
	if o == iI {
		goto cK
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(eU) {
		goto cL
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eV = iJ * (1 - eU&3)
	if eV != 0 {
		goto cM
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if eW < 1073741824 {
		cq = eW
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	C = k
cN:
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto aM
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fg
	if fg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	cr = 603
	T = m.Env.PyLong_FromLong(m, bs)
	a = m.M
	if T == bs {
		au = cr
		av = f
		aw = e
		aF = bs
		goto e
	}
	jh = m.G5
	if T == jh {
		goto aN
	}
	cs = 0
	if T == C {
		aX = cs
		goto q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ji = m.G12
	if fh != ji {
		goto cO
	}
	aU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aU != ct {
		goto cP
	}
	aV = int32(uint32(aU) >> 3)
cQ:
	if aV == 0 {
		aX = cs
		goto q
	}
	if aV == 1 {
		goto cR
	}
	fn = aV << 2
	fo = 8
	cv = aV
	cw = T + fn + fo
	cx = C + fn + fo
cS:
	jj = *(*int32)(unsafe.Add(a, uint32(cw)))
	jk = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = jj - jk
	if uint32(cv) < 2 {
		aW = cy
		goto aO
	}
	fp = -4
	if cy == 0 {
		cv = cv + -1
		cw = cw + fp
		cx = cx + fp
		goto cS
	}
	aW = cy
aO:
	if aW == 0 {
		aX = cs
		goto q
	}
	if aU&2 != 0 {
		goto cT
	}
	fq = aW
cU:
	bt = fq
Y:
	aX = base.B2i32(0 < bt)
q:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aP
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aP:
	if aX == 0 {
		goto cV
	}
	cA = 0
	ft = m.Env.PyLong_FromLong(m, cA)
	a = m.M
	if ft == cA {
		au = cr
		av = f
		aw = e
		aF = cA
		goto e
	}
	aY = ft
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fv {
		goto aR
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fw
	if fw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx + 1
cW:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	fy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fy {
		U = ar
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fz
	if fz != 0 {
		U = ar
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = ar
	goto O
cd:
	co = m.Env.PyNumber_Long(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if co != 0 {
		bu = co
		goto aB
	}
	goto V
cG:
	cp = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	if cp == 0 {
		goto V
	}
	o = cp
	goto cI
W:
	*(*int32)(unsafe.Add(a, uint32(k))) = cq + 1
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad == 0 {
		goto V
	}
	C = ad
	goto cN
cX:
	jf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jg = m.Env.PyLong_FromSsize_t(m, jf*(1-e2&3)-e4)
	a = m.M
	ad = jg
	goto f
cY:
	je = m.Env.PyNumber_Subtract(m, k, o)
	a = m.M
	ad = je
	goto f
Z:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	cB = fe
	goto U
cJ:
	iV = m.G12
	if eT != iV {
		goto cY
	}
	iW = m.G5
	if o == iW {
		goto aa
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(e2) {
		goto cZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(e3) {
		goto aS
	}
	iX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e4 = iX * (1 - e3&3)
	if e4 != 0 {
		goto cX
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= e5 {
		goto X
	}
	cq = e5
	goto W
cK:
	iM = m.G5
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iN)+48))
	if eX == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY == 0 {
		goto r
	}
	iO = m.G35
	iP = m.G5
	eZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, k, iP)
	a = m.M
	if iO != eZ {
		ad = eZ
		goto f
	}
	iQ = m.G35
	e0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < e0 {
		goto r
	}
	iR = m.G35
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = e1
	if e1 != 0 {
		goto r
	}
	iS = m.G35
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
r:
	iT = m.G1
	iU = m.G5
	Fn7603(m, k, iU, iT+99491, 0)
	a = m.M
	goto Z
ab:
	ke = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iL = m.Env.PyFloat_FromDouble(m, base.F64_sub(ke, cR))
	a = m.M
	ad = iL
	goto f
cL:
	hc = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(hc, float64(-1)) != 0 {
		cR = hc
		goto ab
	}
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK != 0 {
		goto Z
	}
	cR = float64(-1)
	goto ab
cM:
	cR = base.F64_convert_i32_s(eV)
	goto ab
aa:
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	if e9 == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if fa == 0 {
		goto s
	}
	i2 = m.G35
	fb = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, k, o)
	a = m.M
	if i2 != fb {
		ad = fb
		goto f
	}
	i3 = m.G35
	fc = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < fc {
		goto s
	}
	i4 = m.G35
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = fd
	if fd != 0 {
		goto s
	}
	i5 = m.G35
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i7
	ja = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, ja+99970, b)
	a = m.M
	goto Z
aS:
	iZ = m.G12
	e7 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	if e7 == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aa
	}
	i0 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, k, o)
	a = m.M
	ad = i0
	goto f
cZ:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if iY&1 == 0 {
		goto aS
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e6 < 1073741824 {
		cq = e6
		goto W
	}
	goto X
cR:
	jp = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aW = jp - jq
	goto aO
aT:
	if 0 <= cz {
		aX = cz
		goto q
	}
	au = cr
	av = f
	aw = e
	aF = T
	goto e
aN:
	jn = m.Env.PyObject_RichCompare(m, T, C, int32(4))
	a = m.M
	jo = Fn7596(m, jn)
	a = m.M
	cz = jo
	goto aT
cO:
	jl = m.G34
	if fh != jl {
		goto aN
	}
	jm = Fn7694(m, T, C)
	a = m.M
	cz = jm
	goto aT
cP:
	fi = 3
	cu = aU & fi
	fj = ct & fi
	if !(uint32(cu) <= uint32(fj)) {
		bt = -1
		goto Y
	}
	if !(uint32(fj) <= uint32(cu)) {
		bt = 1
		goto Y
	}
	fk = 3
	fl = int32(uint32(aU) >> (uint(fk) % 32))
	fm = (fl - int32(uint32(ct)>>(uint(fk)%32))) * (1 - cu)
	if fm != 0 {
		bt = fm
		goto Y
	}
	aV = fl
	goto cQ
cT:
	fq = 0 - aW
	goto cU
cV:
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		aY = C
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fu + 1
	aY = C
	goto aQ
t:
	au = 604
	av = U
	aw = e
	aF = bx
	goto e
ce:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fF < fE {
		bx = fE
		goto t
	}
	fG = fF
	goto cf
ac:
	bx = 0
	goto t
Q:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ga + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	ab = k
	goto cz
cg:
	fH = 0
	fI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fI < fH {
		bx = fH
		goto t
	}
	fJ = fI
	goto ch
ci:
	cC = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	if cC == 0 {
		goto ac
	}
	W = cC
	goto ck
co:
	jG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = jG - jH
	goto aE
aU:
	fT = 0
	if cK < fT {
		bx = fT
		goto t
	}
	as = cK
	goto d
aD:
	jE = m.Env.PyObject_RichCompare(m, W, k, int32(0))
	a = m.M
	jF = Fn7596(m, jE)
	a = m.M
	cK = jF
	goto aU
cl:
	jC = m.G34
	if fL != jC {
		goto aD
	}
	jD = Fn7670(m, W, k)
	a = m.M
	cK = jD
	goto aU
cm:
	fM = 3
	cF = aZ & fM
	fN = cE & fM
	if !(uint32(cF) <= uint32(fN)) {
		as = 1
		goto d
	}
	if !(uint32(fN) <= uint32(cF)) {
		as = 0
		goto d
	}
	fO = 3
	fP = int32(uint32(aZ) >> (uint(fO) % 32))
	fQ = (fP - int32(uint32(cE)>>(uint(fO)%32))) * (1 - cF)
	if fQ != 0 {
		fV = fQ
		goto cs
	}
	a0 = fP
	goto cn
cq:
	fU = 0 - a1
	goto cr
h:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	if at == 0 {
		goto ac
	}
	bv = a2
	cM = at
	goto cy
c1:
	f5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if f3 != 0 {
		goto c2
	}
	f6 = f5
c3:
	jW = m.Env.PyLong_FromLong(m, f6+1)
	a = m.M
	a2 = aa
	at = jW
	goto h
c4:
	jT = m.G34
	if f0 != jT {
		goto c5
	}
	kf = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	jU = m.Env.PyFloat_FromDouble(m, base.F64_add(kf, float64(1)))
	a = m.M
	a2 = ae
	at = jU
	goto h
ct:
	ae = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	if ae == 0 {
		goto ac
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jM = m.G12
	jN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[168])))
	if f0 != jM {
		goto c4
	}
	aa = ae
	aE = f1
	goto cv
cw:
	f3 = cL & 2
	f4 = int32(uint32(cL) >> 3)
	if f4 == 1 {
		goto c1
	}
	if f4 != 2 {
		goto c6
	}
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+16)))
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+12)))
	ha = kc<<30 | kd
	if f3 != 0 {
		goto c7
	}
	hb = ha
c8:
	jO = m.Env.PyLong_FromLongLong(m, hb+1)
	a = m.M
	a2 = aa
	at = jO
	goto h
c6:
	jP = m.G12
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, aa, aE)
	a = m.M
	a2 = aa
	at = jS
	goto h
c7:
	hb = 0 - ha
	goto c8
c5:
	jV = m.Env.PyNumber_Add(m, ae, f1)
	a = m.M
	a2 = ae
	at = jV
	goto h
c2:
	f6 = 0 - f5
	goto c3
aH:
	au = 605
	av = U
	aw = ab
	aF = gd
	goto e
aI:
	jY = m.Env.PyList_Append(m, d, X)
	a = m.M
	if jY == -1 {
		goto aH
	}
	goto cD
a3:
	j6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bE = aG
	cP = j6
	bF = 0
	bG = ag
	bH = aH
	bI = aI
	cQ = ax
	bJ = aJ
	bK = aK
	goto ah
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, as, b, at, v, w, B, x, au, av, k, q, aw, ax, ay, r int32
	var C, d, az, aA, aB, D, aC, E, aD, s, aE, aF, aG, F, G, aH int32
	var e, o, aI, aJ, aK, aL, H, I, J, K, aM, aN, aO, aP, aQ, L int32
	var aR, N, aS, aT, g, l, O, P, aU, aV, c, Q, y, R, S, T int32
	var aW, aX, aY, aZ, U, V, n, W, a0, X, a1, Y, a2, a3, h, Z int32
	var aa, a4, a5, i, ab, z, ac, ad, ae, a6, a7, a8, a9, af, ag, ah int32
	var ai, ba, bb, p, aj, ak, al, t, am, an, f, ao, j, ap, aq, ar int32
	var u int32
	var bc int64
	_, _ = ay, aG
	A = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	at = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == A {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 46279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+99579, b)
	a = m.M
c:
	ar = m.G1
	Fn9343(m, ar+46262, 1314, ar+2269)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		u = j
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		u = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = j
	goto e
a:
	ao = m.G1
	Fn9343(m, ao+46262, f, ao+2269)
	a = m.M
	j = 0
	goto b
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		f = l
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = l
	goto a
u:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		f = o
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto a
k:
	aQ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if N == 0 {
		goto v
	}
	aS = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	g = aS
w:
	l = 1323
	if g == 0 {
		f = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto f
	}
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		S = y
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto f
	}
	S = R
y:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if c == 0 {
		f = l
		goto a
	}
	aW = m.G9
	if c == aW {
		goto l
	}
	aX = m.G10
	if c == aX {
		goto l
	}
	aY = m.G5
	if c != aY {
		goto z
	}
l:
	aZ = m.G9
	V = base.B2i32(c == aZ)
A:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == 0 {
		goto B
	}
	if 1073741823 < n {
		goto m
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[173])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto C
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	h = a2
D:
	if h == 0 {
		f = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	z = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		ad = z
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac
F:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		f = l
		goto a
	}
	a6 = m.G9
	if i == a6 {
		goto n
	}
	a7 = m.G10
	if i == a7 {
		goto n
	}
	a8 = m.G5
	if i != a8 {
		goto G
	}
n:
	a9 = m.G9
	ag = base.B2i32(i == a9)
H:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ba = m.G9
	bb = m.G10
	if ag != 0 {
		goto I
	}
	p = ba
J:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	j = p
	goto b
p:
	o = 1322
	if e == 0 {
		f = o
		goto a
	}
	aI = m.G9
	if e == aI {
		goto q
	}
	aJ = m.G10
	if e == aJ {
		goto q
	}
	aK = m.G5
	if e != aK {
		goto K
	}
q:
	aL = m.G9
	I = base.B2i32(e == aL)
L:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto r
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if I != 0 {
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[175])))
	aO = m.G37
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Fn9469(m, aP, aN)
	a = m.M
	f = o
	goto a
M:
	aH = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = aH
	goto p
N:
	if k == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
d:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[170])))
	if aA == 0 {
		goto k
	}
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[176])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto M
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = aD
	goto p
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
	d = r
	goto d
i:
	x = 0
	au = m.G1
	av = Fn9435(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, au+46279, x)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < x {
		goto N
	}
	if l2 != 0 {
		d = k
		goto d
	}
	if k != 0 {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 46279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+99579, b+32)
	a = m.M
	goto c
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
K:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		goto u
	}
	I = H
	goto L
v:
	aT = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	g = aT
	goto w
z:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if U < 0 {
		t = c
		goto j
	}
	V = U
	goto A
G:
	af = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if af < 0 {
		t = i
		goto j
	}
	ag = af
	goto H
B:
	if 1073741823 < n {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		j = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	goto b
C:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	h = a3
	goto D
I:
	p = bb
	goto J
}
func Fn11174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f8, b, an, f9, aP, aQ, bp, aR, bq, aS, br, aT, bs, aU, bt, aV int32
	var bu, ga, gb, bv, gc, bw, gd, bx, N, by, ge, bz, gf, bA, O, gg int32
	var aW, gh, aX, gi, aY, gj, aZ, ao, bB, bC, ap, bD, a0, a1, a2, bE int32
	var a3, bF, a4, bG, a5, bH, gk, bI, gl, bJ, a6, gm, bK, gn, bL, ac int32
	var gp, bM, bN, gq, gr, gs, s, i, d, bO, h, c, aq, gt, bP, gu int32
	var bQ, gv, gw, bR, bS, gx, bT, gy, bU, gz, gA, bV, bW, gB, bX, gC int32
	var bY, gD, gE, bZ, a7, gF, b0, gG, b1, gH, gI, t, gJ, b2, gK, b3 int32
	var gL, gM, b4, b5, b6, b7, gN, b8, gO, b9, gP, gQ, u, gR, ca, gS int32
	var cb, gT, gU, cc, cd, ce, cf, gV, cg, gW, ch, gX, gY, v, gZ, ci int32
	var g0, cj, g1, g2, ck, cl, cm, cn, co, g3, a8, g4, ad, cp, cq, g5 int32
	var g6, g7, cr, l, g8, cs, g9, ct, ha, hb, P, hc, hd, a9, ba, cu int32
	var cv, cw, cx, Q, cy, cz, ae, E, cA, cB, cC, cD, cE, cF, he, cG int32
	var hf, cH, hg, hh, cI, cJ, cK, cL, hi, cM, hj, cN, hk, hl, hm, hn int32
	var cO, cP, cQ, cR, cS, ho, cT, hp, hq, cU, cV, cW, cX, cY, hr, cZ int32
	var hs, ht, c0, c1, hu, c2, hv, c3, hw, hx, hy, hz, c4, c5, hA, c6 int32
	var hB, c7, hC, hD, c8, bb, hE, c9, hF, da, hG, hH, w, hI, db, hJ int32
	var dc, hK, hL, dd, de, df, dg, bc, hM, hN, hO, hP, dh, hQ, di, hR int32
	var hS, x, hT, dj, hU, dk, hV, hW, dl, dm, dn, do, dp, hX, hY, y int32
	var hZ, h0, bd, be, dq, dr, ds, dt, af, bf, du, dv, h1, h2, F, dw int32
	var dx, h3, dy, h4, dz, h5, h6, dA, dB, dC, dD, h7, dE, h8, dF, h9 int32
	var ia, ib, ic, dG, dH, id, dI, ie, dJ, ig, ih, ii, ij, dK, dL, R int32
	var dM, bg, ik, il, n, dN, dO, dP, im, in, io, ip, dQ, dR, dS, dT int32
	var dU, bh, iq, ir, G, dV, dW, dX, is, dY, it, dZ, iu, iv, d0, d1 int32
	var d2, iw, d3, ix, d4, iy, iz, z, d5, iA, d6, iB, d7, iC, iD, d8 int32
	var d9, ea, iE, eb, iF, ec, iG, iH, A, ed, iI, ee, iJ, ef, iK, iL int32
	var eg, eh, ei, iM, ej, iN, ek, iO, iP, B, el, iQ, em, iR, en, iS int32
	var iT, eo, ep, eq, iU, er, iV, es, iW, iX, C, et, iY, eu, iZ, ev int32
	var i0, i1, ew, ex, ey, i2, ez, i3, eA, i4, i5, i6, i7, eB, eC, j int32
	var k, i8, i9, ja, ar, eD, eE, eF, jb, jc, jd, je, jf, jg, jh, bi int32
	var ji, jj, jk, eG, jl, eH, jm, jn, jo, jp, eI, eJ, jq, jr, js, jt int32
	var eK, eL, eM, eN, ju, eO, jv, eP, jw, jx, D, eQ, eR, jy, jz, S int32
	var eS, o, eT, eU, eV, eW, jA, jB, jC, jD, eX, eY, eZ, e0, jE, as int32
	var jF, e1, jG, jH, H, jI, jJ, T, e2, e3, jK, jL, at, e4, e5, jM int32
	var e6, jN, jO, I, jP, jQ, U, e7, e8, jR, jS, au, e9, fa, fb, fc int32
	var q, fd, bj, jT, jU, ag, fe, ff, fg, jV, fh, jW, fi, jX, jY, r int32
	var jZ, bk, j0, fj, j1, j2, j3, j4, V, fk, fl, j5, j6, ah, fm, fn int32
	var av, bl, fo, fp, W, fq, fr, fs, bm, bn, ft, fu, fv, aw, X, fw int32
	var fx, p, fy, J, K, L, fz, ai, aj, Y, ak, al, fA, fB, ax, ay int32
	var az, aA, fC, fD, e, f, g, fE, Z, aa, ab, fF, fG, fH, fI, aB int32
	var fJ, fK, aC, fL, fM, aD, fN, fO, aE, fP, fQ, aF, fR, fS, aG, fT int32
	var fU, aH, aI, j7, j8, j9, aJ, fV, fW, aK, fX, fY, aL, fZ, f0, aM int32
	var f1, f2, aN, f3, f4, aO, f5, f6, f7, am int32
	var bo, ka, kb, kc int64
	_, _, _ = gp, gs, j9
	f8 = m.G0
	b = f8 - 144
	m.G0 = b
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	an = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	ka = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kc
	if l3 == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto m
	}
	if aP == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 20997
	gp = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aB
	}
	bM = ac + 4790
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 4 {
		goto aD
	}
	bN = 6
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, ac+99579, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	f7 = m.G1
	Fn10885(m, f7+75692, 978, f7+2805)
	a = m.M
	am = 0
i:
	m.G0 = b + 144
	return am
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 20997
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, aI+99579, b+32)
	a = m.M
	goto m
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	gt = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[181])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if bQ == aq {
		goto aF
	}
	gv = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, h)
	a = m.M
	bR = gv
aG:
	bS = 0
	if bS <= bR {
		goto aH
	}
	p = 980
c:
	fy = 0
	e = fy
	f = fy
	g = p
a:
	fE = m.G1
	Fn10885(m, fE+75692, g, fE+2805)
	a = m.M
	Z = e
	aa = f
	ab = bS
K:
	if Z == 0 {
		goto s
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto s
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fH {
		goto t
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fI
	if fI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fL {
		goto v
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fM
	if fM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto w
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fN {
		goto w
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fO
	if fO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto x
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fR {
		goto y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fS
	if fS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		am = ab
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		am = ab
		goto i
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		am = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	am = ab
	goto i
D:
	aZ = 0
	switch l2 + -4 {
	case 0:
		a0 = aZ
		a1 = aZ
		goto L
	case 1:
		bC = aZ
		goto M
	case 2:
		goto aI
	default:
		goto aA
	}
E:
	ga = m.G1
	gb = Fn11038(m, l3, l1+l2<<2, b+64, b+96, l2, aP, ga+76841)
	a = m.M
	if gb < 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv != 0 {
		N = bv
		goto aJ
	}
	gc = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bw {
		goto aK
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	N = bx
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		O = by
		goto aL
	}
	ge = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bz {
		goto aM
	}
	gf = m.G10
	*(*int32)(unsafe.Add(a, uint32(gf))) = bz + 1
aM:
	bA = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	O = bA
aL:
	if 3 < uint32(l2) {
		s = O
		i = N
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gg != 0 {
		goto aN
	}
	aH = l2
	goto j
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto E
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bt + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto F
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto G
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	goto H
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	goto I
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	goto J
aN:
	aW = l2 + 1
	if aW == 4 {
		s = O
		i = N
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+96+aW<<2)))
	if gh == 0 {
		aH = aW
		goto j
	}
	aX = l2 + 2
	if aX == 4 {
		s = O
		i = N
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if gi == 0 {
		aH = aX
		goto j
	}
	aY = l2 + 3
	if aY == 4 {
		s = O
		i = N
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+96+aY<<2)))
	if gj == 0 {
		aH = aY
		goto j
	}
	s = O
	i = N
	goto d
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	if a1 != 0 {
		a6 = a1
		goto aY
	}
	gk = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < bI {
		goto aZ
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = bI + 1
aZ:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	a6 = bJ
aY:
	if a0 != 0 {
		s = a0
		i = a6
		goto d
	}
	gm = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bK {
		goto a0
	}
	gn = m.G10
	*(*int32)(unsafe.Add(a, uint32(gn))) = bK + 1
a0:
	bL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	s = bL
	i = a6
	goto d
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	a0 = bC
	a1 = ap
	goto L
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	bC = ao
	goto M
aB:
	bM = ac + 5543
	goto aC
aD:
	bN = 4
	goto aE
aF:
	gw = m.Env.PyObject_SetAttr(m, c, bP, h)
	a = m.M
	bR = gw
	goto aG
N:
	fC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fC {
		e = ax
		f = ay
		g = az
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fD
	if fD != 0 {
		e = ax
		f = ay
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = ax
	f = ay
	g = az
	goto a
k:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if al == 0 {
		e = ai
		f = aj
		g = ak
		goto a
	}
	ax = ai
	ay = aj
	az = ak
	aA = al
	goto N
e:
	fz = 0
	ai = fz
	aj = fz
	Y = J
	ak = K
	al = L
	goto k
aH:
	gx = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[182])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if bU == 0 {
		goto a3
	}
	gz = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, i)
	a = m.M
	bV = gz
a4:
	bW = 0
	if bW <= bV {
		goto a5
	}
	e = bW
	f = 0
	g = 981
	goto a
a3:
	gA = m.Env.PyObject_SetAttr(m, c, bT, i)
	a = m.M
	bV = gA
	goto a4
a5:
	gB = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[183])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gC)+76))
	if bY == 0 {
		goto a6
	}
	gD = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, bX, s)
	a = m.M
	bZ = gD
a7:
	a7 = 0
	if a7 <= bZ {
		goto a8
	}
	e = a7
	f = 0
	g = 982
	goto a
a6:
	gE = m.Env.PyObject_SetAttr(m, c, bX, s)
	a = m.M
	bZ = gE
	goto a7
a8:
	gF = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[184])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if b1 == 0 {
		goto a9
	}
	gH = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	t = gH
ba:
	if t != 0 {
		goto bb
	}
	e = a7
	f = 0
	g = 984
	goto a
a9:
	gI = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	t = gI
	goto ba
bb:
	gJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[185])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if b3 == 0 {
		goto bc
	}
	gL = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, t)
	a = m.M
	b4 = gL
bd:
	b5 = 0
	if b5 <= b4 {
		goto be
	}
	J = t
	K = 984
	L = b5
	goto e
bc:
	gM = m.Env.PyObject_SetAttr(m, c, b2, t)
	a = m.M
	b4 = gM
	goto bd
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	gN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[186])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if b9 == 0 {
		goto bf
	}
	gP = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	u = gP
bg:
	if u != 0 {
		goto bh
	}
	p = 985
	goto c
bf:
	gQ = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	u = gQ
	goto bg
bh:
	gR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[187])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cb == 0 {
		goto bi
	}
	gT = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, u)
	a = m.M
	cc = gT
bj:
	cd = 0
	if cd <= cc {
		goto bk
	}
	J = u
	K = 985
	L = cd
	goto e
bi:
	gU = m.Env.PyObject_SetAttr(m, c, ca, u)
	a = m.M
	cc = gU
	goto bj
bk:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	gV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[188])))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if ch == 0 {
		goto bl
	}
	gX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	v = gX
bm:
	if v != 0 {
		goto bn
	}
	p = 986
	goto c
bl:
	gY = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	v = gY
	goto bm
bn:
	gZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[189])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if cj == 0 {
		goto bo
	}
	g1 = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, ci, v)
	a = m.M
	ck = g1
bp:
	cl = 0
	if cl <= ck {
		goto bq
	}
	J = v
	K = 986
	L = cl
	goto e
bo:
	g2 = m.Env.PyObject_SetAttr(m, c, ci, v)
	a = m.M
	ck = g2
	goto bp
bq:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	co = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[190])))
	a8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[191])))
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, g3, a8, g4)
	a = m.M
	if ad == 0 {
		goto br
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		l = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	l = ad
S:
	g8 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[185])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ct == 0 {
		goto bs
	}
	ha = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	P = ha
bt:
	if P != 0 {
		goto bu
	}
	aw = 988
	X = l
z:
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto T
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	e = 0
	f = 0
	g = aw
	goto a
A:
	p = 988
	goto c
br:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bv
	}
	g5 = m.G18
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, cq, g6)
	a = m.M
	if g7 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cr = Fn10904(m, a8)
	a = m.M
	if cr == 0 {
		goto A
	}
	l = cr
	goto S
bs:
	hb = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	P = hb
	goto bt
bu:
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hd = m.G23
	if hc == hd {
		goto bw
	}
	Q = 0
	cy = b + 68
	cz = -2147483647
	ae = l
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	E = Fn10894(m, ae, cy, cz)
	a = m.M
	if Q == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	if E == 0 {
		goto A
	}
	he = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[192])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if cH == 0 {
		goto by
	}
	hg = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, E)
	a = m.M
	cI = hg
bz:
	cJ = 0
	if cJ <= cI {
		goto bA
	}
	J = E
	K = 988
	L = cJ
	goto e
bw:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu + 1
bB:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cv + 1
bC:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	Q = ba
	cy = b + 64
	cz = 2
	ae = a9
	goto bx
by:
	hh = m.Env.PyObject_SetAttr(m, c, cG, E)
	a = m.M
	cI = hh
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	hi = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[193])))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hj)+76))
	if cN == 0 {
		goto bD
	}
	hk = m.G10
	hl = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, hk)
	a = m.M
	cO = hl
bE:
	cP = 0
	if cP <= cO {
		goto bF
	}
	e = cP
	f = 0
	g = 990
	goto a
bD:
	hm = m.G10
	hn = m.Env.PyObject_SetAttr(m, c, cM, hm)
	a = m.M
	cO = hn
	goto bE
bF:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[194])))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[195])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if cT == 0 {
		goto bG
	}
	hp = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, cR)
	a = m.M
	cU = hp
bH:
	cV = 0
	if cV <= cU {
		goto bI
	}
	e = cV
	f = 0
	g = 991
	goto a
bG:
	hq = m.Env.PyObject_SetAttr(m, c, cS, cR)
	a = m.M
	cU = hq
	goto bH
bI:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[196])))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[197])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if cZ == 0 {
		goto bJ
	}
	hs = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, c, cY, cX)
	a = m.M
	c0 = hs
bK:
	c1 = 0
	if c1 <= c0 {
		goto bL
	}
	e = c1
	f = 0
	g = 992
	goto a
bJ:
	ht = m.Env.PyObject_SetAttr(m, c, cY, cX)
	a = m.M
	c0 = ht
	goto bK
bL:
	hu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[198])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if c3 == 0 {
		goto bM
	}
	hw = m.G5
	hx = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, hw)
	a = m.M
	c4 = hx
bN:
	c5 = 0
	if c5 <= c4 {
		goto bO
	}
	e = c5
	f = 0
	g = 994
	goto a
bM:
	hy = m.G5
	hz = m.Env.PyObject_SetAttr(m, c, c2, hy)
	a = m.M
	c4 = hz
	goto bN
bO:
	hA = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[199])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if c7 == 0 {
		goto bP
	}
	hC = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, bO)
	a = m.M
	c8 = hC
bQ:
	bb = 0
	if bb <= c8 {
		goto bR
	}
	e = bb
	f = 0
	g = 996
	goto a
bP:
	hD = m.Env.PyObject_SetAttr(m, c, c6, bO)
	a = m.M
	c8 = hD
	goto bQ
bR:
	hE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[200])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if da == 0 {
		goto bS
	}
	hG = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	w = hG
bT:
	if w != 0 {
		goto bU
	}
	e = bb
	f = 0
	g = 997
	goto a
bS:
	hH = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	w = hH
	goto bT
bU:
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[201])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+76))
	if dc == 0 {
		goto bV
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, w)
	a = m.M
	dd = hK
bW:
	de = 0
	if de <= dd {
		goto bX
	}
	J = w
	K = 997
	L = de
	goto e
bV:
	hL = m.Env.PyObject_SetAttr(m, c, db, w)
	a = m.M
	dd = hL
	goto bW
bX:
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	bc = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[202])))
	hO = m.Env.PyObject_HasAttrWithError(m, d, hN)
	a = m.M
	switch hO + 1 {
	case 0:
		e = bc
		f = bc
		g = 999
		goto a
	case 1:
		goto bY
	default:
	}
	hP = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[202])))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if di == 0 {
		goto bZ
	}
	hR = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	x = hR
b0:
	if x != 0 {
		goto b1
	}
	e = bc
	f = 0
	g = 1000
	goto a
l:
	id = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[203])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if dJ == 0 {
		goto b2
	}
	ig = m.G10
	ih = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, ig)
	a = m.M
	dK = ih
b3:
	dL = 0
	if dL <= dK {
		goto b4
	}
	e = dL
	f = 0
	g = 1005
	goto a
bY:
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[204])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h8)+76))
	if dF == 0 {
		goto b5
	}
	h9 = m.G5
	ia = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, h9)
	a = m.M
	dG = ia
b6:
	dH = 0
	if dH <= dG {
		goto l
	}
	e = dH
	f = 0
	g = 1003
	goto a
bZ:
	hS = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	x = hS
	goto b0
b1:
	hT = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[204])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if dk == 0 {
		goto b7
	}
	hV = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, x)
	a = m.M
	dl = hV
b8:
	dm = 0
	if dm <= dl {
		goto b9
	}
	J = x
	K = 1000
	L = dm
	goto e
b7:
	hW = m.Env.PyObject_SetAttr(m, c, dj, x)
	a = m.M
	dl = hW
	goto b8
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	dp = 1001
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[205])))
	y = Fn10883(m, hY)
	a = m.M
	if y == 0 {
		p = dp
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h0 = m.G23
	if hZ == h0 {
		goto ca
	}
	af = y
	bf = 0
	du = b + 68
	dv = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	F = Fn10894(m, af, du, dv)
	a = m.M
	Fn10863(m, bf)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	if F == 0 {
		p = dp
		goto c
	}
	h3 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[206])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(h4)+76))
	if dz == 0 {
		goto cc
	}
	h5 = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, F)
	a = m.M
	dA = h5
cd:
	dB = 0
	if dB <= dA {
		goto ce
	}
	J = F
	K = 1001
	L = dB
	goto e
ca:
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dq {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dq + 1
cf:
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr + 1
cg:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	af = bd
	bf = be
	du = b + 64
	dv = 2
	goto cb
cc:
	h6 = m.Env.PyObject_SetAttr(m, c, dy, F)
	a = m.M
	dA = h6
	goto cd
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto l
b5:
	ib = m.G5
	ic = m.Env.PyObject_SetAttr(m, c, dE, ib)
	a = m.M
	dG = ic
	goto b6
b2:
	ii = m.G10
	ij = m.Env.PyObject_SetAttr(m, c, dI, ii)
	a = m.M
	dK = ij
	goto b3
b4:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, R, b+140, b+136, b+132)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dM + 1
ch:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = m.Env.PyObject_VectorcallMethod(m, il, b+64, int32(-2147483647), bg)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	dP = 1007
	if n == 0 {
		j = bg
		k = dP
		goto b
	}
	im = m.G9
	if n == im {
		goto ad
	}
	in = m.G10
	if n == in {
		goto ad
	}
	io = m.G5
	if n != io {
		goto ci
	}
ad:
	ip = m.G9
	dR = base.B2i32(n == ip)
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if dR == 0 {
		goto af
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dU + 1
ck:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483647), bh)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	dX = 1008
	if G == 0 {
		j = bh
		k = dX
		goto b
	}
	is = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[209])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(it)+76))
	if dZ == 0 {
		goto cl
	}
	iu = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, G)
	a = m.M
	d0 = iu
cm:
	if 0 <= d0 {
		goto cn
	}
	j = G
	k = dX
b:
	Fn10863(m, j)
	a = m.M
	i8 = m.G4
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = Fn10884(m, R, i9)
	a = m.M
	if ja == 0 {
		goto co
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+88))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = eD
	if ar == eD {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10887(m, R, jb, jc, jd)
	a = m.M
cp:
	jk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[210])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jl)+76))
	if eH == 0 {
		goto cq
	}
	jm = m.G5
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jm)
	a = m.M
	eI = jn
cr:
	eJ = 0
	if eJ <= eI {
		goto cs
	}
	e = eJ
	f = 0
	g = 1017
	goto a
af:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10863(m, jh)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ji = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10863(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	jj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10863(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto cp
ci:
	dQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cj
	}
	j = n
	k = dP
	goto b
cl:
	iv = m.Env.PyObject_SetAttr(m, c, dY, G)
	a = m.M
	d0 = iv
	goto cm
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[186])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d4 == 0 {
		goto ct
	}
	iy = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, d, d3)
	a = m.M
	z = iy
cu:
	d5 = 1009
	if z != 0 {
		goto cv
	}
	j = 0
	k = d5
	goto b
ct:
	iz = m.Env.PyObject_GetAttr(m, d, d3)
	a = m.M
	z = iz
	goto cu
cv:
	iA = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[211])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if d7 == 0 {
		goto cw
	}
	iC = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, z)
	a = m.M
	d8 = iC
cx:
	if d8 < 0 {
		j = z
		k = d5
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto ai
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	iE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[188])))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if ec == 0 {
		goto cy
	}
	iG = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, d, eb)
	a = m.M
	A = iG
cz:
	ed = 1010
	if A != 0 {
		goto cA
	}
	j = 0
	k = ed
	goto b
cw:
	iD = m.Env.PyObject_SetAttr(m, c, d6, z)
	a = m.M
	d8 = iD
	goto cx
cy:
	iH = m.Env.PyObject_GetAttr(m, d, eb)
	a = m.M
	A = iH
	goto cz
cA:
	iI = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[212])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if ef == 0 {
		goto cB
	}
	iK = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, A)
	a = m.M
	eg = iK
cC:
	if eg < 0 {
		j = A
		k = ed
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	iM = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[206])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ek == 0 {
		goto cD
	}
	iO = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, c, ej)
	a = m.M
	B = iO
cE:
	el = 1011
	if B != 0 {
		goto cF
	}
	j = 0
	k = el
	goto b
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ee, A)
	a = m.M
	eg = iL
	goto cC
cD:
	iP = m.Env.PyObject_GetAttr(m, c, ej)
	a = m.M
	B = iP
	goto cE
cF:
	iQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[213])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if en == 0 {
		goto cG
	}
	iS = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, c, em, B)
	a = m.M
	eo = iS
cH:
	if eo < 0 {
		j = B
		k = el
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto ak
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[204])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto cI
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	C = iW
cJ:
	et = 1012
	if C != 0 {
		goto cK
	}
	j = 0
	k = et
	goto b
cG:
	iT = m.Env.PyObject_SetAttr(m, c, em, B)
	a = m.M
	eo = iT
	goto cH
cI:
	iX = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	C = iX
	goto cJ
cK:
	iY = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[214])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if ev == 0 {
		goto cL
	}
	i0 = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, c, eu, C)
	a = m.M
	ew = i0
cM:
	if ew < 0 {
		j = C
		k = et
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ex {
		goto al
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ey
	if ey != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	i2 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[203])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if eA == 0 {
		goto cN
	}
	i4 = m.G9
	i5 = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, c, ez, i4)
	a = m.M
	eB = i5
cO:
	eC = 0
	if eC <= eB {
		goto af
	}
	j = eC
	k = 1013
	goto b
cL:
	i1 = m.Env.PyObject_SetAttr(m, c, eu, C)
	a = m.M
	ew = i1
	goto cM
cN:
	i6 = m.G9
	i7 = m.Env.PyObject_SetAttr(m, c, ez, i6)
	a = m.M
	eB = i7
	goto cO
co:
	je = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10887(m, R, je, jf, jg)
	a = m.M
	p = k
	goto c
cq:
	jo = m.G5
	jp = m.Env.PyObject_SetAttr(m, c, eG, jo)
	a = m.M
	eI = jp
	goto cr
cs:
	jq = m.G9
	if i == jq {
		goto am
	}
	jr = m.G10
	if i == jr {
		goto am
	}
	js = m.G5
	if i != js {
		goto cP
	}
am:
	jt = m.G9
	eM = base.B2i32(i == jt)
cQ:
	if eM != 0 {
		goto cR
	}
	eN = 0
	bm = eN
	bn = eN
cS:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		Z = bm
		aa = bn
		ab = ft
		goto K
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	Z = bm
	aa = bn
	ab = fv
	goto K
cP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eK <= eL {
		eM = eL
		goto cQ
	}
	e = eK
	f = 0
	g = 1018
	goto a
cR:
	ju = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[215])))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eP == 0 {
		goto cT
	}
	jw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	D = jw
cU:
	if D != 0 {
		goto cV
	}
	p = 1019
	goto c
cT:
	jx = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	D = jx
	goto cU
cV:
	eQ = 1019
	eR = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[216])))
	S = Fn10883(m, jz)
	a = m.M
	if S == 0 {
		eS = 0
		ai = eS
		aj = eR
		Y = D
		ak = eQ
		al = eS
		goto k
	}
	o = Fn11128(m, D, S)
	a = m.M
	if o == 0 {
		ai = 0
		aj = eR
		Y = D
		ak = eQ
		al = S
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eT {
		goto an
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eU
	if eU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	jA = m.G9
	if o == jA {
		goto ap
	}
	jB = m.G10
	if o == jB {
		goto ap
	}
	jC = m.G5
	if o != jC {
		goto cW
	}
ap:
	jD = m.G9
	eY = base.B2i32(o == jD)
cX:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eY == 0 {
		goto cY
	}
	jF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[217])))
	if as == 0 {
		goto cZ
	}
	jG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	H = jG
c0:
	if H != 0 {
		goto c1
	}
	p = 1021
	goto c
cW:
	eX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= eX {
		eY = eX
		goto cX
	}
	aw = 1019
	X = o
	goto z
ar:
	fs = 0
	ax = fs
	ay = fs
	az = fq
	aA = fr
	goto N
f:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c2:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), bj)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if ag != 0 {
		goto c3
	}
	e = q
	f = bj
	g = 1025
	goto a
at:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	q = fb
	goto f
cY:
	jM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[202])))
	if as == 0 {
		goto c4
	}
	jN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	I = jN
c5:
	if I != 0 {
		goto c6
	}
	p = 1024
	goto c
cZ:
	jH = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	H = jH
	goto c0
c1:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[219])))
	T = Fn11122(m, H, jJ, 8, 0)
	a = m.M
	if T == 0 {
		aw = 1021
		X = H
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[220])))
	at = Fn11123(m, T, jL, 255)
	a = m.M
	if at == 0 {
		fq = 1021
		fr = T
		goto ar
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e4 {
		q = at
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e5
	if e5 == 0 {
		fb = at
		fc = T
		goto at
	}
	q = at
	goto f
c4:
	jO = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	I = jO
	goto c5
c6:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[221])))
	U = Fn11122(m, I, jQ, 24, 0)
	a = m.M
	if U == 0 {
		aw = 1024
		X = I
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto av
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[220])))
	au = Fn11123(m, U, jS, 255)
	a = m.M
	if au == 0 {
		fq = 1024
		fr = U
		goto ar
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		q = au
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		q = au
		goto f
	}
	fb = au
	fc = U
	goto at
c3:
	fg = Fn11093(m, ag, q)
	a = m.M
	if 0 <= fg {
		goto c7
	}
	W = 1026
g:
	e = q
	f = ag
	g = W
	goto a
c7:
	if fg == 0 {
		bm = q
		bn = ag
		goto cS
	}
	jV = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[222])))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fi == 0 {
		goto c8
	}
	jX = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, d, fh)
	a = m.M
	r = jX
c9:
	if r != 0 {
		goto da
	}
	W = 1027
	goto g
c8:
	jY = m.Env.PyObject_GetAttr(m, d, fh)
	a = m.M
	r = jY
	goto c9
da:
	jZ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[223])))
	j0 = m.G5
	if bk == j0 {
		goto db
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	j2 = m.G14
	if fj == j2 {
		goto aw
	}
	if j1&268435456 == 0 {
		goto aw
	}
db:
	j3 = m.Env.PyNumber_Remainder(m, bk, r)
	a = m.M
	V = j3
dc:
	if V != 0 {
		goto dd
	}
	ai = q
	aj = ag
	Y = r
	ak = 1027
	al = 0
	goto k
aw:
	j4 = m.Env.PyUnicode_Format(m, bk, r)
	a = m.M
	V = j4
	goto dc
dd:
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto ax
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	ah = Fn10894(m, j6, b+68, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	av = 1027
	if ah == 0 {
		W = av
		goto g
	}
	bl = 0
	Fn10935(m, ah, bl, bl, bl)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		W = av
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		W = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	W = av
	goto g
}
func Fn11244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, gb, b, bd, be, bf, b0, bg, b1, bh, b2, bi, b3, bj, b4, gc int32
	var gd, b5, ge, b6, gf, b7, aA, b8, gg, b9, gh, ca, aB, cb, gi, cc int32
	var gj, cd, aC, gk, bk, gl, bl, aD, ce, cf, aE, cg, ch, ci, aF, cj int32
	var bm, bn, bo, bp, ck, bq, cl, gm, cm, gn, cn, br, gp, co, gq, cp int32
	var bs, gr, cq, gs, cr, ae, gt, cs, ct, gu, gv, gw, G, af, H, cu int32
	var d, o, gx, cv, gy, cw, gz, gA, j, gB, gC, gD, gE, cx, cy, cz int32
	var cA, cB, bt, gF, gG, aG, gH, gI, ag, T, cC, cD, gJ, cE, gK, cF int32
	var gL, gM, k, gN, gO, gP, gQ, cG, cH, cI, cJ, cK, bu, gR, gS, aH int32
	var gT, gU, ah, U, cL, cM, cN, gV, bv, gW, ai, cO, cP, gX, gY, gZ int32
	var cQ, bw, I, g0, cR, g1, cS, g2, g3, p, V, cT, cU, g4, cV, g5 int32
	var cW, g6, g7, J, g8, g9, aI, bx, cX, cY, cZ, c0, c1, aj, q, c2 int32
	var ha, B, c3, c, c4, c5, c6, c7, c8, c9, da, db, ak, dc, al, hb int32
	var hc, r, dd, de, hd, he, hf, hg, df, am, dg, dh, e, f, di, dj int32
	var dk, dl, dm, dn, do, hh, dp, hi, hj, dq, dr, ds, dt, du, hk, dv int32
	var hl, hm, dw, dx, dy, hn, ho, dz, aJ, dA, dB, dC, dD, hp, hq, dE int32
	var hr, dF, hs, ht, dG, dH, hu, dI, hv, dJ, hw, hx, C, hy, dK, hz int32
	var dL, hA, hB, dM, dN, dO, hC, hD, dP, hE, dQ, hF, hG, dR, dS, hH int32
	var dT, hI, dU, hJ, hK, D, hL, dV, hM, dW, hN, hO, dX, dY, dZ, by int32
	var hP, d0, aK, bz, hQ, hR, hS, d1, d2, hT, hU, g, bA, d3, hV, d4 int32
	var d5, K, hW, d6, d7, d8, h, d9, hX, ea, eb, L, ec, ed, ee, aL int32
	var hY, N, ef, hZ, aM, aN, eg, eh, ei, ej, an, ek, el, W, em, O int32
	var en, eo, ep, eq, er, es, et, aO, eu, ev, h0, h1, bB, l, ew, ex int32
	var h2, h3, i, bC, h4, h5, y, h6, h7, aP, bD, ey, ez, eA, eB, ao int32
	var bE, eC, eD, eE, X, eF, eG, eH, eI, eJ, aQ, aR, h8, h9, E, eK int32
	var ia, eL, ib, eM, ic, id, s, eN, eO, ie, ig, aS, aT, eP, eQ, eR int32
	var eS, ap, bF, eT, eU, ih, ii, aq, eV, eW, eX, ij, ik, bG, bH, bI int32
	var eY, bJ, bK, Y, ar, z, eZ, e0, e1, e2, il, im, in, io, e3, e4 int32
	var aU, ip, iq, ir, is, it, as, e5, e6, iu, iv, bL, e7, e8, iw, aV int32
	var aW, ix, iy, iz, e9, fa, bM, fb, fc, F, P, iA, iB, fd, fe, bN int32
	var bO, bP, at, A, ff, fg, fh, fi, iC, iD, iE, iF, iG, bQ, fj, fk int32
	var iH, bR, iI, iJ, iK, bS, iL, iM, iN, iO, bT, iP, iQ, iR, iS, au int32
	var fl, fm, fn, fo, iT, iU, bU, fp, fq, iV, iW, n, t, u, fr, fs int32
	var bV, iX, iY, iZ, aX, aY, ft, fu, fv, v, w, x, Z, aa, ab, ac int32
	var aZ, fw, fx, fy, fz, fA, fB, bW, bX, bY, fC, a0, fD, fE, a1, fF int32
	var fG, fH, bZ, av, aw, ax, ay, fI, fJ, Q, R, S, fK, fL, fM, fN int32
	var a2, fO, fP, a3, fQ, fR, a4, fS, fT, a5, fU, fV, a6, fW, fX, fY int32
	var a7, i0, i1, i2, a8, fZ, f0, a9, f1, f2, ba, f3, f4, bb, f5, f6 int32
	var bc, f7, f8, f9, az int32
	var ga, i3, i4, i5 int64
	_, _, _ = gt, gw, i2
	ad = 0
	gb = m.G0
	b = gb - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	bd = m.G1
	i3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i5
	if l3 == ad {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto k
	}
	if be == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 20997
	gt = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	cs = ae + 4790
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aQ
	}
	ct = 5
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ae+99579, b)
	a = m.M
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f1 {
		goto l
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f2
	if f2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f5 {
		goto n
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f6
	if f6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f7 {
		goto o
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f8
	if f8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	f9 = m.G1
	Fn10885(m, f9+48375, 2000, f9+2805)
	a = m.M
	az = 0
h:
	m.G0 = b + 160
	return az
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fZ {
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f0
	if f0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 20997
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a7+99579, b+32)
	a = m.M
	goto k
e:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	gx = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[227])))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cw == o {
		goto aS
	}
	gz = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, cv)
	a = m.M
	j = gz
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = 2004
a:
	di = 0
	Z = di
	aa = e
	ab = di
	ac = f
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fw {
		goto p
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fx
	if fx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	bW = Z
	bX = aa
	bY = ab
	fC = ac
aV:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	fH = m.G1
	Fn10885(m, fH+48375, fC, fH+2805)
	a = m.M
	bZ = 0
	if bW == bZ {
		Q = bZ
		R = bX
		S = bY
		goto s
	}
	av = bZ
	aw = bW
	ax = bX
	ay = bY
M:
	fI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fI {
		Q = av
		R = ax
		S = ay
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fJ
	if fJ != 0 {
		Q = av
		R = ax
		S = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = av
	R = ax
	S = ay
s:
	if S == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		goto w
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto y
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		az = Q
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fW {
		az = Q
		goto h
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fX
	if fX != 0 {
		az = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	az = Q
	goto h
F:
	bl = 0
	switch l2 + -2 {
	case 0:
		bm = ad
		bn = bl
		bo = bl
		goto N
	case 1:
		ch = ad
		ci = bl
		goto O
	case 2:
		cf = ad
		goto P
	case 3:
		goto aW
	default:
		goto aN
	}
G:
	gc = m.G1
	gd = Fn11038(m, l3, l1+l2<<2, b+64, b+96, l2, be, gc+48604)
	a = m.M
	if gd < 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		aA = b5
		goto aX
	}
	ge = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < b6 {
		goto aY
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = b6 + 1
aY:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	aA = b7
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		aB = b8
		goto aZ
	}
	gg = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b9 {
		goto a0
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b9 + 1
a0:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	aB = ca
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb != 0 {
		aC = cb
		goto a1
	}
	gi = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < cc {
		goto a2
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = cc + 1
a2:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	aC = cd
a1:
	if 1 < uint32(l2) {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gk == 0 {
		fY = l2
		goto L
	}
	bk = l2 + 1
	if bk == 2 {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if gl == 0 {
		fY = bk
		goto L
	}
	G = aC
	af = aA
	H = aB
	goto e
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b2 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	goto I
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b1 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto J
aM:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	goto K
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bn != 0 {
		br = bn
		goto ba
	}
	gm = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cm {
		goto bb
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cm + 1
bb:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	br = cn
ba:
	if bo != 0 {
		bs = bo
		goto bc
	}
	gp = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < co {
		goto bd
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = co + 1
bd:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bs = cp
bc:
	if bm != 0 {
		G = bm
		af = br
		H = bs
		goto e
	}
	gr = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cq {
		goto be
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cq + 1
be:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	G = cr
	af = br
	H = bs
	goto e
O:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	bm = ch
	bn = aF
	bo = ci
	goto N
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ch = cf
	ci = aE
	goto O
aW:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ce {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cf = aD
	goto P
aO:
	cs = ae + 5543
	goto aP
aQ:
	ct = 2
	goto aR
aS:
	gA = m.Env.PyObject_GetAttr(m, d, cv)
	a = m.M
	j = gA
	goto aT
Q:
	fB = 0
	bW = fz
	bX = fB
	bY = fB
	fC = fA
	goto aV
R:
	fz = 0
	fA = fy
	goto Q
b:
	Z = v
	aa = w
	ab = 0
	ac = x
	goto f
z:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		av = ft
		aw = c
		ax = aX
		ay = aY
		goto M
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	av = fv
	aw = c
	ax = aX
	ay = aY
	goto M
S:
	v = t
	w = 0
	x = u
	goto b
bi:
	Fn10863(m, bN)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	Fn10863(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn10863(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	iX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10887(m, aO, iX, iY, iZ)
	a = m.M
	aX = F
	aY = O
	goto z
c:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto S
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = t
	w = 0
	x = u
	goto b
T:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if dj == 0 {
		goto bj
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[196])))
	do = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[186])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dp == 0 {
		goto bk
	}
	hi = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, dn)
	a = m.M
	dq = hi
bl:
	dr = 0
	if dr <= dq {
		goto bm
	}
	v = c
	w = dr
	x = 2016
	goto b
aU:
	gB = m.G9
	if j == gB {
		goto V
	}
	gC = m.G10
	if j == gC {
		goto V
	}
	gD = m.G5
	if j != gD {
		goto bn
	}
V:
	gE = m.G9
	cz = base.B2i32(j == gE)
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	if cz != 0 {
		goto bp
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	aG = 2005
	gH = m.G26
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	ag = Fn10894(m, gI, b+68, -2147483647)
	a = m.M
	if ag == bt {
		e = bt
		f = aG
		goto a
	}
	T = 0
	Fn10935(m, ag, T, T, T)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		e = T
		f = aG
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		e = T
		f = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = T
	f = aG
	goto a
bn:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cx <= cy {
		cz = cy
		goto bo
	}
	n = j
	t = cx
	u = 2004
	goto c
bp:
	gJ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[228])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cF == 0 {
		goto bq
	}
	gL = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	k = gL
br:
	if k != 0 {
		goto bs
	}
	e = 0
	f = 2007
	goto a
bq:
	gM = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	k = gM
	goto br
bs:
	gN = m.G9
	if k == gN {
		goto X
	}
	gO = m.G10
	if k == gO {
		goto X
	}
	gP = m.G5
	if k != gP {
		goto bt
	}
X:
	gQ = m.G9
	cI = base.B2i32(k == gQ)
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	if cI == 0 {
		goto bv
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	aH = 2008
	gT = m.G26
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	ah = Fn10894(m, gU, b+68, -2147483647)
	a = m.M
	if ah == bu {
		e = bu
		f = aH
		goto a
	}
	U = 0
	Fn10935(m, ah, U, U, U)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		e = U
		f = aH
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		e = U
		f = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = U
	f = aH
	goto a
bt:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cG <= cH {
		cI = cH
		goto bu
	}
	n = k
	t = cG
	u = 2007
	goto c
bv:
	cN = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[190])))
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[229])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	I = ai
by:
	g0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[230])))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cS == 0 {
		goto bz
	}
	g2 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, I, cR)
	a = m.M
	p = g2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	V = 2012
	if p != 0 {
		goto bB
	}
	e = 0
	f = V
	goto a
bw:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto Z
	}
	gX = m.G18
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cP, gY)
	a = m.M
	if gZ != 0 {
		goto bC
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cQ
	fz = cQ
	fA = 2012
	goto Q
Z:
	bw = Fn10904(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw != 0 {
		I = bw
		goto by
	}
	fy = 2012
	goto R
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bz:
	g3 = m.Env.PyObject_GetAttr(m, I, cR)
	a = m.M
	p = g3
	goto bA
bB:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[231])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cW == 0 {
		goto bD
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	J = g6
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	if J != 0 {
		goto bF
	}
	fy = 2013
	goto R
bD:
	g7 = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	J = g7
	goto bE
bF:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g9 = m.G23
	if g8 == g9 {
		goto bG
	}
	c1 = b + 64 | 4
	aj = p
	q = 0
	c2 = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ha = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	if B == 0 {
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c3 + 1
bJ:
	c = m.Env.PyObject_Vectorcall(m, aj, c1, c2, B)
	a = m.M
	if q == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if c == ak {
		Z = ak
		aa = ak
		ab = ak
		ac = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bK:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), al)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if r != 0 {
		goto bL
	}
	v = c
	w = al
	x = 2015
	goto b
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cX + 1
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cY {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cY + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	c1 = b + 64
	aj = aI
	q = bx
	c2 = 3
	goto bH
bI:
	am = 0
	if q == am {
		e = am
		f = V
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		e = am
		f = V
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		e = am
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = am
	f = V
	goto a
bL:
	hd = m.G9
	if r == hd {
		goto ag
	}
	he = m.G10
	if r == he {
		goto ag
	}
	hf = m.G5
	if r != hf {
		goto bO
	}
ag:
	hg = m.G9
	dj = base.B2i32(r == hg)
	goto T
bO:
	df = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= df {
		dj = df
		goto T
	}
	n = r
	t = c
	u = 2015
	goto c
bj:
	hp = m.G5
	if H == hp {
		goto bP
	}
	hq = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[184])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if dF == 0 {
		goto bQ
	}
	hs = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, H)
	a = m.M
	dG = hs
bR:
	dH = 0
	if dH <= dG {
		goto i
	}
	Z = c
	aa = 0
	ab = dH
	ac = 2021
	goto f
bk:
	hj = m.Env.PyObject_SetAttr(m, c, do, dn)
	a = m.M
	dq = hj
	goto bl
bm:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[196])))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[202])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if dv == 0 {
		goto bS
	}
	hl = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, dt)
	a = m.M
	dw = hl
bT:
	dx = 0
	if dx <= dw {
		goto bU
	}
	v = c
	w = dx
	x = 2017
	goto b
bS:
	hm = m.Env.PyObject_SetAttr(m, c, du, dt)
	a = m.M
	dw = hm
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dz = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, ho, b+64, int32(-2147483646), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aJ == 0 {
		v = c
		w = dz
		x = 2018
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	aX = 0
	aY = 0
	goto z
i:
	hC = m.G5
	if G == hC {
		goto bW
	}
	hD = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[237])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dQ == 0 {
		goto bX
	}
	hF = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, G)
	a = m.M
	dR = hF
bY:
	dS = 0
	if dS <= dR {
		goto j
	}
	v = c
	w = dS
	x = 2026
	goto b
bP:
	hu = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[238])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dJ == 0 {
		goto bZ
	}
	hw = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	C = hw
b0:
	if C != 0 {
		goto b1
	}
	v = c
	w = al
	x = 2023
	goto b
bQ:
	ht = m.Env.PyObject_SetAttr(m, c, dE, H)
	a = m.M
	dG = ht
	goto bR
bZ:
	hx = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	C = hx
	goto b0
b1:
	hy = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[184])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dL == 0 {
		goto b2
	}
	hA = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, C)
	a = m.M
	dM = hA
b3:
	if 0 <= dM {
		goto b4
	}
	n = C
	t = c
	u = 2023
	goto c
b2:
	hB = m.Env.PyObject_SetAttr(m, c, dK, C)
	a = m.M
	dM = hB
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dN {
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dO
	if dO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	by = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hP
	d0 = b + 68
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[240])))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[241])))
	if bz != hQ {
		goto b5
	}
	d1 = 24
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(aK+d1)))
	if d2 == 0 {
		goto aj
	}
	hT = m.T0[d2].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, d0, -2147483646, 0)
	a = m.M
	g = hT
b7:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	d3 = 2030
	if g == bA {
		v = c
		w = bA
		x = d3
		goto b
	}
	hV = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[242])))
	K = m.Env.X_PyType_Lookup(m, d4, d5)
	a = m.M
	if K == 0 {
		goto b8
	}
	hW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hW)+136))
	if d6 != 0 {
		goto b9
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		h = K
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d7 + 1
	h = K
ak:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	hX = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[243])))
	L = m.Env.X_PyType_Lookup(m, ea, eb)
	a = m.M
	if L == d9 {
		goto ca
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if ed != 0 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ee + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	N = L
	ef = ec
cd:
	hZ = m.G23
	if ef == hZ {
		goto ce
	}
	an = N
	ek = b + 68
	el = -2147483648
	W = 0
cf:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	O = Fn10894(m, an, ek, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if W == em {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto al
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eq
	if eq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	if O == er {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < es {
		goto am
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = et
	if et != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, aO, b+144, b+140, b+136)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	l = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483645), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if l != 0 {
		goto ch
	}
	F = bB
	P = 0
d:
	Fn10863(m, P)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10863(m, iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn10863(m, iB)
	a = m.M
	fd = 2030
	fe = m.G1
	Fn10885(m, fe+48375, fd, fe+2805)
	a = m.M
	Fn10886(m, aO, b+156, b+152, b+148)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	at = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if at == 0 {
		goto D
	}
	A = Fn10936(m, h, at, 0)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	if A == 0 {
		goto D
	}
	iC = m.G9
	if A == iC {
		goto aq
	}
	iD = m.G10
	if A == iD {
		goto aq
	}
	iE = m.G5
	if A != iE {
		goto ci
	}
aq:
	iF = m.G9
	bQ = base.B2i32(A == iF)
cj:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bi
	}
	iH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10926(m, iH, bN, bO, bP)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
D:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10887(m, aO, iI, iJ, iK)
	a = m.M
	Z = c
	aa = F
	ab = O
	ac = fd
	goto f
bW:
	hH = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[246])))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dU == 0 {
		goto ck
	}
	hJ = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	D = hJ
cl:
	if D != 0 {
		goto cm
	}
	v = c
	w = al
	x = 2028
	goto b
bX:
	hG = m.Env.PyObject_SetAttr(m, c, dP, G)
	a = m.M
	dR = hG
	goto bY
ck:
	hK = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	D = hK
	goto cl
cm:
	hL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[237])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+76))
	if dW == 0 {
		goto cn
	}
	hN = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, c, dV, D)
	a = m.M
	dX = hN
co:
	if 0 <= dX {
		goto cp
	}
	n = D
	t = c
	u = 2028
	goto c
cn:
	hO = m.Env.PyObject_SetAttr(m, c, dV, D)
	a = m.M
	dX = hO
	goto co
cp:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
aj:
	hU = m.Env.PyObject_VectorcallDict(m, aK, d0, int32(-2147483646), int32(0))
	a = m.M
	g = hU
	goto b7
b5:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+85)))
	if hR&8 == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	d1 = hS
	goto b6
as:
	n = g
	t = c
	u = 2030
	goto c
b8:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, d5)
	a = m.M
	goto as
b9:
	d8 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, K, g, d4)
	a = m.M
	if d8 == 0 {
		goto as
	}
	h = d8
	goto ak
C:
	bU = 2030
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fp {
		n = g
		t = c
		u = bU
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fq
	if fq != 0 {
		n = g
		t = c
		u = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = g
	t = c
	u = bU
	goto c
ca:
	iT = m.G4
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto C
cb:
	aL = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, L, g, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if aL == 0 {
		goto C
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	N = aL
	ef = hY
	goto cd
ce:
	aM = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg + 1
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	an = aN
	ek = b + 64
	el = 1
	W = aM
	goto cf
au:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn10863(m, iO)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	iP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10863(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10863(m, iQ)
	a = m.M
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[247])))
	au = Fn10936(m, h, iS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if au != 0 {
		goto cs
	}
	Z = c
	aa = X
	ab = O
	ac = d3
	goto f
ct:
	Fn10863(m, bJ)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	Fn10863(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	Fn10863(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	iL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10887(m, aQ, iL, iM, iN)
	a = m.M
	goto au
ch:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[242])))
	i = Fn11081(m, l, h3)
	a = m.M
	if i == 0 {
		F = bB
		P = l
		goto d
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[243])))
	y = Fn11081(m, l, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	if y == bC {
		goto aw
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h7 = m.G23
	if h6 == h7 {
		goto cu
	}
	ao = y
	bE = bC
	eC = b + 68
	eD = -2147483648
cv:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	X = Fn10894(m, ao, eC, eD)
	a = m.M
	Fn10863(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	if X == eH {
		goto aw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, aQ, b+132, b+128, b+124)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[248])))
	E = Fn10883(m, h9)
	a = m.M
	if E != 0 {
		goto cw
	}
	eK = 0
	bG = eK
	bH = eK
	bI = aR
az:
	Fn10863(m, bH)
	a = m.M
	Fn10863(m, bG)
	a = m.M
	Fn10863(m, bI)
	a = m.M
	eY = m.G1
	Fn10885(m, eY+48375, 2031, eY+2805)
	a = m.M
	Fn10886(m, aQ, b+148, b+152, b+156)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	Y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	ar = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ar == 0 {
		aW = Y
		goto E
	}
	z = Fn10936(m, i, ar, 0)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if z == 0 {
		aW = Y
		goto E
	}
	il = m.G9
	if z == il {
		goto aC
	}
	im = m.G10
	if z == im {
		goto aC
	}
	in = m.G5
	if z != in {
		goto cx
	}
aC:
	io = m.G9
	bL = base.B2i32(z == io)
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	if bL < 0 {
		aW = Y
		goto E
	}
	if bL != 0 {
		goto ct
	}
	iw = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10926(m, iw, bJ, bK, Y)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = aV
E:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10887(m, aQ, ix, iy, iz)
	a = m.M
	F = X
	P = aW
	goto d
aw:
	bM = 0
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fb {
		F = bM
		P = l
		goto d
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc != 0 {
		F = bM
		P = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	F = bM
	P = l
	goto d
cu:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ey + 1
cz:
	ez = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	ao = aP
	bE = bD
	eC = b + 64
	eD = 1
	goto cv
cB:
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto au
cx:
	iv = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bL = iv
	goto cy
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	ip = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10863(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	iq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn10863(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aU
	ir = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10863(m, ir)
	a = m.M
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[247])))
	as = Fn10936(m, i, it, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto aH
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if as != 0 {
		goto cB
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	F = X
	P = iu
	goto d
cw:
	ia = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[249])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if eM == 0 {
		goto cD
	}
	ic = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, E, eL)
	a = m.M
	s = ic
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	if s != 0 {
		goto cF
	}
	bG = 0
	bH = E
	bI = aR
	goto az
cD:
	id = m.Env.PyObject_GetAttr(m, E, eL)
	a = m.M
	s = id
	goto cE
cF:
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ig = m.G23
	if ie == ig {
		goto cG
	}
	ap = s
	bF = 0
	eT = -2147483645
	eU = b + 64 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	aq = Fn10894(m, ap, eU, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	Fn10863(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aJ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eX
	if aq != 0 {
		goto cC
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bG = ik
	bH = eX
	bI = ij
	goto az
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP + 1
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	ap = aT
	bF = aS
	eT = 4
	eU = b + 64
	goto cH
ci:
	iG = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bQ = iG
	goto cj
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aX = X
	aY = O
	goto z
}
func Fn11260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, gF, b, cu, a5, cv, bD, cw, bE, cx, bF, cy, gG, gH, bG, cz int32
	var bH, cA, bI, cB, a6, gI, gJ, gK, gL, gM, cC, cD, bJ, bK, gN, bL int32
	var bM, al, am, gO, gP, gQ, gR, cE, an, cF, bN, C, gS, gT, av, D int32
	var O, gU, gV, e, G, cG, cH, gW, gX, f, H, gY, gZ, j, K, cI int32
	var cJ, g0, bO, g1, aw, cK, cL, g2, g3, g4, cM, L, g5, cN, g6, cO int32
	var g7, g8, B, bP, a7, cP, cQ, cR, g9, ha, cS, ao, cT, bQ, cU, cV int32
	var cW, cX, bR, k, cY, cZ, bS, hb, c0, hc, c1, hd, he, E, c2, c3 int32
	var hf, hg, c, c4, bT, c5, c6, c7, c8, hh, hi, c9, l, da, db, ap int32
	var ax, hj, bU, U, hk, dc, bV, dd, bW, de, hl, V, I, J, hm, df int32
	var hn, dg, ho, hp, n, hq, hr, hs, ht, dh, di, dj, dk, bX, hu, dl int32
	var a8, bY, hv, hw, hx, dm, dn, hy, hz, ay, do, dp, dq, hA, hB, aq int32
	var dr, ds, dt, hC, hD, du, o, dv, dw, dx, hE, dy, hF, dz, hG, hH int32
	var i, dA, a9, dB, dC, hI, hJ, dD, hK, hL, hM, W, dE, hN, hO, dF int32
	var hP, hQ, hR, X, hS, hT, bZ, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, b0, dY, dZ, b1, b2, b3, d0 int32
	var d1, ar, b4, d2, hU, Y, P, hV, d3, hW, hX, hY, hZ, h0, b5, d4 int32
	var b6, d5, h1, d6, b7, d7, h2, h3, b8, d8, p, d9, ea, h4, h5, eb int32
	var Z, ec, ed, h6, h7, d, ee, az, ef, eg, eh, h8, h9, aA, aB, ei int32
	var ej, b9, ca, ek, el, aa, ba, bb, aC, ia, Q, em, en, cb, cc, ib int32
	var eo, ic, ep, id, ie, as, eq, er, cd, ig, ih, bc, es, et, eu, ev int32
	var bd, ii, ij, R, ik, ew, il, ex, im, in, F, ey, ez, eA, io, ip int32
	var eB, at, eC, ce, eD, eE, eF, cf, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var iq, eO, eP, eQ, cg, ir, be, ab, bf, bg, ac, is, it, iu, iv, eR int32
	var eS, eT, iw, aD, eU, ix, iy, iz, ch, ad, iA, aE, eV, iB, iC, iD int32
	var ci, ae, iE, iF, eW, iG, iH, eX, eY, eZ, e0, e1, aF, e2, e3, e4 int32
	var e5, e6, e7, S, cj, e8, e9, iI, bh, fa, bi, bj, fb, ck, cl, cm int32
	var aG, aH, aI, aJ, aK, fc, aL, fd, aM, aN, bk, fe, ff, fg, fh, fi int32
	var fj, fk, N, cn, iJ, fl, fm, co, fn, aO, fo, cp, fp, fq, aP, aQ int32
	var fr, fs, ft, bl, fu, fv, fw, fx, fy, fz, au, bm, bn, iK, iL, bo int32
	var fA, fB, fC, fD, fE, fF, bp, fG, fH, fI, cq, af, ag, ah, ai, aj int32
	var ak, fJ, bq, fK, fL, fM, fN, aR, fO, fP, T, cr, cs, br, fQ, fR int32
	var fS, fT, fU, fV, bs, g, q, r, s, t, u, h, v, w, x, y int32
	var z, A, bt, fW, fX, fY, fZ, f0, f1, bu, f2, f3, bv, f4, f5, f6 int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, bw int32
	var gs, gt, bx, gu, gv, by, gw, gx, a3, bz, iM, iN, iO, bA, gy, gz int32
	var bB, gA, gB, bC, gC, gD, gE, a4 int32
	var iP, iQ int64
	_, _, _ = gK, iL, iO
	ct = 0
	gF = m.G0
	b = gF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iQ
	if l3 == ct {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto c
	}
	if a5 == 0 {
		goto ae
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aU
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 60111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 20997
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a6+99579, b)
	a = m.M
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB == 0 {
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gA {
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gB
	if gB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == 0 {
		goto m
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gC {
		goto m
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gD
	if gD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
m:
	gE = m.G1
	Fn10885(m, gE+60093, 2328, gE+2805)
	a = m.M
	a4 = 0
e:
	m.G0 = b + 128
	return a4
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bA == 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gy {
		goto d
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gz
	if gz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 60111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz + 20997
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bz+99579, b+32)
	a = m.M
	goto c
aX:
	a3 = am + 2
	goto b
aY:
	a3 = am + 3
	goto b
aZ:
	a3 = l2 + bK
	goto b
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[253])))
	av = Fn10881(m, gT, C, C, C, C)
	a = m.M
	if av != 0 {
		goto a0
	}
	D = 0
	g = D
	q = C
	r = D
	s = D
	t = D
	u = D
	h = D
	v = 2335
	w = D
	x = D
	y = D
	z = D
	A = D
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt == 0 {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fW {
		goto n
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fX
	if fX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	f6 = m.G1
	Fn10885(m, f6+60093, v, f6+2805)
	a = m.M
	aS = 0
	aT = q
	aU = r
	aV = s
	aW = t
	aX = u
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
a1:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	if aV == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aW == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if aU == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if a1 == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
x:
	if a0 == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	if aT == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	if aY == 0 {
		goto A
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gn {
		goto A
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gp
	if gp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gq {
		goto B
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr
	if gr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto C
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto C
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		a4 = aS
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gw {
		a4 = aS
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gx
	if gx != 0 {
		a4 = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a4 = aS
	goto e
ah:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bM = l2
		goto a2
	}
	bJ = b + 64 + l2<<2
	bK = 0
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gN == 0 {
		goto aZ
	}
	bL = bK + 1
	if cD^bL != 3 {
		bJ = bJ + 4
		bK = bL
		goto a3
	}
	bM = l2 + bL
a2:
	if uint32(l2) < 3 {
		goto f
	}
	al = b + 64 + bM<<2
	am = bM
a4:
	gO = *(*int32)(unsafe.Add(a, uint32(al)))
	if gO == 0 {
		a3 = am
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gP != 0 {
		goto a5
	}
	a3 = am + 1
	goto b
aU:
	gL = m.G1
	gM = Fn11038(m, l3, cv, b+80, b+64, l2, a5, gL+60111)
	a = m.M
	if gM < 0 {
		goto c
	}
	goto ah
ae:
	if l2 != 3 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cz + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	goto f
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	gG = m.G1
	gH = Fn11038(m, l3, cv, b+80, b+64, l2, a5, gG+60111)
	a = m.M
	if gH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto ah
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	goto af
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	goto ag
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if gQ == 0 {
		goto aX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if gR == 0 {
		goto aY
	}
	cE = am + 4
	if cE != 3 {
		al = al + 16
		am = cE
		goto a4
	}
	goto f
a0:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[254])))
	e = Fn10881(m, gV, O, O, O, O)
	a = m.M
	if e == 0 {
		G = 0
		g = G
		q = O
		r = G
		s = G
		t = G
		u = av
		h = G
		v = 2336
		w = G
		x = G
		y = G
		z = G
		A = G
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[255])))
	f = m.Env.PyNumber_Add(m, cF, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f == 0 {
		H = 0
		g = H
		q = O
		r = H
		s = H
		t = H
		u = e
		h = H
		v = 2338
		w = H
		x = H
		y = H
		z = H
		A = H
		goto a
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[256])))
	j = m.Env.PyNumber_Add(m, cF, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j == 0 {
		K = 0
		g = K
		q = O
		r = K
		s = f
		t = K
		u = e
		h = K
		v = 2339
		w = K
		x = K
		y = K
		z = K
		A = K
		goto a
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	cJ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[190])))
	bO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[257])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bO, g1)
	a = m.M
	if aw == cI {
		goto bc
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		L = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK + 1
	L = aw
aj:
	g5 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[258])))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cO == 0 {
		goto bd
	}
	g7 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, L, cN)
	a = m.M
	B = g7
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	bP = 2340
	if B != 0 {
		goto bf
	}
	a7 = 0
	fQ = L
	fR = a7
	fS = a7
	fT = bP
	fU = a7
	fV = a7
bg:
	bs = 0
	g = fQ
	q = fR
	r = bs
	s = f
	t = j
	u = e
	h = fS
	v = fT
	w = fU
	x = fV
	y = bs
	z = bs
	A = bs
	goto a
E:
	br = 0
	fQ = br
	fR = cr
	fS = br
	fT = cs
	fU = br
	fV = br
	goto bg
ak:
	cr = 0
	cs = 2340
	goto E
bc:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bh
	}
	g2 = m.G18
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cL, g3)
	a = m.M
	if g4 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cM = Fn10904(m, bO)
	a = m.M
	if cM == 0 {
		goto ak
	}
	L = cM
	goto aj
bd:
	g8 = m.Env.PyObject_GetAttr(m, L, cN)
	a = m.M
	B = g8
	goto be
bf:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto al
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cS = 0
	ao = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483646), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto F
	}
	bQ = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		cV = bQ
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU
bj:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	if ao == cX {
		cr = cS
		cs = bP
		goto E
	}
	bR = 0
	k = Fn11075(m, ao, 1, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	if k == bR {
		cr = bR
		cs = bP
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		goto am
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ
	if cZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	hb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[260])))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if c1 == bS {
		goto bk
	}
	hd = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, e, c0)
	a = m.M
	E = hd
bl:
	if E == 0 {
		goto an
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c2 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	c3 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c4 < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
G:
	if c == 0 {
		goto an
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c9 = 0
	l = m.Env.PyObject_VectorcallMethod(m, hi, b+80, int32(-2147483646), c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if l != 0 {
		goto bp
	}
	ap = 0
	g = ap
	q = c9
	r = c
	s = f
	t = j
	u = e
	h = ap
	v = 2343
	w = ap
	x = ap
	y = ap
	z = ap
	A = k
	goto a
bk:
	he = m.Env.PyObject_GetAttr(m, e, c0)
	a = m.M
	E = he
	goto bl
an:
	T = 0
	g = T
	q = T
	r = T
	s = f
	t = j
	u = e
	h = T
	v = 2342
	w = T
	x = T
	y = T
	z = T
	A = k
	goto a
bn:
	bT = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c6 = bT
br:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto G
bq:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5
	goto br
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bU = hj
bs:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bt
	}
	hk = m.G5
	if U != hk {
		goto bu
	}
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dc != 0 {
		bU = dc
		goto bs
	}
	bV = 0
	V = bV
	I = bV
	J = bV
bv:
	hm = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[264])))
	hn = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dg == 0 {
		goto bw
	}
	ho = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, bN, df)
	a = m.M
	n = ho
bx:
	if n != 0 {
		goto by
	}
	d1 = 2345
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = d1
g:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	hU = m.G18
	if d2 == b4 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(hU)))
	if Y == P {
		goto H
	}
	hV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hV)+84))
	if d3&67108864 == 0 {
		goto bA
	}
	hW = Fn10905(m, Y, P)
	a = m.M
	b8 = hW
ap:
	if b8 == 0 {
		goto h
	}
H:
	d8 = m.G1
	Fn10885(m, d8+60093, ar, d8+2805)
	a = m.M
	Fn10886(m, ax, b+120, b+124, b+116)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d9 + 1
bB:
	ea = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[266])))
	eb = 0
	Z = Fn10881(m, h5, b+80, 1, eb, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	ec = 2351
	if Z != 0 {
		goto bC
	}
	ed = 0
	ck = ed
	cl = ec
	cm = ed
aq:
	aG = 0
	aH = ck
	aI = cl
	aJ = cm
i:
	aK = aG
	fc = aH
	aL = 0
	fd = aI
	aM = aJ
bD:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if aL == bk {
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ff
	if ff != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto K
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	N = *(*int32)(unsafe.Add(a, uint32(fk)))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(fk))) = cn
	if N == cn {
		goto bE
	}
	iJ = m.G5
	if N != iJ {
		goto bF
	}
bE:
	if N == 0 {
		goto L
	}
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto L
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	fp = 0
	fq = cn
	aP = fp
	aQ = fp
bG:
	Fn10886(m, aN, b+112, b+108, b+104)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fr {
		goto ar
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fs
	if fs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fq
	if bl == 0 {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	if aQ == 0 {
		goto N
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fw {
		goto N
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx
	if fx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	if aP == 0 {
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fy {
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fz
	if fz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if iK == au {
		goto as
	}
	iL = m.Env.PyException_SetTraceback(m, bn, au)
	a = m.M
as:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bn
	if bo == 0 {
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fA {
		goto P
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fB
	if fB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	if bm == 0 {
		goto Q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Q:
	if au == 0 {
		goto R
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fE {
		goto R
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fF
	if fF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	fG = fc
	fH = fd
	fI = bp
bH:
	cq = 0
	af = cq
	ag = fG
	ah = cq
	ai = fH
	aj = fI
	ak = cq
S:
	fJ = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V
	if bq == 0 {
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto T
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
T:
	if I == 0 {
		goto U
	}
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aR = 0
	if J == aR {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = af
	q = ag
	r = c
	s = f
	t = j
	u = e
	h = ah
	v = ai
	w = aR
	x = aj
	y = ak
	z = l
	A = k
	goto a
bu:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bI:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = de + 1
bJ:
	hl = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	V = U
	I = bW
	J = hl
	goto bv
bw:
	hp = m.Env.PyObject_GetAttr(m, bN, df)
	a = m.M
	n = hp
	goto bx
h:
	fG = b4
	fH = ar
	fI = 0
	goto bH
at:
	aG = cd
	aH = d
	aI = fb
	aJ = 0
	goto i
au:
	is = m.G9
	if an == is {
		goto av
	}
	it = m.G10
	if an == it {
		goto av
	}
	iu = m.G5
	if an != iu {
		goto bK
	}
av:
	iv = m.G9
	eT = base.B2i32(an == iv)
bL:
	if eT != 0 {
		goto bM
	}
	S = ac
V:
	cj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	if cj != 0 {
		goto bN
	}
	e8 = 0
	g = e8
	q = be
	r = c
	s = f
	t = j
	u = e
	h = e8
	v = 2366
	w = ab
	x = bf
	y = bg
	z = l
	A = S
	goto a
by:
	hq = m.G9
	if n == hq {
		goto aw
	}
	hr = m.G10
	if n == hr {
		goto aw
	}
	hs = m.G5
	if n != hs {
		goto bO
	}
aw:
	ht = m.G9
	di = base.B2i32(n == ht)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto ax
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if di == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bX = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hu
	dl = b + 84
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[268])))
	bY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[241])))
	if bY != hv {
		goto bQ
	}
	dm = 24
bR:
	dn = *(*int32)(unsafe.Add(a, uint32(a8+dm)))
	if dn == 0 {
		goto az
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, dl, -2147483646, 0)
	a = m.M
	ay = hy
bS:
	if ay != 0 {
		goto bT
	}
	d1 = 2346
	goto bz
W:
	d0 = 0
	af = d0
	ag = b1
	ah = d0
	ai = b2
	aj = b3
	ak = aq
	goto S
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b0 = 2345
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		ar = b0
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		ar = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ar = b0
	goto g
bO:
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dh < 0 {
		goto bU
	}
	di = dh
	goto bP
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if aq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = 2347
	goto g
az:
	hz = m.Env.PyObject_VectorcallDict(m, a8, dl, int32(-2147483646), int32(0))
	a = m.M
	ay = hz
	goto bS
bQ:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+85)))
	if hw&8 == 0 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	dm = hx
	goto bR
bT:
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
bW:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	du = 0
	o = m.Env.PyObject_VectorcallMethod(m, hD, b+80, int32(-2147483646), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aC
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if o == 0 {
		b1 = du
		b2 = 2359
		b3 = 0
		goto W
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	hE = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[271])))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dz == dx {
		goto bY
	}
	hG = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, e, dy)
	a = m.M
	i = hG
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dA = 2360
	a9 = 0
	if i == a9 {
		b1 = a9
		b2 = dA
		b3 = o
		goto W
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hI = m.G11
	hJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[272])))
	if dC == hI {
		goto b1
	}
	hK = m.G33
	if dC != hK {
		goto b2
	}
b1:
	hL = Fn11210(m, o, dD)
	a = m.M
	W = hL
b3:
	if W != 0 {
		goto b4
	}
	af = 0
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
bY:
	hH = m.Env.PyObject_GetAttr(m, e, dy)
	a = m.M
	i = hH
	goto bZ
b2:
	hM = m.Env.PyObject_GetItem(m, o, dD)
	a = m.M
	W = hM
	goto b3
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hN = m.G11
	hO = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[273])))
	if dE == hN {
		goto b5
	}
	hP = m.G33
	if dE != hP {
		goto b6
	}
b5:
	hQ = Fn11210(m, o, dF)
	a = m.M
	X = hQ
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	if X != 0 {
		goto b8
	}
	af = W
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
b6:
	hR = m.Env.PyObject_GetItem(m, o, dF)
	a = m.M
	X = hR
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bZ = m.Env.PyObject_VectorcallMethod(m, hT, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto aG
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dP
	if bZ == dP {
		b1 = dM
		b2 = dA
		b3 = o
		goto W
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	if I == dQ {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	dV = 0
	if J == dV {
		goto Z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto Z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	be = dV
	ab = bZ
	bf = o
	bg = aq
	ac = k
	goto au
bA:
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if -1 < hY {
		goto j
	}
	if -1 < d3 {
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hZ&1073741824 == 0 {
		goto j
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if h0&64 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if b5 == 0 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if d4 < 1 {
		goto h
	}
	b6 = b5 + 16
	d5 = d4
ca:
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if h1 == P {
		goto H
	}
	d6 = d5 + -1
	if d6 == 0 {
		goto h
	}
	b6 = b6 + 4
	d5 = d6
	goto ca
j:
	h3 = m.Env.PyErr_GivenExceptionMatches(m, Y, P)
	a = m.M
	b8 = h3
	goto ap
b9:
	b7 = Y
cb:
	if b7 == 0 {
		goto cc
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if d7 != P {
		b7 = d7
		goto cb
	}
	goto H
cc:
	h2 = m.G21
	b8 = base.B2i32(P == h2)
	goto ap
bC:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[265])))
	d = Fn10888(m, Z, h7)
	a = m.M
	if d == 0 {
		ee = 0
		aG = Z
		aH = ee
		aI = ec
		aJ = ee
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	if az == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cd:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G23
	if h8 == h9 {
		goto ce
	}
	aa = d
	ba = -2147483645
	bb = b + 80 | 4
	aC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	ia = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ia
	Q = Fn10894(m, aa, bb, ba)
	a = m.M
	Fn10863(m, aC)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	cb = 2352
	cc = 0
	if Q == cc {
		ck = d
		cl = cb
		cm = cc
		goto aq
	}
	ib = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[275])))
	ic = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if ep == 0 {
		goto cf
	}
	id = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Q, eo)
	a = m.M
	as = id
cg:
	if as != 0 {
		goto ch
	}
	aK = 0
	fc = d
	aL = Q
	fd = cb
	aM = cc
	goto bD
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei + 1
ci:
	ej = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ej {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej + 1
cj:
	b9 = 4
	ca = b + 80
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = aA
	ba = b9
	bb = ca
	aC = aB
	goto ab
cf:
	ie = m.Env.PyObject_GetAttr(m, Q, eo)
	a = m.M
	as = ie
	goto cg
ch:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bc = Fn10894(m, ih, b+84, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	if bc == 0 {
		fb = cb
		goto at
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aL:
	bd = 2354
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[257])))
	R = Fn10883(m, ij)
	a = m.M
	if R == 0 {
		fb = bd
		goto at
	}
	ik = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[258])))
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ex == 0 {
		goto ck
	}
	im = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, R, ew)
	a = m.M
	F = im
cl:
	if F == 0 {
		aG = cd
		aH = d
		aI = bd
		aJ = R
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eA + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	eB = 0
	at = m.Env.PyObject_VectorcallMethod(m, ip, b+80, int32(-2147483646), eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto ac
	}
	ce = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		eE = ce
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto ac
	}
	eE = eD
cn:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	if at == 0 {
		ck = d
		cl = bd
		cm = eB
		goto aq
	}
	cf = 0
	eG = Fn11075(m, at, 1, cf)
	a = m.M
	if eG == cf {
		aG = at
		aH = d
		aI = bd
		aJ = cf
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eH {
		goto aN
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eI
	if eI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eL + 1
co:
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10863(m, iq)
	a = m.M
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ir = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10863(m, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	Fn10887(m, ax, I, V, J)
	a = m.M
	be = d
	ab = l
	bf = eO
	bg = cg
	ac = eG
	goto au
ck:
	in = m.Env.PyObject_GetAttr(m, R, ew)
	a = m.M
	F = in
	goto cl
k:
	g = 0
	q = be
	r = c
	s = f
	t = j
	u = e
	h = bi
	v = bj
	w = ab
	x = bf
	y = bg
	z = l
	A = ac
	goto a
bK:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if eR <= eS {
		eT = eS
		goto bL
	}
	bi = eR
	bj = 2363
	goto k
ad:
	bi = 0
	bj = 2364
	goto k
bM:
	iw = m.G1
	aD = m.Env.PyObject_Str(m, an)
	a = m.M
	if aD == 0 {
		eU = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = eU
		bi = eU
		bj = 2364
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[276])))
	iy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iz = m.G14
	if iy != iz {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	ad = aD
cq:
	iA = m.G1
	aE = m.Env.PyObject_Str(m, ac)
	a = m.M
	if aE != 0 {
		goto cr
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	bi = eV
	bj = 2364
	goto k
cp:
	ch = Fn11120(m, aD, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	if ch == 0 {
		goto ad
	}
	ad = ch
	goto cq
cr:
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[276])))
	iC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iD = m.G14
	if iC != iD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	ae = aE
ct:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eY = 25
	eZ = 31
	e0 = 2
	e1 = 7
	aF = Fn11121(m, b+80, 3, iG+iH+1, eX<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eX)>>(uint(e0)%32))&e1|(eW<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eW)>>(uint(e0)%32))&e1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	if aF == 0 {
		goto ad
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto aR
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e6 {
		S = aF
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	if e7 != 0 {
		S = aF
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = aF
	goto V
cs:
	ci = Fn11120(m, aE, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	if ci == 0 {
		goto ad
	}
	ae = ci
	goto ct
bN:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		bh = cj
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bh = iI
cu:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = S
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fa + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aS = bh
	aT = be
	aU = c
	aV = f
	aW = j
	aX = e
	aY = ab
	aZ = bf
	a0 = bg
	a1 = l
	a2 = S
	goto a1
bF:
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fn {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fn + 1
cw:
	aO = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aO != 0 {
		goto cx
	}
	cp = 0
aT:
	fq = N
	aP = cp
	aQ = co
	goto bG
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fo {
		cp = aO
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fo + 1
	cp = aO
	goto aT
}
