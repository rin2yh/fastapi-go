//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p48"
	"unsafe"
)

func Fn741(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, hN, b, cu, cv, bs, bt, cw, bu, cx, bv, cy, hO, hP, cz, aL int32
	var cA, aM, hQ, bw, hR, aN, cB, bx, by, cC, bz, cD, aO, cE, al, hS int32
	var cF, cG, hT, hU, hV, n, d, s, am, cH, cI, cJ, hW, bA, hX, an int32
	var cK, cL, hY, hZ, h0, cM, bB, cN, Z, h1, cO, h2, cP, h3, h4, z int32
	var bC, cQ, cR, cS, h5, h6, aP, bD, cT, cU, cV, cW, ad, cX, ao, cY int32
	var A, cZ, c0, c1, c2, c3, h7, h8, h9, ia, c4, c5, c6, c7, c8, c9 int32
	var ib, ic, da, ae, db, dc, dd, de, bE, df, id, bF, ie, ap, dg, dh int32
	var ig, ih, ii, di, H, ij, ik, aQ, bG, dj, dk, dl, dm, dn, do, aq int32
	var dp, il, aR, dq, dr, ds, dt, du, dv, dw, dx, t, f, dy, im, bH int32
	var in, ar, dz, dA, dB, io, ip, iq, bI, ir, bJ, as, dC, dD, dE, dF int32
	var dG, is, bK, it, at, dH, dI, iu, iv, iw, dJ, bL, R, ix, iy, aS int32
	var aT, dK, dL, dM, dN, dO, au, af, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var iz, bM, aU, dX, c, dY, dZ, iA, bN, iB, av, d0, d1, iC, iD, iE int32
	var d2, bO, S, iF, iG, aV, bP, d3, d4, d5, d6, d7, d8, aw, ag, B int32
	var d9, ea, eb, ec, bQ, ed, iH, iI, iJ, iK, ee, ef, eg, eh, ei, ej int32
	var ek, iL, iM, el, bR, em, en, eo, ep, iN, bS, iO, ax, eq, er, iP int32
	var iQ, iR, es, I, iS, et, iT, eu, iU, iV, C, bT, ev, ew, iW, iX int32
	var aW, aX, ex, ey, ez, eA, eB, eC, ay, ah, D, eD, eE, eF, eG, eH int32
	var eI, iY, iZ, i0, i1, eJ, eK, eL, eM, eN, aY, eO, i2, i3, eP, bU int32
	var eQ, eR, eS, i4, i5, T, eT, i6, eU, i7, eV, i8, i9, J, eW, eX int32
	var ja, jb, aZ, bV, eY, eZ, e0, e1, e2, e3, az, e4, jc, jd, e5, e6 int32
	var K, je, jf, jg, jh, e7, e8, e9, fa, fb, fc, fd, ji, jj, fe, bW int32
	var ff, fg, jk, fh, fi, fj, jl, jm, L, fk, jn, jo, a0, bX, fl, fm int32
	var fn, fo, fp, fq, aA, bY, aB, fr, fs, bZ, ft, fu, e, jp, jq, b0 int32
	var fv, fw, b1, fx, fy, b2, a1, jr, js, fz, aC, fA, fB, fC, jt, ju int32
	var b3, fD, fE, fF, fG, jv, jw, N, fH, jx, jy, a2, b4, fI, fJ, fK int32
	var fL, fM, aD, b5, fN, l, fO, fP, fQ, b6, jz, jA, U, jB, jC, b7 int32
	var b8, fR, fS, fT, fU, fV, b9, aE, fW, E, fX, fY, fZ, f0, jD, jE int32
	var jF, jG, f1, f2, f3, f4, f5, f6, jH, f7, jI, f8, jJ, jK, u, V int32
	var f9, jL, jM, ai, aa, ga, ca, gb, gc, gd, ge, jN, jO, v, jP, jQ int32
	var O, jR, jS, a3, cb, gf, gg, gh, gi, aF, cc, gj, gk, aG, gl, gm int32
	var gn, gp, gq, gr, gs, aH, gt, jT, jU, cd, gu, gv, gw, ce, cf, cg int32
	var aI, P, gx, gy, gz, gA, jV, jW, jX, jY, jZ, ch, gB, gC, j0, ci int32
	var j1, j2, j3, gD, j4, j5, j6, j7, j8, aJ, gE, gF, gG, gH, gI, gJ int32
	var gK, j9, ka, kb, kc, kd, cj, gL, gM, ck, gN, gO, gP, ke, kf, W int32
	var kg, gQ, kh, gR, ki, kj, F, gS, gT, gU, kk, gV, kl, gW, km, kn int32
	var a4, ko, kp, kq, a5, cl, gX, gY, gZ, g0, aj, g1, g2, g3, kr, ab int32
	var g4, ks, kt, cm, g5, g6, g7, g8, g9, ha, hb, hc, hd, ku, kv, he int32
	var cn, hf, hg, co, cp, cq, o, p, q, r, hh, hi, hj, hk, g, h int32
	var i, j, k, a6, hl, hm, a7, a8, a9, ba, bb, hn, ho, w, x, y int32
	var G, bc, hp, hq, bd, hr, hs, ht, cr, be, bf, bg, bh, hu, hv, Q int32
	var X, Y, kw, cs, bi, ct, bj, hw, ac, ak, hx, hy, bk, hz, hA, bl int32
	var hB, hC, bm, hD, hE, hF, bn, kx, ky, kz, bo, hG, hH, bp, hI, hJ int32
	var bq, hK, hL, hM, aK int32
	var kA, kB int64
	_, _, _ = hS, hV, kz
	br = 0
	hN = m.G0
	b = hN - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cu = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kB
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == br {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto h
	}
	if bs == 0 {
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
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 33814
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21106
	hS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a7
	}
	cF = al + 4536
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 2 {
		goto a9
	}
	cG = 3
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hT = m.G13
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, al+104387, b)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp == 0 {
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hI {
		goto i
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hJ
	if hJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
i:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto j
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hK {
		goto j
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hL
	if hL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
j:
	hM = m.G1
	Fn2460(m, hM+33763, 1144, hM+2690)
	a = m.M
	aK = 0
g:
	m.G0 = b + 128
	return aK
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == 0 {
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 33814
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 21106
	kx = m.G13
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, bn+104387, b+32)
	a = m.M
	goto h
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cI + 1
bc:
	cJ = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[3])))
	hX = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bA, hX)
	a = m.M
	if an == 0 {
		goto bd
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	Z = an
bf:
	h1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[4])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if cP == 0 {
		goto bg
	}
	h3 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, Z, cO)
	a = m.M
	z = h3
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bC = 1145
	if z == 0 {
		hh = s
		hi = n
		hj = bC
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	h5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h6 = m.G22
	if h5 == h6 {
		goto bi
	}
	ad = cS
	cX = b + 68
	ao = z
	cY = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	A = Fn2447(m, ao, cX, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if ad == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	if A != 0 {
		goto bk
	}
	g = 0
	h = s
	i = c3
	j = n
	k = bC
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		goto l
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hm
	if hm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if i == 0 {
		w = g
		x = h
		y = j
		G = k
		goto c
	}
	a7 = g
	a8 = h
	a9 = i
	ba = j
	bb = k
bl:
	hn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hn {
		w = a7
		x = a8
		y = ba
		G = bb
		goto c
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ho
	if ho != 0 {
		w = a7
		x = a8
		y = ba
		G = bb
		goto c
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a7
	x = a8
	y = ba
	G = bb
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto m
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hp {
		goto m
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hq
	if hq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bd == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	ht = m.G1
	Fn2460(m, ht+33763, G, ht+2690)
	a = m.M
	cr = 0
	if w == cr {
		Q = x
		X = cr
		Y = y
		goto d
	}
	be = w
	bf = x
	bg = cr
	bh = y
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hu {
		Q = bf
		X = bg
		Y = bh
		goto d
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hv
	if hv != 0 {
		Q = bf
		X = bg
		Y = bh
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	Q = bf
	X = bg
	Y = bh
d:
	kw = *(*int32)(unsafe.Add(a, uint32(Q)))
	cs = Q
	bi = X
	ct = kw
	bj = Y
bn:
	if 1073741823 < ct {
		ac = bi
		ak = bj
		goto o
	}
	hw = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hw
	if hw != 0 {
		ac = bi
		ak = bj
		goto o
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	ac = bi
	ak = bj
o:
	hx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hx {
		goto L
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hy
	if hy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		aK = ac
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hD {
		aK = ac
		goto g
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hE
	if hE != 0 {
		aK = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aK = ac
	goto g
D:
	switch l2 + -2 {
	case 0:
		bx = br
		goto M
	case 1:
		goto bo
	default:
		goto a6
	}
E:
	hO = m.G1
	hP = Fn2662(m, l3, l1+l2<<2, b+64, b+88, l2, bs, hO+33814)
	a = m.M
	if hP < 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cz != 0 {
		aM = cz
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cA + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = aL
bp:
	if 1 < uint32(l2) {
		n = aM
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if hQ == 0 {
		hF = l2
		goto H
	}
	bw = l2 + 1
	if bw == 2 {
		n = aM
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+88+bw<<2)))
	if hR == 0 {
		hF = bw
		goto H
	}
	n = aM
	goto e
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cy {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cy + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	goto E
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	goto F
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	goto G
M:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cC {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cC + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	if bx != 0 {
		n = bx
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cE + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	n = aO
	goto e
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cB {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cB + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	bx = aN
	goto M
a7:
	cF = al + 5039
	goto a8
a9:
	cG = 2
	goto ba
bd:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto N
	}
	hY = m.G17
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, cL, hZ)
	a = m.M
	if h0 != 0 {
		goto by
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = cM
bz:
	g = 0
	h = s
	i = cN
	j = n
	k = 1145
	goto a
N:
	bB = Fn2463(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	if bB != 0 {
		Z = bB
		goto bf
	}
	cN = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bg:
	h4 = m.Env.PyObject_GetAttr(m, Z, cO)
	a = m.M
	z = h4
	goto bh
I:
	hk = 0
	g = hk
	h = hh
	i = hk
	j = hi
	k = hj
	goto a
bi:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cT {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cT + 1
bA:
	cU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ad = bD
	cX = b + 64
	ao = aP
	cY = 2
	goto bj
bk:
	h7 = m.G12
	if A == h7 {
		goto P
	}
	h8 = m.G11
	if A == h8 {
		goto P
	}
	h9 = m.G5
	if A != h9 {
		goto bC
	}
P:
	ia = m.G12
	c6 = base.B2i32(A == ia)
bD:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c6 != 0 {
		goto bE
	}
	t = n
	f = s
bF:
	dy = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[7])))
	in = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, im, bH, in)
	a = m.M
	if ar == 0 {
		goto bG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dz < 1073741824 {
		goto bH
	}
	if t != ar {
		goto r
	}
R:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	dG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[2])))
	bK = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[6])))
	it = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, is, bK, it)
	a = m.M
	if at == dF {
		goto bI
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dH + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	R = at
bK:
	ix = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iy = m.G22
	if ix == iy {
		goto bL
	}
	dO = -2147483647
	au = R
	af = 0
	dP = b + 68
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	dQ = Fn2447(m, au, dP, dO)
	a = m.M
	if af == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dS
	if dS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	if dQ == dW {
		cq = dT
		goto t
	}
	iz = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = iz
	aU = dQ
bN:
	if 1073741823 < bM {
		c = aU
		goto u
	}
	dX = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		c = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = aU
u:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dY
	dZ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[2])))
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[8])))
	iB = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bN, iB)
	a = m.M
	if av == dY {
		goto bO
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d0 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	S = av
bQ:
	iF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iG = m.G22
	if iF == iG {
		goto bR
	}
	d7 = -2147483647
	d8 = b + 68
	aw = S
	ag = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	B = Fn2447(m, aw, d8, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if ag == 0 {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto v
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	eb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eb {
		goto T
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ec
	if ec != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	ed = 1153
	if B == bQ {
		o = bQ
		p = c
		q = ed
		r = f
		goto b
	}
	iH = m.G12
	if B == iH {
		goto U
	}
	iI = m.G11
	if B == iI {
		goto U
	}
	iJ = m.G5
	if B != iJ {
		goto bT
	}
U:
	iK = m.G12
	eg = base.B2i32(B == iK)
bU:
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ej
	if eg == ej {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	el = 0
	bR = m.Env.PyObject_VectorcallMethod(m, iM, b+64, int32(-2147483646), el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bR != 0 {
		goto bX
	}
	o = el
	p = c
	q = 1154
	r = f
b:
	g = 0
	h = r
	i = o
	j = p
	k = q
	goto a
bC:
	c4 = 0
	c5 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c4 <= c5 {
		c6 = c5
		goto bD
	}
	g = 0
	h = s
	i = c4
	j = n
	k = bC
	goto a
X:
	o = 0
	p = n
	q = 1149
	r = ae
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c9 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	da = 0
	ae = m.Env.PyObject_VectorcallMethod(m, ic, b+64, int32(-2147483646), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto Y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ae == 0 {
		g = 0
		h = s
		i = da
		j = n
		k = 1146
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	df = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[6])))
	ie = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, id, bF, ie)
	a = m.M
	if ap == bE {
		goto bZ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		H = ap
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg + 1
	H = ap
aa:
	ij = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ik = m.G22
	if ij == ik {
		goto b0
	}
	dn = -2147483647
	do = 0
	aq = H
	dp = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	il = Fn2447(m, aq, dp, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = il
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dv != 0 {
		goto b2
	}
	w = ds
	x = ae
	y = n
	G = 1149
	goto c
bZ:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto b3
	}
	ig = m.G17
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, dh, ih)
	a = m.M
	if ii == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	di = Fn2463(m, bF)
	a = m.M
	if di == 0 {
		goto X
	}
	H = di
	goto aa
b0:
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	bG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dj + 1
b4:
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto ac
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	dn = 2
	do = aQ
	aq = bG
	dp = b + 64
	goto b1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto ad
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = dv
	f = ae
	goto bF
t:
	g = 0
	h = f
	i = cq
	j = t
	k = 1151
	goto a
x:
	cq = 0
	goto t
r:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if dD <= 1073741823 {
		goto b6
	}
	c = t
	goto u
ae:
	if 1073741823 < bJ {
		goto af
	}
	dC = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if t == as {
		goto R
	}
	goto r
bG:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto b7
	}
	io = m.G17
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dB, ip)
	a = m.M
	if iq == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	bI = Fn2463(m, bH)
	a = m.M
	if bI == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ir
	as = bI
	goto ae
bH:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	bJ = dA
	as = ar
	goto ae
af:
	if t == as {
		goto R
	}
	goto r
b6:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	bM = dE
	aU = t
	goto bN
bI:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto ag
	}
	iu = m.G17
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, dI, iv)
	a = m.M
	if iw != 0 {
		goto b8
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	cq = dJ
	goto t
ag:
	bL = Fn2463(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	if bL == 0 {
		goto x
	}
	R = bL
	goto bK
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bL:
	aS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dK + 1
b9:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	dO = 2
	au = aT
	af = aS
	dP = b + 64
	goto bM
bO:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ai
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d1, iD)
	a = m.M
	if iE != 0 {
		goto cb
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	o = d2
	p = c
	q = 1153
	r = f
	goto b
ai:
	bO = Fn2463(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	if bO != 0 {
		S = bO
		goto bQ
	}
	o = 0
	p = c
	q = 1153
	r = f
	goto b
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d3 + 1
cc:
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d4 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d4 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	d7 = 2
	d8 = b + 64
	aw = aV
	ag = bP
	goto bS
bT:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if ef < ee {
		o = ee
		p = c
		q = ed
		r = f
		goto b
	}
	eg = ef
	goto bU
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	bS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[3])))
	iO = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bS, iO)
	a = m.M
	if ax == eo {
		goto ce
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eq {
		I = ax
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq + 1
	I = ax
ak:
	iS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[10])))
	iT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eu == 0 {
		goto cf
	}
	iU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, I, et)
	a = m.M
	C = iU
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bT = 1156
	if C == 0 {
		o = I
		p = c
		q = bT
		r = f
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	iW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iX = m.G22
	if iW == iX {
		goto ch
	}
	eB = -2147483647
	eC = b + 68
	ay = C
	ah = 0
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	D = Fn2447(m, ay, eC, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	if ah == 0 {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eG {
		goto am
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH
	if eH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	if D == eI {
		o = eF
		p = c
		q = bT
		r = f
		goto b
	}
	iY = m.G12
	if D == iY {
		goto an
	}
	iZ = m.G11
	if D == iZ {
		goto an
	}
	i0 = m.G5
	if D != i0 {
		goto cj
	}
an:
	i1 = m.G12
	eL = base.B2i32(D == i1)
ck:
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto ao
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eN
	if eN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ao:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if eL == aY {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eP = 0
	bU = m.Env.PyObject_VectorcallMethod(m, i3, b+64, int32(-2147483646), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto ap
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bU != 0 {
		goto cn
	}
	o = eP
	p = c
	q = 1157
	r = f
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bR
	Y = c
	goto d
aq:
	o = 0
	p = c
	q = 1156
	r = f
	goto b
ce:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto co
	}
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, er, iQ)
	a = m.M
	if iR == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	es = Fn2463(m, bS)
	a = m.M
	if es == 0 {
		goto aq
	}
	I = es
	goto ak
cf:
	iV = m.Env.PyObject_GetAttr(m, I, et)
	a = m.M
	C = iV
	goto cg
ch:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex + 1
cp:
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ez = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	eB = 2
	eC = b + 64
	ay = aX
	ah = aW
	goto ci
cj:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eK < eJ {
		o = eJ
		p = c
		q = bT
		r = f
		goto b
	}
	eL = eK
	goto ck
cl:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eS
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	T = Fn2441(m, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	eT = 1159
	if T == eS {
		o = aY
		p = c
		q = eT
		r = f
		goto b
	}
	i6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[12])))
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eV == 0 {
		goto cr
	}
	i8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, T, eU)
	a = m.M
	J = i8
cs:
	if J == 0 {
		o = aY
		p = c
		q = eT
		r = f
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto as
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = m.G22
	if ja == jb {
		goto ct
	}
	e2 = -2147483647
	e3 = 0
	az = J
	e4 = b + 68
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	jc = Fn2447(m, az, e4, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2410(m, jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K != 0 {
		goto cv
	}
	w = 0
	x = f
	y = c
	G = 1159
	goto c
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bU
	Y = c
	goto d
cr:
	i9 = m.Env.PyObject_GetAttr(m, T, eU)
	a = m.M
	J = i9
	goto cs
ct:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eY + 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eZ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eZ + 1
cx:
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto au
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	e2 = 2
	e3 = aZ
	az = bV
	e4 = b + 64
	goto cu
cv:
	je = m.G12
	if K == je {
		goto av
	}
	jf = m.G11
	if K == jf {
		goto av
	}
	jg = m.G5
	if K != jg {
		goto cy
	}
av:
	jh = m.G12
	e9 = base.B2i32(K == jh)
cz:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fc
	if e9 == fc {
		goto cA
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fd + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fe = 0
	bW = m.Env.PyObject_VectorcallMethod(m, jj, b+64, int32(-2147483646), fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto ax
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fg
	if fg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	if bW != 0 {
		goto cC
	}
	w = fe
	x = f
	y = c
	G = 1160
	goto c
cy:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if e7 <= e8 {
		e9 = e8
		goto cz
	}
	o = e7
	p = c
	q = 1159
	r = f
	goto b
cA:
	jk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if fh&536870912 == 0 {
		goto cD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if fi <= 1073741823 {
		goto cE
	}
	ac = f
	ak = c
	goto o
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bW
	Y = c
	goto d
cD:
	if fh&268435456 != 0 {
		goto cF
	}
	e = f
z:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[14])))
	b0 = Fn2441(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	if b0 != 0 {
		goto cG
	}
	w = 0
	x = e
	y = c
	G = 1169
	goto c
cE:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	cs = f
	bi = f
	ct = fj
	bj = c
	goto bn
cF:
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[14])))
	L = Fn2441(m, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	fk = 1167
	if L == 0 {
		o = 0
		p = c
		q = fk
		r = f
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jo = m.G22
	if jn == jo {
		goto cH
	}
	fp = -2147483647
	fq = b + 68
	aA = L
	bY = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	aB = Fn2447(m, aA, fq, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	Fn2410(m, bY)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	if aB == bZ {
		o = bZ
		p = c
		q = fk
		r = f
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		e = aB
		goto z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		e = aB
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = aB
	goto z
cH:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fl {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fl + 1
cJ:
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fm + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto az
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	fp = 2
	fq = b + 64
	aA = a0
	bY = bX
	goto cI
cG:
	fv = m.Env.PyObject_IsInstance(m, e, b0)
	a = m.M
	if fv == -1 {
		fw = 0
		g = fw
		h = e
		i = fw
		j = c
		k = 1169
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	if fv == b2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
	if a1 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 2
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fz = 0
	aC = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fC = 1170
	if aC != 0 {
		goto cM
	}
	g = 0
	h = e
	i = fz
	j = c
	k = fC
	goto a
cL:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[16])))
	N = Fn2441(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	fH = 1172
	if N != 0 {
		goto cN
	}
	g = 0
	h = e
	i = b2
	j = c
	k = fH
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b3 = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aD
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fF {
		goto aE
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fG
	if fG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	if b3 == 0 {
		hh = e
		hi = c
		hj = fC
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = e
	X = b3
	Y = c
	goto d
cN:
	jx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jy = m.G22
	if jx == jy {
		goto cO
	}
	fM = b + 68
	aD = N
	b5 = 0
	fN = -2147483648
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	l = Fn2447(m, aD, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	Fn2410(m, b5)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	if l != 0 {
		goto cQ
	}
	g = 0
	h = e
	i = fQ
	j = c
	k = fH
	goto a
cO:
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fI {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fI + 1
cR:
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	fM = b + 64
	aD = a2
	b5 = b4
	fN = 1
	goto cP
cQ:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[18])))
	U = Fn2441(m, jA)
	a = m.M
	if U == 0 {
		w = l
		x = e
		y = c
		G = 1174
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jC = m.G22
	if jB == jC {
		goto cT
	}
	fV = b + 68
	b9 = b6
	aE = U
	fW = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	E = Fn2447(m, aE, fV, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	Fn2410(m, b9)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fY {
		goto aH
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fZ
	if fZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	f0 = 1174
	if E == 0 {
		g = l
		h = e
		i = fX
		j = c
		k = f0
		goto a
	}
	jD = m.G12
	if E == jD {
		goto aI
	}
	jE = m.G11
	if E == jE {
		goto aI
	}
	jF = m.G5
	if E != jF {
		goto cV
	}
aI:
	jG = m.G12
	f3 = base.B2i32(E == jG)
cW:
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f4 {
		goto aJ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f5
	if f5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
	if f3 == f6 {
		goto aK
	}
	jH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[19])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if f8 == 0 {
		goto cX
	}
	jJ = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	u = jJ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	V = 1175
	if u != 0 {
		goto cZ
	}
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
cT:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fR {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fR + 1
c0:
	fS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fS {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fS + 1
c1:
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aL:
	fV = b + 64
	b9 = b8
	aE = b7
	fW = 3
	goto cU
cV:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f2 < f1 {
		g = l
		h = e
		i = f1
		j = c
		k = f0
		goto a
	}
	f3 = f2
	goto cW
A:
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	be = l
	bf = e
	bg = co
	bh = c
	goto bm
aK:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[20])))
	cj = Fn2441(m, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	gL = 1178
	if cj != 0 {
		goto c2
	}
	g = l
	h = e
	i = 0
	j = c
	k = gL
	goto a
cX:
	jK = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	u = jK
	goto cY
cZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f9 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ai = 0
	aa = m.Env.PyObject_VectorcallMethod(m, jM, b+64, int32(-2147483646), ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		goto B
	}
	ca = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		gc = ca
		goto c4
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gb {
		goto B
	}
	gc = gb
c4:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	if aa == ge {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[22])))
	v = Fn2780(m, aa, jO)
	a = m.M
	if v == 0 {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[23])))
	O = Fn2780(m, aa, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	if O == 0 {
		goto aM
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jS = m.G22
	if jR == jS {
		goto c5
	}
	aF = O
	cc = 0
	gj = b + 68
	gk = -2147483648
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	aG = Fn2447(m, aF, gj, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	Fn2410(m, cc)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gl {
		goto aN
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gm
	if gm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gn
	if aG == gn {
		goto aM
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gp {
		goto aO
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gq
	if gq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aP
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, aH, b+112, b+108, b+104)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cd = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if cd != 0 {
		goto c8
	}
	gw = m.G1
	Fn2460(m, gw+33763, 1176, gw+2690)
	a = m.M
	Fn2770(m, aH, b+124, b+116, b+120)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	aI = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aI == 0 {
		goto C
	}
	P = Fn2496(m, v, aI)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gx {
		goto aR
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gy
	if gy != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	gz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gz {
		goto aS
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gA
	if gA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	if P == 0 {
		goto C
	}
	jV = m.G12
	if P == jV {
		goto aT
	}
	jW = m.G11
	if P == jW {
		goto aT
	}
	jX = m.G5
	if P != jX {
		goto c9
	}
aT:
	jY = m.G12
	ch = base.B2i32(P == jY)
da:
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto aU
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	if ch < 0 {
		goto C
	}
	if ch != 0 {
		goto db
	}
	j0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, j0, ce, cf, cg)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
C:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2774(m, aH, j1, j2, j3)
	a = m.M
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
db:
	Fn2410(m, ce)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	Fn2410(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gK
	Fn2410(m, cg)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2774(m, aH, j9, ka, kb)
	a = m.M
	goto aK
aM:
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = l
	h = e
	i = ai
	j = c
	k = V
	goto a
c5:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gf + 1
dc:
	gg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gg + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	gh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	aF = a3
	cc = cb
	gj = b + 64
	gk = 1
	goto c6
c8:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2774(m, aH, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[25])))
	aJ = Fn2496(m, v, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if aJ == 0 {
		g = l
		h = e
		i = gD
		j = c
		k = V
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	co = cd
	cp = b + 104
	goto A
c9:
	jZ = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ch = jZ
	goto da
c2:
	gM = m.Env.PyObject_IsInstance(m, e, cj)
	a = m.M
	if gM == -1 {
		g = l
		h = e
		i = 0
		j = c
		k = gL
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gN {
		goto aY
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gO
	if gO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aY:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gP
	if gM == gP {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[26])))
	W = Fn2441(m, kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	if W != 0 {
		goto df
	}
	w = l
	x = e
	y = c
	G = 1179
	goto c
dg:
	co = hb
	cp = b + 120
	goto A
de:
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hd {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hd + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	he = 0
	cn = m.Env.PyObject_VectorcallMethod(m, kv, b+64, int32(-2147483645), he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hf {
		goto aZ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hg
	if hg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	if cn != 0 {
		co = cn
		cp = b + 120
		goto A
	}
	g = l
	h = e
	i = he
	j = c
	k = 1181
	goto a
df:
	kg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[28])))
	kh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gR == 0 {
		goto di
	}
	ki = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, W, gQ)
	a = m.M
	F = ki
dj:
	if F != 0 {
		goto dk
	}
	g = l
	h = e
	i = 0
	j = c
	k = 1179
	goto a
di:
	kj = m.Env.PyObject_GetAttr(m, W, gQ)
	a = m.M
	F = kj
	goto dj
dk:
	gS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gS {
		goto a0
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gT
	if gT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a0:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gU
	kk = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[29])))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gW == gU {
		goto dl
	}
	km = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, e, gV)
	a = m.M
	a4 = km
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	if a4 != 0 {
		goto dn
	}
	a7 = l
	a8 = e
	a9 = F
	ba = c
	bb = 1179
	goto bl
dl:
	kn = m.Env.PyObject_GetAttr(m, e, gV)
	a = m.M
	a4 = kn
	goto dm
dn:
	ko = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kp = m.G22
	if ko == kp {
		goto do
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aj = F
	g1 = kq
	g2 = b + 68
	g3 = -2147483648
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g1
	kr = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[30])))
	if ab == 0 {
		hc = aj
		goto dq
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = g4 + 1
dr:
	ks = m.Env.PyObject_Vectorcall(m, aj, g2, g3, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2410(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g7 {
		goto a2
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8
	if g8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g9 {
		goto a3
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ha
	if ha != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a3:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hb != 0 {
		goto dg
	}
	hc = 0
dq:
	g = l
	h = e
	i = hc
	j = c
	k = 1179
	goto a
do:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	cl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX + 1
ds:
	gY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gY {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gY + 1
dt:
	gZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	aj = cl
	g1 = a5
	g2 = b + 64
	g3 = 1
	goto dp
}
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, i4, b, i5, cO, cP, dP, i6, i7, ao, b1, i8, i9, ja, b2, dQ int32
	var f, jb, bn, jc, A, dR, b3, jd, je, jf, dS, dT, cQ, jg, jh, ji int32
	var jj, dU, B, jk, jl, jm, jn, jo, cR, dV, dW, dX, dY, dZ, d0, jp int32
	var jq, jr, js, d1, b4, jt, ju, jv, d2, C, jw, d3, cS, b5, jx, jy int32
	var jz, d4, L, d5, jA, jB, d6, jC, jD, cT, d7, d8, d9, ea, bo, eb int32
	var ec, ed, ee, ef, jE, jF, bp, eg, eh, b6, ei, ej, bq, jG, jH, e int32
	var cU, jI, jJ, ek, jK, a3, el, jL, jM, c, br, em, en, N, eo, jN int32
	var jO, jP, cV, jQ, ep, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, bs, D, cW, j3, eq, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, b7, E, kf, kg, er, kh, ki, es, et, eu, ev, ew, d, b8, ex int32
	var ey, ez, eA, eB, kj, cX, kk, bt, eC, eD, kl, km, kn, eE, ap, cY int32
	var eF, eG, eH, ko, eI, kp, cZ, kq, bu, eJ, eK, kr, ks, kt, eL, F int32
	var eM, ku, kv, kw, kx, l, eN, eO, eP, c0, ky, eQ, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, b9, kK, c1, kL, bv, eR, eS, kM, kN int32
	var kO, eT, aq, eU, eV, eW, eX, eY, eZ, kP, c2, kQ, bw, e0, e1, kR int32
	var kS, kT, e2, G, e3, kU, kV, kW, kX, a4, e4, e5, kY, kZ, bx, by int32
	var e6, e7, c3, c4, e8, e9, ar, O, ca, cb, fa, fb, fc, fd, fe, ff int32
	var fg, c5, fh, k0, c6, k1, bz, fi, fj, k2, k3, k4, fk, as, cc, fl int32
	var fm, fn, fo, k5, c7, k6, bA, fp, fq, k7, k8, k9, fr, H, fs, la int32
	var lb, lc, ld, g, ft, fu, fv, c8, le, fw, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, cd, lq, lr, ce, ls, lt, lu, cf, fx, lv, lw int32
	var lx, fy, ly, v, c9, da, lz, lA, a5, db, o, fz, fA, dc, lB, fB int32
	var fC, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, cg, fD, lN, dd int32
	var ch, fE, x, fF, lO, lP, lQ, fG, bB, fH, fI, lR, lS, de, df, fJ int32
	var fK, fL, fM, dg, fN, bC, fO, bD, fP, fQ, fR, fS, ci, bE, fT, fU int32
	var fV, fW, fX, lT, lU, a6, fY, fZ, f0, f1, cj, f2, lV, lW, lX, f3 int32
	var lY, I, f4, lZ, l4, l5, f5, bF, f6, l6, l7, dh, di, f7, f8, f9 int32
	var ga, bG, gb, dj, gc, bH, gd, ge, gf, gg, ck, bI, gh, gi, l8, l9 int32
	var P, ma, gj, mb, gk, mc, md, at, gl, gm, gn, gp, me, mf, mg, Q int32
	var gq, gr, gs, mh, gt, mi, gu, mj, mk, n, gv, gw, bJ, gx, gy, gz int32
	var gA, gB, ml, mm, mn, mo, gC, cl, mp, mq, mr, gD, J, ms, gE, dk int32
	var cm, mt, mu, mv, gF, R, gG, mw, mx, gH, my, mz, dl, gI, gJ, gK int32
	var gL, bK, gM, gN, gO, gP, bL, mA, mB, bM, gQ, gR, cn, gS, gT, gU int32
	var w, gV, mC, dm, mD, bN, gW, gX, mE, mF, mG, gY, au, p, gZ, g0 int32
	var dn, mH, g1, g2, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, co int32
	var mT, do, cp, g3, y, cq, mU, mV, mW, mX, g4, cr, mY, mZ, m0, g5 int32
	var dp, dq, dr, g6, av, g7, g8, g9, ha, hb, m1, ds, m2, bO, hc, hd int32
	var m3, m4, m5, he, aw, hf, m6, ax, hg, m7, m8, cs, hh, hi, hj, hk int32
	var hl, hm, hn, ho, dt, hp, hq, hr, hs, ht, hu, m9, na, bP, bQ, hv int32
	var hw, du, dv, hx, hy, ct, ay, bR, cu, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, K, dw, nb, nc, nd, hI, ne, nf, hJ, hK, hL, hM, hN, az int32
	var hO, hP, hQ, ng, dx, nh, bS, hR, hS, ni, nj, nk, hT, aA, hU, nl int32
	var aB, hV, nm, nn, cv, hW, hX, hY, hZ, h0, h1, h2, h3, dy, h4, h5 int32
	var h6, h7, h8, h9, no, np, bT, bU, ia, ib, dz, dA, ic, id, cw, S int32
	var aC, cx, ie, ig, ih, ii, ij, ik, dB, dC, dD, dE, dF, dG, dH, il int32
	var im, in, io, ip, dI, iq, ir, dJ, cy, cz, cA, cB, cC, cD, is, a7 int32
	var a8, a9, ba, bb, bc, bd, be, it, iu, T, U, V, W, X, Y, Z int32
	var aD, aE, aF, aG, aH, aI, aJ, iv, iw, dK, dL, ix, h, i, j, k int32
	var q, r, s, t, u, iy, z, iz, dM, aK, aL, aM, aN, aO, aP, iA int32
	var iB, iC, bf, iD, iE, iF, iG, iH, iI, iJ, iK, iL, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, cE, cF, cG, cH, cI, cJ, cK, cL, iM, iN, bg, bh int32
	var bi, bj, bk, bl, bm, aa, ab, ac, ad, ae, af, ag, iO, iP, bV, bW int32
	var bX, cM, bY, bZ, iQ, dN, ah, ai, aj, ak, al, am, iR, iS, aY, aZ int32
	var a0, a1, a2, iT, iU, iV, iW, iX, iY, iZ, i0, an, cN, i1, i2, i3 int32
	var b0 int32
	var nq int64
	_, _, _, _, _, _, _, _ = ja, jf, jr, jP, lx, lX, mg, mn
	dO = 0
	i4 = m.G0
	b = i4 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dO
	i5 = m.G1
	nq = *(*int64)(unsafe.Add(a, uint32(i5)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nq
	if l3 == dO {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO < 0 {
		goto d
	}
	if cO == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto bj
	default:
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3 + 33571
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3 + 104795
	jd = m.G13
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, b3+104387, b+96)
	a = m.M
d:
	i3 = m.G1
	Fn4425(m, i3+33533, 265, i3+2101)
	a = m.M
	b0 = 0
l:
	m.G0 = b + 224
	return b0
i:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cN == 0 {
		b0 = an
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i1 {
		b0 = an
		goto l
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i2
	if i2 != 0 {
		b0 = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	b0 = an
	goto l
m:
	if aZ == 0 {
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iT {
		goto q
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iU
	if iU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
q:
	if a1 == 0 {
		goto r
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iV {
		goto r
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iW
	if iW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	if a0 == 0 {
		goto s
	}
	iX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iX {
		goto s
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iY
	if iY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
s:
	if a2 == 0 {
		an = aY
		goto i
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iZ {
		an = aY
		goto i
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i0
	if i0 != 0 {
		an = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	an = aY
	goto i
e:
	iR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iR {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = am
		goto m
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iS
	if iS != 0 {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = am
	goto m
n:
	iQ = m.G1
	Fn4425(m, iQ+33533, cM, iQ+2101)
	a = m.M
	dN = 0
	if bY == dN {
		aY = dN
		aZ = bV
		a0 = bW
		a1 = bX
		a2 = bZ
		goto m
	}
	ah = dN
	ai = bV
	aj = bW
	ak = bX
	al = bY
	am = bZ
	goto e
f:
	iO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iO {
		bV = ab
		bW = ac
		bX = ad
		cM = ae
		bY = af
		bZ = ag
		goto n
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iP
	if iP != 0 {
		bV = ab
		bW = ac
		bX = ad
		cM = ae
		bY = af
		bZ = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bV = ab
	bW = ac
	bX = ad
	cM = ae
	bY = af
	bZ = ag
	goto n
j:
	if bg == 0 {
		bV = bh
		bW = bi
		bX = bj
		cM = bk
		bY = bl
		bZ = bm
		goto n
	}
	aa = bg
	ab = bh
	ac = bi
	ad = bj
	ae = bk
	af = bl
	ag = bm
	goto f
M:
	iM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iM {
		bg = cE
		bh = cF
		bi = cG
		bj = cH
		bk = cI
		bl = cJ
		bm = cL
		goto j
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iN
	if iN != 0 {
		bg = cE
		bh = cF
		bi = cG
		bj = cH
		bk = cI
		bl = cJ
		bm = cL
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bg = cE
	bh = cF
	bi = cG
	bj = cH
	bk = cI
	bl = cJ
	bm = cL
	goto j
g:
	if aW == 0 {
		bg = aQ
		bh = aR
		bi = aS
		bj = aT
		bk = aU
		bl = aV
		bm = aX
		goto j
	}
	cE = aQ
	cF = aR
	cG = aS
	cH = aT
	cI = aU
	cJ = aV
	cK = aW
	cL = aX
	goto M
N:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	aQ = iD
	aR = iF
	aS = iG
	aT = iH
	aU = iI
	aV = iJ
	aW = iK
	aX = iL
	goto g
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if iA <= 1073741823 {
		goto bl
	}
	iB = 0
	aQ = iB
	aR = aL
	aS = 0
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = iB
	goto g
O:
	dM = 0
	aK = C
	aL = dM
	aM = dM
	aN = d3
	aO = cS
	aP = dM
	goto k
c:
	iz = m.G1
	Fn4425(m, iz+33533, z, iz+2101)
	a = m.M
	an = 0
	goto i
bm:
	bq = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[33])))
	e = Fn4422(m, jH, bq, bq, bq, bq)
	a = m.M
	if e != 0 {
		goto bn
	}
	z = 279
	goto c
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dZ != 0 {
		goto bo
	}
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d0 + 51700
	jp = m.G14
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, d0+50000, b)
	a = m.M
	z = 277
	goto c
t:
	dY = f
	goto P
Q:
	if dX == 0 {
		goto bm
	}
	goto t
o:
	dU = 276
	B = m.Env.PyObject_RichCompare(m, f, bn, int32(2))
	a = m.M
	if B == 0 {
		z = dU
		goto c
	}
	jk = m.G12
	if B == jk {
		goto R
	}
	jl = m.G11
	if B == jl {
		goto R
	}
	jm = m.G5
	if B != jm {
		goto bp
	}
R:
	jn = m.G12
	cR = base.B2i32(B == jn)
bq:
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	if cR < 0 {
		z = dU
		goto c
	}
	dX = cR
	goto Q
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jg = m.G23
	if cQ == jg {
		goto o
	}
	jh = m.G24
	if cQ != jh {
		goto bs
	}
	if f == bn {
		goto t
	}
	goto o
bt:
	if ao == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
u:
	jb = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[32])))
	jc = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bn != jc {
		goto br
	}
	dR = m.G5
	if f != dR {
		goto o
	}
	dY = dR
	goto P
K:
	if l2 != 1 {
		goto bk
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dQ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	f = b2
	goto u
L:
	i6 = m.G1
	i7 = Fn4471(m, l3, l1+l2<<2, b+176, b+156, l2, cO, i6+33571)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i7 < 0 {
		goto bt
	}
	if l2 != 0 {
		f = ao
		goto u
	}
	if ao != 0 {
		f = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1 + 33571
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1 + 104795
	i8 = m.G13
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, b1+104387, b+128)
	a = m.M
	goto d
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	goto L
bs:
	ji = m.G25
	if cQ != ji {
		goto o
	}
	if f == bn {
		goto t
	}
	jj = m.Env.PyUnicode_Equal(m, f, bn)
	a = m.M
	dX = base.B2i32(jj != 0)
	goto Q
bp:
	jo = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cR = jo
	goto bq
bo:
	js = m.G1
	d1 = 277
	b4 = m.Env.PyObject_Repr(m, dZ)
	a = m.M
	if b4 == 0 {
		z = d1
		goto c
	}
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[34])))
	ju = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jv = m.G25
	if ju == jv {
		C = b4
		goto bw
	}
	d2 = Fn4477(m, b4, jt)
	a = m.M
	if d2 == 0 {
		z = d1
		goto c
	}
	C = d2
bw:
	jw = m.G1
	d3 = 277
	cS = 0
	b5 = m.Env.PyObject_Repr(m, dY)
	a = m.M
	if b5 == cS {
		goto O
	}
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[34])))
	jy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jz = m.G25
	if jy == jz {
		L = b5
		goto bx
	}
	d4 = Fn4477(m, b5, jx)
	a = m.M
	if d4 == 0 {
		goto O
	}
	L = d4
bx:
	d5 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	jC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cT = 25
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d8 = 31
	d9 = 2
	ea = 7
	bo = Fn4478(m, b+176, 4, jC+jD+cT, d7<<(uint(cT)%32)>>(uint(d8)%32)+int32(uint32(d7)>>(uint(d9)%32))&ea|(d6<<(uint(cT)%32)>>(uint(d8)%32)+int32(uint32(d6)>>(uint(d9)%32))&ea))
	a = m.M
	if bo == 0 {
		eb = 0
		aK = C
		aL = eb
		aM = eb
		aN = d3
		aO = cS
		aP = L
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	jE = m.G4
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	bp = Fn4451(m, jF, b+164, -2147483647)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
V:
	b6 = 277
	if bp == 0 {
		z = b6
		goto c
	}
	Fn4479(m, bp)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ei {
		z = b6
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej
	if ej != 0 {
		z = b6
		goto c
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	z = b6
	goto c
bn:
	cU = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[38])))
	ek = 1
	jK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[39])))
	a3 = Fn4422(m, jJ, b+176, ek, jK, ek)
	a = m.M
	if a3 != 0 {
		goto by
	}
	dK = 281
	dL = bq
W:
	ix = 0
	h = dK
	i = dL
	j = ix
	k = ix
a:
	q = h
	r = i
	s = j
	t = k
	u = 0
b:
	iy = m.G1
	Fn4425(m, iy+33533, q, iy+2101)
	a = m.M
	ah = 0
	ai = r
	aj = s
	ak = t
	al = e
	am = u
	goto e
by:
	el = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[37])))
	c = Fn4423(m, a3, jM)
	a = m.M
	if c != 0 {
		goto bz
	}
	iq = a3
	ir = 281
bA:
	dJ = 0
	cy = dJ
	cz = iq
	cA = el
	cB = dJ
	cC = ir
	cD = dJ
v:
	is = 0
	a7 = is
	a8 = cy
	a9 = cz
	ba = cA
	bb = cB
	bc = cC
	bd = is
	be = cD
w:
	it = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < it {
		T = a7
		U = a8
		V = ba
		W = bb
		X = bc
		Y = bd
		Z = be
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iu
	if iu != 0 {
		T = a7
		U = a8
		V = ba
		W = bb
		X = bc
		Y = bd
		Z = be
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	T = a7
	U = a8
	V = ba
	W = bb
	X = bc
	Y = bd
	Z = be
h:
	if U == 0 {
		aQ = T
		aR = c
		aS = V
		aT = W
		aU = X
		aV = e
		aW = Y
		aX = Z
		goto g
	}
	aD = T
	aE = U
	aF = V
	aG = W
	aH = X
	aI = Y
	aJ = Z
p:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		aQ = aD
		aR = c
		aS = aF
		aT = aG
		aU = aH
		aV = e
		aW = aI
		aX = aJ
		goto g
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iw
	if iw == 0 {
		iD = aD
		iE = aE
		iF = c
		iG = aF
		iH = aG
		iI = aH
		iJ = e
		iK = aI
		iL = aJ
		goto N
	}
	aQ = aD
	aR = c
	aS = aF
	aT = aG
	aU = aH
	aV = e
	aW = aI
	aX = aJ
	goto g
bz:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	if br == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	em = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < em {
		goto X
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = en
	if en != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
X:
	N = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N == 0 {
		eo = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eo + 51700
		jN = m.G14
		jO = *(*int32)(unsafe.Add(a, uint32(jN)))
		jP = m.Env.PyErr_Format(m, jO, eo+50000, b+16)
		a = m.M
		dK = 283
		dL = c
		goto W
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jQ = m.G25
	if cV != jQ {
		goto bB
	}
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		D = N
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ep + 1
	jR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bs = jR
y:
	if bs != 0 {
		D = bs
		goto Y
	}
	dK = 283
	dL = c
	goto W
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j3 = m.G25
	if cW != j3 {
		goto bC
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		E = f
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
	E = f
Z:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	er = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	kh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(E)+8))
	es = *(*int32)(unsafe.Add(a, uint32(E)+16))
	et = 25
	eu = 31
	ev = 2
	ew = 7
	d = Fn4478(m, b+212, 3, kh+ki+1, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
	a = m.M
	if d != 0 {
		goto bD
	}
	b8 = 0
	a7 = E
	a8 = b8
	a9 = D
	ba = el
	bb = b8
	bc = 283
	bd = b8
	be = b8
	goto w
bB:
	jS = m.G24
	if cV == jS {
		jT = m.G24
		jU = *(*int32)(unsafe.Add(a, uint32(jT)+44))
		jV = m.T0[jU].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		bs = jV
		goto y
	}
	jW = m.G23
	if cV == jW {
		jX = m.G23
		jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
		jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		bs = jZ
		goto y
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[34])))
	j2 = m.Env.PyObject_Format(m, N, j1)
	a = m.M
	bs = j2
	goto y
bC:
	j4 = m.G24
	if cW != j4 {
		goto bE
	}
	j5 = m.G24
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+44))
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b7 = j7
aa:
	if b7 != 0 {
		E = b7
		goto Z
	}
	iq = D
	ir = 283
	goto bA
bE:
	j8 = m.G23
	if cW == j8 {
		j9 = m.G23
		ka = *(*int32)(unsafe.Add(a, uint32(j9)+44))
		kb = m.T0[ka].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		b7 = kb
		goto aa
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[34])))
	ke = m.Env.PyObject_Format(m, f, kd)
	a = m.M
	b7 = ke
	goto aa
bD:
	ex = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		goto ac
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	eB = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[41])))
	cX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[42])))
	kk = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, kj, cX, kk)
	a = m.M
	if bt == 0 {
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eC {
		ap = bt
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eC + 1
	ap = bt
ad:
	cY = 0
	eF = m.Env.PySequence_Contains(m, ap, d)
	a = m.M
	if cY <= eF {
		goto bG
	}
	io = ap
	ip = 284
bH:
	dI = 0
	aD = cY
	aE = io
	aF = dI
	aG = d
	aH = ip
	aI = dI
	aJ = dI
	goto p
ae:
	h = 284
	i = c
	j = 0
	k = d
	goto a
bF:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto bI
	}
	kl = m.G17
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, eD, km)
	a = m.M
	if kn == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	eE = Fn4480(m, cX)
	a = m.M
	if eE == 0 {
		goto ae
	}
	ap = eE
	goto ad
bG:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	ko = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[41])))
	if eF != 1 {
		goto bJ
	}
	kp = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[42])))
	kq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, eI, cZ, kq)
	a = m.M
	if bu == 0 {
		goto bK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eJ {
		F = bu
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eJ + 1
	F = bu
ag:
	eM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ku = m.G10
	if eM == ku {
		goto bL
	}
	kv = m.G38
	if eM != kv {
		goto bM
	}
bL:
	kw = Fn4481(m, F, d)
	a = m.M
	l = kw
bN:
	if l != 0 {
		goto bO
	}
	io = F
	ip = 285
	goto bH
ah:
	h = 285
	i = c
	j = 0
	k = d
	goto a
ai:
	aD = il
	aE = e
	aF = l
	aG = d
	aH = im
	aI = in
	aJ = 0
	goto p
aj:
	il = 0
	im = 288
	in = az
	goto ai
ak:
	dH = 0
	if dD == dH {
		T = dB
		U = dC
		V = dE
		W = d
		X = dF
		Y = dG
		Z = dH
		goto h
	}
	a7 = dB
	a8 = dC
	a9 = dD
	ba = dE
	bb = d
	bc = dF
	bd = dG
	be = dH
	goto w
z:
	dw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	hI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	ne = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hK = 25
	hL = 31
	hM = 2
	hN = 7
	az = Fn4478(m, b+176, 5, ne+nf+24, hJ<<(uint(hK)%32)>>(uint(hL)%32)+int32(uint32(hJ)>>(uint(hM)%32))&hN|(hI<<(uint(hK)%32)>>(uint(hL)%32)+int32(uint32(hI)>>(uint(hM)%32))&hN))
	a = m.M
	if az != 0 {
		goto bP
	}
	cy = e
	cz = K
	cA = l
	cB = d
	cC = 287
	cD = 0
	goto v
bJ:
	kK = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[46])))
	kL = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, eI, c1, kL)
	a = m.M
	if bv == 0 {
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eR {
		aq = bv
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eR + 1
	aq = bv
al:
	eU = 0
	eV = m.Env.PySequence_Contains(m, aq, d)
	a = m.M
	if eU <= eV {
		goto bR
	}
	aa = aq
	ab = c
	ac = eU
	ad = d
	ae = 292
	af = e
	ag = 0
	goto f
bK:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto bS
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, eK, ks)
	a = m.M
	if kt == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	eL = Fn4480(m, cZ)
	a = m.M
	if eL == 0 {
		goto ah
	}
	F = eL
	goto ag
bM:
	kx = m.Env.PyObject_GetItem(m, F, d)
	a = m.M
	l = kx
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto am
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eP + 1
bT:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ky = m.G25
	if c0 != ky {
		goto bU
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eQ {
		K = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eQ + 1
	K = l
	goto z
bU:
	kz = m.G24
	if c0 != kz {
		goto bV
	}
	kA = m.G24
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b9 = kC
an:
	if b9 != 0 {
		K = b9
		goto z
	}
	il = cY
	im = 287
	in = 0
	goto ai
bV:
	kD = m.G23
	if c0 == kD {
		kE = m.G23
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b9 = kG
		goto an
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[34])))
	kJ = m.Env.PyObject_Format(m, l, kI)
	a = m.M
	b9 = kJ
	goto an
ao:
	h = 292
	i = c
	j = 0
	k = d
	goto a
bQ:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto bW
	}
	kM = m.G17
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, eS, kN)
	a = m.M
	if kO == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eT = Fn4480(m, c1)
	a = m.M
	if eT == 0 {
		goto ao
	}
	aq = eT
	goto al
