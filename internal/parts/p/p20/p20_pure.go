//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p19"
	"unsafe"
)

func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gy, b, q, bQ, gz, aI, bR, gA, gB, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, c, d, in, io, bS, ip, y, iq, bT, ir, is int32
	var it, iu, iv, iw, ix, iy, k, l, iz, iA, e, f, bU, bV, iB, iC int32
	var iD, iE, iF, iG, iH, iI, iJ, bW, bX, iK, n, iL, aJ, iM, iN, bY int32
	var iO, bZ, iP, iQ, b0, b1, S, iR, g, b2, b3, iS, b4, iT, iU, b5 int32
	var iV, iW, b6, iX, iY, b7, iZ, T, i0, i1, b8, i2, b9, i3, ca, cb int32
	var i4, o, i5, aK, i6, i7, cc, i8, cd, i9, ja, ce, cf, U, jb, h int32
	var cg, ch, jc, ci, jd, je, cj, jf, jg, ck, jh, ji, cl, jj, V, jk int32
	var jl, cm, jm, cn, jn, co, cp, jo, p, jp, aL, jq, jr, cq, js, cr int32
	var jt, ju, r, jv, jw, z, jx, cs, jy, jz, ct, cu, W, aM, X, cv int32
	var cw, jA, cx, cy, aN, cz, cA, cB, cC, cD, jB, jC, cE, aO, A, cF int32
	var jD, cG, cH, cI, jE, aP, aQ, cJ, jF, jG, aR, jH, jI, jJ, cK, jK int32
	var jL, cL, cM, Y, Z, aS, aa, cN, cO, jM, cP, cQ, aT, cR, cS, cT int32
	var cU, cV, jN, jO, cW, aU, B, cX, jP, cY, cZ, c0, jQ, aV, aW, c1 int32
	var jR, jS, aX, c2, jT, jU, jV, c3, jW, jX, c4, aY, jY, c5, jZ, c6 int32
	var j0, c7, j1, j2, j3, j4, c8, aZ, s, j5, c9, j6, j7, j8, j9, ka int32
	var da, kb, kc, kd, ke, db, kf, dc, kg, dd, kh, ki, de, kj, kk, kl int32
	var df, km, kn, ko, kp, kq, dg, kr, ks, kt, ku, kv, dh, di, kw, kx int32
	var dj, ky, dk, kz, dl, kA, kB, kC, kD, a0, dm, kE, kF, dn, kG, kH int32
	var kI, do, kJ, kK, kL, dp, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV int32
	var kW, dq, ab, ac, a1, ad, dr, ds, kX, dt, du, a2, dv, dw, dx, dy int32
	var dz, kY, kZ, dA, a3, C, dB, k0, dC, dD, dE, k1, a4, a5, dF, k2 int32
	var k3, a6, dG, k4, k5, k6, k7, dH, k8, dI, k9, a7, dJ, dK, la, dL int32
	var dM, dN, dO, dP, dQ, lb, lc, dR, a8, dS, ld, dT, dU, dV, dW, le int32
	var D, dX, lf, lg, dY, dZ, d0, E, ae, lh, a9, d1, d2, li, d3, d4 int32
	var d5, d6, d7, d8, lj, lk, d9, ba, ea, ll, eb, ec, ed, ee, lm, F int32
	var ef, ln, lo, eg, eh, ei, G, af, lp, bb, ej, ek, lq, el, em, en int32
	var eo, ep, eq, lr, ls, er, bc, es, lt, et, eu, ev, ew, lu, H, ex int32
	var lv, lw, ey, ez, eA, I, ag, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var eB, ah, ai, bd, aj, eC, eD, lG, eE, eF, be, eG, eH, eI, eJ, eK int32
	var lH, lI, eL, bf, J, eM, lJ, eN, eO, eP, lK, bg, bh, eQ, lL, lM int32
	var bi, lN, lO, lP, lQ, lR, eR, bj, eS, lS, lT, ak, lU, eT, lV, lW int32
	var eU, eV, al, bk, am, eW, eX, lX, eY, eZ, bl, e0, e1, e2, e3, e4 int32
	var lY, lZ, e5, bm, K, e6, l3, e7, e8, e9, l4, bn, bo, fa, l5, l6 int32
	var bp, an, l7, l8, l9, fb, ma, mb, fc, mc, fd, md, me, fe, mf, ff int32
	var mg, fg, mh, mi, mj, mk, t, ao, bq, fh, fi, ml, fj, fk, br, fl int32
	var fm, fn, fo, fp, mm, mn, fq, L, bs, fr, mo, fs, ft, fu, mp, bt int32
	var N, fv, fw, mq, mr, fx, fy, fz, fA, O, ap, ms, u, aq, bu, fB int32
	var fC, mt, fD, fE, bv, fF, fG, fH, fI, fJ, mu, mv, fK, P, bw, fL int32
	var mw, fM, fN, fO, mx, bx, Q, fP, fQ, my, mz, fR, fS, fT, fU, R int32
	var ar, mA, mB, mC, mD, mE, fV, fW, mF, mG, fX, mH, mI, fY, fZ, mJ int32
	var mK, f0, mL, mM, mN, mO, mP, mQ, by, mR, i, f1, f2, mS, bz, mT int32
	var j, f3, f4, mU, bA, mV, bB, mW, bC, mX, bD, mY, bE, mZ, f5, f6 int32
	var f7, bF, as, at, m0, m1, m2, f8, m3, m4, f9, ga, gb, bG, gc, au int32
	var av, m5, m6, m7, gd, m8, m9, ge, na, gf, nb, gg, gh, gi, bH, aw int32
	var ax, nc, nd, ne, gj, nf, ng, gk, gl, gm, bI, ay, az, nh, ni, nj int32
	var gn, nk, nl, gp, gq, gr, bJ, aA, aB, nm, nn, no, gs, np, nq int32
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG int64
	var nH, nI, nJ, nK, nL, v, aC, gt, bK, aD, bL, w, aE, gu, bM, aF int64
	var bN, x, aG, gv, bO, aH, bP, nM, nN, nO, nP, nQ, nR, nS, gw, gx int64
	var nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int64
	gy = m.G0
	b = gy - 128
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&255 != 0 {
		goto l
	}
	bQ = b + 48
	gz = m.G1
	aI = 37
	if q < 0 {
		goto m
	}
	bR = 87
n:
	switch bR {
	default:
		c = gz + 44770
		d = aI
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 19:
		goto G
	case 20:
		goto H
	case 21:
		goto I
	case 22:
		goto J
	case 23:
		goto K
	case 24:
		goto L
	case 25:
		goto M
	case 26:
		goto N
	case 27:
		goto O
	case 28:
		goto P
	case 29:
		goto Q
	case 30:
		goto R
	case 31:
		goto S
	case 32:
		goto T
	case 33:
		goto U
	case 34:
		goto V
	case 35, 61:
		goto W
	case 36:
		goto X
	case 37:
		goto Y
	case 38:
		goto Z
	case 39:
		goto aa
	case 40:
		goto ab
	case 41:
		goto ac
	case 42:
		goto ad
	case 43:
		goto ae
	case 44:
		goto af
	case 45:
		goto ag
	case 46:
		goto ah
	case 47:
		goto ai
	case 48:
		goto aj
	case 49:
		goto ak
	case 50:
		goto al
	case 51:
		goto am
	case 52:
		goto an
	case 53:
		goto ao
	case 54:
		goto ap
	case 55:
		goto aq
	case 56:
		goto ar
	case 57:
		goto as
	case 58:
		goto at
	case 59:
		goto au
	case 60:
		goto av
	case 62:
		goto aw
	case 63:
		goto ax
	case 64:
		goto ay
	case 65:
		goto az
	case 66:
		goto aA
	case 67:
		goto aB
	case 68:
		goto aC
	case 69:
		goto aD
	case 70:
		goto aE
	case 71:
		goto aF
	case 72:
		goto aG
	case 73:
		goto aH
	case 74:
		goto aI
	case 75:
		goto aJ
	case 76:
		goto aK
	case 77:
		goto aL
	case 78:
		goto aM
	case 79:
		goto aN
	case 80:
		goto aO
	case 81:
		goto aP
	case 82:
		goto aQ
	case 83:
		goto aR
	case 84:
		goto aS
	case 85:
		goto aT
	case 86:
		goto aU
	case 87:
		goto aV
	case 88:
		goto aW
	case 89:
		goto aX
	case 90:
		goto aY
	case 91:
		goto aZ
	case 92:
		goto a0
	case 93:
		goto a1
	case 94:
		goto a2
	case 95:
		goto a3
	case 96:
		goto a4
	case 97:
		goto a5
	case 98:
		goto a6
	case 99:
		goto a7
	case 100:
		goto a8
	case 101:
		goto a9
	case 102:
		goto ba
	case 103:
		goto bb
	case 104:
		goto bc
	case 105:
		goto bd
	case 106:
		goto be
	case 107:
		goto bf
	case 108:
		goto bg
	case 109:
		goto bh
	case 110:
		goto bi
	case 111:
		goto bj
	case 112:
		goto bk
	}
a:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	in = *(*int32)(unsafe.Add(a, uint32(b)+52))
	io = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e = in
	f = io
bl:
	bU = 0
	if q < bU {
		goto bm
	}
	bV = 87
bn:
	switch bV {
	case 0:
		goto bo
	case 1, 11, 28, 74, 97, 102:
		goto bp
	default:
	case 3:
		goto bq
	case 12, 14, 15, 16:
		goto br
	case 19:
		goto bs
	case 20:
		goto bt
	case 21:
		goto bu
	case 22:
		goto bv
	case 23:
		goto bw
	case 25:
		goto bx
	case 26:
		goto by
	case 31, 55:
		goto bz
	case 32, 56, 99:
		goto bA
	case 33:
		goto bB
	case 35:
		goto bC
	case 40, 65, 66, 71, 73, 75, 82, 98:
		goto bD
	case 57:
		goto bE
	case 58:
		goto bF
	case 59:
		goto bG
	case 60:
		goto bH
	case 61:
		goto bI
	case 80:
		goto bJ
	case 84, 85:
		goto bK
	case 87:
		goto bL
	case 88:
		goto bM
	case 100:
		goto bN
	case 103:
		goto bO
	case 106:
		goto bP
	case 107:
		goto bQ
	case 108:
		goto bR
	}
	Fn655(m, b+104, f, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iB
	nr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nr
b:
	m.G0 = b + 128
	return
l:
	bS = b + 56
	ip = m.G0
	y = ip - 16
	m.G0 = y
	iq = m.G1
	if q < 0 {
		goto bS
	}
	bT = 87
bT:
	switch bT + -12 {
	case 0, 1, 2, 24, 25, 26, 27:
		k = iq + 44604
		l = 25
		goto c
	default:
	case 4:
		goto bU
	case 6:
		goto bV
	case 15, 29, 30, 31, 32, 71:
		goto bW
	case 69:
		goto bX
	case 70:
		goto bY
	case 77:
		goto bZ
	}
	Fn1004(m, y+8, q)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(y)+12))
	is = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = is
	l = ir
c:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bS))) = k
	m.G0 = y + 16
	iz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = iz
	f = iA
	goto bl
bk:
	im = m.G1
	c = im + 49767
	d = 118
	goto a
bj:
	il = m.G1
	c = il + 49605
	d = 162
	goto a
bi:
	ik = m.G1
	c = ik + 49576
	d = 29
	goto a
bh:
	ij = m.G1
	c = ij + 49507
	d = 69
	goto a
bg:
	ii = m.G1
	c = ii + 49406
	d = 101
	goto a
bf:
	ih = m.G1
	c = ih + 49320
	d = 86
	goto a
be:
	ig = m.G1
	c = ig + 49237
	d = 83
	goto a
bd:
	ie = m.G1
	c = ie + 49206
	d = 31
	goto a
bc:
	id = m.G1
	c = id + 49139
	d = 67
	goto a
bb:
	ic = m.G1
	c = ic + 49099
	d = 40
	goto a
ba:
	ib = m.G1
	c = ib + 49062
	d = aI
	goto a
a9:
	ia = m.G1
	c = ia + 49011
	d = 51
	goto a
a8:
	h9 = m.G1
	c = h9 + 48972
	d = 39
	goto a
a7:
	h8 = m.G1
	c = h8 + 48909
	d = 63
	goto a
a6:
	h7 = m.G1
	c = h7 + 48862
	d = 47
	goto a
a5:
	h6 = m.G1
	c = h6 + 48826
	d = 36
	goto a
a4:
	h5 = m.G1
	c = h5 + 48791
	d = 35
	goto a
a3:
	h4 = m.G1
	c = h4 + 48759
	d = 32
	goto a
a2:
	h3 = m.G1
	c = h3 + 48718
	d = 41
	goto a
a1:
	h2 = m.G1
	c = h2 + 48688
	d = 30
	goto a
a0:
	h1 = m.G1
	c = h1 + 48650
	d = 38
	goto a
aZ:
	h0 = m.G1
	c = h0 + 48623
	d = 27
	goto a
aY:
	hZ = m.G1
	c = hZ + 48598
	d = 25
	goto a
aX:
	hY = m.G1
	c = hY + 48551
	d = 47
	goto a
aW:
	hX = m.G1
	c = hX + 48494
	d = 57
	goto a
aV:
	hW = m.G1
	c = hW + 48392
	d = 102
	goto a
aU:
	hV = m.G1
	c = hV + 48368
	d = 24
	goto a
aT:
	hU = m.G1
	c = hU + 48331
	d = aI
	goto a
aS:
	hT = m.G1
	c = hT + 48293
	d = 38
	goto a
aR:
	hS = m.G1
	c = hS + 48260
	d = 33
	goto a
aQ:
	hR = m.G1
	c = hR + 48218
	d = 42
	goto a
aP:
	hQ = m.G1
	c = hQ + 48185
	d = 33
	goto a
aO:
	hP = m.G1
	c = hP + 48127
	d = 58
	goto a
aN:
	hO = m.G1
	c = hO + 48096
	d = 31
	goto a
aM:
	hN = m.G1
	c = hN + 48061
	d = 35
	goto a
aL:
	hM = m.G1
	c = hM + 48032
	d = 29
	goto a
aK:
	hL = m.G1
	c = hL + 48005
	d = 27
	goto a
aJ:
	hK = m.G1
	c = hK + 47956
	d = 49
	goto a
aI:
	hJ = m.G1
	c = hJ + 47920
	d = 36
	goto a
aH:
	hI = m.G1
	c = hI + 47879
	d = 41
	goto a
aG:
	hH = m.G1
	c = hH + 47847
	d = 32
	goto a
aF:
	hG = m.G1
	c = hG + 47800
	d = 47
	goto a
aE:
	hF = m.G1
	c = hF + 47772
	d = 28
	goto a
aD:
	hE = m.G1
	c = hE + 47744
	d = 28
	goto a
aC:
	hD = m.G1
	c = hD + 47718
	d = 26
	goto a
aB:
	hC = m.G1
	c = hC + 47647
	d = 71
	goto a
aA:
	hB = m.G1
	c = hB + 47598
	d = 49
	goto a
az:
	hA = m.G1
	c = hA + 47536
	d = 62
	goto a
ay:
	hz = m.G1
	c = hz + 47508
	d = 28
	goto a
ax:
	hy = m.G1
	c = hy + 47470
	d = 38
	goto a
aw:
	hx = m.G1
	c = hx + 47432
	d = 38
	goto a
av:
	c = 1
	d = 0
	goto a
au:
	hw = m.G1
	c = hw + 47407
	d = 25
	goto a
at:
	hv = m.G1
	c = hv + 47387
	d = 20
	goto a
as:
	hu = m.G1
	c = hu + 47338
	d = 49
	goto a
ar:
	ht = m.G1
	c = ht + 47279
	d = 59
	goto a
aq:
	hs = m.G1
	c = hs + 47219
	d = 60
	goto a
ap:
	hr = m.G1
	c = hr + 47190
	d = 29
	goto a
ao:
	hq = m.G1
	c = hq + 47124
	d = 66
	goto a
an:
	hp = m.G1
	c = hp + 47094
	d = 30
	goto a
am:
	ho = m.G1
	c = ho + 47026
	d = 68
	goto a
al:
	hn = m.G1
	c = hn + 46961
	d = 65
	goto a
ak:
	hm = m.G1
	c = hm + 46892
	d = 69
	goto a
aj:
	hl = m.G1
	c = hl + 46861
	d = 31
	goto a
ai:
	hk = m.G1
	c = hk + 46803
	d = 58
	goto a
ah:
	hj = m.G1
	c = hj + 46772
	d = 31
	goto a
ag:
	hi = m.G1
	c = hi + 46744
	d = 28
	goto a
af:
	hh = m.G1
	c = hh + 46717
	d = 27
	goto a
ae:
	hg = m.G1
	c = hg + 46688
	d = 29
	goto a
ad:
	hf = m.G1
	c = hf + 46659
	d = 29
	goto a
ac:
	he = m.G1
	c = he + 46631
	d = 28
	goto a
ab:
	hd = m.G1
	c = hd + 46584
	d = 47
	goto a
aa:
	hc = m.G1
	c = hc + 46553
	d = 31
	goto a
Z:
	hb = m.G1
	c = hb + 46518
	d = 35
	goto a
Y:
	ha = m.G1
	c = ha + 46484
	d = 34
	goto a
X:
	g9 = m.G1
	c = g9 + 46450
	d = 34
	goto a
W:
	g8 = m.G1
	c = g8 + 46424
	d = 26
	goto a
V:
	g7 = m.G1
	c = g7 + 46381
	d = 43
	goto a
U:
	g6 = m.G1
	c = g6 + 46342
	d = 39
	goto a
T:
	g5 = m.G1
	c = g5 + 46276
	d = 66
	goto a
S:
	g4 = m.G1
	c = g4 + 46209
	d = 67
	goto a
R:
	g3 = m.G1
	c = g3 + 46133
	d = 76
	goto a
Q:
	g2 = m.G1
	c = g2 + 46103
	d = 30
	goto a
P:
	g1 = m.G1
	c = g1 + 46060
	d = 43
	goto a
O:
	g0 = m.G1
	c = g0 + 46036
	d = 24
	goto a
N:
	gZ = m.G1
	c = gZ + 45931
	d = 105
	goto a
M:
	gY = m.G1
	c = gY + 45825
	d = 106
	goto a
L:
	gX = m.G1
	c = gX + 45794
	d = 31
	goto a
K:
	gW = m.G1
	c = gW + 45751
	d = 43
	goto a
J:
	gV = m.G1
	c = gV + 45709
	d = 42
	goto a
I:
	gU = m.G1
	c = gU + 45679
	d = 30
	goto a
H:
	gT = m.G1
	c = gT + 45634
	d = 45
	goto a
G:
	gS = m.G1
	c = gS + 45601
	d = 33
	goto a
F:
	gR = m.G1
	c = gR + 45581
	d = 20
	goto a
E:
	gQ = m.G1
	c = gQ + 45498
	d = 83
	goto a
D:
	gP = m.G1
	c = gP + 45426
	d = 72
	goto a
C:
	gO = m.G1
	c = gO + 45383
	d = 43
	goto a
B:
	gN = m.G1
	c = gN + 45324
	d = 59
	goto a
A:
	gM = m.G1
	c = gM + 45257
	d = 67
	goto a
z:
	gL = m.G1
	c = gL + 45195
	d = 62
	goto a
y:
	gK = m.G1
	c = gK + 45160
	d = 35
	goto a
x:
	gJ = m.G1
	c = gJ + 45138
	d = 22
	goto a
w:
	gI = m.G1
	c = gI + 45108
	d = 30
	goto a
v:
	gH = m.G1
	c = gH + 45090
	d = 18
	goto a
u:
	gG = m.G1
	c = gG + 45075
	d = 15
	goto a
t:
	gF = m.G1
	c = gF + 45061
	d = 14
	goto a
s:
	gE = m.G1
	c = gE + 45010
	d = 51
	goto a
r:
	gD = m.G1
	c = gD + 44967
	d = 43
	goto a
q:
	gC = m.G1
	c = gC + 44875
	d = 92
	goto a
p:
	gB = m.G1
	c = gB + 44828
	d = 47
	goto a
o:
	gA = m.G1
	c = gA + 44807
	d = 21
	goto a
m:
	bR = q ^ -2147483648
	goto n
bZ:
	iy = m.G1
	k = iy + 44731
	l = 39
	goto c
bY:
	ix = m.G1
	k = ix + 44661
	l = 41
	goto c
bX:
	iw = m.G1
	k = iw + 44629
	l = 32
	goto c
bW:
	iv = m.G1
	k = iv + 44702
	l = 29
	goto c
bV:
	iu = m.G1
	k = iu + 44584
	l = 20
	goto c
bU:
	it = m.G1
	k = it + 44547
	l = 37
	goto c
bS:
	bT = q ^ -2147483648
	goto bT
b0:
	Fn194(m, 1, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 1 {
		goto b1
	}
	aA = base.B2i32(v != 1)
	aB = Fn252(m, aA, 1)
	a = m.M
	if aB == 0 {
		goto b0
	}
	if aA == 0 {
		goto b2
	}
	base.MemoryFill(m, aB, int32(115), aA)
b2:
	nm = m.G1
	Fn216(m, b+92, bJ, gr, nm+44318, 17, aB, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = nn
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n3
	m.Env.Free(m, aB)
	a = m.M
b3:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if nq == 0 {
		goto b4
	}
	m.Env.Free(m, bJ)
	a = m.M
b4:
	if gq != 0 {
		goto b
	}
	m.Env.Free(m, gp)
	a = m.M
	goto b
g:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 1 {
		goto b5
	}
	ay = base.B2i32(w != 1)
	az = Fn252(m, ay, 1)
	a = m.M
	if az == 0 {
		goto b6
	}
	if ay == 0 {
		goto b7
	}
	base.MemoryFill(m, az, int32(115), ay)
b7:
	nh = m.G1
	Fn216(m, b+92, bI, gm, nh+44318, 17, az, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ni
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n1
	m.Env.Free(m, az)
	a = m.M
b8:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if nl == 0 {
		goto b9
	}
	m.Env.Free(m, bI)
	a = m.M
b9:
	if gl != 0 {
		goto b
	}
	m.Env.Free(m, gk)
	a = m.M
	goto b
h:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 1 {
		goto ca
	}
	aw = base.B2i32(x != 1)
	ax = Fn252(m, aw, 1)
	a = m.M
	if ax == 0 {
		goto cb
	}
	if aw == 0 {
		goto cc
	}
	base.MemoryFill(m, ax, int32(115), aw)
cc:
	nc = m.G1
	Fn216(m, b+92, bH, gi, nc+44318, 17, ax, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = nd
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nZ
	m.Env.Free(m, ax)
	a = m.M
cd:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ng == 0 {
		goto ce
	}
	m.Env.Free(m, bH)
	a = m.M
ce:
	if gh != 0 {
		goto b
	}
	m.Env.Free(m, gg)
	a = m.M
	goto b
cf:
	gf = m.G1
	Fn216(m, b+104, f, e, gf+44396, 7, gf+474116, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = nb
	nY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nY
	goto b
cg:
	ge = m.G1
	Fn216(m, b+104, f, e, ge+44396, 7, ge+474116, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	na = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = na
	nX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nX
	goto b
i:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 1 {
		goto ch
	}
	gc = 1
	au = base.B2i32(t != gc)
	av = Fn252(m, au, gc)
	a = m.M
	if av == 0 {
		goto ci
	}
	if au == 0 {
		goto cj
	}
	base.MemoryFill(m, av, int32(115), au)
cj:
	m5 = m.G1
	Fn216(m, b+92, bG, gb, m5+44318, 17, av, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = m6
	nV = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nV
	m.Env.Free(m, av)
	a = m.M
ck:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if m9 == 0 {
		goto cl
	}
	m.Env.Free(m, bG)
	a = m.M
cl:
	if ga != 0 {
		goto b
	}
	m.Env.Free(m, f9)
	a = m.M
	goto b
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 1 {
		goto cm
	}
	as = base.B2i32(u != 1)
	at = m.Env.Malloc(m, as)
	a = m.M
	if at == 0 {
		goto cn
	}
	if as == 0 {
		goto co
	}
	base.MemoryFill(m, at, int32(115), as)
co:
	m0 = m.G1
	Fn216(m, b+92, bF, f7, m0+44318, 17, at, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = m1
	nT = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nT
	m.Env.Free(m, at)
	a = m.M
cp:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if m4 == 0 {
		goto cq
	}
	m.Env.Free(m, bF)
	a = m.M
cq:
	if f6 != 0 {
		goto b
	}
	m.Env.Free(m, f5)
	a = m.M
	goto b
cr:
	Fn194(m, 1, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	bE = 1
	mZ = m.G1
	Fn216(m, b+104, f, e, mZ+44339, 12, bE, 0)
	a = m.M
	f5 = bE
	f6 = bE
	goto j
ct:
	Fn194(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	bD = 1
	mY = m.G1
	Fn216(m, b+104, f, e, mY+44291, 12, bD, 0)
	a = m.M
	f9 = bD
	ga = bD
	goto i
cv:
	Fn194(m, 1, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	bC = 1
	mX = m.G1
	Fn216(m, b+104, f, e, mX+44533, 14, bC, 0)
	a = m.M
	gg = bC
	gh = bC
	goto h
cx:
	Fn194(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	bB = 1
	mW = m.G1
	Fn216(m, b+104, f, e, mW+44517, 16, bB, 0)
	a = m.M
	gk = bB
	gl = bB
	goto g
cz:
	Fn194(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	bA = 1
	mV = m.G1
	Fn216(m, b+104, f, e, mV+44505, 12, bA, 0)
	a = m.M
	gp = bA
	gq = bA
	goto f
cB:
	bz = m.G1
	mT = m.G0
	j = mT - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 461977
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bz + 495508
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 127
	f3 = m.G2
	gx = 32
	f4 = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(f3+28)<<(uint(gx)%64) | base.I64_extend_i32_u(j+f4)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(f3+f4)<<(uint(gx)%64) | base.I64_extend_i32_u(j)
	mU = m.G1
	Fn217(m, mU+3518, j+16, bz+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	by = m.G1
	mR = m.G0
	i = mR - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = by + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 127
	f1 = m.G2
	gw = 32
	f2 = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(f1+28)<<(uint(gw)%64) | base.I64_extend_i32_u(i+f2)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(f1+f2)<<(uint(gw)%64) | base.I64_extend_i32_u(i)
	mS = m.G1
	Fn217(m, mS+3518, i+16, by+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, mN+44427, 7, mO, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mQ
	nS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nS
	goto b
bG:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fY == 0 {
		goto cg
	}
	fZ = b + 104
	Fn354(m, fZ, fY)
	a = m.M
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, fZ, f, e, mJ+44396, 7, f0, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mM
	nR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nR
	if 4294967293 < uint32(mK+-1) {
		goto b
	}
	m.Env.Free(m, f0)
	a = m.M
	goto b
bF:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fV == 0 {
		goto cf
	}
	fW = b + 104
	Fn354(m, fW, fV)
	a = m.M
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, fW, f, e, mF+44396, 7, fX, mH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	mI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mI
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nQ
	if 4294967293 < uint32(mG+-1) {
		goto b
	}
	m.Env.Free(m, fX)
	a = m.M
	goto b
bD:
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, mB+44396, 7, mC, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mE
	nP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nP
	goto b
bA:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) < 1000 {
		P = u
		bw = 10
		goto cD
	}
	aq = u
	bu = 10
cE:
	fB = b + 104 + bu
	fC = -4
	mt = m.G1
	fD = mt + 489912
	fE = 10000
	bv = base.I32_div_u_s(aq, fE)
	fF = aq - bv*fE
	fG = 65535
	fH = 100
	fI = base.I32_div_u_s(fF&fG, fH)
	fJ = 1
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(fD+fI<<(uint(fJ)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(fB+fC))) = uint16(mu)
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(fD+(fF-fI*fH)&fG<<(uint(fJ)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(fB+-2))) = uint16(mv)
	fK = bu + fC
	if 9999999 < uint32(aq) {
		aq = bv
		bu = fK
		goto cE
	}
	P = bv
	bw = fK
cD:
	if 9 < uint32(P) {
		goto cF
	}
	bx = P
	Q = bw
cG:
	if u == 0 {
		goto cH
	}
	if bx == 0 {
		goto cI
	}
cH:
	fP = Q + -1
	fQ = b + 104 + fP
	my = m.G1
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my+489912+bx<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(mz)
	fS = 11
	fT = base.B2i32(fP == 10)
	fU = fQ
cJ:
	R = fS - Q
	ar = m.Env.Malloc(m, R)
	a = m.M
	if ar == 0 {
		goto cr
	}
	if R == 0 {
		goto cK
	}
	base.MemoryCopy(m, ar, fU, R)
cK:
	mA = m.G1
	Fn216(m, b+104, f, e, mA+44339, 12, ar, R)
	a = m.M
	f5 = ar
	f6 = fT
	goto j
bz:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(t) < 1000 {
		L = t
		bs = 10
		goto cL
	}
	ao = t
	bq = 10
cM:
	fh = b + 104 + bq
	fi = -4
	ml = m.G1
	fj = ml + 489912
	fk = 10000
	br = base.I32_div_u_s(ao, fk)
	fl = ao - br*fk
	fm = 65535
	fn = 100
	fo = base.I32_div_u_s(fl&fm, fn)
	fp = 1
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(fj+fo<<(uint(fp)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(fh+fi))) = uint16(mm)
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(fj+(fl-fo*fn)&fm<<(uint(fp)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(fh+-2))) = uint16(mn)
	fq = bq + fi
	if 9999999 < uint32(ao) {
		ao = br
		bq = fq
		goto cM
	}
	L = br
	bs = fq
cL:
	if 9 < uint32(L) {
		goto cN
	}
	bt = L
	N = bs
cO:
	if t == 0 {
		goto cP
	}
	if bt == 0 {
		goto cQ
	}
cP:
	fv = N + -1
	fw = b + 104 + fv
	mq = m.G1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(mq+489912+bt<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(mr)
	fy = 11
	fz = base.B2i32(fv == 10)
	fA = fw
cR:
	O = fy - N
	ap = m.Env.Malloc(m, O)
	a = m.M
	if ap == 0 {
		goto ct
	}
	if O == 0 {
		goto cS
	}
	base.MemoryCopy(m, ap, fA, O)
cS:
	ms = m.G1
	Fn216(m, b+104, f, e, ms+44291, 12, ap, O)
	a = m.M
	f9 = ap
	ga = fz
	goto i
k:
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn655(m, b+104, lS, lT)
	a = m.M
	ak = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+92, f, e, ak+44279, 12, eT, lV)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eV = b + 24
	al = b + 80
	if uint32(s) < 1000 {
		bm = 10
		K = s
		goto cT
	}
	bk = 10
	am = s
cU:
	eW = al + bk
	eX = -4
	lX = m.G1
	eY = lX + 489912
	eZ = 10000
	bl = base.I32_div_u_s(am, eZ)
	e0 = am - bl*eZ
	e1 = 65535
	e2 = 100
	e3 = base.I32_div_u_s(e0&e1, e2)
	e4 = 1
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(eY+e3<<(uint(e4)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(eW+eX))) = uint16(lY)
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(eY+(e0-e3*e2)&e1<<(uint(e4)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(eW+-2))) = uint16(lZ)
	e5 = bk + eX
	if 9999999 < uint32(am) {
		bk = e5
		am = bl
		goto cU
	}
	bm = e5
	K = bl
cT:
	if 9 < uint32(K) {
		goto cV
	}
	bn = bm
	bo = K
cW:
	if s == 0 {
		goto cX
	}
	if bo == 0 {
		bp = bn
		goto cY
	}
cX:
	fa = bn + -1
	l5 = m.G1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+489912+bo<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(al+fa))) = uint8(l6)
	bp = fa
cY:
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = 10 - bp
	*(*int32)(unsafe.Add(a, uint32(eV))) = al + bp
	an = b + 104
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn655(m, an, l7, l8)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+80, eU, lW, ak+44339, 12, fb, ma)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn655(m, an, bj, eS)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	md = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+68, fc, mb, ak+44303, 15, fd, md)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn655(m, an, c9, j5)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, an, fe, me, ak+44318, 17, ff, mg)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = fg
	mh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mh
	nO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nO
	if mf == fg {
		goto cZ
	}
	m.Env.Free(m, ff)
	a = m.M
cZ:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if mi == 0 {
		goto c0
	}
	m.Env.Free(m, fe)
	a = m.M
c0:
	if mc == 0 {
		goto c1
	}
	m.Env.Free(m, fd)
	a = m.M
c1:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if mj == 0 {
		goto c2
	}
	m.Env.Free(m, fc)
	a = m.M
c2:
	if l9 == 0 {
		goto c3
	}
	m.Env.Free(m, fb)
	a = m.M
c3:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if mk == 0 {
		goto c4
	}
	m.Env.Free(m, eU)
	a = m.M
c4:
	if lU == 0 {
		goto c5
	}
	m.Env.Free(m, eT)
	a = m.M
c5:
	if eR == 0 {
		goto b
	}
	m.Env.Free(m, bj)
	a = m.M
	goto b
c6:
	eB = b + 32
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = b + 92
	if uint32(ah) < 1000 {
		bf = 10
		J = ah
		goto c7
	}
	bd = 10
	aj = ah
c8:
	eC = ai + bd
	eD = -4
	lG = m.G1
	eE = lG + 489912
	eF = 10000
	be = base.I32_div_u_s(aj, eF)
	eG = aj - be*eF
	eH = 65535
	eI = 100
	eJ = base.I32_div_u_s(eG&eH, eI)
	eK = 1
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(eE+eJ<<(uint(eK)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(eC+eD))) = uint16(lH)
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(eE+(eG-eJ*eI)&eH<<(uint(eK)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(eC+-2))) = uint16(lI)
	eL = bd + eD
	if 9999999 < uint32(aj) {
		bd = eL
		aj = be
		goto c8
	}
	bf = eL
	J = be
c7:
	if 9 < uint32(J) {
		goto c9
	}
	bg = bf
	bh = J
da:
	if ah == 0 {
		goto db
	}
	if bh == 0 {
		bi = bg
		goto dc
	}
db:
	eQ = bg + -1
	lL = m.G1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL+489912+bh<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ai+eQ))) = uint8(lM)
	bi = eQ
dc:
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = 10 - bi
	*(*int32)(unsafe.Add(a, uint32(eB))) = ai + bi
	lN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn655(m, b+104, lN, lO)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = base.B2i32(uint32(lP+-1) < 4294967294)
	bj = lR
	eS = lQ
	goto k
br:
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, lC+44238, 12, lD, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = lF
	nN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nN
	goto b
bp:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, ly+44396, 7, lz, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = lB
	nM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nM
	goto b
bR:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(x) < 1000 {
		bc = 20
		aH = x
		goto dd
	}
	bb = 20
	aG = x
de:
	ej = b + 104 + bb
	ek = -4
	lq = m.G1
	el = lq + 489912
	gv = 10000
	bO = base.I64_div_u_s(aG, gv)
	em = base.I32_wrap_i64(aG - bO*gv)
	en = 65535
	eo = 100
	ep = base.I32_div_u_s(em&en, eo)
	eq = 1
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(el+ep<<(uint(eq)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ej+ek))) = uint16(lr)
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(el+(em-ep*eo)&en<<(uint(eq)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ej+-2))) = uint16(ls)
	er = bb + ek
	if 9999999 < uint64(aG) {
		bb = er
		aG = bO
		goto de
	}
	bc = er
	aH = bO
dd:
	if uint64(aH) <= 9 {
		H = bc
		bP = aH
		goto df
	}
	es = bc + -2
	lt = m.G1
	et = base.I32_wrap_i64(aH)
	eu = 65535
	ev = 100
	ew = base.I32_div_u_s(et&eu, ev)
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(lt+489912+(et-ew*ev)&eu<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+104+es))) = uint16(lu)
	H = es
	bP = base.I64_extend_i32_u(ew)
df:
	if x == 0 {
		goto dg
	}
	if bP == 0 {
		goto dh
	}
dg:
	ex = b + 104 + H + -1
	lv = m.G1
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(lv+489912+base.I32_wrap_i64(bP)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(lw)
	ez = 21
	eA = ex
di:
	I = ez - H
	ag = Fn252(m, I, 1)
	a = m.M
	if ag == 0 {
		goto cv
	}
	if I == 0 {
		goto dj
	}
	base.MemoryCopy(m, ag, eA, I)
dj:
	lx = m.G1
	Fn216(m, b+104, f, e, lx+44533, 14, ag, I)
	a = m.M
	gg = ag
	gh = 0
	goto h
bQ:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(w) < 1000 {
		ba = 20
		aF = w
		goto dk
	}
	a9 = 20
	aE = w
dl:
	d1 = b + 104 + a9
	d2 = -4
	li = m.G1
	d3 = li + 489912
	gu = 10000
	bM = base.I64_div_u_s(aE, gu)
	d4 = base.I32_wrap_i64(aE - bM*gu)
	d5 = 65535
	d6 = 100
	d7 = base.I32_div_u_s(d4&d5, d6)
	d8 = 1
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(d3+d7<<(uint(d8)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d1+d2))) = uint16(lj)
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(d3+(d4-d7*d6)&d5<<(uint(d8)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d1+-2))) = uint16(lk)
	d9 = a9 + d2
	if 9999999 < uint64(aE) {
		a9 = d9
		aE = bM
		goto dl
	}
	ba = d9
	aF = bM
dk:
	if uint64(aF) <= 9 {
		F = ba
		bN = aF
		goto dm
	}
	ea = ba + -2
	ll = m.G1
	eb = base.I32_wrap_i64(aF)
	ec = 65535
	ed = 100
	ee = base.I32_div_u_s(eb&ec, ed)
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(ll+489912+(eb-ee*ed)&ec<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+104+ea))) = uint16(lm)
	F = ea
	bN = base.I64_extend_i32_u(ee)
dm:
	if w == 0 {
		goto dn
	}
	if bN == 0 {
		goto do
	}
dn:
	ef = b + 104 + F + -1
	ln = m.G1
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln+489912+base.I32_wrap_i64(bN)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(lo)
	eh = 21
	ei = ef
dp:
	G = eh - F
	af = Fn252(m, G, 1)
	a = m.M
	if af == 0 {
		goto cx
	}
	if G == 0 {
		goto dq
	}
	base.MemoryCopy(m, af, ei, G)
dq:
	lp = m.G1
	Fn216(m, b+104, f, e, lp+44517, 16, af, G)
	a = m.M
	gk = af
	gl = 0
	goto g
bP:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(v) < 1000 {
		a8 = 20
		aD = v
		goto dr
	}
	a7 = 20
	aC = v
ds:
	dJ = b + 104 + a7
	dK = -4
	la = m.G1
	dL = la + 489912
	gt = 10000
	bK = base.I64_div_u_s(aC, gt)
	dM = base.I32_wrap_i64(aC - bK*gt)
	dN = 65535
	dO = 100
	dP = base.I32_div_u_s(dM&dN, dO)
	dQ = 1
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(dL+dP<<(uint(dQ)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(dJ+dK))) = uint16(lb)
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(dL+(dM-dP*dO)&dN<<(uint(dQ)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(dJ+-2))) = uint16(lc)
	dR = a7 + dK
	if 9999999 < uint64(aC) {
		a7 = dR
		aC = bK
		goto ds
	}
	a8 = dR
	aD = bK
dr:
	if uint64(aD) <= 9 {
		D = a8
		bL = aD
		goto dt
	}
	dS = a8 + -2
	ld = m.G1
	dT = base.I32_wrap_i64(aD)
	dU = 65535
	dV = 100
	dW = base.I32_div_u_s(dT&dU, dV)
	le = int32(*(*uint16)(unsafe.Add(a, uint32(ld+489912+(dT-dW*dV)&dU<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+104+dS))) = uint16(le)
	D = dS
	bL = base.I64_extend_i32_u(dW)
dt:
	if v == 0 {
		goto du
	}
	if bL == 0 {
		goto dv
	}
du:
	dX = b + 104 + D + -1
	lf = m.G1
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf+489912+base.I32_wrap_i64(bL)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(lg)
	dZ = 21
	d0 = dX
dw:
	E = dZ - D
	ae = Fn252(m, E, 1)
	a = m.M
	if ae == 0 {
		goto cz
	}
	if E == 0 {
		goto dx
	}
	base.MemoryCopy(m, ae, d0, E)
dx:
	lh = m.G1
	Fn216(m, b+104, f, e, lh+44505, 12, ae, E)
	a = m.M
	gp = ae
	gq = 0
	goto f
bO:
	dq = b + 40
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = b + 92
	if uint32(ab) < 1000 {
		a3 = 10
		C = ab
		goto dy
	}
	a1 = 10
	ad = ab
dz:
	dr = ac + a1
	ds = -4
	kX = m.G1
	dt = kX + 489912
	du = 10000
	a2 = base.I32_div_u_s(ad, du)
	dv = ad - a2*du
	dw = 65535
	dx = 100
	dy = base.I32_div_u_s(dv&dw, dx)
	dz = 1
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(dt+dy<<(uint(dz)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(dr+ds))) = uint16(kY)
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(dt+(dv-dy*dx)&dw<<(uint(dz)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(dr+-2))) = uint16(kZ)
	dA = a1 + ds
	if 9999999 < uint32(ad) {
		a1 = dA
		ad = a2
		goto dz
	}
	a3 = dA
	C = a2
dy:
	if 9 < uint32(C) {
		goto dA
	}
	a4 = a3
	a5 = C
dB:
	if ab == 0 {
		goto dC
	}
	if a5 == 0 {
		a6 = a4
		goto dD
	}
dC:
	dF = a4 + -1
	k2 = m.G1
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2+489912+a5<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ac+dF))) = uint8(k3)
	a6 = dF
dD:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = 10 - a6
	*(*int32)(unsafe.Add(a, uint32(dq))) = ac + a6
	dG = b + 104
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn655(m, dG, k4, k5)
	a = m.M
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, dG, f, e, k6+44487, 18, dH, k8)
	a = m.M
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k9
	nL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nL
	if k7 == dI {
		goto b
	}
	m.Env.Free(m, dH)
	a = m.M
	goto b
bN:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, kT+44469, 18, kU, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = kW
	nK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nK
	goto b
bM:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, kP+44434, 15, kQ, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = kS
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nJ
	goto b
bL:
	a0 = m.G1
	dm = 15
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn216(m, b+104, f, e, a0+44434, dm, kE, kF)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn216(m, b+92, dn, kG, a0+44449, 5, kH, kI)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	kK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn216(m, b+80, do, kJ, a0+44454, dm, kK, kL)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dp
	kM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = kM
	nI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nI
	kN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if kN == dp {
		goto dE
	}
	m.Env.Free(m, do)
	a = m.M
dE:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if kO == 0 {
		goto b
	}
	m.Env.Free(m, dn)
	a = m.M
	goto b
bJ:
	kv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1010(m, b+92, kv)
	a = m.M
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn216(m, b+80, f, e, dh+44403, 13, di, kw)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1010(m, b+104, ky)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+68, dj, kx, dh+44416, 11, dk, kz)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dl
	kA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = kA
	nH = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nH
	kB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if kB == dl {
		goto dF
	}
	m.Env.Free(m, dk)
	a = m.M
dF:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if kC == 0 {
		goto dG
	}
	m.Env.Free(m, dj)
	a = m.M
dG:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if kD == 0 {
		goto b
	}
	m.Env.Free(m, di)
	a = m.M
	goto b
bI:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, kr+44360, 10, ks, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ku
	nG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nG
	goto b
bH:
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if kq != 0 {
		goto dH
	}
	dg = 0
dI:
	Fn1009(m, l0, ko, kp, dg)
	a = m.M
	goto b
bE:
	dd = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, dd+44370, 10, kh, ki)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn216(m, b+92, de, kj, dd+44380, 16, kk, kl)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = df
	km = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = km
	nF = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nF
	kn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if kn == df {
		goto b
	}
	m.Env.Free(m, de)
	a = m.M
	goto b
bC:
	da = b + 104
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn655(m, da, kb, kc)
	a = m.M
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(b)+104))
	db = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, da, f, e, kd+44360, 10, db, kf)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dc
	kg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = kg
	nE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nE
	if ke == dc {
		goto b
	}
	m.Env.Free(m, db)
	a = m.M
	goto b
bB:
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, j7+44351, 9, j8, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ka
	nD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nD
	goto b
by:
	c8 = m.G1
	aZ = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j5 = base.B2i32(s != aZ)
	if s != aZ {
		goto dJ
	}
	c9 = aZ
dK:
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j6 != 0 {
		goto c6
	}
	eR = bU
	bj = c8 + 44335
	eS = 4
	goto k
bx:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn655(m, b+104, jv, jw)
	a = m.M
	z = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+92, f, e, z+44279, 12, cs, jy)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cu = b + 16
	W = b + 80
	if uint32(r) < 1000 {
		aO = 10
		A = r
		goto dL
	}
	aM = 10
	X = r
dM:
	cv = W + aM
	cw = -4
	jA = m.G1
	cx = jA + 489912
	cy = 10000
	aN = base.I32_div_u_s(X, cy)
	cz = X - aN*cy
	cA = 65535
	cB = 100
	cC = base.I32_div_u_s(cz&cA, cB)
	cD = 1
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(cx+cC<<(uint(cD)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(cv+cw))) = uint16(jB)
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(cx+(cz-cC*cB)&cA<<(uint(cD)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(cv+-2))) = uint16(jC)
	cE = aM + cw
	if 9999999 < uint32(X) {
		aM = cE
		X = aN
		goto dM
	}
	aO = cE
	A = aN
dL:
	if 9 < uint32(A) {
		goto dN
	}
	aP = aO
	aQ = A
dO:
	if r == 0 {
		goto dP
	}
	if aQ == 0 {
		aR = aP
		goto dQ
	}
dP:
	cJ = aP + -1
	jF = m.G1
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF+489912+aQ<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(W+cJ))) = uint8(jG)
	aR = cJ
dQ:
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = 10 - aR
	*(*int32)(unsafe.Add(a, uint32(cu))) = W + aR
	jH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn655(m, b+104, jH, jI)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+80, ct, jz, z+44291, 12, cK, jK)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = b + 68
	if uint32(Y) < 1000 {
		aU = 10
		B = Y
		goto dR
	}
	aS = 10
	aa = Y
dS:
	cN = Z + aS
	cO = -4
	jM = m.G1
	cP = jM + 489912
	cQ = 10000
	aT = base.I32_div_u_s(aa, cQ)
	cR = aa - aT*cQ
	cS = 65535
	cT = 100
	cU = base.I32_div_u_s(cR&cS, cT)
	cV = 1
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(cP+cU<<(uint(cV)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(cN+cO))) = uint16(jN)
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(cP+(cR-cU*cT)&cS<<(uint(cV)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(cN+-2))) = uint16(jO)
	cW = aS + cO
	if 9999999 < uint32(aa) {
		aS = cW
		aa = aT
		goto dS
	}
	aU = cW
	B = aT
dR:
	if 9 < uint32(B) {
		goto dT
	}
	aV = aU
	aW = B
dU:
	if Y == 0 {
		goto dV
	}
	if aW == 0 {
		aX = aV
		goto dW
	}
dV:
	c1 = aV + -1
	jR = m.G1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR+489912+aW<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(Z+c1))) = uint8(jS)
	aX = c1
dW:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = 10 - aX
	*(*int32)(unsafe.Add(a, uint32(cM))) = Z + aX
	c2 = b + 104
	jT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn655(m, c2, jT, jU)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+68, cL, jL, z+44303, 15, c3, jW)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 1
	jY = base.B2i32(r != aY)
	if r != aY {
		goto dX
	}
	c5 = aY
dY:
	Fn655(m, c2, c5, jY)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+104, c4, jX, z+44318, 17, c6, j0)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j1
	nC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nC
	if jZ == c7 {
		goto dZ
	}
	m.Env.Free(m, c6)
	a = m.M
dZ:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j2 == 0 {
		goto d0
	}
	m.Env.Free(m, c4)
	a = m.M
d0:
	if jV == 0 {
		goto d1
	}
	m.Env.Free(m, c3)
	a = m.M
d1:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j3 == 0 {
		goto d2
	}
	m.Env.Free(m, cL)
	a = m.M
d2:
	if jJ == 0 {
		goto d3
	}
	m.Env.Free(m, cK)
	a = m.M
d3:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if j4 == 0 {
		goto d4
	}
	m.Env.Free(m, ct)
	a = m.M
d4:
	if jx == 0 {
		goto b
	}
	m.Env.Free(m, cs)
	a = m.M
	goto b
bw:
	co = b + 104
	cp = 0
	jo = m.G0
	p = jo - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
	jp = Fn1007(m, l1+8, p)
	a = m.M
	if jp == cp {
		goto d5
	}
	aL = m.G1
	Fn223(m, aL+461977, 55, p+15, aL+495508, aL+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	cf = l1 + 8
	U = b + 104
	jb = m.G0
	h = jb - 16
	m.G0 = h
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg < ce {
		goto d6
	}
	ch = 1
d7:
	switch ch {
	default:
	case 1:
		goto d8
	case 2:
		goto d9
	case 3:
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1 + 16
	jc = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(jc+129)<<32 | base.I64_extend_i32_u(h+4)
	ci = m.G1
	jd = Fn306(m, U, ci+518148, ci+3861, h+8)
	a = m.M
	V = jd
d:
	m.G0 = h + 16
	if V != 0 {
		goto cB
	}
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+104, f, e, jk+44262, 4, cm, jm)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cn
	jn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jn
	nz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nz
	if jl == cn {
		goto b
	}
	m.Env.Free(m, cm)
	a = m.M
	goto b
bu:
	ca = b + 104
	cb = 0
	i4 = m.G0
	o = i4 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	i5 = Fn1007(m, l1+8, o)
	a = m.M
	if i5 == cb {
		goto eb
	}
	aK = m.G1
	Fn223(m, aK+461977, 55, o+15, aK+495508, aK+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967296
	b1 = l1 + 8
	S = b + 104
	iR = m.G0
	g = iR - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 < b0 {
		goto ec
	}
	b3 = 1
ed:
	switch b3 {
	default:
	case 1:
		goto ee
	case 2:
		goto ef
	case 3:
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1 + 16
	iS = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(iS+129)<<32 | base.I64_extend_i32_u(g+4)
	b4 = m.G1
	iT = Fn306(m, S, b4+518148, b4+3861, g+8)
	a = m.M
	T = iT
e:
	m.G0 = g + 16
	if T != 0 {
		goto cC
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+104, f, e, i0+44254, 4, b8, i2)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b9
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i3
	nw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nw
	if i1 == b9 {
		goto b
	}
	m.Env.Free(m, b8)
	a = m.M
	goto b
bs:
	bW = b + 104
	bX = 0
	iK = m.G0
	n = iK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967296
	iL = Fn1007(m, l1+8, n)
	a = m.M
	if iL == bX {
		goto eh
	}
	aJ = m.G1
	Fn223(m, aJ+461977, 55, n+15, aJ+495508, aJ+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, iG+44225, 13, iH, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iJ
	nt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nt
	goto b
bo:
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn216(m, b+104, f, e, iC+44214, 11, iD, iE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iF
	ns = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ns
	goto b
bm:
	bV = q ^ -2147483648
	goto bn
ei:
	iN = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+92, f, e, iN+44250, 4, bY, iO)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bZ
	iP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iP
	nv = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nv
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if iQ == bZ {
		goto b
	}
	m.Env.Free(m, bY)
	a = m.M
	goto b
eh:
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = iM
	nu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = nu
	m.G0 = n + 16
	goto ei
eg:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1 + 12
	iY = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(iY+46)<<32 | base.I64_extend_i32_u(g+4)
	b7 = m.G1
	iZ = Fn306(m, S, b7+518148, b7+3861, g+8)
	a = m.M
	T = iZ
	goto e
ef:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1 + 16
	iW = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(iW+131)<<32 | base.I64_extend_i32_u(g+4)
	b6 = m.G1
	iX = Fn306(m, S, b6+518148, b6+3861, g+8)
	a = m.M
	T = iX
	goto e
ee:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b1
	iU = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(iU+130)<<32 | base.I64_extend_i32_u(g+4)
	b5 = m.G1
	iV = Fn306(m, S, b5+518148, b5+3861, g+8)
	a = m.M
	T = iV
	goto e
ec:
	b3 = b2 ^ -2147483648
	goto ed
ej:
	i7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+92, f, e, i7+44258, 4, cc, i8)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i9
	ny = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ny
	ja = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ja == cd {
		goto b
	}
	m.Env.Free(m, cc)
	a = m.M
	goto b
eb:
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = i6
	nx = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = nx
	m.G0 = o + 16
	goto ej
ea:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1 + 12
	ji = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ji+46)<<32 | base.I64_extend_i32_u(h+4)
	cl = m.G1
	jj = Fn306(m, U, cl+518148, cl+3861, h+8)
	a = m.M
	V = jj
	goto d
d9:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1 + 16
	jg = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(jg+131)<<32 | base.I64_extend_i32_u(h+4)
	ck = m.G1
	jh = Fn306(m, U, ck+518148, ck+3861, h+8)
	a = m.M
	V = jh
	goto d
d8:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cf
	je = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(je+130)<<32 | base.I64_extend_i32_u(h+4)
	cj = m.G1
	jf = Fn306(m, U, cj+518148, cj+3861, h+8)
	a = m.M
	V = jf
	goto d
d6:
	ch = cg ^ -2147483648
	goto d7
ek:
	jr = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn216(m, b+92, f, e, jr+44266, 13, cq, js)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	jt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jt
	nB = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nB
	ju = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ju == cr {
		goto b
	}
	m.Env.Free(m, cq)
	a = m.M
	goto b
d5:
	jq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = jq
	nA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(co))) = nA
	m.G0 = p + 16
	goto ek
dN:
	cF = aO + -2
	jD = m.G1
	cG = 65535
	cH = 100
	cI = base.I32_div_u_s(A&cG, cH)
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD+489912+(A-cI*cH)&cG<<1))))
	*(*uint16)(unsafe.Add(a, uint32(W+cF))) = uint16(jE)
	aP = cF
	aQ = cI
	goto dO
dT:
	cX = aU + -2
	jP = m.G1
	cY = 65535
	cZ = 100
	c0 = base.I32_div_u_s(B&cY, cZ)
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(jP+489912+(B-c0*cZ)&cY<<1))))
	*(*uint16)(unsafe.Add(a, uint32(Z+cX))) = uint16(jQ)
	aV = cX
	aW = c0
	goto dU
dX:
	c5 = z + 211519
	goto dY
dJ:
	c9 = c8 + 211519
	goto dK
dH:
	dg = l1 + 28
	goto dI
dA:
	dB = a3 + -2
	k0 = m.G1
	dC = 65535
	dD = 100
	dE = base.I32_div_u_s(C&dC, dD)
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(k0+489912+(C-dE*dD)&dC<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ac+dB))) = uint16(k1)
	a4 = dB
	a5 = dE
	goto dB
dv:
	dY = 20
	if D == dY {
		goto cA
	}
	dZ = dY
	d0 = b + 104 + D
	goto dw
do:
	eg = 20
	if F == eg {
		goto cy
	}
	eh = eg
	ei = b + 104 + F
	goto dp
dh:
	ey = 20
	if H == ey {
		goto cw
	}
	ez = ey
	eA = b + 104 + H
	goto di
c9:
	eM = bf + -2
	lJ = m.G1
	eN = 65535
	eO = 100
	eP = base.I32_div_u_s(J&eN, eO)
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ+489912+(J-eP*eO)&eN<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ai+eM))) = uint16(lK)
	bg = eM
	bh = eP
	goto da
cV:
	e6 = bm + -2
	l3 = m.G1
	e7 = 65535
	e8 = 100
	e9 = base.I32_div_u_s(K&e7, e8)
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(l3+489912+(K-e9*e8)&e7<<1))))
	*(*uint16)(unsafe.Add(a, uint32(al+e6))) = uint16(l4)
	bn = e6
	bo = e9
	goto cW
cN:
	fr = bs + -2
	mo = m.G1
	fs = 65535
	ft = 100
	fu = base.I32_div_u_s(L&fs, ft)
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(mo+489912+(L-fu*ft)&fs<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+104+fr))) = uint16(mp)
	bt = fu
	N = fr
	goto cO
cQ:
	fx = 10
	if N == fx {
		goto cu
	}
	fy = fx
	fz = 0
	fA = b + 104 + N
	goto cR
cF:
	fL = bw + -2
	mw = m.G1
	fM = 65535
	fN = 100
	fO = base.I32_div_u_s(P&fM, fN)
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(mw+489912+(P-fO*fN)&fM<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+104+fL))) = uint16(mx)
	bx = fO
	Q = fL
	goto cG
cI:
	fR = 10
	if Q == fR {
		goto cs
	}
	fS = fR
	fT = 0
	fU = b + 104 + Q
	goto cJ
cn:
	Fn194(m, 1, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m2 = m.G1
	f8 = 0
	Fn216(m, b+92, bF, f7, m2+44318, 17, 1, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = f8
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = m3
	nU = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nU
	goto cp
ci:
	Fn194(m, 1, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m7 = m.G1
	gd = 0
	Fn216(m, b+92, bG, gb, m7+44318, 17, 1, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = gd
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = m8
	nW = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nW
	goto ck
cb:
	Fn194(m, 1, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	ne = m.G1
	gj = 0
	Fn216(m, b+92, bH, gi, ne+44318, 17, 1, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = gj
	nf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = nf
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n0
	goto cd
b6:
	Fn194(m, 1, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	nj = m.G1
	gn = 0
	Fn216(m, b+92, bI, gm, nj+44318, 17, 1, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn
	nk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = nk
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n2
	goto b8
b1:
	no = m.G1
	gs = 0
	Fn216(m, b+92, bJ, gr, no+44318, 17, 1, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = gs
	np = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = np
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n4
	goto b3
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jH, b, jI, bN, e8, jJ, jK, jL, jM, jN, jO, bO, bP, jP, jQ, s int32
	var e9, jR, jS, jT, bQ, fa, jU, jV, jW, aK, fb, jX, jY, jZ, as, j0 int32
	var j1, aL, j2, aM, ai, aj, fc, at, aN, fd, fe, L, bR, ff, e, fg int32
	var fh, fi, bS, j3, C, au, q, j4, bT, fj, j5, bU, fk, j6, j7, bV int32
	var bW, j8, bX, fl, j9, bY, fm, fn, ak, ka, kb, bZ, aO, fo, fp, fq int32
	var kc, kd, ke, fr, b0, b1, fs, ft, kf, kg, kh, ki, kj, fu, kk, kl int32
	var fv, km, al, fw, kn, b2, ko, kp, kq, kr, ks, kt, b3, av, aP, ku int32
	var kv, kw, u, kx, b4, fx, fy, ky, N, b5, fz, fA, kz, fB, fC, b6 int32
	var b7, kA, kB, kC, kD, kE, b8, kF, kG, kH, kI, kJ, kK, kL, kM, t int32
	var kN, b9, fD, fE, kO, O, ca, fF, fG, kP, fH, fI, cb, cc, kQ, kR int32
	var kS, kT, kU, cd, kV, kW, kX, ce, fJ, fK, d, fL, kY, cf, aw, cg int32
	var kZ, ch, fM, k0, ci, fN, k1, k2, cj, ck, k3, cl, fO, k4, cm, fP int32
	var fQ, am, k5, k6, cn, aQ, fR, fS, fT, k7, k8, k9, fU, co, cp, fV int32
	var fW, la, lb, lc, ld, le, fX, lf, lg, aR, cq, lh, li, lj, lk, ll int32
	var lm, D, cr, fY, fZ, ln, f0, f1, f2, f3, f4, f5, lo, lp, f6, cs int32
	var f7, lq, f8, f9, ga, gb, lr, ct, aS, gc, ls, lt, gd, lu, cu, ge int32
	var lv, aT, ax, lw, aU, gf, lx, aV, ly, cv, lz, lA, cw, gg, gh, gi int32
	var cx, lB, x, gj, gk, lC, cy, lD, y, gl, gm, lE, gn, gp, gq, cz int32
	var lF, z, gr, gs, lG, lH, lI, gt, lJ, gu, lK, lL, gv, gw, lM, lN int32
	var v, lO, cA, gx, gy, lP, P, cB, gz, gA, lQ, gB, gC, cC, cD, lR int32
	var lS, lT, lU, lV, cE, lW, lX, lY, lZ, gD, l4, aW, cF, l5, l6, E int32
	var l7, cG, gE, l8, cH, l9, ma, mb, mc, gF, md, me, gG, mf, mg, gH int32
	var mh, aX, cI, mi, mj, F, mk, cJ, gI, ml, cK, mm, mn, mo, mp, gJ int32
	var mq, mr, ms, mt, aY, cL, cM, mu, mv, mw, mx, G, my, cN, gK, mz int32
	var cO, mA, mB, mC, mD, gL, mE, mF, mG, mH, gM, mI, mJ, gN, mK, cP int32
	var gO, gP, gQ, an, gR, gS, mL, cQ, mM, gT, cR, gU, mN, mO, mP, ao int32
	var mQ, mR, mS, gV, gW, gX, gY, mT, ap, mU, gZ, mV, aZ, a0, mW, Q int32
	var g0, mX, g1, g2, cS, cT, mY, mZ, m0, m1, m2, m3, a1, cU, m4, cV int32
	var m5, a2, cW, m6, R, cX, g3, g4, m7, g5, g6, cY, cZ, m8, m9, na int32
	var nb, nc, nd, c0, g7, ne, nf, H, g8, r, ng, nh, c1, a3, a4, ni int32
	var S, c2, g9, ha, nj, hb, hc, c3, c4, nk, nl, nm, nn, no, c5, np int32
	var nq, hd, a5, nr, a6, a7, ns, T, c6, he, hf, nt, hg, hh, c7, c8 int32
	var nu, nv, nw, nx, ny, c9, nz, nA, nB, aq, hi, nC, ay, nD, nE, nF int32
	var nG, nH, nI, a8, da, hj, db, a9, nJ, nK, k, nL, nM, dc, dd, nN int32
	var de, nO, nP, nQ, nR, nS, df, dg, nT, dh, nU, nV, hk, di, hl, hm int32
	var dj, ba, nW, nX, l, nY, nZ, dk, dl, n0, dm, n1, n2, n3, n4, n5 int32
	var dn, do, n6, dp, n7, n8, hn, ho, n9, oa, hp, hq, hr, hs, ht, ob int32
	var c, oc, od, dq, bb, oe, U, dr, hu, hv, of, hw, hx, ds, dt, og int32
	var oh, oi, oj, ok, du, ol, om, on, oo, hy, op, dv, bc, oq, V, dw int32
	var hz, hA, or, hB, hC, dx, dy, os, ot, ou, ov, ow, az, aA, ox, oy int32
	var oz, dz, oA, dA, oB, W, dB, hD, hE, oC, hF, hG, dC, dD, oD, oE int32
	var oF, oG, oH, bd, dE, hH, oI, oJ, dF, oK, X, dG, hI, hJ, oL, hK int32
	var hL, dH, dI, oM, oN, oO, oP, oQ, oR, dJ, hM, oS, hN, dK, oT, Y int32
	var dL, hO, hP, oU, hQ, hR, dM, dN, oV, oW, oX, oY, oZ, o0, dO, dP int32
	var dQ, hS, o1, be, o2, Z, dR, hT, hU, o3, hV, hW, dS, dT, o4, o5 int32
	var o6, o7, o8, o9, dU, hX, pa, hY, hZ, bf, dV, pb, pc, I, dW, h0 int32
	var h1, pd, h2, h3, h4, h5, h6, h7, pe, pf, h8, dX, h9, pg, ia, ib int32
	var ic, id, ph, dY, bg, ie, pi, pj, ig, pk, dZ, ih, pl, bh, aB, pm int32
	var bi, ii, pn, bj, po, d0, pp, pq, pr, ps, pt, d1, bk, pu, d2, bl int32
	var pv, aa, d3, ij, ik, pw, il, im, d4, d5, px, py, pz, pA, pB, d6 int32
	var pC, pD, d7, pE, pF, pG, pH, pI, pJ, J, d8, in, io, pK, ip, iq int32
	var ir, is, it, iu, pL, pM, iv, d9, iw, pN, ix, iy, iz, iA, pO, ea int32
	var bm, iB, pP, pQ, iC, pR, eb, iD, pS, bn, aC, pT, bo, iE, pU, bp int32
	var pV, ec, pW, iF, pX, ed, bq, pY, ab, ee, iG, iH, pZ, iI, iJ, ef int32
	var eg, p0, p1, p2, p3, p4, eh, p5, p6, ei, p7, iK, p8, p9, qa, qb int32
	var qc, iL, ej, br, ek, qd, qe, n, qf, qg, el, em, qh, en, qi, qj int32
	var qk, ql, qm, eo, ep, qn, eq, qo, qp, iM, iN, qq, qr, qs, iO, qt int32
	var qu, iP, qv, qw, er, qx, A, iQ, iR, qy, iS, qz, qA, qB, qC, iT int32
	var qD, iU, qE, qF, qG, qH, es, bs, qI, et, qJ, qK, o, qL, qM, eu int32
	var ev, qN, ew, qO, qP, qQ, qR, qS, ex, ey, qT, ez, qU, qV, iV, eA int32
	var iW, iX, qW, qX, iY, B, qY, eB, bt, qZ, ac, eC, iZ, i0, q0, i1 int32
	var i2, eD, eE, q1, q2, q3, q4, q5, eF, q6, q7, i3, ad, ae, af, eG int32
	var bu, eH, i4, q8, eI, bv, bw, q9, ag, eJ, i5, i6, ra, i7, i8, eK int32
	var eL, rb, rc, rd, re, rf, eM, rg, rh, i9, ri, rj, bx, by, bz, rk int32
	var rl, aD, rm, rn, ro, rp, rq, rr, eN, K, eO, rs, ja, jb, jc, j int32
	var bA, g, i, aE, jd, eP, p, bB, bC, bD, je, rt, ru, eQ, rv, rw int32
	var eR, jf, jg, rx, bE, eS, jh, ry, eT, rz, eU, rA, eV, aF, bF, rB int32
	var ji, aG, rC, rD, rE, aH, rF, rG, rH, jj, rI, jk, h, jl, rJ, rK int32
	var rL, aI, rM, rN, rO, rP, rQ, ar, ah, rR, eW, jm, bG, rS, rT, jn int32
	var jo, jp, rU int32
	var jq, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, aJ, r8 int64
	var eX, r9, jr, js, sa, sb, jt, eY, sc, ju, eZ, jv, e0, bH, jw, e1 int64
	var bI, jx, jy, jz, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so int64
	var sp, sq, sr, ss, jA, st, su, sv, sw, e2, jB, e3, bJ, jC, e4, bK int64
	var e5, jD, e6, bL, jE, e7, bM, jF, sx, sy, sz, sA, jG, sB, sC, sD int64
	var sE, sF, sG, w, f, sH, sI, sJ, sK int64
	jH = m.G0
	b = jH - 656
	m.G0 = b
	jI = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[0])))
	if bN <= -1 {
		goto aD
	}
	e8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[0]))) = bN + 1
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[1]))))
	if jJ == 0 {
		goto aE
	}
	Fn186(m)
	a = m.M
aE:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jq
	jK = m.G1
	Fn249(m, b+192, jK+496984, l1, l2, l3, b+16, 4)
	a = m.M
	rV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if rV != 1 {
		goto aF
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+224))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gV = jM
	gW = jN
	gX = jL
aG:
	if gW == 1 {
		eW = gV
		jm = b
		bG = gX
		goto w
	}
	gY = m.G1
	mT = m.G0
	ap = mT - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(ap))) = gY + 205295
	mU = m.G2
	gZ = 8
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = base.I64_extend_i32_u(mU+gZ)<<32 | base.I64_extend_i32_u(ap)
	mV = m.G1
	Fn217(m, mV+3861, ap+gZ, gY+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jp = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[0]))) = rU + -1
	m.G0 = jo + 656
	return jn
w:
	if eW != 0 {
		goto aI
	}
	m.Env.PyErr_SetRaisedException(m, bG)
	a = m.M
aJ:
	jn = 0
	jo = jm
	goto x
b:
	rR = m.G1
	Fn322(m, ah+192)
	a = m.M
	eW = ar
	jm = ah
	bG = rR + 493696
	goto w
y:
	rJ = *(*int32)(unsafe.Add(a, uint32(h)+456))
	*(*int32)(unsafe.Add(a, uint32(h)+624)) = rJ
	sJ = *(*int64)(unsafe.Add(a, uint32(h)+448))
	*(*int64)(unsafe.Add(a, uint32(h)+616)) = sJ
	rK = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+552)) = base.I64_extend_i32_u(rK+156)<<32 | base.I64_extend_i32_u(h+616)
	rL = m.G1
	Fn214(m, h+576, rL+3399, h+552)
	a = m.M
	aI = m.Env.Malloc(m, int32(12))
	a = m.M
	if aI == 0 {
		goto aH
	}
	rM = *(*int32)(unsafe.Add(a, uint32(h)+584))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = rM
	sK = *(*int64)(unsafe.Add(a, uint32(h)+576))
	*(*int64)(unsafe.Add(a, uint32(aI))) = sK
	rN = *(*int32)(unsafe.Add(a, uint32(h)+616))
	if rN == 0 {
		goto aK
	}
	rO = *(*int32)(unsafe.Add(a, uint32(h)+620))
	m.Env.Free(m, rO)
	a = m.M
aK:
	rP = *(*int32)(unsafe.Add(a, uint32(h)+416))
	if rP == 0 {
		goto aL
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(h)+420))
	m.Env.Free(m, rQ)
	a = m.M
aL:
	if jk == 0 {
		ar = aI
		ah = h
		goto b
	}
	m.Env.Free(m, jl)
	a = m.M
	ar = aI
	ah = h
	goto b
j:
	aE = g + 616
	if j == 0 {
		goto z
	}
	jd = j + -7
	if uint32(j) < uint32(jd) {
		goto aM
	}
	eP = jd
aN:
	p = 0
aO:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	bC = base.I32_extend8_s(bB)
	if bC < 0 {
		goto aP
	}
	if ((i+3)&-4-i-p)&3 != 0 {
		goto aQ
	}
	if uint32(eP) <= uint32(p) {
		aF = p
		goto A
	}
	bD = p
aR:
	je = i + bD
	rt = *(*int32)(unsafe.Add(a, uint32(je+4)))
	ru = *(*int32)(unsafe.Add(a, uint32(je)))
	if (rt|ru)&-2139062144 != 0 {
		aF = bD
		goto A
	}
	eQ = bD + 8
	if uint32(eQ) < uint32(eP) {
		bD = eQ
		goto aR
	}
	aF = eQ
A:
	if uint32(j) <= uint32(aF) {
		aG = aF
		goto f
	}
	bF = aF
aS:
	rB = int32(*(*int8)(unsafe.Add(a, uint32(i+bF))))
	if rB < 0 {
		aG = bF
		goto f
	}
	ji = bF + 1
	if j != ji {
		bF = ji
		goto aS
	}
z:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
aT:
	rC = *(*int32)(unsafe.Add(a, uint32(g)+616))
	if rC == 0 {
		goto aU
	}
	sH = *(*int64)(unsafe.Add(a, uint32(g)+620))
	*(*int64)(unsafe.Add(a, uint32(g)+552)) = sH
	rD = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+416)) = base.I64_extend_i32_u(rD+157)<<32 | base.I64_extend_i32_u(g+552)
	rE = m.G1
	Fn214(m, g+576, rE+3399, g+416)
	a = m.M
	aH = m.Env.Malloc(m, int32(12))
	a = m.M
	if aH == 0 {
		goto aV
	}
	rF = *(*int32)(unsafe.Add(a, uint32(g)+584))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = rF
	sI = *(*int64)(unsafe.Add(a, uint32(g)+576))
	*(*int64)(unsafe.Add(a, uint32(aH))) = sI
	if bA == 0 {
		ar = aH
		ah = g
		goto b
	}
	m.Env.Free(m, i)
	a = m.M
	ar = aH
	ah = g
	goto b
B:
	rs = *(*int32)(unsafe.Add(a, uint32(K)+448))
	if rs != -1 {
		jk = eN
		h = K
		jl = eO
		goto y
	}
	ja = *(*int32)(unsafe.Add(a, uint32(K)+416))
	jb = *(*int32)(unsafe.Add(a, uint32(K)+420))
	jc = *(*int32)(unsafe.Add(a, uint32(K)+424))
	if eN == 0 {
		j = jc
		bA = ja
		g = K
		i = jb
		goto j
	}
	m.Env.Free(m, eO)
	a = m.M
	j = jc
	bA = ja
	g = K
	i = jb
	goto j
k:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = rr
	sG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sG
	eN = s
	K = b
	eO = L
	goto B
C:
	m4 = 91
	*(*uint8)(unsafe.Add(a, uint32(cU+a1))) = uint8(m4)
	cV = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cV
	if ai != 0 {
		goto aW
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if m5 != cV {
		c0 = cV
		g7 = cU
		goto D
	}
	a2 = b + 552
	cW = 1
	m6 = m.G0
	R = m6 - 16
	m.G0 = R
	cX = a1 + 2
	if uint32(cW) <= uint32(cX) {
		goto aX
	}
	g3 = 0
	Fn257(m, g3, g3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 4294967296
	aZ = b + 552
	a0 = 1
	mW = m.G0
	Q = mW - 16
	m.G0 = Q
	g0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	mX = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g1 = 8
	g2 = g0 << 1
	if uint32(a0) < uint32(g2) {
		goto aZ
	}
	cS = a0
a0:
	if uint32(cS) < uint32(g1) {
		goto a1
	}
	cT = cS
a2:
	Fn259(m, Q+4, g0, mX, cT, a0, a0)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if mY != 1 {
		goto a3
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, mZ, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	mQ = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	mR = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	mS = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	gV = mR
	gW = mS
	gX = mQ
	goto aG
a4:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = mO
	su = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = sw
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = mN
	mP = m.G1
	Fn265(m, b+40, mP+52655, 6, b+576)
	a = m.M
	ao = b + 32
	goto g
aD:
	mL = m.G0
	cQ = mL - 16
	m.G0 = cQ
	if bN != -1 {
		goto a5
	}
	mM = m.G2
	gT = 8
	cR = m.G1
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = base.I64_extend_i32_u(mM+gT)<<32 | base.I64_extend_i32_u(cR+525876)
	Fn217(m, cR+3861, cQ+gT, cR+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	jO = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = base.B2i32(bO != 0) & base.B2i32(bO != jO)
	if bP != 1 {
		s = l2
		goto a6
	}
	Fn484(m, b+192, bO)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if jP != 0 {
		goto a4
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	s = jQ
a6:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e9 == 0 {
		goto a7
	}
	Fn314(m, b+192, e9)
	a = m.M
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jR != 0 {
		goto a8
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	bQ = jS
a9:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(bQ)
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fa == 0 {
		goto ba
	}
	Fn314(m, b+192, fa)
	a = m.M
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jU != 0 {
		goto bb
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	aK = jV
bc:
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(aK)
	fb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fb == 0 {
		goto bd
	}
	Fn314(m, b+192, fb)
	a = m.M
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jX != 0 {
		goto be
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	as = jY
bf:
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(as)
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[2])))
	if j1 == 2 {
		goto bg
	}
	Fn317(m, b+655)
	a = m.M
bg:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+408)) = uint8(aL)
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483647
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+381)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+389)) = 33685505
	j2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = j2 + 604440
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn991(m, b+8, bQ&1)
	a = m.M
	aj = ai * 200
	if aj <= -1 {
		goto E
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto bh
	}
	aN = m.Env.Malloc(m, aj)
	a = m.M
	if aN == 0 {
		goto bi
	}
	if bP != 0 {
		fd = aN
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = aj
	a1 = 0
	cU = aN
	goto C
a7:
	bQ = 1
	goto a9
a8:
	rW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rZ
	jT = m.G1
	Fn265(m, b+80, jT+53256, 11, b+576)
	a = m.M
	ao = b + 72
	goto g
ba:
	aK = 1
	goto bc
bb:
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r3
	jW = m.G1
	Fn265(m, b+120, jW+53267, 15, b+576)
	a = m.M
	ao = b + 112
	goto g
bd:
	as = 1
	goto bf
be:
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r7
	jZ = m.G1
	Fn265(m, b+160, jZ+53282, 13, b+576)
	a = m.M
	ao = b + 152
	goto g
E:
	gS = m.G1
	Fn217(m, gS+202154, 35, gS+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn194(m, 1, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if s <= -1 {
		goto E
	}
	if s != 0 {
		goto bj
	}
	L = 1
bk:
	if s == 0 {
		goto bl
	}
	base.MemoryFill(m, L, int32(32), s)
bl:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+440)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aj
	Fn701(m, b+576, b+416, 1, ai)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ff == -1 {
		goto bm
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = r8
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ff
	jk = s
	h = b
	jl = L
	goto y
bh:
	if bP == 0 {
		goto aY
	}
	fd = 1
	goto F
bn:
	Fn194(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	fe = m.Env.Malloc(m, s)
	a = m.M
	if fe == 0 {
		goto bn
	}
	L = fe
	goto bk
bm:
	e = *(*int32)(unsafe.Add(a, uint32(b)+584))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if ai == 0 {
		gP = s
		gQ = fg
		an = b
		gR = L
		goto G
	}
	fh = aK & 1
	if fh != 0 {
		goto bo
	}
	fi = 3
bp:
	bS = e + 12
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	C = b + 584
	au = fg
	q = aM
bq:
	if au&1 != 0 {
		goto br
	}
	if au&65280 == 256 {
		goto bs
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(j4-bT) {
		bU = bT
		goto bt
	}
	fj = 1
	Fn255(m, e, bT, 2, fj, fj)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = j5
bt:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j6 = 2604
	*(*uint16)(unsafe.Add(a, uint32(fk+bU))) = uint16(j6)
	bY = bU + 2
	fm = fk
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bY
	fn = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if fn == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if ak == 0 {
		goto H
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bS)))
	kb = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = kb
	aO = bY
	fo = fm
	fp = fn
bv:
	if uint32(ak) <= uint32(bZ-aO) {
		fr = bZ
		b0 = aO
		b1 = fo
		goto bw
	}
	fq = 1
	Fn255(m, e, aO, ak, fq, fq)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	ke = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fr = kd
	b0 = ke
	b1 = kc
bw:
	if ak == 0 {
		goto bx
	}
	base.MemoryCopy(m, b1+b0, ka, ak)
bx:
	fs = b0 + ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fs
	ft = fp + -1
	if ft != 0 {
		bZ = fr
		aO = fs
		fo = b1
		fp = ft
		goto bv
	}
H:
	kf = 255
	*(*uint8)(unsafe.Add(a, uint32(b+528))) = uint8(kf)
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+528)))
	if kg == 255 {
		goto by
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 4294967296
	kh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kh + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 616
	ki = Fn756(m, b+552, b+576)
	a = m.M
	if ki != 0 {
		goto bz
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = kj
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r9
	if eX&255 != 3 {
		goto bA
	}
	fu = base.I32_wrap_i64(int64(uint64(eX) >> 32))
	kk = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	m.T0[kk].(func(*base.Module, int32))(m, fu)
	a = m.M
bA:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jr
	kl = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kl
	if base.I32_wrap_i64(jr) == -1 {
		cP = au
		goto I
	}
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(an)+580)) = e
	*(*int32)(unsafe.Add(a, uint32(an)+576)) = gQ
	Fn703(m, an+448, an+576)
	a = m.M
	eN = gP
	K = an
	eO = gR
	goto B
bo:
	fi = 4
	goto bp
bB:
	gP = s
	gQ = cP
	an = b
	gR = L
	goto G
I:
	gO = q + 56
	if gO != aM+ai*56 {
		au = cP
		q = gO
		goto bq
	}
	goto bB
J:
	if gN != -1 {
		goto k
	}
	mK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(mK)
	cP = au&-65282 | 512
	goto I
c:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+464))
	gN = mJ
	goto J
l:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mI
	st = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = st
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gM
	goto l
m:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if lI != -1 {
		goto l
	}
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(gt)
	Fn1000(m, b+576, q, j3)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if lJ != gt {
		goto bC
	}
	se = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sh
	Fn623(m, b+552, b+616)
	a = m.M
	si = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = si
	gu = *(*int32)(unsafe.Add(a, uint32(b)+552))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gu
	gN = gu
	goto J
L:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lH
	sd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sd
	goto m
bD:
	cz = m.G1
	lF = m.G0
	z = lF - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(z))) = cz + 461977
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cz + 495508
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 655
	gr = m.G2
	jz = 32
	gs = 8
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(gr+28)<<(uint(jz)%64) | base.I64_extend_i32_u(z+gs)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(gr+gs)<<(uint(jz)%64) | base.I64_extend_i32_u(z)
	lG = m.G1
	Fn217(m, lG+3518, z+16, cz+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gq = m.G1
	Fn217(m, gq+211340, 81, gq+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gp = m.G1
	Fn217(m, gp+211340, 81, gp+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	gn = m.G1
	Fn217(m, gn+211340, 81, gn+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	cy = m.G1
	lD = m.G0
	y = lD - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(y))) = cy + 461977
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cy + 495508
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 655
	gl = m.G2
	jy = 32
	gm = 8
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(gl+28)<<(uint(jy)%64) | base.I64_extend_i32_u(y+gm)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(gl+gm)<<(uint(jy)%64) | base.I64_extend_i32_u(y)
	lE = m.G1
	Fn217(m, lE+3518, y+16, cy+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn194(m, 1, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	cx = m.G1
	lB = m.G0
	x = lB - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(x))) = cx + 461977
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cx + 495508
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 655
	gj = m.G2
	jx = 32
	gk = 8
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(gj+28)<<(uint(jx)%64) | base.I64_extend_i32_u(x+gk)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(gj+gk)<<(uint(jx)%64) | base.I64_extend_i32_u(x)
	lC = m.G1
	Fn217(m, lC+3518, x+16, cx+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	gi = m.G1
	Fn217(m, gi+211340, 81, gi+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	j7 = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j7 != bV {
		bX = bV
		goto bJ
	}
	bW = 1
	Fn255(m, e, bV, bW, bW, bW)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = j8
bJ:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j9 = 10
	*(*uint8)(unsafe.Add(a, uint32(fl+bX))) = uint8(j9)
	bY = bX + 1
	fm = fl
	goto bu
by:
	Fn704(m, b+576, e, fi+as&255+base.B2i32(at != 0))
	a = m.M
	js = *(*int64)(unsafe.Add(a, uint32(b)+580))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if fv != -1 {
		*(*int64)(unsafe.Add(a, uint32(b)+468)) = js
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = fv
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = js
	km = *(*int32)(unsafe.Add(a, uint32(q)))
	if km != -2147483588 {
		goto bK
	}
	al = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if al != 0 {
		goto bL
	}
	fw = 1
	b3 = 0
	av = fw
	aP = fw
M:
	ku = m.G1
	Fn708(m, b+552, b+496, ku+204889, 4)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if kv != -1 {
		goto N
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if kw == 1 {
		goto bG
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+500))
	kx = *(*int32)(unsafe.Add(a, uint32(u)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 < uint32(kx-b4) {
		b8 = b4
		goto O
	}
	fx = 2
	fy = 1
	ky = m.G0
	N = ky - 16
	m.G0 = N
	b5 = fx + b4
	if uint32(fx) <= uint32(b5) {
		goto bM
	}
	fz = 0
	Fn257(m, fz, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 4294967296
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ko + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 616
	kp = *(*int32)(unsafe.Add(a, uint32(q)))
	kq = Fn1001(m, kp, b+576)
	a = m.M
	if kq != 0 {
		goto bH
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+624))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+620))
	kt = *(*int32)(unsafe.Add(a, uint32(b)+616))
	b3 = kr
	av = ks
	aP = base.B2i32(kt == 0)
	goto M
bL:
	kn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	b2 = m.Env.Malloc(m, al)
	a = m.M
	if b2 == 0 {
		goto bI
	}
	if al == 0 {
		goto bN
	}
	base.MemoryCopy(m, b2, kn, al)
bN:
	b3 = al
	av = b2
	aP = 0
	goto M
bO:
	kJ = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(kJ)
	if aP != 0 {
		goto bP
	}
	m.Env.Free(m, av)
	a = m.M
bP:
	kK = m.G1
	Fn708(m, b+504, b+496, kK+42325, 3)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if kL != -1 {
		goto l
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if kM == 1 {
		goto bF
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+500))
	kN = *(*int32)(unsafe.Add(a, uint32(t)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 < uint32(kN-b9) {
		cd = b9
		goto P
	}
	fD = 2
	fE = 1
	kO = m.G0
	O = kO - 16
	m.G0 = O
	ca = fD + b9
	if uint32(fD) <= uint32(ca) {
		goto bQ
	}
	fF = 0
	Fn257(m, fF, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kI
	sa = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sa
	if aP != 0 {
		goto c
	}
	m.Env.Free(m, av)
	a = m.M
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b8 + 2
	kF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kG = 8250
	*(*uint16)(unsafe.Add(a, uint32(kF+b8))) = uint16(kG)
	Fn718(m, b+552, u, av, b3)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if kH == -1 {
		goto bO
	}
	goto N
bR:
	kE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = kE
	goto O
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	kz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fB = 8
	fC = fA << 1
	if uint32(b5) < uint32(fC) {
		goto bS
	}
	b6 = b5
bT:
	if uint32(b6) < uint32(fB) {
		goto bU
	}
	b7 = b6
bV:
	Fn259(m, N+4, fA, kz, b7, fy, fy)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if kA != 1 {
		goto bW
	}
	kB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, kB, kC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	b6 = fC
	goto bT
bU:
	b7 = fB
	goto bV
bW:
	kD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = kD
	m.G0 = N + 16
	goto bR
P:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cd + 2
	kV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kW = 8250
	*(*uint16)(unsafe.Add(a, uint32(kV+cd))) = uint16(kW)
	kX = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if kX == -1 {
		goto bX
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)+52))
	Fn701(m, b+576, t, 1, ce)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if fJ == -1 {
		goto bY
	}
	sb = *(*int64)(unsafe.Add(a, uint32(b)+580))
	gM = fJ
	jA = sb
	goto K
bZ:
	kU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cd = kU
	goto P
bQ:
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	kP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fH = 8
	fI = fG << 1
	if uint32(ca) < uint32(fI) {
		goto b0
	}
	cb = ca
b1:
	if uint32(cb) < uint32(fH) {
		goto b2
	}
	cc = cb
b3:
	Fn259(m, O+4, fG, kP, cc, fE, fE)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kQ != 1 {
		goto b4
	}
	kR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, kR, kS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	cb = fI
	goto b1
b2:
	cc = fH
	goto b3
b4:
	kT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kT
	m.G0 = O + 16
	goto bZ
bY:
	d = *(*int32)(unsafe.Add(a, uint32(b)+584))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if ce == 0 {
		gh = fL
		goto Q
	}
	kY = *(*int32)(unsafe.Add(a, uint32(q)+48))
	cf = d + 12
	aw = fL
	cg = ce << 4
b5:
	if aw&1 != 0 {
		goto bE
	}
	if aw&65280 == 256 {
		goto b6
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(kZ-ch) {
		ci = ch
		goto b7
	}
	fM = 1
	Fn255(m, d, ch, 2, fM, fM)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = k0
b7:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k1 = 2604
	*(*uint16)(unsafe.Add(a, uint32(fN+ci))) = uint16(k1)
	cm = ci + 2
	fP = fN
b8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm
	fQ = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if fQ == 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if am == 0 {
		goto R
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	k6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = k6
	aQ = cm
	fR = fP
	fS = fQ
b9:
	if uint32(am) <= uint32(cn-aQ) {
		fU = cn
		co = aQ
		cp = fR
		goto ca
	}
	fT = 1
	Fn255(m, d, aQ, am, fT, fT)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fU = k8
	co = k9
	cp = k7
ca:
	if am == 0 {
		goto cb
	}
	base.MemoryCopy(m, cp+co, k5, am)
cb:
	fV = co + am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fV
	fW = fS + -1
	if fW != 0 {
		cn = fU
		aQ = fV
		fR = cp
		fS = fW
		goto b9
	}
R:
	la = 255
	*(*uint8)(unsafe.Add(a, uint32(b+544))) = uint8(la)
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	if lb == 255 {
		goto cc
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 4294967296
	lc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = lc + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 616
	ld = Fn756(m, b+568, b+576)
	a = m.M
	if ld != 0 {
		goto bD
	}
	le = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = le
	sc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sc
	if eY&255 != 3 {
		goto cd
	}
	fX = base.I32_wrap_i64(int64(uint64(eY) >> 32))
	lf = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	m.T0[lf].(func(*base.Module, int32))(m, fX)
	a = m.M
cd:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ju
	lg = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = lg
	if base.I32_wrap_i64(ju) == -1 {
		cw = aw
		goto S
	}
	goto L
bX:
	Fn701(m, b+576, t, 1, 0)
	a = m.M
	jt = *(*int64)(unsafe.Add(a, uint32(b)+580))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if fK != -1 {
		gM = fK
		jA = jt
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jt
	Fn703(m, b+504, b+520)
	a = m.M
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gh
	Fn703(m, b+504, b+576)
	a = m.M
	goto m
ce:
	gh = cw
	goto Q
b6:
	k2 = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k2 != cj {
		cl = cj
		goto cf
	}
	ck = 1
	Fn255(m, d, cj, ck, ck, ck)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = k3
cf:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = 10
	*(*uint8)(unsafe.Add(a, uint32(fO+cl))) = uint8(k4)
	cm = cl + 1
	fP = fO
	goto b8
S:
	gg = cg + -16
	if gg != 0 {
		aw = cw
		cg = gg
		goto b5
	}
	goto ce
cc:
	aR = kY + cg
	cq = aR + -8
	lh = *(*int32)(unsafe.Add(a, uint32(aR+-16)))
	switch lh {
	default:
	case 1:
		goto cg
	case 2:
		goto ch
	}
	li = *(*int32)(unsafe.Add(a, uint32(cq)))
	lj = *(*int32)(unsafe.Add(a, uint32(aR+-4)))
	Fn718(m, b+528, d, li, lj)
	a = m.M
T:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if lz != -1 {
		goto L
	}
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(lA)
	cw = aw&-65282 | 512
	goto S
ch:
	eZ = *(*int64)(unsafe.Add(a, uint32(cq)))
	lm = m.G0
	D = lm - 48
	m.G0 = D
	jv = eZ >> 63
	e0 = eZ ^ jv - jv
	if uint64(e0) < 10000 {
		cs = 20
		bI = e0
		goto ci
	}
	cr = 20
	bH = e0
cj:
	fY = D + 8 + cr
	fZ = -4
	ln = m.G1
	f0 = ln + 489912
	jw = 10000
	e1 = base.I64_div_u_s(bH, jw)
	f1 = base.I32_wrap_i64(bH - e1*jw)
	f2 = 65535
	f3 = 100
	f4 = base.I32_div_u_s(f1&f2, f3)
	f5 = 1
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(f0+f4<<(uint(f5)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(fY+fZ))) = uint16(lo)
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(f0+(f1-f4*f3)&f2<<(uint(f5)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(fY+-2))) = uint16(lp)
	f6 = cr + fZ
	if 99999999 < uint64(bH) {
		cr = f6
		bH = e1
		goto cj
	}
	cs = f6
	bI = e1
ci:
	if 99 < uint64(bI) {
		goto ck
	}
	ct = cs
	aS = base.I32_wrap_i64(bI)
cl:
	if uint32(aS) < 10 {
		goto cm
	}
	gc = ct + -2
	ls = m.G1
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(ls+489912+aS<<1))))
	*(*uint16)(unsafe.Add(a, uint32(D+8+gc))) = uint16(lt)
	cu = gc
cn:
	if -1 < eZ {
		aT = cu
		goto co
	}
	ge = cu + -1
	lv = 45
	*(*uint8)(unsafe.Add(a, uint32(D+8+ge))) = uint8(lv)
	aT = ge
co:
	ax = 20 - aT
	lw = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ax) <= uint32(lw-aU) {
		goto cp
	}
	gf = 1
	Fn255(m, d, aU, ax, gf, gf)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = lx
cq:
	if ax == 0 {
		cv = aV
		goto U
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, ly+aV, D+8+aT, ax)
	cv = aV
U:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cv + ax
	*(*int32)(unsafe.Add(a, uint32(b+528))) = -1
	m.G0 = D + 48
	goto T
cg:
	lk = *(*int32)(unsafe.Add(a, uint32(cq)))
	ll = *(*int32)(unsafe.Add(a, uint32(aR+-4)))
	Fn718(m, b+528, d, lk, ll)
	a = m.M
	goto T
ck:
	f7 = cs + -2
	lq = m.G1
	f8 = base.I32_wrap_i64(bI)
	f9 = 65535
	ga = 100
	gb = base.I32_div_u_s(f8&f9, ga)
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(lq+489912+(f8-gb*ga)&f9<<1))))
	*(*uint16)(unsafe.Add(a, uint32(D+8+f7))) = uint16(lr)
	ct = f7
	aS = gb
	goto cl
cm:
	gd = ct + -1
	lu = aS | 48
	*(*uint8)(unsafe.Add(a, uint32(D+8+gd))) = uint8(lu)
	cu = gd
	goto cn
cp:
	if aT == 20 {
		cv = aU
		goto U
	}
	aV = aU
	goto cq
bC:
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(b)+588))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+584))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Fn708(m, b+576, b+496, lK+42328, 3)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if lM != -1 {
		goto V
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if lN == 1 {
		goto cr
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+500))
	lO = *(*int32)(unsafe.Add(a, uint32(v)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 < uint32(lO-cA) {
		cE = cA
		goto W
	}
	gx = 2
	gy = 1
	lP = m.G0
	P = lP - 16
	m.G0 = P
	cB = gx + cA
	if uint32(gx) <= uint32(cB) {
		goto cs
	}
	gz = 0
	Fn257(m, gz, gz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.Env.Free(m, gv)
	a = m.M
	goto c
d:
	if gw == 0 {
		goto c
	}
	goto X
Y:
	if fh == 0 {
		goto n
	}
	Fn1033(m, b+576, q)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if mf != 1 {
		goto ct
	}
	sl = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = so
	Fn623(m, b+552, b+616)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mg
	sp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sp
	goto d
cr:
	gG = m.G1
	Fn217(m, gG+211340, 81, gG+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+24)) = uint8(gD)
	if as&gD == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = q + 40
	l4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 192
	aW = b + 616
	cF = b + 496
	Fn708(m, aW, cF, l4+42331, 5)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if l5 != -1 {
		goto Z
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if l6 == 1 {
		goto cv
	}
	E = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(E)))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 1 < uint32(l7-cG) {
		cH = cG
		goto cw
	}
	gE = 1
	Fn255(m, E, cG, 2, gE, gE)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = l8
cw:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cH + 2
	l9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ma = 8250
	*(*uint16)(unsafe.Add(a, uint32(l9+cH))) = uint16(ma)
	Fn1228(m, aW, b+576, E)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if mb != -1 {
		goto Z
	}
	mc = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+24)) = uint8(mc)
Z:
	md = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if md == -1 {
		goto Y
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = me
	sk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sk
	goto d
V:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = lZ
	sj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sj
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cE + 2
	lW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lX = 8250
	*(*uint16)(unsafe.Add(a, uint32(lW+cE))) = uint16(lX)
	Fn718(m, b+576, v, gv, lL)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if lY == -1 {
		goto cu
	}
	goto V
cx:
	lV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cE = lV
	goto W
cs:
	gA = *(*int32)(unsafe.Add(a, uint32(v)))
	lQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gB = 8
	gC = gA << 1
	if uint32(cB) < uint32(gC) {
		goto cy
	}
	cC = cB
cz:
	if uint32(cC) < uint32(gB) {
		goto cA
	}
	cD = cC
cB:
	Fn259(m, P+4, gA, lQ, cD, gy, gy)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if lR != 1 {
		goto cC
	}
	lS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, lS, lT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	cC = gC
	goto cz
cA:
	cD = gB
	goto cB
cC:
	lU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = lU
	m.G0 = P + 16
	goto cx
cv:
	gF = m.G1
	Fn296(m, gF+211340, 40, gF+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if at == 0 {
		goto o
	}
	Fn1002(m, b+576, q, at, fc)
	a = m.M
	aY = b + 616
	cL = b + 496
	cM = *(*int32)(unsafe.Add(a, uint32(b)+580))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+584))
	mv = m.G1
	Fn708(m, aY, cL, mv+42339, 3)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if mw != -1 {
		goto aa
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if mx == 1 {
		goto cD
	}
	G = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	my = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 1 < uint32(my-cN) {
		cO = cN
		goto cE
	}
	gK = 1
	Fn255(m, G, cN, 2, gK, gK)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cO = mz
cE:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cO + 2
	mA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mB = 8250
	*(*uint16)(unsafe.Add(a, uint32(mA+cO))) = uint16(mB)
	Fn718(m, aY, G, cM, mu)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if mC != -1 {
		goto aa
	}
	mD = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+24)) = uint8(mD)
aa:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if mE == -1 {
		goto cF
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mF
	sr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sr
	mG = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if mG == 0 {
		goto d
	}
	m.Env.Free(m, cM)
	a = m.M
	goto d
ct:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if gH == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	mh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 552
	aX = b + 616
	cI = b + 496
	Fn708(m, aX, cI, mh+42336, 3)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if mi != -1 {
		goto ab
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if mj == 1 {
		goto cG
	}
	F = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 1 < uint32(mk-cJ) {
		cK = cJ
		goto cH
	}
	gI = 1
	Fn255(m, F, cJ, 2, gI, gI)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cK = ml
cH:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cK + 2
	mm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mn = 8250
	*(*uint16)(unsafe.Add(a, uint32(mm+cK))) = uint16(mn)
	Fn1228(m, aX, b+576, F)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if mo != -1 {
		goto ab
	}
	mp = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(mp)
ab:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if mq == -1 {
		goto cI
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mr
	sq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sq
	ms = *(*int32)(unsafe.Add(a, uint32(b)+552))
	Fn1305(m, ms)
	a = m.M
	goto d
cG:
	gJ = m.G1
	Fn296(m, gJ+211340, 40, gJ+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+552))
	Fn1305(m, mt)
	a = m.M
	goto n
o:
	ss = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ss
	Fn705(m, b+464, b+576)
	a = m.M
	if gw == 0 {
		goto c
	}
	goto X
cD:
	gL = m.G1
	Fn296(m, gL+211340, 40, gL+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if mH == 0 {
		goto o
	}
	m.Env.Free(m, cM)
	a = m.M
	goto o
a5:
	gU = m.G1
	Fn217(m, gU+205496, 125, gU+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+556))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	a1 = m3
	cU = m2
	goto C
aZ:
	cS = g2
	goto a0
a1:
	cT = g1
	goto a2
a3:
	m1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cT
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = m1
	m.G0 = Q + 16
	goto cJ
h:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = by
	rk = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = base.I64_extend_i32_u(rk+156)<<32 | base.I64_extend_i32_u(b+616)
	rl = m.G1
	Fn214(m, b+576, rl+3399, b+416)
	a = m.M
	aD = m.Env.Malloc(m, int32(12))
	a = m.M
	if aD == 0 {
		goto cK
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = rm
	sF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(aD))) = sF
	rn = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if rn == 0 {
		goto cL
	}
	ro = *(*int32)(unsafe.Add(a, uint32(b)+620))
	m.Env.Free(m, ro)
	a = m.M
cL:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if rp == 0 {
		ar = aD
		ah = b
		goto b
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+556))
	m.Env.Free(m, rq)
	a = m.M
	ar = aD
	ah = b
	goto b
ac:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+552))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+556))
	j = i9 + 1
	bA = ri
	g = b
	i = rj
	goto j
aW:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	H = b + 584
	g8 = 1
	r = aM
cM:
	if g8&1 == 0 {
		goto cN
	}
	ng = *(*int32)(unsafe.Add(a, uint32(b)+560))
	a5 = ng
cO:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if nr != a5 {
		c9 = a5
		goto ad
	}
	a6 = b + 552
	a7 = 1
	ns = m.G0
	T = ns - 16
	m.G0 = T
	c6 = a7 + a5
	if uint32(a7) <= uint32(c6) {
		goto cP
	}
	he = 0
	Fn257(m, he, he)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ne = 93
	*(*uint8)(unsafe.Add(a, uint32(g7+c0))) = uint8(ne)
	i9 = c0
	goto ac
cQ:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+556))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+560))
	c0 = nd
	g7 = nc
	goto D
aX:
	g4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	g5 = 8
	g6 = g4 << 1
	if uint32(cX) < uint32(g6) {
		goto cR
	}
	cY = cX
cS:
	if uint32(cY) < uint32(g5) {
		goto cT
	}
	cZ = cY
cU:
	Fn259(m, R+4, g4, m7, cZ, cW, cW)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if m8 != 1 {
		goto cV
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	na = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, m9, na)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	cY = g6
	goto cS
cT:
	cZ = g5
	goto cU
cV:
	nb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = nb
	m.G0 = R + 16
	goto cQ
cW:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if q8 != eI {
		eM = eI
		goto ae
	}
	bv = b + 552
	bw = 1
	q9 = m.G0
	ag = q9 - 16
	m.G0 = ag
	eJ = bw + eI
	if uint32(bw) <= uint32(eJ) {
		goto cX
	}
	i5 = 0
	Fn257(m, i5, i5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+552))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if nh != c1 {
		c5 = c1
		goto af
	}
	a3 = b + 552
	a4 = 1
	ni = m.G0
	S = ni - 16
	m.G0 = S
	c2 = a4 + c1
	if uint32(a4) <= uint32(c2) {
		goto cY
	}
	g9 = 0
	Fn257(m, g9, g9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	np = *(*int32)(unsafe.Add(a, uint32(b)+556))
	nq = 44
	*(*uint8)(unsafe.Add(a, uint32(np+c5))) = uint8(nq)
	hd = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hd
	a5 = hd
	goto cO
cZ:
	no = *(*int32)(unsafe.Add(a, uint32(b)+560))
	c5 = no
	goto af
cY:
	ha = *(*int32)(unsafe.Add(a, uint32(a3)))
	nj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hb = 8
	hc = ha << 1
	if uint32(c2) < uint32(hc) {
		goto c0
	}
	c3 = c2
c1:
	if uint32(c3) < uint32(hb) {
		goto c2
	}
	c4 = c3
c3:
	Fn259(m, S+4, ha, nj, c4, a4, a4)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if nk != 1 {
		goto c4
	}
	nl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	nm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, nl, nm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	c3 = hc
	goto c1
c2:
	c4 = hb
	goto c3
c4:
	nn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c4
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = nn
	m.G0 = S + 16
	goto cZ
ad:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+556))
	nA = 123
	*(*uint8)(unsafe.Add(a, uint32(nz+c9))) = uint8(nA)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 552
	nB = *(*int32)(unsafe.Add(a, uint32(r)))
	if nB != -2147483588 {
		goto c5
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if aq != 0 {
		goto c6
	}
	hi = 1
	a8 = hi
	da = hi
	hj = 0
c7:
	db = b + 416
	a9 = b + 528
	nJ = m.G1
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if nK == 1 {
		goto c8
	}
	k = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if nL == 1 {
		goto c9
	}
	nM = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nM != dc {
		de = dc
		goto da
	}
	dd = 1
	Fn255(m, k, dc, dd, dd, dd)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	de = nN
da:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = de + 1
	nO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nP = 44
	*(*uint8)(unsafe.Add(a, uint32(nO+de))) = uint8(nP)
c9:
	nQ = 2
	*(*uint8)(unsafe.Add(a, uint32(a9)+1)) = uint8(nQ)
	Fn647(m, db, k, nJ+204889, 4)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(db)))
	if nR != -1 {
		goto db
	}
	nS = *(*int32)(unsafe.Add(a, uint32(k)))
	df = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nS != df {
		dh = df
		goto dc
	}
	dg = 1
	Fn255(m, k, df, dg, dg, dg)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dh = nT
dc:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dh + 1
	nU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nV = 58
	*(*uint8)(unsafe.Add(a, uint32(nU+dh))) = uint8(nV)
	Fn647(m, db, k, a8, hj)
	a = m.M
db:
	di = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if di == -1 {
		goto dd
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if da == 0 {
		hp = a8
		hq = hl
		hr = di
		hs = hm
		goto ag
	}
	bx = hl
	by = di
	bz = hm
	goto h
de:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+560))
	c9 = ny
	goto ad
cP:
	hf = *(*int32)(unsafe.Add(a, uint32(a6)))
	nt = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hg = 8
	hh = hf << 1
	if uint32(c6) < uint32(hh) {
		goto df
	}
	c7 = c6
dg:
	if uint32(c7) < uint32(hg) {
		goto dh
	}
	c8 = c7
di:
	Fn259(m, T+4, hf, nt, c8, a7, a7)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if nu != 1 {
		goto dj
	}
	nv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, nv, nw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	c7 = hh
	goto dg
dh:
	c8 = hg
	goto di
dj:
	nx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c8
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = nx
	m.G0 = T + 16
	goto de
p:
	i4 = r + 56
	if i4 != aM+ai*56 {
		g8 = 0
		r = i4
		goto cM
	}
	goto cW
q:
	if bu != -1 {
		bx = eG
		by = bu
		bz = eH
		goto h
	}
	goto p
e:
	if iL == 0 {
		eG = ad
		bu = ae
		eH = af
		goto q
	}
	m.Env.Free(m, ek)
	a = m.M
	eG = ad
	bu = ae
	eH = af
	goto q
ah:
	if aK&1 == 0 {
		goto r
	}
	Fn1033(m, b+576, r)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if qz != 1 {
		goto dk
	}
	sB = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sE
	Fn623(m, b+416, b+616)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	qB = *(*int32)(unsafe.Add(a, uint32(b)+420))
	qC = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ad = qA
	ae = qC
	af = qB
	goto e
dl:
	iS = m.G1
	Fn217(m, iS+211340, 81, iS+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	er = m.G1
	qx = m.G0
	A = qx - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(A))) = er + 461977
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = er + 495508
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 655
	iQ = m.G2
	jG = 32
	iR = 8
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = base.I64_extend_i32_u(iQ+28)<<(uint(jG)%64) | base.I64_extend_i32_u(A+iR)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(iQ+iR)<<(uint(jG)%64) | base.I64_extend_i32_u(A)
	qy = m.G1
	Fn217(m, qy+3518, A+16, er+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(b)+528)))
	if ob == 1 {
		goto dl
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+532))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+529)))
	if oc == 1 {
		goto aj
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if od != dq {
		du = dq
		goto ak
	}
	bb = 1
	oe = m.G0
	U = oe - 16
	m.G0 = U
	dr = bb + dq
	if uint32(bb) <= uint32(dr) {
		goto dn
	}
	hu = 0
	Fn257(m, hu, hu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.Env.Free(m, ht)
	a = m.M
	goto ai
dd:
	if da != 0 {
		goto ai
	}
	ht = a8
	goto al
ag:
	m.Env.Free(m, hp)
	a = m.M
	bx = hq
	by = hr
	bz = hs
	goto h
do:
	if aq == 0 {
		goto dp
	}
	base.MemoryCopy(m, ay, nC, aq)
dp:
	dj = b + 416
	ba = b + 528
	nW = m.G1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if nX == 1 {
		goto dq
	}
	l = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	if nY == 1 {
		goto dr
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l)))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if nZ != dk {
		dm = dk
		goto ds
	}
	dl = 1
	Fn255(m, l, dk, dl, dl, dl)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dm = n0
ds:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dm + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n2 = 44
	*(*uint8)(unsafe.Add(a, uint32(n1+dm))) = uint8(n2)
dr:
	n3 = 2
	*(*uint8)(unsafe.Add(a, uint32(ba)+1)) = uint8(n3)
	Fn647(m, dj, l, nW+204889, 4)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if n4 != -1 {
		goto dt
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l)))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n5 != dn {
		dp = dn
		goto du
	}
	do = 1
	Fn255(m, l, dn, do, do, do)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dp = n6
du:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dp + 1
	n7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n8 = 58
	*(*uint8)(unsafe.Add(a, uint32(n7+dp))) = uint8(n8)
	Fn647(m, dj, l, ay, aq)
	a = m.M
dt:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ho == -1 {
		ht = ay
		goto al
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hp = ay
	hq = n9
	hr = ho
	hs = oa
	goto ag
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 4294967296
	nD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = nD + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 616
	nE = *(*int32)(unsafe.Add(a, uint32(r)))
	nF = Fn1001(m, nE, b+576)
	a = m.M
	if nF != 0 {
		goto dm
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+624))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+620))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+616))
	a8 = nH
	da = base.B2i32(nI == 0)
	hj = nG
	goto c7
c6:
	nC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ay = m.Env.Malloc(m, aq)
	a = m.M
	if ay != 0 {
		goto do
	}
	Fn194(m, 1, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	hk = m.G1
	Fn296(m, hk+211340, 40, hk+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	hn = m.G1
	Fn296(m, hn+211340, 40, hn+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	on = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+529)) = uint8(on)
	oo = m.G1
	Fn647(m, b+616, c, oo+42325, 3)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if hy != -1 {
		iP = hy
		goto am
	}
	op = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if op != dv {
		az = dv
		goto an
	}
	bc = 1
	oq = m.G0
	V = oq - 16
	m.G0 = V
	dw = bc + dv
	if uint32(bc) <= uint32(dw) {
		goto dv
	}
	hz = 0
	Fn257(m, hz, hz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = du + 1
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	om = 44
	*(*uint8)(unsafe.Add(a, uint32(ol+du))) = uint8(om)
	goto aj
dw:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = ok
	goto ak
dn:
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	of = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = 8
	hx = hv << 1
	if uint32(dr) < uint32(hx) {
		goto dx
	}
	ds = dr
dy:
	if uint32(ds) < uint32(hw) {
		goto dz
	}
	dt = ds
dA:
	Fn259(m, U+4, hv, of, dt, bb, bb)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if og != 1 {
		goto dB
	}
	oh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn257(m, oh, oi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	ds = hx
	goto dy
dz:
	dt = hw
	goto dA
dB:
	oj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oj
	m.G0 = U + 16
	goto dw
am:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+624))
	qw = *(*int32)(unsafe.Add(a, uint32(b)+620))
	bx = qv
	by = iP
	bz = qw
	goto h
an:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	ox = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oy = 58
	*(*uint8)(unsafe.Add(a, uint32(ox+az))) = uint8(oy)
	oz = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if oz == -1 {
		goto dC
	}
	dz = *(*int32)(unsafe.Add(a, uint32(r)+52))
	oA = *(*int32)(unsafe.Add(a, uint32(c)))
	if oA != aA {
		bd = aA
		goto ao
	}
	dA = 1
	oB = m.G0
	W = oB - 16
	m.G0 = W
	dB = az + 2
	if uint32(dA) <= uint32(dB) {
		goto dD
	}
	hD = 0
	Fn257(m, hD, hD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = ow
	goto an
dv:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	or = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = 8
	hC = hA << 1
	if uint32(dw) < uint32(hC) {
		goto dF
	}
	dx = dw
dG:
	if uint32(dx) < uint32(hB) {
		goto dH
	}
	dy = dx
dI:
	Fn259(m, V+4, hA, or, dy, bc, bc)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if os != 1 {
		goto dJ
	}
	ot = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, ot, ou)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	dx = hC
	goto dG
dH:
	dy = hB
	goto dI
dJ:
	ov = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ov
	m.G0 = V + 16
	goto dE
ap:
	Fn1000(m, b+576, r, nf)
	a = m.M
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if p8 != 1 {
		goto dK
	}
	sx = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sA
	Fn623(m, b+416, b+616)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+420))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eG = p9
	bu = qb
	eH = qa
	goto q
aq:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = p7
	jF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jF
	iK = base.I32_wrap_i64(jF)
	if iK != -1 {
		iP = iK
		goto am
	}
	goto ap
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ei + 1
	goto ap
dL:
	hY = *(*int32)(unsafe.Add(a, uint32(r)+48))
	hZ = dz << 4
	bf = hY + hZ
	dV = bf + -8
	pb = *(*int32)(unsafe.Add(a, uint32(bf+-16)))
	switch pb {
	default:
	case 1:
		goto dM
	case 2:
		goto dN
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dV)))
	ps = *(*int32)(unsafe.Add(a, uint32(bf+-4)))
	Fn647(m, b+576, c, pr, ps)
	a = m.M
ar:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if pt != -1 {
		goto aq
	}
	if dz == 1 {
		goto as
	}
	d1 = hZ
dO:
	bk = hY + d1
	pu = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pu != d2 {
		d6 = d2
		goto at
	}
	bl = 1
	pv = m.G0
	aa = pv - 16
	m.G0 = aa
	d3 = bl + d2
	if uint32(bl) <= uint32(d3) {
		goto dP
	}
	ij = 0
	Fn257(m, ij, ij)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if hN != aA {
		dO = hN
		dP = aA
		goto au
	}
	dK = 1
	oT = m.G0
	Y = oT - 16
	m.G0 = Y
	dL = az + 2
	if uint32(dK) <= uint32(dL) {
		goto dQ
	}
	hO = 0
	Fn257(m, hO, hO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dE = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dE
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oI = 91
	*(*uint8)(unsafe.Add(a, uint32(hH+bd))) = uint8(oI)
	if dz != 0 {
		goto dL
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if oJ != dE {
		dJ = dE
		hM = hH
		goto av
	}
	dF = 1
	oK = m.G0
	X = oK - 16
	m.G0 = X
	dG = bd + 2
	if uint32(dF) <= uint32(dG) {
		goto dR
	}
	hI = 0
	Fn257(m, hI, hI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = oH
	goto ao
dD:
	hE = *(*int32)(unsafe.Add(a, uint32(c)))
	oC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = 8
	hG = hE << 1
	if uint32(dB) < uint32(hG) {
		goto dT
	}
	dC = dB
dU:
	if uint32(dC) < uint32(hF) {
		goto dV
	}
	dD = dC
dW:
	Fn259(m, W+4, hE, oC, dD, dA, dA)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if oD != 1 {
		goto dX
	}
	oE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, oE, oF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	dC = hG
	goto dU
dV:
	dD = hF
	goto dW
dX:
	oG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oG
	m.G0 = W + 16
	goto dS
av:
	oS = 93
	*(*uint8)(unsafe.Add(a, uint32(hM+dJ))) = uint8(oS)
	ei = dJ
	goto s
dY:
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = oR
	hM = oQ
	goto av
dR:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	oL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hK = 8
	hL = hJ << 1
	if uint32(dG) < uint32(hL) {
		goto dZ
	}
	dH = dG
d0:
	if uint32(dH) < uint32(hK) {
		goto d1
	}
	dI = dH
d2:
	Fn259(m, X+4, hJ, oL, dI, dF, dF)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if oM != 1 {
		goto d3
	}
	oN = *(*int32)(unsafe.Add(a, uint32(X)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn257(m, oN, oO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	dH = hL
	goto d0
d1:
	dI = hK
	goto d2
d3:
	oP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oP
	m.G0 = X + 16
	goto dY
au:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dQ
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o1 = 91
	*(*uint8)(unsafe.Add(a, uint32(hS+dP))) = uint8(o1)
	if dO != dQ {
		dU = dQ
		hX = hS
		goto aw
	}
	be = 1
	o2 = m.G0
	Z = o2 - 16
	m.G0 = Z
	dR = be + dO
	if uint32(be) <= uint32(dR) {
		goto d4
	}
	hT = 0
	Fn257(m, hT, hT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dO = oZ
	dP = o0
	goto au
dQ:
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	oU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = 8
	hR = hP << 1
	if uint32(dL) < uint32(hR) {
		goto d6
	}
	dM = dL
d7:
	if uint32(dM) < uint32(hQ) {
		goto d8
	}
	dN = dM
d9:
	Fn259(m, Y+4, hP, oU, dN, dK, dK)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if oV != 1 {
		goto ea
	}
	oW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, oW, oX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	dM = hR
	goto d7
d8:
	dN = hQ
	goto d9
ea:
	oY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oY
	m.G0 = Y + 16
	goto d5
aw:
	pa = 93
	*(*uint8)(unsafe.Add(a, uint32(hX+dU))) = uint8(pa)
	ei = dU
	goto s
eb:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dU = o9
	hX = o8
	goto aw
d4:
	hU = *(*int32)(unsafe.Add(a, uint32(c)))
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = 8
	hW = hU << 1
	if uint32(dR) < uint32(hW) {
		goto ec
	}
	dS = dR
ed:
	if uint32(dS) < uint32(hV) {
		goto ee
	}
	dT = dS
ef:
	Fn259(m, Z+4, hU, o3, dT, be, be)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if o4 != 1 {
		goto eg
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	o6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn257(m, o5, o6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	dS = hW
	goto ed
ee:
	dT = hV
	goto ef
eg:
	o7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o7
	m.G0 = Z + 16
	goto eb
dM:
	pp = *(*int32)(unsafe.Add(a, uint32(dV)))
	pq = *(*int32)(unsafe.Add(a, uint32(bf+-4)))
	Fn647(m, b+576, c, pp, pq)
	a = m.M
	goto ar
dN:
	e2 = *(*int64)(unsafe.Add(a, uint32(dV)))
	pc = m.G0
	I = pc - 48
	m.G0 = I
	jB = e2 >> 63
	e3 = e2 ^ jB - jB
	if uint64(e3) < 10000 {
		dX = 20
		bK = e3
		goto eh
	}
	dW = 20
	bJ = e3
ei:
	h0 = I + 8 + dW
	h1 = -4
	pd = m.G1
	h2 = pd + 489912
	jC = 10000
	e4 = base.I64_div_u_s(bJ, jC)
	h3 = base.I32_wrap_i64(bJ - e4*jC)
	h4 = 65535
	h5 = 100
	h6 = base.I32_div_u_s(h3&h4, h5)
	h7 = 1
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(h2+h6<<(uint(h7)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h0+h1))) = uint16(pe)
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(h2+(h3-h6*h5)&h4<<(uint(h7)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h0+-2))) = uint16(pf)
	h8 = dW + h1
	if 99999999 < uint64(bJ) {
		dW = h8
		bJ = e4
		goto ei
	}
	dX = h8
	bK = e4
eh:
	if 99 < uint64(bK) {
		goto ej
	}
	dY = dX
	bg = base.I32_wrap_i64(bK)
ek:
	if uint32(bg) < 10 {
		goto el
	}
	ie = dY + -2
	pi = m.G1
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(pi+489912+bg<<1))))
	*(*uint16)(unsafe.Add(a, uint32(I+8+ie))) = uint16(pj)
	dZ = ie
em:
	if -1 < e2 {
		bh = dZ
		goto en
	}
	ih = dZ + -1
	pl = 45
	*(*uint8)(unsafe.Add(a, uint32(I+8+ih))) = uint8(pl)
	bh = ih
en:
	aB = 20 - bh
	pm = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aB) <= uint32(pm-bi) {
		goto eo
	}
	ii = 1
	Fn255(m, c, bi, aB, ii, ii)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = pn
ep:
	if aB == 0 {
		d0 = bj
		goto ax
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, po+bj, I+8+bh, aB)
	d0 = bj
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0 + aB
	*(*int32)(unsafe.Add(a, uint32(b+576))) = -1
	m.G0 = I + 48
	goto ar
ej:
	h9 = dX + -2
	pg = m.G1
	ia = base.I32_wrap_i64(bK)
	ib = 65535
	ic = 100
	id = base.I32_div_u_s(ia&ib, ic)
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(pg+489912+(ia-id*ic)&ib<<1))))
	*(*uint16)(unsafe.Add(a, uint32(I+8+h9))) = uint16(ph)
	dY = h9
	bg = id
	goto ek
el:
	ig = dY + -1
	pk = bg | 48
	*(*uint8)(unsafe.Add(a, uint32(I+8+ig))) = uint8(pk)
	dZ = ig
	goto em
eo:
	if bh == 20 {
		d0 = bi
		goto ax
	}
	bj = bi
	goto ep
as:
	pX = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pX != ed {
		eh = ed
		goto ay
	}
	bq = 1
	pY = m.G0
	ab = pY - 16
	m.G0 = ab
	ee = bq + ed
	if uint32(bq) <= uint32(ee) {
		goto eq
	}
	iG = 0
	Fn257(m, iG, iG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d6 + 1
	pC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pD = 44
	*(*uint8)(unsafe.Add(a, uint32(pC+d6))) = uint8(pD)
	d7 = bk + -24
	pE = *(*int32)(unsafe.Add(a, uint32(bk+-32)))
	switch pE {
	default:
	case 1:
		goto es
	case 2:
		goto et
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d7)))
	pG = *(*int32)(unsafe.Add(a, uint32(bk+-20)))
	Fn647(m, b+576, c, pF, pG)
	a = m.M
az:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if pW != -1 {
		goto aq
	}
	iF = d1 + -16
	if iF != 16 {
		d1 = iF
		goto dO
	}
	goto er
eu:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d6 = pB
	goto at
dP:
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = 8
	im = ik << 1
	if uint32(d3) < uint32(im) {
		goto ev
	}
	d4 = d3
ew:
	if uint32(d4) < uint32(il) {
		goto ex
	}
	d5 = d4
ey:
	Fn259(m, aa+4, ik, pw, d5, bl, bl)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if px != 1 {
		goto ez
	}
	py = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn257(m, py, pz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	d4 = im
	goto ew
ex:
	d5 = il
	goto ey
ez:
	pA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pA
	m.G0 = aa + 16
	goto eu
et:
	e5 = *(*int64)(unsafe.Add(a, uint32(d7)))
	pJ = m.G0
	J = pJ - 48
	m.G0 = J
	jD = e5 >> 63
	e6 = e5 ^ jD - jD
	if uint64(e6) < 10000 {
		d9 = 20
		bM = e6
		goto eA
	}
	d8 = 20
	bL = e6
eB:
	in = J + 8 + d8
	io = -4
	pK = m.G1
	ip = pK + 489912
	jE = 10000
	e7 = base.I64_div_u_s(bL, jE)
	iq = base.I32_wrap_i64(bL - e7*jE)
	ir = 65535
	is = 100
	it = base.I32_div_u_s(iq&ir, is)
	iu = 1
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(ip+it<<(uint(iu)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(in+io))) = uint16(pL)
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(ip+(iq-it*is)&ir<<(uint(iu)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(in+-2))) = uint16(pM)
	iv = d8 + io
	if 99999999 < uint64(bL) {
		d8 = iv
		bL = e7
		goto eB
	}
	d9 = iv
	bM = e7
eA:
	if 99 < uint64(bM) {
		goto eC
	}
	ea = d9
	bm = base.I32_wrap_i64(bM)
eD:
	if uint32(bm) < 10 {
		goto eE
	}
	iB = ea + -2
	pP = m.G1
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(pP+489912+bm<<1))))
	*(*uint16)(unsafe.Add(a, uint32(J+8+iB))) = uint16(pQ)
	eb = iB
eF:
	if -1 < e5 {
		bn = eb
		goto eG
	}
	iD = eb + -1
	pS = 45
	*(*uint8)(unsafe.Add(a, uint32(J+8+iD))) = uint8(pS)
	bn = iD
eG:
	aC = 20 - bn
	pT = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aC) <= uint32(pT-bo) {
		goto eH
	}
	iE = 1
	Fn255(m, c, bo, aC, iE, iE)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = pU
eI:
	if aC == 0 {
		ec = bp
		goto aA
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, pV+bp, J+8+bn, aC)
	ec = bp
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ec + aC
	*(*int32)(unsafe.Add(a, uint32(b+576))) = -1
	m.G0 = J + 48
	goto az
es:
	pH = *(*int32)(unsafe.Add(a, uint32(d7)))
	pI = *(*int32)(unsafe.Add(a, uint32(bk+-20)))
	Fn647(m, b+576, c, pH, pI)
	a = m.M
	goto az
eC:
	iw = d9 + -2
	pN = m.G1
	ix = base.I32_wrap_i64(bM)
	iy = 65535
	iz = 100
	iA = base.I32_div_u_s(ix&iy, iz)
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(pN+489912+(ix-iA*iz)&iy<<1))))
	*(*uint16)(unsafe.Add(a, uint32(J+8+iw))) = uint16(pO)
	ea = iw
	bm = iA
	goto eD
eE:
	iC = ea + -1
	pR = bm | 48
	*(*uint8)(unsafe.Add(a, uint32(J+8+iC))) = uint8(pR)
	eb = iC
	goto eF
eH:
	if bn == 20 {
		ec = bo
		goto aA
	}
	bp = bo
	goto eI
ay:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p6 = 93
	*(*uint8)(unsafe.Add(a, uint32(p5+eh))) = uint8(p6)
	ei = eh
	goto s
eJ:
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = p4
	goto ay
eq:
	iH = *(*int32)(unsafe.Add(a, uint32(c)))
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = 8
	iJ = iH << 1
	if uint32(ee) < uint32(iJ) {
		goto eK
	}
	ef = ee
eL:
	if uint32(ef) < uint32(iI) {
		goto eM
	}
	eg = ef
eN:
	Fn259(m, ab+4, iH, pZ, eg, bq, bq)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if p0 != 1 {
		goto eO
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn257(m, p1, p2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	ef = iJ
	goto eL
eM:
	eg = iI
	goto eN
eO:
	p3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p3
	m.G0 = ab + 16
	goto eJ
dK:
	qc = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+580))
	ej = b + 576
	br = b + 528
	ek = *(*int32)(unsafe.Add(a, uint32(b)+584))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+588))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if qe == 1 {
		goto eP
	}
	n = *(*int32)(unsafe.Add(a, uint32(br)+4))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	if qf == 1 {
		goto eQ
	}
	qg = *(*int32)(unsafe.Add(a, uint32(n)))
	el = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if qg != el {
		en = el
		goto eR
	}
	em = 1
	Fn255(m, n, el, em, em, em)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	en = qh
eR:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = en + 1
	qi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qj = 44
	*(*uint8)(unsafe.Add(a, uint32(qi+en))) = uint8(qj)
eQ:
	qk = 2
	*(*uint8)(unsafe.Add(a, uint32(br)+1)) = uint8(qk)
	Fn647(m, ej, n, qc+42328, 3)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(ej)))
	if ql != -1 {
		goto eS
	}
	qm = *(*int32)(unsafe.Add(a, uint32(n)))
	eo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if qm != eo {
		eq = eo
		goto eT
	}
	ep = 1
	Fn255(m, n, eo, ep, ep, ep)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eq = qn
eT:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eq + 1
	qo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qp = 58
	*(*uint8)(unsafe.Add(a, uint32(qo+eq))) = uint8(qp)
	Fn647(m, ej, n, ek, qd)
	a = m.M
eS:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if iN == -1 {
		goto eU
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b)+584))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+580))
	ad = qq
	ae = iN
	af = qr
	goto e
eP:
	iM = m.G1
	Fn296(m, iM+211340, 40, iM+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	if as&1 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = r + 40
	qs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 192
	Fn1308(m, b+616, b+528, qs+42331, 5, b+576)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if iO == -1 {
		goto ah
	}
	qt = *(*int32)(unsafe.Add(a, uint32(b)+624))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+620))
	ad = qt
	ae = iO
	af = qu
	goto e
r:
	if at == 0 {
		goto t
	}
	Fn1002(m, b+576, r, at, fc)
	a = m.M
	es = b + 616
	bs = b + 528
	qI = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(b)+580))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+584))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if qK == 1 {
		goto eV
	}
	o = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	if qL == 1 {
		goto eW
	}
	qM = *(*int32)(unsafe.Add(a, uint32(o)))
	eu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if qM != eu {
		ew = eu
		goto eX
	}
	ev = 1
	Fn255(m, o, eu, ev, ev, ev)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ew = qN
eX:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ew + 1
	qO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qP = 44
	*(*uint8)(unsafe.Add(a, uint32(qO+ew))) = uint8(qP)
eW:
	qQ = 2
	*(*uint8)(unsafe.Add(a, uint32(bs)+1)) = uint8(qQ)
	Fn647(m, es, o, qI+42339, 3)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(es)))
	if qR != -1 {
		goto eY
	}
	qS = *(*int32)(unsafe.Add(a, uint32(o)))
	ex = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if qS != ex {
		ez = ex
		goto eZ
	}
	ey = 1
	Fn255(m, o, ex, ey, ey, ey)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ez = qT
eZ:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ez + 1
	qU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qV = 58
	*(*uint8)(unsafe.Add(a, uint32(qU+ez))) = uint8(qV)
	Fn647(m, es, o, et, qJ)
	a = m.M
eY:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if eA == -1 {
		goto e0
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+624))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+620))
	qW = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if qW == 0 {
		ad = iW
		ae = eA
		af = iX
		goto e
	}
	m.Env.Free(m, et)
	a = m.M
	ad = iW
	ae = eA
	af = iX
	goto e
dk:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if iT == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	qD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 416
	Fn1308(m, b+616, b+528, qD+42336, 3, b+576)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if iU != -1 {
		qE = *(*int32)(unsafe.Add(a, uint32(b)+624))
		qF = *(*int32)(unsafe.Add(a, uint32(b)+620))
		qG = *(*int32)(unsafe.Add(a, uint32(b)+416))
		Fn1305(m, qG)
		a = m.M
		ad = qE
		ae = iU
		af = qF
		goto e
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b)+416))
	Fn1305(m, qH)
	a = m.M
	goto r
t:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if iY&1 != 0 {
		goto e1
	}
	if iY&65280 == 0 {
		goto aB
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+532))
	qY = *(*int32)(unsafe.Add(a, uint32(B)))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if qY != eB {
		eF = eB
		goto aC
	}
	bt = 1
	qZ = m.G0
	ac = qZ - 16
	m.G0 = ac
	eC = bt + eB
	if uint32(bt) <= uint32(eC) {
		goto e2
	}
	iZ = 0
	Fn257(m, iZ, iZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	iV = m.G1
	Fn296(m, iV+211340, 40, iV+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if qX == 0 {
		goto t
	}
	m.Env.Free(m, et)
	a = m.M
	goto t
e1:
	i3 = m.G1
	Fn217(m, i3+211340, 81, i3+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if iL == 0 {
		goto p
	}
	m.Env.Free(m, ek)
	a = m.M
	goto p
aC:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eF + 1
	q6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q7 = 125
	*(*uint8)(unsafe.Add(a, uint32(q6+eF))) = uint8(q7)
	goto aB
e3:
	q5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eF = q5
	goto aC
e2:
	i0 = *(*int32)(unsafe.Add(a, uint32(B)))
	q0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i1 = 8
	i2 = i0 << 1
	if uint32(eC) < uint32(i2) {
		goto e4
	}
	eD = eC
e5:
	if uint32(eD) < uint32(i1) {
		goto e6
	}
	eE = eD
e7:
	Fn259(m, ac+4, i0, q0, eE, bt, bt)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if q1 != 1 {
		goto e8
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, q2, q3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	eD = i2
	goto e5
e6:
	eE = i1
	goto e7
e8:
	q4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q4
	m.G0 = ac + 16
	goto e3
ae:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+556))
	rh = 93
	*(*uint8)(unsafe.Add(a, uint32(rg+eM))) = uint8(rh)
	i9 = eM
	goto ac
e9:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+560))
	eM = rf
	goto ae
cX:
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	ra = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	i7 = 8
	i8 = i6 << 1
	if uint32(eJ) < uint32(i8) {
		goto fa
	}
	eK = eJ
fb:
	if uint32(eK) < uint32(i7) {
		goto fc
	}
	eL = eK
fd:
	Fn259(m, ag+4, i6, ra, eL, bw, bw)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if rb != 1 {
		goto fe
	}
	rc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn257(m, rc, rd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	eK = i8
	goto fb
fc:
	eL = i7
	goto fd
fe:
	re = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(bv))) = eL
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = re
	m.G0 = ag + 16
	goto e9
cK:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	eP = 0
	goto aN
f:
	if uint32(aG) < uint32(j) {
		p = aG
		goto aO
	}
	goto z
aQ:
	aG = p + 1
	goto f
aP:
	w = 1103806595072
	rv = m.G1
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv+76402+bB))))
	switch rw + -2 {
	case 0:
		goto ff
	case 1:
		goto fg
	case 2:
		goto fh
	default:
		f = w
	}
a:
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = f | base.I64_extend_i32_u(p)
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	goto aT
u:
	aG = eV + 1
	goto f
i:
	eU = p + 2
	if uint32(j) <= uint32(eU) {
		f = 0
		goto a
	}
	rA = int32(*(*int8)(unsafe.Add(a, uint32(i+eU))))
	if rA <= -65 {
		eV = eU
		goto u
	}
	f = 2203318222848
	goto a
fi:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(i+jg))))
	switch bB + -240 {
	case 0:
		goto fj
	default:
	case 4:
		goto fk
	}
	if 2 < uint32((bC+15)&255) {
		f = w
		goto a
	}
	if eS < -64 {
		goto v
	}
	f = w
	goto a
fl:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(i+jf))))
	switch bB + -224 {
	case 0:
		goto fm
	default:
	case 13:
		goto fn
	}
	if uint32((bC+31)&255) < 12 {
		goto fo
	}
	if bC&-2 != -18 {
		f = w
		goto a
	}
	if bE < -64 {
		goto i
	}
	f = w
	goto a
fp:
	rx = int32(*(*int8)(unsafe.Add(a, uint32(i+eR))))
	if -65 < rx {
		f = w
		goto a
	}
	eV = eR
	goto u
fh:
	jg = p + 1
	if uint32(jg) < uint32(j) {
		goto fi
	}
	f = 0
	goto a
fg:
	jf = p + 1
	if uint32(jf) < uint32(j) {
		goto fl
	}
	f = 0
	goto a
ff:
	eR = p + 1
	if uint32(eR) < uint32(j) {
		goto fp
	}
	f = 0
	goto a
fn:
	if -97 < bE {
		f = w
		goto a
	}
	goto i
fm:
	if bE&-32 == -96 {
		goto i
	}
	f = w
	goto a
fo:
	if bE < -64 {
		goto i
	}
	f = w
	goto a
v:
	jh = p + 2
	if uint32(jh) < uint32(j) {
		goto fq
	}
	f = 0
	goto a
fk:
	if -113 < eS {
		f = w
		goto a
	}
	goto v
fj:
	if uint32((eS+112)&255) < 48 {
		goto v
	}
	f = w
	goto a
fq:
	ry = int32(*(*int8)(unsafe.Add(a, uint32(i+jh))))
	if !(ry <= -65) {
		f = 2203318222848
		goto a
	}
	eT = p + 3
	if uint32(j) <= uint32(eT) {
		f = 0
		goto a
	}
	rz = int32(*(*int8)(unsafe.Add(a, uint32(i+eT))))
	if rz < -64 {
		eV = eT
		goto u
	}
	f = 3302829850624
	goto a
fr:
	rI = m.G1
	Fn167(m, rI+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	rG = *(*int32)(unsafe.Add(a, uint32(g)+620))
	rH = *(*int32)(unsafe.Add(a, uint32(g)+624))
	jj = m.Env.PyUnicode_FromStringAndSize(m, rG, rH)
	a = m.M
	if jj == 0 {
		goto fr
	}
	if bA == 0 {
		goto fs
	}
	m.Env.Free(m, i)
	a = m.M
fs:
	Fn322(m, g+192)
	a = m.M
	jn = jj
	jo = g
	goto x
aI:
	rS = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	rT = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	Fn190(m, eW, rS, rT)
	a = m.M
	goto aJ
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, gk, b, cY, gl, cZ, d, c0, gm, gn, gp, c1, gq, ac, gr, gs int32
	var gt, gu, gv, gw, bn, aw, c, bo, gx, q, c2, c3, ad, c4, gy, c5 int32
	var c6, r, ax, gz, gA, gB, gC, gD, ay, c7, gE, c8, f, gF, az, gG int32
	var c9, da, gH, T, U, s, V, bp, db, gI, e, aA, bq, br, dc, gJ int32
	var g, F, bs, bt, dd, o, de, bu, gK, bv, gL, t, df, dg, gM, gN int32
	var bw, dh, di, aB, bx, by, G, W, aC, H, bz, gO, bA, gP, u, dj int32
	var dk, gQ, gR, v, aD, dl, dm, gS, dn, do, bB, dp, gT, aE, dq, gU int32
	var gV, w, dr, ds, dt, ae, du, gW, gX, aF, gY, K, bC, dv, bD, dw int32
	var gZ, dx, bE, bF, g0, g1, g2, g3, g4, g5, bG, bH, dy, bI, bJ, dz int32
	var dA, dB, bK, g6, L, bL, dC, g7, dD, bM, g8, g9, ha, hb, hc, dE int32
	var aG, dF, aH, dG, dH, dI, aI, dJ, hd, he, hf, dK, dL, dM, dN, dO int32
	var dP, af, bN, ag, bO, hg, dQ, dR, dS, aJ, dT, dU, bP, aK, bQ, X int32
	var aL, bR, aM, aN, ah, x, aO, dV, bS, dW, dX, aP, bT, aQ, dY, dZ int32
	var bU, d0, hh, hi, hj, hk, d1, d2, d3, hl, hm, d4, hn, aR, d5, ho int32
	var hp, y, d6, d7, d8, d9, hq, ai, hr, aS, aT, hs, N, bV, ea, bW int32
	var eb, ht, ec, bX, bY, hu, hv, hw, hx, hy, hz, hA, ed, bZ, ee, b0 int32
	var b1, ef, eg, eh, b2, hB, O, b3, ei, hC, ej, b4, hD, hE, hF, hG int32
	var hH, ek, aU, el, aV, em, en, eo, ep, hI, hJ, hK, b5, b6, b7, b8 int32
	var eq, er, b9, es, et, eu, ev, ew, aj, ak, al, am, ex, hL, aW, ey int32
	var ez, ca, aX, cb, Y, aY, cc, aZ, a0, z, Z, a1, eA, aa, eB, hM int32
	var cd, eC, eD, a2, ce, a3, eE, eF, cf, eG, hN, hO, hP, hQ, eH, eI int32
	var eJ, hR, hS, eK, hT, a4, eL, hU, hV, A, eM, eN, eO, eP, hW, an int32
	var hX, a5, a6, hY, P, cg, eQ, ch, eR, hZ, eS, ci, cj, h0, h1, h2 int32
	var h3, h4, h5, h6, eT, ck, eU, cl, cm, eV, eW, eX, cn, h7, Q, co int32
	var eY, h8, eZ, cp, h9, ia, ib, ic, id, e0, a7, e1, a8, e2, e3, e4 int32
	var e5, ie, ig, ih, cq, cr, cs, ct, e6, e7, cu, e8, e9, fa, fb, fc int32
	var ao, ap, aq, ar, fd, a9, ii, ij, ik, il, im, ba, fe, in, ff, h int32
	var io, cv, cw, cx, fg, fh, cy, cz, cA, cB, fi, fj, ip, fk, bb, iq int32
	var ir, is, it, iu, bc, fl, iv, fm, i, iw, cC, ix, iy, bd, be, iz int32
	var iA, iB, iC, iD, p, fn, cD, iE, cE, iF, B, fo, fp, iG, iH, cF int32
	var fq, fr, bf, cG, cH, I, ab, bg, J, cI, iI, cJ, iJ, C, fs, ft int32
	var iK, iL, D, bh, fu, fv, iM, fw, fx, cK, fy, iN, bi, fz, iO, iP int32
	var E, fA, fB, fC, as, fD, iQ, iR, bj, iS, R, cL, fE, cM, fF, iT int32
	var fG, cN, cO, iU, iV, iW, iX, iY, iZ, cP, cQ, fH, cR, cS, fI, fJ int32
	var fK, cT, i0, S, cU, fL, i1, fM, cV, i2, i3, i4, i5, i6, fN, bk int32
	var fO, bl, fP, fQ, fR, bm, fS, i7, i8, i9, fT, fU, fV, fW, fX, fY int32
	var at, cW, au, cX, ja, fZ, f0, f1, k, l, j, n, jb, f2, f3, f4 int32
	var jc, jd, f5, f6 int32
	var je, f7, f8, f9, ga, gb, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int64
	var jp, jq, jr, js, jt, ju, gc, jv, jw, jx, jy, gd, ge, jz, jA, jB int64
	var jC, jD, jE, jF, gf, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, gg int64
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, gh, kn, ko, kp, kq, gi, gj, kr, ks, kt, ku, kv, kw int64
	av = 0
	gk = m.G0
	b = gk - 624
	m.G0 = b
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	cZ = 2
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = m.G22
	if c0 != gm {
		goto ah
	}
	bn = av
	aw = cZ
	c = l2
	bo = 2
p:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch gx {
	default:
	case 1:
		goto ai
	case 2:
		c6 = bo
		goto q
	}
r:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto aj
	}
	ax = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ax == 0 {
		goto ak
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[3])))
	if gB == 2 {
		goto al
	}
	Fn187(m, b+623)
	a = m.M
al:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[4])))
	if gA == gD {
		goto am
	}
	ay = b + 504
	c7 = 0
	gE = m.G0
	c8 = 48
	f = gE - c8
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(c7)
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(gF)
	Fn3039(m, f+36, f+47)
	a = m.M
	jf = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = ji
	m.G0 = f + c8
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = b + 504
	jj = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jq
	gG = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gG
	if uint32(aw) < 5 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	if da != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	m.G0 = b + 624
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto b
h:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
a:
	if j == -1 {
		goto ao
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
t:
	k = l3
	l = 0
	j = -1
	n = f1
	goto a
ap:
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn370(m, iD)
	a = m.M
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn297(m, b+424, p)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch iE {
	case 0:
		goto aq
	default:
	case 2:
		cF = fn
		goto u
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = km
	cE = m.G1
	iF = m.G0
	B = iF - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(B))) = cE + 206377
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE + 525636
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 352
	fo = m.G2
	gh = 32
	fp = 8
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = base.I64_extend_i32_u(fo+28)<<(uint(gh)%64) | base.I64_extend_i32_u(B+fp)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(fo+fp)<<(uint(gh)%64) | base.I64_extend_i32_u(B)
	iG = m.G1
	Fn217(m, iG+3518, B+16, cE+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn193(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2026(m, b+424, b+4, fk, l2, V, s, T, l3, U&1)
	a = m.M
	kg = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ki
	iz = *(*int32)(unsafe.Add(a, uint32(b)+436))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+428))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	k = iB
	l = iz
	j = iC
	n = iA
	goto a
e:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kf
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
at:
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	fk = m.Env.PyObject_GetIter(m, ip)
	a = m.M
	if fk != 0 {
		goto as
	}
	bb = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bb == 0 {
		goto au
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[3])))
	if is == 2 {
		goto av
	}
	Fn187(m, b+623)
	a = m.M
av:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[4])))
	if ir == iu {
		goto ar
	}
	bc = b + 544
	fl = 0
	iv = m.G0
	fm = 48
	i = iv - fm
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(fl)
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(iw)
	Fn3039(m, i+36, i+47)
	a = m.M
	j6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(bc))) = j9
	m.G0 = i + fm
aw:
	cC = b + 552
	ka = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(cC)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kc
	ix = *(*int32)(unsafe.Add(a, uint32(b)+548))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+544))
	bd = ix
	be = iy
	goto e
ax:
	fd = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if fd != 0 {
		goto ay
	}
	a9 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if a9 == 0 {
		goto az
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[3])))
	if ik == 2 {
		goto aA
	}
	Fn187(m, b+623)
	a = m.M
aA:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4])))
	if ij == im {
		goto aB
	}
	ba = b + 584
	fe = 0
	in = m.G0
	ff = 48
	h = in - ff
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(fe)
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(io)
	Fn3039(m, h+36, h+47)
	a = m.M
	jW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ba)+24)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ba))) = jZ
	m.G0 = h + ff
aC:
	cv = b + 592
	j0 = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(cv)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j2
	cw = *(*int32)(unsafe.Add(a, uint32(b)+588))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+584))
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		bd = cw
		be = cx
		goto e
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	if fh != 0 {
		bd = cw
		be = cx
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bd = cw
	be = cx
	goto e
i:
	Y = b + 128
	aY = b + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(bq)
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	aZ = b + 480
	a0 = ca
	z = aX
	Z = cc
	a1 = cb
v:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aA) < uint32(eA) {
		goto aD
	}
	aa = eA
aE:
	eB = base.B2i32(uint32(aa) <= uint32(z))
	if eB == 0 {
		goto aF
	}
	a2 = 2
	ce = z
	a3 = a1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	if a0 == 2 {
		goto aH
	}
	if uint32(aa) <= uint32(z) {
		goto aI
	}
	eE = 0
aJ:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(eE)
	eF = 1
	cf = Z + eF
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cf
	if a0&eF == 0 {
		goto aK
	}
	jM = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jP
	eG = b + 424
	Fn2024(m, eG|4, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	Fn2025(m, b+112, eG, d, Z)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cq = hP
	cr = hN
	cs = hQ
	ct = hO
w:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto x
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if uint32(aa) <= uint32(z) {
		goto aL
	}
	Fn440(m, b+152)
	a = m.M
aL:
	Fn1268(m, b+288)
	a = m.M
	ao = cq
	ap = cr
	aq = cs
	ar = ct
f:
	jT = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jV
	k = ao
	l = ap
	j = aq
	n = ar
	goto a
aM:
	ex = 0
	hL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(hL)))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ey {
		ca = ex
		aX = 1
		cb = aW
		goto i
	}
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ey + ez
	ca = ex
	aX = ez
	cb = aW
	goto i
j:
	X = b + 24
	aL = b + 56
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bs)
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	aM = b + 480
	aN = bP
	ah = bR
	x = aK
	aO = bQ
y:
	dV = base.B2i32(uint32(F) <= uint32(x))
	if dV == 0 {
		goto aN
	}
	aP = 2
	bT = x
	aQ = aO
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	if aN == 2 {
		goto aP
	}
	if uint32(F) <= uint32(x) {
		goto aQ
	}
	dY = 0
aR:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dY)
	dZ = 1
	bU = ah + dZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	if aN&dZ == 0 {
		goto aS
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jF
	d0 = b + 424
	Fn2024(m, d0|4, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	Fn2025(m, b+8, d0, d, ah)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b5 = hj
	b6 = hh
	b7 = hk
	b8 = hi
z:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eq {
		goto A
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if uint32(F) <= uint32(x) {
		goto aT
	}
	Fn440(m, b+48)
	a = m.M
aT:
	Fn1268(m, b+288)
	a = m.M
	aj = b5
	ak = b6
	al = b7
	am = b8
g:
	jJ = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jL
	k = aj
	l = ak
	j = al
	n = am
	goto a
aU:
	dS = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		bP = dS
		aK = 1
		bQ = aJ
		goto j
	}
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dT + dU
	bP = dS
	aK = dU
	bQ = aJ
	goto j
aV:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(c6)
	goto r
ai:
	c5 = 0
	if bn == c5 {
		goto r
	}
	c6 = c5
	goto q
B:
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto aV
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	c3 = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	je = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = je
	ad = m.G1
	f7 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f7
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = c3
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(c4)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(c4)
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
aX:
	Fn1261(m, b+424)
	a = m.M
	goto B
ah:
	gn = m.G22
	gp = m.Env.PyType_IsSubtype(m, c0, gn)
	a = m.M
	if gp != 0 {
		bn = av
		aw = cZ
		c = l2
		bo = 2
		goto p
	}
	if cY == 2 {
		goto aY
	}
	c1 = cY
aZ:
	gq = m.G22
	ac = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < ac {
		goto k
	}
	gr = m.G22
	*(*int32)(unsafe.Add(a, uint32(gr))) = ac + 1
	if ac == 1073741823 {
		goto k
	}
	gs = m.G22
	*(*int32)(unsafe.Add(a, uint32(gs))) = ac
	if ac != 0 {
		goto k
	}
	gt = m.G22
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
k:
	if c1&1 != 0 {
		goto B
	}
	Fn2020(m, b+424, l2)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if gu != -1 {
		goto aX
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+432))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bn = 1
	aw = gw
	c = gv
	bo = 0
	goto p
aY:
	c1 = gl
	goto aZ
am:
	Fn193(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = gH + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aw {
	default:
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto ap
	case 4:
		goto at
	case 5:
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= db {
		e = bp
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = db + 1
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	e = gI
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738368
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if aA != 0 {
		goto aM
	}
	ca = 2
	aX = 0
	cb = av
	goto i
ak:
	Fn189(m, b+504)
	a = m.M
	goto an
a1:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dd + 1
a3:
	o = Fn365(m, bt)
	a = m.M
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn297(m, b+424, o)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch gK {
	case 0:
		goto a4
	default:
	case 2:
		bw = de
		goto C
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ju
	bv = m.G1
	gL = m.G0
	t = gL - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(t))) = bv + 206343
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bv + 525636
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 352
	df = m.G2
	gc = 32
	dg = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(df+28)<<(uint(gc)%64) | base.I64_extend_i32_u(t+dg)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(df+dg)<<(uint(gc)%64) | base.I64_extend_i32_u(t)
	gM = m.G1
	Fn217(m, gM+3518, t+16, bv+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= dc {
		g = br
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dc + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	g = gJ
a5:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738368
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if F != 0 {
		goto aU
	}
	bP = 2
	aK = 0
	bQ = av
	goto j
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(bu)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	if bw != 0 {
		goto a6
	}
	di = 2
a7:
	aB = b + 480
	bx = 0
	by = bw
	G = bx
	W = bx
	aC = bx
	H = 8
	bz = di
D:
	Fn297(m, b+424, o)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch gO {
	case 0:
		goto a8
	default:
	case 2:
		v = 0
		goto E
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jy
	bA = m.G1
	gP = m.G0
	u = gP - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(u))) = bA + 206343
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bA + 525636
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 352
	dj = m.G2
	gd = 32
	dk = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(dj+28)<<(uint(gd)%64) | base.I64_extend_i32_u(u+dk)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(dj+dk)<<(uint(gd)%64) | base.I64_extend_i32_u(u)
	gQ = m.G1
	Fn217(m, gQ+3518, u+16, bA+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bw = gN
	goto C
a6:
	di = dh
	goto a7
a9:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto F
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if v == 0 {
		goto ba
	}
	Fn440(m, b+232)
	a = m.M
ba:
	k = hg
	l = af
	j = 0
	n = ag
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v
	if v != 0 {
		goto bb
	}
	aD = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aD
	if bz == 0 {
		goto bd
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if v == 0 {
		goto be
	}
	Fn440(m, b+232)
	a = m.M
be:
	if W == 0 {
		goto bf
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k = gS
	l = W
	j = 0
	n = H
	goto a
a8:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	v = gR
	goto E
bb:
	aD = 0
	goto bc
bd:
	if v != 0 {
		goto bg
	}
	dn = bu
bh:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dn)
	do = 1
	bB = aC + do
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bB
	Fn2023(m, b+288, b+4, by, l3, T)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch dp + do {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	case 3:
		goto bk
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jB
	hd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	he = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dK = hf
	dL = hd
	dM = dp
	dN = he
bl:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto H
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if v == 0 {
		goto bm
	}
	Fn440(m, b+232)
	a = m.M
bm:
	Fn1268(m, b+220)
	a = m.M
	k = dK
	l = dL
	j = dM
	n = dN
	goto a
bf:
	Fn1268(m, b+220)
	a = m.M
	f1 = H
	goto t
bg:
	dn = 0
	goto bh
l:
	if U&1 == 0 {
		by = v
		G = bN
		W = af
		aC = bB
		H = ag
		bz = aD
		goto D
	}
	bO = 0
	if af == bO {
		by = v
		G = bO
		W = bO
		aC = bB
		H = ag
		bz = aD
		goto D
	}
	goto a9
m:
	af = W
	bN = G
	ag = H
	goto l
bk:
	Fn1261(m, b+288)
	a = m.M
	goto m
bn:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+300))
	du = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if v != 0 {
		goto bq
	}
	if bu&255 != 0 {
		goto br
	}
bq:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(ae) <= uint32(gX-G) {
		goto bs
	}
	aF = b + 220
	gY = m.G0
	K = gY - 16
	m.G0 = K
	bC = ae + G
	if uint32(ae) <= uint32(bC) {
		goto bt
	}
	dv = 0
	Fn257(m, dv, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if V == 0 {
		goto m
	}
	gT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(gT) <= uint32(s) {
		af = W
		bN = G
		ag = H
		goto l
	}
	aE = m.Env.Malloc(m, int32(3))
	a = m.M
	if aE == 0 {
		goto bp
	}
	dq = m.G1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aE)+2)) = uint8(gU)
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(gV)
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dr + 1
bu:
	ds = -1
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = ds
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = ds
	dt = 1
	dK = dt
	dL = dt
	dM = 0
	dN = w
	goto bl
br:
	Fn1268(m, b+288|4)
	a = m.M
	goto m
I:
	if gW == 0 {
		goto bv
	}
	m.Env.Free(m, du)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aI
	af = aI
	bN = aI
	ag = dJ
	goto l
J:
	dy = 72
	ge = base.I64_extend_i32_u(aC)
	bI = du
	bJ = bH + bG*dy
	dz = bG
	dA = ae * dy
bw:
	base.MemoryCopy(m, b+424, bI, int32(72))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dB == -1 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bK != dB {
		goto K
	}
	g6 = m.G0
	L = g6 - 16
	m.G0 = L
	bL = 4
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dD = dC << 1
	if uint32(bL) < uint32(dD) {
		goto by
	}
	bM = bL
bz:
	Fn259(m, L+bL, dC, g7, bM, 8, 16)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if g8 != 1 {
		goto bA
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, g9, ha)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if ae == 0 {
		aI = G
		dJ = H
		goto I
	}
	bG = G
	bH = H
	goto J
bB:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bG = g5
	bH = g4
	goto J
bt:
	bD = 4
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dx = dw << 1
	if uint32(bC) < uint32(dx) {
		goto bC
	}
	bE = bC
bD:
	if uint32(bE) < uint32(bD) {
		goto bE
	}
	bF = bE
bF:
	Fn259(m, K+bD, dw, gZ, bF, 8, 72)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if g0 != 1 {
		goto bG
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, g1, g2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bE = dx
	goto bD
bE:
	bF = bD
	goto bF
bG:
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = g3
	m.G0 = K + 16
	goto bB
bH:
	aI = dH
	dJ = bH
	goto I
L:
	aH = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dF
	dG = b + 352
	base.MemoryCopy(m, dG, b+424, aH)
	base.MemoryCopy(m, bJ, dG, aH)
	dH = dz + 1
	dI = dA + -72
	if dI != 0 {
		bI = bI + aH
		bJ = bJ + aH
		dz = dH
		dA = dI
		goto bw
	}
	goto bH
bx:
	aG = m.Env.Malloc(m, int32(48))
	a = m.M
	if aG == 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	dF = 1
	goto L
K:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dE = hc + bK<<4
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(dE))) = 2
	dF = bK + 1
	goto L
by:
	bM = dD
	goto bz
bA:
	hb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bM
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = hb
	m.G0 = L + 16
	goto K
bI:
	es = *(*int32)(unsafe.Add(a, uint32(b)+292))
	et = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	ew = 0
	if uint32(F) <= uint32(x) {
		aj = et
		ak = b9
		al = ew
		am = es
		goto g
	}
	Fn440(m, b+48)
	a = m.M
	aj = et
	ak = b9
	al = ew
	am = es
	goto g
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(g+16+x<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dW + 1
bJ:
	dX = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dX
	aP = 0
	bT = dX
	aQ = bS
	goto aO
c:
	if U&1 == 0 {
		aN = aP
		ah = bU
		x = bT
		aO = aQ
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b9 == 0 {
		aN = aP
		ah = bU
		x = bT
		aO = aQ
		goto y
	}
	goto bI
bK:
	Fn1261(m, b+232)
	a = m.M
	goto c
bL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn2023(m, b+232, b+4, aO, l3, T)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch d4 + 1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	case 3:
		goto bK
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(X))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = jI
	hI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b5 = hK
	b6 = hI
	b7 = d4
	b8 = hJ
	goto z
aP:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto N
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if uint32(F) <= uint32(x) {
		goto bQ
	}
	Fn440(m, b+48)
	a = m.M
bQ:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d3 == 0 {
		goto bR
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aj = hm
	ak = d3
	al = 0
	am = hl
	goto g
aQ:
	dY = bs
	goto aR
bR:
	Fn1268(m, b+288)
	a = m.M
	aj = l3
	ak = 0
	al = -1
	am = F
	goto g
bP:
	if base.B2i32(bs&255 != bR)&dV != 0 {
		goto bS
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if uint32(ai) <= uint32(hr-aS) {
		goto bT
	}
	aT = b + 288
	hs = m.G0
	N = hs - 16
	m.G0 = N
	bV = ai + aS
	if uint32(ai) <= uint32(bV) {
		goto bU
	}
	ea = 0
	Fn257(m, ea, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if V == 0 {
		goto c
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(hn) <= uint32(s) {
		goto c
	}
	aR = m.Env.Malloc(m, int32(3))
	a = m.M
	if aR == 0 {
		goto bN
	}
	d5 = m.G1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(ho)
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(hp)
	y = m.Env.Malloc(m, int32(72))
	a = m.M
	if y == 0 {
		goto bM
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
bV:
	d7 = -1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = d7
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = d7
	d8 = 1
	b5 = d8
	b6 = d8
	b7 = 0
	b8 = y
	goto z
bS:
	Fn1268(m, b+232|4)
	a = m.M
	goto c
O:
	if hq == 0 {
		goto bW
	}
	m.Env.Free(m, d9)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ep
	goto c
P:
	ee = 72
	gf = base.I64_extend_i32_u(ah)
	b0 = d9
	b1 = ed + bZ*ee
	ef = bZ
	eg = ai * ee
bX:
	base.MemoryCopy(m, b+424, b0, int32(72))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eh == -1 {
		goto bY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if b2 != eh {
		goto Q
	}
	hB = m.G0
	O = hB - 16
	m.G0 = O
	b3 = 4
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	hC = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ej = ei << 1
	if uint32(b3) < uint32(ej) {
		goto bZ
	}
	b4 = b3
b0:
	Fn259(m, O+b3, ei, hC, b4, 8, 16)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if hD != 1 {
		goto b1
	}
	hE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, hE, hF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	if ai == 0 {
		ep = aS
		goto O
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ed = hA
	bZ = aS
	goto P
b2:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ed = hy
	bZ = hz
	goto P
bU:
	bW = 4
	eb = *(*int32)(unsafe.Add(a, uint32(aT)))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ec = eb << 1
	if uint32(bV) < uint32(ec) {
		goto b3
	}
	bX = bV
b4:
	if uint32(bX) < uint32(bW) {
		goto b5
	}
	bY = bX
b6:
	Fn259(m, N+bW, eb, ht, bY, 8, 72)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if hu != 1 {
		goto b7
	}
	hv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, hv, hw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	bX = ec
	goto b4
b5:
	bY = bW
	goto b6
b7:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bY
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = hx
	m.G0 = N + 16
	goto b2
b8:
	ep = en
	goto O
R:
	aV = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = el
	em = b + 352
	base.MemoryCopy(m, em, b+424, aV)
	base.MemoryCopy(m, b1, em, aV)
	en = ef + 1
	eo = eg + -72
	if eo != 0 {
		b0 = b0 + aV
		b1 = b1 + aV
		ef = en
		eg = eo
		goto bX
	}
	goto b8
bY:
	aU = m.Env.Malloc(m, int32(48))
	a = m.M
	if aU == 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(aU))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	el = 1
	goto R
Q:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+484))
	ek = hH + b2<<4
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(ek))) = 2
	el = b2 + 1
	goto R
bZ:
	b4 = ej
	goto b0
b1:
	hG = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b4
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = hG
	m.G0 = O + 16
	goto Q
b9:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto S
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	fc = 0
	if uint32(aa) <= uint32(z) {
		ao = e9
		ap = cu
		aq = fc
		ar = e8
		goto f
	}
	Fn440(m, b+152)
	a = m.M
	ao = e9
	ap = cu
	aq = fc
	ar = e8
	goto f
aF:
	hM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(hM+z<<2)))
	eC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eC + 1
ca:
	eD = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eD
	a2 = 0
	ce = eD
	a3 = cd
	goto aG
aD:
	aa = aA
	goto aE
d:
	if U&1 == 0 {
		a0 = a2
		z = ce
		Z = cf
		a1 = a3
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cu == 0 {
		a0 = a2
		z = ce
		Z = cf
		a1 = a3
		goto v
	}
	goto b9
cb:
	Fn1261(m, b+232)
	a = m.M
	goto d
cc:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2023(m, b+232, b+4, a1, l3, T)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch eK + 1 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	case 3:
		goto cb
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(Y))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = jS
	ie = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cq = ih
	cr = ie
	cs = eK
	ct = ig
	goto w
aH:
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto T
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if uint32(aa) <= uint32(z) {
		goto ch
	}
	Fn440(m, b+152)
	a = m.M
ch:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if eJ == 0 {
		goto ci
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ao = hS
	ap = eJ
	aq = 0
	ar = hR
	goto f
aI:
	eE = bq
	goto aJ
ci:
	Fn1268(m, b+288)
	a = m.M
	ao = l3
	ap = 0
	aq = -1
	ar = Z
	goto f
cg:
	if base.B2i32(bq&255 != cc)&eB != 0 {
		goto cj
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	an = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if uint32(an) <= uint32(hX-a5) {
		goto ck
	}
	a6 = b + 288
	hY = m.G0
	P = hY - 16
	m.G0 = P
	cg = an + a5
	if uint32(an) <= uint32(cg) {
		goto cl
	}
	eQ = 0
	Fn257(m, eQ, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if V == 0 {
		goto d
	}
	hT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(hT) <= uint32(s) {
		goto d
	}
	a4 = m.Env.Malloc(m, int32(3))
	a = m.M
	if a4 == 0 {
		goto ce
	}
	eL = m.G1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(a4)+2)) = uint8(hU)
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(eL)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(hV)
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto cd
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
cm:
	eN = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = eN
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(A)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	eO = 1
	cq = eO
	cr = eO
	cs = 0
	ct = A
	goto w
cj:
	Fn1268(m, b+232|4)
	a = m.M
	goto d
U:
	if hW == 0 {
		goto cn
	}
	m.Env.Free(m, eP)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e5
	goto d
V:
	eU = 72
	gg = base.I64_extend_i32_u(Z)
	cl = eP
	cm = eT + ck*eU
	eV = ck
	eW = an * eU
co:
	base.MemoryCopy(m, b+424, cl, int32(72))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eX == -1 {
		goto cp
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cn != eX {
		goto W
	}
	h7 = m.G0
	Q = h7 - 16
	m.G0 = Q
	co = 4
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eZ = eY << 1
	if uint32(co) < uint32(eZ) {
		goto cq
	}
	cp = co
cr:
	Fn259(m, Q+co, eY, h8, cp, 8, 16)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if h9 != 1 {
		goto cs
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, ia, ib)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	if an == 0 {
		e5 = a5
		goto U
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eT = h6
	ck = a5
	goto V
ct:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eT = h4
	ck = h5
	goto V
cl:
	ch = 4
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	hZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eS = eR << 1
	if uint32(cg) < uint32(eS) {
		goto cu
	}
	ci = cg
cv:
	if uint32(ci) < uint32(ch) {
		goto cw
	}
	cj = ci
cx:
	Fn259(m, P+ch, eR, hZ, cj, 8, 72)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if h0 != 1 {
		goto cy
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, h1, h2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	ci = eS
	goto cv
cw:
	cj = ch
	goto cx
cy:
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cj
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = h3
	m.G0 = P + 16
	goto ct
cz:
	e5 = e3
	goto U
X:
	a8 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e1
	e2 = b + 352
	base.MemoryCopy(m, e2, b+424, a8)
	base.MemoryCopy(m, cm, e2, a8)
	e3 = eV + 1
	e4 = eW + -72
	if e4 != 0 {
		cl = cl + a8
		cm = cm + a8
		eV = e3
		eW = e4
		goto co
	}
	goto cz
cp:
	a7 = m.Env.Malloc(m, int32(48))
	a = m.M
	if a7 == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	e1 = 1
	goto X
W:
	id = *(*int32)(unsafe.Add(a, uint32(b)+484))
	e0 = id + cn<<4
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(e0))) = 2
	e1 = cn + 1
	goto X
cq:
	cp = eZ
	goto cr
cs:
	ic = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ic
	m.G0 = Q + 16
	goto W
aB:
	Fn193(m, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2026(m, b+424, b+4, fd, l2, V, s, T, l3, U&1)
	a = m.M
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j5
	cy = *(*int32)(unsafe.Add(a, uint32(b)+436))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+424))
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		k = cA
		l = cy
		j = cB
		n = cz
		goto a
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		k = cA
		l = cy
		j = cB
		n = cz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = cA
	l = cy
	j = cB
	n = cz
	goto a
az:
	Fn189(m, b+584)
	a = m.M
	goto aC
au:
	Fn189(m, b+544)
	a = m.M
	goto aw
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(cD)
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	if cF != 0 {
		goto cA
	}
	fr = 2
cB:
	bf = b + 480
	cG = 0
	cH = cF
	I = cG
	ab = cG
	bg = cG
	J = 8
	cI = fr
Y:
	Fn297(m, b+424, p)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch iI {
	case 0:
		goto cC
	default:
	case 2:
		D = 0
		goto Z
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kq
	cJ = m.G1
	iJ = m.G0
	C = iJ - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ + 206377
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cJ + 525636
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 352
	fs = m.G2
	gi = 32
	ft = 8
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(fs+28)<<(uint(gi)%64) | base.I64_extend_i32_u(C+ft)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(fs+ft)<<(uint(gi)%64) | base.I64_extend_i32_u(C)
	iK = m.G1
	Fn217(m, iK+3518, C+16, cJ+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cF = iH
	goto u
cA:
	fr = fq
	goto cB
cD:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		goto aa
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	if D == 0 {
		goto cE
	}
	Fn440(m, b+232)
	a = m.M
cE:
	k = ja
	l = at
	j = 0
	n = au
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	if D != 0 {
		goto cF
	}
	bh = 2
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bh
	if cI == 0 {
		goto cH
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	if D == 0 {
		goto cI
	}
	Fn440(m, b+232)
	a = m.M
cI:
	if ab == 0 {
		goto cJ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k = iM
	l = ab
	j = 0
	n = J
	goto a
cC:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+428))
	D = iL
	goto Z
cF:
	bh = 0
	goto cG
cH:
	if D != 0 {
		goto cK
	}
	fw = cD
cL:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(fw)
	fx = 1
	cK = bg + fx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cK
	Fn2023(m, b+288, b+4, cH, l3, T)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch fy + fx {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
	case 3:
		goto cO
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kt
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fT = i9
	fU = i7
	fV = fy
	fW = i8
cP:
	fX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fX {
		goto ac
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fY
	if fY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	if D == 0 {
		goto cQ
	}
	Fn440(m, b+232)
	a = m.M
cQ:
	Fn1268(m, b+220)
	a = m.M
	k = fT
	l = fU
	j = fV
	n = fW
	goto a
cJ:
	Fn1268(m, b+220)
	a = m.M
	f1 = J
	goto t
cK:
	fw = 0
	goto cL
n:
	if U&1 == 0 {
		cH = D
		I = cW
		ab = at
		bg = cK
		J = au
		cI = bh
		goto Y
	}
	cX = 0
	if at == cX {
		cH = D
		I = cX
		ab = cX
		bg = cK
		J = au
		cI = bh
		goto Y
	}
	goto cD
o:
	at = ab
	cW = I
	au = J
	goto n
cO:
	Fn1261(m, b+288)
	a = m.M
	goto o
cR:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	as = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if D != 0 {
		goto cU
	}
	if cD&255 != 0 {
		goto cV
	}
cU:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(as) <= uint32(iR-I) {
		goto cW
	}
	bj = b + 220
	iS = m.G0
	R = iS - 16
	m.G0 = R
	cL = as + I
	if uint32(as) <= uint32(cL) {
		goto cX
	}
	fE = 0
	Fn257(m, fE, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	if V == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(iN) <= uint32(s) {
		at = ab
		cW = I
		au = J
		goto n
	}
	bi = m.Env.Malloc(m, int32(3))
	a = m.M
	if bi == 0 {
		goto cT
	}
	fz = m.G1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2)) = uint8(iO)
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(fz)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(iP)
	E = m.Env.Malloc(m, int32(72))
	a = m.M
	if E == 0 {
		goto cS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fA + 1
cY:
	fB = -1
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = fB
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = fB
	fC = 1
	fT = fC
	fU = fC
	fV = 0
	fW = E
	goto cP
cV:
	Fn1268(m, b+288|4)
	a = m.M
	goto o
ad:
	if iQ == 0 {
		goto cZ
	}
	m.Env.Free(m, fD)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	at = bm
	cW = bm
	au = fS
	goto n
ae:
	fH = 72
	gj = base.I64_extend_i32_u(bg)
	cR = fD
	cS = cQ + cP*fH
	fI = cP
	fJ = as * fH
c0:
	base.MemoryCopy(m, b+424, cR, int32(72))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if fK == -1 {
		goto c1
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cT != fK {
		goto af
	}
	i0 = m.G0
	S = i0 - 16
	m.G0 = S
	cU = 4
	fL = *(*int32)(unsafe.Add(a, uint32(bf)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fM = fL << 1
	if uint32(cU) < uint32(fM) {
		goto c2
	}
	cV = cU
c3:
	Fn259(m, S+cU, fL, i1, cV, 8, 16)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if i2 != 1 {
		goto c4
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, i3, i4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	if as == 0 {
		bm = I
		fS = J
		goto ad
	}
	cP = I
	cQ = J
	goto ae
c5:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cP = iZ
	cQ = iY
	goto ae
cX:
	cM = 4
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	iT = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fG = fF << 1
	if uint32(cL) < uint32(fG) {
		goto c6
	}
	cN = cL
c7:
	if uint32(cN) < uint32(cM) {
		goto c8
	}
	cO = cN
c9:
	Fn259(m, R+cM, fF, iT, cO, 8, 72)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if iU != 1 {
		goto da
	}
	iV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, iV, iW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	cN = fG
	goto c7
c8:
	cO = cM
	goto c9
da:
	iX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = iX
	m.G0 = R + 16
	goto c5
db:
	bm = fQ
	fS = cQ
	goto ad
ag:
	bl = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fO
	fP = b + 352
	base.MemoryCopy(m, fP, b+424, bl)
	base.MemoryCopy(m, cS, fP, bl)
	fQ = fI + 1
	fR = fJ + -72
	if fR != 0 {
		cR = cR + bl
		cS = cS + bl
		fI = fQ
		fJ = fR
		goto c0
	}
	goto db
c1:
	bk = m.Env.Malloc(m, int32(48))
	a = m.M
	if bk == 0 {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(bk))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	fO = 1
	goto ag
af:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	fN = i6 + cT<<4
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(fN))) = 2
	fO = cT + 1
	goto ag
c2:
	cV = fM
	goto c3
c4:
	i5 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cV
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = i5
	m.G0 = S + 16
	goto af
ao:
	jb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jb != 1 {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f3) <= uint32(f2) {
		goto s
	}
	f4 = b + 424
	jc = m.G1
	Fn655(m, f4|4, jc+42216, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -2147483623
	jd = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, f4, jd)
	a = m.M
	goto h
}
func Fn1936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, gl, b, cY, cZ, gm, c0, d, c1, gn, gp, gq, c2, gr, ac, gs int32
	var gt, gu, gv, gw, gx, c, bn, bo, aw, gy, q, c3, c4, ad, c5, gz int32
	var c6, c7, r, ax, gA, gB, gC, gD, gE, ay, c8, gF, c9, f, gG, az int32
	var gH, da, db, gI, T, U, s, V, bp, dc, gJ, e, aA, bq, br, dd int32
	var gK, g, F, bs, bt, de, o, df, bu, gL, bv, gM, t, dg, dh, gN int32
	var gO, bw, di, dj, aB, bx, G, W, by, aC, H, bz, gP, bA, gQ, u int32
	var dk, dl, gR, gS, v, aD, dm, dn, gT, do, dp, bB, dq, gU, aE, dr int32
	var gV, w, ds, dt, du, ae, dv, gW, gX, aF, gY, K, bC, dw, bD, dx int32
	var gZ, dy, bE, bF, g0, g1, g2, g3, g4, g5, bG, bH, dz, dA, dB, bI int32
	var bJ, dC, bK, g6, L, bL, dD, g7, dE, bM, g8, g9, ha, hb, hc, dF int32
	var aG, dG, aH, dH, dI, dJ, aI, dK, hd, he, hf, dL, dM, dN, dO, dP int32
	var dQ, bN, af, ag, bO, hg, dR, dS, dT, aJ, dU, dV, bP, aK, bQ, X int32
	var aL, bR, aM, ah, aN, x, aO, dW, bS, dX, dY, aP, bT, aQ, dZ, d0 int32
	var bU, d1, hh, hi, hj, hk, d2, d3, d4, hl, hm, d5, hn, aR, d6, ho int32
	var y, d7, d8, d9, ea, hp, ai, hq, aS, aT, hr, N, bV, eb, bW, ec int32
	var hs, ed, bX, bY, ht, hu, hv, hw, hx, hy, hz, bZ, ee, ef, eg, eh int32
	var b0, b1, ei, b2, hA, O, b3, ej, hB, ek, b4, hC, hD, hE, hF, hG int32
	var el, aU, em, aV, en, eo, ep, eq, hH, hI, hJ, b5, b6, b7, b8, er int32
	var es, b9, et, eu, ev, ew, ex, aj, ak, al, am, ey, hK, aW, ez, eA int32
	var ca, aX, cb, Y, aY, cc, aZ, a0, z, Z, a1, eB, aa, eC, hL, cd int32
	var eD, eE, a2, ce, a3, eF, eG, cf, eH, hM, hN, hO, hP, eI, eJ, eK int32
	var hQ, hR, eL, hS, a4, eM, hT, A, eN, eO, eP, eQ, hU, an, hV, a5 int32
	var a6, hW, P, cg, eR, ch, eS, hX, eT, ci, cj, hY, hZ, h0, h1, h2 int32
	var h3, h4, ck, eU, eV, eW, eX, cl, cm, eY, cn, h5, Q, co, eZ, h6 int32
	var e0, cp, h7, h8, h9, ia, ib, e1, a7, e2, a8, e3, e4, e5, e6, ic int32
	var id, ie, cq, cr, cs, ct, e7, e8, cu, e9, fa, fb, fc, fd, ao, ap int32
	var aq, ar, fe, a9, ig, ih, ii, ij, ik, ba, ff, il, fg, h, im, cv int32
	var cw, cx, fh, fi, cy, cz, cA, cB, fj, fk, in, fl, bb, io, ip, iq int32
	var ir, is, bc, fm, it, fn, i, iu, cC, iv, iw, bd, be, ix, iy, iz int32
	var iA, iB, p, fo, cD, iC, cE, iD, B, fp, fq, iE, iF, cF, fr, fs int32
	var bf, cG, I, ab, cH, bg, J, cI, iG, cJ, iH, C, ft, fu, iI, iJ int32
	var D, bh, fv, fw, iK, fx, fy, cK, fz, iL, bi, fA, iM, E, fB, fC int32
	var fD, as, fE, iN, iO, bj, iP, R, cL, fF, cM, fG, iQ, fH, cN, cO int32
	var iR, iS, iT, iU, iV, iW, cP, cQ, fI, fJ, fK, cR, cS, fL, cT, iX int32
	var S, cU, fM, iY, fN, cV, iZ, i0, i1, i2, i3, fO, bk, fP, bl, fQ int32
	var fR, fS, bm, fT, i4, i5, i6, fU, fV, fW, fX, fY, fZ, cW, at, au int32
	var cX, i7, f0, f1, f2, k, l, j, n, i8, f3, f4, f5, i9, ja, f6 int32
	var f7 int32
	var jb, f8, f9, ga, gb, gc, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, gd, js, jt, ju, jv, ge, jw, gf, jx, jy int64
	var jz, jA, jB, jC, jD, jE, gg, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, gh, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, gi, kn, ko, kp, kq, gj, kr, gk, ks, kt, ku, kv int64
	var kw, kx int64
	av = 0
	gl = m.G0
	b = gl - 624
	m.G0 = b
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	cZ = 2
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	c0 = 3
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G23
	if c1 != gn {
		goto ah
	}
	c = l2
	bn = cZ
	bo = av
	aw = c0
p:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch gy {
	default:
	case 1:
		goto ai
	case 2:
		c7 = bn
		goto q
	}
r:
	r = m.Env.PyFrozenSet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto aj
	}
	ax = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ax == 0 {
		goto ak
	}
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[3])))
	if gC == 2 {
		goto al
	}
	Fn187(m, b+623)
	a = m.M
al:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[4])))
	if gB == gE {
		goto am
	}
	ay = b + 504
	c8 = 0
	gF = m.G0
	c9 = 48
	f = gF - c9
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(c8)
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(gG)
	Fn3039(m, f+36, f+47)
	a = m.M
	jc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = jf
	m.G0 = f + c9
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = b + 504
	jg = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jn
	gH = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gH
	if uint32(aw) < 5 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto b
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	m.G0 = b + 624
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto b
h:
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		goto b
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
a:
	if j == -1 {
		goto ao
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
t:
	k = l3
	l = 0
	j = -1
	n = f2
	goto a
ap:
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn370(m, iB)
	a = m.M
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn297(m, b+424, p)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch iC {
	case 0:
		goto aq
	default:
	case 2:
		cF = fo
		goto u
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = km
	cE = m.G1
	iD = m.G0
	B = iD - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(B))) = cE + 206377
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE + 525636
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 352
	fp = m.G2
	gi = 32
	fq = 8
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = base.I64_extend_i32_u(fp+28)<<(uint(gi)%64) | base.I64_extend_i32_u(B+fq)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(fp+fq)<<(uint(gi)%64) | base.I64_extend_i32_u(B)
	iE = m.G1
	Fn217(m, iE+3518, B+16, cE+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn193(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2066(m, b+424, b+4, fl, l2, V, s, T, l3, U&1)
	a = m.M
	kg = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ki
	ix = *(*int32)(unsafe.Add(a, uint32(b)+436))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+432))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+428))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	k = iz
	l = ix
	j = iA
	n = iy
	goto a
e:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kf
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
at:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	fl = m.Env.PyObject_GetIter(m, in)
	a = m.M
	if fl != 0 {
		goto as
	}
	bb = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bb == 0 {
		goto au
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3])))
	if iq == 2 {
		goto av
	}
	Fn187(m, b+623)
	a = m.M
av:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[4])))
	if ip == is {
		goto ar
	}
	bc = b + 544
	fm = 0
	it = m.G0
	fn = 48
	i = it - fn
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(fm)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(fm)
	iu = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(iu)
	Fn3039(m, i+36, i+47)
	a = m.M
	j6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(bc))) = j9
	m.G0 = i + fn
aw:
	cC = b + 552
	ka = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(cC)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kc
	iv = *(*int32)(unsafe.Add(a, uint32(b)+548))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+544))
	bd = iv
	be = iw
	goto e
ax:
	fe = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if fe != 0 {
		goto ay
	}
	a9 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if a9 == 0 {
		goto az
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[3])))
	if ii == 2 {
		goto aA
	}
	Fn187(m, b+623)
	a = m.M
aA:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[4])))
	if ih == ik {
		goto aB
	}
	ba = b + 584
	ff = 0
	il = m.G0
	fg = 48
	h = il - fg
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ff)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ff)
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(im)
	Fn3039(m, h+36, h+47)
	a = m.M
	jW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ba)+24)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ba))) = jZ
	m.G0 = h + fg
aC:
	cv = b + 592
	j0 = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(cv)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j2
	cw = *(*int32)(unsafe.Add(a, uint32(b)+588))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+584))
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		bd = cw
		be = cx
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi != 0 {
		bd = cw
		be = cx
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bd = cw
	be = cx
	goto e
i:
	Y = b + 128
	aY = b + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(bq)
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	aZ = b + 480
	a0 = ca
	z = aX
	Z = cc
	a1 = cb
v:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aA) < uint32(eB) {
		goto aD
	}
	aa = eB
aE:
	eC = base.B2i32(uint32(aa) <= uint32(z))
	if eC == 0 {
		goto aF
	}
	a2 = 2
	ce = z
	a3 = a1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	if a0 == 2 {
		goto aH
	}
	if uint32(aa) <= uint32(z) {
		goto aI
	}
	eF = 0
aJ:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(eF)
	eG = 1
	cf = Z + eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cf
	if a0&eG == 0 {
		goto aK
	}
	jL = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jO
	eH = b + 424
	Fn2024(m, eH|4, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	Fn2025(m, b+112, eH, d, Z)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cq = hO
	cr = hM
	cs = hP
	ct = hN
w:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if uint32(aa) <= uint32(z) {
		goto aL
	}
	Fn440(m, b+152)
	a = m.M
aL:
	Fn1268(m, b+288)
	a = m.M
	ao = cq
	ap = cr
	aq = cs
	ar = ct
f:
	jT = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jV
	k = ao
	l = ap
	j = aq
	n = ar
	goto a
aM:
	ey = 0
	hK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(hK)))
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		ca = ey
		aX = 1
		cb = aW
		goto i
	}
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ez + eA
	ca = ey
	aX = eA
	cb = aW
	goto i
j:
	X = b + 24
	aL = b + 56
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bs)
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	aM = b + 480
	ah = bR
	aN = bP
	x = aK
	aO = bQ
y:
	dW = base.B2i32(uint32(F) <= uint32(x))
	if dW == 0 {
		goto aN
	}
	aP = 2
	bT = x
	aQ = aO
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	if aN == 2 {
		goto aP
	}
	if uint32(F) <= uint32(x) {
		goto aQ
	}
	dZ = 0
aR:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(dZ)
	d0 = 1
	bU = ah + d0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	if aN&d0 == 0 {
		goto aS
	}
	jA = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jD
	d1 = b + 424
	Fn2024(m, d1|4, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	Fn2025(m, b+8, d1, d, ah)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b5 = hj
	b6 = hh
	b7 = hk
	b8 = hi
z:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto A
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if uint32(F) <= uint32(x) {
		goto aT
	}
	Fn440(m, b+48)
	a = m.M
aT:
	Fn1268(m, b+288)
	a = m.M
	aj = b5
	ak = b6
	al = b7
	am = b8
g:
	jI = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jK
	k = aj
	l = ak
	j = al
	n = am
	goto a
aU:
	dT = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		bP = dT
		aK = 1
		bQ = aJ
		goto j
	}
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU + dV
	bP = dT
	aK = dV
	bQ = aJ
	goto j
aV:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(c7)
	goto r
ai:
	c6 = 0
	if bo == c6 {
		goto r
	}
	c7 = c6
	goto q
B:
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto aV
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c3 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	c4 = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	jb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = jb
	ad = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f8
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = c4
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(c5)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(c5)
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
aX:
	Fn1261(m, b+424)
	a = m.M
	goto B
ah:
	gp = m.G23
	gq = m.Env.PyType_IsSubtype(m, c1, gp)
	a = m.M
	if gq != 0 {
		c = l2
		bn = cZ
		bo = av
		aw = c0
		goto p
	}
	if cY == 2 {
		goto aY
	}
	c2 = cY
aZ:
	gr = m.G23
	ac = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ac {
		goto k
	}
	gs = m.G23
	*(*int32)(unsafe.Add(a, uint32(gs))) = ac + 1
	if ac == 1073741823 {
		goto k
	}
	gt = m.G23
	*(*int32)(unsafe.Add(a, uint32(gt))) = ac
	if ac != 0 {
		goto k
	}
	gu = m.G23
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
k:
	if c2&1 != 0 {
		goto B
	}
	Fn2020(m, b+424, l2)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if gv != -1 {
		goto aX
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+432))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+428))
	c = gw
	bn = 0
	bo = 1
	aw = gx
	goto p
aY:
	c2 = gm
	goto aZ
am:
	Fn193(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = gI + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aw {
	default:
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto ap
	case 4:
		goto at
	case 5:
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= dc {
		e = bp
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dc + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	e = gJ
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738368
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if aA != 0 {
		goto aM
	}
	ca = 2
	aX = 0
	cb = av
	goto i
ak:
	Fn189(m, b+504)
	a = m.M
	goto an
a1:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	de = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < de {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = de + 1
a3:
	o = Fn365(m, bt)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn297(m, b+424, o)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch gL {
	case 0:
		goto a4
	default:
	case 2:
		bw = df
		goto C
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jr
	bv = m.G1
	gM = m.G0
	t = gM - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(t))) = bv + 206343
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bv + 525636
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 352
	dg = m.G2
	gd = 32
	dh = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(dg+28)<<(uint(gd)%64) | base.I64_extend_i32_u(t+dh)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(dg+dh)<<(uint(gd)%64) | base.I64_extend_i32_u(t)
	gN = m.G1
	Fn217(m, gN+3518, t+16, bv+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= dd {
		g = br
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dd + 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	g = gK
a5:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738368
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if F != 0 {
		goto aU
	}
	bP = 2
	aK = 0
	bQ = av
	goto j
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(bu)
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	if bw != 0 {
		goto a6
	}
	dj = 2
a7:
	aB = b + 480
	bx = 0
	G = bx
	W = bx
	by = bw
	aC = bx
	H = 8
	bz = dj
D:
	Fn297(m, b+424, o)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch gP {
	case 0:
		goto a8
	default:
	case 2:
		v = 0
		goto E
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jv
	bA = m.G1
	gQ = m.G0
	u = gQ - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(u))) = bA + 206343
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bA + 525636
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 352
	dk = m.G2
	ge = 32
	dl = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(dk+28)<<(uint(ge)%64) | base.I64_extend_i32_u(u+dl)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(dk+dl)<<(uint(ge)%64) | base.I64_extend_i32_u(u)
	gR = m.G1
	Fn217(m, gR+3518, u+16, bA+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bw = gO
	goto C
a6:
	dj = di
	goto a7
a9:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto F
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if v == 0 {
		goto ba
	}
	Fn440(m, b+232)
	a = m.M
ba:
	k = hg
	l = af
	j = 0
	n = ag
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v
	if v != 0 {
		goto bb
	}
	aD = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aD
	if bz == 0 {
		goto bd
	}
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if v == 0 {
		goto be
	}
	Fn440(m, b+232)
	a = m.M
be:
	if W == 0 {
		goto bf
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k = gT
	l = W
	j = 0
	n = H
	goto a
a8:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+428))
	v = gS
	goto E
bb:
	aD = 0
	goto bc
bd:
	if v != 0 {
		goto bg
	}
	do = bu
bh:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(do)
	dp = 1
	bB = aC + dp
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bB
	Fn2065(m, b+288, b+4, by, l3, T)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch dq + dp {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	case 3:
		goto bk
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jz
	hd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	he = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dL = hf
	dM = hd
	dN = dq
	dO = he
bl:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if v == 0 {
		goto bm
	}
	Fn440(m, b+232)
	a = m.M
bm:
	Fn1268(m, b+220)
	a = m.M
	k = dL
	l = dM
	j = dN
	n = dO
	goto a
bf:
	Fn1268(m, b+220)
	a = m.M
	f2 = H
	goto t
bg:
	do = 0
	goto bh
l:
	if U&1 == 0 {
		G = bN
		W = af
		by = v
		aC = bB
		H = ag
		bz = aD
		goto D
	}
	bO = 0
	if af == bO {
		G = bO
		W = bO
		by = v
		aC = bB
		H = ag
		bz = aD
		goto D
	}
	goto a9
m:
	bN = G
	af = W
	ag = H
	goto l
bk:
	Fn1261(m, b+288)
	a = m.M
	goto m
bn:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if v != 0 {
		goto bq
	}
	if bu&255 != 0 {
		goto br
	}
bq:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(ae) <= uint32(gX-G) {
		goto bs
	}
	aF = b + 220
	gY = m.G0
	K = gY - 16
	m.G0 = K
	bC = ae + G
	if uint32(ae) <= uint32(bC) {
		goto bt
	}
	dw = 0
	Fn257(m, dw, dw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if V == 0 {
		goto m
	}
	gU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(gU) <= uint32(s) {
		bN = G
		af = W
		ag = H
		goto l
	}
	aE = m.Env.Malloc(m, int32(9))
	a = m.M
	if aE == 0 {
		goto bp
	}
	dr = m.G1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(aE)+8)) = uint8(gV)
	jw = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(aE))) = jw
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto bo
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
bu:
	dt = -1
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = dt
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	du = 1
	dL = du
	dM = du
	dN = 0
	dO = w
	goto bl
br:
	Fn1268(m, b+288|4)
	a = m.M
	goto m
I:
	if gW == 0 {
		goto bv
	}
	m.Env.Free(m, dv)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aI
	bN = aI
	af = aI
	ag = dK
	goto l
J:
	dz = 72
	gf = base.I64_extend_i32_u(aC)
	dA = bG
	dB = ae * dz
	bI = dv
	bJ = bH + bG*dz
bw:
	base.MemoryCopy(m, b+424, bI, int32(72))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dC == -1 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bK != dC {
		goto K
	}
	g6 = m.G0
	L = g6 - 16
	m.G0 = L
	bL = 4
	dD = *(*int32)(unsafe.Add(a, uint32(aB)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dE = dD << 1
	if uint32(bL) < uint32(dE) {
		goto by
	}
	bM = bL
bz:
	Fn259(m, L+bL, dD, g7, bM, 8, 16)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if g8 != 1 {
		goto bA
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, g9, ha)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if ae == 0 {
		aI = G
		dK = H
		goto I
	}
	bG = G
	bH = H
	goto J
bB:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bG = g5
	bH = g4
	goto J
bt:
	bD = 4
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dy = dx << 1
	if uint32(bC) < uint32(dy) {
		goto bC
	}
	bE = bC
bD:
	if uint32(bE) < uint32(bD) {
		goto bE
	}
	bF = bE
bF:
	Fn259(m, K+bD, dx, gZ, bF, 8, 72)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if g0 != 1 {
		goto bG
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, g1, g2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bE = dy
	goto bD
bE:
	bF = bD
	goto bF
bG:
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = g3
	m.G0 = K + 16
	goto bB
bH:
	aI = dI
	dK = bH
	goto I
L:
	aH = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dG
	dH = b + 352
	base.MemoryCopy(m, dH, b+424, aH)
	base.MemoryCopy(m, bJ, dH, aH)
	dI = dA + 1
	dJ = dB + -72
	if dJ != 0 {
		dA = dI
		dB = dJ
		bI = bI + aH
		bJ = bJ + aH
		goto bw
	}
	goto bH
bx:
	aG = m.Env.Malloc(m, int32(48))
	a = m.M
	if aG == 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	dG = 1
	goto L
K:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dF = hc + bK<<4
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(dF))) = 2
	dG = bK + 1
	goto L
by:
	bM = dE
	goto bz
bA:
	hb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bM
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = hb
	m.G0 = L + 16
	goto K
bI:
	et = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	ex = 0
	if uint32(F) <= uint32(x) {
		aj = eu
		ak = b9
		al = ex
		am = et
		goto g
	}
	Fn440(m, b+48)
	a = m.M
	aj = eu
	ak = b9
	al = ex
	am = et
	goto g
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(g+16+x<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dX {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dX + 1
bJ:
	dY = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dY
	aP = 0
	bT = dY
	aQ = bS
	goto aO
c:
	if U&1 == 0 {
		ah = bU
		aN = aP
		x = bT
		aO = aQ
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b9 == 0 {
		ah = bU
		aN = aP
		x = bT
		aO = aQ
		goto y
	}
	goto bI
bK:
	Fn1261(m, b+232)
	a = m.M
	goto c
bL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn2065(m, b+232, b+4, aO, l3, T)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch d5 + 1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	case 3:
		goto bK
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(X))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = jH
	hH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b5 = hJ
	b6 = hH
	b7 = d5
	b8 = hI
	goto z
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if uint32(F) <= uint32(x) {
		goto bQ
	}
	Fn440(m, b+48)
	a = m.M
bQ:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d4 == 0 {
		goto bR
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aj = hm
	ak = d4
	al = 0
	am = hl
	goto g
aQ:
	dZ = bs
	goto aR
bR:
	Fn1268(m, b+288)
	a = m.M
	aj = l3
	ak = 0
	al = -1
	am = F
	goto g
bP:
	if base.B2i32(bs&255 != bR)&dW != 0 {
		goto bS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if uint32(ai) <= uint32(hq-aS) {
		goto bT
	}
	aT = b + 288
	hr = m.G0
	N = hr - 16
	m.G0 = N
	bV = ai + aS
	if uint32(ai) <= uint32(bV) {
		goto bU
	}
	eb = 0
	Fn257(m, eb, eb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if V == 0 {
		goto c
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(hn) <= uint32(s) {
		goto c
	}
	aR = m.Env.Malloc(m, int32(9))
	a = m.M
	if aR == 0 {
		goto bN
	}
	d6 = m.G1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(aR)+8)) = uint8(ho)
	jE = *(*int64)(unsafe.Add(a, uint32(d6)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(aR))) = jE
	y = m.Env.Malloc(m, int32(72))
	a = m.M
	if y == 0 {
		goto bM
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d7 + 1
bV:
	d8 = -1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = d8
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = d8
	d9 = 1
	b5 = d9
	b6 = d9
	b7 = 0
	b8 = y
	goto z
bS:
	Fn1268(m, b+232|4)
	a = m.M
	goto c
O:
	if hp == 0 {
		goto bW
	}
	m.Env.Free(m, ea)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	goto c
P:
	ef = 72
	gg = base.I64_extend_i32_u(ah)
	eg = bZ
	eh = ai * ef
	b0 = ea
	b1 = ee + bZ*ef
bX:
	base.MemoryCopy(m, b+424, b0, int32(72))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if ei == -1 {
		goto bY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if b2 != ei {
		goto Q
	}
	hA = m.G0
	O = hA - 16
	m.G0 = O
	b3 = 4
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	hB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ek = ej << 1
	if uint32(b3) < uint32(ek) {
		goto bZ
	}
	b4 = b3
b0:
	Fn259(m, O+b3, ej, hB, b4, 8, 16)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if hC != 1 {
		goto b1
	}
	hD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, hD, hE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	if ai == 0 {
		eq = aS
		goto O
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bZ = aS
	ee = hz
	goto P
b2:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bZ = hy
	ee = hx
	goto P
bU:
	bW = 4
	ec = *(*int32)(unsafe.Add(a, uint32(aT)))
	hs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ed = ec << 1
	if uint32(bV) < uint32(ed) {
		goto b3
	}
	bX = bV
b4:
	if uint32(bX) < uint32(bW) {
		goto b5
	}
	bY = bX
b6:
	Fn259(m, N+bW, ec, hs, bY, 8, 72)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ht != 1 {
		goto b7
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, hu, hv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	bX = ed
	goto b4
b5:
	bY = bW
	goto b6
b7:
	hw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bY
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = hw
	m.G0 = N + 16
	goto b2
b8:
	eq = eo
	goto O
R:
	aV = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = em
	en = b + 352
	base.MemoryCopy(m, en, b+424, aV)
	base.MemoryCopy(m, b1, en, aV)
	eo = eg + 1
	ep = eh + -72
	if ep != 0 {
		eg = eo
		eh = ep
		b0 = b0 + aV
		b1 = b1 + aV
		goto bX
	}
	goto b8
bY:
	aU = m.Env.Malloc(m, int32(48))
	a = m.M
	if aU == 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(aU))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	em = 1
	goto R
Q:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+484))
	el = hG + b2<<4
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(el))) = 2
	em = b2 + 1
	goto R
bZ:
	b4 = ek
	goto b0
b1:
	hF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b4
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = hF
	m.G0 = O + 16
	goto Q
b9:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto S
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	fd = 0
	if uint32(aa) <= uint32(z) {
		ao = fa
		ap = cu
		aq = fd
		ar = e9
		goto f
	}
	Fn440(m, b+152)
	a = m.M
	ao = fa
	ap = cu
	aq = fd
	ar = e9
	goto f
aF:
	hL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(hL+z<<2)))
	eD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eD + 1
ca:
	eE = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eE
	a2 = 0
	ce = eE
	a3 = cd
	goto aG
aD:
	aa = aA
	goto aE
d:
	if U&1 == 0 {
		a0 = a2
		z = ce
		Z = cf
		a1 = a3
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cu == 0 {
		a0 = a2
		z = ce
		Z = cf
		a1 = a3
		goto v
	}
	goto b9
cb:
	Fn1261(m, b+232)
	a = m.M
	goto d
cc:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2065(m, b+232, b+4, a1, l3, T)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch eL + 1 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	case 3:
		goto cb
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(Y))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = jS
	ic = *(*int32)(unsafe.Add(a, uint32(b)+244))
	id = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cq = ie
	cr = ic
	cs = eL
	ct = id
	goto w
aH:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		goto T
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if uint32(aa) <= uint32(z) {
		goto ch
	}
	Fn440(m, b+152)
	a = m.M
ch:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if eK == 0 {
		goto ci
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ao = hR
	ap = eK
	aq = 0
	ar = hQ
	goto f
aI:
	eF = bq
	goto aJ
ci:
	Fn1268(m, b+288)
	a = m.M
	ao = l3
	ap = 0
	aq = -1
	ar = Z
	goto f
cg:
	if base.B2i32(bq&255 != cc)&eC != 0 {
		goto cj
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	an = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if uint32(an) <= uint32(hV-a5) {
		goto ck
	}
	a6 = b + 288
	hW = m.G0
	P = hW - 16
	m.G0 = P
	cg = an + a5
	if uint32(an) <= uint32(cg) {
		goto cl
	}
	eR = 0
	Fn257(m, eR, eR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if V == 0 {
		goto d
	}
	hS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(hS) <= uint32(s) {
		goto d
	}
	a4 = m.Env.Malloc(m, int32(9))
	a = m.M
	if a4 == 0 {
		goto ce
	}
	eM = m.G1
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(a4)+8)) = uint8(hT)
	jP = *(*int64)(unsafe.Add(a, uint32(eM)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(a4))) = jP
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto cd
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eN + 1
cm:
	eO = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = eO
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(A)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	eP = 1
	cq = eP
	cr = eP
	cs = 0
	ct = A
	goto w
cj:
	Fn1268(m, b+232|4)
	a = m.M
	goto d
U:
	if hU == 0 {
		goto cn
	}
	m.Env.Free(m, eQ)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e6
	goto d
V:
	eV = 72
	gh = base.I64_extend_i32_u(Z)
	eW = ck
	eX = an * eV
	cl = eQ
	cm = eU + ck*eV
co:
	base.MemoryCopy(m, b+424, cl, int32(72))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eY == -1 {
		goto cp
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cn != eY {
		goto W
	}
	h5 = m.G0
	Q = h5 - 16
	m.G0 = Q
	co = 4
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e0 = eZ << 1
	if uint32(co) < uint32(e0) {
		goto cq
	}
	cp = co
cr:
	Fn259(m, Q+co, eZ, h6, cp, 8, 16)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if h7 != 1 {
		goto cs
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, h8, h9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	if an == 0 {
		e6 = a5
		goto U
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ck = a5
	eU = h4
	goto V
ct:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ck = h3
	eU = h2
	goto V
cl:
	ch = 4
	eS = *(*int32)(unsafe.Add(a, uint32(a6)))
	hX = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eT = eS << 1
	if uint32(cg) < uint32(eT) {
		goto cu
	}
	ci = cg
cv:
	if uint32(ci) < uint32(ch) {
		goto cw
	}
	cj = ci
cx:
	Fn259(m, P+ch, eS, hX, cj, 8, 72)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hY != 1 {
		goto cy
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, hZ, h0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	ci = eT
	goto cv
cw:
	cj = ch
	goto cx
cy:
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cj
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = h1
	m.G0 = P + 16
	goto ct
cz:
	e6 = e4
	goto U
X:
	a8 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e2
	e3 = b + 352
	base.MemoryCopy(m, e3, b+424, a8)
	base.MemoryCopy(m, cm, e3, a8)
	e4 = eW + 1
	e5 = eX + -72
	if e5 != 0 {
		eW = e4
		eX = e5
		cl = cl + a8
		cm = cm + a8
		goto co
	}
	goto cz
cp:
	a7 = m.Env.Malloc(m, int32(48))
	a = m.M
	if a7 == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	e2 = 1
	goto X
W:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+484))
	e1 = ib + cn<<4
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(e1))) = 2
	e2 = cn + 1
	goto X
cq:
	cp = e0
	goto cr
cs:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ia
	m.G0 = Q + 16
	goto W
aB:
	Fn193(m, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2066(m, b+424, b+4, fe, l2, V, s, T, l3, U&1)
	a = m.M
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j5
	cy = *(*int32)(unsafe.Add(a, uint32(b)+436))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+424))
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		k = cA
		l = cy
		j = cB
		n = cz
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	if fk != 0 {
		k = cA
		l = cy
		j = cB
		n = cz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = cA
	l = cy
	j = cB
	n = cz
	goto a
az:
	Fn189(m, b+584)
	a = m.M
	goto aC
au:
	Fn189(m, b+544)
	a = m.M
	goto aw
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(cD)
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	if cF != 0 {
		goto cA
	}
	fs = 2
cB:
	bf = b + 480
	cG = 0
	I = cG
	ab = cG
	cH = cF
	bg = cG
	J = 8
	cI = fs
Y:
	Fn297(m, b+424, p)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch iG {
	case 0:
		goto cC
	default:
	case 2:
		D = 0
		goto Z
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kq
	cJ = m.G1
	iH = m.G0
	C = iH - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ + 206377
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cJ + 525636
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 352
	ft = m.G2
	gj = 32
	fu = 8
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(ft+28)<<(uint(gj)%64) | base.I64_extend_i32_u(C+fu)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(ft+fu)<<(uint(gj)%64) | base.I64_extend_i32_u(C)
	iI = m.G1
	Fn217(m, iI+3518, C+16, cJ+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cF = iF
	goto u
cA:
	fs = fr
	goto cB
cD:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f0 {
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f1
	if f1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	if D == 0 {
		goto cE
	}
	Fn440(m, b+232)
	a = m.M
cE:
	k = i7
	l = at
	j = 0
	n = au
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	if D != 0 {
		goto cF
	}
	bh = 2
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bh
	if cI == 0 {
		goto cH
	}
	fv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fv {
		goto ab
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fw
	if fw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	if D == 0 {
		goto cI
	}
	Fn440(m, b+232)
	a = m.M
cI:
	if ab == 0 {
		goto cJ
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k = iK
	l = ab
	j = 0
	n = J
	goto a
cC:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+428))
	D = iJ
	goto Z
cF:
	bh = 0
	goto cG
cH:
	if D != 0 {
		goto cK
	}
	fx = cD
cL:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(fx)
	fy = 1
	cK = bg + fy
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cK
	Fn2065(m, b+288, b+4, cH, l3, T)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch fz + fy {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
	case 3:
		goto cO
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ku
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fU = i6
	fV = i4
	fW = fz
	fX = i5
cP:
	fY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fY {
		goto ac
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fZ
	if fZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	if D == 0 {
		goto cQ
	}
	Fn440(m, b+232)
	a = m.M
cQ:
	Fn1268(m, b+220)
	a = m.M
	k = fU
	l = fV
	j = fW
	n = fX
	goto a
cJ:
	Fn1268(m, b+220)
	a = m.M
	f2 = J
	goto t
cK:
	fx = 0
	goto cL
n:
	if U&1 == 0 {
		I = cW
		ab = at
		cH = D
		bg = cK
		J = au
		cI = bh
		goto Y
	}
	cX = 0
	if at == cX {
		I = cX
		ab = cX
		cH = D
		bg = cK
		J = au
		cI = bh
		goto Y
	}
	goto cD
o:
	cW = I
	at = ab
	au = J
	goto n
cO:
	Fn1261(m, b+288)
	a = m.M
	goto o
cR:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	as = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if D != 0 {
		goto cU
	}
	if cD&255 != 0 {
		goto cV
	}
cU:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(as) <= uint32(iO-I) {
		goto cW
	}
	bj = b + 220
	iP = m.G0
	R = iP - 16
	m.G0 = R
	cL = as + I
	if uint32(as) <= uint32(cL) {
		goto cX
	}
	fF = 0
	Fn257(m, fF, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	if V == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(iL) <= uint32(s) {
		cW = I
		at = ab
		au = J
		goto n
	}
	bi = m.Env.Malloc(m, int32(9))
	a = m.M
	if bi == 0 {
		goto cT
	}
	fA = m.G1
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(bi)+8)) = uint8(iM)
	kr = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(bi))) = kr
	E = m.Env.Malloc(m, int32(72))
	a = m.M
	if E == 0 {
		goto cS
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + 1
cY:
	fC = -1
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = fC
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = fC
	fD = 1
	fU = fD
	fV = fD
	fW = 0
	fX = E
	goto cP
cV:
	Fn1268(m, b+288|4)
	a = m.M
	goto o
ad:
	if iN == 0 {
		goto cZ
	}
	m.Env.Free(m, fE)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	cW = bm
	at = bm
	au = fT
	goto n
ae:
	fI = 72
	gk = base.I64_extend_i32_u(bg)
	fJ = cP
	fK = as * fI
	cR = fE
	cS = cQ + cP*fI
c0:
	base.MemoryCopy(m, b+424, cR, int32(72))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if fL == -1 {
		goto c1
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cT != fL {
		goto af
	}
	iX = m.G0
	S = iX - 16
	m.G0 = S
	cU = 4
	fM = *(*int32)(unsafe.Add(a, uint32(bf)))
	iY = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fN = fM << 1
	if uint32(cU) < uint32(fN) {
		goto c2
	}
	cV = cU
c3:
	Fn259(m, S+cU, fM, iY, cV, 8, 16)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if iZ != 1 {
		goto c4
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, i0, i1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	if as == 0 {
		bm = I
		fT = J
		goto ad
	}
	cP = I
	cQ = J
	goto ae
c5:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+224))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cP = iW
	cQ = iV
	goto ae
cX:
	cM = 4
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fH = fG << 1
	if uint32(cL) < uint32(fH) {
		goto c6
	}
	cN = cL
c7:
	if uint32(cN) < uint32(cM) {
		goto c8
	}
	cO = cN
c9:
	Fn259(m, R+cM, fG, iQ, cO, 8, 72)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if iR != 1 {
		goto da
	}
	iS = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, iS, iT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	cN = fH
	goto c7
c8:
	cO = cM
	goto c9
da:
	iU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = iU
	m.G0 = R + 16
	goto c5
db:
	bm = fR
	fT = cQ
	goto ad
ag:
	bl = 72
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fP
	fQ = b + 352
	base.MemoryCopy(m, fQ, b+424, bl)
	base.MemoryCopy(m, cS, fQ, bl)
	fR = fJ + 1
	fS = fK + -72
	if fS != 0 {
		fJ = fR
		fK = fS
		cR = cR + bl
		cS = cS + bl
		goto c0
	}
	goto db
c1:
	bk = m.Env.Malloc(m, int32(48))
	a = m.M
	if bk == 0 {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bk))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	fP = 1
	goto ag
af:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	fO = i3 + cT<<4
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(fO))) = 2
	fP = cT + 1
	goto ag
c2:
	cV = fN
	goto c3
c4:
	i2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cV
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = i2
	m.G0 = S + 16
	goto af
ao:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i8 != 1 {
		goto s
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f4) <= uint32(f3) {
		goto s
	}
	f5 = b + 424
	i9 = m.G1
	Fn655(m, f5|4, i9+42236, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = -2147483623
	ja = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, f5, ja)
	a = m.M
	goto h
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, gJ, b, dC, dD, aM, a1, gK, dE, gL, dF, gM, gN, Y, dG, dH int32
	var dI, dJ, ci, bu, gO, cj, dK, K, bv, gP, ck, B, cl, gQ, dL, gR int32
	var gS, a2, cm, Z, gT, gU, dM, bw, bx, aN, aa, gV, gW, dN, dO, gX int32
	var gY, gZ, g0, g1, dP, g2, a3, g3, g4, g, ab, g5, by, cn, g6, bz int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, ac, dQ, dR int32
	var ad, hk, bA, bB, a4, bC, hl, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, C, hm, cJ, o int32
	var dS, dT, a5, hn, r, a6, dU, dV, dW, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, f, e, j, hx, a7, D, dX, dY, dZ, d0, a8, d1, ae, cK int32
	var a9, hy, d2, cL, hz, d3, hA, af, ag, E, F, cM, d4, d5, ba, hB int32
	var cN, aO, hC, bD, hD, ah, ai, bb, aP, cO, d6, aQ, k, aj, bE, d7 int32
	var cP, bF, G, d8, d9, bc, hE, ea, aR, eb, hF, ec, hG, bd, L, ed int32
	var N, aS, ak, al, bG, n, ee, am, ef, s, hH, hI, O, hJ, be, bH int32
	var cQ, cR, bI, eg, eh, ei, ej, hK, ek, el, em, hL, cS, cT, en, eo int32
	var ep, eq, hM, P, cU, h, an, bf, hN, er, cV, hO, es, hP, ao, aT int32
	var et, H, cW, bg, hQ, eu, cX, hR, ev, hS, ap, aU, ew, hT, ex, aV int32
	var t, d, hU, hV, bh, ey, ez, cY, cZ, bi, hW, hX, hY, hZ, h0, eA int32
	var h1, h2, h3, h4, eB, aW, u, h5, h6, eC, bj, bk, I, J, eD, bl int32
	var i, eE, bm, h7, eF, aX, eG, h8, eH, h9, bn, Q, eI, bo, bp, R int32
	var v, c0, ia, ib, ic, id, ie, eJ, ig, ih, ii, ij, eK, aY, w, ik int32
	var il, im, bJ, in, aq, c1, eL, io, eM, c2, ip, iq, ir, is, it, c3 int32
	var c4, eN, bq, bK, br, bL, S, x, l, y, iu, iv, eO, eP, eQ, eR int32
	var eS, iw, eT, T, eU, eV, ix, eW, eX, eY, iy, U, V, iz, iA, iB int32
	var eZ, bM, e0, c5, e1, iC, e2, iD, e3, e4, e5, iE, e6, W, e7, e8 int32
	var iF, e9, fa, fb, iG, p, ar, c6, iH, iI, iJ, iK, iL, iM, iN, fc int32
	var iO, iP, iQ, iR, fd, as, fe, iS, ff, fg, iT, fh, iU, fi, iV, bN int32
	var c7, fj, iW, fk, fl, fm, iX, fn, X, fo, fp, iY, fq, fr, fs, iZ int32
	var ft, i0, c8, i1, i2, c9, da, bO, bP, bQ, i3, i4, fu, fv, fw, db int32
	var dc, dd, fx, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, jB, jC, jD, jE, jF, at, au, av, aw, jG, jH, ax, de int32
	var jI, fy, fz, bR, fA, fB, fC, fD, fE, fF, df, bS, bT, dg, bU, bV int32
	var bW, dh, di, bX, dj, bY, bZ, b0, b1, b2, b3, dk, dl, dm, fG, fH int32
	var dn, jJ, z, fI, fJ, jK, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, fK, fL, bs, ay, fM, fN, fO, az, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, f4, do, f5, aZ, f6, dp, jZ, j0, j1, j2 int32
	var j3, f7, j4, j5, j6, f8, j7, j8, j9, ka, f9, kb, aA, kc, cf, dq int32
	var A, ga, kd, gb, gc, dr, gd, ge, q, gf, gg, ke, ds, gh, gi, kf int32
	var gj, a0, cg, kg, kh, ki, gk, kj, kk, kl, gl, km, kn, gm, ko, dt int32
	var du, dv, gn, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var gp, kp, kq, kr, ks, kt, ku, kv, kw, dw, kx, gq, gr, gs, gt, gu int64
	var ky, dx, kz, kA, kB, kC, dy, kD, kE, kF, kG, kH, bt, gv, gw, gx int64
	var gy, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, kY, dz, ch, gz, dA, kZ, k0, k1, k2, k3, dB, gA, gB, gC, gD int64
	var k4, k5, k6, k7, k8, k9, gE, gF, gG, gH, gI, la, lb, lc, ld, le int64
	var lf, lg, lh, li, lj, lk, ll int64
	_, _ = g2, jY
	c = 0
	gp = 0
	gJ = m.G0
	b = gJ - 624
	m.G0 = b
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	aM = Fn2086(m, l2)
	a = m.M
	if aM == c {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gK != 1 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn568(m, b+432, gL+8)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if gM < 1 {
		goto aj
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+436))
	m.Env.Free(m, gN)
	a = m.M
aj:
	if uint32(dF) <= uint32(dE) {
		goto C
	}
	Y = m.Env.Malloc(m, int32(72))
	a = m.M
	if Y == 0 {
		goto ak
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dG + 1
al:
	dH = -1
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = dH
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = dE
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH
	dt = dF
	du = Y
	dv = c
D:
	gn = 1
	aB = dt
	aC = du
	aD = gn
	aE = gn
	aF = 0
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = dv
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
a:
	m.G0 = b + 624
	return
E:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gD
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(jL)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(jM)
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+185)) = uint16(jN)
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+296)) = uint16(jO)
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+298)) = uint8(jP)
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+536)) = uint16(jQ)
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+538)) = uint8(jR)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fW
	*(*uint16)(unsafe.Add(a, uint32(b)+126)) = uint16(f0)
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(fV)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fU
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+448)))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(jS)
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = gC
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(fR)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f1
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(fS)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fO
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+298)))
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(jT)
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+296)))
	*(*uint16)(unsafe.Add(a, uint32(b)+165)) = uint16(jU)
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+536)))
	*(*uint16)(unsafe.Add(a, uint32(b)+181)) = uint16(jV)
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+538)))
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(jW)
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if jX == -1 {
		goto am
	}
	jY = base.B2i32(az == 2)
	if az == 2 {
		goto an
	}
	f4 = b + 116
ao:
	do = *(*int32)(unsafe.Add(a, uint32(f4)))
	if az == 2 {
		goto ap
	}
	f5 = b + 128
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if aZ == 0 {
		goto F
	}
	if az == 2 {
		goto ar
	}
	f6 = b + 120
as:
	dp = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uint32(aZ) < uint32(dp) {
		goto at
	}
	if aZ != dp {
		goto G
	}
F:
	j1 = Fn609(m, l1+8, do, aZ)
	a = m.M
	if j1 == 0 {
		goto au
	}
am:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if j3 == -1 {
		goto av
	}
	f7 = l1 + 84
aw:
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if j6 == -1 {
		goto ax
	}
	f8 = l1 + 96
ay:
	Fn2096(m, b+536, b+96, j2, f7, j4, j5, f8)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if j7 != -1 {
		goto az
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((j8+-1)&255) {
		goto aA
	}
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(j9)
aA:
	base.MemoryCopy(m, b+432, b+96, int32(104))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ka == 2 {
		goto aB
	}
	f9 = m.G1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[19]))))
	if kb != 3 {
		goto aC
	}
	gk = f9 + 513256
aD:
	kj = *(*int32)(unsafe.Add(a, uint32(gk)))
	kk = m.G8
	Fn222(m, b+296, kk, kj)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if kl != 0 {
		goto aE
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+300))
	base.MemoryCopy(m, gl+8, b+432, int32(104))
	gm = gl
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gm
	goto a
H:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != -2 {
		goto aG
	}
	Fn1265(m, b+432, r)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+440))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+436))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if dW == -1 {
		f = dU
		e = dV
		goto I
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+468))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+464))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+456))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+454)))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(b)+452)))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+444))
	b4 = hu
	b5 = dU
	b6 = dV
	b7 = hv
	b8 = dW
	b9 = ht
	ca = ho
	cb = hp
	cc = hq
	cd = hr
	ce = hs
aH:
	fK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fK {
		aB = b4
		aC = b5
		aD = b6
		aE = b7
		aF = b8
		aG = b9
		aH = ca
		aI = cb
		aJ = cc
		aK = cd
		aL = ce
		goto d
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fL
	if fL != 0 {
		aB = b4
		aC = b5
		aD = b6
		aE = b7
		aF = b8
		aG = b9
		aH = ca
		aI = cb
		aJ = cc
		aK = cd
		aL = ce
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aB = b4
	aC = b5
	aD = b6
	aE = b7
	aF = b8
	aG = b9
	aH = ca
	aI = cb
	aJ = cc
	aK = cd
	aL = ce
	goto d
aI:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn
	ky = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ky
	dx = gp
	goto H
aJ:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn194(m, 1, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn194(m, 1, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if dC == 2 {
		goto aO
	}
	C = dC
aP:
	Fn1967(m, b+432, l2, C&1, 0)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if hm == -1 {
		goto aI
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kw
	dw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if base.I32_wrap_i64(dw) == -1 {
		dx = dw
		goto H
	}
	Fn1261(m, b+56)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = m.Env.Malloc(m, int32(72))
	a = m.M
	if o == 0 {
		goto aJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cJ
	dT = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	kx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = kx
	a5 = m.G1
	gq = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gq
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = dT
	dt = dD
	du = o
	dv = C
	goto D
o:
	bs = co
	ay = cp
	fM = cq
	fN = cr
	fO = cs
	az = ct
	fP = cu
	fQ = cv
	fR = cw
	fS = cx
	fT = cy
	fU = cz
	fV = cA
	fW = cB
	fX = cC
	fY = cD
	fZ = cE
	f0 = cF
	f1 = cG
	f2 = cH
	f3 = cI
	gB = gp
	goto E
ai:
	cj = Fn2085(m, l2)
	a = m.M
	if cj == 0 {
		goto aN
	}
	dK = 1
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	gP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gP != dK {
		g = K
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = K + 8
	cl = 24
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+96)))
	if gQ != 1 {
		a3 = cl
		goto j
	}
	dL = b + 8
	gR = *(*int32)(unsafe.Add(a, uint32(B)))
	if gR != 1 {
		goto aS
	}
	dM = K + 12
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(B)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if uint32(aN) < uint32(aa) {
		goto k
	}
	if uint32(bw) < uint32(aN) {
		goto k
	}
	if aa == bw {
		goto J
	}
	if aa == 0 {
		goto aU
	}
	gV = int32(*(*int8)(unsafe.Add(a, uint32(bx+aa))))
	if gV <= -65 {
		goto k
	}
aU:
	if aN == bw {
		goto J
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(bx+aN))))
	if gW <= -65 {
		goto k
	}
J:
	dN = aN - aa
	dO = bx + aa
aV:
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(dL))) = dO
	gY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gY != 1 {
		a3 = cl
		goto j
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if g0 != 47 {
		a3 = cl
		goto j
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+92)))
	if g1 == 3 {
		a3 = 80
		goto j
	}
	dP = 80
	g2 = Fn570(m, K+dP, K+8)
	a = m.M
	a3 = dP
j:
	g3 = *(*int32)(unsafe.Add(a, uint32(B+a3)))
	if uint32(ck) < uint32(g3) {
		goto aW
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = g4
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if ab == 0 {
		cn = dK
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	by = m.Env.Malloc(m, ab)
	a = m.M
	if by == 0 {
		goto aL
	}
	if ab == 0 {
		cn = by
		goto K
	}
	base.MemoryCopy(m, by, g5, ab)
	cn = by
K:
	kp = *(*int64)(unsafe.Add(a, uint32(g)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(g)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kq
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(g6)
	bz = 3
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(g)+56))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+36)))
	hc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hd = *(*int32)(unsafe.Add(a, uint32(g)+48))
	he = *(*int32)(unsafe.Add(a, uint32(g)+44))
	hf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(g)+38)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if hj == bz {
		goto aX
	}
	bB = 0
	a4 = c
	bC = c
p:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+448)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(hl)
	kr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ks
	co = hg
	cp = bv
	cq = ab
	cr = ab
	cs = -1
	ct = g9
	cu = hh
	cv = cn
	cw = bB
	cx = g7
	cy = g8
	cz = ha
	cA = hb
	cB = hc
	cC = hd
	cD = he
	cE = hf
	cF = hi
	cG = a4
	cH = bC
	cI = a4
	goto o
C:
	dI = -1
	dJ = 2
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	bu = *(*int32)(unsafe.Add(a, uint32(ci)))
	if !(bu <= 1073741823) {
		co = ci
		cp = a1
		cq = bu
		cr = aM
		cs = dI
		ct = dJ
		cu = c
		cv = c
		cw = c
		cx = c
		cy = c
		cz = c
		cA = c
		cB = c
		cC = c
		cD = c
		cE = c
		cF = c
		cG = c
		cH = c
		cI = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = bu + 1
	gO = *(*int32)(unsafe.Add(a, uint32(aM)))
	co = gO
	cp = a1
	cq = bu
	cr = aM
	cs = dI
	ct = dJ
	cu = c
	cv = c
	cw = c
	cx = c
	cy = c
	cz = c
	cA = c
	cB = c
	cC = c
	cD = c
	cE = c
	cF = c
	cG = c
	cH = c
	cI = c
	goto o
aX:
	ad = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if ad != 0 {
		goto aY
	}
	bB = bz
	a4 = 0
	bC = 1
	goto p
aW:
	ac = m.Env.Malloc(m, int32(72))
	a = m.M
	if ac == 0 {
		goto aM
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dQ + 1
aZ:
	dR = -1
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = dR
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ac))) = dR
	dt = ck
	du = ac
	dv = c
	goto D
k:
	gX = m.G1
	Fn258(m, bx, bw, aa, aN, gX+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	gS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gS != 0 {
		dM = K + 20
		goto aT
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if Z == 0 {
		goto q
	}
	if uint32(Z) < uint32(a2) {
		goto a0
	}
	if a2 == Z {
		goto q
	}
a1:
	gU = m.G1
	Fn258(m, cm, a2, Z, a2, gU+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dN = a2 - Z
	dO = cm + Z
	goto aV
a0:
	gT = int32(*(*int8)(unsafe.Add(a, uint32(cm+Z))))
	if gT < -64 {
		goto a1
	}
	goto q
aY:
	hk = *(*int32)(unsafe.Add(a, uint32(g+84)))
	bA = m.Env.Malloc(m, ad)
	a = m.M
	if bA == 0 {
		goto aK
	}
	if ad == 0 {
		bB = bz
		a4 = ad
		bC = bA
		goto p
	}
	base.MemoryCopy(m, bA, hk, ad)
	bB = bz
	a4 = ad
	bC = bA
	goto p
aO:
	C = dD
	goto aP
I:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	hx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hx != 1 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(a7) {
		goto L
	}
	D = m.Env.Malloc(m, int32(72))
	a = m.M
	if D == 0 {
		goto a2
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dX {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dX + 1
a3:
	dY = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = dY
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if a6 != -2 {
		goto a4
	}
	dZ = 1
	b4 = a7
	b5 = D
	b6 = dZ
	b7 = dZ
	b8 = 0
	b9 = c
	ca = c
	cb = c
	cc = c
	cd = c
	ce = C
	goto aH
aG:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = hw
	e = r
	goto I
f:
	if bU != -1 {
		bs = df
		ay = j
		fM = bS
		fN = bT
		fO = dg
		az = bU
		fP = bV
		fQ = bW
		fR = dh
		fS = di
		fT = bX
		fU = dj
		fV = bY
		fW = bZ
		fX = b0
		fY = b1
		fZ = b2
		f0 = b3
		f1 = dk
		f2 = dl
		f3 = dm
		gB = dB
		goto E
	}
	aB = bS
	aC = bT
	aD = bV
	aE = bW
	aF = bX
	aG = bY
	aH = bZ
	aI = b0
	aJ = b1
	aK = b2
	aL = b3
	goto d
a5:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	dn = m.G1
	jJ = m.G0
	z = jJ - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(z))) = dn + 461977
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dn + 495508
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 623
	fI = m.G2
	gA = 32
	fJ = 8
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(fI+28)<<(uint(gA)%64) | base.I64_extend_i32_u(z+fJ)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(fI+fJ)<<(uint(gA)%64) | base.I64_extend_i32_u(z)
	jK = m.G1
	Fn217(m, jK+3518, z+16, dn+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if a6 == -2 {
		goto a7
	}
	if a6 < 1 {
		goto f
	}
	m.Env.Free(m, r)
	a = m.M
	goto f
M:
	fD = -1
	*(*int32)(unsafe.Add(a, uint32(bR)+56)) = fD
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+32)) = fE
	fF = 1
	df = fy
	bS = fz
	bT = bR
	dg = c
	bU = fD
	bV = fF
	bW = fF
	dh = c
	di = c
	bX = fE
	dj = c
	bY = fA
	bZ = c
	b0 = d0
	b1 = fB
	b2 = fC
	b3 = C
	dk = c
	dl = c
	dm = c
	dB = dx
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4294967296
	jG = Fn2095(m, 6, b+432)
	a = m.M
	if jG != 0 {
		goto a6
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = jH
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k2
	ax = m.Env.Malloc(m, int32(72))
	a = m.M
	if ax == 0 {
		goto a5
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = de + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ax))) = -1
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(ax)+20)) = k3
	jI = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = jI
	fy = de
	fz = at
	bR = ax
	fA = au
	fB = av
	fC = aw
	goto M
N:
	if 128 <= uint32(aj) {
		goto a9
	}
	cP = 1
O:
	bF = cP + k
	if uint32(aj&2097119+-65) < 26 {
		goto s
	}
	if uint32(aj+-48) < 10 {
		goto s
	}
	switch aj + -43 {
	case 0, 2, 3:
		goto s
	default:
		at = aQ
		au = c
		av = bF
		aw = bE
		goto c
	case 15:
		n = aQ
		ee = c
		am = bF
		ef = bE
		goto P
	}
ba:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cO = 1
	d6 = 0
	if cO <= a6 {
		goto bc
	}
	aB = a7
	aC = D
	aD = 1
	aE = cO
	aF = d6
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = C
	goto d
L:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(C)
	if f != 0 {
		goto bd
	}
	a8 = m.Env.Malloc(m, int32(14))
	a = m.M
	if a8 == 0 {
		goto bb
	}
	d1 = m.G1
	kz = *(*int64)(unsafe.Add(a, uint32(d1)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(a8)+6)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(d1)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(a8))) = kA
	ae = m.Env.Malloc(m, int32(72))
	a = m.M
	if ae == 0 {
		goto ba
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ae))) = -1
	fy = a8
	fz = cK
	bR = ae
	fA = c
	fB = c
	fC = c
	goto M
bd:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -1 < a9 {
		goto bf
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	d2 = hy & 63
	cL = a9 & 31
	if 4294967264 <= uint32(a9) {
		goto bg
	}
	af = e + 2
	ag = cL<<6 | d2
t:
	E = e + f
	if 13 < uint32(ag) {
		goto bh
	}
	if int32(1)<<(uint(ag)%32)&9728 != 0 {
		goto bi
	}
bh:
	if 32 < uint32(ag) {
		aQ = af
		k = 0
		aj = ag
		bE = c
		goto N
	}
bi:
	if af == E {
		at = af
		au = c
		av = c
		aw = c
		goto c
	}
	F = af
	cM = 1
	d4 = c
	d5 = c
bj:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if ba <= -1 {
		goto bk
	}
	ah = F + 1
	ai = ba & 255
	bb = d4
	aP = d5
u:
	if 13 < uint32(ai) {
		goto bl
	}
	if int32(1)<<(uint(ai)%32)&9728 != 0 {
		goto bm
	}
bl:
	if 32 < uint32(ai) {
		aQ = ah
		k = cM
		aj = ai
		bE = aP
		goto N
	}
bm:
	if ah != E {
		F = ah
		cM = cM + 1
		d4 = bb
		d5 = aP
		goto bj
	}
	at = ah
	au = c
	av = bb
	aw = aP
	goto c
bf:
	af = e + 1
	ag = a9 & 255
	goto t
bg:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	d3 = d2<<6 | hz&63
	if !(4294967280 <= uint32(a9)) {
		af = e + 3
		ag = d3 | cL<<12
		goto t
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	af = e + 4
	ag = d3<<6 | hA&63 | cL<<18&1835008
	goto t
bk:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cN = hB & 63
	aO = ba & 31
	if !(4294967263 < uint32(ba)) {
		ah = F + 2
		ai = aO<<6 | cN
		bb = cN
		aP = aO
		goto u
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	bD = cN<<6 | hC&63
	if !(4294967280 <= uint32(ba)) {
		ah = F + 3
		ai = bD | aO<<12
		bb = bD
		aP = aO
		goto u
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	ah = F + 4
	ai = bD<<6 | hD&63 | aO<<18&1835008
	bb = bD
	aP = aO
	goto u
bc:
	m.Env.Free(m, r)
	a = m.M
	aB = a7
	aC = D
	aD = 1
	aE = cO
	aF = d6
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = C
	goto d
a9:
	if !(2048 <= uint32(aj)) {
		cP = 2
		goto O
	}
	if uint32(aj) < 65536 {
		goto bn
	}
	d7 = 4
bo:
	cP = d7
	goto O
bn:
	d7 = 3
	goto bo
P:
	s = am + -1
	if uint32(s) <= uint32(k) {
		at = n
		au = ee
		av = am
		aw = ef
		goto c
	}
	if uint32(f) < uint32(s) {
		goto v
	}
	if k == f {
		goto Q
	}
	if k == 0 {
		goto bp
	}
	hH = int32(*(*int8)(unsafe.Add(a, uint32(e+k))))
	if hH <= -65 {
		goto v
	}
bp:
	if s == f {
		goto Q
	}
	hI = int32(*(*int8)(unsafe.Add(a, uint32(e+s))))
	if hI <= -65 {
		goto v
	}
Q:
	O = s - k
	if O <= -1 {
		goto bq
	}
	hJ = base.B2i32(s == k)
	if s == k {
		P = c
		cU = c
		h = 1
		an = c
		goto R
	}
	be = Fn252(m, O, 1)
	a = m.M
	if be == 0 {
		goto br
	}
	bH = e + k
	if am+-2 == k {
		cT = 0
		en = c
		eo = c
		goto bs
	}
	cQ = O & 1
	cR = O & 2147483646
	bI = 0
bt:
	eg = be + bI
	eh = bH + bI
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if uint32((ei+-65)&255) < 26 {
		goto bu
	}
	ej = 0
bv:
	hK = ej | ei
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(hK)
	ek = 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(eh+ek))))
	if uint32((el+-65)&255) < 26 {
		goto bw
	}
	em = 0
bx:
	hL = em | el
	*(*uint8)(unsafe.Add(a, uint32(eg+ek))) = uint8(hL)
	cS = bI + 2
	if cR != cS {
		bI = cS
		goto bt
	}
	if cQ == 0 {
		P = cR
		cU = cQ
		h = be
		an = bH
		goto R
	}
	cT = cS
	en = cR
	eo = cQ
bs:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bH+cT))))
	if uint32((ep+-65)&255) < 26 {
		goto by
	}
	eq = 0
bz:
	hM = eq | ep
	*(*uint8)(unsafe.Add(a, uint32(be+cT))) = uint8(hM)
	P = en
	cU = eo
	h = be
	an = bH
R:
	if n != E {
		goto bA
	}
	aV = n
	t = -1
	d = am
l:
	if d == 0 {
		goto S
	}
	if uint32(d) < uint32(f) {
		goto bB
	}
	if d != f {
		goto T
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	bh = m.Env.Malloc(m, int32(24))
	a = m.M
	if bh != 0 {
		goto bC
	}
	Fn194(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if aQ == E {
		at = aQ
		au = c
		av = bF
		aw = bE
		goto c
	}
	G = aQ
	d8 = c
	d9 = bF
bD:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if -1 < bc {
		goto bE
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	ea = hE & 63
	aR = bc & 31
	if 4294967263 < uint32(bc) {
		goto bF
	}
	bd = G + 2
	L = aR<<6 | ea
U:
	if 128 <= uint32(L) {
		goto bG
	}
	N = bd
	aS = L
	ak = aR
	al = 1
w:
	bG = al + d9
	if uint32(aS&2097119+-65) < 26 {
		goto x
	}
	if uint32(aS+-48) < 10 {
		goto x
	}
	switch aS + -43 {
	case 0, 2, 3:
		goto x
	default:
		at = N
		au = ak
		av = bG
		aw = al
		goto c
	case 15:
		n = N
		ee = ak
		am = bG
		ef = al
		goto P
	}
bF:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	ec = ea<<6 | hF&63
	if 4294967280 <= uint32(bc) {
		goto bH
	}
	bd = G + 3
	L = ec | aR<<12
	goto U
bE:
	eb = 1
	N = G + eb
	aS = bc & 255
	ak = d8
	al = eb
	goto w
bH:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	bd = G + 4
	L = ec<<6 | hG&63 | aR<<18&1835008
	goto U
bG:
	if !(2048 <= uint32(L)) {
		N = bd
		aS = L
		ak = aR
		al = 2
		goto w
	}
	if uint32(L) < 65536 {
		goto bI
	}
	ed = 4
bJ:
	N = bd
	aS = L
	ak = aR
	al = ed
	goto w
bI:
	ed = 3
	goto bJ
x:
	if N != E {
		G = N
		d8 = ak
		d9 = bG
		goto bD
	}
	at = N
	au = ak
	av = bG
	aw = al
	goto c
br:
	Fn194(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ex = m.G1
	Fn217(m, ex+202154, 35, ex+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hT = m.G1
	Fn2785(m, e, f, k, s, hT+493816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ej = 32
	goto bv
bw:
	em = 32
	goto bx
by:
	eq = 32
	goto bz
bA:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < bf {
		goto bK
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	er = hN & 63
	cV = bf & 31
	if 4294967264 <= uint32(bf) {
		goto bL
	}
	ao = n + 2
	aT = cV<<6 | er
y:
	if aT == 92 {
		goto bM
	}
	if aT != 47 {
		aV = ao
		t = aT
		d = am
		goto l
	}
bM:
	et = am + 1
	if ao != E {
		goto bN
	}
	aV = ao
	t = -1
	d = et
	goto l
bK:
	ao = n + 1
	aT = bf & 255
	goto y
bL:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	es = er<<6 | hO&63
	if !(4294967280 <= uint32(bf)) {
		ao = n + 3
		aT = es | cV<<12
		goto y
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	ao = n + 4
	aT = es<<6 | hP&63 | cV<<18&1835008
	goto y
bN:
	H = ao
	cW = et
bO:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if bg <= -1 {
		goto bP
	}
	ap = H + 1
	aU = bg & 255
z:
	if aU == 47 {
		goto bQ
	}
	if aU != 92 {
		aV = ap
		t = aU
		d = cW
		goto l
	}
bQ:
	ew = cW + 1
	if ap != E {
		H = ap
		cW = ew
		goto bO
	}
	aV = ap
	t = -1
	d = ew
	goto l
bP:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	eu = hQ & 63
	cX = bg & 31
	if !(4294967263 < uint32(bg)) {
		ap = H + 2
		aU = cX<<6 | eu
		goto z
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	ev = eu<<6 | hR&63
	if !(4294967280 <= uint32(bg)) {
		ap = H + 3
		aU = ev | cX<<12
		goto z
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	ap = H + 4
	aU = ev<<6 | hS&63 | cX<<18&1835008
	goto z
T:
	hV = m.G1
	Fn2785(m, e, f, 0, d, hV+493832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hU = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if -65 < hU {
		goto S
	}
	goto T
bC:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 3
	if t == -1 {
		S = ey
		x = P
		l = d
		y = an
		goto e
	}
	if 128 <= uint32(t) {
		goto bR
	}
	cY = 1
V:
	cZ = cY + d
	bi = 0
	switch t + -35 {
	case 0, 12, 28:
		S = bi
		x = P
		l = d
		y = an
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		bj = bi
		bk = d
		goto m
	case 9:
		goto bS
	default:
	}
	if t != 92 {
		bj = bi
		bk = d
		goto m
	}
	switch O + -2 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	case 3:
		goto bW
	default:
		eB = 0
	}
bX:
	aW = eB
g:
	if aW == 0 {
		bj = bi
		bk = d
		goto m
	}
	S = bi
	x = P
	l = d
	y = an
e:
	if l == 0 {
		goto W
	}
	if uint32(l) < uint32(f) {
		goto bY
	}
	if f != l {
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f - l
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e + l
	iA = m.G2
	dy = base.I64_extend_i32_u(iA+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dy | base.I64_extend_i32_u(b+296)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dy | base.I64_extend_i32_u(b+204)
	iB = m.G1
	Fn214(m, b+96, iB+300, b+432)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2087(m, b+536, bM, e0, j, C&1)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if c5 != 2 {
		goto bZ
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	da = l2
	dz = dy
b0:
	if eZ == 0 {
		bO = da
		bP = x
		bQ = y
		ch = dz
		goto Y
	}
	m.Env.Free(m, bM)
	a = m.M
	bO = da
	bP = x
	bQ = y
	ch = dz
Y:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if i3 == 0 {
		goto b1
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	m.Env.Free(m, i4)
	a = m.M
b1:
	if s == k {
		db = bO
		dc = bP
		dd = bQ
		dA = ch
		goto Z
	}
	fu = bO
	fv = bP
	fw = bQ
	gz = ch
b2:
	m.Env.Free(m, h)
	a = m.M
	db = fu
	dc = fv
	dd = fw
	dA = gz
Z:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fx != 2 {
		goto b3
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+126)))
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	je = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	df = db
	bS = jb
	bT = jd
	dg = c
	bU = -1
	bV = je
	bW = jc
	dh = dc
	di = cU
	bX = jf
	dj = hJ
	bY = ja
	bZ = i5
	b0 = i6
	b1 = i7
	b2 = i8
	b3 = i9
	dk = dd
	dl = O
	dm = c
	dB = dA
	goto r
b:
	iz = m.G1
	Fn2785(m, e, f, V, U, iz+493848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eQ = 4
	eR = b + 432 | eQ
	eS = 0
	iw = m.G0
	eT = 16
	T = iw - eT
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = eS
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 4294967296
	eU = 10
	eV = 1
	Fn255(m, T+eQ, eS, eU, eV, eV)
	a = m.M
	kB = *(*int64)(unsafe.Add(a, uint32(T)+4))
	*(*int64)(unsafe.Add(a, uint32(eR))) = kB
	ix = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eX = ix + eW
	eY = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(eX))) = kC
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+uint32(_consts[28]))))
	*(*uint16)(unsafe.Add(a, uint32(eX)+8)) = uint16(iy)
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = eW + eU
	m.G0 = T + eT
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	Fn1267(m, b+104, b+432, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	bO = l2
	bP = eO
	bQ = eP
	ch = dx
	goto Y
bR:
	if !(2048 <= uint32(t)) {
		cY = 2
		goto V
	}
	if uint32(t) < 65536 {
		goto b4
	}
	ez = 4
b5:
	cY = ez
	goto V
b4:
	ez = 3
	goto b5
m:
	if aV == E {
		S = bj
		x = P
		l = bk
		y = an
		goto e
	}
	I = aV
	J = bj
	eD = P
	bl = bh
	i = bk
	eE = cZ
b6:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if -1 < bm {
		goto b7
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	eF = h7 & 63
	aX = bm & 31
	if 4294967263 < uint32(bm) {
		goto b8
	}
	bn = I + 2
	Q = aX<<6 | eF
ab:
	if 128 <= uint32(Q) {
		goto b9
	}
	bo = bn
	bp = Q
	R = aX
	v = 1
A:
	c0 = v + eE
	switch bp + -35 {
	case 0, 12, 28:
		S = J
		x = R
		l = i
		y = v
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		bq = J
		bK = bl
		br = i
		bL = v
		goto n
	case 9:
		goto ca
	default:
	}
	if bp != 92 {
		bq = J
		bK = bl
		br = i
		bL = v
		goto n
	}
	switch O + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2:
		goto cd
	case 3:
		goto ce
	default:
		eK = 0
	}
cf:
	aY = eK
h:
	if aY == 0 {
		bq = J
		bK = bl
		br = i
		bL = v
		goto n
	}
	S = J
	x = R
	l = i
	y = v
	goto e
bS:
	u = cZ + -1
	if u == d {
		eO = P
		eP = an
		goto aa
	}
	if uint32(u) < uint32(d) {
		U = u
		V = d
		goto b
	}
	if uint32(f) < uint32(u) {
		U = u
		V = d
		goto b
	}
	if d == f {
		goto ac
	}
	if d == 0 {
		goto cg
	}
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if h5 < -64 {
		U = u
		V = d
		goto b
	}
cg:
	if u == f {
		goto ac
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(e+u))))
	if h6 < -64 {
		U = u
		V = d
		goto b
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = u - d
	*(*int32)(unsafe.Add(a, uint32(bh))) = e + d
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eC
	bj = eC
	bk = cZ
	goto m
ch:
	h4 = *(*int32)(unsafe.Add(a, uint32(h)))
	eB = base.B2i32(h4 == 1701603686)
	goto bX
bU:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	eA = h + 2
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if (h0^29559|(h1^115))&65535 != 0 {
		goto ci
	}
	aW = 1
	goto g
bT:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aW = base.B2i32(hZ == 29559)
	goto g
bW:
	hX = *(*int32)(unsafe.Add(a, uint32(h)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	aW = base.B2i32(hX^1886680168|(hY^115) == 0)
	goto g
bV:
	hW = *(*int32)(unsafe.Add(a, uint32(h)))
	if hW != 1886680168 {
		goto ch
	}
	aW = 1
	goto g
ci:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	aW = base.B2i32((h2^29798|(h3^112))&65535 == 0)
	goto g
cj:
	S = bq
	x = R
	l = br
	y = bL
	goto e
b8:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	eH = eF<<6 | h8&63
	if 4294967280 <= uint32(bm) {
		goto ck
	}
	bn = I + 3
	Q = eH | aX<<12
	goto ab
b7:
	eG = 1
	bo = I + eG
	bp = bm & 255
	R = eD
	v = eG
	goto A
ck:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	bn = I + 4
	Q = eH<<6 | h9&63 | aX<<18&1835008
	goto ab
b9:
	if !(2048 <= uint32(Q)) {
		bo = bn
		bp = Q
		R = aX
		v = 2
		goto A
	}
	if uint32(Q) < 65536 {
		goto cl
	}
	eI = 4
cm:
	bo = bn
	bp = Q
	R = aX
	v = eI
	goto A
cl:
	eI = 3
	goto cm
n:
	if bo != E {
		I = bo
		J = bq
		eD = R
		bl = bK
		i = br
		eE = c0
		goto b6
	}
	goto cj
ca:
	w = c0 + -1
	if w == i {
		eO = R
		eP = v
		goto aa
	}
	if uint32(w) < uint32(i) {
		U = w
		V = i
		goto b
	}
	if uint32(f) < uint32(w) {
		U = w
		V = i
		goto b
	}
	if i == f {
		goto ad
	}
	if i == 0 {
		goto cn
	}
	ik = int32(*(*int8)(unsafe.Add(a, uint32(e+i))))
	if ik <= -65 {
		U = w
		V = i
		goto b
	}
cn:
	if w == f {
		goto ad
	}
	il = int32(*(*int8)(unsafe.Add(a, uint32(e+w))))
	if il <= -65 {
		U = w
		V = i
		goto b
	}
ad:
	im = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if J != im {
		c3 = bl
		goto ae
	}
	bJ = b + 212
	in = m.G0
	aq = in - 16
	m.G0 = aq
	c1 = 4
	eL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	io = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	eM = eL << 1
	if uint32(c1) < uint32(eM) {
		goto co
	}
	c2 = c1
cp:
	Fn2967(m, aq+c1, eL, io, c2, 4, 8)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ip != 1 {
		goto cq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Fn257(m, iq, ir)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	ij = *(*int32)(unsafe.Add(a, uint32(h)))
	eK = base.B2i32(ij == 1701603686)
	goto cf
cc:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	eJ = h + 2
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if (ie^29559|(ig^115))&65535 != 0 {
		goto cs
	}
	aY = 1
	goto h
cb:
	id = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aY = base.B2i32(id == 29559)
	goto h
ce:
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	aY = base.B2i32(ib^1886680168|(ic^115) == 0)
	goto h
cd:
	ia = *(*int32)(unsafe.Add(a, uint32(h)))
	if ia != 1886680168 {
		goto cr
	}
	aY = 1
	goto h
cs:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	aY = base.B2i32((ih^29798|(ii^112))&65535 == 0)
	goto h
ae:
	c4 = c3 + J<<3
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = w - i
	*(*int32)(unsafe.Add(a, uint32(c4))) = e + i
	eN = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eN
	bq = eN
	bK = c3
	br = c0
	bL = c4
	goto n
ct:
	it = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c3 = it
	goto ae
co:
	c2 = eM
	goto cp
cq:
	is = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c2
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = is
	m.G0 = aq + 16
	goto ct
X:
	iv = m.G1
	Fn2785(m, e, f, l, f, iv+493864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(e+l))))
	if -65 < iu {
		goto W
	}
	goto X
bZ:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e1
	bt = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = bt
	gv = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e1
	kI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kK
	iC = Fn2088(m, b+224, bM, e0, d0&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c5
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(iC)
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(e2)
	kL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kN
	if S == e2 {
		goto cu
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+348)))
	if iD != 0 {
		goto cv
	}
	e3 = 4
	e4 = b + 432 | e3
	e5 = 0
	iE = m.G0
	e6 = 16
	W = iE - e6
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = e5
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 4294967296
	e7 = 10
	e8 = 1
	Fn255(m, W+e3, e5, e7, e8, e8)
	a = m.M
	kO = *(*int64)(unsafe.Add(a, uint32(W)+4))
	*(*int64)(unsafe.Add(a, uint32(e4))) = kO
	iF = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fa = iF + e9
	fb = m.G1
	kP = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(fa))) = kP
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(fb)+uint32(_consts[28]))))
	*(*uint16)(unsafe.Add(a, uint32(fa)+8)) = uint16(iG)
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = e9 + e7
	m.G0 = W + e6
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	Fn1267(m, b+104, b+432, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	c9 = l2
af:
	Fn2094(m, b+296)
	a = m.M
	da = c9
	dz = bt
	goto b0
ag:
	if eZ == 0 {
		goto cw
	}
	m.Env.Free(m, bM)
	a = m.M
cw:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if i1 == 0 {
		goto cx
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	m.Env.Free(m, i2)
	a = m.M
cx:
	if s == k {
		db = c8
		dc = x
		dd = y
		dA = bt
		goto Z
	}
	fu = c8
	fv = x
	fw = y
	gz = bt
	goto b2
B:
	switch ar + -2 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	case 3:
		goto cB
	default:
		fd = 0
	}
cC:
	as = fd
i:
	if as != 0 {
		goto cD
	}
	fe = 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fe
	iS = m.G1
	if as != 0 {
		goto cF
	}
	ff = iS + 40453
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	fg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fg + S<<3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 203
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 392
	Fn2092(m, b+432, b+96)
	a = m.M
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kQ
	iT = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iT
	fh = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if fh == -1 {
		goto cH
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = kU
	iU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	c9 = l2
	goto af
cu:
	base.MemoryCopy(m, b+96, b+296, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = -1
	c8 = l2
	goto ag
cv:
	p = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ar == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if uint32(ar) < uint32(c6) {
		goto cI
	}
	if ar == c6 {
		goto B
	}
cJ:
	iI = m.G1
	Fn2785(m, p, c6, 0, ar, iI+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	iH = int32(*(*int8)(unsafe.Add(a, uint32(p+ar))))
	if -65 < iH {
		goto B
	}
	goto cJ
cK:
	iR = *(*int32)(unsafe.Add(a, uint32(p)))
	fd = base.B2i32(iR == 1701603686)
	goto cC
cz:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	fc = p + 2
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if (iN^29559|(iO^115))&65535 != 0 {
		goto cL
	}
	as = 1
	goto i
cy:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	as = base.B2i32(iM == 29559)
	goto i
cB:
	iK = *(*int32)(unsafe.Add(a, uint32(p)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	as = base.B2i32(iK^1886680168|(iL^115) == 0)
	goto i
cA:
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ != 1886680168 {
		goto cK
	}
	as = 1
	goto i
cL:
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	as = base.B2i32((iP^29798|(iQ^112))&65535 == 0)
	goto i
cD:
	fe = ar
	goto cE
cF:
	ff = p
	goto cG
cH:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kV
	fi = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fi
	iV = *(*int32)(unsafe.Add(a, uint32(b)+404))
	bN = iV
	c7 = fi * 72
cM:
	if c7 == 0 {
		goto cN
	}
	fj = bN + 72
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bN+52))))
	if iW != 0 {
		bN = fj
		c7 = c7 + -72
		goto cM
	}
	fk = 4
	fl = b + 432 | fk
	fm = 0
	iX = m.G0
	fn = 16
	X = iX - fn
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fm
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 4294967296
	fo = 10
	fp = 1
	Fn255(m, X+fk, fm, fo, fp, fp)
	a = m.M
	kW = *(*int64)(unsafe.Add(a, uint32(X)+4))
	*(*int64)(unsafe.Add(a, uint32(fl))) = kW
	iY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fr = iY + fq
	fs = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(fr))) = kX
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(fs)+uint32(_consts[28]))))
	*(*uint16)(unsafe.Add(a, uint32(fr)+8)) = uint16(iZ)
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = fq + fo
	m.G0 = X + fn
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	Fn1267(m, b+104, b+432, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	Fn2093(m, b+400)
	a = m.M
	c9 = fj
	goto af
cN:
	ft = b + 432
	base.MemoryCopy(m, ft, b+296, int32(92))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i0
	kY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = kY
	base.MemoryCopy(m, b+96, ft, int32(104))
	c8 = bN
	goto ag
b3:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k0
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(jg)
	jh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+126)))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	js = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(b)+167)))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(ju)
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(jw)
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+181)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(jx)
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+185)))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(jy)
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(jz)
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	df = jt
	bS = jo
	bT = jq
	dg = jA
	bU = fx
	bV = jr
	bW = jp
	dh = jC
	di = jB
	bX = js
	dj = jh
	bY = jn
	bZ = ji
	b0 = jj
	b1 = jk
	b2 = jl
	b3 = jm
	dk = jF
	dl = jE
	dm = jD
	dB = k1
	goto r
a7:
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
cO:
	ko = m.G1
	Fn225(m, b+304, ko+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	Fn194(m, 1, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+436))
	gm = kn
	goto aF
aC:
	kf = m.G0
	gj = 16
	a0 = kf - gj
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 0
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cg + 514228
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cg + 68004
	kg = m.G2
	Fn196(m, b+296, cg+513216, kg+2, cg+41782, 12, a0+4)
	a = m.M
	m.G0 = a0 + gj
	kh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if kh != 0 {
		goto cO
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gk = ki
	goto aD
az:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k8
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto cP
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gf + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ay
	gg = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gg
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = k9
	gE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gE
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = gg
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	ke = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ke != 2 {
		goto cT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gh {
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = gi
	if gi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	goto a
au:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if aA != 0 {
		goto cU
	}
	dq = 1
ah:
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto cQ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ga {
		gb = az
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ga + 1
	kd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gb = kd
cV:
	gc = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = gc
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = dq
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(A))) = gc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if gb != 2 {
		goto cW
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gd = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gd {
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = ge
	if ge != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto a
an:
	f4 = bs + 28
	goto ao
ap:
	f5 = bs + 40
	goto aq
G:
	j0 = m.G1
	Fn2785(m, do, dp, 0, aZ, j0+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(do+aZ))))
	if -65 < jZ {
		goto F
	}
	goto G
ar:
	f6 = bs + 32
	goto as
av:
	f7 = 0
	goto aw
ax:
	f8 = 0
	goto ay
cU:
	kc = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	cf = m.Env.Malloc(m, aA)
	a = m.M
	if cf == 0 {
		goto cR
	}
	if aA == 0 {
		dq = cf
		goto ah
	}
	base.MemoryCopy(m, cf, kc, aA)
	dq = cf
	goto ah
cW:
	Fn2097(m, b+96)
	a = m.M
	goto a
cT:
	Fn2097(m, b+96)
	a = m.M
	goto a
aE:
	la = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ld
	Fn2097(m, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	le = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ll
	km = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = km
	goto a
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b3, b, aa, ab, b4, ac, ad, G, b5, b6, b7, ae, b8, p, b9, ca int32
	var cb, af, ag, cc, u, cd, ce, cf, ah, ai, cg, ch, ci, cj, v, aj int32
	var ak, ck, cl, cm, al, am, H, cn, h, an, ao, co, cp, cq, I, ap int32
	var aq, q, J, c, ar, cr, as, at, cs, K, ct, cu, cv, au, k, av int32
	var g, w, cw, cx, cy, cz, cA, x, aw, cB, ax, d, cC, ay, az, cD int32
	var cE, cF, aA, aB, y, cG, aC, L, aD, aE, r, aF, cH, cI, aG, s int32
	var z, cJ, cK, cL, cM, cN, A, aH, cO, aI, e, cP, t, N, B, cQ int32
	var cR, cS, cT, cU, C, aJ, cV, aK, f, cW, cX, aL, aM, aN, aO, O int32
	var cY, cZ, c0, c1, c2, aP, c3, c4, c5, j, aQ, aR, c6, c7, aS, aT int32
	var c8, aU, aV, c9, da, aW, db, l, aX, dc, aY, aZ, D, dd, de, n int32
	var P, a0, df, dg, dh, a1, a2, di, dj, dk, o, Q, a3, dl, dm, dn int32
	var a4, a5, do, a6, a7, a8, a9, ba, bb, bc, dp, dq, bd, dr, ds, be int32
	var bf, dt, du, dv, dw, R, bg, bh, S, dx, i, bi, bj, dy, dz, T int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, U, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, V, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var W, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, bk, bl int32
	var ee float64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, bm, bn, bo, bp, ep, eq int64
	var er, es, et, eu, ev, ew, bq, br, bs, bt, bu, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, X, bv, Y, bw, bx, Z, E, by, bz, bA int64
	var bB, F, bC, bD, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bE, bF, bG, bH int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, bI, bJ, bK, bL, f0, f1, f2, f3 int64
	var bM, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, bN, bO, bP, bQ, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, bR, bS, bT, bU, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, bV, bW, bX, bY, g3, g4, g5, g6, g7, g8, g9 int64
	var ha, hb, hc, hd, he, hf, hg, bZ, b0, b1, b2, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	b3 = m.G0
	b = b3 - 640
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa < 0 {
		goto D
	}
	ab = 3
E:
	switch ab + -2 {
	case 0, 1, 3:
		goto F
	case 2:
		goto G
	case 4:
		goto H
	default:
	}
g:
	I = m.Env.Malloc(m, int32(72))
	a = m.M
	if I == 0 {
		goto I
	}
	ap = b + 488
	Fn2183(m, ap, l2)
	a = m.M
	aq = b + 560
	Fn2184(m, aq, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = -1
	q = m.G1
	eB = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eF
	base.MemoryCopy(m, I, aq, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar == -1 {
		goto J
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = eJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
e:
	m.G0 = b + 640
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if cs != 1 {
		goto K
	}
	if at&1 == 0 {
		goto d
	}
K:
	K = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = eK
	ct = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b + 639
	if ct != 2 {
		goto L
	}
	au = K + 510988
M:
	k = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = c
	g = m.Env.PyObject_VectorcallMethod(m, k, b+560, int32(-2147483647), int32(0))
	a = m.M
	if g != 0 {
		goto h
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto O
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[3])))
	if cy == 2 {
		goto P
	}
	Fn187(m, b+639)
	a = m.M
P:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	if cx == cA {
		goto Q
	}
	x = b + 568
	aw = 0
	cB = m.G0
	ax = 48
	d = cB - ax
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aw)
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cC)
	Fn3039(m, d+36, d+47)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = eO
	m.G0 = d + ax
	eP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eS
h:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if g != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e0
	cD = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
a:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
j:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(as)
	goto f
I:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	ex = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = eA
	goto b
T:
	cp = m.G1
	Fn167(m, cp+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	H = m.G1
	cn = m.G0
	h = cn - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 639
	an = m.G2
	bq = 32
	ao = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(an+28)<<(uint(bq)%64) | base.I64_extend_i32_u(h+ao)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(an+ao)<<(uint(bq)%64) | base.I64_extend_i32_u(h)
	co = m.G1
	Fn217(m, co+3518, h+16, H+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if ch != 3 {
		goto g
	}
	Fn2187(m, b+560, l2)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ci != 1 {
		goto W
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj
	ep = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = es
	goto b
F:
	Fn2187(m, b+560, l2)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cc != 0 {
		goto S
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = u
	Fn2208(m, b+488, b+480, l2)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cd == -1 {
		goto X
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
G:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 4294967296
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b5 + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b + 488
	ee = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	b6 = Fn809(m, b+560, ee, G, G)
	a = m.M
	if b6 != 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+492))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	p = m.Env.PyUnicode_FromStringAndSize(m, ae, b8)
	a = m.M
	if p == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = p
	Fn2208(m, b+560, b+488, l2)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if b9 == -1 {
		goto Z
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
aa:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if b7 == 0 {
		goto b
	}
	m.Env.Free(m, ae)
	a = m.M
	goto b
H:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ac&255 == 2 {
		goto ab
	}
	ad = ac
ac:
	if ad&1 == 0 {
		goto V
	}
	goto g
D:
	ab = aa ^ -2147483648
	goto E
ab:
	ad = b4
	goto ac
Z:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto aa
X:
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto Y
W:
	v = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = v
	Fn2208(m, b+488, b+480, l2)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ak == -1 {
		goto ad
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+513))
	*(*int64)(unsafe.Add(a, uint32(b)+585)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+505))
	*(*int64)(unsafe.Add(a, uint32(b)+577)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+497))
	*(*int64)(unsafe.Add(a, uint32(b)+569)) = ew
	*(*uint8)(unsafe.Add(a, uint32(b)+568)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ak
	cl = m.G1
	Fn2204(m, b+8, cl+40912, l2)
	a = m.M
	Fn1261(m, b+560)
	a = m.M
ae:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
ad:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto ae
J:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cr {
	default:
		goto f
	case 1:
	case 2:
		as = J
		goto j
	}
	if J&255 != 0 {
		goto f
	}
	as = 0
	goto j
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aG == 0 {
		goto l
	}
	s = m.Env.PyNumber_TrueDivide(m, c, aG)
	a = m.M
	if s != 0 {
		goto af
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto ag
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[3])))
	if cL == 2 {
		goto ah
	}
	Fn187(m, b+639)
	a = m.M
ah:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[4])))
	if cK == cN {
		goto ai
	}
	A = b + 568
	aH = 0
	cO = m.G0
	aI = 48
	e = cO - aI
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aH)
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cP)
	Fn3039(m, e+36, e+47)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = fh
	m.G0 = e + aI
	fi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fl
aj:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 7
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = O + 203044
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = O + 54672
	cY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 528
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 480
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 639
	if cY != 2 {
		goto al
	}
	cZ = m.G1
	aP = cZ + 604420
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+524)))
	if c4 == 3 {
		goto an
	}
	c5 = Fn615(m, b+496)
	a = m.M
	aW = c5
ao:
	db = *(*int32)(unsafe.Add(a, uint32(aW)))
	l = *(*int32)(unsafe.Add(a, uint32(db)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
ap:
	dc = m.Env.PyErr_GivenExceptionMatches(m, l, c3)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if dc != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	D = b + 496
	fK = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fR
	dd = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dd
	goto a
L:
	cu = m.G1
	cv = Fn272(m, cu+510984, b+560)
	a = m.M
	au = cv
	goto M
Q:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn189(m, b+448)
	a = m.M
	goto h
R:
	Fn314(m, b+48, g)
	a = m.M
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cE != 1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e8
	cF = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
ar:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if cG != 0 {
		goto as
	}
	if 1073741823 < y {
		goto n
	}
	aC = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	L = m.Env.Malloc(m, int32(72))
	a = m.M
	if L != 0 {
		aD = b + 488
		Fn2183(m, aD, l2)
		a = m.M
		aE = b + 560
		Fn2184(m, aE, aD)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+616)) = -1
		r = m.G1
		e9 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
		fc = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = fd
		base.MemoryCopy(m, L, aE, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		goto a
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if 1073741823 < y {
		goto o
	}
	aF = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if at&1 == 0 {
		goto d
	}
	Fn2010(m, b+488, b+4)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cH != -1 {
		Fn1261(m, b+488)
		a = m.M
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bx != 1 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(Y) <= uint64(Z) {
		goto p
	}
	if uint64(Z) < uint64(X) {
		goto at
	}
p:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cI == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if uint64(bw) <= uint64(E) {
		goto au
	}
	if uint64(E) < uint64(bv) {
		goto av
	}
au:
	if base.I32_wrap_i64(bx) != 0 {
		goto aw
	}
	goto d
at:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -2147483542
	Fn2204(m, l0, b+560, l2)
	a = m.M
	goto a
aw:
	by = Y - bw
	if uint64(Y) < uint64(by) {
		goto ax
	}
	bz = by
ay:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bB = bA - E
	if uint64(bA) < uint64(bB) {
		goto az
	}
	F = bB
aA:
	if uint64(bz) <= uint64(F) {
		goto d
	}
	bC = X - bv
	if uint64(X) < uint64(bC) {
		goto aB
	}
	bD = bC
aC:
	if uint64(bD) <= uint64(F) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -2147483540
	Fn2204(m, l0, b+560, l2)
	a = m.M
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -2147483541
	Fn2204(m, l0, b+560, l2)
	a = m.M
	goto a
ax:
	bz = 0
	goto ay
az:
	F = 0
	goto aA
aB:
	bD = 0
	goto aC
l:
	dz = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+480)) = uint8(dz)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if T == 0 {
		goto q
	}
	Fn2013(m, b+128, b+480, c)
	a = m.M
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if dA == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gb
	dB = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dB
	goto a
c:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	a8 = Fn442(m)
	a = m.M
	a9 = l1 + 32
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyObject_Str(m, ba)
	a = m.M
	if bb != 0 {
		goto aE
	}
	Fn239(m, b+568)
	a = m.M
	fW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fZ
	bc = 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bc
	dp = m.G1
	dq = Fn425(m, ba, b+488, b+8, dp+518148)
	a = m.M
	if a8 == 2 {
		goto aG
	}
	m.Env.PyGILState_Release(m, a8)
	a = m.M
aG:
	bd = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0]))) = dr + -1
	if dq != 0 {
		goto aH
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 11
	dt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dt + 42581
	Fn2012(m, b+560, b+488)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if du == 0 {
		goto aI
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bL
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bK
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bJ
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bI
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f3
	dv = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dv
	if bf == 0 {
		goto a
	}
	m.Env.Free(m, be)
	a = m.M
	goto a
r:
	a6 = m.G1
	Fn217(m, a6+211340, 81, a6+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	do = m.G1
	Fn167(m, do+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bH
	fS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bG
	fT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bF
	fU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bE
	fV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fV
	di = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if dj == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if dk == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+520))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if Q == 0 {
		goto aL
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a3 == 0 {
		goto aM
	}
	m.T0[a3].(func(*base.Module, int32))(m, Q)
	a = m.M
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dl == 0 {
		goto a
	}
	m.Env.Free(m, Q)
	a = m.M
	goto a
an:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if c9 != 1 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if da != 0 {
		goto r
	}
	aW = b + 520
	goto ao
aN:
	j = *(*int32)(unsafe.Add(a, uint32(b)+492))
	aQ = 0
	aR = m.Env.PyLong_FromLong(m, aQ)
	a = m.M
	if aR == aQ {
		goto aJ
	}
	Fn2011(m, b+88, j, aR)
	a = m.M
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if c6 != 1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fJ
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c7
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
s:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if N != 0 {
		goto aN
	}
	goto ak
aP:
	Fn193(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cX = m.G1
	Fn167(m, cX+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	t = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if t == 0 {
		goto aQ
	}
	N = m.Env.PyNumber_Remainder(m, s, t)
	a = m.M
	if N == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = N
	goto s
ag:
	Fn189(m, b+8)
	a = m.M
	goto aj
aR:
	B = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if B == 0 {
		goto aS
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[3])))
	if cS == 2 {
		goto aT
	}
	Fn187(m, b+639)
	a = m.M
aT:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[4])))
	if cR == cU {
		goto aP
	}
	C = b + 568
	aJ = 0
	cV = m.G0
	aK = 48
	f = cV - aK
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aJ)
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cW)
	Fn3039(m, f+36, f+47)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = ft
	m.G0 = f + aK
	fu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fx
aU:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 1
	goto s
aS:
	Fn189(m, b+8)
	a = m.M
	goto aU
al:
	c0 = m.G1
	Fn449(m, b+560, c0+604416, b+8)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if c1 != 0 {
		goto aK
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	aP = c2
	goto am
aO:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if c8&1 != 0 {
		goto l
	}
	goto c
aq:
	de = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if de == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+520))
	P = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if P == 0 {
		goto aV
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a0 == 0 {
		goto aW
	}
	m.T0[a0].(func(*base.Module, int32))(m, P)
	a = m.M
aW:
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if df == 0 {
		goto c
	}
	m.Env.Free(m, P)
	a = m.M
	goto c
aV:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[0])))
	if !(0 < dh) {
		Fn224(m, n)
		a = m.M
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
aL:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[0])))
	if !(0 < dn) {
		Fn224(m, o)
		a = m.M
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bb
	bc = a7
	goto aF
aX:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	S = m.G1
	dx = m.G0
	i = dx - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 639
	bi = m.G2
	bM = 32
	bj = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(bi+28)<<(uint(bM)%64) | base.I64_extend_i32_u(i+bj)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(bi+bj)<<(uint(bM)%64) | base.I64_extend_i32_u(i)
	dy = m.G1
	Fn217(m, dy+3518, i+16, S+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+564))
	R = m.Env.Malloc(m, int32(72))
	a = m.M
	if R == 0 {
		goto aX
	}
	bg = b + 488
	Fn2183(m, bg, l2)
	a = m.M
	bh = b + 560
	Fn2184(m, bh, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = -2147483625
	base.MemoryCopy(m, R, bh, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if U == 0 {
		goto w
	}
	Fn2013(m, b+208, b+480, c)
	a = m.M
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if dK != 0 {
		goto aY
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if dL != 0 {
		goto x
	}
	Fn2016(m, b+248, c, U)
	a = m.M
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if dM != 1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gy
	dN = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dN
	goto a
aD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if dC != 0 {
		goto y
	}
	Fn2014(m, b+168, c, T)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if dD != 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gj
	dE = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dE
	goto a
y:
	Fn2015(m, b+528|4, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG + 330945
	Fn2012(m, b+560, b+8)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if dH != 1 {
		goto a1
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bQ
	gk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bP
	gl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bO
	gm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bN
	gn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gn
	dI = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dI
	Fn984(m, b+528)
	a = m.M
	goto a
a0:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+169)))
	if dF != 0 {
		goto q
	}
	goto y
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dJ
	gp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = -2147483626
	Fn2204(m, l0, b+488, l2)
	a = m.M
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if V == 0 {
		goto z
	}
	Fn2013(m, b+288, b+480, c)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if dU == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dV
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gM
	dT = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dT
	goto a
x:
	Fn2015(m, b+528|4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dP + 326718
	Fn2012(m, b+560, b+8)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if dQ != 1 {
		goto a3
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bU
	gz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bT
	gA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bS
	gB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bR
	gC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gC
	dR = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dR
	Fn984(m, b+528)
	a = m.M
	goto a
aZ:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if dO != 0 {
		goto w
	}
	goto x
a3:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dS
	gD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = -2147483627
	Fn2204(m, l0, b+488, l2)
	a = m.M
	goto a
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if W == 0 {
		goto A
	}
	Fn2013(m, b+368, b+480, c)
	a = m.M
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+368)))
	if d4 != 0 {
		goto a4
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+369)))
	if d5 != 0 {
		goto B
	}
	Fn2018(m, b+408, c, W)
	a = m.M
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	if d6 != 1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hg
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d7
	goto a
a2:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if dW != 0 {
		goto C
	}
	Fn2017(m, b+328, c, V)
	a = m.M
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if dX != 1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g2
	dY = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dY
	goto a
C:
	Fn2015(m, b+528|4, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0 + 42592
	Fn2012(m, b+560, b+8)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if d1 != 1 {
		goto a7
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bY
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bX
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bW
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bV
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g6
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d2
	Fn984(m, b+528)
	a = m.M
	goto a
a6:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	if dZ != 0 {
		goto z
	}
	goto C
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = d3
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = -2147483628
	Fn2204(m, l0, b+488, l2)
	a = m.M
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto e
a4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hu
	ed = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ed
	goto a
B:
	Fn2015(m, b+528|4, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	d9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9 + 42594
	Fn2012(m, b+560, b+8)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ea != 1 {
		goto a8
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = b2
	hh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = b1
	hi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = b0
	hj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bZ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hk
	eb = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eb
	Fn984(m, b+528)
	a = m.M
	goto a
a5:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+409)))
	if d8 != 0 {
		goto A
	}
	goto B
a8:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ec
	hl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = -2147483629
	Fn2204(m, l0, b+488, l2)
	a = m.M
	goto a
}
func Fn2767(m *base.Module, l0 int32) int32 {
	return 43
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, ew, b, cr, ex, aT, aU, ac, aV, ay, ad, ey, aW, aX, ae, aY int32
	var az, af, ez, aA, aZ, ag, aB, aC, L, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, cs, ct, cu, cv, eK, eL, bq, a0, cw, eM, an, br, cx int32
	var cy, bs, eN, ah, eO, cz, eP, bt, eQ, eR, eS, cA, eT, ai, cB, eU int32
	var eV, cC, eW, bu, bv, j, eX, ao, cD, bw, cE, q, eY, k, cF, a1 int32
	var eZ, a2, e0, ap, e1, cG, bx, cH, cI, aD, cJ, e2, cK, e3, e4, cL int32
	var aE, a3, cM, by, bz, e5, bA, cN, cO, bB, cP, e6, e7, e8, e9, cQ int32
	var cR, fa, bC, l, fb, y, bD, aq, cS, ar, cT, bE, N, cU, bF, fc int32
	var fd, cV, bG, bH, cW, cX, a4, cY, fe, cZ, ff, fg, a5, bI, bJ, fh int32
	var bK, c0, c1, bL, c2, fi, fj, fk, fl, c3, c4, fm, bM, c5, fn, fo int32
	var fp, c6, fq, fr, c7, fs, ft, fu, c8, fv, fw, fx, fy, c9, fz, fA int32
	var da, db, fB, fC, dc, a6, a7, a8, a9, ba, dd, de, aF, aG, aH, aI int32
	var aJ, df, dg, bN, dh, bO, di, bP, bQ, dj, bR, dk, dl, bS, dm, dn int32
	var do, fD, fE, dp, dq, fF, bb, bT, dr, ds, dt, r, n, s, t, u int32
	var bU, du, bV, bW, bX, dv, dw, bY, dx, dy, bZ, dz, dA, dB, fG, fH int32
	var dC, dD, fI, fJ, dE, dF, fK, dG, dH, dI, fL, fM, dJ, b0, dK, fN int32
	var z, bc, dL, fO, b1, fP, dM, fQ, fR, b2, dN, dO, fS, b3, dP, dQ int32
	var dR, as, b4, at, dS, au, dT, b5, bd, dU, aK, aL, dV, b6, dW, fT int32
	var fU, dX, dY, fV, dZ, d0, fW, d1, be, d2, fX, b7, fY, fZ, f0, d3 int32
	var b8, d4, f1, b9, d5, aj, ak, al, bf, av, bg, f2, f3, f4, bh, f5 int32
	var d6, f6, o, f7, f8, ca, f9, ga, gb, O, d7, bi, d8, gc, cb, d9 int32
	var gd, ea, ge, gf, cc, cd, ce, gg, cf, gh, cg, gi, ch, gj, eb, ec int32
	var aw, ax, ci, ed, gk, cj, gl, ck, gm, ee, ef, aM, aN, cl, eg, gn int32
	var cm, gp, cn, gq, eh, ei, aO, aP int32
	var ej, gr, gs, aQ, aR, c, d, e, f, g, h, i, A, P, B, bj int64
	var ek, C, Q, el, D, R, v, E, bk, S, bl, em, F, T, en, G int64
	var U, w, V, H, W, I, X, x, Y, J, Z, K, aa, p, ab, gt int64
	var gu, gv, gw, gx, gy, gz, gA, bm, eo, ep, gB, gC, gD, gE, aS, eq int64
	var er, gF, co, gG, es, et, bn, cp, gH, cq, gI, eu, ev, bo, gJ, gK int64
	var bp, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	_, _, _, _, _, _ = ey, ez, eA, gj, gm, gq
	am = 0
	ej = 0
	ew = m.G0
	b = ew - 176
	m.G0 = b
	cr = l2 & 255
	switch cr + -91 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto K
	case 11:
		goto L
	case 19:
		goto M
	case 25:
		goto N
	case 32:
		goto O
	default:
	}
	if cr == 34 {
		goto P
	}
K:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2926(m, l0, l1+12, l2, ex)
	a = m.M
a:
	m.G0 = b + 176
	return
i:
	if uint32(ac) < uint32(ad) {
		goto Q
	}
	cl = ac
R:
	if uint32(ad) <= uint32(ac) {
		goto r
	}
	eg = 10
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ac))))
	if gn != 117 {
		aO = eg
		aP = ac
		goto f
	}
	cm = aT + 2
	if uint32(ad) <= uint32(cm) {
		goto r
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+cm))))
	if gp != 108 {
		aO = eg
		aP = cm
		goto f
	}
	if uint32(ad) <= uint32(ay) {
		aO = 6
		aP = cl
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ay))))
	gq = base.B2i32(cn == 108)
	if cn == 108 {
		goto S
	}
	eh = 10
T:
	if cn == 108 {
		goto U
	}
	ei = ay
V:
	aO = eh
	aP = ei
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto a
j:
	if uint32(ae) < uint32(af) {
		goto W
	}
	ci = ae
X:
	if uint32(af) <= uint32(ae) {
		goto s
	}
	ed = 10
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aY+ae))))
	if gk != 114 {
		aM = ed
		aN = ae
		goto g
	}
	cj = aW + 2
	if uint32(af) <= uint32(cj) {
		goto s
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aY+cj))))
	if gl != 117 {
		aM = ed
		aN = cj
		goto g
	}
	if uint32(af) <= uint32(az) {
		aM = 6
		aN = ci
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aY+az))))
	gm = base.B2i32(ck == 101)
	if ck == 101 {
		goto Y
	}
	ee = 10
Z:
	if ck == 101 {
		goto aa
	}
	ef = az
ab:
	aM = ee
	aN = ef
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	goto a
k:
	if uint32(ag) < uint32(L) {
		goto ac
	}
	cd = ag
ad:
	if uint32(L) <= uint32(ag) {
		goto l
	}
	ce = 10
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ag))))
	if gg != 97 {
		aw = ce
		ax = ag
		goto e
	}
	cf = aA + 2
	if uint32(L) <= uint32(cf) {
		goto l
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cf))))
	if gh != 108 {
		aw = ce
		ax = cf
		goto e
	}
	cg = aA + 3
	if uint32(L) <= uint32(cg) {
		goto l
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cg))))
	if gi != 115 {
		aw = ce
		ax = cg
		goto e
	}
	if uint32(L) <= uint32(aC) {
		aw = 6
		ax = cd
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	gj = base.B2i32(ch == 101)
	if ch == 101 {
		goto ae
	}
	eb = 10
af:
	if ch == 101 {
		goto ag
	}
	ec = aC
ah:
	aw = eb
	ax = ec
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
t:
	if d7&1 != 0 {
		goto ai
	}
	d8 = m.Env.PyUnicode_FromStringAndSize(m, bi, O)
	a = m.M
	if d8 != 0 {
		cc = d8
		goto m
	}
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if br != 93 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	fK = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	goto a
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bU == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if du == 0 {
		goto ak
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gH = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = bV
	bX = bV + 8
	dv = du
	cq = (gH ^ -1) & -9187201950435737472
al:
	if cq != 0 {
		bZ = bW
		dz = bX
		bo = cq
		goto am
	}
	dw = bW
	bY = bX
an:
	dx = bY + 8
	dy = dw + -96
	gI = *(*int64)(unsafe.Add(a, uint32(bY)))
	eu = -9187201950435737472
	ev = gI & eu
	if ev == eu {
		dw = dy
		bY = dx
		goto an
	}
	bZ = dy
	dz = dx
	bo = ev ^ -9187201950435737472
am:
	dA = 0
	dB = bZ + (dA-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*12
	fG = *(*int32)(unsafe.Add(a, uint32(dB+-12)))
	if fG == dA {
		goto ao
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dB+-8)))
	m.Env.Free(m, fH)
	a = m.M
ao:
	dC = dv + -1
	if dC != 0 {
		bW = bZ
		bX = dz
		dv = dC
		cq = (bo + -1) & bo
		goto al
	}
ak:
	dD = bU * 12 & -8
	if dD+bU == -25 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fI-dD+-16)
	a = m.M
v:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fJ == 0 {
		goto w
	}
	if 9 < uint32(n) {
		goto w
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dE {
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dF
	if dF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
x:
	r = dr
	n = ds
	s = dt
	t = base.I32_wrap_i64(int64(uint64(cp) >> 32))
	u = base.I32_wrap_i64(cp)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bb
	dr = bb
	ds = bT
	cp = p
	dt = am
	goto x
ap:
	bb = ao
	bT = 17
	goto n
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dh == 0 {
		goto aq
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gF = *(*int64)(unsafe.Add(a, uint32(bO)))
	di = dh
	bP = bO
	bQ = bO + 8
	co = (gF ^ -1) & -9187201950435737472
ar:
	if co != 0 {
		bS = bP
		dm = bQ
		bn = co
		goto as
	}
	dj = bP
	bR = bQ
at:
	dk = bR + 8
	dl = dj + -96
	gG = *(*int64)(unsafe.Add(a, uint32(bR)))
	es = -9187201950435737472
	et = gG & es
	if et == es {
		dj = dl
		bR = dk
		goto at
	}
	bS = dl
	dm = dk
	bn = et ^ -9187201950435737472
as:
	dn = 0
	do = bS + (dn-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bn)))>>3))*12
	fD = *(*int32)(unsafe.Add(a, uint32(do+-12)))
	if fD == dn {
		goto au
	}
	fE = *(*int32)(unsafe.Add(a, uint32(do+-8)))
	m.Env.Free(m, fE)
	a = m.M
au:
	dp = di + -1
	if dp != 0 {
		di = dp
		bP = bS
		bQ = dm
		co = (bn + -1) & bn
		goto ar
	}
aq:
	dq = bN * 12 & -8
	if dq+bN == -25 {
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fF-dq+-16)
	a = m.M
	goto h
y:
	if cD != 125 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao + 1
	goto o
p:
	df = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < df {
		r = aF
		n = aG
		s = aH
		t = aI
		u = aJ
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dg
	if dg != 0 {
		r = aF
		n = aG
		s = aH
		t = aI
		u = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	r = aF
	n = aG
	s = aH
	t = aI
	u = aJ
	goto b
z:
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		r = a6
		n = a7
		s = a8
		t = a9
		u = ba
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = de
	if de != 0 {
		r = a6
		n = a7
		s = a8
		t = a9
		u = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	r = a6
	n = a7
	s = a8
	t = a9
	u = ba
	goto b
A:
	a6 = dc
	a7 = 6
	a8 = a4
	a9 = aE
	ba = am
	goto z
av:
	fC = m.G1
	Fn167(m, fC+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fB = m.G1
	Fn167(m, fB+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	da = 0
	db = m.Env.PyList_New(m, da)
	a = m.M
	if db == da {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = db
	goto a
ay:
	fx = *(*int32)(unsafe.Add(a, uint32(aB+ag)))
	if fx != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aZ
	fy = m.G31
	c9 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < c9 {
		goto az
	}
	fz = m.G31
	*(*int32)(unsafe.Add(a, uint32(fz))) = c9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fA = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fA
	goto a
aA:
	c7 = aY + ae
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c7+2))))
	if fs|ft<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aX
	fu = m.G19
	c8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < c8 {
		goto aB
	}
	fv = m.G19
	*(*int32)(unsafe.Add(a, uint32(fv))) = c8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fw = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fw
	goto a
aC:
	c5 = aV + ac
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c5+2))))
	if fn|fo<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	fp = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < c6 {
		goto aD
	}
	fq = m.G15
	*(*int32)(unsafe.Add(a, uint32(fq))) = c6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fr = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fr
	goto a
O:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto aw
	}
	eO = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[42])))
	if cz != 0 {
		bt = cz
		goto aE
	}
	eP = Fn267(m)
	a = m.M
	bt = eP
aE:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(bt)))
	cA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[43])))
	if cA != 0 {
		ai = cA
		goto aF
	}
	eT = Fn268(m)
	a = m.M
	ai = eT
aF:
	cB = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, eS)
	a = m.M
	gr = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	aQ = *(*int64)(unsafe.Add(a, uint32(ai+8)))
	aR = aQ ^ base.I64_extend_i32_u(eV)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	P = (aR<<(uint(c)%64) | aR&d<<(uint(e)%64) | (aR&f<<(uint(g)%64) | aR&h<<(uint(i)%64)) | (int64(uint64(aQ)>>(uint(i)%64))&h | int64(uint64(aQ)>>(uint(g)%64))&f | (int64(uint64(aQ)>>(uint(e)%64))&d | int64(uint64(aQ)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bj = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ aR*B
	ek = *(*int64)(unsafe.Add(a, uint32(ai)+56))
	C = bj ^ ek
	Q = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	el = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	D = C*B ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) ^ el
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	v = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ai)))
	bk = E ^ -1
	S = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bk
	bl = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^v*bl, v)
	em = *(*int64)(unsafe.Add(a, uint32(ai)+48))
	F = bj ^ em
	T = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	en = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	G = F*B ^ (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) ^ en
	U = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	w = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64)))) ^ G*B
	V = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(V<<(uint(c)%64)|V&d<<(uint(e)%64)|(V&f<<(uint(g)%64)|V&h<<(uint(i)%64))|(int64(uint64(V)>>(uint(i)%64))&h|int64(uint64(V)>>(uint(g)%64))&f|(int64(uint64(V)>>(uint(e)%64))&d|int64(uint64(V)>>(uint(c)%64))))^w*bl, w)
	H = bj ^ en
	W = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = ek ^ (H*B ^ (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))))
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	x = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64)))) ^ I*B
	Y = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(Y<<(uint(c)%64)|Y&d<<(uint(e)%64)|(Y&f<<(uint(g)%64)|Y&h<<(uint(i)%64))|(int64(uint64(Y)>>(uint(i)%64))&h|int64(uint64(Y)>>(uint(g)%64))&f|(int64(uint64(Y)>>(uint(e)%64))&d|int64(uint64(Y)>>(uint(c)%64))))^x*bl, x)
	J = bj ^ el
	Z = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = em ^ (J*B ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))))
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	p = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ K*B
	ab = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^p*bl, p)
	cC = 4
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bu = eW + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) <= uint32(bu) {
		bb = bu
		bT = cC
		goto n
	}
	j = l1 + 12
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = bu
aG:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eX+ao))))
	bw = cD + -9
	if 25 < uint32(bw) {
		goto y
	}
	if int32(1)<<(uint(bw)%32)&8388627 != 0 {
		goto aH
	}
	if bw != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	cE = 48
	q = b + cE
	eY = m.G0
	k = eY - cE
	m.G0 = k
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cF, a1, eZ, l1, 0)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gu
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if e0 != 1 {
		goto aI
	}
	gv = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gw
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a2
B:
	m.G0 = k + 48
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ != -1 {
		dr = cI
		ds = cJ
		cp = bm
		dt = aD
		goto x
	}
	if aD == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bm
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(bm), base.I32_wrap_i64(int64(uint64(bm)>>32)), e2)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cK == -1 {
		goto aJ
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = e3
	n = cK
	s = e4
	t = base.I32_wrap_i64(int64(uint64(eo) >> 32))
	u = base.I32_wrap_i64(eo)
	goto b
J:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = eL + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(a0) <= uint32(bq) {
		bs = bq
		goto aK
	}
	cw = b + 100
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = bq
aL:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(eM+an))))
	cx = br + -9
	if 23 < uint32(cx) {
		goto u
	}
	if int32(1)<<(uint(cx)%32)&8388627 == 0 {
		goto u
	}
	cy = an + 1
	if a0 != cy {
		an = cy
		goto aL
	}
	bs = a0
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eN != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
P:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+112, eB, eC, eD, l1, base.B2i32(eE == 2))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF != 0 {
		goto aM
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eJ
	O = eH
	d7 = eG
	bi = eI
	goto t
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aZ = aA + 5
	ag = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aA + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eA = base.B2i32(uint32(L) <= uint32(aC))
	if uint32(L) <= uint32(aC) {
		goto k
	}
	if uint32(ag) <= uint32(aZ) {
		goto ay
	}
	goto k
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aX = aW + 4
	ae = aW + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = aW + 3
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = base.B2i32(uint32(af) <= uint32(az))
	if uint32(af) <= uint32(az) {
		goto j
	}
	if uint32(ae) <= uint32(aX) {
		goto aA
	}
	goto j
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = aT + 4
	ac = aT + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aT + 3
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = base.B2i32(uint32(ad) <= uint32(ay))
	if uint32(ad) <= uint32(ay) {
		goto i
	}
	if uint32(ac) <= uint32(aU) {
		goto aC
	}
	goto i
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cv == -1 {
		O = ct
		d7 = cs
		bi = cu
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	goto a
aJ:
	aE = l1 + 24
	a3 = Fn2929(m, aE, b+160)
	a = m.M
	cM = 6
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(by) < uint32(bz) {
		goto aN
	}
	aF = by
	aG = cM
	aH = aD
	aI = aE
	aJ = am
	goto p
aO:
	bb = bv
	bT = cC
	goto n
aH:
	cL = ao + 1
	if bv != cL {
		ao = cL
		goto aG
	}
	goto aO
aI:
	gx = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gy
	if uint32(a1) <= uint32(a2) {
		bx = a2
		goto C
	}
	ap = a2
aP:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+ap))))
	switch e1 + -9 {
	case 0, 1, 4, 23:
		goto aQ
	default:
	case 49:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cH = ap
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cH
	goto B
aR:
	gz = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cH = bx
	goto aS
aT:
	bx = a1
	goto C
aQ:
	cG = ap + 1
	if a1 != cG {
		ap = cG
		goto aP
	}
	goto aT
aN:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = by
aU:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e5+bA))))
	cO = cN + -9
	if 23 < uint32(cO) {
		goto aV
	}
	if int32(1)<<(uint(cO)%32)&8388627 != 0 {
		goto aW
	}
aV:
	bB = b + 48
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cP == 0 {
		goto aX
	}
	e6 = cP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e6)
	Fn2916(m, bB, l1, cN)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e8 = e7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e8)
aY:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cR != -1 {
		ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aF = fa
		aG = cR
		aH = cQ
		aI = base.I32_wrap_i64(int64(uint64(ep) >> 32))
		aJ = base.I32_wrap_i64(ep)
		goto p
	}
	Fn2931(m, ah, a3, cQ)
	a = m.M
aZ:
	l = b + 48
	fb = m.G0
	y = fb - 32
	m.G0 = y
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(bD) {
		cW = bD
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bD
a0:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+ar))))
	switch cT + -9 {
	case 0, 1, 4, 23:
		goto a1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a2
	case 35:
		goto a3
	default:
	}
	if cT == 125 {
		goto a4
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = y + 32
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cY == -1 {
		goto a5
	}
	r = cX
	n = cY
	s = a4
	t = base.I32_wrap_i64(int64(uint64(aS) >> 32))
	u = base.I32_wrap_i64(aS)
	goto b
a6:
	aF = bz
	aG = cM
	aH = aD
	aI = aE
	aJ = am
	goto p
aW:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aU
	}
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = e9
	goto aY
E:
	if cU == 125 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a8:
	cW = aq
	goto D
a1:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if aq != bH {
		ar = bH
		goto a0
	}
	goto a8
a4:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	goto c
a3:
	bE = ar + 1
	if uint32(aq) <= uint32(bE) {
		bG = bE
		goto F
	}
	N = bE
a9:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS+N))))
	bF = cU + -9
	if 25 < uint32(bF) {
		goto E
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto ba
	}
	if bF != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	Fn2928(m, y+12, j, l1)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if fc != -1 {
		fd = *(*int32)(unsafe.Add(a, uint32(y)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = fd
		gB = *(*int64)(unsafe.Add(a, uint32(y)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(y)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gC
		goto c
	}
	gD = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
bb:
	bG = aq
	goto F
ba:
	cV = N + 1
	if uint32(cV) < uint32(aq) {
		N = cV
		goto a9
	}
	goto bb
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
a5:
	if a4 == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aS
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(aS), base.I32_wrap_i64(int64(uint64(aS)>>32)), fe)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cZ != -1 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+52))
		r = ff
		n = cZ
		s = fg
		t = base.I32_wrap_i64(int64(uint64(eq) >> 32))
		u = base.I32_wrap_i64(eq)
		goto b
	}
	a5 = Fn2929(m, aE, b+8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(bI) < uint32(bJ)) {
		dc = bI
		goto A
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = bI
bc:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(fh+bK))))
	c1 = c0 + -9
	if 23 < uint32(c1) {
		goto bd
	}
	if int32(1)<<(uint(c1)%32)&8388627 != 0 {
		goto be
	}
bd:
	bL = b + 48
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if c2 == 0 {
		goto bf
	}
	fi = c2 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fi)
	Fn2916(m, bL, l1, c0)
	a = m.M
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fk = fj + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fk)
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c4 != -1 {
		er = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
		a6 = fm
		a7 = c4
		a8 = c3
		a9 = base.I32_wrap_i64(int64(uint64(er) >> 32))
		ba = base.I32_wrap_i64(er)
		goto z
	}
	Fn2931(m, ah, a5, c3)
	a = m.M
	goto aZ
bh:
	dc = bJ
	goto A
be:
	bM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if bJ != bM {
		bK = bM
		goto bc
	}
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 22
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = fl
	goto bg
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dH != 0 {
		goto bi
	}
	bf = an
	av = 22
	bg = a0
	bp = ej
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f2 == 0 {
		goto G
	}
	if 9 < uint32(av) {
		goto G
	}
	if int32(1)<<(uint(av)%32)&888 != 0 {
		goto bj
	}
G:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f3
	gL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	Fn284(m, b+8)
	a = m.M
	goto a
H:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gR
	Fn2937(m, b+48, b+112)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f4 == 0 {
		goto bk
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gV
	bh = b + 92
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d6 = 0
	f6 = m.G0
	o = f6 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	f7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f7 + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	f8 = Fn438(m, b+112, o+12)
	a = m.M
	if f8 == d6 {
		goto bl
	}
	ca = m.G1
	Fn223(m, ca+461977, 55, o+31, ca+524500, ca+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dI = -1
	fL = dH + dI
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fL)
	Fn2916(m, b+112, l1, br)
	a = m.M
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dJ = fM + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dJ)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK != dI {
		fN = *(*int32)(unsafe.Add(a, uint32(b)+128))
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bf = fN
		av = dK
		bg = b0
		bp = gJ
		goto q
	}
	z = b + 8
	bc = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(bc) < 9 {
		goto bm
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dL != bc {
		b1 = dL
		goto bn
	}
	Fn2935(m, z)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b1 = fO
bn:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b1 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(fP+b1<<2))) = b0
bo:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b3) < uint32(dP) {
		goto bp
	}
	aj = b3
	ak = 3
	al = am
d:
	bf = aj
	av = ak
	bg = al&255<<8 | 1
	bp = ej
	goto q
bm:
	dM = b + 12
	if bc == 8 {
		goto bq
	}
	b2 = b + 44
	dN = bc
	dO = dM
br:
	*(*int32)(unsafe.Add(a, uint32(dO+dN<<2))) = b0
	fS = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fS + 1
	goto bo
bq:
	Fn2935(m, z)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b2 = dM
	dN = fQ
	dO = fR
	goto br
bp:
	dQ = b + 12
	dR = b3
	as = dP
	b4 = dJ
	at = am
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = dR
bt:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+au))))
	switch dT + -9 {
	case 0, 1, 4, 23:
		goto bu
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bv
	case 35:
		goto bw
	default:
	}
	if dT == 93 {
		goto bx
	}
bv:
	aj = au
	ak = 8
	al = at
	goto d
by:
	aj = b9
	ak = 3
	al = aL
	goto d
I:
	if aL != 93 {
		goto bz
	}
	aj = aK
	ak = 19
	al = at
	goto d
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au + 1
	goto H
bw:
	bd = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	dU = 6
	if uint32(as) <= uint32(bd) {
		aj = bd
		ak = dU
		al = at
		goto d
	}
	aK = bd
bA:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(dS+aK))))
	dV = aL + -9
	if 23 < uint32(dV) {
		goto I
	}
	if int32(1)<<(uint(dV)%32)&8388627 == 0 {
		goto I
	}
	b6 = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b6
	if as != b6 {
		aK = b6
		goto bA
	}
	aj = as
	ak = dU
	al = at
	goto d
bB:
	aj = as
	ak = 3
	al = at
	goto d
bu:
	b5 = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if as != b5 {
		au = b5
		goto bt
	}
	goto bB
bz:
	if b4&255 != 0 {
		goto bC
	}
	dZ = aK
	d0 = 22
bD:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = dZ
	av = d0
	bg = fW
	bp = gK
	goto q
bE:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(be) < 9 {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d2 != be {
		b7 = d2
		goto bG
	}
	Fn2935(m, b+8)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b7 = fX
bG:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fY+b7<<2))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7 + 1
bH:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b9) < uint32(d5) {
		dR = b9
		as = d5
		b4 = dX
		at = aL
		goto bs
	}
	goto by
bC:
	dW = -1
	fT = b4 + dW
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fT)
	Fn2916(m, b+112, l1, aL)
	a = m.M
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dX = fU + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY == dW {
		goto bE
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dZ = fV
	d0 = dY
	goto bD
bF:
	if be != 8 {
		d3 = be
		b8 = b + 44
		d4 = dQ
		goto bI
	}
	Fn2935(m, b+8)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = fZ
	b8 = dQ
	d4 = f0
bI:
	*(*int32)(unsafe.Add(a, uint32(d4+d3<<2))) = d1
	f1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = f1 + 1
	goto bH
bj:
	Fn2936(m, b+112)
	a = m.M
	goto H
bk:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gb
	goto a
bJ:
	Fn659(m, b+112)
	a = m.M
	gX = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	ga = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ga
	goto a
bl:
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f9
	gW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(bh))) = 2
	m.G0 = o + 32
	goto bJ
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	goto a
ai:
	if uint32(O) < 2 {
		goto bK
	}
	cb = m.Env.PyUnicode_New(m, O, int32(127))
	a = m.M
	if cb == 0 {
		goto bL
	}
	d9 = m.Env.PyUnicode_DATA(m, cb)
	a = m.M
	if O == 0 {
		goto bM
	}
	base.MemoryCopy(m, d9, bi, O)
bM:
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+O))) = uint8(gd)
	cc = cb
	goto m
bL:
	gf = m.G1
	Fn167(m, gf+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ea = m.Env.PyUnicode_FromStringAndSize(m, bi, O)
	a = m.M
	if ea != 0 {
		cc = ea
		goto m
	}
	ge = m.G1
	Fn167(m, ge+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cd = L
	goto ad
l:
	aw = 6
	ax = cd
	goto e
ae:
	eb = 6
	goto af
ag:
	ec = aZ
	goto ah
W:
	ci = af
	goto X
s:
	aM = 6
	aN = ci
	goto g
Y:
	ee = 6
	goto Z
aa:
	ef = aX
	goto ab
Q:
	cl = ad
	goto R
r:
	aO = 6
	aP = cl
	goto f
S:
	eh = 6
	goto T
U:
	ei = aU
	goto V
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2916(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn3176(m *base.Module, l0 int32) {
	a := m.M
	var z, bU, d, b, ap, bV, aq, t, ar, as, bW, bX, at, au, A, K int32
	var L, av, N, aw, ax, ay, az, O, aA, aB, aC, aD, bY, bZ, aE, aF int32
	var u, aG, aH, aI, aJ, b0, aK, b1, b2, b3, B, c, aL, aM, C, aN int32
	var l, r, aO, b4, b5, b6, b7, aP, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, P, Q, aQ, cl, n, cm, R, aR, cn, e, aS int32
	var aT, co, S, aU, cp, f, aV, aW, cq, T, aX, cr, U, cs, ct, cu int32
	var cv, cw, cx, cy, V, W, X, aY, Y, Z, aZ, cz, g, a0, a1, cA int32
	var a2, aa, cB, h, a3, a4, cC, v, cD, a5, a6, w, cE, D, a7, cF int32
	var p, ab, a8, ac, a9, cG, ba, ad, ae, cH, cI, cJ, cK, cL, x, bb int32
	var bc, af, bd, be, bf, E, bg, bh, bi, bj, F, cM, G, bk, ag, bl int32
	var y, s, bm, cN, cO, i, ah, H, bn, cP, bo, bp, cQ, bq, ai, cR int32
	var cS, br, cT, bs, cU, aj, bt, cV, j, bu, bv, cW, ak, bw, cX, k int32
	var bx, by, cY, bz, cZ, c0, bA, o, c1, c2, c3, bB, al, c4, I, c5 int32
	var q, am, bC, c6, bD, an, c7, c8, c9, da, db, bE, bF, dc, bG, bH int32
	var dd, de int32
	var df, ao, dg, bI, bJ, J, bK, bL, bM, dh, bN, bO, bP, bQ, di, dj int64
	var dk, dl, dm, dn, bR, bS, bT int64
	z = 0
	bU = m.G0
	d = bU - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	if ap == z {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aq = ap
	t = bV
q:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + -1
	if as != 1 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn1416(m, bW, bX)
	a = m.M
r:
	at = aq + -1
	if at != 0 {
		aq = at
		t = t + 8
		goto q
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	df = *(*int64)(unsafe.Add(a, uint32(A)))
	K = A + 8
	L = A
	av = au
	ao = (df ^ -1) & -9187201950435737472
t:
	if ao != 0 {
		az = K
		O = L
		J = ao
		goto u
	}
	N = K
	aw = L
v:
	ax = N + 8
	ay = aw + -96
	dg = *(*int64)(unsafe.Add(a, uint32(N)))
	bI = -9187201950435737472
	bJ = dg & bI
	if bJ == bI {
		N = ax
		aw = ay
		goto v
	}
	az = ax
	O = ay
	J = bJ ^ -9187201950435737472
u:
	aA = O + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(J)))>>3))*12
	aB = aA + -12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + -1
	if aD != 1 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aB)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA+-8)))
	Fn1416(m, bY, bZ)
	a = m.M
w:
	aE = av + -1
	if aE != 0 {
		K = az
		L = O
		av = aE
		ao = (J + -1) & J
		goto t
	}
	aF = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == aF {
		aI = aF
		goto x
	}
	aG = u + 9
	if aG == 0 {
		goto y
	}
	base.MemoryFill(m, A, int32(255), aG)
y:
	if uint32(u) < 8 {
		goto z
	}
	aH = int32(uint32(u+1)>>3) * 7
A:
	aI = aH
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
s:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0 + aK
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b1 != aK {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
B:
	Fn3180(m, l0)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if b3 != 1 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == -2147483648 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+644))
	aM = int32(1) << (uint(aL) % 32)
	C = aL & 31
	if 27 <= uint32(C) {
		goto C
	}
	if B == int32(int64(aM)|int64(int32(1073741824))) {
		goto b
	}
	aN = int32(2) << (uint(C) % 32)
	if C == 26 {
		goto D
	}
	if B == int32(int64(aN)|int64(int32(536870912))) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if uint32(int32(int64(r)+int64(int32(4)<<(uint(C)%32)))+aO<<3+b4*12+b5+b6+(b7+aP+b8+b9+ca+cb+cc)<<2+20) <= uint32(cd) {
		U = aP
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ce != 1 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(cf) < uint32(cg) {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ch != 1 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ck != 1 {
		T = 0
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(P) <= uint32(Q) {
		goto F
	}
	T = P - Q
f:
	bM = base.I64_extend_i32_u(ci) * base.I64_extend_i32_u(aO)
	if base.I32_wrap_i64(int64(uint64(bM)>>32)) != 0 {
		goto G
	}
	aX = base.I32_wrap_i64(bM)
H:
	if uint32(T+cj) < uint32(aX) {
		goto a
	}
e:
	Fn3176(m, l0)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	U = cr
E:
	if uint32(U) < 134217728 {
		v = U
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cs != 1 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(ct) < uint32(cu) {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cv != 1 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cy != 1 {
		X = 0
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	W = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(V) <= uint32(W) {
		goto I
	}
	X = V - W
i:
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	bN = base.I64_extend_i32_u(cw) * dh
	if base.I32_wrap_i64(int64(uint64(bN)>>32)) != 0 {
		goto J
	}
	aY = base.I32_wrap_i64(bN)
K:
	if uint32(X+cx) < uint32(aY) {
		goto a
	}
h:
	Fn3176(m, l0)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(Y) < 134217728 {
		v = Y
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(Y)
	Z = m.G1
	aZ = 16
	cz = m.G0
	g = cz - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 475994
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z + 530280
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + aZ
	a0 = m.G2
	bO = 32
	a1 = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(a0+28)<<(uint(bO)%64) | base.I64_extend_i32_u(g+a1)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(a0+a1)<<(uint(bO)%64) | base.I64_extend_i32_u(g)
	cA = m.G1
	Fn217(m, cA+3518, g+aZ, Z+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aH = u
	goto A
L:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	return
g:
	if r == 0 {
		goto M
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	a5 = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+644))
	w = a5 << (uint(a6) % 32)
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(w) <= uint32(cE-v) {
		x = v
		goto j
	}
	D = b + 116
	a7 = 4
	cF = m.G0
	p = cF - 16
	m.G0 = p
	ab = int32(int64(w) + int64(v))
	if uint32(w) <= uint32(ab) {
		goto N
	}
	a8 = 0
	Fn257(m, a8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a2 + -1
	if a2 != 1 {
		goto O
	}
	Fn1416(m, l, r)
	a = m.M
O:
	aa = m.G1
	cB = m.G0
	h = cB - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 207542
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa + 530184
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 31
	a3 = m.G2
	bP = 32
	a4 = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(a3+28)<<(uint(bP)%64) | base.I64_extend_i32_u(h+a4)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(a3+a4)<<(uint(bP)%64) | base.I64_extend_i32_u(h)
	cC = m.G1
	Fn217(m, cC+3518, h+16, aa+530248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aN)
	S = m.G1
	aU = 16
	cp = m.G0
	f = cp - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 530280
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + aU
	aV = m.G2
	bL = 32
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aV+28)<<(uint(bL)%64) | base.I64_extend_i32_u(f+aW)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aV+aW)<<(uint(bL)%64) | base.I64_extend_i32_u(f)
	cq = m.G1
	Fn217(m, cq+3518, f+aU, S+530664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aM)
	R = m.G1
	aR = 16
	cn = m.G0
	e = cn - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 475994
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R + 530280
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + aR
	aS = m.G2
	bK = 32
	aT = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aS+28)<<(uint(bK)%64) | base.I64_extend_i32_u(e+aT)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(aS+aT)<<(uint(bK)%64) | base.I64_extend_i32_u(e)
	co = m.G1
	Fn217(m, co+3518, e+aR, R+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = m.G1
	cl = m.G0
	n = cl - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 53
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aQ + 207586
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aQ + 530264
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2772(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	T = Q - P
	goto f
G:
	aX = -1
	goto H
I:
	X = W - V
	goto i
J:
	aY = -1
	goto K
c:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3 + r
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bB + 1
	if bB < 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al != c4 {
		goto k
	}
	I = b + 140
	c5 = m.G0
	q = c5 - 16
	m.G0 = q
	am = 4
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bD = bC << 1
	if uint32(am) < uint32(bD) {
		goto P
	}
	an = am
Q:
	Fn3157(m, q+am, bC, c6, an, 4, 8)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if c7 != 1 {
		goto R
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, c8, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bz = 0
	cZ = m.G1
	c0 = m.G0
	bA = 32
	o = c0 - bA
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bz
	c1 = m.G2
	bT = base.I64_extend_i32_u(c1+bA) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bT | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bT | base.I64_extend_i32_u(o+12)
	c2 = m.G1
	Fn217(m, c2+1375, o+16, cZ+526924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint32(a6&31) {
		goto S
	}
	bc = w & 3
	af = bb + x<<2
	bd = bc
T:
	*(*int32)(unsafe.Add(a, uint32(af))) = -2147483648
	be = bd + -1
	if be != 0 {
		af = af + 4
		bd = be
		goto T
	}
	bj = x + bc
U:
	F = B&268435456 | cD&a5<<27 | v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	di = *(*int64)(unsafe.Add(a, uint32(c)+608))
	dj = *(*int64)(unsafe.Add(a, uint32(c+616)))
	dk = *(*int64)(unsafe.Add(a, uint32(c+624)))
	dl = *(*int64)(unsafe.Add(a, uint32(c+632)))
	if di|dj|(dk|dl) == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+644))
	G = cM & 31
	if 27 <= uint32(G) {
		goto V
	}
	bk = int32(2) << (uint(G) % 32)
	if G == 26 {
		goto W
	}
	ag = int32(int64(bk) | int64(int32(536870912)))
	bl = 0
	y = bl
	s = bl
X:
	if s == 256 {
		goto c
	}
	bm = c + 608 + int32(uint32(s)>>3)&536870896
	dm = *(*int64)(unsafe.Add(a, uint32(bm)))
	dn = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	m.Env.X__lshrti3(m, d, dm, dn, s&127)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if cN&1 == 0 {
		goto l
	}
	if 255 < uint32(s) {
		goto c
	}
	cO = m.G0
	i = cO - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	ah = F & 134217727
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(H) <= uint32(ah) {
		goto m
	}
	bn = -1
	cP = *(*int32)(unsafe.Add(a, uint32(c)+644))
	bo = int32(int64(bn<<(uint(cP)%32)) ^ int64(bn))
	if ah&bo != 0 {
		goto m
	}
	bp = ag & 134217727
	if uint32(H) <= uint32(bp) {
		goto n
	}
	if bp&bo != 0 {
		goto n
	}
	if y&1 == 0 {
		goto Y
	}
	bq = int32(uint32(y) >> 16)
Z:
	ai = bq + ah
	if uint32(ai) < uint32(H) {
		goto aa
	}
	cR = m.G1
	Fn234(m, ai, H, cR+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	x = cL
	goto j
N:
	ac = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ba = a9 << 1
	if uint32(ab) < uint32(ba) {
		goto ac
	}
	ad = ab
ad:
	if uint32(ad) < uint32(ac) {
		goto ae
	}
	ae = ad
af:
	Fn3157(m, p+ac, a9, cG, ae, a7, a7)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cH != 1 {
		goto ag
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, cI, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ad = ba
	goto ad
ae:
	ae = ac
	goto af
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cK
	m.G0 = p + 16
	goto ab
S:
	bf = x
	E = bb + x<<2
	bg = w
ah:
	bQ = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(E))) = bQ
	*(*int64)(unsafe.Add(a, uint32(E+8))) = bQ
	bh = bf + 4
	bi = bg + -4
	if bi != 0 {
		bf = bh
		E = E + 16
		bg = bi
		goto ah
	}
	bj = bh
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(1) << (uint(G) % 32))
	ak = m.G1
	bw = 16
	cX = m.G0
	k = cX - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 475994
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak + 530280
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d + bw
	bx = m.G2
	bS = 32
	by = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(bx+28)<<(uint(bS)%64) | base.I64_extend_i32_u(k+by)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(bx+by)<<(uint(bS)%64) | base.I64_extend_i32_u(k)
	cY = m.G1
	Fn217(m, cY+3518, k+bw, ak+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(bk)
	aj = m.G1
	bt = 16
	cV = m.G0
	j = cV - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 475994
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj + 530280
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d + bt
	bu = m.G2
	bR = 32
	bv = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(bu+28)<<(uint(bR)%64) | base.I64_extend_i32_u(j+bv)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(bu+bv)<<(uint(bR)%64) | base.I64_extend_i32_u(j)
	cW = m.G1
	Fn217(m, cW+3518, j+bt, aj+530664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = y + 256
	s = s + 1
	goto X
aa:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(cU+ai<<2))) = ag
	m.G0 = i + 16
	goto l
n:
	cT = m.G2
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(cT+360)<<32 | base.I64_extend_i32_u(i+4)
	bs = m.G1
	Fn217(m, bs+3188, i+8, bs+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cS = m.G2
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(cS+360)<<32 | base.I64_extend_i32_u(i)
	br = m.G1
	Fn217(m, br+3208, i+8, br+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(y)>>8)&255)+352)))
	bq = cQ
	goto Z
k:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bE = db + al<<3
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bE))) = l
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al + bF
	Fn3178(m, b, l, r, F)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dc != bF {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH + -1
	if bH != 1 {
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	de = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Fn1416(m, dd, de)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	goto d
P:
	an = bD
	goto Q
R:
	da = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = da
	m.G0 = q + 16
	goto k
}
func Fn3180(m *base.Module, l0 int32) {
	a := m.M
	var f9, d, c, ga, gb, gc, G, b, gd, aK, an, cA, ge, H, aL, cB int32
	var aM, cC, gf, cD, aN, aO, gg, gh, gi, gj, gk, ao, cE, aP, cF, aQ int32
	var cG, cH, aR, cI, cJ, ap, cK, cL, f, e, cM, cN, aS, gl, gm, gn int32
	var gp, cO, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var aT, aU, aV, cP, gE, aW, gF, gG, gH, gI, gJ, gK, gL, aX, aY, aZ int32
	var cQ, a0, a1, gM, i, cR, cS, gN, cT, a2, gO, j, cU, cV, gP, X int32
	var cW, gQ, cX, Y, gR, aq, cY, gS, I, a3, cZ, a4, c0, gT, c1, a5 int32
	var a6, gU, gV, gW, gX, gY, Z, c2, c3, c4, c5, a7, c6, c7, c8, ar int32
	var c9, da, db, P, aa, gZ, as, a8, dc, ab, Q, dd, g0, g1, k, a9 int32
	var at, de, g2, df, dg, g3, dh, ba, g4, g5, di, g6, dj, g7, bb, g8 int32
	var l, dk, dl, g9, bc, ha, n, dm, dn, hb, hc, do, bd, hd, au, he int32
	var J, be, dp, hf, dq, bf, hg, hh, hi, hj, hk, dr, ds, dt, du, hl int32
	var hm, hn, ho, dv, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, bg, bh, bi, dw, hD, bj, hE, hF, hG, hH, hI, hJ, hK, bk int32
	var bl, bm, dx, bn, bo, hL, o, dy, dz, hM, dA, bp, hN, p, dB, dC int32
	var hO, ac, dD, hP, dE, ad, hQ, av, dF, hR, K, bq, dG, br, dH, hS int32
	var dI, bs, bt, hT, hU, hV, hW, hX, ae, dJ, dK, dL, dM, bu, dN, dO int32
	var dP, aw, dQ, dR, dS, g, dT, dU, bv, bw, dV, af, R, dW, hY, hZ int32
	var q, bx, ax, dX, h0, dY, dZ, h1, d0, by, h2, h3, d1, h4, d2, h5 int32
	var bz, h6, r, d3, d4, h7, bA, h8, s, d5, d6, h9, ia, d7, bB, ib int32
	var ay, ic, L, bC, d8, id, d9, bD, ie, ig, ih, ii, ij, ea, eb, ec int32
	var ed, ik, il, im, in, ee, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, bE, bF, bG, ef, iC, bH, iD, iE, iF, iG, iH, iI int32
	var iJ, bI, bJ, bK, eg, bL, bM, iK, t, eh, ei, iL, ej, bN, iM, u int32
	var ek, el, iN, ag, em, iO, en, ah, iP, az, eo, iQ, N, bO, ep, bP int32
	var eq, iR, er, bQ, bR, iS, iT, iU, iV, iW, ai, bS, es, et, eu, bT int32
	var ev, ew, ex, aA, ey, ez, eA, h, iX, aB, eB, aC, eC, aj, S, eD int32
	var iY, iZ, v, bU, aD, eE, i0, eF, eG, i1, eH, bV, i2, i3, eI, i4 int32
	var eJ, i5, bW, i6, w, eK, eL, i7, bX, i8, x, eM, eN, i9, ja, eO int32
	var bY, jb, aE, jc, O, bZ, eP, jd, eQ, b0, je, jf, jg, jh, ji, eR int32
	var eS, eT, eU, b1, eV, eW, eX, T, eY, D, aF, b2, eZ, b3, ak, e0 int32
	var e1, e2, e3, jj, e4, e5, E, aG, b4, e6, b5, al, e7, e8, e9, fa int32
	var jk, fb, fc, F, b6, b7, fd, b8, am, fe, ff, fg, fh, jl, fi, jm int32
	var b9, ca, cb, cc, cd, ce, jn, y, cf, aH, fj, jo, fk, fl, jp, fm int32
	var cg, jq, jr, fn, js, fo, jt, ju, ch, ci, cj, ck, cl, cm, jv, z int32
	var cn, aI, fp, jw, fq, fr, jx, fs, co, jy, jz, ft, jA, fu, jB, jC int32
	var cp, cq, cr, cs, ct, cu, cv, cw, jD, A, aJ, fv, jE, fw, fx, jF int32
	var fy, cx, jG, jH, fz, jI, fA, jJ, jK, fB, jL, U, jM, fC, cy, jN int32
	var B, fD, fE, jO, jP, fF, jQ, V, jR, fG, cz, jS, C, fH, fI, jT int32
	var jU, fJ, jV, W, jW, fK int32
	var fL, fM, jX, fN, fO, fP, fQ, jY, jZ, j0, j1, j2, j3, fR, fS, fT int64
	var j4, fU, fV, fW, fX, j5, j6, j7, j8, j9, ka, fY, fZ, f0, kb, f1 int64
	var f2, f3, f4, kc, kd, ke, kf, kg, kh, f5, f6, f7, f8 int64
	f9 = m.G0
	d = f9 - 96
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+89)))
	if ga != 1 {
		G = 12
		goto V
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+640))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+348))
	G = gc*6 + 12
V:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(G) <= uint32(gd-aK) {
		ao = aK
		goto j
	}
	an = b + 128
	cA = 4
	ge = m.G0
	H = ge - 16
	m.G0 = H
	aL = G + aK
	if uint32(G) <= uint32(aL) {
		goto W
	}
	cB = 0
	Fn257(m, cB, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aP = G & 3
	if aP == 0 {
		cH = G
		aR = ao
		goto X
	}
	cF = aP
	aQ = cE + ao<<2
Y:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = -2147483648
	cG = cF + -1
	if cG != 0 {
		cF = cG
		aQ = aQ + 4
		goto Y
	}
	cH = G & -4
	aR = ao + aP
X:
	cI = cH
	cJ = aR
	ap = cE + aR<<2
Z:
	fL = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(ap))) = fL
	*(*int64)(unsafe.Add(a, uint32(ap+8))) = fL
	cK = cJ + 4
	cL = cI + -4
	if cL != 0 {
		cI = cL
		cJ = cK
		ap = ap + 16
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	Fn3183(m, d+56)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cM + 1
	if cM < 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aS = f + 20
	gl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+644))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if uint32(int32(int64(cN<<3+aS+gl*12+gm+gn+(gp+cO+gq+gr+gs+gt+gu)<<2)+int64(int32(4)<<(uint(gv)%32)))) <= uint32(gw) {
		aW = cO
		goto aa
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if gx != 1 {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(gy) < uint32(gz) {
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if gA != 1 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gD != 1 {
		aV = 0
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(aT) <= uint32(aU) {
		goto ab
	}
	aV = aT - aU
l:
	fM = base.I64_extend_i32_u(gB) * base.I64_extend_i32_u(cN)
	if base.I32_wrap_i64(int64(uint64(fM)>>32)) != 0 {
		goto ac
	}
	cP = base.I32_wrap_i64(fM)
ad:
	if uint32(aV+gC) < uint32(cP) {
		goto b
	}
k:
	Fn3176(m, l0)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aW = gE
aa:
	if uint32(aW) < 134217728 {
		X = aW
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if gF != 1 {
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(gG) < uint32(gH) {
		goto n
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if gI != 1 {
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gL != 1 {
		aZ = 0
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(aX) <= uint32(aY) {
		goto ae
	}
	aZ = aX - aY
o:
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	fN = base.I64_extend_i32_u(gJ) * jX
	if base.I32_wrap_i64(int64(uint64(fN)>>32)) != 0 {
		goto af
	}
	cQ = base.I32_wrap_i64(fN)
ag:
	if uint32(aZ+gK) < uint32(cQ) {
		goto b
	}
n:
	Fn3176(m, l0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(a0) < 134217728 {
		X = a0
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(a0)
	a1 = m.G1
	gM = m.G0
	i = gM - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 475994
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1 + 530280
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 80
	cR = m.G2
	fO = 32
	cS = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(cR+28)<<(uint(fO)%64) | base.I64_extend_i32_u(i+cS)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(cR+cS)<<(uint(fO)%64) | base.I64_extend_i32_u(i)
	gN = m.G1
	Fn217(m, gN+3518, i+16, a1+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ao = gk
	goto j
W:
	aM = 4
	cC = *(*int32)(unsafe.Add(a, uint32(an)))
	gf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cD = cC << 1
	if uint32(aL) < uint32(cD) {
		goto ai
	}
	aN = aL
aj:
	if uint32(aN) < uint32(aM) {
		goto ak
	}
	aO = aN
al:
	Fn3157(m, H+aM, cC, gf, aO, cA, cA)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if gg != 1 {
		goto am
	}
	gh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, gh, gi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aN = cD
	goto aj
ak:
	aO = aM
	goto al
am:
	gj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = aO
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = gj
	m.G0 = H + 16
	goto ah
a:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+644))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	cX = 1
	Y = cX << (uint(cW) % 32)
	gR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(Y) <= uint32(gR-X) {
		Z = X
		goto p
	}
	aq = b + 116
	cY = 4
	gS = m.G0
	I = gS - 16
	m.G0 = I
	a3 = int32(int64(Y) + int64(X))
	if uint32(Y) <= uint32(a3) {
		goto an
	}
	cZ = 0
	Fn257(m, cZ, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cT + -1
	if cT != 1 {
		goto ao
	}
	Fn1416(m, e, f)
	a = m.M
ao:
	a2 = m.G1
	gO = m.G0
	j = gO - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = a2 + 475994
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2 + 530184
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d + 95
	cU = m.G2
	fP = 32
	cV = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(cU+28)<<(uint(fP)%64) | base.I64_extend_i32_u(j+cV)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(cU+cV)<<(uint(fP)%64) | base.I64_extend_i32_u(j)
	gP = m.G1
	Fn217(m, gP+3518, j+16, a2+530232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aV = aU - aT
	goto l
ac:
	cP = -1
	goto ad
ae:
	aZ = aY - aX
	goto o
af:
	cQ = -1
	goto ag
p:
	if gQ&cX != 0 {
		goto ap
	}
	c2 = -2147483648
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint32(cW&31) {
		goto ar
	}
	c4 = Y & 3
	c5 = c4
	a7 = c3 + Z<<2
as:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -2147483648
	c6 = c5 + -1
	if c6 != 0 {
		c5 = c6
		a7 = a7 + 4
		goto as
	}
	db = Z + c4
at:
	P = c2 | X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = db
	aa = c + 608
	jY = *(*int64)(unsafe.Add(a, uint32(c)+608))
	jZ = *(*int64)(unsafe.Add(a, uint32(c+616)))
	j0 = *(*int64)(unsafe.Add(a, uint32(c+624)))
	j1 = *(*int64)(unsafe.Add(a, uint32(c+632)))
	if jY|jZ|(j0|j1) == 0 {
		goto c
	}
	if P == -2147483648 {
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+644))
	as = gZ & 31
	if 27 <= uint32(as) {
		goto au
	}
	if as == 26 {
		goto av
	}
	a8 = int32(int64(int32(2)<<(uint(as)%32)) + int64(int32(536870912)))
	dc = 0
	ab = dc
	Q = dc
aw:
	if Q == 256 {
		goto c
	}
	dd = aa + int32(uint32(Q)>>3)&536870896
	j2 = *(*int64)(unsafe.Add(a, uint32(dd)))
	j3 = *(*int64)(unsafe.Add(a, uint32(dd)+8))
	m.Env.X__lshrti3(m, d+32, j2, j3, Q&127)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if g0&1 == 0 {
		goto q
	}
	if 255 < uint32(Q) {
		goto c
	}
	g1 = m.G0
	k = g1 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	a9 = P & 134217727
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(at) <= uint32(a9) {
		goto r
	}
	de = -1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+644))
	df = int32(int64(de<<(uint(g2)%32)) ^ int64(de))
	if a9&df != 0 {
		goto r
	}
	dg = a8 & 134217727
	if uint32(at) <= uint32(dg) {
		goto s
	}
	if dg&df != 0 {
		goto s
	}
	if ab&1 == 0 {
		goto ax
	}
	dh = int32(uint32(ab) >> 16)
ay:
	ba = dh + a9
	if uint32(ba) < uint32(at) {
		goto az
	}
	g4 = m.G1
	Fn234(m, ba, at, g4+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Z = gY
	goto p
an:
	a4 = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	gT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c1 = c0 << 1
	if uint32(a3) < uint32(c1) {
		goto aB
	}
	a5 = a3
aC:
	if uint32(a5) < uint32(a4) {
		goto aD
	}
	a6 = a5
aE:
	Fn3157(m, I+a4, c0, gT, a6, cY, cY)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if gU != 1 {
		goto aF
	}
	gV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, gV, gW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a5 = c1
	goto aC
aD:
	a6 = a4
	goto aE
aF:
	gX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = gX
	m.G0 = I + 16
	goto aA
ap:
	c2 = -2013265920
	goto aq
ar:
	c7 = Y
	c8 = Z
	ar = c3 + Z<<2
aG:
	fQ = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(ar))) = fQ
	*(*int64)(unsafe.Add(a, uint32(ar+8))) = fQ
	c9 = c8 + 4
	da = c7 + -4
	if da != 0 {
		c7 = da
		c8 = c9
		ar = ar + 16
		goto aG
	}
	db = c9
	goto at
c:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hc + f
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = do + 1
	if do < 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bd != hd {
		goto t
	}
	au = b + 140
	he = m.G0
	J = he - 16
	m.G0 = J
	be = 4
	dp = *(*int32)(unsafe.Add(a, uint32(au)))
	hf = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dq = dp << 1
	if uint32(be) < uint32(dq) {
		goto aH
	}
	bf = be
aI:
	Fn3157(m, J+be, dp, hf, bf, 4, 8)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hg != 1 {
		goto aJ
	}
	hh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, hh, hi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(int32(1) << (uint(as) % 32))
	bc = m.G1
	ha = m.G0
	n = ha - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 475994
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bc + 530280
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d + 80
	dm = m.G2
	fS = 32
	dn = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(dm+28)<<(uint(fS)%64) | base.I64_extend_i32_u(n+dn)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(dm+dn)<<(uint(fS)%64) | base.I64_extend_i32_u(n)
	hb = m.G1
	Fn217(m, hb+3518, n+16, bc+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 134217728
	bb = m.G1
	g8 = m.G0
	l = g8 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 475994
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb + 530280
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d + 80
	dk = m.G2
	fR = 32
	dl = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(dk+28)<<(uint(fR)%64) | base.I64_extend_i32_u(l+dl)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(dk+dl)<<(uint(fR)%64) | base.I64_extend_i32_u(l)
	g9 = m.G1
	Fn217(m, g9+3518, l+16, bb+530664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = ab + 256
	Q = Q + 1
	goto aw
az:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(g7+ba<<2))) = a8
	m.G0 = k + 16
	goto q
s:
	g6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(g6+360)<<32 | base.I64_extend_i32_u(k+4)
	dj = m.G1
	Fn217(m, dj+3188, k+8, dj+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(g5+360)<<32 | base.I64_extend_i32_u(k)
	di = m.G1
	Fn217(m, di+3208, k+8, di+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>8)&255)+352)))
	dh = g3
	goto ay
t:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dr = hk + bd<<3
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(dr))) = e
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd + ds
	Fn3178(m, b, e, f, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = P
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dt + ds
	if dt < 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+644))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if uint32(int32(int64(du<<3+aS+hl*12+hm+hn+(ho+dv+hp+hq+hr+hs+ht)<<2)+int64(int32(4)<<(uint(hu)%32)))) <= uint32(hv) {
		bj = dv
		goto aK
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if hw != 1 {
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(hx) < uint32(hy) {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if hz != 1 {
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hC != 1 {
		bi = 0
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(bg) <= uint32(bh) {
		goto aL
	}
	bi = bg - bh
v:
	fT = base.I64_extend_i32_u(hA) * base.I64_extend_i32_u(du)
	if base.I32_wrap_i64(int64(uint64(fT)>>32)) != 0 {
		goto aM
	}
	dw = base.I32_wrap_i64(fT)
aN:
	if uint32(bi+hB) < uint32(dw) {
		goto d
	}
u:
	Fn3176(m, l0)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = hD
aK:
	if uint32(bj) < 134217728 {
		ac = bj
		goto w
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if hE != 1 {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(hF) < uint32(hG) {
		goto x
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if hH != 1 {
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hK != 1 {
		bm = 0
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(bk) <= uint32(bl) {
		goto aO
	}
	bm = bk - bl
y:
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	fU = base.I64_extend_i32_u(hI) * j4
	if base.I32_wrap_i64(int64(uint64(fU)>>32)) != 0 {
		goto aP
	}
	dx = base.I32_wrap_i64(fU)
aQ:
	if uint32(bm+hJ) < uint32(dx) {
		goto d
	}
x:
	Fn3176(m, l0)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bn) < 134217728 {
		ac = bn
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(bn)
	bo = m.G1
	hL = m.G0
	o = hL - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 475994
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bo + 530280
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d + 80
	dy = m.G2
	fV = 32
	dz = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(dy+28)<<(uint(fV)%64) | base.I64_extend_i32_u(o+dz)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(dy+dz)<<(uint(fV)%64) | base.I64_extend_i32_u(o)
	hM = m.G1
	Fn217(m, hM+3518, o+16, bo+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	goto t
aH:
	bf = dq
	goto aI
aJ:
	hj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = hj
	m.G0 = J + 16
	goto aR
w:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+644))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	dE = 1
	ad = dE << (uint(dD) % 32)
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(ad) <= uint32(hQ-ac) {
		ae = ac
		goto z
	}
	av = b + 116
	dF = 4
	hR = m.G0
	K = hR - 16
	m.G0 = K
	bq = int32(int64(ad) + int64(ac))
	if uint32(ad) <= uint32(bq) {
		goto aS
	}
	dG = 0
	Fn257(m, dG, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dA + -1
	if dA != 1 {
		goto aT
	}
	Fn1416(m, e, f)
	a = m.M
aT:
	bp = m.G1
	hN = m.G0
	p = hN - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 475994
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bp + 530184
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d + 95
	dB = m.G2
	fW = 32
	dC = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(dB+28)<<(uint(fW)%64) | base.I64_extend_i32_u(p+dC)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(dB+dC)<<(uint(fW)%64) | base.I64_extend_i32_u(p)
	hO = m.G1
	Fn217(m, hO+3518, p+16, bp+530216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bi = bh - bg
	goto v
aM:
	dw = -1
	goto aN
aO:
	bm = bl - bk
	goto y
aP:
	dx = -1
	goto aQ
z:
	if hP&dE != 0 {
		goto aU
	}
	dJ = 1073741824
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint32(dD&31) {
		goto aW
	}
	dL = ad & 3
	dM = dL
	bu = dK + ae<<2
aX:
	*(*int32)(unsafe.Add(a, uint32(bu))) = -2147483648
	dN = dM + -1
	if dN != 0 {
		dM = dN
		bu = bu + 4
		goto aX
	}
	dS = ae + dL
aY:
	g = dJ | ac
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dS
	j5 = *(*int64)(unsafe.Add(a, uint32(aa)))
	j6 = *(*int64)(unsafe.Add(a, uint32(c+616)))
	j7 = *(*int64)(unsafe.Add(a, uint32(c+624)))
	j8 = *(*int64)(unsafe.Add(a, uint32(c+632)))
	if j5|j6|(j7|j8) == 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+644))
	dU = int32(1) << (uint(dT) % 32)
	bv = dT & 31
	if 27 <= uint32(bv) {
		goto aZ
	}
	if g == int32(int64(dU)|int64(int32(1073741824))) {
		goto e
	}
	if bv == 26 {
		goto a0
	}
	bw = int32(int64(int32(2)<<(uint(bv)%32)) + int64(int32(536870912)))
	dV = 0
	af = dV
	R = dV
a1:
	if R == 256 {
		goto e
	}
	dW = aa + int32(uint32(R)>>3)&536870896
	j9 = *(*int64)(unsafe.Add(a, uint32(dW)))
	ka = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	m.Env.X__lshrti3(m, d+16, j9, ka, R&127)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hY&1 == 0 {
		goto A
	}
	if 255 < uint32(R) {
		goto e
	}
	hZ = m.G0
	q = hZ - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	bx = g & 134217727
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(ax) <= uint32(bx) {
		goto B
	}
	dX = -1
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+644))
	dY = int32(int64(dX<<(uint(h0)%32)) ^ int64(dX))
	if bx&dY != 0 {
		goto B
	}
	dZ = bw & 134217727
	if uint32(ax) <= uint32(dZ) {
		goto C
	}
	if dZ&dY != 0 {
		goto C
	}
	if af&1 == 0 {
		goto a2
	}
	d0 = int32(uint32(af) >> 16)
a3:
	by = d0 + bx
	if uint32(by) < uint32(ax) {
		goto a4
	}
	h2 = m.G1
	Fn234(m, by, ax, h2+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ae = hX
	goto z
aS:
	br = 4
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	hS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dI = dH << 1
	if uint32(bq) < uint32(dI) {
		goto a6
	}
	bs = bq
a7:
	if uint32(bs) < uint32(br) {
		goto a8
	}
	bt = bs
a9:
	Fn3157(m, K+br, dH, hS, bt, dF, dF)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if hT != 1 {
		goto ba
	}
	hU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, hU, hV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bs = dI
	goto a7
a8:
	bt = br
	goto a9
ba:
	hW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = bt
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hW
	m.G0 = K + 16
	goto a5
aU:
	dJ = 1207959552
	goto aV
aW:
	dO = ad
	dP = ae
	aw = dK + ae<<2
bb:
	fX = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(aw))) = fX
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = fX
	dQ = dP + 4
	dR = dO + -4
	if dR != 0 {
		dO = dR
		dP = dQ
		aw = aw + 16
		goto bb
	}
	dS = dQ
	goto aY
e:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ia + f
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
	if d7 < 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bB != ib {
		goto D
	}
	ay = b + 140
	ic = m.G0
	L = ic - 16
	m.G0 = L
	bC = 4
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	id = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d9 = d8 << 1
	if uint32(bC) < uint32(d9) {
		goto bc
	}
	bD = bC
bd:
	Fn3157(m, L+bC, d8, id, bD, 4, 8)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ie != 1 {
		goto be
	}
	ig = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, ig, ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(dU)
	bA = m.G1
	h8 = m.G0
	s = h8 - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(s))) = bA + 475994
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bA + 530280
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d + 80
	d5 = m.G2
	fZ = 32
	d6 = 8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(d5+28)<<(uint(fZ)%64) | base.I64_extend_i32_u(s+d6)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(d5+d6)<<(uint(fZ)%64) | base.I64_extend_i32_u(s)
	h9 = m.G1
	Fn217(m, h9+3518, s+16, bA+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 134217728
	bz = m.G1
	h6 = m.G0
	r = h6 - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(r))) = bz + 475994
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bz + 530280
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d + 80
	d3 = m.G2
	fY = 32
	d4 = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(d3+28)<<(uint(fY)%64) | base.I64_extend_i32_u(r+d4)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(d3+d4)<<(uint(fY)%64) | base.I64_extend_i32_u(r)
	h7 = m.G1
	Fn217(m, h7+3518, r+16, bz+530664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	af = af + 256
	R = R + 1
	goto a1
a4:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(h5+by<<2))) = bw
	m.G0 = q + 16
	goto A
C:
	h4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(h4+360)<<32 | base.I64_extend_i32_u(q+4)
	d2 = m.G1
	Fn217(m, d2+3188, q+8, d2+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	h3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(h3+360)<<32 | base.I64_extend_i32_u(q)
	d1 = m.G1
	Fn217(m, d1+3208, q+8, d1+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(af)>>8)&255)+352)))
	d0 = h1
	goto a3
D:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ea = ij + bB<<3
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ea))) = e
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB + eb
	Fn3178(m, b, e, f, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ec + eb
	if ec < 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+12))
	il = *(*int32)(unsafe.Add(a, uint32(b)+164))
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	in = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+124))
	io = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+96))
	is = *(*int32)(unsafe.Add(a, uint32(b)+152))
	it = *(*int32)(unsafe.Add(a, uint32(c)+644))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if uint32(int32(int64(ed<<3+aS+ik*12+il+im+(in+ee+io+ip+iq+ir+is)<<2)+int64(int32(4)<<(uint(it)%32)))) <= uint32(iu) {
		bH = ee
		goto bf
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if iv != 1 {
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(iw) < uint32(ix) {
		goto E
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if iy != 1 {
		goto f
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if iB != 1 {
		bG = 0
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(bE) <= uint32(bF) {
		goto bg
	}
	bG = bE - bF
F:
	f0 = base.I64_extend_i32_u(iz) * base.I64_extend_i32_u(ed)
	if base.I32_wrap_i64(int64(uint64(f0)>>32)) != 0 {
		goto bh
	}
	ef = base.I32_wrap_i64(f0)
bi:
	if uint32(bG+iA) < uint32(ef) {
		goto f
	}
E:
	Fn3176(m, l0)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bH = iC
bf:
	if uint32(bH) < 134217728 {
		ag = bH
		goto G
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if iD != 1 {
		goto H
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(iE) < uint32(iF) {
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if iG != 1 {
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if iJ != 1 {
		bK = 0
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(bI) <= uint32(bJ) {
		goto bj
	}
	bK = bI - bJ
I:
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	f1 = base.I64_extend_i32_u(iH) * kb
	if base.I32_wrap_i64(int64(uint64(f1)>>32)) != 0 {
		goto bk
	}
	eg = base.I32_wrap_i64(f1)
bl:
	if uint32(bK+iI) < uint32(eg) {
		goto f
	}
H:
	Fn3176(m, l0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bL) < 134217728 {
		ag = bL
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(bL)
	bM = m.G1
	iK = m.G0
	t = iK - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(t))) = bM + 475994
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bM + 530280
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d + 80
	eh = m.G2
	f2 = 32
	ei = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(eh+28)<<(uint(f2)%64) | base.I64_extend_i32_u(t+ei)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(eh+ei)<<(uint(f2)%64) | base.I64_extend_i32_u(t)
	iL = m.G1
	Fn217(m, iL+3518, t+16, bM+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	goto D
bc:
	bD = d9
	goto bd
be:
	ii = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ii
	m.G0 = L + 16
	goto bm
G:
	em = *(*int32)(unsafe.Add(a, uint32(c)+644))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	en = 1
	ah = en << (uint(em) % 32)
	iP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(ah) <= uint32(iP-ag) {
		ai = ag
		goto J
	}
	az = b + 116
	eo = 4
	iQ = m.G0
	N = iQ - 16
	m.G0 = N
	bO = int32(int64(ah) + int64(ag))
	if uint32(ah) <= uint32(bO) {
		goto bn
	}
	ep = 0
	Fn257(m, ep, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + -1
	if ej != 1 {
		goto bo
	}
	Fn1416(m, e, f)
	a = m.M
bo:
	bN = m.G1
	iM = m.G0
	u = iM - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = bN + 475994
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bN + 530184
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d + 95
	ek = m.G2
	f3 = 32
	el = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(ek+28)<<(uint(f3)%64) | base.I64_extend_i32_u(u+el)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(ek+el)<<(uint(f3)%64) | base.I64_extend_i32_u(u)
	iN = m.G1
	Fn217(m, iN+3518, u+16, bN+530200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bG = bF - bE
	goto F
bh:
	ef = -1
	goto bi
bj:
	bK = bJ - bI
	goto I
bk:
	eg = -1
	goto bl
J:
	if iO&en != 0 {
		goto bp
	}
	bS = 536870912
bq:
	es = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint32(em&31) {
		goto br
	}
	et = ah & 3
	eu = et
	bT = es + ai<<2
bs:
	*(*int32)(unsafe.Add(a, uint32(bT))) = -2147483648
	ev = eu + -1
	if ev != 0 {
		eu = ev
		bT = bT + 4
		goto bs
	}
	eA = ai + et
bt:
	h = bS | ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eA
	kc = *(*int64)(unsafe.Add(a, uint32(aa)))
	kd = *(*int64)(unsafe.Add(a, uint32(c+616)))
	ke = *(*int64)(unsafe.Add(a, uint32(c+624)))
	kf = *(*int64)(unsafe.Add(a, uint32(c+632)))
	if kc|kd|(ke|kf) == 0 {
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+644))
	aB = iX & 31
	if 27 <= uint32(aB) {
		goto bu
	}
	eB = int32(2) << (uint(aB) % 32)
	if aB == 26 {
		goto bv
	}
	aC = int32(int64(eB) | int64(int32(536870912)))
	if h == aC {
		goto g
	}
	eC = 0
	aj = eC
	S = eC
bw:
	if S == 256 {
		goto g
	}
	eD = aa + int32(uint32(S)>>3)&536870896
	kg = *(*int64)(unsafe.Add(a, uint32(eD)))
	kh = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	m.Env.X__lshrti3(m, d, kg, kh, S&127)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if iY&1 == 0 {
		goto K
	}
	if 255 < uint32(S) {
		goto g
	}
	iZ = m.G0
	v = iZ - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	bU = h & 134217727
	aD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aD) <= uint32(bU) {
		goto L
	}
	eE = -1
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+644))
	eF = int32(int64(eE<<(uint(i0)%32)) ^ int64(eE))
	if bU&eF != 0 {
		goto L
	}
	eG = aC & 134217727
	if uint32(aD) <= uint32(eG) {
		goto M
	}
	if eG&eF != 0 {
		goto M
	}
	if aj&1 == 0 {
		goto bx
	}
	eH = int32(uint32(aj) >> 16)
by:
	bV = eH + bU
	if uint32(bV) < uint32(aD) {
		goto bz
	}
	i2 = m.G1
	Fn234(m, bV, aD, i2+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ai = iW
	goto J
bn:
	bP = 4
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	iR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	er = eq << 1
	if uint32(bO) < uint32(er) {
		goto bB
	}
	bQ = bO
bC:
	if uint32(bQ) < uint32(bP) {
		goto bD
	}
	bR = bQ
bE:
	Fn3157(m, N+bP, eq, iR, bR, eo, eo)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if iS != 1 {
		goto bF
	}
	iT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, iT, iU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bQ = er
	goto bC
bD:
	bR = bP
	goto bE
bF:
	iV = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = bR
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = iV
	m.G0 = N + 16
	goto bA
bp:
	bS = 671088640
	goto bq
br:
	ew = ah
	ex = ai
	aA = es + ai<<2
bG:
	f4 = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(aA))) = f4
	*(*int64)(unsafe.Add(a, uint32(aA+8))) = f4
	ey = ex + 4
	ez = ew + -4
	if ez != 0 {
		ew = ez
		ex = ey
		aA = aA + 16
		goto bG
	}
	eA = ey
	goto bt
g:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ja + f
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eO + 1
	if eO < 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY != jb {
		goto N
	}
	aE = b + 140
	jc = m.G0
	O = jc - 16
	m.G0 = O
	bZ = 4
	eP = *(*int32)(unsafe.Add(a, uint32(aE)))
	jd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eQ = eP << 1
	if uint32(bZ) < uint32(eQ) {
		goto bH
	}
	b0 = bZ
bI:
	Fn3157(m, O+bZ, eP, jd, b0, 4, 8)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if je != 1 {
		goto bJ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, jf, jg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(int32(1) << (uint(aB) % 32))
	bX = m.G1
	i8 = m.G0
	x = i8 - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(x))) = bX + 475994
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bX + 530280
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d + 80
	eM = m.G2
	f6 = 32
	eN = 8
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(eM+28)<<(uint(f6)%64) | base.I64_extend_i32_u(x+eN)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(eM+eN)<<(uint(f6)%64) | base.I64_extend_i32_u(x)
	i9 = m.G1
	Fn217(m, i9+3518, x+16, bX+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(eB)
	bW = m.G1
	i6 = m.G0
	w = i6 - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(w))) = bW + 475994
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bW + 530280
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d + 80
	eK = m.G2
	f5 = 32
	eL = 8
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(eK+28)<<(uint(f5)%64) | base.I64_extend_i32_u(w+eL)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(eK+eL)<<(uint(f5)%64) | base.I64_extend_i32_u(w)
	i7 = m.G1
	Fn217(m, i7+3518, w+16, bW+530664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aj = aj + 256
	S = S + 1
	goto bw
bz:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(i5+bV<<2))) = aC
	m.G0 = v + 16
	goto K
M:
	i4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(i4+360)<<32 | base.I64_extend_i32_u(v+4)
	eJ = m.G1
	Fn217(m, eJ+3188, v+8, eJ+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	i3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(i3+360)<<32 | base.I64_extend_i32_u(v)
	eI = m.G1
	Fn217(m, eI+3208, v+8, eI+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>8)&255)+352)))
	eH = i1
	goto by
N:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eR = ji + bY<<3
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(eR))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY + 1
	Fn3178(m, b, e, f, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h
	eS = -2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eS
	if P != eS {
		goto bK
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+644))
	eU = int32(1) << (uint(eT) % 32)
	b1 = eT & 31
	if 27 <= uint32(b1) {
		goto bL
	}
	eV = int32(int64(eU) | int64(int32(1073741824)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eV
	if g != eV {
		goto bM
	}
	eW = int32(2) << (uint(b1) % 32)
	if b1 == 26 {
		goto bN
	}
	eX = int32(int64(eW) | int64(int32(536870912)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eX
	if h != eX {
		goto bO
	}
	T = c + 352
	eY = 0
	D = eY
	aF = bS
	b2 = eY
bP:
	if b2&1 == 0 {
		goto bQ
	}
	eZ = 256
	if uint32(eZ) < uint32(D) {
		goto bR
	}
	b3 = eZ
bS:
	ak = D
bT:
	if b3 != ak {
		goto bU
	}
	e4 = b3
bV:
	if e4 != -1 {
		goto bW
	}
	e5 = 0
	E = e5
	aG = aF
	b4 = e5
bX:
	if b4&1 == 0 {
		goto bY
	}
	e6 = 256
	if uint32(e6) < uint32(E) {
		goto bZ
	}
	b5 = e6
b0:
	al = E
b1:
	if b5 != al {
		goto b2
	}
	fb = b5
b3:
	if fb != -1 {
		goto b4
	}
	fc = 0
	F = fc
	b6 = aG
	b7 = fc
b5:
	if b7&1 == 0 {
		goto b6
	}
	fd = 256
	if uint32(fd) < uint32(F) {
		goto b7
	}
	b8 = fd
b8:
	am = F
b9:
	if b8 != am {
		goto ca
	}
	fi = b8
cb:
	if fi == -1 {
		goto cc
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	b9 = -1
	ca = 1
	cb = jm<<8 + 256
	cc = b6
	cd = b7
O:
	ce = cb<<8 | ca
	jn = m.G0
	y = jn - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	cf = h & 134217727
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aH) <= uint32(cf) {
		goto P
	}
	fj = -1
	jo = *(*int32)(unsafe.Add(a, uint32(c)+644))
	fk = int32(int64(fj<<(uint(jo)%32)) ^ int64(fj))
	if cf&fk != 0 {
		goto P
	}
	fl = h & 134217727
	if uint32(aH) <= uint32(fl) {
		goto Q
	}
	if fl&fk != 0 {
		goto Q
	}
	if ce&1 == 0 {
		goto cd
	}
	fm = int32(uint32(ce) >> 16)
ce:
	cg = fm + cf
	if uint32(cg) < uint32(aH) {
		goto cf
	}
	jq = m.G1
	Fn234(m, cg, aH, jq+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	goto N
bH:
	b0 = eQ
	goto bI
bJ:
	jh = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = jh
	m.G0 = O + 16
	goto cg
bK:
	jU = m.G1
	fJ = 0
	jV = m.G0
	W = jV - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d + 80
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d + 68
	jW = m.G1
	fK = jW + 527608
	Fn784(m, fJ, W+8, fK, W+12, fK, fJ, W, jU+530136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(eU)
	cz = m.G1
	jS = m.G0
	C = jS - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(C))) = cz + 475994
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cz + 530280
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d + 80
	fH = m.G2
	f8 = 32
	fI = 8
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(fH+28)<<(uint(f8)%64) | base.I64_extend_i32_u(C+fI)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(fH+fI)<<(uint(f8)%64) | base.I64_extend_i32_u(C)
	jT = m.G1
	Fn217(m, jT+3518, C+16, cz+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	jP = m.G1
	fF = 0
	jQ = m.G0
	V = jQ - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d + 80
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = d + 72
	jR = m.G1
	fG = jR + 527608
	Fn784(m, fF, V+8, fG, V+12, fG, fF, V, jP+530152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(eW)
	cy = m.G1
	jN = m.G0
	B = jN - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(B))) = cy + 475994
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cy + 530280
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d + 80
	fD = m.G2
	f7 = 32
	fE = 8
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = base.I64_extend_i32_u(fD+28)<<(uint(f7)%64) | base.I64_extend_i32_u(B+fE)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(fD+fE)<<(uint(f7)%64) | base.I64_extend_i32_u(B)
	jO = m.G1
	Fn217(m, jO+3518, B+16, cy+530664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	jK = m.G1
	fB = 0
	jL = m.G0
	U = jL - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = d + 80
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d + 76
	jM = m.G1
	fC = jM + 527608
	Fn784(m, fB, U+8, fC, U+12, fC, fB, U, jK+530168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cu = -2147483648
	cv = cr<<8 | cp
	cw = 0
	jD = m.G0
	A = jD - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aJ) <= uint32(cw) {
		goto R
	}
	fv = -1
	jE = *(*int32)(unsafe.Add(a, uint32(c)+644))
	fw = int32(int64(fv<<(uint(jE)%32)) ^ int64(fv))
	if cw&fw != 0 {
		goto R
	}
	fx = 0
	if uint32(aJ) <= uint32(fx) {
		goto S
	}
	if fx&fw != 0 {
		goto S
	}
	if cv&1 == 0 {
		goto ch
	}
	fy = int32(uint32(cv) >> 16)
ci:
	cx = fy + cw
	if uint32(cx) < uint32(aJ) {
		goto cj
	}
	jG = m.G1
	Fn234(m, cx, aJ, jG+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if 255 < uint32(D) {
		e4 = D
		goto bV
	}
	e3 = 1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(T+D))))
	cp = 0
	cq = D + e3
	cr = D
	cs = jj
	ct = e3
	goto h
bR:
	b3 = D
	goto bS
ck:
	e2 = 0
	cp = e2
	cq = e0
	cr = ak + e2
	cs = e1
	ct = 1
	goto h
bU:
	e0 = ak + 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+ak))))
	if aF&255 == e1 {
		ak = e0
		goto bT
	}
	goto ck
bW:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	cp = 1
	cq = -1
	cr = jC<<8 + 256
	cs = aF
	ct = b2
	goto h
i:
	cm = cj<<8 | ch
	jv = m.G0
	z = jv - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	cn = g & 134217727
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aI) <= uint32(cn) {
		goto T
	}
	fp = -1
	jw = *(*int32)(unsafe.Add(a, uint32(c)+644))
	fq = int32(int64(fp<<(uint(jw)%32)) ^ int64(fp))
	if cn&fq != 0 {
		goto T
	}
	fr = g & 134217727
	if uint32(aI) <= uint32(fr) {
		goto U
	}
	if fr&fq != 0 {
		goto U
	}
	if cm&1 == 0 {
		goto cl
	}
	fs = int32(uint32(cm) >> 16)
cm:
	co = fs + cn
	if uint32(co) < uint32(aI) {
		goto cn
	}
	jy = m.G1
	Fn234(m, co, aI, jy+530360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	if 255 < uint32(E) {
		fb = E
		goto b3
	}
	fa = 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(T+E))))
	ch = 0
	ci = E + fa
	cj = E
	ck = jk
	cl = fa
	goto i
bZ:
	b5 = E
	goto b0
co:
	e9 = 0
	ch = e9
	ci = e7
	cj = al + e9
	ck = e8
	cl = 1
	goto i
b2:
	e7 = al + 1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+al))))
	if aG&255 == e8 {
		al = e7
		goto b1
	}
	goto co
b4:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	ch = 1
	ci = -1
	cj = ju<<8 + 256
	ck = aG
	cl = b4
	goto i
cc:
	Fn3178(m, b, e, f, g)
	a = m.M
	m.G0 = d + 96
	return
b6:
	if 255 < uint32(F) {
		fi = F
		goto cb
	}
	fh = 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(T+F))))
	b9 = F + fh
	ca = 0
	cb = F
	cc = jl
	cd = fh
	goto O
b7:
	b8 = F
	goto b8
cp:
	fg = 0
	b9 = fe
	ca = fg
	cb = am + fg
	cc = ff
	cd = 1
	goto O
ca:
	fe = am + 1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(T+am))))
	if b6&255 == ff {
		am = fe
		goto b9
	}
	goto cp
cq:
	F = b9
	b6 = cc
	b7 = cd
	goto b5
cf:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(jt+cg<<2))) = h
	m.G0 = y + 16
	goto cq
Q:
	js = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(js+360)<<32 | base.I64_extend_i32_u(y+4)
	fo = m.G1
	Fn217(m, fo+3188, y+8, fo+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	jr = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(jr+360)<<32 | base.I64_extend_i32_u(y)
	fn = m.G1
	Fn217(m, fn+3208, y+8, fn+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ce)>>8)&255)+352)))
	fm = jp
	goto ce
cr:
	E = ci
	aG = ck
	b4 = cl
	goto bX
cn:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(jB+co<<2))) = g
	m.G0 = z + 16
	goto cr
U:
	jA = m.G2
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(jA+360)<<32 | base.I64_extend_i32_u(z+4)
	fu = m.G1
	Fn217(m, fu+3188, z+8, fu+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	jz = m.G2
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(jz+360)<<32 | base.I64_extend_i32_u(z)
	ft = m.G1
	Fn217(m, ft+3208, z+8, ft+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cm)>>8)&255)+352)))
	fs = jx
	goto cm
cs:
	D = cq
	aF = cs
	b2 = ct
	goto bP
cj:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(jJ+cx<<2))) = cu
	m.G0 = A + 16
	goto cs
S:
	jI = m.G2
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(jI+360)<<32 | base.I64_extend_i32_u(A+4)
	fA = m.G1
	Fn217(m, fA+3188, A+8, fA+530344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	jH = m.G2
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(jH+360)<<32 | base.I64_extend_i32_u(A)
	fz = m.G1
	Fn217(m, fz+3208, A+8, fz+530328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cv)>>8)&255)+352)))
	fy = jF
	goto ci
}
func Fn3596(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dq, d, e, y, f, c, z, A, dr, B, Q, aw, ds, j, dt, af int32
	var R, du, bD, ax, dv, bE, dw, bF, dx, ag, dy, dz, C, S, ay, dA int32
	var k, dB, ah, T, dC, bG, az, dD, bH, dE, bI, dF, b, dG, bJ, dH int32
	var dI, bK, bL, dJ, t, aA, bM, dK, aB, bN, dL, aC, bO, dM, aD, bP int32
	var bQ, dN, aE, bR, dO, aF, bS, dP, bT, bU, bV, aG, aH, dQ, aI, dR int32
	var bW, bX, dS, bY, aJ, bZ, ai, dT, dU, b0, aK, aL, b1, dV, u, aM int32
	var b2, dW, aN, b3, dX, aO, b4, dY, aP, b5, b6, dZ, aQ, b7, d0, aR int32
	var b8, d1, b9, ca, cb, aS, aT, d2, aU, d3, cc, cd, d4, ce, aV, cf int32
	var aj, d5, d6, cg, aW, aX, ch, d7, v, aY, ci, d8, aZ, cj, d9, a0 int32
	var ck, ea, a1, cl, eb, a2, cm, ec, a3, cn, ed, co, cp, cq, a4, a5 int32
	var ee, a6, ef, cr, cs, eg, ct, a7, cu, ak, eh, ei, cv, a8, a9, ej int32
	var D, U, ba, ek, l, el, al, V, em, cw, bb, en, cx, eo, cy, ep int32
	var E, eq, cz, am, cA, cB, er, es, F, W, bc, et, n, eu, an, X int32
	var ev, cC, bd, ew, cD, ex, cE, ey, Y, ez, eA, ao, be, cF, eB, cG int32
	var eC, cH, G, cI, H, cJ, bf, eD, cK, eE, eF, cL, cM, bg, cN, bh int32
	var o, bi, eG, cO, eH, ap, eI, i, eJ, I, Z, bj, eK, p, eL, aq int32
	var aa, eM, cP, bk, eN, cQ, eO, cR, eP, ab, eQ, J, cS, K, cT, bl int32
	var eR, cU, eS, eT, cV, cW, bm, cX, bn, q, bo, eU, eV, eW, L, eX int32
	var eY, eZ, cY, e0, ar, bp, cZ, c0, c1, e1, N, e2, c2, g, w, e3 int32
	var e4, c3, ac, bq, br, c4, c5, c6, e5, bs, c7, c8, c9, bt, da, ad int32
	var ae, e6, bu, db, dc, bv, O, bw, P, e7, as, e8, x, bx, dd, e9 int32
	var de, by, fa, fb, fc, fd, fe, h, df, dg, ff, bz, fg, dh, di, fh int32
	var fi, dj, r, fj, fk, at, bA, fl, fm, fn, fo, fp, fq, au, fr, fs int32
	var ft, fu, dk, s, fv, fw, dl, fx, av, bB int32
	var fy, bC, dm, fz, fA, fB, fC, fD, fE, fF, fG, fH, dn, do, dp, fI int64
	var fJ, fK int64
	_ = e3
	dq = m.G0
	d = dq - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = e + 80
	f = *(*int32)(unsafe.Add(a, uint32(e)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	A = *(*int32)(unsafe.Add(a, uint32(e)+84))
H:
	dr = m.G0
	B = dr - 16
	m.G0 = B
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(ds)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	if j == 0 {
		goto f
	}
	if uint32(j) < uint32(Q) {
		goto I
	}
	if j == Q {
		goto f
	}
J:
	dy = m.G1
	Fn258(m, aw, Q, j, Q, dy+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	return
G:
	dl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dl
	dp = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dp
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dl
	if f != 0 {
		goto L
	}
	bB = 1
t:
	fI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fK
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto b
M:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ft = m.G1
	fu = m.G0
	dk = 32
	s = fu - dk
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = O
	fv = m.G2
	do = base.I64_extend_i32_u(fv+dk) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = do | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = do | base.I64_extend_i32_u(s+8)
	fw = m.G1
	Fn217(m, fw+33259, s+16, ft+535196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fp = m.G1
	fq = m.G0
	au = fq - 16
	m.G0 = au
	fr = m.G2
	*(*int64)(unsafe.Add(a, uint32(au))) = base.I64_extend_i32_u(fr+69)<<32 | base.I64_extend_i32_u(au+15)
	fs = m.G1
	Fn217(m, fs+3861, au, fp+535212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	fn = m.G1
	fo = m.G1
	Fn296(m, fo+76355, 43, fn+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fl = m.G1
	fm = m.G1
	Fn296(m, fm+76355, 43, fl+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if i == c {
		goto W
	}
	bC = *(*int64)(unsafe.Add(a, uint32(e)+84))
	eJ = m.G0
	I = eJ - 16
	m.G0 = I
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(eK)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	if p == 0 {
		goto g
	}
	if uint32(p) < uint32(Z) {
		goto X
	}
	if p == Z {
		goto g
	}
Y:
	eQ = m.G1
	Fn258(m, bj, Z, p, Z, eQ+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	goto u
aa:
	if ag == 62 {
		goto u
	}
	dz = m.G0
	C = dz - 16
	m.G0 = C
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(dA)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	if k == 0 {
		goto h
	}
	if uint32(k) < uint32(S) {
		goto ab
	}
	if k == S {
		goto h
	}
ac:
	dG = m.G1
	Fn258(m, ay, S, k, S, dG+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if j == Q {
		goto ad
	}
	af = aw + j
	R = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if R <= -1 {
		goto ae
	}
	ag = R & 255
i:
	m.G0 = B + 16
	goto aa
I:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(aw+j))))
	if dt < -64 {
		goto J
	}
	goto f
af:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	ag = bE<<6 | dx&63 | ax<<18&1835008
	goto i
ad:
	dw = m.G2
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(dw+32)<<32 | base.I64_extend_i32_u(B+4)
	bF = m.G1
	Fn217(m, bF+1099, B+8, bF+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bD = du & 63
	ax = R & 31
	if !(4294967263 < uint32(R)) {
		ag = ax<<6 | bD
		goto i
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bE = bD<<6 | dv&63
	if 4294967280 <= uint32(R) {
		goto af
	}
	ag = bE | ax<<12
	goto i
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bJ != f {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if dH != A {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if dI == z {
		goto ah
	}
v:
	bK = b + -91
	if uint32(bK) <= 4 {
		goto ai
	}
aj:
	if b == 46 {
		goto a
	}
	if uint32(b&2097119+-65) < 26 {
		goto a
	}
	if uint32(b+-48) < 10 {
		goto a
	}
	if uint32(b) < 170 {
		goto c
	}
	b1 = 0
	dV = m.G1
	u = dV + 76832
	if uint32(b) < 101595 {
		goto ak
	}
	aM = 27
al:
	b2 = aM + 13
	dW = *(*int32)(unsafe.Add(a, uint32(u+b2<<2)))
	if uint32(b) < uint32(dW&2097151) {
		goto am
	}
	aN = b2
an:
	b3 = aN + 7
	dX = *(*int32)(unsafe.Add(a, uint32(u+b3<<2)))
	if uint32(b) < uint32(dX&2097151) {
		goto ao
	}
	aO = b3
ap:
	b4 = aO + 3
	dY = *(*int32)(unsafe.Add(a, uint32(u+b4<<2)))
	if uint32(b) < uint32(dY&2097151) {
		goto aq
	}
	aP = b4
ar:
	b5 = 2
	b6 = aP + b5
	dZ = *(*int32)(unsafe.Add(a, uint32(u+b6<<(uint(b5)%32))))
	if uint32(b) < uint32(dZ&2097151) {
		goto as
	}
	aQ = b6
at:
	b7 = aQ + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(u+b7<<2)))
	if uint32(b) < uint32(d0&2097151) {
		goto au
	}
	aR = b7
av:
	b8 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(u+aR<<(uint(b8)%32))))
	b9 = 11
	ca = d1 << (uint(b9) % 32)
	cb = b << (uint(b9) % 32)
	aS = base.B2i32(ca == cb) + base.B2i32(uint32(ca) < uint32(cb)) + aR
	aT = u + aS<<(uint(b8)%32)
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = int32(uint32(d2) >> 21)
	if 52 < uint32(aS) {
		cd = 1547
		goto aw
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cc = int32(uint32(d3) >> 21)
	if aS == 0 {
		ce = b1
		aV = cc
		goto ax
	}
	cd = cc
aw:
	d4 = *(*int32)(unsafe.Add(a, uint32(aT+-4)))
	ce = d4 & 2097151
	aV = cd
ax:
	if aV+(aU^-1) == 0 {
		aX = aU
		goto w
	}
	cf = 0
	aj = aU
ay:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+69481+aj))))
	cg = cf + d6
	if uint32(b-ce) < uint32(cg) {
		aX = aj
		goto w
	}
	aW = aj + 1
	if aV+-1 != aW {
		cf = cg
		aj = aW
		goto ay
	}
	aX = aW
w:
	if aX&1 != 0 {
		goto a
	}
	if uint32(b) < 178 {
		goto c
	}
	ch = 0
	d7 = m.G1
	v = d7 + 80800
	if uint32(b) < 71248 {
		goto az
	}
	aY = 22
aA:
	ci = aY + 11
	d8 = *(*int32)(unsafe.Add(a, uint32(v+ci<<2)))
	if uint32(b) < uint32(d8&2097151) {
		goto aB
	}
	aZ = ci
aC:
	cj = aZ + 5
	d9 = *(*int32)(unsafe.Add(a, uint32(v+cj<<2)))
	if uint32(b) < uint32(d9&2097151) {
		goto aD
	}
	a0 = cj
aE:
	ck = a0 + 3
	ea = *(*int32)(unsafe.Add(a, uint32(v+ck<<2)))
	if uint32(b) < uint32(ea&2097151) {
		goto aF
	}
	a1 = ck
aG:
	cl = a1 + 1
	eb = *(*int32)(unsafe.Add(a, uint32(v+cl<<2)))
	if uint32(b) < uint32(eb&2097151) {
		goto aH
	}
	a2 = cl
aI:
	cm = a2 + 1
	ec = *(*int32)(unsafe.Add(a, uint32(v+cm<<2)))
	if uint32(b) < uint32(ec&2097151) {
		goto aJ
	}
	a3 = cm
aK:
	cn = 2
	ed = *(*int32)(unsafe.Add(a, uint32(v+a3<<(uint(cn)%32))))
	co = 11
	cp = ed << (uint(co) % 32)
	cq = b << (uint(co) % 32)
	a4 = base.B2i32(cp == cq) + base.B2i32(uint32(cp) < uint32(cq)) + a3
	a5 = v + a4<<(uint(cn)%32)
	ee = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = int32(uint32(ee) >> 21)
	if 42 < uint32(a4) {
		cs = 295
		goto aL
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cr = int32(uint32(ef) >> 21)
	if a4 == 0 {
		ct = ch
		a7 = cr
		goto aM
	}
	cs = cr
aL:
	eg = *(*int32)(unsafe.Add(a, uint32(a5+-4)))
	ct = eg & 2097151
	a7 = cs
aM:
	if a7+(a6^-1) == 0 {
		a9 = a6
		goto x
	}
	cu = 0
	ak = a6
aN:
	eh = m.G1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+74195+ak))))
	cv = cu + ei
	if uint32(b-ct) < uint32(cv) {
		a9 = ak
		goto x
	}
	a8 = ak + 1
	if a7+-1 != a8 {
		cu = cv
		ak = a8
		goto aN
	}
	a9 = a8
x:
	if a9&1 != 0 {
		goto a
	}
c:
	ej = m.G0
	D = ej - 16
	m.G0 = D
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(ek)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	if l == 0 {
		goto j
	}
	if uint32(l) < uint32(U) {
		goto aO
	}
	if l == U {
		goto j
	}
aP:
	eq = m.G1
	Fn258(m, ba, U, l, U, eq+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k == S {
		goto aQ
	}
	ah = ay + k
	T = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if T <= -1 {
		goto aR
	}
	b = T & 255
k:
	m.G0 = C + 16
	goto ag
ab:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(ay+k))))
	if dB < -64 {
		goto ac
	}
	goto h
aS:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	b = bH<<6 | dF&63 | az<<18&1835008
	goto k
aQ:
	dE = m.G2
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(dE+32)<<32 | base.I64_extend_i32_u(C+4)
	bI = m.G1
	Fn217(m, bI+1099, C+8, bI+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bG = dC & 63
	az = T & 31
	if !(4294967263 < uint32(T)) {
		b = az<<6 | bG
		goto k
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bH = bG<<6 | dD&63
	if 4294967280 <= uint32(T) {
		goto aS
	}
	b = bH | az<<12
	goto k
a:
	cH = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+80))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cI == H {
		ap = cH
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+84))
	eD = Fn3196(m, l1)
	a = m.M
	if eD != 10 {
		goto aT
	}
	if bf == -1 {
		goto aU
	}
	cK = 1
	cL = cK
	cM = bf + cK
aV:
	bg = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bg) {
		goto aW
	}
	bh = 1
y:
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cL
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = cM
	o = bh + cI
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = o
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		goto l
	}
	if uint32(o) < uint32(H) {
		goto aX
	}
	if o == H {
		goto l
	}
aY:
	eI = m.G1
	Fn258(m, bi, H, o, H, eI+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if int32(1)<<(uint(bK)%32)&21 != 0 {
		goto a
	}
	goto aj
ah:
	if b == 95 {
		goto a
	}
	if uint32(b&2097119+-65) < 26 {
		goto a
	}
	if uint32(b) < 170 {
		goto c
	}
	bL = 0
	dJ = m.G1
	t = dJ + 76832
	if uint32(b) < 101595 {
		goto aZ
	}
	aA = 27
a0:
	bM = aA + 13
	dK = *(*int32)(unsafe.Add(a, uint32(t+bM<<2)))
	if uint32(b) < uint32(dK&2097151) {
		goto a1
	}
	aB = bM
a2:
	bN = aB + 7
	dL = *(*int32)(unsafe.Add(a, uint32(t+bN<<2)))
	if uint32(b) < uint32(dL&2097151) {
		goto a3
	}
	aC = bN
a4:
	bO = aC + 3
	dM = *(*int32)(unsafe.Add(a, uint32(t+bO<<2)))
	if uint32(b) < uint32(dM&2097151) {
		goto a5
	}
	aD = bO
a6:
	bP = 2
	bQ = aD + bP
	dN = *(*int32)(unsafe.Add(a, uint32(t+bQ<<(uint(bP)%32))))
	if uint32(b) < uint32(dN&2097151) {
		goto a7
	}
	aE = bQ
a8:
	bR = aE + 1
	dO = *(*int32)(unsafe.Add(a, uint32(t+bR<<2)))
	if uint32(b) < uint32(dO&2097151) {
		goto a9
	}
	aF = bR
ba:
	bS = 2
	dP = *(*int32)(unsafe.Add(a, uint32(t+aF<<(uint(bS)%32))))
	bT = 11
	bU = dP << (uint(bT) % 32)
	bV = b << (uint(bT) % 32)
	aG = base.B2i32(bU == bV) + base.B2i32(uint32(bU) < uint32(bV)) + aF
	aH = t + aG<<(uint(bS)%32)
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = int32(uint32(dQ) >> 21)
	if 52 < uint32(aG) {
		bX = 1547
		goto bb
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bW = int32(uint32(dR) >> 21)
	if aG == 0 {
		bY = bL
		aJ = bW
		goto bc
	}
	bX = bW
bb:
	dS = *(*int32)(unsafe.Add(a, uint32(aH+-4)))
	bY = dS & 2097151
	aJ = bX
bc:
	if aJ+(aI^-1) == 0 {
		aL = aI
		goto z
	}
	bZ = 0
	ai = aI
bd:
	dT = m.G1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+69481+ai))))
	b0 = bZ + dU
	if uint32(b-bY) < uint32(b0) {
		aL = ai
		goto z
	}
	aK = ai + 1
	if aJ+-1 != aK {
		bZ = b0
		ai = aK
		goto bd
	}
	aL = aK
z:
	if aL&1 != 0 {
		goto a
	}
	goto c
aZ:
	aA = bL
	goto a0
a1:
	aB = aA
	goto a2
a3:
	aC = aB
	goto a4
a5:
	aD = aC
	goto a6
a7:
	aE = aD
	goto a8
a9:
	aF = aE
	goto ba
ak:
	aM = b1
	goto al
am:
	aN = aM
	goto an
ao:
	aO = aN
	goto ap
aq:
	aP = aO
	goto ar
as:
	aQ = aP
	goto at
au:
	aR = aQ
	goto av
az:
	aY = ch
	goto aA
aB:
	aZ = aY
	goto aC
aD:
	a0 = aZ
	goto aE
aF:
	a1 = a0
	goto aG
aH:
	a2 = a1
	goto aI
aJ:
	a3 = a2
	goto aK
m:
	cA = am + bJ
	if uint32(cA) < uint32(am) {
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if cB == -1 {
		goto U
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+84))
	es = m.G0
	F = es - 16
	m.G0 = F
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(et)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	if n == 0 {
		goto n
	}
	if uint32(n) < uint32(W) {
		goto be
	}
	if n == W {
		goto n
	}
bf:
	ez = m.G1
	Fn258(m, bc, W, n, W, ez+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if 2048 <= uint32(E) {
		goto bh
	}
	am = 2
	goto m
bi:
	if 128 <= uint32(E) {
		goto bg
	}
	am = 1
	goto m
j:
	if l == U {
		goto bj
	}
	al = ba + l
	V = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if V <= -1 {
		goto bk
	}
	E = V & 255
o:
	m.G0 = D + 16
	goto bi
aO:
	el = int32(*(*int8)(unsafe.Add(a, uint32(ba+l))))
	if el < -64 {
		goto aP
	}
	goto j
bl:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	E = cx<<6 | ep&63 | bb<<18&1835008
	goto o
bj:
	eo = m.G2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(eo+32)<<32 | base.I64_extend_i32_u(D+4)
	cy = m.G1
	Fn217(m, cy+1099, D+8, cy+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	cw = em & 63
	bb = V & 31
	if !(4294967263 < uint32(V)) {
		E = bb<<6 | cw
		goto o
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	cx = cw<<6 | en&63
	if 4294967280 <= uint32(V) {
		goto bl
	}
	E = cx | bb<<12
	goto o
bh:
	if uint32(E) < 65536 {
		goto bm
	}
	cz = 4
bn:
	am = cz
	goto m
bm:
	cz = 3
	goto bn
bo:
	if c == 0 {
		be = 1
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.Env.Malloc(m, c)
	a = m.M
	if ao == 0 {
		goto T
	}
	if c == 0 {
		be = ao
		goto A
	}
	base.MemoryCopy(m, ao, eA, c)
	be = ao
A:
	cF = 1
	eB = base.B2i32(Y == 10)
	if Y == 10 {
		goto bp
	}
	cG = cB + cF
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = er + eB
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19
	eC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eC
	fy = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fy
	goto b
n:
	if n == W {
		goto br
	}
	an = bc + n
	X = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if X <= -1 {
		goto bs
	}
	Y = X & 255
p:
	m.G0 = F + 16
	goto bo
be:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(bc+n))))
	if eu < -64 {
		goto bf
	}
	goto n
bt:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(an)+3)))
	Y = cD<<6 | ey&63 | bd<<18&1835008
	goto p
br:
	ex = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(ex+32)<<32 | base.I64_extend_i32_u(F+4)
	cE = m.G1
	Fn217(m, cE+1099, F+8, cE+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	cC = ev & 63
	bd = X & 31
	if !(4294967263 < uint32(X)) {
		Y = bd<<6 | cC
		goto p
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	cD = cC<<6 | ew&63
	if 4294967280 <= uint32(X) {
		goto bt
	}
	Y = cD | bd<<12
	goto p
bp:
	cG = cF
	goto bq
bu:
	if ap != 0 {
		goto H
	}
	goto Z
d:
	goto bu
aU:
	eF = m.G1
	Fn247(m, eF+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if cJ != -1 {
		cL = cJ + 1
		cM = bf
		goto aV
	}
	eE = m.G1
	Fn247(m, eE+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if !(2048 <= uint32(bg)) {
		bh = 2
		goto y
	}
	if uint32(bg) < 65536 {
		goto bv
	}
	cN = 4
bw:
	bh = cN
	goto y
bv:
	cN = 3
	goto bw
l:
	if o == H {
		ap = cH
		goto d
	}
	cO = 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(bi+o))))
	if -1 < eH {
		ap = cO
		goto d
	}
	ap = cO
	goto d
aX:
	eG = int32(*(*int8)(unsafe.Add(a, uint32(bi+o))))
	if eG < -64 {
		goto aY
	}
	goto l
bx:
	if i == f {
		goto by
	}
	g = i - f
	w = m.Env.Malloc(m, g)
	a = m.M
	if w == 0 {
		goto R
	}
	e3 = base.B2i32(g == 0)
	if g == 0 {
		goto bz
	}
	base.MemoryCopy(m, w, L+f, g)
bz:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if e4 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = -1
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+60))
	switch ac {
	case 0:
		O = ac
		goto bA
	case 1:
		ad = 0
		goto bB
	default:
	}
	bq = 0
	br = ac
bC:
	c4 = int32(uint32(br) >> 1)
	c5 = c4 + bq
	c6 = c3 + c5*40
	e5 = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(c6+8)))
	if uint32(bs) < uint32(g) {
		goto bD
	}
	c7 = g
bE:
	c8 = m.Env.Memcmp(m, e5, w, c7)
	a = m.M
	if c8 != 0 {
		goto bF
	}
	c9 = bs - g
bG:
	if 0 < c9 {
		goto bH
	}
	bt = c5
bI:
	da = br - c4
	if 1 < uint32(da) {
		bq = bt
		br = da
		goto bC
	}
	ad = bt
bB:
	ae = c3 + ad*40
	e6 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(bu) < uint32(g) {
		goto bJ
	}
	db = g
bK:
	dc = m.Env.Memcmp(m, e6, w, db)
	a = m.M
	if dc != 0 {
		goto bL
	}
	bv = bu - g
bM:
	if bv == 0 {
		goto bN
	}
	O = int32(uint32(bv)>>31) + ad
bA:
	bw = m.Env.Malloc(m, g)
	a = m.M
	if bw == 0 {
		goto P
	}
	if g == 0 {
		goto bO
	}
	base.MemoryCopy(m, bw, w, g)
bO:
	P = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(P) < uint32(O) {
		goto O
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if P != e7 {
		goto B
	}
	as = e + 52
	e8 = m.G0
	x = e8 - 16
	m.G0 = x
	bx = 4
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	de = dd << 1
	if uint32(bx) < uint32(de) {
		goto bP
	}
	by = bx
bQ:
	Fn3691(m, x+bx, dd, e9, by, 4, 40)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if fa != 1 {
		goto bR
	}
	fb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, fb, fc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	cZ = 8
	c0 = m.G1
	c1 = 0
	e1 = m.G0
	N = e1 - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c0 + 212076
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = d + cZ
	e2 = m.G1
	c2 = e2 + 534508
	Fn784(m, c1, N+cZ, c2, N+12, c2, c1, N, c0+535948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cY
	dm = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dm
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cY
	if c != 0 {
		goto bT
	}
	bp = 1
C:
	fz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto b
bU:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	if ab != 62 {
		goto bS
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cS == K {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(J)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+84))
	eR = Fn3196(m, l1)
	a = m.M
	if eR != 10 {
		goto bV
	}
	if bl == -1 {
		goto bW
	}
	cU = 1
	cV = cU
	cW = bl + cU
bX:
	bm = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bm) {
		goto bY
	}
	bn = 1
D:
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = cV
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = cW
	q = bn + cS
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = q
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto q
	}
	if uint32(q) < uint32(K) {
		goto bZ
	}
	if q == K {
		goto q
	}
b0:
	eW = m.G1
	Fn258(m, bo, K, q, K, eW+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if p == Z {
		goto b1
	}
	aq = bj + p
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if aa <= -1 {
		goto b2
	}
	ab = aa & 255
r:
	m.G0 = I + 16
	goto bU
X:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(bj+p))))
	if eL < -64 {
		goto Y
	}
	goto g
b3:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	ab = cQ<<6 | eP&63 | bk<<18&1835008
	goto r
b1:
	eO = m.G2
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(eO+32)<<32 | base.I64_extend_i32_u(I+4)
	cR = m.G1
	Fn217(m, cR+1099, I+8, cR+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	cP = eM & 63
	bk = aa & 31
	if !(4294967263 < uint32(aa)) {
		ab = bk<<6 | cP
		goto r
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	cQ = cP<<6 | eN&63
	if 4294967280 <= uint32(aa) {
		goto b3
	}
	ab = cQ | bk<<12
	goto r
b4:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(f) {
		goto s
	}
	if uint32(c) < uint32(i) {
		goto s
	}
	if f == 0 {
		goto b5
	}
	eX = int32(*(*int8)(unsafe.Add(a, uint32(L+f))))
	if eX < -64 {
		goto s
	}
b5:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(L+i))))
	if -65 < eY {
		goto bx
	}
s:
	eZ = m.G1
	Fn2785(m, L, c, f, i, eZ+535932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto b4
bW:
	eT = m.G1
	Fn247(m, eT+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	if cT != -1 {
		cV = cT + 1
		cW = bl
		goto bX
	}
	eS = m.G1
	Fn247(m, eS+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	if !(2048 <= uint32(bm)) {
		bn = 2
		goto D
	}
	if uint32(bm) < 65536 {
		goto b6
	}
	cX = 4
b7:
	bn = cX
	goto D
b6:
	cX = 3
	goto b7
q:
	if q == K {
		goto e
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(bo+q))))
	if -1 < eV {
		goto e
	}
	goto e
bZ:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(bo+q))))
	if eU < -64 {
		goto b0
	}
	goto q
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.Env.Malloc(m, c)
	a = m.M
	if ar == 0 {
		goto S
	}
	if c == 0 {
		bp = ar
		goto C
	}
	base.MemoryCopy(m, ar, e0, c)
	bp = ar
	goto C
by:
	if c != 0 {
		goto b8
	}
	bA = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto b
bN:
	if uint32(ac) <= uint32(ad) {
		goto b9
	}
	fC = *(*int64)(unsafe.Add(a, uint32(ae)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(ae)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(ae)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fE
	if c != 0 {
		goto ca
	}
	dh = 1
	di = 0
cb:
	fF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fH
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = di
	m.Env.Free(m, w)
	a = m.M
	goto b
bD:
	c7 = bs
	goto bE
bF:
	c9 = c8
	goto bG
bH:
	bt = bq
	goto bI
bJ:
	db = bu
	goto bK
bL:
	bv = dc
	goto bM
B:
	fe = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = fe + O*40
	if uint32(P) <= uint32(O) {
		goto F
	}
	df = (P - O) * 40
	if df == 0 {
		goto F
	}
	base.MemoryCopy(m, h+40, h, df)
F:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = l2
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = bC
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	dg = 1
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = P + dg
	ff = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ff + dg
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
bP:
	by = de
	goto bQ
bR:
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fd
	m.G0 = x + 16
	goto B
b9:
	fh = m.G1
	fi = m.G0
	dj = 32
	r = fi - dj
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	fj = m.G2
	dn = base.I64_extend_i32_u(fj+dj) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dn | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dn | base.I64_extend_i32_u(r+12)
	fk = m.G1
	Fn217(m, fk+1375, r+16, fh+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	bz = Fn252(m, c, 1)
	a = m.M
	if bz == 0 {
		goto N
	}
	if c == 0 {
		goto cc
	}
	base.MemoryCopy(m, bz, L, c)
cc:
	fg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dh = bz
	di = fg + 1
	goto cb
b8:
	at = m.Env.Malloc(m, c)
	a = m.M
	if at == 0 {
		goto M
	}
	if c == 0 {
		bA = at
		goto E
	}
	base.MemoryCopy(m, at, L, c)
	bA = at
	goto E
L:
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.Env.Malloc(m, f)
	a = m.M
	if av == 0 {
		goto K
	}
	if f == 0 {
		bB = av
		goto t
	}
	base.MemoryCopy(m, av, fx, f)
	bB = av
	goto t
}
