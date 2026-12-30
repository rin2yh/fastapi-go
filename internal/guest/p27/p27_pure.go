//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p26"
	"math"
	"unsafe"
)

func Fn2666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, f, q, g, r, c, b, y, z, e, s, n, A, B, C, D int32
	var E, F, d, G, h, H, I, J, o, t, u, v, i, p, j, k int32
	var w, l int32
	_ = E
	x = m.G0
	f = x - 16
	m.G0 = f
	q = 12
	g = f + q
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	b = r + (c^int32(uint32(l1)>>3))&4095*q
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if y != c {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if z != l1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if e != 0 {
		goto h
	}
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	p = A
f:
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 1 {
		l = 0
		goto b
	}
	if j&1 != 0 {
		goto j
	}
	l = j
b:
	m.G0 = f + 16
	return l
d:
	if c != 0 {
		d = c
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(B) {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 20225472 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < D {
		d = c
		goto a
	}
	E = Fn2617(m, r, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	d = F
a:
	G = Fn2632(m, l0, l1, g)
	a = m.M
	if -1 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	p = 0
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(s < 1073741824) {
		n = e | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	n = e
	goto e
k:
	h = 0
	if d == h {
		i = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H != 20225472 {
		i = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < I {
		i = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = J & -2
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	if v != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	i = d
c:
	p = i
	goto f
j:
	k = j & -2
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		l = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	l = k
	goto b
}
func Fn3540(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20198636
	}
	cT = 16879720
	cU = 0
	gx = m.G0
	k = gx - 112
	m.G0 = k
	am = *(*int32)(unsafe.Add(a, _consts[4]))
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
	gB = *(*int32)(unsafe.Add(a, _consts[5]))
	gC = Fn4108(m, am, gB, 16857192, k+16)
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
	ba = Fn1648(m, kl)
	a = m.M
	if ba == 0 {
		e = b
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	kn = Fn2171(m, b, km, ba)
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
	Fn2144(m, ba)
	a = m.M
B:
	ko = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bb = Fn1648(m, ko)
	a = m.M
	if bb == 0 {
		e = b
		goto b
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	kq = Fn2171(m, b, kp, bb)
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
	Fn2144(m, bb)
	a = m.M
C:
	kr = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bc = Fn1648(m, kr)
	a = m.M
	if bc == 0 {
		e = b
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	kt = Fn2171(m, b, ks, bc)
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
	Fn2144(m, bc)
	a = m.M
D:
	ku = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bd = Fn1648(m, ku)
	a = m.M
	if bd == 0 {
		e = b
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	kw = Fn2171(m, b, kv, bd)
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
	Fn2144(m, bd)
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
	gG = Fn12657(m, cX, 80, 16857148, k)
	a = m.M
	Fn4734(m, 16893317, cX)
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
	Fn2144(m, al)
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
	Fn2144(m, d)
	a = m.M
	al = c
	goto j
e:
	Fn2144(m, h)
	a = m.M
	b = g
	goto c
n:
	kg = *(*int32)(unsafe.Add(a, uint32(l0+872)))
	kh = Fn2171(m, n, kg, ak)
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
	Fn2144(m, ak)
	a = m.M
F:
	ki = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	a9 = Fn3539(m, l0, ki, 1591)
	a = m.M
	if a9 == 0 {
		e = n
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0+668)))
	kk = Fn2171(m, n, kj, a9)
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
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[6])))
	if bU == f8 {
		goto aY
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[6]))) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7]))) = kd + -1
	Fn2197(m, bU)
	a = m.M
	aj = bU
aZ:
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = 0
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = Fn2626(m, j2, bS, bS)
	a = m.M
	if v == bS {
		f = bS
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a6 = Fn3540(m, l0, j3)
	a = m.M
	if a6 == 0 {
		e = v
		goto b
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0+832)))
	j5 = Fn2171(m, v, j4, a6)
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
	Fn2144(m, a6)
	a = m.M
G:
	j6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a7 = Fn3540(m, l0, j6)
	a = m.M
	if a7 == 0 {
		e = v
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+980)))
	j8 = Fn2171(m, v, j7, a7)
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
	Fn2144(m, a7)
	a = m.M
H:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	a8 = Fn3540(m, l0, j9)
	a = m.M
	if a8 == 0 {
		e = v
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0+920)))
	kb = Fn2171(m, v, ka, a8)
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
	L = Fn2626(m, jV, bQ, bQ)
	a = m.M
	if L == bQ {
		f = bQ
		goto d
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a5 = Fn3539(m, l0, jW, 1591)
	a = m.M
	if a5 == 0 {
		e = L
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	jY = Fn2171(m, L, jX, a5)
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
	Fn2144(m, a5)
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
	j1 = Fn2171(m, L, j0, U)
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
	K = Fn2626(m, jO, bO, bO)
	a = m.M
	if K == bO {
		f = bO
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a4 = Fn3539(m, l0, jP, 1591)
	a = m.M
	if a4 == 0 {
		e = K
		goto b
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	jR = Fn2171(m, K, jQ, a4)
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
	Fn2144(m, a4)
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
	jU = Fn2171(m, K, jT, T)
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
	R = Fn2626(m, jI, bM, bM)
	a = m.M
	if R == bM {
		f = bM
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fE != 0 {
		goto a5
	}
	aa = 20198636
a6:
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fF + 1
a7:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	jK = Fn2171(m, R, jJ, aa)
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
	Fn2144(m, aa)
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
	jN = Fn2171(m, R, jM, S)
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
	J = Fn2626(m, jB, bK, bK)
	a = m.M
	if J == bK {
		f = bK
		goto d
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a3 = Fn3540(m, l0, jC)
	a = m.M
	if a3 == 0 {
		e = J
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jE = Fn2171(m, J, jD, a3)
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
	Fn2144(m, a3)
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
	jH = Fn2171(m, J, jG, Q)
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
	u = Fn2626(m, jr, bI, bI)
	a = m.M
	if u == bI {
		f = bI
		goto d
	}
	js = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = Fn3540(m, l0, js)
	a = m.M
	if a1 == 0 {
		e = u
		goto b
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ju = Fn2171(m, u, jt, a1)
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
	Fn2144(m, a1)
	a = m.M
M:
	jv = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a2 = Fn3540(m, l0, jv)
	a = m.M
	if a2 == 0 {
		e = u
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0+916)))
	jx = Fn2171(m, u, jw, a2)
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
	Fn2144(m, a2)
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
	jA = Fn2171(m, u, jz, P)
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
	w = Fn2626(m, ji, bG, bG)
	a = m.M
	if w == bG {
		f = bG
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a0 = Fn3540(m, l0, jj)
	a = m.M
	if a0 == 0 {
		e = w
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jl = Fn2171(m, w, jk, a0)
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
	Fn2144(m, a0)
	a = m.M
O:
	ff = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ff != 0 {
		goto be
	}
	Z = 20198636
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg + 1
bg:
	jm = *(*int32)(unsafe.Add(a, uint32(l0+628)))
	jn = Fn2171(m, w, jm, Z)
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
	Fn2144(m, Z)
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
	jq = Fn2171(m, w, jp, O)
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
	W = Fn2626(m, jd, bF, bF)
	a = m.M
	if W == bF {
		f = bF
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e5 != 0 {
		goto bj
	}
	X = 20198636
bk:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
bl:
	je = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jf = Fn2171(m, W, je, X)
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
	Fn2144(m, X)
	a = m.M
Q:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e9 != 0 {
		goto bm
	}
	Y = 20198636
bn:
	fa = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fa {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa + 1
bo:
	jg = *(*int32)(unsafe.Add(a, uint32(l0+796)))
	jh = Fn2171(m, W, jg, Y)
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
	ai = Fn2626(m, i9, bE, bE)
	a = m.M
	if ai == bE {
		f = bE
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = Fn3539(m, l0, ja, 1591)
	a = m.M
	if aZ == 0 {
		e = ai
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	jc = Fn2171(m, ai, jb, aZ)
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
	ah = Fn2626(m, i5, bD, bD)
	a = m.M
	if ah == bD {
		f = bD
		goto d
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = Fn3539(m, l0, i6, 1591)
	a = m.M
	if aY == 0 {
		e = ah
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	i8 = Fn2171(m, ah, i7, aY)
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
	j = Fn2626(m, iT, bC, bC)
	a = m.M
	if j == bC {
		f = bC
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aV = Fn3540(m, l0, iU)
	a = m.M
	if aV == 0 {
		e = j
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	iW = Fn2171(m, j, iV, aV)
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
	Fn2144(m, aV)
	a = m.M
R:
	eT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eT != 0 {
		goto bp
	}
	V = 20198636
bq:
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eU + 1
br:
	iX = *(*int32)(unsafe.Add(a, uint32(l0+928)))
	iY = Fn2171(m, j, iX, V)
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
	Fn2144(m, V)
	a = m.M
S:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aW = Fn1648(m, iZ)
	a = m.M
	if aW == 0 {
		e = j
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+680)))
	i1 = Fn2171(m, j, i0, aW)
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
	Fn2144(m, aW)
	a = m.M
T:
	i2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aX = Fn3540(m, l0, i2)
	a = m.M
	if aX == 0 {
		e = j
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0+736)))
	i4 = Fn2171(m, j, i3, aX)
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
	t = Fn2626(m, iJ, bB, bB)
	a = m.M
	if t == bB {
		f = bB
		goto d
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aS = Fn3540(m, l0, iK)
	a = m.M
	if aS == 0 {
		e = t
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	iM = Fn2171(m, t, iL, aS)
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
	Fn2144(m, aS)
	a = m.M
U:
	iN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = Fn1648(m, iN)
	a = m.M
	if aT == 0 {
		e = t
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+680)))
	iP = Fn2171(m, t, iO, aT)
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
	Fn2144(m, aT)
	a = m.M
V:
	iQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aU = Fn3540(m, l0, iQ)
	a = m.M
	if aU == 0 {
		e = t
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0+736)))
	iS = Fn2171(m, t, iR, aU)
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
	s = Fn2626(m, iz, bA, bA)
	a = m.M
	if s == bA {
		f = bA
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = Fn3540(m, l0, iA)
	a = m.M
	if aP == 0 {
		e = s
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0+740)))
	iC = Fn2171(m, s, iB, aP)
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
	Fn2144(m, aP)
	a = m.M
W:
	iD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aQ = Fn3539(m, l0, iD, 1591)
	a = m.M
	if aQ == 0 {
		e = s
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	iF = Fn2171(m, s, iE, aQ)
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
	Fn2144(m, aQ)
	a = m.M
X:
	iG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aR = Fn3539(m, l0, iG, 1593)
	a = m.M
	if aR == 0 {
		e = s
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	iI = Fn2171(m, s, iH, aR)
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
	n = Fn2626(m, in, bw, bw)
	a = m.M
	if n == bw {
		f = bw
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aN = Fn3540(m, l0, io)
	a = m.M
	if aN == 0 {
		e = n
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0+820)))
	iq = Fn2171(m, n, ip, aN)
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
	Fn2144(m, aN)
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
	Fn4147(m, 16960581, 265)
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
	af = Fn2626(m, ij, bv, bv)
	a = m.M
	if af == bv {
		f = bv
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aM = Fn3540(m, l0, ik)
	a = m.M
	if aM == 0 {
		e = af
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	im = Fn2171(m, af, il, aM)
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
	ae = Fn2626(m, ie, bu, bu)
	a = m.M
	if ae == bu {
		f = bu
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aL = Fn3540(m, l0, ig)
	a = m.M
	if aL == 0 {
		e = ae
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ii = Fn2171(m, ae, ih, aL)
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
	ad = Fn2626(m, ia, bt, bt)
	a = m.M
	if ad == bt {
		f = bt
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aK = Fn3540(m, l0, ib)
	a = m.M
	if aK == 0 {
		e = ad
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	id = Fn2171(m, ad, ic, aK)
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
	H = Fn2626(m, h3, bs, bs)
	a = m.M
	if H == bs {
		f = bs
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aI = Fn3540(m, l0, h4)
	a = m.M
	if aI == 0 {
		e = H
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	h6 = Fn2171(m, H, h5, aI)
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
	Fn2144(m, aI)
	a = m.M
aa:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aJ = Fn3539(m, l0, h7, 1599)
	a = m.M
	if aJ == 0 {
		e = H
		goto b
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	h9 = Fn2171(m, H, h8, aJ)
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
	r = Fn2626(m, hT, br, br)
	a = m.M
	if r == br {
		f = br
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aF = Fn3540(m, l0, hU)
	a = m.M
	if aF == 0 {
		e = r
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0+780)))
	hW = Fn2171(m, r, hV, aF)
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
	Fn2144(m, aF)
	a = m.M
ab:
	hX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aG = Fn3540(m, l0, hX)
	a = m.M
	if aG == 0 {
		e = r
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	hZ = Fn2171(m, r, hY, aG)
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
	Fn2144(m, aG)
	a = m.M
ac:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aH = Fn3539(m, l0, h0, 1599)
	a = m.M
	if aH == 0 {
		e = r
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	h2 = Fn2171(m, r, h1, aH)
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
	G = Fn2626(m, hM, bq, bq)
	a = m.M
	if G == bq {
		f = bq
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aD = Fn3540(m, l0, hN)
	a = m.M
	if aD == 0 {
		e = G
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	hP = Fn2171(m, G, hO, aD)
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
	Fn2144(m, aD)
	a = m.M
ad:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aE = Fn3539(m, l0, hQ, 1599)
	a = m.M
	if aE == 0 {
		e = G
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	hS = Fn2171(m, G, hR, aE)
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
	F = Fn2626(m, hF, bp, bp)
	a = m.M
	if F == bp {
		f = bp
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = Fn3540(m, l0, hG)
	a = m.M
	if aB == 0 {
		e = F
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	hI = Fn2171(m, F, hH, aB)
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
	Fn2144(m, aB)
	a = m.M
ae:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = Fn3539(m, l0, hJ, 1599)
	a = m.M
	if aC == 0 {
		e = F
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	hL = Fn2171(m, F, hK, aC)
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
	ac = Fn2626(m, hB, bo, bo)
	a = m.M
	if ac == bo {
		f = bo
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aA = Fn3539(m, l0, hC, 1591)
	a = m.M
	if aA == 0 {
		e = ac
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	hE = Fn2171(m, ac, hD, aA)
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
	E = Fn2626(m, hu, bn, bn)
	a = m.M
	if E == bn {
		f = bn
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ay = Fn3539(m, l0, hv, 1591)
	a = m.M
	if ay == 0 {
		e = E
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	hx = Fn2171(m, E, hw, ay)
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
	Fn2144(m, ay)
	a = m.M
af:
	hy = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	az = Fn3539(m, l0, hy, 1591)
	a = m.M
	if az == 0 {
		e = E
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	hA = Fn2171(m, E, hz, az)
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
	q = Fn2626(m, hk, bm, bm)
	a = m.M
	if q == bm {
		f = bm
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = Fn3540(m, l0, hl)
	a = m.M
	if av == 0 {
		e = q
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	hn = Fn2171(m, q, hm, av)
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
	Fn2144(m, av)
	a = m.M
ag:
	ho = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aw = Fn3540(m, l0, ho)
	a = m.M
	if aw == 0 {
		e = q
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hq = Fn2171(m, q, hp, aw)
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
	Fn2144(m, aw)
	a = m.M
ah:
	hr = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ax = Fn3540(m, l0, hr)
	a = m.M
	if ax == 0 {
		e = q
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	ht = Fn2171(m, q, hs, ax)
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
	D = Fn2626(m, hd, bl, bl)
	a = m.M
	if D == bl {
		f = bl
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = Fn3564(m, l0, he)
	a = m.M
	if at == 0 {
		e = D
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	hg = Fn2171(m, D, hf, at)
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
	Fn2144(m, at)
	a = m.M
ai:
	hh = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	au = Fn3540(m, l0, hh)
	a = m.M
	if au == 0 {
		e = D
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hj = Fn2171(m, D, hi, au)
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
	B = Fn2626(m, g6, bj, bj)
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
	g9 = Fn2171(m, B, g8, C)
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
	Fn2144(m, C)
	a = m.M
aj:
	ha = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	as = Fn3540(m, l0, ha)
	a = m.M
	if as == 0 {
		e = B
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0+864)))
	hc = Fn2171(m, B, hb, as)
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
	o = Fn2626(m, gW, bi, bi)
	a = m.M
	if o == bi {
		f = bi
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = Fn3540(m, l0, gX)
	a = m.M
	if aq == 0 {
		e = o
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+820)))
	gZ = Fn2171(m, o, gY, aq)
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
	Fn2144(m, aq)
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
	g2 = Fn2171(m, o, g1, i)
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
	Fn2144(m, i)
	a = m.M
al:
	g3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ar = Fn3540(m, l0, g3)
	a = m.M
	if ar == 0 {
		e = o
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+908)))
	g5 = Fn2171(m, o, g4, ar)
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
	A = Fn2626(m, gP, bh, bh)
	a = m.M
	if A == bh {
		f = bh
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ao = Fn3540(m, l0, gQ)
	a = m.M
	if ao == 0 {
		e = A
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	gS = Fn2171(m, A, gR, ao)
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
	Fn2144(m, ao)
	a = m.M
am:
	gT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ap = Fn3540(m, l0, gT)
	a = m.M
	if ap == 0 {
		e = A
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	gV = Fn2171(m, A, gU, ap)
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
	N = Fn2626(m, gI, bg, bg)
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
	gL = Fn2171(m, N, gK, ab)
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
	Fn2144(m, ab)
	a = m.M
ap:
	gM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	an = Fn3539(m, l0, gM, 1591)
	a = m.M
	if an == 0 {
		e = N
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	gO = Fn2171(m, N, gN, an)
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
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
	if by == eh {
		goto bT
	}
	ir = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6]))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7]))) = is + -1
	Fn2197(m, by)
	a = m.M
	x = by
bU:
	if ag != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
bW:
	en = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ei = Fn4220(m, 20187664)
	a = m.M
	if ei == 0 {
		em = eh
		goto aq
	}
	x = ei
	goto bU
bV:
	ej = Fn2363(m, ag, 4)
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
	Fn2144(m, x)
	a = m.M
ar:
	it = Fn4137(m)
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
	f9 = Fn4220(m, 20187664)
	a = m.M
	if f9 == 0 {
		goto bX
	}
	aj = f9
	goto aZ
}
func Fn3564(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20198636
	}
	R = 16879720
	S = 0
	bf = m.G0
	b = bf - 112
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = Fn4108(m, p, bj, 16857192, b+16)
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
	c = Fn2626(m, bp, H, H)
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
	Fn4147(m, 16960581, 265)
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
	aj = Fn3576(m, l0, bw)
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
	Fn2144(m, bc)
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
	Fn2144(m, c)
	a = m.M
c:
	return 0
u:
	bm = *(*int32)(unsafe.Add(a, uint32(p+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	bn = base.I32_div_s(bm-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	V = b + 32
	bo = Fn12657(m, V, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto d
e:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+896)))
	bD = Fn2171(m, c, bC, k)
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
	Fn2144(m, k)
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
	Fn4147(m, 16960581, 265)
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
	aL = Fn3576(m, l0, bK)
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
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	if A == ao {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7]))) = bz + -1
	Fn2197(m, A)
	a = m.M
	j = A
G:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if x == W {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = br + -1
	Fn2197(m, x)
	a = m.M
	d = x
J:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
L:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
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
	X = Fn4220(m, 20187664)
	a = m.M
	if X == 0 {
		ab = W
		goto k
	}
	d = X
	goto J
K:
	Y = Fn2363(m, i, 4)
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
	Fn2144(m, d)
	a = m.M
l:
	bs = Fn4137(m)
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
	ap = Fn4220(m, 20187664)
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
	Fn2144(m, h)
	a = m.M
	goto d
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	bR = Fn2171(m, c, bQ, o)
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
	Fn2144(m, o)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = Fn3576(m, l0, bS)
	a = m.M
	if q == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+992)))
	bU = Fn2171(m, c, bT, q)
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
	Fn2144(m, q)
	a = m.M
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = Fn3539(m, l0, bV, 1600)
	a = m.M
	if r == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+816)))
	bX = Fn2171(m, c, bW, r)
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
	Fn2144(m, r)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = Fn3539(m, l0, bY, 1591)
	a = m.M
	if s == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+800)))
	b0 = Fn2171(m, c, bZ, s)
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
	Fn2144(m, s)
	a = m.M
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = Fn3576(m, l0, b1)
	a = m.M
	if t == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+804)))
	b3 = Fn2171(m, c, b2, t)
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
	Fn2144(m, t)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	u = Fn3539(m, l0, b4, 1591)
	a = m.M
	if u == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+696)))
	b6 = Fn2171(m, c, b5, u)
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
	Fn2144(m, u)
	a = m.M
r:
	return c
B:
	aP = 0
	aQ = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	if F == aQ {
		goto N
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = bN + -1
	Fn2197(m, F)
	a = m.M
	n = F
O:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	if C == ay {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = bF + -1
	Fn2197(m, C)
	a = m.M
	e = C
R:
	if l != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
T:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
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
	az = Fn4220(m, 20187664)
	a = m.M
	if az == 0 {
		aD = ay
		goto s
	}
	e = az
	goto R
S:
	aA = Fn2363(m, l, 4)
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
	Fn2144(m, e)
	a = m.M
t:
	bG = Fn4137(m)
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
	aR = Fn4220(m, 20187664)
	a = m.M
	if aR == 0 {
		goto U
	}
	n = aR
	goto O
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, S, b, g, s, T, n, t, U, V, W, X, Y, o, Z int32
	var aa, u, ab, ac, p, c, v, e, w, ad, ae, x, y, af, h, ag int32
	var ah, z, A, B, f, C, ai, aj, D, E, ak, i, al, am, F, G int32
	var an, j, ao, ap, H, I, aq, k, ar, as, J, K, at, l, au, av int32
	var L, N, d, O, P, Q, R int32
	_, _ = X, ab
	if l1 == 0 {
		return 20198636
	}
	q = 16879720
	r = 0
	S = m.G0
	b = S - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[4]))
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
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = Fn4108(m, g, W, 16857192, b+16)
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
	c = Fn2626(m, ac, p, p)
	a = m.M
	if c == p {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto o
	}
	e = 20198636
p:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	ae = Fn2171(m, c, ad, e)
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
	Fn2144(m, e)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = Fn3540(m, l0, af)
	a = m.M
	if h == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	ah = Fn2171(m, c, ag, h)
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
	Fn2144(m, h)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if B != 0 {
		goto r
	}
	f = 20198636
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	aj = Fn2171(m, c, ai, f)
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
	Fn2144(m, f)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Fn1648(m, ak)
	a = m.M
	if i == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	am = Fn2171(m, c, al, i)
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
	Fn2144(m, i)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = Fn1648(m, an)
	a = m.M
	if j == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	ap = Fn2171(m, c, ao, j)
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
	Fn2144(m, j)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = Fn1648(m, aq)
	a = m.M
	if k == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	as = Fn2171(m, c, ar, k)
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
	Fn2144(m, k)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = Fn1648(m, at)
	a = m.M
	if l == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	av = Fn2171(m, c, au, l)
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
	Fn2144(m, l)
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
	ab = Fn12657(m, u, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, u)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
	a = m.M
	goto d
c:
	goto d
r:
	f = B
	goto s
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, kH, bu, kI, Z, kJ, df, kK, dg, kL, dh, di, aN, bv, dj, kM int32
	var dk, kN, bw, bx, dl, kO, dm, kP, dn, do, dp, kQ, kR, dq, dr, kS int32
	var ds, kT, dt, du, j, dv, kU, kV, h, i, c, kW, dw, kX, dx, kY int32
	var dy, dz, dA, kZ, k0, k1, dB, k2, dC, dD, dE, k3, k4, dF, k5, dG int32
	var k6, dH, dI, dJ, k7, by, k8, dK, aO, k9, dL, la, dM, lb, dN, dO int32
	var lc, dP, ld, dQ, dR, dS, le, lf, dT, lg, dU, lh, dV, dW, dX, li int32
	var dY, lj, dZ, d0, bz, d1, d2, d3, lk, d4, d5, ll, d6, bA, lm, d7 int32
	var ln, d8, d9, ea, lo, lp, eb, lq, ec, lr, ed, ee, ef, ls, lt, eg int32
	var lu, eh, lv, ei, ej, ek, lw, el, lx, em, en, eo, ly, lz, ep, lA int32
	var eq, lB, er, es, et, lC, lD, eu, lE, ev, lF, ew, ex, ey, lG, lH int32
	var ez, lI, eA, lJ, eB, eC, aa, lK, lL, eD, lM, lN, r, bB, lO, lP int32
	var bC, eE, eF, bD, lQ, eG, eH, lR, eI, lS, eJ, lT, eK, eL, eM, eN int32
	var lU, lV, lW, eO, lX, eP, lY, eQ, eR, eS, eT, lZ, l3, l4, eU, ab int32
	var eV, eW, l5, eX, l6, eY, eZ, l7, e0, e1, l8, e2, l9, e3, ma, e4 int32
	var e5, e6, mb, mc, md, e7, me, e8, mf, e9, fa, fb, mg, mh, mi, fc int32
	var ac, mj, mk, fd, ml, mm, s, bE, mn, mo, bF, fe, ad, mp, mq, ff int32
	var mr, ms, t, bG, mt, mu, bH, fg, bI, bJ, fh, mv, mw, bK, fi, fj int32
	var mx, fk, my, fl, fm, fn, mz, mA, mB, fo, ae, mC, mD, fp, mE, mF int32
	var u, bL, mG, mH, bM, fq, af, mI, mJ, fr, mK, mL, v, bN, mM, mN int32
	var bO, fs, ft, mO, mP, bP, aP, fu, bQ, fv, mQ, mR, fw, aQ, ag, mS int32
	var mT, fx, mU, mV, w, bR, mW, mX, bS, fy, ah, mY, mZ, fz, m0, m1 int32
	var x, bT, m2, m3, bU, fA, fB, m4, m5, bV, aR, fC, bW, fD, m6, m7 int32
	var fE, aS, ai, m8, m9, fF, na, nb, y, bX, nc, nd, bY, fG, aj, ne int32
	var nf, fH, ng, nh, z, bZ, ni, nj, b0, fI, fJ, nk, nl, b1, aT, fK int32
	var b2, fL, nm, nn, fM, aU, ak, no, np, fN, nq, nr, A, b3, ns, nt int32
	var b4, fO, al, nu, nv, fP, nw, nx, B, b5, ny, nz, b6, fQ, nA, fR int32
	var nB, nC, fS, nD, fT, nE, fU, fV, fW, nF, nG, fX, nH, fY, nI, fZ int32
	var f0, f1, nJ, nK, b7, aV, f2, b8, f3, nL, nM, f4, aW, am, nN, nO int32
	var f5, nP, nQ, C, b9, nR, nS, ca, f6, nT, f7, nU, f8, nV, f9, ga int32
	var gb, nW, gc, nX, gd, ge, gf, nY, nZ, an, n0, n1, gg, n2, n3, D int32
	var cb, n4, n5, cc, gh, gi, n6, gj, n7, gk, gl, gm, n8, n9, ao, oa int32
	var ob, gn, oc, od, E, cd, oe, of, ce, gp, gq, og, gr, oh, gs, gt int32
	var gu, oi, gv, oj, gw, gx, gy, ok, ol, gz, om, gA, on, gB, gC, gD int32
	var oo, gE, op, gF, gG, cf, oq, cg, or, gH, os, ot, gI, ch, gJ, ci int32
	var ou, gK, ov, gL, ow, gM, ox, gN, gO, gP, oy, oz, gQ, gR, gS, oA int32
	var gT, oB, gU, gV, gW, oC, oD, cj, ck, oE, ap, gX, oF, aq, cl, oG int32
	var gY, oH, gZ, oI, oJ, cm, g0, cn, g1, oK, oL, g2, oM, aX, ar, oN int32
	var oO, g3, oP, oQ, F, co, oR, oS, cp, g4, as, oT, oU, g5, oV, oW int32
	var G, cq, oX, oY, cr, g6, g7, g8, g9, oZ, o0, o1, ha, cs, hb, hc int32
	var o2, hd, o3, he, hf, hg, o4, o5, o6, hh, ct, hi, o7, hj, o8, hk int32
	var hl, o9, hm, at, hn, pa, pb, au, pc, ho, hp, aY, av, pd, pe, hq int32
	var pf, pg, H, cu, ph, pi, cv, hr, hs, pj, ht, pk, hu, hv, hw, pl int32
	var pm, cw, hx, hy, pn, hz, po, hA, hB, pp, hC, aw, hD, pq, hE, pr int32
	var hF, hG, hH, ps, pt, ax, pu, hI, hJ, aZ, ay, pv, pw, hK, px, py int32
	var I, cx, pz, pA, cy, hL, hM, pB, pC, hN, az, pD, pE, hO, pF, pG int32
	var J, cz, pH, pI, cA, hP, hQ, hR, pJ, hS, pK, hT, hU, aA, hV, pL int32
	var pM, aB, pN, hW, hX, a0, pO, K, pP, cB, cC, pQ, pR, pS, cD, cE int32
	var hY, hZ, pT, pU, pV, h0, cF, pW, pX, pY, L, h1, cG, pZ, a1, cH int32
	var p0, p1, h2, p2, d, p3, a2, h3, h4, a3, p4, p5, p6, e, h5, cI int32
	var h6, p7, p8, h7, a4, h8, h9, a5, p9, qa, l, a6, qb, qc, ia, qd int32
	var ib, qe, ic, id, n, ie, ig, ih, ii, ij, N, cJ, ik, il, a7, im int32
	var in, a8, io, ip, cK, qf, a9, cL, qg, qh, iq, qi, f, qj, ba, ir int32
	var is, bb, qk, ql, qm, g, it, cM, iu, qn, qo, iv, bc, iw, ix, bd int32
	var qp, qq, o, be, qr, qs, iy, qt, iz, qu, iA, iB, p, iC, iD, iE int32
	var iF, iG, O, cN, iH, iI, bf, iJ, iK, bg, iL, iM, qv, bh, iN, qw int32
	var P, iO, qx, iP, iQ, qy, iR, qz, iS, bi, iT, iU, bj, cO, iV, qA int32
	var bk, qB, iW, qC, iX, iY, iZ, i0, qD, i1, qE, cP, aC, qF, qG, i2 int32
	var qH, qI, Q, cQ, qJ, qK, cR, i3, q, i4, i5, qL, R, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, cS, cT, qV, i6, qW, i7, i8, i9, qX, qY int32
	var aD, qZ, ja, jb, bl, jc, q0, bm, q1, jd, q2, je, jf, jg, jh, q3 int32
	var ji, q4, cU, jj, q5, jk, q6, jl, jm, jn, cV, q7, q8, jo, q9, ra int32
	var cW, rb, jp, rc, jq, jr, bn, js, rd, re, aE, rf, jt, ju, bo, jv int32
	var rg, rh, aF, ri, rj, jw, rk, rl, S, cX, rm, rn, cY, jx, jy, ro int32
	var rp, aG, rq, rr, jz, rs, rt, T, cZ, ru, rv, c0, jA, aH, rw, rx int32
	var jB, ry, rz, U, c1, rA, rB, c2, jC, jD, rC, rD, jE, jF, jG, rE int32
	var aI, rF, rG, jH, rH, rI, V, c3, rJ, rK, c4, jI, jJ, jK, rL, rM int32
	var aJ, rN, rO, jL, rP, rQ, W, c5, rR, rS, c6, jM, jN, rT, rU, jO int32
	var bp, jP, rV, rW, aK, rX, jQ, jR, bq, aL, rY, rZ, jS, r0, r1, X int32
	var c7, r2, r3, c8, jT, c9, da, jU, r4, r5, db, jV, jW, r6, jX, r7 int32
	var jY, jZ, j0, r8, r9, sa, j1, aM, sb, sc, j2, sd, se, Y, dc, sf int32
	var sg, dd, j3, j4, br, j5, sh, j6, si, j7, j8, j9, sj, ka, sk, kb int32
	var kc, kd, sl, sm, sn, ke, de, kf, so, kg, sp, kh, ki, kj, sq, sr int32
	var ss, kk, kl, st, km, su, kn, ko, kp, sv, kq, sw, kr, ks, kt, sx int32
	var ku, sy, kv, kw, kx, sz, sA, ky, sB, kz, sC, kA, kB, kC, sD, sE int32
	var kD, sF, kE, sG, kF, kG, sH, b int32
	var bs, bt int64
	var sI, sJ float64
	_, _, _, _, _, _ = kI, kJ, kW, k9, qP, qT
	k = -1
	kH = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch kH + k {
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
	case 5:
		goto bk
	case 6:
		goto bl
	case 7:
		goto bm
	case 8:
		goto bn
	case 9:
		goto bo
	case 10:
		goto bp
	case 11:
		goto bq
	case 12:
		goto br
	case 13:
		goto bs
	case 14:
		goto bt
	case 15:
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
	case 21:
		goto bA
	case 22:
		goto bB
	case 23:
		goto bC
	case 24:
		goto bD
	case 25:
		goto bE
	case 26:
		goto bF
	case 27:
		goto bG
	case 28:
		goto bH
	default:
	}
	sH = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, sH, 16944686)
	a = m.M
	b = k
a:
	return b
b:
	return 0
bg:
	if l2 == 0 {
		goto bI
	}
	kt = 17041891
	sx = Fn12685(m, kt)
	a = m.M
	ku = l0 + 20
	sy = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = 0
	kw = Fn3124(m, l0, kt, sx, 1, kv, kv)
	a = m.M
	if -1 < kw {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = sy
bJ:
	if kw == -1 {
		b = -1
		goto a
	}
bI:
	kx = -1
	sz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sA = Fn3642(m, l0, sz, 15)
	a = m.M
	if sA == kx {
		b = kx
		goto a
	}
	ky = 17052537
	sB = Fn12685(m, ky)
	a = m.M
	kz = l0 + 20
	sC = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = 0
	kB = Fn3124(m, l0, ky, sB, 1, kA, kA)
	a = m.M
	if -1 < kB {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = sC
bK:
	if kB == -1 {
		b = -1
		goto a
	}
	kC = -1
	sD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	sE = Fn3642(m, l0, sD, 15)
	a = m.M
	if sE == kC {
		b = kC
		goto a
	}
	if l2 == 0 {
		goto b
	}
	kD = 17041889
	sF = Fn12685(m, kD)
	a = m.M
	kE = l0 + 20
	sG = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = 0
	kG = Fn3124(m, l0, kD, sF, 1, kF, kF)
	a = m.M
	if -1 < kG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = sG
bL:
	if kG != -1 {
		goto b
	}
	b = -1
	goto a
bG:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j4 == 0 {
		goto bM
	}
	br = *(*int32)(unsafe.Add(a, uint32(j4)))
	if br != 0 {
		goto bN
	}
bM:
	j5 = 17040221
	sh = Fn12685(m, j5)
	a = m.M
	j6 = l0 + 20
	si = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = 0
	j8 = Fn3124(m, l0, j5, sh, 1, j7, j7)
	a = m.M
	if -1 < j8 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = si
bO:
	return j8
bF:
	aL = 91
	rY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rY) < uint32(aL) {
		goto bP
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rZ-jS {
		X = jS
		goto J
	}
bP:
	r0 = Fn2996(m, l0, 1, aL)
	a = m.M
	if 0 <= r0 {
		goto bQ
	}
	jT = -1
bR:
	if jT == -1 {
		b = k
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c9 == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da < 1 {
		goto e
	}
	jU = -1
	r4 = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	r5 = Fn3642(m, l0, r4, 1)
	a = m.M
	if r5 == jU {
		b = jU
		goto a
	}
	if da == 1 {
		goto e
	}
	db = 12
	jV = da + -1
bS:
	jW = 17053331
	r6 = Fn12685(m, jW)
	a = m.M
	jX = l0 + 20
	r7 = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = 0
	jZ = Fn3124(m, l0, jW, r6, 1, jY, jY)
	a = m.M
	if -1 < jZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = r7
bT:
	if jZ == -1 {
		goto bU
	}
	j0 = -1
	r8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8+db)))
	sa = Fn3642(m, l0, r9, 1)
	a = m.M
	if sa == j0 {
		b = j0
		goto a
	}
	j1 = jV + -1
	if j1 == 0 {
		goto e
	}
	db = db + 4
	jV = j1
	goto bS
bE:
	jO = 4
	bp = *(*int32)(unsafe.Add(a, uint32(l1+jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(bp+jO)))
	if jP != 20225472 {
		goto bV
	}
	rV = Fn3003(m, l0, bp)
	a = m.M
	bq = rV
m:
	return bq
bH:
	jF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if jF == 0 {
		goto bW
	}
	jG = -1
	rE = Fn3642(m, l0, jF, 1)
	a = m.M
	if rE == jG {
		b = jG
		goto a
	}
bW:
	aI = 58
	rF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rF) < uint32(aI) {
		goto bX
	}
	rG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rG-jH {
		V = jH
		goto K
	}
bX:
	rH = Fn2996(m, l0, 1, aI)
	a = m.M
	if 0 <= rH {
		goto bY
	}
	jI = -1
bZ:
	if jI == -1 {
		b = -1
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if jJ == 0 {
		goto b0
	}
	jK = -1
	rL = Fn3642(m, l0, jJ, 1)
	a = m.M
	if rL == jK {
		b = jK
		goto a
	}
b0:
	rM = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if rM == 0 {
		goto b
	}
	aJ = 58
	rN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rN) < uint32(aJ) {
		goto b1
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rO-jL {
		W = jL
		goto L
	}
b1:
	rP = Fn2996(m, l0, 1, aJ)
	a = m.M
	if 0 <= rP {
		goto b2
	}
	jM = -1
b3:
	if jM == -1 {
		b = -1
		goto a
	}
	jN = -1
	rT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	rU = Fn3642(m, l0, rT, 1)
	a = m.M
	if rU != jN {
		goto b
	}
	b = jN
	goto a
bD:
	aH = 42
	rw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rw) < uint32(aH) {
		goto b4
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rx-jB {
		U = jB
		goto M
	}
b4:
	ry = Fn2996(m, l0, 1, aH)
	a = m.M
	if 0 <= ry {
		goto b5
	}
	jC = -1
b6:
	if jC == -1 {
		b = -1
		goto a
	}
	jD = -1
	rC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	rD = Fn3642(m, l0, rC, 6)
	a = m.M
	if rD == jD {
		goto b7
	}
	jE = 0
b8:
	return jE
bC:
	jv = -1
	rg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	rh = Fn3642(m, l0, rg, 15)
	a = m.M
	if rh == jv {
		b = jv
		goto a
	}
	aF = 91
	ri = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ri) < uint32(aF) {
		goto b9
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rj-jw {
		S = jw
		goto N
	}
b9:
	rk = Fn2996(m, l0, 1, aF)
	a = m.M
	if 0 <= rk {
		goto ca
	}
	jx = -1
cb:
	if jx == -1 {
		b = -1
		goto a
	}
	jy = -1
	ro = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	rp = Fn3642(m, l0, ro, 0)
	a = m.M
	if rp == jy {
		b = jy
		goto a
	}
	aG = 93
	rq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rq) < uint32(aG) {
		goto cc
	}
	rr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rr-jz {
		T = jz
		goto O
	}
cc:
	rs = Fn2996(m, l0, 1, aG)
	a = m.M
	if 0 <= rs {
		goto cd
	}
	jA = -1
ce:
	return jA
bB:
	jn = -1
	cV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q7 = Fn3642(m, l0, cV, 15)
	a = m.M
	if q7 == jn {
		b = jn
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if q8 != 22 {
		goto P
	}
	jo = 4
	q9 = *(*int32)(unsafe.Add(a, uint32(cV+jo)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9+jo)))
	if ra != 20189268 {
		goto P
	}
	cW = 17022384
cf:
	rb = Fn12685(m, cW)
	a = m.M
	jp = l0 + 20
	rc = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = 0
	jr = Fn3124(m, l0, cW, rb, 1, jq, jq)
	a = m.M
	if -1 < jr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = rc
cg:
	if jr == -1 {
		b = -1
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	js = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if js != 20225472 {
		goto ch
	}
	rd = Fn3003(m, l0, bn)
	a = m.M
	bo = rd
n:
	return bo
bx:
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i4 = 20305228
	i5 = 1
	qL = m.G0
	R = qL - 32
	m.G0 = R
	qM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM+87))))
	if qN&16 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	qO = *(*int32)(unsafe.Add(a, _consts[9]))
	qP = Fn4103(m, qO, 16974082, R)
	a = m.M
	cS = -2
Q:
	m.G0 = R + 32
	if cS != 0 {
		goto cj
	}
	cT = 17051867
ck:
	qV = Fn12685(m, cT)
	a = m.M
	i6 = l0 + 20
	qW = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = 0
	i8 = Fn3124(m, l0, cT, qV, 1, i7, i7)
	a = m.M
	if -1 < i8 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = qW
cl:
	if i8 == -1 {
		b = -1
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if i9 != 20225472 {
		goto cm
	}
	qX = Fn3003(m, l0, q)
	a = m.M
	bl = qX
o:
	if bl == -1 {
		b = -1
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if jc < 0 {
		goto R
	}
	switch jc + -97 {
	case 0:
		bm = 16963030
		goto p
	default:
	case 17:
		goto cn
	case 18:
		goto co
	}
	q0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, q0, 16944710)
	a = m.M
	return -1
bw:
	qv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bh = Fn2995(m, 256)
	a = m.M
	if bh != 0 {
		goto cp
	}
	cO = -1
S:
	if cO == -1 {
		b = -1
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if iV < 0 {
		goto T
	}
	switch iV + -97 {
	case 0:
		bk = 16963030
		goto q
	default:
	case 17:
		goto cq
	case 18:
		goto cr
	}
	qA = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, qA, 16944710)
	a = m.M
	return -1
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qf = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	if cL == qf {
		goto cs
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10]))) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11]))) = qh + -1
	f = cL
ct:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(f))) = bt
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 127
	qj = Fn2996(m, f, 256, 127)
	a = m.M
	if -1 < qj {
		goto cu
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ir {
		goto r
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = is
	if is != 0 {
		goto r
	}
	Fn2144(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	qk = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
	if qk != 0 {
		goto cv
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(f))) = ql
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10]))) = f
	g = 0
s:
	if g == 0 {
		b = k
		goto a
	}
	if cK == 0 {
		goto t
	}
	it = *(*int32)(unsafe.Add(a, uint32(cK)))
	if it < 1 {
		goto t
	}
	cM = cK + 8
	iu = it
cw:
	qn = *(*int32)(unsafe.Add(a, uint32(cM)))
	qo = Fn3647(m, g, qn, 0)
	a = m.M
	if qo == -1 {
		goto cx
	}
	iv = iu + -1
	if iv == 0 {
		goto t
	}
	cM = cM + 4
	iu = iv
	goto cw
by:
	cG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	pZ = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[10])))
	if cH == pZ {
		goto cy
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[10]))) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[11]))) = p1 + -1
	d = cH
cz:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 127
	p3 = Fn2996(m, d, 256, 127)
	a = m.M
	if -1 < p3 {
		goto cA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h3 {
		goto u
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h4
	if h4 != 0 {
		goto u
	}
	Fn2144(m, a2)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	p4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[11])))
	if p4 != 0 {
		goto cB
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d))) = p5
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10]))) = d
	e = 0
v:
	if e == 0 {
		b = k
		goto a
	}
	if cG == 0 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if h5 < 1 {
		goto w
	}
	cI = cG + 8
	h6 = h5
cC:
	p7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	p8 = Fn3647(m, e, p7, 0)
	a = m.M
	if p8 == -1 {
		goto cD
	}
	h7 = h6 + -1
	if h7 == 0 {
		goto w
	}
	cI = cI + 4
	h6 = h7
	goto cC
bA:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if hQ != 20214836 {
		goto cE
	}
	hR = 17019357
	pJ = Fn12685(m, hR)
	a = m.M
	hS = l0 + 20
	pK = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = 0
	hU = Fn3124(m, l0, hR, pJ, 1, hT, hT)
	a = m.M
	if -1 < hU {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = pK
cF:
	return hU
bv:
	gW = -1
	oC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	oD = Fn3642(m, l0, oC, 15)
	a = m.M
	if oD == gW {
		b = gW
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ck == cj {
		ap = cj
		goto cG
	}
	oE = *(*int32)(unsafe.Add(a, uint32(ck)))
	ap = oE
cG:
	gX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if gX == 0 {
		aq = cj
		goto cH
	}
	oF = *(*int32)(unsafe.Add(a, uint32(gX)))
	aq = oF
cH:
	if ap != 1 {
		goto U
	}
	if aq != 0 {
		goto U
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	oG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if oG != 12 {
		goto cI
	}
	gY = -1
	oH = Fn3002(m, l0, 40)
	a = m.M
	if oH == gY {
		aX = gY
		goto x
	}
	gZ = -1
	oI = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	oJ = Fn3642(m, l0, oI, 1)
	a = m.M
	if oJ == gZ {
		aX = gZ
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	if cm == 0 {
		goto V
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if g0 < 1 {
		goto V
	}
	cn = cm + 8
	g1 = g0
cJ:
	oK = *(*int32)(unsafe.Add(a, uint32(cn)))
	oL = Fn3651(m, l0, oK)
	a = m.M
	if oL == -1 {
		aX = -1
		goto x
	}
	g2 = g1 + -1
	if g2 != 0 {
		cn = cn + 4
		g1 = g2
		goto cJ
	}
V:
	oM = Fn3002(m, l0, 41)
	a = m.M
	aX = oM
x:
	return aX
bu:
	if uint32(l2) < 6 {
		goto cK
	}
	gD = 17041891
	oo = Fn12685(m, gD)
	a = m.M
	gE = l0 + 20
	op = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = 0
	gG = Fn3124(m, l0, gD, oo, 1, gF, gF)
	a = m.M
	if -1 < gG {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = op
cL:
	if gG == -1 {
		b = -1
		goto a
	}
cK:
	cf = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cf != 0 {
		goto cM
	}
	cg = 0
cN:
	or = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	gH = -1
	os = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ot = Fn3642(m, l0, os, 6)
	a = m.M
	if ot == gH {
		b = gH
		goto a
	}
	if cg < 1 {
		goto W
	}
	gI = 8
	ch = or + gI
	gJ = cg
	ci = cf + gI
cO:
	ou = *(*int32)(unsafe.Add(a, uint32(ch)))
	gK = ou + -1
	if uint32(gK) < 10 {
		goto cP
	}
	ov = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ov, 16944659)
	a = m.M
	return -1
br:
	if l2 != 15 {
		goto cQ
	}
	gq = 17041891
	og = Fn12685(m, gq)
	a = m.M
	gr = l0 + 20
	oh = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = 0
	gt = Fn3124(m, l0, gq, og, 1, gs, gs)
	a = m.M
	if -1 < gt {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = oh
cR:
	if gt == -1 {
		b = -1
		goto a
	}
cQ:
	gu = 17051898
	oi = Fn12685(m, gu)
	a = m.M
	gv = l0 + 20
	oj = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = 0
	gx = Fn3124(m, l0, gu, oi, 1, gw, gw)
	a = m.M
	if -1 < gx {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = oj
cS:
	if gx == -1 {
		b = -1
		goto a
	}
	gy = -1
	ok = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ol = Fn3642(m, l0, ok, 15)
	a = m.M
	if ol == gy {
		b = gy
		goto a
	}
	if l2 != 15 {
		goto b
	}
	gz = 17041889
	om = Fn12685(m, gz)
	a = m.M
	gA = l0 + 20
	on = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = 0
	gC = Fn3124(m, l0, gz, om, 1, gB, gB)
	a = m.M
	if -1 < gC {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = on
cT:
	if gC != -1 {
		goto b
	}
	b = -1
	goto a
bt:
	gi = 17052280
	n6 = Fn12685(m, gi)
	a = m.M
	gj = l0 + 20
	n7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = 0
	gl = Fn3124(m, l0, gi, n6, 1, gk, gk)
	a = m.M
	if -1 < gl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = n7
cU:
	if gl == -1 {
		b = -1
		goto a
	}
	gm = -1
	n8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n9 = Fn3642(m, l0, n8, 1)
	a = m.M
	if n9 == gm {
		b = gm
		goto a
	}
	ao = 41
	oa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(oa) < uint32(ao) {
		goto cV
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	gn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ob-gn {
		E = gn
		goto X
	}
cV:
	oc = Fn2996(m, l0, 1, ao)
	a = m.M
	if 0 <= oc {
		goto cW
	}
	gp = -1
cX:
	return gp
bs:
	nT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if nT != 0 {
		goto cY
	}
	f7 = 17035010
	nU = Fn12685(m, f7)
	a = m.M
	f8 = l0 + 20
	nV = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = 0
	ga = Fn3124(m, l0, f7, nU, 1, f9, f9)
	a = m.M
	if -1 < ga {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = nV
cZ:
	return ga
bp:
	al = 123
	nu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(nu) < uint32(al) {
		goto c0
	}
	nv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < nv-fP {
		B = fP
		goto Y
	}
c0:
	nw = Fn2996(m, l0, 1, al)
	a = m.M
	if 0 <= nw {
		goto c1
	}
	fQ = -1
c2:
	if fQ == -1 {
		b = -1
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if nA == 0 {
		goto c3
	}
	fR = -1
	nB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nC = Fn3642(m, l0, nB, 1)
	a = m.M
	if nC == fR {
		b = fR
		goto a
	}
	fS = 17053073
	nD = Fn12685(m, fS)
	a = m.M
	fT = l0 + 20
	nE = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = 0
	fV = Fn3124(m, l0, fS, nD, 1, fU, fU)
	a = m.M
	if -1 < fV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = nE
c4:
	if fV == -1 {
		b = -1
		goto a
	}
	fW = -1
	nF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	nG = Fn3642(m, l0, nF, 1)
	a = m.M
	if nG != fW {
		goto Z
	}
	b = fW
	goto a
bo:
	aj = 123
	ne = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ne) < uint32(aj) {
		goto c5
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < nf-fH {
		z = fH
		goto aa
	}
c5:
	ng = Fn2996(m, l0, 1, aj)
	a = m.M
	if 0 <= ng {
		goto c6
	}
	fI = -1
c7:
	if fI == -1 {
		b = -1
		goto a
	}
	fJ = -1
	nk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nl = Fn3642(m, l0, nk, 1)
	a = m.M
	if nl == fJ {
		b = fJ
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = 0
	if b1 == aT {
		aU = aT
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fK < 1 {
		aU = aT
		goto f
	}
	b2 = b1 + 8
	fL = fK
c8:
	nm = *(*int32)(unsafe.Add(a, uint32(b2)))
	nn = Fn3651(m, l0, nm)
	a = m.M
	if nn == -1 {
		goto c9
	}
	fM = fL + -1
	if fM == 0 {
		aU = aT
		goto f
	}
	b2 = b2 + 4
	fL = fM
	goto c8
bn:
	ah = 91
	mY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mY) < uint32(ah) {
		goto da
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mZ-fz {
		x = fz
		goto ab
	}
da:
	m0 = Fn2996(m, l0, 1, ah)
	a = m.M
	if 0 <= m0 {
		goto db
	}
	fA = -1
dc:
	if fA == -1 {
		b = -1
		goto a
	}
	fB = -1
	m4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	m5 = Fn3642(m, l0, m4, 1)
	a = m.M
	if m5 == fB {
		b = fB
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aR = 0
	if bV == aR {
		aS = aR
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if fC < 1 {
		aS = aR
		goto g
	}
	bW = bV + 8
	fD = fC
dd:
	m6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	m7 = Fn3651(m, l0, m6)
	a = m.M
	if m7 == -1 {
		goto de
	}
	fE = fD + -1
	if fE == 0 {
		aS = aR
		goto g
	}
	bW = bW + 4
	fD = fE
	goto dd
bq:
	af = 40
	mI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mI) < uint32(af) {
		goto df
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mJ-fr {
		v = fr
		goto ac
	}
df:
	mK = Fn2996(m, l0, 1, af)
	a = m.M
	if 0 <= mK {
		goto dg
	}
	fs = -1
dh:
	if fs == -1 {
		b = -1
		goto a
	}
	ft = -1
	mO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mP = Fn3642(m, l0, mO, 1)
	a = m.M
	if mP == ft {
		b = ft
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aP = 0
	if bP == aP {
		aQ = aP
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if fu < 1 {
		aQ = aP
		goto h
	}
	bQ = bP + 8
	fv = fu
di:
	mQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	mR = Fn3651(m, l0, mQ)
	a = m.M
	if mR == -1 {
		goto dj
	}
	fw = fv + -1
	if fw == 0 {
		aQ = aP
		goto h
	}
	bQ = bQ + 4
	fv = fw
	goto di
bm:
	ad = 123
	mp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mp) < uint32(ad) {
		goto dk
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mq-ff {
		t = ff
		goto ad
	}
dk:
	mr = Fn2996(m, l0, 1, ad)
	a = m.M
	if 0 <= mr {
		goto dl
	}
	fg = -1
dm:
	if fg == -1 {
		b = -1
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bI == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ < 1 {
		goto i
	}
	fh = -1
	mv = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	mw = Fn3642(m, l0, mv, 1)
	a = m.M
	if mw == fh {
		b = fh
		goto a
	}
	if bJ == 1 {
		goto i
	}
	bK = 12
	fi = bJ + -1
dn:
	fj = 17053331
	mx = Fn12685(m, fj)
	a = m.M
	fk = l0 + 20
	my = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = 0
	fm = Fn3124(m, l0, fj, mx, 1, fl, fl)
	a = m.M
	if -1 < fm {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = my
do:
	if fm == -1 {
		goto dp
	}
	fn = -1
	mz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz+bK)))
	mB = Fn3642(m, l0, mA, 1)
	a = m.M
	if mB == fn {
		b = fn
		goto a
	}
	fo = fi + -1
	if fo == 0 {
		goto i
	}
	bK = bK + 4
	fi = fo
	goto dn
bl:
	aa = 123
	lK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(lK) < uint32(aa) {
		goto dq
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	eD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < lL-eD {
		r = eD
		goto ae
	}
dq:
	lM = Fn2996(m, l0, 1, aa)
	a = m.M
	if 0 <= lM {
		goto dr
	}
	eE = -1
ds:
	if eE == -1 {
		b = -1
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eF == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(eF)))
	if bD < 1 {
		goto j
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(lQ+8)))
	if eG == 0 {
		goto dt
	}
	eH = -1
	lR = Fn3642(m, l0, eG, 1)
	a = m.M
	if lR == eH {
		b = eH
		goto a
	}
	eI = 17053073
	lS = Fn12685(m, eI)
	a = m.M
	eJ = l0 + 20
	lT = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = 0
	eL = Fn3124(m, l0, eI, lS, 1, eK, eK)
	a = m.M
	if -1 < eL {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = lT
du:
	if eL == -1 {
		b = -1
		goto a
	}
	eM = -1
	eN = 8
	lU = *(*int32)(unsafe.Add(a, uint32(l1+eN)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU+eN)))
	lW = Fn3642(m, l0, lV, 1)
	a = m.M
	if lW != eM {
		goto af
	}
	b = eM
	goto a
bk:
	if uint32(l2) < 2 {
		goto dv
	}
	ek = 17041891
	lw = Fn12685(m, ek)
	a = m.M
	el = l0 + 20
	lx = *(*int32)(unsafe.Add(a, uint32(el)))
	em = 0
	en = Fn3124(m, l0, ek, lw, 1, em, em)
	a = m.M
	if -1 < en {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lx
dw:
	if en == -1 {
		b = -1
		goto a
	}
dv:
	eo = -1
	ly = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lz = Fn3642(m, l0, ly, 2)
	a = m.M
	if lz == eo {
		b = eo
		goto a
	}
	ep = 17052293
	lA = Fn12685(m, ep)
	a = m.M
	eq = l0 + 20
	lB = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 0
	es = Fn3124(m, l0, ep, lA, 1, er, er)
	a = m.M
	if -1 < es {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = lB
dx:
	if es == -1 {
		b = -1
		goto a
	}
	et = -1
	lC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	lD = Fn3642(m, l0, lC, 2)
	a = m.M
	if lD == et {
		b = et
		goto a
	}
	eu = 17052298
	lE = Fn12685(m, eu)
	a = m.M
	ev = l0 + 20
	lF = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = 0
	ex = Fn3124(m, l0, eu, lE, 1, ew, ew)
	a = m.M
	if -1 < ex {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = lF
dy:
	if ex == -1 {
		b = -1
		goto a
	}
	ey = -1
	lG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	lH = Fn3642(m, l0, lG, 1)
	a = m.M
	if lH == ey {
		b = ey
		goto a
	}
	if uint32(l2) < 2 {
		goto b
	}
	ez = 17041889
	lI = Fn12685(m, ez)
	a = m.M
	eA = l0 + 20
	lJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = 0
	eC = Fn3124(m, l0, ez, lI, 1, eB, eB)
	a = m.M
	if -1 < eC {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = lJ
dz:
	if eC != -1 {
		goto b
	}
	b = -1
	goto a
bj:
	if uint32(l2) < 2 {
		goto dA
	}
	dX = 17041891
	li = Fn12685(m, dX)
	a = m.M
	dY = l0 + 20
	lj = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = 0
	d0 = Fn3124(m, l0, dX, li, 1, dZ, dZ)
	a = m.M
	if -1 < d0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = lj
dB:
	if d0 == -1 {
		b = -1
		goto a
	}
dA:
	bz = 0
	d1 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+d1)))
	if d3 == bz {
		d4 = bz
		goto dC
	}
	lk = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = lk
dC:
	d5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d5 == 0 {
		d6 = bz
		goto dD
	}
	ll = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = ll
dD:
	if d4 == 0-d6 {
		goto dE
	}
	bA = 17052462
dF:
	lm = Fn12685(m, bA)
	a = m.M
	d7 = l0 + 20
	ln = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = 0
	d9 = Fn3124(m, l0, bA, lm, 1, d8, d8)
	a = m.M
	if -1 < d9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ln
dG:
	if d9 == -1 {
		b = -1
		goto a
	}
	ea = -1
	lo = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	lp = Fn3643(m, l0, lo)
	a = m.M
	if lp == ea {
		b = ea
		goto a
	}
	eb = 17053073
	lq = Fn12685(m, eb)
	a = m.M
	ec = l0 + 20
	lr = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = 0
	ee = Fn3124(m, l0, eb, lq, 1, ed, ed)
	a = m.M
	if -1 < ee {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = lr
dH:
	if ee == -1 {
		b = -1
		goto a
	}
	ef = -1
	ls = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lt = Fn3642(m, l0, ls, 1)
	a = m.M
	if lt == ef {
		b = ef
		goto a
	}
	if uint32(l2) < 2 {
		goto b
	}
	eg = 17041889
	lu = Fn12685(m, eg)
	a = m.M
	eh = l0 + 20
	lv = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = 0
	ej = Fn3124(m, l0, eg, lu, 1, ei, ei)
	a = m.M
	if -1 < ej {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = lv
dI:
	if ej != -1 {
		goto b
	}
	b = -1
	goto a
bi:
	dJ = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(l1+dJ)))
	by = k7 + -1
	if uint32(by) < uint32(dJ) {
		goto dJ
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, k8, 16861638)
	a = m.M
	return -1
bh:
	j = 0
	dv = 10
	kU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch kU + -1 {
	case 0:
		h = j
		i = 17053334
		c = dv
		goto c
	case 1:
		goto dK
	case 2:
		goto dL
	case 3:
		goto dM
	case 4:
		goto dN
	case 5:
		goto dO
	case 6:
		goto dP
	case 7:
		goto dQ
	case 8:
		goto dR
	case 9:
		goto dS
	case 10:
		goto dT
	case 11:
		goto dU
	case 12:
		goto dV
	default:
	}
	kV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, kV, 16861661)
	a = m.M
	return -1
bf:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	kI = base.B2i32(bu == 1)
	if bu == 1 {
		goto dW
	}
	Z = 2
dX:
	kJ = base.B2i32(uint32(l2) <= uint32(Z))
	if uint32(l2) <= uint32(Z) {
		goto dY
	}
	df = 17041891
	kK = Fn12685(m, df)
	a = m.M
	dg = l0 + 20
	kL = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = 0
	di = Fn3124(m, l0, df, kK, 1, dh, dh)
	a = m.M
	if -1 < di {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = kL
dZ:
	if di == -1 {
		b = -1
		goto a
	}
dY:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aN == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bv < 1 {
		goto k
	}
	dj = -1
	kM = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	dk = Z + 1
	kN = Fn3642(m, l0, kM, dk)
	a = m.M
	if kN == dj {
		b = dj
		goto a
	}
	if bv == 1 {
		goto k
	}
	if bu == 1 {
		goto d0
	}
	bw = 17052266
d1:
	bx = aN + 12
	dl = bv + -1
d2:
	kO = Fn12685(m, bw)
	a = m.M
	dm = l0 + 20
	kP = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = 0
	do = Fn3124(m, l0, bw, kO, 1, dn, dn)
	a = m.M
	if -1 < do {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = kP
d3:
	if do == -1 {
		goto d4
	}
	dp = -1
	kQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	kR = Fn3642(m, l0, kQ, dk)
	a = m.M
	if kR == dp {
		b = dp
		goto a
	}
	dq = dl + -1
	if dq == 0 {
		goto k
	}
	bx = bx + 4
	dl = dq
	goto d2
dW:
	Z = 3
	goto dX
k:
	if uint32(l2) <= uint32(Z) {
		goto b
	}
	dr = 17041889
	kS = Fn12685(m, dr)
	a = m.M
	ds = l0 + 20
	kT = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = 0
	du = Fn3124(m, l0, dr, kS, 1, dt, dt)
	a = m.M
	if -1 < du {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = kT
d5:
	if du == -1 {
		b = -1
		goto a
	}
	goto b
d0:
	bw = 17052427
	goto d1
d4:
	return -1
c:
	kW = base.B2i32(uint32(l2) <= uint32(c))
	if uint32(l2) <= uint32(c) {
		goto d6
	}
	dw = 17041891
	kX = Fn12685(m, dw)
	a = m.M
	dx = l0 + 20
	kY = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = 0
	dz = Fn3124(m, l0, dw, kX, 1, dy, dy)
	a = m.M
	if -1 < dz {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = kY
d7:
	if dz == -1 {
		b = -1
		goto a
	}
d6:
	dA = -1
	kZ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k0 = Fn3642(m, l0, kZ, c+h)
	a = m.M
	if k0 == dA {
		b = dA
		goto a
	}
	k1 = Fn12685(m, i)
	a = m.M
	dB = l0 + 20
	k2 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = 0
	dD = Fn3124(m, l0, i, k1, 1, dC, dC)
	a = m.M
	if -1 < dD {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = k2
d8:
	if dD == -1 {
		b = -1
		goto a
	}
	dE = -1
	k3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	k4 = Fn3642(m, l0, k3, c+(h^1))
	a = m.M
	if k4 == dE {
		b = dE
		goto a
	}
	if uint32(l2) <= uint32(c) {
		goto b
	}
	dF = 17041889
	k5 = Fn12685(m, dF)
	a = m.M
	dG = l0 + 20
	k6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = 0
	dI = Fn3124(m, l0, dF, k5, 1, dH, dH)
	a = m.M
	if -1 < dI {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = k6
d9:
	if dI != -1 {
		goto b
	}
	b = -1
	goto a
dK:
	h = j
	i = 17053262
	c = dv
	goto c
dP:
	h = 1
	i = 17053338
	c = 13
	goto c
dV:
	h = j
	i = 17053076
	c = 11
	goto c
dU:
	h = j
	i = 17053357
	c = 8
	goto c
dT:
	h = j
	i = 17052470
	c = 7
	goto c
dS:
	h = j
	i = 17051863
	c = 6
	goto c
dR:
	h = j
	i = 17052513
	c = 9
	goto c
dQ:
	h = j
	i = 17052642
	c = 9
	goto c
dO:
	h = j
	i = 17053361
	c = 11
	goto c
dN:
	h = j
	i = 17053081
	c = 11
	goto c
dM:
	h = j
	i = 17052504
	c = 11
	goto c
dL:
	h = j
	i = 17053343
	c = 11
	goto c
dJ:
	dK = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[12])))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[13]))))
	k9 = base.B2i32(uint32(l2) <= uint32(aO))
	if uint32(l2) <= uint32(aO) {
		goto ea
	}
	dL = 17041891
	la = Fn12685(m, dL)
	a = m.M
	dM = l0 + 20
	lb = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	dO = Fn3124(m, l0, dL, la, 1, dN, dN)
	a = m.M
	if -1 < dO {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lb
eb:
	if dO == -1 {
		b = -1
		goto a
	}
ea:
	lc = Fn12685(m, dK)
	a = m.M
	dP = l0 + 20
	ld = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = 0
	dR = Fn3124(m, l0, dK, lc, 1, dQ, dQ)
	a = m.M
	if -1 < dR {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = ld
ec:
	if dR == -1 {
		b = -1
		goto a
	}
	dS = -1
	le = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lf = Fn3642(m, l0, le, aO)
	a = m.M
	if lf == dS {
		b = dS
		goto a
	}
	if uint32(l2) <= uint32(aO) {
		goto b
	}
	dT = 17041889
	lg = Fn12685(m, dT)
	a = m.M
	dU = l0 + 20
	lh = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = 0
	dW = Fn3124(m, l0, dT, lg, 1, dV, dV)
	a = m.M
	if -1 < dW {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = lh
ed:
	if dW != -1 {
		goto b
	}
	b = -1
	goto a
dE:
	bA = 16962840
	goto dF
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch lO + -1 {
	case 0:
		goto ee
	case 1:
		goto ef
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bB+r<<2))) = aa
	bC = r
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bC + 1
	eE = 0
	goto ds
dr:
	lN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = lN
	goto ae
ef:
	*(*uint16)(unsafe.Add(a, uint32(bB+r<<1))) = uint16(aa)
	bC = r
	goto ag
ee:
	*(*uint8)(unsafe.Add(a, uint32(bB+r))) = uint8(aa)
	lP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bC = lP
	goto ag
j:
	ac = 125
	mj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mj) < uint32(ac) {
		goto eg
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mk-fd {
		s = fd
		goto ah
	}
eg:
	ml = Fn2996(m, l0, 1, ac)
	a = m.M
	if 0 <= ml {
		goto eh
	}
	fe = -1
ei:
	return fe
af:
	if bD == 1 {
		goto j
	}
	eU = l1 + 8
	ab = 12
	eV = bD + -1
ej:
	eW = 17053331
	l5 = Fn12685(m, eW)
	a = m.M
	eX = l0 + 20
	l6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = 0
	eZ = Fn3124(m, l0, eW, l5, 1, eY, eY)
	a = m.M
	if -1 < eZ {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = l6
ek:
	if eZ != -1 {
		goto el
	}
	return -1
dt:
	eO = 17022580
	lX = Fn12685(m, eO)
	a = m.M
	eP = l0 + 20
	lY = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = 0
	eR = Fn3124(m, l0, eO, lX, 1, eQ, eQ)
	a = m.M
	if -1 < eR {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = lY
em:
	if eR == -1 {
		b = -1
		goto a
	}
	eS = -1
	eT = 8
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+eT)))
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ+eT)))
	l4 = Fn3642(m, l0, l3, 6)
	a = m.M
	if l4 == eS {
		b = eS
		goto a
	}
	goto af
el:
	l7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l7+ab)))
	if e0 == 0 {
		goto en
	}
	e1 = -1
	l8 = Fn3642(m, l0, e0, 1)
	a = m.M
	if l8 == e1 {
		b = e1
		goto a
	}
	e2 = 17053073
	l9 = Fn12685(m, e2)
	a = m.M
	e3 = l0 + 20
	ma = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = 0
	e5 = Fn3124(m, l0, e2, l9, 1, e4, e4)
	a = m.M
	if -1 < e5 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = ma
eo:
	if e5 == -1 {
		b = -1
		goto a
	}
	e6 = -1
	mb = *(*int32)(unsafe.Add(a, uint32(eU)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+ab)))
	md = Fn3642(m, l0, mc, 1)
	a = m.M
	if md == e6 {
		b = e6
		goto a
	}
ep:
	fc = eV + -1
	if fc != 0 {
		ab = ab + 4
		eV = fc
		goto ej
	}
	goto j
en:
	e7 = 17022580
	me = Fn12685(m, e7)
	a = m.M
	e8 = l0 + 20
	mf = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = 0
	fa = Fn3124(m, l0, e7, me, 1, e9, e9)
	a = m.M
	if -1 < fa {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = mf
eq:
	if fa == -1 {
		b = -1
		goto a
	}
	fb = -1
	mg = *(*int32)(unsafe.Add(a, uint32(eU)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+ab)))
	mi = Fn3642(m, l0, mh, 6)
	a = m.M
	if mi == fb {
		b = fb
		goto a
	}
	goto ep
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mn + -1 {
	case 0:
		goto er
	case 1:
		goto es
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bE+s<<2))) = ac
	bF = s
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bF + 1
	fe = 0
	goto ei
eh:
	mm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = mm
	goto ah
es:
	*(*uint16)(unsafe.Add(a, uint32(bE+s<<1))) = uint16(ac)
	bF = s
	goto ai
er:
	*(*uint8)(unsafe.Add(a, uint32(bE+s))) = uint8(ac)
	mo = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bF = mo
	goto ai
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mt + -1 {
	case 0:
		goto et
	case 1:
		goto eu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bG+t<<2))) = ad
	bH = t
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bH + 1
	fg = 0
	goto dm
dl:
	ms = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = ms
	goto ad
eu:
	*(*uint16)(unsafe.Add(a, uint32(bG+t<<1))) = uint16(ad)
	bH = t
	goto aj
et:
	*(*uint8)(unsafe.Add(a, uint32(bG+t))) = uint8(ad)
	mu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bH = mu
	goto aj
i:
	ae = 125
	mC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mC) < uint32(ae) {
		goto ev
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mD-fp {
		u = fp
		goto ak
	}
ev:
	mE = Fn2996(m, l0, 1, ae)
	a = m.M
	if 0 <= mE {
		goto ew
	}
	fq = -1
ex:
	return fq
dp:
	return -1
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mG + -1 {
	case 0:
		goto ey
	case 1:
		goto ez
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bL+u<<2))) = ae
	bM = u
al:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bM + 1
	fq = 0
	goto ex
ew:
	mF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = mF
	goto ak
ez:
	*(*uint16)(unsafe.Add(a, uint32(bL+u<<1))) = uint16(ae)
	bM = u
	goto al
ey:
	*(*uint8)(unsafe.Add(a, uint32(bL+u))) = uint8(ae)
	mH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bM = mH
	goto al
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mM + -1 {
	case 0:
		goto eA
	case 1:
		goto eB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bN+v<<2))) = af
	bO = v
am:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bO + 1
	fs = 0
	goto dh
dg:
	mL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = mL
	goto ac
eB:
	*(*uint16)(unsafe.Add(a, uint32(bN+v<<1))) = uint16(af)
	bO = v
	goto am
eA:
	*(*uint8)(unsafe.Add(a, uint32(bN+v))) = uint8(af)
	mN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bO = mN
	goto am
eC:
	if aQ == -1 {
		b = -1
		goto a
	}
	ag = 41
	mS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mS) < uint32(ag) {
		goto eD
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mT-fx {
		w = fx
		goto an
	}
eD:
	mU = Fn2996(m, l0, 1, ag)
	a = m.M
	if 0 <= mU {
		goto eE
	}
	fy = -1
eF:
	return fy
h:
	goto eC
dj:
	aQ = -1
	goto h
an:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mW + -1 {
	case 0:
		goto eG
	case 1:
		goto eH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bR+w<<2))) = ag
	bS = w
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bS + 1
	fy = 0
	goto eF
eE:
	mV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = mV
	goto an
eH:
	*(*uint16)(unsafe.Add(a, uint32(bR+w<<1))) = uint16(ag)
	bS = w
	goto ao
eG:
	*(*uint8)(unsafe.Add(a, uint32(bR+w))) = uint8(ag)
	mX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bS = mX
	goto ao
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch m2 + -1 {
	case 0:
		goto eI
	case 1:
		goto eJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bT+x<<2))) = ah
	bU = x
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bU + 1
	fA = 0
	goto dc
db:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = m1
	goto ab
eJ:
	*(*uint16)(unsafe.Add(a, uint32(bT+x<<1))) = uint16(ah)
	bU = x
	goto ap
eI:
	*(*uint8)(unsafe.Add(a, uint32(bT+x))) = uint8(ah)
	m3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bU = m3
	goto ap
eK:
	if aS == -1 {
		b = -1
		goto a
	}
	ai = 93
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(m8) < uint32(ai) {
		goto eL
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < m9-fF {
		y = fF
		goto aq
	}
eL:
	na = Fn2996(m, l0, 1, ai)
	a = m.M
	if 0 <= na {
		goto eM
	}
	fG = -1
eN:
	return fG
g:
	goto eK
de:
	aS = -1
	goto g
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	nc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch nc + -1 {
	case 0:
		goto eO
	case 1:
		goto eP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bX+y<<2))) = ai
	bY = y
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bY + 1
	fG = 0
	goto eN
eM:
	nb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = nb
	goto aq
eP:
	*(*uint16)(unsafe.Add(a, uint32(bX+y<<1))) = uint16(ai)
	bY = y
	goto ar
eO:
	*(*uint8)(unsafe.Add(a, uint32(bX+y))) = uint8(ai)
	nd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bY = nd
	goto ar
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ni = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ni + -1 {
	case 0:
		goto eQ
	case 1:
		goto eR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+z<<2))) = aj
	b0 = z
as:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b0 + 1
	fI = 0
	goto c7
c6:
	nh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = nh
	goto aa
eR:
	*(*uint16)(unsafe.Add(a, uint32(bZ+z<<1))) = uint16(aj)
	b0 = z
	goto as
eQ:
	*(*uint8)(unsafe.Add(a, uint32(bZ+z))) = uint8(aj)
	nj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b0 = nj
	goto as
eS:
	if aU == -1 {
		b = -1
		goto a
	}
	ak = 125
	no = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(no) < uint32(ak) {
		goto eT
	}
	np = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < np-fN {
		A = fN
		goto at
	}
eT:
	nq = Fn2996(m, l0, 1, ak)
	a = m.M
	if 0 <= nq {
		goto eU
	}
	fO = -1
eV:
	return fO
f:
	goto eS
c9:
	aU = -1
	goto f
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ns = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ns + -1 {
	case 0:
		goto eW
	case 1:
		goto eX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b3+A<<2))) = ak
	b4 = A
au:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b4 + 1
	fO = 0
	goto eV
eU:
	nr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = nr
	goto at
eX:
	*(*uint16)(unsafe.Add(a, uint32(b3+A<<1))) = uint16(ak)
	b4 = A
	goto au
eW:
	*(*uint8)(unsafe.Add(a, uint32(b3+A))) = uint8(ak)
	nt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b4 = nt
	goto au
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ny + -1 {
	case 0:
		goto eY
	case 1:
		goto eZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b5+B<<2))) = al
	b6 = B
av:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b6 + 1
	fQ = 0
	goto c2
c1:
	nx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = nx
	goto Y
eZ:
	*(*uint16)(unsafe.Add(a, uint32(b5+B<<1))) = uint16(al)
	b6 = B
	goto av
eY:
	*(*uint8)(unsafe.Add(a, uint32(b5+B))) = uint8(al)
	nz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b6 = nz
	goto av
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aV = 0
	if b7 == aV {
		aW = aV
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if f2 < 1 {
		aW = aV
		goto l
	}
	b8 = b7 + 8
	f3 = f2
e0:
	nL = *(*int32)(unsafe.Add(a, uint32(b8)))
	nM = Fn3651(m, l0, nL)
	a = m.M
	if nM == -1 {
		goto e1
	}
	f4 = f3 + -1
	if f4 == 0 {
		aW = aV
		goto l
	}
	b8 = b8 + 4
	f3 = f4
	goto e0
c3:
	fX = 17022580
	nH = Fn12685(m, fX)
	a = m.M
	fY = l0 + 20
	nI = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = 0
	f0 = Fn3124(m, l0, fX, nH, 1, fZ, fZ)
	a = m.M
	if -1 < f0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = nI
e2:
	if f0 == -1 {
		b = -1
		goto a
	}
	f1 = -1
	nJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nK = Fn3642(m, l0, nJ, 1)
	a = m.M
	if nK == f1 {
		b = f1
		goto a
	}
	goto Z
e3:
	if aW == -1 {
		b = -1
		goto a
	}
	am = 125
	nN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(nN) < uint32(am) {
		goto e4
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < nO-f5 {
		C = f5
		goto aw
	}
e4:
	nP = Fn2996(m, l0, 1, am)
	a = m.M
	if 0 <= nP {
		goto e5
	}
	f6 = -1
e6:
	return f6
l:
	goto e3
e1:
	aW = -1
	goto l
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	nR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch nR + -1 {
	case 0:
		goto e7
	case 1:
		goto e8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b9+C<<2))) = am
	ca = C
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ca + 1
	f6 = 0
	goto e6
e5:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = nQ
	goto aw
e8:
	*(*uint16)(unsafe.Add(a, uint32(b9+C<<1))) = uint16(am)
	ca = C
	goto ax
e7:
	*(*uint8)(unsafe.Add(a, uint32(b9+C))) = uint8(am)
	nS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ca = nS
	goto ax
cY:
	gb = 17052433
	nW = Fn12685(m, gb)
	a = m.M
	gc = l0 + 20
	nX = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = 0
	ge = Fn3124(m, l0, gb, nW, 1, gd, gd)
	a = m.M
	if -1 < ge {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = nX
e9:
	if ge == -1 {
		b = -1
		goto a
	}
	gf = -1
	nY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nZ = Fn3642(m, l0, nY, 1)
	a = m.M
	if nZ == gf {
		b = gf
		goto a
	}
	an = 41
	n0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(n0) < uint32(an) {
		goto fa
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	gg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < n1-gg {
		D = gg
		goto ay
	}
fa:
	n2 = Fn2996(m, l0, 1, an)
	a = m.M
	if 0 <= n2 {
		goto fb
	}
	gh = -1
fc:
	return gh
ay:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch n4 + -1 {
	case 0:
		goto fd
	case 1:
		goto fe
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cb+D<<2))) = an
	cc = D
az:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cc + 1
	gh = 0
	goto fc
fb:
	n3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	D = n3
	goto ay
fe:
	*(*uint16)(unsafe.Add(a, uint32(cb+D<<1))) = uint16(an)
	cc = D
	goto az
fd:
	*(*uint8)(unsafe.Add(a, uint32(cb+D))) = uint8(an)
	n5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cc = n5
	goto az
X:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	oe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch oe + -1 {
	case 0:
		goto ff
	case 1:
		goto fg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cd+E<<2))) = ao
	ce = E
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ce + 1
	gp = 0
	goto cX
cW:
	od = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = od
	goto X
fg:
	*(*uint16)(unsafe.Add(a, uint32(cd+E<<1))) = uint16(ao)
	ce = E
	goto aA
ff:
	*(*uint8)(unsafe.Add(a, uint32(cd+E))) = uint8(ao)
	of = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ce = of
	goto aA
cM:
	oq = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = oq
	goto cN
W:
	if uint32(l2) < 6 {
		goto b
	}
	gS = 17041889
	oA = Fn12685(m, gS)
	a = m.M
	gT = l0 + 20
	oB = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = 0
	gV = Fn3124(m, l0, gS, oA, 1, gU, gU)
	a = m.M
	if -1 < gV {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = oB
fh:
	if gV != -1 {
		goto b
	}
	b = -1
	goto a
cP:
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<2)+uint32(_consts[14])))
	ow = Fn12685(m, gL)
	a = m.M
	gM = l0 + 20
	ox = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = 0
	gO = Fn3124(m, l0, gL, ow, 1, gN, gN)
	a = m.M
	if -1 < gO {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = ox
fi:
	if gO == -1 {
		b = -1
		goto a
	}
	gP = -1
	oy = *(*int32)(unsafe.Add(a, uint32(ci)))
	oz = Fn3642(m, l0, oy, 6)
	a = m.M
	if oz == gP {
		b = gP
		goto a
	}
	gQ = 4
	gR = gJ + -1
	if gR != 0 {
		ch = ch + gQ
		gJ = gR
		ci = ci + gQ
		goto cO
	}
	goto W
y:
	if aq < 1 {
		goto z
	}
	if ct != 0 {
		goto fj
	}
	hi = 17053331
	o7 = Fn12685(m, hi)
	a = m.M
	hj = l0 + 20
	o8 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = 0
	hl = Fn3124(m, l0, hi, o7, 1, hk, hk)
	a = m.M
	if -1 < hl {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = o8
fk:
	if hl == -1 {
		b = -1
		goto a
	}
fj:
	o9 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hm = *(*int32)(unsafe.Add(a, uint32(o9+8)))
	at = *(*int32)(unsafe.Add(a, uint32(hm)))
	if at == 0 {
		goto fl
	}
	hn = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if hn != 20225472 {
		goto fm
	}
	pa = Fn3003(m, l0, at)
	a = m.M
	aY = pa
A:
	if aY == -1 {
		b = -1
		goto a
	}
	av = 61
	pd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(pd) < uint32(av) {
		goto fn
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < pe-hq {
		H = hq
		goto aB
	}
fn:
	pf = Fn2996(m, l0, 1, av)
	a = m.M
	if 0 <= pf {
		goto fo
	}
	hr = -1
fp:
	if hr != -1 {
		goto aC
	}
	b = -1
	goto a
aD:
	g8 = -1
	g9 = 8
	oZ = *(*int32)(unsafe.Add(a, uint32(l1+g9)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ+g9)))
	o1 = Fn3642(m, l0, o0, 1)
	a = m.M
	if o1 == g8 {
		b = g8
		goto a
	}
	ha = 0
	if ap == 1 {
		ct = ha
		goto y
	}
	cs = 12
	hb = ap + -1
fq:
	hc = 17053331
	o2 = Fn12685(m, hc)
	a = m.M
	hd = l0 + 20
	o3 = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = 0
	hf = Fn3124(m, l0, hc, o2, 1, he, he)
	a = m.M
	if -1 < hf {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = o3
fr:
	if hf != -1 {
		goto fs
	}
	return -1
U:
	as = 40
	oT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(oT) < uint32(as) {
		goto ft
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < oU-g5 {
		G = g5
		goto aE
	}
ft:
	oV = Fn2996(m, l0, 1, as)
	a = m.M
	if 0 <= oV {
		goto fu
	}
	g6 = -1
fv:
	if g6 == -1 {
		b = -1
		goto a
	}
	g7 = 1
	if ap < g7 {
		ct = g7
		goto y
	}
	goto aD
cI:
	ar = 40
	oN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(oN) < uint32(ar) {
		goto fw
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < oO-g3 {
		F = g3
		goto aF
	}
fw:
	oP = Fn2996(m, l0, 1, ar)
	a = m.M
	if 0 <= oP {
		goto fx
	}
	g4 = -1
fy:
	if g4 != -1 {
		goto aD
	}
	b = -1
	goto a
aF:
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	oR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch oR + -1 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(co+F<<2))) = ar
	cp = F
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cp + 1
	g4 = 0
	goto fy
fx:
	oQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = oQ
	goto aF
fA:
	*(*uint16)(unsafe.Add(a, uint32(co+F<<1))) = uint16(ar)
	cp = F
	goto aG
fz:
	*(*uint8)(unsafe.Add(a, uint32(co+F))) = uint8(ar)
	oS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cp = oS
	goto aG
aE:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	oX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch oX + -1 {
	case 0:
		goto fB
	case 1:
		goto fC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cq+G<<2))) = as
	cr = G
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cr + 1
	g6 = 0
	goto fv
fu:
	oW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = oW
	goto aE
fC:
	*(*uint16)(unsafe.Add(a, uint32(cq+G<<1))) = uint16(as)
	cr = G
	goto aH
fB:
	*(*uint8)(unsafe.Add(a, uint32(cq+G))) = uint8(as)
	oY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cr = oY
	goto aH
fD:
	ct = ha
	goto y
fs:
	hg = -1
	o4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4+cs)))
	o6 = Fn3642(m, l0, o5, 1)
	a = m.M
	if o6 == hg {
		b = hg
		goto a
	}
	hh = hb + -1
	if hh != 0 {
		cs = cs + 4
		hb = hh
		goto fq
	}
	goto fD
z:
	az = 41
	pD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(pD) < uint32(az) {
		goto fE
	}
	pE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < pE-hO {
		J = hO
		goto aI
	}
fE:
	pF = Fn2996(m, l0, 1, az)
	a = m.M
	if 0 <= pF {
		goto fF
	}
	hP = -1
fG:
	return hP
aC:
	hw = -1
	pl = *(*int32)(unsafe.Add(a, uint32(hm+4)))
	pm = Fn3642(m, l0, pl, 1)
	a = m.M
	if pm == hw {
		b = hw
		goto a
	}
	if aq == 1 {
		goto z
	}
	cw = 12
	hx = aq + -1
fH:
	hy = 17053331
	pn = Fn12685(m, hy)
	a = m.M
	hz = l0 + 20
	po = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = 0
	hB = Fn3124(m, l0, hy, pn, 1, hA, hA)
	a = m.M
	if -1 < hB {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = po
fI:
	if hB != -1 {
		goto fJ
	}
	return -1
fl:
	hs = 17022580
	pj = Fn12685(m, hs)
	a = m.M
	ht = l0 + 20
	pk = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = 0
	hv = Fn3124(m, l0, hs, pj, 1, hu, hu)
	a = m.M
	if -1 < hv {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = pk
fK:
	if hv == -1 {
		b = -1
		goto a
	}
	goto aC
fm:
	if hn == 20189268 {
		pb = Fn1684(m, l0, at, 10, 0)
		a = m.M
		aY = pb
		goto A
	}
	au = Fn2152(m, at)
	a = m.M
	if au == 0 {
		aY = -1
		goto A
	}
	pc = Fn3003(m, l0, au)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ho {
		goto aJ
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hp
	if hp != 0 {
		goto aJ
	}
	Fn2144(m, au)
	a = m.M
aJ:
	aY = pc
	goto A
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ph = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ph + -1 {
	case 0:
		goto fL
	case 1:
		goto fM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu+H<<2))) = av
	cv = H
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cv + 1
	hr = 0
	goto fp
fo:
	pg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = pg
	goto aB
fM:
	*(*uint16)(unsafe.Add(a, uint32(cu+H<<1))) = uint16(av)
	cv = H
	goto aK
fL:
	*(*uint8)(unsafe.Add(a, uint32(cu+H))) = uint8(av)
	pi = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cv = pi
	goto aK
fJ:
	pp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hC = *(*int32)(unsafe.Add(a, uint32(pp+cw)))
	aw = *(*int32)(unsafe.Add(a, uint32(hC)))
	if aw != 0 {
		goto fN
	}
	hD = 17022580
	pq = Fn12685(m, hD)
	a = m.M
	hE = l0 + 20
	pr = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = 0
	hG = Fn3124(m, l0, hD, pq, 1, hF, hF)
	a = m.M
	if -1 < hG {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = pr
fO:
	if hG == -1 {
		b = -1
		goto a
	}
fP:
	hM = -1
	pB = *(*int32)(unsafe.Add(a, uint32(hC+4)))
	pC = Fn3642(m, l0, pB, 1)
	a = m.M
	if pC == hM {
		b = hM
		goto a
	}
	hN = hx + -1
	if hN != 0 {
		cw = cw + 4
		hx = hN
		goto fH
	}
	goto z
fN:
	hH = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if hH != 20225472 {
		goto fQ
	}
	ps = Fn3003(m, l0, aw)
	a = m.M
	aZ = ps
B:
	if aZ == -1 {
		b = -1
		goto a
	}
	ay = 61
	pv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(pv) < uint32(ay) {
		goto fR
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < pw-hK {
		I = hK
		goto aL
	}
fR:
	px = Fn2996(m, l0, 1, ay)
	a = m.M
	if 0 <= px {
		goto fS
	}
	hL = -1
fT:
	if hL == -1 {
		b = -1
		goto a
	}
	goto fP
fQ:
	if hH == 20189268 {
		pt = Fn1684(m, l0, aw, 10, 0)
		a = m.M
		aZ = pt
		goto B
	}
	ax = Fn2152(m, aw)
	a = m.M
	if ax == 0 {
		aZ = -1
		goto B
	}
	pu = Fn3003(m, l0, ax)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hI {
		goto aM
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hJ
	if hJ != 0 {
		goto aM
	}
	Fn2144(m, ax)
	a = m.M
aM:
	aZ = pu
	goto B
aL:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch pz + -1 {
	case 0:
		goto fU
	case 1:
		goto fV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cx+I<<2))) = ay
	cy = I
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cy + 1
	hL = 0
	goto fT
fS:
	py = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = py
	goto aL
fV:
	*(*uint16)(unsafe.Add(a, uint32(cx+I<<1))) = uint16(ay)
	cy = I
	goto aN
fU:
	*(*uint8)(unsafe.Add(a, uint32(cx+I))) = uint8(ay)
	pA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cy = pA
	goto aN
aI:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch pH + -1 {
	case 0:
		goto fW
	case 1:
		goto fX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cz+J<<2))) = az
	cA = J
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cA + 1
	hP = 0
	goto fG
fF:
	pG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = pG
	goto aI
fX:
	*(*uint16)(unsafe.Add(a, uint32(cz+J<<1))) = uint16(az)
	cA = J
	goto aO
fW:
	*(*uint8)(unsafe.Add(a, uint32(cz+J))) = uint8(az)
	pI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cA = pI
	goto aO
cE:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aA == 0 {
		K = hQ
		goto fY
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if hV != 20225472 {
		goto fZ
	}
	pL = Fn3003(m, l0, aA)
	a = m.M
	a0 = pL
C:
	if a0 == -1 {
		b = -1
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = pO
fY:
	pP = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if pP != 20216096 {
		goto f0
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cC = -1
	pQ = Fn3002(m, l0, 40)
	a = m.M
	if pQ == cC {
		L = cC
		goto d
	}
	if cB < 1 {
		goto D
	}
	pR = *(*int32)(unsafe.Add(a, uint32(K+16)))
	pS = Fn3646(m, l0, pR)
	a = m.M
	if pS < 0 {
		L = cC
		goto d
	}
	if cB == 1 {
		goto f1
	}
	cD = -1
	cE = K + 20
	hY = cB + cD
f2:
	hZ = -1
	pT = Fn3010(m, l0, 17053331, hZ)
	a = m.M
	if pT == hZ {
		L = cD
		goto d
	}
	pU = *(*int32)(unsafe.Add(a, uint32(cE)))
	pV = Fn3646(m, l0, pU)
	a = m.M
	if pV < 0 {
		L = cD
		goto d
	}
	h0 = hY + -1
	if h0 == 0 {
		goto D
	}
	cE = cE + 4
	hY = h0
	goto f2
fZ:
	if hV == 20189268 {
		pM = Fn1684(m, l0, aA, 10, 0)
		a = m.M
		a0 = pM
		goto C
	}
	aB = Fn2152(m, aA)
	a = m.M
	if aB == 0 {
		a0 = -1
		goto C
	}
	pN = Fn3003(m, l0, aB)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hW {
		goto aP
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hX
	if hX != 0 {
		goto aP
	}
	Fn2144(m, aB)
	a = m.M
aP:
	a0 = pN
	goto C
aQ:
	return h1
d:
	h1 = L
	goto aQ
f0:
	pY = Fn3648(m, l0, K)
	a = m.M
	L = pY
	goto d
D:
	pX = Fn3002(m, l0, 41)
	a = m.M
	h1 = pX
	goto aQ
f1:
	cF = -1
	pW = Fn3010(m, l0, 17022562, cF)
	a = m.M
	if pW == cF {
		L = cF
		goto d
	}
	goto D
cy:
	h2 = Fn2362(m, 36)
	a = m.M
	if h2 != 0 {
		d = h2
		goto cz
	}
	p2 = Fn4137(m)
	a = m.M
	e = p2
	goto v
cA:
	p6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d+32))) = uint8(p6)
	e = d
	goto v
cB:
	Fn2365(m, d)
	a = m.M
	e = 0
	goto v
w:
	l = Fn3011(m, e)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	qb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[11])))
	if qb != 0 {
		goto f3
	}
	qc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(e))) = qc
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10]))) = e
f4:
	if l == 0 {
		b = k
		goto a
	}
	ia = 16906845
	qd = Fn12685(m, ia)
	a = m.M
	ib = l0 + 20
	qe = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = 0
	id = Fn3124(m, l0, ia, qd, 1, ic, ic)
	a = m.M
	if -1 < id {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = qe
f5:
	if id == -1 {
		a8 = -1
		goto f6
	}
	n = Fn2153(m, l)
	a = m.M
	if n != 0 {
		goto f7
	}
	im = -1
f8:
	if im == -1 {
		goto f9
	}
	in = 0
ga:
	a8 = in
f6:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		b = a8
		goto a
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		b = a8
		goto a
	}
	Fn2144(m, l)
	a = m.M
	return a8
cD:
	if e == 0 {
		goto aR
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h8 {
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h9
	if h9 != 0 {
		goto E
	}
	Fn2144(m, a4)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	p9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	if p9 != 0 {
		goto gb
	}
	qa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(e))) = qa
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[10]))) = e
gc:
	return -1
aR:
	goto gc
gb:
	Fn2365(m, e)
	a = m.M
	goto aR
f3:
	Fn2365(m, e)
	a = m.M
	goto f4
f7:
	ie = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ie != 20182860 {
		goto gd
	}
	sI = *(*float64)(unsafe.Add(a, uint32(l+8)))
	if base.F64_eq(base.F64_abs(sI), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aS
	}
	N = n
aT:
	cJ = Fn3004(m, l0, N)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ik {
		a7 = cJ
		goto F
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = il
	if il != 0 {
		a7 = cJ
		goto F
	}
	Fn2144(m, N)
	a = m.M
	a7 = cJ
F:
	im = a7
	goto f8
aS:
	ig = -1
	ih = Fn3184(m, n, 20291696, 20275676, ig)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		goto aU
	}
	Fn2144(m, n)
	a = m.M
aU:
	if ih == 0 {
		a7 = ig
		goto F
	}
	N = ih
	goto aT
gd:
	if ie == 20158236 {
		goto aS
	}
	N = n
	goto aT
f9:
	in = -1
	goto ga
cs:
	iq = Fn2362(m, 36)
	a = m.M
	if iq != 0 {
		f = iq
		goto ct
	}
	qi = Fn4137(m)
	a = m.M
	g = qi
	goto s
cu:
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(qm)
	g = f
	goto s
cv:
	Fn2365(m, f)
	a = m.M
	g = 0
	goto s
t:
	o = Fn3011(m, g)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	qr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	if qr != 0 {
		goto ge
	}
	qs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(g))) = qs
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10]))) = g
gf:
	if o == 0 {
		b = k
		goto a
	}
	iy = 16803715
	qt = Fn12685(m, iy)
	a = m.M
	iz = l0 + 20
	qu = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = 0
	iB = Fn3124(m, l0, iy, qt, 1, iA, iA)
	a = m.M
	if -1 < iB {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = qu
gg:
	if iB == -1 {
		bg = -1
		goto gh
	}
	p = Fn2153(m, o)
	a = m.M
	if p != 0 {
		goto gi
	}
	iJ = -1
gj:
	if iJ == -1 {
		goto gk
	}
	iK = 0
gl:
	bg = iK
gh:
	iL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iL {
		b = bg
		goto a
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iM
	if iM != 0 {
		b = bg
		goto a
	}
	Fn2144(m, o)
	a = m.M
	return bg
cx:
	if g == 0 {
		goto aV
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ix
	if ix != 0 {
		goto G
	}
	Fn2144(m, bc)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	qp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if qp != 0 {
		goto gm
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(g))) = qq
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10]))) = g
gn:
	return -1
aV:
	goto gn
gm:
	Fn2365(m, g)
	a = m.M
	goto aV
ge:
	Fn2365(m, g)
	a = m.M
	goto gf
gi:
	iC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if iC != 20182860 {
		goto gp
	}
	sJ = *(*float64)(unsafe.Add(a, uint32(o+8)))
	if base.F64_eq(base.F64_abs(sJ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aW
	}
	O = p
aX:
	cN = Fn3004(m, l0, O)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iH {
		bf = cN
		goto H
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iI
	if iI != 0 {
		bf = cN
		goto H
	}
	Fn2144(m, O)
	a = m.M
	bf = cN
H:
	iJ = bf
	goto gj
aW:
	iD = -1
	iE = Fn3184(m, p, 20291696, 20275676, iD)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iF {
		goto aY
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iG
	if iG != 0 {
		goto aY
	}
	Fn2144(m, p)
	a = m.M
aY:
	if iE == 0 {
		bf = iD
		goto H
	}
	O = iE
	goto aX
gp:
	if iC == 20158236 {
		goto aW
	}
	O = p
	goto aX
gk:
	iK = -1
	goto gl
cp:
	iN = -1
	qw = Fn3642(m, bh, qv, 2)
	a = m.M
	if qw == iN {
		Fn2997(m, bh)
		a = m.M
		cO = -1
		goto S
	}
	P = Fn3012(m, bh)
	a = m.M
	if P == 0 {
		bj = iN
		goto I
	}
	iO = 1
	qx = Fn3156(m, P, 20305228, 0, iO, iO)
	a = m.M
	if qx != 0 {
		goto gq
	}
	iP = 17051867
gr:
	iQ = -1
	qy = Fn3010(m, l0, iP, iQ)
	a = m.M
	if qy == iQ {
		bi = -1
		goto gs
	}
	iR = -1
	qz = Fn3004(m, l0, P)
	a = m.M
	if qz == iR {
		goto gt
	}
	iS = 0
gu:
	bi = iS
gs:
	iT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iT {
		bj = bi
		goto I
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	if iU != 0 {
		bj = bi
		goto I
	}
	Fn2144(m, P)
	a = m.M
	bj = bi
I:
	cO = bj
	goto S
gq:
	iP = 16781252
	goto gr
gt:
	iS = iR
	goto gu
T:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if iZ == 0 {
		goto gv
	}
	i0 = -1
	qD = Fn3002(m, l0, 58)
	a = m.M
	if qD == i0 {
		cP = i0
		goto aZ
	}
	i1 = -1
	qE = Fn3647(m, l0, iZ, 1)
	a = m.M
	if qE == i1 {
		cP = i1
		goto aZ
	}
gv:
	cP = 0
aZ:
	if cP == -1 {
		b = -1
		goto a
	}
	aC = 125
	qF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qF) < uint32(aC) {
		goto gw
	}
	qG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < qG-i2 {
		Q = i2
		goto a0
	}
gw:
	qH = Fn2996(m, l0, 1, aC)
	a = m.M
	if 0 <= qH {
		goto gx
	}
	i3 = -1
gy:
	return i3
q:
	qB = Fn12685(m, bk)
	a = m.M
	iW = l0 + 20
	qC = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = 0
	iY = Fn3124(m, l0, bk, qB, 1, iX, iX)
	a = m.M
	if -1 < iY {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = qC
gz:
	if iY == -1 {
		b = -1
		goto a
	}
	goto T
cq:
	bk = 16873069
	goto q
cr:
	bk = 16859380
	goto q
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	qJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch qJ + -1 {
	case 0:
		goto gA
	case 1:
		goto gB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cQ+Q<<2))) = aC
	cR = Q
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cR + 1
	i3 = 0
	goto gy
gx:
	qI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = qI
	goto a0
gB:
	*(*uint16)(unsafe.Add(a, uint32(cQ+Q<<1))) = uint16(aC)
	cR = Q
	goto a1
gA:
	*(*uint8)(unsafe.Add(a, uint32(cQ+Q))) = uint8(aC)
	qK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cR = qK
	goto a1
ci:
	qQ = *(*int32)(unsafe.Add(a, _consts[15]))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(qQ+87))))
	if qR&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = i4
		qS = *(*int32)(unsafe.Add(a, _consts[9]))
		qT = Fn4103(m, qS, 16974082, R+16)
		a = m.M
		cS = -2
		goto Q
	}
	qU = Fn3157(m, q, i4, 0, i5, i5)
	a = m.M
	cS = qU
	goto Q
cj:
	cT = 16781252
	goto ck
cm:
	if i9 == 20189268 {
		qY = Fn1684(m, l0, q, 10, 0)
		a = m.M
		bl = qY
		goto o
	}
	aD = Fn2152(m, q)
	a = m.M
	if aD == 0 {
		bl = -1
		goto o
	}
	qZ = Fn3003(m, l0, aD)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ja {
		goto a2
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jb
	if jb != 0 {
		goto a2
	}
	Fn2144(m, aD)
	a = m.M
a2:
	bl = qZ
	goto o
R:
	jg = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if jg == 0 {
		goto gC
	}
	jh = -1
	q3 = Fn3002(m, l0, 58)
	a = m.M
	if q3 == jh {
		cU = jh
		goto a3
	}
	ji = -1
	q4 = Fn3647(m, l0, jg, 1)
	a = m.M
	if q4 == ji {
		cU = ji
		goto a3
	}
gC:
	cU = 0
a3:
	if cU == -1 {
		b = -1
		goto a
	}
	jj = 16781248
	q5 = Fn12685(m, jj)
	a = m.M
	jk = l0 + 20
	q6 = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = 0
	jm = Fn3124(m, l0, jj, q5, 1, jl, jl)
	a = m.M
	if -1 < jm {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = q6
gD:
	return jm
p:
	q1 = Fn12685(m, bm)
	a = m.M
	jd = l0 + 20
	q2 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = 0
	jf = Fn3124(m, l0, bm, q1, 1, je, je)
	a = m.M
	if -1 < jf {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = q2
gE:
	if jf == -1 {
		b = -1
		goto a
	}
	goto R
cn:
	bm = 16873069
	goto p
co:
	bm = 16859380
	goto p
P:
	cW = 17022416
	goto cf
ch:
	if js == 20189268 {
		re = Fn1684(m, l0, bn, 10, 0)
		a = m.M
		bo = re
		goto n
	}
	aE = Fn2152(m, bn)
	a = m.M
	if aE == 0 {
		bo = -1
		goto n
	}
	rf = Fn3003(m, l0, aE)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jt {
		goto a4
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ju
	if ju != 0 {
		goto a4
	}
	Fn2144(m, aE)
	a = m.M
a4:
	bo = rf
	goto n
N:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rm + -1 {
	case 0:
		goto gF
	case 1:
		goto gG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cX+S<<2))) = aF
	cY = S
a5:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cY + 1
	jx = 0
	goto cb
ca:
	rl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = rl
	goto N
gG:
	*(*uint16)(unsafe.Add(a, uint32(cX+S<<1))) = uint16(aF)
	cY = S
	goto a5
gF:
	*(*uint8)(unsafe.Add(a, uint32(cX+S))) = uint8(aF)
	rn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cY = rn
	goto a5
O:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ru = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ru + -1 {
	case 0:
		goto gH
	case 1:
		goto gI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cZ+T<<2))) = aG
	c0 = T
a6:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c0 + 1
	jA = 0
	goto ce
cd:
	rt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	T = rt
	goto O
gI:
	*(*uint16)(unsafe.Add(a, uint32(cZ+T<<1))) = uint16(aG)
	c0 = T
	goto a6
gH:
	*(*uint8)(unsafe.Add(a, uint32(cZ+T))) = uint8(aG)
	rv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c0 = rv
	goto a6
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rA + -1 {
	case 0:
		goto gJ
	case 1:
		goto gK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c1+U<<2))) = aH
	c2 = U
a7:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c2 + 1
	jC = 0
	goto b6
b5:
	rz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = rz
	goto M
gK:
	*(*uint16)(unsafe.Add(a, uint32(c1+U<<1))) = uint16(aH)
	c2 = U
	goto a7
gJ:
	*(*uint8)(unsafe.Add(a, uint32(c1+U))) = uint8(aH)
	rB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c2 = rB
	goto a7
b7:
	jE = jD
	goto b8
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rJ + -1 {
	case 0:
		goto gL
	case 1:
		goto gM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c3+V<<2))) = aI
	c4 = V
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c4 + 1
	jI = 0
	goto bZ
bY:
	rI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	V = rI
	goto K
gM:
	*(*uint16)(unsafe.Add(a, uint32(c3+V<<1))) = uint16(aI)
	c4 = V
	goto a8
gL:
	*(*uint8)(unsafe.Add(a, uint32(c3+V))) = uint8(aI)
	rK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c4 = rK
	goto a8
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rR + -1 {
	case 0:
		goto gN
	case 1:
		goto gO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c5+W<<2))) = aJ
	c6 = W
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c6 + 1
	jM = 0
	goto b3
b2:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = rQ
	goto L
gO:
	*(*uint16)(unsafe.Add(a, uint32(c5+W<<1))) = uint16(aJ)
	c6 = W
	goto a9
gN:
	*(*uint8)(unsafe.Add(a, uint32(c5+W))) = uint8(aJ)
	rS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c6 = rS
	goto a9
bV:
	if jP == 20189268 {
		rW = Fn1684(m, l0, bp, 10, 0)
		a = m.M
		bq = rW
		goto m
	}
	aK = Fn2152(m, bp)
	a = m.M
	if aK == 0 {
		bq = -1
		goto m
	}
	rX = Fn3003(m, l0, aK)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jQ {
		goto ba
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jR
	if jR != 0 {
		goto ba
	}
	Fn2144(m, aK)
	a = m.M
ba:
	bq = rX
	goto m
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch r2 + -1 {
	case 0:
		goto gP
	case 1:
		goto gQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c7+X<<2))) = aL
	c8 = X
bb:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c8 + 1
	jT = 0
	goto bR
bQ:
	r1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = r1
	goto J
gQ:
	*(*uint16)(unsafe.Add(a, uint32(c7+X<<1))) = uint16(aL)
	c8 = X
	goto bb
gP:
	*(*uint8)(unsafe.Add(a, uint32(c7+X))) = uint8(aL)
	r3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c8 = r3
	goto bb
e:
	aM = 93
	sb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(sb) < uint32(aM) {
		goto gR
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < sc-j2 {
		Y = j2
		goto bc
	}
gR:
	sd = Fn2996(m, l0, 1, aM)
	a = m.M
	if 0 <= sd {
		goto gS
	}
	j3 = -1
gT:
	return j3
bU:
	return -1
bc:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	sf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch sf + -1 {
	case 0:
		goto gU
	case 1:
		goto gV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dc+Y<<2))) = aM
	dd = Y
bd:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = dd + 1
	j3 = 0
	goto gT
gS:
	se = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = se
	goto bc
gV:
	*(*uint16)(unsafe.Add(a, uint32(dc+Y<<1))) = uint16(aM)
	dd = Y
	goto bd
gU:
	*(*uint8)(unsafe.Add(a, uint32(dc+Y))) = uint8(aM)
	sg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dd = sg
	goto bd
bN:
	if l2 == 0 {
		goto gW
	}
	j9 = 17041891
	sj = Fn12685(m, j9)
	a = m.M
	ka = l0 + 20
	sk = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = 0
	kc = Fn3124(m, l0, j9, sj, 1, kb, kb)
	a = m.M
	if -1 < kc {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = sk
gX:
	if kc == -1 {
		b = -1
		goto a
	}
gW:
	if br < 1 {
		goto be
	}
	kd = -1
	sl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl+8)))
	sn = Fn3642(m, l0, sm, 1)
	a = m.M
	if sn == kd {
		b = kd
		goto a
	}
	if br == 1 {
		goto gY
	}
	ke = br + -1
	de = 12
gZ:
	kf = 17053331
	so = Fn12685(m, kf)
	a = m.M
	kg = l0 + 20
	sp = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = 0
	ki = Fn3124(m, l0, kf, so, 1, kh, kh)
	a = m.M
	if -1 < ki {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = sp
g0:
	if ki == -1 {
		goto g1
	}
	kj = -1
	sq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq+de)))
	ss = Fn3642(m, l0, sr, 1)
	a = m.M
	if ss == kj {
		b = kj
		goto a
	}
	kk = ke + -1
	if kk != 0 {
		ke = kk
		de = de + 4
		goto gZ
	}
be:
	if l2 == 0 {
		goto b
	}
	kp = 17041889
	sv = Fn12685(m, kp)
	a = m.M
	kq = l0 + 20
	sw = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = 0
	ks = Fn3124(m, l0, kp, sv, 1, kr, kr)
	a = m.M
	if -1 < ks {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = sw
g2:
	if ks != -1 {
		goto b
	}
	b = -1
	goto a
gY:
	kl = 17022562
	st = Fn12685(m, kl)
	a = m.M
	km = l0 + 20
	su = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = 0
	ko = Fn3124(m, l0, kl, st, 1, kn, kn)
	a = m.M
	if -1 < ko {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = su
g3:
	if ko == -1 {
		b = -1
		goto a
	}
	goto be
g1:
	return -1
}
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, cC, c, V, cD, ap, aq, cE, W, d, ar, X, z, as, cF int32
	var cG, k, cH, at, au, A, cI, av, cJ, aw, cK, ax, ay, az, cL, cM int32
	var Y, B, aA, cN, cO, l, cP, aB, aC, C, cQ, aD, cR, aE, cS, aF int32
	var aG, aH, cT, cU, Z, n, cV, cW, aI, cX, cY, e, aa, cZ, c0, ab int32
	var aJ, aK, c1, c2, c3, aL, c4, aM, c5, aN, aO, ac, aP, aQ, o, p int32
	var aR, c6, aS, c7, aT, aU, c8, aV, D, aW, c9, da, q, db, aX, aY int32
	var E, aZ, dc, a0, dd, a1, de, a2, a3, a4, df, dg, a5, dh, a6, F int32
	var a7, di, dj, r, dk, a8, a9, G, ba, dl, bb, dm, bc, dn, bd, be int32
	var bf, do, dp, s, dq, dr, bg, ds, dt, f, ad, du, dv, ae, bh, bi int32
	var dw, dx, dy, bj, dz, bk, dA, bl, bm, bn, dB, bo, dC, bp, dD, bq int32
	var dE, br, bs, bt, bu, dF, bv, dG, bw, bx, H, by, I, bz, dH, dI int32
	var t, dJ, bA, bB, J, dK, bC, dL, bD, dM, bE, bF, bG, dN, dO, g int32
	var af, ag, dP, h, bH, dQ, K, bI, dR, bJ, dS, bK, bL, dT, bM, ah int32
	var L, bN, dU, dV, u, dW, bO, bP, N, dX, bQ, dY, bR, dZ, bS, bT int32
	var bU, d0, d1, bV, bW, d2, bX, v, d3, d4, bY, d5, d6, i, ai, d7 int32
	var d8, aj, bZ, b0, d9, b1, O, ak, b2, b3, ea, b4, eb, b5, b6, ec int32
	var b7, P, b8, ed, ee, w, ef, b9, ca, Q, cb, eg, cc, eh, cd, ei int32
	var ce, cf, cg, ej, ek, el, ch, x, em, en, ci, eo, ep, j, al, eq int32
	var er, am, cj, ck, es, cl, an, et, cm, eu, cn, ev, co, cp, cq, ew int32
	var cr, ex, cs, ct, cu, ao, R, cv, ey, ez, y, eA, cw, cx, S, eB int32
	var cy, eC, cz, eD, cA, cB, eE, eF, b int32
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == T {
		c = T
		goto H
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	c = cC
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V == 0 {
		ap = T
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	ap = cD
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aq != 0 {
		goto J
	}
	W = 0
K:
	d = ap + c
	ar = base.B2i32(d < 1)
	if d < 1 {
		goto f
	}
	if 0 < c {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(V-c<<2+8)))
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	as = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if as != 20225472 {
		goto M
	}
	cF = Fn3003(m, l0, z)
	a = m.M
	A = cF
g:
	if A < 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if cI == 0 {
		goto c
	}
	av = 17053073
	cJ = Fn12685(m, av)
	a = m.M
	aw = l0 + 20
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 0
	ay = Fn3124(m, l0, av, cJ, 1, ax, ax)
	a = m.M
	if -1 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK
N:
	if ay == -1 {
		b = -1
		goto a
	}
	az = -1
	cL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cM = Fn3642(m, l0, cL, 1)
	a = m.M
	if cM != az {
		goto c
	}
	b = az
a:
	return b
J:
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	W = cE
	goto K
b:
	b = -1
	goto a
f:
	dB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if dB != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bo == 0 {
		g = ar
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dC == 0 {
		g = ar
		goto d
	}
O:
	if d < 1 {
		goto P
	}
	bp = 17053331
	dD = Fn12685(m, bp)
	a = m.M
	bq = l0 + 20
	dE = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	bs = Fn3124(m, l0, bp, dD, 1, br, br)
	a = m.M
	if -1 < bs {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dE
Q:
	if bs == -1 {
		b = -1
		goto a
	}
P:
	bt = -1
	bu = 17022690
	dF = Fn12685(m, bu)
	a = m.M
	bv = l0 + 20
	dG = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = 0
	bx = Fn3124(m, l0, bu, dF, 1, bw, bw)
	a = m.M
	if -1 < bx {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dG
R:
	if bx == -1 {
		b = bt
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if H != 0 {
		goto S
	}
	g = 0
d:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ag == af {
		h = af
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = dP
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bH == 0 {
		K = af
		goto U
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	K = dQ
U:
	if h < 1 {
		an = g
		goto o
	}
	if g != 0 {
		bM = ag
		goto V
	}
	bI = 17053331
	dR = Fn12685(m, bI)
	a = m.M
	bJ = l0 + 20
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = Fn3124(m, l0, bI, dR, 1, bK, bK)
	a = m.M
	if -1 < bL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dS
W:
	if bL == -1 {
		b = -1
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bM = dT
V:
	ah = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	L = *(*int32)(unsafe.Add(a, uint32(ah)))
	bN = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bN != 20225472 {
		goto X
	}
	dU = Fn3003(m, l0, L)
	a = m.M
	N = dU
h:
	if N < 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if dX == 0 {
		goto Y
	}
	bQ = 17053073
	dY = Fn12685(m, bQ)
	a = m.M
	bR = l0 + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = 0
	bT = Fn3124(m, l0, bQ, dY, 1, bS, bS)
	a = m.M
	if -1 < bT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dZ
Z:
	if bT == -1 {
		b = -1
		goto a
	}
	bU = -1
	d0 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	d1 = Fn3642(m, l0, d0, 1)
	a = m.M
	if d1 == bU {
		b = bU
		goto a
	}
Y:
	bV = 0
	bW = K - h
	if bW < bV {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(d2+bW<<2+8)))
	if bX == 0 {
		goto p
	}
	v = 61
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(d3) < uint32(v) {
		goto aa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < d4-bY {
		i = bY
		goto q
	}
aa:
	d5 = Fn2996(m, l0, 1, v)
	a = m.M
	if 0 <= d5 {
		goto ab
	}
	bZ = -1
ac:
	if bZ == -1 {
		b = -1
		goto a
	}
	b0 = -1
	d9 = Fn3642(m, l0, bX, 1)
	a = m.M
	if d9 == b0 {
		b = b0
		goto a
	}
p:
	if h == 1 {
		an = bV
		goto o
	}
	b1 = 2
	O = 12
	ak = 1 - h
ad:
	b2 = -1
	b3 = 17053331
	ea = Fn12685(m, b3)
	a = m.M
	b4 = l0 + 20
	eb = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = 0
	b6 = Fn3124(m, l0, b3, ea, 1, b5, b5)
	a = m.M
	if -1 < b6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eb
ae:
	if b6 == -1 {
		b = b2
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ec+O)))
	P = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if b8 != 20225472 {
		goto af
	}
	ed = Fn3003(m, l0, P)
	a = m.M
	Q = ed
i:
	if Q < 0 {
		b = b2
		goto a
	}
	cb = b7 + 4
	eg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eg == 0 {
		goto ag
	}
	cc = 17053073
	eh = Fn12685(m, cc)
	a = m.M
	cd = l0 + 20
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 0
	cf = Fn3124(m, l0, cc, eh, 1, ce, ce)
	a = m.M
	if -1 < cf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei
ah:
	if cf == -1 {
		b = -1
		goto a
	}
	cg = -1
	ej = *(*int32)(unsafe.Add(a, uint32(cb)))
	ek = Fn3642(m, l0, ej, 1)
	a = m.M
	if ek == cg {
		b = cg
		goto a
	}
ag:
	if K+ak < 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ch = *(*int32)(unsafe.Add(a, uint32(el+(K<<(uint(b1)%32)-h<<(uint(b1)%32))+O)))
	if ch == 0 {
		goto r
	}
	x = 61
	em = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(em) < uint32(x) {
		goto ai
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < en-ci {
		j = ci
		goto s
	}
ai:
	eo = Fn2996(m, l0, 1, x)
	a = m.M
	if 0 <= eo {
		goto aj
	}
	cj = -1
ak:
	if cj == -1 {
		b = -1
		goto a
	}
	ck = -1
	es = Fn3642(m, l0, ch, 1)
	a = m.M
	if es == ck {
		b = ck
		goto a
	}
r:
	cl = ak + 1
	if cl != 0 {
		O = O + 4
		ak = cl
		goto ad
	}
	an = 0
o:
	et = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if et != 0 {
		goto al
	}
	return 0
c:
	Z = W - d
	if Z < 0 {
		goto am
	}
	n = 61
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(cV) < uint32(n) {
		goto an
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < cW-aI {
		e = aI
		goto t
	}
an:
	cX = Fn2996(m, l0, 1, n)
	a = m.M
	if 0 <= cX {
		goto ao
	}
	aJ = -1
ap:
	if aJ == -1 {
		b = -1
		goto a
	}
	aK = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+Z<<2+8)))
	c3 = Fn3642(m, l0, c2, 1)
	a = m.M
	if c3 == aK {
		b = aK
		goto a
	}
am:
	if c != 1 {
		goto aq
	}
	aL = 17003705
	c4 = Fn12685(m, aL)
	a = m.M
	aM = l0 + 20
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = 0
	aO = Fn3124(m, l0, aL, c4, 1, aN, aN)
	a = m.M
	if -1 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5
ar:
	if aO == -1 {
		b = -1
		goto a
	}
aq:
	if d == 1 {
		goto f
	}
	ac = 2
	aP = 12
	aQ = 0
	o = 1
	p = aQ
as:
	aR = 17053331
	c6 = Fn12685(m, aR)
	a = m.M
	aS = l0 + 20
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 0
	aU = Fn3124(m, l0, aR, c6, 1, aT, aT)
	a = m.M
	if -1 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7
at:
	if aU == -1 {
		goto b
	}
	if c <= o {
		goto au
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(c8+p+12)))
	D = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if aW != 20225472 {
		goto av
	}
	c9 = Fn3003(m, l0, D)
	a = m.M
	E = c9
j:
	if E < 0 {
		goto b
	}
	aZ = aV + 4
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dc == 0 {
		goto e
	}
	a0 = 17053073
	dd = Fn12685(m, a0)
	a = m.M
	a1 = l0 + 20
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = 0
	a3 = Fn3124(m, l0, a0, dd, 1, a2, a2)
	a = m.M
	if -1 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = de
aw:
	if a3 == -1 {
		b = -1
		goto a
	}
	a4 = -1
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dg = Fn3642(m, l0, df, 1)
	a = m.M
	if dg != a4 {
		goto e
	}
	b = a4
	goto a
L:
	Y = *(*int32)(unsafe.Add(a, uint32(U+8)))
	B = *(*int32)(unsafe.Add(a, uint32(Y)))
	aA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aA != 20225472 {
		goto ax
	}
	cN = Fn3003(m, l0, B)
	a = m.M
	C = cN
k:
	if C < 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if cQ == 0 {
		goto c
	}
	aD = 17053073
	cR = Fn12685(m, aD)
	a = m.M
	aE = l0 + 20
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 0
	aG = Fn3124(m, l0, aD, cR, 1, aF, aF)
	a = m.M
	if -1 < aG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
ay:
	if aG == -1 {
		b = -1
		goto a
	}
	aH = -1
	cT = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cU = Fn3642(m, l0, cT, 1)
	a = m.M
	if cU == aH {
		b = aH
		goto a
	}
	goto c
M:
	if as == 20189268 {
		cG = Fn1684(m, l0, z, 10, 0)
		a = m.M
		A = cG
		goto g
	}
	k = Fn2152(m, z)
	a = m.M
	if k == 0 {
		A = -1
		goto g
	}
	cH = Fn3003(m, l0, k)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
u:
	A = cH
	goto g
ax:
	if aA == 20189268 {
		cO = Fn1684(m, l0, B, 10, 0)
		a = m.M
		C = cO
		goto k
	}
	l = Fn2152(m, B)
	a = m.M
	if l == 0 {
		C = -1
		goto k
	}
	cP = Fn3003(m, l0, l)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto v
	}
	Fn2144(m, l)
	a = m.M
v:
	C = cP
	goto k
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch cZ + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aa+e<<2))) = n
	ab = e
w:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ab + 1
	aJ = 0
	goto ap
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = cY
	goto t
aA:
	*(*uint16)(unsafe.Add(a, uint32(aa+e<<1))) = uint16(n)
	ab = e
	goto w
az:
	*(*uint8)(unsafe.Add(a, uint32(aa+e))) = uint8(n)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ab = c0
	goto w
e:
	if Z+o < 0 {
		goto aB
	}
	s = 61
	dq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dq) < uint32(s) {
		goto aC
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < dr-bg {
		f = bg
		goto x
	}
aC:
	ds = Fn2996(m, l0, 1, s)
	a = m.M
	if 0 <= ds {
		goto aD
	}
	bh = -1
aE:
	if bh == -1 {
		b = -1
		goto a
	}
	bi = -1
	dw = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+(W<<(uint(ac)%32)-d<<(uint(ac)%32)+aP)+p)))
	dy = Fn3642(m, l0, dx, 1)
	a = m.M
	if dy == bi {
		b = bi
		goto a
	}
aB:
	if aQ-c+o != -1 {
		goto aF
	}
	bj = 17003705
	dz = Fn12685(m, bj)
	a = m.M
	bk = l0 + 20
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 0
	bm = Fn3124(m, l0, bj, dz, 1, bl, bl)
	a = m.M
	if -1 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dA
aG:
	if bm == -1 {
		b = -1
		goto a
	}
aF:
	bn = o + 1
	if d != bn {
		o = bn
		p = p + 4
		goto as
	}
	goto f
au:
	a5 = 4
	dh = *(*int32)(unsafe.Add(a, uint32(l1+a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dh+(aP-c<<(uint(ac)%32))+p)))
	F = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F+a5)))
	if a7 != 20225472 {
		goto aH
	}
	di = Fn3003(m, l0, F)
	a = m.M
	G = di
l:
	if G < 0 {
		goto b
	}
	ba = a6 + 4
	dl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if dl == 0 {
		goto e
	}
	bb = 17053073
	dm = Fn12685(m, bb)
	a = m.M
	bc = l0 + 20
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 0
	be = Fn3124(m, l0, bb, dm, 1, bd, bd)
	a = m.M
	if -1 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dn
aI:
	if be == -1 {
		b = -1
		goto a
	}
	bf = -1
	do = *(*int32)(unsafe.Add(a, uint32(ba)))
	dp = Fn3642(m, l0, do, 1)
	a = m.M
	if dp == bf {
		b = bf
		goto a
	}
	goto e
av:
	if aW == 20189268 {
		da = Fn1684(m, l0, D, 10, 0)
		a = m.M
		E = da
		goto j
	}
	q = Fn2152(m, D)
	a = m.M
	if q == 0 {
		E = -1
		goto j
	}
	db = Fn3003(m, l0, q)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto y
	}
	Fn2144(m, q)
	a = m.M
y:
	E = db
	goto j
aH:
	if a7 == 20189268 {
		dj = Fn1684(m, l0, F, 10, 0)
		a = m.M
		G = dj
		goto l
	}
	r = Fn2152(m, F)
	a = m.M
	if r == 0 {
		G = -1
		goto l
	}
	dk = Fn3003(m, l0, r)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto z
	}
	Fn2144(m, r)
	a = m.M
z:
	G = dk
	goto l
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	du = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch du + -1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ad+f<<2))) = s
	ae = f
A:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ae + 1
	bh = 0
	goto aE
aD:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = dt
	goto x
aK:
	*(*uint16)(unsafe.Add(a, uint32(ad+f<<1))) = uint16(s)
	ae = f
	goto A
aJ:
	*(*uint8)(unsafe.Add(a, uint32(ad+f))) = uint8(s)
	dv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ae = dv
	goto A
S:
	by = 0
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bz != 20225472 {
		goto aL
	}
	dH = Fn3003(m, l0, I)
	a = m.M
	J = dH
m:
	if J < 0 {
		b = bt
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dK == 0 {
		g = by
		goto d
	}
	bC = 17053073
	dL = Fn12685(m, bC)
	a = m.M
	bD = l0 + 20
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = 0
	bF = Fn3124(m, l0, bC, dL, 1, bE, bE)
	a = m.M
	if -1 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dM
aM:
	if bF == -1 {
		b = -1
		goto a
	}
	bG = -1
	dN = *(*int32)(unsafe.Add(a, uint32(H+4)))
	dO = Fn3642(m, l0, dN, 1)
	a = m.M
	if dO == bG {
		b = bG
		goto a
	}
	g = by
	goto d
aL:
	if bz == 20189268 {
		dI = Fn1684(m, l0, I, 10, 0)
		a = m.M
		J = dI
		goto m
	}
	t = Fn2152(m, I)
	a = m.M
	if t == 0 {
		J = -1
		goto m
	}
	dJ = Fn3003(m, l0, t)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto B
	}
	Fn2144(m, t)
	a = m.M
B:
	J = dJ
	goto m
X:
	if bN == 20189268 {
		dV = Fn1684(m, l0, L, 10, 0)
		a = m.M
		N = dV
		goto h
	}
	u = Fn2152(m, L)
	a = m.M
	if u == 0 {
		N = -1
		goto h
	}
	dW = Fn3003(m, l0, u)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto C
	}
	Fn2144(m, u)
	a = m.M
C:
	N = dW
	goto h
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch d7 + -1 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ai+i<<2))) = v
	aj = i
D:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aj + 1
	bZ = 0
	goto ac
ab:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = d6
	goto q
aO:
	*(*uint16)(unsafe.Add(a, uint32(ai+i<<1))) = uint16(v)
	aj = i
	goto D
aN:
	*(*uint8)(unsafe.Add(a, uint32(ai+i))) = uint8(v)
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = d8
	goto D
af:
	if b8 == 20189268 {
		ee = Fn1684(m, l0, P, 10, 0)
		a = m.M
		Q = ee
		goto i
	}
	w = Fn2152(m, P)
	a = m.M
	if w == 0 {
		Q = -1
		goto i
	}
	ef = Fn3003(m, l0, w)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto E
	}
	Fn2144(m, w)
	a = m.M
E:
	Q = ef
	goto i
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch eq + -1 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(al+j<<2))) = x
	am = j
F:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = am + 1
	cj = 0
	goto ak
aj:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = ep
	goto s
aQ:
	*(*uint16)(unsafe.Add(a, uint32(al+j<<1))) = uint16(x)
	am = j
	goto F
aP:
	*(*uint8)(unsafe.Add(a, uint32(al+j))) = uint8(x)
	er = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	am = er
	goto F
al:
	if an != 0 {
		goto aR
	}
	cm = 17053331
	eu = Fn12685(m, cm)
	a = m.M
	cn = l0 + 20
	ev = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 0
	cp = Fn3124(m, l0, cm, eu, 1, co, co)
	a = m.M
	if -1 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ev
aS:
	if cp == -1 {
		b = -1
		goto a
	}
aR:
	cq = 17022580
	ew = Fn12685(m, cq)
	a = m.M
	cr = l0 + 20
	ex = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = 0
	ct = Fn3124(m, l0, cq, ew, 1, cs, cs)
	a = m.M
	if -1 < ct {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = ex
aT:
	if ct == -1 {
		b = -1
		goto a
	}
	cu = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	R = *(*int32)(unsafe.Add(a, uint32(ao)))
	cv = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if cv != 20225472 {
		goto aU
	}
	ey = Fn3003(m, l0, R)
	a = m.M
	S = ey
n:
	if S < 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if eB == 0 {
		b = cu
		goto a
	}
	cy = 17053073
	eC = Fn12685(m, cy)
	a = m.M
	cz = l0 + 20
	eD = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = 0
	cB = Fn3124(m, l0, cy, eC, 1, cA, cA)
	a = m.M
	if -1 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eD
aV:
	if cB == -1 {
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	eF = Fn3642(m, l0, eE, 1)
	a = m.M
	if eF != -1 {
		b = cu
		goto a
	}
	goto b
aU:
	if cv == 20189268 {
		ez = Fn1684(m, l0, R, 10, 0)
		a = m.M
		S = ez
		goto n
	}
	y = Fn2152(m, R)
	a = m.M
	if y == 0 {
		S = -1
		goto n
	}
	eA = Fn3003(m, l0, y)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto G
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto G
	}
	Fn2144(m, y)
	a = m.M
G:
	S = eA
	goto n
}
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, g, k, b, x, l, n, y, o, z, A, h, B, p, C int32
	var D, q, r, s, i, t, E, u, F, G, H, v, c, d, w, f int32
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 1 {
		f = e
		goto b
	}
	g = l1 + 8
	k = j
e:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x != 0 {
		goto f
	}
	l = 17051922
g:
	n = -1
	y = Fn3010(m, l0, l, n)
	a = m.M
	if y == n {
		c = -1
		goto a
	}
	o = -1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn3642(m, l0, z, 0)
	a = m.M
	if A == o {
		c = o
		goto a
	}
	h = -1
	B = Fn3010(m, l0, 17052275, h)
	a = m.M
	if B == h {
		c = h
		goto a
	}
	p = -1
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = Fn3642(m, l0, C, 2)
	a = m.M
	if D == p {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if q != 0 {
		goto h
	}
	d = 0
c:
	if d == -1 {
		goto i
	}
	w = k + -1
	if w == 0 {
		f = e
		goto b
	}
	g = g + 4
	k = w
	goto e
b:
	return f
i:
	f = -1
	goto b
a:
	d = c
	goto c
f:
	l = 17051916
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(1 <= r) {
		d = 0
		goto c
	}
	s = r
	i = 8
j:
	t = -1
	E = Fn3010(m, l0, 17052293, t)
	a = m.M
	if E != t {
		goto k
	}
	d = -1
	goto c
d:
	d = 0
	goto c
k:
	u = -1
	F = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F+i)))
	H = Fn3642(m, l0, G, 2)
	a = m.M
	if H == u {
		c = u
		goto a
	}
	v = s + -1
	if v != 0 {
		s = v
		i = i + 4
		goto j
	}
	goto d
	goto d
}
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, K, L, s, N, O, b, j, P, Q, k, t, u, R, S, l int32
	var v, n, w, e, T, x, y, U, z, V, W, o, X, A, Y, Z int32
	var B, C, D, p, E, aa, F, ab, ac, ad, G, f, g, H, h, ae int32
	var af, I, ag, ah, c, q, ai, aj, r, J, i int32
	d = 40
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(K) < uint32(d) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < L-s {
		b = s
		goto d
	}
i:
	N = Fn2996(m, l0, 1, d)
	a = m.M
	if 0 <= N {
		goto j
	}
	t = -1
k:
	if t == -1 {
		i = -1
		goto c
	}
	u = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = Fn3642(m, l0, R, 1)
	a = m.M
	if S == u {
		i = u
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v < 1 {
		goto e
	}
	n = l + 8
	w = v
l:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if T != 0 {
		goto m
	}
	x = 17051922
n:
	y = -1
	U = Fn3010(m, l0, x, y)
	a = m.M
	if U == y {
		f = -1
		goto a
	}
	z = -1
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = Fn3642(m, l0, V, 0)
	a = m.M
	if W == z {
		f = z
		goto a
	}
	o = -1
	X = Fn3010(m, l0, 17052275, o)
	a = m.M
	if X == o {
		f = o
		goto a
	}
	A = -1
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Z = Fn3642(m, l0, Y, 2)
	a = m.M
	if Z == A {
		f = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if B != 0 {
		goto o
	}
	g = 0
b:
	if g == -1 {
		i = -1
		goto c
	}
	H = w + -1
	if H != 0 {
		n = n + 4
		w = H
		goto l
	}
e:
	h = 41
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ae) < uint32(h) {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < af-I {
		c = I
		goto f
	}
p:
	ag = Fn2996(m, l0, 1, h)
	a = m.M
	if 0 <= ag {
		goto q
	}
	J = -1
r:
	i = J
c:
	return i
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch P + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j+b<<2))) = d
	k = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = k + 1
	t = 0
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = O
	goto d
t:
	*(*uint16)(unsafe.Add(a, uint32(j+b<<1))) = uint16(d)
	k = b
	goto g
s:
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(d)
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Q
	goto g
a:
	g = f
	goto b
m:
	x = 17051916
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(1 <= C) {
		g = 0
		goto b
	}
	D = C
	p = 8
u:
	E = -1
	aa = Fn3010(m, l0, 17052293, E)
	a = m.M
	if aa != E {
		goto v
	}
	g = -1
	goto b
w:
	g = 0
	goto b
v:
	F = -1
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p)))
	ad = Fn3642(m, l0, ac, 2)
	a = m.M
	if ad == F {
		f = F
		goto a
	}
	G = D + -1
	if G != 0 {
		D = G
		p = p + 4
		goto u
	}
	goto w
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ai + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q+c<<2))) = h
	r = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = r + 1
	J = 0
	goto r
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = ah
	goto f
y:
	*(*uint16)(unsafe.Add(a, uint32(q+c<<1))) = uint16(h)
	r = c
	goto h
x:
	*(*uint8)(unsafe.Add(a, uint32(q+c))) = uint8(h)
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = aj
	goto h
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, aw, ax, ae, ay, az, cc, j, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, i, aA, aB, aC, ct, k, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, g, aD int32
	var aE, aF, cK, cL, y, cM, aG, aH, q, aI, aJ, af, aK, cN, F, ag int32
	var cO, cP, aL, cQ, c, cR, G, aM, aN, H, cS, cT, cU, d, aO, ah int32
	var aP, cV, cW, aQ, I, aR, aS, J, cX, cY, h, K, cZ, c0, aT, c1 int32
	var aU, c2, aV, aW, l, aX, aY, aZ, a0, a1, r, ai, a2, a3, L, a4 int32
	var a5, a6, c3, c4, z, c5, a7, a8, N, A, a9, ba, aj, bb, c6, O int32
	var ak, c7, c8, bc, c9, e, da, P, bd, be, Q, db, dc, dd, f, bf int32
	var al, bg, de, df, bh, R, bi, bj, S, dg, dh, n, T, di, dj, bk int32
	var dk, bl, dl, bm, bn, o, bo, bp, bq, br, bs, s, am, bt, bu, U int32
	var bv, bw, V, bx, by, dm, W, bz, dn, t, bA, do, bB, bC, dp, bD int32
	var dq, bE, X, bF, bG, Y, an, bH, dr, Z, ds, bI, dt, bJ, bK, bL int32
	var B, du, dv, bM, dw, dx, u, ao, dy, dz, ap, bN, bO, dA, C, dB int32
	var dC, bP, dD, dE, v, aq, dF, dG, ar, bQ, p, bR, bS, dH, w, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, as, at, dR, bT, dS, bU, bV, bW int32
	var dT, dU, D, dV, bX, bY, aa, bZ, dW, ab, dX, b0, dY, b1, b2, b3 int32
	var E, dZ, d0, b4, d1, d2, x, au, d3, d4, av, b5, b6, d5, b7, d6 int32
	var b8, d7, b9, ca, d8, b int32
	var ac, ad int64
	var d9, ea float64
	_, _, _, _, _, _, _, _ = ch, cm, cr, cy, cD, cI, dL, dP
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cb + -18 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, d8, 16901546)
	a = m.M
t:
	b = -1
a:
	return b
S:
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bR = 20305228
	bS = 1
	dH = m.G0
	w = dH - 32
	m.G0 = w
	dI = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+87))))
	if dJ&16 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	dK = *(*int32)(unsafe.Add(a, _consts[9]))
	dL = Fn4103(m, dK, 16974082, w)
	a = m.M
	as = -2
u:
	m.G0 = w + 32
	if as != 0 {
		goto X
	}
	at = 17051867
Y:
	dR = Fn12685(m, at)
	a = m.M
	bT = l0 + 20
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = 0
	bV = Fn3124(m, l0, at, dR, 1, bU, bU)
	a = m.M
	if -1 < bV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS
Z:
	if bV == -1 {
		b = -1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bW != 20225472 {
		goto aa
	}
	dT = Fn3003(m, l0, p)
	a = m.M
	aa = dT
b:
	if aa == -1 {
		b = -1
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bZ < 0 {
		goto v
	}
	switch bZ + -97 {
	case 0:
		ab = 16963030
		goto c
	default:
	case 17:
		goto ab
	case 18:
		goto ac
	}
	dW = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, dW, 16944710)
	a = m.M
	return -1
R:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = Fn2995(m, 256)
	a = m.M
	if W != 0 {
		goto ad
	}
	an = -1
w:
	if an == -1 {
		b = -1
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bH < 0 {
		goto x
	}
	switch bH + -97 {
	case 0:
		Z = 16963030
		goto d
	default:
	case 17:
		goto ae
	case 18:
		goto af
	}
	dr = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, dr, 16944710)
	a = m.M
	return -1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bb = -1
	c6 = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	if ak == c6 {
		goto ag
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11]))) = c8 + -1
	e = ak
ah:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	da = Fn2996(m, e, 256, 127)
	a = m.M
	if -1 < da {
		goto ai
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		goto e
	}
	Fn2144(m, P)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	db = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	if db != 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))) = e
	f = 0
f:
	if f == 0 {
		b = bb
		goto a
	}
	if aj == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bf < 1 {
		goto g
	}
	al = aj + 8
	bg = bf
ak:
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	df = Fn3647(m, f, de, 0)
	a = m.M
	if df == -1 {
		goto al
	}
	bh = bg + -1
	if bh == 0 {
		goto g
	}
	al = al + 4
	bg = bh
	goto ak
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aK = -1
	cN = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	if ag == cN {
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11]))) = cP + -1
	c = ag
an:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	cR = Fn2996(m, c, 256, 127)
	a = m.M
	if -1 < cR {
		goto ao
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto h
	}
	Fn2144(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	if cS != 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))) = c
	d = 0
i:
	if d == 0 {
		b = aK
		goto a
	}
	if af == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if aO < 1 {
		goto j
	}
	ah = af + 8
	aP = aO
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	cW = Fn3647(m, d, cV, l2)
	a = m.M
	if cW == -1 {
		goto ar
	}
	aQ = aP + -1
	if aQ == 0 {
		goto j
	}
	ah = ah + 4
	aP = aQ
	goto aq
V:
	aw = -1
	ax = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	ay = 20305228
	az = 20275304
	cc = m.G0
	j = cc - 48
	m.G0 = j
	cd = *(*int32)(unsafe.Add(a, uint32(ae+ax)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&16 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	ch = Fn4103(m, cg, 16974082, j)
	a = m.M
	i = cf
k:
	m.G0 = j + 48
	if i == 0 {
		b = aw
		goto a
	}
	aA = -1
	aB = 20305276
	aC = 20275280
	ct = m.G0
	k = ct - 48
	m.G0 = k
	cu = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&16 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = Fn4103(m, cx, 16974082, k)
	a = m.M
	g = cw
l:
	m.G0 = k + 48
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto y
	}
	Fn2144(m, i)
	a = m.M
y:
	if g == 0 {
		b = aA
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 20225472 {
		goto au
	}
	cK = Fn3003(m, l0, g)
	a = m.M
	q = cK
m:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		b = q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		b = q
		goto a
	}
	Fn2144(m, g)
	a = m.M
	return q
as:
	ci = *(*int32)(unsafe.Add(a, _consts[15]))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = ay
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[9]))
		cm = Fn4103(m, cl, 16974082, j+16)
		a = m.M
		i = ck
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, _consts[16]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if co&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = az
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[9]))
		cr = Fn4103(m, cq, 16974082, j+32)
		a = m.M
		i = cp
		goto k
	}
	cs = Fn3185(m, ae, ay, az, aw)
	a = m.M
	i = cs
	goto k
at:
	cz = *(*int32)(unsafe.Add(a, _consts[17]))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+87))))
	if cA&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[9]))
		cD = Fn4103(m, cC, 16974082, k+16)
		a = m.M
		g = cB
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, _consts[18]))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+87))))
	if cF&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+32)) = aC
		cG = 0
		cH = *(*int32)(unsafe.Add(a, _consts[9]))
		cI = Fn4103(m, cH, 16974082, k+32)
		a = m.M
		g = cG
		goto l
	}
	cJ = Fn3185(m, i, aB, aC, aA)
	a = m.M
	g = cJ
	goto l
au:
	if aF == 20189268 {
		cL = Fn1684(m, l0, g, 10, 0)
		a = m.M
		q = cL
		goto m
	}
	y = Fn2152(m, g)
	a = m.M
	if y == 0 {
		q = -1
		goto m
	}
	cM = Fn3003(m, l0, y)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto z
	}
	Fn2144(m, y)
	a = m.M
z:
	q = cM
	goto m
am:
	aL = Fn2362(m, 36)
	a = m.M
	if aL != 0 {
		c = aL
		goto an
	}
	cQ = Fn4137(m)
	a = m.M
	d = cQ
	goto i
ao:
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(cU)
	d = c
	goto i
ap:
	Fn2365(m, c)
	a = m.M
	d = 0
	goto i
j:
	h = Fn3011(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	if cZ != 0 {
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))) = d
aw:
	if h == 0 {
		b = aK
		goto a
	}
	if l2 != 0 {
		goto ax
	}
	aT = 16906845
	c1 = Fn12685(m, aT)
	a = m.M
	aU = l0 + 20
	c2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 0
	aW = Fn3124(m, l0, aT, c1, 1, aV, aV)
	a = m.M
	if -1 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c2
ay:
	if aW == -1 {
		A = -1
		goto A
	}
	l = Fn2153(m, h)
	a = m.M
	if l != 0 {
		goto az
	}
	a4 = -1
aA:
	if a4 == -1 {
		goto aB
	}
	a5 = 0
aC:
	A = a5
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		b = A
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		b = A
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return A
ar:
	if d == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto n
	}
	Fn2144(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	if cX != 0 {
		goto aD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10]))) = d
aE:
	goto t
B:
	goto aE
aD:
	Fn2365(m, d)
	a = m.M
	goto B
av:
	Fn2365(m, d)
	a = m.M
	goto aw
ax:
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 20225472 {
		goto aF
	}
	c3 = Fn3003(m, l0, h)
	a = m.M
	N = c3
o:
	A = N
	goto A
az:
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 20182860 {
		goto aG
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(h+8)))
	if base.F64_eq(base.F64_abs(d9), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	r = l
D:
	ai = Fn3004(m, l0, r)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		L = ai
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		L = ai
		goto p
	}
	Fn2144(m, r)
	a = m.M
	L = ai
p:
	a4 = L
	goto aA
C:
	aY = -1
	aZ = Fn3184(m, l, 20291696, 20275676, aY)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto E
	}
	Fn2144(m, l)
	a = m.M
E:
	if aZ == 0 {
		L = aY
		goto p
	}
	r = aZ
	goto D
aG:
	if aX == 20158236 {
		goto C
	}
	r = l
	goto D
aB:
	a5 = -1
	goto aC
aF:
	if a6 == 20189268 {
		c4 = Fn1684(m, l0, h, 10, 0)
		a = m.M
		N = c4
		goto o
	}
	z = Fn2152(m, h)
	a = m.M
	if z == 0 {
		N = -1
		goto o
	}
	c5 = Fn3003(m, l0, z)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto F
	}
	Fn2144(m, z)
	a = m.M
F:
	N = c5
	goto o
ag:
	bc = Fn2362(m, 36)
	a = m.M
	if bc != 0 {
		e = bc
		goto ah
	}
	c9 = Fn4137(m)
	a = m.M
	f = c9
	goto f
ai:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(dd)
	f = e
	goto f
aj:
	Fn2365(m, e)
	a = m.M
	f = 0
	goto f
g:
	n = Fn3011(m, f)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	if di != 0 {
		goto aH
	}
	dj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))) = f
aI:
	if n == 0 {
		b = bb
		goto a
	}
	bk = 16803715
	dk = Fn12685(m, bk)
	a = m.M
	bl = l0 + 20
	dl = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 0
	bn = Fn3124(m, l0, bk, dk, 1, bm, bm)
	a = m.M
	if -1 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dl
aJ:
	if bn == -1 {
		V = -1
		goto aK
	}
	o = Fn2153(m, n)
	a = m.M
	if o != 0 {
		goto aL
	}
	bv = -1
aM:
	if bv == -1 {
		goto aN
	}
	bw = 0
aO:
	V = bw
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		b = V
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		b = V
		goto a
	}
	Fn2144(m, n)
	a = m.M
	return V
al:
	if f == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		goto q
	}
	Fn2144(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	if dg != 0 {
		goto aP
	}
	dh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10]))) = f
aQ:
	goto t
G:
	goto aQ
aP:
	Fn2365(m, f)
	a = m.M
	goto G
aH:
	Fn2365(m, f)
	a = m.M
	goto aI
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bo != 20182860 {
		goto aR
	}
	ea = *(*float64)(unsafe.Add(a, uint32(n+8)))
	if base.F64_eq(base.F64_abs(ea), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto H
	}
	s = o
I:
	am = Fn3004(m, l0, s)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		U = am
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		U = am
		goto r
	}
	Fn2144(m, s)
	a = m.M
	U = am
r:
	bv = U
	goto aM
H:
	bp = -1
	bq = Fn3184(m, o, 20291696, 20275676, bp)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto J
	}
	Fn2144(m, o)
	a = m.M
J:
	if bq == 0 {
		U = bp
		goto r
	}
	s = bq
	goto I
aR:
	if bo == 20158236 {
		goto H
	}
	s = o
	goto I
aN:
	bw = -1
	goto aO
ad:
	bz = -1
	dn = Fn3642(m, W, dm, 2)
	a = m.M
	if dn == bz {
		Fn2997(m, W)
		a = m.M
		an = -1
		goto w
	}
	t = Fn3012(m, W)
	a = m.M
	if t == 0 {
		Y = bz
		goto s
	}
	bA = 1
	do = Fn3156(m, t, 20305228, 0, bA, bA)
	a = m.M
	if do != 0 {
		goto aS
	}
	bB = 17051867
aT:
	bC = -1
	dp = Fn3010(m, l0, bB, bC)
	a = m.M
	if dp == bC {
		X = -1
		goto aU
	}
	bD = -1
	dq = Fn3004(m, l0, t)
	a = m.M
	if dq == bD {
		goto aV
	}
	bE = 0
aW:
	X = bE
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		Y = X
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		Y = X
		goto s
	}
	Fn2144(m, t)
	a = m.M
	Y = X
s:
	an = Y
	goto w
aS:
	bB = 16781252
	goto aT
aV:
	bE = bD
	goto aW
x:
	bL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bL == 0 {
		goto aX
	}
	B = 58
	du = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(du) < uint32(B) {
		goto aY
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < dv-bM {
		u = bM
		goto K
	}
aY:
	dw = Fn2996(m, l0, 1, B)
	a = m.M
	if 0 <= dw {
		goto aZ
	}
	bN = -1
a0:
	if bN == -1 {
		b = -1
		goto a
	}
	bO = -1
	dA = Fn3647(m, l0, bL, 1)
	a = m.M
	if dA == bO {
		b = bO
		goto a
	}
aX:
	C = 125
	dB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dB) < uint32(C) {
		goto a1
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < dC-bP {
		v = bP
		goto L
	}
a1:
	dD = Fn2996(m, l0, 1, C)
	a = m.M
	if 0 <= dD {
		goto a2
	}
	bQ = -1
a3:
	return bQ
d:
	ds = Fn12685(m, Z)
	a = m.M
	bI = l0 + 20
	dt = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = 0
	bK = Fn3124(m, l0, Z, ds, 1, bJ, bJ)
	a = m.M
	if -1 < bK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dt
a4:
	if bK == -1 {
		b = -1
		goto a
	}
	goto x
ae:
	Z = 16873069
	goto d
af:
	Z = 16859380
	goto d
K:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch dy + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ao+u<<2))) = B
	ap = u
M:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ap + 1
	bN = 0
	goto a0
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = dx
	goto K
a6:
	*(*uint16)(unsafe.Add(a, uint32(ao+u<<1))) = uint16(B)
	ap = u
	goto M
a5:
	*(*uint8)(unsafe.Add(a, uint32(ao+u))) = uint8(B)
	dz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ap = dz
	goto M
L:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch dF + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aq+v<<2))) = C
	ar = v
N:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ar + 1
	bQ = 0
	goto a3
a2:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = dE
	goto L
a8:
	*(*uint16)(unsafe.Add(a, uint32(aq+v<<1))) = uint16(C)
	ar = v
	goto N
a7:
	*(*uint8)(unsafe.Add(a, uint32(aq+v))) = uint8(C)
	dG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = dG
	goto N
W:
	dM = *(*int32)(unsafe.Add(a, _consts[15]))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM+87))))
	if dN&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(w)+16)) = bR
		dO = *(*int32)(unsafe.Add(a, _consts[9]))
		dP = Fn4103(m, dO, 16974082, w+16)
		a = m.M
		as = -2
		goto u
	}
	dQ = Fn3157(m, p, bR, 0, bS, bS)
	a = m.M
	as = dQ
	goto u
X:
	at = 16781252
	goto Y
aa:
	if bW == 20189268 {
		dU = Fn1684(m, l0, p, 10, 0)
		a = m.M
		aa = dU
		goto b
	}
	D = Fn2152(m, p)
	a = m.M
	if D == 0 {
		aa = -1
		goto b
	}
	dV = Fn3003(m, l0, D)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto O
	}
	Fn2144(m, D)
	a = m.M
O:
	aa = dV
	goto b
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b3 == 0 {
		goto a9
	}
	E = 58
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dZ) < uint32(E) {
		goto ba
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < d0-b4 {
		x = b4
		goto P
	}
ba:
	d1 = Fn2996(m, l0, 1, E)
	a = m.M
	if 0 <= d1 {
		goto bb
	}
	b5 = -1
bc:
	if b5 == -1 {
		b = -1
		goto a
	}
	b6 = -1
	d5 = Fn3647(m, l0, b3, 1)
	a = m.M
	if d5 == b6 {
		b = b6
		goto a
	}
a9:
	b7 = 16781248
	d6 = Fn12685(m, b7)
	a = m.M
	b8 = l0 + 20
	d7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = 0
	ca = Fn3124(m, l0, b7, d6, 1, b9, b9)
	a = m.M
	if -1 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = d7
bd:
	return ca
c:
	dX = Fn12685(m, ab)
	a = m.M
	b0 = l0 + 20
	dY = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = 0
	b2 = Fn3124(m, l0, ab, dX, 1, b1, b1)
	a = m.M
	if -1 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dY
be:
	if b2 == -1 {
		b = -1
		goto a
	}
	goto v
ab:
	ab = 16873069
	goto c
ac:
	ab = 16859380
	goto c
P:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch d3 + -1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(au+x<<2))) = E
	av = x
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = av + 1
	b5 = 0
	goto bc
bb:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = d2
	goto P
bg:
	*(*uint16)(unsafe.Add(a, uint32(au+x<<1))) = uint16(E)
	av = x
	goto Q
bf:
	*(*uint8)(unsafe.Add(a, uint32(au+x))) = uint8(E)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	av = d4
	goto Q
}
func Fn3649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, g, r, N, O, u, P, b, Q, h, v, w, i, R, S, T int32
	var c, x, U, j, y, z, k, V, W, d, l, X, Y, A, B, Z int32
	var e, aa, ab, ac, ad, ae, af, ag, ah, ai, s, t, aj, C, ak, D int32
	var E, F, al, am, f, an, G, H, n, I, o, J, K, p int32
	var q int64
	_, _ = ad, ah
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if r == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = O + -1
	b = r
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 127
	Q = Fn2996(m, b, 256, 127)
	a = m.M
	if -1 < Q {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if R != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = b
	c = 0
b:
	if c == 0 {
		return -1
	}
	x = -1
	U = Fn3642(m, c, l1, 2)
	a = m.M
	if U != x {
		goto m
	}
	if c == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if V != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = c
o:
	return -1
i:
	u = Fn2362(m, 36)
	a = m.M
	if u != 0 {
		b = u
		goto j
	}
	P = Fn4137(m)
	a = m.M
	c = P
	goto b
k:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(T)
	c = b
	goto b
l:
	Fn2365(m, b)
	a = m.M
	c = 0
	goto b
m:
	d = Fn3011(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if X != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = c
q:
	if d == 0 {
		p = x
		goto d
	}
	A = 20305228
	B = 1
	Z = m.G0
	e = Z - 32
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = Fn4103(m, ac, 16974082, e)
	a = m.M
	s = -2
g:
	m.G0 = e + 32
	if s != 0 {
		goto s
	}
	t = 17051867
t:
	aj = Fn12685(m, t)
	a = m.M
	C = l0 + 20
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 0
	E = Fn3124(m, l0, t, aj, 1, D, D)
	a = m.M
	if -1 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
u:
	if E == -1 {
		o = -1
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F != 20225472 {
		goto w
	}
	al = Fn3003(m, l0, d)
	a = m.M
	n = al
e:
	if n == -1 {
		goto x
	}
	I = 0
y:
	o = I
v:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		p = o
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		p = o
		goto d
	}
	Fn2144(m, d)
	a = m.M
	p = o
d:
	return p
f:
	goto o
n:
	Fn2365(m, c)
	a = m.M
	goto f
p:
	Fn2365(m, c)
	a = m.M
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
		ag = *(*int32)(unsafe.Add(a, _consts[9]))
		ah = Fn4103(m, ag, 16974082, e+16)
		a = m.M
		s = -2
		goto g
	}
	ai = Fn3157(m, d, A, 0, B, B)
	a = m.M
	s = ai
	goto g
s:
	t = 16781252
	goto t
w:
	if F == 20189268 {
		am = Fn1684(m, l0, d, 10, 0)
		a = m.M
		n = am
		goto e
	}
	f = Fn2152(m, d)
	a = m.M
	if f == 0 {
		n = -1
		goto e
	}
	an = Fn3003(m, l0, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	n = an
	goto e
x:
	I = -1
	goto y
}
func Fn3650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, g, l, n, b, d, o, p, e, h, i, q, f int32
	if l1 == 0 {
		goto d
	}
	c = 58
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(j) < uint32(c) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < k-g {
		b = g
		goto a
	}
e:
	l = Fn2996(m, l0, 1, c)
	a = m.M
	if 0 <= l {
		goto f
	}
	h = -1
g:
	if h == -1 {
		f = -1
		goto b
	}
	i = -1
	q = Fn3647(m, l0, l1, 1)
	a = m.M
	if q == i {
		f = i
		goto b
	}
d:
	f = 0
b:
	return f
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch o + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	h = 0
	goto g
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = n
	goto a
i:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = p
	goto c
}
func Fn3651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, e, z, f, g, h, A, B, i, C, j, D, k, l int32
	var n, E, F, o, p, q, d, r, G, s, H, t, u, v, I, J int32
	var K, w, b int32
	x = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if x != 0 {
		goto c
	}
	c = 17051922
d:
	y = Fn12685(m, c)
	a = m.M
	e = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	g = Fn3124(m, l0, c, y, 1, f, f)
	a = m.M
	if -1 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z
e:
	if g == -1 {
		b = -1
		goto a
	}
	h = -1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn3642(m, l0, A, 0)
	a = m.M
	if B == h {
		b = h
		goto a
	}
	i = 17052275
	C = Fn12685(m, i)
	a = m.M
	j = l0 + 20
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 0
	l = Fn3124(m, l0, i, C, 1, k, k)
	a = m.M
	if -1 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D
f:
	if l == -1 {
		b = -1
		goto a
	}
	n = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = Fn3642(m, l0, E, 2)
	a = m.M
	if F == n {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 0 {
		goto g
	}
	return 0
a:
	return b
c:
	c = 17051916
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(1 <= p) {
		return 0
	}
	q = p
	d = 8
h:
	r = 17052293
	G = Fn12685(m, r)
	a = m.M
	s = l0 + 20
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 0
	u = Fn3124(m, l0, r, G, 1, t, t)
	a = m.M
	if -1 < u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H
i:
	if u != -1 {
		goto j
	}
	return -1
b:
	return 0
j:
	v = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	J = *(*int32)(unsafe.Add(a, uint32(I+d)))
	K = Fn3642(m, l0, J, 2)
	a = m.M
	if K == v {
		b = v
		goto a
	}
	w = q + -1
	if w != 0 {
		q = w
		d = d + 4
		goto h
	}
	goto b
	goto b
}
func Fn9460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eA, eB, b, eC, eD, cn, eE, eF, aX, co, cp, eG, eH, eI, eJ, cq int32
	var eK, eL, x, eM, cr, eN, bS, eO, eP, cs, eQ, aY, eR, eS, eT, ct int32
	var eU, bT, eV, eW, cu, eX, aZ, eY, eZ, cv, cw, bp, bq, e0, e1, cx int32
	var a0, cy, cz, cA, cB, bU, cC, e2, cD, e3, s, cE, bV, y, cF, bW int32
	var bd, e4, r, cG, z, A, e5, e6, cH, br, e7, e8, e9, fa, a5, cI int32
	var cJ, fb, fc, fd, fe, bs, cK, ff, cL, t, fg, bt, cM, u, fh, ar int32
	var fi, fj, cN, cO, bu, cP, cQ, cR, bX, a1, bv, bY, bZ, fk, cS, cT int32
	var b0, fl, bw, fm, a2, b1, cU, fn, cV, b2, fo, fp, fq, fr, fs, cW int32
	var ft, cX, cY, fu, be, fv, bf, fw, fx, cZ, c0, a3, c1, fy, c2, b3 int32
	var fz, c3, c4, c5, fA, fB, c6, bx, fC, fD, fE, fF, a6, c7, c8, fG int32
	var fH, fI, fJ, fK, fL, c9, fM, da, b4, fN, fO, b5, fP, b6, by, fQ int32
	var fR, fS, a7, bz, db, dc, fT, dd, v, fU, fV, a8, b7, de, fW, fX int32
	var fY, df, dg, fZ, f0, bg, f1, f2, dh, f3, di, b8, f4, f5, bA, f6 int32
	var f7, dj, bB, f8, f9, ga, gb, a9, dk, dl, gc, gd, ge, gf, dm, gg int32
	var dn, w, gh, gi, gj, bh, do, as, bi, dp, dq, bC, dr, bD, ds, dt int32
	var gk, du, bj, dv, dw, gl, dx, gm, dy, dz, dA, dB, dC, gn, b9, bE int32
	var gp, gq, gr, gs, gt, a4, bF, ca, ba, bG, dD, dE, dF, bb, dG, dH int32
	var bH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bI, gu, gv, dS, gw int32
	var dT, dU, cb, dV, cc, cd, ce, dW, cf, dX, dY, dZ, d0, cg, d1, d2 int32
	var gx, gy, d3, d4, gz, ch, d5, gA, d6, d7, at, au, d8, d9, ci, cj int32
	var gB, gC, gD, S, gE, ea, eb, ec, bJ, gF, gG, ed, gH, ee, ef, bK int32
	var eg, eh, ei, ej int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, bk, bl, c, d, e, f, g, h int64
	var i, T, av, U, bL, ek, V, aw, el, W, ax, B, X, bM, ay, bN int64
	var em, Y, az, en, Z, aA, C, aB, aa, aC, ab, aD, D, aE, ac, aF int64
	var ad, aG, E, aH, gQ, gR, bm, bn, j, k, l, n, o, p, q, ae int64
	var aI, af, bO, eo, ag, aJ, ep, ah, aK, F, ai, bP, aL, bQ, eq, aj int64
	var aM, er, ak, aN, G, aO, al, aP, am, aQ, H, aR, an, aS, ao, aT int64
	var I, aU, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, es, bc, et, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, ap, J, K int64
	var L, N, O, P, Q, aV, R, aq, aW, eu, ev, ck, ew, bo, hw, cl int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, cm, hG, ex, ey, bR, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, ez, hT, hU, hV int64
	_, _ = eT, gj
	eA = 0
	eB = m.G0
	b = eB - 304
	m.G0 = b
	gI = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = gI
	eC = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 303
	if eC == 2 {
		cq = 20511676
		goto F
	}
	eD = 20511672
	cn = b + 192
	eE = 0
	eF = m.G0
	aX = eF - 32
	m.G0 = aX
	co = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eE
	cp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = cp
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = co
	eG = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = eG
	gJ = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = gJ
	eH = *(*int32)(unsafe.Add(a, _consts[20]))
	if eH != 2 {
		goto G
	}
	Fn4273(m, cp)
	a = m.M
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = co
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if eJ == eI {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = aX + 32
	cq = 20511676
F:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+256, eK, cq)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eL != 1 {
		goto H
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 304
	return
G:
	Fn8670(m, eD, aX+8)
	a = m.M
	goto k
I:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if eM == 0 {
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, _consts[23]))
	if cr != 0 {
		bS = cr
		goto K
	}
	eN = Fn8643(m)
	a = m.M
	bS = eN
K:
	eO = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	cs = *(*int32)(unsafe.Add(a, _consts[24]))
	if cs != 0 {
		aY = cs
		goto L
	}
	eQ = Fn8644(m)
	a = m.M
	aY = eQ
L:
	eR = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	eS = m.T0[eR].(func(*base.Module, int32) int32)(m, eP)
	a = m.M
	eT = 0
	gO = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gP
	bk = *(*int64)(unsafe.Add(a, uint32(aY+8)))
	bl = bk ^ base.I64_extend_i32_u(eS)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	T = -6364136223846793006
	av = (bl<<(uint(c)%64) | bl&d<<(uint(e)%64) | (bl&f<<(uint(g)%64) | bl&h<<(uint(i)%64)) | (int64(uint64(bk)>>(uint(i)%64))&h | int64(uint64(bk)>>(uint(g)%64))&f | (int64(uint64(bk)>>(uint(e)%64))&d | int64(uint64(bk)>>(uint(c)%64))))) * T
	U = 3278503208170049880
	bL = av<<(uint(c)%64) | av&d<<(uint(e)%64) | (av&f<<(uint(g)%64) | av&h<<(uint(i)%64)) | (int64(uint64(av)>>(uint(i)%64))&h | int64(uint64(av)>>(uint(g)%64))&f | (int64(uint64(av)>>(uint(e)%64))&d | int64(uint64(av)>>(uint(c)%64)))) ^ bl*U
	ek = *(*int64)(unsafe.Add(a, uint32(aY)+56))
	V = bL ^ ek
	aw = (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * T
	el = *(*int64)(unsafe.Add(a, uint32(aY)+32))
	W = V*U ^ (aw<<(uint(c)%64) | aw&d<<(uint(e)%64) | (aw&f<<(uint(g)%64) | aw&h<<(uint(i)%64)) | (int64(uint64(aw)>>(uint(i)%64))&h | int64(uint64(aw)>>(uint(g)%64))&f | (int64(uint64(aw)>>(uint(e)%64))&d | int64(uint64(aw)>>(uint(c)%64))))) ^ el
	ax = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) * T
	B = ax<<(uint(c)%64) | ax&d<<(uint(e)%64) | (ax&f<<(uint(g)%64) | ax&h<<(uint(i)%64)) | (int64(uint64(ax)>>(uint(i)%64))&h | int64(uint64(ax)>>(uint(g)%64))&f | (int64(uint64(ax)>>(uint(e)%64))&d | int64(uint64(ax)>>(uint(c)%64)))) ^ W*U
	X = *(*int64)(unsafe.Add(a, uint32(aY)))
	bM = X ^ -1
	ay = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * bM
	bN = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(ay<<(uint(c)%64)|ay&d<<(uint(e)%64)|(ay&f<<(uint(g)%64)|ay&h<<(uint(i)%64))|(int64(uint64(ay)>>(uint(i)%64))&h|int64(uint64(ay)>>(uint(g)%64))&f|(int64(uint64(ay)>>(uint(e)%64))&d|int64(uint64(ay)>>(uint(c)%64))))^B*bN, B)
	em = *(*int64)(unsafe.Add(a, uint32(aY)+48))
	Y = bL ^ em
	az = (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))) * T
	en = *(*int64)(unsafe.Add(a, uint32(aY)+40))
	Z = Y*U ^ (az<<(uint(c)%64) | az&d<<(uint(e)%64) | (az&f<<(uint(g)%64) | az&h<<(uint(i)%64)) | (int64(uint64(az)>>(uint(i)%64))&h | int64(uint64(az)>>(uint(g)%64))&f | (int64(uint64(az)>>(uint(e)%64))&d | int64(uint64(az)>>(uint(c)%64))))) ^ en
	aA = (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) * T
	C = aA<<(uint(c)%64) | aA&d<<(uint(e)%64) | (aA&f<<(uint(g)%64) | aA&h<<(uint(i)%64)) | (int64(uint64(aA)>>(uint(i)%64))&h | int64(uint64(aA)>>(uint(g)%64))&f | (int64(uint64(aA)>>(uint(e)%64))&d | int64(uint64(aA)>>(uint(c)%64)))) ^ Z*U
	aB = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(aB<<(uint(c)%64)|aB&d<<(uint(e)%64)|(aB&f<<(uint(g)%64)|aB&h<<(uint(i)%64))|(int64(uint64(aB)>>(uint(i)%64))&h|int64(uint64(aB)>>(uint(g)%64))&f|(int64(uint64(aB)>>(uint(e)%64))&d|int64(uint64(aB)>>(uint(c)%64))))^C*bN, C)
	aa = bL ^ en
	aC = (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) * T
	ab = ek ^ (aa*U ^ (aC<<(uint(c)%64) | aC&d<<(uint(e)%64) | (aC&f<<(uint(g)%64) | aC&h<<(uint(i)%64)) | (int64(uint64(aC)>>(uint(i)%64))&h | int64(uint64(aC)>>(uint(g)%64))&f | (int64(uint64(aC)>>(uint(e)%64))&d | int64(uint64(aC)>>(uint(c)%64))))))
	aD = (ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))) * T
	D = aD<<(uint(c)%64) | aD&d<<(uint(e)%64) | (aD&f<<(uint(g)%64) | aD&h<<(uint(i)%64)) | (int64(uint64(aD)>>(uint(i)%64))&h | int64(uint64(aD)>>(uint(g)%64))&f | (int64(uint64(aD)>>(uint(e)%64))&d | int64(uint64(aD)>>(uint(c)%64)))) ^ ab*U
	aE = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * bM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(aE<<(uint(c)%64)|aE&d<<(uint(e)%64)|(aE&f<<(uint(g)%64)|aE&h<<(uint(i)%64))|(int64(uint64(aE)>>(uint(i)%64))&h|int64(uint64(aE)>>(uint(g)%64))&f|(int64(uint64(aE)>>(uint(e)%64))&d|int64(uint64(aE)>>(uint(c)%64))))^D*bN, D)
	ac = bL ^ el
	aF = (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) * T
	ad = em ^ (ac*U ^ (aF<<(uint(c)%64) | aF&d<<(uint(e)%64) | (aF&f<<(uint(g)%64) | aF&h<<(uint(i)%64)) | (int64(uint64(aF)>>(uint(i)%64))&h | int64(uint64(aF)>>(uint(g)%64))&f | (int64(uint64(aF)>>(uint(e)%64))&d | int64(uint64(aF)>>(uint(c)%64))))))
	aG = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * T
	E = aG<<(uint(c)%64) | aG&d<<(uint(e)%64) | (aG&f<<(uint(g)%64) | aG&h<<(uint(i)%64)) | (int64(uint64(aG)>>(uint(i)%64))&h | int64(uint64(aG)>>(uint(g)%64))&f | (int64(uint64(aG)>>(uint(e)%64))&d | int64(uint64(aG)>>(uint(c)%64)))) ^ ad*U
	aH = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * bM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aH<<(uint(c)%64)|aH&d<<(uint(e)%64)|(aH&f<<(uint(g)%64)|aH&h<<(uint(i)%64))|(int64(uint64(aH)>>(uint(i)%64))&h|int64(uint64(aH)>>(uint(g)%64))&f|(int64(uint64(aH)>>(uint(e)%64))&d|int64(uint64(aH)>>(uint(c)%64))))^E*bN, E)
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	if ct != 0 {
		bT = ct
		goto M
	}
	eU = Fn8643(m)
	a = m.M
	bT = eU
M:
	eV = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(bT)))
	cu = *(*int32)(unsafe.Add(a, _consts[24]))
	if cu != 0 {
		aZ = cu
		goto N
	}
	eX = Fn8644(m)
	a = m.M
	aZ = eX
N:
	eY = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, eW)
	a = m.M
	cv = 0
	gQ = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gQ
	gR = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gR
	bm = *(*int64)(unsafe.Add(a, uint32(aZ+8)))
	bn = bm ^ base.I64_extend_i32_u(eZ)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	ae = -6364136223846793006
	aI = (bn<<(uint(j)%64) | bn&k<<(uint(l)%64) | (bn&n<<(uint(o)%64) | bn&p<<(uint(q)%64)) | (int64(uint64(bm)>>(uint(q)%64))&p | int64(uint64(bm)>>(uint(o)%64))&n | (int64(uint64(bm)>>(uint(l)%64))&k | int64(uint64(bm)>>(uint(j)%64))))) * ae
	af = 3278503208170049880
	bO = aI<<(uint(j)%64) | aI&k<<(uint(l)%64) | (aI&n<<(uint(o)%64) | aI&p<<(uint(q)%64)) | (int64(uint64(aI)>>(uint(q)%64))&p | int64(uint64(aI)>>(uint(o)%64))&n | (int64(uint64(aI)>>(uint(l)%64))&k | int64(uint64(aI)>>(uint(j)%64)))) ^ bn*af
	eo = *(*int64)(unsafe.Add(a, uint32(aZ)+56))
	ag = bO ^ eo
	aJ = (ag<<(uint(j)%64) | ag&k<<(uint(l)%64) | (ag&n<<(uint(o)%64) | ag&p<<(uint(q)%64)) | (int64(uint64(ag)>>(uint(q)%64))&p | int64(uint64(ag)>>(uint(o)%64))&n | (int64(uint64(ag)>>(uint(l)%64))&k | int64(uint64(ag)>>(uint(j)%64))))) * ae
	ep = *(*int64)(unsafe.Add(a, uint32(aZ)+32))
	ah = ag*af ^ (aJ<<(uint(j)%64) | aJ&k<<(uint(l)%64) | (aJ&n<<(uint(o)%64) | aJ&p<<(uint(q)%64)) | (int64(uint64(aJ)>>(uint(q)%64))&p | int64(uint64(aJ)>>(uint(o)%64))&n | (int64(uint64(aJ)>>(uint(l)%64))&k | int64(uint64(aJ)>>(uint(j)%64))))) ^ ep
	aK = (ah<<(uint(j)%64) | ah&k<<(uint(l)%64) | (ah&n<<(uint(o)%64) | ah&p<<(uint(q)%64)) | (int64(uint64(ah)>>(uint(q)%64))&p | int64(uint64(ah)>>(uint(o)%64))&n | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))))) * ae
	F = aK<<(uint(j)%64) | aK&k<<(uint(l)%64) | (aK&n<<(uint(o)%64) | aK&p<<(uint(q)%64)) | (int64(uint64(aK)>>(uint(q)%64))&p | int64(uint64(aK)>>(uint(o)%64))&n | (int64(uint64(aK)>>(uint(l)%64))&k | int64(uint64(aK)>>(uint(j)%64)))) ^ ah*af
	ai = *(*int64)(unsafe.Add(a, uint32(aZ)))
	bP = ai ^ -1
	aL = (F<<(uint(j)%64) | F&k<<(uint(l)%64) | (F&n<<(uint(o)%64) | F&p<<(uint(q)%64)) | (int64(uint64(F)>>(uint(q)%64))&p | int64(uint64(F)>>(uint(o)%64))&n | (int64(uint64(F)>>(uint(l)%64))&k | int64(uint64(F)>>(uint(j)%64))))) * bP
	bQ = ai<<(uint(j)%64) | ai&k<<(uint(l)%64) | (ai&n<<(uint(o)%64) | ai&p<<(uint(q)%64)) | (int64(uint64(ai)>>(uint(q)%64))&p | int64(uint64(ai)>>(uint(o)%64))&n | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(aL<<(uint(j)%64)|aL&k<<(uint(l)%64)|(aL&n<<(uint(o)%64)|aL&p<<(uint(q)%64))|(int64(uint64(aL)>>(uint(q)%64))&p|int64(uint64(aL)>>(uint(o)%64))&n|(int64(uint64(aL)>>(uint(l)%64))&k|int64(uint64(aL)>>(uint(j)%64))))^F*bQ, F)
	eq = *(*int64)(unsafe.Add(a, uint32(aZ)+48))
	aj = bO ^ eq
	aM = (aj<<(uint(j)%64) | aj&k<<(uint(l)%64) | (aj&n<<(uint(o)%64) | aj&p<<(uint(q)%64)) | (int64(uint64(aj)>>(uint(q)%64))&p | int64(uint64(aj)>>(uint(o)%64))&n | (int64(uint64(aj)>>(uint(l)%64))&k | int64(uint64(aj)>>(uint(j)%64))))) * ae
	er = *(*int64)(unsafe.Add(a, uint32(aZ)+40))
	ak = aj*af ^ (aM<<(uint(j)%64) | aM&k<<(uint(l)%64) | (aM&n<<(uint(o)%64) | aM&p<<(uint(q)%64)) | (int64(uint64(aM)>>(uint(q)%64))&p | int64(uint64(aM)>>(uint(o)%64))&n | (int64(uint64(aM)>>(uint(l)%64))&k | int64(uint64(aM)>>(uint(j)%64))))) ^ er
	aN = (ak<<(uint(j)%64) | ak&k<<(uint(l)%64) | (ak&n<<(uint(o)%64) | ak&p<<(uint(q)%64)) | (int64(uint64(ak)>>(uint(q)%64))&p | int64(uint64(ak)>>(uint(o)%64))&n | (int64(uint64(ak)>>(uint(l)%64))&k | int64(uint64(ak)>>(uint(j)%64))))) * ae
	G = aN<<(uint(j)%64) | aN&k<<(uint(l)%64) | (aN&n<<(uint(o)%64) | aN&p<<(uint(q)%64)) | (int64(uint64(aN)>>(uint(q)%64))&p | int64(uint64(aN)>>(uint(o)%64))&n | (int64(uint64(aN)>>(uint(l)%64))&k | int64(uint64(aN)>>(uint(j)%64)))) ^ ak*af
	aO = (G<<(uint(j)%64) | G&k<<(uint(l)%64) | (G&n<<(uint(o)%64) | G&p<<(uint(q)%64)) | (int64(uint64(G)>>(uint(q)%64))&p | int64(uint64(G)>>(uint(o)%64))&n | (int64(uint64(G)>>(uint(l)%64))&k | int64(uint64(G)>>(uint(j)%64))))) * bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_rotl(aO<<(uint(j)%64)|aO&k<<(uint(l)%64)|(aO&n<<(uint(o)%64)|aO&p<<(uint(q)%64))|(int64(uint64(aO)>>(uint(q)%64))&p|int64(uint64(aO)>>(uint(o)%64))&n|(int64(uint64(aO)>>(uint(l)%64))&k|int64(uint64(aO)>>(uint(j)%64))))^G*bQ, G)
	al = bO ^ er
	aP = (al<<(uint(j)%64) | al&k<<(uint(l)%64) | (al&n<<(uint(o)%64) | al&p<<(uint(q)%64)) | (int64(uint64(al)>>(uint(q)%64))&p | int64(uint64(al)>>(uint(o)%64))&n | (int64(uint64(al)>>(uint(l)%64))&k | int64(uint64(al)>>(uint(j)%64))))) * ae
	am = eo ^ (al*af ^ (aP<<(uint(j)%64) | aP&k<<(uint(l)%64) | (aP&n<<(uint(o)%64) | aP&p<<(uint(q)%64)) | (int64(uint64(aP)>>(uint(q)%64))&p | int64(uint64(aP)>>(uint(o)%64))&n | (int64(uint64(aP)>>(uint(l)%64))&k | int64(uint64(aP)>>(uint(j)%64))))))
	aQ = (am<<(uint(j)%64) | am&k<<(uint(l)%64) | (am&n<<(uint(o)%64) | am&p<<(uint(q)%64)) | (int64(uint64(am)>>(uint(q)%64))&p | int64(uint64(am)>>(uint(o)%64))&n | (int64(uint64(am)>>(uint(l)%64))&k | int64(uint64(am)>>(uint(j)%64))))) * ae
	H = aQ<<(uint(j)%64) | aQ&k<<(uint(l)%64) | (aQ&n<<(uint(o)%64) | aQ&p<<(uint(q)%64)) | (int64(uint64(aQ)>>(uint(q)%64))&p | int64(uint64(aQ)>>(uint(o)%64))&n | (int64(uint64(aQ)>>(uint(l)%64))&k | int64(uint64(aQ)>>(uint(j)%64)))) ^ am*af
	aR = (H<<(uint(j)%64) | H&k<<(uint(l)%64) | (H&n<<(uint(o)%64) | H&p<<(uint(q)%64)) | (int64(uint64(H)>>(uint(q)%64))&p | int64(uint64(H)>>(uint(o)%64))&n | (int64(uint64(H)>>(uint(l)%64))&k | int64(uint64(H)>>(uint(j)%64))))) * bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(aR<<(uint(j)%64)|aR&k<<(uint(l)%64)|(aR&n<<(uint(o)%64)|aR&p<<(uint(q)%64))|(int64(uint64(aR)>>(uint(q)%64))&p|int64(uint64(aR)>>(uint(o)%64))&n|(int64(uint64(aR)>>(uint(l)%64))&k|int64(uint64(aR)>>(uint(j)%64))))^H*bQ, H)
	an = bO ^ ep
	aS = (an<<(uint(j)%64) | an&k<<(uint(l)%64) | (an&n<<(uint(o)%64) | an&p<<(uint(q)%64)) | (int64(uint64(an)>>(uint(q)%64))&p | int64(uint64(an)>>(uint(o)%64))&n | (int64(uint64(an)>>(uint(l)%64))&k | int64(uint64(an)>>(uint(j)%64))))) * ae
	ao = eq ^ (an*af ^ (aS<<(uint(j)%64) | aS&k<<(uint(l)%64) | (aS&n<<(uint(o)%64) | aS&p<<(uint(q)%64)) | (int64(uint64(aS)>>(uint(q)%64))&p | int64(uint64(aS)>>(uint(o)%64))&n | (int64(uint64(aS)>>(uint(l)%64))&k | int64(uint64(aS)>>(uint(j)%64))))))
	aT = (ao<<(uint(j)%64) | ao&k<<(uint(l)%64) | (ao&n<<(uint(o)%64) | ao&p<<(uint(q)%64)) | (int64(uint64(ao)>>(uint(q)%64))&p | int64(uint64(ao)>>(uint(o)%64))&n | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))))) * ae
	I = aT<<(uint(j)%64) | aT&k<<(uint(l)%64) | (aT&n<<(uint(o)%64) | aT&p<<(uint(q)%64)) | (int64(uint64(aT)>>(uint(q)%64))&p | int64(uint64(aT)>>(uint(o)%64))&n | (int64(uint64(aT)>>(uint(l)%64))&k | int64(uint64(aT)>>(uint(j)%64)))) ^ ao*af
	aU = (I<<(uint(j)%64) | I&k<<(uint(l)%64) | (I&n<<(uint(o)%64) | I&p<<(uint(q)%64)) | (int64(uint64(I)>>(uint(q)%64))&p | int64(uint64(I)>>(uint(o)%64))&n | (int64(uint64(I)>>(uint(l)%64))&k | int64(uint64(I)>>(uint(j)%64))))) * bP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(aU<<(uint(j)%64)|aU&k<<(uint(l)%64)|(aU&n<<(uint(o)%64)|aU&p<<(uint(q)%64))|(int64(uint64(aU)>>(uint(q)%64))&p|int64(uint64(aU)>>(uint(o)%64))&n|(int64(uint64(aU)>>(uint(l)%64))&k|int64(uint64(aU)>>(uint(j)%64))))^I*bQ, I)
	cw = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6])))
	if bq == cw {
		goto O
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6]))) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7]))) = e1 + -1
	Fn2197(m, bq)
	a = m.M
	a0 = bq
P:
	*(*int32)(unsafe.Add(a, uint32(a0+12))) = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+3836)))
	cA = cz + 4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bU = a0 + -8
	*(*int32)(unsafe.Add(a, uint32(cB))) = bU
	cC = a0 + -4
	e2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB | e2&3
	*(*int32)(unsafe.Add(a, uint32(a0+16))) = cv
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = cv
	cD = cy + 3824
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = cz
	*(*int32)(unsafe.Add(a, uint32(cA))) = bU
	s = a0
Q:
	if s == 0 {
		goto R
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bV == cE {
		goto l
	}
	y = b + 264
	cF = b + 136 | 4
	bW = 0
	bd = eA
S:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e4+bW<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + 1
T:
	z = Fn2153(m, r)
	a = m.M
	if z != 0 {
		goto U
	}
	A = b + 264
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[4]))
	cH = e6 + 88
	br = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = e5
	if br == 0 {
		goto V
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	e8 = *(*int32)(unsafe.Add(a, _consts[27]))
	if e8 == 2 {
		goto W
	}
	e9 = 0
	fa = m.G0
	a5 = fa - 16
	m.G0 = a5
	cI = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = e9
	cJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = b + 303
	fb = *(*int32)(unsafe.Add(a, _consts[27]))
	if fb != 2 {
		goto X
	}
	Fn4273(m, cJ)
	a = m.M
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cI
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if fd == fc {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = a5 + 16
W:
	fe = *(*int32)(unsafe.Add(a, _consts[28]))
	if e7 == fe {
		goto Y
	}
	bs = b + 264
	cK = 0
	ff = m.G0
	cL = 48
	t = ff - cL
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(cK)
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(fg)
	Fn11411(m, t+36, t+47)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(bs))) = gV
	m.G0 = t + cL
Z:
	gW = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
f:
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dN {
		goto n
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dO
	if dO != 0 {
		goto n
	}
	Fn2144(m, x)
	a = m.M
n:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dQ == 0 {
		goto aa
	}
	dR = dQ
	bI = dP
ab:
	gu = *(*int32)(unsafe.Add(a, uint32(bI)))
	if gu != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(bI+4)))
		Fn12726(m, gv)
		a = m.M
	}
	dS = dR + -1
	if dS != 0 {
		dR = dS
		bI = bI + 12
		goto ab
	}
aa:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gw != 0 {
		Fn12726(m, dP)
		a = m.M
	}
	dT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dU
	if dU != 0 {
		goto o
	}
	Fn2144(m, s)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cb == 0 {
		goto ac
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dV == 0 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hF = *(*int64)(unsafe.Add(a, uint32(cc)))
	cd = cc + 8
	ce = cc
	cm = (hF ^ -1) & -9187201950435737472
	dW = dV
ae:
	if cm != 0 {
		d0 = cd
		cg = ce
		bR = cm
		goto af
	}
	cf = cd
	dX = ce
ag:
	dY = cf + 8
	dZ = dX + -96
	hG = *(*int64)(unsafe.Add(a, uint32(cf)))
	ex = -9187201950435737472
	ey = hG & ex
	if ey == ex {
		cf = dY
		dX = dZ
		goto ag
	}
	d0 = dY
	cg = dZ
	bR = ey ^ -9187201950435737472
af:
	d1 = 0
	d2 = cg + (d1-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bR)))>>3))*12
	gx = *(*int32)(unsafe.Add(a, uint32(d2+-12)))
	if gx != d1 {
		gy = *(*int32)(unsafe.Add(a, uint32(d2+-8)))
		Fn12726(m, gy)
		a = m.M
	}
	d3 = dW + -1
	if d3 != 0 {
		cd = d0
		ce = cg
		cm = (bR + -1) & bR
		dW = d3
		goto ae
	}
ad:
	d4 = cb * 12 & -8
	if d4+cb != -25 {
		gz = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, gz-d4+-16)
		a = m.M
	}
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ch == 0 {
		goto a
	}
	d5 = ch << 3
	if d5+ch == -17 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12726(m, gA-d5+-8)
	a = m.M
	goto a
J:
	bK = Fn12723(m, 8)
	a = m.M
	if bK == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(bK))) = 19608968
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bK
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eh
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ei {
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ej
	if ej != 0 {
		goto a
	}
	Fn2144(m, x)
	a = m.M
	goto a
l:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto p
	}
	Fn2144(m, x)
	a = m.M
p:
	at = Fn12723(m, 48)
	a = m.M
	if at == 0 {
		goto ah
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(at))) = hM
	au = Fn12723(m, 48)
	a = m.M
	if au == 0 {
		goto ai
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(au))) = hS
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d9 = b + 192
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8796(m, d9, ci, cj, 19630314, 1)
	a = m.M
	ez = 32
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(int32(4631))<<(uint(ez)%64) | base.I64_extend_i32_u(d9)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = base.I64_extend_i32_u(int32(4606))<<(uint(ez)%64) | base.I64_extend_i32_u(int32(19608960))
	Fn8591(m, b+124, 16968084, b+256)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gB != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(b)+196))
		Fn12726(m, gC)
		a = m.M
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = hT
	gD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gD
	S = Fn12723(m, 112)
	a = m.M
	if S == 0 {
		goto aj
	}
	gE = 40
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(gE)
	*(*int64)(unsafe.Add(a, uint32(S))) = 4294967297
	hU = *(*int64)(unsafe.Add(a, uint32(b)+177))
	*(*int64)(unsafe.Add(a, uint32(S)+9)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = hV
	if d8 != 0 {
		goto ak
	}
	ea = 0
al:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ea
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = eb
	if cj == eb {
		goto am
	}
	ec = cj
	bJ = ci
an:
	gF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gF != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
		Fn12726(m, gG)
		a = m.M
	}
	ed = ec + -1
	if ed != 0 {
		ec = ed
		bJ = bJ + 12
		goto an
	}
am:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gH != 0 {
		Fn12726(m, ci)
		a = m.M
	}
	if d8 != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
	goto a
R:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	s = cw
	goto Q
O:
	cx = Fn4220(m, 20187664)
	a = m.M
	if cx == 0 {
		goto ao
	}
	a0 = cx
	goto P
d:
	dI = bW + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bV) < uint32(dJ) {
		goto ap
	}
	dK = dJ
aq:
	if uint32(dI) < uint32(dK) {
		bW = dI
		bd = bH
		goto S
	}
	goto l
e:
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dG {
		bH = bb
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dH
	if dH != 0 {
		bH = bb
		goto d
	}
	Fn2144(m, r)
	a = m.M
	bH = bb
	goto d
g:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto q
	}
	Fn2144(m, r)
	a = m.M
q:
	if 0 <= bA {
		bH = bd
		goto d
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
ar:
	ba = b + 224
	bG = Fn12722(m, 8)
	a = m.M
	if bG != 0 {
		goto as
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	dB = Fn3114(m, r, b+296)
	a = m.M
	if dB != 0 {
		goto au
	}
	dC = b + 264
	gn = m.G0
	b9 = gn - 16
	m.G0 = b9
	bE = Fn4125(m)
	a = m.M
	if bE == 0 {
		goto av
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gq = *(*int32)(unsafe.Add(a, _consts[27]))
	if gq == 2 {
		goto aw
	}
	Fn8564(m, b9+15)
	a = m.M
aw:
	gr = *(*int32)(unsafe.Add(a, _consts[28]))
	if gp == gr {
		goto ax
	}
	Fn8565(m, dC, bE)
	a = m.M
ay:
	m.G0 = b9 + 16
	hy = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hA
	gs = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gt
	goto b
Y:
	Fn8570(m, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	u = b + 136
	fh = m.G0
	ar = fh - 48
	m.G0 = ar
	fi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+87)))
	if fj&16 != 0 {
		goto az
	}
	cN = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < cN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = cN + 1
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cO + 1
aB:
	bu = Fn12722(m, 8)
	a = m.M
	if bu == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bu
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(cP)
	bZ = cQ
r:
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	m.G0 = ar + 48
	fk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if fk != 1 {
		goto aD
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cT
	if cT != 0 {
		goto b
	}
	Fn2144(m, z)
	a = m.M
	goto b
V:
	bt = Fn12722(m, 8)
	a = m.M
	if bt != 0 {
		goto aE
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11406(m, a5+4)
	a = m.M
	goto m
aE:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bt))) = 19765396
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cM)
	goto Z
aF:
	Fn8633(m, 1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(ar)+44)) = 0
	cR = Fn3114(m, z, ar+44)
	a = m.M
	if cR == 0 {
		Fn8616(m, ar+8)
		a = m.M
		g0 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = g0
		bX = ar + 16
		g1 = *(*int64)(unsafe.Add(a, uint32(bX)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = g1
		g2 = *(*int64)(unsafe.Add(a, uint32(bX)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = g2
		g3 = *(*int64)(unsafe.Add(a, uint32(bX)+16))
		*(*int64)(unsafe.Add(a, uint32(u)+32)) = g3
		bZ = 1
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	if a1 != 0 {
		goto aG
	}
	bY = 1
s:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a1
	bZ = 0
	goto r
aG:
	bv = Fn12722(m, a1)
	a = m.M
	if bv == 0 {
		goto aF
	}
	if a1 == 0 {
		bY = bv
		goto s
	}
	base.MemoryCopy(m, bv, cR, a1)
	bY = bv
	goto s
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b0 != fl {
		goto t
	}
	bw = b + 12
	fm = m.G0
	a2 = fm - 16
	m.G0 = a2
	b1 = 4
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	fn = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	cV = cU << 1
	if uint32(b1) < uint32(cV) {
		goto aH
	}
	b2 = b1
aI:
	Fn12063(m, a2+b1, cU, fn, b2, 4, 12)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if fo != 1 {
		goto aJ
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn8633(m, fp, fq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = fs + b0*12
	ft = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = ft
	g8 = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b0 + 1
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		goto u
	}
	Fn2144(m, z)
	a = m.M
u:
	fu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fu == 20150792 {
		goto aK
	}
	be = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < be {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = be + 1
	if be == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = be
	if be != 0 {
		goto h
	}
	Fn2144(m, 20150792)
	a = m.M
h:
	fv = m.G0
	bf = fv - 16
	m.G0 = bf
	if r != 0 {
		goto aL
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	bc = -1
v:
	m.G0 = bf + 16
	if bc != -1 {
		goto w
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[4]))
	c6 = fB + 88
	bx = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = fA
	if bx == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fD = *(*int32)(unsafe.Add(a, _consts[27]))
	if fD == 2 {
		goto aM
	}
	fE = 0
	fF = m.G0
	a6 = fF - 16
	m.G0 = a6
	c7 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fE
	c8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = b + 303
	fG = *(*int32)(unsafe.Add(a, _consts[27]))
	if fG != 2 {
		goto aN
	}
	Fn4273(m, c8)
	a = m.M
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = c7
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if fI == fH {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = a6 + 16
aM:
	fJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if fC != fJ {
		goto aO
	}
	Fn8570(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	goto t
aH:
	b2 = cV
	goto aI
aJ:
	fr = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(bw))) = b2
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = fr
	m.G0 = a2 + 16
	goto aP
aQ:
	Fn8570(m, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ap = hv ^ bc
	J = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	aV = (ap<<(uint(J)%64) | ap&K<<(uint(L)%64) | (ap&N<<(uint(O)%64) | ap&P<<(uint(Q)%64)) | (int64(uint64(ap)>>(uint(Q)%64))&P | int64(uint64(ap)>>(uint(O)%64))&N | (int64(uint64(ap)>>(uint(L)%64))&K | int64(uint64(ap)>>(uint(J)%64))))) * -6364136223846793006
	R = aV<<(uint(J)%64) | aV&K<<(uint(L)%64) | (aV&N<<(uint(O)%64) | aV&P<<(uint(Q)%64)) | (int64(uint64(aV)>>(uint(Q)%64))&P | int64(uint64(aV)>>(uint(O)%64))&N | (int64(uint64(aV)>>(uint(L)%64))&K | int64(uint64(aV)>>(uint(J)%64)))) ^ ap*3278503208170049880
	aq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aW = (R<<(uint(J)%64) | R&K<<(uint(L)%64) | (R&N<<(uint(O)%64) | R&P<<(uint(Q)%64)) | (int64(uint64(R)>>(uint(Q)%64))&P | int64(uint64(R)>>(uint(O)%64))&N | (int64(uint64(R)>>(uint(L)%64))&K | int64(uint64(R)>>(uint(J)%64))))) * (aq ^ -1)
	eu = base.I64_rotl(aW<<(uint(J)%64)|aW&K<<(uint(L)%64)|(aW&N<<(uint(O)%64)|aW&P<<(uint(Q)%64))|(int64(uint64(aW)>>(uint(Q)%64))&P|int64(uint64(aW)>>(uint(O)%64))&N|(int64(uint64(aW)>>(uint(L)%64))&K|int64(uint64(aW)>>(uint(J)%64))))^R*(aq<<(uint(J)%64)|aq&K<<(uint(L)%64)|(aq&N<<(uint(O)%64)|aq&P<<(uint(Q)%64))|(int64(uint64(aq)>>(uint(Q)%64))&P|int64(uint64(aq)>>(uint(O)%64))&N|(int64(uint64(aq)>>(uint(L)%64))&K|int64(uint64(aq)>>(uint(J)%64))))), R)
	gi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gi != 0 {
		goto aR
	}
	gj = Fn9496(m, b+24, b+40)
	a = m.M
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ev = int64(uint64(eu) >> 25)
	do = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = bh & base.I32_wrap_i64(eu)
	dp = do
	dq = do
	bC = bd
aS:
	ck = *(*int64)(unsafe.Add(a, uint32(as+bi)))
	ew = ck ^ ev&127*72340172838076673
	bo = (ew ^ -1) & (ew + -72340172838076673) & -9187201950435737472
aT:
	if bo == 0 {
		goto aU
	}
	dr = 3
	hw = *(*int64)(unsafe.Add(a, uint32(as-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>(uint(dr)%32))+bi)&bh<<(uint(dr)%32)+-8)))
	if bc == hw {
		bb = bC
		goto e
	}
	bo = (bo + -1) & bo
	goto aT
aO:
	dc = 0
	fT = m.G0
	dd = 48
	v = fT - dd
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(dc)
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(fU)
	Fn11411(m, v+36, v+47)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = hm
	m.G0 = v + dd
	fV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if fV == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if b7 == 0 {
		goto aV
	}
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	if de == 0 {
		goto aW
	}
	m.T0[de].(func(*base.Module, int32))(m, b7)
	a = m.M
aW:
	fW = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if fW != 0 {
		Fn12726(m, b7)
		a = m.M
	}
c:
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+87)))
	if f0&16 != 0 {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741824 <= bg {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = bg + 1
	if bg == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = bg
	if bg != 0 {
		goto i
	}
	Fn2144(m, 20225472)
	a = m.M
i:
	if r == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+84)))
	if f2&33554432 == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dh + 1
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	di = s + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(di)))
	if f3 <= b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = b8 + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(f4+b8<<2))) = r
	bA = 0
z:
	if -1 < bA {
		goto g
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[4]))
	dj = f7 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = f6
	if bB == 0 {
		goto ar
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	f9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if f9 == 2 {
		goto aZ
	}
	ga = 0
	gb = m.G0
	a9 = gb - 16
	m.G0 = a9
	dk = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ga
	dl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = b + 303
	gc = *(*int32)(unsafe.Add(a, _consts[27]))
	if gc != 2 {
		goto a0
	}
	Fn4273(m, dl)
	a = m.M
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dk
	ge = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ge == gd {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = a9 + 16
aZ:
	gf = *(*int32)(unsafe.Add(a, _consts[28]))
	if f8 == gf {
		goto aQ
	}
	dm = 0
	gg = m.G0
	dn = 48
	w = gg - dn
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(dm)
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(gh)
	Fn11411(m, w+36, w+47)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = hq
	m.G0 = w + dn
	hr = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hu
	goto g
aK:
	if r == 0 {
		goto B
	}
	fK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+84)))
	if fL&33554432 == 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = c9 + 1
a1:
	fM = *(*int32)(unsafe.Add(a, uint32(s+16)))
	da = s + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(da)))
	if fM <= b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = b4 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(fN+b4<<2))) = r
	b5 = 0
C:
	if -1 < b5 {
		bb = bd
		goto e
	}
	fP = m.G0
	b6 = fP - 16
	m.G0 = b6
	by = Fn4125(m)
	a = m.M
	if by == 0 {
		et = 0
		goto a3
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fR = *(*int32)(unsafe.Add(a, _consts[27]))
	if fR == 2 {
		goto a4
	}
	Fn8564(m, b6+15)
	a = m.M
a4:
	fS = *(*int32)(unsafe.Add(a, _consts[28]))
	if fQ == fS {
		goto a5
	}
	Fn8565(m, b+264, by)
	a = m.M
	et = 1
a3:
	*(*int64)(unsafe.Add(a, uint32(b+256))) = et
	m.G0 = b6 + 16
	ha = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if ha != 1 {
		goto a6
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = he
a7:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aL:
	fw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+84)))
	cZ = fx & 16777216
	if cZ != 0 {
		a3 = r
		goto D
	}
	c0 = Fn507(m, r)
	a = m.M
	if c0 != 0 {
		a3 = c0
		goto D
	}
	bc = -1
	goto v
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if 15 < uint32(c1) {
		goto a8
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = base.I64_extend_i32_s(fy * (1 - c1&3))
	c3 = 0
a9:
	if cZ != 0 {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5
	if c5 != 0 {
		goto j
	}
	Fn2144(m, a3)
	a = m.M
j:
	g9 = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if c3 != 0 {
		goto ba
	}
	es = g9
bb:
	bc = es
	goto v
a8:
	c2 = 8
	b3 = 1
	fz = Fn1664(m, a3, bf+c2, c2, b3, b3, b3)
	a = m.M
	c3 = int32(uint32(fz) >> 31)
	goto a9
ba:
	es = -1
	goto bb
aN:
	Fn11406(m, a6+4)
	a = m.M
	goto x
B:
	Fn4147(m, 16960581, 569)
	a = m.M
	b5 = -1
	goto C
a2:
	fO = Fn1566(m, s, r)
	a = m.M
	b5 = fO
	goto C
a5:
	Fn8570(m, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	a7 = b + 192
	bz = Fn12722(m, 8)
	a = m.M
	if bz != 0 {
		goto bc
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	goto a7
bc:
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bz))) = 19765396
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+28)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(db)
	goto bd
aV:
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(fX < fY) {
		Fn8601(m, a8)
		a = m.M
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	if dg != 0 {
		goto c
	}
	Fn2144(m, a8)
	a = m.M
	goto c
y:
	Fn4147(m, 16960581, 569)
	a = m.M
	bA = -1
	goto z
aY:
	f5 = Fn1566(m, s, r)
	a = m.M
	bA = f5
	goto z
a0:
	Fn11406(m, a9+4)
	a = m.M
	goto A
aU:
	cl = ck & -9187201950435737472
	if dp == 1 {
		bD = bC
		goto be
	}
	if cl == 0 {
		goto bf
	}
	bD = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cl)))>>3) + bi) & bh
be:
	if cl&(ck<<1) != 0 {
		goto bg
	}
	dy = 1
	dz = bD
bh:
	dA = dq + 8
	bi = (dA + bi) & bh
	dp = dy
	dq = dA
	bC = dz
	goto aS
bf:
	dy = 0
	dz = bC
	goto bh
bg:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(as+bD))))
	if ds < 0 {
		du = ds
		bj = bD
		goto bi
	}
	hx = *(*int64)(unsafe.Add(a, uint32(as)))
	dt = int32(uint32(base.I32_wrap_i64(base.I64_ctz(hx&-9187201950435737472))) >> 3)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(as+dt))))
	du = gk
	bj = dt
bi:
	dv = base.I32_wrap_i64(ev) & 127
	*(*uint8)(unsafe.Add(a, uint32(as+bj))) = uint8(dv)
	dw = -8
	*(*uint8)(unsafe.Add(a, uint32(as+(bj+dw)&bh+8))) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(as-bj<<3+dw))) = bc
	gl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gl + dx
	gm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gm - du&dx
	bb = bj
	goto e
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a4 != 0 {
		goto bj
	}
	ca = 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn9497(m, b+72, b+192)
	a = m.M
	bb = bd
	goto e
ax:
	Fn8570(m, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8566(m, dC)
	a = m.M
	goto ay
bk:
	Fn8571(m, 1, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	bF = Fn12723(m, a4)
	a = m.M
	if bF == 0 {
		goto bk
	}
	if a4 == 0 {
		ca = bF
		goto E
	}
	base.MemoryCopy(m, bF, dB, a4)
	ca = bF
	goto E
as:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bG))) = 19765396
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(ba)+28)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(dD)
	goto g
ap:
	dK = bV
	goto aq
aj:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11121(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn11121(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ea = s
	goto al
}
func Fn10042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bJ, jl, b, jm, jn, jo, jp, az, eN, eO, jq, jr, js, jt, eP, dw int32
	var ju, l, ci, dx, eQ, jv, eR, eS, aA, jw, eT, jx, dy, jy, jz, eU int32
	var jA, aB, jB, jC, aP, jD, bK, jE, jF, eV, eW, eX, aQ, eY, cj, eZ int32
	var aC, jG, jH, jI, dz, e0, e1, e2, e3, dA, e4, e5, dB, ck, dC, jJ int32
	var jK, jL, aR, dD, dE, cl, dF, bL, bM, aS, bN, aT, e6, e7, e8, e9 int32
	var fa, jM, o, fb, jN, jO, fc, aU, fd, cm, fe, jP, jQ, jR, ff, jS int32
	var jT, aD, fg, fh, jU, jV, jW, jX, fi, jY, k, fj, v, fk, jZ, dG int32
	var cn, j0, j1, j2, j3, j4, fl, fm, s, j5, j6, fn, A, fo, fp, co int32
	var fq, fr, fs, j7, j8, ft, bO, fu, ac, bP, fv, dH, dI, fw, j9, ka int32
	var dJ, dK, dL, fx, fy, fz, fA, fB, dM, cp, fC, fD, kb, fE, cq, fF int32
	var fG, kc, dN, kd, fH, ke, kf, kg, fI, kh, ki, aE, fJ, fK, kj, kk int32
	var kl, km, fL, kn, ko, kp, kq, fM, fN, cr, kr, fO, fP, t, fQ, j int32
	var dO, fR, fS, fT, fU, fV, ks, dP, cs, kt, ku, kv, kw, kx, aV, fW int32
	var fX, fY, dQ, aW, fZ, dR, ky, bQ, ct, cu, kz, f0, f1, f2, aX, f3 int32
	var dS, kA, bR, cv, cw, kB, f4, f5, f6, aY, f7, dT, kC, bS, cx, cy int32
	var kD, f8, f9, ga, aZ, gb, dU, kE, bT, cz, cA, kF, gc, gd, ge, a0 int32
	var gf, dV, kG, bU, cB, cC, kH, gg, gh, gi, bV, gj, gk, gl, aF, aG int32
	var cD, kI, dW, gm, gn, dX, bW, bX, bY, bZ, b0, aH, b1, b2, kJ, kK int32
	var kL, gp, kM, kN, aI, gq, gr, kO, kP, kQ, kR, dY, B, gs, kS, u int32
	var kT, gt, cE, kU, kV, kW, cF, a1, b3, kX, ad, kY, a2, gu, dZ, kZ int32
	var b4, cG, cH, k0, gv, gw, gx, k1, a3, d0, gy, k2, k3, k4, gz, gA int32
	var aJ, k5, k6, k7, gB, gC, gD, k8, k9, la, gE, lb, lc, aK, gF, gG int32
	var ld, le, lf, lg, gH, ae, lh, gI, li, w, gJ, cI, gK, d1, cJ, cK int32
	var gL, gM, cL, lj, lk, ll, cM, lm, a4, gN, d2, ln, b5, cN, cO, lo int32
	var gO, gP, gQ, lp, lq, gR, d3, d4, d5, cP, cQ, d6, b6, d7, d8, lr int32
	var ls, gS, gT, b7, gU, gV, gW, gX, gY, gZ, g0, d9, ea, eb, cR, cS int32
	var cT, cU, ec, lt, ed, lu, cV, lv, aL, ee, g1, lw, g2, ef, lx, ly int32
	var lz, lA, lB, n, lC, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, a5 int32
	var hd, eg, lD, b8, cW, cX, lE, he, hf, hg, a6, hh, eh, lF, b9, cY int32
	var cZ, lG, hi, hj, hk, hl, ca, hm, hn, ho, hp, hq, c0, lH, lI, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, ei, hC, ej, hD, ek, el int32
	var hE, em, hF, hG, en, hH, hI, c1, lJ, hJ, hK, hL, hM, lK, lL, eo int32
	var hN, hO, c2, hP, hQ, hR, hS, hT, a7, hU, lM, c3, lN, lO, lP, ep int32
	var eq, hV, hW, hX, hY, er, lQ, hZ, h0, es, lR, lS, lT, h1, lU, lV int32
	var aM, h2, h3, lW, lX, lY, lZ, h4, x, l4, l5, h5, l6, p, h6, c4 int32
	var l7, c5, l8, l9, ma, mb, c6, mc, md, h7, h8, h9, me, ia, ib, mf int32
	var mg, mh, mi, mj, ic, mk, ml, aN, id, ie, mm, mn, mo, mp, ig, a8 int32
	var y, ih, ii, mq, q, ij, c7, mr, c8, ms, mt, mu, mv, c9, mw, mx int32
	var ik, il, im, my, et, z, mz, in, mA, r, io, da, mB, db, mC, mD int32
	var mE, mF, dc, mG, mH, ip, iq, ir, mI, mJ, eu, H, mK, mL, a9, mM int32
	var mN, is, it, mO, I, mP, mQ, iu, mR, mS, mT, mU, mV, mW, dd, iv int32
	var ev, iw, ew, ix, ex, ey, iy, ez, iz, iA, eA, iB, iC, de, mX, iD int32
	var iE, iF, iG, mY, iH, iI, af, eB, iJ, eC, iK, eD, eE, iL, eF, iM int32
	var iN, eG, iO, iP, df, mZ, iQ, iR, iS, iT, m0, iU, iV int32
	var m1, m2, m3, m4, m5, m6, cb, cc, c, d, e, f, g, h, i, J int64
	var ag, K, dg, iW, L, ah, iX, N, ai, C, O, dh, aj, di, iY, P int64
	var ak, iZ, Q, al, D, am, R, an, S, ao, E, ap, T, aq, U, ar int64
	var F, as, m7, m8, i0, m9, na, nb, nc, nd, ne, i1, nf, ng, nh, ni int64
	var nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, eH, i2 int64
	var i3, nx, ny, nz, nA, dj, dk, cd, ce, ba, bb, bc, bd, be, bf, bg int64
	var cf, cg, at, nB, nC, nD, V, bh, bi, bj, bk, bl, bm, bn, nE, nF int64
	var W, au, nG, i4, nH, X, bo, bp, bq, br, bs, bt, bu, i5, nI, Y int64
	var av, i6, i7, nJ, Z, bv, bw, bx, by, bz, bA, bB, nK, aa, aw, i8 int64
	var aO, ch, dl, dm, dn, do, dp, dq, dr, ax, ab, bC, bD, bE, bF, bG int64
	var bH, bI, G, ay, i9, ja, eI, jb, jc, ds, jd, eJ, nL, nM, nN, nO int64
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int64
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int64
	var ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA int64
	var oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, je, oP int64
	var oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5 int64
	var o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int64
	var pm, pn, po, pp, eK, pq, jf, jg, dt, pr, ps, pt, pu, pv, pw, px int64
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN int64
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int64
	var eL, p4, jh, ji, du, p5, p6, p7, p8, p9, eM, qa, jj, jk, dv int64
	_, _, _, _, _, _, _, _ = jE, jP, j8, kJ, k8, lR, mh, mK
	bJ = 0
	jl = m.G0
	b = jl - 528
	m.G0 = b
	m1 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = m1
	jm = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 527
	if jm == 2 {
		eP = 20511884
		goto ae
	}
	jn = 20511880
	jo = 0
	jp = m.G0
	az = jp - 32
	m.G0 = az
	eN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = jo
	eO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = eO
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = eN
	jq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = jq
	m2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = m2
	jr = *(*int32)(unsafe.Add(a, _consts[32]))
	if jr != 2 {
		goto af
	}
	Fn4273(m, eO)
	a = m.M
	js = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eN
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if jt == js {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = az + 32
	eP = 20511884
ae:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+120, dw, eP)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ju != 1 {
		goto ag
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	m.G0 = b + 528
	return
af:
	Fn8670(m, jn, az+8)
	a = m.M
	goto x
ag:
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 28256364 <= uint32(ci) {
		goto ah
	}
	dx = ci * 76
	if dx != 0 {
		goto ai
	}
	eR = 4
	eS = 0
	aA = ci
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eS
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jw
	eT = *(*int32)(unsafe.Add(a, _consts[23]))
	if eT != 0 {
		dy = eT
		goto ak
	}
	jx = Fn8643(m)
	a = m.M
	dy = jx
ak:
	jy = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(dy)))
	eU = *(*int32)(unsafe.Add(a, _consts[24]))
	if eU != 0 {
		aB = eU
		goto al
	}
	jA = Fn8644(m)
	a = m.M
	aB = jA
al:
	jB = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	jC = m.T0[jB].(func(*base.Module, int32) int32)(m, jz)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(aB+8)))
	cc = cb ^ base.I64_extend_i32_u(jC)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	J = -6364136223846793006
	ag = (cc<<(uint(c)%64) | cc&d<<(uint(e)%64) | (cc&f<<(uint(g)%64) | cc&h<<(uint(i)%64)) | (int64(uint64(cb)>>(uint(i)%64))&h | int64(uint64(cb)>>(uint(g)%64))&f | (int64(uint64(cb)>>(uint(e)%64))&d | int64(uint64(cb)>>(uint(c)%64))))) * J
	K = 3278503208170049880
	dg = ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64)))) ^ cc*K
	iW = *(*int64)(unsafe.Add(a, uint32(aB)+56))
	L = dg ^ iW
	ah = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * J
	iX = *(*int64)(unsafe.Add(a, uint32(aB)+32))
	N = L*K ^ (ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64))))) ^ iX
	ai = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * J
	C = ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64)))) ^ N*K
	O = *(*int64)(unsafe.Add(a, uint32(aB)))
	dh = O ^ -1
	aj = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * dh
	di = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(aj<<(uint(c)%64)|aj&d<<(uint(e)%64)|(aj&f<<(uint(g)%64)|aj&h<<(uint(i)%64))|(int64(uint64(aj)>>(uint(i)%64))&h|int64(uint64(aj)>>(uint(g)%64))&f|(int64(uint64(aj)>>(uint(e)%64))&d|int64(uint64(aj)>>(uint(c)%64))))^C*di, C)
	iY = *(*int64)(unsafe.Add(a, uint32(aB)+48))
	P = dg ^ iY
	ak = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * J
	iZ = *(*int64)(unsafe.Add(a, uint32(aB)+40))
	Q = P*K ^ (ak<<(uint(c)%64) | ak&d<<(uint(e)%64) | (ak&f<<(uint(g)%64) | ak&h<<(uint(i)%64)) | (int64(uint64(ak)>>(uint(i)%64))&h | int64(uint64(ak)>>(uint(g)%64))&f | (int64(uint64(ak)>>(uint(e)%64))&d | int64(uint64(ak)>>(uint(c)%64))))) ^ iZ
	al = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * J
	D = al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(al)>>(uint(i)%64))&h | int64(uint64(al)>>(uint(g)%64))&f | (int64(uint64(al)>>(uint(e)%64))&d | int64(uint64(al)>>(uint(c)%64)))) ^ Q*K
	am = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * dh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(am<<(uint(c)%64)|am&d<<(uint(e)%64)|(am&f<<(uint(g)%64)|am&h<<(uint(i)%64))|(int64(uint64(am)>>(uint(i)%64))&h|int64(uint64(am)>>(uint(g)%64))&f|(int64(uint64(am)>>(uint(e)%64))&d|int64(uint64(am)>>(uint(c)%64))))^D*di, D)
	R = dg ^ iZ
	an = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * J
	S = iW ^ (R*K ^ (an<<(uint(c)%64) | an&d<<(uint(e)%64) | (an&f<<(uint(g)%64) | an&h<<(uint(i)%64)) | (int64(uint64(an)>>(uint(i)%64))&h | int64(uint64(an)>>(uint(g)%64))&f | (int64(uint64(an)>>(uint(e)%64))&d | int64(uint64(an)>>(uint(c)%64))))))
	ao = (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) * J
	E = ao<<(uint(c)%64) | ao&d<<(uint(e)%64) | (ao&f<<(uint(g)%64) | ao&h<<(uint(i)%64)) | (int64(uint64(ao)>>(uint(i)%64))&h | int64(uint64(ao)>>(uint(g)%64))&f | (int64(uint64(ao)>>(uint(e)%64))&d | int64(uint64(ao)>>(uint(c)%64)))) ^ S*K
	ap = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * dh
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(ap<<(uint(c)%64)|ap&d<<(uint(e)%64)|(ap&f<<(uint(g)%64)|ap&h<<(uint(i)%64))|(int64(uint64(ap)>>(uint(i)%64))&h|int64(uint64(ap)>>(uint(g)%64))&f|(int64(uint64(ap)>>(uint(e)%64))&d|int64(uint64(ap)>>(uint(c)%64))))^E*di, E)
	T = dg ^ iX
	aq = (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) * J
	U = iY ^ (T*K ^ (aq<<(uint(c)%64) | aq&d<<(uint(e)%64) | (aq&f<<(uint(g)%64) | aq&h<<(uint(i)%64)) | (int64(uint64(aq)>>(uint(i)%64))&h | int64(uint64(aq)>>(uint(g)%64))&f | (int64(uint64(aq)>>(uint(e)%64))&d | int64(uint64(aq)>>(uint(c)%64))))))
	ar = (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))) * J
	F = ar<<(uint(c)%64) | ar&d<<(uint(e)%64) | (ar&f<<(uint(g)%64) | ar&h<<(uint(i)%64)) | (int64(uint64(ar)>>(uint(i)%64))&h | int64(uint64(ar)>>(uint(g)%64))&f | (int64(uint64(ar)>>(uint(e)%64))&d | int64(uint64(ar)>>(uint(c)%64)))) ^ U*K
	as = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * dh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(as<<(uint(c)%64)|as&d<<(uint(e)%64)|(as&f<<(uint(g)%64)|as&h<<(uint(i)%64))|(int64(uint64(as)>>(uint(i)%64))&h|int64(uint64(as)>>(uint(g)%64))&f|(int64(uint64(as)>>(uint(e)%64))&d|int64(uint64(as)>>(uint(c)%64))))^F*di, F)
	aP = b + 120
	jD = m.G0
	bK = jD - 16
	m.G0 = bK
	if aA != 0 {
		goto am
	}
	jE = 0
	m7 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = m7
	m8 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(aP))) = m8
an:
	m.G0 = bK + 16
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = ne
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		e5 = dA
		goto ao
	}
	e4 = dA + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = e4
	e5 = e4
ao:
	dB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dB == 0 {
		eo = e5
		goto y
	}
	ck = b + 252
	dC = b + 496
	i1 = base.I64_extend_i32_u(b + 72)
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aR = 0
	dD = aR
	dE = jJ
	cl = jK
	dF = jL
	bL = aR
	bM = aR
	aS = aR
	bN = aR
	aT = aR
	e6 = bJ
	e7 = bJ
	e8 = bJ
	e9 = bJ
	fa = bJ
ap:
	jM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(jM+dD<<2)))
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fb + 1
aq:
	jN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+87)))
	if jO&32 != 0 {
		goto ar
	}
	fc = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < fc {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = fc + 1
as:
	aU = b + 120
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fd + 1
at:
	cm = Fn12722(m, 8)
	a = m.M
	if cm != 0 {
		goto au
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2144(m, l)
	a = m.M
	goto e
A:
	iU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iU {
		goto e
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iV
	if iV != 0 {
		goto e
	}
	goto z
y:
	if 1073741823 < eo {
		goto B
	}
	hN = eo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hN
	if hN != 0 {
		goto B
	}
	Fn2144(m, l)
	a = m.M
B:
	hO = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c2 == hO {
		es = hO
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	hQ = c2 & 3
	hR = 0
	if uint32(c2) < 4 {
		hV = hR
		hW = hR
		goto av
	}
	hS = 0
	hT = hS
	a7 = hP + 300
	hU = hS
aw:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(a7+-228))))
	c3 = 2
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(a7+-152))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(a7+-76))))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ep = hT + base.B2i32(uint32(lM) < uint32(c3)) + base.B2i32(uint32(lN) < uint32(c3)) + base.B2i32(uint32(lO) < uint32(c3)) + base.B2i32(uint32(lP) < uint32(c3))
	eq = hU + 4
	if c2&-4 != eq {
		hT = ep
		a7 = a7 + 304
		hU = eq
		goto aw
	}
	if hQ == 0 {
		es = ep
		goto C
	}
	hV = ep
	hW = eq
av:
	hX = hQ
	hY = hV
	er = hW*76 + hP + 72
ax:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	hZ = hY + base.B2i32(uint32(lQ) < 2)
	h0 = hX + -1
	if h0 != 0 {
		hX = h0
		hY = hZ
		er = er + 76
		goto ax
	}
	es = hZ
C:
	lR = 0
	pr = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = pr
	lS = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if lS == 2 {
		h4 = 20511948
		goto ay
	}
	lT = 20511944
	h1 = b + 440
	lU = 0
	lV = m.G0
	aM = lV - 32
	m.G0 = aM
	h2 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = lU
	h3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = h3
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = h2
	lW = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = lW
	ps = *(*int64)(unsafe.Add(a, uint32(h1)))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ps
	lX = *(*int32)(unsafe.Add(a, _consts[35]))
	if lX != 2 {
		goto az
	}
	Fn4273(m, h3)
	a = m.M
	lY = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = h2
	lZ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if lZ == lY {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = aM + 32
	h4 = 20511948
ay:
	if l2 == 0 {
		goto E
	}
	x = b + 280
	l4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	l5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = 0
	l6 = m.G0
	p = l6 - 96
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = h5
	h6 = Fn1799(m, l4, l5, p+44)
	a = m.M
	if h6 < h5 {
		goto aA
	}
	if h6 == 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	Fn8690(m, p, c4)
	a = m.M
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l7 == 0 {
		goto aC
	}
	pt = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = pw
	h7 = 1
aD:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < h8 {
		goto j
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = h9
	if h9 != 0 {
		goto j
	}
	Fn2144(m, c4)
	a = m.M
j:
	m.G0 = p + 96
	me = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if me == 0 {
		goto aE
	}
	af = b + 288
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p5 = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p8
	Fn9777(m, b+228)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eB == 0 {
		goto F
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if iJ == 0 {
		goto aF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	p9 = *(*int64)(unsafe.Add(a, uint32(eC)))
	iK = iJ
	eD = eC
	eE = eC + 8
	eM = (p9 ^ -1) & -9187201950435737472
aG:
	if eM != 0 {
		eG = eD
		iO = eE
		dv = eM
		goto aH
	}
	iL = eD
	eF = eE
aI:
	iM = eF + 8
	iN = iL + -96
	qa = *(*int64)(unsafe.Add(a, uint32(eF)))
	jj = -9187201950435737472
	jk = qa & jj
	if jk == jj {
		iL = iN
		eF = iM
		goto aI
	}
	eG = iN
	iO = iM
	dv = jk ^ -9187201950435737472
aH:
	iP = 0
	df = *(*int32)(unsafe.Add(a, uint32(eG+(iP-int32(uint32(base.I32_wrap_i64(base.I64_ctz(dv)))>>3))*12+-12)))
	mZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if iP < mZ {
		goto aJ
	}
	Fn8601(m, df)
	a = m.M
q:
	iS = iK + -1
	if iS != 0 {
		iK = iS
		eD = eG
		eE = iO
		eM = (dv + -1) & dv
		goto aG
	}
aF:
	iT = eB * 12 & -8
	if iT+eB == -25 {
		goto F
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12725(m, m0-iT+-16)
	a = m.M
F:
	goto A
aK:
	lL = *(*int32)(unsafe.Add(a, uint32(l)))
	eo = lL
	goto y
f:
	hy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hy {
		goto G
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hz
	if hz != 0 {
		goto G
	}
	Fn2144(m, o)
	a = m.M
G:
	hA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hA {
		goto H
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hB
	if hB != 0 {
		goto H
	}
	Fn2144(m, l)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ei == 0 {
		goto I
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hC == 0 {
		goto aL
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	pp = *(*int64)(unsafe.Add(a, uint32(ej)))
	hD = hC
	ek = ej
	el = ej + 8
	eK = (pp ^ -1) & -9187201950435737472
aM:
	if eK != 0 {
		en = ek
		hH = el
		dt = eK
		goto aN
	}
	hE = ek
	em = el
aO:
	hF = em + 8
	hG = hE + -96
	pq = *(*int64)(unsafe.Add(a, uint32(em)))
	jf = -9187201950435737472
	jg = pq & jf
	if jg == jf {
		hE = hG
		em = hF
		goto aO
	}
	en = hG
	hH = hF
	dt = jg ^ -9187201950435737472
aN:
	hI = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(en+(hI-int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt)))>>3))*12+-12)))
	lJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if hI < lJ {
		goto aP
	}
	Fn8601(m, c1)
	a = m.M
r:
	hL = hD + -1
	if hL != 0 {
		hD = hL
		ek = en
		el = hH
		eK = (dt + -1) & dt
		goto aM
	}
aL:
	hM = ei * 12 & -8
	if hM+ei == -25 {
		goto I
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12725(m, lK-hM+-16)
	a = m.M
I:
	Fn9777(m, b+228)
	a = m.M
	goto A
g:
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		goto f
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
	goto f
ah:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8571(m, 4, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eQ = Fn12723(m, dx)
	a = m.M
	if eQ == 0 {
		goto aQ
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eR = eQ
	eS = ci
	aA = jv
	goto aj
am:
	if uint32(aA) < 15 {
		goto aR
	}
	if 536870911 < uint32(aA) {
		goto aS
	}
	jF = base.I32_div_u_s(aA<<3, int32(7))
	aQ = int32(1) << (uint(32-base.I32_clz(jF+-1)) % 32)
aT:
	i0 = base.I64_extend_i32_u(int32(12)) * base.I64_extend_i32_u(aQ)
	if base.I32_wrap_i64(int64(uint64(i0)>>32)) != 0 {
		goto l
	}
	eY = base.I32_wrap_i64(i0)
	if 4294967288 < uint32(eY) {
		goto l
	}
	cj = aQ + 8
	eZ = (eY + 7) & -8
	aC = cj + eZ
	if uint32(aC) < uint32(cj) {
		goto l
	}
	if 2147483640 < uint32(aC) {
		goto l
	}
	if aC != 0 {
		goto aU
	}
	e0 = 8
aV:
	e1 = e0 + eZ
	if cj == 0 {
		goto aW
	}
	base.MemoryFill(m, e1, int32(255), cj)
aW:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 0
	e2 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(aP))) = e1
	if uint32(aQ) < 9 {
		goto aX
	}
	e3 = int32(uint32(aQ)>>3) * 7
aY:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = e3
	goto an
l:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	eV = 4
	eW = 8
	if uint32(aA) < uint32(eV) {
		goto aZ
	}
	eX = aA&eW + eW
a0:
	aQ = eX
	goto aT
aZ:
	eX = eV
	goto a0
aU:
	if 7 < uint32(aC) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = 0
	jG = Fn12730(m, bK+12, 8, aC)
	a = m.M
	if jG != 0 {
		goto a2
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	dz = jH
a3:
	if dz != 0 {
		e0 = dz
		goto aV
	}
a2:
	Fn8571(m, 8, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	jI = Fn12722(m, aC)
	a = m.M
	dz = jI
	goto a3
aX:
	e3 = e2
	goto aY
a4:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	jP = 0
	nj = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = nj
	jQ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if jQ == 2 {
		fi = 20511996
		goto a5
	}
	jR = 20511992
	ff = b + 440
	jS = 0
	jT = m.G0
	aD = jT - 32
	m.G0 = aD
	fg = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = jS
	fh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = fh
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = fg
	jU = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = jU
	nk = *(*int64)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = nk
	jV = *(*int32)(unsafe.Add(a, _consts[37]))
	if jV != 2 {
		goto a6
	}
	Fn4273(m, fh)
	a = m.M
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fg
	jX = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if jX == jW {
		goto J
	}
	Fn8563(m)
	a = m.M
J:
	m.G0 = aD + 32
	fi = 20511996
a5:
	Fn9344(m, b+120, o, fi)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jY != 1 {
		goto a7
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = no
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ni
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(cm))) = o
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+28)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(fe)
	goto a8
a6:
	Fn8670(m, jR, aD+8)
	a = m.M
	goto J
a7:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fj + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	v = Fn3114(m, k, b+120)
	a = m.M
	if v != 0 {
		goto ba
	}
	fk = b + 488
	jZ = m.G0
	dG = jZ - 16
	m.G0 = dG
	cn = Fn4125(m)
	a = m.M
	if cn == 0 {
		goto bb
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	j1 = *(*int32)(unsafe.Add(a, _consts[27]))
	if j1 == 2 {
		goto bc
	}
	Fn8564(m, dG+15)
	a = m.M
bc:
	j2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if j0 == j2 {
		goto bd
	}
	Fn8565(m, fk, cn)
	a = m.M
be:
	m.G0 = dG + 16
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fl {
		goto K
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fm
	if fm != 0 {
		goto K
	}
	Fn2144(m, k)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	np = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(dC)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nr
	goto g
ba:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[21]))
	if j6 <= j5 {
		goto a4
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fn + 1
bf:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nv
	A = b + 120
	nw = *(*int64)(unsafe.Add(a, uint32(A)+16))
	eH = (nw + base.I64_extend_i32_u(s)) * 6364136223846793005
	if 8 < uint32(s) {
		goto bg
	}
	if 1 < uint32(s) {
		goto bh
	}
	i2 = 0
	if s != 1 {
		dj = i2
		dk = i2
		goto s
	}
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	dj = i3
	dk = i3
s:
	cd = *(*int64)(unsafe.Add(a, uint32(A)))
	ce = cd ^ dj
	ba = 56
	bb = 65280
	bc = 40
	bd = 16711680
	be = 24
	bf = 4278190080
	bg = 8
	cf = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cg = cf ^ dk
	at = (ce<<(uint(ba)%64) | ce&bb<<(uint(bc)%64) | (ce&bd<<(uint(be)%64) | ce&bf<<(uint(bg)%64)) | (int64(uint64(cd)>>(uint(bg)%64))&bf | int64(uint64(cd)>>(uint(be)%64))&bd | (int64(uint64(cd)>>(uint(bc)%64))&bb | int64(uint64(cd)>>(uint(ba)%64))))) * (cg ^ -1)
	nB = *(*int64)(unsafe.Add(a, uint32(A)+24))
	aO = base.I64_rotl(at<<(uint(ba)%64)|at&bb<<(uint(bc)%64)|(at&bd<<(uint(be)%64)|at&bf<<(uint(bg)%64))|(int64(uint64(at)>>(uint(bg)%64))&bf|int64(uint64(at)>>(uint(be)%64))&bd|(int64(uint64(at)>>(uint(bc)%64))&bb|int64(uint64(at)>>(uint(ba)%64))))^(nB+eH)^(cg<<(uint(ba)%64)|cg&bb<<(uint(bc)%64)|(cg&bd<<(uint(be)%64)|cg&bf<<(uint(bg)%64))|(int64(uint64(cf)>>(uint(bg)%64))&bf|int64(uint64(cf)>>(uint(be)%64))&bd|(int64(uint64(cf)>>(uint(bc)%64))&bb|int64(uint64(cf)>>(uint(ba)%64)))))*ce, int64(23))
L:
	ch = aO ^ 255
	dl = 56
	dm = 65280
	dn = 40
	do = 16711680
	dp = 24
	dq = 4278190080
	dr = 8
	ax = (ch<<(uint(dl)%64) | ch&dm<<(uint(dn)%64) | (ch&do<<(uint(dp)%64) | ch&dq<<(uint(dr)%64)) | (int64(uint64(aO)>>(uint(dr)%64))&dq | int64(uint64(aO)>>(uint(dp)%64))&do | (int64(uint64(aO)>>(uint(dn)%64))&dm | int64(uint64(aO)>>(uint(dl)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ax<<(uint(dl)%64) | ax&dm<<(uint(dn)%64) | (ax&do<<(uint(dp)%64) | ax&dq<<(uint(dr)%64)) | (int64(uint64(ax)>>(uint(dr)%64))&dq | int64(uint64(ax)>>(uint(dp)%64))&do | (int64(uint64(ax)>>(uint(dn)%64))&dm | int64(uint64(ax)>>(uint(dl)%64)))) ^ ch*3278503208170049880
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	bC = 56
	bD = 65280
	bE = 40
	bF = 16711680
	bG = 24
	bH = 4278190080
	bI = 8
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ay = (G<<(uint(bC)%64) | G&bD<<(uint(bE)%64) | (G&bF<<(uint(bG)%64) | G&bH<<(uint(bI)%64)) | (int64(uint64(G)>>(uint(bI)%64))&bH | int64(uint64(G)>>(uint(bG)%64))&bF | (int64(uint64(G)>>(uint(bE)%64))&bD | int64(uint64(G)>>(uint(bC)%64))))) * (ab ^ -1)
	i9 = base.I64_rotl((ab<<(uint(bC)%64)|ab&bD<<(uint(bE)%64)|(ab&bF<<(uint(bG)%64)|ab&bH<<(uint(bI)%64))|(int64(uint64(ab)>>(uint(bI)%64))&bH|int64(uint64(ab)>>(uint(bG)%64))&bF|(int64(uint64(ab)>>(uint(bE)%64))&bD|int64(uint64(ab)>>(uint(bC)%64)))))*G^(ay<<(uint(bC)%64)|ay&bD<<(uint(bE)%64)|(ay&bF<<(uint(bG)%64)|ay&bH<<(uint(bI)%64))|(int64(uint64(ay)>>(uint(bI)%64))&bH|int64(uint64(ay)>>(uint(bG)%64))&bF|(int64(uint64(ay)>>(uint(bE)%64))&bD|int64(uint64(ay)>>(uint(bC)%64))))), G)
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j7 != 0 {
		goto bi
	}
	j8 = Fn10126(m, b, b+16)
	a = m.M
bi:
	ft = dD + 1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ja = int64(uint64(i9) >> 25)
	fu = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = bO & base.I32_wrap_i64(i9)
	fv = fu
	dH = fu
	dI = e6
bj:
	eI = *(*int64)(unsafe.Add(a, uint32(ac+bP)))
	jb = eI ^ ja&127*72340172838076673
	jc = (jb ^ -1) & (jb + -72340172838076673) & -9187201950435737472
	if jc == 0 {
		goto bk
	}
	ds = jc
bl:
	fw = ac + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(ds)))>>3)+bP)&bO)*12
	j9 = *(*int32)(unsafe.Add(a, uint32(fw+-4)))
	if s != j9 {
		goto bm
	}
	ka = *(*int32)(unsafe.Add(a, uint32(fw+-8)))
	dJ = 0
	if s == dJ {
		dM = dJ
		goto M
	}
	dK = v
	dL = ka
	fx = s
bn:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if fy != fz {
		goto bo
	}
	fA = 1
	fB = fx + -1
	if fB != 0 {
		dK = dK + fA
		dL = dL + fA
		fx = fB
		goto bn
	}
	dM = dJ
M:
	if dM == 0 {
		goto bp
	}
bm:
	jd = (ds + -1) & ds
	if jd != 0 {
		ds = jd
		goto bl
	}
bk:
	eJ = eI & -9187201950435737472
	if fv == 1 {
		cp = dI
		goto bq
	}
	if eJ == 0 {
		goto br
	}
	cp = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(eJ)))>>3) + bP) & bO
bq:
	if eJ&(eI<<1) != 0 {
		goto bs
	}
	ht = 1
	hu = cp
bt:
	hv = dH + 8
	bP = (hv + bP) & bO
	fv = ht
	dH = hv
	dI = hu
	goto bj
bd:
	Fn8570(m, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn8566(m, fk)
	a = m.M
	goto be
bg:
	if 16 < uint32(s) {
		goto bu
	}
	nC = *(*int64)(unsafe.Add(a, uint32(A)))
	nD = *(*int64)(unsafe.Add(a, uint32(v)))
	V = nC ^ nD
	bh = 56
	bi = 65280
	bj = 40
	bk = 16711680
	bl = 24
	bm = 4278190080
	bn = 8
	nE = *(*int64)(unsafe.Add(a, uint32(A)+8))
	nF = *(*int64)(unsafe.Add(a, uint32(v+s+-8)))
	W = nE ^ nF
	au = (V<<(uint(bh)%64) | V&bi<<(uint(bj)%64) | (V&bk<<(uint(bl)%64) | V&bm<<(uint(bn)%64)) | (int64(uint64(V)>>(uint(bn)%64))&bm | int64(uint64(V)>>(uint(bl)%64))&bk | (int64(uint64(V)>>(uint(bj)%64))&bi | int64(uint64(V)>>(uint(bh)%64))))) * (W ^ -1)
	nG = *(*int64)(unsafe.Add(a, uint32(A)+24))
	aO = base.I64_rotl(au<<(uint(bh)%64)|au&bi<<(uint(bj)%64)|(au&bk<<(uint(bl)%64)|au&bm<<(uint(bn)%64))|(int64(uint64(au)>>(uint(bn)%64))&bm|int64(uint64(au)>>(uint(bl)%64))&bk|(int64(uint64(au)>>(uint(bj)%64))&bi|int64(uint64(au)>>(uint(bh)%64))))^(nG+eH)^(W<<(uint(bh)%64)|W&bi<<(uint(bj)%64)|(W&bk<<(uint(bl)%64)|W&bm<<(uint(bn)%64))|(int64(uint64(W)>>(uint(bn)%64))&bm|int64(uint64(W)>>(uint(bl)%64))&bk|(int64(uint64(W)>>(uint(bj)%64))&bi|int64(uint64(W)>>(uint(bh)%64)))))*V, int64(23))
	goto L
bh:
	fo = v + s
	if !(3 < uint32(s)) {
		nx = int64(*(*uint8)(unsafe.Add(a, uint32(fo+-1))))
		ny = int64(*(*uint16)(unsafe.Add(a, uint32(v))))
		dj = ny
		dk = nx
		goto s
	}
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(fo+-4))))
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	dj = nA
	dk = nz
	goto s
bu:
	i4 = *(*int64)(unsafe.Add(a, uint32(A)))
	fp = v + s + -16
	nH = *(*int64)(unsafe.Add(a, uint32(fp)))
	X = i4 ^ nH
	bo = 56
	bp = 65280
	bq = 40
	br = 16711680
	bs = 24
	bt = 4278190080
	bu = 8
	i5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	nI = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	Y = i5 ^ nI
	av = (X<<(uint(bo)%64) | X&bp<<(uint(bq)%64) | (X&br<<(uint(bs)%64) | X&bt<<(uint(bu)%64)) | (int64(uint64(X)>>(uint(bu)%64))&bt | int64(uint64(X)>>(uint(bs)%64))&br | (int64(uint64(X)>>(uint(bq)%64))&bp | int64(uint64(X)>>(uint(bo)%64))))) * (Y ^ -1)
	i6 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	co = v
	fq = s
	i7 = base.I64_rotl(av<<(uint(bo)%64)|av&bp<<(uint(bq)%64)|(av&br<<(uint(bs)%64)|av&bt<<(uint(bu)%64))|(int64(uint64(av)>>(uint(bu)%64))&bt|int64(uint64(av)>>(uint(bs)%64))&br|(int64(uint64(av)>>(uint(bq)%64))&bp|int64(uint64(av)>>(uint(bo)%64))))^(i6+eH)^(Y<<(uint(bo)%64)|Y&bp<<(uint(bq)%64)|(Y&br<<(uint(bs)%64)|Y&bt<<(uint(bu)%64))|(int64(uint64(Y)>>(uint(bu)%64))&bt|int64(uint64(Y)>>(uint(bs)%64))&br|(int64(uint64(Y)>>(uint(bq)%64))&bp|int64(uint64(Y)>>(uint(bo)%64)))))*X, int64(23))
bv:
	nJ = *(*int64)(unsafe.Add(a, uint32(co)))
	Z = i4 ^ nJ
	bv = 56
	bw = 65280
	bx = 40
	by = 16711680
	bz = 24
	bA = 4278190080
	bB = 8
	nK = *(*int64)(unsafe.Add(a, uint32(co)+8))
	aa = i5 ^ nK
	aw = (Z<<(uint(bv)%64) | Z&bw<<(uint(bx)%64) | (Z&by<<(uint(bz)%64) | Z&bA<<(uint(bB)%64)) | (int64(uint64(Z)>>(uint(bB)%64))&bA | int64(uint64(Z)>>(uint(bz)%64))&by | (int64(uint64(Z)>>(uint(bx)%64))&bw | int64(uint64(Z)>>(uint(bv)%64))))) * (aa ^ -1)
	i8 = base.I64_rotl(aw<<(uint(bv)%64)|aw&bw<<(uint(bx)%64)|(aw&by<<(uint(bz)%64)|aw&bA<<(uint(bB)%64))|(int64(uint64(aw)>>(uint(bB)%64))&bA|int64(uint64(aw)>>(uint(bz)%64))&by|(int64(uint64(aw)>>(uint(bx)%64))&bw|int64(uint64(aw)>>(uint(bv)%64))))^(i7+i6)^(aa<<(uint(bv)%64)|aa&bw<<(uint(bx)%64)|(aa&by<<(uint(bz)%64)|aa&bA<<(uint(bB)%64))|(int64(uint64(aa)>>(uint(bB)%64))&bA|int64(uint64(aa)>>(uint(bz)%64))&by|(int64(uint64(aa)>>(uint(bx)%64))&bw|int64(uint64(aa)>>(uint(bv)%64)))))*Z, int64(23))
	fr = 16
	fs = fq + -16
	if uint32(fr) < uint32(fs) {
		co = co + fr
		fq = fs
		i7 = i8
		goto bv
	}
	aO = i8
	goto L
b:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[21]))
	if lH < lI {
		goto bw
	}
	Fn8601(m, c0)
	a = m.M
	goto g
a:
	hp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hp {
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hq
	if hq != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
c:
	hn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hn {
		goto N
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ho
	if ho != 0 {
		goto N
	}
	Fn2144(m, ad)
	a = m.M
N:
	if t == 0 {
		goto b
	}
	goto a
m:
	hl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hl + -1
	if hl != 1 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+68)))
	Fn9752(m, ca+8)
	a = m.M
	if ca == -1 {
		goto O
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = hm + -1
	if hm != 1 {
		goto O
	}
	Fn12725(m, ca)
	a = m.M
O:
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	a6 = b + 120
	hh = 16795085
	eh = b + 440
	lF = m.G0
	b9 = lF - 16
	m.G0 = b9
	if eh&1 == 0 {
		goto bx
	}
	cY = Fn12722(m, 8)
	a = m.M
	if cY == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hh
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = int32(uint32(eh) >> 1)
	hi = 19578008
	hj = cY
bz:
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(a6)+28)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = hi
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = hj
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(hk)
	m.G0 = b9 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = po
	goto m
bA:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	a5 = b + 120
	hd = 16810533
	eg = b + 440
	lD = m.G0
	b8 = lD - 16
	m.G0 = b8
	if eg&1 == 0 {
		goto bC
	}
	cW = Fn12722(m, 8)
	a = m.M
	if cW == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hd
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = int32(uint32(eg) >> 1)
	he = 19578008
	hf = cW
bE:
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+28)) = uint8(hg)
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = he
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = hf
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(hg)
	m.G0 = b8 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pj
	if t == 0 {
		goto b
	}
	goto a
h:
	kJ = 0
	oB = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = oB
	kK = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if kK == 2 {
		dY = 20511916
		goto bF
	}
	kL = 20511912
	gp = b + 440
	kM = 0
	kN = m.G0
	aI = kN - 32
	m.G0 = aI
	gq = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = kM
	gr = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = gr
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = gq
	kO = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = kO
	oC = *(*int64)(unsafe.Add(a, uint32(gp)))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = oC
	kP = *(*int32)(unsafe.Add(a, _consts[39]))
	if kP != 2 {
		goto bG
	}
	Fn4273(m, gr)
	a = m.M
	kQ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gq
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if kR == kQ {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = aI + 32
	dY = 20511916
bF:
	B = b + 120
	gs = 0
	kS = m.G0
	u = kS - 64
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dY
	kT = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = gs
	gt = Fn1799(m, o, kT, u+8)
	a = m.M
	if gt < gs {
		goto bH
	}
	if gt != 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(u+4)
	Fn9433(m, b+128, 16780778, u+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
i:
	m.G0 = u + 64
	kX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if kX == 0 {
		goto bJ
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if t == 0 {
		goto b
	}
	goto a
bK:
	gn = 1
	if (aT|(aS|bN))&gn != 0 {
		goto bB
	}
	dX = 0
	bW = gj
	bX = gk
	bY = gl
	bZ = 1
	b0 = dX
	aH = dX
	b1 = dX
	b2 = gn
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4606))<<32 | i1
	Fn8591(m, b+120, 16963431, b+440)
	a = m.M
	cD = Fn12723(m, 12)
	a = m.M
	if cD != 0 {
		goto bL
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ox = *(*int64)(unsafe.Add(a, uint32(bV)))
	oy = *(*int64)(unsafe.Add(a, uint32(bV+8)))
	oz = *(*int64)(unsafe.Add(a, uint32(bV+13)))
	if ox^7957695015293251440|(oy^7308039765438196833)|(oz^7237970110066289503) == 0 {
		goto bK
	}
	aF = 21
	aG = bV
	goto d
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	a0 = b + 120
	gf = 16846174
	dV = b + 440
	kG = m.G0
	bU = kG - 16
	m.G0 = bU
	if dV&1 == 0 {
		goto bN
	}
	cB = Fn12722(m, 8)
	a = m.M
	if cB == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gf
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = int32(uint32(dV) >> 1)
	gg = 19578008
	gh = cB
bP:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+28)) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = gg
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = gh
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(gi)
	m.G0 = bU + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ot = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ow
	goto a
bQ:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ht = 0
	hu = dI
	goto bt
bR:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if t != 0 {
		goto bS
	}
	bV = 19607772
	gj = dE
	gk = cl
	gl = dF
	goto R
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
	kp = 0
	kq = *(*int32)(unsafe.Add(a, _consts[21]))
	if kp < kq {
		goto bT
	}
	Fn8601(m, k)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	Fn8591(m, b+120, 17051248, b+440)
	a = m.M
	cr = Fn12723(m, 12)
	a = m.M
	if cr == 0 {
		goto bQ
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = kr
	nS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(cr))) = nS
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cr
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fP
	goto b
bo:
	dM = fy - fz
	goto M
bs:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(ac+cp))))
	if fC < 0 {
		fE = fC
		cq = cp
		goto bU
	}
	nL = *(*int64)(unsafe.Add(a, uint32(ac)))
	fD = int32(uint32(base.I32_wrap_i64(base.I64_ctz(nL&-9187201950435737472))) >> 3)
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ac+fD))))
	fE = kb
	cq = fD
bU:
	fF = base.I32_wrap_i64(ja) & 127
	*(*uint8)(unsafe.Add(a, uint32(ac+cq))) = uint8(fF)
	fG = -8
	*(*uint8)(unsafe.Add(a, uint32(ac+(cq+fG)&bO+8))) = uint8(fF)
	kc = 0
	dN = ac + (kc-cq)*12
	*(*int32)(unsafe.Add(a, uint32(dN+-4))) = s
	*(*int32)(unsafe.Add(a, uint32(dN+fG))) = v
	*(*int32)(unsafe.Add(a, uint32(dN+-12))) = k
	kd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kd + fH
	ke = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ke - fE&fH
	nM = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = nM
	kf = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if kf == 2 {
		fL = 20511900
		goto bV
	}
	kg = 20511896
	fI = b + 440
	kh = 0
	ki = m.G0
	aE = ki - 32
	m.G0 = aE
	fJ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = kh
	fK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = fK
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = fJ
	kj = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = kj
	nN = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = nN
	kk = *(*int32)(unsafe.Add(a, _consts[41]))
	if kk != 2 {
		goto bW
	}
	Fn4273(m, fK)
	a = m.M
	kl = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fJ
	km = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if km == kl {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = aE + 32
	fL = 20511900
bV:
	kn = *(*int32)(unsafe.Add(a, uint32(fL)))
	Fn9339(m, b+120, o, kn)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ko == 0 {
		goto bR
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bW:
	Fn8670(m, kg, aE+8)
	a = m.M
	goto S
bT:
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fM {
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fN
	if fN != 0 {
		goto t
	}
	Fn2144(m, k)
	a = m.M
	goto t
bS:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fQ
	j = Fn3114(m, t, b+120)
	a = m.M
	if j == fQ {
		goto bX
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch dO + -8 {
	case 0:
		goto bY
	default:
		aF = dO
		aG = j
		goto d
	case 4:
		goto bZ
	case 7:
		goto b0
	case 10:
		goto b1
	case 13:
		bV = j
		gj = 0
		gk = dO
		gl = j
		goto R
	case 22:
		goto b2
	}
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	aZ = b + 120
	gb = 17051274
	dU = b + 440
	kE = m.G0
	bT = kE - 16
	m.G0 = bT
	if dU&1 == 0 {
		goto b4
	}
	cz = Fn12722(m, 8)
	a = m.M
	if cz == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = gb
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = int32(uint32(dU) >> 1)
	gc = 19578008
	gd = cz
b6:
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+28)) = uint8(ge)
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = gc
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ge)
	m.G0 = bT + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oo = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = or
	goto a
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	aY = b + 120
	f7 = 16866296
	dT = b + 440
	kC = m.G0
	bS = kC - 16
	m.G0 = bS
	if dT&1 == 0 {
		goto b8
	}
	cx = Fn12722(m, 8)
	a = m.M
	if cx == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f7
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = int32(uint32(dT) >> 1)
	f8 = 19578008
	f9 = cx
ca:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+28)) = uint8(ga)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = f8
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = f9
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(ga)
	m.G0 = bS + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = om
	goto a
cb:
	if aS&1 != 0 {
		goto cc
	}
	fY = 1
	if (bN|aT)&fY != 0 {
		goto cd
	}
	dQ = 0
	bW = dQ
	bX = 8
	bY = j
	bZ = bM
	b0 = fY
	aH = dQ
	b1 = dQ
	b2 = 2
	goto h
ce:
	fW = 1
	if aT&fW != 0 {
		goto b7
	}
	fX = 0
	bW = fX
	bX = 12
	bY = j
	bZ = bM
	b0 = aS
	aH = fW
	b1 = fX
	b2 = 3
	goto h
cf:
	if (aT|(bM|aS|bN))&1 != 0 {
		goto bM
	}
	aV = 0
	bW = aV
	bX = 15
	bY = j
	bZ = aV
	b0 = aV
	aH = aV
	b1 = aV
	b2 = aV
	goto h
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cl
	fV = b + 248
	ks = m.G0
	dP = ks - 16
	m.G0 = dP
	cs = Fn4125(m)
	a = m.M
	if cs == 0 {
		goto cg
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ku = *(*int32)(unsafe.Add(a, _consts[27]))
	if ku == 2 {
		goto ch
	}
	Fn8564(m, dP+15)
	a = m.M
ch:
	kv = *(*int32)(unsafe.Add(a, _consts[28]))
	if kt == kv {
		goto ci
	}
	Fn8565(m, fV, cs)
	a = m.M
cj:
	m.G0 = dP + 16
	kw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n5 = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n7
	kx = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kx
	goto a
T:
	if aT&1 != 0 {
		goto b3
	}
	bW = 0
	bX = fT
	bY = j
	bZ = bM
	b0 = aS
	aH = bN
	b1 = 1
	b2 = fU
	goto h
b2:
	fS = 30
	n1 = *(*int64)(unsafe.Add(a, uint32(j)))
	n2 = *(*int64)(unsafe.Add(a, uint32(j+8)))
	n3 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	n4 = *(*int64)(unsafe.Add(a, uint32(j+22)))
	if base.B2i32(n1^8242000096111255926|(n2^7161128502213702503)|(n3^7309475735945897323|(n4^8386662810912056688)) == 0) == 0 {
		aF = fS
		aG = j
		goto d
	}
	fT = fS
	fU = 5
	goto T
b1:
	fR = 18
	nY = *(*int64)(unsafe.Add(a, uint32(j)))
	nZ = *(*int64)(unsafe.Add(a, uint32(j+8)))
	n0 = int64(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if base.B2i32(nY^8242000096111255926|(nZ^8027219308970996583)|(n0^28018) == 0) == 0 {
		aF = fR
		aG = j
		goto d
	}
	fT = fR
	fU = 4
	goto T
bZ:
	nW = *(*int64)(unsafe.Add(a, uint32(j)))
	nX = int64(*(*uint32)(unsafe.Add(a, uint32(j+8))))
	if nW^6873744754345600363|(nX^2037149295) == 0 {
		goto ce
	}
	aF = 12
	aG = j
	goto d
bY:
	nV = *(*int64)(unsafe.Add(a, uint32(j)))
	if nV == 8315740999501635958 {
		goto cb
	}
	aF = 8
	aG = j
	goto d
b0:
	nT = *(*int64)(unsafe.Add(a, uint32(j)))
	nU = *(*int64)(unsafe.Add(a, uint32(j+7)))
	if nT^7957695015293251440|(nU^8749489600695394670) == 0 {
		goto cf
	}
	aF = 15
	aG = j
	goto d
ci:
	Fn8570(m, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn8566(m, fV)
	a = m.M
	goto cj
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	aX = b + 120
	f3 = 16810447
	dS = b + 440
	kA = m.G0
	bR = kA - 16
	m.G0 = bR
	if dS&1 == 0 {
		goto ck
	}
	cv = Fn12722(m, 8)
	a = m.M
	if cv == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f3
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = int32(uint32(dS) >> 1)
	f4 = 19578008
	f5 = cv
cm:
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+28)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = f4
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = f5
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(f6)
	m.G0 = bR + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oe = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oh
	goto a
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	aW = b + 120
	fZ = 17051202
	dR = b + 440
	ky = m.G0
	bQ = ky - 16
	m.G0 = bQ
	if dR&1 == 0 {
		goto cn
	}
	ct = Fn12722(m, 8)
	a = m.M
	if ct == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fZ
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = int32(uint32(dR) >> 1)
	f0 = 19578008
	f1 = ct
cp:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aW)+28)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = f0
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = f1
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(f2)
	m.G0 = bQ + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oc
	goto a
cq:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn8591(m, bQ+4, fZ, dR)
	a = m.M
	cu = Fn12722(m, 12)
	a = m.M
	if cu == 0 {
		goto cq
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = kz
	n8 = *(*int64)(unsafe.Add(a, uint32(bQ)+4))
	*(*int64)(unsafe.Add(a, uint32(cu))) = n8
	f0 = 19578024
	f1 = cu
	goto cp
cr:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn8591(m, bR+4, f3, dS)
	a = m.M
	cw = Fn12722(m, 12)
	a = m.M
	if cw == 0 {
		goto cr
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = kB
	od = *(*int64)(unsafe.Add(a, uint32(bR)+4))
	*(*int64)(unsafe.Add(a, uint32(cw))) = od
	f4 = 19578024
	f5 = cw
	goto cm
cs:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8591(m, bS+4, f7, dT)
	a = m.M
	cy = Fn12722(m, 12)
	a = m.M
	if cy == 0 {
		goto cs
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = kD
	oi = *(*int64)(unsafe.Add(a, uint32(bS)+4))
	*(*int64)(unsafe.Add(a, uint32(cy))) = oi
	f8 = 19578024
	f9 = cy
	goto ca
ct:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn8591(m, bT+4, gb, dU)
	a = m.M
	cA = Fn12722(m, 12)
	a = m.M
	if cA == 0 {
		goto ct
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = kF
	on = *(*int64)(unsafe.Add(a, uint32(bT)+4))
	*(*int64)(unsafe.Add(a, uint32(cA))) = on
	gc = 19578024
	gd = cA
	goto b6
cu:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8591(m, bU+4, gf, dV)
	a = m.M
	cC = Fn12722(m, 12)
	a = m.M
	if cC == 0 {
		goto cu
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = kH
	os = *(*int64)(unsafe.Add(a, uint32(bU)+4))
	*(*int64)(unsafe.Add(a, uint32(cC))) = os
	gg = 19578024
	gh = cC
	goto bP
bL:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = kI
	oA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(cD))) = oA
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gm
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = gm
	if t == dW {
		goto b
	}
	goto a
bG:
	Fn8670(m, kL, aI+8)
	a = m.M
	goto Q
cv:
	Fn8570(m, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if b3 < 1073741824 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a1
	goto i
bH:
	cE = Fn4125(m)
	a = m.M
	if cE == 0 {
		goto cx
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	kV = *(*int32)(unsafe.Add(a, _consts[27]))
	if kV == 2 {
		goto cy
	}
	Fn8564(m, u+63)
	a = m.M
cy:
	kW = *(*int32)(unsafe.Add(a, _consts[28]))
	if kU == kW {
		goto cv
	}
	Fn8565(m, u+24, cE)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	cF = u + 24
	oD = *(*int64)(unsafe.Add(a, uint32(cF)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(cF)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(cF)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = oG
	goto i
cx:
	Fn8566(m, u+24)
	a = m.M
	goto cz
cw:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = b3 + 1
	if b3 == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b3
	if b3 != 0 {
		goto i
	}
	Fn2144(m, a1)
	a = m.M
	goto i
bJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9804(m, b+120, b+64, l2, l3)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if kY != 1 {
		goto cA
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oO
	je = 32
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4658))<<(uint(je)%64) | i1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4631))<<(uint(je)%64) | base.I64_extend_i32_u(b+52)
	a2 = b + 440
	gu = 16780694
	dZ = b + 104
	kZ = m.G0
	b4 = kZ - 16
	m.G0 = b4
	if dZ&1 == 0 {
		goto cB
	}
	cG = Fn12722(m, 8)
	a = m.M
	if cG == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gu
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = int32(uint32(dZ) >> 1)
	gv = 19578008
	gw = cG
cD:
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+28)) = uint8(gx)
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = gv
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = gw
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(gx)
	m.G0 = b4 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oT
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k1 == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d0 == 0 {
		goto cE
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if gy == 0 {
		goto cF
	}
	m.T0[gy].(func(*base.Module, int32))(m, d0)
	a = m.M
cF:
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if k2 == 0 {
		goto c
	}
	Fn12726(m, d0)
	a = m.M
	goto c
cA:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	k5 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if k5 != 55 {
		goto cG
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+42))))
	if k6 == 1 {
		goto cH
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+24))))
	gB = 0
	gC = base.B2i32(k7 != gB)
	if (gC|(bL^-1)|aH)&1 == gB {
		goto P
	}
	gD = gC | bL
cI:
	k8 = 0
	oU = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = oU
	k9 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if k9 == 2 {
		gH = 20511932
		goto cJ
	}
	la = 20511928
	gE = b + 440
	lb = 0
	lc = m.G0
	aK = lc - 32
	m.G0 = aK
	gF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = lb
	gG = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = gG
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = gF
	ld = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ld
	oV = *(*int64)(unsafe.Add(a, uint32(gE)))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = oV
	le = *(*int32)(unsafe.Add(a, _consts[43]))
	if le != 2 {
		goto cK
	}
	Fn4273(m, gG)
	a = m.M
	lf = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gF
	lg = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if lg == lf {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = aK + 32
	gH = 20511932
cJ:
	ae = b + 120
	lh = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = 0
	li = m.G0
	w = li - 96
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = gI
	gJ = Fn1799(m, o, lh, w+44)
	a = m.M
	if gJ < gI {
		goto cL
	}
	if gJ == 0 {
		goto cM
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)+44))
	Fn9491(m, w, cI)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = gK
	if gK != 0 {
		goto cN
	}
	d1 = 4
cO:
	cJ = ae + d1
	cK = w + d1
	oW = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(cK)+16))
	*(*int64)(unsafe.Add(a, uint32(cJ)+16)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(cK)+24))
	*(*int64)(unsafe.Add(a, uint32(cJ)+24)) = oZ
	gL = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741824 <= gL {
		goto n
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gM
	if gM != 0 {
		goto n
	}
	Fn2144(m, cI)
	a = m.M
n:
	m.G0 = w + 96
	lm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if lm == 0 {
		goto cP
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o7
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o6
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o5
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto m
cQ:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn8591(m, b4+4, gu, dZ)
	a = m.M
	cH = Fn12722(m, 12)
	a = m.M
	if cH == 0 {
		goto cQ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = k0
	oP = *(*int64)(unsafe.Add(a, uint32(b4)+4))
	*(*int64)(unsafe.Add(a, uint32(cH))) = oP
	gv = 19578024
	gw = cH
	goto cD
cE:
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(k3 < k4) {
		Fn8601(m, a3)
		a = m.M
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gz {
		goto c
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gA
	if gA != 0 {
		goto c
	}
	Fn2144(m, a3)
	a = m.M
	goto c
cP:
	lp = 0
	lq = *(*int32)(unsafe.Add(a, _consts[21]))
	if lq <= lp {
		goto bA
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < d8 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8 + 1
cR:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 != -1 {
		goto cS
	}
	gU = d8
	gV = 0
	gW = dH
	gX = e7
	gY = e8
	gZ = e9
	g0 = fa
cT:
	d9 = gU
	ea = gV
	eb = gW
	cR = gX
	cS = gY
	cT = gZ
	cU = g0
	ec = 0
V:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lt
	pd = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pd
	ed = *(*int32)(unsafe.Add(a, uint32(b)+236))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ed != lu {
		goto W
	}
	cV = b + 228
	lv = m.G0
	aL = lv - 16
	m.G0 = aL
	ee = 4
	g1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	lw = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	g2 = g1 << 1
	if uint32(ee) < uint32(g2) {
		goto cU
	}
	ef = ee
cV:
	Fn8635(m, aL+ee, g1, lw, ef, 4, 76)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if lx != 1 {
		goto cW
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn8633(m, ly, lz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+52)
	a4 = b + 120
	gN = 16806620
	d2 = b + 440
	ln = m.G0
	b5 = ln - 16
	m.G0 = b5
	if d2&1 == 0 {
		goto cX
	}
	cN = Fn12722(m, 8)
	a = m.M
	if cN == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gN
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = int32(uint32(d2) >> 1)
	gO = 19578008
	gP = cN
cZ:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(a4)+28)) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = gO
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = gP
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(gQ)
	m.G0 = b5 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pc
	goto m
cG:
	if (bL^-1|aH)&1 == 0 {
		goto P
	}
	gD = bL
	goto cI
cK:
	Fn8670(m, la, aK+8)
	a = m.M
	goto U
c0:
	Fn8570(m, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	*(*int64)(unsafe.Add(a, uint32(ae))) = -4294967296
	goto n
cL:
	cL = Fn4125(m)
	a = m.M
	if cL == 0 {
		goto c1
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	lk = *(*int32)(unsafe.Add(a, _consts[27]))
	if lk == 2 {
		goto c2
	}
	Fn8564(m, w+95)
	a = m.M
c2:
	ll = *(*int32)(unsafe.Add(a, _consts[28]))
	if lj == ll {
		goto c0
	}
	Fn8565(m, w+56, cL)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	cM = w + 56
	o0 = *(*int64)(unsafe.Add(a, uint32(cM)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = o3
	goto n
cN:
	d1 = 8
	goto cO
c1:
	Fn8566(m, w+56)
	a = m.M
	goto c3
c4:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn8591(m, b5+4, gN, d2)
	a = m.M
	cO = Fn12722(m, 12)
	a = m.M
	if cO == 0 {
		goto c4
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = lo
	o8 = *(*int64)(unsafe.Add(a, uint32(b5)+4))
	*(*int64)(unsafe.Add(a, uint32(cO))) = o8
	gO = 19578024
	gP = cO
	goto cZ
cS:
	gS = 1
	gT = 2
	if uint32(b6) < uint32(gT) {
		goto c5
	}
	b7 = b6 + -2
c6:
	switch b7 {
	default:
		d9 = b7
		ea = gS
		eb = cP
		cR = 4
		cS = cQ
		cT = d6
		cU = b7
		ec = b7
		goto V
	case 1:
		goto c7
	case 2:
		goto c8
	}
c5:
	b7 = gT
	goto c6
c7:
	gU = cP
	gV = gS
	gW = d3
	gX = cQ
	gY = d4
	gZ = d5
	g0 = d6
	goto cT
c8:
	if b6 != 2 {
		d9 = cP
		ea = gR
		eb = d3
		cR = cQ
		cS = d4
		cT = d5
		cU = d6
		ec = b6
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto m
W:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	n = lB + ed*76
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = ls
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = d7
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ea
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = eb
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cS
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	pe = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = pe
	lC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = lC
	*(*uint8)(unsafe.Add(a, uint32(n)+72)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ed + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g3 {
		goto X
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g4
	if g4 != 0 {
		goto X
	}
	Fn2144(m, ad)
	a = m.M
X:
	if t == 0 {
		goto u
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto u
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto u
	}
	Fn2144(m, t)
	a = m.M
u:
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g7 {
		goto Y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g8
	if g8 != 0 {
		goto Y
	}
	Fn2144(m, k)
	a = m.M
Y:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g9 {
		goto Z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		goto Z
	}
	Fn2144(m, o)
	a = m.M
Z:
	hb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(dB) < uint32(hb) {
		goto c9
	}
	hc = hb
da:
	if uint32(hc) <= uint32(ft) {
		goto aK
	}
	dD = ft
	dE = bW
	cl = bX
	dF = bY
	bL = gD
	bM = bZ
	aS = b0
	bN = aH
	aT = b1
	e6 = ad
	e7 = cR
	e8 = cS
	e9 = cT
	fa = cU
	goto ap
cU:
	ef = g2
	goto cV
cW:
	lA = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ef
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = lA
	m.G0 = aL + 16
	goto W
c9:
	hc = dB
	goto da
db:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8591(m, b8+4, hd, eg)
	a = m.M
	cX = Fn12722(m, 12)
	a = m.M
	if cX == 0 {
		goto db
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = lE
	pf = *(*int64)(unsafe.Add(a, uint32(b8)+4))
	*(*int64)(unsafe.Add(a, uint32(cX))) = pf
	he = 19578024
	hf = cX
	goto bE
dc:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8591(m, b9+4, hh, eh)
	a = m.M
	cZ = Fn12722(m, 12)
	a = m.M
	if cZ == 0 {
		goto dc
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = lG
	pk = *(*int64)(unsafe.Add(a, uint32(b9)+4))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = pk
	hi = 19578024
	hj = cZ
	goto bz
bw:
	hr = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hr {
		goto g
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hs
	if hs != 0 {
		goto g
	}
	Fn2144(m, c0)
	a = m.M
	goto g
aP:
	hJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hJ {
		goto r
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hK
	if hK != 0 {
		goto r
	}
	Fn2144(m, c1)
	a = m.M
	goto r
az:
	Fn8670(m, lT, aM+8)
	a = m.M
	goto D
aa:
	Fn9486(m, b+320, l1, l2, 1)
	a = m.M
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if mf == 0 {
		goto dd
	}
	af = b + 328
	goto k
E:
	ib = 1
	goto aa
de:
	Fn8570(m, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(md)
	h7 = 0
	goto aD
aB:
	mc = 512
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(mc)
	goto j
aA:
	c5 = Fn4125(m)
	a = m.M
	if c5 == 0 {
		goto df
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	l9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if l9 == 2 {
		goto dg
	}
	Fn8564(m, p+95)
	a = m.M
dg:
	ma = *(*int32)(unsafe.Add(a, _consts[28]))
	if l8 == ma {
		goto de
	}
	Fn8565(m, p+56, c5)
	a = m.M
dh:
	mb = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mb)
	c6 = p + 56
	px = *(*int64)(unsafe.Add(a, uint32(c6)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = px
	py = *(*int64)(unsafe.Add(a, uint32(c6)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = pA
	goto j
df:
	Fn8566(m, p+56)
	a = m.M
	goto dh
aE:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	if ia != 2 {
		ib = ia
		goto aa
	}
	goto E
dd:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	mh = 0
	pB = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = pB
	mi = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if mi == 2 {
		ig = 20511964
		goto di
	}
	mj = 20511960
	ic = b + 440
	mk = 0
	ml = m.G0
	aN = ml - 32
	m.G0 = aN
	id = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = mk
	ie = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = ie
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = id
	mm = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = mm
	pC = *(*int64)(unsafe.Add(a, uint32(ic)))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = pC
	mn = *(*int32)(unsafe.Add(a, _consts[45]))
	if mn != 2 {
		goto dj
	}
	Fn4273(m, ie)
	a = m.M
	mo = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = id
	mp = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if mp == mo {
		goto ab
	}
	Fn8563(m)
	a = m.M
ab:
	m.G0 = aN + 32
	ig = 20511964
di:
	a8 = b + 368
	y = b + 440
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = 0
	mq = m.G0
	q = mq - 96
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = ii
	ij = Fn1799(m, dw, ih, q+44)
	a = m.M
	if ij < ii {
		goto dk
	}
	if ij == 0 {
		goto dl
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	Fn8690(m, q, c7)
	a = m.M
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if mr == 0 {
		goto dm
	}
	pD = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = pG
	ik = 1
dn:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ik)
	il = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < il {
		goto o
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = im
	if im != 0 {
		goto o
	}
	Fn2144(m, c7)
	a = m.M
o:
	m.G0 = q + 96
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if my != 1 {
		goto do
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(a8))) = pO
	af = a8
	goto k
dj:
	Fn8670(m, mj, aN+8)
	a = m.M
	goto ab
dp:
	Fn8570(m, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(mx)
	ik = 0
	goto dn
dl:
	mw = 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(mw)
	goto o
dk:
	c8 = Fn4125(m)
	a = m.M
	if c8 == 0 {
		goto dq
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	mt = *(*int32)(unsafe.Add(a, _consts[27]))
	if mt == 2 {
		goto dr
	}
	Fn8564(m, q+95)
	a = m.M
dr:
	mu = *(*int32)(unsafe.Add(a, _consts[28]))
	if ms == mu {
		goto dp
	}
	Fn8565(m, q+56, c8)
	a = m.M
ds:
	mv = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(mv)
	c9 = q + 56
	pH = *(*int64)(unsafe.Add(a, uint32(c9)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(c9)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = pK
	goto o
dq:
	Fn8566(m, q+56)
	a = m.M
	goto ds
do:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	if et != 2 {
		eu = et
		goto ac
	}
	if l2 == 0 {
		eu = et
		goto ac
	}
	z = b + 360
	mz = *(*int32)(unsafe.Add(a, uint32(l2)))
	in = 0
	mA = m.G0
	r = mA - 96
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = in
	io = Fn1799(m, mz, ih, r+44)
	a = m.M
	if io < in {
		goto dt
	}
	if io == 0 {
		goto du
	}
	da = *(*int32)(unsafe.Add(a, uint32(r)+44))
	Fn8690(m, r, da)
	a = m.M
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if mB == 0 {
		goto dv
	}
	pP = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = pS
	ip = 1
dw:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ip)
	iq = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iq {
		goto p
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ir
	if ir != 0 {
		goto p
	}
	Fn2144(m, da)
	a = m.M
p:
	m.G0 = r + 96
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if mI != 0 {
		af = a8
		goto k
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	eu = mJ
ac:
	H = b + 400
	mK = 20511968
	mL = m.G0
	a9 = mL - 16
	m.G0 = a9
	pX = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = pX
	mM = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9 + 15
	if mM != 2 {
		goto dx
	}
	is = 20511980
dy:
	m.G0 = a9 + 16
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	mO = m.G0
	I = mO - 48
	m.G0 = I
	Fn9349(m, I+8, dw, it)
	a = m.M
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if mP != 1 {
		goto dz
	}
	pY = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = p1
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(mQ)
v:
	m.G0 = I + 48
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if mU == 0 {
		goto dA
	}
	af = b + 408
	goto k
dB:
	Fn8570(m, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(mH)
	ip = 0
	goto dw
du:
	mG = 512
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(mG)
	goto p
dt:
	db = Fn4125(m)
	a = m.M
	if db == 0 {
		goto dC
	}
	mC = *(*int32)(unsafe.Add(a, uint32(db)+4))
	mD = *(*int32)(unsafe.Add(a, _consts[27]))
	if mD == 2 {
		goto dD
	}
	Fn8564(m, r+95)
	a = m.M
dD:
	mE = *(*int32)(unsafe.Add(a, _consts[28]))
	if mC == mE {
		goto dB
	}
	Fn8565(m, r+56, db)
	a = m.M
dE:
	mF = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(mF)
	dc = r + 56
	pT = *(*int64)(unsafe.Add(a, uint32(dc)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(dc)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = pW
	goto p
dC:
	Fn8566(m, r+56)
	a = m.M
	goto dE
dx:
	mN = Fn8648(m, 20511976, a9)
	a = m.M
	is = mN
	goto dy
dz:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if iu != 2 {
		mR = 0
		*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(mR)
		*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(iu)
		goto v
	}
	if l2 != 0 {
		mS = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn9349(m, H, mS, it)
		a = m.M
		goto v
	}
	mT = 512
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(mT)
	goto v
dA:
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = p2
	mV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mV
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(mW)
	*(*uint8)(unsafe.Add(a, uint32(b)+142)) = uint8(eu)
	*(*uint8)(unsafe.Add(a, uint32(b)+141)) = uint8(mg)
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ib)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 54
	dd = Fn12722(m, 112)
	a = m.M
	if dd != 0 {
		goto dF
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = iv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dd
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ev == iv {
		goto ad
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if iw == 0 {
		goto dH
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)))
	p3 = *(*int64)(unsafe.Add(a, uint32(ew)))
	ix = iw
	ex = ew
	ey = ew + 8
	eL = (p3 ^ -1) & -9187201950435737472
dI:
	if eL != 0 {
		eA = ex
		iB = ey
		du = eL
		goto dJ
	}
	iy = ex
	ez = ey
dK:
	iz = ez + 8
	iA = iy + -96
	p4 = *(*int64)(unsafe.Add(a, uint32(ez)))
	jh = -9187201950435737472
	ji = p4 & jh
	if ji == jh {
		iy = iA
		ez = iz
		goto dK
	}
	eA = iA
	iB = iz
	du = ji ^ -9187201950435737472
dJ:
	iC = 0
	de = *(*int32)(unsafe.Add(a, uint32(eA+(iC-int32(uint32(base.I32_wrap_i64(base.I64_ctz(du)))>>3))*12+-12)))
	mX = *(*int32)(unsafe.Add(a, _consts[21]))
	if iC < mX {
		goto dL
	}
	Fn8601(m, de)
	a = m.M
w:
	iF = ix + -1
	if iF != 0 {
		ix = iF
		ex = eA
		ey = iB
		eL = (du + -1) & du
		goto dI
	}
dH:
	iG = ev * 12 & -8
	if iG+ev == -25 {
		goto ad
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12725(m, mY-iG+-16)
	a = m.M
ad:
	iH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iH {
		goto e
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iI
	if iI != 0 {
		goto e
	}
	goto z
dF:
	*(*int64)(unsafe.Add(a, uint32(dd))) = 4294967297
	base.MemoryCopy(m, dd+8, b+120, int32(104))
	goto dG
dL:
	iD = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = iE
	if iE != 0 {
		goto w
	}
	Fn2144(m, de)
	a = m.M
	goto w
aJ:
	iQ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iQ {
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iR
	if iR != 0 {
		goto q
	}
	Fn2144(m, df)
	a = m.M
	goto q
}
func Fn10326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h1, b, d2, d3, h2, v, h3, h4, h5, h6, d4, d5, d6, h7, bO int32
	var h8, h9, ia, d7, bP, bg, o, bh, ib, d8, ic, d9, id, ie, aw, ea int32
	var eb, ec, ed, cJ, bQ, ig, ih, w, ii, ij, ik, il, ee, ef, eg, im int32
	var bR, in, io, ip, eh, bS, bi, S, ei, T, bT, iq, cK, I, cL, ir int32
	var ej, is, it, bj, cM, ax, iu, ek, bU, bV, aZ, ay, iv, iw, el, em int32
	var ix, iy, iz, iA, en, eo, iB, iC, a0, ep, eq, iD, iE, iF, bk, iG int32
	var iH, g, az, iI, bW, cN, iJ, bX, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, aA, er, es, aB, iX, bY, bZ, bl, b0, iY, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, J, iZ, c9, p, et, eu, i0, ev, i1, x, bm, ew int32
	var ex, ey, i2, i3, i4, i5, i6, i7, i8, i9, ja, f, e, h, jb, bn int32
	var K, ez, eA, eB, eC, bo, jc, aC, da, bp, jd, eD, db, je, eE, jf int32
	var aD, aE, L, N, dc, eF, eG, bq, jg, dd, a1, jh, b1, ji, aF, aG int32
	var br, a2, de, eH, a3, k, aH, b2, eI, df, b3, O, eJ, eK, bs, jj int32
	var eL, a4, eM, jk, eN, jl, bt, U, eO, V, a5, aI, aJ, b4, n, eP int32
	var aK, eQ, y, jm, jn, z, jo, jp, bu, jq, jr, eR, js, a6, b5, dg int32
	var dh, b6, eS, eT, eU, eV, jt, eW, eX, eY, ju, di, dj, eZ, e0, e1 int32
	var e2, jv, W, dk, i, aL, bv, jw, e3, dl, jx, e4, jy, aM, a7, e5 int32
	var P, dm, bw, jz, e6, dn, jA, e7, jB, aN, a8, e8, a9, A, d, jC int32
	var bx, e9, fa, do, dp, by, jD, jE, jF, jG, jH, fb, jI, jJ, jK, jL int32
	var fc, ba, B, jM, jN, fd, bz, bA, Q, R, fe, bB, j, ff, bC, jO int32
	var fg, bb, fh, jP, fi, jQ, bD, X, fj, bE, bF, Y, C, dq, jR, jS int32
	var jT, jU, jV, fk, jW, jX, jY, jZ, fl, bc, D, j0, j1, j2, b7, j3 int32
	var aO, dr, fm, j4, fn, ds, j5, j6, j7, j8, j9, dt, du, fo, bG, b8 int32
	var bH, b9, Z, E, l, F, ka, fp, fq, fr, fs, ft, kb, fu, aa, fv int32
	var fw, kc, fx, fy, kd, fz, dv, bI, ke, ab, q, fA, fB, ac, ad, fC int32
	var ca, fD, dw, fE, kf, fF, kg, fG, fH, fI, kh, fJ, ae, fK, fL, ki int32
	var fM, fN, kj, fO, dx, bJ, kk, af, r, fP, fQ, s, aP, dy, kl, km int32
	var kn, ko, kp, kq, fR, kr, ks, kt, ku, fS, aQ, fT, fU, fV, kv, fW int32
	var kw, fX, kx, cb, dz, fY, ky, fZ, f0, f1, kz, f2, ag, f3, f4, kA int32
	var f5, f6, kB, f7, dA, bK, kC, ah, t, f8, f9, dB, ga, gb, gc, cc int32
	var kD, kE, gd, kF, ge, kG, dC, kH, kI, dD, bL, kJ, kK, gf, kL, kM int32
	var dE, cd, ce, cf, kN, kO, gg, gh, gi, dF, dG, dH, gj, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int32
	var lo, lp, aR, aS, aT, aU, lq, lr, aV, dI, ls, gk, gl, cg, gm, gn int32
	var gp, gq, gr, gs, dJ, ch, ci, dK, cj, ck, cl, dL, dM, cm, dN, cn int32
	var co, cp, cq, cr, cs, dO, dP, dQ, gt, gu, lt, G, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, gv, gw, bM, aW, gx, gy, gz, aX, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, lu, lv int32
	var lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, gP, dR, gQ, bd int32
	var gR, dS, lI, lJ, lK, lL, gS, lM, lN, lO, gT, lP, lQ, lR, lS, lT int32
	var lU, gU, be, lV, lW, gV, lX, lY, gW, aY, lZ, cE, dT, H, gX, l4 int32
	var gY, gZ, dU, g0, g1, ai, l5, l6, g2, l7, l8, g3, g4, g5, cF, g6 int32
	var l9, ma, g7, u, g8, g9, mb, dV, ha, hb, aj, mc, md, hc, me, mf int32
	var hd, he, hf, cG, hg, mg, mh, hh, ak, mi, mj, hi, mk, ml, hj, hk int32
	var hl, cH, hm, mm, mn, hn, mo, mp, ho, mq, bf, hp, hq, hr, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av int32
	var hs, mr, ms, mt, mu, mv, mw, mx, my, dW, mz, ht, hu, hv, hw, hx int64
	var mA, dX, mB, mC, mD, mE, mF, hy, hz, hA, hB, hC, dY, mG, mH, mI int64
	var mJ, mK, bN, hD, hE, hF, hG, mL, mM, mN, mO, mP, mQ, mR, mS, mT int64
	var hH, hI, hJ, hK, hL, mU, mV, mW, mX, mY, mZ, m0, m1, m2, hM, hN int64
	var hO, hP, hQ, m3, dZ, cI, hR, d0, m4, m5, m6, m7, m8, d1, hS, hT int64
	var hU, hV, m9, na, nb, nc, nd, ne, hW, hX, hY, hZ, h0, nf, ng, nh int64
	var ni, nj, nk, nl, nm, nn, no, np, nq int64
	_, _ = jc, lH
	c = 0
	hs = 0
	h1 = m.G0
	b = h1 - 624
	m.G0 = b
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	h2 = m.G0
	v = h2 - 48
	m.G0 = v
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	h4 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if h4 == 3 {
		d4 = 20514768
		goto as
	}
	Fn8545(m, v+8)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if h5 != 0 {
		goto at
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d4 = h6
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == d6 {
		o = l2
		goto f
	}
	h7 = Fn2627(m, d5, d6)
	a = m.M
	if h7 != 0 {
		o = l2
		goto f
	}
	bO = 0
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if h8 == 3 {
		d7 = 20514768
		goto au
	}
	Fn8545(m, v+8)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if h9 != 0 {
		goto av
	}
	ia = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d7 = ia
au:
	bP = *(*int32)(unsafe.Add(a, uint32(d7)))
	bg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bg {
		o = bO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bg + 1
	if bg == 1073741823 {
		o = bO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bg
	if bg != 0 {
		o = bO
		goto f
	}
	Fn2144(m, bP)
	a = m.M
	o = bO
f:
	m.G0 = v + 48
	if o == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	ib = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ib != 1 {
		goto I
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn8944(m, b+432, ic+8)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	id = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if !(id < 1) {
		ie = *(*int32)(unsafe.Add(a, uint32(b)+436))
		Fn12726(m, ie)
		a = m.M
	}
	if uint32(d9) <= uint32(d8) {
		goto I
	}
	aw = Fn12723(m, 72)
	a = m.M
	if aw == 0 {
		goto ax
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ea {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ea + 1
ay:
	eb = -1
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = eb
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aw))) = eb
	hp = d9
	hq = aw
az:
	hr = 1
	al = hp
	am = hq
	an = hr
	ao = hr
	ap = 0
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
a:
	m.G0 = b + 624
	return
J:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hV
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(lu)
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(lv)
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+185)) = uint16(lw)
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+296)) = uint16(lx)
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+298)) = uint8(ly)
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+536)) = uint16(lz)
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+538)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gH
	*(*uint16)(unsafe.Add(a, uint32(b)+126)) = uint16(gL)
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(gG)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gF
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+448)))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(lB)
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = hU
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gM
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(gD)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gz
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+298)))
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(lC)
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+296)))
	*(*uint16)(unsafe.Add(a, uint32(b)+165)) = uint16(lD)
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+536)))
	*(*uint16)(unsafe.Add(a, uint32(b)+181)) = uint16(lE)
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+538)))
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(lF)
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if lG == -1 {
		goto aA
	}
	lH = base.B2i32(aX == 2)
	if aX == 2 {
		goto aB
	}
	gP = b + 116
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(gP)))
	if aX == 2 {
		goto aD
	}
	gQ = b + 128
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if bd == 0 {
		goto K
	}
	if aX == 2 {
		goto aF
	}
	gR = b + 120
aG:
	dS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if uint32(bd) < uint32(dS) {
		goto aH
	}
	if bd != dS {
		goto L
	}
K:
	lJ = Fn8985(m, l1+8, dR, bd)
	a = m.M
	if lJ == 0 {
		goto aI
	}
aA:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if lL == -1 {
		goto aJ
	}
	gS = l1 + 84
aK:
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if lO == -1 {
		goto aL
	}
	gT = l1 + 96
aM:
	Fn10472(m, b+536, b+96, lK, gS, lM, lN, gT)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if lP != -1 {
		goto aN
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((lQ+-1)&255) {
		goto aO
	}
	lR = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(lR)
aO:
	base.MemoryCopy(m, b+432, b+96, int32(104))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if lS == 2 {
		goto aP
	}
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if lT == 3 {
		gV = 20514768
		goto aQ
	}
	lU = m.G0
	gU = 16
	be = lU - gU
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 0
	Fn8573(m, b+296, 20514728, 4600, 19579831, 12, be+4)
	a = m.M
	m.G0 = be + gU
	lV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lV != 0 {
		goto aR
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gV = lW
aQ:
	lX = *(*int32)(unsafe.Add(a, uint32(gV)))
	Fn8599(m, b+296, 20217688, lX)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lY != 0 {
		goto aS
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+300))
	base.MemoryCopy(m, gW+8, b+432, int32(104))
	ho = gW
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	goto a
M:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != -2 {
		goto aU
	}
	Fn9641(m, b+432, x)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+440))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+436))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ey == -1 {
		f = ew
		e = ex
		goto N
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+454)))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+452)))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	ct = i8
	cu = ew
	cv = ex
	cw = i9
	cx = ey
	cy = i7
	cz = i2
	cA = i3
	cB = i4
	cC = i5
	cD = i6
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gv {
		al = ct
		am = cu
		an = cv
		ao = cw
		ap = cx
		aq = cy
		ar = cz
		as = cA
		at = cB
		au = cC
		av = cD
		goto c
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gw
	if gw != 0 {
		al = ct
		am = cu
		an = cv
		ao = cw
		ap = cx
		aq = cy
		ar = cz
		as = cA
		at = cB
		au = cC
		av = cD
		goto c
	}
	Fn2144(m, x)
	a = m.M
	al = ct
	am = cu
	an = cv
	ao = cw
	ap = cx
	aq = cy
	ar = cz
	as = cA
	at = cB
	au = cC
	av = cD
	goto c
aW:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i1
	mA = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = mA
	dX = hs
	goto M
aX:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8571(m, 1, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn8571(m, 1, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if d2 == 2 {
		goto a2
	}
	J = d2
a3:
	Fn10343(m, b+432, l2, J&1, 0)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if iZ == -1 {
		goto aW
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = my
	dW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	if base.I32_wrap_i64(dW) == -1 {
		dX = dW
		goto M
	}
	Fn9637(m, b+56)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = Fn12723(m, 72)
	a = m.M
	if p == 0 {
		goto aX
	}
	et = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < et {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = et + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c9
	eu = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	mz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = mz
	i0 = 0
	ht = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ht
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = eu
	ev = 1
	al = d3
	am = p
	an = ev
	ao = ev
	ap = i0
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = J
	goto c
q:
	bM = cO
	aW = cP
	gx = cQ
	gy = cR
	gz = cS
	aX = cT
	gA = cU
	gB = cV
	gC = cW
	gD = cX
	gE = cY
	gF = cZ
	gG = c0
	gH = c1
	gI = c2
	gJ = c3
	gK = c4
	gL = c5
	gM = c6
	gN = c7
	gO = c8
	hT = hs
	goto J
aw:
	ih = m.G0
	w = ih - 48
	m.G0 = w
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	ij = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ij == 3 {
		ee = 20514352
		goto a5
	}
	Fn8547(m, w+8)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ik != 0 {
		goto a6
	}
	il = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ee = il
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ef == eg {
		S = l2
		goto g
	}
	im = Fn2627(m, ef, eg)
	a = m.M
	if im != 0 {
		S = l2
		goto g
	}
	bR = 0
	in = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if in == 3 {
		eh = 20514352
		goto a7
	}
	Fn8547(m, w+8)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if io != 0 {
		goto a8
	}
	ip = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eh = ip
a7:
	bS = *(*int32)(unsafe.Add(a, uint32(eh)))
	bi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bi {
		S = bR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = bi + 1
	if bi == 1073741823 {
		S = bR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = bi
	if bi != 0 {
		S = bR
		goto g
	}
	Fn2144(m, bS)
	a = m.M
	S = bR
g:
	m.G0 = w + 48
	if S == 0 {
		goto a1
	}
	ei = 1
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	iq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iq != ei {
		g = T
		goto a9
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = T + 8
	cL = 24
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(T)+96)))
	if ir != 1 {
		bk = cL
		goto l
	}
	ej = b + 8
	is = *(*int32)(unsafe.Add(a, uint32(I)))
	if is != 1 {
		goto ba
	}
	ek = T + 12
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(I)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(ek)))
	ay = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if uint32(aZ) < uint32(ay) {
		goto m
	}
	if uint32(bU) < uint32(aZ) {
		goto m
	}
	if ay == bU {
		goto O
	}
	if ay == 0 {
		goto bc
	}
	iv = int32(*(*int8)(unsafe.Add(a, uint32(bV+ay))))
	if iv <= -65 {
		goto m
	}
bc:
	if aZ == bU {
		goto O
	}
	iw = int32(*(*int8)(unsafe.Add(a, uint32(bV+aZ))))
	if iw <= -65 {
		goto m
	}
O:
	el = aZ - ay
	em = bV + ay
bd:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(ej))) = em
	ix = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ix != 1 {
		bk = cL
		goto l
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if iz != 47 {
		bk = cL
		goto l
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+92)))
	if iA == 3 {
		bk = 80
		goto l
	}
	en = 80
	eo = T + en
	iB = 0
	iC = m.G0
	a0 = iC - 16
	m.G0 = a0
	ep = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = iB
	eq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = T + 8
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+12)))
	if iD == 3 {
		goto be
	}
	Fn9157(m, eo, a0+4)
	a = m.M
P:
	m.G0 = a0 + 16
	bk = en
l:
	iG = *(*int32)(unsafe.Add(a, uint32(I+bk)))
	if uint32(cK) < uint32(iG) {
		goto bf
	}
	iH = *(*int32)(unsafe.Add(a, uint32(S)))
	g = iH
a9:
	az = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if az == 0 {
		cN = ei
		goto Q
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bW = Fn12723(m, az)
	a = m.M
	if bW == 0 {
		goto aZ
	}
	if az == 0 {
		cN = bW
		goto Q
	}
	base.MemoryCopy(m, bW, iI, az)
	cN = bW
Q:
	mr = *(*int64)(unsafe.Add(a, uint32(g)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(g)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ms
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(iJ)
	bX = 3
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	iL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(g)+56))
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+36)))
	iP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	iQ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	iR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	iS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	iT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+38)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if iW == bX {
		goto bg
	}
	bZ = 0
	bl = c
	b0 = c
r:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+448)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(iY)
	mt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mu
	cO = iT
	cP = bT
	cQ = az
	cR = az
	cS = -1
	cT = iM
	cU = iU
	cV = cN
	cW = bZ
	cX = iK
	cY = iL
	cZ = iN
	c0 = iO
	c1 = iP
	c2 = iQ
	c3 = iR
	c4 = iS
	c5 = iV
	c6 = bl
	c7 = b0
	c8 = bl
	goto q
av:
	Fn8602(m, v+16, 19579831, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8602(m, v+16, 19579831, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ec = -1
	ed = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	bQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if !(bQ <= 1073741823) {
		cO = cJ
		cP = bh
		cQ = bQ
		cR = o
		cS = ec
		cT = ed
		cU = c
		cV = c
		cW = c
		cX = c
		cY = c
		cZ = c
		c0 = c
		c1 = c
		c2 = c
		c3 = c
		c4 = c
		c5 = c
		c6 = c
		c7 = c
		c8 = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bQ + 1
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	cO = ig
	cP = bh
	cQ = bQ
	cR = o
	cS = ec
	cT = ed
	cU = c
	cV = c
	cW = c
	cX = c
	cY = c
	cZ = c
	c0 = c
	c1 = c
	c2 = c
	c3 = c
	c4 = c
	c5 = c
	c6 = c
	c7 = c
	c8 = c
	goto q
a8:
	Fn8602(m, w+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8602(m, w+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	aB = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if aB != 0 {
		goto bh
	}
	bZ = bX
	bl = 0
	b0 = 1
	goto r
bf:
	aA = Fn12723(m, 72)
	a = m.M
	if aA == 0 {
		goto a0
	}
	er = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < er {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = er + 1
bi:
	es = -1
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = es
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aA))) = es
	hp = cK
	hq = aA
	goto az
m:
	Fn8634(m, bV, bU, ay, aZ, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	it = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if it != 0 {
		ek = T + 20
		goto bb
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if ax == 0 {
		goto s
	}
	if uint32(ax) < uint32(bj) {
		goto bj
	}
	if bj == ax {
		goto s
	}
bk:
	Fn8634(m, cM, bj, ax, bj, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	el = bj - ax
	em = cM + ax
	goto bd
bj:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(cM+ax))))
	if iu < -64 {
		goto bk
	}
	goto s
be:
	Fn4273(m, eq)
	a = m.M
	iE = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ep
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if iF == iE {
		goto P
	}
	Fn8563(m)
	a = m.M
	goto P
bh:
	iX = *(*int32)(unsafe.Add(a, uint32(g+84)))
	bY = Fn12723(m, aB)
	a = m.M
	if bY == 0 {
		goto aY
	}
	if aB == 0 {
		bZ = bX
		bl = aB
		b0 = bY
		goto r
	}
	base.MemoryCopy(m, bY, iX, aB)
	bZ = bX
	bl = aB
	b0 = bY
	goto r
a2:
	J = d3
	goto a3
N:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	jb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jb != 1 {
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(bn) {
		goto R
	}
	K = Fn12723(m, 72)
	a = m.M
	if K == 0 {
		goto bl
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ez + 1
bm:
	eA = -1
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K))) = eA
	if bm != -2 {
		goto bn
	}
	eB = 1
	ct = bn
	cu = K
	cv = eB
	cw = eB
	cx = 0
	cy = c
	cz = c
	cA = c
	cB = c
	cC = c
	cD = J
	goto aV
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = ja
	e = x
	goto N
h:
	if cj != -1 {
		bM = dJ
		aW = h
		gx = ch
		gy = ci
		gz = dK
		aX = cj
		gA = ck
		gB = cl
		gC = dL
		gD = dM
		gE = cm
		gF = dN
		gG = cn
		gH = co
		gI = cp
		gJ = cq
		gK = cr
		gL = cs
		gM = dO
		gN = dP
		gO = dQ
		hT = d1
		goto J
	}
	al = ch
	am = ci
	an = ck
	ao = cl
	ap = cm
	aq = cn
	ar = co
	as = cp
	at = cq
	au = cr
	av = cs
	goto c
bo:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	lt = m.G0
	G = lt - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(G))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 623
	hS = 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(hS)%64) | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(hS)%64) | base.I64_extend_i32_u(G)
	Fn8594(m, 16780435, G+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if bm == -2 {
		goto bq
	}
	if bm < 1 {
		goto h
	}
	Fn12726(m, x)
	a = m.M
	goto h
S:
	gq = -1
	*(*int32)(unsafe.Add(a, uint32(cg)+56)) = gq
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(cg)+32)) = gr
	gs = 1
	dJ = gk
	ch = gl
	ci = cg
	dK = c
	cj = gq
	ck = gs
	cl = gs
	dL = c
	dM = c
	cm = gr
	dN = c
	cn = gm
	co = c
	cp = eC
	cq = gn
	cr = gp
	cs = J
	dO = c
	dP = c
	dQ = c
	d1 = dX
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4294967296
	lq = Fn10471(m, 6, b+432)
	a = m.M
	if lq != 0 {
		goto bp
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = lr
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = m7
	aV = Fn12723(m, 72)
	a = m.M
	if aV == 0 {
		goto bo
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dI + 1
br:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aV))) = -1
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(aV)+20)) = m8
	ls = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(aV)+28)) = ls
	gk = dI
	gl = aR
	cg = aV
	gm = aS
	gn = aT
	gp = aU
	goto S
T:
	if 128 <= uint32(aH) {
		goto bs
	}
	df = 1
U:
	b3 = df + k
	if uint32(aH&2097119+-65) < 26 {
		goto u
	}
	if uint32(aH+-48) < 10 {
		goto u
	}
	switch aH + -43 {
	case 0, 2, 3:
		goto u
	default:
		aR = a3
		aS = c
		aT = b3
		aU = b2
		goto d
	case 15:
		n = a3
		eP = c
		aK = b3
		eQ = b2
		goto V
	}
bt:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8571(m, 1, 14)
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
bn:
	de = 1
	eH = 0
	if de <= bm {
		goto bv
	}
	al = bn
	am = K
	an = 1
	ao = de
	ap = eH
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = J
	goto c
R:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(J)
	if f != 0 {
		goto bw
	}
	bo = Fn12723(m, 14)
	a = m.M
	if bo == 0 {
		goto bu
	}
	jc = 0
	mB = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(bo)+6)) = mB
	mC = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(bo))) = mC
	aC = Fn12723(m, 72)
	a = m.M
	if aC == 0 {
		goto bt
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < da {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = da + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aC))) = -1
	gk = bo
	gl = da
	cg = aC
	gm = c
	gn = c
	gp = c
	goto S
bw:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -1 < bp {
		goto by
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	eD = jd & 63
	db = bp & 31
	if 4294967264 <= uint32(bp) {
		goto bz
	}
	aD = e + 2
	aE = db<<6 | eD
v:
	L = e + f
	if 13 < uint32(aE) {
		goto bA
	}
	if int32(1)<<(uint(aE)%32)&9728 != 0 {
		goto bB
	}
bA:
	if 32 < uint32(aE) {
		a3 = aD
		k = 0
		aH = aE
		b2 = c
		goto T
	}
bB:
	if aD == L {
		aR = aD
		aS = c
		aT = c
		aU = c
		goto d
	}
	N = aD
	dc = 1
	eF = c
	eG = c
bC:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if bq <= -1 {
		goto bD
	}
	aF = N + 1
	aG = bq & 255
	br = eF
	a2 = eG
w:
	if 13 < uint32(aG) {
		goto bE
	}
	if int32(1)<<(uint(aG)%32)&9728 != 0 {
		goto bF
	}
bE:
	if 32 < uint32(aG) {
		a3 = aF
		k = dc
		aH = aG
		b2 = a2
		goto T
	}
bF:
	if aF != L {
		N = aF
		dc = dc + 1
		eF = br
		eG = a2
		goto bC
	}
	aR = aF
	aS = c
	aT = br
	aU = a2
	goto d
by:
	aD = e + 1
	aE = bp & 255
	goto v
bz:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	eE = eD<<6 | je&63
	if !(4294967280 <= uint32(bp)) {
		aD = e + 3
		aE = eE | db<<12
		goto v
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aD = e + 4
	aE = eE<<6 | jf&63 | db<<18&1835008
	goto v
bD:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	dd = jg & 63
	a1 = bq & 31
	if !(4294967263 < uint32(bq)) {
		aF = N + 2
		aG = a1<<6 | dd
		br = dd
		a2 = a1
		goto w
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	b1 = dd<<6 | jh&63
	if !(4294967280 <= uint32(bq)) {
		aF = N + 3
		aG = b1 | a1<<12
		br = b1
		a2 = a1
		goto w
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	aF = N + 4
	aG = b1<<6 | ji&63 | a1<<18&1835008
	br = b1
	a2 = a1
	goto w
bv:
	Fn12726(m, x)
	a = m.M
	al = bn
	am = K
	an = 1
	ao = de
	ap = eH
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = J
	goto c
bs:
	if !(2048 <= uint32(aH)) {
		df = 2
		goto U
	}
	if uint32(aH) < 65536 {
		goto bG
	}
	eI = 4
bH:
	df = eI
	goto U
bG:
	eI = 3
	goto bH
V:
	y = aK + -1
	if uint32(y) <= uint32(k) {
		aR = n
		aS = eP
		aT = aK
		aU = eQ
		goto d
	}
	if uint32(f) < uint32(y) {
		goto x
	}
	if k == f {
		goto W
	}
	if k == 0 {
		goto bI
	}
	jm = int32(*(*int8)(unsafe.Add(a, uint32(e+k))))
	if jm <= -65 {
		goto x
	}
bI:
	if y == f {
		goto W
	}
	jn = int32(*(*int8)(unsafe.Add(a, uint32(e+y))))
	if jn <= -65 {
		goto x
	}
W:
	z = y - k
	if z <= -1 {
		goto bJ
	}
	jo = base.B2i32(y == k)
	if y == k {
		W = c
		dk = c
		i = 1
		aL = c
		goto X
	}
	jp = m.G0
	bu = jp - 16
	m.G0 = bu
	if 1 <= uint32(z) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 0
	jq = Fn12730(m, bu+12, 4, z)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if jq != 0 {
		goto bL
	}
	eR = jr
bM:
	a6 = eR
bN:
	m.G0 = bu + 16
	if a6 == 0 {
		goto bO
	}
	b5 = e + k
	if aK+-2 == k {
		dj = 0
		eZ = c
		e0 = c
		goto bP
	}
	dg = z & 1
	dh = z & 2147483646
	b6 = 0
bQ:
	eS = a6 + b6
	eT = b5 + b6
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if uint32((eU+-65)&255) < 26 {
		goto bR
	}
	eV = 0
bS:
	jt = eV | eU
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(jt)
	eW = 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eT+eW))))
	if uint32((eX+-65)&255) < 26 {
		goto bT
	}
	eY = 0
bU:
	ju = eY | eX
	*(*uint8)(unsafe.Add(a, uint32(eS+eW))) = uint8(ju)
	di = b6 + 2
	if dh != di {
		b6 = di
		goto bQ
	}
	if dg == 0 {
		W = dh
		dk = dg
		i = a6
		aL = b5
		goto X
	}
	dj = di
	eZ = dh
	e0 = dg
bP:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+dj))))
	if uint32((e1+-65)&255) < 26 {
		goto bV
	}
	e2 = 0
bW:
	jv = e2 | e1
	*(*uint8)(unsafe.Add(a, uint32(a6+dj))) = uint8(jv)
	W = eZ
	dk = e0
	i = a6
	aL = b5
X:
	if n != L {
		goto bX
	}
	a9 = n
	A = -1
	d = aK
n:
	if d == 0 {
		goto Y
	}
	if uint32(d) < uint32(f) {
		goto bY
	}
	if d != f {
		goto Z
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	bx = Fn12723(m, 24)
	a = m.M
	if bx != 0 {
		goto bZ
	}
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if a3 == L {
		aR = a3
		aS = c
		aT = b3
		aU = b2
		goto d
	}
	O = a3
	eJ = c
	eK = b3
b0:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if -1 < bs {
		goto b1
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	eL = jj & 63
	a4 = bs & 31
	if 4294967263 < uint32(bs) {
		goto b2
	}
	bt = O + 2
	U = a4<<6 | eL
aa:
	if 128 <= uint32(U) {
		goto b3
	}
	V = bt
	a5 = U
	aI = a4
	aJ = 1
y:
	b4 = aJ + eK
	if uint32(a5&2097119+-65) < 26 {
		goto z
	}
	if uint32(a5+-48) < 10 {
		goto z
	}
	switch a5 + -43 {
	case 0, 2, 3:
		goto z
	default:
		aR = V
		aS = aI
		aT = b4
		aU = aJ
		goto d
	case 15:
		n = V
		eP = aI
		aK = b4
		eQ = aJ
		goto V
	}
b2:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	eN = eL<<6 | jk&63
	if 4294967280 <= uint32(bs) {
		goto b4
	}
	bt = O + 3
	U = eN | a4<<12
	goto aa
b1:
	eM = 1
	V = O + eM
	a5 = bs & 255
	aI = eJ
	aJ = eM
	goto y
b4:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	bt = O + 4
	U = eN<<6 | jl&63 | a4<<18&1835008
	goto aa
b3:
	if !(2048 <= uint32(U)) {
		V = bt
		a5 = U
		aI = a4
		aJ = 2
		goto y
	}
	if uint32(U) < 65536 {
		goto b5
	}
	eO = 4
b6:
	V = bt
	a5 = U
	aI = a4
	aJ = eO
	goto y
b5:
	eO = 3
	goto b6
z:
	if V != L {
		O = V
		eJ = aI
		eK = b4
		goto b0
	}
	aR = V
	aS = aI
	aT = b4
	aU = aJ
	goto d
bO:
	Fn8571(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11158(m, e, f, k, y, 19578240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	js = Fn12722(m, z)
	a = m.M
	a6 = js
	goto bN
bL:
	eR = 0
	goto bM
bR:
	eV = 32
	goto bS
bT:
	eY = 32
	goto bU
bV:
	e2 = 32
	goto bW
bX:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < bv {
		goto b7
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	e3 = jw & 63
	dl = bv & 31
	if 4294967264 <= uint32(bv) {
		goto b8
	}
	aM = n + 2
	a7 = dl<<6 | e3
A:
	if a7 == 92 {
		goto b9
	}
	if a7 != 47 {
		a9 = aM
		A = a7
		d = aK
		goto n
	}
b9:
	e5 = aK + 1
	if aM != L {
		goto ca
	}
	a9 = aM
	A = -1
	d = e5
	goto n
b7:
	aM = n + 1
	a7 = bv & 255
	goto A
b8:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	e4 = e3<<6 | jx&63
	if !(4294967280 <= uint32(bv)) {
		aM = n + 3
		a7 = e4 | dl<<12
		goto A
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	aM = n + 4
	a7 = e4<<6 | jy&63 | dl<<18&1835008
	goto A
ca:
	P = aM
	dm = e5
cb:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if bw <= -1 {
		goto cc
	}
	aN = P + 1
	a8 = bw & 255
B:
	if a8 == 47 {
		goto cd
	}
	if a8 != 92 {
		a9 = aN
		A = a8
		d = dm
		goto n
	}
cd:
	e8 = dm + 1
	if aN != L {
		P = aN
		dm = e8
		goto cb
	}
	a9 = aN
	A = -1
	d = e8
	goto n
cc:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	e6 = jz & 63
	dn = bw & 31
	if !(4294967263 < uint32(bw)) {
		aN = P + 2
		a8 = dn<<6 | e6
		goto B
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	e7 = e6<<6 | jA&63
	if !(4294967280 <= uint32(bw)) {
		aN = P + 3
		a8 = e7 | dn<<12
		goto B
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	aN = P + 4
	a8 = e7<<6 | jB&63 | dn<<18&1835008
	goto B
Z:
	Fn11158(m, e, f, 0, d, 19578256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	jC = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if -65 < jC {
		goto Y
	}
	goto Z
bZ:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 3
	if A == -1 {
		Z = e9
		E = W
		l = d
		F = aL
		goto e
	}
	if 128 <= uint32(A) {
		goto ce
	}
	do = 1
ab:
	dp = do + d
	by = 0
	switch A + -35 {
	case 0, 12, 28:
		Z = by
		E = W
		l = d
		F = aL
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		bz = by
		bA = d
		goto o
	case 9:
		goto cf
	default:
	}
	if A != 92 {
		bz = by
		bA = d
		goto o
	}
	switch z + -2 {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	default:
		fc = 0
	}
ck:
	ba = fc
i:
	if ba == 0 {
		bz = by
		bA = d
		goto o
	}
	Z = by
	E = W
	l = d
	F = aL
e:
	if l == 0 {
		goto ac
	}
	if uint32(l) < uint32(f) {
		goto cl
	}
	if f != l {
		goto ad
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f - l
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e + l
	dY = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY | base.I64_extend_i32_u(b+296)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dY | base.I64_extend_i32_u(b+204)
	Fn8591(m, b+96, 16777217, b+432)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10463(m, b+536, ca, fD, h, J&1)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if dw != 2 {
		goto cm
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	dE = l2
	dZ = dY
cn:
	if fC == 0 {
		cd = dE
		ce = E
		cf = F
		cI = dZ
		goto ae
	}
	Fn12726(m, ca)
	a = m.M
	cd = dE
	ce = E
	cf = F
	cI = dZ
ae:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if kN != 0 {
		kO = *(*int32)(unsafe.Add(a, uint32(b)+216))
		Fn12726(m, kO)
		a = m.M
	}
	if y == k {
		dF = cd
		dG = ce
		dH = cf
		d0 = cI
		goto af
	}
	gg = cd
	gh = ce
	gi = cf
	hR = cI
co:
	Fn12726(m, i)
	a = m.M
	dF = gg
	dG = gh
	dH = gi
	d0 = hR
af:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if gj != 2 {
		goto cp
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+126)))
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dJ = dF
	ch = kV
	ci = kX
	dK = c
	cj = -1
	ck = kY
	cl = kW
	dL = dG
	dM = dk
	cm = kZ
	dN = jo
	cn = kU
	co = kP
	cp = kQ
	cq = kR
	cr = kS
	cs = kT
	dO = dH
	dP = z
	dQ = c
	d1 = d0
	goto t
b:
	Fn11158(m, e, f, ad, ac, 19578272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fr = 4
	fs = b + 432 | fr
	ft = 0
	kb = m.G0
	fu = 16
	aa = kb - fu
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ft
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 4294967296
	fv = 10
	fw = 1
	Fn8631(m, aa+fr, ft, fv, fw, fw)
	a = m.M
	mD = *(*int64)(unsafe.Add(a, uint32(aa)+4))
	*(*int64)(unsafe.Add(a, uint32(fs))) = mD
	kc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fy = kc + fx
	mE = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(fy))) = mE
	kd = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(fy)+8)) = uint16(kd)
	*(*int32)(unsafe.Add(a, uint32(fs)+8)) = fx + fv
	m.G0 = aa + fu
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -2147483551
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fz
	dv = b + 104
	bI = b + 432
	ke = m.G0
	ab = ke - 48
	m.G0 = ab
	q = Fn12722(m, 72)
	a = m.M
	if q == fz {
		goto cq
	}
	fA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fA {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fA + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	fB = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fB
	mF = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = mF
	hy = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(bI)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(bI)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = hC
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = hC
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = hB
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = hA
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = hz
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = hy
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = fB
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(dv))) = 4294967296
	m.G0 = ab + 48
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	cd = l2
	ce = fp
	cf = fq
	cI = dX
	goto ae
ce:
	if !(2048 <= uint32(A)) {
		do = 2
		goto ab
	}
	if uint32(A) < 65536 {
		goto cs
	}
	fa = 4
ct:
	do = fa
	goto ab
cs:
	fa = 3
	goto ct
o:
	if a9 == L {
		Z = bz
		E = W
		l = bA
		F = aL
		goto e
	}
	Q = a9
	R = bz
	fe = W
	bB = bx
	j = bA
	ff = dp
cu:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if -1 < bC {
		goto cv
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	fg = jO & 63
	bb = bC & 31
	if 4294967263 < uint32(bC) {
		goto cw
	}
	bD = Q + 2
	X = bb<<6 | fg
ah:
	if 128 <= uint32(X) {
		goto cx
	}
	bE = bD
	bF = X
	Y = bb
	C = 1
C:
	dq = C + ff
	switch bF + -35 {
	case 0, 12, 28:
		Z = R
		E = Y
		l = j
		F = C
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		bG = R
		b8 = bB
		bH = j
		b9 = C
		goto p
	case 9:
		goto cy
	default:
	}
	if bF != 92 {
		bG = R
		b8 = bB
		bH = j
		b9 = C
		goto p
	}
	switch z + -2 {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		goto cB
	case 3:
		goto cC
	default:
		fl = 0
	}
cD:
	bc = fl
j:
	if bc == 0 {
		bG = R
		b8 = bB
		bH = j
		b9 = C
		goto p
	}
	Z = R
	E = Y
	l = j
	F = C
	goto e
cf:
	B = dp + -1
	if B == d {
		fp = W
		fq = aL
		goto ag
	}
	if uint32(B) < uint32(d) {
		ac = B
		ad = d
		goto b
	}
	if uint32(f) < uint32(B) {
		ac = B
		ad = d
		goto b
	}
	if d == f {
		goto ai
	}
	if d == 0 {
		goto cE
	}
	jM = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if jM < -64 {
		ac = B
		ad = d
		goto b
	}
cE:
	if B == f {
		goto ai
	}
	jN = int32(*(*int8)(unsafe.Add(a, uint32(e+B))))
	if jN < -64 {
		ac = B
		ad = d
		goto b
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = B - d
	*(*int32)(unsafe.Add(a, uint32(bx))) = e + d
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fd
	bz = fd
	bA = dp
	goto o
cF:
	jL = *(*int32)(unsafe.Add(a, uint32(i)))
	fc = base.B2i32(jL == 1701603686)
	goto ck
ch:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	fb = i + 2
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if (jH^29559|(jI^115))&65535 != 0 {
		goto cG
	}
	ba = 1
	goto i
cg:
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ba = base.B2i32(jG == 29559)
	goto i
cj:
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	ba = base.B2i32(jE^1886680168|(jF^115) == 0)
	goto i
ci:
	jD = *(*int32)(unsafe.Add(a, uint32(i)))
	if jD != 1886680168 {
		goto cF
	}
	ba = 1
	goto i
cG:
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	ba = base.B2i32((jJ^29798|(jK^112))&65535 == 0)
	goto i
cH:
	Z = bG
	E = Y
	l = bH
	F = b9
	goto e
cw:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	fi = fg<<6 | jP&63
	if 4294967280 <= uint32(bC) {
		goto cI
	}
	bD = Q + 3
	X = fi | bb<<12
	goto ah
cv:
	fh = 1
	bE = Q + fh
	bF = bC & 255
	Y = fe
	C = fh
	goto C
cI:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	bD = Q + 4
	X = fi<<6 | jQ&63 | bb<<18&1835008
	goto ah
cx:
	if !(2048 <= uint32(X)) {
		bE = bD
		bF = X
		Y = bb
		C = 2
		goto C
	}
	if uint32(X) < 65536 {
		goto cJ
	}
	fj = 4
cK:
	bE = bD
	bF = X
	Y = bb
	C = fj
	goto C
cJ:
	fj = 3
	goto cK
p:
	if bE != L {
		Q = bE
		R = bG
		fe = Y
		bB = b8
		j = bH
		ff = dq
		goto cu
	}
	goto cH
cy:
	D = dq + -1
	if D == j {
		fp = Y
		fq = C
		goto ag
	}
	if uint32(D) < uint32(j) {
		ac = D
		ad = j
		goto b
	}
	if uint32(f) < uint32(D) {
		ac = D
		ad = j
		goto b
	}
	if j == f {
		goto aj
	}
	if j == 0 {
		goto cL
	}
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(e+j))))
	if j0 <= -65 {
		ac = D
		ad = j
		goto b
	}
cL:
	if D == f {
		goto aj
	}
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(e+D))))
	if j1 <= -65 {
		ac = D
		ad = j
		goto b
	}
aj:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if R != j2 {
		dt = bB
		goto ak
	}
	b7 = b + 212
	j3 = m.G0
	aO = j3 - 16
	m.G0 = aO
	dr = 4
	fm = *(*int32)(unsafe.Add(a, uint32(b7)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	fn = fm << 1
	if uint32(dr) < uint32(fn) {
		goto cM
	}
	ds = dr
cN:
	Fn11339(m, aO+dr, fm, j4, ds, 4, 8)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if j5 != 1 {
		goto cO
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn8633(m, j6, j7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	jZ = *(*int32)(unsafe.Add(a, uint32(i)))
	fl = base.B2i32(jZ == 1701603686)
	goto cD
cA:
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	fk = i + 2
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if (jV^29559|(jW^115))&65535 != 0 {
		goto cQ
	}
	bc = 1
	goto j
cz:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	bc = base.B2i32(jU == 29559)
	goto j
cC:
	jS = *(*int32)(unsafe.Add(a, uint32(i)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	bc = base.B2i32(jS^1886680168|(jT^115) == 0)
	goto j
cB:
	jR = *(*int32)(unsafe.Add(a, uint32(i)))
	if jR != 1886680168 {
		goto cP
	}
	bc = 1
	goto j
cQ:
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	bc = base.B2i32((jX^29798|(jY^112))&65535 == 0)
	goto j
ak:
	du = dt + R<<3
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = D - j
	*(*int32)(unsafe.Add(a, uint32(du))) = e + j
	fo = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fo
	bG = fo
	b8 = dt
	bH = dq
	b9 = du
	goto p
cR:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dt = j9
	goto ak
cM:
	ds = fn
	goto cN
cO:
	j8 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ds
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = j8
	m.G0 = aO + 16
	goto cR
ad:
	Fn11158(m, e, f, l, f, 19578288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	ka = int32(*(*int8)(unsafe.Add(a, uint32(e+l))))
	if -65 < ka {
		goto ac
	}
	goto ad
cq:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fE
	bN = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = bN
	hD = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fE
	mL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mN
	kf = Fn10464(m, b+224, ca, fD, eC&1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dw
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(kf)
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(fF)
	mO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mQ
	if Z == fF {
		goto cS
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+348)))
	if kg != 0 {
		goto cT
	}
	fG = 4
	fH = b + 432 | fG
	fI = 0
	kh = m.G0
	fJ = 16
	ae = kh - fJ
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = fI
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 4294967296
	fK = 10
	fL = 1
	Fn8631(m, ae+fG, fI, fK, fL, fL)
	a = m.M
	mR = *(*int64)(unsafe.Add(a, uint32(ae)+4))
	*(*int64)(unsafe.Add(a, uint32(fH))) = mR
	ki = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fN = ki + fM
	mS = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(fN))) = mS
	kj = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(fN)+8)) = uint16(kj)
	*(*int32)(unsafe.Add(a, uint32(fH)+8)) = fM + fK
	m.G0 = ae + fJ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -2147483551
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fO
	dx = b + 104
	bJ = b + 432
	kk = m.G0
	af = kk - 48
	m.G0 = af
	r = Fn12722(m, 72)
	a = m.M
	if r == fO {
		goto cU
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fP + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	fQ = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fQ
	mT = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = mT
	hH = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(bJ)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = hL
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = hL
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = hK
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = hJ
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = hI
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = fQ
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(dx))) = 4294967296
	m.G0 = af + 48
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	dD = l2
al:
	bL = b + 296
	kJ = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if kJ == 0 {
		goto cW
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	Fn12725(m, kK)
	a = m.M
cW:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+84)))
	if uint32(gf) < 2 {
		goto D
	}
	switch gf + -2 {
	default:
	case 1:
		goto cX
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if fC != 0 {
		Fn12726(m, ca)
		a = m.M
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if kH != 0 {
		kI = *(*int32)(unsafe.Add(a, uint32(b)+216))
		Fn12726(m, kI)
		a = m.M
	}
	if y == k {
		dF = dC
		dG = E
		dH = F
		d0 = bN
		goto af
	}
	gg = dC
	gh = E
	gi = F
	hR = bN
	goto co
E:
	switch aP + -2 {
	case 0:
		goto cY
	case 1:
		goto cZ
	case 2:
		goto c0
	case 3:
		goto c1
	default:
		fS = 0
	}
c2:
	aQ = fS
k:
	if aQ != 0 {
		goto c3
	}
	fT = 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fT
	if aQ != 0 {
		goto c5
	}
	fU = 19578304
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	fV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fV + Z<<3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 203
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 392
	Fn10468(m, b+432, b+96)
	a = m.M
	mU = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mU
	kv = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kv
	fW = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if fW == -1 {
		goto c7
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = mY
	kw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	dD = l2
	goto al
cS:
	base.MemoryCopy(m, b+96, b+296, int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = -1
	dC = l2
	goto am
cT:
	s = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aP == 0 {
		goto E
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if uint32(aP) < uint32(dy) {
		goto c8
	}
	if aP != dy {
		goto an
	}
	goto E
cU:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11158(m, s, dy, 0, aP, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	kl = int32(*(*int8)(unsafe.Add(a, uint32(s+aP))))
	if -65 < kl {
		goto E
	}
	goto an
c9:
	ku = *(*int32)(unsafe.Add(a, uint32(s)))
	fS = base.B2i32(ku == 1701603686)
	goto c2
cZ:
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	fR = s + 2
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if (kq^29559|(kr^115))&65535 != 0 {
		goto da
	}
	aQ = 1
	goto k
cY:
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	aQ = base.B2i32(kp == 29559)
	goto k
c1:
	kn = *(*int32)(unsafe.Add(a, uint32(s)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	aQ = base.B2i32(kn^1886680168|(ko^115) == 0)
	goto k
c0:
	km = *(*int32)(unsafe.Add(a, uint32(s)))
	if km != 1886680168 {
		goto c9
	}
	aQ = 1
	goto k
da:
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	aQ = base.B2i32((ks^29798|(kt^112))&65535 == 0)
	goto k
c3:
	fT = aP
	goto c4
c5:
	fU = s
	goto c6
c7:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mZ
	fX = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fX
	kx = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cb = kx
	dz = fX * 72
db:
	if dz == 0 {
		goto dc
	}
	fY = cb + 72
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(cb+52))))
	if ky != 0 {
		cb = fY
		dz = dz + -72
		goto db
	}
	fZ = 4
	f0 = b + 432 | fZ
	f1 = 0
	kz = m.G0
	f2 = 16
	ag = kz - f2
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = f1
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 4294967296
	f3 = 10
	f4 = 1
	Fn8631(m, ag+fZ, f1, f3, f4, f4)
	a = m.M
	m0 = *(*int64)(unsafe.Add(a, uint32(ag)+4))
	*(*int64)(unsafe.Add(a, uint32(f0))) = m0
	kA = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	f6 = kA + f5
	m1 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(f6))) = m1
	kB = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(f6)+8)) = uint16(kB)
	*(*int32)(unsafe.Add(a, uint32(f0)+8)) = f5 + f3
	m.G0 = ag + f2
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -2147483551
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = f7
	dA = b + 104
	bK = b + 432
	kC = m.G0
	ah = kC - 48
	m.G0 = ah
	t = Fn12722(m, 72)
	a = m.M
	if t == f7 {
		goto dd
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f8 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f8 + 1
de:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	f9 = -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f9
	m2 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = m2
	hM = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(bK)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(bK)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bK)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = hQ
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = hQ
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = hP
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = hO
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = hN
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = f9
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(dA))) = 4294967296
	m.G0 = ah + 48
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	dB = b + 400
	ga = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if gb == 0 {
		goto df
	}
	gc = gb
	cc = ga + 20
dg:
	kD = *(*int32)(unsafe.Add(a, uint32(cc+-4)))
	if kD == 0 {
		goto dh
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cc)))
	Fn12725(m, kE)
	a = m.M
dh:
	gd = gc + -1
	if gd != 0 {
		gc = gd
		cc = cc + 72
		goto dg
	}
df:
	kF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if kF == 0 {
		goto di
	}
	Fn12725(m, ga)
	a = m.M
di:
	dD = fY
	goto al
dc:
	ge = b + 432
	base.MemoryCopy(m, ge, b+296, int32(92))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kG
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = m3
	base.MemoryCopy(m, b+96, ge, int32(104))
	dC = cb
	goto am
dd:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	dE = dD
	dZ = bN
	goto cn
D:
	goto dj
cX:
	kL = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if kL == 0 {
		goto D
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	Fn12725(m, kM)
	a = m.M
	goto D
cp:
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m5
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(k0)
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+126)))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	la = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+100))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+167)))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(le)
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(lf)
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(lg)
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+181)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(lh)
	li = int32(*(*uint16)(unsafe.Add(a, uint32(b)+185)))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(li)
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(lj)
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dJ = ld
	ch = k8
	ci = la
	dK = lk
	cj = gj
	ck = lb
	cl = k9
	dL = lm
	dM = ll
	cm = lc
	dN = k1
	cn = k7
	co = k2
	cp = k3
	cq = k4
	cr = k5
	cs = k6
	dO = lp
	dP = lo
	dQ = ln
	d1 = m6
	goto t
bq:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
	goto h
aR:
	mq = m.G0
	bf = mq - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(bf))) = 19579831
	Fn11408(m, b+304)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bf)
	Fn8594(m, 16963262, bf+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	Fn8571(m, 1, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+436))
	ho = mp
	goto aT
aS:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ni
	ak = b + 432
	mi = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if mi == 0 {
		goto dn
	}
	mj = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	Fn12725(m, mj)
	a = m.M
dn:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+84)))
	if uint32(hi) < 2 {
		goto F
	}
	switch hi + -2 {
	default:
	case 1:
		goto do
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nd
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto dk
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < g8 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = g8 + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aW
	g9 = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g9
	ne = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ne
	hW = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hW
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = g9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	mb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mb != 2 {
		goto dq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ha = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ha {
		goto a
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = hb
	if hb != 0 {
		goto a
	}
	Fn2144(m, dV)
	a = m.M
	goto a
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if aY != 0 {
		goto dr
	}
	dT = 1
ao:
	H = Fn12723(m, 72)
	a = m.M
	if H == 0 {
		goto dl
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gX {
		gY = aX
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gX + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gY = l4
ds:
	gZ = -1
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = gZ
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if gY != 2 {
		goto dt
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < g0 {
		goto a
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = g1
	if g1 != 0 {
		goto a
	}
	Fn2144(m, dU)
	a = m.M
	goto a
aB:
	gP = bM + 28
	goto aC
aD:
	gQ = bM + 40
	goto aE
L:
	Fn11158(m, dR, dS, 0, bd, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	lI = int32(*(*int8)(unsafe.Add(a, uint32(dR+bd))))
	if -65 < lI {
		goto K
	}
	goto L
aF:
	gR = bM + 32
	goto aG
aJ:
	gS = 0
	goto aK
aL:
	gT = 0
	goto aM
dr:
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	cE = Fn12723(m, aY)
	a = m.M
	if cE == 0 {
		goto dm
	}
	if aY == 0 {
		dT = cE
		goto ao
	}
	base.MemoryCopy(m, cE, lZ, aY)
	dT = cE
	goto ao
dt:
	ai = b + 96
	l5 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if l5 == 0 {
		goto du
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	Fn12725(m, l6)
	a = m.M
du:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+84)))
	if uint32(g2) < 2 {
		goto G
	}
	switch g2 + -2 {
	default:
	case 1:
		goto dv
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	goto a
G:
	g3 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if g3 == -1 {
		goto ap
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ai)+96))
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)+100))
	if g5 == 0 {
		goto dx
	}
	cF = g4 + 20
	g6 = g5
dy:
	l9 = *(*int32)(unsafe.Add(a, uint32(cF+-4)))
	if l9 == 0 {
		goto dz
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cF)))
	Fn12725(m, ma)
	a = m.M
dz:
	g7 = g6 + -1
	if g7 != 0 {
		cF = cF + 72
		g6 = g7
		goto dy
	}
dx:
	if g3 == 0 {
		goto ap
	}
	Fn12725(m, g4)
	a = m.M
ap:
	goto dw
dv:
	l7 = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if l7 == 0 {
		goto G
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	Fn12725(m, l8)
	a = m.M
	goto G
dq:
	aj = b + 96
	mc = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if mc == 0 {
		goto dA
	}
	md = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	Fn12725(m, md)
	a = m.M
dA:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+84)))
	if uint32(hc) < 2 {
		goto H
	}
	switch hc + -2 {
	default:
	case 1:
		goto dB
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	goto a
H:
	hd = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if hd == -1 {
		goto aq
	}
	he = *(*int32)(unsafe.Add(a, uint32(aj)+96))
	hf = *(*int32)(unsafe.Add(a, uint32(aj)+100))
	if hf == 0 {
		goto dD
	}
	cG = he + 20
	hg = hf
dE:
	mg = *(*int32)(unsafe.Add(a, uint32(cG+-4)))
	if mg == 0 {
		goto dF
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cG)))
	Fn12725(m, mh)
	a = m.M
dF:
	hh = hg + -1
	if hh != 0 {
		cG = cG + 72
		hg = hh
		goto dE
	}
dD:
	if hd == 0 {
		goto aq
	}
	Fn12725(m, he)
	a = m.M
aq:
	goto dC
dB:
	me = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if me == 0 {
		goto H
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	Fn12725(m, mf)
	a = m.M
	goto H
dG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nq
	mo = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mo
	goto a
F:
	hj = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	if hj == -1 {
		goto ar
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+96))
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+100))
	if hl == 0 {
		goto dH
	}
	cH = hk + 20
	hm = hl
dI:
	mm = *(*int32)(unsafe.Add(a, uint32(cH+-4)))
	if mm == 0 {
		goto dJ
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cH)))
	Fn12725(m, mn)
	a = m.M
dJ:
	hn = hm + -1
	if hn != 0 {
		cH = cH + 72
		hm = hn
		goto dI
	}
dH:
	if hj == 0 {
		goto ar
	}
	Fn12725(m, hk)
	a = m.M
ar:
	goto dG
do:
	mk = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if mk == 0 {
		goto F
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	Fn12725(m, ml)
	a = m.M
	goto F
}
func Fn11585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var iG, b, af, eo, ep, e, iH, iI, eq, iJ, at, iK, er, iL, au, es int32
	var et, iM, av, cC, eu, cD, ev, iN, iO, iP, ew, ex, iQ, aw, cE, f int32
	var iR, iS, ey, iT, ax, iU, ez, iV, ay, eA, eB, iW, az, cF, eC, eD int32
	var eE, iX, eF, eG, iY, eH, eI, iZ, i0, eJ, eK, i1, aA, cG, d, i2 int32
	var eL, aB, i3, eM, eN, eO, aC, i4, cH, eP, s, aD, eQ, eR, i5, i6 int32
	var i7, h, i8, eS, i9, aE, eT, cI, ja, aF, cJ, eU, aG, jb, aH, aI int32
	var eV, jc, jd, eW, je, jf, eX, eY, eZ, jg, aJ, jh, N, cK, e0, cL int32
	var e1, ji, e2, cM, cN, jj, jk, jl, jm, jn, cO, jo, jp, e3, jq, cP int32
	var jr, aK, aL, js, O, e4, jt, e5, cQ, ju, jv, jw, jx, e6, g, jy int32
	var e7, t, aM, e8, e9, jz, jA, jB, fa, jC, ak, jD, fb, fc, jE, aN int32
	var jF, jG, jH, fd, aO, jI, aP, jJ, p, cR, P, fe, aQ, jK, aR, ff int32
	var aS, jL, jM, fg, jN, fh, jO, fi, fj, fk, jP, jQ, cS, jR, jS, jT int32
	var fl, aT, jU, cT, jV, jW, aU, jX, fm, jY, jZ, j0, j1, fn, j2, aV int32
	var fo, cU, j3, aW, cV, fp, aX, j4, fq, aY, aZ, j5, j6, fr, j7, j8 int32
	var fs, ft, fu, j9, a0, ka, Q, cW, fv, cX, fw, kb, fx, cY, cZ, kc int32
	var kd, ke, kf, kg, c0, kh, ki, fy, kj, c1, kk, a1, a2, kl, R, fz int32
	var km, fA, c2, kn, ko, kp, kq, c, kr, ks, fB, kt, a3, ku, fC, kv int32
	var a4, fD, fE, kw, a5, c3, fF, fG, kx, ky, n, kz, c4, a6, c5, S int32
	var c6, fH, a7, fI, c7, a8, fJ, c8, fK, kA, kB, kC, kD, c9, fL, fM int32
	var fN, fO, al, fP, da, fQ, db, fR, kE, kF, kG, kH, fS, fT, fU, fV int32
	var fW, fX, kI, fY, fZ, kJ, a9, dc, kK, u, kL, ba, kM, dd, kN, kO int32
	var bb, kP, f0, kQ, kR, v, kS, f1, bc, bd, f2, f3, be, kT, de, kU int32
	var kV, bf, kW, f4, kX, kY, w, kZ, k0, bg, k1, x, k2, k3, bh, k4 int32
	var y, k5, f5, k6, k7, k8, k9, f6, df, bi, f7, la, f8, lb, lc, f9 int32
	var ld, le, ga, lf, bj, gb, dg, lg, bk, dh, gc, z, gd, bl, lh, bm int32
	var bn, ge, li, lj, gf, lk, ll, gg, gh, gi, lm, bo, ln, T, di, gj int32
	var dj, gk, lo, gl, dk, dl, lp, lq, lr, ls, lt, dm, lu, lv, lw, gm int32
	var lx, dn, ly, bp, bq, lz, U, gn, lA, gp, do, lB, lC, lD, lE, lF int32
	var A, lG, lH, B, lI, C, lJ, lK, br, bs, lL, dp, gq, lM, lN, lO int32
	var lP, gr, gs, gt, lQ, ag, q, lR, lS, am, lT, lU, gu, lV, bt, gv int32
	var lW, lX, lY, gw, gx, gy, lZ, bu, dq, gz, D, gA, bv, l3, bw, bx int32
	var gB, l4, l5, gC, l6, gD, l7, gE, gF, gG, l8, by, l9, V, dr, gH int32
	var ds, gI, ma, gJ, dt, du, mb, mc, md, me, mf, dv, mg, mh, mi, gK int32
	var mj, dw, mk, bz, bA, ml, W, gL, mm, gM, dx, mn, mo, mp, mq, mr int32
	var dy, gN, ms, mt, mu, mv, bB, mw, E, mx, my, bC, bD, mz, dz, gO int32
	var mA, bE, mB, dA, gP, mC, gQ, dB, ah, gR, dC, dD, gS, dE, dF, dG int32
	var dH, dI, j, bF, bG, ai, bH, bI, gT, k, bJ, bK, gU, gV, bL, bM int32
	var gW, gX, bN, bO, gY, gZ, bP, bQ, g0, g1, bR, bS, g2, g3, bT, bU int32
	var g4, g5, g6, mD, mE, o, mF, dJ, bV, dK, X, dL, g7, bW, g8, dM int32
	var bX, g9, dN, ha, mG, mH, mI, mJ, dO, hb, hc, hd, he, an, hf, dP int32
	var hg, dQ, hh, mK, mL, mM, mN, hi, hj, hk, hl, hm, hn, mO, mP, ho int32
	var hp, hq, mQ, r, mR, mS, ao, mT, mU, hr, mV, bY, hs, mW, mX, mY int32
	var mZ, dR, ht, hu, hv, m0, bZ, dS, hw, F, b0, m1, hx, b1, b2, m2 int32
	var m3, hy, m4, hz, m5, hA, hB, hC, m6, b3, m7, Y, dT, hD, dU, hE int32
	var m8, hF, dV, dW, m9, na, nb, nc, nd, dX, ne, nf, hG, ng, dY, nh int32
	var b4, b5, ni, Z, hH, nj, hI, dZ, nk, nl, nm, nn, no, d0, hJ, np int32
	var nq, b6, nr, G, ns, nt, b7, hK, d1, aj, hL, d2, d3, hM, hN, hO int32
	var hP, hQ, aa, i, ap, aq, ar, as, nu, hR, l, b8, b9, hS, hT, ca int32
	var cb, hU, hV, cc, cd, hW, hX, ce, cf, hY, hZ, cg, ch, h0, h1, ci int32
	var cj, h2, h3, h4, d4, nv, h5, ck, d5, h6, nw, h7, nx, ny, h8, h9 int32
	var d6, nz, ia, nA, H, d7, nB, ib, nC, cl, ic, d8, nD, cm, d9, id int32
	var cn, nE, ie, co, cp, nF, nG, ig, nH, nI, ih, ii, ij, nJ, cq, nK int32
	var ab, ea, ik, eb, il, nL, im, ec, ed, nM, nN, nO, nP, nQ, ee, nR int32
	var nS, in, nT, ef, nU, cr, cs, nV, ac, io, nW, ip, eg, nX, nY, nZ int32
	var n0, n1, I, n2, J, n3, n4, ct, cu, n5, eh, iq, n6, ir, cv, is int32
	var it, n7, ei, n8, cw, cx, n9, ad, iu, oa, iv, ej, ob, oc, od, oe int32
	var of, ek, iw, og, oh, K, oi, oj, cy, ix, iy, ok, el, ol, cz, cA int32
	var om, ae, iz, on, iA, em, oo, op, oq, or, os, en, iB, ot, ou, L int32
	var ov, ow, cB int32
	var ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM int64
	var oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2 int64
	var o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int64
	var pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py int64
	var pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO int64
	var pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int64
	var p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int64
	var ql, qm, qn, qo, qp, qq, qr, iC, qs, qt, qu, qv, qw, qx, qy, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var qQ, qR, qS, qT, qU, qV, qW, qX, qY, iD, qZ, q0, q1, q2, iE, q3 int64
	var q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int64
	var rk, rl, rm, iF, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, rA, rB, rC, rD, rE int64
	iG = m.G0
	b = iG - 192
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1114111 < uint32(af) {
		goto ae
	}
	eo = 2
af:
	switch eo {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 192
	return
z:
	Fn8672(m, 19631636, 43, 20089340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ow = m.G0
	cB = ow - 16
	m.G0 = cB
	*(*int64)(unsafe.Add(a, uint32(cB))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cB+15)
	Fn8594(m, 16780778, cB, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	ou = m.G0
	L = ou - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 16779262
	ov = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+28)) = uint16(ov)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = L + 12
	Fn11145(m, L+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ry = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = rA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cE
	if cE != 9 {
		goto an
	}
	ix = b + 60
	rB = *(*int64)(unsafe.Add(a, uint32(ix)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(ix)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rC
	iy = *(*int32)(unsafe.Add(a, uint32(ep)))
	Fn12083(m, b+8, iy, iy)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(e)))
	if ok != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	el = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ol = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if el != ol {
		goto A
	}
	cz = 4
	cA = e + cz
	om = m.G0
	ae = om - 16
	m.G0 = ae
	iz = *(*int32)(unsafe.Add(a, uint32(cA)))
	on = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	iA = iz << 1
	if uint32(cz) < uint32(iA) {
		goto ap
	}
	em = cz
aq:
	Fn12063(m, ae+cz, iz, on, em, 4, 28)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if oo != 1 {
		goto ar
	}
	op = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn8633(m, op, oq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8672(m, 19631636, 43, 20089372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	rr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	if cG != 9 {
		goto at
	}
	ir = b + 60
	ru = *(*int64)(unsafe.Add(a, uint32(ir)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(ir)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rv
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(af) < uint32(cv) {
		goto au
	}
	is = cv
av:
	if uint32(cv) < uint32(af) {
		goto aw
	}
	it = cv
ax:
	Fn12083(m, b+24, is, it)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if n7 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ei = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ei != n8 {
		goto C
	}
	cw = 4
	cx = f + cw
	n9 = m.G0
	ad = n9 - 16
	m.G0 = ad
	iu = *(*int32)(unsafe.Add(a, uint32(cx)))
	oa = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	iv = iu << 1
	if uint32(cw) < uint32(iv) {
		goto az
	}
	ej = cw
aA:
	Fn12063(m, ad+cw, iu, oa, ej, 4, 28)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ob != 1 {
		goto aB
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	od = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn8633(m, oc, od)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+29)))
	hR = aa << 3
	l = Fn12723(m, hR)
	a = m.M
	if l == 0 {
		goto aC
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if uint32(b9) < uint32(b8) {
		goto aD
	}
	hS = b9
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = hS
	if uint32(b8) < uint32(b9) {
		goto aF
	}
	hT = b9
aG:
	*(*int32)(unsafe.Add(a, uint32(l))) = hT
	if aq != 0 {
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if uint32(cb) < uint32(ca) {
		goto aH
	}
	hU = cb
aI:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hU
	if uint32(ca) < uint32(cb) {
		goto aJ
	}
	hV = cb
aK:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hV
	if ar != 0 {
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if uint32(cd) < uint32(cc) {
		goto aL
	}
	hW = cd
aM:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = hW
	if uint32(cc) < uint32(cd) {
		goto aN
	}
	hX = cd
aO:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = hX
	if ap != 0 {
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	if uint32(cf) < uint32(ce) {
		goto aP
	}
	hY = cf
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = hY
	if uint32(ce) < uint32(cf) {
		goto aR
	}
	hZ = cf
aS:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hZ
	if as != 0 {
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if uint32(ch) < uint32(cg) {
		goto aT
	}
	h0 = ch
aU:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = h0
	if uint32(cg) < uint32(ch) {
		goto aV
	}
	h1 = ch
aW:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = h1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	if uint32(cj) < uint32(ci) {
		goto aX
	}
	h2 = cj
aY:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = h2
	if uint32(ci) < uint32(cj) {
		goto aZ
	}
	h3 = cj
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = h3
f:
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(h4)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn11583(m, b+56)
	a = m.M
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if nv&1 == h4 {
		d6 = d4
		goto D
	}
	if d4&1 != 0 {
		d6 = d4
		goto D
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h5 == 0 {
		goto a1
	}
	ck = 0
	d5 = 4
a2:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(h6) <= uint32(ck) {
		goto a3
	}
	nw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h7 = nw + d5
	nx = *(*int32)(unsafe.Add(a, uint32(h7+-4)))
	ny = *(*int32)(unsafe.Add(a, uint32(h7)))
	Fn11587(m, nx, ny, b+56)
	a = m.M
	h8 = ck + 1
	if h5 != h8 {
		ck = h8
		d5 = d5 + 8
		goto a2
	}
a1:
	Fn11583(m, b+56)
	a = m.M
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(h9)
	d6 = h9
D:
	if nu&1 == 0 {
		ia = d6
		goto a4
	}
	Fn12082(m, b+56)
	a = m.M
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	ia = nz
a4:
	nA = *(*int32)(unsafe.Add(a, uint32(d)))
	if nA != 0 {
		goto a5
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ib != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
a7:
	Fn8672(m, 19631636, 43, 20089420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hQ = 0
	aa = hM
	i = hN
	ap = hQ
	aq = hO
	ar = hP
	as = hQ
	goto e
k:
	hM = 2
	hN = d3
	hO = 0
	hP = 1
	goto E
c:
	hL = 1
	d2 = 0
	aa = hL
	i = aj
	ap = d2
	aq = hL
	ar = d2
	as = d2
	goto e
F:
	d1 = 0
	aa = 4
	i = hK
	ap = d1
	aq = d1
	ar = d1
	as = 1
	goto e
g:
	gT = ai << 1
	k = Fn12723(m, gT)
	a = m.M
	if k == 0 {
		goto a8
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if uint32(bK) < uint32(bJ) {
		goto a9
	}
	gU = bK
ba:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(gU)
	if uint32(bJ) < uint32(bK) {
		goto bb
	}
	gV = bK
bc:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gV)
	if bF != 0 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if uint32(bM) < uint32(bL) {
		goto bd
	}
	gW = bM
be:
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(gW)
	if uint32(bL) < uint32(bM) {
		goto bf
	}
	gX = bM
bg:
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(gX)
	if bG != 0 {
		goto h
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	if uint32(bO) < uint32(bN) {
		goto bh
	}
	gY = bO
bi:
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(gY)
	if uint32(bN) < uint32(bO) {
		goto bj
	}
	gZ = bO
bk:
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(gZ)
	if bH != 0 {
		goto h
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	if uint32(bQ) < uint32(bP) {
		goto bl
	}
	g0 = bQ
bm:
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(g0)
	if uint32(bP) < uint32(bQ) {
		goto bn
	}
	g1 = bQ
bo:
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(g1)
	if bI != 0 {
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if uint32(bS) < uint32(bR) {
		goto bp
	}
	g2 = bS
bq:
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(g2)
	if uint32(bR) < uint32(bS) {
		goto br
	}
	g3 = bS
bs:
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(g3)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	if uint32(bU) < uint32(bT) {
		goto bt
	}
	g4 = bU
bu:
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(g4)
	if uint32(bT) < uint32(bU) {
		goto bv
	}
	g5 = bU
bw:
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(g5)
h:
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn11584(m, b+56)
	a = m.M
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+29)))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mE&1 == g6 {
		goto G
	}
	o = b + 56
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if mF != 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dJ == 0 {
		goto bx
	}
	bV = 0
	dK = 1
	X = dJ
by:
	if uint32(X) <= uint32(bV) {
		goto bz
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g7 = dL + dK
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g7+-1))))
	g8 = 97
	if uint32(g8) < uint32(bW) {
		goto bA
	}
	dM = g8
bB:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	g9 = 122
	if uint32(bX) < uint32(g9) {
		goto bC
	}
	dN = g9
bD:
	if uint32(dM) <= uint32(dN) {
		goto bE
	}
	he = dL
	an = X
bF:
	hf = 65
	if uint32(hf) < uint32(bW) {
		goto bG
	}
	dP = hf
bH:
	hg = 90
	if uint32(bX) < uint32(hg) {
		goto bI
	}
	dQ = hg
bJ:
	if uint32(dP) <= uint32(dQ) {
		goto bK
	}
	hm = an
bL:
	hn = bV + 1
	if dJ != hn {
		bV = hn
		dK = dK + 2
		X = hm
		goto by
	}
bx:
	Fn11584(m, o)
	a = m.M
	mO = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(mO)
G:
	if mD&1 != 0 {
		goto bM
	}
bN:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	if mP == 0 {
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ho == 0 {
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hq = -1
	mQ = int32(*(*int8)(unsafe.Add(a, uint32(hp+ho<<1+hq))))
	if hq < mQ {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto bO
	}
	qT = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	hs = 1
	iD = qV
bP:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q0
	mW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if mW != 0 {
		Fn12726(m, hp)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = q2
	mX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(mX)
	goto b
l:
	j = dE
	bF = dF
	bG = dG
	ai = dH
	bH = dI
	bI = 0
	goto g
m:
	gS = 0
	dE = dD
	dF = gS
	dG = 1
	dH = 2
	dI = gS
	goto l
d:
	gR = 1
	dC = 0
	j = ah
	bF = gR
	bG = dC
	ai = gR
	bH = dC
	bI = dC
	goto g
H:
	dB = 0
	j = gQ
	bF = dB
	bG = dB
	ai = 4
	bH = dB
	bI = 1
	goto g
I:
	Fn8672(m, 19631636, 43, 20089436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dA = mB + bE*28
	qR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dA)+4)) = qR
	*(*int32)(unsafe.Add(a, uint32(dA))) = 9
	qS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dA)+12)) = qS
	gP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bE + gP
	mC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = mC + gP
	if eQ == 0 {
		goto a
	}
	Fn12726(m, aD)
	a = m.M
	goto a
J:
	Fn8672(m, 19631636, 43, 20089468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	mz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dz = mz + bD*28
	qP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dz)+4)) = qP
	*(*int32)(unsafe.Add(a, uint32(dz))) = 9
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dz)+12)) = qQ
	gO = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bD + gO
	mA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = mA + gO
	if e8 == 0 {
		goto a
	}
	Fn12726(m, aM)
	a = m.M
	goto a
K:
	Fn8672(m, 19631636, 43, 20089484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if lP == 0 {
		goto j
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gr == 0 {
		goto j
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gt = -1
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(gs+gr<<1+gt))))
	if gt < lQ {
		goto j
	}
	ag = fG + 88
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 0 {
		goto bQ
	}
	qw = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qy
	gv = 1
bR:
	qC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qE
	lW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(lW)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	lX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if lX == 0 {
		goto b
	}
	Fn12726(m, gs)
	a = m.M
	goto b
bS:
	qd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = qf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	if dc != 9 {
		goto bT
	}
	f5 = b + 60
	qg = *(*int64)(unsafe.Add(a, uint32(f5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(f5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qh
	k6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+112)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if k8&1 == 0 {
		goto M
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if k9 != 0 {
		goto M
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f6 == 0 {
		goto bU
	}
	df = 4
	bi = 0
bV:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(f7) <= uint32(bi) {
		goto bW
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f8 = la + df
	lb = *(*int32)(unsafe.Add(a, uint32(f8+-4)))
	lc = *(*int32)(unsafe.Add(a, uint32(f8)))
	Fn11587(m, lb, lc, b+144)
	a = m.M
	f9 = bi + 1
	if f6 != f9 {
		df = df + 8
		bi = f9
		goto bV
	}
bU:
	Fn11583(m, b+144)
	a = m.M
	ld = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(ld)
M:
	if k7&1 == 0 {
		goto bX
	}
	Fn12082(m, b+144)
	a = m.M
bX:
	le = *(*int32)(unsafe.Add(a, uint32(c)))
	if le != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ga != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
b0:
	Fn8672(m, 19631636, 43, 20089532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn12081(m, b+144)
	a = m.M
	goto L
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	k4 = m.G0
	y = k4 - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 16779212
	k5 = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(k5)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn11145(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	k3 = m.G0
	bh = k3 - 16
	m.G0 = bh
	*(*int64)(unsafe.Add(a, uint32(bh))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bh+15)
	Fn8594(m, 16780778, bh, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	qb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qc
	bD = cU
	goto o
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	k1 = m.G0
	x = k1 - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 16779262
	k2 = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(k2)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn11145(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	k0 = m.G0
	bg = k0 - 16
	m.G0 = bg
	*(*int64)(unsafe.Add(a, uint32(bg))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bg+15)
	Fn8594(m, 16780778, bg, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qa
	bE = cI
	goto n
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	kY = m.G0
	w = kY - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 16779262
	kZ = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(kZ)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn11145(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	f1 = 255
	bc = eD & f1
	bd = eF & f1
	if uint32(bc) < uint32(bd) {
		goto b8
	}
	f2 = bd
b9:
	if uint32(bd) < uint32(bc) {
		goto ca
	}
	f3 = bd
cb:
	Fn12080(m, b+144, f2, f3)
	a = m.M
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	be = b + 56
	kT = *(*int32)(unsafe.Add(a, uint32(f)))
	if kT != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	de = *(*int32)(unsafe.Add(a, uint32(f)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if de != kU {
		goto cd
	}
	Fn11582(m, f+4)
	a = m.M
cd:
	kV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = kV + de*28
	kW = *(*int32)(unsafe.Add(a, uint32(be)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = kW
	p6 = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = p8
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = de + f4
	kX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = kX + f4
	goto a
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	kR = m.G0
	v = kR - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 16779212
	kS = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(kS)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn11145(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn12080(m, b+144, cD, cD)
	a = m.M
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	ba = b + 56
	kM = *(*int32)(unsafe.Add(a, uint32(e)))
	if kM != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dd != kN {
		goto ch
	}
	Fn11582(m, e+4)
	a = m.M
ch:
	kO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = kO + dd*28
	kP = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = kP
	p1 = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = p3
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dd + f0
	kQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = kQ + f0
	goto a
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	kK = m.G0
	u = kK - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 16779212
	kL = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(kL)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn11145(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if kr == 0 {
		goto cj
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)))
	if ks != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fB != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
cm:
	Fn8672(m, 19631636, 43, 20089516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	e6 = l2 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if jy == 0 {
		goto cn
	}
	Fn12074(m, b+56, l1, e6)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e9 == -1 {
		goto co
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(jz)
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+73)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(jA)
	ph = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pi
	jB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jB
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9
	goto b
aj:
	Fn12073(m, b+56, l1, l2+4)
	a = m.M
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eR == -1 {
		goto cp
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(i5)
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+73)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(i6)
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = o6
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i7
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(eP)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR
	goto b
ai:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if i2 == 0 {
		goto cq
	}
	eL = 1
	aB = 0
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	switch i3 {
	default:
		aa = 3
		i = 19831098
		ap = eL
		aq = aB
		ar = aB
		as = aB
		goto e
	case 1:
		goto cr
	case 2:
		goto cs
	case 3:
		goto ct
	case 4:
		goto cu
	case 5:
		goto cv
	case 6:
		goto cw
	case 7:
		goto cx
	case 8:
		goto cy
	case 9:
		goto cz
	case 10:
		goto cA
	case 11:
		goto cB
	case 12:
		goto cC
	case 13:
		goto cD
	}
ah:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if iR == 0 {
		goto cE
	}
	iS = *(*int32)(unsafe.Add(a, uint32(f)))
	if iS != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ey = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ey != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
cH:
	Fn8672(m, 19631636, 43, 20089388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ep = l2 + 4
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if iH == 0 {
		goto cI
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if iI != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	eq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eq != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
cL:
	Fn8672(m, 19631636, 43, 20089356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eo = af + -1114112
	goto af
cK:
	ew = -1
	ex = eq + ew
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ex
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = iQ + ex*28
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	oJ = *(*int64)(unsafe.Add(a, uint32(aw)+20))
	oK = *(*int64)(unsafe.Add(a, uint32(aw)+12))
	oL = *(*int64)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oJ
	if cE != ew {
		goto ao
	}
	goto cL
cI:
	iK = *(*int32)(unsafe.Add(a, uint32(e)))
	if iK != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if er != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto z
cJ:
	iJ = m.G0
	at = iJ - 16
	m.G0 = at
	*(*int64)(unsafe.Add(a, uint32(at))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(at+15)
	Fn8594(m, 16780778, at, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	es = -1
	et = er + es
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = et
	iM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = iM + et*28
	cC = *(*int32)(unsafe.Add(a, uint32(av)))
	ox = *(*int64)(unsafe.Add(a, uint32(av)+20))
	oy = *(*int64)(unsafe.Add(a, uint32(av)+12))
	oz = *(*int64)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ox
	if cC == es {
		goto z
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = oC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	if cC != 10 {
		goto ci
	}
	eu = b + 60
	oD = *(*int64)(unsafe.Add(a, uint32(eu)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oE
	Fn12072(m, b+56, l1, ep)
	a = m.M
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ev == -1 {
		goto cf
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iN
	oF = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+77))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = oI
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ev
	iO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if iO == 0 {
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12726(m, iP)
	a = m.M
	goto b
cM:
	iL = m.G0
	au = iL - 16
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(au+15)
	Fn8594(m, 16780778, au, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	eJ = -1
	eK = ey + eJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eK
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = i1 + eK*28
	cG = *(*int32)(unsafe.Add(a, uint32(aA)))
	o2 = *(*int64)(unsafe.Add(a, uint32(aA)+20))
	o3 = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	o4 = *(*int64)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o2
	if cG != eJ {
		goto as
	}
	goto cH
cE:
	iU = *(*int32)(unsafe.Add(a, uint32(f)))
	if iU != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ez = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ez != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto B
cF:
	iT = m.G0
	ax = iT - 16
	m.G0 = ax
	*(*int64)(unsafe.Add(a, uint32(ax))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ax+15)
	Fn8594(m, 16780778, ax, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	eA = -1
	eB = ez + eA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eB
	iW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = iW + eB*28
	cF = *(*int32)(unsafe.Add(a, uint32(az)))
	oM = *(*int64)(unsafe.Add(a, uint32(az)+20))
	oN = *(*int64)(unsafe.Add(a, uint32(az)+12))
	oO = *(*int64)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oM
	if cF == eA {
		goto B
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = oR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if cF != 10 {
		goto ce
	}
	eC = b + 60
	oS = *(*int64)(unsafe.Add(a, uint32(eC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oT
	Fn12072(m, b+56, l1, l2)
	a = m.M
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eE == -1 {
		goto cQ
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iX
	oU = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+77))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = oX
	eH = eD
	eI = eE
cR:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(l0))) = eI
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if iZ == 0 {
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12726(m, i0)
	a = m.M
	goto b
cO:
	iV = m.G0
	ay = iV - 16
	m.G0 = ay
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ay+15)
	Fn8594(m, 16780778, ay, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn12072(m, b+56, l1, l2+32)
	a = m.M
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eG == -1 {
		goto b7
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iY
	oY = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+77))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = o1
	eH = eF
	eI = eG
	goto cR
cq:
	eO = 3
	aC = 0
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	switch i4 {
	default:
		j = 19831098
		bF = aC
		bG = aC
		ai = eO
		bH = 1
		bI = aC
		goto g
	case 1:
		goto cS
	case 2:
		goto cT
	case 3:
		goto cU
	case 4:
		goto cV
	case 5:
		goto cW
	case 6:
		goto cX
	case 7:
		goto cY
	case 8:
		goto cZ
	case 9:
		goto c0
	case 10:
		goto c1
	case 11:
		goto c2
	case 12:
		goto c3
	case 13:
		goto c4
	}
cD:
	eN = 0
	aa = 3
	i = 19831156
	ap = eL
	aq = aB
	ar = eN
	as = eN
	goto e
cC:
	hK = 19831148
	goto F
cB:
	aj = 19831146
	goto c
cA:
	eM = 0
	hM = 6
	hN = 19831134
	hO = eM
	hP = eM
	goto E
cz:
	hK = 19831126
	goto F
cy:
	aj = 19831124
	goto c
cx:
	aj = 19831122
	goto c
cw:
	aj = 19831120
	goto c
cv:
	aj = 19831118
	goto c
cu:
	d3 = 19831114
	goto k
ct:
	d3 = 19831110
	goto k
cs:
	aj = 19831108
	goto c
cr:
	d3 = 19831104
	goto k
c4:
	dE = 19831156
	dF = aC
	dG = 0
	dH = eO
	dI = 1
	goto l
c3:
	gQ = 19831148
	goto H
c2:
	ah = 19831146
	goto d
c1:
	cH = 0
	dE = 19831134
	dF = cH
	dG = cH
	dH = 6
	dI = cH
	goto l
c0:
	gQ = 19831126
	goto H
cZ:
	ah = 19831124
	goto d
cY:
	ah = 19831122
	goto d
cX:
	ah = 19831120
	goto d
cW:
	ah = 19831118
	goto d
cV:
	dD = 19831114
	goto m
cU:
	dD = 19831110
	goto m
cT:
	ah = 19831108
	goto d
cS:
	dD = 19831104
	goto m
cp:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if i8 != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	eS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eS == 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		goto I
	}
	eT = -1
	cI = eS + eT
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cI
	ja = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = ja + cI*28
	cJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	o7 = *(*int64)(unsafe.Add(a, uint32(aF)+20))
	o8 = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	o9 = *(*int64)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o7
	if cJ == eT {
		goto I
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	if cJ != 9 {
		goto b6
	}
	eU = b + 60
	pd = *(*int64)(unsafe.Add(a, uint32(eU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(eU)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pe
	if s == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG != s {
		goto p
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aH = jb
	aI = aD
	eV = s
c6:
	jc = *(*int32)(unsafe.Add(a, uint32(aH)))
	jd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if jc != jd {
		goto p
	}
	eW = 4
	je = *(*int32)(unsafe.Add(a, uint32(aH+eW)))
	jf = *(*int32)(unsafe.Add(a, uint32(aI+eW)))
	if je != jf {
		goto p
	}
	eX = 8
	eY = eV + -1
	if eY == 0 {
		goto O
	}
	aH = aH + eX
	aI = aI + eX
	eV = eY
	goto c6
c5:
	i9 = m.G0
	aE = i9 - 16
	m.G0 = aE
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aE+15)
	Fn8594(m, 16780778, aE, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eZ = s << 3
	jg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(s) <= uint32(jg-aG) {
		cO = aG
		goto P
	}
	aJ = b + 96
	jh = m.G0
	N = jh - 16
	m.G0 = N
	cK = s + aG
	if uint32(s) <= uint32(cK) {
		goto c7
	}
	e0 = 0
	Fn8633(m, e0, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if eZ == 0 {
		goto c8
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, jo+cO<<3, aD, eZ)
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO + s
	Fn11583(m, b+96)
	a = m.M
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if jp != 0 {
		goto c9
	}
	e3 = 0
da:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(e3)
	jq = *(*int32)(unsafe.Add(a, uint32(h)))
	pf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pg
	if jq != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cP != jr {
		bE = cP
		goto n
	}
	aK = 4
	aL = h + aK
	js = m.G0
	O = js - 16
	m.G0 = O
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	jt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	e5 = e4 << 1
	if uint32(aK) < uint32(e5) {
		goto db
	}
	cQ = aK
dc:
	Fn12063(m, O+aK, e4, jt, cQ, 4, 28)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ju != 1 {
		goto dd
	}
	jv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, jv, jw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cO = jn
	goto P
c7:
	cL = 4
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e2 = e1 << 1
	if uint32(cK) < uint32(e2) {
		goto df
	}
	cM = cK
dg:
	if uint32(cM) < uint32(cL) {
		goto dh
	}
	cN = cM
di:
	Fn12063(m, N+cL, e1, ji, cN, 4, 8)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jj != 1 {
		goto dj
	}
	jk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, jk, jl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cM = e2
	goto dg
dh:
	cN = cL
	goto di
dj:
	jm = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cN
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = jm
	m.G0 = N + 16
	goto de
c9:
	e3 = eP
	goto da
dk:
	bE = cP
	goto n
db:
	cQ = e5
	goto dc
dd:
	jx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cQ
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = jx
	m.G0 = O + 16
	goto dk
co:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if j1 != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	fn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fn != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto J
cn:
	Fn12075(m, b+56, l1, e6)
	a = m.M
	pj = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pk
	fa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fa != -1 {
		jC = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jC
		pl = *(*int64)(unsafe.Add(a, uint32(b)+84))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pl
		pm = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = pm
		pn = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = pn
		po = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = po
		*(*int32)(unsafe.Add(a, uint32(l0))) = fa
		goto b
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pq
	ak = b + 56
	jD = *(*int32)(unsafe.Add(a, uint32(g)))
	if jD != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	fb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fb != 0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = -1
dp:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if jG == -1 {
		goto dq
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jH
	pu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pw
	fd = b + 128
	aO = b + 96
	jI = m.G0
	aP = jI - 16
	m.G0 = aP
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if jJ == 10 {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(aO)
	Fn8594(m, 16779212, aP+8, 19779300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn9144(m, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fc
	jE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = jE + fc*28
	pr = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = pt
	jF = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = jF
	goto dp
dq:
	Fn8672(m, 19631636, 43, 20089452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	p = b + 128
	cR = b + 144
	P = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if P == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aQ != P {
		goto r
	}
	jK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = jK
	ff = P
	aS = fe
dt:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if jL != jM {
		goto r
	}
	fg = 1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aR+fg))))
	fh = 255
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(aS+fg))))
	if jN&fh != jO&fh {
		goto r
	}
	fi = 2
	fj = ff + -1
	if fj == 0 {
		goto q
	}
	aR = aR + fi
	ff = fj
	aS = aS + fi
	goto dt
dr:
	px = *(*int64)(unsafe.Add(a, uint32(aO)+12))
	*(*int64)(unsafe.Add(a, uint32(fd)+8)) = px
	py = *(*int64)(unsafe.Add(a, uint32(aO)+4))
	*(*int64)(unsafe.Add(a, uint32(fd))) = py
	m.G0 = aP + 16
	goto ds
du:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = pA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	aT = b + 56
	jU = *(*int32)(unsafe.Add(a, uint32(g)))
	if jU != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	cT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cT != jV {
		goto dw
	}
	Fn11582(m, g+4)
	a = m.M
dw:
	jW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = jW + cT*28
	jX = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = jX
	pB = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = pD
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cT + fm
	jY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jY + fm
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jZ == 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12726(m, j0)
	a = m.M
	goto a
q:
	goto du
r:
	fk = P << 1
	jP = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(P) <= uint32(jP-aQ) {
		cS = aQ
		goto dx
	}
	Fn11500(m, p, aQ, P, 1, 2)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cS = jQ
dx:
	if fk == 0 {
		goto dy
	}
	jR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	base.MemoryCopy(m, jR+cS<<1, fe, fk)
dy:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cS + P
	Fn11584(m, p)
	a = m.M
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+12)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if jT != 0 {
		goto dz
	}
	fl = 0
dA:
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(fl)
	goto q
dz:
	fl = jS
	goto dA
dv:
	Fn9144(m, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	fo = -1
	cU = fn + fo
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cU
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = j3 + cU*28
	cV = *(*int32)(unsafe.Add(a, uint32(aW)))
	pE = *(*int64)(unsafe.Add(a, uint32(aW)+20))
	pF = *(*int64)(unsafe.Add(a, uint32(aW)+12))
	pG = *(*int64)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pE
	if cV == fo {
		goto J
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if cV != 9 {
		goto b4
	}
	fp = b + 60
	pK = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pL
	if t == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX != t {
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fq = t
	aY = j4
	aZ = aM
dB:
	j5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if j5 != j6 {
		goto s
	}
	fr = 4
	j7 = *(*int32)(unsafe.Add(a, uint32(aY+fr)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ+fr)))
	if j7 != j8 {
		goto s
	}
	fs = 8
	ft = fq + -1
	if ft == 0 {
		goto N
	}
	fq = ft
	aY = aY + fs
	aZ = aZ + fs
	goto dB
dl:
	j2 = m.G0
	aV = j2 - 16
	m.G0 = aV
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aV+15)
	Fn8594(m, 16780778, aV, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fu = t << 3
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(t) <= uint32(j9-aX) {
		c0 = aX
		goto Q
	}
	a0 = b + 96
	ka = m.G0
	Q = ka - 16
	m.G0 = Q
	cW = t + aX
	if uint32(t) <= uint32(cW) {
		goto dC
	}
	fv = 0
	Fn8633(m, fv, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if fu == 0 {
		goto dD
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, kh+c0<<3, aM, fu)
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0 + t
	Fn11583(m, b+96)
	a = m.M
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ki != 0 {
		goto dE
	}
	fy = 0
dF:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(fy)
	kj = *(*int32)(unsafe.Add(a, uint32(g)))
	pM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pN
	if kj != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c1 != kk {
		bD = c1
		goto o
	}
	a1 = 4
	a2 = g + a1
	kl = m.G0
	R = kl - 16
	m.G0 = R
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	km = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fA = fz << 1
	if uint32(a1) < uint32(fA) {
		goto dG
	}
	c2 = a1
dH:
	Fn12063(m, R+a1, fz, km, c2, 4, 28)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if kn != 1 {
		goto dI
	}
	ko = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, ko, kp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c0 = kg
	goto Q
dC:
	cX = 4
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	kb = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fx = fw << 1
	if uint32(cW) < uint32(fx) {
		goto dK
	}
	cY = cW
dL:
	if uint32(cY) < uint32(cX) {
		goto dM
	}
	cZ = cY
dN:
	Fn12063(m, Q+cX, fw, kb, cZ, 4, 8)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if kc != 1 {
		goto dO
	}
	kd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, kd, ke)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	cY = fx
	goto dL
dM:
	cZ = cX
	goto dN
dO:
	kf = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = kf
	m.G0 = Q + 16
	goto dJ
dE:
	fy = e7
	goto dF
dP:
	bD = c1
	goto o
dG:
	c2 = fA
	goto dH
dI:
	kq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = c2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = kq
	m.G0 = R + 16
	goto dP
cl:
	fY = -1
	fZ = fB + fY
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fZ
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = kJ + fZ*28
	dc = *(*int32)(unsafe.Add(a, uint32(a9)))
	pW = *(*int64)(unsafe.Add(a, uint32(a9)+20))
	pX = *(*int64)(unsafe.Add(a, uint32(a9)+12))
	pY = *(*int64)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pW
	if dc != fY {
		goto bS
	}
	goto cm
cj:
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	if ku != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	fC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fC != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto K
ck:
	kt = m.G0
	a3 = kt - 16
	m.G0 = a3
	*(*int64)(unsafe.Add(a, uint32(a3))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(a3+15)
	Fn8594(m, 16780778, a3, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	fD = -1
	fE = fC + fD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fE
	kw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = kw + fE*28
	c3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	pO = *(*int64)(unsafe.Add(a, uint32(a5)+20))
	pP = *(*int64)(unsafe.Add(a, uint32(a5)+12))
	pQ = *(*int64)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pO
	if c3 == fD {
		goto K
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	if c3 != 10 {
		goto b2
	}
	fF = b + 60
	pU = *(*int64)(unsafe.Add(a, uint32(fF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(fF)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pV
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+112)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ky&1 == 0 {
		goto R
	}
	n = b + 144
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if kz != 0 {
		goto R
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c4 == 0 {
		goto dS
	}
	a6 = 0
	c5 = 1
	S = c4
dT:
	if uint32(S) <= uint32(a6) {
		goto dU
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fH = c6 + c5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+-1))))
	fI = 97
	if uint32(fI) < uint32(a7) {
		goto dV
	}
	c7 = fI
dW:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	fJ = 122
	if uint32(a8) < uint32(fJ) {
		goto dX
	}
	c8 = fJ
dY:
	if uint32(c7) <= uint32(c8) {
		goto dZ
	}
	fO = c6
	al = S
d0:
	fP = 65
	if uint32(fP) < uint32(a7) {
		goto d1
	}
	da = fP
d2:
	fQ = 90
	if uint32(a8) < uint32(fQ) {
		goto d3
	}
	db = fQ
d4:
	if uint32(da) <= uint32(db) {
		goto d5
	}
	fW = al
d6:
	fX = a6 + 1
	if c4 != fX {
		a6 = fX
		c5 = c5 + 2
		S = fW
		goto dT
	}
dS:
	Fn11584(m, n)
	a = m.M
	kI = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(kI)
R:
	if kx&1 != 0 {
		goto b1
	}
	goto L
dQ:
	kv = m.G0
	a4 = kv - 16
	m.G0 = a4
	*(*int64)(unsafe.Add(a, uint32(a4))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(a4+15)
	Fn8594(m, 16780778, a4, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn8611(m, a6, S, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	fK = -32
	kA = c8 + fK
	kB = c7 + fK
	kC = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != kC {
		c9 = c6
		goto d7
	}
	Fn11922(m, n)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c9 = kD
d7:
	fL = 1
	fM = S + fL
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fM
	fN = c9 + S<<(uint(fL)%32)
	*(*uint8)(unsafe.Add(a, uint32(fN)+1)) = uint8(kA)
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(kB)
	fO = c9
	al = fM
	goto d0
dV:
	c7 = a7
	goto dW
dX:
	c8 = a8
	goto dY
d5:
	fR = 32
	kE = db + fR
	kF = da + fR
	kG = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != kG {
		fS = fO
		goto d8
	}
	Fn11922(m, n)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fS = kH
d8:
	fT = 1
	fU = al + fT
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fU
	fV = fS + al<<(uint(fT)%32)
	*(*uint8)(unsafe.Add(a, uint32(fV)+1)) = uint8(kE)
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(kF)
	fW = fU
	goto d6
d1:
	da = a7
	goto d2
d3:
	db = a8
	goto d4
cg:
	Fn9144(m, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	f2 = bc
	goto b9
ca:
	f3 = bc
	goto cb
cc:
	Fn9144(m, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = lL + bs*28
	qu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dp)+4)) = qu
	*(*int32)(unsafe.Add(a, uint32(dp))) = 9
	qv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dp)+12)) = qv
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs + gq
	lM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = lM + gq
	lN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if lN == 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12726(m, lO)
	a = m.M
	goto a
d9:
	lK = m.G0
	br = lK - 16
	m.G0 = br
	*(*int64)(unsafe.Add(a, uint32(br))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(br+15)
	Fn8594(m, 16780778, br, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	qs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qt
	bs = dg
	goto t
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	lI = m.G0
	C = lI - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 16779262
	lJ = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+28)) = uint16(lJ)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 12
	Fn11145(m, C+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	lH = m.G0
	B = lH - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bi
	iC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = iC | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = iC | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	lF = m.G0
	A = lF - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 16779262
	lG = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+28)) = uint16(lG)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = A + 12
	Fn11145(m, A+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	gb = -1
	dg = ga + gb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dg
	lg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = lg + dg*28
	dh = *(*int32)(unsafe.Add(a, uint32(bk)))
	qi = *(*int64)(unsafe.Add(a, uint32(bk)+20))
	qj = *(*int64)(unsafe.Add(a, uint32(bk)+12))
	qk = *(*int64)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qi
	if dh == gb {
		goto b0
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = qn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if dh != 9 {
		goto ea
	}
	gc = b + 60
	qo = *(*int64)(unsafe.Add(a, uint32(gc)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(gc)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qp
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto S
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl != z {
		goto u
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = gd
	bn = lh
	ge = z
eb:
	li = *(*int32)(unsafe.Add(a, uint32(bn)))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if li != lj {
		goto u
	}
	gf = 4
	lk = *(*int32)(unsafe.Add(a, uint32(bn+gf)))
	ll = *(*int32)(unsafe.Add(a, uint32(bm+gf)))
	if lk != ll {
		goto u
	}
	gg = 8
	gh = ge + -1
	if gh == 0 {
		goto S
	}
	bm = bm + gg
	bn = bn + gg
	ge = gh
	goto eb
bY:
	lf = m.G0
	bj = lf - 16
	m.G0 = bj
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bj+15)
	Fn8594(m, 16780778, bj, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gi = z << 3
	lm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(z) <= uint32(lm-bl) {
		dm = bl
		goto T
	}
	bo = b + 96
	ln = m.G0
	T = ln - 16
	m.G0 = T
	di = z + bl
	if uint32(z) <= uint32(di) {
		goto ec
	}
	gj = 0
	Fn8633(m, gj, gj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if gi == 0 {
		goto ed
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, lu+dm<<3, gd, gi)
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm + z
	Fn11583(m, b+96)
	a = m.M
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if lw != 0 {
		goto ee
	}
	gm = 0
ef:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(gm)
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	qq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qr
	if lx != 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dn != ly {
		bs = dn
		goto t
	}
	bp = 4
	bq = c + bp
	lz = m.G0
	U = lz - 16
	m.G0 = U
	gn = *(*int32)(unsafe.Add(a, uint32(bq)))
	lA = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	gp = gn << 1
	if uint32(bp) < uint32(gp) {
		goto eg
	}
	do = bp
eh:
	Fn12063(m, U+bp, gn, lA, do, 4, 28)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if lB != 1 {
		goto ei
	}
	lC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn8633(m, lC, lD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dm = lt
	goto T
ec:
	dj = 4
	gk = *(*int32)(unsafe.Add(a, uint32(bo)))
	lo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gl = gk << 1
	if uint32(di) < uint32(gl) {
		goto ek
	}
	dk = di
el:
	if uint32(dk) < uint32(dj) {
		goto em
	}
	dl = dk
en:
	Fn12063(m, T+dj, gk, lo, dl, 4, 8)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if lp != 1 {
		goto eo
	}
	lq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, lq, lr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	dk = gl
	goto el
em:
	dl = dj
	goto en
eo:
	ls = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ls
	m.G0 = T + 16
	goto ej
ee:
	gm = lv
	goto ef
ep:
	bs = dn
	goto t
eg:
	do = gp
	goto eh
ei:
	lE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(bq))) = do
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = lE
	m.G0 = U + 16
	goto ep
U:
	Fn8672(m, 19631636, 43, 20089500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	my = m.G0
	bC = my - 16
	m.G0 = bC
	*(*int64)(unsafe.Add(a, uint32(bC))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bC+15)
	Fn8594(m, 16780778, bC, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	mw = m.G0
	E = mw - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 16779212
	mx = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(mx)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn11145(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	mv = m.G0
	bB = mv - 16
	m.G0 = bB
	*(*int64)(unsafe.Add(a, uint32(bB))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bB+15)
	Fn8594(m, 16780778, bB, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn8571(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	lY = *(*int32)(unsafe.Add(a, uint32(c)))
	if lY != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gw != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto U
bQ:
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = m.G0
	am = lS - 16
	m.G0 = am
	if 1 <= uint32(q) {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	lT = Fn12730(m, am+12, 4, q)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if lT != 0 {
		goto ew
	}
	gu = lU
ex:
	bt = gu
ey:
	m.G0 = am + 16
	if bt == 0 {
		goto et
	}
	if q == 0 {
		goto ez
	}
	base.MemoryCopy(m, bt, lR, q)
ez:
	qz = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qB
	if q == -1 {
		goto j
	}
	gv = bt
	goto bR
ev:
	lV = Fn12722(m, q)
	a = m.M
	bt = lV
	goto ey
ew:
	gu = 0
	goto ex
eu:
	gx = -1
	gy = gw + gx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gy
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = lZ + gy*28
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	qF = *(*int64)(unsafe.Add(a, uint32(bu)+20))
	qG = *(*int64)(unsafe.Add(a, uint32(bu)+12))
	qH = *(*int64)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qF
	if dq == gx {
		goto U
	}
	qI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = qK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	if dq != 10 {
		goto er
	}
	gz = b + 60
	qL = *(*int64)(unsafe.Add(a, uint32(gz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(gz)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qM
	D = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if D == 0 {
		goto V
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bv != D {
		goto v
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bw = gA
	bx = l3
	gB = D
eA:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if l4 != l5 {
		goto v
	}
	gC = 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+gC))))
	gD = 255
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+gC))))
	if l6&gD != l7&gD {
		goto v
	}
	gE = 2
	gF = gB + -1
	if gF != 0 {
		bw = bw + gE
		bx = bx + gE
		gB = gF
		goto eA
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dw != mk {
		goto W
	}
	bz = 4
	bA = c + bz
	ml = m.G0
	W = ml - 16
	m.G0 = W
	gL = *(*int32)(unsafe.Add(a, uint32(bA)))
	mm = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gM = gL << 1
	if uint32(bz) < uint32(gM) {
		goto eB
	}
	dx = bz
eC:
	Fn12063(m, W+bz, gL, mm, dx, 4, 28)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if mn != 1 {
		goto eD
	}
	mo = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, mo, mp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gG = D << 1
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(D) <= uint32(l8-bv) {
		dv = bv
		goto X
	}
	by = b + 160
	l9 = m.G0
	V = l9 - 16
	m.G0 = V
	dr = D + bv
	if uint32(D) <= uint32(dr) {
		goto eE
	}
	gH = 0
	Fn8633(m, gH, gH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if gG == 0 {
		goto eF
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	base.MemoryCopy(m, mg+dv<<1, gA, gG)
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv + D
	Fn11584(m, b+160)
	a = m.M
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if mi != 0 {
		goto eG
	}
	gK = 0
eH:
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(gK)
	mj = *(*int32)(unsafe.Add(a, uint32(c)))
	if mj != 0 {
		goto eq
	}
	goto V
eI:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dv = mf
	goto X
eE:
	ds = 4
	gI = *(*int32)(unsafe.Add(a, uint32(by)))
	ma = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gJ = gI << 1
	if uint32(dr) < uint32(gJ) {
		goto eJ
	}
	dt = dr
eK:
	if uint32(dt) < uint32(ds) {
		goto eL
	}
	du = dt
eM:
	Fn12063(m, V+ds, gI, ma, du, 1, 2)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if mb != 1 {
		goto eN
	}
	mc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	md = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn8633(m, mc, md)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	dt = gJ
	goto eK
eL:
	du = ds
	goto eM
eN:
	me = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(by))) = du
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = me
	m.G0 = V + 16
	goto eI
eG:
	gK = mh
	goto eH
W:
	mr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = mr + dw*28
	qN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(dy)+4)) = qN
	*(*int32)(unsafe.Add(a, uint32(dy))) = 10
	qO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(dy)+12)) = qO
	gN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw + gN
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ms + gN
	mt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if mt == 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12726(m, mu)
	a = m.M
	goto a
eB:
	dx = gM
	goto eC
eD:
	mq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = mq
	m.G0 = W + 16
	goto W
bM:
	Fn12081(m, b+56)
	a = m.M
	goto bN
a8:
	Fn8571(m, 1, gT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	gU = bJ
	goto ba
bb:
	gV = bJ
	goto bc
bd:
	gW = bL
	goto be
bf:
	gX = bL
	goto bg
bh:
	gY = bN
	goto bi
bj:
	gZ = bN
	goto bk
bl:
	g0 = bP
	goto bm
bn:
	g1 = bP
	goto bo
bp:
	g2 = bR
	goto bq
br:
	g3 = bR
	goto bs
bt:
	g4 = bT
	goto bu
bv:
	g5 = bT
	goto bw
bz:
	Fn8611(m, bV, X, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	ha = -32
	mG = dN + ha
	mH = dM + ha
	mI = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != mI {
		dO = dL
		goto eO
	}
	Fn11922(m, o)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dO = mJ
eO:
	hb = 1
	hc = X + hb
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hc
	hd = dO + X<<(uint(hb)%32)
	*(*uint8)(unsafe.Add(a, uint32(hd)+1)) = uint8(mG)
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(mH)
	he = dO
	an = hc
	goto bF
bA:
	dM = bW
	goto bB
bC:
	dN = bX
	goto bD
bK:
	hh = 32
	mK = dQ + hh
	mL = dP + hh
	mM = *(*int32)(unsafe.Add(a, uint32(o)))
	if an != mM {
		hi = he
		goto eP
	}
	Fn11922(m, o)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hi = mN
eP:
	hj = 1
	hk = an + hj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hk
	hl = hi + an<<(uint(hj)%32)
	*(*uint8)(unsafe.Add(a, uint32(hl)+1)) = uint8(mK)
	*(*uint8)(unsafe.Add(a, uint32(hl))) = uint8(mL)
	hm = hk
	goto bL
bG:
	dP = bW
	goto bH
bI:
	dQ = bX
	goto bJ
Y:
	Fn8672(m, 19631636, 43, 20089404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	nt = m.G0
	b7 = nt - 16
	m.G0 = b7
	*(*int64)(unsafe.Add(a, uint32(b7))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(b7+15)
	Fn8594(m, 16780778, b7, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	nr = m.G0
	G = nr - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 16779212
	ns = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+28)) = uint16(ns)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = G + 12
	Fn11145(m, G+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	nq = m.G0
	b6 = nq - 16
	m.G0 = b6
	*(*int64)(unsafe.Add(a, uint32(b6))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(b6+15)
	Fn8594(m, 16780778, b6, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	Fn8571(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	mY = *(*int32)(unsafe.Add(a, uint32(d)))
	if mY != 0 {
		goto eS
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ht = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ht != 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto Y
bO:
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mS = m.G0
	ao = mS - 16
	m.G0 = ao
	if 1 <= uint32(r) {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 0
	mT = Fn12730(m, ao+12, 4, r)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if mT != 0 {
		goto eW
	}
	hr = mU
eX:
	bY = hr
eY:
	m.G0 = ao + 16
	if bY == 0 {
		goto eT
	}
	if r == 0 {
		goto eZ
	}
	base.MemoryCopy(m, bY, mR, r)
eZ:
	qW = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qX
	if r == -1 {
		goto i
	}
	qY = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	hs = bY
	iD = qY
	goto bP
eV:
	mV = Fn12722(m, r)
	a = m.M
	bY = mV
	goto eY
eW:
	hr = 0
	goto eX
eU:
	hu = -1
	hv = ht + hu
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hv
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = m0 + hv*28
	dS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	q3 = *(*int64)(unsafe.Add(a, uint32(bZ)+20))
	q4 = *(*int64)(unsafe.Add(a, uint32(bZ)+12))
	q5 = *(*int64)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q3
	if dS == hu {
		goto Y
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = q8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	if dS != 10 {
		goto eR
	}
	hw = b + 60
	q9 = *(*int64)(unsafe.Add(a, uint32(hw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(hw)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ra
	F = base.I32_wrap_i64(iE)
	if F == 0 {
		goto Z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b0 != F {
		goto w
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hx = F
	b1 = m1
	b2 = dR
e0:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if m2 != m3 {
		goto w
	}
	hy = 1
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+hy))))
	hz = 255
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+hy))))
	if m4&hz != m5&hz {
		goto w
	}
	hA = 2
	hB = hx + -1
	if hB != 0 {
		hx = hB
		b1 = b1 + hA
		b2 = b2 + hA
		goto e0
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dY != nh {
		goto aa
	}
	b4 = 4
	b5 = d + b4
	ni = m.G0
	Z = ni - 16
	m.G0 = Z
	hH = *(*int32)(unsafe.Add(a, uint32(b5)))
	nj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hI = hH << 1
	if uint32(b4) < uint32(hI) {
		goto e1
	}
	dZ = b4
e2:
	Fn12063(m, Z+b4, hH, nj, dZ, 4, 28)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if nk != 1 {
		goto e3
	}
	nl = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nm = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn8633(m, nl, nm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hC = F << 1
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(F) <= uint32(m6-b0) {
		dX = b0
		goto ab
	}
	b3 = b + 40
	m7 = m.G0
	Y = m7 - 16
	m.G0 = Y
	dT = F + b0
	if uint32(F) <= uint32(dT) {
		goto e4
	}
	hD = 0
	Fn8633(m, hD, hD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if hC == 0 {
		goto e5
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, ne+dX<<1, dR, hC)
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dX + F
	Fn11584(m, b+40)
	a = m.M
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if nf != 0 {
		goto e6
	}
	hG = 0
e7:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hG)
	ng = *(*int32)(unsafe.Add(a, uint32(d)))
	if ng != 0 {
		goto eQ
	}
	goto Z
e8:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dX = nd
	goto ab
e4:
	dU = 4
	hE = *(*int32)(unsafe.Add(a, uint32(b3)))
	m8 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	hF = hE << 1
	if uint32(dT) < uint32(hF) {
		goto e9
	}
	dV = dT
fa:
	if uint32(dV) < uint32(dU) {
		goto fb
	}
	dW = dV
fc:
	Fn12063(m, Y+dU, hE, m8, dW, 1, 2)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if m9 != 1 {
		goto fd
	}
	na = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, na, nb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	dV = hF
	goto fa
fb:
	dW = dU
	goto fc
fd:
	nc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dW
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = nc
	m.G0 = Y + 16
	goto e8
e6:
	hG = base.I32_wrap_i64(int64(uint64(iE) >> 32))
	goto e7
aa:
	no = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = no + dY*28
	rb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d0)+4)) = rb
	*(*int32)(unsafe.Add(a, uint32(d0))) = 10
	rc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d0)+12)) = rc
	hJ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dY + hJ
	np = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = np + hJ
	if mZ == 0 {
		goto a
	}
	Fn12726(m, dR)
	a = m.M
	goto a
e1:
	dZ = hI
	goto e2
e3:
	nn = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = nn
	m.G0 = Z + 16
	goto aa
x:
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eh = n5 + cu*28
	rp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(eh)+4)) = rp
	*(*int32)(unsafe.Add(a, uint32(eh))) = 9
	rq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(eh)+12)) = rq
	iq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu + iq
	n6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n6 + iq
	if nB == 0 {
		goto a
	}
	Fn12726(m, d7)
	a = m.M
	goto a
fe:
	n4 = m.G0
	ct = n4 - 16
	m.G0 = ct
	*(*int64)(unsafe.Add(a, uint32(ct))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ct+15)
	Fn8594(m, 16780778, ct, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	rn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ro
	cu = d8
	goto x
ff:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	n2 = m.G0
	J = n2 - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 16779262
	n3 = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+28)) = uint16(n3)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = J + 12
	Fn11145(m, J+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	n1 = m.G0
	I = n1 - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h6
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ck
	iF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = iF | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = iF | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8571(m, 4, hR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	hS = b8
	goto aE
aF:
	hT = b8
	goto aG
aH:
	hU = ca
	goto aI
aJ:
	hV = ca
	goto aK
aL:
	hW = cc
	goto aM
aN:
	hX = cc
	goto aO
aP:
	hY = ce
	goto aQ
aR:
	hZ = ce
	goto aS
aT:
	h0 = cg
	goto aU
aV:
	h1 = cg
	goto aW
aX:
	h2 = ci
	goto aY
aZ:
	h3 = ci
	goto a0
a6:
	ic = -1
	d8 = ib + ic
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d8
	nD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cm = nD + d8*28
	d9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	rd = *(*int64)(unsafe.Add(a, uint32(cm)+20))
	re = *(*int64)(unsafe.Add(a, uint32(cm)+12))
	rf = *(*int64)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rd
	if d9 == ic {
		goto a7
	}
	rg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	if d9 != 9 {
		goto ff
	}
	id = b + 60
	rj = *(*int64)(unsafe.Add(a, uint32(id)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(id)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rk
	if H == 0 {
		goto ac
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != H {
		goto y
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ie = H
	co = nE
	cp = d7
fg:
	nF = *(*int32)(unsafe.Add(a, uint32(co)))
	nG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if nF != nG {
		goto y
	}
	ig = 4
	nH = *(*int32)(unsafe.Add(a, uint32(co+ig)))
	nI = *(*int32)(unsafe.Add(a, uint32(cp+ig)))
	if nH != nI {
		goto y
	}
	ih = 8
	ii = ie + -1
	if ii == 0 {
		goto ac
	}
	ie = ii
	co = co + ih
	cp = cp + ih
	goto fg
a5:
	nC = m.G0
	cl = nC - 16
	m.G0 = cl
	*(*int64)(unsafe.Add(a, uint32(cl))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cl+15)
	Fn8594(m, 16780778, cl, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ij = H << 3
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(H) <= uint32(nJ-cn) {
		ee = cn
		goto ad
	}
	cq = b + 96
	nK = m.G0
	ab = nK - 16
	m.G0 = ab
	ea = H + cn
	if uint32(H) <= uint32(ea) {
		goto fh
	}
	ik = 0
	Fn8633(m, ik, ik)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if ij == 0 {
		goto fi
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, nR+ee<<3, d7, ij)
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ee + H
	Fn11583(m, b+96)
	a = m.M
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if nS != 0 {
		goto fj
	}
	in = 0
fk:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(in)
	nT = *(*int32)(unsafe.Add(a, uint32(d)))
	rl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rm
	if nT != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ef != nU {
		cu = ef
		goto x
	}
	cr = 4
	cs = d + cr
	nV = m.G0
	ac = nV - 16
	m.G0 = ac
	io = *(*int32)(unsafe.Add(a, uint32(cs)))
	nW = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ip = io << 1
	if uint32(cr) < uint32(ip) {
		goto fl
	}
	eg = cr
fm:
	Fn12063(m, ac+cr, io, nW, eg, 4, 28)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if nX != 1 {
		goto fn
	}
	nY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn8633(m, nY, nZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = nQ
	goto ad
fh:
	eb = 4
	il = *(*int32)(unsafe.Add(a, uint32(cq)))
	nL = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	im = il << 1
	if uint32(ea) < uint32(im) {
		goto fp
	}
	ec = ea
fq:
	if uint32(ec) < uint32(eb) {
		goto fr
	}
	ed = ec
fs:
	Fn12063(m, ab+eb, il, nL, ed, 4, 8)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if nM != 1 {
		goto ft
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn8633(m, nN, nO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	ec = im
	goto fq
fr:
	ed = eb
	goto fs
ft:
	nP = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ed
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = nP
	m.G0 = ab + 16
	goto fo
fj:
	in = ia
	goto fk
fu:
	cu = ef
	goto x
fl:
	eg = ip
	goto fm
fn:
	n0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(cs))) = eg
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = n0
	m.G0 = ac + 16
	goto fu
ay:
	oj = m.G0
	cy = oj - 16
	m.G0 = cy
	*(*int64)(unsafe.Add(a, uint32(cy))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(cy+15)
	Fn8594(m, 16780778, cy, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(b+56)
	oh = m.G0
	K = oh - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 16779262
	oi = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+28)) = uint16(oi)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = K + 12
	Fn11145(m, K+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	is = af
	goto av
aw:
	it = af
	goto ax
C:
	of = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ek = of + ei*28
	rw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ek)+4)) = rw
	*(*int32)(unsafe.Add(a, uint32(ek))) = 9
	rx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(ek)+12)) = rx
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ei + iw
	og = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = og + iw
	goto a
az:
	ej = iv
	goto aA
aB:
	oe = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ej
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = oe
	m.G0 = ad + 16
	goto C
A:
	os = *(*int32)(unsafe.Add(a, uint32(e)+8))
	en = os + el*28
	rD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(en)+4)) = rD
	*(*int32)(unsafe.Add(a, uint32(en))) = 9
	rE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(en)+12)) = rE
	iB = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = el + iB
	ot = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ot + iB
	goto a
ap:
	em = iA
	goto aq
ar:
	or = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(cA))) = em
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = or
	m.G0 = ae + 16
	goto A
}
func Fn11716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bL, jL, b6, cX, eO, eP, jM, eQ, jN, jO, eR, jP, jQ, jR, eS, eT int32
	var eU, cY, eV, eW, jS, jT, jU, B, b, eX, Z, e, b7, cZ, c, b8 int32
	var b9, bM, ca, cb, l, c0, f, eY, eZ, c1, jV, jW, aW, c2, e0, jX int32
	var e1, c3, jY, jZ, j0, j1, j2, e2, e3, c4, H, e4, C, aX, e5, e6 int32
	var j3, e7, bN, j4, e8, I, cc, j5, e9, cd, bO, j6, j7, j8, fa, j9 int32
	var ka, fb, kb, aa, kc, kd, ab, bA, ke, bB, c5, aY, kf, ac, j, kg int32
	var kh, ki, ad, kj, kk, kl, ae, km, kn, fc, ko, kp, kq, kr, ks, af int32
	var kt, fd, ku, kv, kw, kx, ky, ag, kz, kA, kB, fe, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, ff, kL, kM, kN, kO, kP, kQ, kR, kS, D, c6 int32
	var R, bP, ce, c7, fg, fh, kT, kU, c8, fi, fj, kV, fk, kW, kX, kY int32
	var fl, kZ, aZ, k0, k1, k2, ah, k3, k4, k5, ai, k6, fm, c9, fn, fo int32
	var cf, da, k7, db, k8, a0, dc, fp, dd, fq, k9, fr, de, df, la, lb int32
	var lc, ld, le, bQ, fs, ft, fu, dg, fv, fw, cg, fx, dh, lf, fy, fz int32
	var ch, bR, J, fA, fB, lg, ci, lh, li, di, lj, fC, fD, lk, ll, dj int32
	var lm, ln, a1, dk, fE, lo, fF, dl, lp, lq, lr, ls, lt, fG, fH, lu int32
	var aj, fI, lv, ak, lw, cj, lx, p, ly, al, lz, am, lA, an, lB, ao int32
	var h, fJ, fK, fL, lC, ap, lD, aq, lE, lF, fM, ar, bC, d, fN, fO int32
	var fP, y, bD, x, ck, bE, fQ, cl, lG, S, lH, lI, as, fR, dm, lJ int32
	var fS, bF, lK, a2, a3, a4, cm, lL, q, lM, lN, lO, dn, bS, lP, fT int32
	var lQ, bG, lR, a5, a6, a7, lS, lT, do, lU, lV, a8, dp, fU, lW, fV int32
	var dq, lX, lY, lZ, l5, l6, fW, fX, dr, fY, ds, fZ, f0, f1, l7, dt int32
	var a9, l8, l9, f2, K, cn, ma, f3, co, bT, mb, mc, md, f4, me, mf int32
	var f5, mg, T, mh, mi, at, bH, mj, ba, du, bb, mk, k, ml, mm, mn int32
	var mo, mp, mq, mr, au, ms, mt, f6, mu, mv, mw, f7, mx, my, mz, mA int32
	var mB, mC, mD, f8, mE, mF, mG, mH, mI, mJ, mK, mL, mM, f9, mN, mO int32
	var mP, mQ, mR, mS, mT, mU, E, dv, U, bU, cp, dw, ga, gb, mV, mW int32
	var dx, gc, gd, mX, ge, mY, mZ, m0, gf, m1, bc, m2, m3, m4, av, gg int32
	var dy, gh, m5, dz, m6, m7, bd, dA, gi, m8, gj, dB, m9, na, nb, nc int32
	var nd, dC, gk, gl, dD, gm, gn, cq, dE, ne, dF, nf, be, dG, gp, dH int32
	var gq, ng, gr, dI, dJ, nh, ni, nj, nk, nl, bV, gs, gt, gu, dK, gv int32
	var gw, cr, gx, dL, nm, gy, gz, cs, bW, L, gA, gB, nn, ct, no, np int32
	var dM, nq, gC, gD, nr, ns, dN, nt, nu, bf, dO, gE, nv, gF, dP, nw int32
	var nx, ny, nz, nA, gG, nB, aw, gH, nC, ax, nD, cu, nE, r, nF, ay int32
	var nG, nH, nI, az, g, gI, gJ, gK, nJ, aA, nK, aB, gL, cv, nL, s int32
	var nM, aC, gM, nN, nO, nP, gN, nQ, gO, nR, nS, dQ, nT, nU, bg, dR int32
	var gP, nV, gQ, dS, nW, nX, nY, nZ, n0, gR, gS, dT, gT, dU, gU, gV int32
	var gW, n1, dV, bh, n2, n3, gX, N, cw, n4, gY, cx, bX, n5, n6, n7 int32
	var gZ, n8, n9, g0, oa, V, ob, oc, aD, bI, od, bi, dW, bj, oe, z int32
	var of, og, oh, oi, oj, aE, ok, ol, g1, om, on, oo, g2, op, oq, or int32
	var os, ot, ou, ov, ow, ox, oy, oz, oA, g3, oB, oC, oD, oE, oF, oG int32
	var oH, oI, F, dX, W, bY, cy, dY, g4, g5, oJ, oK, dZ, g6, g7, oL int32
	var g8, oM, oN, oO, g9, oP, bk, oQ, oR, oS, oT, oU, aF, ha, d0, hb int32
	var oV, d1, oW, oX, bl, d2, hc, oY, hd, d3, oZ, o0, o1, o2, o3, d4 int32
	var he, hf, d5, hg, hh, cz, d6, o4, d7, o5, bm, d8, hi, d9, hj, o6 int32
	var hk, ea, eb, o7, o8, o9, pa, pb, bZ, hl, hm, hn, ec, ho, hp, cA int32
	var hq, ed, pc, hr, hs, cB, b0, O, ht, hu, pd, cC, pe, pf, ee, pg int32
	var hv, hw, ph, pi, ef, pj, pk, bn, eg, hx, pl, hy, eh, pm, pn, po int32
	var pp, pq, hz, pr, aG, hA, ps, aH, pt, cD, pu, t, pv, aI, pw, aJ int32
	var n, hB, hC, hD, px, aK, py, aL, hE, pz, hF, pA, bJ, pB, bo, bp int32
	var bq, pC, pD, ei, pE, pF, br, ej, hG, pG, hH, ek, pH, pI, pJ, pK int32
	var pL, hI, hJ, el, hK, em, hL, hM, hN, pM, en, bs, pN, pO, hO, P int32
	var cE, pP, hP, cF, b1, pQ, pR, pS, hQ, pT, pU, hR, pV, X, pW, pX int32
	var aM, bK, pY, bt, eo, bu, pZ, A, p0, p1, p2, p3, p4, aN, p5, p6 int32
	var hS, p7, p8, p9, hT, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int32
	var ql, hU, qm, qn, qo, qp, qq, qr, qs, qt, G, ep, Y, b2, cG, eq int32
	var hV, hW, qu, qv, er, hX, hY, qw, hZ, qx, qy, qz, h0, qA, bv, qB int32
	var qC, qD, qE, qF, aO, h1, es, h2, qG, et, qH, qI, bw, eu, h3, qJ int32
	var h4, ev, qK, qL, qM, qN, qO, ew, h5, h6, ex, h7, h8, cH, ey, qP int32
	var ez, qQ, bx, eA, h9, eB, ia, qR, ib, eC, eD, qS, qT, qU, qV, qW int32
	var b3, ic, id, ie, eE, ig, ih, cI, ii, eF, qX, ij, ik, cJ, b4, Q int32
	var il, im, qY, cK, qZ, q0, eG, q1, in, io, q2, q3, eH, q4, q5, by int32
	var eI, ip, q6, iq, eJ, q7, q8, q9, ra, rb, ir, rc, aP, is, rd, aQ int32
	var re, cL, rf, u, rg, aR, rh, aS, o, it, iu, iv, ri, aT, rj, aU int32
	var iw, rk, ix, i, eK, b5, iy, eL, iz, iA, iB, iC, iD, eM, iE, eN int32
	var iF, rl, iG, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, iH, bz, cM int32
	var rw, v, cN, cO, rx, w, ry, aV, rz int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, cP, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, cQ, i2, i3, i4, i5, i6, i7, i8, i9, cR, ja int64
	var jb, jc, jd, je, jf, cS, jg, jh, ji, jj, jk, jl, jm, jn, jo, cT int64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, cU, jB, jC, jD int64
	var jE, jF, jG, rA, rB, rC, rD, rE, rF, cV, jH, jI, cW, jJ, jK int64
	bL = 0
	jL = m.G0
	b6 = jL - 272
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bL
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(eO) < uint32(cX) {
		bz = b6
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if eP == -1 {
		goto af
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch jM {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	eT = eQ
	eU = base.B2i32(eQ == jN)
ai:
	cY = 1
	eV = 0
	eW = base.B2i32(l1&255 != 2) & base.B2i32(l1&cY == eV)
	jS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	B = l0
	b = l2
	eX = eV
	Z = l4
	e = b6
	b7 = cX
	cZ = eO
	c = eP
	b8 = eT
	b9 = eU
	bM = eW
	ca = eW ^ cY
	cb = jS
	l = jT
	c0 = jU & cY
	f = cX
aj:
	if eX == 0 {
		goto ak
	}
	eY = 0
	if bM|base.B2i32(cb == eY) == eY {
		goto s
	}
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(b)))
	if c1 != jV {
		goto u
	}
	jW = m.G0
	aW = jW - 16
	m.G0 = aW
	c2 = 4
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = e0 << 1
	if uint32(c2) < uint32(e1) {
		goto al
	}
	c3 = c2
am:
	Fn11529(m, aW+c2, e0, jX, c3, 4, 12)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if jY != 1 {
		goto an
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn8633(m, jZ, j0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ry = m.G0
	aV = ry - 32
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = 19771308
	rz = 1
	*(*uint16)(unsafe.Add(a, uint32(aV)+28)) = uint16(rz)
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = 19771388
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aV + 12
	Fn11145(m, aV+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cN = 0
	cO = 19772956
	rx = m.G0
	w = rx - 32
	m.G0 = w
	if uint32(bC) < uint32(cN) {
		goto ap
	}
	if uint32(bC) < uint32(ar) {
		goto aq
	}
	cW = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(cN) <= uint32(ar) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cW | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cW | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778123, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cM = 19772876
	rw = m.G0
	v = rw - 32
	m.G0 = v
	if uint32(bJ) < uint32(bo) {
		goto as
	}
	if uint32(bJ) < uint32(bq) {
		goto at
	}
	cV = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bo) <= uint32(bq) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bq
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cV | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cV | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778123, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = bz + 272
	return
w:
	eT = eS
	eU = 1
	goto ai
ah:
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(jP) <= uint32(eR) {
		bz = b6
		goto j
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ+eR<<2)))
	eS = jR
	goto w
ag:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	eS = jO
	goto w
av:
	bz = b5
	goto j
s:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+354)))
	if lE != 1 {
		fM = 0
		goto aw
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+355)))
	fM = lF
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bC) < uint32(ar) {
		goto ao
	}
	d = f + 1
	if ar == 0 {
		ix = B
		i = b
		eK = Z
		b5 = e
		iy = b7
		eL = cZ
		iz = c
		iA = b8
		iB = b9
		iC = bM
		iD = ca
		eM = cb
		iE = l
		eN = c0
		iF = d
		goto ax
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fO = 2
	fP = fN + ar<<(uint(fO)%32)
	y = l + d
	bD = f + fO
	x = l + f
	ck = fN
x:
	bE = *(*int32)(unsafe.Add(a, uint32(ck)))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(fQ) <= uint32(bE) {
		goto ay
	}
	cl = ck + 4
	lG = *(*int32)(unsafe.Add(a, uint32(B)+332))
	S = lG + bE*20
	lH = *(*int32)(unsafe.Add(a, uint32(S)))
	switch lH {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3, 4, 5, 6, 7:
		goto i
	case 8:
		goto aB
	}
	if uint32(f) < uint32(c) {
		goto aC
	}
i:
	if cl != fP {
		ck = cl
		goto x
	}
aD:
	rk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ix = B
	i = b
	eK = Z
	b5 = e
	iy = b7
	eL = cZ
	iz = c
	iA = b8
	iB = b9
	iC = bM
	iD = ca
	eM = rk
	iE = l
	eN = c0
	iF = d
ax:
	rl = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eM == rl {
		bz = b5
		goto j
	}
	if eN != 0 {
		bz = b5
		goto j
	}
	rA = *(*int64)(unsafe.Add(a, uint32(i)+12))
	rB = *(*int64)(unsafe.Add(a, uint32(i)+60))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = rB
	*(*int64)(unsafe.Add(a, uint32(i)+60)) = rA
	rC = *(*int64)(unsafe.Add(a, uint32(i)+20))
	rD = *(*int64)(unsafe.Add(a, uint32(i)+68))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = rD
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = rC
	rE = *(*int64)(unsafe.Add(a, uint32(i)+28))
	rF = *(*int64)(unsafe.Add(a, uint32(i)+76))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = rF
	*(*int64)(unsafe.Add(a, uint32(i)+76)) = rE
	iG = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = iG
	rm = *(*int32)(unsafe.Add(a, uint32(i)+88))
	rn = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = rn
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = rm
	ro = *(*int32)(unsafe.Add(a, uint32(i)+92))
	rp = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = rp
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = ro
	rq = *(*int32)(unsafe.Add(a, uint32(i)+96))
	rr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = rr
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = rq
	rs = *(*int32)(unsafe.Add(a, uint32(i)+100))
	rt = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = rt
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = rs
	ru = *(*int32)(unsafe.Add(a, uint32(i)+104))
	rv = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = rv
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ru
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = iH
	if base.B2i32(f == eL) == iH {
		B = ix
		b = i
		eX = iG
		Z = eK
		e = b5
		b7 = iy
		cZ = eL
		c = iz
		b8 = iA
		b9 = iB
		bM = iC
		ca = iD
		cb = eM
		l = iE
		c0 = eN
		f = iF
		goto aj
	}
	goto av
ak:
	eZ = b9 & base.B2i32(uint32(b7) < uint32(f))
	if cb == 0 {
		goto aE
	}
	if (ca|eZ)&1 == 0 {
		goto t
	}
	bz = e
	goto j
aE:
	if eZ != 0 {
		bz = e
		goto j
	}
	goto t
u:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = j2 + c1*12
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = b8
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	c4 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	if c4 == e3 {
		goto s
	}
	H = l + f
	e4 = -1
	C = f + e4
	aX = l + C
	e5 = c4
aF:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = j3 + e6*12
	bN = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if j4 == 1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bN
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(e8) <= uint32(bN) {
		fK = e8
		fL = bN
		goto y
	}
	I = bN
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e9 = I << 2
	cd = *(*int32)(unsafe.Add(a, uint32(j5+e9)))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bO) <= uint32(cd) {
		goto aI
	}
	if uint32(cc) <= uint32(cd) {
		goto aJ
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6+cd<<2)))
	if j7 == I {
		goto c
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO
	if uint32(cc) <= uint32(bO) {
		goto aK
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j8+bO<<2))) = I
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(fa) <= uint32(I) {
		goto aL
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j9+e9))) = bO
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ka + 1
	fb = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(fb) <= uint32(I) {
		goto aM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(B)+332))
	aa = kb + I*20
	kc = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch kc {
	default:
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bB = ke * I
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = bB + c5
	if uint32(aY) < uint32(bB) {
		goto z
	}
	if uint32(bA) < uint32(aY) {
		goto z
	}
	if c5 == 0 {
		goto c
	}
	kf = m.G0
	ac = kf - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c5
	iJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = iJ | base.I64_extend_i32_u(ac+12)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = iJ | base.I64_extend_i32_u(ac+8)
	Fn8594(m, 17041540, ac+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	goto u
al:
	c3 = e1
	goto am
an:
	j1 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j1
	m.G0 = aW + 16
	goto aR
aG:
	lD = m.G0
	aq = lD - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bN
	i0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = i0 | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = i0 | base.I64_extend_i32_u(aq+12)
	Fn8594(m, 16778292, aq+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	lC = m.G0
	ap = lC - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = fK
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = fL
	iZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = iZ | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = iZ | base.I64_extend_i32_u(ap+12)
	Fn8594(m, 16778292, ap+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto aS
aT:
	fK = fJ
	fL = h
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(h) < uint32(fJ) {
		I = h
		goto aH
	}
	goto aT
aL:
	lB = m.G0
	ao = lB - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = fa
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	iY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = iY | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = iY | base.I64_extend_i32_u(ao+12)
	Fn8594(m, 16778292, ao+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	lA = m.G0
	an = lA - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	iX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = iX | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = iX | base.I64_extend_i32_u(an+12)
	Fn8594(m, 16778292, an+16, 19769872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	lz = m.G0
	am = lz - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = C
	iW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = iW | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = iW | base.I64_extend_i32_u(am+12)
	Fn8594(m, 16778292, am+16, 19769824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ly = m.G0
	al = ly - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = C
	iV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = iV | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = iV | base.I64_extend_i32_u(al+12)
	Fn8594(m, 16778292, al+16, 19769840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cj = 19772876
	lx = m.G0
	p = lx - 32
	m.G0 = p
	if uint32(bA) < uint32(bB) {
		goto aX
	}
	if uint32(bA) < uint32(aY) {
		goto aY
	}
	cP = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bB) <= uint32(aY) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cP | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cP | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778123, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	iR = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(iR)%64) | base.I64_extend_i32_u(e+4)
	iS = base.I64_extend_i32_u(int32(4637)) << (uint(iR) % 64)
	fI = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iS | base.I64_extend_i32_u(e+fI)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iS | base.I64_extend_i32_u(e+8)
	lv = m.G0
	ak = lv - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 16778853
	lw = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(lw)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + fI
	Fn11145(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	lu = m.G0
	aj = lu - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cd
	iQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = iQ | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = iQ | base.I64_extend_i32_u(aj+12)
	Fn8594(m, 16778292, aj+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fH != 0 {
		e5 = fH
		goto aF
	}
	goto s
a0:
	if f == 0 {
		h = j
		goto b
	}
	goto c
aP:
	lk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(b)))
	if dj != lm {
		goto A
	}
	ln = m.G0
	a1 = ln - 16
	m.G0 = a1
	dk = 4
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = fE << 1
	if uint32(dk) < uint32(fF) {
		goto a1
	}
	dl = dk
a2:
	Fn11529(m, a1+dk, fE, lo, dl, 4, 12)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if lp != 1 {
		goto a3
	}
	lq = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn8633(m, lq, lr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if fm == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(c9)))
	fo = 2
	cf = fm << (uint(fo) % 32)
	da = int32(uint32(cf+-4) >> (uint(fo) % 32))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(da) <= uint32(k7-db) {
		bQ = db
		goto B
	}
	k8 = m.G0
	a0 = k8 - 16
	m.G0 = a0
	dc = da + db
	if uint32(da) <= uint32(dc) {
		goto a4
	}
	fp = 0
	Fn8633(m, fp, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	k6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	h = k6
	goto b
aN:
	j = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	switch base.I32_ctz(kg) {
	default:
		goto a0
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	case 6:
		goto ba
	case 7:
		goto bb
	case 8:
		goto bc
	case 9:
		goto bd
	case 10:
		goto be
	case 11:
		goto bf
	case 12:
		goto bg
	case 13:
		goto bh
	case 14:
		goto bi
	case 15:
		goto bj
	case 16:
		goto bk
	case 17:
		goto bl
	}
aM:
	kd = m.G0
	ab = kd - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	iI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = iI | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = iI | base.I64_extend_i32_u(ab+12)
	Fn8594(m, 16778292, ab+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if fc&1 == 0 {
		goto c
	}
	h = j
	goto b
a7:
	if f == c {
		h = j
		goto b
	}
	if uint32(c) <= uint32(f) {
		goto bn
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if k3 == k4 {
		h = j
		goto b
	}
	goto c
a6:
	if f == 0 {
		h = j
		goto b
	}
	if uint32(c) <= uint32(C) {
		goto bo
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if k0 == k1 {
		h = j
		goto b
	}
	goto c
bl:
	kS = m.G0
	D = kS - 32
	m.G0 = D
	if uint32(c) <= uint32(f) {
		goto o
	}
	c6 = l + f
	R = int32(*(*int8)(unsafe.Add(a, uint32(c6))))
	if R <= -1 {
		goto bp
	}
	fl = R & 255
bq:
	kZ = Fn11527(m, fl)
	a = m.M
	aZ = kZ&255 ^ 1
k:
	m.G0 = D + 32
	if aZ&255 != 0 {
		h = j
		goto b
	}
	goto c
bk:
	kR = Fn11523(m, l, c, f)
	a = m.M
	if kR&255 != 0 {
		h = j
		goto b
	}
	goto c
bj:
	if uint32(c) <= uint32(f) {
		h = j
		goto b
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[59]))))
	if kQ == 0 {
		h = j
		goto b
	}
	goto c
bi:
	if f == 0 {
		h = j
		goto b
	}
	if uint32(c) <= uint32(C) {
		goto aU
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+uint32(_consts[59]))))
	if kO == 0 {
		h = j
		goto b
	}
	goto c
bh:
	kM = Fn11522(m, l, c, f)
	a = m.M
	if kM&255 != 0 {
		h = j
		goto b
	}
	goto c
bg:
	kL = Fn11521(m, l, c, f)
	a = m.M
	if kL&255 != 0 {
		h = j
		goto b
	}
	goto c
bf:
	if f == 0 {
		goto c
	}
	if uint32(c) <= uint32(C) {
		goto aV
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+uint32(_consts[59]))))
	if uint32(c) <= uint32(f) {
		ff = 1
		goto br
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+uint32(_consts[59]))))
	ff = kK ^ 1
br:
	if kI&1 == 0 {
		goto c
	}
	if ff&1 != 0 {
		h = j
		goto b
	}
	goto c
be:
	if f != 0 {
		goto bs
	}
	if c == 0 {
		goto c
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fe = e + 16
	base.MemoryCopy(m, fe, int32(19769492), int32(256))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB+fe))))
	if kC != 0 {
		h = j
		goto b
	}
	goto c
bd:
	kA = Fn11520(m, l, c, f)
	a = m.M
	if kA&255 != 0 {
		h = j
		goto b
	}
	goto c
bc:
	kz = Fn11519(m, l, c, f)
	a = m.M
	if kz&255 != 0 {
		h = j
		goto b
	}
	goto c
bb:
	if f == 0 {
		goto bt
	}
	if uint32(c) <= uint32(C) {
		goto bu
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+uint32(_consts[59]))))
	if uint32(c) <= uint32(f) {
		goto bv
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[59]))))
	if fd&255 == kv {
		h = j
		goto b
	}
	goto c
ba:
	if f == 0 {
		goto bw
	}
	if uint32(c) <= uint32(C) {
		goto bx
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+uint32(_consts[59]))))
	if uint32(c) <= uint32(f) {
		goto bm
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+uint32(_consts[59]))))
	if fc&255 != kp {
		h = j
		goto b
	}
	goto c
a9:
	if f == c {
		h = j
		goto b
	}
	if uint32(c) <= uint32(f) {
		goto by
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch kk + -10 {
	case 0:
		goto bz
	default:
		goto c
	case 3:
		h = j
		goto b
	}
a8:
	if f == 0 {
		h = j
		goto b
	}
	if uint32(c) <= uint32(C) {
		goto bA
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch kh + -10 {
	case 0:
		h = j
		goto b
	default:
		goto c
	case 3:
		goto bB
	}
a5:
	if f == c {
		h = j
		goto b
	}
	goto c
bB:
	if uint32(c) <= uint32(f) {
		h = j
		goto b
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if kj != 10 {
		h = j
		goto b
	}
	goto c
bA:
	ki = m.G0
	ad = ki - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = C
	iK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = iK | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = iK | base.I64_extend_i32_u(ad+12)
	Fn8594(m, 16778292, ad+16, 19769460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if f == 0 {
		h = j
		goto b
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(H+e4))))
	if km != 13 {
		h = j
		goto b
	}
	goto c
by:
	kl = m.G0
	ae = kl - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = f
	iL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = iL | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = iL | base.I64_extend_i32_u(ae+12)
	Fn8594(m, 16778292, ae+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	ks = m.G0
	af = ks - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	iM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = iM | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = iM | base.I64_extend_i32_u(af+12)
	Fn8594(m, 16778292, af+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if uint32(c) <= uint32(f) {
		goto c
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[59]))))
	if kr != 0 {
		h = j
		goto b
	}
	goto c
bv:
	if fd&1 == 0 {
		h = j
		goto b
	}
	goto c
bu:
	ky = m.G0
	ag = ky - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = C
	iN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = iN | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = iN | base.I64_extend_i32_u(ag+12)
	Fn8594(m, 16778292, ag+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if uint32(c) <= uint32(f) {
		h = j
		goto b
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[59]))))
	if kx == 0 {
		h = j
		goto b
	}
	goto c
bs:
	if uint32(c) <= uint32(C) {
		goto aW
	}
	if uint32(c) <= uint32(f) {
		goto c
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	base.MemoryCopy(m, e+16, int32(19769492), int32(256))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+uint32(_consts[59]))))
	if kF != 0 {
		goto c
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(e+16+kE))))
	if kG&1 != 0 {
		h = j
		goto b
	}
	goto c
o:
	aZ = 1
	goto k
bC:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	bP = 0
	if uint32(R) < 4294967232 {
		aZ = bP
		goto k
	}
	ce = c - f
	if 4294967264 <= uint32(R) {
		goto bD
	}
	c7 = 2
bE:
	if uint32(c7) <= uint32(ce) {
		fh = c7
		goto C
	}
	aZ = bP
	goto k
C:
	Fn8838(m, D+12, c6, fh)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if kT != 0 {
		aZ = bP
		goto k
	}
	kU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if kU == 0 {
		goto bF
	}
	if 4294967264 <= uint32(R) {
		goto bG
	}
	c8 = 2
bH:
	if uint32(c8) <= uint32(ce) {
		fj = c8
		goto D
	}
	goto o
bI:
	if 4294967287 < uint32(R) {
		aZ = bP
		goto k
	}
	fg = 4
	if uint32(ce) < uint32(fg) {
		aZ = bP
		goto k
	}
	fh = fg
	goto C
bD:
	if 4294967280 <= uint32(R) {
		goto bI
	}
	c7 = 3
	goto bE
D:
	Fn8838(m, D+12, c6, fj)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if kV != 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = fk + kW
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = fk
	Fn11528(m, D, D+24)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(D)))
	if kX != 1 {
		goto bC
	}
	kY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fl = kY
	goto bq
bJ:
	if 4294967287 < uint32(R) {
		goto o
	}
	fi = 4
	if uint32(ce) < uint32(fi) {
		goto o
	}
	fj = fi
	goto D
bG:
	if 4294967280 <= uint32(R) {
		goto bJ
	}
	c8 = 3
	goto bH
bF:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	k2 = m.G0
	ah = k2 - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	iO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = iO | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = iO | base.I64_extend_i32_u(ah+12)
	Fn8594(m, 16778292, ah+16, 19769792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	k5 = m.G0
	ai = k5 - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = f
	iP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = iP | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = iP | base.I64_extend_i32_u(ai+12)
	Fn8594(m, 16778292, ai+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if cf != 4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	h = fn
	goto b
bL:
	le = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = le
	goto B
a4:
	dd = 4
	fq = *(*int32)(unsafe.Add(a, uint32(b)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fr = fq << 1
	if uint32(dc) < uint32(fr) {
		goto bM
	}
	de = dc
bN:
	if uint32(de) < uint32(dd) {
		goto bO
	}
	df = de
bP:
	Fn11529(m, a0+dd, fq, k9, df, 4, 12)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if la != 1 {
		goto bQ
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn8633(m, lb, lc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	de = fr
	goto bN
bO:
	df = dd
	goto bP
bQ:
	ld = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ld
	m.G0 = a0 + 16
	goto bL
bK:
	fs = c9 + cf
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = cf + -8
	dg = (int32(uint32(fu)>>2) + 1) & 3
	if dg != 0 {
		goto bR
	}
	fz = fs
	ch = bQ
bS:
	if uint32(fu) < 12 {
		fD = ch
		goto bT
	}
	bR = fz
	J = ft + ch*12
	fA = ch
bU:
	fB = 4
	lg = *(*int32)(unsafe.Add(a, uint32(bR+-4)))
	*(*int32)(unsafe.Add(a, uint32(J+fB))) = lg
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	lh = *(*int32)(unsafe.Add(a, uint32(bR+-8)))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = lh
	*(*int32)(unsafe.Add(a, uint32(J+12))) = ci
	li = *(*int32)(unsafe.Add(a, uint32(bR+-12)))
	*(*int32)(unsafe.Add(a, uint32(J+28))) = li
	*(*int32)(unsafe.Add(a, uint32(J+24))) = ci
	di = bR + -16
	lj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(J+40))) = lj
	*(*int32)(unsafe.Add(a, uint32(J+36))) = ci
	fC = fA + fB
	if di != c9+4 {
		bR = di
		J = J + 48
		fA = fC
		goto bU
	}
	fD = fC
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	h = fn
	goto b
bR:
	fv = 12
	fw = fs
	cg = ft + bQ*fv
	fx = dg * fv
bV:
	dh = fw + -4
	lf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = lf
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	fy = fx + -12
	if fy != 0 {
		fw = dh
		cg = cg + 12
		fx = fy
		goto bV
	}
	fz = dh
	ch = bQ + dg
	goto bS
A:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fG = lt + dj*12
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = lk
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj + 1
	h = ll
	goto b
a1:
	dl = fF
	goto a2
a3:
	ls = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ls
	m.G0 = a1 + 16
	goto A
aZ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cP | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cP | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	iU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = iU | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = iU | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	iT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = iT | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = iT | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778741, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(hF) < uint32(pz) {
		goto i
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if uint32(pA) < uint32(hF) {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bo = pB * bE
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = bo + bp
	if uint32(bq) < uint32(bo) {
		goto v
	}
	if uint32(bJ) < uint32(bq) {
		goto v
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(b)))
	if ei != pE {
		goto E
	}
	pF = m.G0
	br = pF - 16
	m.G0 = br
	ej = 4
	hG = *(*int32)(unsafe.Add(a, uint32(b)))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hH = hG << 1
	if uint32(ej) < uint32(hH) {
		goto bW
	}
	ek = ej
bX:
	Fn11529(m, br+ej, hG, pG, ek, 4, 12)
	a = m.M
	pH = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if pH != 1 {
		goto bY
	}
	pI = *(*int32)(unsafe.Add(a, uint32(br)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn8633(m, pI, pJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(b)))
	if dQ != nT {
		goto F
	}
	nU = m.G0
	bg = nU - 16
	m.G0 = bg
	dR = 4
	gP = *(*int32)(unsafe.Add(a, uint32(b)))
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gQ = gP << 1
	if uint32(dR) < uint32(gQ) {
		goto b0
	}
	dS = dR
b1:
	Fn11529(m, bg+dR, gP, nV, dS, 4, 12)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if nW != 1 {
		goto b2
	}
	nX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn8633(m, nX, nY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fM&1 == 0 {
		goto G
	}
	if uint32(c) <= uint32(f) {
		goto b3
	}
	nN = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if nN <= -65 {
		goto i
	}
G:
	nO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(nO) <= uint32(gM) {
		goto H
	}
	nP = *(*int32)(unsafe.Add(a, uint32(Z)))
	gN = nP + gM
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if nQ != 0 {
		goto H
	}
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(gO)
	nR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = nR + gO
H:
	if bM&base.B2i32(cl != fP) != 0 {
		ck = cl
		goto x
	}
	goto aD
b4:
	nM = m.G0
	aC = nM - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dm
	ji = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = ji | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = ji | base.I64_extend_i32_u(aC+12)
	Fn8594(m, 16778292, aC+16, 19772108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if uint32(c) <= uint32(f) {
		goto i
	}
	lM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(S+8)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dn = lN << 3
	bS = lM + 5
b5:
	if dn == 0 {
		goto i
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(bS+-1))))
	fT = lO & 255
	if uint32(fT) < uint32(lP) {
		goto i
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if uint32(lQ) < uint32(fT) {
		dn = dn + -8
		bS = bS + 8
		goto b5
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = lR * bE
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = a5 + a6
	if uint32(a7) < uint32(a5) {
		goto I
	}
	if uint32(bG) < uint32(a7) {
		goto I
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bS+-5)))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(b)))
	if do != lU {
		goto J
	}
	lV = m.G0
	a8 = lV - 16
	m.G0 = a8
	dp = 4
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fV = fU << 1
	if uint32(dp) < uint32(fV) {
		goto b6
	}
	dq = dp
b7:
	Fn11529(m, a8+dp, fU, lW, dq, 4, 12)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if lX != 1 {
		goto b8
	}
	lY = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn8633(m, lY, lZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if uint32(c) <= uint32(f) {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S+8)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(fR) <= uint32(dm) {
		goto b4
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lJ+dm<<2)))
	if fS == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2 = lK * bE
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = a2 + a3
	if uint32(a4) < uint32(a2) {
		goto b9
	}
	if uint32(a4) <= uint32(bF) {
		goto bZ
	}
b9:
	cm = 19772876
	lL = m.G0
	q = lL - 32
	m.G0 = q
	if uint32(bF) < uint32(a2) {
		goto ca
	}
	if uint32(bF) < uint32(a4) {
		goto cb
	}
	cQ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(a2) <= uint32(a4) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cQ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cQ | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778123, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	lI = m.G0
	as = lI - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = fQ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bE
	i1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = i1 | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = i1 | base.I64_extend_i32_u(as+12)
	Fn8594(m, 16778292, as+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cQ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cQ | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF
	i3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = i3 | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = i3 | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF
	i2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = i2 | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = i2 | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778741, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cv = 19772876
	nL = m.G0
	s = nL - 32
	m.G0 = s
	if uint32(bG) < uint32(a5) {
		goto cd
	}
	if uint32(bG) < uint32(a7) {
		goto ce
	}
	cS = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(a5) <= uint32(a7) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cS | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cS | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778123, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fW = l6 + do*12
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = lS
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	dr = do + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dr
	if dr == fX {
		goto i
	}
	fY = 2
	ds = lT + a5<<(uint(fY)%32)
	fZ = a6 << (uint(fY) % 32)
	f0 = dr
cg:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f1
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = l7 + f1*12
	a9 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if l8 != 1 {
		goto ch
	}
	if uint32(a6) <= uint32(a9) {
		goto ci
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	*(*int32)(unsafe.Add(a, uint32(ds+a9<<2))) = l9
d:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gL != 0 {
		f0 = gL
		goto cg
	}
	goto i
b6:
	dq = fV
	goto b7
b8:
	l5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	m.G0 = a8 + 16
	goto J
ci:
	nK = m.G0
	aB = nK - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a9
	jf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = jf | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = jf | base.I64_extend_i32_u(aB+12)
	Fn8594(m, 16778292, aB+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(f2) <= uint32(a9) {
		gJ = f2
		gK = a9
		goto K
	}
	K = a9
cj:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f3 = K << 2
	co = *(*int32)(unsafe.Add(a, uint32(ma+f3)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(bT) <= uint32(co) {
		goto ck
	}
	if uint32(cn) <= uint32(co) {
		goto cl
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+co<<2)))
	if mc == K {
		goto d
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bT
	if uint32(cn) <= uint32(bT) {
		goto cm
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(md+bT<<2))) = K
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(f4) <= uint32(K) {
		goto cn
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(me+f3))) = bT
	mf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mf + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(f5) <= uint32(K) {
		goto co
	}
	mg = *(*int32)(unsafe.Add(a, uint32(B)+332))
	T = mg + K*20
	mh = *(*int32)(unsafe.Add(a, uint32(T)))
	switch mh {
	default:
	case 3:
		goto cp
	case 4:
		goto cq
	case 5:
		goto cr
	case 6:
		goto cs
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = mj * K
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = ba + du
	if uint32(bb) < uint32(ba) {
		goto L
	}
	if uint32(bH) < uint32(bb) {
		goto L
	}
	if du != a6 {
		goto ct
	}
	if fZ == 0 {
		goto d
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, mk+ba<<2, ds, fZ)
	goto d
K:
	nJ = m.G0
	aA = nJ - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = gK
	je = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = je | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = je | base.I64_extend_i32_u(aA+12)
	Fn8594(m, 16778292, aA+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	gJ = gI
	gK = g
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	gI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(g) < uint32(gI) {
		K = g
		goto cj
	}
	goto cu
cn:
	nI = m.G0
	az = nI - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = K
	jd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = jd | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = jd | base.I64_extend_i32_u(az+12)
	Fn8594(m, 16778292, az+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(nG)+uint32(_consts[59]))))
	if nH != 0 {
		g = k
		goto a
	}
	goto d
ct:
	nF = m.G0
	ay = nF - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = du
	jc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = jc | base.I64_extend_i32_u(ay+12)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = jc | base.I64_extend_i32_u(ay+8)
	Fn8594(m, 17041540, ay+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cu = 19772876
	nE = m.G0
	r = nE - 32
	m.G0 = r
	if uint32(bH) < uint32(ba) {
		goto cw
	}
	if uint32(bH) < uint32(bb) {
		goto cx
	}
	cR = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ba) <= uint32(bb) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bb
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cR | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778123, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cn
	i8 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(i8)%64) | base.I64_extend_i32_u(e+4)
	i9 = base.I64_extend_i32_u(int32(4637)) << (uint(i8) % 64)
	gH = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i9 | base.I64_extend_i32_u(e+gH)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i9 | base.I64_extend_i32_u(e+8)
	nC = m.G0
	ax = nC - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 16778853
	nD = 1
	*(*uint16)(unsafe.Add(a, uint32(ax)+28)) = uint16(nD)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ax + gH
	Fn11145(m, ax+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	nB = m.G0
	aw = nB - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = co
	i7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = i7 | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = i7 | base.I64_extend_i32_u(aw+12)
	Fn8594(m, 16778292, aw+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	if d == 0 {
		g = k
		goto a
	}
	goto d
cA:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	nr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(b)))
	if dN != nt {
		goto M
	}
	nu = m.G0
	bf = nu - 16
	m.G0 = bf
	dO = 4
	gE = *(*int32)(unsafe.Add(a, uint32(b)))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = gE << 1
	if uint32(dO) < uint32(gF) {
		goto cB
	}
	dP = dO
cC:
	Fn11529(m, bf+dO, gE, nv, dP, 4, 12)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if nw != 1 {
		goto cD
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, nx, ny)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	gl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if gl == 0 {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(dD)))
	gn = 2
	cq = gl << (uint(gn) % 32)
	dE = int32(uint32(cq+-4) >> (uint(gn) % 32))
	ne = *(*int32)(unsafe.Add(a, uint32(b)))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(dE) <= uint32(ne-dF) {
		bV = dF
		goto N
	}
	nf = m.G0
	be = nf - 16
	m.G0 = be
	dG = dE + dF
	if uint32(dE) <= uint32(dG) {
		goto cE
	}
	gp = 0
	Fn8633(m, gp, gp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	gg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if uint32(a6) <= uint32(dy) {
		g = gg
		goto a
	}
	gh = ds + dy<<2
	m5 = *(*int32)(unsafe.Add(a, uint32(gh)))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if dz != m6 {
		goto O
	}
	m7 = m.G0
	bd = m7 - 16
	m.G0 = bd
	dA = 4
	gi = *(*int32)(unsafe.Add(a, uint32(b)))
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gj = gi << 1
	if uint32(dA) < uint32(gj) {
		goto cF
	}
	dB = dA
cG:
	Fn11529(m, bd+dA, gi, m8, dB, 4, 12)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if m9 != 1 {
		goto cH
	}
	na = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn8633(m, na, nb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	k = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(T)+8))
	switch base.I32_ctz(ml) {
	default:
		goto cz
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	case 16:
		goto cX
	case 17:
		goto cY
	}
co:
	mi = m.G0
	at = mi - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = K
	i4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = i4 | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = i4 | base.I64_extend_i32_u(at+12)
	Fn8594(m, 16778292, at+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	if f6&1 == 0 {
		goto d
	}
	g = k
	goto a
cK:
	if d == c {
		g = k
		goto a
	}
	if uint32(c) <= uint32(d) {
		goto c0
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if m2 == m3 {
		g = k
		goto a
	}
	goto d
cY:
	mU = m.G0
	E = mU - 32
	m.G0 = E
	if uint32(c) <= uint32(d) {
		goto p
	}
	dv = l + d
	U = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	if U <= -1 {
		goto c1
	}
	gf = U & 255
c2:
	m1 = Fn11527(m, gf)
	a = m.M
	bc = m1&255 ^ 1
l:
	m.G0 = E + 32
	if bc&255 != 0 {
		g = k
		goto a
	}
	goto d
cX:
	mT = Fn11523(m, l, c, d)
	a = m.M
	if mT&255 != 0 {
		g = k
		goto a
	}
	goto d
cW:
	if uint32(c) <= uint32(d) {
		g = k
		goto a
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(mR)+uint32(_consts[59]))))
	if mS == 0 {
		g = k
		goto a
	}
	goto d
cV:
	if d == 0 {
		g = k
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[59]))))
	if mQ == 0 {
		g = k
		goto a
	}
	goto d
cU:
	mO = Fn11522(m, l, c, d)
	a = m.M
	if mO&255 != 0 {
		g = k
		goto a
	}
	goto d
cT:
	mN = Fn11521(m, l, c, d)
	a = m.M
	if mN&255 != 0 {
		g = k
		goto a
	}
	goto d
cS:
	if d == 0 {
		goto d
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		f9 = 1
		goto c3
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+uint32(_consts[59]))))
	f9 = mM ^ 1
c3:
	if mK&1 == 0 {
		goto d
	}
	if f9&1 != 0 {
		g = k
		goto a
	}
	goto d
cR:
	if d != 0 {
		goto c4
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	f8 = e + 16
	base.MemoryCopy(m, f8, int32(19769492), int32(256))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD+f8))))
	if mE != 0 {
		g = k
		goto a
	}
	goto d
cQ:
	mC = Fn11520(m, l, c, d)
	a = m.M
	if mC&255 != 0 {
		g = k
		goto a
	}
	goto d
cP:
	mB = Fn11519(m, l, c, d)
	a = m.M
	if mB&255 != 0 {
		g = k
		goto a
	}
	goto d
cO:
	if d == 0 {
		goto c5
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		goto c6
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+uint32(_consts[59]))))
	if f7&255 == my {
		g = k
		goto a
	}
	goto d
cN:
	if d == 0 {
		goto cv
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(mt)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		goto cZ
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(mu)+uint32(_consts[59]))))
	if f6&255 != mv {
		g = k
		goto a
	}
	goto d
cM:
	if d == c {
		g = k
		goto a
	}
	if uint32(c) <= uint32(d) {
		goto c7
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch mq + -10 {
	case 0:
		goto c8
	default:
		goto d
	case 3:
		g = k
		goto a
	}
cL:
	if d == 0 {
		g = k
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch mo + -10 {
	case 0:
		g = k
		goto a
	default:
		goto d
	case 3:
		goto c9
	}
cJ:
	if d == 0 {
		g = k
		goto a
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if mm == mn {
		g = k
		goto a
	}
	goto d
cI:
	if d == c {
		g = k
		goto a
	}
	goto d
c9:
	if uint32(c) <= uint32(d) {
		g = k
		goto a
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if mp != 10 {
		g = k
		goto a
	}
	goto d
c8:
	if d == 0 {
		g = k
		goto a
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ms != 13 {
		g = k
		goto a
	}
	goto d
c7:
	mr = m.G0
	au = mr - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = d
	i5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = i5 | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = i5 | base.I64_extend_i32_u(au+12)
	Fn8594(m, 16778292, au+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	if f7&1 == 0 {
		g = k
		goto a
	}
	goto d
c5:
	if uint32(c) <= uint32(d) {
		g = k
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+uint32(_consts[59]))))
	if mA == 0 {
		g = k
		goto a
	}
	goto d
c4:
	if uint32(c) <= uint32(d) {
		goto d
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	base.MemoryCopy(m, e+16, int32(19769492), int32(256))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[59]))))
	if mH != 0 {
		goto d
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e+16+mG))))
	if mI&1 != 0 {
		g = k
		goto a
	}
	goto d
p:
	bc = 1
	goto l
da:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	bU = 0
	if uint32(U) < 4294967232 {
		bc = bU
		goto l
	}
	cp = c - d
	if 4294967264 <= uint32(U) {
		goto db
	}
	dw = 2
dc:
	if uint32(dw) <= uint32(cp) {
		gb = dw
		goto P
	}
	bc = bU
	goto l
P:
	Fn8838(m, E+12, dv, gb)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if mV != 0 {
		bc = bU
		goto l
	}
	mW = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if mW == 0 {
		goto dd
	}
	if 4294967264 <= uint32(U) {
		goto de
	}
	dx = 2
df:
	if uint32(dx) <= uint32(cp) {
		gd = dx
		goto Q
	}
	goto p
dg:
	if 4294967287 < uint32(U) {
		bc = bU
		goto l
	}
	ga = 4
	if uint32(cp) < uint32(ga) {
		bc = bU
		goto l
	}
	gb = ga
	goto P
db:
	if 4294967280 <= uint32(U) {
		goto dg
	}
	dw = 3
	goto dc
Q:
	Fn8838(m, E+12, dv, gd)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if mX != 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(E)+16))
	mY = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = ge + mY
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = ge
	Fn11528(m, E, E+24)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if mZ != 1 {
		goto da
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gf = m0
	goto c2
dh:
	if 4294967287 < uint32(U) {
		goto p
	}
	gc = 4
	if uint32(cp) < uint32(gc) {
		goto p
	}
	gd = gc
	goto Q
de:
	if 4294967280 <= uint32(U) {
		goto dh
	}
	dx = 3
	goto df
dd:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m4 = m.G0
	av = m4 - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = d
	i6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = i6 | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = i6 | base.I64_extend_i32_u(av+12)
	Fn8594(m, 16778292, av+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = nd + dz*12
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = m5
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dy
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz + gk
	if bD == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = bD
	g = gg
	goto a
cF:
	dB = gj
	goto cG
cH:
	nc = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nc
	m.G0 = bd + 16
	goto O
N:
	if cq != 4 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	g = gm
	goto a
dj:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = nl
	goto N
cE:
	dH = 4
	gq = *(*int32)(unsafe.Add(a, uint32(b)))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gr = gq << 1
	if uint32(dG) < uint32(gr) {
		goto dk
	}
	dI = dG
dl:
	if uint32(dI) < uint32(dH) {
		goto dm
	}
	dJ = dI
dn:
	Fn11529(m, be+dH, gq, ng, dJ, 4, 12)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if nh != 1 {
		goto do
	}
	ni = *(*int32)(unsafe.Add(a, uint32(be)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn8633(m, ni, nj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	dI = gr
	goto dl
dm:
	dJ = dH
	goto dn
do:
	nk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nk
	m.G0 = be + 16
	goto dj
di:
	gs = dD + cq
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gu = cq + -8
	dK = (int32(uint32(gu)>>2) + 1) & 3
	if dK != 0 {
		goto dp
	}
	gz = gs
	cs = bV
dq:
	if uint32(gu) < 12 {
		gD = cs
		goto dr
	}
	bW = gz
	L = gt + cs*12
	gA = cs
ds:
	gB = 4
	nn = *(*int32)(unsafe.Add(a, uint32(bW+-4)))
	*(*int32)(unsafe.Add(a, uint32(L+gB))) = nn
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	no = *(*int32)(unsafe.Add(a, uint32(bW+-8)))
	*(*int32)(unsafe.Add(a, uint32(L+16))) = no
	*(*int32)(unsafe.Add(a, uint32(L+12))) = ct
	np = *(*int32)(unsafe.Add(a, uint32(bW+-12)))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = np
	*(*int32)(unsafe.Add(a, uint32(L+24))) = ct
	dM = bW + -16
	nq = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(L+40))) = nq
	*(*int32)(unsafe.Add(a, uint32(L+36))) = ct
	gC = gA + gB
	if dM != dD+4 {
		bW = dM
		L = L + 48
		gA = gC
		goto ds
	}
	gD = gC
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gD
	g = gm
	goto a
dp:
	gv = 12
	gw = gs
	cr = gt + bV*gv
	gx = dK * gv
dt:
	dL = gw + -4
	nm = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = nm
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	gy = gx + -12
	if gy != 0 {
		gw = dL
		cr = cr + 12
		gx = gy
		goto dt
	}
	gz = dL
	cs = bV + dK
	goto dq
M:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gG = nA + dN*12
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dN + 1
	g = ns
	goto a
cB:
	dP = gF
	goto cC
cD:
	nz = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nz
	m.G0 = bf + 16
	goto M
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bH
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cR | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bH
	jb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jb | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jb | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bH
	ja = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ja | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ja | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778741, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cS | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cS | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	jh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jh | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jh | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	jg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jg | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jg | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778741, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	if f != c {
		goto i
	}
	goto G
F:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gR = n0 + dQ*12
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = fS
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	dT = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dT
	if dT == gS {
		goto i
	}
	gT = 2
	dU = nS + a2<<(uint(gT)%32)
	gU = a3 << (uint(gT) % 32)
	gV = dT
du:
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = n1 + gW*12
	bh = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if n2 != 1 {
		goto dv
	}
	if uint32(a3) <= uint32(bh) {
		goto dw
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	*(*int32)(unsafe.Add(a, uint32(dU+bh<<2))) = n3
g:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hE != 0 {
		gV = hE
		goto du
	}
	goto i
b0:
	dS = gQ
	goto b1
b2:
	nZ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nZ
	m.G0 = bg + 16
	goto F
dw:
	py = m.G0
	aL = py - 32
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bh
	ju = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = ju | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = ju | base.I64_extend_i32_u(aL+12)
	Fn8594(m, 16778292, aL+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	gX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(gX) <= uint32(bh) {
		hC = gX
		hD = bh
		goto R
	}
	N = bh
dx:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gY = N << 2
	cx = *(*int32)(unsafe.Add(a, uint32(n4+gY)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(bX) <= uint32(cx) {
		goto dy
	}
	if uint32(cw) <= uint32(cx) {
		goto dz
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5+cx<<2)))
	if n6 == N {
		goto g
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bX
	if uint32(cw) <= uint32(bX) {
		goto dA
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(n7+bX<<2))) = N
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(gZ) <= uint32(N) {
		goto dB
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(n8+gY))) = bX
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n9 + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(g0) <= uint32(N) {
		goto dC
	}
	oa = *(*int32)(unsafe.Add(a, uint32(B)+332))
	V = oa + N*20
	ob = *(*int32)(unsafe.Add(a, uint32(V)))
	switch ob {
	default:
	case 3:
		goto dD
	case 4:
		goto dE
	case 5:
		goto dF
	case 6:
		goto dG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	od = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bi = od * N
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bj = bi + dW
	if uint32(bj) < uint32(bi) {
		goto S
	}
	if uint32(bI) < uint32(bj) {
		goto S
	}
	if dW != a3 {
		goto dH
	}
	if gU == 0 {
		goto g
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, oe+bi<<2, dU, gU)
	goto g
R:
	px = m.G0
	aK = px - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = hD
	jt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = jt | base.I64_extend_i32_u(aK+8)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = jt | base.I64_extend_i32_u(aK+12)
	Fn8594(m, 16778292, aK+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	hC = hB
	hD = n
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	hB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(n) < uint32(hB) {
		N = n
		goto dx
	}
	goto dI
dB:
	pw = m.G0
	aJ = pw - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = gZ
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = N
	js = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = js | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = js | base.I64_extend_i32_u(aJ+12)
	Fn8594(m, 16778292, aJ+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	pv = m.G0
	aI = pv - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dW
	jr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = jr | base.I64_extend_i32_u(aI+12)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = jr | base.I64_extend_i32_u(aI+8)
	Fn8594(m, 17041540, aI+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cD = 19772876
	pu = m.G0
	t = pu - 32
	m.G0 = t
	if uint32(bI) < uint32(bi) {
		goto dJ
	}
	if uint32(bI) < uint32(bj) {
		goto dK
	}
	cT = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bi) <= uint32(bj) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cT | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cT | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778123, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cw
	jn = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(jn)%64) | base.I64_extend_i32_u(e+4)
	jo = base.I64_extend_i32_u(int32(4637)) << (uint(jn) % 64)
	hA = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = jo | base.I64_extend_i32_u(e+hA)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = jo | base.I64_extend_i32_u(e+8)
	ps = m.G0
	aH = ps - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 16778853
	pt = 1
	*(*uint16)(unsafe.Add(a, uint32(aH)+28)) = uint16(pt)
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = aH + hA
	Fn11145(m, aH+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	pr = m.G0
	aG = pr - 32
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cx
	jm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = jm | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = jm | base.I64_extend_i32_u(aG+12)
	Fn8594(m, 16778292, aG+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	if d == c {
		n = z
		goto e
	}
	goto g
dN:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	ph = *(*int32)(unsafe.Add(a, uint32(V)+8))
	pi = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ef != pj {
		goto T
	}
	pk = m.G0
	bn = pk - 16
	m.G0 = bn
	eg = 4
	hx = *(*int32)(unsafe.Add(a, uint32(b)))
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hy = hx << 1
	if uint32(eg) < uint32(hy) {
		goto dO
	}
	eh = eg
dP:
	Fn11529(m, bn+eg, hx, pl, eh, 4, 12)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if pm != 1 {
		goto dQ
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	po = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn8633(m, pn, po)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	hf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if hf == 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(d5)))
	hh = 2
	cz = hf << (uint(hh) % 32)
	d6 = int32(uint32(cz+-4) >> (uint(hh) % 32))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d6) <= uint32(o4-d7) {
		bZ = d7
		goto U
	}
	o5 = m.G0
	bm = o5 - 16
	m.G0 = bm
	d8 = d6 + d7
	if uint32(d6) <= uint32(d8) {
		goto dR
	}
	hi = 0
	Fn8633(m, hi, hi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	ha = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if uint32(a3) <= uint32(d0) {
		n = ha
		goto e
	}
	hb = dU + d0<<2
	oV = *(*int32)(unsafe.Add(a, uint32(hb)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(b)))
	if d1 != oW {
		goto V
	}
	oX = m.G0
	bl = oX - 16
	m.G0 = bl
	d2 = 4
	hc = *(*int32)(unsafe.Add(a, uint32(b)))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hd = hc << 1
	if uint32(d2) < uint32(hd) {
		goto dS
	}
	d3 = d2
dT:
	Fn11529(m, bl+d2, hc, oY, d3, 4, 12)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if oZ != 1 {
		goto dU
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn8633(m, o0, o1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	of = *(*int32)(unsafe.Add(a, uint32(V)+8))
	switch base.I32_ctz(of) {
	default:
		goto g
	case 1:
		goto dM
	case 2:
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
	case 12:
		goto d5
	case 13:
		goto d6
	case 14:
		goto d7
	case 15:
		goto d8
	case 16:
		goto d9
	case 17:
		goto ea
	}
dC:
	oc = m.G0
	aD = oc - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = N
	jj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = jj | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = jj | base.I64_extend_i32_u(aD+12)
	Fn8594(m, 16778292, aD+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	if g1&1 == 0 {
		goto g
	}
	n = z
	goto e
dW:
	if d == c {
		n = z
		goto e
	}
	if uint32(c) <= uint32(d) {
		goto ec
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if oS == oT {
		n = z
		goto e
	}
	goto g
dV:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if oQ == oR {
		n = z
		goto e
	}
	goto g
ea:
	oI = m.G0
	F = oI - 32
	m.G0 = F
	if uint32(c) <= uint32(d) {
		goto q
	}
	dX = l + d
	W = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	if W <= -1 {
		goto ed
	}
	g9 = W & 255
ee:
	oP = Fn11527(m, g9)
	a = m.M
	bk = oP&255 ^ 1
m:
	m.G0 = F + 32
	if bk&255 != 0 {
		n = z
		goto e
	}
	goto g
d9:
	oH = Fn11523(m, l, c, d)
	a = m.M
	if oH&255 != 0 {
		n = z
		goto e
	}
	goto g
d8:
	if uint32(c) <= uint32(d) {
		n = z
		goto e
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(oF)+uint32(_consts[59]))))
	if oG == 0 {
		n = z
		goto e
	}
	goto g
d7:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+uint32(_consts[59]))))
	if oE == 0 {
		n = z
		goto e
	}
	goto g
d6:
	oC = Fn11522(m, l, c, d)
	a = m.M
	if oC&255 != 0 {
		n = z
		goto e
	}
	goto g
d5:
	oB = Fn11521(m, l, c, d)
	a = m.M
	if oB&255 != 0 {
		n = z
		goto e
	}
	goto g
d4:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		g3 = 1
		goto ef
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+uint32(_consts[59]))))
	g3 = oA ^ 1
ef:
	if oy&1 == 0 {
		goto g
	}
	if g3&1 != 0 {
		n = z
		goto e
	}
	goto g
d3:
	if uint32(c) <= uint32(d) {
		goto g
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot)+uint32(_consts[59]))))
	if ou != 0 {
		goto g
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov)+uint32(_consts[59]))))
	if ow&1 != 0 {
		n = z
		goto e
	}
	goto g
d2:
	os = Fn11520(m, l, c, d)
	a = m.M
	if os&255 != 0 {
		n = z
		goto e
	}
	goto g
d1:
	or = Fn11519(m, l, c, d)
	a = m.M
	if or&255 != 0 {
		n = z
		goto e
	}
	goto g
d0:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		goto eg
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op)+uint32(_consts[59]))))
	if g2&255 == oq {
		n = z
		goto e
	}
	goto g
dZ:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		goto eb
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(om)+uint32(_consts[59]))))
	if g1&255 != on {
		n = z
		goto e
	}
	goto g
dY:
	if d == c {
		n = z
		goto e
	}
	if uint32(c) <= uint32(d) {
		goto eh
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch oi + -10 {
	case 0:
		goto ei
	default:
		goto g
	case 3:
		n = z
		goto e
	}
dX:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch og + -10 {
	case 0:
		n = z
		goto e
	default:
		goto g
	case 3:
	}
	if uint32(c) <= uint32(d) {
		n = z
		goto e
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if oh != 10 {
		n = z
		goto e
	}
	goto g
ei:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ok != 13 {
		n = z
		goto e
	}
	goto g
eh:
	oj = m.G0
	aE = oj - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = d
	jk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = jk | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = jk | base.I64_extend_i32_u(aE+12)
	Fn8594(m, 16778292, aE+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	if g2&1 == 0 {
		n = z
		goto e
	}
	goto g
q:
	bk = 1
	goto m
ej:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	bY = 0
	if uint32(W) < 4294967232 {
		bk = bY
		goto m
	}
	cy = c - d
	if 4294967264 <= uint32(W) {
		goto ek
	}
	dY = 2
el:
	if uint32(dY) <= uint32(cy) {
		g5 = dY
		goto W
	}
	bk = bY
	goto m
W:
	Fn8838(m, F+12, dX, g5)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if oJ != 0 {
		bk = bY
		goto m
	}
	oK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if oK == 0 {
		goto em
	}
	if 4294967264 <= uint32(W) {
		goto en
	}
	dZ = 2
eo:
	if uint32(dZ) <= uint32(cy) {
		g7 = dZ
		goto X
	}
	goto q
ep:
	if 4294967287 < uint32(W) {
		bk = bY
		goto m
	}
	g4 = 4
	if uint32(cy) < uint32(g4) {
		bk = bY
		goto m
	}
	g5 = g4
	goto W
ek:
	if 4294967280 <= uint32(W) {
		goto ep
	}
	dY = 3
	goto el
X:
	Fn8838(m, F+12, dX, g7)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if oL != 0 {
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = g8 + oM
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = g8
	Fn11528(m, F, F+24)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(F)))
	if oN != 1 {
		goto ej
	}
	oO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g9 = oO
	goto ee
eq:
	if 4294967287 < uint32(W) {
		goto q
	}
	g6 = 4
	if uint32(cy) < uint32(g6) {
		goto q
	}
	g7 = g6
	goto X
en:
	if 4294967280 <= uint32(W) {
		goto eq
	}
	dZ = 3
	goto eo
em:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	oU = m.G0
	aF = oU - 32
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = d
	jl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = jl | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = jl | base.I64_extend_i32_u(aF+12)
	Fn8594(m, 16778292, aF+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = o3 + d1*12
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = oV
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = d0
	he = 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = he
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1 + he
	if bD == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = bD
	n = ha
	goto e
dS:
	d3 = hd
	goto dT
dU:
	o2 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o2
	m.G0 = bl + 16
	goto V
U:
	if cz != 4 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	n = hg
	goto e
es:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = pb
	goto U
dR:
	d9 = 4
	hj = *(*int32)(unsafe.Add(a, uint32(b)))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hk = hj << 1
	if uint32(d8) < uint32(hk) {
		goto et
	}
	ea = d8
eu:
	if uint32(ea) < uint32(d9) {
		goto ev
	}
	eb = ea
ew:
	Fn11529(m, bm+d9, hj, o6, eb, 4, 12)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if o7 != 1 {
		goto ex
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn8633(m, o8, o9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	ea = hk
	goto eu
ev:
	eb = d9
	goto ew
ex:
	pa = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pa
	m.G0 = bm + 16
	goto es
er:
	hl = d5 + cz
	hm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hn = cz + -8
	ec = (int32(uint32(hn)>>2) + 1) & 3
	if ec != 0 {
		goto ey
	}
	hs = hl
	cB = bZ
ez:
	if uint32(hn) < 12 {
		hw = cB
		goto eA
	}
	b0 = hs
	O = hm + cB*12
	ht = cB
eB:
	hu = 4
	pd = *(*int32)(unsafe.Add(a, uint32(b0+-4)))
	*(*int32)(unsafe.Add(a, uint32(O+hu))) = pd
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	pe = *(*int32)(unsafe.Add(a, uint32(b0+-8)))
	*(*int32)(unsafe.Add(a, uint32(O+16))) = pe
	*(*int32)(unsafe.Add(a, uint32(O+12))) = cC
	pf = *(*int32)(unsafe.Add(a, uint32(b0+-12)))
	*(*int32)(unsafe.Add(a, uint32(O+28))) = pf
	*(*int32)(unsafe.Add(a, uint32(O+24))) = cC
	ee = b0 + -16
	pg = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(O+40))) = pg
	*(*int32)(unsafe.Add(a, uint32(O+36))) = cC
	hv = ht + hu
	if ee != d5+4 {
		b0 = ee
		O = O + 48
		ht = hv
		goto eB
	}
	hw = hv
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hw
	n = hg
	goto e
ey:
	ho = 12
	hp = hl
	cA = hm + bZ*ho
	hq = ec * ho
eC:
	ed = hp + -4
	pc = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = pc
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	hr = hq + -12
	if hr != 0 {
		hp = ed
		cA = cA + 12
		hq = hr
		goto eC
	}
	hs = ed
	cB = bZ + ec
	goto ez
T:
	pq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hz = pq + ef*12
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = ph
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef + 1
	n = pi
	goto e
dO:
	eh = hy
	goto dP
dQ:
	pp = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pp
	m.G0 = bn + 16
	goto T
dL:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cT | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cT | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778798, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	jq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jq | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = jq | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778798, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	jp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jp | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = jp | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778741, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hI = pL + ei*12
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = pD
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	el = ei + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	if el == hJ {
		goto i
	}
	hK = 2
	em = pC + bo<<(uint(hK)%32)
	hL = bp << (uint(hK) % 32)
	hM = el
eD:
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hN
	pM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = pM + hN*12
	bs = *(*int32)(unsafe.Add(a, uint32(en)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(en)))
	if pN != 1 {
		goto eE
	}
	if uint32(bp) <= uint32(bs) {
		goto eF
	}
	pO = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(em+bs<<2))) = pO
h:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if iw != 0 {
		hM = iw
		goto eD
	}
	goto i
bW:
	ek = hH
	goto bX
bY:
	pK = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pK
	m.G0 = br + 16
	goto E
eF:
	rj = m.G0
	aU = rj - 32
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bs
	jG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = jG | base.I64_extend_i32_u(aU+8)
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = jG | base.I64_extend_i32_u(aU+12)
	Fn8594(m, 16778292, aU+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	hO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hO) <= uint32(bs) {
		iu = hO
		iv = bs
		goto Y
	}
	P = bs
eG:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hP = P << 2
	cF = *(*int32)(unsafe.Add(a, uint32(pP+hP)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(b1) <= uint32(cF) {
		goto eH
	}
	if uint32(cE) <= uint32(cF) {
		goto eI
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ+cF<<2)))
	if pR == P {
		goto h
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b1
	if uint32(cE) <= uint32(b1) {
		goto eJ
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(pS+b1<<2))) = P
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hQ) <= uint32(P) {
		goto eK
	}
	pT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(pT+hP))) = b1
	pU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pU + 1
	hR = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(hR) <= uint32(P) {
		goto eL
	}
	pV = *(*int32)(unsafe.Add(a, uint32(B)+332))
	X = pV + P*20
	pW = *(*int32)(unsafe.Add(a, uint32(X)))
	switch pW {
	default:
	case 3:
		goto eM
	case 4:
		goto eN
	case 5:
		goto eO
	case 6:
		goto eP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bt = pY * P
	eo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = bt + eo
	if uint32(bu) < uint32(bt) {
		goto Z
	}
	if uint32(bK) < uint32(bu) {
		goto Z
	}
	if eo != bp {
		goto eQ
	}
	if hL == 0 {
		goto h
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, pZ+bt<<2, em, hL)
	goto h
Y:
	ri = m.G0
	aT = ri - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = iu
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = iv
	jF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = jF | base.I64_extend_i32_u(aT+8)
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = jF | base.I64_extend_i32_u(aT+12)
	Fn8594(m, 16778292, aT+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	iu = it
	iv = o
	goto Y
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	it = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(o) < uint32(it) {
		P = o
		goto eG
	}
	goto eR
eK:
	rh = m.G0
	aS = rh - 32
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = hQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = P
	jE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = jE | base.I64_extend_i32_u(aS+8)
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = jE | base.I64_extend_i32_u(aS+12)
	Fn8594(m, 16778292, aS+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	rg = m.G0
	aR = rg - 32
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eo
	jD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = jD | base.I64_extend_i32_u(aR+12)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = jD | base.I64_extend_i32_u(aR+8)
	Fn8594(m, 17041540, aR+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cL = 19772876
	rf = m.G0
	u = rf - 32
	m.G0 = u
	if uint32(bK) < uint32(bt) {
		goto eS
	}
	if uint32(bK) < uint32(bu) {
		goto eT
	}
	cU = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bt) <= uint32(bu) {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bu
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cU | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cU | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778123, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	jz = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(jz)%64) | base.I64_extend_i32_u(e+4)
	jA = base.I64_extend_i32_u(int32(4637)) << (uint(jz) % 64)
	is = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = jA | base.I64_extend_i32_u(e+is)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = jA | base.I64_extend_i32_u(e+8)
	rd = m.G0
	aQ = rd - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 16778853
	re = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ)+28)) = uint16(re)
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = aQ + is
	Fn11145(m, aQ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	rc = m.G0
	aP = rc - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cF
	jy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = jy | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = jy | base.I64_extend_i32_u(aP+12)
	Fn8594(m, 16778292, aP+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	if d == c {
		o = A
		goto f
	}
	goto h
eW:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	q2 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if eH != q4 {
		goto aa
	}
	q5 = m.G0
	by = q5 - 16
	m.G0 = by
	eI = 4
	ip = *(*int32)(unsafe.Add(a, uint32(b)))
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iq = ip << 1
	if uint32(eI) < uint32(iq) {
		goto eX
	}
	eJ = eI
eY:
	Fn11529(m, by+eI, ip, q6, eJ, 4, 12)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if q7 != 1 {
		goto eZ
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn8633(m, q8, q9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	h6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if h6 == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(ex)))
	h8 = 2
	cH = h6 << (uint(h8) % 32)
	ey = int32(uint32(cH+-4) >> (uint(h8) % 32))
	qP = *(*int32)(unsafe.Add(a, uint32(b)))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ey) <= uint32(qP-ez) {
		b3 = ez
		goto ab
	}
	qQ = m.G0
	bx = qQ - 16
	m.G0 = bx
	eA = ey + ez
	if uint32(ey) <= uint32(eA) {
		goto e0
	}
	h9 = 0
	Fn8633(m, h9, h9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	h1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	es = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if uint32(bp) <= uint32(es) {
		o = h1
		goto f
	}
	h2 = em + es<<2
	qG = *(*int32)(unsafe.Add(a, uint32(h2)))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qH = *(*int32)(unsafe.Add(a, uint32(b)))
	if et != qH {
		goto ac
	}
	qI = m.G0
	bw = qI - 16
	m.G0 = bw
	eu = 4
	h3 = *(*int32)(unsafe.Add(a, uint32(b)))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = h3 << 1
	if uint32(eu) < uint32(h4) {
		goto e1
	}
	ev = eu
e2:
	Fn11529(m, bw+eu, h3, qJ, ev, 4, 12)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if qK != 1 {
		goto e3
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	qM = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Fn8633(m, qL, qM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	A = *(*int32)(unsafe.Add(a, uint32(X)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	switch base.I32_ctz(p0) {
	default:
		goto h
	case 1:
		goto eV
	case 2:
		goto e4
	case 3:
		goto e5
	case 4:
		goto e6
	case 5:
		goto e7
	case 6:
		goto e8
	case 7:
		goto e9
	case 8:
		goto fa
	case 9:
		goto fb
	case 10:
		goto fc
	case 11:
		goto fd
	case 12:
		goto fe
	case 13:
		goto ff
	case 14:
		goto fg
	case 15:
		goto fh
	case 16:
		goto fi
	case 17:
		goto fj
	}
eL:
	pX = m.G0
	aM = pX - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = P
	jv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = jv | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = jv | base.I64_extend_i32_u(aM+12)
	Fn8594(m, 16778292, aM+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	if hS&1 == 0 {
		goto h
	}
	o = A
	goto f
e5:
	if d == c {
		o = A
		goto f
	}
	if uint32(c) <= uint32(d) {
		goto fl
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if qD == qE {
		o = A
		goto f
	}
	goto h
e4:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if qB == qC {
		o = A
		goto f
	}
	goto h
fj:
	qt = m.G0
	G = qt - 32
	m.G0 = G
	if uint32(c) <= uint32(d) {
		goto r
	}
	ep = l + d
	Y = int32(*(*int8)(unsafe.Add(a, uint32(ep))))
	if Y <= -1 {
		goto fm
	}
	h0 = Y & 255
fn:
	qA = Fn11527(m, h0)
	a = m.M
	bv = qA&255 ^ 1
n:
	m.G0 = G + 32
	if bv&255 != 0 {
		o = A
		goto f
	}
	goto h
fi:
	qs = Fn11523(m, l, c, d)
	a = m.M
	if qs&255 != 0 {
		o = A
		goto f
	}
	goto h
fh:
	if uint32(c) <= uint32(d) {
		o = A
		goto f
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq)+uint32(_consts[59]))))
	if qr == 0 {
		o = A
		goto f
	}
	goto h
fg:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+uint32(_consts[59]))))
	if qp == 0 {
		o = A
		goto f
	}
	goto h
ff:
	qn = Fn11522(m, l, c, d)
	a = m.M
	if qn&255 != 0 {
		o = A
		goto f
	}
	goto h
fe:
	qm = Fn11521(m, l, c, d)
	a = m.M
	if qm&255 != 0 {
		o = A
		goto f
	}
	goto h
fd:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		hU = 1
		goto fo
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+uint32(_consts[59]))))
	hU = ql ^ 1
fo:
	if qj&1 == 0 {
		goto h
	}
	if hU&1 != 0 {
		o = A
		goto f
	}
	goto h
fc:
	if uint32(c) <= uint32(d) {
		goto h
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[59]))))
	if qf != 0 {
		goto h
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(qg)+uint32(_consts[59]))))
	if qh&1 != 0 {
		o = A
		goto f
	}
	goto h
fb:
	qd = Fn11520(m, l, c, d)
	a = m.M
	if qd&255 != 0 {
		o = A
		goto f
	}
	goto h
fa:
	qc = Fn11519(m, l, c, d)
	a = m.M
	if qc&255 != 0 {
		o = A
		goto f
	}
	goto h
e9:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		goto fp
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+uint32(_consts[59]))))
	if hT&255 == qb {
		o = A
		goto f
	}
	goto h
e8:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(p6)+uint32(_consts[59]))))
	if uint32(c) <= uint32(d) {
		goto fk
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(p7)+uint32(_consts[59]))))
	if hS&255 != p8 {
		o = A
		goto f
	}
	goto h
e7:
	if d == c {
		o = A
		goto f
	}
	if uint32(c) <= uint32(d) {
		goto fq
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch p3 + -10 {
	case 0:
		goto fr
	default:
		goto h
	case 3:
		o = A
		goto f
	}
e6:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch p1 + -10 {
	case 0:
		o = A
		goto f
	default:
		goto h
	case 3:
	}
	if uint32(c) <= uint32(d) {
		o = A
		goto f
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if p2 != 10 {
		o = A
		goto f
	}
	goto h
fr:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if p5 != 13 {
		o = A
		goto f
	}
	goto h
fq:
	p4 = m.G0
	aN = p4 - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = d
	jw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = jw | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = jw | base.I64_extend_i32_u(aN+12)
	Fn8594(m, 16778292, aN+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	if hT&1 == 0 {
		o = A
		goto f
	}
	goto h
r:
	bv = 1
	goto n
fs:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	b2 = 0
	if uint32(Y) < 4294967232 {
		bv = b2
		goto n
	}
	cG = c - d
	if 4294967264 <= uint32(Y) {
		goto ft
	}
	eq = 2
fu:
	if uint32(eq) <= uint32(cG) {
		hW = eq
		goto ad
	}
	bv = b2
	goto n
ad:
	Fn8838(m, G+12, ep, hW)
	a = m.M
	qu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if qu != 0 {
		bv = b2
		goto n
	}
	qv = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if qv == 0 {
		goto fv
	}
	if 4294967264 <= uint32(Y) {
		goto fw
	}
	er = 2
fx:
	if uint32(er) <= uint32(cG) {
		hY = er
		goto ae
	}
	goto r
fy:
	if 4294967287 < uint32(Y) {
		bv = b2
		goto n
	}
	hV = 4
	if uint32(cG) < uint32(hV) {
		bv = b2
		goto n
	}
	hW = hV
	goto ad
ft:
	if 4294967280 <= uint32(Y) {
		goto fy
	}
	eq = 3
	goto fu
ae:
	Fn8838(m, G+12, ep, hY)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if qw != 0 {
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	qx = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = hZ + qx
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = hZ
	Fn11528(m, G, G+24)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(G)))
	if qy != 1 {
		goto fs
	}
	qz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h0 = qz
	goto fn
fz:
	if 4294967287 < uint32(Y) {
		goto r
	}
	hX = 4
	if uint32(cG) < uint32(hX) {
		goto r
	}
	hY = hX
	goto ae
fw:
	if 4294967280 <= uint32(Y) {
		goto fz
	}
	er = 3
	goto fx
fv:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	qF = m.G0
	aO = qF - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = d
	jx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = jx | base.I64_extend_i32_u(aO+8)
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = jx | base.I64_extend_i32_u(aO+12)
	Fn8594(m, 16778292, aO+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	qO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = qO + et*12
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = qG
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = es
	h5 = 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et + h5
	if bD == 0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = bD
	o = h1
	goto f
e1:
	ev = h4
	goto e2
e3:
	qN = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qN
	m.G0 = bw + 16
	goto ac
ab:
	if cH != 4 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	o = h7
	goto f
fB:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b3 = qW
	goto ab
e0:
	eB = 4
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	qR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ib = ia << 1
	if uint32(eA) < uint32(ib) {
		goto fC
	}
	eC = eA
fD:
	if uint32(eC) < uint32(eB) {
		goto fE
	}
	eD = eC
fF:
	Fn11529(m, bx+eB, ia, qR, eD, 4, 12)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if qS != 1 {
		goto fG
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn8633(m, qT, qU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	eC = ib
	goto fD
fE:
	eD = eB
	goto fF
fG:
	qV = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qV
	m.G0 = bx + 16
	goto fB
fA:
	ic = ex + cH
	id = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ie = cH + -8
	eE = (int32(uint32(ie)>>2) + 1) & 3
	if eE != 0 {
		goto fH
	}
	ik = ic
	cJ = b3
fI:
	if uint32(ie) < 12 {
		io = cJ
		goto fJ
	}
	b4 = ik
	Q = id + cJ*12
	il = cJ
fK:
	im = 4
	qY = *(*int32)(unsafe.Add(a, uint32(b4+-4)))
	*(*int32)(unsafe.Add(a, uint32(Q+im))) = qY
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	qZ = *(*int32)(unsafe.Add(a, uint32(b4+-8)))
	*(*int32)(unsafe.Add(a, uint32(Q+16))) = qZ
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = cK
	q0 = *(*int32)(unsafe.Add(a, uint32(b4+-12)))
	*(*int32)(unsafe.Add(a, uint32(Q+28))) = q0
	*(*int32)(unsafe.Add(a, uint32(Q+24))) = cK
	eG = b4 + -16
	q1 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(Q+40))) = q1
	*(*int32)(unsafe.Add(a, uint32(Q+36))) = cK
	in = il + im
	if eG != ex+4 {
		b4 = eG
		Q = Q + 48
		il = in
		goto fK
	}
	io = in
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = io
	o = h7
	goto f
fH:
	ig = 12
	ih = ic
	cI = id + b3*ig
	ii = eE * ig
fL:
	eF = ih + -4
	qX = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(cI+4))) = qX
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	ij = ii + -12
	if ij != 0 {
		ih = eF
		cI = cI + 12
		ii = ij
		goto fL
	}
	ik = eF
	cJ = b3 + eE
	goto fI
aa:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = rb + eH*12
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = q2
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH + 1
	o = q3
	goto f
eX:
	eJ = iq
	goto eY
eZ:
	ra = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ra
	m.G0 = by + 16
	goto aa
eU:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cU | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cU | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778798, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	jC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jC | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jC | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778798, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	jB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jB | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jB | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778741, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cV | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cV | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778798, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bJ
	jI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jI | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = jI | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778798, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bJ
	jH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jH | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = jH | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778741, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cW | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cW | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778798, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bC
	jK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jK | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = jK | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778798, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bC
	jJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jJ | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = jJ | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778741, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