bR:
	eW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ap:
	if eV != 1 {
		goto bX
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eY + 1
bY:
	eZ = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[41])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[46])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, kP, c2, kQ)
	a = m.M
	if bw == 0 {
		goto bZ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e0 {
		G = bw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e0 + 1
	G = bw
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kU = m.G10
	if e3 == kU {
		goto b0
	}
	kV = m.G38
	if e3 != kV {
		goto b1
	}
b0:
	kW = Fn4481(m, G, d)
	a = m.M
	a4 = kW
b2:
	if a4 != 0 {
		goto b3
	}
	hG = 294
	hH = G
b4:
	aK = c
	aL = c
	aM = d
	aN = hG
	aO = e
	aP = hH
	goto k
ar:
	hG = 294
	hH = 0
	goto b4
as:
	h = 295
	i = c
	j = 0
	k = d
	goto a
at:
	h = 296
	i = c
	j = 0
	k = d
	goto a
A:
	gV = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[41])))
	dm = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[47])))
	mD = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dm, mD)
	a = m.M
	if bN == 0 {
		goto b5
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gW {
		au = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gW + 1
	au = bN
au:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	p = Fn4451(m, au, b+176|4, -2147483648)
	a = m.M
	if p != 0 {
		goto b6
	}
	hD = au
	hE = 299
b7:
	a7 = e
	a8 = w
	a9 = hD
	ba = g
	bb = d
	bc = hE
	bd = 0
	be = 0
	goto w
B:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[48])))
	a6 = Fn4482(m, lU)
	a = m.M
	if a6 != 0 {
		goto b8
	}
	h = 310
	i = c
	j = 0
	k = d
	goto a
av:
	fX = 0
	T = fX
	U = v
	V = da
	W = d
	X = fV
	Y = fW
	Z = fX
	goto h
b9:
	h = 294
	i = c
	j = c5
	k = d
	goto a
bX:
	fh = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[41])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[49])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, k0, c6, k1)
	a = m.M
	if bz == 0 {
		goto ca
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fi {
		as = bz
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fi + 1
	as = bz
aw:
	cc = 0
	fl = m.Env.PySequence_Contains(m, as, d)
	a = m.M
	if cc <= fl {
		goto cb
	}
	aa = as
	ab = c
	ac = 0
	ad = d
	ae = 295
	af = e
	ag = cc
	goto f
bZ:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto cc
	}
	kR = m.G17
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, e1, kS)
	a = m.M
	if kT == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	e2 = Fn4480(m, c2)
	a = m.M
	if e2 == 0 {
		goto ar
	}
	G = e2
	goto aq
b1:
	kX = m.Env.PyObject_GetItem(m, G, d)
	a = m.M
	a4 = kX
	goto b2
b3:
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto ax
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G22
	if kY == kZ {
		goto cd
	}
	ar = c
	O = 0
	ca = b + 180
	cb = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	fa = Fn4451(m, ar, ca, cb)
	a = m.M
	if O == 0 {
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto D
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		goto az
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	c5 = 0
	if fa == c5 {
		goto b9
	}
	ah = fa
	ai = c
	aj = c5
	ak = d
	al = e
	am = 0
	goto e
cd:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e6 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = e6 + 1
ce:
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = e7 + 1
cf:
	c3 = 2
	c4 = b + 176
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		ar = bx
		O = by
		ca = c4
		cb = c3
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		ar = bx
		O = by
		ca = c4
		cb = c3
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bx
	O = by
	ca = c4
	cb = c3
	goto C
ca:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cg
	}
	k2 = m.G17
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_GivenExceptionMatches(m, fj, k3)
	a = m.M
	if k4 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fk = Fn4480(m, c6)
	a = m.M
	if fk == 0 {
		goto as
	}
	as = fk
	goto aw
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto aA
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	if fl != 1 {
		goto ch
	}
	fo = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[41])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[49])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, k5, c7, k6)
	a = m.M
	if bA == 0 {
		goto ci
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fp {
		H = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fp + 1
	H = bA
aB:
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	la = m.G10
	if fs == la {
		goto cj
	}
	lb = m.G38
	if fs != lb {
		goto ck
	}
cj:
	lc = Fn4481(m, H, d)
	a = m.M
	g = lc
cl:
	if g != 0 {
		goto cm
	}
	aa = H
	ab = c
	ac = 0
	ad = d
	ae = 296
	af = e
	ag = cc
	goto f
ch:
	lq = m.G5
	lr = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[50])))
	if d != lq {
		goto cn
	}
	ls = m.G5
	if ce == ls {
		goto E
	}
	goto B
ci:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto co
	}
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, fq, k8)
	a = m.M
	if k9 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fr = Fn4480(m, c7)
	a = m.M
	if fr == 0 {
		goto at
	}
	H = fr
	goto aB
ck:
	ld = m.Env.PyObject_GetItem(m, H, d)
	a = m.M
	g = ld
	goto cl
cm:
	ft = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fv + 1
cp:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	le = m.G25
	if c8 != le {
		goto cq
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		w = g
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
	w = g
	goto A
cq:
	lf = m.G24
	if c8 != lf {
		goto cr
	}
	lg = m.G24
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+44))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cd = li
aD:
	if cd != 0 {
		w = cd
		goto A
	}
	aa = e
	ab = c
	ac = g
	ad = d
	ae = 298
	af = e
	ag = cc
	goto f
cr:
	lj = m.G23
	if c8 == lj {
		lk = m.G23
		ll = *(*int32)(unsafe.Add(a, uint32(lk)+44))
		lm = m.T0[ll].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		cd = lm
		goto aD
	}
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[34])))
	lp = m.Env.PyObject_Format(m, g, lo)
	a = m.M
	cd = lp
	goto aD
E:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cf != 0 {
		goto cs
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fx + 32176
	lv = m.G14
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fx+50000, b+32)
	a = m.M
	h = 305
	i = c
	j = 0
	k = d
	goto a
cn:
	lt = m.G5
	if ce == lt {
		goto B
	}
	if d == ce {
		goto E
	}
	lu = m.Env.PyUnicode_Equal(m, d, ce)
	a = m.M
	if lu == 0 {
		goto B
	}
	goto E
cs:
	fy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fy {
		v = cf
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fy + 1
	ly = *(*int32)(unsafe.Add(a, uint32(A)+8))
	v = ly
ct:
	c9 = 307
	da = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[47])))
	a5 = Fn4482(m, lA)
	a = m.M
	if a5 == 0 {
		db = 0
		T = db
		U = v
		V = da
		W = d
		X = c9
		Y = db
		Z = db
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	o = Fn4451(m, a5, b+176|4, -2147483648)
	a = m.M
	if o == 0 {
		fV = c9
		fW = a5
		goto av
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G25
	if dc != lB {
		goto cu
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if fB <= 1073741823 {
		goto cv
	}
	x = o
F:
	fF = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	lQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bB = Fn4478(m, b+212, 3, lQ+180, fG<<25>>31+int32(uint32(fG)>>2)&7)
	a = m.M
	if bB != 0 {
		goto cw
	}
	fV = 306
	fW = x
	goto av
aF:
	if 1073741823 < dd {
		x = ch
		goto F
	}
	fE = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fE
	if fE != 0 {
		x = ch
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = ch
	goto F
cu:
	lC = m.G24
	if dc != lC {
		goto cx
	}
	lD = m.G24
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cg = lF
aG:
	if cg != 0 {
		goto cy
	}
	fD = 0
	T = o
	U = v
	V = da
	W = d
	X = c9
	Y = fD
	Z = fD
	goto h
cv:
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	dd = fC
	ch = o
	goto aF
cx:
	lG = m.G23
	if dc == lG {
		lH = m.G23
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cg = lJ
		goto aG
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[34])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	cg = lM
	goto aG
cy:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = lN
	ch = cg
	goto aF
cw:
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	lR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lS = m.G22
	if lR == lS {
		goto cz
	}
	dg = 0
	fN = b + 180
	bC = v
	fO = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	bD = Fn4451(m, bC, fN, fO)
	a = m.M
	Fn4415(m, dg)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fP {
		goto aI
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fQ
	if fQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fR {
		goto aJ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fS
	if fS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aJ:
	ci = 305
	bE = 0
	if bD == bE {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	Fn4479(m, bD)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fT {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fU
	if fU != 0 {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	h = ci
	i = c
	j = bE
	k = d
	goto a
cz:
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	df = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fJ + 1
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fK + 1
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	dg = df
	fN = b + 176
	bC = de
	fO = 2
	goto cA
b8:
	fY = 0
	fZ = m.Env.PySequence_Contains(m, a6, d)
	a = m.M
	if !(fY <= fZ) {
		aK = a6
		aL = c
		aM = d
		aN = 310
		aO = e
		aP = fY
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	if fZ != 1 {
		goto cD
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cj != 0 {
		goto cE
	}
	f2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2 + 32176
	lV = m.G14
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, f2+50000, b+48)
	a = m.M
	h = 311
	i = c
	j = 0
	k = d
	goto a
cD:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[53])))
	P = Fn4482(m, l9)
	a = m.M
	if P != 0 {
		goto cF
	}
	h = 312
	i = c
	j = 0
	k = d
	goto a
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f3 {
		I = cj
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = f3 + 1
	lY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	I = lY
cG:
	f4 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = Fn4478(m, b+212, 3, l5+26, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if bF == 0 {
		f6 = 0
		bg = I
		bh = c
		bi = f6
		bj = d
		bk = 311
		bl = e
		bm = f6
		goto j
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l7 = m.G22
	if l6 == l7 {
		goto cH
	}
	bG = I
	gb = b + 180
	dj = 0
	gc = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	bH = Fn4451(m, bG, gb, gc)
	a = m.M
	Fn4415(m, dj)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gd {
		goto aM
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ge
	if ge != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aM:
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto aN
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	ck = 311
	bI = 0
	if bH == bI {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	Fn4479(m, bH)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	h = ck
	i = c
	j = bI
	k = d
	goto a
cH:
	dh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	di = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < f7 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = f7 + 1
cJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < f8 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = f8 + 1
cK:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f9 {
		goto aO
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ga
	if ga != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	bG = dh
	gb = b + 176
	dj = di
	gc = 2
	goto cI
cF:
	ma = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[55])))
	mb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if gk == 0 {
		goto cL
	}
	mc = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, P, gj)
	a = m.M
	at = mc
cM:
	if at == 0 {
		gU = P
		goto aP
	}
	gl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gl {
		goto aQ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gm
	if gm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	gn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gn != 0 {
		goto cN
	}
	gp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp + 51700
	me = m.G14
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_Format(m, mf, gp+50000, b+64)
	a = m.M
cO:
	gq = 0
	aa = at
	ab = c
	ac = gq
	ad = d
	ae = 312
	af = e
	ag = gq
	goto f
cL:
	md = m.Env.PyObject_GetAttr(m, P, gj)
	a = m.M
	at = md
	goto cM
aP:
	aK = gU
	aL = c
	aM = d
	aN = 312
	aO = e
	aP = 0
	goto k
cP:
	gr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mh = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[56])))
	mi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gu == 0 {
		goto cQ
	}
	mj = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, Q, gt)
	a = m.M
	n = mj
cR:
	if n == 0 {
		gU = Q
		goto aP
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	bJ = 0
	gx = m.Env.PySequence_Contains(m, n, f)
	a = m.M
	if bJ <= gx {
		goto cS
	}
	q = 313
	r = c
	s = bJ
	t = d
	u = n
	goto b
cN:
	Q = Fn4483(m, at, gn)
	a = m.M
	if Q != 0 {
		goto cP
	}
	goto cO
cQ:
	mk = m.Env.PyObject_GetAttr(m, Q, gt)
	a = m.M
	n = mk
	goto cR
cS:
	if gx != 1 {
		goto cT
	}
	gy = 0
	gz = Fn4483(m, n, f)
	a = m.M
	if gz != 0 {
		ah = gz
		ai = c
		aj = gy
		ak = d
		al = e
		am = n
		goto e
	}
	q = 314
	r = c
	s = gy
	t = d
	u = n
	goto b
cT:
	gA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gA == 0 {
		gB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = gB + 51700
		ml = m.G14
		mm = *(*int32)(unsafe.Add(a, uint32(ml)))
		mn = m.Env.PyErr_Format(m, mm, gB+50000, b+80)
		a = m.M
		q = 315
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	mo = m.G1
	gC = 315
	cl = m.Env.PyObject_Repr(m, gA)
	a = m.M
	if cl == 0 {
		q = gC
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[34])))
	mq = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	mr = m.G25
	if mq == mr {
		J = cl
		goto cU
	}
	gD = Fn4477(m, cl, mp)
	a = m.M
	if gD == 0 {
		q = gC
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	J = gD
cU:
	ms = m.G1
	gE = 315
	dk = 0
	cm = m.Env.PyObject_Repr(m, f)
	a = m.M
	if cm == dk {
		goto aT
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[34])))
	mu = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mv = m.G25
	if mu == mv {
		R = cm
		goto cV
	}
	gF = Fn4477(m, cm, mt)
	a = m.M
	if gF == 0 {
		goto aT
	}
	R = gF
cV:
	gG = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	gH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	my = *(*int32)(unsafe.Add(a, uint32(J)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dl = 25
	gI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gJ = 31
	gK = 2
	gL = 7
	bK = Fn4478(m, b+176, 4, my+mz+dl, gI<<(uint(dl)%32)>>(uint(gJ)%32)+int32(uint32(gI)>>(uint(gK)%32))&gL|(gH<<(uint(dl)%32)>>(uint(gJ)%32)+int32(uint32(gH)>>(uint(gK)%32))&gL))
	a = m.M
	if bK == 0 {
		cy = R
		cz = J
		cA = dk
		cB = d
		cC = gE
		cD = n
		goto v
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gO {
		goto aV
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	mA = m.G4
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	bM = Fn4451(m, mB, b+164, -2147483647)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aW:
	cn = 315
	if bM == 0 {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	Fn4479(m, bM)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gS {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gT
	if gT != 0 {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = cn
	r = c
	s = bL
	t = d
	u = n
	goto b
aT:
	cy = 0
	cz = J
	cA = dk
	cB = d
	cC = gE
	cD = n
	goto v
aX:
	hF = 0
	aD = e
	aE = w
	aF = g
	aG = d
	aH = 299
	aI = hF
	aJ = hF
	goto p
b5:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto cW
	}
	mE = m.G17
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, gX, mF)
	a = m.M
	if mG == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gY = Fn4480(m, dm)
	a = m.M
	if gY == 0 {
		goto aX
	}
	au = gY
	goto au
b6:
	gZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gZ {
		goto aY
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g0
	if g0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mH = m.G25
	if dn != mH {
		goto cX
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if g1 <= 1073741823 {
		goto cY
	}
	y = p
G:
	cq = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = w
	cr = 7
	mY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dp = 25
	dq = 31
	dr = 2
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	av = Fn4478(m, b+176, cr, mY+mZ+m0+145, g5<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g5)>>(uint(dr)%32))&cr|(g4<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g4)>>(uint(dr)%32))&cr)|(g6<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g6)>>(uint(dr)%32))&cr))
	a = m.M
	if av != 0 {
		goto cZ
	}
	hD = y
	hE = 298
	goto b7
aZ:
	if 1073741823 < do {
		y = cp
		goto G
	}
	g3 = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		y = cp
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = cp
	goto G
cX:
	mI = m.G24
	if dn != mI {
		goto c0
	}
	mJ = m.G24
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+44))
	mL = m.T0[mK].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	co = mL
a0:
	if co != 0 {
		goto c1
	}
	aD = e
	aE = w
	aF = g
	aG = d
	aH = 299
	aI = p
	aJ = 0
	goto p
cY:
	g2 = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g2
	do = g2
	cp = p
	goto aZ
c0:
	mM = m.G23
	if dn == mM {
		mN = m.G23
		mO = *(*int32)(unsafe.Add(a, uint32(mN)+44))
		mP = m.T0[mO].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		co = mP
		goto a0
	}
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[34])))
	mS = m.Env.PyObject_Format(m, p, mR)
	a = m.M
	co = mS
	goto a0
c1:
	mT = *(*int32)(unsafe.Add(a, uint32(p)))
	do = mT
	cp = co
	goto aZ
cZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a2:
	hb = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[41])))
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[60])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, m1, ds, m2)
	a = m.M
	if bO == 0 {
		goto c2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		aw = bO
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
	aw = bO
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	hf = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m6
	ax = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[62])))
	if ax != 0 {
		goto c3
	}
	hp = e
	hq = aw
	hr = av
c4:
	dB = hp
	dC = 0
	dD = hq
	dE = g
	dF = 297
	dG = hr
	goto ak
a4:
	cE = e
	cF = c
	cG = g
	cH = d
	cI = 300
	cJ = e
	cK = av
	cL = 0
	goto M
c2:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto c5
	}
	m3 = m.G17
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_GivenExceptionMatches(m, hd, m4)
	a = m.M
	if m5 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	he = Fn4480(m, ds)
	a = m.M
	if he == 0 {
		goto a4
	}
	aw = he
	goto a3
c6:
	hs = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a5:
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hu {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hu + 1
c7:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G22
	if m9 == na {
		goto c8
	}
	ct = -2147483647
	ay = c
	bR = 0
	cu = b + 164
H:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	hz = Fn4451(m, ay, cu, ct)
	a = m.M
	Fn4415(m, bR)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hA {
		goto a6
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hB
	if hB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	hC = 0
	if hz != 0 {
		ah = hz
		ai = c
		aj = g
		ak = d
		al = e
		am = hC
		goto e
	}
	q = 303
	r = c
	s = g
	t = d
	u = hC
	goto b
c3:
	hg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hg {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hg + 1
c9:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[63])))
	cs = m.Env.PyObject_VectorcallMethod(m, m8, b+160, int32(-2147483646), ax)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	hj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	hl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hl {
		goto a9
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hm
	if hm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a9:
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hn {
		goto ba
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ho
	if ho != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	if cs != 0 {
		goto c6
	}
	dt = 0
	hp = dt
	hq = dt
	hr = dt
	goto c4
c8:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hv {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hv + 1
da:
	hw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hw {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hw + 1
db:
	du = 2
	dv = b + 160
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hx {
		ct = du
		ay = bP
		bR = bQ
		cu = dv
		goto H
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hy
	if hy != 0 {
		ct = du
		ay = bP
		bR = bQ
		cu = dv
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ct = du
	ay = bP
	bR = bQ
	cu = dv
	goto H
bP:
	hO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hO {
		goto bb
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hP
	if hP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	hQ = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[41])))
	dx = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[60])))
	nh = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, ng, dx, nh)
	a = m.M
	if bS == 0 {
		goto dc
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hR {
		aA = bS
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hR + 1
	aA = bS
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	hU = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nl
	aB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[62])))
	if aB != 0 {
		goto dd
	}
	h4 = e
	h5 = aA
	h6 = az
de:
	dB = 0
	dC = h4
	dD = h5
	dE = l
	dF = 286
	dG = h6
	goto ak
dc:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto df
	}
	ni = m.G17
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, hS, nj)
	a = m.M
	if nk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	hT = Fn4480(m, dx)
	a = m.M
	if hT == 0 {
		goto aj
	}
	aA = hT
	goto bc
dg:
	h7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h7 {
		goto bd
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = h8
	if h8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bd:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dh:
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	np = m.G22
	if no == np {
		goto di
	}
	cw = -2147483647
	S = 0
	aC = c
	cx = b + 164
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	ie = Fn4451(m, aC, cx, cw)
	a = m.M
	if S == 0 {
		goto J
	}
	ig = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ig {
		goto J
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ih
	if ih != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	ii = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ii {
		goto be
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ij
	if ij != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
be:
	ik = 0
	if ie != 0 {
		ah = ie
		ai = c
		aj = l
		ak = d
		al = e
		am = ik
		goto e
	}
	q = 291
	r = c
	s = l
	t = d
	u = ik
	goto b
dd:
	hV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV + 1
dj:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[63])))
	cv = m.Env.PyObject_VectorcallMethod(m, nn, b+160, int32(-2147483646), aB)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto bf
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hX
	if hX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto bg
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bg:
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h0 {
		goto bh
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1
	if h1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h2 {
		goto bi
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h3
	if h3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	if cv != 0 {
		goto dg
	}
	dy = 0
	h4 = dy
	h5 = dy
	h6 = dy
	goto de
di:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ia {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ia + 1
dk:
	ib = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ib {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib + 1
dl:
	dz = 2
	dA = b + 160
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ic {
		cw = dz
		S = bU
		aC = bT
		cx = dA
		goto I
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = id
	if id != 0 {
		cw = dz
		S = bU
		aC = bT
		cx = dA
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cw = dz
	S = bU
	aC = bT
	cx = dA
	goto I
bl:
	iC = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iC
	bf = 0
	if iC != 0 {
		aQ = bf
		aR = aL
		aS = bf
		aT = aM
		aU = aN
		aV = aO
		aW = aP
		aX = bf
		goto g
	}
	iD = bf
	iE = aK
	iF = aL
	iG = bf
	iH = aM
	iI = aN
	iJ = aO
	iK = aP
	iL = bf
	goto N
}
func Fn4492(m *base.Module, l0 int32) int32 {
	a := m.M
	var gW, d, gX, cj, gY, gZ, g0, ck, cl, a6, br, cm, cn, co, cp, cq int32
	var cr, bs, g1, g2, g3, g4, bt, cs, bu, ct, g5, cu, bv, g6, cv, g7 int32
	var cw, cx, cy, cz, cA, cB, cC, bw, r, aG, cD, cE, bx, g8, g9, an int32
	var a7, ac, ha, hb, cF, cG, hc, cH, cI, by, aH, hd, he, bz, a8, bA int32
	var bB, a9, ba, bC, bb, bD, bE, hf, hg, cJ, cK, bc, hh, bd, cL, cM int32
	var hi, cN, cO, hj, ad, cP, hk, cQ, hl, cR, hm, cS, hn, cT, ho, cU int32
	var hp, cV, cW, cX, bF, hq, hr, hs, cY, ht, hu, cZ, aI, c0, c1, c2 int32
	var c3, hv, hw, c4, hx, hy, hz, hA, bG, hB, hC, hD, hE, bH, hF, hG int32
	var c5, hH, hI, E, bI, hJ, hK, ao, hL, hM, hN, c6, ap, bJ, c7, hO int32
	var hP, hQ, c8, c9, da, hR, hS, ae, db, hT, dc, aq, dd, hU, hV, hW int32
	var de, df, dg, dh, bK, hX, hY, hZ, C, di, dj, be, dk, ar, dl, h0 int32
	var h1, h2, dm, dn, as, do, h3, h4, h5, dp, dq, dr, ds, dt, h6, h7 int32
	var af, du, h8, dv, at, dw, h9, ia, ib, dx, dy, dz, dA, bL, ic, id int32
	var ie, ig, bM, ih, ii, ij, c, R, dB, dC, ik, il, im, in, io, ip int32
	var dD, iq, ir, dE, dF, dG, dH, au, s, dI, dJ, is, it, iu, dK, dL int32
	var iv, iw, ix, bN, dM, iy, iz, iA, aJ, iB, iC, iD, iE, F, iF, aK int32
	var iG, iH, iI, dN, iJ, iK, dO, dP, dQ, dR, bf, G, bO, dS, iL, iM int32
	var iN, aL, iO, iP, iQ, iR, H, iS, aM, iT, iU, iV, dT, iW, iX, dU int32
	var dV, dW, dX, aN, A, dY, dZ, iY, iZ, i0, bP, d0, i1, i2, i3, aO int32
	var i4, i5, i6, i7, I, i8, aP, i9, ja, jb, d1, jc, jd, d2, d3, d4 int32
	var d5, bQ, d6, je, jf, u, jg, aQ, jh, ji, S, jj, d7, jk, d8, jl int32
	var jm, ag, d9, ea, jn, bg, jo, ah, eb, aR, ec, ed, ee, ef, eg, av int32
	var eh, ei, ej, ek, jp, jq, jr, el, em, en, eo, ep, eq, bR, js, jt int32
	var ju, e, T, er, es, jv, jw, jx, jy, jz, jA, et, jB, jC, eu, ev int32
	var ew, ex, aw, t, ey, ez, jD, jE, jF, eA, eB, jG, jH, jI, bS, eC int32
	var jJ, jK, jL, aS, jM, jN, jO, jP, J, jQ, aT, jR, jS, jT, eD, jU int32
	var jV, eE, eF, eG, eH, bh, K, bT, eI, jW, jX, jY, aU, jZ, j0, j1 int32
	var j2, L, j3, aV, j4, j5, j6, eJ, j7, j8, eK, eL, eM, eN, bU, eO int32
	var j9, ka, v, kb, aW, kc, kd, U, ke, eP, kf, eQ, kg, kh, ai, eR int32
	var eS, ki, bi, kj, aj, eT, aX, eU, eV, eW, eX, eY, ax, eZ, e0, e1 int32
	var e2, kk, kl, km, e3, e4, e5, e6, e7, e8, bV, kn, ko, kp, b, D int32
	var e9, fa, kq, kr, ks, fb, fc, kt, ku, kv, fd, fe, kw, kx, ky, kz int32
	var kA, kB, ff, kC, kD, fg, fh, fi, fj, kE, kF, kG, fk, kH, kI, kJ int32
	var kK, fl, fm, kL, kM, kN, fn, kO, kP, kQ, kR, fo, fp, kS, kT, kU int32
	var fq, kV, kW, kX, kY, fr, bW, ak, q, fs, ft, kZ, k0, k1, fu, fv int32
	var k2, k3, k4, fw, fx, k5, k6, k7, bX, fy, k8, k9, la, aY, lb, lc int32
	var ld, le, N, lf, aZ, lg, lh, li, fz, lj, lk, fA, fB, fC, fD, a0 int32
	var B, fE, fF, ll, lm, ln, bY, fG, lo, lp, lq, a1, lr, ls, lt, lu int32
	var O, lv, a2, lw, lx, ly, fH, lz, lA, fI, fJ, fK, fL, bZ, fM, lB int32
	var lC, w, lD, a3, lE, lF, V, lG, fN, lH, fO, lI, lJ, al, fP, fQ int32
	var lK, bj, lL, am, fR, a4, fS, fT, fU, fV, fW, ay, fX, fY, fZ, f0 int32
	var lM, lN, lO, f1, f2, f3, f4, f5, f6, az, f7, f8, lP, lQ, lR, f9 int32
	var ga, bk, gb, gc, gd, b0, b1, b2, b3, b4, ge, gf, gg, gh, gi, bl int32
	var bm, bn, bo, bp, gj, gk, gl, gm, gn, gp, gq, gr, gs, b5, b6, b7 int32
	var b8, b9, gt, gu, gv, ca, l, n, o, p, gw, gx, h, i, j, k int32
	var cb, P, Q, x, y, z, cc, W, X, Y, Z, aa, ab, aA, a5, aB int32
	var aC, aD, aE, aF, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, cd, ce, gL, gM, lS, lT, lU, cf, cg, gN, gO, gP, gQ, f, g int32
	var lV, gR, lW, lX, ch, gS, bq, lY, gT, gU, lZ, l1, l2, l3, l4, l5 int32
	var gV, ci int32
	_, _, _, _, _, _, _, _, _, _, _ = g5, iF, iS, i8, jg, jQ, j3, kb, lf, lv, lD
	gW = m.G0
	d = gW - 256
	m.G0 = d
	gX = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[64])))
	if cj == 0 {
		goto az
	}
	if cj != l0 {
		goto aA
	}
	ci = 0
y:
	m.G0 = d + 256
	return ci
az:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck + 1
aB:
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[64]))) = l0
	a6 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[65]))) = a6
	br = 0
	if a6 != 0 {
		goto aC
	}
	f = br
	g = 1
a:
	lV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[64])))
	if gR == 0 {
		goto aD
	}
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[65])))
	if f^1|base.B2i32(lX == 0) != 0 {
		bq = gR
		goto aE
	}
	ch = m.G1
	Fn4504(m, ch+18715, g, ch+1488)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[64])))
	if gS == 0 {
		goto f
	}
	bq = gS
aE:
	lY = m.G1
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[64]))) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gT {
		goto f
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU
	if gU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
f:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[64])))
	if l5 != 0 {
		goto aF
	}
	gV = -1
aG:
	ci = gV
	goto y
aA:
	gY = m.G1
	gZ = m.G6
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetString(m, g0, gY+101336)
	a = m.M
	ci = -1
	goto y
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cm + 1
aH:
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[66]))) = co
	if co == 0 {
		f = br
		g = 1
		goto a
	}
	cp = m.G1
	cq = m.Env.PyImport_AddModuleRef(m, cp+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[67]))) = cq
	if cq == 0 {
		f = br
		g = 1
		goto a
	}
	cr = 0
	bs = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[64])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	g3 = m.Env.PyObject_SetAttrString(m, g1, bs+79008, g2)
	a = m.M
	if !(cr <= g3) {
		f = cr
		g = 1
		goto a
	}
	g4 = m.G7
	bt = *(*int32)(unsafe.Add(a, uint32(g4)))
	if bt&-65536 == 51314688 {
		goto aI
	}
	cs = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bt) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bt)>>(uint(cs)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bu + 18720
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu + 43003
	ct = d + 48
	g5 = m.Env.PyOS_snprintf(m, ct, int32(200), bu+57353, d+cs)
	a = m.M
	cu = 1
	bv = 0
	g6 = m.Env.PyErr_WarnEx(m, bv, ct, cu)
	a = m.M
	if g6 < bv {
		f = bv
		g = cu
		goto a
	}
aI:
	cv = 0
	g7 = m.G1
	cw = m.Env.PyTuple_New(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[68]))) = cw
	if cw == 0 {
		f = cv
		g = 1
		goto a
	}
	cx = 0
	cy = m.G1
	cz = m.Env.PyBytes_FromStringAndSize(m, cy+104795, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[69]))) = cz
	if cz == 0 {
		f = cx
		g = 1
		goto a
	}
	cA = 0
	cB = m.G1
	cC = m.Env.PyUnicode_FromStringAndSize(m, cB+104795, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[70]))) = cC
	if cC == 0 {
		f = cA
		g = 1
		goto a
	}
	bw = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bw, int32(2727))
	a = m.M
	if r == bw {
		f = bw
		g = 1
		goto a
	}
	aG = r + 16
	cD = 0
	cE = cD
	bx = cD
aJ:
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+333056+bx))))
	an = cE
	a7 = g9 | 65280
	ac = bx + 1
aK:
	if a7&1 == 0 {
		goto aL
	}
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+333056+ac))))
	*(*uint8)(unsafe.Add(a, uint32(aG+an))) = uint8(hb)
	cF = 1
	a9 = an + cF
	ba = ac + cF
aM:
	if 2727 <= uint32(a9) {
		goto aN
	}
	if a7&512 == 0 {
		cE = a9
		bx = ba
		goto aJ
	}
	an = a9
	a7 = int32(uint32(a7) >> 1)
	ac = ba
	goto aK
aN:
	if ba != 1443 {
		goto aO
	}
	bC = 0
	bb = bC
	bD = bC
	bE = bC
aP:
	hf = m.G1
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(hf+332688+bb))))
	cJ = hg & 511
	cK = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, aG+bD, cJ, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc
	if bc == cK {
		bd = bc
		goto z
	}
	if uint32(bE) < 22 {
		bd = bc
		goto z
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bd = hh
z:
	if bd != 0 {
		goto aQ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	f = 0
	g = 1
	goto a
aL:
	cG = ac + 2
	hc = m.G1
	cH = hc + 333056 + ac
	cI = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	by = cI & 255
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cH+1))))
	if cI <= -1 {
		goto aR
	}
	bz = cG
	a8 = aH
	bA = by
A:
	bB = a8 + 3
	if bB == 0 {
		goto aS
	}
	base.MemoryCopy(m, aG+an, aG+(an-(bA+a8))+-3, bB)
aS:
	a9 = bB + an
	ba = bz
	goto aM
aR:
	if !(base.I32_extend8_s(aH) < 0) {
		bz = cG
		a8 = aH & 31
		bA = aH<<2&384 + by
		goto A
	}
	hd = m.G1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+333056+ac+2))))
	bz = ac + 3
	a8 = he
	bA = aH<<7&16256 + by
	goto A
B:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = gP
	g = gQ
	goto a
aO:
	lS = m.G1
	lT = m.G6
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	m.Env.PyErr_SetString(m, lU, lS+56996)
	a = m.M
	cf = 0
	cg = 1
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		f = cf
		g = cg
		goto a
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		f = cf
		g = cg
		goto a
	}
	gP = cf
	gQ = cg
	goto B
aT:
	hj = m.G1
	ad = aG + cN
	cP = m.Env.PyBytes_FromStringAndSize(m, ad, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[71]))) = cP
	if cP == 0 {
		goto h
	}
	hk = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, ad+103, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[72]))) = cQ
	if cQ == 0 {
		goto h
	}
	hl = m.G1
	cR = m.Env.PyBytes_FromStringAndSize(m, ad+128, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[73]))) = cR
	if cR == 0 {
		goto h
	}
	hm = m.G1
	cS = m.Env.PyBytes_FromStringAndSize(m, ad+142, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[74]))) = cS
	if cS == 0 {
		goto h
	}
	hn = m.G1
	cT = m.Env.PyBytes_FromStringAndSize(m, ad+204, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[75]))) = cT
	if cT == 0 {
		goto h
	}
	ho = m.G1
	cU = m.Env.PyBytes_FromStringAndSize(m, ad+230, int32(68))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[76]))) = cU
	if cU == 0 {
		goto h
	}
	hp = m.G1
	cV = m.Env.PyBytes_FromStringAndSize(m, ad+298, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[77]))) = cV
	if cV == 0 {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	bF = 120
aU:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq+828084+bF)))
	hs = m.Env.PyObject_Hash(m, hr)
	a = m.M
	if hs == -1 {
		goto l
	}
	cY = bF + 4
	if cY != 512 {
		bF = cY
		goto aU
	}
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht != 0 {
		goto g
	}
	hu = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	cZ = 1
	aI = m.Env.PyTuple_Pack(m, cZ, d)
	a = m.M
	if aI == 0 {
		goto aV
	}
	c0 = m.G1
	c1 = Fn4493(m, 0, c0+705664, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[78]))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c2 {
		c4 = c1
		goto aW
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c3
	if c3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[78])))
	c4 = hw
aW:
	if c4 != 0 {
		goto D
	}
aV:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto D
	}
	f = 1
	g = cZ
	goto a
aQ:
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(hi+828084+bb+120))) = bd
	cN = bD + cJ
	cO = bE + 1
	if cO != 91 {
		bb = bb + 4
		bD = cN
		bE = cO
		goto aP
	}
	goto aT
h:
	cd = 0
	ce = 1
	gL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gL {
		f = cd
		g = ce
		goto a
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gM
	if gM == 0 {
		gP = cd
		gQ = ce
		goto B
	}
	f = cd
	g = ce
	goto a
g:
	gK = 1
	f = gK
	g = gK
	goto a
D:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto g
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[79])))
	if hA == 0 {
		goto aY
	}
	bG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[64])))
	hC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[80])))
	hD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[81])))
	hE = m.Env.PyObject_SetAttr(m, hB, hC, hD)
	a = m.M
	if hE < 0 {
		goto g
	}
aY:
	bH = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bH == 0 {
		goto g
	}
	hF = m.G1
	hG = m.Env.PyDict_GetItemString(m, bH, hF+18720)
	a = m.M
	if hG != 0 {
		goto aZ
	}
	c5 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	hI = m.Env.PyDict_SetItemString(m, bH, c5+18720, hH)
	a = m.M
	if hI < 0 {
		goto g
	}
aZ:
	E = m.G1
	bI = m.G10
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85]))) = E + 828564
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86]))) = E + 828512
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87]))) = E + 828500
	hJ = Fn4494(m)
	a = m.M
	if hJ < 0 {
		goto g
	}
	hK = Fn4495(m)
	a = m.M
	if hK < 0 {
		goto g
	}
	ao = 1
	hL = Fn4496(m)
	a = m.M
	if !(0 <= hL) {
		f = ao
		g = 1
		goto a
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[88])))
	c6 = 0
	ap = Fn4497(m, hN, c6, c6)
	a = m.M
	if ap == 0 {
		f = ao
		g = 5
		goto a
	}
	bJ = 0
	c7 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[65])))
	hP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[88])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, ap)
	a = m.M
	if bJ <= hQ {
		goto a0
	}
	x = 5
	y = ap
	z = bJ
d:
	cc = 0
	W = x
	X = y
	Y = z
	Z = cc
	aa = cc
	ab = cc
i:
	aA = W
	a5 = X
	aB = Y
	aC = Z
	aD = 0
	aE = aa
	aF = ab
E:
	gy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gy {
		goto F
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gz
	if gz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if aD == 0 {
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gA {
		goto m
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gB
	if gB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if aE == 0 {
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto n
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if aC == 0 {
		goto o
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gE {
		goto o
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gF
	if gF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	if aF == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gG {
		goto p
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gH
	if gH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if aB == 0 {
		f = ao
		g = aA
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gI {
		f = ao
		g = aA
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gJ
	if gJ != 0 {
		f = ao
		g = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	f = ao
	g = aA
	goto a
a0:
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto G
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	da = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[90])))
	ae = Fn4497(m, hS, d+48, 1)
	a = m.M
	if ae == 0 {
		f = 1
		g = 6
		goto a
	}
	db = 6
	hT = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[89])))
	aq = Fn4498(m, ae, dc)
	a = m.M
	if aq == 0 {
		x = db
		y = ae
		z = bJ
		goto d
	}
	dd = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[65])))
	hW = m.Env.PyDict_SetItem(m, hV, dc, aq)
	a = m.M
	if hW < dd {
		h = db
		i = ae
		j = dd
		k = aq
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto H
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	bK = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[93])))
	C = Fn4497(m, hZ, d+48, 2)
	a = m.M
	if C != 0 {
		goto a1
	}
	f = 1
	g = 7
	goto a
e:
	x = P
	y = Q
	z = 0
	goto d
b:
	cb = 0
	aA = h
	a5 = i
	aB = j
	aC = cb
	aD = k
	aE = cb
	aF = cb
	goto E
a1:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	be = 7
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[91])))
	ar = Fn4498(m, C, dk)
	a = m.M
	if ar == 0 {
		P = be
		Q = C
		goto e
	}
	dl = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[65])))
	h2 = m.Env.PyDict_SetItem(m, h1, dk, ar)
	a = m.M
	if h2 < dl {
		h = be
		i = C
		j = dl
		k = ar
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	as = Fn4498(m, C, dj)
	a = m.M
	if as == 0 {
		P = be
		Q = C
		goto e
	}
	do = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[65])))
	h5 = m.Env.PyDict_SetItem(m, h4, dj, as)
	a = m.M
	if h5 < do {
		h = be
		i = C
		j = do
		k = as
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		goto K
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dq
	if dq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dt = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[95])))
	af = Fn4497(m, h7, d+48, 1)
	a = m.M
	if af == 0 {
		f = 1
		g = 9
		goto a
	}
	du = 9
	h8 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[94])))
	at = Fn4498(m, af, dv)
	a = m.M
	if at == 0 {
		P = du
		Q = af
		goto e
	}
	dw = 0
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[65])))
	ib = m.Env.PyDict_SetItem(m, ia, dv, at)
	a = m.M
	if ib < dw {
		h = du
		i = af
		j = dw
		k = at
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto M
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto N
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	bL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[65])))
	id = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	ie = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[97])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		f = 1
		g = 11
		goto a
	}
	bM = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[98])))
	ii = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[99])))
	ij = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[100])))
	c = Fn4499(m, ih, ii, ij)
	a = m.M
	if c == 0 {
		f = 1
		g = 15
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		x = 15
		y = c
		z = 0
		goto d
	}
	dB = 0
	dC = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[101])))
	il = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[102])))
	im = m.Env.PyDict_SetItem(m, R, ik, il)
	a = m.M
	if im < dB {
		gx = dB
		goto O
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	io = m.G10
	ip = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[103])))
	if in != io {
		goto a2
	}
	iq = m.Env.PyDict_SetItem(m, c, dD, R)
	a = m.M
	dE = iq
a3:
	dF = 0
	if dE < dF {
		gx = dF
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	au = 27
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		P = au
		Q = c
		goto e
	}
	dI = 0
	dJ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[104])))
	it = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105])))
	iu = m.Env.PyDict_SetItem(m, s, is, it)
	a = m.M
	if iu < dI {
		h = au
		i = c
		j = dI
		k = s
		goto b
	}
	dK = 0
	dL = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[106])))
	iw = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[107])))
	ix = m.Env.PyDict_SetItem(m, s, iv, iw)
	a = m.M
	if ix < dK {
		h = au
		i = c
		j = dK
		k = s
		goto b
	}
	bN = 0
	dM = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[108])))
	iz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[109])))
	iA = m.Env.PyDict_SetItem(m, s, iy, iz)
	a = m.M
	if iA < bN {
		h = au
		i = c
		j = bN
		k = s
		goto b
	}
	aJ = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[110])))
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[99])))
	iD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65])))
	iE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[111])))
	F = Fn4500(m, aJ+705552, iB, iC, iD, iE)
	a = m.M
	if F == 0 {
		h = au
		i = c
		j = bN
		k = s
		goto b
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = m.G10
	iI = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[112])))
	if iG != iH {
		goto a4
	}
	iJ = m.Env.PyDict_SetItem(m, c, dN, F)
	a = m.M
	dO = iJ
a5:
	dP = 0
	if dO < dP {
		l = au
		n = c
		o = dP
		p = F
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bf = 30
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		P = bf
		Q = c
		goto e
	}
	bO = 0
	dS = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[108])))
	iM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[113])))
	iN = m.Env.PyDict_SetItem(m, G, iL, iM)
	a = m.M
	if iN < bO {
		l = bf
		n = c
		o = bO
		p = G
		goto c
	}
	aL = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[114])))
	iP = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65])))
	iR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[115])))
	H = Fn4500(m, aL+705568, iO, iP, iQ, iR)
	a = m.M
	if H == 0 {
		l = bf
		n = c
		o = bO
		p = G
		goto c
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	if aM == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = m.G10
	iV = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[116])))
	if iT != iU {
		goto a6
	}
	iW = m.Env.PyDict_SetItem(m, c, dT, H)
	a = m.M
	dU = iW
a7:
	dV = 0
	if dU < dV {
		h = bf
		i = c
		j = dV
		k = H
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	aN = 38
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		P = aN
		Q = c
		goto e
	}
	dY = 0
	dZ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[117])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[118])))
	i0 = m.Env.PyDict_SetItem(m, A, iY, iZ)
	a = m.M
	if i0 < dY {
		h = aN
		i = c
		j = dY
		k = A
		goto b
	}
	bP = 0
	d0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[108])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[91])))
	i3 = m.Env.PyDict_SetItem(m, A, i1, i2)
	a = m.M
	if i3 < bP {
		h = aN
		i = c
		j = bP
		k = A
		goto b
	}
	aO = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[119])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[65])))
	i7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	I = Fn4500(m, aO+705584, i4, i5, i6, i7)
	a = m.M
	if I == 0 {
		h = aN
		i = c
		j = bP
		k = A
		goto b
	}
	i8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = m.G10
	jb = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[121])))
	if i9 != ja {
		goto a8
	}
	jc = m.Env.PyDict_SetItem(m, c, d1, I)
	a = m.M
	d2 = jc
a9:
	d3 = 0
	if d2 < d3 {
		l = aN
		n = c
		o = d3
		p = I
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bQ = 0
	d6 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[98])))
	jf = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[68])))
	u = Fn4501(m, je, jf, c)
	a = m.M
	if u != 0 {
		goto ba
	}
	gt = 15
	gu = c
	gv = bQ
bb:
	ca = 0
	W = gt
	X = gu
	Y = ca
	Z = gv
	aa = ca
	ab = ca
	goto i
O:
	h = 15
	i = c
	j = gx
	k = R
	goto b
a2:
	ir = m.Env.PyObject_SetItem(m, c, dD, R)
	a = m.M
	dE = ir
	goto a3
a4:
	iK = m.Env.PyObject_SetItem(m, c, dN, F)
	a = m.M
	dO = iK
	goto a5
c:
	gw = 0
	W = l
	X = n
	Y = o
	Z = gw
	aa = p
	ab = gw
	goto i
a6:
	iX = m.Env.PyObject_SetItem(m, c, dT, H)
	a = m.M
	dU = iX
	goto a7
a8:
	jd = m.Env.PyObject_SetItem(m, c, d1, I)
	a = m.M
	d2 = jd
	goto a9
ba:
	jg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	aQ = 14
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[88])))
	S = Fn4502(m, ji)
	a = m.M
	if S == 0 {
		gp = aQ
		gq = c
		gr = bQ
		gs = u
		goto T
	}
	jj = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[122])))
	jk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if d8 == 0 {
		goto bc
	}
	jl = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, S, d7)
	a = m.M
	ag = jl
bd:
	if ag == 0 {
		gj = aQ
		gk = c
		gl = bQ
		gm = u
		gn = S
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	jn = m.G12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jn
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bg
	jo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[123])))
	if ah == bg {
		bl = aQ
		bm = c
		bn = ag
		bo = u
		bp = bg
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb + 1
be:
	aR = m.Env.PyObject_Vectorcall(m, ag, d+52, int32(-2147483648), ah)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if aR == 0 {
		gf = aQ
		gg = c
		gh = u
		gi = bg
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eg
	av = Fn4503(m, aR, d+52, -2147483647)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Z:
	if av == 0 {
		l = aQ
		n = c
		o = eg
		p = u
		goto c
	}
	ej = 0
	ek = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[65])))
	jq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[98])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, av)
	a = m.M
	if ej <= jr {
		goto bf
	}
	b0 = 15
	b1 = c
	b2 = ej
	b3 = av
	b4 = u
aa:
	ge = 0
	aA = b0
	a5 = b1
	aB = b2
	aC = ge
	aD = b3
	aE = b4
	aF = ge
	goto E
t:
	W = b5
	X = b6
	Y = b7
	Z = b8
	aa = b9
	ab = 0
	goto i
T:
	b5 = gp
	b6 = gq
	b7 = 0
	b8 = gr
	b9 = gs
	goto t
bc:
	jm = m.Env.PyObject_GetAttr(m, S, d7)
	a = m.M
	ag = jm
	goto bd
U:
	W = gj
	X = gk
	Y = 0
	Z = gl
	aa = gm
	ab = gn
	goto i
j:
	W = bl
	X = bm
	Y = bn
	Z = 0
	aa = bo
	ab = bp
	goto i
Y:
	bl = gf
	bm = gg
	bn = 0
	bo = gh
	bp = gi
	goto j
bf:
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto ac
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto ad
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	bR = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	jt = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
	ju = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[125])))
	e = Fn4499(m, js, jt, ju)
	a = m.M
	if e == 0 {
		f = 1
		g = 57
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		x = 57
		y = e
		z = 0
		goto d
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[126])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[127])))
	jx = m.Env.PyDict_SetItem(m, T, jv, jw)
	a = m.M
	if jx < er {
		gc = er
		goto ae
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jz = m.G10
	jA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[103])))
	if jy != jz {
		goto bg
	}
	jB = m.Env.PyDict_SetItem(m, e, et, T)
	a = m.M
	eu = jB
bh:
	ev = 0
	if eu < ev {
		gc = ev
		goto ae
	}
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto af
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	aw = 69
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		P = aw
		Q = e
		goto e
	}
	ey = 0
	ez = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[128])))
	jE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[129])))
	jF = m.Env.PyDict_SetItem(m, t, jD, jE)
	a = m.M
	if jF < ey {
		l = aw
		n = e
		o = ey
		p = t
		goto c
	}
	eA = 0
	eB = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[126])))
	jH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[129])))
	jI = m.Env.PyDict_SetItem(m, t, jG, jH)
	a = m.M
	if jI < eA {
		l = aw
		n = e
		o = eA
		p = t
		goto c
	}
	bS = 0
	eC = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[108])))
	jK = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[109])))
	jL = m.Env.PyDict_SetItem(m, t, jJ, jK)
	a = m.M
	if jL < bS {
		l = aw
		n = e
		o = bS
		p = t
		goto c
	}
	aS = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[130])))
	jN = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[99])))
	jO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[65])))
	jP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[131])))
	J = Fn4500(m, aS+705600, jM, jN, jO, jP)
	a = m.M
	if J == 0 {
		l = aw
		n = e
		o = bS
		p = t
		goto c
	}
	jQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
	if aT == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = m.G10
	jT = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[112])))
	if jR != jS {
		goto bi
	}
	jU = m.Env.PyDict_SetItem(m, e, eD, J)
	a = m.M
	eE = jU
bj:
	eF = 0
	if eE < eF {
		h = aw
		i = e
		j = eF
		k = J
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto ag
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	bh = 72
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		P = bh
		Q = e
		goto e
	}
	bT = 0
	eI = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[108])))
	jX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[132])))
	jY = m.Env.PyDict_SetItem(m, K, jW, jX)
	a = m.M
	if jY < bT {
		h = bh
		i = e
		j = bT
		k = K
		goto b
	}
	aU = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[99])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[65])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134])))
	L = Fn4500(m, aU+705616, jZ, j0, j1, j2)
	a = m.M
	if L == 0 {
		h = bh
		i = e
		j = bT
		k = K
		goto b
	}
	j3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = K
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	if aV == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G10
	j6 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[116])))
	if j4 != j5 {
		goto bk
	}
	j7 = m.Env.PyDict_SetItem(m, e, eJ, L)
	a = m.M
	eK = j7
bl:
	eL = 0
	if eK < eL {
		l = bh
		n = e
		o = eL
		p = L
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eM {
		goto ah
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eN
	if eN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bU = 0
	eO = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[124])))
	ka = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[68])))
	v = Fn4501(m, j9, ka, e)
	a = m.M
	if v != 0 {
		goto bm
	}
	x = 57
	y = e
	z = bU
	goto d
ae:
	gd = 0
	W = 57
	X = e
	Y = gc
	Z = gd
	aa = T
	ab = gd
	goto i
bg:
	jC = m.Env.PyObject_SetItem(m, e, et, T)
	a = m.M
	eu = jC
	goto bh
bi:
	jV = m.Env.PyObject_SetItem(m, e, eD, J)
	a = m.M
	eE = jV
	goto bj
bk:
	j8 = m.Env.PyObject_SetItem(m, e, eJ, L)
	a = m.M
	eK = j8
	goto bl
bm:
	kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	aW = 56
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[88])))
	U = Fn4502(m, kd)
	a = m.M
	if U == 0 {
		l = aW
		n = e
		o = bU
		p = v
		goto c
	}
	ke = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[122])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eQ == 0 {
		goto bn
	}
	kg = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, U, eP)
	a = m.M
	ai = kg
bo:
	if ai == 0 {
		bl = aW
		bm = e
		bn = bU
		bo = v
		bp = U
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto ai
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	ki = m.G12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ki
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	kj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[123])))
	if aj == bi {
		b5 = aW
		b6 = e
		b7 = bi
		b8 = ai
		b9 = v
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eT + 1
bp:
	aX = m.Env.PyObject_Vectorcall(m, ai, d+52, int32(-2147483648), aj)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eV
	if eV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		goto ak
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	if aX != 0 {
		goto bq
	}
	b5 = aW
	b6 = e
	b7 = bi
	b8 = 0
	b9 = v
	goto t
bn:
	kh = m.Env.PyObject_GetAttr(m, U, eP)
	a = m.M
	ai = kh
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eY
	ax = Fn4503(m, aX, d+52, -2147483647)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto al
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	if ax == 0 {
		l = aW
		n = e
		o = eY
		p = v
		goto c
	}
	e1 = 0
	e2 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[65])))
	kl = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[124])))
	km = m.Env.PyDict_SetItem(m, kk, kl, ax)
	a = m.M
	if !(e1 <= km) {
		b0 = 57
		b1 = e
		b2 = e1
		b3 = ax
		b4 = v
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		goto an
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto ao
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	bV = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	ko = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[99])))
	kp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[136])))
	b = Fn4499(m, kn, ko, kp)
	a = m.M
	if b == 0 {
		f = 1
		g = 88
		goto a
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		x = 88
		y = b
		z = 0
		goto d
	}
	e9 = 0
	fa = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[137])))
	kr = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[138])))
	ks = m.Env.PyDict_SetItem(m, D, kq, kr)
	a = m.M
	if ks < e9 {
		bk = e9
		goto k
	}
	fb = 0
	fc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[139])))
	ku = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[140])))
	kv = m.Env.PyDict_SetItem(m, D, kt, ku)
	a = m.M
	if kv < fb {
		bk = fb
		goto k
	}
	fd = 0
	fe = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[141])))
	kx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[138])))
	ky = m.Env.PyDict_SetItem(m, D, kw, kx)
	a = m.M
	if ky < fd {
		bk = fd
		goto k
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kA = m.G10
	kB = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[103])))
	if kz != kA {
		goto br
	}
	kC = m.Env.PyDict_SetItem(m, b, ff, D)
	a = m.M
	fg = kC
bs:
	fh = 0
	if fg < fh {
		bk = fh
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto ap
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kF = m.G10
	kG = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[137])))
	if kE != kF {
		goto bt
	}
	kH = m.G5
	kI = m.Env.PyDict_SetItem(m, b, fk, kH)
	a = m.M
	fl = kI
bu:
	fm = 0
	if fm <= fl {
		goto bv
	}
	x = 100
	y = b
	z = fm
	goto d
k:
	gb = 0
	W = 88
	X = b
	Y = bk
	Z = gb
	aa = D
	ab = gb
	goto i
br:
	kD = m.Env.PyObject_SetItem(m, b, ff, D)
	a = m.M
	fg = kD
	goto bs
bt:
	kJ = m.G5
	kK = m.Env.PyObject_SetItem(m, b, fk, kJ)
	a = m.M
	fl = kK
	goto bu
bv:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G10
	kN = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[139])))
	if kL != kM {
		goto bw
	}
	kO = m.G5
	kP = m.Env.PyDict_SetItem(m, b, fn, kO)
	a = m.M
	fo = kP
bx:
	fp = 0
	if fp <= fo {
		goto by
	}
	x = 101
	y = b
	z = fp
	goto d
bw:
	kQ = m.G5
	kR = m.Env.PyObject_SetItem(m, b, fn, kQ)
	a = m.M
	fo = kR
	goto bx
by:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kT = m.G10
	kU = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[141])))
	if kS != kT {
		goto bz
	}
	kV = m.G5
	kW = m.Env.PyDict_SetItem(m, b, fq, kV)
	a = m.M
	fr = kW
bA:
	bW = 0
	if bW <= fr {
		goto bB
	}
	x = 102
	y = b
	z = bW
	goto d
bz:
	kX = m.G5
	kY = m.Env.PyObject_SetItem(m, b, fq, kX)
	a = m.M
	fr = kY
	goto bA
bB:
	ak = 104
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		x = ak
		y = b
		z = bW
		goto d
	}
	fs = 0
	ft = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[142])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[143])))
	k1 = m.Env.PyDict_SetItem(m, q, kZ, k0)
	a = m.M
	if k1 < fs {
		l = ak
		n = b
		o = fs
		p = q
		goto c
	}
	fu = 0
	fv = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[144])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[145])))
	k4 = m.Env.PyDict_SetItem(m, q, k2, k3)
	a = m.M
	if k4 < fu {
		l = ak
		n = b
		o = fu
		p = q
		goto c
	}
	fw = 0
	fx = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[146])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[105])))
	k7 = m.Env.PyDict_SetItem(m, q, k5, k6)
	a = m.M
	if k7 < fw {
		l = ak
		n = b
		o = fw
		p = q
		goto c
	}
	bX = 0
	fy = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[108])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[147])))
	la = m.Env.PyDict_SetItem(m, q, k8, k9)
	a = m.M
	if la < bX {
		l = ak
		n = b
		o = bX
		p = q
		goto c
	}
	aY = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[148])))
	lc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
	ld = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[65])))
	le = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[149])))
	N = Fn4500(m, aY+705632, lb, lc, ld, le)
	a = m.M
	if N == 0 {
		l = ak
		n = b
		o = bX
		p = q
		goto c
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = q
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
	if aZ == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G10
	li = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[150])))
	if lg != lh {
		goto bC
	}
	lj = m.Env.PyDict_SetItem(m, b, fz, N)
	a = m.M
	fA = lj
bD:
	fB = 0
	if fA < fB {
		h = ak
		i = b
		j = fB
		k = N
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	a0 = 126
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		P = a0
		Q = b
		goto e
	}
	fE = 0
	fF = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[146])))
	lm = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[105])))
	ln = m.Env.PyDict_SetItem(m, B, ll, lm)
	a = m.M
	if ln < fE {
		h = a0
		i = b
		j = fE
		k = B
		goto b
	}
	bY = 0
	fG = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[108])))
	lp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[151])))
	lq = m.Env.PyDict_SetItem(m, B, lo, lp)
	a = m.M
	if lq < bY {
		h = a0
		i = b
		j = bY
		k = B
		goto b
	}
	a1 = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	ls = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
	lt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[65])))
	lu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[153])))
	O = Fn4500(m, a1+705648, lr, ls, lt, lu)
	a = m.M
	if O == 0 {
		h = a0
		i = b
		j = bY
		k = B
		goto b
	}
	lv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
	if a2 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lx = m.G10
	ly = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[154])))
	if lw != lx {
		goto bE
	}
	lz = m.Env.PyDict_SetItem(m, b, fH, O)
	a = m.M
	fI = lz
bF:
	fJ = 0
	if fI < fJ {
		l = a0
		n = b
		o = fJ
		p = O
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto ar
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	bZ = 0
	fM = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[135])))
	lC = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[68])))
	w = Fn4501(m, lB, lC, b)
	a = m.M
	if w != 0 {
		goto bG
	}
	gt = 88
	gu = b
	gv = bZ
	goto bb
bC:
	lk = m.Env.PyObject_SetItem(m, b, fz, N)
	a = m.M
	fA = lk
	goto bD
bE:
	lA = m.Env.PyObject_SetItem(m, b, fH, O)
	a = m.M
	fI = lA
	goto bF
bG:
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	a3 = 87
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[88])))
	V = Fn4502(m, lF)
	a = m.M
	if V == 0 {
		gp = a3
		gq = b
		gr = bZ
		gs = w
		goto T
	}
	lG = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[122])))
	lH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fO == 0 {
		goto bH
	}
	lI = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, V, fN)
	a = m.M
	al = lI
bI:
	if al == 0 {
		gj = a3
		gk = b
		gl = bZ
		gm = w
		gn = V
		goto U
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto as
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fQ
	if fQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	lK = m.G12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lK
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bj
	lL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[123])))
	if am == bj {
		bl = a3
		bm = b
		bn = al
		bo = w
		bp = bj
		goto j
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fR + 1
bJ:
	a4 = m.Env.PyObject_Vectorcall(m, al, d+52, int32(-2147483648), am)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fS {
		goto at
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
at:
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fU {
		goto au
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fV
	if fV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	if a4 == 0 {
		gf = a3
		gg = b
		gh = w
		gi = bj
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	ay = Fn4503(m, a4, d+52, -2147483647)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fX {
		goto av
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	if fY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	if ay == 0 {
		l = a3
		n = b
		o = fW
		p = w
		goto c
	}
	fZ = 0
	f0 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[65])))
	lN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[135])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ay)
	a = m.M
	if fZ <= lO {
		goto bK
	}
	b0 = 88
	b1 = b
	b2 = fZ
	b3 = ay
	b4 = w
	goto aa
bH:
	lJ = m.Env.PyObject_GetAttr(m, V, fN)
	a = m.M
	al = lJ
	goto bI
bK:
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f1 {
		goto aw
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f2
	if f2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aw:
	f3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f3 {
		goto ax
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f4
	if f4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f5 {
		goto ay
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	if f6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ay:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto g
	}
	f7 = 0
	f8 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[65])))
	lQ = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[155])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, az)
	a = m.M
	if !(f7 <= lR) {
		x = 1
		y = az
		z = f7
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f9 {
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ga
	if ga != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
aD:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto f
	}
	l1 = m.G1
	l2 = m.G3
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.Env.PyErr_SetString(m, l3, l1+18715)
	a = m.M
	goto f
aF:
	gV = 0
	goto aG
}
func Fn7521(m *base.Module, l0 int32) int32 {
	a := m.M
	var by, hm, b, hn, co, ho, hp, hq, cp, cq, be, T, cr, cs, ct, cu int32
	var cv, cw, bz, hr, hs, ht, hu, bA, cx, bB, cy, hv, bC, hw, cz, hx int32
	var cA, cB, cC, cD, cE, cF, cG, cH, q, aQ, cI, cJ, bD, hy, hz, ap int32
	var bf, ah, hA, hB, cK, cL, hC, cM, cN, bE, aR, hD, hE, bF, bg, bG int32
	var bH, bh, bi, bI, bj, bJ, bK, hF, cO, cP, bk, hG, bl, cQ, cR, hH int32
	var cS, cT, hI, ai, cU, hJ, cV, hK, cW, hL, cX, hM, cY, hN, cZ, hO int32
	var c0, c1, c2, bL, bM, hP, hQ, hR, c3, hS, c4, hT, c5, c6, aS, bN int32
	var bO, hU, hV, hW, bP, c7, c8, bm, hX, hY, c9, aT, da, db, dc, dd int32
	var hZ, h0, de, h1, h2, h3, h4, bQ, h5, h6, h7, h8, bR, h9, ia, df int32
	var dg, ib, ic, N, bS, dh, id, di, ie, dj, O, ig, bT, ih, ii, aq int32
	var dk, dl, ij, ik, il, dm, dn, bn, im, do, in, l, aU, dp, dq, dr int32
	var ds, I, dt, ar, du, io, ip, iq, dv, dw, as, dx, ir, is, it, dy int32
	var dz, at, dA, iu, iv, iw, dB, dC, au, dD, ix, iy, iz, dE, dF, av int32
	var dG, iA, iB, iC, dH, dI, dJ, dK, bo, iD, iE, iF, o, bp, dL, dM int32
	var dN, U, dO, aw, dP, iG, iH, iI, dQ, dR, ax, dS, iJ, iK, iL, dT int32
	var dU, ay, dV, iM, iN, iO, dW, dX, az, dY, iP, iQ, iR, dZ, d0, d1 int32
	var d2, d3, iS, iT, aj, d4, iU, d5, aA, d6, iV, iW, iX, d7, d8, d9 int32
	var ea, eb, bU, iY, iZ, i0, i1, bV, bW, i2, i3, i4, i5, i6, i7, V int32
	var i8, ec, i9, ed, ja, jb, P, ee, ef, eg, bX, jc, jd, y, bY, je int32
	var eh, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bq, ei, ej, jq int32
	var jr, aV, bZ, ek, el, em, aB, en, eo, ep, eq, er, es, js, jt, ju int32
	var et, eu, jv, jw, W, jx, ev, jy, ew, jz, jA, ak, ex, ey, jB, jC int32
	var aW, aC, ez, eA, eB, eC, eD, eE, jD, jE, jF, eF, eG, jG, jH, X int32
	var jI, eH, jJ, eI, jK, jL, C, eJ, eK, b0, b1, jM, jN, z, b2, jO int32
	var eL, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, br, eM, eN, j0 int32
	var j1, r, b3, j2, eO, eP, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, bs, ke, bt, b4, eQ, J, b5, kf, kg, eR, kh, ki, eS, eT, eU int32
	var eV, eW, aX, b6, eX, eY, eZ, e0, aD, e1, e2, e3, e4, e5, e6, kj int32
	var kk, kl, e7, e8, km, kn, Y, ko, e9, kp, fa, kq, kr, aE, fb, fc int32
	var fd, ks, kt, aF, fe, ff, fg, fh, ku, kv, kw, fi, fj, kx, ky, Z int32
	var kz, fk, kA, fl, kB, kC, aG, fm, fn, fo, kD, kE, aH, fp, fq, fr int32
	var fs, kF, kG, kH, ft, fu, kI, kJ, aI, fv, kK, kL, aJ, fw, fx, fy int32
	var fz, kM, kN, kO, fA, fB, kP, aK, kQ, kR, fC, fD, al, fE, fF, kS int32
	var kT, kU, fG, fH, kV, aL, kW, kX, fI, fJ, am, fK, fL, kY, kZ, k0 int32
	var fM, fN, k1, k2, an, fO, aM, aN, fP, fQ, fR, fS, fT, fU, k3, k4 int32
	var k5, fV, fW, s, fX, bu, fY, k6, k7, k8, fZ, f0, k9, la, lb, b7 int32
	var f1, lc, ld, le, aY, lf, lg, lh, li, aa, lj, aZ, f2, f3, lk, ll int32
	var lm, f4, f5, D, f6, b8, f7, ln, lo, lp, b9, f8, lq, lr, ls, a0 int32
	var lt, lu, lv, lw, ab, lx, a1, f9, ga, ly, lz, lA, gb, gc, t, gd int32
	var bv, ge, lB, lC, lD, gf, gg, lE, lF, lG, ca, gh, lH, lI, lJ, a2 int32
	var lK, lL, lM, lN, ac, lO, a3, gi, gj, lP, lQ, lR, gk, gl, E, gm int32
	var cb, gn, lS, lT, lU, cc, gp, lV, lW, lX, a4, lY, lZ, l1, l2, ad int32
	var l3, a5, gq, gr, l4, l5, l6, gs, gt, F, gu, cd, gv, l7, l8, l9 int32
	var ce, gw, ma, mb, mc, a6, md, me, mf, mg, ae, mh, a7, gx, gy, mi int32
	var mj, mk, gz, gA, G, gB, cf, gC, ml, mm, mn, cg, gD, mo, mp, mq int32
	var a8, mr, ms, mt, mu, af, mv, a9, gE, gF, mw, mx, my, gG, gH, H int32
	var gI, ch, gJ, mz, mA, mB, ci, gK, mC, mD, mE, ba, mF, mG, mH, mI int32
	var ag, mJ, bb, gL, gM, mK, mL, mM, gN, gO, aO, gP, gQ, mN, mO, mP int32
	var gR, gS, gT, gU, K, L, f, g, h, u, v, p, w, gV, gW, i int32
	var j, k, gX, gY, bc, bd, A, x, B, gZ, g0, cj, Q, R, S, g1 int32
	var g2, n, aP, g3, ck, g4, g5, g6, mQ, mR, mS, cl, g7, g8, g9, ha int32
	var hb, ao, hc, c, d, e, bw, hd, he, hf, hg, mT, hh, mU, mV, cm int32
	var hi, bx, mW, hj, hk, mX, mY, mZ, m0, m1, m2, hl, cn int32
	var m3, m4, m5, m6 int64
	_, _, _, _, _, _, _, _ = hv, lj, lx, lO, l3, mh, mv, mJ
	by = 0
	hm = m.G0
	b = hm - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	hn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[156])))
	if co == by {
		goto aQ
	}
	if co == l0 {
		cn = by
		goto y
	}
	ho = m.G1
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+103156)
	a = m.M
	cn = -1
y:
	m.G0 = b + 272
	return cn
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp + 1
aR:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[156]))) = l0
	be = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[157]))) = be
	T = 1
	if be == 0 {
		ao = T
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cr {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
aS:
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[158]))) = ct
	if ct == 0 {
		ao = T
		goto i
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[159]))) = cv
	if cv == 0 {
		ao = T
		goto i
	}
	cw = 0
	bz = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[156])))
	hs = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[158])))
	ht = m.Env.PyObject_SetAttrString(m, hr, bz+79008, hs)
	a = m.M
	if cw <= ht {
		goto aT
	}
	c = cw
	d = T
	e = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto m
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto m
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto n
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	mT = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[156])))
	if hh == 0 {
		goto aU
	}
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[157])))
	if e^1|base.B2i32(mV == 0) != 0 {
		bx = hh
		goto aV
	}
	cm = m.G1
	Fn7535(m, cm+48466, d, cm+2342)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[156])))
	if hi == 0 {
		goto h
	}
	bx = hi
aV:
	mW = m.G1
	*(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[156]))) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hj {
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hk
	if hk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
h:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[156])))
	if m2 != 0 {
		goto aW
	}
	hl = -1
aX:
	cn = hl
	goto y
i:
	hc = 0
	c = hc
	d = ao
	e = hc
	goto a
aT:
	hu = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(hu)))
	if bA&-65536 == 51314688 {
		goto aY
	}
	cx = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bA)>>(uint(cx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB + 48471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 43003
	cy = b + 64
	hv = m.Env.PyOS_snprintf(m, cy, int32(200), bB+57353, b+cx)
	a = m.M
	bC = 0
	hw = m.Env.PyErr_WarnEx(m, bC, cy, int32(1))
	a = m.M
	if hw < bC {
		hb = bC
		goto z
	}
aY:
	cz = 0
	hx = m.G1
	cA = m.Env.PyTuple_New(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[160]))) = cA
	if cA != 0 {
		goto aZ
	}
	c = cz
	d = T
	e = 0
	goto a
z:
	c = hb
	d = 1
	e = 0
	goto a
aZ:
	cB = 0
	cC = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+104795, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[161]))) = cD
	if cD == 0 {
		c = cB
		d = T
		e = 0
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+104795, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[162]))) = cG
	if cG == 0 {
		c = cE
		d = T
		e = 0
		goto a
	}
	cH = 0
	q = m.Env.PyBytes_FromStringAndSize(m, cH, int32(2800))
	a = m.M
	if q == 0 {
		c = cH
		d = T
		e = 0
		goto a
	}
	aQ = q + 16
	cI = 0
	cJ = cI
	bD = cI
a0:
	hy = m.G1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy+557952+bD))))
	ap = cJ
	bf = hz | 65280
	ah = bD + 1
a1:
	if bf&1 == 0 {
		goto a2
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+557952+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+ap))) = uint8(hB)
	cK = 1
	bh = ap + cK
	bi = ah + cK
a3:
	if 2800 <= uint32(bh) {
		goto a4
	}
	if bf&512 == 0 {
		cJ = bh
		bD = bi
		goto a0
	}
	ap = bh
	bf = int32(uint32(bf) >> 1)
	ah = bi
	goto a1
a4:
	if bi != 1837 {
		goto a5
	}
	bI = 0
	bj = bI
	bJ = bI
	bK = bI
a6:
	hF = m.G1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(hF+557520+bj))))
	cP = 0
	bk = m.Env.PyUnicode_DecodeUTF8(m, aQ+bJ, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	if bk == cP {
		bl = bk
		goto A
	}
	if uint32(bK) < 23 {
		bl = bk
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = hG
A:
	if bl != 0 {
		goto a7
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	hb = 0
	goto z
a2:
	cL = ah + 2
	hC = m.G1
	cM = hC + 557952 + ah
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	bE = cN & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	if cN <= -1 {
		goto a8
	}
	bF = cL
	bg = aR
	bG = bE
B:
	bH = bg + 3
	if bH == 0 {
		goto a9
	}
	base.MemoryCopy(m, aQ+ap, aQ+(ap-(bG+bg))+-3, bH)
a9:
	bh = bH + ap
	bi = bF
	goto a3
a8:
	if !(base.I32_extend8_s(aR) < 0) {
		bF = cL
		bg = aR & 31
		bG = aR<<2&384 + bE
		goto B
	}
	hD = m.G1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+557952+ah+2))))
	bF = ah + 3
	bg = hE
	bG = aR<<7&16256 + bE
	goto B
C:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ao = ha
	goto i
a5:
	mQ = m.G1
	mR = m.G6
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	m.Env.PyErr_SetString(m, mS, mQ+56996)
	a = m.M
	cl = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g7 <= 1073741823 {
		goto ba
	}
	c = 0
	d = cl
	e = 0
	goto a
bb:
	hI = m.G1
	ai = aQ + cS
	cU = m.Env.PyBytes_FromStringAndSize(m, ai, int32(182))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[163]))) = cU
	if cU == 0 {
		goto j
	}
	hJ = m.G1
	cV = m.Env.PyBytes_FromStringAndSize(m, ai+182, int32(264))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[164]))) = cV
	if cV == 0 {
		goto j
	}
	hK = m.G1
	cW = m.Env.PyBytes_FromStringAndSize(m, ai+446, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[165]))) = cW
	if cW == 0 {
		goto j
	}
	hL = m.G1
	cX = m.Env.PyBytes_FromStringAndSize(m, ai+511, int32(289))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[166]))) = cX
	if cX == 0 {
		goto j
	}
	hM = m.G1
	cY = m.Env.PyBytes_FromStringAndSize(m, ai+800, int32(235))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[167]))) = cY
	if cY == 0 {
		goto j
	}
	hN = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, ai+1035, int32(135))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[168]))) = cZ
	if cZ == 0 {
		goto j
	}
	hO = m.G1
	c0 = m.Env.PyBytes_FromStringAndSize(m, ai+1170, int32(88))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[169]))) = c0
	if c0 == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bL = 144
bc:
	bM = 1
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+862996+bL)))
	hR = m.Env.PyObject_Hash(m, hQ)
	a = m.M
	if hR == -1 {
		ao = bM
		goto i
	}
	c3 = bL + 4
	if c3 != 600 {
		bL = c3
		goto bc
	}
	hS = m.G1
	c4 = m.Env.PyFloat_FromDouble(m, float64(2e+10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[170]))) = c4
	if c4 == 0 {
		ao = bM
		goto i
	}
	hT = m.G1
	c5 = m.Env.PyFloat_FromDouble(m, float64(3e+20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[171]))) = c5
	if c5 == 0 {
		ao = bM
		goto i
	}
	c6 = m.G1
	aS = 0
	bN = c6 + 863604
	bO = c6 + 559784
bd:
	if 6 < uint32(aS) {
		goto be
	}
	hU = m.G1
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU+559790+aS))))
	bP = hV
E:
	c7 = m.Env.PyLong_FromLong(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN))) = c7
	if c7 == 0 {
		goto o
	}
	c8 = aS + 1
	if c8 != 10 {
		aS = c8
		bN = bN + 4
		bO = bO + 2
		goto bd
	}
	bm = 0
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		aP = bm
		goto l
	}
	hY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hY
	c9 = 1
	aT = m.Env.PyTuple_Pack(m, c9, b)
	a = m.M
	if aT == 0 {
		goto bf
	}
	da = m.G1
	db = Fn7522(m, 0, da+753808, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[172]))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dc {
		de = db
		goto bg
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dd
	if dd != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bh:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[172])))
	de = h0
bg:
	if de != 0 {
		goto F
	}
bf:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto F
	}
	c = bm
	d = c9
	e = 1
	goto a
a7:
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(hH+862996+bj+144))) = bl
	cS = bJ + cO
	cT = bK + 1
	if cT != 107 {
		bj = bj + 4
		bJ = cS
		bK = cT
		goto a6
	}
	goto bb
j:
	ck = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g4 <= 1073741823 {
		goto bi
	}
	c = 0
	d = ck
	e = 0
	goto a
be:
	if aS == 9 {
		bP = 86400
		goto E
	}
	hW = int32(*(*int16)(unsafe.Add(a, uint32(bO))))
	bP = hW
	goto E
l:
	g3 = 1
	c = aP
	d = g3
	e = g3
	goto a
F:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		aP = bm
		goto l
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[173])))
	if h4 == 0 {
		goto bj
	}
	bQ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[156])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[174])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[175])))
	h8 = m.Env.PyObject_SetAttr(m, h5, h6, h7)
	a = m.M
	if h8 < 0 {
		goto G
	}
bj:
	bR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bR == 0 {
		aP = bm
		goto l
	}
	h9 = m.G1
	ia = m.Env.PyDict_GetItemString(m, bR, h9+48471)
	a = m.M
	if ia != 0 {
		goto bk
	}
	df = 0
	dg = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[156])))
	ic = m.Env.PyDict_SetItemString(m, bR, dg+48471, ib)
	a = m.M
	if ic < df {
		aP = df
		goto l
	}
bk:
	N = m.G1
	bS = m.G10
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[176]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179]))) = N + 863564
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[180]))) = N + 863476
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[181]))) = N + 863400
	dh = 0
	id = Fn7523(m)
	a = m.M
	if id < dh {
		aP = dh
		goto l
	}
	di = 0
	ie = Fn7524(m)
	a = m.M
	if ie < di {
		aP = di
		goto l
	}
	dj = 0
	O = 1
	ig = Fn7525(m)
	a = m.M
	if dj <= ig {
		goto bl
	}
	c = dj
	d = 1
	e = O
	goto a
d:
	c = 0
	d = n
	e = 1
	goto a
G:
	n = 1
	goto d
bl:
	bT = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[182])))
	aq = Fn7526(m, ii, bT, bT)
	a = m.M
	if aq == 0 {
		c = bT
		d = 17
		e = O
		goto a
	}
	dk = 0
	dl = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[157])))
	ik = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[182])))
	il = m.Env.PyDict_SetItem(m, ij, ik, aq)
	a = m.M
	if dk <= il {
		goto bm
	}
	f = 17
	g = aq
	h = dk
b:
	u = 0
	v = f
	p = g
	w = h
e:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto H
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if u == 0 {
		bc = v
		bd = w
		goto p
	}
	i = u
	j = v
	k = w
c:
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		bc = j
		bd = k
		goto p
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		bc = j
		bd = k
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bc = j
	bd = k
p:
	if bd != 0 {
		A = bc
		x = bd
		B = 0
		goto f
	}
	c = 0
	d = bc
	e = O
	goto a
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g1 {
		c = Q
		d = R
		e = O
		goto a
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g2
	if g2 != 0 {
		c = Q
		d = R
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = Q
	d = R
	e = O
	goto a
f:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gZ {
		goto I
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g0
	if g0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	cj = 0
	if B == cj {
		c = cj
		d = A
		e = O
		goto a
	}
	Q = cj
	R = A
	S = B
	goto k
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	bn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = im
	do = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	in = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = in
	m3 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = m3
	l = Fn7526(m, do, b+64, 5)
	a = m.M
	if l == 0 {
		c = 0
		d = 18
		e = O
		goto a
	}
	aU = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[187])))
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[186])))
	dr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[185])))
	ds = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[184])))
	I = 18
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[183])))
	ar = Fn7527(m, l, dt)
	a = m.M
	if ar == 0 {
		K = I
		L = l
		goto g
	}
	du = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[157])))
	iq = m.Env.PyDict_SetItem(m, ip, dt, ar)
	a = m.M
	if iq < du {
		u = ar
		v = I
		p = l
		w = du
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	as = Fn7527(m, l, ds)
	a = m.M
	if as == 0 {
		K = I
		L = l
		goto g
	}
	dx = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[157])))
	it = m.Env.PyDict_SetItem(m, is, ds, as)
	a = m.M
	if it < dx {
		u = as
		v = I
		p = l
		w = dx
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	at = Fn7527(m, l, dr)
	a = m.M
	if at == 0 {
		K = I
		L = l
		goto g
	}
	dA = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[157])))
	iw = m.Env.PyDict_SetItem(m, iv, dr, at)
	a = m.M
	if iw < dA {
		u = at
		v = I
		p = l
		w = dA
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto M
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	au = Fn7527(m, l, dq)
	a = m.M
	if au == 0 {
		K = I
		L = l
		goto g
	}
	dD = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[157])))
	iz = m.Env.PyDict_SetItem(m, iy, dq, au)
	a = m.M
	if iz < dD {
		u = au
		v = I
		p = l
		w = dD
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
N:
	av = Fn7527(m, l, dp)
	a = m.M
	if av == 0 {
		K = I
		L = l
		goto g
	}
	dG = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[157])))
	iC = m.Env.PyDict_SetItem(m, iB, dp, av)
	a = m.M
	if iC < dG {
		u = av
		v = I
		p = l
		w = dG
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto O
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
O:
	dJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bo = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	m4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m4
	iF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[191])))
	o = Fn7526(m, iF, b+64, 4)
	a = m.M
	if o != 0 {
		goto bn
	}
	c = 0
	d = 19
	e = O
	goto a
g:
	f = K
	g = L
	h = 0
	goto b
bn:
	bp = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[192])))
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[190])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[189])))
	U = 19
	dO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[188])))
	aw = Fn7527(m, o, dO)
	a = m.M
	if aw == 0 {
		K = U
		L = o
		goto g
	}
	dP = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[157])))
	iI = m.Env.PyDict_SetItem(m, iH, dO, aw)
	a = m.M
	if iI < dP {
		u = aw
		v = U
		p = o
		w = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	ax = Fn7527(m, o, dN)
	a = m.M
	if ax == 0 {
		K = U
		L = o
		goto g
	}
	dS = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[157])))
	iL = m.Env.PyDict_SetItem(m, iK, dN, ax)
	a = m.M
	if iL < dS {
		u = ax
		v = U
		p = o
		w = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	ay = Fn7527(m, o, dM)
	a = m.M
	if ay == 0 {
		K = U
		L = o
		goto g
	}
	dV = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[157])))
	iO = m.Env.PyDict_SetItem(m, iN, dM, ay)
	a = m.M
	if iO < dV {
		u = ay
		v = U
		p = o
		w = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	az = Fn7527(m, o, dL)
	a = m.M
	if az == 0 {
		K = U
		L = o
		goto g
	}
	dY = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[157])))
	iR = m.Env.PyDict_SetItem(m, iQ, dL, az)
	a = m.M
	if iR < dY {
		u = az
		v = U
		p = o
		w = dY
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	d3 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[194])))
	aj = Fn7526(m, iT, b+64, 1)
	a = m.M
	if aj == 0 {
		n = 21
		goto d
	}
	d4 = 21
	iU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[193])))
	aA = Fn7527(m, aj, d5)
	a = m.M
	if aA == 0 {
		K = d4
		L = aj
		goto g
	}
	d6 = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[157])))
	iX = m.Env.PyDict_SetItem(m, iW, d5, aA)
	a = m.M
	if iX < d6 {
		u = aA
		v = d4
		p = aj
		w = d6
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d9 {
		goto W
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	eb = 0
	bU = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[157])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[195])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[196])))
	i1 = m.Env.PyDict_SetItem(m, iY, iZ, i0)
	a = m.M
	if !(eb <= i1) {
		c = eb
		d = 23
		e = 1
		goto a
	}
	bV = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[157])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[197])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[198])))
	i5 = m.Env.PyDict_SetItem(m, i2, i3, i4)
	a = m.M
	if !(bV <= i5) {
		c = bV
		d = 24
		e = 1
		goto a
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[182])))
	V = Fn7528(m, i7)
	a = m.M
	if V == 0 {
		c = bV
		d = 30
		e = 1
		goto a
	}
	i8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[199])))
	i9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ed == 0 {
		goto bo
	}
	ja = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, V, ec)
	a = m.M
	P = ja
bp:
	if P != 0 {
		goto bq
	}
	gT = V
	gU = 0
br:
	A = 30
	x = gT
	B = gU
	goto f
bo:
	jb = m.Env.PyObject_GetAttr(m, V, ec)
	a = m.M
	P = jb
	goto bp
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	eg = 30
	bX = 0
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[195])))
	y = Fn7528(m, jd)
	a = m.M
	if y == bX {
		Q = bX
		R = eg
		S = P
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	je = m.G25
	if bY != je {
		goto bs
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eh + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[200])))
	aV = Fn7529(m, b+60, jr)
	a = m.M
	if aV == 0 {
		Q = bX
		R = eg
		S = P
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ek {
		goto Z
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = el
	if el != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aB = Fn7530(m, P, b+68, -2147483647)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < en {
		goto aa
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo
	if eo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto ab
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if aB != 0 {
		goto bv
	}
	n = 30
	goto d
bs:
	jf = m.G24
	if bY != jf {
		goto bw
	}
	jg = m.G24
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+44))
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bq = ji
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	if bq == 0 {
		gT = y
		gU = P
		goto br
	}
	goto bu
bw:
	jj = m.G23
	if bY == jj {
		jk = m.G23
		jl = *(*int32)(unsafe.Add(a, uint32(jk)+44))
		jm = m.T0[jl].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		bq = jm
		goto ac
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[162])))
	jp = m.Env.PyObject_Format(m, y, jo)
	a = m.M
	bq = jp
	goto ac
bv:
	er = 0
	es = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[157])))
	jt = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[201])))
	ju = m.Env.PyDict_SetItem(m, js, jt, aB)
	a = m.M
	if !(er <= ju) {
		f = 30
		g = aB
		h = er
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[182])))
	W = Fn7528(m, jw)
	a = m.M
	if W == 0 {
		goto ae
	}
	jx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[199])))
	jy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if ew == 0 {
		goto bx
	}
	jz = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, W, ev)
	a = m.M
	ak = jz
by:
	if ak != 0 {
		goto bz
	}
	A = 31
	x = W
	B = 0
	goto f
ae:
	n = 31
	goto d
bx:
	jA = m.Env.PyObject_GetAttr(m, W, ev)
	a = m.M
	ak = jA
	goto by
bz:
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto af
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[197])))
	aW = Fn7528(m, jC)
	a = m.M
	if aW == 0 {
		i = ak
		j = 31
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aC = Fn7530(m, ak, b+68, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ag
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	eB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eB {
		goto ah
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eC
	if eC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	if aC == 0 {
		goto ae
	}
	eD = 0
	eE = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[157])))
	jE = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[202])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, aC)
	a = m.M
	if !(eD <= jF) {
		f = 31
		g = aC
		h = eD
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eF {
		goto ai
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eG
	if eG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[182])))
	X = Fn7528(m, jH)
	a = m.M
	if X == 0 {
		goto aj
	}
	jI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[199])))
	jJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if eI == 0 {
		goto bA
	}
	jK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, X, eH)
	a = m.M
	C = jK
bB:
	if C != 0 {
		goto bC
	}
	A = 32
	x = X
	B = 0
	goto f
aj:
	n = 32
	goto d
bA:
	jL = m.Env.PyObject_GetAttr(m, X, eH)
	a = m.M
	C = jL
	goto bB
bC:
	eJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eJ {
		goto ak
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eK
	if eK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	b0 = 32
	b1 = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[195])))
	z = Fn7528(m, jN)
	a = m.M
	if z == b1 {
		Q = b1
		R = b0
		S = C
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jO = m.G25
	if b2 != jO {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eL + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
bF:
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eM {
		goto al
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	if eN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[197])))
	r = Fn7528(m, j1)
	a = m.M
	if r == 0 {
		Q = b1
		R = b0
		S = C
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j2 = m.G25
	if b3 != j2 {
		goto bG
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)))
	if eO <= 1073741823 {
		goto bH
	}
	J = r
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kg
	eR = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eT = 25
	eU = 31
	eV = 2
	eW = 7
	aX = Fn7531(m, b+48, kh+ki+4, eS<<(uint(eT)%32)>>(uint(eU)%32)+int32(uint32(eS)>>(uint(eV)%32))&eW|(eR<<(uint(eT)%32)>>(uint(eU)%32)+int32(uint32(eR)>>(uint(eV)%32))&eW))
	a = m.M
	if aX == 0 {
		Q = J
		R = b0
		S = C
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto an
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aD = Fn7530(m, C, b+68, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e1 {
		goto ao
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2
	if e2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ao:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto ap
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if aD == 0 {
		goto aj
	}
	e5 = 0
	e6 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[157])))
	kk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[204])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if e5 <= kl {
		goto bI
	}
	f = 32
	g = aD
	h = e5
	goto b
bD:
	jP = m.G24
	if b2 != jP {
		goto bJ
	}
	jQ = m.G24
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+44))
	jS = m.T0[jR].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	br = jS
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	if br != 0 {
		goto bF
	}
	A = 32
	x = z
	B = C
	goto f
bJ:
	jT = m.G23
	if b2 == jT {
		jU = m.G23
		jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
		jW = m.T0[jV].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		br = jW
		goto aq
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[162])))
	jZ = m.Env.PyObject_Format(m, z, jY)
	a = m.M
	br = jZ
	goto aq
ar:
	if 1073741823 < b4 {
		J = bt
		goto q
	}
	eQ = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		J = bt
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = bt
	goto q
bG:
	j3 = m.G24
	if b3 != j3 {
		goto bK
	}
	j4 = m.G24
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+44))
	j6 = m.T0[j5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bs = j6
as:
	if bs != 0 {
		goto bL
	}
	A = 32
	x = r
	B = C
	goto f
bH:
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eP
	bt = r
	b4 = eP
	goto ar
bK:
	j7 = m.G23
	if b3 == j7 {
		j8 = m.G23
		j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
		ka = m.T0[j9].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		bs = ka
		goto as
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[162])))
	kd = m.Env.PyObject_Format(m, r, kc)
	a = m.M
	bs = kd
	goto as
bL:
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = bs
	b4 = ke
	goto ar
bI:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[182])))
	Y = Fn7528(m, kn)
	a = m.M
	if Y == 0 {
		n = 34
		goto d
	}
	ko = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[199])))
	kp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fa == 0 {
		goto bM
	}
	kq = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, Y, e9)
	a = m.M
	aE = kq
bN:
	if aE != 0 {
		goto bO
	}
	A = 34
	x = Y
	B = 0
	goto f
bM:
	kr = m.Env.PyObject_GetAttr(m, Y, e9)
	a = m.M
	aE = kr
	goto bN
bO:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto au
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kt
	aF = Fn7530(m, aE, b+68, -2147483647)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fe {
		goto av
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff
	if ff != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if aF == 0 {
		c = fd
		d = 34
		e = 1
		goto a
	}
	fg = 0
	fh = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[157])))
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[206])))
	kw = m.Env.PyDict_SetItem(m, ku, kv, aF)
	a = m.M
	if !(fg <= kw) {
		f = 34
		g = aF
		h = fg
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[182])))
	Z = Fn7528(m, ky)
	a = m.M
	if Z == 0 {
		n = 45
		goto d
	}
	kz = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[199])))
	kA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fl == 0 {
		goto bP
	}
	kB = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Z, fk)
	a = m.M
	aG = kB
bQ:
	if aG != 0 {
		goto bR
	}
	Q = 0
	R = 45
	S = Z
	goto k
bP:
	kC = m.Env.PyObject_GetAttr(m, Z, fk)
	a = m.M
	aG = kC
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto ax
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kE
	aH = Fn7530(m, aG, b+68, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fp {
		goto ay
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fq
	if fq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	if aH == 0 {
		c = fo
		d = 45
		e = 1
		goto a
	}
	fr = 0
	fs = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[157])))
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[208])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aH)
	a = m.M
	if !(fr <= kH) {
		f = 45
		g = aH
		h = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto az
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[184])))
	aI = Fn7528(m, kJ)
	a = m.M
	if aI == 0 {
		n = 57
		goto d
	}
	fv = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[209])))
	aJ = Fn7532(m, aI, kL, fv)
	a = m.M
	if aJ == 0 {
		f = 57
		g = aI
		h = fv
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aA:
	fy = 0
	fz = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[157])))
	kN = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[210])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aJ)
	a = m.M
	if !(fy <= kO) {
		A = 57
		x = aJ
		B = fy
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fA {
		goto aB
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fB
	if fB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aB:
	kP = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[170])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kR = m.G24
	if kQ != kR {
		goto bS
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		al = aK
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC + 1
	al = aK
aC:
	fE = 0
	fF = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[157])))
	kT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[211])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, al)
	a = m.M
	if fE <= kU {
		goto bT
	}
	A = 60
	x = al
	B = fE
	goto f
bS:
	fD = m.Env.PyNumber_Long(m, aK)
	a = m.M
	if fD != 0 {
		al = fD
		goto aC
	}
	n = 60
	goto d
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fG {
		goto aD
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fH
	if fH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	kV = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[171])))
	kW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kX = m.G24
	if kW != kX {
		goto bU
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fI {
		am = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fI + 1
	am = aL
aE:
	fK = 0
	fL = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[157])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[212])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, am)
	a = m.M
	if fK <= k0 {
		goto bV
	}
	A = 62
	x = am
	B = fK
	goto f
bU:
	fJ = m.Env.PyNumber_Long(m, aL)
	a = m.M
	if fJ != 0 {
		am = fJ
		goto aE
	}
	n = 62
	goto d
bV:
	fM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[192])))
	an = Fn7528(m, k2)
	a = m.M
	if an == 0 {
		n = 63
		goto d
	}
	fO = m.G1
	m5 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m6
	aM = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if aM == 0 {
		A = 63
		x = an
		B = 0
		goto f
	}
	aN = Fn7533(m, an, aM)
	a = m.M
	if aN == 0 {
		u = 0
		v = 63
		p = aM
		w = an
		goto e
	}
	fP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fP {
		goto aG
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fQ
	if fQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fR {
		goto aH
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fS
	if fS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aH:
	fT = 0
	fU = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[157])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[215])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, aN)
	a = m.M
	if !(fT <= k5) {
		i = aN
		j = 63
		k = fT
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		goto aI
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		n = 66
		goto d
	}
	fX = 0
	bu = 66
	fY = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[216])))
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[215])))
	k8 = m.Env.PyDict_SetItem(m, s, k6, k7)
	a = m.M
	if k8 < fX {
		i = s
		j = bu
		k = fX
		goto c
	}
	fZ = 0
	f0 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[217])))
	la = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[218])))
	lb = m.Env.PyDict_SetItem(m, s, k9, la)
	a = m.M
	if lb < fZ {
		i = s
		j = bu
		k = fZ
		goto c
	}
	b7 = 0
	f1 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[219])))
	ld = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[220])))
	le = m.Env.PyDict_SetItem(m, s, lc, ld)
	a = m.M
	if le < b7 {
		i = s
		j = bu
		k = b7
		goto c
	}
	aY = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[221])))
	lg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[222])))
	lh = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[157])))
	li = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[223])))
	aa = Fn7534(m, aY+753696, lf, lg, lh, li)
	a = m.M
	if aa == 0 {
		i = s
		j = bu
		k = b7
		goto c
	}
	lj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
	if aZ == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	f2 = 0
	f3 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[157])))
	ll = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[221])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aa)
	a = m.M
	if !(f2 <= lm) {
		f = 66
		g = aa
		h = f2
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto aJ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		n = 77
		goto d
	}
	f6 = 0
	b8 = 77
	f7 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[224])))
	lo = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[225])))
	lp = m.Env.PyDict_SetItem(m, D, ln, lo)
	a = m.M
	if lp < f6 {
		f = b8
		g = D
		h = f6
		goto b
	}
	b9 = 0
	f8 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[219])))
	lr = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[184])))
	ls = m.Env.PyDict_SetItem(m, D, lq, lr)
	a = m.M
	if ls < b9 {
		f = b8
		g = D
		h = b9
		goto b
	}
	a0 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[226])))
	lu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[222])))
	lv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[157])))
	lw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[227])))
	ab = Fn7534(m, a0+753712, lt, lu, lv, lw)
	a = m.M
	if ab == 0 {
		f = b8
		g = D
		h = b9
		goto b
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = D
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1 + 1
	if a1 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	f9 = 0
	ga = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[157])))
	lz = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[226])))
	lA = m.Env.PyDict_SetItem(m, ly, lz, ab)
	a = m.M
	if !(f9 <= lA) {
		i = ab
		j = 77
		k = f9
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gb {
		goto aK
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		n = 89
		goto d
	}
	gd = 0
	bv = 89
	ge = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[216])))
	lC = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[228])))
	lD = m.Env.PyDict_SetItem(m, t, lB, lC)
	a = m.M
	if lD < gd {
		i = t
		j = bv
		k = gd
		goto c
	}
	gf = 0
	gg = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[229])))
	lF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[230])))
	lG = m.Env.PyDict_SetItem(m, t, lE, lF)
	a = m.M
	if lG < gf {
		i = t
		j = bv
		k = gf
		goto c
	}
	ca = 0
	gh = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[219])))
	lI = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[231])))
	lJ = m.Env.PyDict_SetItem(m, t, lH, lI)
	a = m.M
	if lJ < ca {
		i = t
		j = bv
		k = ca
		goto c
	}
	a2 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[232])))
	lL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[222])))
	lM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[157])))
	lN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[233])))
	ac = Fn7534(m, a2+753728, lK, lL, lM, lN)
	a = m.M
	if ac == 0 {
		i = t
		j = bv
		k = ca
		goto c
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = t
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	if a3 == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	gi = 0
	gj = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[157])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[232])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, ac)
	a = m.M
	if !(gi <= lR) {
		f = 89
		g = ac
		h = gi
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gk {
		goto aL
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl
	if gl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		n = 105
		goto d
	}
	gm = 0
	cb = 105
	gn = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[216])))
	lT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[234])))
	lU = m.Env.PyDict_SetItem(m, E, lS, lT)
	a = m.M
	if lU < gm {
		f = cb
		g = E
		h = gm
		goto b
	}
	cc = 0
	gp = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[219])))
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[183])))
	lX = m.Env.PyDict_SetItem(m, E, lV, lW)
	a = m.M
	if lX < cc {
		f = cb
		g = E
		h = cc
		goto b
	}
	a4 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[235])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[222])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[157])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[236])))
	ad = Fn7534(m, a4+753744, lY, lZ, l1, l2)
	a = m.M
	if ad == 0 {
		f = cb
		g = E
		h = cc
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
	if a5 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	gq = 0
	gr = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[157])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[235])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ad)
	a = m.M
	if !(gq <= l6) {
		i = ad
		j = 105
		k = gq
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gs {
		goto aM
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt
	if gt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		n = 137
		goto d
	}
	gu = 0
	cd = 137
	gv = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[216])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[237])))
	l9 = m.Env.PyDict_SetItem(m, F, l7, l8)
	a = m.M
	if l9 < gu {
		i = F
		j = cd
		k = gu
		goto c
	}
	ce = 0
	gw = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[219])))
	mb = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[185])))
	mc = m.Env.PyDict_SetItem(m, F, ma, mb)
	a = m.M
	if mc < ce {
		i = F
		j = cd
		k = ce
		goto c
	}
	a6 = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[238])))
	me = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[222])))
	mf = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[157])))
	mg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[239])))
	ae = Fn7534(m, a6+753760, md, me, mf, mg)
	a = m.M
	if ae == 0 {
		i = F
		j = cd
		k = ce
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = F
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	if a7 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	gx = 0
	gy = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[157])))
	mj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[238])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ae)
	a = m.M
	if !(gx <= mk) {
		f = 137
		g = ae
		h = gx
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aN
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		n = 175
		goto d
	}
	gB = 0
	cf = 175
	gC = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[216])))
	mm = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[240])))
	mn = m.Env.PyDict_SetItem(m, G, ml, mm)
	a = m.M
	if mn < gB {
		f = cf
		g = G
		h = gB
		goto b
	}
	cg = 0
	gD = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[219])))
	mp = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[184])))
	mq = m.Env.PyDict_SetItem(m, G, mo, mp)
	a = m.M
	if mq < cg {
		f = cf
		g = G
		h = cg
		goto b
	}
	a8 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[241])))
	ms = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[222])))
	mt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[157])))
	mu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[242])))
	af = Fn7534(m, a8+753776, mr, ms, mt, mu)
	a = m.M
	if af == 0 {
		f = cf
		g = G
		h = cg
		goto b
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	if a9 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	gE = 0
	gF = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[157])))
	mx = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[241])))
	my = m.Env.PyDict_SetItem(m, mw, mx, af)
	a = m.M
	if !(gE <= my) {
		i = af
		j = 175
		k = gE
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		n = 213
		goto d
	}
	gI = 0
	ch = 213
	gJ = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[216])))
	mA = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[215])))
	mB = m.Env.PyDict_SetItem(m, H, mz, mA)
	a = m.M
	if mB < gI {
		i = H
		j = ch
		k = gI
		goto c
	}
	ci = 0
	gK = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[219])))
	mD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[186])))
	mE = m.Env.PyDict_SetItem(m, H, mC, mD)
	a = m.M
	if mE < ci {
		i = H
		j = ch
		k = ci
		goto c
	}
	ba = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[243])))
	mG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[222])))
	mH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[157])))
	mI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[244])))
	ag = Fn7534(m, ba+753792, mF, mG, mH, mI)
	a = m.M
	if ag == 0 {
		i = H
		j = ch
		k = ci
		goto c
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = H
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
	if bb == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	gL = 0
	gM = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[157])))
	mL = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[243])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, ag)
	a = m.M
	if !(gL <= mM) {
		f = 213
		g = ag
		h = gL
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto aP
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		goto G
	}
	gP = 0
	gQ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[157])))
	mO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[245])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aO)
	a = m.M
	if !(gP <= mP) {
		f = 1
		g = aO
		h = gP
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gR {
		goto h
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gS
	if gS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto h
bi:
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g5
	g6 = 0
	if g5 == g6 {
		ha = ck
		goto C
	}
	c = g6
	d = ck
	e = 0
	goto a
ba:
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g8
	g9 = 0
	if g8 == g9 {
		ha = cl
		goto C
	}
	c = g9
	d = cl
	e = 0
	goto a
aU:
	mX = m.Env.PyErr_Occurred(m)
	a = m.M
	if mX != 0 {
		goto h
	}
	mY = m.G1
	mZ = m.G3
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m.Env.PyErr_SetString(m, m0, mY+48466)
	a = m.M
	goto h
aW:
	hl = 0
	goto aX
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, iF, b, iG, b2, b3, da, b4, iH, iI, ab, bp, iJ, iK, iL, bq int32
	var db, f, aE, dc, dd, iM, b5, iN, aF, de, iO, br, iP, iQ, iR, df int32
	var dg, dh, di, iS, iT, iU, dj, bs, iV, b6, aG, dk, iW, iX, dl, dm int32
	var iY, b7, iZ, aH, dn, do, i0, i1, i2, dp, b8, R, i3, i4, bt, bu int32
	var dq, dr, ds, dt, aI, aj, du, dv, b9, aJ, dw, dx, dy, dz, dA, dB int32
	var dC, aK, ca, dD, y, dE, i5, cb, i6, aL, dF, dG, i7, i8, i9, dH int32
	var cc, A, ja, cd, dI, jb, aM, ce, dJ, cf, dK, dL, dM, dN, aN, dO int32
	var cg, ch, ci, jc, jd, cj, dP, je, jf, jg, jh, ck, dQ, ji, jj, aO int32
	var dR, bv, aP, dS, dT, dU, dV, ak, dW, jk, jl, S, bw, jm, dX, jn int32
	var dY, jo, jp, I, dZ, d0, jq, jr, bx, cl, d1, d2, d3, d4, aQ, d5 int32
	var d6, d7, cm, js, jt, d8, d9, aR, by, ea, eb, ec, ju, cn, jv, aS int32
	var ed, ee, jw, jx, jy, ef, co, ac, jz, eg, jA, eh, jB, jC, D, ei int32
	var ej, ek, jD, jE, bz, cp, el, em, en, eo, ep, al, aT, eq, er, d int32
	var es, et, eu, ev, ew, jF, ex, jG, jH, jI, jJ, jK, ey, ez, jL, eA int32
	var jM, eB, aU, jN, jO, n, eC, eD, eE, jP, T, eF, jQ, jR, eG, eH int32
	var aV, eI, jS, eJ, cq, eK, eL, aW, jT, jU, jV, jW, jX, cr, jY, eM int32
	var eN, jZ, j0, j1, j2, aX, eO, cs, eP, eQ, eR, ct, aY, aZ, eS, z int32
	var j3, eT, eU, cu, j4, cv, am, a0, eV, eW, eX, bA, j5, j6, a1, eY int32
	var j7, j8, j9, bB, eZ, e0, e1, e2, e3, ka, kb, kc, kd, e4, e5, e6 int32
	var e7, e8, e9, a2, a3, a4, ke, fa, kf, fb, kg, fc, fd, g, c, fe int32
	var cw, kh, ki, ff, fg, fh, kj, e, ad, kk, cx, ae, kl, fi, cy, fj int32
	var cz, fk, km, an, J, K, fl, kn, cA, ko, a5, fm, fn, kp, kq, kr int32
	var fo, cB, fp, af, ks, fq, kt, fr, ku, kv, E, fs, ft, kw, kx, bC int32
	var cC, fu, fv, fw, fx, ag, a6, fy, fz, ky, kz, U, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, i, fK, fL, fM, fN, fO, fP, fQ, a7, kA int32
	var kB, kC, kD, fR, kE, fS, kF, kG, F, fT, fU, fV, kH, kI, kJ, bD int32
	var kK, kL, kM, kN, kO, kP, kQ, fW, fX, fY, fZ, kR, kS, cD, G, f0 int32
	var f1, f2, cE, kT, f3, a8, kU, B, f4, f5, f6, f7, cF, kV, f8, a9 int32
	var kW, C, f9, ga, gb, kX, kY, kZ, k0, k1, gc, gd, k2, k3, k4, k5 int32
	var k6, ge, gf, gg, k7, k8, ah, gh, cG, gi, gj, gk, cH, k9, la, lb int32
	var lc, gl, gm, gn, gp, gq, gr, cI, bE, bF, cJ, gs, ba, cK, cL, cM int32
	var gt, gu, ld, gv, le, gw, lf, lg, H, bb, ao, gx, gy, bc, bG, gz int32
	var gA, bH, gB, gC, cN, gD, gE, gF, cO, cP, cQ, cR, gG, ai, bI, gH int32
	var gI, V, gJ, bJ, gK, gL, gM, bK, gN, gO, gP, gQ, gR, W, cS, gS int32
	var ap, gT, aq, gU, L, h, gV, lh, cT, li, bd, gW, gX, lj, lk, ll int32
	var gY, N, lm, gZ, ln, g0, lo, lp, j, g1, g2, lq, lr, ls, lt, g3 int32
	var lu, g4, cU, g5, cV, cW, g6, g7, cX, g8, lv, be, g9, cY, cZ, ha int32
	var lw, hb, c0, ar, lx, ly, lz, bL, c1, hc, c2, hd, lA, he, c3, hf int32
	var lB, hg, bf, c4, lC, bM, hh, hi, lD, lE, bN, hj, hk, hl, hm, hn int32
	var ho, bO, hp, as, hq, hr, lF, c5, lG, bg, hs, ht, lH, lI, lJ, hu int32
	var O, lK, hv, lL, hw, lM, lN, at, hx, hy, bh, hz, hA, P, bi, bP int32
	var hB, hC, hD, Q, hE, lO, hF, hG, hH, c6, hI, bj, hJ, c7, hK, bk int32
	var bl, hL, hM, hN, hO, bQ, hP, hQ, hR, hS, hT, hU, au, bR, bS, lP int32
	var lQ, bT, hV, hW, hX, hY, hZ, h0, bU, bV, bW, h1, bX, h2, h3, h4 int32
	var h5, h6, h7, h8, c8, X, Y, Z, aa, bm, k, l, h9, ia, ib, av int32
	var p, q, r, s, t, u, v, o, w, x, bY, ic, id, bZ, ie, ig int32
	var b0, ih, ii, ij, ik, il, bn, aw, ax, ay, az, aA, aB, aC, aD, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, b1 int32
	var iC, iD, iE, bo int32
	var lR int64
	_, _, _, _, _, _, _, _, _ = iL, iR, jW, j1, kc, k1, k6, lE, lQ
	c9 = 0
	iF = m.G0
	b = iF - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	iG = m.G1
	lR = *(*int64)(unsafe.Add(a, uint32(iG)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lR
	if l3 == c9 {
		goto ag
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto d
	}
	if b2 == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 40421
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 104795
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, br+104387, b+80)
	a = m.M
d:
	iE = m.G1
	Fn8910(m, iE+40400, 711, iE+1306)
	a = m.M
	bo = 0
i:
	m.G0 = b + 176
	return bo
o:
	if aw == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if aA == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	if az == 0 {
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto r
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	if aB == 0 {
		goto s
	}
	is = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < is {
		goto s
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = it
	if it != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	if ax == 0 {
		goto t
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iu {
		goto t
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iv
	if iv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if ay == 0 {
		goto u
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iw {
		goto u
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ix
	if ix != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	if aD == 0 {
		goto v
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iy {
		goto v
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iz
	if iz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	iA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iA {
		goto ai
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iB
	if iB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b1 == 0 {
		bo = aC
		goto i
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iC {
		bo = aC
		goto i
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iD
	if iD != 0 {
		bo = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bo = aC
	goto i
b:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bY == 0 {
		goto w
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ic {
		goto w
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = id
	if id != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bZ == 0 {
		goto x
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ie {
		goto x
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ig
	if ig != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 == 0 {
		goto y
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ih {
		goto y
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ii
	if ii != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ij {
		goto z
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ik
	if ik != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	il = m.G1
	Fn8910(m, il+40400, v, il+1306)
	a = m.M
	bn = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	aB = w
	aC = 0
	aD = x
	goto o
aj:
	av = 0
	p = f
	q = av
	r = h9
	s = av
	t = av
	u = av
	v = ia
	o = ib
	w = av
	x = av
	goto b
a:
	h9 = k
	ia = l
	ib = 0
	goto aj
j:
	aK = 722
	ca = 0
	dD = m.Env.PyObject_Size(m, f)
	a = m.M
	if dD == -1 {
		k = ca
		l = aK
		goto a
	}
	y = m.Env.PyLong_FromSsize_t(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y
	if y == 0 {
		k = ca
		l = aK
		goto a
	}
	dE = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[247])))
	cb = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[248])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i5, cb, i6)
	a = m.M
	if aL == 0 {
		goto br
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aL
	A = aL
bt:
	ja = m.G5
	if y == ja {
		goto ak
	}
	cd = 0
	if y == A {
		aP = cd
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jb = m.G24
	if dI != jb {
		goto bu
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aM != ce {
		goto bv
	}
	aN = int32(uint32(aM) >> 3)
bw:
	if aN == 0 {
		aP = cd
		goto k
	}
	if aN == 1 {
		goto bx
	}
	dO = aN<<2 + 8
	cg = y + dO
	ch = aN
	ci = A + dO
by:
	jc = *(*int32)(unsafe.Add(a, uint32(cg)))
	jd = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = jc - jd
	if uint32(ch) < 2 {
		aO = cj
		goto al
	}
	dP = -4
	if cj == 0 {
		cg = cg + dP
		ch = ch + -1
		ci = ci + dP
		goto by
	}
	aO = cj
al:
	if aO == 0 {
		aP = cd
		goto k
	}
	if aM&2 != 0 {
		goto bz
	}
	dR = aO
bA:
	bv = dR
A:
	aP = base.B2i32(0 < bv)
k:
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	if aP == ak {
		goto bB
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[249])))
	S = Fn8897(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	bw = 723
	if S == dW {
		k = ak
		l = bw
		goto a
	}
	jm = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[250])))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if dY == 0 {
		goto bC
	}
	jo = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, S, dX)
	a = m.M
	I = jo
bD:
	if I == 0 {
		k = ak
		l = bw
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jr = m.G22
	if jq == jr {
		goto bE
	}
	aQ = I
	d5 = 0
	d6 = b + 140
	d7 = -2147483648
bF:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	js = Fn8906(m, aQ, d6, d7, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8880(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		goto bG
	}
	k = 0
	l = bw
	goto a
B:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[247])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[251])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b7, iZ)
	a = m.M
	if aH == dl {
		goto bH
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	R = aH
bJ:
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i4 = m.G22
	if i3 == i4 {
		goto bK
	}
	aI = R
	aj = 0
	du = b + 140
	dv = -2147483648
bL:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	aJ = Fn8906(m, aI, du, dv, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aj == b9 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if aJ != 0 {
		goto bM
	}
	k = dy
	l = 720
	goto a
ar:
	if 1073741823 < b6 {
		goto as
	}
	dk = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iW = m.G5
	if aG == iW {
		goto B
	}
	goto j
bN:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto at
	}
	iS = m.G17
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, di, iT)
	a = m.M
	if iU != 0 {
		goto bO
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	k = dj
	l = 719
	goto a
bP:
	dh = de + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dh
	b6 = dh
	aG = aF
	goto ar
bQ:
	if ab == 0 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dg
	if dg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
D:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dc + 1
bR:
	dd = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[247])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[252])))
	iN = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iM, b5, iN)
	a = m.M
	if aF == 0 {
		goto bN
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if de < 1073741824 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iO = m.G5
	if aF == iO {
		goto B
	}
	goto j
ag:
	if l2 != 1 {
		goto bq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < db {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = db + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	f = bq
	goto D
ah:
	b4 = 0
	iH = m.G1
	iI = Fn9038(m, l3, l1+l2<<2, b+136, b4, b+132, l2, b2, iH+40421, b4)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iI < b4 {
		goto bQ
	}
	if l2 != 0 {
		f = ab
		goto D
	}
	if ab != 0 {
		f = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp + 40421
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp + 104795
	iJ = m.G13
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bp+104387, b+112)
	a = m.M
	goto d
bp:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < da {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = da + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	goto ah
at:
	bs = Fn8913(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	if bs != 0 {
		goto bU
	}
	k = 0
	l = 719
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bU:
	iV = *(*int32)(unsafe.Add(a, uint32(bs)))
	b6 = iV
	aG = bs
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iX = m.G5
	if aG != iX {
		goto j
	}
	goto B
bH:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto au
	}
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, do, i1)
	a = m.M
	if i2 != 0 {
		goto bV
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	k = dp
	l = 720
	goto a
au:
	b8 = Fn8913(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	if b8 != 0 {
		R = b8
		goto bJ
	}
	k = 0
	l = 720
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	bt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dq + 1
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dr {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dr + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	aI = bu
	aj = bt
	du = b + 136
	dv = 1
	goto bL
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto j
br:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ax
	}
	i7 = m.G17
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dG, i8)
	a = m.M
	if i9 != 0 {
		goto bY
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	k = dH
	l = aK
	goto a
ax:
	cc = Fn8913(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	if cc == 0 {
		k = ca
		l = aK
		goto a
	}
	A = cc
	goto bt
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bx:
	ji = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aO = ji - jj
	goto al
ay:
	dQ = 0
	if ck < dQ {
		k = dQ
		l = aK
		goto a
	}
	aP = ck
	goto k
ak:
	jg = m.Env.PyObject_RichCompare(m, y, A, int32(4))
	a = m.M
	jh = Fn9060(m, jg)
	a = m.M
	ck = jh
	goto ay
bu:
	je = m.G23
	if dI != je {
		goto ak
	}
	jf = Fn9121(m, y, A)
	a = m.M
	ck = jf
	goto ay
bv:
	dJ = 3
	cf = aM & dJ
	dK = ce & dJ
	if !(uint32(cf) <= uint32(dK)) {
		bv = -1
		goto A
	}
	if !(uint32(dK) <= uint32(cf)) {
		bv = 1
		goto A
	}
	dL = 3
	dM = int32(uint32(aM) >> (uint(dL) % 32))
	dN = (dM - int32(uint32(ce)>>(uint(dL)%32))) * (1 - cf)
	if dN != 0 {
		bv = dN
		goto A
	}
	aN = dM
	goto bw
bz:
	dR = 0 - aO
	goto bA
bB:
	ec = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[247])))
	cn = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[253])))
	jv = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ju, cn, jv)
	a = m.M
	if aS == 0 {
		goto bZ
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ed + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	ac = aS
b1:
	jz = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[254])))
	jA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eh == 0 {
		goto b2
	}
	jB = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, ac, eg)
	a = m.M
	D = jB
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	ei = 725
	if D == 0 {
		k = ak
		l = ei
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jE = m.G22
	if jD == jE {
		goto b4
	}
	ep = b + 140
	al = 0
	aT = D
	eq = -2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	er = 0
	d = Fn8906(m, aT, ep, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	if al == er {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if d != 0 {
		goto b6
	}
	h9 = 0
	ia = ei
	ib = ew
	goto aj
bC:
	jp = m.Env.PyObject_GetAttr(m, S, dX)
	a = m.M
	I = jp
	goto bD
bE:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	cl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d1 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1 + 1
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < d2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = d2 + 1
b8:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto aB
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	aQ = cl
	d5 = bx
	d6 = b + 136
	d7 = 1
	goto bF
bG:
	by = 0
	Fn8945(m, aR, by, by, by)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto aC
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eb
	if eb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	k = by
	l = bw
	goto a
bZ:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aD
	}
	jw = m.G17
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_GivenExceptionMatches(m, ee, jx)
	a = m.M
	if jy != 0 {
		goto b9
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ef
	k = ef
	l = 725
	goto a
aD:
	co = Fn8913(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	if co != 0 {
		ac = co
		goto b1
	}
	k = ak
	l = 725
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b2:
	jC = m.Env.PyObject_GetAttr(m, ac, eg)
	a = m.M
	D = jC
	goto b3
b4:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < el {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = el + 1
ca:
	em = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < em {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = em + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	en = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	ep = b + 136
	al = cp
	aT = bz
	eq = 2
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	jF = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < ex {
		goto cc
	}
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(jG))) = ex + 1
cc:
	jH = m.G12
	if d == jH {
		goto aF
	}
	jI = m.G11
	if d == jI {
		goto aF
	}
	jJ = m.G5
	if d != jJ {
		goto cd
	}
aF:
	jK = m.G12
	eA = base.B2i32(d == jK)
ce:
	jM = m.G5
	if eA == 0 {
		g = f
		c = jM
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
cg:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	n = m.Env.PyObject_VectorcallMethod(m, jO, b+136, int32(-2147483647), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto aG
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	jP = m.G5
	T = 728
	if n == eE {
		X = f
		Y = aU
		Z = jP
		aa = T
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jQ = m.G32
	if eF == jQ {
		goto ch
	}
	jR = m.G37
	if eF != jR {
		goto ci
	}
	eG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eG != 2 {
		aW = eG
		goto aH
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eI {
		eJ = eH
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eI + 1
	jS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eJ = jS
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eK <= 1073741823 {
		eQ = eK
		eR = aV
		ct = cq
		goto aI
	}
	aY = aV
	aZ = cq
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if eS <= 1073741823 {
		goto ck
	}
	a2 = b + 164
	a3 = aY
	a4 = aZ
l:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	ke = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < fa {
		goto aK
	}
	kf = m.G5
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = fb
	if fb != 0 {
		goto aK
	}
	kg = m.G5
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto aL
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fd
	if fd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	g = a4
	c = a3
cf:
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fe + 1
cl:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	ff = m.Env.PyObject_VectorcallMethod(m, ki, b+136, int32(-2147483647), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		e = ff
		goto cm
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e = kj
cm:
	if e != 0 {
		goto co
	}
	X = g
	Y = cw
	Z = c
	aa = 729
c:
	bm = 0
	p = X
	q = d
	r = Y
	s = bm
	t = bm
	u = Z
	v = aa
	o = bm
	w = bm
	x = bm
	goto b
cd:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	jL = m.G5
	if ey <= ez {
		eA = ez
		goto ce
	}
	X = f
	Y = ey
	Z = jL
	aa = 727
	goto c
aM:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	a2 = e6
	a3 = e8
	a4 = e9
	goto l
ck:
	e4 = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	e5 = b + 164
	if e4 != 0 {
		a2 = e5
		a3 = aY
		a4 = aZ
		goto l
	}
	e6 = e5
	e7 = n
	e8 = aY
	e9 = aZ
	goto aM
ci:
	z = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	j3 = m.G5
	if z == 0 {
		X = f
		Y = aU
		Z = j3
		aa = T
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eT {
		goto aN
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eU
	if eU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	j4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(j4)+112))
	am = m.T0[cv].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	if am == cu {
		eV = cu
		goto cp
	}
	a0 = m.T0[cv].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a0 != 0 {
		goto cq
	}
	eV = 1
cp:
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	j5 = m.G5
	j6 = Fn9056(m)
	a = m.M
	if j6 == bA {
		goto cr
	}
	a1 = 0
	p = f
	q = d
	r = bA
	s = a1
	t = a1
	u = j5
	v = T
	o = a1
	w = a1
	x = a1
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eQ + 1
	aY = eR
	aZ = ct
	goto aJ
cs:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	eO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eO {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO + 1
ct:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741824 <= eP {
		aY = aX
		aZ = cs
		goto aJ
	}
	eQ = eP
	eR = aX
	ct = cs
	goto aI
aH:
	if aW < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jT = m.G1
	jU = m.G26
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+104471, b+32)
	a = m.M
	jX = m.G5
	X = f
	Y = aU
	Z = jX
	aa = T
	goto c
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eL == 2 {
		goto cs
	}
	aW = eL
	goto aH
cu:
	cr = 0
	jY = m.G5
	if aW < cr {
		X = f
		Y = cr
		Z = jY
		aa = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	eM = m.G1
	if aW == 1 {
		goto cv
	}
	eN = 21106
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	jZ = m.G26
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eM+41674, b+48)
	a = m.M
	j2 = m.G5
	X = f
	Y = cr
	Z = j2
	aa = T
	goto c
cv:
	eN = 104795
	goto cw
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	e2 = m.G1
	if am != 0 {
		goto cx
	}
	e3 = 21106
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2 + e3
	ka = m.G26
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, e2+41674, b+64)
	a = m.M
	kd = m.G5
	X = f
	Y = bA
	Z = kd
	aa = T
	goto c
cq:
	eY = 0
	j7 = m.T0[cv].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	j8 = Fn9059(m, j7, 2)
	a = m.M
	j9 = m.G5
	if !(eY <= j8) {
		bB = 0
		p = f
		q = d
		r = eY
		s = bB
		t = bB
		u = j9
		v = T
		o = a0
		w = bB
		x = bB
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(eZ <= 1073741823) {
		a2 = b + 172
		a3 = am
		a4 = a0
		goto l
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e0
	e1 = b + 172
	if e0 == 0 {
		e6 = e1
		e7 = z
		e8 = am
		e9 = a0
		goto aM
	}
	a2 = e1
	a3 = am
	a4 = a0
	goto l
cx:
	e3 = 104795
	goto cy
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	cx = kk
cz:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ae == 0 {
		goto cA
	}
	kl = m.G5
	if ae != kl {
		goto cB
	}
cA:
	fi = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if fi != 0 {
		cx = fi
		goto cz
	}
	cy = 0
	an = cy
	J = cy
	K = cy
cC:
	fl = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[247])))
	cA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[252])))
	ko = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cA, ko)
	a = m.M
	if a5 == 0 {
		goto cD
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fm + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	af = a5
cF:
	ks = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[257])))
	kt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fr == 0 {
		goto cG
	}
	ku = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, af, fq)
	a = m.M
	E = ku
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	if E != 0 {
		goto cI
	}
	V = 0
m:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gJ
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gM
	bK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bK == gM {
		goto G
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gN {
		goto G
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gO
	if gO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
G:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	if V == gP {
		goto H
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gQ {
		goto H
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gR
	if gR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	W = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	if W != 0 {
		goto cJ
	}
	gS = 0
	L = gS
	h = gS
I:
	gV = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[247])))
	cT = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[252])))
	li = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cT, li)
	a = m.M
	if bd == 0 {
		goto cK
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gW {
		N = bd
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gW + 1
	N = bd
aP:
	lm = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[258])))
	ln = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if g0 == 0 {
		goto cL
	}
	lo = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, N, gZ)
	a = m.M
	j = lo
cM:
	if j != 0 {
		goto cN
	}
	bV = 732
	bW = N
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = an
	if bX == 0 {
		goto K
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h2 {
		goto K
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h3
	if h3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h4 {
		goto L
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h5
	if h5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	h6 = 0
	if J == h6 {
		goto M
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	c8 = 0
	p = g
	q = d
	r = h6
	s = c8
	t = e
	u = c
	v = bV
	o = bW
	w = c8
	x = c8
	goto b
cB:
	fj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fj + 1
cO:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fk {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fk + 1
cP:
	km = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	an = ae
	J = km
	K = cz
	goto cC
n:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bI == 0 {
		V = ai
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gH {
		V = ai
		goto m
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gI
	if gI != 0 {
		V = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	V = ai
	goto m
cD:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aQ
	}
	kp = m.G17
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, fn, kq)
	a = m.M
	if kr != 0 {
		goto cQ
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fo
	ai = fo
	goto n
aQ:
	cB = Fn8913(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	fp = 0
	if cB == fp {
		ai = fp
		goto n
	}
	af = cB
	goto cF
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cG:
	kv = m.Env.PyObject_GetAttr(m, af, fq)
	a = m.M
	E = kv
	goto cH
cI:
	fs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fs {
		goto aR
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ft
	if ft != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	kw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kx = m.G22
	if kw == kx {
		goto cR
	}
	ag = 0
	a6 = E
	fy = b + 140
	fz = -2147483647
cS:
	ky = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	kz = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	if U == 0 {
		ai = ag
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
cT:
	fB = m.Env.PyObject_Vectorcall(m, a6, fy, fz, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fB
	if ag == 0 {
		goto N
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fC {
		goto N
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fD
	if fD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fH {
		goto aT
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fI
	if fI != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aT:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fJ
	if fB == fJ {
		ai = fG
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	if K == fK {
		goto O
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto O
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if an == 0 {
		goto P
	}
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fN {
		goto P
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fO
	if fO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if J == 0 {
		goto Q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto Q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	a7 = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[260])))
	kC = m.Env.PyObject_HasAttrWithError(m, i, kB)
	a = m.M
	switch kC + 1 {
	case 0:
		p = g
		q = d
		r = a7
		s = a7
		t = e
		u = c
		v = 735
		o = a7
		w = i
		x = a7
		goto b
	case 1:
		goto cU
	default:
	}
	kD = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[260])))
	kE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if fS == 0 {
		goto cV
	}
	kF = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	F = kF
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	if F != 0 {
		goto cX
	}
	gD = a7
	gE = e
	gF = 737
cY:
	cO = gD
	cP = gE
	cQ = gF
	cR = 0
aU:
	gG = 0
	p = g
	q = d
	r = cO
	s = gG
	t = cP
	u = c
	v = cQ
	o = cR
	w = i
	x = gG
	goto b
cR:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fu {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fu + 1
cZ:
	fv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fv {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fv + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	ag = cC
	a6 = bC
	fy = b + 136
	fz = 2
	goto cS
aW:
	cN = 0
	p = g
	q = d
	r = gB
	s = cN
	t = F
	u = c
	v = gC
	o = cN
	w = i
	x = cN
	goto b
aX:
	if gt == 0 {
		goto c1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gu + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	ao = c
c3:
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	if bc != 0 {
		goto c4
	}
	bG = 0
	p = g
	q = d
	r = bG
	s = bG
	t = F
	u = ao
	v = 740
	o = bG
	w = i
	x = bG
	goto b
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
c5:
	fZ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	cD = 0
	G = m.Env.PyObject_VectorcallMethod(m, kS, b+136, int32(-2147483646), cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if G != 0 {
		goto c6
	}
	cO = 0
	cP = e
	cQ = 743
	cR = cD
	goto aU
cV:
	kG = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	F = kG
	goto cW
cX:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto a0
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[263])))
	if kI == fV {
		goto c7
	}
	kJ = m.G5
	if F == kJ {
		bD = 0
		kK = m.G52
		kL = *(*int32)(unsafe.Add(a, uint32(kK)))
		Fn8945(m, kL, bD, bD, bD)
		a = m.M
		kM = m.G5
		gD = bD
		gE = kM
		gF = 738
		goto cY
	}
c7:
	kN = m.G12
	if c == kN {
		goto a1
	}
	kO = m.G11
	if c == kO {
		goto a1
	}
	kP = m.G5
	if c != kP {
		goto c8
	}
a1:
	kQ = m.G12
	gt = base.B2i32(c == kQ)
	goto aX
c8:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fW <= fX {
		gt = fX
		goto aX
	}
	gB = fW
	gC = 739
	goto aW
c6:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if cE == 0 {
		goto a2
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if kT == 0 {
		goto a2
	}
	f3 = m.G5
	a8 = m.Env.PySlice_New(m, f3, G, f3)
	a = m.M
	if a8 == 0 {
		goto a3
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	B = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, e, a8)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f4 {
		goto a4
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f5
	if f5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	if B == 0 {
		gd = cD
		goto a5
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	if cF == f6 {
		goto a6
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if kV == 0 {
		goto a6
	}
	f8 = m.G5
	a9 = m.Env.PySlice_New(m, G, f8, f8)
	a = m.M
	if a9 == 0 {
		goto a7
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	C = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, e, a9)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f9 {
		goto a8
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ga
	if ga != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	gb = 745
	if C != 0 {
		goto c9
	}
	cL = gb
	cM = 0
a9:
	p = g
	q = d
	r = G
	s = B
	t = e
	u = c
	v = cL
	o = cM
	w = i
	x = 0
	goto b
c9:
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gf {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gf + 1
da:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gg
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	ah = m.Env.PyObject_VectorcallMethod(m, k8, b+136, int32(-2147483647), gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if gh < 1073741824 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
R:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	if ah == cH {
		cL = gb
		cM = cH
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	k9 = m.G12
	if c == k9 {
		goto ba
	}
	la = m.G11
	if c == la {
		goto ba
	}
	lb = m.G5
	if c != lb {
		goto dc
	}
ba:
	lc = m.G12
	gn = base.B2i32(c == lc)
dd:
	if gn == 0 {
		goto de
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)))
	if gp < 1073741824 {
		gr = gp
		cI = c
		goto bb
	}
	bE = c
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	bF = 0
	cJ = Fn9048(m, B, ah, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cJ
	gs = 747
	if cJ == bF {
		p = g
		q = d
		r = G
		s = B
		t = e
		u = c
		v = gs
		o = bF
		w = i
		x = ah
		goto b
	}
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	if ba == 0 {
		p = g
		q = d
		r = G
		s = B
		t = e
		u = c
		v = gs
		o = bF
		w = i
		x = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = bE
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cK
	bn = g
	aw = d
	ax = G
	ay = B
	az = e
	aA = c
	aB = i
	aC = ba
	aD = ah
	goto o
a7:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	cL = 745
	cM = ge
	goto a9
a6:
	k2 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k2
	k3 = m.G1
	k4 = m.G13
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+52717, b+16)
	a = m.M
	goto a7
a5:
	cO = G
	cP = e
	cQ = 744
	cR = gd
	goto aU
a3:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc
	gd = gc
	goto a5
a2:
	kX = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kX
	kY = m.G1
	kZ = m.G13
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+52717, b)
	a = m.M
	goto a3
db:
	cG = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gj = cG
dg:
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto R
df:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gi {
		goto R
	}
	gj = gi
	goto dg
dc:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gl <= gm {
		gn = gm
		goto dd
	}
	p = g
	q = d
	r = G
	s = B
	t = e
	u = c
	v = 747
	o = gl
	w = i
	x = ah
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(cI))) = gr + 1
	bE = cI
	goto bc
de:
	gq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gq {
		bE = B
		goto bc
	}
	gr = gq
	cI = B
	goto bb
c1:
	ld = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[265])))
	le = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if gw == 0 {
		goto dh
	}
	lf = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, i, gv)
	a = m.M
	H = lf
di:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H != 0 {
		goto dj
	}
	gB = 0
	gC = 739
	goto aW
dh:
	lg = m.Env.PyObject_GetAttr(m, i, gv)
	a = m.M
	H = lg
	goto di
dj:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb < 1073741824 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ao = H
	goto c3
dk:
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	if bb == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto S
c4:
	gz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gz {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gz + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = ao
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gA + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = F
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	bn = g
	aw = d
	ax = bH
	ay = bH
	az = F
	aA = ao
	aB = i
	aC = bc
	aD = bH
	goto o
cJ:
	ap = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	gT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gT + 1
dn:
	aq = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	if aq == 0 {
		L = 0
		h = ap
		goto I
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		L = aq
		h = ap
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gU + 1
	L = aq
	h = ap
	goto I
bd:
	bV = 732
	bW = 0
	goto J
cK:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto do
	}
	lj = m.G17
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, gX, lk)
	a = m.M
	if ll == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	gY = Fn8913(m, cT)
	a = m.M
	if gY == 0 {
		goto bd
	}
	N = gY
	goto aP
cL:
	lp = m.Env.PyObject_GetAttr(m, N, gZ)
	a = m.M
	j = lp
	goto cM
cN:
	g1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g1 {
		goto be
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g2
	if g2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
be:
	if h == j {
		bM = 1
		goto T
	}
	lq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	if -1 < lr {
		goto U
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ls&64 == 0 {
		goto U
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(lt)+84))
	if -1 < g3 {
		goto bf
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if lu&64 == 0 {
		goto bf
	}
	g4 = 1
	if h == j {
		be = g4
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cU == 0 {
		goto dp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if 1 <= g5 {
		goto dq
	}
	g9 = 0
dr:
	bM = g9
T:
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto bg
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	if W == 0 {
		goto bh
	}
	lD = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if lD == L {
		goto bh
	}
	lE = m.Env.PyException_SetTraceback(m, W, L)
	a = m.M
bh:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = W
	if bN == 0 {
		goto V
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hj {
		goto V
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hk
	if hk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
V:
	if h == 0 {
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hl {
		goto W
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hm
	if hm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if L == 0 {
		goto X
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto X
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	if bM != 0 {
		goto ds
	}
	bV = 731
	bW = bO
	goto J
U:
	lC = m.Env.PyErr_GivenExceptionMatches(m, h, j)
	a = m.M
	bM = lC
	goto T
bf:
	if g3&67108864 == 0 {
		goto U
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= cY {
		goto dt
	}
	c4 = 0
bi:
	bM = c4
	goto T
e:
	g9 = be
	goto dr
dp:
	cX = h
du:
	if cX == 0 {
		goto dv
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if g8 != j {
		cX = g8
		goto du
	}
	be = g4
	goto e
dq:
	cV = cU + 16
	cW = g5 + -1
dw:
	g6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	g7 = base.B2i32(g6 == j)
	if g6 == j {
		be = g7
		goto e
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dw
	}
	be = g7
	goto e
dv:
	lv = m.G19
	be = base.B2i32(j == lv)
	goto e
dt:
	cZ = j + 16
	ha = cY
dx:
	lw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if h == lw {
		goto dy
	}
	hb = ha + -1
	if hb != 0 {
		cZ = cZ + 4
		ha = hb
		goto dx
	}
	c0 = 0
dz:
	ar = *(*int32)(unsafe.Add(a, uint32(j+16+c0<<2)))
	lx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto f
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if lz&64 == 0 {
		goto f
	}
	bL = 1
	if h == ar {
		bf = bL
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if c1 == 0 {
		goto dA
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if hc < 1 {
		goto f
	}
	c2 = c1 + 16
	hd = hc
dB:
	lA = *(*int32)(unsafe.Add(a, uint32(c2)))
	if lA == ar {
		bf = bL
		goto g
	}
	he = hd + -1
	if he == 0 {
		goto f
	}
	c2 = c2 + 4
	hd = he
	goto dB
dy:
	c4 = 1
	goto bi
g:
	c4 = bf
	goto bi
dC:
	bf = 0
	goto g
f:
	hg = c0 + 1
	if hg != cY {
		c0 = hg
		goto dz
	}
	goto dC
dA:
	c3 = h
dD:
	if c3 == 0 {
		goto dE
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if hf != ar {
		c3 = hf
		goto dD
	}
	bf = bL
	goto g
dE:
	lB = m.G19
	if ar == lB {
		bf = bL
		goto g
	}
	goto f
ds:
	hp = m.G1
	Fn8910(m, hp+40400, 731, hp+1306)
	a = m.M
	Fn9066(m, ad, b+168, b+172, b+164)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hq {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hq + 1
dF:
	hr = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[247])))
	c5 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[249])))
	lG = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lF, c5, lG)
	a = m.M
	if bg == 0 {
		goto dG
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		O = bg
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hs + 1
	O = bg
bj:
	lK = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[250])))
	lL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if hw == 0 {
		goto dH
	}
	lM = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, O, hv)
	a = m.M
	at = lM
dI:
	if at == 0 {
		P = O
		goto h
	}
	hx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hx {
		goto bk
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hy
	if hy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	bh = 0
	Fn8945(m, at, bh, bh, as)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hz {
		P = bh
		goto h
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hA
	if hA != 0 {
		P = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	P = bh
h:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	if P == bP {
		goto Y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hB {
		goto Y
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hC
	if hC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	hD = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	if Q == hE {
		goto dJ
	}
	lO = m.G5
	if Q != lO {
		goto dK
	}
dJ:
	hF = 0
	if Q == hF {
		goto Z
	}
	hG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hG {
		goto Z
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hH
	if hH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	hK = 0
	bk = hK
	bl = hK
	hL = hF
dL:
	Fn9066(m, bi, b+160, b+156, b+152)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hM {
		goto bl
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hN
	if hN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bl:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hL
	if bQ == 0 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hP {
		goto aa
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hQ
	if hQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aa:
	if bl == 0 {
		goto ab
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hR {
		goto ab
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hS
	if hS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ab:
	if bk == 0 {
		goto ac
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hT {
		goto ac
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hU
	if hU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ac:
	au = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto bm
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if lP == au {
		goto bm
	}
	lQ = m.Env.PyException_SetTraceback(m, bS, au)
	a = m.M
bm:
	bT = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = bS
	if bT == 0 {
		goto ad
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hV {
		goto ad
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hW
	if hW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	if bR == 0 {
		goto ae
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hX {
		goto ae
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hY
	if hY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ae:
	if au == 0 {
		goto af
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = 733
	bW = bU
	goto J
dG:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto bn
	}
	lH = m.G17
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, ht, lI)
	a = m.M
	if lJ != 0 {
		goto dM
	}
	P = 0
	goto h
bn:
	hu = Fn8913(m, c5)
	a = m.M
	if hu != 0 {
		O = hu
		goto bj
	}
	P = 0
	goto h
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
dH:
	lN = m.Env.PyObject_GetAttr(m, O, hv)
	a = m.M
	at = lN
	goto dI
dK:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hI {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = hI + 1
dN:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bj != 0 {
		goto dO
	}
	c7 = 0
bo:
	bk = c7
	bl = c6
	hL = Q
	goto dL
dO:
	hJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hJ {
		c7 = bj
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hJ + 1
	c7 = bj
	goto bo
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e8, k5, b, k6, dO, dP, e9, k7, k8, aH, cS, k9, la, lb, cT, fa int32
	var c, d, fb, cU, lc, ld, le, fc, fd, fe, lf, dQ, lg, bY, ff, fg int32
	var lh, li, lj, fh, E, lk, fi, ll, fj, lm, ln, aI, fk, dR, fl, lo int32
	var dS, lp, bZ, fm, fn, lq, lr, ls, fo, bi, lt, lu, dT, dU, fp, fq int32
	var fr, fs, ft, b0, bj, fu, P, fv, fw, fx, fy, fz, fA, fB, fC, cV int32
	var lv, lw, lx, ly, fD, fE, fF, fG, fH, lz, fI, lA, fJ, lB, lC, ad int32
	var lD, fK, lE, fL, lF, lG, F, fM, fN, lH, lI, lJ, lK, fO, fP, fQ int32
	var lL, dV, lM, b1, fR, fS, lN, lO, lP, fT, G, lQ, fU, lR, fV, lS int32
	var lT, aJ, b2, aK, b3, lU, fW, lV, lW, lX, fX, lY, lZ, l4, l5, dW int32
	var dX, fY, fZ, f0, f1, b4, f2, bk, f3, Q, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, l6, l7, l8, l9, gc, gd, ge, gf, gg, cW, gh, ma, dY, mb int32
	var b5, gi, gj, mc, md, me, gk, w, gl, mf, mg, gm, gn, gp, gq, dZ int32
	var cX, mh, gr, d0, mi, cY, d1, cZ, c0, gs, e, c1, b6, c2, x, y int32
	var z, j, at, mj, mk, gt, ml, d2, gu, d3, gv, gw, d4, d5, gx, gy int32
	var mm, mn, mo, gz, gA, f, d6, gB, mp, mq, gC, gD, c3, gE, mr, d7 int32
	var c4, gF, ms, gG, d8, gH, gI, b7, mt, mu, mv, mw, d9, gJ, gK, gL int32
	var mx, my, mz, c5, gM, c6, gN, ea, gO, eb, gP, gQ, gR, b8, b9, ca int32
	var gS, gT, A, gU, gV, mA, gW, mB, c7, bl, mC, bm, mD, cb, gX, mE int32
	var mF, gY, gZ, g0, g1, g2, g3, H, I, J, g4, g5, g6, g7, g8, g9 int32
	var mG, ha, mH, hb, mI, mJ, aL, hc, mK, mL, hd, mM, mN, he, aM, hf int32
	var hg, hh, hi, mO, hj, mP, o, p, q, r, hk, mQ, ec, mR, cc, hl int32
	var hm, mS, mT, mU, hn, C, mV, ho, mW, hp, mX, mY, au, ed, c8, hq int32
	var mZ, ee, m0, cd, hr, hs, m1, m2, m3, ht, bn, m4, m5, ef, eg, hu int32
	var hv, hw, hx, hy, ce, bo, hz, R, hA, hB, hC, hD, hE, hF, hG, hH int32
	var bp, hI, m6, m7, m8, m9, hJ, hK, hL, hM, hN, na, hO, nb, hP, nc int32
	var nd, aN, ne, hQ, hR, hS, nf, ng, D, hT, nh, ni, hU, hV, hW, c9 int32
	var nj, hX, nk, da, eh, db, dc, hY, g, dd, cf, k, l, n, i, av int32
	var nl, nm, hZ, nn, ei, h0, ej, h1, ek, h2, el, h3, h4, no, np, nq int32
	var h5, h6, h, em, h7, nr, ns, h8, h9, de, ia, nt, en, df, ib, nu int32
	var ic, eo, id, ie, cg, nv, nw, nx, ny, ep, ig, ih, ii, nz, nA, nB int32
	var dg, ij, dh, ik, eq, il, er, im, in, io, ch, ci, cj, ip, iq, B int32
	var ir, is, nC, nD, di, bq, it, nE, br, nF, ck, iu, nG, nH, iv, iw int32
	var ix, iy, iz, iA, S, T, U, iB, iC, iD, iE, iF, iG, nI, iH, nJ int32
	var iI, nK, nL, aO, iJ, nM, nN, iK, nO, nP, iL, iM, aP, iN, iO, iP int32
	var iQ, iR, nQ, iS, nR, iT, es, et, eu, iU, iV, nS, nT, nU, nV, nW int32
	var s, t, u, v, nX, iW, nY, iX, nZ, n0, bs, iY, iZ, i0, n1, n2 int32
	var i1, n3, i2, n4, n5, ae, n6, i3, n7, i4, n8, n9, K, i5, i6, oa int32
	var ob, oc, od, i7, i8, i9, ja, jb, oe, jc, of, jd, og, oh, aQ, je int32
	var oi, oj, ok, jf, jg, ol, jh, om, ji, on, oo, af, op, jj, oq, jk int32
	var or, os, L, jl, jm, ot, ou, ov, ow, jn, jo, jp, jq, jr, js, ox int32
	var jt, oy, ju, oz, oA, ag, oB, jv, oC, jw, oD, oE, aR, jx, jy, oF int32
	var dj, jz, jA, jB, jC, oG, jD, oH, jE, oI, oJ, aS, oK, oL, oM, oN int32
	var jF, oO, oP, jG, N, jH, jI, oQ, oR, oS, oT, jJ, jK, jL, oU, ev int32
	var oV, cl, jM, jN, oW, oX, oY, jO, ah, oZ, o0, ew, ex, jP, jQ, jR int32
	var jS, jT, bt, cm, jU, dk, jV, jW, jX, jY, jZ, j0, j1, j2, aw, ax int32
	var dl, dm, dn, do, dp, dq, ey, ez, eA, eB, eC, eD, eE, j3, eF, eG int32
	var eH, j4, j5, o1, o2, o3, o4, o5, bu, bv, bw, bx, by, bz, bA, bB int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, bC, kh, ki, kj, o6 int32
	var kk, o7, kl, o8, o9, ai, pa, km, pb, kn, pc, pd, aT, ko, kp, pe int32
	var dr, kq, kr, ks, kt, ku, kv, cn, kw, kx, ky, kz, kA, kB, eI, eJ int32
	var eK, ds, co, cp, cq, cr, cs, ct, cu, dt, eL, cv, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, kC, kD, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, kE, kF, cw, cx, cy, cz, cA, cB, cC, cD, cE, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, eV, eW, eX, eY, du, eZ, e0, e1, e2, e3, e4 int32
	var e5, kG, ay, az, aA, aB, aC, aD, aE, aF, aG, kH, kI, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, kJ, kK, aj, ak, al, am, an, ao, ap, aq, ar, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, kL, kM, a3, a4, a5, a6, a7, a8, a9, ba, cP int32
	var kN, kO, kP, bW, bX, dF, V, W, X, Y, O, Z, aa, ab, kQ, pf int32
	var e6, dG, dH, dI, dJ, dK, e7, dL, dM, kR, bb, bc, bd, be, bf, bg int32
	var bh, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, as, ac, dN, k2, k3 int32
	var k4, cQ, cR int32
	var pg int64
	_, _, _, _, _, _, _, _ = lb, le, mw, mz, ny, nB, nW, o5
	e8 = 0
	k5 = m.G0
	b = k5 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e8
	k6 = m.G1
	pg = *(*int64)(unsafe.Add(a, uint32(k6)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pg
	if l3 == e8 {
		goto ac
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dO < 0 {
		goto d
	}
	if dO == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU + 14539
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU + 104795
	lc = m.G13
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, cU+104387, b+96)
	a = m.M
d:
	k4 = m.G1
	Fn9234(m, k4+14520, 289, k4+2736)
	a = m.M
	cQ = 0
	cR = b
n:
	m.G0 = cR + 176
	return cQ
e:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	if dN == 0 {
		cQ = as
		cR = ac
		goto n
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k2 {
		cQ = as
		cR = ac
		goto n
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = k3
	if k3 != 0 {
		cQ = as
		cR = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	cQ = as
	cR = ac
	goto n
bC:
	fe = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[267])))
	dQ = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[268])))
	lg = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, lf, dQ, lg)
	a = m.M
	if bY == 0 {
		goto bD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ff {
		E = bY
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ff + 1
	E = bY
ae:
	lk = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[269])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fj == 0 {
		goto bE
	}
	lm = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	aI = lm
bF:
	fk = 296
	dR = 0
	if aI == dR {
		eW = E
		eX = dR
		eY = fk
		goto y
	}
	fl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[267])))
	dS = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[270])))
	lp = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, lo, dS, lp)
	a = m.M
	if bZ == 0 {
		goto bG
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fm {
		bi = bZ
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fm + 1
	bi = bZ
af:
	lt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lu = m.G22
	if lt == lu {
		goto bH
	}
	ft = b + 164
	b0 = E
	bj = 0
	fu = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	P = Fn9244(m, b0, ft, fu)
	a = m.M
	if bj == 0 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fv {
		goto z
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fw
	if fw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
z:
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fx {
		goto ag
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fy
	if fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fz {
		goto ah
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fA
	if fA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ah:
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ai:
	cV = 0
	if P == cV {
		kP = cV
		goto aj
	}
	lv = m.G12
	if P == lv {
		goto ak
	}
	lw = m.G11
	if P == lw {
		goto ak
	}
	lx = m.G5
	if P != lx {
		goto bJ
	}
ak:
	ly = m.G12
	fF = base.B2i32(P == ly)
bK:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if fF == 0 {
		goto bL
	}
	lz = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[271])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fJ == 0 {
		goto bM
	}
	lB = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	ad = lB
bN:
	if ad != 0 {
		goto bO
	}
	bW = cV
	bX = 298
h:
	dF = 0
	V = dF
	W = b
	X = bW
	Y = dF
	O = d
	Z = bX
	aa = dF
	ab = dF
a:
	kQ = m.G1
	Fn9234(m, kQ+14520, Z, kQ+2736)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(O)))
	e6 = pf
	dG = V
	dH = 0
	dI = W
	dJ = X
	dK = Y
	e7 = O
	dL = aa
	dM = ab
bP:
	if 1073741823 < e6 {
		bb = dG
		bc = dH
		bd = dI
		be = dJ
		bf = dK
		bg = dL
		bh = dM
		goto A
	}
	kR = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kR
	if kR != 0 {
		bb = dG
		bc = dH
		bd = dI
		be = dJ
		bf = dK
		bg = dL
		bh = dM
		goto A
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	bb = dG
	bc = dH
	bd = dI
	be = dJ
	bf = dK
	bg = dL
	bh = dM
A:
	if be == 0 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kS {
		goto B
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kT
	if kT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	if bf == 0 {
		goto C
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kU {
		goto C
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kV
	if kV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	if bb == 0 {
		goto D
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kW {
		goto D
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kX
	if kX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	if bg == 0 {
		goto E
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kY {
		goto E
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kZ
	if kZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
E:
	if bh == 0 {
		as = bc
		ac = bd
		goto e
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < k0 {
		as = bc
		ac = bd
		goto e
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = k1
	if k1 != 0 {
		as = bc
		ac = bd
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	as = bc
	ac = bd
	goto e
bQ:
	if aH == 0 {
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fc {
		goto d
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fd
	if fd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
F:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bC
	}
	fb = m.G1
	Fn9234(m, fb+14520, 294, fb+2736)
	a = m.M
	as = 0
	ac = b
	goto e
ac:
	if l2 != 1 {
		goto bB
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	fa = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fa {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fa + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	c = cT
	goto F
ad:
	k7 = m.G1
	k8 = Fn9374(m, l3, l1+l2<<2, b+160, b+156, l2, dO, k7+14539)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if k8 < 0 {
		goto bQ
	}
	if l2 != 0 {
		c = aH
		goto F
	}
	if aH != 0 {
		c = aH
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS + 14539
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cS + 104795
	k9 = m.G13
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, cS+104387, b+128)
	a = m.M
	goto d
bA:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < e9 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = e9 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	goto ad
aj:
	bW = kP
	bX = 296
	goto h
am:
	kP = 0
	goto aj
bD:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto bT
	}
	lh = m.G17
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, fg, li)
	a = m.M
	if lj == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	fh = Fn9237(m, dQ)
	a = m.M
	if fh == 0 {
		goto am
	}
	E = fh
	goto ae
bE:
	ln = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	aI = ln
	goto bF
o:
	cP = 0
	if ba == cP {
		V = a3
		W = a4
		X = a5
		Y = a6
		O = a7
		Z = a8
		aa = a9
		ab = cP
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kN {
		V = a3
		W = a4
		X = a5
		Y = a6
		O = a7
		Z = a8
		aa = a9
		ab = cP
		goto a
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kO
	if kO != 0 {
		V = a3
		W = a4
		X = a5
		Y = a6
		O = a7
		Z = a8
		aa = a9
		ab = cP
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	V = a3
	W = a4
	X = a5
	Y = a6
	O = a7
	Z = a8
	aa = a9
	ab = cP
	goto a
i:
	kL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kL {
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		goto o
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kM
	if kM != 0 {
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	goto o
b:
	if aj == 0 {
		a3 = ak
		a4 = al
		a5 = am
		a6 = an
		a7 = ao
		a8 = ap
		a9 = aq
		ba = ar
		goto o
	}
	aU = aj
	aV = ak
	aW = al
	aX = am
	aY = an
	aZ = ao
	a0 = ap
	a1 = aq
	a2 = ar
	goto i
an:
	kJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < kJ {
		aj = dv
		ak = dw
		al = dx
		am = dy
		an = dz
		ao = dA
		ap = dC
		aq = dD
		ar = dE
		goto b
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = kK
	if kK != 0 {
		aj = dv
		ak = dw
		al = dx
		am = dy
		an = dz
		ao = dA
		ap = dC
		aq = dD
		ar = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	aj = dv
	ak = dw
	al = dx
	am = dy
	an = dz
	ao = dA
	ap = dC
	aq = dD
	ar = dE
	goto b
p:
	if cL == 0 {
		aj = cF
		ak = cG
		al = cH
		am = cI
		an = cJ
		ao = cK
		ap = cM
		aq = cN
		ar = cO
		goto b
	}
	dv = cF
	dw = cG
	dx = cH
	dy = cI
	dz = cJ
	dA = cK
	dB = cL
	dC = cM
	dD = cN
	dE = cO
	goto an
f:
	kH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kH {
		cF = ay
		cG = az
		cH = b
		cI = aB
		cJ = aC
		cK = d
		cL = aD
		cM = aE
		cN = aF
		cO = aG
		goto p
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kI
	if kI != 0 {
		cF = ay
		cG = az
		cH = b
		cI = aB
		cJ = aC
		cK = d
		cL = aD
		cM = aE
		cN = aF
		cO = aG
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	cF = ay
	cG = az
	cH = b
	cI = aB
	cJ = aC
	cK = d
	cL = aD
	cM = aE
	cN = aF
	cO = aG
	goto p
G:
	kG = 0
	ay = kG
	az = eZ
	aA = e0
	aB = e1
	aC = e2
	aD = e3
	aE = e4
	aF = e5
	aG = kG
	goto f
y:
	du = 0
	eZ = du
	e0 = eW
	e1 = eX
	e2 = du
	e3 = du
	e4 = eY
	e5 = du
	goto G
ao:
	eV = 0
	eZ = eV
	e0 = E
	e1 = dR
	e2 = eV
	e3 = aI
	e4 = fk
	e5 = eV
	goto G
bG:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto bU
	}
	lq = m.G17
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, fn, lr)
	a = m.M
	if ls == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	fo = Fn9237(m, dS)
	a = m.M
	if fo == 0 {
		goto ao
	}
	bi = fo
	goto af
bH:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fp {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fp + 1
bV:
	fq = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < fq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = fq + 1
bW:
	fr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fr {
		goto ap
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fs
	if fs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	ft = b + 160
	b0 = dT
	bj = dU
	fu = 3
	goto bI
j:
	if bP == 0 {
		cF = bN
		cG = bO
		cH = b
		cI = bQ
		cJ = bR
		cK = d
		cL = bS
		cM = bT
		cN = bU
		cO = bV
		goto p
	}
	ay = bN
	az = bO
	aA = bP
	aB = bQ
	aC = bR
	aD = bS
	aE = bT
	aF = bU
	aG = bV
	goto f
k:
	bN = cw
	bO = cD
	bP = cx
	bQ = cA
	bR = cC
	bS = cy
	bT = cz
	bU = cE
	bV = cB
	goto j
H:
	if bF == 0 {
		cw = bD
		cx = bE
		cy = bG
		cz = bH
		cA = bI
		cB = bJ
		cC = bK
		cD = bL
		cE = bM
		goto k
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kE {
		cw = bD
		cx = bE
		cy = bG
		cz = bH
		cA = bI
		cB = bJ
		cC = bK
		cD = bL
		cE = bM
		goto k
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kF
	if kF != 0 {
		cw = bD
		cx = bE
		cy = bG
		cz = bH
		cA = bI
		cB = bJ
		cC = bK
		cD = bL
		cE = bM
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	cw = bD
	cx = bE
	cy = bG
	cz = bH
	cA = bI
	cB = bJ
	cC = bK
	cD = bL
	cE = bM
	goto k
I:
	kC = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kC {
		goto aq
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kD
	if kD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aq:
	bD = eL
	bE = eM
	bF = eN
	bG = eO
	bH = eP
	bI = eQ
	bJ = eR
	bK = eS
	bL = eT
	bM = eU
	goto H
l:
	dt = 0
	eL = dt
	cv = co
	eM = dt
	eN = cp
	eO = dt
	eP = cq
	eQ = cr
	eR = dt
	eS = cs
	eT = ct
	eU = cu
	goto I
J:
	ds = 0
	co = eI
	cp = ds
	cq = eJ
	cr = eK
	cs = ds
	ct = ds
	cu = ds
	goto l
bJ:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if fD <= fE {
		fF = fE
		goto bK
	}
	eI = P
	eJ = 296
	eK = fD
	goto J
ar:
	e6 = kw
	dG = kx
	dH = d
	dI = b
	dJ = ky
	dK = kz
	e7 = d
	dL = kA
	dM = kB
	goto bP
as:
	ki = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ki {
		goto at
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kj
	if kj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if kh == 0 {
		goto q
	}
	o6 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[271])))
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if kl == 0 {
		goto bX
	}
	o8 = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, c, kk)
	a = m.M
	ai = o8
bY:
	if ai != 0 {
		goto bZ
	}
	bW = 0
	bX = 299
	goto h
au:
	bC = 0
	bN = bC
	bO = bC
	bP = ke
	bQ = bC
	bR = bC
	bS = bC
	bT = kf
	bU = bC
	bV = kg
	goto j
bL:
	fQ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[267])))
	dV = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[268])))
	lM = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dV, lM)
	a = m.M
	if b1 == 0 {
		goto b0
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fR {
		G = b1
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fR + 1
	G = b1
av:
	lQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[269])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if fV == 0 {
		goto b1
	}
	lS = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, fU)
	a = m.M
	aJ = lS
b2:
	if aJ != 0 {
		goto b3
	}
	b2 = 0
	aU = G
	aV = b2
	aW = b
	aX = b2
	aY = b2
	aZ = d
	a0 = 302
	a1 = b2
	a2 = b2
	goto i
bM:
	lC = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	ad = lC
	goto bN
bO:
	lD = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[272])))
	lE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fL == 0 {
		goto b4
	}
	lF = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, ad, fK)
	a = m.M
	F = lF
b5:
	if F != 0 {
		goto b6
	}
	eI = ad
	eJ = 298
	eK = 0
	goto J
b4:
	lG = m.Env.PyObject_GetAttr(m, ad, fK)
	a = m.M
	F = lG
	goto b5
b6:
	fM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fM {
		goto aw
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fN
	if fN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	lH = m.G12
	if F == lH {
		goto ax
	}
	lI = m.G11
	if F == lI {
		goto ax
	}
	lJ = m.G5
	if F != lJ {
		goto b7
	}
ax:
	lK = m.G12
	kh = base.B2i32(F == lK)
	goto as
b7:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fO <= fP {
		kh = fP
		goto as
	}
	ke = F
	kf = 298
	kg = fO
	goto au
ay:
	bW = cV
	bX = 302
	goto h
b0:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto b8
	}
	lN = m.G17
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fS, lO)
	a = m.M
	if lP == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	fT = Fn9237(m, dV)
	a = m.M
	if fT == 0 {
		goto ay
	}
	G = fT
	goto av
b1:
	lT = m.Env.PyObject_GetAttr(m, c, fU)
	a = m.M
	aJ = lT
	goto b2
b3:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aK == 0 {
		b3 = 0
		dv = G
		dw = b3
		dx = b
		dy = b3
		dz = b3
		dA = d
		dB = aJ
		dC = 302
		dD = b3
		dE = b3
		goto an
	}
	lU = m.G25
	fW = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fW {
		goto b9
	}
	lV = m.G25
	*(*int32)(unsafe.Add(a, uint32(lV))) = fW + 1
b9:
	lW = m.G25
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = lW
	lX = m.G39
	fX = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < fX {
		goto ca
	}
	lY = m.G39
	*(*int32)(unsafe.Add(a, uint32(lY))) = fX + 1
ca:
	lZ = m.G39
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l5 = m.G22
	if l4 == l5 {
		goto cb
	}
	b4 = G
	f2 = b + 164
	bk = 0
	f3 = -2147483646
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	Q = Fn9244(m, b4, f2, f3)
	a = m.M
	if bk == 0 {
		goto K
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto K
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
K:
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto az
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
az:
	f8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f8 {
		goto aA
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f9
	if f9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aA:
	ga = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ga {
		goto aB
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gb
	if gb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aB:
	if Q != 0 {
		goto cd
	}
	bW = 0
	bX = 302
	goto h
cb:
	dW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fY {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fY + 1
ce:
	fZ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fZ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fZ + 1
cf:
	f0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f0 {
		goto aC
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f1
	if f1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	b4 = dW
	f2 = b + 160
	bk = dX
	f3 = 3
	goto cc
cd:
	l6 = m.G12
	if Q == l6 {
		goto aD
	}
	l7 = m.G11
	if Q == l7 {
		goto aD
	}
	l8 = m.G5
	if Q != l8 {
		goto cg
	}
aD:
	l9 = m.G12
	ge = base.B2i32(Q == l9)
ch:
	gf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aE:
	if ge != 0 {
		goto ci
	}
	cW = 0
	o = cW
	p = cW
	q = cW
	r = cW
cj:
	hk = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[267])))
	ec = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[268])))
	mR = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, ec, mR)
	a = m.M
	if cc == 0 {
		goto ck
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hl {
		C = cc
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hl + 1
	C = cc
aF:
	mV = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[269])))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if hp == 0 {
		goto cl
	}
	mX = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	au = mX
cm:
	ed = 307
	c8 = 0
	if au == c8 {
		ey = c8
		ez = o
		eA = C
		eB = p
		eC = q
		eD = ed
		eE = r
		goto L
	}
	hq = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[267])))
	ee = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[273])))
	m0 = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, mZ, ee, m0)
	a = m.M
	if cd == 0 {
		goto cn
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hr {
		bn = cd
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hr + 1
	bn = cd
aG:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m5 = m.G22
	if m4 == m5 {
		goto co
	}
	hy = b + 164
	ce = C
	bo = 0
	hz = -2147483646
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bo
	R = Fn9244(m, ce, hy, hz)
	a = m.M
	if bo == 0 {
		goto M
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hA {
		goto M
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hB
	if hB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
M:
	hC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hC {
		goto aH
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hD
	if hD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	hE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hE {
		goto aI
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hF
	if hF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hG {
		goto aJ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hH
	if hH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	bp = 0
	hI = 307
	if R == bp {
		V = o
		W = b
		X = p
		Y = q
		O = d
		Z = hI
		aa = r
		ab = bp
		goto a
	}
	m6 = m.G12
	if R == m6 {
		goto aK
	}
	m7 = m.G11
	if R == m7 {
		goto aK
	}
	m8 = m.G5
	if R != m8 {
		goto cq
	}
aK:
	m9 = m.G12
	hL = base.B2i32(R == m9)
cr:
	hM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hM {
		goto aL
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hN
	if hN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	if hL == 0 {
		goto aM
	}
	na = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[269])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if hP == 0 {
		goto cs
	}
	nc = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, c, hO)
	a = m.M
	aN = nc
ct:
	if aN == 0 {
		V = o
		W = b
		X = p
		Y = q
		O = d
		Z = hI
		aa = r
		ab = bp
		goto a
	}
	ne = m.G46
	hQ = m.Env.PyObject_IsSubclass(m, aN, ne)
	a = m.M
	if hQ != -1 {
		goto cu
	}
	aU = aN
	aV = o
	aW = b
	aX = p
	aY = q
	aZ = d
	a0 = 307
	a1 = r
	a2 = 0
	goto i
cg:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gc <= gd {
		ge = gd
		goto ch
	}
	ke = Q
	kf = 302
	kg = gc
	goto au
aN:
	bW = 0
	bX = 303
	goto h
aO:
	ay = j6
	az = j7
	aA = j8
	aB = j9
	aC = ka
	aD = kb
	aE = kc
	aF = kd
	aG = 0
	goto f
g:
	j6 = bu
	j7 = bA
	j8 = bv
	j9 = by
	ka = bz
	kb = bw
	kc = bx
	kd = bB
	goto aO
N:
	j4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < j4 {
		goto aP
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = j5
	if j5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	o1 = Fn9383(m)
	a = m.M
	if o1 != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eF
	o2 = m.G1
	o3 = m.G26
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.Env.PyErr_Format(m, o4, o2+41674, b+80)
	a = m.M
cv:
	bD = e
	bE = 0
	bF = bl
	bG = eH
	bH = 303
	bI = y
	bJ = 0
	bK = z
	bL = x
	bM = j
	goto H
aQ:
	V = o
	W = b
	X = p
	Y = q
	O = d
	Z = 307
	aa = r
	ab = 0
	goto a
L:
	j3 = 0
	ay = ey
	az = ez
	aA = eA
	aB = eB
	aC = eC
	aD = j3
	aE = eD
	aF = eE
	aG = j3
	goto f
ci:
	gh = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[267])))
	dY = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[274])))
	mb = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, ma, dY, mb)
	a = m.M
	if b5 == 0 {
		goto cw
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gi {
		w = b5
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gi + 1
	w = b5
aR:
	gl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mf = m.G37
	if gl == mf {
		goto cx
	}
	mg = m.G32
	if gl != mg {
		goto cy
	}
cx:
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if gm <= 1073741823 {
		goto cz
	}
	e = w
	c1 = 0
	b6 = 0
O:
	c2 = 0
	x = c2
	y = c2
	z = c2
	j = c2
	at = c1
aS:
	if b6 != 0 {
		goto cA
	}
	mj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mk = m.G37
	gt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mj != mk {
		goto cB
	}
	if gt <= at {
		goto r
	}
	ml = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(ml+at<<2)))
	gu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if gu < 1073741824 {
		gw = gu
		d4 = d2
		goto aT
	}
	d5 = d2
aU:
	f = d5
	d6 = at + 1
cC:
	gB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mp = m.G32
	if gB == mp {
		goto cD
	}
	mq = m.G37
	if gB != mq {
		goto cE
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gC != 3 {
		b7 = gC
		goto aV
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gE {
		d7 = gD
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gE + 1
	mr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d7 = mr
cF:
	c4 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gF {
		gG = d7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = gF + 1
	ms = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gG = ms
cG:
	d8 = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if gH <= 1073741823 {
		eb = d8
		gP = c3
		gQ = c4
		gR = gH
		goto aW
	}
	b8 = d8
	b9 = c3
	ca = c4
aX:
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gS {
		H = b8
		I = b9
		J = ca
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gT
	if gT == 0 {
		g0 = b8
		g1 = f
		g2 = b9
		g3 = ca
		goto aY
	}
	H = b8
	I = b9
	J = ca
s:
	if y == 0 {
		goto P
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g4 {
		goto P
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g5
	if g5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if z == 0 {
		goto Q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g6 {
		goto Q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g7
	if g7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if x == 0 {
		goto R
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto R
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	mG = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[271])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if hb == 0 {
		goto cH
	}
	mI = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, c, ha)
	a = m.M
	aL = mI
cI:
	hc = 0
	if aL != 0 {
		goto cJ
	}
	aj = e
	ak = H
	al = b
	am = I
	an = J
	ao = d
	ap = 304
	aq = j
	ar = hc
	goto b
cw:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto cK
	}
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, gj, md)
	a = m.M
	if me == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	gk = Fn9237(m, dY)
	a = m.M
	if gk == 0 {
		goto aN
	}
	w = gk
	goto aR
aZ:
	if 1073741823 < d1 {
		e = cY
		c1 = cZ
		b6 = c0
		goto O
	}
	gs = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		e = cY
		c1 = cZ
		b6 = c0
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = cY
	c1 = cZ
	b6 = c0
	goto O
cy:
	gq = 303
	dZ = 0
	cX = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if cX == dZ {
		eW = w
		eX = dZ
		eY = gq
		goto y
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(mh)+112))
	if gr != 0 {
		goto cL
	}
	d0 = 0
	ey = cX
	ez = d0
	eA = w
	eB = dZ
	eC = d0
	eD = gq
	eE = d0
	goto L
cz:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = gn
	gp = 0
	cY = w
	d1 = gn
	cZ = gp
	c0 = gp
	goto aZ
cL:
	mi = *(*int32)(unsafe.Add(a, uint32(w)))
	cY = cX
	d1 = mi
	cZ = -1
	c0 = gr
	goto aZ
cM:
	aj = e
	ak = H
	al = b
	am = I
	an = J
	ao = d
	ap = 306
	aq = aM
	ar = hj
	goto b
r:
	gz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gz {
		goto a0
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gA
	if gA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	o = x
	p = y
	q = z
	r = j
	goto cj
cA:
	gx = m.T0[b6].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if gx != 0 {
		f = gx
		d6 = at
		goto cC
	}
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy == 0 {
		goto r
	}
	mm = m.G27
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = Fn9259(m, gy, mn)
	a = m.M
	if mo != 0 {
		goto cN
	}
	aU = e
	aV = x
	aW = b
	aX = y
	aY = z
	aZ = d
	a0 = 303
	a1 = j
	a2 = 0
	goto i
aT:
	*(*int32)(unsafe.Add(a, uint32(d4))) = gw + 1
	d5 = d4
	goto aU
cB:
	if gt <= at {
		goto r
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e+16+at<<2)))
	gv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gv {
		d5 = d3
		goto aU
	}
	gw = gv
	d4 = d3
	goto aT
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
aY:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	H = g0
	I = g2
	J = g3
	goto s
cO:
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gU {
		goto a1
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gV
	if gV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a1:
	mA = m.G1
	gW = 0
	mB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(mB)+112))
	bl = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bl != 0 {
		goto cP
	}
	eF = mA + 21106
	eG = 0
	eH = gW
	goto N
a2:
	bu = e
	bv = f
	bw = 0
	bx = 303
	by = y
	bz = z
	bA = x
	bB = j
	goto g
cE:
	A = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if A != 0 {
		goto cO
	}
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(eb))) = gR + 1
	b8 = eb
	b9 = gP
	ca = gQ
	goto aX
cQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gM {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = gM + 1
cR:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gN {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gN + 1
cS:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741824 <= gO {
		b8 = ea
		b9 = c5
		ca = c6
		goto aX
	}
	eb = ea
	gP = c5
	gQ = c6
	gR = gO
	goto aW
aV:
	if b7 < 4 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mt = m.G1
	mu = m.G26
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, mt+104471, b+48)
	a = m.M
	goto a2
cD:
	gI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gI == 3 {
		goto cQ
	}
	b7 = gI
	goto aV
cT:
	d9 = 0
	gJ = 303
	if b7 < d9 {
		bu = e
		bv = f
		bw = d9
		bx = gJ
		by = y
		bz = z
		bA = x
		bB = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	gK = m.G1
	if b7 == 1 {
		goto cU
	}
	gL = 21106
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gK + gL
	mx = m.G26
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, gK+41674, b+64)
	a = m.M
	bu = e
	bv = f
	bw = d9
	bx = gJ
	by = y
	bz = z
	bA = x
	bB = j
	goto g
cU:
	gL = 104795
	goto cV
cP:
	mC = m.G1
	bm = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bm == 0 {
		eF = mC + 104795
		eG = 1
		eH = gW
		goto N
	}
	mD = m.G1
	cb = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cb == 0 {
		eF = mD + 21106
		eG = 2
		eH = bm
		goto N
	}
	gX = 0
	mE = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mF = Fn9381(m, mE, 3)
	a = m.M
	if !(gX <= mF) {
		eL = e
		cv = cb
		eM = gX
		eN = bl
		eO = bm
		eP = 303
		eQ = y
		eR = A
		eS = z
		eT = x
		eU = j
		goto I
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gY {
		H = cb
		I = bl
		J = bm
		goto s
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gZ
	if gZ != 0 {
		H = cb
		I = bl
		J = bm
		goto s
	}
	g0 = cb
	g1 = A
	g2 = bl
	g3 = bm
	goto aY
cH:
	mJ = m.Env.PyObject_GetAttr(m, c, ha)
	a = m.M
	aL = mJ
	goto cI
cJ:
	mK = m.Env.PyObject_GetOptionalAttr(m, aL, I, b+160)
	a = m.M
	if mK != 0 {
		goto cW
	}
	mL = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < hd {
		goto cX
	}
	mM = m.G5
	*(*int32)(unsafe.Add(a, uint32(mM))) = hd + 1
cX:
	mN = m.G5
	aM = mN
cY:
	hf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hf {
		goto a3
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hg
	if hg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	if j == 0 {
		goto S
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto S
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	mO = m.Env.PyObject_IsInstance(m, aM, J)
	a = m.M
	switch mO + 1 {
	case 0:
		aj = e
		ak = H
		al = b
		am = I
		an = J
		ao = d
		ap = 305
		aq = aM
		ar = hc
		goto b
	case 1:
		x = H
		y = I
		z = J
		j = aM
		at = d6
		goto aS
	default:
	}
	hj = 0
	mP = m.Env.PyDict_SetItem(m, d, H, aM)
	a = m.M
	if hj <= mP {
		x = H
		y = I
		z = J
		j = aM
		at = d6
		goto aS
	}
	goto cM
cW:
	he = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if he != 0 {
		aM = he
		goto cY
	}
	j6 = e
	j7 = H
	j8 = aL
	j9 = I
	ka = J
	kb = 0
	kc = 304
	kd = j
	goto aO
ck:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto cZ
	}
	mS = m.G17
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, hm, mT)
	a = m.M
	if mU == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	hn = Fn9237(m, ec)
	a = m.M
	if hn == 0 {
		goto aQ
	}
	C = hn
	goto aF
cl:
	mY = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	au = mY
	goto cm
cn:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto a4
	}
	m1 = m.G17
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.Env.PyErr_GivenExceptionMatches(m, hs, m2)
	a = m.M
	if m3 != 0 {
		goto c0
	}
	ay = c8
	az = o
	aA = C
	aB = p
	aC = q
	aD = au
	aE = ed
	aF = r
	aG = 0
	goto f
a4:
	ht = Fn9237(m, ee)
	a = m.M
	if ht != 0 {
		bn = ht
		goto aG
	}
	ay = c8
	az = o
	aA = C
	aB = p
	aC = q
	aD = au
	aE = ed
	aF = r
	aG = 0
	goto f
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
co:
	ef = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hu {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hu + 1
c1:
	hv = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hv + 1
c2:
	hw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a5:
	hy = b + 160
	ce = ef
	bo = eg
	hz = 3
	goto cp
cq:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hJ <= hK {
		hL = hK
		goto cr
	}
	aj = R
	ak = o
	al = b
	am = p
	an = q
	ao = d
	ap = 307
	aq = r
	ar = hJ
	goto b
t:
	eZ = dp
	e0 = dl
	e1 = dn
	e2 = do
	e3 = 0
	e4 = dm
	e5 = dq
	goto G
u:
	nX = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[271])))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iX == 0 {
		goto c3
	}
	nZ = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, c, iW)
	a = m.M
	bs = nZ
c4:
	iY = 312
	if bs == 0 {
		aw = iY
		ax = bp
		goto c
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a6:
	n1 = m.G5
	if bs == n1 {
		goto m
	}
	n2 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[271])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if i2 == 0 {
		goto c5
	}
	n4 = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, c, i1)
	a = m.M
	ae = n4
c6:
	if ae == 0 {
		aw = iY
		ax = bp
		goto c
	}
	n6 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[275])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if i4 == 0 {
		goto c7
	}
	n8 = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, ae, i3)
	a = m.M
	K = n8
c8:
	if K != 0 {
		goto c9
	}
	dl = ae
	dm = 312
	dn = s
	do = t
	dp = u
	dq = v
	goto t
aM:
	s = p
	t = q
	u = o
	v = r
	goto u
cs:
	nd = m.Env.PyObject_GetAttr(m, c, hO)
	a = m.M
	aN = nd
	goto ct
cu:
	hR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a7:
	if hQ != 0 {
		goto aM
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[276])))
	D = Fn9222(m, ng)
	a = m.M
	if D == 0 {
		V = o
		W = b
		X = p
		Y = q
		O = d
		Z = 308
		aa = r
		ab = 0
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nh = m.G37
	if hT == nh {
		goto da
	}
	ni = m.G32
	if hT != ni {
		goto db
	}
da:
	hU = *(*int32)(unsafe.Add(a, uint32(D)))
	if hU <= 1073741823 {
		goto dc
	}
	g = D
	dd = 0
	cf = 0
T:
	k = o
	l = p
	n = q
	i = r
	av = dd
a8:
	if cf != 0 {
		goto dd
	}
	nl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nm = m.G37
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nl != nm {
		goto de
	}
	if hZ <= av {
		goto v
	}
	nn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(nn+av<<2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if h0 < 1073741824 {
		ek = ei
		h2 = h0
		goto a9
	}
	el = ei
ba:
	h = el
	em = av + 1
df:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nr = m.G32
	if h7 == nr {
		goto dg
	}
	ns = m.G37
	if h7 != ns {
		goto dh
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h8 != 3 {
		cg = h8
		goto bb
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	de = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ia {
		en = h9
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ia + 1
	nt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	en = nt
di:
	df = *(*int32)(unsafe.Add(a, uint32(en)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ib {
		ic = en
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ib + 1
	nu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ic = nu
dj:
	eo = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	id = *(*int32)(unsafe.Add(a, uint32(eo)))
	if id <= 1073741823 {
		er = eo
		im = de
		in = df
		io = id
		goto bc
	}
	ch = eo
	ci = de
	cj = df
bd:
	ip = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ip {
		S = ch
		T = ci
		U = cj
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iq
	if iq == 0 {
		ix = h
		iy = ch
		iz = ci
		iA = cj
		goto be
	}
	S = ch
	T = ci
	U = cj
w:
	if l == 0 {
		goto U
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iB {
		goto U
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iC
	if iC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	iD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iD {
		goto V
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iE
	if iE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if k == 0 {
		goto W
	}
	iF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iF {
		goto W
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iG
	if iG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	nI = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[271])))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if iI == 0 {
		goto dk
	}
	nK = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, c, iH)
	a = m.M
	aO = nK
dl:
	iJ = 0
	if aO != 0 {
		goto dm
	}
	iM = 0
dn:
	bN = iM
	bO = S
	bP = g
	bQ = T
	bR = U
	bS = 0
	bT = 309
	bU = i
	bV = iJ
	goto j
bf:
	if 1073741823 < eh {
		g = da
		dd = db
		cf = dc
		goto T
	}
	hY = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hY
	if hY != 0 {
		g = da
		dd = db
		cf = dc
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = da
	dd = db
	cf = dc
	goto T
db:
	c9 = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if c9 != 0 {
		goto do
	}
	aU = D
	aV = o
	aW = b
	aX = p
	aY = q
	aZ = d
	a0 = 308
	a1 = r
	a2 = 0
	goto i
dc:
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = hV
	hW = 0
	da = D
	eh = hV
	db = hW
	dc = hW
	goto bf
do:
	nj = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nj)+112))
	if hX == 0 {
		ey = D
		ez = o
		eA = c9
		eB = p
		eC = q
		eD = 308
		eE = r
		goto L
	}
	nk = *(*int32)(unsafe.Add(a, uint32(D)))
	da = c9
	eh = nk
	db = -1
	dc = hX
	goto bf
X:
	iU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iU {
		goto bg
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iV
	if iV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	nS = Fn9383(m)
	a = m.M
	if nS != 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	nT = m.G1
	nU = m.G26
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, nT+41674, b+32)
	a = m.M
dp:
	bD = 0
	bE = g
	bF = bq
	bG = et
	bH = 308
	bI = l
	bJ = 0
	bK = n
	bL = k
	bM = i
	goto H
dq:
	iT = 0
	bN = iT
	bO = S
	bP = g
	bQ = T
	bR = U
	bS = iT
	bT = 311
	bU = aP
	bV = iS
	goto j
v:
	h5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h5 {
		s = l
		t = n
		u = k
		v = i
		goto u
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h6
	if h6 != 0 {
		s = l
		t = n
		u = k
		v = i
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = l
	t = n
	u = k
	v = i
	goto u
dd:
	h3 = m.T0[cf].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if h3 != 0 {
		h = h3
		em = av
		goto df
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto v
	}
	no = m.G27
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = Fn9259(m, h4, np)
	a = m.M
	if nq != 0 {
		goto dr
	}
	dl = g
	dm = 308
	dn = l
	do = n
	dp = k
	dq = i
	goto t
a9:
	*(*int32)(unsafe.Add(a, uint32(ek))) = h2 + 1
	el = ek
	goto ba
de:
	if hZ <= av {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g+16+av<<2)))
	h1 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < h1 {
		el = ej
		goto ba
	}
	ek = ej
	h2 = h1
	goto a9
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
be:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	S = iy
	T = iz
	U = iA
	goto w
ds:
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ir {
		goto bh
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = is
	if is != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	bq = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bq != 0 {
		goto dt
	}
	it = 0
	es = nC + 21106
	et = it
	eu = it
	goto X
bi:
	bu = h
	bv = g
	bw = 0
	bx = 308
	by = l
	bz = n
	bA = k
	bB = i
	goto g
dh:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if B != 0 {
		goto ds
	}
	goto bi
bc:
	*(*int32)(unsafe.Add(a, uint32(er))) = io + 1
	ch = er
	ci = im
	cj = in
	goto bd
du:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ij {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = ij + 1
dv:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ik {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik + 1
dw:
	eq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	il = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741824 <= il {
		ch = eq
		ci = dg
		cj = dh
		goto bd
	}
	er = eq
	im = dg
	in = dh
	io = il
	goto bc
bb:
	if cg < 4 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	nv = m.G1
	nw = m.G26
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_Format(m, nx, nv+104471, b)
	a = m.M
	goto bi
dg:
	ie = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ie == 3 {
		goto du
	}
	cg = ie
	goto bb
dx:
	ep = 0
	ig = 308
	if cg < ep {
		bu = h
		bv = g
		bw = ep
		bx = ig
		by = l
		bz = n
		bA = k
		bB = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	ih = m.G1
	if cg == 1 {
		goto dy
	}
	ii = 21106
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ih + ii
	nz = m.G26
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ih+41674, b+16)
	a = m.M
	bu = h
	bv = g
	bw = ep
	bx = ig
	by = l
	bz = n
	bA = k
	bB = i
	goto g
dy:
	ii = 104795
	goto dz
dt:
	nE = m.G1
	br = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if br == 0 {
		es = nE + 104795
		et = 0
		eu = 1
		goto X
	}
	nF = m.G1
	ck = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if ck == 0 {
		es = nF + 21106
		et = br
		eu = 2
		goto X
	}
	iu = 0
	nG = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	nH = Fn9381(m, nG, 3)
	a = m.M
	if !(iu <= nH) {
		eL = iu
		cv = ck
		eM = g
		eN = bq
		eO = br
		eP = 308
		eQ = l
		eR = B
		eS = n
		eT = k
		eU = i
		goto I
	}
	iv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iv {
		S = ck
		T = bq
		U = br
		goto w
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iw
	if iw != 0 {
		S = ck
		T = bq
		U = br
		goto w
	}
	ix = B
	iy = ck
	iz = bq
	iA = br
	goto be
dk:
	nL = m.Env.PyObject_GetAttr(m, c, iH)
	a = m.M
	aO = nL
	goto dl
bj:
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bk:
	if i == 0 {
		goto Y
	}
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto Y
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iQ
	if iQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	iR = 0
	nQ = m.Env.PyObject_IsInstance(m, aP, U)
	a = m.M
	switch nQ + 1 {
	case 0:
		bN = iR
		bO = S
		bP = g
		bQ = T
		bR = U
		bS = iR
		bT = 310
		bU = aP
		bV = iJ
		goto j
	case 1:
		k = S
		l = T
		n = U
		i = aP
		av = em
		goto a8
	default:
	}
	iS = 0
	nR = m.Env.PyDict_SetItem(m, d, S, aP)
	a = m.M
	if iS <= nR {
		k = S
		l = T
		n = U
		i = aP
		av = em
		goto a8
	}
	goto dq
dm:
	nM = m.Env.PyObject_GetOptionalAttr(m, aO, T, b+160)
	a = m.M
	if nM != 0 {
		goto dA
	}
	nN = m.G5
	iK = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < iK {
		goto dB
	}
	nO = m.G5
	*(*int32)(unsafe.Add(a, uint32(nO))) = iK + 1
dB:
	nP = m.G5
	aP = nP
	goto bj
dA:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if iL != 0 {
		aP = iL
		goto bj
	}
	iM = aO
	goto dn
c3:
	n0 = m.Env.PyObject_GetAttr(m, c, iW)
	a = m.M
	bs = n0
	goto c4
c:
	V = u
	W = b
	X = s
	Y = t
	O = d
	Z = aw
	aa = v
	ab = ax
	goto a
m:
	ol = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[271])))
	om = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if ji == 0 {
		goto dC
	}
	on = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, c, jh)
	a = m.M
	af = on
dD:
	if af != 0 {
		goto dE
	}
	aw = 314
	ax = bp
	goto c
c5:
	n5 = m.Env.PyObject_GetAttr(m, c, i1)
	a = m.M
	ae = n5
	goto c6
c7:
	n9 = m.Env.PyObject_GetAttr(m, ae, i3)
	a = m.M
	K = n9
	goto c8
c9:
	i5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bl:
	oa = m.G12
	if K == oa {
		goto bm
	}
	ob = m.G11
	if K == ob {
		goto bm
	}
	oc = m.G5
	if K != oc {
		goto dF
	}
bm:
	od = m.G12
	i9 = base.B2i32(K == od)
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	if i9 == 0 {
		goto m
	}
	oe = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[277])))
	of = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if jd == 0 {
		goto dH
	}
	og = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, c, jc)
	a = m.M
	aQ = og
dI:
	if aQ != 0 {
		goto dJ
	}
	aw = 313
	ax = 0
	goto c
dF:
	i7 = 0
	i8 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if i7 <= i8 {
		i9 = i8
		goto dG
	}
	co = K
	cp = i7
	cq = 312
	cr = s
	cs = t
	ct = u
	cu = v
	goto l
dH:
	oh = m.Env.PyObject_GetAttr(m, c, jc)
	a = m.M
	aQ = oh
	goto dI
dJ:
	je = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[275])))
	ok = m.Env.PyDict_SetItem(m, d, oj, aQ)
	a = m.M
	if !(je <= ok) {
		co = aQ
		cp = je
		cq = 313
		cr = s
		cs = t
		ct = u
		cu = v
		goto l
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jf {
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jg
	if jg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto m
dC:
	oo = m.Env.PyObject_GetAttr(m, c, jh)
	a = m.M
	af = oo
	goto dD
dE:
	op = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[272])))
	oq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if jk == 0 {
		goto dK
	}
	or = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, af, jj)
	a = m.M
	L = or
dL:
	if L != 0 {
		goto dM
	}
	co = af
	cp = 0
	cq = 314
	cr = s
	cs = t
	ct = u
	cu = v
	goto l
dK:
	os = m.Env.PyObject_GetAttr(m, af, jj)
	a = m.M
	L = os
	goto dL
dM:
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto bo
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	ot = m.G12
	if L == ot {
		goto bp
	}
	ou = m.G11
	if L == ou {
		goto bp
	}
	ov = m.G5
	if L != ov {
		goto dN
	}
bp:
	ow = m.G12
	jq = base.B2i32(L == ow)
dO:
	jr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jr {
		goto bq
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = js
	if js != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bq:
	if jq == 0 {
		goto x
	}
	ox = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[271])))
	oy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if ju == 0 {
		goto dP
	}
	oz = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, c, jt)
	a = m.M
	ag = oz
dQ:
	if ag != 0 {
		goto dR
	}
	aw = 315
	ax = 0
	goto c
dN:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if jn <= jo {
		jq = jo
		goto dO
	}
	jp = 0
	cw = jp
	cx = L
	cy = jp
	cz = 314
	cA = s
	cB = jn
	cC = t
	cD = u
	cE = v
	goto k
x:
	oG = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[278])))
	oH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if jE == 0 {
		goto dS
	}
	oI = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, c, jD)
	a = m.M
	aS = oI
dT:
	if aS != 0 {
		goto dU
	}
	aw = 316
	ax = 0
	goto c
dP:
	oA = m.Env.PyObject_GetAttr(m, c, jt)
	a = m.M
	ag = oA
	goto dQ
dR:
	oB = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[272])))
	oC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if jw == 0 {
		goto dV
	}
	oD = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, ag, jv)
	a = m.M
	aR = oD
dW:
	if aR != 0 {
		goto dX
	}
	dl = ag
	dm = 315
	dn = s
	do = t
	dp = u
	dq = v
	goto t
dV:
	oE = m.Env.PyObject_GetAttr(m, ag, jv)
	a = m.M
	aR = oE
	goto dW
dX:
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto br
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
br:
	oF = m.G1
	dj = Fn9382(m, oF+879296, d, aR)
	a = m.M
	if dj == 0 {
		co = aR
		cp = 0
		cq = 315
		cr = s
		cs = t
		ct = u
		cu = v
		goto l
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jz {
		goto bs
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jA
	if jA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	jB = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jB {
		goto x
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jC
	if jC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto x
dS:
	oJ = m.Env.PyObject_GetAttr(m, c, jD)
	a = m.M
	aS = oJ
	goto dT
dU:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[279])))
	oM = m.Env.PyObject_GetOptionalAttr(m, aS, oL, b+160)
	a = m.M
	if oM != 0 {
		goto dY
	}
	oN = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < jF {
		goto dZ
	}
	oO = m.G5
	*(*int32)(unsafe.Add(a, uint32(oO))) = jF + 1
dZ:
	oP = m.G5
	N = oP
d0:
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto bt
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jI
	if jI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bt:
	oQ = m.G12
	if N == oQ {
		goto bu
	}
	oR = m.G11
	if N == oR {
		goto bu
	}
	oS = m.G5
	if N != oS {
		goto d1
	}
bu:
	oT = m.G12
	jK = base.B2i32(N == oT)
d2:
	if jK == 0 {
		goto Z
	}
	jL = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[267])))
	ev = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[280])))
	oV = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, oU, ev, oV)
	a = m.M
	if cl == 0 {
		goto d3
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jM {
		ah = cl
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jM + 1
	ah = cl
bv:
	oZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	o0 = m.G22
	if oZ == o0 {
		goto d4
	}
	jT = b + 160 | 4
	bt = 0
	cm = ah
	jU = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	dk = Fn9244(m, cm, jT, jU)
	a = m.M
	if bt == 0 {
		goto aa
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jV {
		goto aa
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jW
	if jW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aa:
	jX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jX {
		goto bw
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY
	if jY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bw:
	if dk == 0 {
		goto ab
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jZ {
		goto Z
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = j0
	if j0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Z:
	j1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if j1 <= 1073741823 {
		goto d6
	}
	bb = u
	bc = d
	bd = b
	be = s
	bf = t
	bg = v
	bh = N
	goto A
dY:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jG != 0 {
		N = jG
		goto d0
	}
	dl = aS
	dm = 316
	dn = s
	do = t
	dp = u
	dq = v
	goto t
d1:
	jJ = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= jJ {
		jK = jJ
		goto d2
	}
	aw = 317
	ax = N
	goto c
ab:
	aw = 318
	ax = N
	goto c
d3:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto d7
	}
	oW = m.G17
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_GivenExceptionMatches(m, jN, oX)
	a = m.M
	if oY == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	jO = Fn9237(m, ev)
	a = m.M
	if jO == 0 {
		goto ab
	}
	ah = jO
	goto bv
d4:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jP {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jP + 1
d8:
	jQ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < jQ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = jQ + 1
d9:
	jR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jR {
		goto bx
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jS
	if jS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bx:
	jT = b + 160
	bt = ex
	cm = ew
	jU = 4
	goto d5
d6:
	j2 = j1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j2
	kw = j2
	kx = u
	ky = s
	kz = t
	kA = v
	kB = N
	goto ar
q:
	ku = *(*int32)(unsafe.Add(a, uint32(d)))
	if ku <= 1073741823 {
		goto ea
	}
	as = d
	ac = b
	goto e
bX:
	o9 = m.Env.PyObject_GetAttr(m, c, kk)
	a = m.M
	ai = o9
	goto bY
bZ:
	pa = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[272])))
	pb = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if kn == 0 {
		goto eb
	}
	pc = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, ai, km)
	a = m.M
	aT = pc
ec:
	if aT != 0 {
		goto ed
	}
	eW = ai
	eX = 0
	eY = 299
	goto y
eb:
	pd = m.Env.PyObject_GetAttr(m, ai, km)
	a = m.M
	aT = pd
	goto ec
ed:
	ko = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ko {
		goto by
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kp
	if kp != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	pe = m.G1
	dr = Fn9382(m, pe+879296, d, aT)
	a = m.M
	if dr == 0 {
		eI = aT
		eJ = 299
		eK = 0
		goto J
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kq {
		goto bz
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kr
	if kr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bz:
	ks = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ks {
		goto q
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kt
	if kt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto q
ea:
	kv = ku + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kv
	cn = 0
	kw = kv
	kx = cn
	ky = cn
	kz = cn
	kA = cn
	kB = cn
	goto ar
}
