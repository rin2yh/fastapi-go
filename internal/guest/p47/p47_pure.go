//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p46"
	"unsafe"
)

func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fD, b, fE, aq, bR, fF, fG, fH, fI, fJ, v, fK, aR, aS, fL, fM int32
	var bS, bT, bU, aT, bV, bW, fN, aU, bX, bY, bZ, b0, ar, aV, fO, fP int32
	var b1, fQ, fR, fS, h, b2, b3, fT, b4, fU, b5, fV, fW, aW, b6, L int32
	var as, at, aX, b7, b8, au, z, b9, aa, fX, fY, fZ, aY, ca, f0, f1 int32
	var cb, f2, aZ, cc, cd, f3, f4, ce, f5, a0, j, f6, cf, cg, f7, f8 int32
	var f9, ch, ci, ga, gb, cj, gc, ck, gd, cl, cm, cn, ge, gf, gg, co int32
	var cp, gh, gi, cq, gj, a1, N, cr, gk, gl, gm, gn, av, H, cs, a2 int32
	var a3, a4, gp, gq, ct, cu, cv, a5, cw, cx, gr, a6, cy, cz, cA, aw int32
	var ax, a7, gs, gt, cB, gu, gv, gw, t, ab, gx, cC, gy, cD, gz, gA int32
	var gB, gC, cE, gD, u, cF, gE, cG, gF, gG, a8, gH, w, gI, ac, d int32
	var cH, I, cI, cJ, gJ, cK, cL, cM, cN, gK, a9, cO, gL, O, cP, gM int32
	var gN, cQ, gO, cR, gP, cS, P, ay, az, ba, cT, cU, aA, A, cV, ad int32
	var gQ, gR, gS, bb, cW, gT, gU, cX, gV, bc, cY, cZ, gW, gX, c0, gY int32
	var bd, k, gZ, c1, c2, g0, g1, g2, c3, c4, g3, g4, c5, g5, c6, g6 int32
	var c7, c8, c9, g7, g8, g9, da, db, ha, hb, dc, hc, be, Q, l, dd int32
	var bf, de, df, hd, dg, dh, he, hf, di, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, dj, ae, dk, hs, bg, aB, af, ht, dl, dm, dn int32
	var hu, do, dp, dq, dr, hv, ag, J, hw, ds, dt, R, aC, aD, bh, du int32
	var dv, aE, B, dw, ah, hx, hy, hz, bi, dx, hA, hB, dy, hC, bj, dz int32
	var dA, hD, hE, dB, hF, bk, n, hG, dC, dD, hH, hI, hJ, dE, dF, hK int32
	var hL, dG, hM, dH, hN, dI, dJ, dK, hO, hP, hQ, dL, dM, hR, hS, dN int32
	var hT, bl, S, i, dO, dP, hU, hV, hW, c, C, hX, bm, g, dQ, dR int32
	var dS, hY, dT, dU, dV, dW, hZ, bn, dX, h0, T, dY, h1, h2, dZ, h3 int32
	var d0, h4, d1, U, aF, aG, bo, d2, d3, aH, D, d4, ai, h5, h6, h7 int32
	var bp, d5, h8, h9, d6, ia, bq, d7, d8, ib, ic, d9, id, br, o, ie int32
	var ea, eb, ig, ih, ii, ec, ed, ij, ik, ee, il, ef, im, eg, eh, ei int32
	var in, io, ip, ej, ek, iq, ir, el, is, bs, V, p, em, bt, en, eo int32
	var it, ep, eq, iu, iv, er, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, es, aj, et, iI, bu, aI, aJ, iJ, eu, ev, bv, iK, ew, ex int32
	var ey, bw, iL, ez, iM, bx, aK, W, eA, eB, X, aL, aM, by, eC, eD int32
	var aN, E, eE, ak, iN, iO, iP, bz, eF, iQ, iR, eG, iS, bA, eH, eI int32
	var iT, iU, eJ, iV, bB, q, iW, eK, eL, iX, iY, iZ, eM, eN, i0, i1 int32
	var eO, i2, eP, i3, eQ, eR, eS, i4, i5, i6, eT, eU, i7, i8, eV, i9 int32
	var bC, Y, r, eW, ja, jb, jc, bD, eX, jd, je, al, x, eY, eZ, am int32
	var aO, Z, e0, aP, aQ, bE, bF, e1, e2, bG, bH, bI, bJ, bK, e3, e4 int32
	var an, ao, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ap, ff, fg, fh int32
	var jf, jg, jh, ji, e, f, fi, fj, fk, jj, jk, jl, bL, bM, bN, bO int32
	var bP, jm, jn, fl, fm, jo, jp, fn, fo, fp, fq, fr, jq, jr, K, bQ int32
	var js, jt, fs, ju, ft, jv, jw, jx, jy, fu, fv, jz, jA, fw, fx, F int32
	var s, G, fy, fz, fA, fB, fC, y int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fJ, fW, gl, gB, hi, hl, ho, hr, iy, iB, iE, iH, jg, ji, jl, jn
	_, _, _, _ = jp, jr, jy, jA
	fD = m.G0
	b = fD - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1048576
	fE = m.G0
	aq = fE - 16
	m.G0 = aq
	bR = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if fF&8 != 0 {
		goto X
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fG
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = Fn4103(m, fI, 16944285, aq)
	a = m.M
	v = fH
Y:
	m.G0 = aq + 16
	if v != 0 {
		goto Z
	}
	y = -1
b:
	m.G0 = b + 144
	return y
Z:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if fK == 60 {
		goto aa
	}
	aR = 0
ab:
	aS = aR + 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(v+aR))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL<<2)+uint32(_consts[1]))))
	if fM&3 != 0 {
		aR = aS
		goto ab
	}
	if aS == 1 {
		goto k
	}
	bS = v + aS + -1
	bZ = bS
	b0 = bS
	ar = v
ac:
	aV = bZ - ar
	if -1 < aV {
		goto ad
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fP, 16907809)
	a = m.M
	h = fO
p:
	if h != 0 {
		goto ae
	}
k:
	b2 = -1
	b3 = 0
	fT = *(*int32)(unsafe.Add(a, _consts[3]))
	b4 = *(*int32)(unsafe.Add(a, uint32(fT+88)))
	if b4 == b3 {
		b5 = b3
		goto af
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b5 = fU
af:
	if b5 != 0 {
		y = b2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	fV = *(*int32)(unsafe.Add(a, _consts[4]))
	fW = Fn4103(m, fV, 16982192, b)
	a = m.M
	y = b2
	goto b
X:
	v = l1 + 16
	goto Y
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	b6 = b + 120
	L = b + 140
	as = b + 136
	at = b + 132
	aX = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch b7 + -43 {
	case 0, 2:
		goto ag
	default:
		au = 1
		z = aX
	}
ah:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	aa = -1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX<<2)+uint32(_consts[1]))))
	if fY&4 == b9 {
		N = aa
		goto e
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aY = fZ + -48
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	ca = z + 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0<<2)+uint32(_consts[1]))))
	if f1&4 == 0 {
		a0 = aY
		j = ca
		goto u
	}
	cb = aY * 10
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	aZ = cb + f2 + -48
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ
	cc = 2
	cd = z + cc
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3<<(uint(cc)%32))+uint32(_consts[1]))))
	if f4&4 == 0 {
		a0 = aZ
		j = cd
		goto u
	}
	ce = aZ * 10
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	a0 = ce + f5 + -48
	j = z + 3
u:
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 * au
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f6 == 58 {
		goto ai
	}
	a1 = j
v:
	*(*int32)(unsafe.Add(a, uint32(b6))) = a1
	N = 0
e:
	if N != 0 {
		goto aj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4294967246 < uint32(cr+-25) {
		goto ak
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	gk = *(*int32)(unsafe.Add(a, _consts[4]))
	gl = Fn4103(m, gk, 16982142, b+16)
	a = m.M
	fw = aW
al:
	fx = 0
	F = fw
	s = fx
	G = fx
c:
	fy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fy {
		goto w
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fz
	if fz != 0 {
		goto w
	}
	Fn2144(m, h)
	a = m.M
w:
	if s == 0 {
		goto l
	}
	if s == 20198636 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	if fB != 0 {
		goto l
	}
	Fn2144(m, s)
	a = m.M
l:
	if F == 0 {
		goto am
	}
	Fn2365(m, F)
	a = m.M
am:
	fC = -1
	if G == 0 {
		y = fC
		goto b
	}
	Fn2365(m, G)
	a = m.M
	y = fC
	goto b
aa:
	bT = v + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU == 62 {
		goto k
	}
	aT = 0
	bV = bU
an:
	bW = bV & 255
	fN = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[1])))
	if fN&7 != 0 {
		goto x
	}
	switch bW + -43 {
	case 0, 2:
		goto x
	default:
		goto k
	}
ao:
	if aU == 0 {
		goto k
	}
	bY = v + aU
	bZ = bY + 1
	b0 = bY + 2
	ar = bT
	goto ac
x:
	aU = aT + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(v+aT+2))))
	if bX != 62 {
		aT = aU
		bV = bX
		goto an
	}
	goto ao
ad:
	if ar != 0 {
		b1 = 0
		fQ = Fn3050(m, ar, aV, 1, b1, b1)
		a = m.M
		h = fQ
		goto p
	}
	if aV == 0 {
		h = 20275416
		goto p
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fS, 16907861)
	a = m.M
	h = fR
	goto p
ak:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	av = gm*-60 + cr*-3600 - gn
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cs != 0 {
		goto ap
	}
	a2 = 0
	al = 1048576
	x = a2
	eY = a2
	eZ = a2
aq:
	am = Fn5922(m, l0, av)
	a = m.M
	if am == 0 {
		goto f
	}
	aO = 0
	Z = Fn5922(m, l0, aO)
	a = m.M
	if Z == aO {
		an = aO
		ao = aO
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e0 + 1
ar:
	if x != 0 {
		goto as
	}
	aP = 0
	bG = aP
	bH = aP
	bI = aP
	bJ = aP
	bK = 1
z:
	e3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+45)) = uint16(e3)
	*(*uint8)(unsafe.Add(a, uint32(l2)+44)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = eY
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = eZ
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bI
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = bH
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*uint8)(unsafe.Add(a, uint32(l2)+47)) = uint8(e3)
f:
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto A
	}
	Fn2144(m, h)
	a = m.M
A:
	ap = 0
	if x == ap {
		y = ap
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		y = ap
		goto b
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		y = ap
		goto b
	}
	Fn2144(m, x)
	a = m.M
	y = ap
	goto b
ag:
	if b7 == 45 {
		goto at
	}
	b8 = 1
au:
	au = b8
	z = aX + 1
	goto ah
at:
	b8 = -1
	goto au
ai:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = cf
	cg = j + 1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7<<2)+uint32(_consts[1]))))
	if f8&4 == cf {
		N = aa
		goto e
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	ch = f9 + -48
	*(*int32)(unsafe.Add(a, uint32(as))) = ch
	ci = 2
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(j+ci))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga<<(uint(ci)%32))+uint32(_consts[1]))))
	if gb&4 == 0 {
		N = aa
		goto e
	}
	cj = ch * 10
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	gc = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(as))) = (cj + gc + -48) * au
	ck = j + 3
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gd != 58 {
		a1 = ck
		goto v
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	cm = 4
	cn = j + cm
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge<<2)+uint32(_consts[1]))))
	if gf&cm == cl {
		N = aa
		goto e
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	co = gg + -48
	*(*int32)(unsafe.Add(a, uint32(at))) = co
	cp = j + 5
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh<<2)+uint32(_consts[1]))))
	if gi&4 == 0 {
		N = aa
		goto e
	}
	cq = co * 10
	*(*int32)(unsafe.Add(a, uint32(at))) = cq
	gj = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	*(*int32)(unsafe.Add(a, uint32(at))) = (cq + gj + -48) * au
	a1 = j + 6
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	jz = *(*int32)(unsafe.Add(a, _consts[4]))
	jA = Fn4103(m, jz, 16983479, b+96)
	a = m.M
	F = fu
	s = t
	G = 0
	goto c
d:
	bQ = 0
	js = *(*int32)(unsafe.Add(a, _consts[5]))
	jt = *(*int32)(unsafe.Add(a, _consts[3]))
	fs = *(*int32)(unsafe.Add(a, uint32(jt+88)))
	if fs == bQ {
		ft = bQ
		goto av
	}
	ju = *(*int32)(unsafe.Add(a, uint32(fs+4)))
	ft = ju
av:
	jv = Fn4118(m, ft, js)
	a = m.M
	if jv != 0 {
		F = K
		s = t
		G = bQ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[4]))
	jy = Fn4103(m, jx, 16983521, b+48)
	a = m.M
	F = K
	s = t
	G = jw
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fr
	jq = *(*int32)(unsafe.Add(a, _consts[3]))
	jr = Fn1132(m, jq)
	a = m.M
	K = fq
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	Fn2365(m, fo)
	a = m.M
	K = fn
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	jo = *(*int32)(unsafe.Add(a, _consts[3]))
	jp = Fn1132(m, jo)
	a = m.M
	K = fl
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	jn = Fn4103(m, jm, 16958567, b+64)
	a = m.M
	Fn2365(m, bM)
	a = m.M
	K = bL
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk
	jj = 0
	jk = *(*int32)(unsafe.Add(a, _consts[4]))
	jl = Fn4103(m, jk, 16967488, jj)
	a = m.M
	Fn2365(m, fj)
	a = m.M
	K = fi
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	K = e
	goto d
G:
	bL = c
	bM = r
	bN = g
	bO = aJ
	bP = W
	goto q
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	jh = *(*int32)(unsafe.Add(a, _consts[4]))
	ji = Fn4103(m, jh, 16983564, b+80)
	a = m.M
	F = c
	s = t
	G = bD
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	fh = 0
	jf = *(*int32)(unsafe.Add(a, _consts[4]))
	jg = Fn4103(m, jf, 16982117, b+112)
	a = m.M
	F = fh
	s = t
	G = fh
	goto c
ap:
	if cs == 60 {
		goto ay
	}
	a3 = 0
az:
	a4 = a3 + 1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(H+a3))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp<<2)+uint32(_consts[1]))))
	if gq&3 != 0 {
		a3 = a4
		goto az
	}
	if a4 == 1 {
		goto m
	}
	ct = H + a4 + -1
	cA = ct
	aw = ct
	ax = H
aA:
	a7 = cA - ax
	if -1 < a7 {
		goto aB
	}
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, gt, 16907809)
	a = m.M
	t = gs
r:
	if t != 0 {
		goto aC
	}
m:
	ab = 0
	gx = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = *(*int32)(unsafe.Add(a, uint32(gx+88)))
	if cC == ab {
		cD = ab
		goto aD
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	cD = gy
aD:
	if cD != 0 {
		F = ab
		s = ab
		G = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[4]))
	gB = Fn4103(m, gA, 16982167, b+32)
	a = m.M
	fw = gz
	goto al
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gC != 44 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av + 3600
	w = aw
aF:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if gI == 44 {
		goto aG
	}
	fu = 0
	fv = w
	goto B
ay:
	cu = H + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if cv == 62 {
		goto m
	}
	a5 = 0
	cw = cv
aH:
	cx = cw & 255
	gr = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[1])))
	if gr&7 != 0 {
		goto H
	}
	switch cx + -43 {
	case 0, 2:
		goto H
	default:
		goto m
	}
aI:
	if a6 == 0 {
		goto m
	}
	cz = H + a6
	cA = cz + 1
	aw = cz + 2
	ax = cu
	goto aA
H:
	a6 = a5 + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(H+a5+2))))
	if cy != 62 {
		a5 = a6
		cw = cy
		goto aH
	}
	goto aI
aB:
	if ax != 0 {
		cB = 0
		gu = Fn3050(m, ax, a7, 1, cB, cB)
		a = m.M
		t = gu
		goto r
	}
	if a7 == 0 {
		t = 20275416
		goto r
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, gw, 16907861)
	a = m.M
	t = gv
	goto r
aE:
	cE = 0
	gD = m.G0
	u = gD - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cE
	cF = -1
	gE = Fn5923(m, b+120, u+12, u+8, u+4)
	a = m.M
	if gE != 0 {
		a8 = cF
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(cG+-25) < 4294967247 {
		a8 = cF
		goto I
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b+124))) = gF*-60 + cG*-3600 - gG
	a8 = 0
I:
	m.G0 = u + 16
	if a8 != 0 {
		goto ax
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = gH
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	d = w + 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch cH + -74 {
	case 0:
		goto aJ
	default:
		bg = cH
		aB = d
		af = ac
	case 3:
		goto aK
	}
aL:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(bg&255<<2)+uint32(_consts[1]))))
	if ht&4 == 0 {
		e = ac
		f = d
		goto a
	}
	dl = base.I32_extend8_s(bg) + -48
	dm = aB + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(dn<<2)+uint32(_consts[1]))))
	if hu&4 == 0 {
		ag = dm
		J = dl
		goto J
	}
	do = dl*10 + base.I32_extend8_s(dn) + -48
	dp = 2
	dq = aB + dp
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dr<<(uint(dp)%32))+uint32(_consts[1]))))
	if hv&4 == 0 {
		ag = dq
		J = do
		goto J
	}
	ag = aB + 3
	J = do*10 + base.I32_extend8_s(dr) + -48
J:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hw != 47 {
		goto aM
	}
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag + ds
	dt = b + 140
	R = b + 136
	aC = b + 132
	aD = b + 128
	bh = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	switch du + -43 {
	case 0, 2:
		goto aN
	default:
		aE = ds
		B = bh
	}
aO:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	ah = -1
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx<<2)+uint32(_consts[1]))))
	if hy&4 == dw {
		S = ah
		goto g
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bi = hz + -48
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	dx = B + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA<<2)+uint32(_consts[1]))))
	if hB&4 == 0 {
		bk = bi
		n = dx
		goto K
	}
	dy = bi * 10
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	hC = int32(*(*int8)(unsafe.Add(a, uint32(B+1))))
	bj = dy + hC + -48
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	dz = 2
	dA = B + dz
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD<<(uint(dz)%32))+uint32(_consts[1]))))
	if hE&4 == 0 {
		bk = bj
		n = dA
		goto K
	}
	dB = bj * 10
	*(*int32)(unsafe.Add(a, uint32(R))) = dB
	hF = int32(*(*int8)(unsafe.Add(a, uint32(B+2))))
	bk = dB + hF + -48
	n = B + 3
K:
	*(*int32)(unsafe.Add(a, uint32(R))) = bk * aE
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if hG == 58 {
		goto aP
	}
	bl = n
L:
	*(*int32)(unsafe.Add(a, uint32(dt))) = bl
	S = 0
g:
	if S != 0 {
		e = ac
		f = d
		goto a
	}
aM:
	i = Fn2363(m, 1, 12)
	a = m.M
	if i != 0 {
		goto aQ
	}
	fl = 0
	fm = d
	goto E
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if hX == 44 {
		goto aR
	}
	fu = c
	fv = C
	goto B
aJ:
	dk = w + 2
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	bg = hs
	aB = dk
	af = 1
	goto aL
aK:
	I = 0
	cI = 2
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w+cI))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ<<(uint(cI)%32))+uint32(_consts[1]))))
	if gJ&4 == I {
		e = I
		f = d
		goto a
	}
	cK = 4
	cL = 3
	cM = w + cL
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cN&255<<2)+uint32(_consts[1]))))
	a9 = gK & cK
	if a9 != 0 {
		goto aS
	}
	cO = cL
aT:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w+cO))))
	if gL != 46 {
		e = I
		f = d
		goto a
	}
	if a9 != 0 {
		goto aU
	}
	O = cM
aV:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cP<<2)+uint32(_consts[1]))))
	if gM&4 == 0 {
		e = I
		f = d
		goto a
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if gN != 46 {
		e = I
		f = d
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cQ<<2)+uint32(_consts[1]))))
	if gO&4 == 0 {
		e = I
		f = d
		goto a
	}
	cR = O + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if gP != 47 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O + 5
	cS = b + 140
	P = b + 136
	ay = b + 132
	az = b + 128
	ba = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	switch cT + -43 {
	case 0, 2:
		goto aX
	default:
		aA = 1
		A = ba
	}
aY:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	ad = -1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ<<2)+uint32(_consts[1]))))
	if gR&4 == cV {
		Q = ad
		goto h
	}
	gS = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bb = gS + -48
	*(*int32)(unsafe.Add(a, uint32(P))) = bb
	cW = A + 1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT<<2)+uint32(_consts[1]))))
	if gU&4 == 0 {
		bd = bb
		k = cW
		goto N
	}
	cX = bb * 10
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	gV = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	bc = cX + gV + -48
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	cY = 2
	cZ = A + cY
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW<<(uint(cY)%32))+uint32(_consts[1]))))
	if gX&4 == 0 {
		bd = bc
		k = cZ
		goto N
	}
	c0 = bc * 10
	*(*int32)(unsafe.Add(a, uint32(P))) = c0
	gY = int32(*(*int8)(unsafe.Add(a, uint32(A+2))))
	bd = c0 + gY + -48
	k = A + 3
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = bd * aA
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gZ == 58 {
		goto aZ
	}
	be = k
O:
	*(*int32)(unsafe.Add(a, uint32(cS))) = be
	Q = 0
h:
	if Q != 0 {
		e = I
		f = d
		goto a
	}
aW:
	l = Fn2363(m, 1, 12)
	a = m.M
	if l != 0 {
		goto a0
	}
	fq = 0
	fr = d
	goto C
aS:
	cO = cK
	goto aT
aU:
	O = w + 4
	goto aV
aX:
	if cT == 45 {
		goto a1
	}
	cU = 1
a2:
	aA = cU
	A = ba + 1
	goto aY
a1:
	cU = -1
	goto a2
aZ:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1
	c2 = k + 1
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0<<2)+uint32(_consts[1]))))
	if g1&4 == c1 {
		Q = ad
		goto h
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	c3 = g2 + -48
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	c4 = 2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+c4))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3<<(uint(c4)%32))+uint32(_consts[1]))))
	if g4&4 == 0 {
		Q = ad
		goto h
	}
	c5 = c3 * 10
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	*(*int32)(unsafe.Add(a, uint32(ay))) = (c5 + g5 + -48) * aA
	c6 = k + 3
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if g6 != 58 {
		be = c6
		goto O
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = c7
	c8 = 4
	c9 = k + c8
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7<<2)+uint32(_consts[1]))))
	if g8&c8 == c7 {
		Q = ad
		goto h
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	da = g9 + -48
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	db = k + 5
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha<<2)+uint32(_consts[1]))))
	if hb&4 == 0 {
		Q = ad
		goto h
	}
	dc = da * 10
	*(*int32)(unsafe.Add(a, uint32(az))) = dc
	hc = int32(*(*int8)(unsafe.Add(a, uint32(db))))
	*(*int32)(unsafe.Add(a, uint32(az))) = (dc + hc + -48) * aA
	be = k + 6
	goto O
a0:
	dd = base.I32_extend8_s(cJ)
	if a9 != 0 {
		goto a3
	}
	bf = dd + -48
a4:
	de = base.I32_extend8_s(cP)
	df = -48
	hd = de + df
	dg = base.I32_extend8_s(cQ) + df
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	he = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	di = -13
	if uint32(di) < uint32(bf+di) {
		goto a5
	}
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[4]))
	hi = Fn4103(m, hh, 16967678, hg)
	a = m.M
	ae = -1
n:
	if ae == 0 {
		c = l
		goto M
	}
	fn = 0
	fo = l
	fp = d
	goto D
a3:
	bf = dd*10 + cN + -528
	goto a4
a5:
	if !(4294967290 < uint32(de+-54)) {
		hj = 0
		hk = *(*int32)(unsafe.Add(a, _consts[4]))
		hl = Fn4103(m, hk, 16967634, hj)
		a = m.M
		ae = -1
		goto n
	}
	if !(uint32(dg) < 7) {
		hm = 0
		hn = *(*int32)(unsafe.Add(a, _consts[4]))
		ho = Fn4103(m, hn, 16967541, hm)
		a = m.M
		ae = -1
		goto n
	}
	if !(4294966960 < uint32(dh+-168)) {
		hp = 0
		hq = *(*int32)(unsafe.Add(a, _consts[4]))
		hr = Fn4103(m, hq, 16967488, hp)
		a = m.M
		ae = -1
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(hf)
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(he)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(dh)
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l))) = 2575
	ae = dj
	goto n
aN:
	if du == 45 {
		goto a6
	}
	dv = 1
a7:
	aE = dv
	B = bh + 1
	goto aO
a6:
	dv = -1
	goto a7
aP:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	dD = n + 1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH<<2)+uint32(_consts[1]))))
	if hI&4 == dC {
		S = ah
		goto g
	}
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	dE = hJ + -48
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	dF = 2
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(n+dF))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK<<(uint(dF)%32))+uint32(_consts[1]))))
	if hL&4 == 0 {
		S = ah
		goto g
	}
	dG = dE * 10
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG
	hM = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	*(*int32)(unsafe.Add(a, uint32(aC))) = (dG + hM + -48) * aE
	dH = n + 3
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hN != 58 {
		bl = dH
		goto L
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = dI
	dJ = 4
	dK = n + dJ
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO<<2)+uint32(_consts[1]))))
	if hP&dJ == dI {
		S = ah
		goto g
	}
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	dL = hQ + -48
	*(*int32)(unsafe.Add(a, uint32(aD))) = dL
	dM = n + 5
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR<<2)+uint32(_consts[1]))))
	if hS&4 == 0 {
		S = ah
		goto g
	}
	dN = dL * 10
	*(*int32)(unsafe.Add(a, uint32(aD))) = dN
	hT = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	*(*int32)(unsafe.Add(a, uint32(aD))) = (dN + hT + -48) * aE
	bl = n + 6
	goto L
aQ:
	dO = 0
	if J < af {
		bL = dO
		bM = i
		bN = d
		bO = af
		bP = J
		goto q
	}
	if 366 <= J {
		bL = dO
		bM = i
		bN = d
		bO = af
		bP = J
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(dP+-168) <= 4294966960 {
		fi = 0
		fj = i
		fk = d
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(hV)
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(hU)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(dP)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(J)
	hW = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(hW)
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(i))) = 2576
	c = i
	goto M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	g = C + 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch dQ + -74 {
	case 0:
		goto a8
	default:
		bu = dQ
		aI = g
		aJ = bm
	case 3:
		goto a9
	}
ba:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255<<2)+uint32(_consts[1]))))
	if iJ&4 != 0 {
		goto bb
	}
	e = c
	f = g
	goto a
P:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eX
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if jd != 0 {
		goto aw
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+124))
	al = je
	x = t
	eY = bD
	eZ = c
	goto aq
a8:
	et = C + 2
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	bu = iI
	aI = et
	aJ = 1
	goto ba
a9:
	dR = 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(C+dR))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dS<<(uint(dR)%32))+uint32(_consts[1]))))
	if hY&4 == 0 {
		e = c
		f = g
		goto a
	}
	dT = 4
	dU = 3
	dV = C + dU
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dW&255<<2)+uint32(_consts[1]))))
	bn = hZ & dT
	if bn != 0 {
		goto bc
	}
	dX = dU
bd:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(C+dX))))
	if h0 != 46 {
		e = c
		f = g
		goto a
	}
	if bn != 0 {
		goto be
	}
	T = dV
bf:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dY<<2)+uint32(_consts[1]))))
	if h1&4 != 0 {
		goto bg
	}
	e = c
	f = g
	goto a
bc:
	dX = dT
	goto bd
bg:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	if h2 == 46 {
		goto bh
	}
	e = c
	f = g
	goto a
be:
	T = C + 4
	goto bf
bh:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ<<2)+uint32(_consts[1]))))
	if h3&4 == 0 {
		e = c
		f = g
		goto a
	}
	d0 = T + 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d0
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if h4 != 47 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T + 5
	d1 = b + 140
	U = b + 136
	aF = b + 132
	aG = b + 128
	bo = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	switch d2 + -43 {
	case 0, 2:
		goto bj
	default:
		aH = 1
		D = bo
	}
bk:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = d4
	ai = -1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5<<2)+uint32(_consts[1]))))
	if h6&4 == d4 {
		V = ai
		goto i
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bp = h7 + -48
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	d5 = D + 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8<<2)+uint32(_consts[1]))))
	if h9&4 == 0 {
		br = bp
		o = d5
		goto Q
	}
	d6 = bp * 10
	*(*int32)(unsafe.Add(a, uint32(U))) = d6
	ia = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	bq = d6 + ia + -48
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	d7 = 2
	d8 = D + d7
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib<<(uint(d7)%32))+uint32(_consts[1]))))
	if ic&4 == 0 {
		br = bq
		o = d8
		goto Q
	}
	d9 = bq * 10
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	id = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	br = d9 + id + -48
	o = D + 3
Q:
	*(*int32)(unsafe.Add(a, uint32(U))) = br * aH
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ie == 58 {
		goto bl
	}
	bs = o
R:
	*(*int32)(unsafe.Add(a, uint32(d1))) = bs
	V = 0
i:
	if V != 0 {
		e = c
		f = g
		goto a
	}
bi:
	p = Fn2363(m, 1, 12)
	a = m.M
	if p != 0 {
		goto bm
	}
	fq = c
	fr = g
	goto C
bj:
	if d2 == 45 {
		goto bn
	}
	d3 = 1
bo:
	aH = d3
	D = bo + 1
	goto bk
bn:
	d3 = -1
	goto bo
bl:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	eb = o + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig<<2)+uint32(_consts[1]))))
	if ih&4 == ea {
		V = ai
		goto i
	}
	ii = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	ec = ii + -48
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	ed = 2
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(o+ed))))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij<<(uint(ed)%32))+uint32(_consts[1]))))
	if ik&4 == 0 {
		V = ai
		goto i
	}
	ee = ec * 10
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	il = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	*(*int32)(unsafe.Add(a, uint32(aF))) = (ee + il + -48) * aH
	ef = o + 3
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if im != 58 {
		bs = ef
		goto R
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	eh = 4
	ei = o + eh
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in<<2)+uint32(_consts[1]))))
	if io&eh == eg {
		V = ai
		goto i
	}
	ip = int32(*(*int8)(unsafe.Add(a, uint32(ei))))
	ej = ip + -48
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	ek = o + 5
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq<<2)+uint32(_consts[1]))))
	if ir&4 == 0 {
		V = ai
		goto i
	}
	el = ej * 10
	*(*int32)(unsafe.Add(a, uint32(aG))) = el
	is = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(aG))) = (el + is + -48) * aH
	bs = o + 6
	goto R
bm:
	em = base.I32_extend8_s(dS)
	if bn != 0 {
		goto bp
	}
	bt = em + -48
bq:
	en = base.I32_extend8_s(dY)
	eo = -48
	it = en + eo
	ep = base.I32_extend8_s(dZ) + eo
	eq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	er = -13
	if uint32(er) < uint32(bt+er) {
		goto br
	}
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[4]))
	iy = Fn4103(m, ix, 16967678, iw)
	a = m.M
	aj = -1
o:
	if aj == 0 {
		bD = p
		goto P
	}
	fn = c
	fo = p
	fp = g
	goto D
bp:
	bt = em*10 + dW + -528
	goto bq
br:
	if !(4294967290 < uint32(en+-54)) {
		iz = 0
		iA = *(*int32)(unsafe.Add(a, _consts[4]))
		iB = Fn4103(m, iA, 16967634, iz)
		a = m.M
		aj = -1
		goto o
	}
	if !(uint32(ep) < 7) {
		iC = 0
		iD = *(*int32)(unsafe.Add(a, _consts[4]))
		iE = Fn4103(m, iD, 16967541, iC)
		a = m.M
		aj = -1
		goto o
	}
	if !(4294966960 < uint32(eq+-168)) {
		iF = 0
		iG = *(*int32)(unsafe.Add(a, _consts[4]))
		iH = Fn4103(m, iG, 16967488, iF)
		a = m.M
		aj = -1
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(iu)
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(eq)
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(es)
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(p))) = 2575
	aj = es
	goto o
bb:
	eu = base.I32_extend8_s(bu) + -48
	ev = aI + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[1]))))
	if iK&4 == 0 {
		bx = bv
		aK = ev
		W = eu
		goto S
	}
	ew = eu*10 + base.I32_extend8_s(bv) + -48
	ex = 2
	ey = aI + ex
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bw<<(uint(ex)%32))+uint32(_consts[1]))))
	if iL&4 == 0 {
		bx = bw
		aK = ey
		W = ew
		goto S
	}
	ez = aI + 3
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	bx = iM
	aK = ez
	W = ew*10 + base.I32_extend8_s(bw) + -48
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	if bx&255 != 47 {
		goto bs
	}
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK + eA
	eB = b + 140
	X = b + 136
	aL = b + 132
	aM = b + 128
	by = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	switch eC + -43 {
	case 0, 2:
		goto bt
	default:
		aN = eA
		E = by
	}
bu:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = eE
	ak = -1
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[1]))))
	if iO&4 == eE {
		Y = ak
		goto j
	}
	iP = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bz = iP + -48
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	eF = E + 1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ<<2)+uint32(_consts[1]))))
	if iR&4 == 0 {
		bB = bz
		q = eF
		goto T
	}
	eG = bz * 10
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	iS = int32(*(*int8)(unsafe.Add(a, uint32(E+1))))
	bA = eG + iS + -48
	*(*int32)(unsafe.Add(a, uint32(X))) = bA
	eH = 2
	eI = E + eH
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT<<(uint(eH)%32))+uint32(_consts[1]))))
	if iU&4 == 0 {
		bB = bA
		q = eI
		goto T
	}
	eJ = bA * 10
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	iV = int32(*(*int8)(unsafe.Add(a, uint32(E+2))))
	bB = eJ + iV + -48
	q = E + 3
T:
	*(*int32)(unsafe.Add(a, uint32(X))) = bB * aN
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iW == 58 {
		goto bv
	}
	bC = q
U:
	*(*int32)(unsafe.Add(a, uint32(eB))) = bC
	Y = 0
j:
	if Y != 0 {
		e = c
		f = g
		goto a
	}
bs:
	r = Fn2363(m, 1, 12)
	a = m.M
	if r != 0 {
		goto bw
	}
	fl = c
	fm = g
	goto E
bt:
	if eC == 45 {
		goto bx
	}
	eD = 1
by:
	aN = eD
	E = by + 1
	goto bu
bx:
	eD = -1
	goto by
bv:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = eK
	eL = q + 1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(iX<<2)+uint32(_consts[1]))))
	if iY&4 == eK {
		Y = ak
		goto j
	}
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	eM = iZ + -48
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	eN = 2
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+eN))))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0<<(uint(eN)%32))+uint32(_consts[1]))))
	if i1&4 == 0 {
		Y = ak
		goto j
	}
	eO = eM * 10
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(aL))) = (eO + i2 + -48) * aN
	eP = q + 3
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if i3 != 58 {
		bC = eP
		goto U
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	eR = 4
	eS = q + eR
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4<<2)+uint32(_consts[1]))))
	if i5&eR == eQ {
		Y = ak
		goto j
	}
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(eS))))
	eT = i6 + -48
	*(*int32)(unsafe.Add(a, uint32(aM))) = eT
	eU = q + 5
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7<<2)+uint32(_consts[1]))))
	if i8&4 == 0 {
		Y = ak
		goto j
	}
	eV = eT * 10
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(eU))))
	*(*int32)(unsafe.Add(a, uint32(aM))) = (eV + i9 + -48) * aN
	bC = q + 6
	goto U
bw:
	if W < aJ {
		goto G
	}
	if 365 < W {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if !(4294966961 <= uint32(eW+-168)) {
		fi = c
		fj = r
		fk = g
		goto F
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(jb)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(ja)
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(eW)
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(W)
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(jc)
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(r))) = 2576
	bD = r
	goto P
y:
	e5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e5 {
		goto V
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e6
	if e6 != 0 {
		goto V
	}
	Fn2144(m, am)
	a = m.M
V:
	if Z == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8
	if e8 != 0 {
		goto s
	}
	Fn2144(m, Z)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto t
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto t
	}
	Fn2144(m, an)
	a = m.M
t:
	if ao == 0 {
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fb {
		goto f
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fc
	if fc != 0 {
		goto f
	}
	Fn2144(m, ao)
	a = m.M
	goto f
W:
	an = h
	ao = e4
	goto y
as:
	aQ = Fn5922(m, l0, al)
	a = m.M
	if aQ == 0 {
		e4 = 0
		goto W
	}
	bE = al - av
	bF = Fn5922(m, l0, bE)
	a = m.M
	if bF == 0 {
		e4 = aQ
		goto W
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		bG = bF
		bH = al
		bI = bE
		bJ = aQ
		bK = e1
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e2 + 1
	bG = bF
	bH = al
	bI = bE
	bJ = aQ
	bK = e1
	goto z
}
func Fn7399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var em, d, aS, en, aT, eo, ap, bJ, bK, ep, eq, er, bL, es, et, eu int32
	var ev, ew, aq, ex, ey, bM, ez, eA, b, eB, bN, eC, eD, Z, aU, bO int32
	var bP, aa, bQ, eE, eF, eG, eH, eI, eJ, N, eK, eL, eM, eN, eO, eP int32
	var eQ, bR, bS, bT, eR, eS, bU, bV, eT, bW, aV, eU, aW, eV, eW, eX int32
	var aX, eY, eZ, bX, bY, e0, g, e1, ar, e2, e3, e4, e5, e6, F, bZ int32
	var e7, b0, ab, aY, s, b1, aZ, e8, a0, e9, a1, fa, as, fb, fc, fd int32
	var fe, ff, G, b2, fg, b3, ac, a2, t, b4, b5, fh, fi, fj, O, fk int32
	var fl, fm, fn, fo, fp, fq, b6, b7, b8, fr, fs, b9, ca, ft, cb, a3 int32
	var fu, a4, fv, fw, fx, a5, fy, fz, cc, fA, cd, u, c, a6, fB, fC int32
	var ce, at, a7, fD, fE, a8, au, fF, fG, P, fH, cf, cg, a9, fI, ch int32
	var ba, fJ, fK, ad, bb, fL, ci, cj, ck, fM, h, cl, cm, fN, fO, fP int32
	var v, w, ae, cn, co, fQ, af, cp, cq, cr, cs, fR, ct, cu, fS, fT int32
	var fU, cv, cw, av, Q, R, cx, fV, fW, bc, aw, fX, cy, bd, be, bf int32
	var cz, S, cA, ag, H, cB, fY, cC, fZ, cD, ax, k, f0, f1, f2, cE int32
	var cF, f3, f4, cG, f5, f6, ay, cH, cI, az, f7, f8, aA, cJ, cK, aB int32
	var f9, ga, gb, bg, gc, aC, gd, ge, gf, gg, gh, I, cL, gi, cM, ah int32
	var bh, J, cN, aD, aE, bi, gj, bj, gk, T, gl, cO, cP, bk, gm, cQ int32
	var bl, gn, gp, ai, bm, gq, cR, cS, cT, gr, i, cU, cV, gs, gt, gu int32
	var x, y, aj, cW, cX, gv, ak, cY, cZ, c0, c1, gw, c2, c3, gx, gy int32
	var gz, c4, c5, c6, c7, gA, gB, q, gC, U, c8, gD, gE, c9, bn, gF int32
	var al, V, gG, l, aF, gH, bo, da, gI, gJ, gK, db, dc, bp, dd, gL int32
	var gM, K, r, bq, de, df, br, gN, gO, dg, gP, bs, gQ, am, dh, aG int32
	var aH, gR, gS, di, L, dj, dk, dl, dm, bt, dn, gT, do, gU, f, dp int32
	var z, aI, dq, gV, gW, dr, gX, ds, bu, gY, gZ, bv, aJ, dt, du, g0 int32
	var dv, A, g1, g2, g3, g4, bw, dw, g5, aK, g6, g7, g8, g9, ha, hb int32
	var bx, dx, dy, W, X, Y, dz, dA, dB, aL, dC, dD, by, dE, n, o int32
	var p, aM, dF, dG, dH, dI, B, C, dJ, dK, j, dL, bz, aN, hc, dM int32
	var bA, dN, hd, e int32
	var dO, he, hf, dP, dQ, dR, hg, dS, hh, hi, hj, dT, hk, hl, dU, dV int64
	var dW, dX, dY, dZ, bB, d0, hm, hn, d1, bC, ho, d2, hp, d3, hq, d4 int64
	var d5, hr, aO, an, aP, bD, D, d6, bE, bF, d7, hs, ht, hu, d8, d9 int64
	var ea, eb, ec, ed, bG, ee, hv, hw, ef, bH, hx, eg, hy, eh, hz, ei int64
	var ej, hA, aQ, ao, aR, bI, E, ek, el int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ew, eO, eR, eY, fo, fr, fy, fU, gz, gI, gJ, gL, gM, ha, hc
	em = m.G0
	d = em - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	if uint32(l2) < 2 {
		goto av
	}
	aS = 0
	en = Fn4245(m, 16956163, l2, aS, 1)
	a = m.M
	if en == aS {
		e = aS
		goto a
	}
av:
	if l2 < 1 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = m.G0
	ap = eo - 16
	m.G0 = ap
	if aT == 20198636 {
		aq = 1
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+48)))
	if bK == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bK+132)))
	if ep == 0 {
		goto H
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[6]))
	bL = Fn505(m, aT, er)
	a = m.M
	if bL != -1 {
		goto ax
	}
	es = Fn4117(m)
	a = m.M
	if es != 0 {
		aq = eq
		goto r
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	aq = 1
r:
	m.G0 = ap + 16
	if aq != 0 {
		goto ay
	}
	e = 0
a:
	m.G0 = d + 16
	return e
I:
	bA = 0
	dN = *(*int32)(unsafe.Add(a, _consts[4]))
	hd = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if hd == bA {
		goto az
	}
	Fn4116(m, dN, 16954067)
	a = m.M
	e = bA
	goto a
J:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if eB == 0 {
		goto aA
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if eC == 0 {
		goto aB
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	aa = int32(uint32(eD) >> 31)
s:
	bQ = 0
	if aa < bQ {
		e = bQ
		goto a
	}
	if aa == 0 {
		goto K
	}
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if eE == 0 {
		goto L
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dO == -1 {
		goto L
	}
	he = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(dO-he) != 0 {
		goto K
	}
L:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eG, 16925873)
	a = m.M
	e = eF
	goto a
ay:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ey < 1 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if -2 < bM {
		b = bM
		goto J
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eA, 17002275)
	a = m.M
	e = ez
	goto a
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < ex {
		b = -1
		goto J
	}
	goto I
H:
	et = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = et
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = Fn4103(m, ev, 17044222, ap)
	a = m.M
	aq = eu
	goto r
K:
	if b != -1 {
		goto aC
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	hf = Fn4870(m, 0)
	a = m.M
	eI = Fn4595(m, eH, hf, 0)
	a = m.M
	if eI != 0 {
		goto M
	}
	eJ = m.G0
	N = eJ - 32
	m.G0 = N
	eK = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	eL = Fn5115(m)
	a = m.M
	if eK != eL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = l0
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	eO = Fn4103(m, eN, 16983070, N)
	a = m.M
	aV = eM
N:
	m.G0 = N + 32
	if aV != 0 {
		goto M
	}
	e = 0
	goto a
aB:
	Z = Fn2167(m, bN, 20286236)
	a = m.M
	if Z == 0 {
		e = 0
		goto a
	}
	aU = Fn2163(m, Z)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		aa = aU
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		aa = aU
		goto s
	}
	Fn2144(m, Z)
	a = m.M
	aa = aU
	goto s
b:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = dL
	bz = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	hc = base.B2i32(aN == 1)
	if aN == 1 {
		goto aE
	}
	dM = aN
aF:
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dM)
	if aN == 1 {
		goto aG
	}
	Fn4611(m, bz)
	a = m.M
aG:
	e = j
	goto a
t:
	gj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gj == 0 {
		goto u
	}
	bj = 0
	gk = m.G0
	T = gk - 16
	m.G0 = T
	gl = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gl == bj {
		goto n
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if d8 == -1 {
		goto n
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if d9 == d8 {
		goto n
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	eb = 0
	cO = l0 + 64
	ec = *(*int64)(unsafe.Add(a, uint32(cO)))
	if ec < eb {
		goto aH
	}
	ed = ec - ea
aI:
	bG = ea - d9 + ed
	if bG == 0 {
		goto O
	}
	ee = 0
	hv = Fn7388(m, l0, ee-bG, 1)
	a = m.M
	if ee <= hv {
		goto aJ
	}
	i = 0
c:
	m.G0 = T + 16
	if i == 0 {
		by = bj
		goto P
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto Q
	}
	Fn2144(m, i)
	a = m.M
Q:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if gs == 0 {
		goto aK
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if hy != -1 {
		goto aL
	}
	eh = 0
	gt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gt == 0 {
		aQ = eh
		goto v
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if hz == -1 {
		aQ = eh
		goto v
	}
aL:
	ei = 0
	ej = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if ej < ei {
		aQ = ei
		goto v
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aQ = hA - ej
v:
	gu = m.G0
	x = gu - 32
	m.G0 = x
	ao = -1
	y = Fn1669(m, aQ)
	a = m.M
	if y == 0 {
		E = ao
		goto d
	}
	aj = Fn1648(m, 1)
	a = m.M
	if aj != 0 {
		goto aM
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		E = ao
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		E = ao
		goto d
	}
	Fn2144(m, y)
	a = m.M
	E = ao
d:
	m.G0 = x + 32
	ek = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ek
	c4 = 0
	if E == ek {
		n = c4
		o = bj
		p = c4
		goto g
	}
aK:
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = c6
	if c6 != 0 {
		goto u
	}
	Fn2144(m, 20198636)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	c7 = 0
	gA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gB = Fn2158(m, gA, 20297480, d+4)
	a = m.M
	if gB < c7 {
		by = c7
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == 0 {
		goto aN
	}
	gC = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	c8 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c8+85))))
	if gD&8 == gC {
		goto aO
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	c9 = *(*int32)(unsafe.Add(a, uint32(q+gE)))
	if c9 != 0 {
		goto aP
	}
aO:
	bn = 0
	gF = Fn850(m, U, q, bn, bn, bn)
	a = m.M
	r = gF
aQ:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = df
	if df != 0 {
		goto R
	}
	Fn2144(m, bq)
	a = m.M
R:
	if r != 0 {
		goto aR
	}
	by = 0
P:
	dE = 0
	n = dE
	o = by
	p = dE
g:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dG
	if dG != 0 {
		goto w
	}
	Fn2144(m, aM)
	a = m.M
w:
	if n == 0 {
		B = o
		C = p
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		B = o
		C = p
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		B = o
		C = p
		goto o
	}
	Fn2144(m, n)
	a = m.M
	B = o
	C = p
o:
	if C == 0 {
		j = B
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		j = B
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		j = B
		goto b
	}
	Fn2144(m, C)
	a = m.M
	j = B
	goto b
S:
	cN = 0
	aD = cN
	aE = bY
	bi = cN
	goto t
x:
	j = 0
	goto b
aC:
	aZ = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e8 == aZ {
		a0 = aZ
		goto T
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dS == -1 {
		a0 = aZ
		goto T
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a0 = base.I32_wrap_i64(dS - hh)
T:
	if a0 < b {
		goto U
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = l0 + 56
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	as = e9 + fa
	if -1 < b {
		goto aS
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fc, 16907759)
	a = m.M
	t = fb
i:
	if t != 0 {
		goto aT
	}
	e = 0
	goto a
M:
	eU = m.G0
	aW = eU - 16
	m.G0 = aW
	eV = *(*int32)(unsafe.Add(a, _consts[9]))
	if eV != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if eW != 0 {
		goto aU
	}
	eX = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(eX)
aU:
	aX = 20244208
	eY = Fn12477(m, aX)
	a = m.M
	eZ = Fn12478(m, aX, 20130272)
	a = m.M
	if eZ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = aX
V:
	bX = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bX
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bY = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e0 != 0 {
		goto aV
	}
	aD = 0
	aE = bY
	bi = 0
	goto t
aD:
	eP = *(*int32)(unsafe.Add(a, _consts[12]))
	eQ = Fn4735(m, eP)
	a = m.M
	bR = Fn4272(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if eQ == 0 {
		bT = 1
		eR = Fn5125(m, bS, bT)
		a = m.M
		Fn4273(m, bR)
		a = m.M
		aV = bT
		goto N
	}
	eS = Fn5123(m, bS, 1000000, 0)
	a = m.M
	Fn4273(m, bR)
	a = m.M
	bU = 1
	if eS == bU {
		aV = bU
		goto N
	}
	bV = Fn2154(m, l0)
	a = m.M
	if bV == 0 {
		bW = 16998440
		goto aW
	}
	eT = Fn3115(m, bV)
	a = m.M
	bW = eT
aW:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bW
	Fn4738(m, 16782082, 16846685, N+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dP = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dP == -1 {
		goto S
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	dR = dP - dQ
	g = base.I32_wrap_i64(dR)
	if g == 0 {
		goto S
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = e1 + base.I32_wrap_i64(dQ)
	if -1 < g {
		goto aX
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, e3, 16907759)
	a = m.M
	s = e2
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if s == 0 {
		goto x
	}
	b1 = l0 + 56
	hg = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = hg + base.I64_extend32_s(dR)
	aD = s
	aE = 0
	bi = g
	goto t
aX:
	if ar == 0 {
		goto aY
	}
	if g == 1 {
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
		s = e4*24 + 20268852
		goto j
	}
aY:
	if g == 0 {
		s = 20268832
		goto j
	}
	if !(uint32(g) < 2147483631) {
		e5 = 0
		e6 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, e6, 16928966)
		a = m.M
		s = e5
		goto j
	}
	F = Fn2372(m, g+17)
	a = m.M
	if F == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20154224
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bZ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bZ + 1
a0:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = g
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(F+g+16))) = uint8(e7)
	ab = F
a1:
	if ar == 0 {
		aY = ab
		goto y
	}
	if g == 0 {
		aY = ab
		goto y
	}
	base.MemoryCopy(m, ab+16, ar, g)
	s = ab
	goto j
y:
	s = aY
	goto j
aZ:
	b0 = Fn4137(m)
	a = m.M
	if b0 != 0 {
		ab = b0
		goto a1
	}
	aY = 0
	goto y
U:
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = b5
	if b5 != 0 {
		goto W
	}
	Fn2144(m, 20198636)
	a = m.M
W:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	hj = Fn4870(m, 0)
	a = m.M
	fi = Fn4595(m, fh, hj, 0)
	a = m.M
	if fi != 0 {
		goto X
	}
	fj = m.G0
	O = fj - 32
	m.G0 = O
	fk = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	fl = Fn5115(m)
	a = m.M
	if fk != fl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l0
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[7]))
	fo = Fn4103(m, fn, 16983070, O)
	a = m.M
	a3 = fm
Y:
	m.G0 = O + 32
	if a3 != 0 {
		goto X
	}
	e = 0
	goto a
aT:
	hi = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = hi + base.I64_extend_i32_u(b)
	if t != 20198636 {
		e = t
		goto a
	}
	goto U
aS:
	if as == 0 {
		goto a3
	}
	if b == 1 {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
		t = fd*24 + 20268852
		goto i
	}
a3:
	if b == 0 {
		t = 20268832
		goto i
	}
	if !(uint32(b) < 2147483631) {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ff, 16928966)
		a = m.M
		t = fe
		goto i
	}
	G = Fn2372(m, b+17)
	a = m.M
	if G == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20154224
	b2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = b2 + 1
a5:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = b
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(G+b+16))) = uint8(fg)
	ac = G
a6:
	if as == 0 {
		a2 = ac
		goto z
	}
	if b == 0 {
		a2 = ac
		goto z
	}
	base.MemoryCopy(m, ac+16, as, b)
	t = ac
	goto i
z:
	t = a2
	goto i
a4:
	b3 = Fn4137(m)
	a = m.M
	if b3 != 0 {
		ac = b3
		goto a6
	}
	a2 = 0
	goto z
X:
	fu = m.G0
	a4 = fu - 16
	m.G0 = a4
	fv = *(*int32)(unsafe.Add(a, _consts[9]))
	if fv != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if fw != 0 {
		goto a7
	}
	fx = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(fx)
a7:
	a5 = 20244208
	fy = Fn12477(m, a5)
	a = m.M
	fz = Fn12478(m, a5, 20130272)
	a = m.M
	if fz != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = a5
Z:
	cc = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cc
	m.G0 = a4 + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cc
	fA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fA == 0 {
		goto a8
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if dT != -1 {
		goto a9
	}
	if b == 0 {
		goto A
	}
	u = 0
aa:
	c = Fn743(m, b, 0)
	a = m.M
	if c == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if a6 == 0 {
		ce = c
		goto ab
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if fB == 0 {
		goto ba
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	at = fC
bb:
	if 1 <= u {
		goto bc
	}
	a8 = 0
	au = b
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fF == 0 {
		goto B
	}
	fG = m.G0
	P = fG - 16
	m.G0 = P
	fH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fH == 0 {
		goto p
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if dU == -1 {
		goto p
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if dV == dU {
		goto p
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	dX = 0
	cf = l0 + 64
	dY = *(*int64)(unsafe.Add(a, uint32(cf)))
	if dY < dX {
		goto be
	}
	dZ = dY - dW
bf:
	bB = dW - dV + dZ
	if bB == 0 {
		goto ac
	}
	d0 = 0
	hm = Fn7388(m, l0, d0-bB, 1)
	a = m.M
	if d0 <= hm {
		goto bg
	}
	h = 0
e:
	m.G0 = P + 16
	if h == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto ad
	}
	Fn2144(m, h)
	a = m.M
ad:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fN == 0 {
		goto bh
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if hp != -1 {
		goto bi
	}
	d3 = 0
	fO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if fO == 0 {
		aO = d3
		goto C
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if hq == -1 {
		aO = d3
		goto C
	}
bi:
	d4 = 0
	d5 = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if d5 < d4 {
		aO = d4
		goto C
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aO = hr - d5
C:
	fP = m.G0
	v = fP - 32
	m.G0 = v
	an = -1
	w = Fn1669(m, aO)
	a = m.M
	if w == 0 {
		D = an
		goto f
	}
	ae = Fn1648(m, 1)
	a = m.M
	if ae != 0 {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		D = an
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		D = an
		goto f
	}
	Fn2144(m, w)
	a = m.M
	D = an
f:
	m.G0 = v + 32
	d6 = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = d6
	if D == d6 {
		goto k
	}
bh:
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = cw
	if cw != 0 {
		goto B
	}
	Fn2144(m, 20198636)
	a = m.M
B:
	av = l0 + 72
	*(*int64)(unsafe.Add(a, uint32(av))) = -1
	if au < 1 {
		be = a8
		bf = au
		goto ae
	}
	Q = a8
	R = au
bk:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if cx == 0 {
		goto bl
	}
	bc = R & (cx ^ -1)
bm:
	if bc == 0 {
		be = Q
		bf = R
		goto ae
	}
	aw = Fn7386(m, l0, at+Q, bc)
	a = m.M
	switch aw + 2 {
	case 0, 2:
		goto bn
	case 1:
		goto k
	default:
	}
	cy = aw + Q
	bd = R - aw
	if 0 < bd {
		Q = cy
		R = bd
		goto bk
	}
	be = cy
	bf = bd
ae:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(av))) = bE
	cz = l0 + 64
	*(*int64)(unsafe.Add(a, uint32(cz))) = bE
	S = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(S))) = bE
	cA = l0 + 48
	ag = be
	H = bf
bo:
	if H < 1 {
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(av)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if base.I64_extend_i32_s(cB) <= bF {
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fZ != 0 {
		goto bp
	}
	cD = cC
bq:
	if bF == -1 {
		goto br
	}
	ax = cD
bs:
	k = Fn7386(m, l0, fY+ax, cB-ax)
	a = m.M
	if 0 < k {
		goto bt
	}
	if k == -1 {
		goto k
	}
	if k == 0 {
		goto bu
	}
	if ag < 1 {
		goto af
	}
bu:
	f0 = Fn744(m, c, ag)
	a = m.M
	j = f0
	goto b
a2:
	fp = *(*int32)(unsafe.Add(a, _consts[12]))
	fq = Fn4735(m, fp)
	a = m.M
	b6 = Fn4272(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if fq == 0 {
		b8 = 1
		fr = Fn5125(m, b7, b8)
		a = m.M
		Fn4273(m, b6)
		a = m.M
		a3 = b8
		goto Y
	}
	fs = Fn5123(m, b7, 1000000, 0)
	a = m.M
	Fn4273(m, b6)
	a = m.M
	b9 = 1
	if fs == b9 {
		a3 = b9
		goto Y
	}
	ca = Fn2154(m, l0)
	a = m.M
	if ca == 0 {
		cb = 16998440
		goto bv
	}
	ft = Fn3115(m, ca)
	a = m.M
	cb = ft
bv:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cb
	Fn4738(m, 16782082, 16846685, O+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bg = l0 + 56
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	aC = gb + gc
	if -1 < b {
		goto bw
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ge, 16907759)
	a = m.M
	J = gd
l:
	if J == 0 {
		goto x
	}
	hu = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = hu + base.I64_extend_i32_u(b)
	j = J
	goto b
a9:
	hk = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	cd = base.I32_wrap_i64(dT - hk)
	if b <= cd {
		goto A
	}
	u = cd
	goto aa
a8:
	if b == 0 {
		goto A
	}
	u = 0
	goto aa
af:
	if c == 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if aA == 0 {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cK
	if cK != 0 {
		goto E
	}
	Fn2144(m, aA)
	a = m.M
E:
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	f9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[14])))
	if f9 != 0 {
		goto bx
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[14]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[15]))) = c
by:
	j = 20198636
	goto b
k:
	if c == 0 {
		goto ah
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ay == 0 {
		goto F
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cH {
		goto F
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cI
	if cI != 0 {
		goto F
	}
	Fn2144(m, ay)
	a = m.M
F:
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	f7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	if f7 != 0 {
		goto bz
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c))) = f8
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14]))) = 1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15]))) = c
bA:
	goto x
ab:
	at = ce
	goto bb
ba:
	ce = a6 + 16
	goto ab
bc:
	a7 = l0 + 56
	if u == 0 {
		goto bB
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fE = *(*int32)(unsafe.Add(a, uint32(a7)))
	base.MemoryCopy(m, at, fD+fE, u)
bB:
	hl = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = hl + base.I64_extend_i32_u(u)
	a8 = u
	au = b - u
	goto bd
p:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	h = 20198636
	goto e
ac:
	a9 = l0 + 80
bC:
	d1 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	bC = *(*int64)(unsafe.Add(a, uint32(a9)))
	if d1 <= bC {
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ch = Fn7389(m, l0, fI+base.I32_wrap_i64(bC), base.I32_wrap_i64(d1-bC))
	a = m.M
	switch ch + 2 {
	case 0:
		goto bD
	case 1:
		h = 0
		goto e
	default:
	}
	ho = *(*int64)(unsafe.Add(a, uint32(a9)))
	d2 = ho + base.I64_extend_i32_u(ch)
	*(*int64)(unsafe.Add(a, uint32(cf))) = d2
	*(*int64)(unsafe.Add(a, uint32(a9))) = d2
	ck = 0
	fM = Fn6923(m)
	a = m.M
	if ck <= fM {
		goto bC
	}
	h = ck
	goto e
be:
	dZ = dX
	goto bf
bg:
	cg = l0 + 64
	hn = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = hn - bB
	goto ac
bD:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16904159
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ba
	fJ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	fK = *(*int32)(unsafe.Add(a, _consts[17]))
	ad = Fn867(m, fK, 16876901, P)
	a = m.M
	if ad == ba {
		h = ba
		goto e
	}
	bb = 0
	fL = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4111(m, fL, ad)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		h = bb
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		h = bb
		goto e
	}
	Fn2144(m, ad)
	a = m.M
	h = bb
	goto e
bj:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = w
	af = Fn874(m, fQ, 20298564, v+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto ai
	}
	Fn2144(m, w)
	a = m.M
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto aj
	}
	Fn2144(m, ae)
	a = m.M
aj:
	if af == 0 {
		D = an
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = Fn7260(m, af, fR)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto ak
	}
	Fn2144(m, af)
	a = m.M
ak:
	bD = -1
	if bD < aP {
		goto bE
	}
	fS = Fn4117(m)
	a = m.M
	if fS != 0 {
		D = bD
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = aP
	fT = *(*int32)(unsafe.Add(a, _consts[18]))
	fU = Fn4103(m, fT, 16945270, v)
	a = m.M
	D = bD
	goto f
bE:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = aP
	D = aP
	goto f
bl:
	fV = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	fW = base.I32_rem_s(R, fV)
	bc = R - fW
	goto bm
bn:
	if aw == 0 {
		goto bF
	}
	if Q < 1 {
		goto af
	}
bF:
	fX = Fn744(m, c, Q)
	a = m.M
	j = fX
	goto b
D:
	f5 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	f6 = Fn744(m, c, f5)
	a = m.M
	j = f6
	goto b
bt:
	d7 = base.I64_extend_i32_s(ax + k)
	*(*int64)(unsafe.Add(a, uint32(cz))) = d7
	*(*int64)(unsafe.Add(a, uint32(av))) = d7
	f1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	f2 = *(*int32)(unsafe.Add(a, uint32(S)))
	cE = f1 + f2
	cF = at + ag
	if uint32(k) < uint32(H) {
		goto bG
	}
	if H == 0 {
		goto bH
	}
	base.MemoryCopy(m, cF, cE, H)
bH:
	hs = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = hs + base.I64_extend_i32_u(H)
	f3 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	f4 = Fn744(m, c, f3)
	a = m.M
	j = f4
	goto b
bp:
	cD = base.I32_wrap_i64(bF)
	goto bq
br:
	ax = cC
	goto bs
bG:
	if k == 0 {
		goto bI
	}
	base.MemoryCopy(m, cF, cE, k)
bI:
	ht = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = ht + base.I64_extend_i32_u(k)
	cG = H - k
	if cG != 0 {
		ag = k + ag
		H = cG
		goto bo
	}
	goto D
ah:
	goto bA
bz:
	Fn2365(m, c)
	a = m.M
	goto ah
ag:
	goto by
bx:
	Fn2365(m, c)
	a = m.M
	goto ag
bw:
	if aC == 0 {
		goto bJ
	}
	if b == 1 {
		gf = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
		J = gf*24 + 20268852
		goto l
	}
bJ:
	if b == 0 {
		J = 20268832
		goto l
	}
	if !(uint32(b) < 2147483631) {
		gg = 0
		gh = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, gh, 16928966)
		a = m.M
		J = gg
		goto l
	}
	I = Fn2372(m, b+17)
	a = m.M
	if I == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20154224
	cL = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < cL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = cL + 1
bL:
	Fn2197(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(I+b+16))) = uint8(gi)
	ah = I
bM:
	if aC == 0 {
		bh = ah
		goto G
	}
	if b == 0 {
		bh = ah
		goto G
	}
	base.MemoryCopy(m, ah+16, aC, b)
	J = ah
	goto l
G:
	J = bh
	goto l
bK:
	cM = Fn4137(m)
	a = m.M
	if cM != 0 {
		ah = cM
		goto bM
	}
	bh = 0
	goto G
n:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	i = 20198636
	goto c
O:
	bk = l0 + 80
bN:
	ef = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	bH = *(*int64)(unsafe.Add(a, uint32(bk)))
	if ef <= bH {
		goto n
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cQ = Fn7389(m, l0, gm+base.I32_wrap_i64(bH), base.I32_wrap_i64(ef-bH))
	a = m.M
	switch cQ + 2 {
	case 0:
		goto bO
	case 1:
		i = 0
		goto c
	default:
	}
	hx = *(*int64)(unsafe.Add(a, uint32(bk)))
	eg = hx + base.I64_extend_i32_u(cQ)
	*(*int64)(unsafe.Add(a, uint32(cO))) = eg
	*(*int64)(unsafe.Add(a, uint32(bk))) = eg
	cT = 0
	gr = Fn6923(m)
	a = m.M
	if cT <= gr {
		goto bN
	}
	i = cT
	goto c
aH:
	ed = eb
	goto aI
aJ:
	cP = l0 + 64
	hw = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = hw - bG
	goto O
bO:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 16904159
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bl
	gn = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(T))) = gn
	gp = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = Fn867(m, gp, 16876901, T)
	a = m.M
	if ai == bl {
		i = bl
		goto c
	}
	bm = 0
	gq = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4111(m, gq, ai)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		i = bm
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS
	if cS != 0 {
		i = bm
		goto c
	}
	Fn2144(m, ai)
	a = m.M
	i = bm
	goto c
aM:
	gv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	ak = Fn874(m, gv, 20298564, x+16)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto al
	}
	Fn2144(m, y)
	a = m.M
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto am
	}
	Fn2144(m, aj)
	a = m.M
am:
	if ak == 0 {
		E = ao
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = Fn7260(m, ak, gw)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto an
	}
	Fn2144(m, ak)
	a = m.M
an:
	bI = -1
	if bI < aR {
		goto bP
	}
	gx = Fn4117(m)
	a = m.M
	if gx != 0 {
		E = bI
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = aR
	gy = *(*int32)(unsafe.Add(a, _consts[18]))
	gz = Fn4103(m, gy, 16945270, x)
	a = m.M
	E = bI
	goto d
bP:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = aR
	E = aR
	goto d
ao:
	n = 0
	o = dD
	p = f
	goto g
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC + 1
bQ:
	n = dA
	o = aL
	p = dB
	goto g
m:
	dz = 0
	if X == dz {
		n = W
		o = dz
		p = Y
		goto g
	}
	dA = W
	dB = Y
	aL = X
	goto ap
bR:
	dy = 0
	if aE != 0 {
		dA = br
		dB = dy
		aL = 20198636
		goto ap
	}
	W = br
	X = aD
	Y = dy
	goto m
aN:
	am = 0
	dh = 0
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
	if aH == dh {
		goto bS
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19]))) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[20]))) = gS + -1
	Fn2197(m, aH)
	a = m.M
	L = aH
bT:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = 0
	dj = *(*int32)(unsafe.Add(a, _consts[12]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+3836)))
	dl = dk + 4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bt = L + -8
	*(*int32)(unsafe.Add(a, uint32(dm))) = bt
	dn = L + -4
	gT = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm | gT&3
	*(*int32)(unsafe.Add(a, uint32(L+16))) = am
	*(*int32)(unsafe.Add(a, uint32(L+8))) = am
	do = dj + 3824
	gU = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = gU + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dk
	*(*int32)(unsafe.Add(a, uint32(dl))) = bt
	f = L
bU:
	if f == 0 {
		n = am
		o = am
		p = am
		goto g
	}
	dp = l0 + 40
	z = aD
	aI = bi
aq:
	if z == 0 {
		goto q
	}
	dq = 0
	if z == dq {
		goto ar
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+84)))
	if gW&33554432 == 0 {
		goto ar
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dr + 1
bV:
	gX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ds = f + 8
	bu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gX <= bu {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = bu + 1
	gY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(gY+bu<<2))) = z
	bv = 0
as:
	if bv < 0 {
		dD = dq
		goto ao
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aJ == 0 {
		goto q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto q
	}
	Fn2144(m, aJ)
	a = m.M
q:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g0
	dv = 0
	A = Fn873(m, 20297392, d+12, -2147483647, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	if A != 0 {
		goto bX
	}
	B = dv
	C = f
	goto o
aP:
	al = 0
	V = m.T0[c9].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, al, al, al)
	a = m.M
	gG = m.G0
	l = gG - 64
	m.G0 = l
	aF = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if V != 0 {
		goto bY
	}
	if aF == 0 {
		goto bZ
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if gH != 0 {
		K = 0
		goto h
	}
bZ:
	bo = 0
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == bo {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	gI = Fn4108(m, U, da, 16878702, l+16)
	a = m.M
	K = bo
h:
	m.G0 = l + 64
	r = K
	goto aQ
bY:
	if aF == 0 {
		K = V
		goto h
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if gK == 0 {
		K = V
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < db {
		goto at
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dc
	if dc != 0 {
		goto at
	}
	Fn2144(m, V)
	a = m.M
at:
	bp = 0
	dd = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == bp {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = q
	gL = Fn4133(m, U, dd, 16797469, l+48)
	a = m.M
	K = bp
	goto h
b0:
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	gJ = Fn4108(m, U, da, 16878656, l)
	a = m.M
	K = bo
	goto h
b1:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = al
	gM = Fn4133(m, U, dd, 16797426, l+32)
	a = m.M
	K = bp
	goto h
aR:
	br = 20198636
	if r == br {
		goto bR
	}
	gN = *(*int32)(unsafe.Add(a, uint32(r+4)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN+87))))
	if gO&8 == 0 {
		dg = 0
		gP = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, gP, 16841138)
		a = m.M
		n = r
		o = dg
		p = dg
		goto g
	}
	bs = 0
	if aE != bs {
		W = r
		X = r
		Y = bs
		goto m
	}
	Fn778(m, d+8, r)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = r
	X = gQ
	Y = bs
	goto m
b2:
	f = dh
	goto bU
bS:
	di = Fn4220(m, 20187664)
	a = m.M
	if di == 0 {
		goto b2
	}
	L = di
	goto bT
ar:
	Fn4147(m, 16960581, 569)
	a = m.M
	bv = -1
	goto as
bW:
	gZ = Fn1566(m, f, z)
	a = m.M
	bv = gZ
	goto as
bX:
	if A == 20198636 {
		goto au
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+87))))
	if g2&8 != 0 {
		goto b3
	}
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, g4, 16841168)
	a = m.M
	dD = g3
	goto ao
b4:
	dx = bw + aI
	el = *(*int64)(unsafe.Add(a, uint32(dp)))
	if el == -1 {
		z = A
		aI = dx
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(dp))) = el + base.I64_extend_i32_s(bw)
	z = A
	aI = dx
	goto aq
au:
	if aI != 0 {
		goto b5
	}
	W = 0
	X = A
	Y = f
	goto m
b3:
	bw = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bw != 0 {
		goto b4
	}
	goto au
b5:
	dw = 20268832
	g5 = m.G0
	aK = g5 - 16
	m.G0 = aK
	g6 = *(*int32)(unsafe.Add(a, _consts[21]))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+87))))
	if g7&8 != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dw
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = Fn4103(m, g9, 16977008, aK)
	a = m.M
	bx = g8
b7:
	m.G0 = aK + 16
	W = bx
	X = bx
	Y = f
	goto m
b6:
	hb = Fn765(m, dw, f)
	a = m.M
	bx = hb
	goto b7
aE:
	dM = dL
	goto aF
az:
	Fn4116(m, dN, 16801249)
	a = m.M
	e = bA
	goto a
}
func Fn9491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var co, b, cp, cq, av, aw, B, ax, ay, az, aA, aB, cr, af, C, cs int32
	var ct, cu, cv, cw, aC, aD, D, k, cx, c, aE, E, cy, aF, cz, cA int32
	var cB, aG, F, l, cC, cD, G, cE, d, aH, H, cF, aI, cG, cH, cI int32
	var aJ, I, n, cJ, cK, aK, aL, q, aM, J, aN, cL, aO, aP, cM, aQ int32
	var cN, ag, cO, i, cP, aR, cQ, cR, g, aS, aT, cS, aU, cT, aV, cU int32
	var aW, cV, aX, cW, cX, aY, ah, aZ, r, a0, K, a1, s, cY, t, a2 int32
	var L, cZ, c0, c1, N, a3, c2, a4, ai, c3, u, aj, a5, c4, c5, c6 int32
	var a6, a7, a8, ak, v, c7, w, a9, O, c8, c9, da, P, ba, db, o int32
	var bb, bc, x, Q, j, bd, dc, f, be, R, dd, de, df, dg, S, dh int32
	var bf, bg, bh, bi, bj, di, p, dj, bk, bl, bm, bn, al, bo, am, dk int32
	var z, bp, bq, br, an, dl, dm, ao, dn, ap, aq, do, A, bs, bt, bu int32
	var ar, dp, dq, dr, as, bv, bw, at, ds, bx, by, T, bz, bA, U, bB int32
	var bC, dt, du, bD, bE, dv, h, dw, dx, bF, V, dy, W, dz, bG, bH int32
	var bI, bJ, X, bK, dA, Y, dB, dC, bL, bM, bN, dD, bO, bP, y, bQ int32
	var dE, Z, dF, bR, bS, bT, bU, aa, bV, dG, ab, dH, dI, bW, bX, bY int32
	var dJ, bZ, ac, ad, dK, e, b0, ae, dL, b1, dM, dN, dO, b2, au, b3 int32
	var b4, dP, dQ, dR, b5, b6 int32
	var dS, dT, dU, b7, dV, dW, dX, dY, dZ, d0, d1, d2, d3, b8, d4, b9 int64
	var ca, d5, cb, d6, d7, d8, d9, ea, eb, ec, ed, ee, cc, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var cd, ce, cf, cg, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, ch, ci, e2, cj, e3, e4, e5, e6, e7, e8, e9, fa, fb, ck int64
	var cl, cm, cn, fc, fd, fe, ff int64
	co = m.G0
	b = co - 320
	m.G0 = b
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+87)))
	if cq&16 != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < av {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = av + 1
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aw {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw + 1
x:
	B = Fn12723(m, 8)
	a = m.M
	if B == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(B))) = l1
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+292)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = B
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ay
h:
	D = b + 192
	k = b + 264
	cx = m.G0
	c = cx - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19618926
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b7 = 32
	aE = 12
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(int32(4630))<<(uint(b7)%64) | base.I64_extend_i32_u(c+aE)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(b7)%64) | base.I64_extend_i32_u(c+4)
	Fn8591(m, c+52, 16777372, c+64)
	a = m.M
	E = Fn12722(m, aE)
	a = m.M
	if E != 0 {
		goto z
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 320
	return
b:
	if aG == 0 {
		goto a
	}
	if F == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b4 == 0 {
		goto B
	}
	m.T0[b4].(func(*base.Module, int32))(m, F)
	a = m.M
B:
	dP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dP == 0 {
		goto a
	}
	Fn12726(m, F)
	a = m.M
	goto a
c:
	ac = b + 256
	ad = b + 152
	dK = m.G0
	e = dK - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 29
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 19618972
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	cj = 32
	b0 = 12
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = base.I64_extend_i32_u(int32(4630))<<(uint(cj)%64) | base.I64_extend_i32_u(e+b0)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(cj)%64) | base.I64_extend_i32_u(e+4)
	Fn8591(m, e+52, 16777372, e+64)
	a = m.M
	ae = Fn12722(m, b0)
	a = m.M
	if ae != 0 {
		goto C
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 1 < uint32(bF) {
		goto D
	}
	if bF == 0 {
		goto c
	}
	V = b + 224 | 4
	dy = 0
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	if dy < dz {
		goto E
	}
	Fn8601(m, W)
	a = m.M
i:
	bI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bJ == 0 {
		goto F
	}
	X = bI
	bK = bJ
G:
	dA = *(*int32)(unsafe.Add(a, uint32(X)))
	if dA != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[23]))
	if dB < dC {
		goto H
	}
	Fn8601(m, Y)
	a = m.M
f:
	bN = bK + -1
	if bN != 0 {
		X = X + 16
		bK = bN
		goto G
	}
F:
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if dD == 0 {
		goto I
	}
	Fn12725(m, bI)
	a = m.M
I:
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dx
	ci = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e2
	goto a
K:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11121(m, dw, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e1
	dv = m.G0
	h = dv - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 224
	ch = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ch)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ch)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19759576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = az + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aA = Fn3114(m, l1, b+128)
	a = m.M
	if aA != 0 {
		goto J
	}
	aB = b + 24
	cr = m.G0
	af = cr - 16
	m.G0 = af
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	if ct == 2 {
		goto Q
	}
	Fn8564(m, af+15)
	a = m.M
Q:
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	if cs == cu {
		goto R
	}
	Fn8565(m, aB, C)
	a = m.M
S:
	m.G0 = af + 16
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cv
	dS = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = dU
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cw
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	if aD != 0 {
		goto h
	}
	Fn2144(m, l1)
	a = m.M
	goto h
R:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8566(m, aB)
	a = m.M
	goto S
T:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	aG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	F = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9524(m, b+16, l1)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cD != 0 {
		goto U
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d5
	goto b
z:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cy
	dV = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(E))) = dV
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aF)
	cz = Fn8991(m, c+16)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dZ
	cA = Fn10264(m, c+64)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(cz)))
	Fn1102(m, cB, cA)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = d3
	m.G0 = c + 96
	goto T
U:
	G = b + 24
	cE = m.G0
	d = cE - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 26
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19618946
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	cb = 32
	aH = 12
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = base.I64_extend_i32_u(int32(4630))<<(uint(cb)%64) | base.I64_extend_i32_u(d+aH)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(cb)%64) | base.I64_extend_i32_u(d+4)
	Fn8591(m, d+52, 16777372, d+64)
	a = m.M
	H = Fn12722(m, aH)
	a = m.M
	if H != 0 {
		goto V
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	ef = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	I = *(*int32)(unsafe.Add(a, uint32(b)+284))
	n = *(*int32)(unsafe.Add(a, uint32(b)+288))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cK)+84))
	if aK&33554432 != 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aL {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aL + 1
Y:
	q = b + 152
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM + 1
Z:
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto aa
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cF
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(H))) = d6
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aI)
	cG = Fn8991(m, d+16)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ea
	cH = Fn10264(m, d+64)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(cG)))
	Fn1102(m, cI, cH)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = ee
	m.G0 = d + 96
	goto W
X:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cL == 0 {
		goto ab
	}
	if aK&268435456 != 0 {
		goto ac
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if cM&32 != 0 {
		ag = aO
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if aQ == 0 {
		ag = aO
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	ag = base.B2i32(cN != 0)
n:
	if ag != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 19759549
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 19759534
	cO = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 319
	if cO != 2 {
		goto ae
	}
	aY = 20539712
af:
	ah = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aZ + 1
ag:
	r = b + 152
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0 + 1
ah:
	K = Fn12722(m, 8)
	a = m.M
	if K != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(J))) = l1
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aN)
	goto aj
ak:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[23]))
	if dt < du {
		goto al
	}
	Fn8601(m, n)
	a = m.M
	goto b
ab:
	U = Fn12723(m, 8)
	a = m.M
	if U == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(U))) = 19589688
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	goto c
ac:
	T = Fn12723(m, 8)
	a = m.M
	if T == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(T))) = 19611787
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	goto c
ad:
	s = b + 16
	cY = m.G0
	t = cY - 48
	m.G0 = t
	a2 = Fn501(m, l1)
	a = m.M
	if -1 < a2 {
		goto am
	}
	L = Fn4125(m)
	a = m.M
	if L == 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c0 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c0 == 2 {
		goto ao
	}
	Fn8564(m, t+47)
	a = m.M
ao:
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
	if cZ == c1 {
		goto ap
	}
	Fn8565(m, t+8, L)
	a = m.M
aq:
	N = t + 8
	em = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ep
	a3 = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	m.G0 = t + 48
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a4 != 0 {
		goto as
	}
	ai = c2
at:
	if a4 == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c3 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aj == 0 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a5 == 0 {
		goto av
	}
	m.T0[a5].(func(*base.Module, int32))(m, aj)
	a = m.M
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if c4 != 0 {
		Fn12726(m, aj)
		a = m.M
	}
d:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	if uint32(ai) < 2 {
		goto o
	}
	Fn9525(m, b+8, b+16, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak == -1 {
		goto o
	}
	if ak != 0 {
		goto M
	}
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	i = b + 16
	cP = 20539708
	aR = b + 224
	cQ = 0
	cR = m.G0
	g = cR - 64
	m.G0 = g
	aS = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cQ
	aT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	eg = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eg
	cS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cS
	aU = 20539712
	cT = *(*int32)(unsafe.Add(a, _consts[27]))
	if cT != 2 {
		goto aw
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aU
	Fn4273(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = aS
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cU == aV {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 64
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cW != 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = cX
	goto af
aw:
	Fn9145(m, g+24, cP, g)
	a = m.M
	eh = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if eh == 1 {
		ei = *(*int64)(unsafe.Add(a, uint32(g)+56))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = ei
		ej = *(*int64)(unsafe.Add(a, uint32(g)+48))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = ek
		el = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = el
		*(*int32)(unsafe.Add(a, uint32(i))) = 1
		goto j
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	cV = *(*int32)(unsafe.Add(a, _consts[29]))
	if cV != 0 {
		goto ax
	}
	aX = aW
ay:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aX
	goto j
ax:
	aX = aU
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(K))) = l1
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a1)
	goto az
ap:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a2
	a3 = 0
	goto ar
an:
	Fn8566(m, t+8)
	a = m.M
	goto aq
as:
	ai = 0
	goto at
au:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(c5 < c6) {
		Fn8601(m, u)
		a = m.M
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
	goto d
o:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = et
	v = b + 16
	c7 = m.G0
	w = c7 - 48
	m.G0 = w
	a9 = Fn571(m, l1)
	a = m.M
	if a9 == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a9
	ba = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	m.G0 = w + 48
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if db != 1 {
		goto aC
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	goto e
aD:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	O = Fn4125(m)
	a = m.M
	if O == 0 {
		goto aE
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c9 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c9 == 2 {
		goto aF
	}
	Fn8564(m, w+47)
	a = m.M
aF:
	da = *(*int32)(unsafe.Add(a, _consts[25]))
	if c8 == da {
		goto aD
	}
	Fn8565(m, w+8, O)
	a = m.M
aG:
	P = w + 8
	eu = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ex
	ba = 1
	goto aB
aE:
	Fn8566(m, w+8)
	a = m.M
	goto aG
aC:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = 4
	bc = b + 224 | bb
	x = b + 256 | bb
	Q = b + 192
k:
	j = b + 184
	bd = 0
	dc = m.G0
	f = dc - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bd
	be = Fn597(m, o, f+8)
	a = m.M
	if be < bd {
		goto aH
	}
	if be != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
p:
	m.G0 = f + 96
	bf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bf == 2 {
		goto aJ
	}
	if bf&1 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	eK = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eN
l:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	S = f + 56
	eC = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = eJ
	dh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = dh
	goto p
aL:
	Fn8566(m, f+56)
	a = m.M
	goto q
aM:
	Fn8565(m, f+56, R)
	a = m.M
	goto q
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto p
aH:
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		goto aL
	}
	dd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	de = *(*int32)(unsafe.Add(a, _consts[24]))
	if de == 2 {
		goto aN
	}
	Fn8564(m, f+95)
	a = m.M
aN:
	df = *(*int32)(unsafe.Add(a, _consts[25]))
	if dd != df {
		goto aM
	}
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	al = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(al) < 2 {
		goto aP
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bo != al {
		ao = bo
		goto r
	}
	am = b + 224
	dk = m.G0
	z = dk - 16
	m.G0 = z
	bp = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if uint32(bp) < 2 {
		br = bp
		goto aQ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bq < 0 {
		goto aR
	}
	br = bq
aQ:
	Fn9525(m, z+8, am, int32(1)<<(uint(32-base.I32_clz(br))%32))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if an == -1 {
		goto aS
	}
	if an != 0 {
		goto aT
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	p = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9524(m, b+256, p)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dj != 1 {
		goto aO
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
	goto l
aJ:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto s
	}
	Fn2144(m, o)
	a = m.M
s:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cg
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cd
	if aJ == bi {
		goto b
	}
	if I == 0 {
		goto ak
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if bj == 0 {
		goto aU
	}
	m.T0[bj].(func(*base.Module, int32))(m, I)
	a = m.M
aU:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if di == 0 {
		goto b
	}
	Fn12726(m, I)
	a = m.M
	goto b
t:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
	goto k
aP:
	if al != 1 {
		as = b + 252
		bv = 0
		bw = bc
		goto u
	}
	aq = b + 224
	do = m.G0
	A = do - 16
	m.G0 = A
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	if uint32(bs) < 2 {
		bu = bs
		goto aV
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bt < 0 {
		goto aW
	}
	bu = bt
aV:
	Fn9525(m, A+8, aq, int32(1)<<(uint(32-base.I32_clz(bu))%32))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ar == -1 {
		goto aX
	}
	if ar != 0 {
		goto aY
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ap = dn + ao*24
	eS = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ao + 1
	goto t
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ao = dm
	goto r
aT:
	dl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8571(m, an, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.G0 = z + 16
	goto aZ
u:
	at = bw + bv*24
	eV = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(at))) = eX
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ds + 1
	goto t
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+232))
	as = bc
	bv = dq
	bw = dr
	goto u
aY:
	dp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8571(m, ar, dp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = A + 16
	goto a0
al:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
D:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bP == 0 {
		goto a1
	}
	y = bO
	bQ = bP
a2:
	dE = 0
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dF = *(*int32)(unsafe.Add(a, _consts[23]))
	if dE < dF {
		goto a3
	}
	Fn8601(m, Z)
	a = m.M
m:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bU == 0 {
		goto a4
	}
	aa = bT
	bV = bU
a5:
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dG != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[23]))
	if dH < dI {
		goto a6
	}
	Fn8601(m, ab)
	a = m.M
g:
	bY = bV + -1
	if bY != 0 {
		aa = aa + 16
		bV = bY
		goto a5
	}
a4:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if dJ == 0 {
		goto a7
	}
	Fn12725(m, bT)
	a = m.M
a7:
	bZ = bQ + -1
	if bZ != 0 {
		y = y + 24
		bQ = bZ
		goto a2
	}
a1:
	Fn12726(m, bO)
	a = m.M
	goto c
E:
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto i
	}
	Fn2144(m, W)
	a = m.M
	goto i
H:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto f
	}
	Fn2144(m, Y)
	a = m.M
	goto f
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto m
	}
	Fn2144(m, Z)
	a = m.M
	goto m
a6:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto g
	}
	Fn2144(m, ab)
	a = m.M
	goto g
a8:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	fc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	b2 = 19619024
	au = 3
	b3 = b + 16
	Fn9527(m, l0+8, 19619048, 15, b2, au, b2, au, b3, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9528(m, b3)
	a = m.M
	goto a
C:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dL
	e3 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(ae))) = e3
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(b1)
	dM = Fn8991(m, e+16)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = e7
	dN = Fn10264(m, e+64)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(dM)))
	Fn1102(m, dO, dN)
	a = m.M
	e8 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ac))) = fb
	m.G0 = e + 96
	goto a8
A:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(dQ < dR) {
		Fn8601(m, l)
		a = m.M
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
}
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, ag, cA, cB, cC, cD, H, ah, aC, cE, aD, aE, aF, aG, aH int32
	var aI, cF, ai, aj, aJ, aK, aL, cG, cH, cI, cJ, aM, aN, f, e, cK int32
	var aO, w, cL, cM, aP, aQ, I, aR, aS, ak, aT, cN, aU, cO, cP, cQ int32
	var al, am, cR, cS, cT, cU, cV, aV, q, g, x, y, aW, l, z, aX int32
	var n, an, cW, cX, ao, cY, cZ, c0, c1, c2, aY, aZ, c3, a0, c4, c5 int32
	var c6, c7, a1, a2, a3, c8, a4, c9, da, db, dc, a5, a6, a7, dd, a8 int32
	var de, df, dg, dh, a9, ba, bb, di, bc, dj, dk, dl, dm, bd, be, bf int32
	var dn, bg, do, dp, dq, dr, bh, bi, bj, ds, bk, dt, du, dv, dw, dx int32
	var bl, dy, bm, ap, A, bn, o, bo, dz, bp, dA, dB, dC, dD, bq, br int32
	var aq, dE, dF, ar, dG, dH, as, dI, h, dJ, dK, dL, dM, dN, bs, at int32
	var r, bt, au, av, dO, dP, dQ, aw, bu, J, K, dR, dS, dT, s, bv int32
	var bw, dU, dV, dW, L, dX, bx, dY, B, N, dZ, O, d0, by, d1, t int32
	var bz, d2, bA, d3, bB, bC, bD, d4, d5, d6, d7, C, P, Q, R, d8 int32
	var d9, bE, bF, D, E, F, c, bG, bH, bI, ax, bJ, ea, eb, ay, bK int32
	var ec, S, bL, bM, T, bN, bO, U, V, bP, bQ, bR, bS, ed, ee, W int32
	var bT, bU, X, bV, bW, d, bX, bY, bZ, az, b0, ef, eg, aA, b1, eh int32
	var Y, b2, b3, Z, b4, b5, aa, ab, b6, b7, b8, b9, ei, ej, ac, ca int32
	var cb, ad, cc, cd, ce, cf, cg, ch, ci, i, j, k, cj, ck, cl, cm int32
	var ae, G, u, ek, el, cn, af, co, cp, em, en, eo, v, aB, ep, eq int32
	var p, er, es, et, eu, cq, cr, cs, ct, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, cu, cv, cw, cx, cy, eX int64
	_, _ = cE, ep
	cz = m.G0
	b = cz - 736
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	if ag <= -1 {
		goto J
	}
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ag + 1
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cB == cA {
		goto K
	}
	cC = 0
	cD = m.G0
	H = cD - 16
	m.G0 = H
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ah == 1 {
		goto L
	}
	aC = ah
M:
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(aC)
	if ah != 1 {
		goto c
	}
	cE = 0
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(H)+15)) = uint8(aD)
	if aD == aE {
		goto N
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	if aG == aF {
		goto O
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	cF = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[32])) = aH
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(aH)
	ai = aF
P:
	aj = *(*int32)(unsafe.Add(a, uint32(aI+ai)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK
	if aK != 0 {
		goto x
	}
	Fn2144(m, aj)
	a = m.M
x:
	aL = ai + 4
	if aG<<2 != aL {
		ai = aL
		goto P
	}
	if cF == 0 {
		goto c
	}
	Fn12725(m, aI)
	a = m.M
c:
	m.G0 = H + 16
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn8626(m, b+464, 19593516, l1, l2, l3, b, 15)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if er != 1 {
		goto Q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	ae = cJ
	G = cI
	u = cH
d:
	if ae != 1 {
		goto R
	}
	if G != 0 {
		goto S
	}
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[3]))
	cn = el + 88
	af = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = u
	if af == ek {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto e
	}
	Fn2144(m, af)
	a = m.M
e:
	aB = 0
y:
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eq + -1
	m.G0 = b + 736
	return aB
a:
	if n == 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
g:
	ae = i
	G = j
	u = k
	goto d
z:
	if o == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	i = ce
	j = cf
	k = cg
	goto a
A:
	at = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == at {
		au = at
		goto B
	}
	if r == 20198636 {
		au = at
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bt + 1
T:
	au = r
B:
	if q == 0 {
		bu = r
		goto C
	}
	av = 1
	switch g {
	case 0:
		J = av
		K = g
		goto i
	default:
	case 4:
		goto U
	case 6:
		goto V
	}
D:
	aw = Fn12723(m, g)
	a = m.M
	if aw == 0 {
		goto W
	}
	if g == 0 {
		goto X
	}
	base.MemoryCopy(m, aw, q, g)
X:
	J = aw
	K = g
i:
	dR = *(*int32)(unsafe.Add(a, _consts[30]))
	if dR == 2 {
		goto Y
	}
	dS = 0
	dT = m.G0
	s = dT - 16
	m.G0 = s
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dS
	bw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 735
	dU = *(*int32)(unsafe.Add(a, _consts[30]))
	if dU != 2 {
		goto Z
	}
	Fn4273(m, bw)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bv
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dW == dV {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = s + 16
Y:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cy
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+680)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+664)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(b)+663)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+662)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(b)+661)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+660)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(b)+659)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(b)+658)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(b)+657)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 20539240
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+620)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cy
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = dX
	bx = b + 688
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = b + 60
	N = b + 464
	dZ = m.G0
	O = dZ - 16
	m.G0 = O
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+198)))
	if d0 != 0 {
		goto aa
	}
	Fn8828(m, bx, dY+8, B, N)
	a = m.M
ab:
	m.G0 = O + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if d4 != 1 {
		goto ac
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+716))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	D = d7
	E = d6
	F = d5
b:
	c = b + 464
	bG = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bH == 0 {
		goto ad
	}
	bI = bH
	ax = bG
ae:
	Fn8798(m, ax)
	a = m.M
	bJ = bI + -1
	if bJ != 0 {
		bI = bJ
		ax = ax + 36
		goto ae
	}
ad:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ea == 0 {
		goto af
	}
	Fn12725(m, bG)
	a = m.M
af:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if eb == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto j
	}
	bK = ay << 3
	if bK+ay == -17 {
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, ec-bK+-8)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if S == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto k
	}
	Fn2144(m, S)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if T == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto l
	}
	Fn2144(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)+164))
	V = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if V == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto m
	}
	Fn2144(m, V)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto n
	}
	Fn2144(m, U)
	a = m.M
n:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if ed < 1 {
		goto ag
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Fn12725(m, ee)
	a = m.M
ag:
	W = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if W == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto o
	}
	Fn2144(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if X == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bW
	if bW != 0 {
		goto p
	}
	Fn2144(m, X)
	a = m.M
p:
	ae = D
	G = E
	u = F
	goto d
ah:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+702)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+694)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cx
	Fn8641(m, b+432, 19593090, 25, b+464)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+448))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+452))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+456))
	ce = dL
	cf = dM
	cg = dN
	goto z
ai:
	dK = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(dK)
	bs = 2
	goto A
aj:
	dI = m.G0
	h = dI - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19759420
	dJ = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dH = m.G0
	as = dH - 16
	m.G0 = as
	if ag != -1 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, as+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aC = cC
	goto M
O:
	cG = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(cG)
	goto c
N:
	Fn10203(m, H+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN == aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto al
	}
	if f != 20198636 {
		goto am
	}
	al = 0
	am = f
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	q = al
	g = am
ao:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == x {
		l = x
		goto F
	}
	if y == 20198636 {
		l = 0
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
ap:
	l = y
F:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		n = x
		goto G
	}
	if z == 20198636 {
		n = x
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
aq:
	n = z
G:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto ar
	}
	if an != 20198636 {
		goto as
	}
	ao = 2
at:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(ao)
	aY = ao
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aZ == 0 {
		goto av
	}
	Fn8690(m, b+464, aZ)
	a = m.M
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if c3 != 0 {
		goto aw
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+145)) = uint8(a0)
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(c4)
	a2 = a0
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a3 == 0 {
		goto ay
	}
	Fn8690(m, b+464, a3)
	a = m.M
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if c8 != 0 {
		goto az
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(a4)
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(c9)
	a6 = a4
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a7 == 0 {
		goto aB
	}
	Fn8690(m, b+464, a7)
	a = m.M
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if dd != 0 {
		goto aC
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(a8)
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(de)
	ba = a8
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb == 0 {
		goto aE
	}
	Fn8690(m, b+464, bb)
	a = m.M
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if di != 0 {
		goto aF
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(bc)
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(dj)
	be = bc
aG:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bf == 0 {
		goto aH
	}
	Fn8690(m, b+464, bf)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if dn != 0 {
		goto aI
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(bg)
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(do)
	bi = bg
aJ:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bj == 0 {
		goto aK
	}
	Fn9548(m, b+464, bj)
	a = m.M
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if ds != 0 {
		goto aL
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+466)))
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(bk)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+345)) = uint8(dt)
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(du)
	bm = bk
aM:
	ap = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == ap {
		o = ap
		goto H
	}
	if A == 20198636 {
		o = ap
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
aN:
	o = A
H:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bo == 0 {
		goto aO
	}
	Fn8690(m, b+464, bo)
	a = m.M
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if dz != 0 {
		goto aP
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+385)) = uint8(bp)
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(dA)
	br = bp
aQ:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq == 0 {
		goto ai
	}
	if aq != 20198636 {
		goto aR
	}
	ar = 2
aS:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(b)+425)) = uint8(ar)
	bs = ar
	goto A
al:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	q = aV
	g = f
	goto ao
aT:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cS
	es = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+484))
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cR
	Fn8641(m, b+72, 19775827, 4, b+688)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = cV
	G = cU
	u = cT
	goto d
am:
	e = b + 464
	cK = m.G0
	aO = 16
	w = cK - aO
	m.G0 = w
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+87)))
	if cM&aO != 0 {
		goto aU
	}
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aP + 1
aV:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
aW:
	I = Fn12722(m, 8)
	a = m.M
	if I == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
aY:
	m.G0 = w + 16
	cO = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if cO != 0 {
		goto aT
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+468))
	al = cQ
	am = cP
	goto an
aX:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ak
	aT = Fn3114(m, f, w+12)
	a = m.M
	if aT == ak {
		goto aZ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	aU = ak
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	goto aY
aZ:
	Fn8616(m, b+472)
	a = m.M
	aU = 1
	goto a0
ar:
	c2 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(c2)
	aY = 2
	goto au
a1:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+702)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+694)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	Fn8641(m, b+112, 19592976, 8, b+464)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = cZ
	j = c0
	k = c1
	goto a
as:
	Fn8690(m, b+464, an)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if cW != 0 {
		goto a1
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	ao = cX
	goto at
av:
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(a1)
	a2 = a1
	goto ax
aw:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ey
	Fn8641(m, b+152, 19592984, 13, b+688)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	i = c5
	j = c6
	k = c7
	goto a
ay:
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+184)) = uint16(a5)
	a6 = a5
	goto aA
az:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eC
	Fn8641(m, b+192, 19592997, 16, b+688)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+208))
	db = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	i = da
	j = db
	k = dc
	goto a
aB:
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(a9)
	ba = a9
	goto aD
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eG
	Fn8641(m, b+232, 19593013, 12, b+688)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	i = df
	j = dg
	k = dh
	goto a
aE:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(bd)
	be = bd
	goto aG
aF:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eK
	Fn8641(m, b+272, 19593025, 23, b+688)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i = dk
	j = dl
	k = dm
	goto a
aH:
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(bh)
	bi = bh
	goto aJ
aI:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eO
	Fn8641(m, b+312, 19593048, 10, b+688)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+336))
	i = dp
	j = dq
	k = dr
	goto a
aK:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(bl)
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+344)) = uint16(dy)
	bm = bl
	goto aM
aL:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eS
	Fn8641(m, b+352, 19593058, 8, b+688)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+376))
	i = dv
	j = dw
	k = dx
	goto a
aO:
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(bq)
	br = bq
	goto aQ
aP:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eW
	Fn8641(m, b+392, 19593074, 16, b+688)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ce = dB
	cf = dC
	cg = dD
	goto z
aR:
	Fn8690(m, b+464, aq)
	a = m.M
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if dE != 0 {
		goto ah
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	ar = dF
	goto aS
ak:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	J = bu
	K = -2147483648
	goto i
V:
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if dP^1752463728|(dQ^28271) == 0 {
		bu = av
		goto C
	}
	goto D
U:
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if dO != 1852797802 {
		goto D
	}
	J = av
	K = -2147483647
	goto i
W:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8704(m, s+4)
	a = m.M
	goto E
aa:
	by = *(*int32)(unsafe.Add(a, uint32(N)+180))
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	t = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = t
	d2 = Fn8694(m, by, B, O+12)
	a = m.M
	bA = d2 & 255
	if bA != 39 {
		bB = bA
		goto a3
	}
	d3 = Fn8695(m, by, B)
	a = m.M
	bB = d3 & 255
a3:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto I
	}
	Fn2144(m, t)
	a = m.M
I:
	Fn8696(m, bx, bB, B, N)
	a = m.M
	goto ab
a4:
	d = b + 464
	bX = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if bY == 0 {
		goto a5
	}
	bZ = bY
	az = bX
a6:
	Fn8798(m, az)
	a = m.M
	b0 = bZ + -1
	if b0 != 0 {
		bZ = b0
		az = az + 36
		goto a6
	}
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if ef == 0 {
		goto a7
	}
	Fn12725(m, bX)
	a = m.M
a7:
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if eg == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA == 0 {
		goto q
	}
	b1 = aA << 3
	if b1+aA == -17 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, eh-b1+-8)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if Y == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto r
	}
	Fn2144(m, Y)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if Z == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5
	if b5 != 0 {
		goto s
	}
	Fn2144(m, Z)
	a = m.M
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+164))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if ab == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto t
	}
	Fn2144(m, ab)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		goto u
	}
	Fn2144(m, aa)
	a = m.M
u:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if ei < 1 {
		goto a8
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+172))
	Fn12725(m, ej)
	a = m.M
a8:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if ac == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto v
	}
	Fn2144(m, ac)
	a = m.M
v:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ad == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto w
	}
	Fn2144(m, ad)
	a = m.M
w:
	aB = C
	goto y
ac:
	C = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn8697(m, b+688, b+608)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if eX != 1 {
		goto a4
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+720))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+716))
	R = *(*int32)(unsafe.Add(a, uint32(b)+712))
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(d8 < d9) {
		Fn8601(m, C)
		a = m.M
		D = R
		E = Q
		F = P
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		D = R
		E = Q
		F = P
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		D = R
		E = Q
		F = P
		goto b
	}
	Fn2144(m, C)
	a = m.M
	D = R
	E = Q
	F = P
	goto b
R:
	eo = m.G0
	v = eo - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(v))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(v)
	Fn8594(m, 16780778, v+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	em = *(*int32)(unsafe.Add(a, uint32(u+4)))
	en = *(*int32)(unsafe.Add(a, uint32(u+12)))
	Fn8567(m, G, em, en)
	a = m.M
	aB = 0
	goto y
}
func Fn10013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, dw, b, dx, dy, be, dz, dA, s, bf, bg, dB, dC, dD, dE, bh int32
	var B, dF, c, aH, bi, bj, t, dG, C, bk, bl, bm, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, aI, aJ, aK, aL, aM, aN, aO, bn, dP, H, bo, bp int32
	var bq, I, br, P, dQ, D, bs, aP, Q, aQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, R, bt, bu, d0, u, aR, bv, aS, bw, d1, bx, aT, aU int32
	var d2, d3, d4, d5, d6, S, T, by, bz, bA, bB, bC, aV, E, aW, aX int32
	var aY, aZ, a0, bD, bE, bF, U, bG, V, bH, bI, bJ, J, bK, bL, a1 int32
	var bM, F, d7, K, d8, d9, bN, ea, a2, bO, a3, bP, a4, a5, eb, bQ int32
	var bR, bS, bT, W, X, bU, a6, ec, ed, ee, bV, ef, eg, v, bW, bX int32
	var eh, ei, ej, ek, bY, j, el, bZ, em, d, b0, Y, en, eo, ep, Z int32
	var eq, er, es, aa, et, b1, b2, b3, b4, eu, ev, ew, b5, w, b6, ex int32
	var L, ey, ab, ez, x, a7, b7, eA, b8, a8, eB, eC, eD, eE, b9, ac int32
	var ca, cb, cc, cd, ce, eF, eG, eH, ad, ae, eI, eJ, eK, eL, cf, eM int32
	var eN, y, cg, ch, eO, eP, eQ, eR, ci, n, cj, ck, eS, g, cl, af int32
	var eT, ag, eU, eV, eW, eX, ah, eY, eZ, cm, cn, co, e0, a9, o, e1 int32
	var cp, e2, h, cq, ai, e3, aj, e4, e5, e6, e7, ak, e8, e9, cr, cs int32
	var ct, fa, fb, al, fc, fd, fe, cu, ff, fg, z, cv, cw, fh, fi, fj int32
	var fk, cx, k, fl, cy, fm, e, cz, am, fn, fo, fp, an, fq, fr, fs int32
	var ao, ft, cA, cB, cC, cD, fu, fv, fw, cE, cF, cG, ap, cH, cI, N int32
	var cJ, cK, fx, fy, fz, fA, fB, fC, cL, fD, fE, A, cM, cN, fF, fG int32
	var fH, fI, cO, l, fJ, cP, fK, f, cQ, aq, fL, fM, fN, ar, fO, fP int32
	var fQ, as, fR, cR, cS, cT, cU, fS, fT, fU, ba, cV, cW, cX, at, cY int32
	var cZ, c0, fV, fW, fX, p, fY, fZ, G, f0, f1, c1, f2, c2, f3, i int32
	var c3, au, f4, av, f5, f6, f7, f8, aw, f9, ga, c4, c5, c6, gb, bb int32
	var c7, c8, c9, ax, da, db, dc, gc, gd, ge, gf, dd, de, df, ay, dg int32
	var gg, gh, dh, di, gi, r, gj, gk, az, dj, dk, dl, O, dm, dn, aA int32
	var aB, aC, aD, aE, aF, do, dp int32
	var dq, gl, gm, gn, gp, gq, gr, gs, bc, gt, bd, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, dr, ds, dt, du, dv, aG int64
	_, _, _, _, _ = ec, eJ, fc, fA, fY
	q = 0
	dq = 0
	dw = m.G0
	b = dw - 336
	m.G0 = b
	gl = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = gl
	dx = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if dx == 2 {
		bh = 20509828
		goto C
	}
	dy = 20509824
	be = b + 288
	dz = 0
	dA = m.G0
	s = dA - 32
	m.G0 = s
	bf = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dz
	bg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bf
	dB = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dB
	gm = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gm
	dC = *(*int32)(unsafe.Add(a, _consts[36]))
	if dC != 2 {
		goto D
	}
	Fn4273(m, bg)
	a = m.M
	dD = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bf
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dE == dD {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = s + 32
	bh = 20509828
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+24, B, bh)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dF != 1 {
		goto E
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 336
	return
D:
	Fn8670(m, dy, s+8)
	a = m.M
	goto m
F:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		bj = aH
		goto G
	}
	bi = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	bj = bi
G:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto H
	}
	aI = l3
	aJ = bj
	aK = q
	aL = q
	bc = dq
	aM = q
	aN = q
	aO = q
I:
	if 1073741823 < aJ {
		goto n
	}
	bn = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
	if t != 0 {
		aA = aI
		aB = aK
		aC = aL
		aG = bc
		aD = aM
		aE = aN
		aF = aO
		goto b
	}
J:
	a1 = 0
	bM = 4
	bS = a1
	bT = 1
	W = a1
	X = bM
	bU = bM
	a6 = a1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	ec = 0
	gv = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = gv
	ed = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if ed == 2 {
		bY = 20509892
		goto L
	}
	ee = 20509888
	bV = b + 288
	ef = 0
	eg = m.G0
	v = eg - 32
	m.G0 = v
	bW = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ef
	bX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = bX
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bW
	eh = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = eh
	gw = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gw
	ei = *(*int32)(unsafe.Add(a, _consts[38]))
	if ei != 2 {
		goto M
	}
	Fn4273(m, bX)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bW
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ek == ej {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = v + 32
	bY = 20509892
L:
	j = b + 24
	el = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = 0
	em = m.G0
	d = em - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bZ
	b0 = Fn1799(m, B, el, d+8)
	a = m.M
	if b0 < bZ {
		goto N
	}
	if b0 == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, Y)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if en == 0 {
		goto P
	}
	gx = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = gz
	eo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = ep
	b2 = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b1
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto c
	}
	Fn2144(m, Y)
	a = m.M
c:
	m.G0 = d + 96
	eu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eu != 1 {
		goto R
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gG
	ev = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ew
p:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gj != 0 {
		gk = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12726(m, gk)
		a = m.M
	}
	if bT != 0 {
		goto S
	}
	az = X
	dj = W
T:
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl + -1
	if dl != 1 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn9752(m, O+8)
	a = m.M
	if O == -1 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dm + -1
	if dm != 1 {
		goto i
	}
	Fn12725(m, O)
	a = m.M
i:
	dn = dj + -1
	if dn != 0 {
		az = az + 4
		dj = dn
		goto T
	}
S:
	if a6 != 0 {
		Fn12726(m, X)
		a = m.M
	}
j:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto a
	}
U:
	Fn2144(m, c)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto j
q:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dv
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dv
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = du
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if ad == 0 {
		goto p
	}
	Fn12726(m, ae)
	a = m.M
	goto p
V:
	gi = m.G0
	r = gi - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	dr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dr | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dr | base.I64_extend_i32_u(r+8)
	Fn8594(m, 17041686, r+16, 19608064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8571(m, 4, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	F = E << 3
	if 2147483645 <= uint32(F) {
		goto X
	}
	if F != 0 {
		goto Z
	}
	bO = 0
	a3 = 4
aa:
	bP = E
	a4 = a3
	a5 = U
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(a5)))
	bQ = 8
	Fn9805(m, b, eb+bQ)
	a = m.M
	gu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = gu
	bR = bP + -1
	if bR != 0 {
		bP = bR
		a4 = a4 + bQ
		a5 = a5 + 4
		goto ab
	}
	bS = bO
	bT = 0
	W = E
	X = U
	bU = a3
	a6 = bG
	goto K
n:
	if t != 0 {
		aA = aI
		aB = aK
		aC = aL
		aG = bc
		aD = aM
		aE = aN
		aF = aO
		goto b
	}
	goto J
ac:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = Fn12723(m, 16)
	a = m.M
	if H == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(t) < uint32(bp) {
		goto ad
	}
	bq = bp
ae:
	if uint32(bq) < 2 {
		bA = bo
		bB = H
		bC = q
		goto r
	}
	I = 1
	br = H
	P = 4
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(dQ+P)))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
	Fn9804(m, b+24, b+248, l2, l3)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		aQ = aP
		goto s
	}
	Q = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	if Q != 0 {
		aQ = Q
		goto s
	}
	Fn2144(m, D)
	a = m.M
	aQ = Q
s:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR != 1 {
		goto ah
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aV = dW
	E = I
	aW = dS
	aX = dT
	bd = gt
	aY = dU
	aZ = dV
	a0 = dX
	bD = 1
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bD == 0 {
		goto Y
	}
	V = U
	bH = E
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ + -1
	if bJ != 1 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn9752(m, J+8)
	a = m.M
	if J == -1 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bK + -1
	if bK != 1 {
		goto k
	}
	Fn12725(m, J)
	a = m.M
k:
	bL = bH + -1
	if bL != 0 {
		V = V + 4
		bH = bL
		goto aj
	}
	if bG == 0 {
		aA = aV
		aB = aW
		aC = aX
		aG = bd
		aD = aY
		aE = aZ
		aF = a0
		goto b
	}
	Fn12726(m, U)
	a = m.M
	aA = aV
	aB = aW
	aC = aX
	aG = bd
	aD = aY
	aE = aZ
	aF = a0
	goto b
H:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(dG)))
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bk + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	Fn9804(m, b+24, b+248, l2, l3)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto u
	}
	Fn2144(m, C)
	a = m.M
u:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dH != 1 {
		goto ac
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = dM
	aJ = dO
	aK = dI
	aL = dJ
	bc = gs
	aM = dK
	aN = dL
	aO = dN
	goto I
r:
	aV = l3
	E = bA
	aW = q
	aX = q
	bd = dq
	aY = bB
	aZ = bC
	a0 = q
	bD = 0
	goto ai
ad:
	bq = t
	goto ae
al:
	bA = T
	bB = S
	bC = aQ
	goto r
ah:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if I != dZ {
		S = br
		goto v
	}
	R = b + 288
	bt = 1
	bu = 4
	d0 = m.G0
	u = d0 - 16
	m.G0 = u
	aR = bt + I
	if uint32(bt) <= uint32(aR) {
		goto am
	}
	bv = 0
	Fn8633(m, bv, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(S+P))) = dY
	T = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = T
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(t) < uint32(by) {
		goto an
	}
	bz = by
ao:
	if uint32(T) < uint32(bz) {
		I = T
		br = S
		P = P + 4
		goto af
	}
	goto al
ap:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	S = d6
	goto v
am:
	aS = 4
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bx = bw << 1
	if uint32(aR) < uint32(bx) {
		goto aq
	}
	aT = aR
ar:
	if uint32(aT) < uint32(aS) {
		goto as
	}
	aU = aT
at:
	Fn8635(m, u+aS, bw, d1, aU, bu, bu)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if d2 != 1 {
		goto au
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, d3, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aT = bx
	goto ar
as:
	aU = aS
	goto at
au:
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d5
	m.G0 = u + 16
	goto ap
an:
	bz = t
	goto ao
Z:
	d7 = m.G0
	K = d7 - 16
	m.G0 = K
	if 4 <= uint32(F) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	d8 = Fn12730(m, K+12, 4, F)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if d8 != 0 {
		goto aw
	}
	bN = d9
ax:
	a2 = bN
ay:
	m.G0 = K + 16
	if a2 == 0 {
		goto W
	}
	bO = E
	a3 = a2
	goto aa
av:
	ea = Fn12722(m, F)
	a = m.M
	a2 = ea
	goto ay
aw:
	bN = 0
	goto ax
M:
	Fn8670(m, ee, v+8)
	a = m.M
	goto o
az:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	et = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	b1 = et
	b2 = 0
	goto Q
O:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto c
N:
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto aA
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	er = *(*int32)(unsafe.Add(a, _consts[24]))
	if er == 2 {
		goto aB
	}
	Fn8564(m, d+95)
	a = m.M
aB:
	es = *(*int32)(unsafe.Add(a, _consts[25]))
	if eq == es {
		goto az
	}
	Fn8565(m, d+56, Z)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	aa = d + 56
	gA = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gD
	goto c
aA:
	Fn8566(m, d+56)
	a = m.M
	goto aC
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b6 != 0 {
		goto aD
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cc = w
	cd = ex
aE:
	ce = b + 24
	Fn9373(m, ce, cd, cc, 19774836, 2)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eF
	gH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+288)
	Fn8591(m, ce, 16968073, b+248)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eG != 0 {
		eH = *(*int32)(unsafe.Add(a, uint32(b)+292))
		Fn12726(m, eH)
		a = m.M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = 0
	gI = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = gI
	eK = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if eK == 2 {
		ci = 20506260
		goto aF
	}
	eL = 20506256
	cf = b + 288
	eM = 0
	eN = m.G0
	y = eN - 32
	m.G0 = y
	cg = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eM
	ch = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ch
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cg
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eO
	gJ = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gJ
	eP = *(*int32)(unsafe.Add(a, _consts[40]))
	if eP != 2 {
		goto aG
	}
	Fn4273(m, ch)
	a = m.M
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cg
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eR == eQ {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = y + 32
	ci = 20506260
aF:
	n = b + 288
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = 0
	eS = m.G0
	g = eS - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ck
	cl = Fn1799(m, B, cj, g+44)
	a = m.M
	if cl < ck {
		goto aH
	}
	if cl == 0 {
		goto aI
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, af)
	a = m.M
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eT == 0 {
		goto aJ
	}
	gK = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gN
	cm = 1
aK:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = co
	if co != 0 {
		goto d
	}
	Fn2144(m, af)
	a = m.M
d:
	m.G0 = g + 96
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if e0 != 1 {
		goto aL
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gV
	goto q
aD:
	L = b5 + 1
	if uint32(w) < uint32(L) {
		goto V
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != ey {
		goto x
	}
	ab = b + 12
	ez = m.G0
	x = ez - 16
	m.G0 = x
	a7 = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b8 = b7 << 1
	if uint32(a7) < uint32(b8) {
		goto aM
	}
	a8 = a7
aN:
	Fn11339(m, x+a7, b7, eA, a8, 4, 8)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eB != 1 {
		goto aO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, eC, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = b9 + L<<3
	if uint32(w) <= uint32(L) {
		goto y
	}
	ca = (w - L) << 3
	if ca == 0 {
		goto y
	}
	base.MemoryCopy(m, ac+8, ac, ca)
y:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(ac))) = 19577860
	cb = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = cb
	cd = b9
	goto aE
aM:
	a8 = b8
	goto aN
aO:
	eE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = eE
	m.G0 = x + 16
	goto x
aG:
	Fn8670(m, eL, y+8)
	a = m.M
	goto w
aP:
	Fn8570(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(eZ)
	cm = 0
	goto aK
aI:
	eY = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eY)
	goto d
aH:
	ag = Fn4125(m)
	a = m.M
	if ag == 0 {
		goto aQ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eV = *(*int32)(unsafe.Add(a, _consts[24]))
	if eV == 2 {
		goto aR
	}
	Fn8564(m, g+95)
	a = m.M
aR:
	eW = *(*int32)(unsafe.Add(a, _consts[25]))
	if eU == eW {
		goto aP
	}
	Fn8565(m, g+56, ag)
	a = m.M
aS:
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eX)
	ah = g + 56
	gO = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gR
	goto d
aQ:
	Fn8566(m, g+56)
	a = m.M
	goto aS
aL:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if l2 == 0 {
		al = a9
		goto z
	}
	if a9&255 != 2 {
		al = a9
		goto z
	}
	o = b + 248
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cp = 0
	e2 = m.G0
	h = e2 - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cp
	cq = Fn1799(m, e1, cj, h+44)
	a = m.M
	if cq < cp {
		goto aT
	}
	if cq == 0 {
		goto aU
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, ai)
	a = m.M
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e3 == 0 {
		goto aV
	}
	gW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gZ
	cr = 1
aW:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto e
	}
	Fn2144(m, ai)
	a = m.M
e:
	m.G0 = h + 96
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if fa != 0 {
		goto q
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	al = fb
z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	fc = 0
	g4 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = g4
	fd = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if fd == 2 {
		cx = 20509844
		goto aX
	}
	fe = 20509840
	cu = b + 248
	ff = 0
	fg = m.G0
	z = fg - 32
	m.G0 = z
	cv = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ff
	cw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cw
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cv
	fh = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fh
	g5 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = g5
	fi = *(*int32)(unsafe.Add(a, _consts[42]))
	if fi != 2 {
		goto aY
	}
	Fn4273(m, cw)
	a = m.M
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cv
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fk == fj {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = z + 32
	cx = 20509844
aX:
	k = b + 288
	fl = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = 0
	fm = m.G0
	e = fm - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cy
	cz = Fn1799(m, B, fl, e+8)
	a = m.M
	if cz < cy {
		goto aZ
	}
	if cz == 0 {
		goto a0
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn8860(m, e+8, am)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fn == 0 {
		goto a1
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = g8
	fo = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cA = fp
	cB = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cA
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		goto f
	}
	Fn2144(m, am)
	a = m.M
f:
	m.G0 = e + 96
	fu = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fu != 1 {
		goto a3
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hf
	fv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fw
	cE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cF == 0 {
		goto a4
	}
	cG = cF
	ap = cE
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI + -1
	if cI != 1 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn9752(m, N+8)
	a = m.M
	if N == -1 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cJ + -1
	if cJ != 1 {
		goto l
	}
	Fn12725(m, N)
	a = m.M
l:
	cK = cG + -1
	if cK != 0 {
		cG = cK
		ap = ap + 4
		goto a5
	}
a4:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fx != 0 {
		Fn12726(m, cE)
		a = m.M
	}
a6:
	if ad != 0 {
		Fn12726(m, ae)
		a = m.M
	}
a7:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gd == 0 {
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12726(m, ge)
	a = m.M
	goto j
a8:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(e9)
	cr = 0
	goto aW
aU:
	e8 = 512
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(e8)
	goto e
aT:
	aj = Fn4125(m)
	a = m.M
	if aj == 0 {
		goto a9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e5 == 2 {
		goto ba
	}
	Fn8564(m, h+95)
	a = m.M
ba:
	e6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if e4 == e6 {
		goto a8
	}
	Fn8565(m, h+56, aj)
	a = m.M
bb:
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(e7)
	ak = h + 56
	g0 = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = g3
	goto e
a9:
	Fn8566(m, h+56)
	a = m.M
	goto bb
aY:
	Fn8670(m, fe, z+8)
	a = m.M
	goto A
bc:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ft = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	cA = ft
	cB = 0
	goto a2
a0:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto f
aZ:
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		goto bd
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fr = *(*int32)(unsafe.Add(a, _consts[24]))
	if fr == 2 {
		goto be
	}
	Fn8564(m, e+95)
	a = m.M
be:
	fs = *(*int32)(unsafe.Add(a, _consts[25]))
	if fq == fs {
		goto bc
	}
	Fn8565(m, e+56, an)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ao = e + 56
	g9 = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = hc
	goto f
bd:
	Fn8566(m, e+56)
	a = m.M
	goto bf
bg:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = hF
	gf = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gf
	if al&255 == 2 {
		goto bh
	}
	dd = al
bi:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if de == 2 {
		goto bj
	}
	df = de
bk:
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(df)
	ay = Fn12722(m, 112)
	a = m.M
	if ay != 0 {
		goto bl
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+292))
	p = b + 208
	fY = 20509864
	fZ = m.G0
	G = fZ - 16
	m.G0 = G
	hs = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = hs
	f0 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 15
	if f0 != 2 {
		goto bn
	}
	c1 = 20509876
bo:
	m.G0 = G + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = 0
	f3 = m.G0
	i = f3 - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = c2
	c3 = Fn1799(m, B, f2, i+44)
	a = m.M
	if c3 < c2 {
		goto bp
	}
	if c3 == 0 {
		goto bq
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, au)
	a = m.M
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f4 == 0 {
		goto br
	}
	ht = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = hw
	c4 = 1
bs:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c6
	if c6 != 0 {
		goto g
	}
	Fn2144(m, au)
	a = m.M
g:
	m.G0 = i + 96
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if gb != 1 {
		goto bg
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if ad != 0 {
		Fn12726(m, ae)
		a = m.M
	}
	bb = b + 168
	c7 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if c8 == 0 {
		goto bt
	}
	c9 = c8
	ax = c7
bu:
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = db + -1
	if db != 1 {
		goto bv
	}
	Fn9750(m, ax)
	a = m.M
bv:
	dc = c9 + -1
	if dc != 0 {
		c9 = dc
		ax = ax + 4
		goto bu
	}
bt:
	gc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gc == 0 {
		goto bw
	}
	Fn12725(m, c7)
	a = m.M
bw:
	goto a7
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fA = 0
	hg = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = hg
	fB = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if fB == 2 {
		cO = 20509860
		goto bx
	}
	fC = 20509856
	cL = b + 248
	fD = 0
	fE = m.G0
	A = fE - 32
	m.G0 = A
	cM = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fD
	cN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = cN
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cM
	fF = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fF
	hh = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = hh
	fG = *(*int32)(unsafe.Add(a, _consts[46]))
	if fG != 2 {
		goto by
	}
	Fn4273(m, cN)
	a = m.M
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cM
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fI == fH {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = A + 32
	cO = 20509860
bx:
	l = b + 288
	fJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = 0
	fK = m.G0
	f = fK - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	cQ = Fn1799(m, B, fJ, f+8)
	a = m.M
	if cQ < cP {
		goto bz
	}
	if cQ == 0 {
		goto bA
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn8860(m, f+8, aq)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 0 {
		goto bB
	}
	hi = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = hk
	fM = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = fN
	cS = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cR
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto h
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto h
	}
	Fn2144(m, aq)
	a = m.M
h:
	m.G0 = f + 96
	fS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fS != 1 {
		goto bm
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hr
	fT = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fU
	ba = b + 168
	cV = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if cW == 0 {
		goto bD
	}
	cX = cW
	at = cV
bE:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ + -1
	if cZ != 1 {
		goto bF
	}
	Fn9750(m, at)
	a = m.M
bF:
	c0 = cX + -1
	if c0 != 0 {
		cX = c0
		at = at + 4
		goto bE
	}
bD:
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fV == 0 {
		goto bG
	}
	Fn12725(m, cV)
	a = m.M
bG:
	goto a6
by:
	Fn8670(m, fC, A+8)
	a = m.M
	goto B
bH:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	cR = fR
	cS = 0
	goto bC
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto h
bz:
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		goto bI
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fP = *(*int32)(unsafe.Add(a, _consts[24]))
	if fP == 2 {
		goto bJ
	}
	Fn8564(m, f+95)
	a = m.M
bJ:
	fQ = *(*int32)(unsafe.Add(a, _consts[25]))
	if fO == fQ {
		goto bH
	}
	Fn8565(m, f+56, ar)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	as = f + 56
	hl = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ho
	goto h
bI:
	Fn8566(m, f+56)
	a = m.M
	goto bK
bn:
	f1 = Fn8648(m, 20509872, G)
	a = m.M
	c1 = f1
	goto bo
bL:
	Fn8570(m, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(ga)
	c4 = 0
	goto bs
bq:
	f9 = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(f9)
	goto g
bp:
	av = Fn4125(m)
	a = m.M
	if av == 0 {
		goto bM
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f6 == 2 {
		goto bN
	}
	Fn8564(m, i+95)
	a = m.M
bN:
	f7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if f5 == f7 {
		goto bL
	}
	Fn8565(m, i+56, av)
	a = m.M
bO:
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(f8)
	aw = i + 56
	hx = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = hA
	goto g
bM:
	Fn8566(m, i+56)
	a = m.M
	goto bO
bh:
	dd = 0
	goto bi
bj:
	df = 0
	goto bk
bP:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	gg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gg != dg {
		gh = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12726(m, gh)
		a = m.M
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto a
	}
	goto U
bl:
	*(*int64)(unsafe.Add(a, uint32(ay))) = 4294967297
	base.MemoryCopy(m, ay+8, b+24, int32(104))
	goto bP
}
func Fn10044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ei, ej, b, ek, el, bG, em, en, l, bH, bI, eo, ep, eq, er, bJ int32
	var es, et, f, bK, eu, S, ev, D, au, av, bL, bM, ew, bN, aw, E int32
	var bO, ex, ey, T, bP, ez, n, ax, bQ, ay, bR, eA, bS, az, aA, eB int32
	var eC, eD, eE, eF, aB, bT, eG, bU, aC, bV, bW, eH, eI, w, F, h int32
	var eJ, eK, aD, aE, bX, bY, bZ, U, b0, b1, G, b2, b3, eL, b4, b5 int32
	var b6, aF, b7, b8, eM, eN, eO, aG, V, H, x, I, W, b9, aH, ca int32
	var cb, cc, cd, ce, cf, y, eP, eQ, J, eR, eS, cg, eT, aI, ch, aJ int32
	var c, ci, cj, aK, eU, aL, aM, ck, cl, X, cm, cn, co, cp, eV, cq int32
	var eW, cr, cs, aN, Y, ct, cu, cv, cw, eX, cx, cy, aO, Z, cz, cA int32
	var cB, cC, eY, o, aP, p, z, cD, A, j, e, k, eZ, e0, aa, K int32
	var aQ, cE, L, aR, ab, aS, ac, ad, cF, cG, cH, cI, cJ, aT, aU, aV int32
	var cK, e1, e2, ae, cL, cM, cN, cO, cP, e3, q, aW, cQ, aX, cR, e4 int32
	var cS, aY, aZ, e5, e6, e7, e8, e9, a0, cT, r, g, N, B, cU, af int32
	var O, P, ag, cV, a1, a2, cW, cX, cY, cZ, c0, a3, a4, a5, c1, fa int32
	var fb, ah, c2, c3, c4, c5, c6, fc, s, a6, c7, a7, c8, fd, c9, a8 int32
	var a9, fe, ff, fg, fh, fi, ba, da, bb, Q, bc, db, R, ai, aj, bd int32
	var be, dc, bf, dd, de, df, dg, bg, bh, bi, dh, fj, fk, ak, di, dj int32
	var dk, dl, fl, t, bj, dm, bk, dn, fm, do, bl, bm, fn, fo, fp, fq int32
	var fr, bn, dp, dq, dr, ds, dt, fs, du, al, dv, bo, bp, am, ft, an int32
	var dw, dx, fu, u, bq, dy, br, dz, fv, dA, bs, bt, fw, fx, fy, fz int32
	var fA, fB, bu, dB, dC, dD, dE, dF, dG, bv, bw, bx, dH, d, dI, dJ int32
	var by, fC, bz, bA, dK, dL, ao, dM, dN, dO, dP, fD, dQ, fE, dR, dS int32
	var bB, ap, dT, dU, dV, dW, fF, dX, dY, bC, aq, dZ, d0, d1, d2, fG int32
	var fH, fI, fJ, v, C, ar, d3, d4, d5, as, bD, bE, d6, fK, d7, d8 int32
	var i, fL, d9, fM, fN, at, bF, ea, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, eb, f7, f8, ec, ed, ee, ef, eg, f9, eh, ga int64
	_ = ei
	ei = 0
	ej = m.G0
	b = ej - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	fP = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fP
	ek = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 223
	if ek == 2 {
		bJ = 20509604
		goto F
	}
	el = 20509600
	bG = b + 184
	em = 0
	en = m.G0
	l = en - 32
	m.G0 = l
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = em
	bI = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bI
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bH
	eo = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = eo
	fQ = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fQ
	ep = *(*int32)(unsafe.Add(a, _consts[48]))
	if ep != 2 {
		goto G
	}
	Fn4273(m, bI)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bH
	er = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if er == eq {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = l + 32
	bJ = 20509604
F:
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+88, es, bJ)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if et != 1 {
		goto H
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
G:
	Fn8670(m, el, l+8)
	a = m.M
	goto f
I:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8571(m, 4, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bK + 1
L:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eu
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 12
	Fn10128(m, b+172, b+136)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ev == -1 {
		goto M
	}
	D = Fn12723(m, 48)
	a = m.M
	if D != 0 {
		goto N
	}
	Fn8571(m, 4, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if f0 != 1 {
		goto O
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f3
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto P
	}
	aD = 0
Q:
	aE = h + aD*12
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bY == 0 {
		goto R
	}
	bZ = bY
	U = bX
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 + -1
	if b1 != 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9752(m, G+8)
	a = m.M
	if G == -1 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b2 + -1
	if b2 != 1 {
		goto d
	}
	Fn12725(m, G)
	a = m.M
d:
	b3 = bZ + -1
	if b3 != 0 {
		bZ = b3
		U = U + 4
		goto S
	}
R:
	eL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if eL != 0 {
		Fn12726(m, bX)
		a = m.M
	}
	b4 = aD + 1
	if b4 != w {
		aD = b4
		goto Q
	}
P:
	if F != 0 {
		Fn12726(m, h)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eK
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
N:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ew
	fV = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(D))) = fV
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 4
	fW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fY
	aw = 12
	E = bN
	bO = D
T:
	Fn10128(m, b+208, b+184)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ex == -1 {
		goto U
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if E != ey {
		aB = bO
		goto g
	}
	T = b + 160
	bP = 1
	ez = m.G0
	n = ez - 16
	m.G0 = n
	ax = bP + E
	if uint32(bP) <= uint32(ax) {
		goto V
	}
	bQ = 0
	Fn8633(m, bQ, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	au = 4
	av = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bL = *(*int32)(unsafe.Add(a, uint32(av)))
	if !(bL <= 1073741823) {
		w = 0
		F = S
		h = au
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bM
	if bM != 0 {
		w = 0
		F = S
		h = au
		goto b
	}
	Fn2144(m, av)
	a = m.M
	w = 0
	F = S
	h = au
	goto b
U:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW
	if bW != 0 {
		goto h
	}
	Fn2144(m, aC)
	a = m.M
h:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w = E
	F = eH
	h = eI
	goto b
g:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bT = aB + aw
	eG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = eG
	*(*int64)(unsafe.Add(a, uint32(bT))) = fZ
	bU = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	aw = aw + 12
	E = bU
	bO = aB
	goto T
W:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aB = eF
	goto g
V:
	ay = 4
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	eA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bS = bR << 1
	if uint32(ax) < uint32(bS) {
		goto X
	}
	az = ax
Y:
	if uint32(az) < uint32(ay) {
		goto Z
	}
	aA = az
aa:
	Fn8635(m, n+ay, bR, eA, aA, 4, 12)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eB != 1 {
		goto ab
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, eC, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	az = bS
	goto Y
Z:
	aA = ay
	goto aa
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eE
	m.G0 = n + 16
	goto W
O:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	b7 = w * 12
	b8 = h + b7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8
	eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = b7
	V = aF
	H = eO
	x = h
	I = eN
	W = eM
ac:
	if V == 0 {
		goto ad
	}
	if I != H {
		goto ae
	}
	if W != 0 {
		Fn12726(m, V)
		a = m.M
	}
ad:
	if aG == 0 {
		ch = b8
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b9 == -1 {
		goto af
	}
	eb = *(*int64)(unsafe.Add(a, uint32(x+4)))
	aH = base.I32_wrap_i64(eb)
	aG = aG + -12
	V = aH
	H = aH + base.I32_wrap_i64(int64(uint64(eb)>>32))<<2
	x = x + 12
	I = aH
	W = b9
	goto ac
j:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto k
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	switch v {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	if 268435456 <= uint32(v) {
		goto c
	}
	d5 = v << 3
	as = Fn12723(m, d5)
	a = m.M
	if as == 0 {
		goto K
	}
	bD = as
	bE = C
	d6 = v
ai:
	fK = *(*int32)(unsafe.Add(a, uint32(bE)))
	d7 = 8
	Fn9805(m, b, fK+d7)
	a = m.M
	f9 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(bD))) = f9
	d8 = d6 + -1
	if d8 != 0 {
		bD = bD + d7
		bE = bE + 4
		d6 = d8
		goto ai
	}
	Fn9373(m, b+184, as, v, 19630314, 1)
	a = m.M
	Fn12726(m, as)
	a = m.M
	eh = 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4631))<<(uint(eh)%64) | base.I64_extend_i32_u(b+184)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4606))<<(uint(eh)%64) | base.I64_extend_i32_u(int32(19607968))
	Fn8591(m, b+16, 16968084, b+88)
	a = m.M
	i = Fn12723(m, 112)
	a = m.M
	if i == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 56
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	ga = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ga
	fL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = fL
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	fM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fM == d9 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn12726(m, fN)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f8
	ec = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	p = base.I32_wrap_i64(ec)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	z = base.I32_wrap_i64(ee)
	ef = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ef
	cD = base.I32_wrap_i64(ef)
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if base.I32_wrap_i64(ed) == 0 {
		goto aj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	r = e
	g = e0
	N = k
	B = p
	cU = o
	af = cD
	O = 1
	P = j
	ag = j
m:
	if B == 0 {
		goto ak
	}
	if r != N {
		goto al
	}
	if af != 0 {
		Fn12726(m, B)
		a = m.M
	}
ak:
	if g == eZ {
		a2 = g
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if cV == -1 {
		goto am
	}
	eg = *(*int64)(unsafe.Add(a, uint32(g+4)))
	a1 = base.I32_wrap_i64(eg)
	r = a1
	g = g + 12
	N = a1 + base.I32_wrap_i64(int64(uint64(eg)>>32))<<2
	B = a1
	af = cV
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	c = b + 16
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci == aJ {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = base.I32_div_u_s(cj-aK, int32(12))
	if cj == aK {
		goto an
	}
	aL = 0
ao:
	aM = aK + aL*12
	ck = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if cl == 0 {
		goto ap
	}
	X = ck
	cm = cl
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co + -1
	if co != 1 {
		goto ar
	}
	Fn9750(m, X)
	a = m.M
ar:
	cp = cm + -1
	if cp != 0 {
		X = X + 4
		cm = cp
		goto aq
	}
ap:
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if eV == 0 {
		goto as
	}
	Fn12725(m, ck)
	a = m.M
as:
	cq = aL + 1
	if cq != eU {
		aL = cq
		goto ao
	}
an:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eW == 0 {
		goto o
	}
	Fn12725(m, ci)
	a = m.M
o:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cr == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cs == aN {
		goto at
	}
	Y = aN
	ct = int32(uint32(cs-aN) >> 2)
au:
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv + -1
	if cv != 1 {
		goto av
	}
	Fn9750(m, Y)
	a = m.M
av:
	cw = ct + -1
	if cw != 0 {
		Y = Y + 4
		ct = cw
		goto au
	}
at:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eX == 0 {
		goto p
	}
	Fn12725(m, cr)
	a = m.M
p:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cx == 0 {
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cy == aO {
		goto aw
	}
	Z = aO
	cz = int32(uint32(cy-aO) >> 2)
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB + -1
	if cB != 1 {
		goto ay
	}
	Fn9750(m, Z)
	a = m.M
ay:
	cC = cz + -1
	if cC != 0 {
		Z = Z + 4
		cz = cC
		goto ax
	}
aw:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eY == 0 {
		goto q
	}
	Fn12725(m, cx)
	a = m.M
q:
	v = aJ
	C = 4
	ar = 0
	goto j
af:
	ch = x + 12
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	ca = I + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	cb = H - ca
	if cb == -4 {
		goto c
	}
	cc = int32(uint32(cb) >> 2)
	cd = 3
	if uint32(cd) < uint32(cc) {
		goto az
	}
	ce = cd
aA:
	cf = ce + 1
	y = cf << 2
	if 2147483645 <= uint32(y) {
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(I)))
	if y != 0 {
		goto aB
	}
	o = 4
	aP = 0
	goto l
az:
	ce = cc
	goto aA
aB:
	eQ = m.G0
	J = eQ - 16
	m.G0 = J
	if 4 <= uint32(y) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	eR = Fn12730(m, J+12, 4, y)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eR != 0 {
		goto aD
	}
	cg = eS
aE:
	aI = cg
aF:
	m.G0 = J + 16
	if aI != 0 {
		o = aI
		aP = cf
		goto l
	}
	Fn8571(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eT = Fn12722(m, y)
	a = m.M
	aI = eT
	goto aF
aD:
	cg = 0
	goto aE
r:
	d = b + 88
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI == 0 {
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fC = base.I32_div_u_s(dJ-by, int32(12))
	if dJ == by {
		goto aG
	}
	bz = 0
aH:
	bA = by + bz*12
	dK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dL == 0 {
		goto aI
	}
	ao = dK
	dM = dL
aJ:
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO + -1
	if dO != 1 {
		goto aK
	}
	Fn9750(m, ao)
	a = m.M
aK:
	dP = dM + -1
	if dP != 0 {
		ao = ao + 4
		dM = dP
		goto aJ
	}
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if fD == 0 {
		goto aL
	}
	Fn12725(m, dK)
	a = m.M
aL:
	dQ = bz + 1
	if dQ != fC {
		bz = dQ
		goto aH
	}
aG:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fE == 0 {
		goto s
	}
	Fn12725(m, dI)
	a = m.M
s:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dR == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dS == bB {
		goto aM
	}
	ap = bB
	dT = int32(uint32(dS-bB) >> 2)
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV + -1
	if dV != 1 {
		goto aO
	}
	Fn9750(m, ap)
	a = m.M
aO:
	dW = dT + -1
	if dW != 0 {
		ap = ap + 4
		dT = dW
		goto aN
	}
aM:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fF == 0 {
		goto t
	}
	Fn12725(m, dR)
	a = m.M
t:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dX == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dY == bC {
		goto aP
	}
	aq = bC
	dZ = int32(uint32(dY-bC) >> 2)
aQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 + -1
	if d1 != 1 {
		goto aR
	}
	Fn9750(m, aq)
	a = m.M
aR:
	d2 = dZ + -1
	if d2 != 0 {
		aq = aq + 4
		dZ = d2
		goto aQ
	}
aP:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if fG == 0 {
		goto u
	}
	Fn12725(m, dX)
	a = m.M
u:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	v = fJ
	C = fI
	ar = fH
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	dH = bx
	goto v
aS:
	du = 0
	if p != 0 {
		goto aT
	}
	bv = du
	bw = e
	bx = j
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	fs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fs != 0 {
		Fn12726(m, z)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dq
	dt = ds
	goto w
aU:
	if z == 0 {
		goto aS
	}
	bb = e
	Q = e
	bc = p
	db = o
	R = j
	ai = p
	aj = 1
	bd = 4
	be = j
aV:
	if ai == 0 {
		bf = bc
		goto y
	}
	if Q == k {
		goto aW
	}
	dc = Q + 4
	de = dc
	df = Q
	dg = bc
	bg = dc
	bh = ai
	bi = R
	dh = be
aX:
	fj = *(*int32)(unsafe.Add(a, uint32(df)))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aj != fk {
		bn = db
		goto z
	}
	ak = b + 184
	di = 2
	if bh != 0 {
		goto aY
	}
	dj = 0
aZ:
	dk = int32(uint32(A-bi)>>(uint(di)%32)) + dj + 1
	dl = 4
	fl = m.G0
	t = fl - 16
	m.G0 = t
	bj = dk + aj
	if uint32(dk) <= uint32(bj) {
		goto a0
	}
	dm = 0
	Fn8633(m, dm, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if cD != 0 {
		goto aU
	}
	aa = e
	K = e
	aQ = p
	cE = o
	L = j
	aR = p
	ab = 1
	aS = 4
	ac = j
a1:
	if aR == 0 {
		ad = aQ
		goto a2
	}
	if K != k {
		goto a3
	}
	ad = 0
a2:
	if z != 0 {
		goto a4
	}
	bv = ad
	bw = aa
	bx = ac
	goto e
A:
	e1 = *(*int32)(unsafe.Add(a, uint32(cI)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ab != e2 {
		a0 = cE
		goto B
	}
	ae = b + 184
	cL = 1
	if z != 0 {
		goto a5
	}
	cM = cL
a6:
	if aU != 0 {
		goto a7
	}
	cN = 0
a8:
	cO = cM + cN
	cP = 4
	e3 = m.G0
	q = e3 - 16
	m.G0 = q
	aW = cO + ab
	if uint32(cO) <= uint32(aW) {
		goto a9
	}
	cQ = 0
	Fn8633(m, cQ, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	cG = K + 4
	cH = cG
	cI = K
	cJ = aQ
	aT = cG
	aU = aR
	aV = L
	cK = ac
	goto A
a4:
	if L == A {
		dq = aa
		dr = ad
		ds = ac
		goto x
	}
	cF = L + 4
	cH = aa
	cI = L
	cJ = ad
	aT = K
	aU = 0
	aV = cF
	cK = cF
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(a0+aS))) = e1
	cT = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	aa = cH
	K = aT
	aQ = cJ
	cE = a0
	L = aV
	aR = aU
	ab = cT
	aS = aS + 4
	ac = cK
	goto a1
a5:
	cM = int32(uint32(A-aV)>>2) + cL
	goto a6
a7:
	cN = int32(uint32(k-aT) >> 2)
	goto a8
ba:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a0 = e9
	goto B
a9:
	aX = 4
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cS = cR << 1
	if uint32(aW) < uint32(cS) {
		goto bb
	}
	aY = aW
bc:
	if uint32(aY) < uint32(aX) {
		goto bd
	}
	aZ = aY
be:
	Fn8635(m, q+aX, cR, e4, aZ, cP, cP)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e5 != 1 {
		goto bf
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, e6, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aY = cS
	goto bc
bd:
	aZ = aX
	goto be
bf:
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = e8
	m.G0 = q + 16
	goto ba
C:
	fa = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if O != fb {
		ba = cU
		goto D
	}
	ah = b + 184
	c2 = 1
	if z != 0 {
		goto bg
	}
	c3 = c2
bh:
	if a3 != 0 {
		goto bi
	}
	c4 = 0
bj:
	c5 = c3 + c4
	c6 = 4
	fc = m.G0
	s = fc - 16
	m.G0 = s
	a6 = c5 + O
	if uint32(c5) <= uint32(a6) {
		goto bk
	}
	c7 = 0
	Fn8633(m, c7, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	cY = r + 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	cZ = r
	c0 = g
	a3 = B
	a4 = P
	a5 = cY
	c1 = ag
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	if z == cW {
		dH = ag
		goto v
	}
	if P == A {
		dt = ag
		goto w
	}
	cX = P + 4
	cZ = P
	c0 = a2
	a3 = 0
	a4 = cX
	a5 = r
	c1 = cX
	goto C
am:
	a2 = g + 12
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(ba+O<<2))) = fa
	da = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = da
	r = a5
	g = c0
	B = a3
	cU = ba
	O = da
	P = a4
	ag = c1
	goto m
bg:
	c3 = int32(uint32(A-a4)>>2) + c2
	goto bh
bi:
	c4 = int32(uint32(N-a5) >> 2)
	goto bj
bl:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ba = fi
	goto D
bk:
	a7 = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c9 = c8 << 1
	if uint32(a6) < uint32(c9) {
		goto bm
	}
	a8 = a6
bn:
	if uint32(a8) < uint32(a7) {
		goto bo
	}
	a9 = a8
bp:
	Fn8635(m, s+a7, c8, fd, a9, c6, c6)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fe != 1 {
		goto bq
	}
	ff = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, ff, fg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	a8 = c9
	goto bn
bo:
	a9 = a7
	goto bp
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = fh
	m.G0 = s + 16
	goto bl
y:
	if R == A {
		dq = bb
		dr = bf
		ds = be
		goto x
	}
	dd = R + 4
	de = bb
	df = R
	dg = bf
	bg = Q
	bh = 0
	bi = dd
	dh = dd
	goto aX
aW:
	Fn12726(m, ai)
	a = m.M
	bf = 0
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(bn+bd))) = fj
	dp = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	bb = de
	Q = bg
	bc = dg
	db = bn
	R = bi
	ai = bh
	aj = dp
	bd = bd + 4
	be = dh
	goto aV
aY:
	dj = int32(uint32(k-bg) >> (uint(di) % 32))
	goto aZ
br:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bn = fr
	goto z
a0:
	bk = 4
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	fm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	do = dn << 1
	if uint32(bj) < uint32(do) {
		goto bs
	}
	bl = bj
bt:
	if uint32(bl) < uint32(bk) {
		goto bu
	}
	bm = bl
bv:
	Fn8635(m, t+bk, dn, fm, bm, dl, dl)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fn != 1 {
		goto bw
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, fo, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bl = do
	goto bt
bu:
	bm = bk
	goto bv
bw:
	fq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bm
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = fq
	m.G0 = t + 16
	goto br
aT:
	if e != k {
		goto bx
	}
	dG = e
by:
	Fn12726(m, p)
	a = m.M
	bv = du
	bw = dG
	bx = j
	goto e
bx:
	al = 0
	dv = o
	bo = 1
	bp = k - e + -4
	am = aP
bz:
	ft = *(*int32)(unsafe.Add(a, uint32(e+al)))
	if bo != am {
		bu = dv
		dB = am
		goto E
	}
	an = b + 184
	dw = int32(uint32(bp)>>2) + 1
	dx = 4
	fu = m.G0
	u = fu - 16
	m.G0 = u
	bq = dw + am
	if uint32(dw) <= uint32(bq) {
		goto bA
	}
	dy = 0
	Fn8633(m, dy, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	dG = dF
	goto by
E:
	dC = 4
	*(*int32)(unsafe.Add(a, uint32(bu+al+dC))) = ft
	dD = bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dD
	dE = al + dC
	dF = e + dE
	if dF != k {
		al = dE
		dv = bu
		bo = dD
		bp = bp + -4
		am = dB
		goto bz
	}
	goto bB
bC:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bu = fA
	dB = fB
	goto E
bA:
	br = 4
	dz = *(*int32)(unsafe.Add(a, uint32(an)))
	fv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dA = dz << 1
	if uint32(bq) < uint32(dA) {
		goto bD
	}
	bs = bq
bE:
	if uint32(bs) < uint32(br) {
		goto bF
	}
	bt = bs
bG:
	Fn8635(m, u+br, dz, fv, bt, dx, dx)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fw != 1 {
		goto bH
	}
	fx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, fx, fy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bs = dA
	goto bE
bF:
	bt = br
	goto bG
bH:
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bt
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fz
	m.G0 = u + 16
	goto bC
ah:
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if ar != 0 {
		Fn12726(m, C)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fO
	goto a
ag:
	at = Fn12723(m, 8)
	a = m.M
	if at == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(at))) = 19607916
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = at
	ea = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ea
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ea
	if ar == bF {
		goto a
	}
	Fn12726(m, C)
	a = m.M
	goto a
	goto a
}
func Fn10051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dW, b, E, O, be, L, F, x, ax, bf, P, dX, dY, dZ, d0, bg int32
	var d1, d2, z, bh, bi, d3, d4, d5, d6, bj, l, G, d7, bk, d8, e int32
	var bl, Q, d9, R, ea, eb, ec, S, ed, bm, bn, bo, ee, n, d, v int32
	var ef, eg, eh, ei, ej, ek, el, bp, T, ay, em, bq, br, bs, bt, U int32
	var bu, bv, bw, bx, by, bz, az, N, aA, en, bA, eo, ep, eq, bB, er int32
	var es, A, bC, bD, et, eu, ev, ew, bE, r, bF, bG, ex, h, bH, V int32
	var ey, W, ez, eA, eB, eC, X, eD, eE, bI, bJ, bK, eF, aB, s, eG int32
	var bL, eH, i, bM, Y, eI, Z, eJ, eK, eL, eM, aa, eN, eO, bN, bO int32
	var bP, eP, eQ, ab, eR, eS, eT, bQ, eU, eV, B, bR, bS, eW, eX, eY int32
	var eZ, bT, o, e0, bU, e1, f, bV, ac, e2, e3, e4, ad, e5, e6, e7 int32
	var ae, e8, bW, bX, bY, bZ, e9, fa, fb, fc, b0, fd, fe, ff, b1, fg int32
	var fh, C, b2, b3, fi, fj, fk, fl, b4, t, fm, b5, fn, j, b6, af int32
	var fo, ag, fp, fq, fr, fs, ah, ft, fu, b7, b8, b9, fv, ca, ai, aC int32
	var cb, aD, cc, aE, aF, cd, aG, ce, cf, aH, cg, ch, ci, fw, fx, cj int32
	var ck, fy, fz, cl, fA, fB, fC, cm, fD, fE, D, cn, co, fF, fG, fH int32
	var fI, cp, p, fJ, cq, fK, k, cr, aj, fL, ak, fM, fN, fO, fP, al int32
	var fQ, fR, cs, ct, cu, fS, fT, cv, q, fU, fV, H, fW, fX, cw, fY int32
	var cx, fZ, g, cy, am, f0, an, f1, f2, f3, ao, f4, cz, cA, cB, f5 int32
	var f6, cC, aI, I, f7, f8, c, f9, ga, cD, gb, gc, gd, cE, ge, gf int32
	var gg, gh, cF, gi, gj, gk, ap, cG, cH, cI, gl, J, cJ, aJ, cK, aK int32
	var cL, aL, aM, cM, aN, cN, cO, aO, cP, cQ, cR, gm, gn, cS, cT, gp int32
	var gq, aP, cU, aQ, gr, cV, cW, gs, w, cX, gt, cY, gu, cZ, gv, c0 int32
	var gw, y, c1, c2, gx, u, c3, aR, c4, aS, c5, aT, aU, c6, aV, c7 int32
	var c8, aW, c9, da, db, gy, gz, dc, dd, gA, gB, gC, gD, gE, gF, gG int32
	var gH, de, gI, df, aX, dg, aq, K, dh, aY, di, aZ, dj, a0, a1, dk int32
	var a2, dl, dm, a3, dn, do, dp, gJ, gK, dq, dr, gL, gM, ar, a4, ds int32
	var a5, a6, dt, du, a7, dv, dw, a8, dx, dy, dz, gN, gO, dA, dB int32
	var dC, dD, dE, dF, dG, dH, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, a9, hW, dI, dJ, as int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, ba, iF, dK, dL, at int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, bb, iP, dM, dN, au, iQ, bc int64
	var iR, dO, dP, av, dQ, dR, dS, dT, iS, bd, iT, dU, dV, aw int64
	_, _, _, _, _, _, _, _ = dY, eo, eR, fd, fA, fU, f7, gb
	dW = m.G0
	b = dW - 512
	m.G0 = b
	Fn10130(m, b+120, l1, 19582004, 14)
	a = m.M
	E = b + 136
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if x != -1 {
		goto G
	}
	dC = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dD
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dC
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 512
	return
H:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dE = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	ax = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	P = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	dY = 0
	gQ = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = gQ
	dZ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if dZ == 2 {
		bj = 20512852
		goto I
	}
	d0 = 20512848
	bg = b + 464
	d1 = 0
	d2 = m.G0
	z = d2 - 32
	m.G0 = z
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = d1
	bi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bh
	d3 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d3
	gR = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gR
	d4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if d4 != 2 {
		goto J
	}
	Fn4273(m, bi)
	a = m.M
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bh
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if d6 == d5 {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = z + 32
	bj = 20512852
I:
	l = b + 120
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 0
	d8 = m.G0
	e = d8 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bk
	bl = Fn1799(m, G, d7, e+44)
	a = m.M
	if bl < bk {
		goto K
	}
	if bl == 0 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8810(m, e, Q)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d9 == 0 {
		goto M
	}
	gS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gV
	bm = 1
N:
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto f
	}
	Fn2144(m, Q)
	a = m.M
f:
	m.G0 = e + 96
	ee = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ee != 1 {
		goto O
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g4
	if x != 0 {
		goto g
	}
h:
	if ax == -1 {
		goto b
	}
	if L == 0 {
		goto P
	}
	if O == 0 {
		goto Q
	}
	iS = *(*int64)(unsafe.Add(a, uint32(F)))
	a5 = F
	a6 = F + 8
	dt = O
	bd = (iS ^ -1) & -9187201950435737472
R:
	if bd != 0 {
		a8 = a5
		dx = a6
		aw = bd
		goto S
	}
	du = a5
	a7 = a6
T:
	dv = a7 + 8
	dw = du + -96
	iT = *(*int64)(unsafe.Add(a, uint32(a7)))
	dU = -9187201950435737472
	dV = iT & dU
	if dV == dU {
		du = dw
		a7 = dv
		goto T
	}
	a8 = dw
	dx = dv
	aw = dV ^ -9187201950435737472
S:
	dy = 0
	dz = a8 + (dy-int32(uint32(base.I32_wrap_i64(base.I64_ctz(aw)))>>3))*12
	gN = *(*int32)(unsafe.Add(a, uint32(dz+-12)))
	if gN != dy {
		gO = *(*int32)(unsafe.Add(a, uint32(dz+-8)))
		Fn12726(m, gO)
		a = m.M
	}
	dA = dt + -1
	if dA != 0 {
		a5 = a8
		a6 = dx
		dt = dA
		bd = (aw + -1) & aw
		goto R
	}
Q:
	dB = L * 12 & -8
	if dB+L != -25 {
		Fn12726(m, F-dB+-16)
		a = m.M
	}
P:
	if ax == 0 {
		goto b
	}
	Fn12726(m, bf)
	a = m.M
	goto b
J:
	Fn8670(m, d0, z+8)
	a = m.M
	goto o
U:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ed
	g0 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = g0
	bm = 0
	goto N
L:
	*(*int64)(unsafe.Add(a, uint32(l))) = -4294967296
	goto f
K:
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		goto V
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eb = *(*int32)(unsafe.Add(a, _consts[24]))
	if eb == 2 {
		goto W
	}
	Fn8564(m, e+95)
	a = m.M
W:
	ec = *(*int32)(unsafe.Add(a, _consts[25]))
	if ea == ec {
		goto U
	}
	Fn8565(m, e+56, R)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	S = e + 56
	gW = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gZ
	goto f
V:
	Fn8566(m, e+56)
	a = m.M
	goto X
g:
	Fn12726(m, P)
	a = m.M
	goto h
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == -1 {
		goto a
	}
	if 7 < uint32(n) {
		goto Y
	}
	if n == 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ef == 44 {
		goto c
	}
	if n == 1 {
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eg == 44 {
		goto c
	}
	if n == 2 {
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eh == 44 {
		goto c
	}
	if n == 3 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ei == 44 {
		goto c
	}
	if n == 4 {
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ej == 44 {
		goto c
	}
	if n == 5 {
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ek == 44 {
		goto c
	}
	if n == 6 {
		goto a
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if el != 44 {
		goto a
	}
c:
	ar = Fn12723(m, 8)
	a = m.M
	if ar == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 58
	*(*int32)(unsafe.Add(a, uint32(ar))) = 19613633
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ar
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ds
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ds
	if v != a4 {
		Fn12726(m, d)
		a = m.M
	}
	if x == 0 {
		goto h
	}
	goto g
a:
	eo = 0
	g5 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = g5
	ep = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if ep == 2 {
		bE = 20506260
		goto Z
	}
	eq = 20506256
	bB = b + 120
	er = 0
	es = m.G0
	A = es - 32
	m.G0 = A
	bC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = er
	bD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bC
	et = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = et
	g6 = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = g6
	eu = *(*int32)(unsafe.Add(a, _consts[40]))
	if eu != 2 {
		goto aa
	}
	Fn4273(m, bD)
	a = m.M
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bC
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ew == ev {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = A + 32
	bE = 20506260
Z:
	r = b + 120
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = 0
	ex = m.G0
	h = ex - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bG
	bH = Fn1799(m, G, bF, h+44)
	a = m.M
	if bH < bG {
		goto ab
	}
	if bH == 0 {
		goto ac
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, V)
	a = m.M
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ey == 0 {
		goto ad
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ha
	bI = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto i
	}
	Fn2144(m, V)
	a = m.M
i:
	m.G0 = h + 96
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if eF != 1 {
		goto af
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hi
ag:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+50)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+58)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+66)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+74)) = dT
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dT
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dS
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dR
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if !(4294967293 < uint32(v+-1)) {
		Fn12726(m, d)
		a = m.M
	}
	if x != 0 {
		goto g
	}
	goto h
Y:
	bp = (d + 3) & -4
	if bp == d {
		goto ah
	}
	T = bp - d
	ay = 0
ai:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay))))
	if em == 44 {
		goto c
	}
	bq = ay + 1
	if T != bq {
		ay = bq
		goto ai
	}
	br = n + -8
	if uint32(br) < uint32(T) {
		N = T
		goto q
	}
	bs = T
	bt = br
aj:
	U = bs
ak:
	bu = 16843008
	bv = d + U
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = 741092396
	by = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bz = -2139062144
	if (bu-(bw^bx)|bw)&(bu-(by^bx)|by)&bz != bz {
		N = U
		goto q
	}
	az = U + 8
	if uint32(az) <= uint32(bt) {
		U = az
		goto ak
	}
	N = az
q:
	if n == N {
		goto a
	}
	aA = 0
al:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d+N+aA))))
	if en == 44 {
		goto c
	}
	bA = aA + 1
	if n-N != bA {
		aA = bA
		goto al
	}
	goto a
ah:
	bs = 0
	bt = n + -8
	goto aj
aa:
	Fn8670(m, eq, A+8)
	a = m.M
	goto p
am:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(eE)
	bI = 0
	goto ae
ac:
	eD = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(eD)
	goto i
ab:
	W = Fn4125(m)
	a = m.M
	if W == 0 {
		goto an
	}
	ez = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eA = *(*int32)(unsafe.Add(a, _consts[24]))
	if eA == 2 {
		goto ao
	}
	Fn8564(m, h+95)
	a = m.M
ao:
	eB = *(*int32)(unsafe.Add(a, _consts[25]))
	if ez == eB {
		goto am
	}
	Fn8565(m, h+56, W)
	a = m.M
ap:
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(eC)
	X = h + 56
	hb = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = he
	goto i
an:
	Fn8566(m, h+56)
	a = m.M
	goto ap
af:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if l2 == 0 {
		ab = aB
		goto r
	}
	if aB&255 != 2 {
		ab = aB
		goto r
	}
	s = b + 464
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = 0
	eH = m.G0
	i = eH - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bL
	bM = Fn1799(m, eG, bF, i+44)
	a = m.M
	if bM < bL {
		goto aq
	}
	if bM == 0 {
		goto ar
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, Y)
	a = m.M
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eI == 0 {
		goto as
	}
	hj = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hm
	bN = 1
at:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto j
	}
	Fn2144(m, Y)
	a = m.M
j:
	m.G0 = i + 96
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if eP != 0 {
		goto ag
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	ab = eQ
r:
	eR = 0
	hr = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = hr
	eS = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if eS == 2 {
		bT = 20512916
		goto au
	}
	eT = 20512912
	bQ = b + 464
	eU = 0
	eV = m.G0
	B = eV - 32
	m.G0 = B
	bR = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eU
	bS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bR
	eW = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = eW
	hs = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hs
	eX = *(*int32)(unsafe.Add(a, _consts[52]))
	if eX != 2 {
		goto av
	}
	Fn4273(m, bS)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bR
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eZ == eY {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = B + 32
	bT = 20512916
au:
	o = b + 120
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = 0
	e1 = m.G0
	f = e1 - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bU
	bV = Fn1799(m, G, e0, f+8)
	a = m.M
	if bV < bU {
		goto aw
	}
	if bV == 0 {
		goto ax
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn8860(m, f+8, ac)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e2 == 0 {
		goto ay
	}
	ht = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = hv
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bW = e4
	bX = 1
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto k
	}
	Fn2144(m, ac)
	a = m.M
k:
	m.G0 = f + 96
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e9 != 1 {
		goto aA
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hC
	fa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fb
	if !(4294967293 < uint32(v+-1)) {
		Fn12726(m, d)
		a = m.M
	}
	if x != 0 {
		goto g
	}
	goto h
aB:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(eO)
	bN = 0
	goto at
ar:
	eN = 512
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(eN)
	goto j
aq:
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto aC
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eK = *(*int32)(unsafe.Add(a, _consts[24]))
	if eK == 2 {
		goto aD
	}
	Fn8564(m, i+95)
	a = m.M
aD:
	eL = *(*int32)(unsafe.Add(a, _consts[25]))
	if eJ == eL {
		goto aB
	}
	Fn8565(m, i+56, Z)
	a = m.M
aE:
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(eM)
	aa = i + 56
	hn = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hq
	goto j
aC:
	Fn8566(m, i+56)
	a = m.M
	goto aE
av:
	Fn8670(m, eT, B+8)
	a = m.M
	goto s
aF:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	bW = e8
	bX = 0
	goto az
ax:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto k
aw:
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		goto aG
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	e6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e6 == 2 {
		goto aH
	}
	Fn8564(m, f+95)
	a = m.M
aH:
	e7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if e5 == e7 {
		goto aF
	}
	Fn8565(m, f+56, ad)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ae = f + 56
	hw = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hz
	goto k
aG:
	Fn8566(m, f+56)
	a = m.M
	goto aI
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	hD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	fd = 0
	hH = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = hH
	fe = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if fe == 2 {
		b4 = 20512868
		goto aJ
	}
	ff = 20512864
	b1 = b + 464
	fg = 0
	fh = m.G0
	C = fh - 32
	m.G0 = C
	b2 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fg
	b3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = b3
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = b2
	fi = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fi
	hI = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hI
	fj = *(*int32)(unsafe.Add(a, _consts[54]))
	if fj != 2 {
		goto aK
	}
	Fn4273(m, b3)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b2
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fl == fk {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = C + 32
	b4 = 20512868
aJ:
	t = b + 344
	fm = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = 0
	fn = m.G0
	j = fn - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = b5
	b6 = Fn1799(m, G, fm, j+44)
	a = m.M
	if b6 < b5 {
		goto aL
	}
	if b6 == 0 {
		goto aM
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, af)
	a = m.M
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fo == 0 {
		goto aN
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = hM
	b7 = 1
aO:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b9
	if b9 != 0 {
		goto l
	}
	Fn2144(m, af)
	a = m.M
l:
	m.G0 = j + 96
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if fv != 1 {
		goto aP
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ca == -1 {
		goto aQ
	}
	ai = b + 120
	aC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aC == 0 {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if cb == 0 {
		goto aR
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	hV = *(*int64)(unsafe.Add(a, uint32(aD)))
	cc = cb
	aE = aD
	aF = aD + 8
	a9 = (hV ^ -1) & -9187201950435737472
aS:
	if a9 != 0 {
		aH = aE
		cg = aF
		as = a9
		goto aT
	}
	cd = aE
	aG = aF
aU:
	ce = aG + 8
	cf = cd + -96
	hW = *(*int64)(unsafe.Add(a, uint32(aG)))
	dI = -9187201950435737472
	dJ = hW & dI
	if dJ == dI {
		cd = cf
		aG = ce
		goto aU
	}
	aH = cf
	cg = ce
	as = dJ ^ -9187201950435737472
aT:
	ch = 0
	ci = aH + (ch-int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3))*12
	fw = *(*int32)(unsafe.Add(a, uint32(ci+-12)))
	if fw == ch {
		goto aV
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ci+-8)))
	Fn12725(m, fx)
	a = m.M
aV:
	cj = cc + -1
	if cj != 0 {
		cc = cj
		aE = aH
		aF = cg
		a9 = (as + -1) & as
		goto aS
	}
aR:
	ck = aC * 12 & -8
	if ck+aC == -25 {
		goto u
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn12725(m, fy-ck+-16)
	a = m.M
u:
	if ca != 0 {
		fz = *(*int32)(unsafe.Add(a, uint32(b)+172))
		Fn12726(m, fz)
		a = m.M
	}
aQ:
	if !(4294967293 < uint32(v+-1)) {
		Fn12726(m, d)
		a = m.M
	}
	if x != 0 {
		goto v
	}
	goto b
aK:
	Fn8670(m, ff, C+8)
	a = m.M
	goto t
aW:
	Fn8570(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(fu)
	b7 = 0
	goto aO
aM:
	ft = 512
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ft)
	goto l
aL:
	ag = Fn4125(m)
	a = m.M
	if ag == 0 {
		goto aX
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fq = *(*int32)(unsafe.Add(a, _consts[24]))
	if fq == 2 {
		goto aY
	}
	Fn8564(m, j+95)
	a = m.M
aY:
	fr = *(*int32)(unsafe.Add(a, _consts[25]))
	if fp == fr {
		goto aW
	}
	Fn8565(m, j+56, ag)
	a = m.M
aZ:
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fs)
	ah = j + 56
	hN = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = hQ
	goto l
aX:
	Fn8566(m, j+56)
	a = m.M
	goto aZ
v:
	Fn12726(m, P)
	a = m.M
	goto b
aP:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	fA = 0
	hX = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = hX
	fB = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if fB == 2 {
		cp = 20512884
		goto a0
	}
	fC = 20512880
	cm = b + 464
	fD = 0
	fE = m.G0
	D = fE - 32
	m.G0 = D
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fD
	co = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cn
	fF = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = fF
	hY = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = hY
	fG = *(*int32)(unsafe.Add(a, _consts[56]))
	if fG != 2 {
		goto a1
	}
	Fn4273(m, co)
	a = m.M
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cn
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fI == fH {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = D + 32
	cp = 20512884
a0:
	p = b + 384
	fJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = 0
	fK = m.G0
	k = fK - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = cq
	cr = Fn1799(m, G, fJ, k+44)
	a = m.M
	if cr < cq {
		goto a2
	}
	if cr == 0 {
		goto a3
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn9193(m, k, aj)
	a = m.M
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if fL == 0 {
		goto a4
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = h2
	cs = 1
a5:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cu
	if cu != 0 {
		goto m
	}
	Fn2144(m, aj)
	a = m.M
m:
	m.G0 = k + 96
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	if fS != 1 {
		goto a6
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if uint32(v+-1) < 4294967294 {
		goto x
	}
y:
	K = b + 120
	dh = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if dh == -1 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aY == 0 {
		goto A
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if di == 0 {
		goto a7
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	iQ = *(*int64)(unsafe.Add(a, uint32(aZ)))
	dj = di
	a0 = aZ
	a1 = aZ + 8
	bc = (iQ ^ -1) & -9187201950435737472
a8:
	if bc != 0 {
		a3 = a0
		dn = a1
		av = bc
		goto a9
	}
	dk = a0
	a2 = a1
ba:
	dl = a2 + 8
	dm = dk + -96
	iR = *(*int64)(unsafe.Add(a, uint32(a2)))
	dO = -9187201950435737472
	dP = iR & dO
	if dP == dO {
		dk = dm
		a2 = dl
		goto ba
	}
	a3 = dm
	dn = dl
	av = dP ^ -9187201950435737472
a9:
	do = 0
	dp = a3 + (do-int32(uint32(base.I32_wrap_i64(base.I64_ctz(av)))>>3))*12
	gJ = *(*int32)(unsafe.Add(a, uint32(dp+-12)))
	if gJ == do {
		goto bb
	}
	gK = *(*int32)(unsafe.Add(a, uint32(dp+-8)))
	Fn12725(m, gK)
	a = m.M
bb:
	dq = dj + -1
	if dq != 0 {
		dj = dq
		a0 = a3
		a1 = dn
		bc = (av + -1) & av
		goto a8
	}
a7:
	dr = aY * 12 & -8
	if dr+aY == -25 {
		goto A
	}
	gL = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn12725(m, gL-dr+-16)
	a = m.M
A:
	if dh == 0 {
		goto z
	}
	gM = *(*int32)(unsafe.Add(a, uint32(K)+52))
	Fn12725(m, gM)
	a = m.M
z:
	if x == 0 {
		goto b
	}
	goto v
a1:
	Fn8670(m, fC, D+8)
	a = m.M
	goto w
bc:
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(fQ)
	fR = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(fR)
	cs = 0
	goto a5
a3:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto m
a2:
	ak = Fn4125(m)
	a = m.M
	if ak == 0 {
		goto bd
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fN = *(*int32)(unsafe.Add(a, _consts[24]))
	if fN == 2 {
		goto be
	}
	Fn8564(m, k+95)
	a = m.M
be:
	fO = *(*int32)(unsafe.Add(a, _consts[25]))
	if fM == fO {
		goto bc
	}
	Fn8565(m, k+56, ak)
	a = m.M
bf:
	fP = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fP)
	al = k + 56
	h3 = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = h6
	goto m
bd:
	Fn8566(m, k+56)
	a = m.M
	goto bf
bg:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+472))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+468))
	I = b + 424
	f7 = 0
	f8 = m.G0
	c = f8 - 96
	m.G0 = c
	iq = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = iq
	f9 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if f9 == 2 {
		cD = 20507028
		goto bh
	}
	ga = Fn8648(m, 20507024, c+48)
	a = m.M
	cD = ga
bh:
	gb = 0
	ir = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ir
	gc = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if gc == 2 {
		cE = 20507044
		goto bi
	}
	gd = Fn8648(m, 20507040, c+48)
	a = m.M
	cE = gd
bi:
	ge = *(*int32)(unsafe.Add(a, uint32(cE)))
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	gg = *(*int32)(unsafe.Add(a, uint32(cD)))
	Fn9349(m, c+48, gf, gg)
	a = m.M
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if gh != 1 {
		goto bj
	}
	is = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = is
	it = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iv
bk:
	iw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = iz
	cI = 1
bl:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cI)
	m.G0 = c + 96
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if gl != 1 {
		goto bm
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if x != 0 {
		Fn12726(m, P)
		a = m.M
	}
	if !(4294967293 < uint32(aI+-1)) {
		Fn12726(m, cC)
		a = m.M
	}
	if !(4294967293 < uint32(v+-1)) {
		Fn12726(m, d)
		a = m.M
	}
	J = b + 120
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if cJ == -1 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aJ == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cK == 0 {
		goto bn
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	iE = *(*int64)(unsafe.Add(a, uint32(aK)))
	cL = cK
	aL = aK
	aM = aK + 8
	ba = (iE ^ -1) & -9187201950435737472
bo:
	if ba != 0 {
		aO = aL
		cP = aM
		at = ba
		goto bp
	}
	cM = aL
	aN = aM
bq:
	cN = aN + 8
	cO = cM + -96
	iF = *(*int64)(unsafe.Add(a, uint32(aN)))
	dK = -9187201950435737472
	dL = iF & dK
	if dL == dK {
		cM = cO
		aN = cN
		goto bq
	}
	aO = cO
	cP = cN
	at = dL ^ -9187201950435737472
bp:
	cQ = 0
	cR = aO + (cQ-int32(uint32(base.I32_wrap_i64(base.I64_ctz(at)))>>3))*12
	gm = *(*int32)(unsafe.Add(a, uint32(cR+-12)))
	if gm == cQ {
		goto br
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cR+-8)))
	Fn12725(m, gn)
	a = m.M
br:
	cS = cL + -1
	if cS != 0 {
		cL = cS
		aL = aO
		aM = cP
		ba = (at + -1) & at
		goto bo
	}
bn:
	cT = aJ * 12 & -8
	if cT+aJ == -25 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn12725(m, gp-cT+-16)
	a = m.M
C:
	if cJ == 0 {
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(J)+52))
	Fn12725(m, gq)
	a = m.M
B:
	goto b
x:
	Fn12726(m, d)
	a = m.M
	goto y
a6:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+386)))
	q = b + 464
	fU = 20512888
	fV = m.G0
	H = fV - 16
	m.G0 = H
	ib = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = ib
	fW = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(H))) = H + 15
	if fW != 2 {
		goto bs
	}
	cw = 20512900
bt:
	m.G0 = H + 16
	fY = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = 0
	fZ = m.G0
	g = fZ - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cx
	cy = Fn1799(m, G, fY, g+44)
	a = m.M
	if cy < cx {
		goto bu
	}
	if cy == 0 {
		goto bv
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8810(m, g, am)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if f0 == 0 {
		goto bw
	}
	ic = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ig
	cz = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cB
	if cB != 0 {
		goto n
	}
	Fn2144(m, am)
	a = m.M
n:
	m.G0 = g + 96
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if f5 != 1 {
		goto bg
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ip
	if 4294967294 <= uint32(v+-1) {
		goto y
	}
	goto x
bs:
	fX = Fn8648(m, 20512896, H)
	a = m.M
	cw = fX
	goto bt
by:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f4
	il = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = il
	cz = 0
	goto bx
bv:
	*(*int64)(unsafe.Add(a, uint32(q))) = -4294967296
	goto n
bu:
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		goto bz
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	f2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f2 == 2 {
		goto bA
	}
	Fn8564(m, g+95)
	a = m.M
bA:
	f3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if f1 == f3 {
		goto by
	}
	Fn8565(m, g+56, an)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	ao = g + 56
	ih = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ik
	goto n
bz:
	Fn8566(m, g+56)
	a = m.M
	goto bB
bj:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if cF != 2 {
		ap = cF
		goto D
	}
	if l2 == 0 {
		ap = 2
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, c+8, gi, ge)
	a = m.M
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gj != 0 {
		goto bk
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	ap = gk
D:
	cG = 0
	if ap&255 == 2 {
		goto bC
	}
	cH = ap
bD:
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(cH)
	cI = cG
	goto bl
bC:
	cH = cG
	goto bD
bm:
	if ab&255 == 2 {
		goto bE
	}
	aP = ab
bF:
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b0
	iG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iN
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	if cl == 2 {
		goto bG
	}
	aQ = cl
bH:
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+334)) = uint16(fT)
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dX
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(cU)
	if b0 != 0 {
		goto e
	}
	if v != -1 {
		goto e
	}
	if cv&65535 != 0 {
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if gr != -1 {
		goto e
	}
	if aQ&1 != 0 {
		goto e
	}
	if aI != -1 {
		goto e
	}
	cV = 1
	cW = cU & cV
	gs = m.G0
	w = gs - 16
	m.G0 = w
	if aP&cV != 0 {
		goto bI
	}
	if cW != 0 {
		goto bJ
	}
	cX = 20504216
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if gt == 3 {
		y = cX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 20504216
	Fn9434(m, 20504220, w+12)
	a = m.M
	y = cX
d:
	m.G0 = w + 16
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2 + 1
	if c2 < 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gx
	u = b + 224
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if c3 == -1 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aR == 0 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if c4 == 0 {
		goto bL
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	iO = *(*int64)(unsafe.Add(a, uint32(aS)))
	c5 = c4
	aT = aS
	aU = aS + 8
	bb = (iO ^ -1) & -9187201950435737472
bM:
	if bb != 0 {
		aW = aT
		c9 = aU
		au = bb
		goto bN
	}
	c6 = aT
	aV = aU
bO:
	c7 = aV + 8
	c8 = c6 + -96
	iP = *(*int64)(unsafe.Add(a, uint32(aV)))
	dM = -9187201950435737472
	dN = iP & dM
	if dN == dM {
		c6 = c8
		aV = c7
		goto bO
	}
	aW = c8
	c9 = c7
	au = dN ^ -9187201950435737472
bN:
	da = 0
	db = aW + (da-int32(uint32(base.I32_wrap_i64(base.I64_ctz(au)))>>3))*12
	gy = *(*int32)(unsafe.Add(a, uint32(db+-12)))
	if gy == da {
		goto bP
	}
	gz = *(*int32)(unsafe.Add(a, uint32(db+-8)))
	Fn12725(m, gz)
	a = m.M
bP:
	dc = c5 + -1
	if dc != 0 {
		c5 = dc
		aT = aW
		aU = c9
		bb = (au + -1) & au
		goto bM
	}
bL:
	dd = aR * 12 & -8
	if dd+aR == -25 {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn12725(m, gA-dd+-16)
	a = m.M
F:
	if c3 == 0 {
		goto E
	}
	gB = *(*int32)(unsafe.Add(a, uint32(u)+60))
	Fn12725(m, gB)
	a = m.M
E:
	gC = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if gC < 1 {
		goto bQ
	}
	gD = *(*int32)(unsafe.Add(a, uint32(u)+88))
	Fn12725(m, gD)
	a = m.M
bQ:
	gE = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if gE < 1 {
		goto bR
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)+100))
	Fn12725(m, gF)
	a = m.M
bR:
	gG = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if gG == 0 {
		goto bS
	}
	gH = *(*int32)(unsafe.Add(a, uint32(u)+76))
	Fn12725(m, gH)
	a = m.M
bS:
	goto b
bE:
	aP = 0
	goto bF
bG:
	aQ = 0
	goto bH
e:
	de = 120
	gI = m.G0
	df = gI - 16
	m.G0 = df
	aX = Fn12722(m, de)
	a = m.M
	if aX != 0 {
		goto bT
	}
	Fn8571(m, 8, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if cW != 0 {
		goto bU
	}
	cZ = 20504224
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if gv == 3 {
		y = cZ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 20504224
	Fn9434(m, 20504228, w+12)
	a = m.M
	y = cZ
	goto d
bJ:
	cY = 20504248
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if gu == 3 {
		y = cY
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 20504248
	Fn9434(m, 20504252, w+12)
	a = m.M
	y = cY
	goto d
bU:
	c0 = 20504256
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if gw == 3 {
		y = c0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 20504256
	Fn9434(m, 20504260, w+12)
	a = m.M
	y = c0
	goto d
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	dg = 120
	base.MemoryCopy(m, aX, b+224, dg)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 62
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aq = Fn12722(m, 112)
	a = m.M
	if aq != 0 {
		goto bW
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.G0 = df + 16
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	goto b
bW:
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4294967297
	base.MemoryCopy(m, aq+8, b+dg, int32(104))
	goto bX
}
func Fn10313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dn, b, do, aM, aN, dp, aj, aO, dq, dr, aP, d, K, L, aQ, aR int32
	var aS, aT, N, ds, dt, du, dv, dw, c, aU, dx, dy, ak, dz, aV, aW int32
	var aX, aY, aZ, a0, dA, a1, a2, dB, a3, t, a4, O, dC, dD, x, dE int32
	var dF, a5, a6, dG, a7, y, dH, l, e, a8, a9, P, dI, Q, al, R int32
	var u, dJ, ba, bb, S, bc, bd, be, T, U, V, dK, dL, W, X, bf int32
	var Y, dM, dN, dO, z, dP, dQ, bg, bh, dR, bi, A, dS, n, f, bj int32
	var bk, am, dT, bl, bm, bn, bo, dU, dV, bp, bq, br, bs, Z, dW, dX int32
	var aa, dY, ab, dZ, d0, d1, d2, d3, B, d4, d5, bt, bu, d6, bv, C int32
	var d7, o, g, bw, bx, d8, by, r, h, bz, d9, an, ao, ap, aq, bA int32
	var bB, bC, ar, as, at, au, bD, bE, av, v, s, i, bF, ea, aw, ax int32
	var ay, az, bG, bH, bI, aA, aB, aC, aD, bJ, bK, aE, w, eb, ac, ec int32
	var ed, ee, ef, eg, D, eh, ei, bL, bM, ej, bN, E, ek, p, j, bO int32
	var bP, el, ad, em, en, eo, ep, eq, F, er, es, bQ, bR, et, bS, G int32
	var eu, q, k, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var ev, ew, ex, ey, ez, eA, b5, b6, b7, b8, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, b9, ca, cb, ae, cc, af, aF, H int64
	var cd, aG, ce, cf, cg, ch, ci, cj, ck, cl, ag, cm, eP, aH, aI, I int64
	var cn, aJ, co, cp, cq, cr, cs, ct, aK, eQ, ah, cu, cv, J, aL, ai int64
	var cw, cx, cy, cz, cA, cB, eR, eS, cC, cD, eT, eU, cE, cF, cG, cH int64
	var eV, eW, eX, eY, eZ, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, e0, e1 int64
	var e2, e3, e4, cR, cS, cT, cU, cV, cW, cX, cY, cZ, e5, e6, e7, e8 int64
	var e9, c0, c1, c2, c3, c4, c5, c6, c7, c8, fa, fb, fc, fd, fe, c9 int64
	var da, db, dc, dd, de, df, dg, dh, ff, fg, fh, fi, fj, di, dj, dk int64
	var dl, dm int64
	dn = m.G0
	b = dn - 240
	m.G0 = b
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aM == 2 {
		goto A
	}
	aN = aM
B:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn10148(m, b+112, l2, aN&3, dp)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ew
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO == -1 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dq
	ex = *(*int64)(unsafe.Add(a, uint32(b)+141))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eA
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
a:
	m.G0 = b + 240
	return
A:
	aN = do
	goto B
C:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch dr {
	default:
	case 1:
		goto D
	case 2:
		aP = aj
		goto t
	}
u:
	d = *(*int32)(unsafe.Add(a, uint32(b)+224))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if 1 < uint32(K) {
		goto E
	}
	L = 0
F:
	switch L {
	default:
	case 1:
		goto G
	case 2:
		goto H
	}
	if 2 <= uint32(K) {
		goto f
	}
	aT = 1
	if K&aT != 0 {
		goto I
	}
	N = -1
J:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn9722(m, b+112, d*N, ds*N, dt*N)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if du != 0 {
		goto K
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = dv
L:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if aU == 255 {
		goto o
	}
	Fn8854(m, b+152, b+224)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dx == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eM
	dy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dy
b:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	switch L {
	case 0:
		goto a
	case 1:
		goto N
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto a
	}
w:
	Fn2144(m, d)
	a = m.M
	goto a
t:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aP)
	goto u
D:
	if aj&255 != 0 {
		goto u
	}
	aP = 0
	goto t
f:
	c = d
	goto L
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
	goto f
H:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		goto f
	}
	aS = aR
	goto x
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ < 1073741824 {
		aS = aQ
		goto x
	}
	goto f
E:
	L = K + -1
	goto F
I:
	N = aT
	goto J
K:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = b8
	eB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = b7
	eC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b6
	eD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eE
	dw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dw
	goto a
y:
	Fn2144(m, d)
	a = m.M
	goto a
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto a
	}
	goto y
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 == 0 {
		goto y
	}
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if el != 0 {
		goto R
	}
	ad = -1
S:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	en = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn9722(m, b+112, ad*em, ad*en, eo*ad)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ep != 1 {
		goto T
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dh
	ff = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dg
	fg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = df
	fh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = de
	fi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fi
	eq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eq
	F = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if F == 0 {
		goto g
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[23]))
	if er < es {
		goto U
	}
	Fn8601(m, F)
	a = m.M
V:
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if eb != 0 {
		goto X
	}
	ac = -1
Y:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9722(m, b+112, ac*ec, ac*ed, ee*ac)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ef != 1 {
		goto Z
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = c8
	fa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = c7
	fb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c6
	fc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c5
	fd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fd
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eg
	D = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if D == 0 {
		goto h
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[23]))
	if eh < ei {
		goto aa
	}
	Fn8601(m, D)
	a = m.M
ab:
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	switch L {
	case 0:
		goto a
	case 1:
		goto P
	default:
		goto O
	}
M:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eO
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if ak == 2 {
		goto z
	}
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dz != 0 {
		goto ac
	}
	cb = ca*-86400 - b9
	ae = cb
	cc = cb >> 63
	aV = -1
ad:
	af = 0
	aW = b + 32
	aF = 1000000
	H = 32
	cd = int64(uint64(ae) >> (uint(H) % 64))
	aG = 4294967295
	ce = ae & aG
	cf = aF * ce
	cg = int64(uint64(cf)>>(uint(H)%64)) + aF*cd
	ch = cg&aG + af*ce
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = af*ae + cc*aF + af*cd + int64(uint64(cg)>>(uint(H)%64)) + int64(uint64(ch)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(aW))) = ch<<(uint(H)%64) | cf&aG
	aX = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = base.I64_extend_i32_u(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = base.I64_extend_i32_u(aZ)
	if ak&aX != 0 {
		goto ae
	}
	ck = cj*-86400 - ci
	cl = ck >> 63
	ag = ck
	a0 = -1
af:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a1 = b + 16
	aH = 1000000
	aI = 0
	I = 32
	cn = int64(uint64(ag) >> (uint(I) % 64))
	aJ = 4294967295
	co = ag & aJ
	cp = aH * co
	cq = int64(uint64(cp)>>(uint(I)%64)) + aH*cn
	cr = cq&aJ + aI*co
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = aI*ag + cl*aH + aI*cn + int64(uint64(cq)>>(uint(I)%64)) + int64(uint64(cr)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(a1))) = cr<<(uint(I)%64) | cp&aJ
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = base.I64_extend_i32_s(a2 * a0)
	aK = cs + ct
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eQ + ct>>63 + base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(cs)))
	if aK|ah == 0 {
		goto ag
	}
	cu = base.I64_extend_i32_s(dA * aV)
	cv = cm + cu
	J = 63
	aL = eP + cu>>(uint(J)%64) + base.I64_extend_i32_u(base.B2i32(uint64(cv) < uint64(cm)))
	dB = m.G0
	a3 = 32
	t = dB - a3
	m.G0 = t
	ai = aL >> (uint(J) % 64)
	cw = ai ^ cv
	cx = int64(uint64(aL) >> (uint(J) % 64))
	cy = cw + cx
	cz = ah >> (uint(J) % 64)
	cA = cz ^ aK
	cB = cA + int64(uint64(ah)>>(uint(J)%64))
	Fn12738(m, t, cy, ai^aL+base.I64_extend_i32_u(base.B2i32(uint64(cy) < uint64(cw))), cB, cz^ah+base.I64_extend_i32_u(base.B2i32(uint64(cB) < uint64(cA))), t+16)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(t)+24))
	eS = *(*int64)(unsafe.Add(a, uint32(t)+16))
	cC = eS ^ ai
	cD = cC + cx
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR ^ ai + base.I64_extend_i32_u(base.B2i32(uint64(cD) < uint64(cC)))
	m.G0 = t + a3
	eT = *(*int64)(unsafe.Add(a, uint32(b)))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if eT|eU == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	a4 = 1
	if ak&a4 != 0 {
		goto ah
	}
	O = -1
ai:
	Fn9722(m, b+112, O*aZ, O*aY, a2*O)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dC != 1 {
		goto aj
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cH
	eV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cG
	eW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cF
	eX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cE
	eY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eY
	dD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dD
	x = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if x == 0 {
		goto i
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[23]))
	if dE < dF {
		goto ak
	}
	Fn8601(m, x)
	a = m.M
al:
	goto b
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if am == 2 {
		goto j
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dT != 0 {
		goto am
	}
	if am&1 != 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bl == bm {
		goto an
	}
	Z = base.B2i32(uint32(bl) < uint32(bm))
p:
	if Z == 0 {
		goto k
	}
j:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if d8 == 2 {
		goto ao
	}
	by = 48
	r = b + by
	h = l1 + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if d9 != 0 {
		goto ap
	}
	if bz&1 != 0 {
		av = 255
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if an == ao {
		goto aq
	}
	v = base.B2i32(uint32(ao) < uint32(an)) - base.B2i32(uint32(an) < uint32(ao))
d:
	if base.I32_extend8_s(v) < 0 {
		goto W
	}
ao:
	if aU == 2 {
		goto o
	}
	s = b + 48
	i = l1 + 64
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if ea != 0 {
		goto ar
	}
	if bF&1 != 0 {
		aE = 255
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if aw == ax {
		goto as
	}
	w = base.B2i32(uint32(ax) < uint32(aw)) - base.B2i32(uint32(aw) < uint32(ax))
e:
	if base.I32_extend8_s(w) < 1 {
		goto Q
	}
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bf = 1
	if P&bf != 0 {
		goto at
	}
	Y = -1
au:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9722(m, b+112, Y*X, Y*dM, W*Y)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 1 {
		goto av
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cQ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cP
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cO
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cN
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e3
	dO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dO
	z = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if z == 0 {
		goto m
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if dP < dQ {
		goto aw
	}
	Fn8601(m, z)
	a = m.M
ax:
	goto b
ay:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(dL) <= uint32(S) {
		goto c
	}
	W = S
	X = u
	goto l
ag:
	Fn8594(m, 19631972, 115, 19581184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if P == 2 {
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dI != 0 {
		goto az
	}
	if P&1 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al == R {
		goto aA
	}
	T = Q
	U = al
	V = base.B2i32(uint32(al) <= uint32(R))
s:
	if V == 0 {
		W = T
		X = U
		goto l
	}
	goto c
ac:
	ae = ca*86400 + b9
	cc = 0
	aV = 1
	goto ad
ae:
	cl = af
	ag = cj*86400 + ci
	a0 = aX
	goto af
ah:
	O = a4
	goto ai
aj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+124, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483625
	y = b + 112
	dH = m.G0
	l = dH - 48
	m.G0 = l
	e = Fn12722(m, 72)
	a = m.M
	if e == a7 {
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	a9 = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	eZ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eZ
	cI = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cM
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = cM
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cL
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = l + 48
	goto b
i:
	goto al
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto i
	}
	Fn2144(m, x)
	a = m.M
	goto i
aB:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(Q) <= uint32(dK) {
		goto c
	}
	W = Q
	X = R
	goto l
aE:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bc == u {
		goto aF
	}
	T = S
	U = u
	V = base.B2i32(uint32(bc) <= uint32(u))
	goto s
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == bb {
		goto aD
	}
	T = Q
	U = R
	V = base.B2i32(uint32(ba) <= uint32(bb))
	goto s
az:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P&1 != 0 {
		goto aE
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = dJ
	X = u
	goto l
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bd == be {
		goto ay
	}
	T = S
	U = u
	V = base.B2i32(uint32(bd) <= uint32(be))
	goto s
at:
	Y = bf
	goto au
av:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483626
	A = b + 64
	dS = m.G0
	n = dS - 48
	m.G0 = n
	f = Fn12722(m, 72)
	a = m.M
	if f == bi {
		goto aG
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	e4 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e4
	cR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = n + 48
	goto b
m:
	goto ax
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
	goto m
aG:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aa = l1 + 32
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+12)))
	if dY != 0 {
		goto aI
	}
	ab = -1
aJ:
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	Fn9722(m, b+112, ab*dZ, ab*d0, d1*ab)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 1 {
		goto aK
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cZ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cY
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cX
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cW
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e8
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d3
	B = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if B == 0 {
		goto n
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d4 < d5 {
		goto aL
	}
	Fn8601(m, B)
	a = m.M
aM:
	goto b
aN:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(dW) < uint32(dX) {
		goto j
	}
	goto k
am:
	if am&1 == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bp == bq {
		goto aO
	}
	Z = base.B2i32(uint32(bp) < uint32(bq))
	goto p
an:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn != bo {
		Z = base.B2i32(uint32(bn) < uint32(bo))
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(dU) < uint32(dV) {
		goto j
	}
	goto k
aO:
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if br == bs {
		goto aN
	}
	Z = base.B2i32(uint32(br) < uint32(bs))
	goto p
aI:
	ab = 1
	goto aJ
aK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483627
	C = b + 64
	d7 = m.G0
	o = d7 - 48
	m.G0 = o
	g = Fn12722(m, 72)
	a = m.M
	if g == bv {
		goto aP
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	bx = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	e9 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e9
	c0 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = c4
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = c4
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = c3
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = o + 48
	goto b
n:
	goto aM
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto n
	}
	Fn2144(m, B)
	a = m.M
	goto n
aP:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = av
	goto d
ap:
	bC = 1
	if bz&bC == 0 {
		av = bC
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if ar == as {
		goto aR
	}
	v = base.B2i32(uint32(as) < uint32(ar)) - base.B2i32(uint32(ar) < uint32(as))
	goto d
aq:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ap != aq {
		v = base.B2i32(uint32(aq) < uint32(ap)) - base.B2i32(uint32(ap) < uint32(aq))
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = base.B2i32(uint32(bB) < uint32(bA)) - base.B2i32(uint32(bA) < uint32(bB))
	goto q
aR:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if at != au {
		v = base.B2i32(uint32(au) < uint32(at)) - base.B2i32(uint32(at) < uint32(au))
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = base.B2i32(uint32(bE) < uint32(bD)) - base.B2i32(uint32(bD) < uint32(bE))
	goto d
r:
	w = aE
	goto e
ar:
	bI = 1
	if bF&bI == 0 {
		aE = bI
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA == aB {
		goto aS
	}
	w = base.B2i32(uint32(aB) < uint32(aA)) - base.B2i32(uint32(aA) < uint32(aB))
	goto e
as:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ay != az {
		w = base.B2i32(uint32(az) < uint32(ay)) - base.B2i32(uint32(ay) < uint32(az))
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = base.B2i32(uint32(bH) < uint32(bG)) - base.B2i32(uint32(bG) < uint32(bH))
	goto r
aS:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aC != aD {
		w = base.B2i32(uint32(aD) < uint32(aC)) - base.B2i32(uint32(aC) < uint32(aD))
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	w = base.B2i32(uint32(bK) < uint32(bJ)) - base.B2i32(uint32(bJ) < uint32(bK))
	goto e
X:
	ac = 1
	goto Y
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483628
	E = b + 64
	ek = m.G0
	p = ek - 48
	m.G0 = p
	j = Fn12722(m, 72)
	a = m.M
	if j == bN {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	bP = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	fe = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fe
	c9 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = dd
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = dd
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = dc
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = p + 48
	goto b
h:
	goto ab
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto h
	}
	Fn2144(m, D)
	a = m.M
	goto h
aT:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ad = 1
	goto S
T:
	et = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483629
	G = b + 64
	eu = m.G0
	q = eu - 48
	m.G0 = q
	k = Fn12722(m, 72)
	a = m.M
	if k == bS {
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	bU = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	fj = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fj
	di = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = dm
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = dm
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dl
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dk
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = q + 48
	goto b
g:
	goto V
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto g
	}
	Fn2144(m, F)
	a = m.M
	goto g
aV:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn10325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b5, b, aL, b6, b7, i, b8, b9, ca, cb, aM, aN, aO, cc, af int32
	var cd, ce, cf, aP, ag, W, l, t, n, at, cg, ch, ci, X, au, u int32
	var cj, aQ, ah, ai, J, v, ck, cl, aR, aS, cm, cn, co, cp, aT, aU int32
	var cq, cr, K, aV, aW, cs, ct, cu, L, cv, cw, aX, av, aw, cx, aY int32
	var ax, w, aZ, a0, ay, cy, j, cz, cA, cB, cC, a1, a2, a3, cD, aj int32
	var cE, cF, cG, a4, ak, Y, o, cH, cI, cJ, cK, cL, az, g, a5, a6 int32
	var cM, a7, a8, a9, cN, al, ba, bb, bc, bd, cO, cP, aA, aB, am, aC int32
	var Z, x, aa, cQ, be, cR, p, cS, cT, cU, cV, aD, y, bf, bg, bh int32
	var ab, ac, ad, ae, cW, cX, N, O, P, Q, R, S, bi, bj, an, ao int32
	var ap, aq, ar, bk, bl, z, A, B, C, d, q, f, D, E, F, G int32
	var cY, cZ, bm, c0, bn, aE, bo, bp, T, bq, br, aF, c1, c2, c3, c4 int32
	var bs, c5, c6, c7, bt, c8, c9, da, db, H, dc, as, aG, aH, k, bu int32
	var bv, bw, bx, dd, aI, h, by, bz, de, aJ, bA, bB, df, dg, bC, dh int32
	var r, di, dj, dk, I, s, dl, e, aK, dm, bD, bE, bF, bG, dn, do int32
	var dp, bH, dq, dr, c, U, bI, ds, dt, du, bJ, dv, dw int32
	var dx, dy, dz, dA, bK, dB, bL, bM, bN, bO, bP, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var bQ, bR, bS, bT, bU, bV, dX, dY, dZ, d0, bW, bX, bY, bZ, b0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, b1, b2, b3, b4, ed int64
	var ee, ef, eg int64
	_ = c0
	V = 0
	b5 = m.G0
	b = b5 - 352
	m.G0 = b
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	b7 = m.G0
	i = b7 - 48
	m.G0 = i
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if b9 == 3 {
		aM = 20514352
		goto t
	}
	Fn8547(m, i+8)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ca != 0 {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = cb
t:
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == aO {
		l = l2
		goto d
	}
	cc = Fn2627(m, aN, aO)
	a = m.M
	if cc != 0 {
		l = l2
		goto d
	}
	af = 0
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if cd == 3 {
		aP = 20514352
		goto v
	}
	Fn8547(m, i+8)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ce != 0 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = cf
v:
	ag = *(*int32)(unsafe.Add(a, uint32(aP)))
	W = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < W {
		l = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = W + 1
	if W == 1073741823 {
		l = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = W
	if W != 0 {
		l = af
		goto d
	}
	Fn2144(m, ag)
	a = m.M
	l = af
d:
	m.G0 = i + 48
	if l == 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	n = t + 8
	at = 24
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+96)))
	if cg != 1 {
		L = at
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if ch != 1 {
		goto y
	}
	aQ = t + 12
z:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	v = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if uint32(J) < uint32(v) {
		goto g
	}
	if uint32(ah) < uint32(J) {
		goto g
	}
	if v == ah {
		goto j
	}
	if v == 0 {
		goto A
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ai+v))))
	if ck <= -65 {
		goto g
	}
A:
	if J == ah {
		goto j
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(ai+J))))
	if cl <= -65 {
		goto g
	}
j:
	aR = J - v
	aS = ai + v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cm != 1 {
		L = at
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if co != 47 {
		L = at
		goto f
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+92)))
	if cp == 3 {
		L = 80
		goto f
	}
	aT = 80
	aU = t + aT
	cq = 0
	cr = m.G0
	K = cr - 16
	m.G0 = K
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cq
	aW = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t + 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+12)))
	if cs == 3 {
		goto C
	}
	Fn9157(m, aU, K+4)
	a = m.M
k:
	m.G0 = K + 16
	L = aT
f:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cv == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aX) < uint32(cw) {
		goto E
	}
D:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= aw {
		aY = av
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = cx
F:
	d = aY
	q = aw
	f = 2
	D = L
	E = V
	F = V
	G = V
c:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	dX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(E)
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cZ == -1 {
		goto G
	}
	bm = 28
	c0 = base.B2i32(f == 2)
	if f == 2 {
		goto H
	}
	bn = b + bm
I:
	aE = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = 40
	if f == 2 {
		goto J
	}
	bp = b + bo
K:
	T = *(*int32)(unsafe.Add(a, uint32(bp)))
	if T == 0 {
		goto l
	}
	bq = 32
	if f == 2 {
		goto L
	}
	br = b + bq
M:
	aF = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(T) < uint32(aF) {
		goto N
	}
	if T != aF {
		goto m
	}
l:
	c2 = Fn8985(m, l1+8, aE, T)
	a = m.M
	if c2 == 0 {
		goto O
	}
G:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c4 == -1 {
		goto P
	}
	bs = l1 + 84
Q:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if c7 == -1 {
		goto R
	}
	bt = l1 + 96
S:
	Fn10465(m, b+224, b+8, c3, bs, c5, c6, bt)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c8 != -1 {
		goto T
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((c9+-1)&255) {
		goto U
	}
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(da)
U:
	base.MemoryCopy(m, b+128, b+8, int32(92))
	db = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if db != 2 {
		goto V
	}
	bJ = b + 132
W:
	dv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dv
a:
	m.G0 = b + 352
	return
X:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	goto a
n:
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bk {
		z = an
		A = ao
		B = ap
		C = aq
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl
	if bl != 0 {
		z = an
		A = ao
		B = ap
		C = aq
		goto b
	}
	Fn2144(m, ar)
	a = m.M
	z = an
	A = ao
	B = ap
	C = aq
	goto b
o:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cQ == 0 {
		goto Y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(be) < uint32(am) {
		goto Z
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10463(m, b+128, Z, am, cR, ay&1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if p != 2 {
		goto aa
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dI
	cS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ab = cS
	ac = cU
	ad = cT
	ae = cV
ab:
	if aC != 0 {
		Fn12726(m, Z)
		a = m.M
	}
	if o != 0 {
		z = ab
		A = ac
		B = ad
		C = ae
		goto b
	}
	if aa == -2 {
		an = ab
		ao = ac
		ap = ad
		aq = ae
		ar = x
		goto n
	}
	if aa < 1 {
		z = ab
		A = ac
		B = ad
		C = ae
		goto b
	}
	Fn12726(m, x)
	a = m.M
	z = ab
	A = ac
	B = ad
	C = ae
	goto b
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ba != -2 {
		goto ac
	}
	Fn9641(m, b+8, al)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd == -1 {
		aA = bb
		aB = bc
		goto q
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dF
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = cO
	ao = bc
	ap = bb
	aq = bd
	ar = al
	goto n
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cN
	dC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = dC
	goto p
ae:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a9 = 1
	z = a9
	A = a9
	B = a7
	C = a8
	goto b
x:
	if aL == 2 {
		goto ag
	}
	ay = aL
ah:
	cy = m.G0
	j = cy - 48
	m.G0 = j
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if cA == 3 {
		a1 = 20514768
		goto ai
	}
	Fn8545(m, j+8)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cB != 0 {
		goto aj
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = cC
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == a3 {
		o = l2
		goto e
	}
	cD = Fn2627(m, a2, a3)
	a = m.M
	if cD != 0 {
		o = l2
		goto e
	}
	aj = 0
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if cE == 3 {
		a4 = 20514768
		goto ak
	}
	Fn8545(m, j+8)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cF != 0 {
		goto al
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = cG
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(a4)))
	Y = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Y {
		o = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = Y + 1
	if Y == 1073741823 {
		o = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = Y
	if Y != 0 {
		o = aj
		goto e
	}
	Fn2144(m, ak)
	a = m.M
	o = aj
e:
	m.G0 = j + 48
	if o == 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn8944(m, b+300, cH+8)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+304))
	am = cJ
	aC = base.B2i32(0 < cI)
	Z = cK
	x = V
	aa = V
	goto o
w:
	Fn8602(m, i+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8602(m, i+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8634(m, ai, ah, v, J, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ci != 0 {
		aQ = t + 20
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+24))
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	u = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if u == 0 {
		goto i
	}
	if uint32(u) < uint32(X) {
		goto an
	}
	if X == u {
		goto i
	}
ao:
	Fn8634(m, au, X, u, X, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = X - u
	aS = au + u
	goto B
an:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(au+u))))
	if cj < -64 {
		goto ao
	}
	goto i
C:
	Fn4273(m, aW)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = aV
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cu == ct {
		goto k
	}
	Fn8563(m)
	a = m.M
	goto k
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = Fn12723(m, 72)
	a = m.M
	if w == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aZ + 1
ap:
	a0 = -1
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = a0
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	a7 = w
	a8 = 0
	goto r
ag:
	ay = b6
	goto ah
am:
	Fn10343(m, b+8, l2, ay&1, 0)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cL == -1 {
		goto ad
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dA
	bK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	if base.I32_wrap_i64(bK) == -1 {
		goto p
	}
	Fn9637(m, b+312)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	a6 = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	dB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dB
	cM = 0
	bL = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = a6
	a7 = g
	a8 = cM
	goto r
al:
	Fn8602(m, j+16, 19579831, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8602(m, j+16, 19579831, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = -1
	am = aA
	aC = 0
	Z = aB
	x = al
	aa = ba
	goto o
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aA = cP
	aB = al
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dN
	cW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	dO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	N = Fn10464(m, b+8, Z, am, cX)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dW
	O = *(*int32)(unsafe.Add(a, uint32(b)+144))
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	R = *(*int32)(unsafe.Add(a, uint32(b)+132))
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aC != 0 {
		Fn12726(m, Z)
		a = m.M
	}
	if o != 0 {
		d = R
		q = O
		f = p
		D = S
		E = N
		F = P
		G = Q
		goto c
	}
	if aa == -2 {
		goto ar
	}
	if aa < 1 {
		d = R
		q = O
		f = p
		D = S
		E = N
		F = P
		G = Q
		goto c
	}
	Fn12726(m, x)
	a = m.M
	d = R
	q = O
	f = p
	D = S
	E = N
	F = P
	G = Q
	goto c
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = Fn12723(m, 72)
	a = m.M
	if y == 0 {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bf + 1
as:
	bg = -1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	bh = 1
	ab = bh
	ac = bh
	ad = y
	ae = 0
	goto ab
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		d = R
		q = O
		f = p
		D = S
		E = N
		F = P
		G = Q
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		d = R
		q = O
		f = p
		D = S
		E = N
		F = P
		G = Q
		goto c
	}
	Fn2144(m, x)
	a = m.M
	d = R
	q = O
	f = p
	D = S
	E = N
	F = P
	G = Q
	goto c
at:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b4
	ed = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b3
	ee = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = b2
	ef = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = b1
	eg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eg
	dw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dw
	goto a
au:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8571(m, 1, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	I = b + 312
	s = b + 128
	dl = m.G0
	e = dl - 48
	m.G0 = e
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+84)))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+76))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if dn == 3 {
		bH = 20514352
		goto ax
	}
	Fn8547(m, e+8)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if do != 0 {
		goto ay
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = dp
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(bH)))
	Fn8599(m, e+8, 20217688, dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dr != 1 {
		goto az
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if bG == 0 {
		goto aA
	}
	Fn12725(m, bF)
	a = m.M
aA:
	if uint32(aK) < 2 {
		goto h
	}
	switch aK + -2 {
	default:
	case 1:
		goto aB
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto au
	}
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = by + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aI
	bz = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d0
	bW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if de != 2 {
		goto aD
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bA {
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bB
	if bB != 0 {
		goto a
	}
	Fn2144(m, aJ)
	a = m.M
	goto a
O:
	H = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if H != 0 {
		goto aE
	}
	aG = 1
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto av
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bu + 1
aF:
	bv = -1
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bv
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if f != 2 {
		goto aG
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
H:
	bn = d + bm
	goto I
J:
	bp = d + bo
	goto K
m:
	Fn11158(m, aE, aF, 0, T, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(aE+T))))
	if -65 < c1 {
		goto l
	}
	goto m
L:
	br = d + bq
	goto M
P:
	bs = 0
	goto Q
R:
	bt = 0
	goto S
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	as = Fn12723(m, H)
	a = m.M
	if as == 0 {
		goto aw
	}
	if H == 0 {
		aG = as
		goto s
	}
	base.MemoryCopy(m, as, dc, H)
	aG = as
	goto s
aG:
	if q == 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn12726(m, dd)
	a = m.M
	goto a
aD:
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if df != 0 {
		dg = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, dg)
		a = m.M
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if uint32(bC) < 2 {
		goto a
	}
	switch bC + -2 {
	default:
	case 1:
		goto aH
	}
	dh = m.G0
	r = dh - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 20103324
	di = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn11145(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dj == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn12726(m, dk)
	a = m.M
	goto a
aI:
	du = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if du == 1 {
		goto at
	}
	bJ = b + 312 | 4
	goto W
ay:
	Fn8602(m, e+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = e + 48
	goto aI
az:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	d5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d6
	U = b + 152
	d7 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(U)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(U)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ec
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bE
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	bI = b + 213
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(c)+93)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bI)+3))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dt
	goto h
aB:
	if bE == 0 {
		goto h
	}
	Fn12725(m, bD)
	a = m.M
	goto h
}
func Fn10361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b7, b, b8, n, b9, ca, D, aj, u, cb, ak, cc, v, E, al, H int32
	var cd, ce, cf, I, am, an, ao, cg, ch, ap, aq, ci, h, i, j, ar int32
	var cj, ck, cl, as, cm, cn, q, at, au, co, cp, cq, cr, F, aa, av int32
	var cs, aw, ax, ct, g, ay, cu, cv, cw, az, aA, aB, aC, aD, aE, r int32
	var aF, cx, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, cy, cz int32
	var cA, cB, cC, aS, aT, s, cD, cE, ab, k, aU, aV, aW, aX, ac, aY int32
	var cF, aZ, cG, c, o, cH, cI, a0, J, cJ, cK, cL, cM, w, a1, a2 int32
	var cN, cO, cP, cQ, K, a3, cR, a4, e, cS, ad, a5, cT, cU, a6, cV int32
	var cW, cX, cY, cZ, a7, a8, a9, ba, ae, bb, c0, bc, c1, c2, af, c3 int32
	var ag, L, c4, c5, c6, x, N, bd, be, bf, c7, c8, bg, O, c9, da int32
	var db, dc, y, bh, bi, dd, de, df, dg, P, bj, dh, bk, f, di, z int32
	var Q, bl, dj, dk, dl, dm, bm, dn, do, t, bn, bo, dp, dq, dr, ds int32
	var bp, dt, du, dv, ah, R, dw, dx, dy, A, S, bq, T, dz, B, U int32
	var br, dA, bs, bt, G, dB, dC, C, dD, V, dE, dF, dG, W, bu, bv int32
	var dH, bw, bx, by, bz, dI, dJ, bA, bB, dK, dL, bC, X, dM, bD, bE int32
	var p, bF, dN, dO, dP, d, dQ, Y, bG, bH, ai, bI, bJ, l, bK, bL int32
	var Z, bM, bN int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, bO, bP, bQ, bR, d8, d9, ea, eb, ec, bS, bT, bU, bV, ed, ee int64
	var ef, eg, bW, bX, bY, bZ, eh, ei, ej, ek, el, em, en, eo, b0, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, b1, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, b2, e7, b3, b4 int64
	var b5, b6, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	_, _ = cj, dk
	b7 = m.G0
	b = b7 - 224
	m.G0 = b
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if b8 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&32 != 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741824 <= D {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = D + 1
	if D == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, 20190240)
	a = m.M
e:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if ci != 0 {
		goto E
	}
	Fn10357(m, b+96, l1, l2, l4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == -1 {
		goto F
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
a:
	m.G0 = b + 224
	return
D:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
G:
	u = b + 96
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = 0
	cc = m.G0
	v = cc - 48
	m.G0 = v
	E = Fn2567(m, ak)
	a = m.M
	if E == ak {
		goto H
	}
	al = Fn861(m, cb, E, n)
	a = m.M
	if al == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = al
	am = 0
J:
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, E)
	a = m.M
l:
	m.G0 = v + 48
	cg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cg != 1 {
		goto K
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	Fn10417(m, l0, b+32, n)
	a = m.M
L:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
M:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ce = *(*int32)(unsafe.Add(a, _consts[24]))
	if ce == 2 {
		goto O
	}
	Fn8564(m, v+47)
	a = m.M
O:
	cf = *(*int32)(unsafe.Add(a, _consts[25]))
	if cd == cf {
		goto M
	}
	Fn8565(m, v+8, H)
	a = m.M
P:
	I = v + 8
	dR = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = dU
	am = 1
	goto J
N:
	Fn8566(m, v+8)
	a = m.M
	goto P
K:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	goto L
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = ax
	if Z == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto a
	}
	Fn2144(m, Z)
	a = m.M
	goto a
b:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
f:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(l2)))
	dO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	dP = m.G0
	d = dP - 112
	m.G0 = d
	if bF == 0 {
		goto g
	}
	Fn9192(m, d, p, bF, dO)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if dQ == 0 {
		goto Q
	}
	fc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ff
	Fn10417(m, d+72, d+40, dN)
	a = m.M
	fg = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	Y = d + 80
	fh = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fk
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto j
	}
	Fn2144(m, p)
	a = m.M
j:
	m.G0 = d + 112
	goto a
R:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10370(m, b+96, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cz != 1 {
		goto S
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bZ
	eh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bY
	ei = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bX
	ej = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bW
	ek = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ek
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	if cB < cC {
		goto T
	}
	Fn8601(m, g)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10370(m, b+96, cu)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cv != 1 {
		goto U
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bR
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bQ
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bP
	ea = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bO
	eb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eb
	cw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
E:
	cj = 0
	d2 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = d2
	ck = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 223
	if ck == 2 {
		F = 20506980
		goto V
	}
	cl = 20506976
	as = b + 96
	cm = 0
	cn = m.G0
	q = cn - 32
	m.G0 = q
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cm
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = at
	co = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = co
	d3 = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = d3
	cp = *(*int32)(unsafe.Add(a, _consts[75]))
	if cp != 2 {
		goto W
	}
	Fn4273(m, au)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = at
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cr == cq {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 32
	F = 20506980
V:
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= av {
		aw = aa
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	aw = cs
X:
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4895
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10267(m, b+96, ct+8, l2, l4)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == -1 {
		goto R
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	goto d
W:
	Fn8670(m, cl, q+8)
	a = m.M
	goto o
U:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l3 != 0 {
		goto Y
	}
	aF = b + 12
Z:
	Fn10358(m, b+96, b+8, b+24, b+28, aF)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if ec != 1 {
		goto aa
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bV
	ed = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bU
	ee = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bT
	ef = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bS
	eg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eg
	cx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cx
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto q
	}
	Fn2144(m, h)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		l = r
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		l = r
		goto b
	}
	Fn2144(m, j)
	a = m.M
	l = r
	goto b
Y:
	aF = l3
	goto Z
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto r
	}
	Fn2144(m, i)
	a = m.M
r:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		p = r
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		p = r
		goto f
	}
	Fn2144(m, j)
	a = m.M
	p = r
	goto f
S:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = 0
	k = Fn2624(m, 20213584, ab)
	a = m.M
	if k == ab {
		c = ab
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(k+20))) = k + 32
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(k+8))) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ac = k + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = ac
	aY = k + -4
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | cF&3
	aZ = aU + 3824
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cG + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = ac
	c = k
ab:
	if cE == cD {
		goto ac
	}
	o = b + 144
	if c != 0 {
		goto ad
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = cI + 88
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cH
	if J == 0 {
		goto ae
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cK = *(*int32)(unsafe.Add(a, _consts[24]))
	if cK == 2 {
		goto af
	}
	cL = 0
	cM = m.G0
	w = cM - 16
	m.G0 = w
	a1 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cL
	a2 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 223
	cN = *(*int32)(unsafe.Add(a, _consts[24]))
	if cN != 2 {
		goto ag
	}
	Fn4273(m, a2)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = a1
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cP == cO {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = w + 16
af:
	cQ = *(*int32)(unsafe.Add(a, _consts[25]))
	if cJ == cQ {
		goto ah
	}
	K = b + 144
	a3 = 0
	cR = m.G0
	a4 = 48
	e = cR - a4
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a3)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cS)
	Fn11411(m, e+36, e+47)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = eo
	m.G0 = e + a4
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ey = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eF
	dj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dj
i:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[23]))
	if dI < dJ {
		goto ai
	}
	Fn8601(m, g)
	a = m.M
c:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = m.T0[dL].(func(*base.Module, int32) int32)(m, dK)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(bC)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dM
	if X == 0 {
		l = s
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bD {
		l = s
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		l = s
		goto b
	}
	Fn2144(m, X)
	a = m.M
	l = s
	goto b
T:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
aj:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8570(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	G = b + 96
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	dC = m.G0
	C = dC - 48
	m.G0 = C
	dD = Fn2181(m, s, dB, g)
	a = m.M
	if dD != -1 {
		b2 = 0
		goto al
	}
	V = Fn4125(m)
	a = m.M
	if V == 0 {
		goto am
	}
	dE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dF = *(*int32)(unsafe.Add(a, _consts[24]))
	if dF == 2 {
		goto an
	}
	Fn8564(m, C+47)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, _consts[25]))
	if dE == dG {
		goto ao
	}
	Fn8565(m, C+8, V)
	a = m.M
ap:
	W = C + 8
	e3 = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = e6
	b2 = 1
al:
	*(*int64)(unsafe.Add(a, uint32(G))) = b2
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	Fn2144(m, g)
	a = m.M
u:
	m.G0 = C + 48
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if e7 != 1 {
		goto aq
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b6
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = b5
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = b4
	fa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = b3
	fb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fb
	dH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dH
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e2
	dA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dA
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
	goto i
ar:
	B = b + 64
	U = Fn12722(m, 8)
	a = m.M
	if U != 0 {
		goto as
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	T = b + 184
	eN = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eU
	dz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dz
	goto i
at:
	A = b + 184
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto au
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dk = 0
	eG = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eG
	dl = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 223
	if dl == 2 {
		bp = 20505428
		goto av
	}
	dm = 20505424
	bm = b + 96
	dn = 0
	do = m.G0
	t = do - 32
	m.G0 = t
	bn = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dn
	bo = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bn
	dp = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dp
	eH = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eH
	dq = *(*int32)(unsafe.Add(a, _consts[77]))
	if dq != 2 {
		goto aw
	}
	Fn4273(m, bo)
	a = m.M
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bn
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ds == dr {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = t + 32
	bp = 20505428
av:
	dt = *(*int32)(unsafe.Add(a, uint32(bp)))
	du = Fn2180(m, s, dt, c, 0)
	a = m.M
	if du != -1 {
		goto ak
	}
	dv = m.G0
	ah = dv - 16
	m.G0 = ah
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		b1 = 0
		goto ax
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dx = *(*int32)(unsafe.Add(a, _consts[24]))
	if dx == 2 {
		goto ay
	}
	Fn8564(m, ah+15)
	a = m.M
ay:
	dy = *(*int32)(unsafe.Add(a, _consts[25]))
	if dw == dy {
		goto az
	}
	Fn8565(m, b+104, R)
	a = m.M
	b1 = 1
ax:
	*(*int64)(unsafe.Add(a, uint32(b+96))) = b1
	m.G0 = ah + 16
	eI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eI != 1 {
		goto ar
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	goto v
ae:
	z = b + 144
	Q = Fn12722(m, 8)
	a = m.M
	if Q != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if c != 0 {
		goto x
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	bg = c8 + 88
	O = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = c7
	if O == 0 {
		goto at
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	da = *(*int32)(unsafe.Add(a, _consts[24]))
	if da == 2 {
		goto aB
	}
	db = 0
	dc = m.G0
	y = dc - 16
	m.G0 = y
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = db
	bi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 223
	dd = *(*int32)(unsafe.Add(a, _consts[24]))
	if dd != 2 {
		goto aC
	}
	Fn4273(m, bi)
	a = m.M
	de = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bh
	df = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if df == de {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = y + 16
aB:
	dg = *(*int32)(unsafe.Add(a, _consts[25]))
	if c9 == dg {
		goto aj
	}
	P = b + 184
	bj = 0
	dh = m.G0
	bk = 48
	f = dh - bk
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bj)
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(di)
	Fn11411(m, f+36, f+47)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = ex
	m.G0 = f + bk
	goto w
ad:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a5 == 20213584 {
		goto aD
	}
	cT = Fn2627(m, a5, 20213584)
	a = m.M
	if cT == 0 {
		goto aE
	}
aD:
	cU = Fn2470(m, c, ad)
	a = m.M
	af = cU
A:
	if -1 < af {
		goto x
	}
	c3 = m.G0
	ag = c3 - 16
	m.G0 = ag
	L = Fn4125(m)
	a = m.M
	if L == 0 {
		b0 = 0
		goto aF
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c5 == 2 {
		goto aG
	}
	Fn8564(m, ag+15)
	a = m.M
aG:
	c6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c4 == c6 {
		goto aH
	}
	Fn8565(m, b+104, L)
	a = m.M
	b0 = 1
aF:
	*(*int64)(unsafe.Add(a, uint32(b+96))) = b0
	m.G0 = ag + 16
	ep = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if ep != 1 {
		goto aI
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(o))) = et
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
ag:
	Fn11406(m, w+4)
	a = m.M
	goto t
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a6 == 20214160 {
		goto aK
	}
	cV = Fn2627(m, a6, 20214160)
	a = m.M
	if cV == 0 {
		goto B
	}
aK:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if cW != 1 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cX != 20214160 {
		goto k
	}
	cY = Fn4225(m, c)
	a = m.M
	if cY != 0 {
		goto k
	}
	cZ = Fn4225(m, ad)
	a = m.M
	if cZ == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+3836)))
	a9 = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ae = c + -8
	*(*int32)(unsafe.Add(a, uint32(ba))) = ae
	bb = c + -4
	c0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba | c0&3
	bc = a7 + 3824
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
k:
	c2 = Fn2470(m, c, ad)
	a = m.M
	af = c2
	goto A
B:
	Fn4147(m, 16960608, 3121)
	a = m.M
	af = -1
	goto A
aH:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	x = b + 144
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto aL
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bd)
	goto aM
aC:
	Fn11406(m, y+4)
	a = m.M
	goto z
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765396
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bl)
	goto h
aw:
	Fn8670(m, dm, t+8)
	a = m.M
	goto y
az:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bq)
	goto aN
as:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(U))) = 19765396
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+28)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(br)
	goto v
ao:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8566(m, C+8)
	a = m.M
	goto ap
aq:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto C
	}
	Fn2144(m, c)
	a = m.M
C:
	Fn10340(m, b+12)
	a = m.M
	p = s
	goto f
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto j
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ
	if bJ != 0 {
		goto g
	}
	Fn2144(m, ai)
	a = m.M
	goto g
}
func Fn10380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c5, b, F, bw, at, W, e, f, au, h, i, g, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, bx, c6, by, c7, bz int32
	var c8, bA, c9, bB, da, bC, db, bD, dc, bE, dd, bF, de, bG, df, bH int32
	var dg, bI, dh, bJ, di, bK, dj, bL, dk, bM, dl, aK, ad, ae, aL, af int32
	var aM, ag, aN, aO, X, aP, bN, dm, aQ, bO, aR, aS, n, ah, A, Y int32
	var dn, bP, aT, do, bQ, dp, c, j, B, S, bR, bS, aU, aV, bT, bU int32
	var dq, aW, bV, bW, ai, aX, bX, dr, ds, dt, bY, bZ, aY, aZ, b0, b1 int32
	var du, a0, b2, b3, aj, dv, b4, dw, a1, dx, dy, dz, Z, b5, dA, b6 int32
	var dB, d, k, a2, a3, b7, b8, b9, ca, cb, p, dC, cc, T, dD, ak int32
	var dE, I, a4, cd, ce, dF, cf, a5, cg, a6, dG, dH, dI, dJ, dK, ch int32
	var q, a7, ci, dL, cj, ck, dM, dN, dO, aa, dP, cl, U, dQ, al, dR int32
	var J, a8, cm, cn, dS, co, a9, cp, ba, dT, dU, dV, dW, cq, r, bb int32
	var cr, dX, cs, ct, dY, dZ, d0, G, d1, cu, C, d2, am, d3, K, bc int32
	var cv, cw, d4, cx, bd, cy, be, d5, d6, d7, d8, d9, V, s, bf, cz int32
	var ea, cA, cB, eb, ec, ed, cC, cD, l, t, L, an, ee, ao, ef, N int32
	var bg, cE, cF, eg, cG, bh, cH, bi, eh, ei, ej, ek, el, cI, u, bj int32
	var cJ, em, cK, cL, en, eo, ep, H, eq, cM, D, er, ap, es, O, bk int32
	var cN, cO, et, cP, bl, cQ, bm, eu, ev, ew, ex, ab, v, bn, cR, ey int32
	var cS, cT, ez, eA, eB, aq, bo, cU, ar, bp, cV, ac, bq, cW, cX, o int32
	var w, P, Q, eC, as, eD, R, br, cY, cZ, eE, c0, bs, c1, bt, eF int32
	var eG, eH, eI, eJ, bu, x, bv, c2, eK, c3, c4, eL, eM, eN, y, E int32
	var z, eO int32
	var eP, eQ int64
	c5 = m.G0
	b = c5 - 32
	m.G0 = b
	if l2 <= -1 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aR = 0
	aS = 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
B:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eO
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
	m.G0 = b + 32
	return
z:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	n = ag
	ah = F
	A = X
E:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if Y <= -1 {
		goto F
	}
	aq = Y & 255
	bo = A + 1
G:
	if 26 <= uint32(aq+-97) {
		ar = aq
		bp = bo
		goto k
	}
	cU = 1
	o = aq & 95
	w = cU
	P = bo
	Q = cU
b:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) <= uint32(eC-n) {
		bu = ah
		goto l
	}
	as = b + 8
	eD = m.G0
	R = eD - 16
	m.G0 = R
	br = w + n
	if uint32(w) <= uint32(br) {
		goto H
	}
	cY = 0
	Fn8633(m, cY, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	F = Fn12723(m, l2)
	a = m.M
	if F == 0 {
		goto C
	}
	if 16 <= uint32(l2) {
		goto I
	}
	ae = 0
	aL = F
	af = l2
	aM = l1
m:
	ag = ae
	aN = aL
	aO = af
	X = aM
J:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if aP < 0 {
		goto D
	}
	if uint32((aP+-97)&255) < 26 {
		goto K
	}
	bN = 0
L:
	dm = bN ^ aP
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dm)
	aQ = 1
	bO = aO + -1
	if bO != 0 {
		ag = ag + aQ
		aN = aN + aQ
		aO = bO
		X = X + aQ
		goto J
	}
	aR = af + ae
	aS = F
	goto j
I:
	bw = l2 & 2147483632
	at = l2
	W = 0
M:
	e = F + W
	f = l1 + W
	au = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	h = -1
	i = 128
	g = 7
	av = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+g))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+8))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+9))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+10))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f+11))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f+12))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f+13))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f+14))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(f+15))))
	if (int32(uint32((au^h)&i)>>(uint(g)%32))+int32(uint32((av^h)&i)>>(uint(g)%32))+int32(uint32((aw^h)&i)>>(uint(g)%32))+int32(uint32((ax^h)&i)>>(uint(g)%32))+int32(uint32((ay^h)&i)>>(uint(g)%32))+int32(uint32((az^h)&i)>>(uint(g)%32))+int32(uint32((aA^h)&i)>>(uint(g)%32))+int32(uint32((aB^h)&i)>>(uint(g)%32))+int32(uint32((aC^h)&i)>>(uint(g)%32))+int32(uint32((aD^h)&i)>>(uint(g)%32))+int32(uint32((aE^h)&i)>>(uint(g)%32))+int32(uint32((aF^h)&i)>>(uint(g)%32))+int32(uint32((aG^h)&i)>>(uint(g)%32))+int32(uint32((aH^h)&i)>>(uint(g)%32))+int32(uint32((aI^h)&i)>>(uint(g)%32))+int32(uint32((aJ^h)&i)>>(uint(g)%32)))&255 == 16 {
		goto N
	}
	ae = W
	aL = e
	af = at
	aM = f
	goto m
O:
	if ad == 0 {
		aR = bw
		aS = F
		goto j
	}
	ae = bw
	aL = F + aK
	af = ad
	aM = l1 + aK
	goto m
N:
	if uint32((aJ+-97)&255) < 26 {
		goto P
	}
	bx = 0
Q:
	c6 = bx ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(e+15))) = uint8(c6)
	if uint32((aI+-97)&255) < 26 {
		goto R
	}
	by = 0
S:
	c7 = by ^ aI
	*(*uint8)(unsafe.Add(a, uint32(e+14))) = uint8(c7)
	if uint32((aH+-97)&255) < 26 {
		goto T
	}
	bz = 0
U:
	c8 = bz ^ aH
	*(*uint8)(unsafe.Add(a, uint32(e+13))) = uint8(c8)
	if uint32((aG+-97)&255) < 26 {
		goto V
	}
	bA = 0
W:
	c9 = bA ^ aG
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(c9)
	if uint32((aF+-97)&255) < 26 {
		goto X
	}
	bB = 0
Y:
	da = bB ^ aF
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(da)
	if uint32((aE+-97)&255) < 26 {
		goto Z
	}
	bC = 0
aa:
	db = bC ^ aE
	*(*uint8)(unsafe.Add(a, uint32(e+10))) = uint8(db)
	if uint32((aD+-97)&255) < 26 {
		goto ab
	}
	bD = 0
ac:
	dc = bD ^ aD
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(dc)
	if uint32((aC+-97)&255) < 26 {
		goto ad
	}
	bE = 0
ae:
	dd = bE ^ aC
	*(*uint8)(unsafe.Add(a, uint32(e+8))) = uint8(dd)
	if uint32((aB+-97)&255) < 26 {
		goto af
	}
	bF = 0
ag:
	de = bF ^ aB
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(de)
	if uint32((aA+-97)&255) < 26 {
		goto ah
	}
	bG = 0
ai:
	df = bG ^ aA
	*(*uint8)(unsafe.Add(a, uint32(e+6))) = uint8(df)
	if uint32((az+-97)&255) < 26 {
		goto aj
	}
	bH = 0
ak:
	dg = bH ^ az
	*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(dg)
	if uint32((ay+-97)&255) < 26 {
		goto al
	}
	bI = 0
am:
	dh = bI ^ ay
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(dh)
	if uint32((ax+-97)&255) < 26 {
		goto an
	}
	bJ = 0
ao:
	di = bJ ^ ax
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(di)
	if uint32((aw+-97)&255) < 26 {
		goto ap
	}
	bK = 0
aq:
	dj = bK ^ aw
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(dj)
	if uint32((au+-97)&255) < 26 {
		goto ar
	}
	bL = 0
as:
	dk = bL ^ au
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(dk)
	if uint32((av+-97)&255) < 26 {
		goto at
	}
	bM = 0
au:
	dl = bM ^ av
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dl)
	aK = W + 16
	ad = at + -16
	if 15 < uint32(ad) {
		at = ad
		W = aK
		goto M
	}
	goto O
P:
	bx = 32
	goto Q
R:
	by = 32
	goto S
T:
	bz = 32
	goto U
V:
	bA = 32
	goto W
X:
	bB = 32
	goto Y
Z:
	bC = 32
	goto aa
ab:
	bD = 32
	goto ac
ad:
	bE = 32
	goto ae
af:
	bF = 32
	goto ag
ah:
	bG = 32
	goto ai
aj:
	bH = 32
	goto ak
al:
	bI = 32
	goto am
an:
	bJ = 32
	goto ao
ap:
	bK = 32
	goto aq
ar:
	bL = 32
	goto as
at:
	bM = 32
	goto au
K:
	bN = 32
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if z != X+aO {
		n = y
		ah = E
		A = z
		goto E
	}
	goto B
n:
	cW = 0
	if 2048 <= uint32(ac) {
		goto av
	}
	o = ac
	w = 2
	P = bq
	Q = cW
	goto b
k:
	cV = 1
	if uint32(ar) < 128 {
		o = ar
		w = cV
		P = bp
		Q = cV
		goto b
	}
	ac = ar
	bq = bp
	goto n
F:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	bP = dn & 63
	aT = Y & 31
	if 4294967263 < uint32(Y) {
		goto aw
	}
	c = aT<<6 | bP
	j = A + 2
o:
	if uint32(c) < 181 {
		aq = c
		bo = j
		goto G
	}
	if uint32(c) < 256 {
		goto ax
	}
	B = b + 20
	if uint32(c) < 131072 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == -1 {
		ac = c
		bq = j
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto az
	}
	ar = d
	bp = j
	goto k
aw:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	bQ = bP<<6 | do&63
	if !(4294967280 <= uint32(Y)) {
		c = bQ | aT<<12
		j = A + 3
		goto o
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	c = bQ<<6 | dp&63 | aT<<18&1835008
	j = A + 4
	goto o
d:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(L) <= uint32(ee-n) {
		cI = ah
		goto p
	}
	ao = b + 8
	ef = m.G0
	N = ef - 16
	m.G0 = N
	bg = L + n
	if uint32(L) <= uint32(bg) {
		goto aA
	}
	cE = 0
	Fn8633(m, cE, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto aB
	}
	dC = base.B2i32(uint32(d) < 128)
	if dC == 0 {
		goto aC
	}
	T = 1
q:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(T) <= uint32(dD-n) {
		ch = ah
		goto r
	}
	ak = b + 8
	dE = m.G0
	I = dE - 16
	m.G0 = I
	a4 = T + n
	if uint32(T) <= uint32(a4) {
		goto aD
	}
	cd = 0
	Fn8633(m, cd, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	a2 = 2
	a3 = 0
	if c != 181 {
		goto aE
	}
	o = 924
	w = a2
	P = j
	Q = a3
	goto b
ay:
	S = int32(uint32(c)>>16) * 24
	bR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79])))
	bS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80])))
	switch bS {
	case 0:
		goto e
	case 1:
		bW = 0
		goto aF
	default:
	}
	aU = 0
	aV = bS
aG:
	bT = int32(uint32(aV) >> 1)
	bU = bT + aU
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bR+bU*6))))
	if uint32(c&65535) < uint32(dq) {
		goto aH
	}
	aW = bU
aI:
	bV = aV - bT
	if 1 < uint32(bV) {
		aU = aW
		aV = bV
		goto aG
	}
	bW = aW
aF:
	ai = bR + bW*6
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	bX = c & 65535
	if uint32(bX) < uint32(aX) {
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	if uint32((aX+dr)&65535) < uint32(bX) {
		goto e
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	if (aX^c)&ds&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(B)+4)) = 0
		dt = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
		*(*int32)(unsafe.Add(a, uint32(B))) = c&65536 | (dt+c)&65535
		goto c
	}
e:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[82])))
	switch bZ {
	case 0:
		goto aJ
	case 1:
		b3 = 0
		goto aK
	default:
	}
	aY = 0
	aZ = bZ
aL:
	b0 = int32(uint32(aZ) >> 1)
	b1 = b0 + aY
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bY+b1<<3))))
	if uint32(c&65535) < uint32(du) {
		goto aM
	}
	a0 = b1
aN:
	b2 = aZ - b0
	if 1 < uint32(b2) {
		aY = a0
		aZ = b2
		goto aL
	}
	b3 = a0
aK:
	aj = bY + b3<<3
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if dv == c&65535 {
		goto aO
	}
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	if b4 == 0 {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[84])))
	Z = dw
	b5 = b4 << 4
aP:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if dA == c&65535 {
		goto aQ
	}
	b6 = b5 + -16
	if b6 == 0 {
		goto s
	}
	Z = Z + 16
	b5 = b6
	goto aP
aH:
	aW = aU
	goto aI
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	goto c
aO:
	a1 = c & 65536
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a1 | dx
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a1 | dy
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 | dz
	goto c
aM:
	a0 = aY
	goto aN
aQ:
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dB
	eP = *(*int64)(unsafe.Add(a, uint32(Z)+4))
	*(*int64)(unsafe.Add(a, uint32(B))) = eP
	goto c
aE:
	if c == 223 {
		goto aR
	}
	if c == 255 {
		goto aS
	}
	b7 = 247
	if c&b7 == b7 {
		goto aT
	}
	b8 = c + -32
aU:
	if uint32(c) < 224 {
		goto aV
	}
	b9 = b8
aW:
	o = b9
	w = a2
	P = j
	Q = a3
	goto b
aS:
	o = 376
	w = a2
	P = j
	Q = a3
	goto b
aR:
	ca = 1
	cb = 83
	l = cb
	t = cb
	L = ca
	an = ca
	goto d
aT:
	b8 = c
	goto aU
aV:
	b9 = c
	goto aW
aB:
	if 128 <= uint32(d) {
		goto aX
	}
	l = k
	t = d
	L = 1
	an = 1
	goto d
aC:
	if !(2048 <= uint32(d)) {
		T = 2
		goto q
	}
	if uint32(d) < 65536 {
		goto aY
	}
	cc = 4
aZ:
	T = cc
	goto q
aY:
	cc = 3
	goto aZ
r:
	q = ch + n
	if uint32(d) < 128 {
		goto a0
	}
	a7 = d&63 | -128
	ci = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(a7)
	dL = ci | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dL)
f:
	aa = T + n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	dP = base.B2i32(uint32(k) < 128)
	if dP == 0 {
		goto a2
	}
	U = 1
t:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(U) <= uint32(dQ-aa) {
		goto u
	}
	al = b + 8
	dR = m.G0
	J = dR - 16
	m.G0 = J
	a8 = U + aa
	if uint32(U) <= uint32(a8) {
		goto a3
	}
	cm = 0
	Fn8633(m, cm, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = dK
	goto r
aD:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cf = ce << 1
	if uint32(a4) < uint32(cf) {
		goto a5
	}
	a5 = a4
a6:
	cg = 8
	if uint32(cg) < uint32(a5) {
		goto a7
	}
	a6 = cg
a8:
	Fn11123(m, I+4, ce, dF, a6)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dG != 1 {
		goto a9
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, dH, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	a5 = cf
	goto a6
a7:
	a6 = a5
	goto a8
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dJ
	m.G0 = I + 16
	goto a4
a0:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(d)
	goto f
a1:
	cj = int32(uint32(d) >> 12)
	ck = ci&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(a7)
		*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(ck)
		dM = cj | 224
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dM)
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ck)
	dN = cj&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(dN)
	dO = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dO)
	goto f
a2:
	if !(2048 <= uint32(k)) {
		U = 2
		goto t
	}
	if uint32(k) < 65536 {
		goto ba
	}
	cl = 4
bb:
	U = cl
	goto t
ba:
	cl = 3
	goto bb
u:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = cq + aa
	if uint32(k) < 128 {
		goto bc
	}
	bb = k&63 | -128
	cr = int32(uint32(k) >> 6)
	if 2048 <= uint32(k) {
		goto bd
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bb)
	dX = cr | 192
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dX)
g:
	G = U + aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	d1 = base.B2i32(uint32(p) < 128)
	if d1 == 0 {
		goto be
	}
	C = 1
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(C) <= uint32(d2-G) {
		V = cq
		goto w
	}
	am = b + 8
	d3 = m.G0
	K = d3 - 16
	m.G0 = K
	bc = C + G
	if uint32(C) <= uint32(bc) {
		goto bf
	}
	cv = 0
	Fn8633(m, cv, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	goto u
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	dS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	co = cn << 1
	if uint32(a8) < uint32(co) {
		goto bh
	}
	a9 = a8
bi:
	cp = 8
	if uint32(cp) < uint32(a9) {
		goto bj
	}
	ba = cp
bk:
	Fn11123(m, J+4, cn, dS, ba)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if dT != 1 {
		goto bl
	}
	dU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, dU, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	a9 = co
	goto bi
bj:
	ba = a9
	goto bk
bl:
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dW
	m.G0 = J + 16
	goto bg
bc:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(k)
	goto g
bd:
	cs = int32(uint32(k) >> 12)
	ct = cr&63 | -128
	if !(65535 < uint32(k)) {
		*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bb)
		*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(ct)
		dY = cs | 224
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dY)
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(ct)
	dZ = cs&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(dZ)
	d0 = int32(uint32(k)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(d0)
	goto g
be:
	if !(2048 <= uint32(p)) {
		C = 2
		goto v
	}
	if uint32(p) < 65536 {
		goto bm
	}
	cu = 4
bn:
	C = cu
	goto v
bm:
	cu = 3
	goto bn
w:
	s = V + G
	if uint32(p) < 128 {
		goto bo
	}
	bf = p&63 | -128
	cz = int32(uint32(p) >> 6)
	if 2048 <= uint32(p) {
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(bf)
	ea = cz | 192
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ea)
	y = C + G
	E = V
	z = j
	goto a
bq:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = d9
	goto w
bf:
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cx = cw << 1
	if uint32(bc) < uint32(cx) {
		goto br
	}
	bd = bc
bs:
	cy = 8
	if uint32(cy) < uint32(bd) {
		goto bt
	}
	be = cy
bu:
	Fn11123(m, K+4, cw, d4, be)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if d5 != 1 {
		goto bv
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, d6, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bd = cx
	goto bs
bt:
	be = bd
	goto bu
bv:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = d8
	m.G0 = K + 16
	goto bq
bo:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(p)
	y = C + G
	E = V
	z = j
	goto a
bp:
	cA = int32(uint32(p) >> 12)
	cB = cz&63 | -128
	if !(65535 < uint32(p)) {
		*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bf)
		*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(cB)
		eb = cA | 224
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(eb)
		y = C + G
		E = V
		z = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(cB)
	ec = cA&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(ec)
	ed = int32(uint32(p)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ed)
	y = C + G
	E = V
	z = j
	goto a
aX:
	cC = 0
	if uint32(d) < 2048 {
		l = k
		t = d
		L = 2
		an = cC
		goto d
	}
	if uint32(d) < 65536 {
		goto bw
	}
	cD = 4
bx:
	l = k
	t = d
	L = cD
	an = cC
	goto d
bw:
	cD = 3
	goto bx
p:
	u = cI + n
	if an != 0 {
		goto by
	}
	bj = t&63 | -128
	cJ = int32(uint32(t) >> 6)
	if 2048 <= uint32(t) {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(bj)
	em = cJ | 192
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(em)
h:
	H = L + n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	eq = base.B2i32(uint32(l) < 128)
	if eq == 0 {
		goto bA
	}
	D = 1
x:
	er = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(D) <= uint32(er-H) {
		goto y
	}
	ap = b + 8
	es = m.G0
	O = es - 16
	m.G0 = O
	bk = D + H
	if uint32(D) <= uint32(bk) {
		goto bB
	}
	cN = 0
	Fn8633(m, cN, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	el = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cI = el
	goto p
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cG = cF << 1
	if uint32(bg) < uint32(cG) {
		goto bD
	}
	bh = bg
bE:
	cH = 8
	if uint32(cH) < uint32(bh) {
		goto bF
	}
	bi = cH
bG:
	Fn11123(m, N+4, cF, eg, bi)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if eh != 1 {
		goto bH
	}
	ei = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, ei, ej)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bh = cG
	goto bE
bF:
	bi = bh
	goto bG
bH:
	ek = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bi
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ek
	m.G0 = N + 16
	goto bC
by:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	goto h
bz:
	cK = int32(uint32(t) >> 12)
	cL = cJ&63 | -128
	if !(65535 < uint32(t)) {
		*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(bj)
		*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cL)
		en = cK | 224
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(en)
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(cL)
	eo = cK&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eo)
	ep = int32(uint32(t)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ep)
	goto h
bA:
	if !(2048 <= uint32(l)) {
		D = 2
		goto x
	}
	if uint32(l) < 65536 {
		goto bI
	}
	cM = 4
bJ:
	D = cM
	goto x
bI:
	cM = 3
	goto bJ
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = ab + H
	if uint32(l) < 128 {
		goto bK
	}
	bn = l&63 | -128
	cR = int32(uint32(l) >> 6)
	if 2048 <= uint32(l) {
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bn)
	ey = cR | 192
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ey)
	y = D + H
	E = ab
	z = j
	goto a
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	et = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cP = cO << 1
	if uint32(bk) < uint32(cP) {
		goto bM
	}
	bl = bk
bN:
	cQ = 8
	if uint32(cQ) < uint32(bl) {
		goto bO
	}
	bm = cQ
bP:
	Fn11123(m, O+4, cO, et, bm)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if eu != 1 {
		goto bQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, ev, ew)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bl = cP
	goto bN
bO:
	bm = bl
	goto bP
bQ:
	ex = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ex
	m.G0 = O + 16
	goto y
bK:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(l)
	y = D + H
	E = ab
	z = j
	goto a
bL:
	cS = int32(uint32(l) >> 12)
	cT = cR&63 | -128
	if !(65535 < uint32(l)) {
		*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bn)
		*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cT)
		ez = cS | 224
		*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ez)
		y = D + H
		E = ab
		z = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(cT)
	eA = cS&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(eA)
	eB = int32(uint32(l)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eB)
	y = D + H
	E = ab
	z = j
	goto a
av:
	if uint32(ac) < 65536 {
		goto bR
	}
	cX = 4
bS:
	o = ac
	w = cX
	P = bq
	Q = cW
	goto b
bR:
	cX = 3
	goto bS
l:
	x = bu + n
	if Q != 0 {
		goto bT
	}
	bv = o&63 | -128
	c2 = int32(uint32(o) >> 6)
	if 2048 <= uint32(o) {
		goto bU
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bv)
	eK = c2 | 192
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eK)
i:
	y = w + n
	E = bu
	z = P
	goto a
bV:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = eJ
	goto l
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	eE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c0 = cZ << 1
	if uint32(br) < uint32(c0) {
		goto bW
	}
	bs = br
bX:
	c1 = 8
	if uint32(c1) < uint32(bs) {
		goto bY
	}
	bt = c1
bZ:
	Fn11123(m, R+4, cZ, eE, bt)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if eF != 1 {
		goto b0
	}
	eG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	bs = c0
	goto bX
bY:
	bt = bs
	goto bZ
b0:
	eI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bt
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = eI
	m.G0 = R + 16
	goto bV
bT:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(o)
	goto i
bU:
	c3 = int32(uint32(o) >> 12)
	c4 = c2&63 | -128
	if !(65535 < uint32(o)) {
		*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bv)
		*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(c4)
		eL = c3 | 224
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eL)
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(c4)
	eM = c3&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(eM)
	eN = int32(uint32(o)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eN)
	goto i
}
func Fn10515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ec, b, ed, aS, c, bK, bL, ee, ef, ak, eg, al, am, aT, bM, y int32
	var bN, eh, aU, aV, aW, aX, bO, aY, bP, bQ, ei, ej, ek, aZ, o, bR int32
	var bS, bT, bU, a0, bV, el, bW, em, e, en, eo, bX, an, ep, eq, er int32
	var es, G, bY, bZ, et, eu, ev, ew, ao, b0, ex, b1, g, ey, H, ap int32
	var b2, aq, ez, j, eA, b3, eB, eC, b4, a1, a2, b5, b6, b7, b8, b9 int32
	var P, Q, k, ar, v, ca, as, at, f, R, w, S, T, U, t, V int32
	var W, X, I, Y, Z, aa, eD, cb, cc, cd, a3, a4, J, ce, a5, eE int32
	var i, l, cf, au, cg, eF, eG, ch, p, ab, ci, eH, eI, cj, eJ, eK int32
	var eL, eM, eN, ck, cl, cm, cn, a6, co, eO, cp, eP, eQ, ac, eR, eS int32
	var eT, cq, av, eU, eV, eW, eX, K, cr, cs, eY, eZ, e0, e1, ct, e2 int32
	var cu, h, e3, L, aw, cv, cw, cx, n, cy, e4, q, e5, r, e6, cz int32
	var e7, e8, e9, cA, cB, fa, fb, a7, fc, a8, cC, ad, cD, cE, fd, fe int32
	var ff, fg, fh, fi, fj, fk, a9, ae, ba, cF, bb, af, fl, s, bc, cG int32
	var cH, fm, fn, fo, fp, cI, fq, u, cJ, bd, fr, cK, be, bf, fs, ax int32
	var ft, cL, fu, ag, cM, cN, ah, ay, cO, cP, cQ, bg, cR, fv, fw, cS int32
	var cT, fx, ai, fy, fz, fA, fB, fC, x, az, cU, cV, cW, cX, fD, cY int32
	var cZ, aA, d, c0, c1, fE, fF, aB, fG, aC, aD, bh, c2, z, c3, fH int32
	var bi, bj, bk, bl, c4, bm, c5, c6, fI, fJ, N, bn, c7, fK, fL, fM int32
	var c8, c9, da, db, bo, dc, dd, de, A, df, fN, fO, aE, fP, fQ, dg int32
	var dh, di, fR, fS, fT, O, bp, dj, fU, aF, fV, B, bq, dk, br, dl int32
	var fW, dm, bs, bt, fX, fY, fZ, f0, f1, f2, bu, bv, dn, bw, bx, do int32
	var dp, dq, by, f3, C, bz, dr, f4, ds, bA, f5, f6, f7, f8, f9, dt int32
	var aG, du, aH, dv, dw, dx, aI, dy, dz, dA, dB, D, dC, ga, gb, aJ int32
	var gc, gd, dD, dE, dF, ge, aK, bB, aL, dG, bC, aM, aj, bD, dH, dI int32
	var dJ, E, dK, gf, gg, aN, gh, gi, dL, dM, dN, gj, gk, bE, dO, dP int32
	var dQ, F, dR, gl, gm, aO, gn, gp, dS, dT, dU, gq, gr, dV, dW, bF int32
	var bG, aP, gs, gt, gu, bH, gv, dX, aQ, dY, dZ int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, d0, d1, d2, d3, d4, d5, d6, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, bI, d7, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, d8, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, d9, ea int64
	var eb, aR, hC, bJ, hD, hE, hF int64
	var hG, hH float64
	_, _, _, _ = ei, eD, eR, gs
	ec = m.G0
	b = ec - 336
	m.G0 = b
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ed == -2147483642 {
		goto U
	}
	aS = Fn12723(m, 72)
	a = m.M
	if aS == 0 {
		goto V
	}
	c = b + 96
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK < 0 {
		goto W
	}
	bL = 3
X:
	switch bL {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
b:
	bQ = b + 200
	Fn10560(m, bQ, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	ei = 0
	gx = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gy
	gz = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gA
	gB = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	base.MemoryCopy(m, aS, bQ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 336
	return
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8571(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aZ = 0
	o = Fn2624(m, 20213584, aZ)
	a = m.M
	if o == aZ {
		e = aZ
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+3836)))
	bT = bS + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	a0 = o + -8
	*(*int32)(unsafe.Add(a, uint32(bU))) = a0
	bV = o + -4
	el = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU | el&3
	bW = bR + 3824
	em = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = em + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT))) = a0
	e = o
ah:
	if e != 0 {
		goto ai
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[3]))
	bX = eo + 88
	an = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = en
	if an == 0 {
		goto aj
	}
	ep = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eq = *(*int32)(unsafe.Add(a, _consts[24]))
	if eq == 2 {
		goto ak
	}
	er = 0
	es = m.G0
	G = es - 16
	m.G0 = G
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = er
	bZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 335
	et = *(*int32)(unsafe.Add(a, _consts[24]))
	if et != 2 {
		goto al
	}
	Fn4273(m, bZ)
	a = m.M
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bY
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ev == eu {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = G + 16
ak:
	ew = *(*int32)(unsafe.Add(a, _consts[25]))
	if ep == ew {
		goto am
	}
	ao = b + 280
	b0 = 0
	ex = m.G0
	b1 = 48
	g = ex - b1
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(b0)
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(ey)
	Fn11411(m, g+36, g+47)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ao))) = gF
	m.G0 = g + b1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = b + 280
	gG = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gN
	ez = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ez
	goto d
V:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ej != 2 {
		goto r
	}
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ek)
	goto r
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	goto b
t:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8633(m, 4, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
	if bP < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	goto b
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
	if 0 <= bO {
		goto ao
	}
	goto t
ac:
	bM = -1
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eh != bM {
		goto ar
	}
	aV = bN
	aW = bM
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	hG = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = hG
	goto b
aa:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak != 0 {
		goto as
	}
	aT = 4
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gw
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ee)
	goto b
W:
	bL = bK ^ -2147483648
	goto X
as:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = ak << 2
	am = Fn12722(m, al)
	a = m.M
	if am == 0 {
		goto aq
	}
	if al == 0 {
		aT = am
		goto v
	}
	base.MemoryCopy(m, am, eg, al)
	aT = am
	goto v
ar:
	if y == 0 {
		aV = 1
		aW = 0
		goto u
	}
	aU = Fn12722(m, y)
	a = m.M
	if aU == 0 {
		goto ap
	}
	if y == 0 {
		goto at
	}
	base.MemoryCopy(m, aU, bN, y)
at:
	aV = aU
	aW = y
	goto u
w:
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto d
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
au:
	aP = Fn12723(m, 3)
	a = m.M
	if aP == 0 {
		goto ag
	}
	gs = 0
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(gt)
	gu = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(gu)
	bH = Fn12723(m, 72)
	a = m.M
	if bH == 0 {
		goto af
	}
	gv = m.G0
	dX = 16
	aQ = gv - dX
	m.G0 = aQ
	Fn10559(m, aQ, l2)
	a = m.M
	Fn10560(m, b+200, aQ)
	a = m.M
	m.G0 = aQ + dX
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 15032385561
	base.MemoryCopy(m, bH, b+200, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto w
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG
	hD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hF
	goto w
x:
	gr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gr != 1 {
		goto av
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dV) < uint32(dW) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
aw:
	bE = b + 4
	dO = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if dP == 0 {
		goto ax
	}
	dQ = dP
	F = dO
ay:
	Fn9357(m, F+16)
	a = m.M
	dR = F + 56
	gl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gl == -1 {
		goto az
	}
	Fn9358(m, dR)
	a = m.M
az:
	gm = *(*int32)(unsafe.Add(a, uint32(F)))
	if gm != -1 {
		goto aA
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F+4)))
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[23]))
	if gn < gp {
		goto aB
	}
	Fn8601(m, aO)
	a = m.M
f:
	dU = dQ + -1
	if dU != 0 {
		dQ = dU
		F = F + 72
		goto ay
	}
ax:
	gq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if gq == 0 {
		goto aC
	}
	Fn12725(m, dO)
	a = m.M
aC:
	goto x
y:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = gk
	bG = 0
	bJ = hC
	goto l
z:
	if W == 0 {
		goto aw
	}
	goto y
g:
	bD = b + 4
	dH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if dI == 0 {
		goto aD
	}
	dJ = dI
	E = dH
aE:
	Fn9357(m, E+16)
	a = m.M
	dK = E + 56
	gf = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gf == -1 {
		goto aF
	}
	Fn9358(m, dK)
	a = m.M
aF:
	gg = *(*int32)(unsafe.Add(a, uint32(E)))
	if gg != -1 {
		goto aG
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[23]))
	if gh < gi {
		goto aH
	}
	Fn8601(m, aN)
	a = m.M
h:
	dN = dJ + -1
	if dN != 0 {
		dJ = dN
		E = E + 72
		goto aE
	}
aD:
	gj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gj == 0 {
		goto aI
	}
	Fn12725(m, dH)
	a = m.M
aI:
	if aj != -1 {
		bF = aM
		bG = aj
		bJ = aR
		goto l
	}
	goto x
am:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	j = b + 72
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	if a2 != 0 {
		goto aJ
	}
	b6 = 2
aK:
	if a2 != 0 {
		goto aL
	}
	b7 = 0
aM:
	b8 = 8
	b9 = 4
	P = a1 + a2<<(uint(b9)%32)
	Q = b + 216
	k = b + 208
	ar = b + 24
	v = b + 16 | b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	as = 0
	at = b + 256
	R = a1
	S = as
	U = b6
	V = a1 + b7
	X = as
	Y = b8
	aa = as
	f = R
	w = S
	T = U
	t = V
	W = X
	I = Y
	Z = aa
A:
	eD = base.B2i32(t != P)
	if t != P {
		goto aN
	}
	cb = 2
	if T != cb {
		cd = ca
		a3 = cb
		a4 = P
		goto B
	}
	goto z
aj:
	H = b + 280
	ap = Fn12722(m, 8)
	a = m.M
	if ap != 0 {
		goto aO
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn11406(m, G+4)
	a = m.M
	goto s
aO:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19765396
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(b2)
	goto an
aJ:
	b6 = b5
	goto aK
aL:
	b7 = 16
	goto aM
B:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cd)
	if T&1 == 0 {
		goto aP
	}
	J = b + 200
	Fn10400(m, J|4, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -2147483620
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ce
	a5 = b + 56
	eE = m.G0
	i = eE - 80
	m.G0 = i
	l = Fn12722(m, 72)
	a = m.M
	if l == ce {
		goto aQ
	}
	cf = i + 8
	Fn10559(m, cf, l2)
	a = m.M
	Fn10560(m, i+64, cf)
	a = m.M
	au = Fn12722(m, 48)
	a = m.M
	if au == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 2
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = base.I64_extend_i32_u(Z)
	d0 = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = d6
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = d6
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = d5
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = d4
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = d3
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = d2
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = d1
	*(*int64)(unsafe.Add(a, uint32(l))) = d0
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = cg
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(a5))) = 4294967296
	m.G0 = i + 80
	gO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM = eF
	aj = eG
	aR = gO
	goto g
aN:
	if T == 2 {
		goto z
	}
	cc = 0
	cd = cc
	a3 = cc
	a4 = t + 16
	goto B
aP:
	ch = base.B2i32(t == P)
	Fn10249(m, b+200, eC+b8, f, l3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ab != -1 {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ci == 20213584 {
		goto aT
	}
	eH = Fn2627(m, ci, 20213584)
	a = m.M
	if eH == 0 {
		goto aU
	}
aT:
	eI = Fn2470(m, e, p)
	a = m.M
	ac = eI
C:
	eR = base.B2i32(-1 < ac)
	if -1 < ac {
		goto aV
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[3]))
	cq = eT + 88
	av = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eS
	if av == 0 {
		goto aW
	}
	eU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eV = *(*int32)(unsafe.Add(a, _consts[24]))
	if eV == 2 {
		goto aX
	}
	eW = 0
	eX = m.G0
	K = eX - 16
	m.G0 = K
	cr = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eW
	cs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b + 335
	eY = *(*int32)(unsafe.Add(a, _consts[24]))
	if eY != 2 {
		goto aY
	}
	Fn4273(m, cs)
	a = m.M
	eZ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cr
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if e0 == eZ {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = K + 16
aX:
	e1 = *(*int32)(unsafe.Add(a, _consts[25]))
	if eU == e1 {
		goto aZ
	}
	ct = 0
	e2 = m.G0
	cu = 48
	h = e2 - cu
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ct)
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(e3)
	Fn11411(m, h+36, h+47)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = gS
	m.G0 = h + cu
	gT = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gW
a0:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g0
aV:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto E
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto E
	}
	Fn2144(m, p)
	a = m.M
E:
	if -1 < ac {
		goto a1
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g4
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= cy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cy + 1
a2:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if e4 == 3 {
		goto a3
	}
	q = b + 96
	e5 = m.G0
	r = e5 - 16
	m.G0 = r
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cz)
	if e6 != cz {
		goto F
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = e7
	e9 = Fn4272(m)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cA)
	if cA == cB {
		goto a4
	}
	Fn4273(m, e9)
	a = m.M
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = e8
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fb == fa {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	bI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if bI == 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = bI
	a7 = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(a7) {
		goto a6
	}
	fc = Fn11390(m, a7)
	a = m.M
	ad = fc
a7:
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD + -1
	d7 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if cD != 1 {
		goto a8
	}
	Fn11391(m, ad)
	a = m.M
a8:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = d7
	if bI == d7 {
		goto a9
	}
a5:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cE)
	fd = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cE
	fe = Fn4272(m)
	a = m.M
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if ff == 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	Fn11404(m, b+124, r+8)
	a = m.M
ba:
	Fn4273(m, fe)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fd
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fh == fg {
		goto bb
	}
	Fn8563(m)
	a = m.M
bb:
	fi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if fi != 1 {
		goto G
	}
	fj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if fj != 0 {
		goto G
	}
	m.G0 = r + 16
	cI = b + 120
bc:
	fq = *(*int32)(unsafe.Add(a, uint32(cI)))
	u = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ + 1
bd:
	bd = 0
	if u == bd {
		x = bd
		goto a
	}
	if n == 0 {
		x = bd
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(fr+84)))
	if cK&67108864 == 0 {
		goto be
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	fs = Fn3721(m, bf, 2)
	a = m.M
	if fs == be {
		goto bf
	}
	ax = bf + 88
	ft = *(*int32)(unsafe.Add(a, uint32(ax)))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = cL
	fu = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = Fn3052(m, 16924155)
	a = m.M
	if ag == cL {
		goto m
	}
	Fn4107(m, bf, fu, ag)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cM {
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cN
	if cN != 0 {
		goto m
	}
	Fn2144(m, ag)
	a = m.M
m:
	ah = 0
	Fn4119(m, 16924106, ah)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ft
	if ay == ah {
		x = ah
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cO {
		x = ah
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cP
	if cP != 0 {
		x = ah
		goto a
	}
	Fn2144(m, ay)
	a = m.M
	az = 0
n:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto H
	}
	Fn2144(m, u)
	a = m.M
H:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto I
	}
	Fn2144(m, n)
	a = m.M
I:
	if az != 0 {
		goto bg
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(v))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = hl
	fD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = fD
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ho
	cZ = 1
	if ch == 0 {
		aM = cY
		aj = cZ
		aR = d8
		goto g
	}
	da = cY
	db = cZ
	ea = d8
bh:
	bo = b + 4
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if dd == 0 {
		goto bi
	}
	de = dd
	A = dc
bj:
	Fn9357(m, A+16)
	a = m.M
	df = A + 56
	fN = *(*int32)(unsafe.Add(a, uint32(df)))
	if fN == -1 {
		goto bk
	}
	Fn9358(m, df)
	a = m.M
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	if fO != -1 {
		goto bl
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A+4)))
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if fP < fQ {
		goto bm
	}
	Fn8601(m, aE)
	a = m.M
i:
	di = de + -1
	if di != 0 {
		de = di
		A = A + 72
		goto bj
	}
bi:
	fR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fR == 0 {
		goto bn
	}
	Fn12725(m, dc)
	a = m.M
bn:
	bF = da
	bG = db
	bJ = ea
	goto l
aR:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dG = Z + 1
	if eA&1 == 0 {
		R = t
		S = bB
		U = a3
		V = a4
		X = aK
		Y = aL
		aa = dG
		f = R
		w = S
		T = U
		t = V
		W = X
		I = Y
		Z = aa
		goto A
	}
	bC = 0
	if aK == bC {
		R = t
		S = bC
		U = a3
		V = a4
		X = bC
		Y = aL
		aa = dG
		f = R
		w = S
		T = U
		t = V
		W = X
		I = Y
		Z = aa
		goto A
	}
	goto y
p:
	aK = W
	bB = w
	aL = I
	goto o
bo:
	Fn9637(m, b+16)
	a = m.M
	goto p
bp:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn8570(m, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if base.B2i32(ca&255 != as)&ch != 0 {
		goto br
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(O) <= uint32(fU-w) {
		goto bs
	}
	aF = b + 4
	fV = m.G0
	B = fV - 16
	m.G0 = B
	bq = O + w
	if uint32(O) <= uint32(bq) {
		goto bt
	}
	dk = 0
	Fn8633(m, dk, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = fS
	bp = fT
	dj = base.B2i32(p == 0)
	goto K
aS:
	hv = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	switch ab {
	case 0:
		goto bu
	default:
	case 2:
		goto bo
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hB
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if t != P {
		aM = p
		aj = ab
		aR = d9
		goto g
	}
	da = p
	db = ab
	ea = d9
	goto bh
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cj == 20214160 {
		goto bv
	}
	eJ = Fn2627(m, cj, 20214160)
	a = m.M
	if eJ == 0 {
		goto L
	}
bv:
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK != 1 {
		goto L
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if eL != 20214160 {
		goto q
	}
	eM = Fn4225(m, e)
	a = m.M
	if eM != 0 {
		goto q
	}
	eN = Fn4225(m, p)
	a = m.M
	if eN == 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+3836)))
	cm = cl + 4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	a6 = e + -8
	*(*int32)(unsafe.Add(a, uint32(cn))) = a6
	co = e + -4
	eO = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cn | eO&3
	cp = ck + 3824
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = eP + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl
	*(*int32)(unsafe.Add(a, uint32(cm))) = a6
q:
	eQ = Fn2470(m, e, p)
	a = m.M
	ac = eQ
	goto C
L:
	Fn4147(m, 16960608, 3121)
	a = m.M
	ac = -1
	goto C
aW:
	L = b + 96
	aw = Fn12722(m, 8)
	a = m.M
	if aw != 0 {
		goto bw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn11406(m, K+4)
	a = m.M
	goto D
bw:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aw))) = 19765396
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cv)
	goto a0
a3:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fo != 1 {
		goto J
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fp != 0 {
		goto J
	}
	cI = b + 120
	goto bc
a1:
	if eB == 0 {
		goto p
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(fk) <= uint32(b3) {
		aK = W
		bB = w
		aL = I
		goto o
	}
	a9 = b + 212
	ae = 3
	ba = Fn12722(m, ae)
	a = m.M
	if ba == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
	base.MemoryCopy(m, ba, int32(19580358), ae)
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2147483674
	cF = 96
	bb = b + cF
	af = b + 200
	fl = m.G0
	s = fl - cF
	m.G0 = s
	bc = Fn12722(m, 72)
	a = m.M
	if bc != 0 {
		goto by
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn11405(m, r, r+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10203(m, r+8, 17063712, 20103702, 20103736)
	a = m.M
	goto M
a6:
	a8 = a7 + -8
	cC = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cC + 1
	if cC <= -1 {
		goto M
	}
	ad = a8
	goto a7
bx:
	Fn8633(m, 1, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(j))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hc
	fm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aM = fn
	aj = fm
	aR = hd
	goto g
by:
	cG = s + 80
	Fn10559(m, cG, l2)
	a = m.M
	cH = s + 8
	Fn10560(m, cH, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = -1
	g5 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(af)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = g9
	base.MemoryCopy(m, bc, cH, int32(72))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(bb))) = 4294967296
	m.G0 = s + 96
	goto bz
a:
	az = x
	goto n
be:
	cT = *(*int32)(unsafe.Add(a, uint32(u+4)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if fx&64 != 0 {
		goto bA
	}
	ai = u
bB:
	fy = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+84)))
	if -1 < fz {
		goto j
	}
	if -1 < cK {
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if fA&1073741824 == 0 {
		goto j
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if fB&64 == 0 {
		goto j
	}
	fC = Fn2627(m, ai, n)
	a = m.M
	az = fC
	goto n
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cQ < 1 {
		x = be
		goto a
	}
	bg = n + 16
	cR = cQ
bC:
	fv = *(*int32)(unsafe.Add(a, uint32(bg)))
	fw = Fn4118(m, u, fv)
	a = m.M
	if fw != 0 {
		goto bD
	}
	cS = cR + -1
	if cS == 0 {
		x = be
		goto a
	}
	bg = bg + 4
	cR = cS
	goto bC
bD:
	az = 1
	goto n
j:
	x = base.B2i32(ai == n)
	goto a
bA:
	ai = cT
	goto bB
bg:
	aA = Fn12723(m, 72)
	a = m.M
	if aA == 0 {
		goto bq
	}
	d = b + 312
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c0 < 0 {
		goto bE
	}
	c1 = 3
bF:
	switch c1 {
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
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	c6 = b + 200
	Fn10560(m, c6, b+312)
	a = m.M
	fI = 0
	hq = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = hr
	hs = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = hs
	ht = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(Q))) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	base.MemoryCopy(m, aA, c6, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fJ == fI {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bn == 0 {
		goto bN
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c7 == 0 {
		goto bO
	}
	m.T0[c7].(func(*base.Module, int32))(m, bn)
	a = m.M
bO:
	fK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fK != 0 {
		Fn12726(m, bn)
		a = m.M
	}
e:
	O = 1
	bp = aA
	dj = 0
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bl
	goto c
N:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8633(m, 4, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = c5 + 1
	if c5 < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bm
	goto c
bL:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = c4 + 1
	if 0 <= c4 {
		goto bP
	}
	goto N
bK:
	c2 = -1
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fH != c2 {
		goto bS
	}
	bj = c3
	bk = c2
O:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	hH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = hH
	goto c
bI:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB != 0 {
		goto bT
	}
	bh = 4
P:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	hp = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hp
	goto c
bG:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(fE)
	goto c
bE:
	c1 = c0 ^ -2147483648
	goto bF
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = aB << 2
	aD = Fn12722(m, aC)
	a = m.M
	if aD == 0 {
		goto bR
	}
	if aC == 0 {
		bh = aD
		goto P
	}
	base.MemoryCopy(m, aD, fG, aC)
	bh = aD
	goto P
bS:
	if z == 0 {
		bj = 1
		bk = 0
		goto O
	}
	bi = Fn12722(m, z)
	a = m.M
	if bi == 0 {
		goto bQ
	}
	if z == 0 {
		goto bU
	}
	base.MemoryCopy(m, bi, c3, z)
bU:
	bj = bi
	bk = z
	goto O
bN:
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(fL < fM) {
		Fn8601(m, N)
		a = m.M
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto e
	}
	Fn2144(m, N)
	a = m.M
	goto e
bl:
	Fn9645(m, A)
	a = m.M
	goto i
bm:
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto i
	}
	Fn2144(m, aE)
	a = m.M
	goto i
br:
	dz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dA == 0 {
		goto bV
	}
	dB = dA
	D = dz
bW:
	Fn9357(m, D+16)
	a = m.M
	dC = D + 56
	ga = *(*int32)(unsafe.Add(a, uint32(dC)))
	if ga == -1 {
		goto bX
	}
	Fn9358(m, dC)
	a = m.M
bX:
	gb = *(*int32)(unsafe.Add(a, uint32(D)))
	if gb != -1 {
		goto bY
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[23]))
	if gc < gd {
		goto bZ
	}
	Fn8601(m, aJ)
	a = m.M
k:
	dF = dB + -1
	if dF != 0 {
		dB = dF
		D = D + 72
		goto bW
	}
bV:
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	if ge == 0 {
		goto b0
	}
	Fn12725(m, dz)
	a = m.M
b0:
	goto p
Q:
	if dj == 0 {
		Fn12726(m, bp)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aK = aI
	bB = aI
	aL = dy
	goto o
R:
	dn = 72
	eb = base.I64_extend_i32_u(Z)
	bw = bp
	bx = bv + bu*dn
	do = bu
	dp = O * dn
b1:
	base.MemoryCopy(m, b+200, bw, int32(72))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dq == -1 {
		goto b2
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if by != dq {
		goto S
	}
	f3 = m.G0
	C = f3 - 16
	m.G0 = C
	bz = 4
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ds = dr << 1
	if uint32(bz) < uint32(ds) {
		goto b3
	}
	bA = bz
b4:
	Fn8635(m, C+bz, dr, f4, bA, 8, 16)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if f5 != 1 {
		goto b5
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8633(m, f6, f7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if O == 0 {
		aI = w
		dy = I
		goto Q
	}
	bu = w
	bv = I
	goto R
b6:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = f2
	bv = f1
	goto R
bt:
	br = 4
	dl = *(*int32)(unsafe.Add(a, uint32(aF)))
	fW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dm = dl << 1
	if uint32(bq) < uint32(dm) {
		goto b7
	}
	bs = bq
b8:
	if uint32(bs) < uint32(br) {
		goto b9
	}
	bt = bs
ca:
	Fn8635(m, B+br, dl, fW, bt, 8, 72)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fX != 1 {
		goto cb
	}
	fY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, fY, fZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	bs = dm
	goto b8
b9:
	bt = br
	goto ca
cb:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bt
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = f0
	m.G0 = B + 16
	goto b6
cc:
	aI = dw
	dy = bv
	goto Q
T:
	aH = 72
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = du
	dv = b + 96
	base.MemoryCopy(m, dv, b+200, aH)
	base.MemoryCopy(m, bx, dv, aH)
	dw = do + 1
	dx = dp + -72
	if dx != 0 {
		bw = bw + aH
		bx = bx + aH
		do = dw
		dp = dx
		goto b1
	}
	goto cc
b2:
	aG = Fn12723(m, 48)
	a = m.M
	if aG == 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3
	du = 1
	goto T
S:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dt = f9 + by<<4
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(dt))) = 2
	du = by + 1
	goto T
b3:
	bA = ds
	goto b4
b5:
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = bA
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = f8
	m.G0 = C + 16
	goto S
bY:
	Fn9645(m, D)
	a = m.M
	goto k
bZ:
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto k
	}
	Fn2144(m, aJ)
	a = m.M
	goto k
aG:
	Fn9645(m, E)
	a = m.M
	goto h
aH:
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dL {
		goto h
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dM
	if dM != 0 {
		goto h
	}
	Fn2144(m, aN)
	a = m.M
	goto h
aA:
	Fn9645(m, F)
	a = m.M
	goto f
aB:
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto f
	}
	Fn2144(m, aO)
	a = m.M
	goto f
}
func Fn10540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d3, b, d4, aR, c, bH, bI, d5, d6, aj, d7, ak, al, aS, bJ, x int32
	var bK, d8, aT, aU, aV, aW, bL, aX, bM, bN, d9, ea, eb, e, ec, ed int32
	var bO, am, ee, ef, eg, eh, F, bP, bQ, ei, ej, ek, el, an, bR, em int32
	var bS, g, en, G, ao, bT, ap, eo, j, ep, bU, eq, er, bV, aY, aZ int32
	var bW, bX, bY, bZ, b0, O, P, k, aq, u, b1, ar, as, f, Q, v int32
	var R, S, T, s, U, V, W, H, X, Y, Z, es, b2, b3, b4, a0 int32
	var a1, I, b5, a2, et, i, l, b6, at, b7, eu, ev, b8, o, aa, b9 int32
	var ew, ex, ca, ey, ez, eA, eB, eC, cb, cc, cd, ce, a3, cf, eD, cg int32
	var eE, eF, ab, eG, eH, eI, ch, au, eJ, eK, eL, eM, J, ci, cj, eN int32
	var eO, eP, eQ, ck, eR, cl, h, eS, K, av, cm, eT, eU, cn, co, n int32
	var cp, eV, p, eW, q, eX, cq, eY, eZ, e0, cr, cs, e1, e2, a4, e3 int32
	var a5, ct, ac, cu, cv, e4, e5, e6, e7, e8, e9, fa, fb, a6, ad, a7 int32
	var cw, a8, ae, fc, r, a9, cx, cy, fd, fe, ff, fg, cz, fh, t, cA int32
	var ba, fi, cB, bb, bc, fj, aw, fk, cC, fl, af, cD, cE, ag, ax, cF int32
	var cG, cH, bd, cI, fm, fn, cJ, cK, fo, ah, fp, fq, fr, fs, ft, w int32
	var ay, cL, cM, cN, cO, fu, cP, cQ, az, d, cR, cS, fv, fw, aA, fx int32
	var aB, aC, be, cT, y, cU, fy, bf, bg, bh, bi, cV, bj, cW, cX, fz int32
	var fA, L, bk, cY, fB, fC, fD, cZ, c0, c1, c2, bl, c3, c4, c5, z int32
	var c6, fE, fF, aD, fG, fH, c7, c8, c9, fI, fJ, fK, N, bm, da, fL int32
	var aE, fM, A, bn, db, bo, dc, fN, dd, bp, bq, fO, fP, fQ, fR, fS int32
	var fT, br, bs, de, bt, bu, df, dg, dh, bv, fU, B, bw, di, fV, dj int32
	var bx, fW, fX, fY, fZ, f0, dk, aF, dl, aG, dm, dn, do, aH, dp, dq int32
	var dr, ds, C, dt, f1, f2, aI, f3, f4, du, dv, dw, f5, aJ, by, aK int32
	var dx, bz, aL, ai, bA, dy, dz, dA, D, dB, f6, f7, aM, f8, f9, dC int32
	var dD, dE, ga, gb, bB, dF, dG, dH, E, dI, gc, gd, aN, ge, gf, dJ int32
	var dK, dL, gg, gh, dM, dN, bC, bD, aO, gi, gj, bE, gk, dO, aP, dP int32
	var dQ int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD, dR, dS, dT, dU, dV, dW, dX, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, bF, dY, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, dZ, hc, hd int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, d0, d1 int64
	var d2, aQ, hs, bG, ht, hu, hv, hw int64
	var hx, hy float64
	_, _, _, _ = d9, es, eG, gi
	d3 = m.G0
	b = d3 - 336
	m.G0 = b
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d4 == -2147483642 {
		goto U
	}
	aR = Fn12723(m, 72)
	a = m.M
	if aR == 0 {
		goto V
	}
	c = b + 96
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH < 0 {
		goto W
	}
	bI = 3
X:
	switch bI {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
b:
	bN = b + 200
	Fn10560(m, bN, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	d9 = 0
	gm = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gm
	gn = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gn
	gp = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gp
	gq = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gq
	gr = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	base.MemoryCopy(m, aR, bN, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 336
	return
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8571(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = Fn2461(m, 0)
	a = m.M
	if e != 0 {
		goto ah
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[3]))
	bO = ed + 88
	am = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ec
	if am == 0 {
		goto ai
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ef = *(*int32)(unsafe.Add(a, _consts[24]))
	if ef == 2 {
		goto aj
	}
	eg = 0
	eh = m.G0
	F = eh - 16
	m.G0 = F
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eg
	bQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b + 335
	ei = *(*int32)(unsafe.Add(a, _consts[24]))
	if ei != 2 {
		goto ak
	}
	Fn4273(m, bQ)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bP
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ek == ej {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = F + 16
aj:
	el = *(*int32)(unsafe.Add(a, _consts[25]))
	if ee == el {
		goto al
	}
	an = b + 280
	bR = 0
	em = m.G0
	bS = 48
	g = em - bS
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bR)
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(en)
	Fn11411(m, g+36, g+47)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = gv
	m.G0 = g + bS
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ap = b + 280
	gw = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gD
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eo
	goto d
V:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ea != 2 {
		goto s
	}
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(eb)
	goto s
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	goto b
u:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8633(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8633(m, 4, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bM + 1
	if bM < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	goto b
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL + 1
	if 0 <= bL {
		goto an
	}
	goto u
ac:
	bJ = -1
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d8 != bJ {
		goto aq
	}
	aU = bK
	aV = bJ
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	hx = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = hx
	goto b
aa:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj != 0 {
		goto ar
	}
	aS = 4
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gl
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(d5)
	goto b
W:
	bI = bH ^ -2147483648
	goto X
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = aj << 2
	al = Fn12722(m, ak)
	a = m.M
	if al == 0 {
		goto ap
	}
	if ak == 0 {
		aS = al
		goto w
	}
	base.MemoryCopy(m, al, d7, ak)
	aS = al
	goto w
aq:
	if x == 0 {
		aU = 1
		aV = 0
		goto v
	}
	aT = Fn12722(m, x)
	a = m.M
	if aT == 0 {
		goto ao
	}
	if x == 0 {
		goto as
	}
	base.MemoryCopy(m, aT, bK, x)
as:
	aU = aT
	aV = x
	goto v
x:
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dP {
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ
	if dQ != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
at:
	aO = Fn12723(m, 9)
	a = m.M
	if aO == 0 {
		goto ag
	}
	gi = 0
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+8)) = uint8(gj)
	hw = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(aO))) = hw
	bE = Fn12723(m, 72)
	a = m.M
	if bE == 0 {
		goto af
	}
	gk = m.G0
	dO = 16
	aP = gk - dO
	m.G0 = aP
	Fn10559(m, aP, l2)
	a = m.M
	Fn10560(m, b+200, aP)
	a = m.M
	m.G0 = aP + dO
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 40802189337
	base.MemoryCopy(m, bE, b+200, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto x
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	ht = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hv
	goto x
y:
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gh != 1 {
		goto au
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dM) < uint32(dN) {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
av:
	bB = b + 4
	dF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if dG == 0 {
		goto aw
	}
	dH = dG
	E = dF
ax:
	Fn9357(m, E+16)
	a = m.M
	dI = E + 56
	gc = *(*int32)(unsafe.Add(a, uint32(dI)))
	if gc == -1 {
		goto ay
	}
	Fn9358(m, dI)
	a = m.M
ay:
	gd = *(*int32)(unsafe.Add(a, uint32(E)))
	if gd != -1 {
		goto az
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[23]))
	if ge < gf {
		goto aA
	}
	Fn8601(m, aN)
	a = m.M
f:
	dL = dH + -1
	if dL != 0 {
		dH = dL
		E = E + 72
		goto ax
	}
aw:
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gg == 0 {
		goto aB
	}
	Fn12725(m, dF)
	a = m.M
aB:
	goto y
z:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = gb
	bD = 0
	bG = hs
	goto l
A:
	if V == 0 {
		goto av
	}
	goto z
g:
	bA = b + 4
	dy = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dz == 0 {
		goto aC
	}
	dA = dz
	D = dy
aD:
	Fn9357(m, D+16)
	a = m.M
	dB = D + 56
	f6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if f6 == -1 {
		goto aE
	}
	Fn9358(m, dB)
	a = m.M
aE:
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f7 != -1 {
		goto aF
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D+4)))
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if f8 < f9 {
		goto aG
	}
	Fn8601(m, aM)
	a = m.M
h:
	dE = dA + -1
	if dE != 0 {
		dA = dE
		D = D + 72
		goto aD
	}
aC:
	ga = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ga == 0 {
		goto aH
	}
	Fn12725(m, dy)
	a = m.M
aH:
	if ai != -1 {
		bC = aL
		bD = ai
		bG = aQ
		goto l
	}
	goto y
al:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	j = b + 72
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	if aZ != 0 {
		goto aI
	}
	bX = 2
aJ:
	if aZ != 0 {
		goto aK
	}
	bY = 0
aL:
	bZ = 8
	b0 = 4
	O = aY + aZ<<(uint(b0)%32)
	P = b + 216
	k = b + 208
	aq = b + 24
	u = b + 16 | b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	ar = 0
	as = b + 256
	Q = aY
	R = ar
	T = bX
	U = aY + bY
	W = ar
	X = bZ
	Z = ar
	f = Q
	v = R
	S = T
	s = U
	V = W
	H = X
	Y = Z
B:
	es = base.B2i32(s != O)
	if s != O {
		goto aM
	}
	b2 = 2
	if S != b2 {
		b4 = b1
		a0 = b2
		a1 = O
		goto C
	}
	goto A
ai:
	G = b + 280
	ao = Fn12722(m, 8)
	a = m.M
	if ao != 0 {
		goto aN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11406(m, F+4)
	a = m.M
	goto t
aN:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ao))) = 19765396
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bT)
	goto am
aI:
	bX = bW
	goto aJ
aK:
	bY = 16
	goto aL
C:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(b4)
	if S&1 == 0 {
		goto aO
	}
	I = b + 200
	Fn10400(m, I|4, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -2147483620
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b5
	a2 = b + 56
	et = m.G0
	i = et - 80
	m.G0 = i
	l = Fn12722(m, 72)
	a = m.M
	if l == b5 {
		goto aP
	}
	b6 = i + 8
	Fn10559(m, b6, l2)
	a = m.M
	Fn10560(m, i+64, b6)
	a = m.M
	at = Fn12722(m, 48)
	a = m.M
	if at == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 2
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(Y)
	dR = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = dX
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = dX
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = dW
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = dV
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dT
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dS
	*(*int64)(unsafe.Add(a, uint32(l))) = dR
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = b7
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(a2))) = 4294967296
	m.G0 = i + 80
	gE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL = eu
	ai = ev
	aQ = gE
	goto g
aM:
	if S == 2 {
		goto A
	}
	b3 = 0
	b4 = b3
	a0 = b3
	a1 = s + 16
	goto C
aO:
	b8 = base.B2i32(s == O)
	Fn10249(m, b+200, er+bZ, f, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aa != -1 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b9 == 20213584 {
		goto aS
	}
	ew = Fn2627(m, b9, 20213584)
	a = m.M
	if ew == 0 {
		goto aT
	}
aS:
	ex = Fn2470(m, e, o)
	a = m.M
	ab = ex
D:
	eG = base.B2i32(ab != -1)
	if ab != -1 {
		goto aU
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = eI + 88
	au = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = eH
	if au == 0 {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eK = *(*int32)(unsafe.Add(a, _consts[24]))
	if eK == 2 {
		goto aW
	}
	eL = 0
	eM = m.G0
	J = eM - 16
	m.G0 = J
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eL
	cj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b + 335
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	if eN != 2 {
		goto aX
	}
	Fn4273(m, cj)
	a = m.M
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ci
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eP == eO {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = J + 16
aW:
	eQ = *(*int32)(unsafe.Add(a, _consts[25]))
	if eJ == eQ {
		goto aY
	}
	ck = 0
	eR = m.G0
	cl = 48
	h = eR - cl
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ck)
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eS)
	Fn11411(m, h+36, h+47)
	a = m.M
	gF = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = gI
	m.G0 = h + cl
	gJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gM
aZ:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gQ
aU:
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[23]))
	if eT < eU {
		goto a0
	}
	Fn8601(m, o)
	a = m.M
m:
	if ab != -1 {
		goto a1
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gU
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cp + 1
a2:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if eV == 3 {
		goto a3
	}
	p = b + 96
	eW = m.G0
	q = eW - 16
	m.G0 = q
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cq)
	if eX != cq {
		goto F
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eY
	e0 = Fn4272(m)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cr)
	if cr == cs {
		goto a4
	}
	Fn4273(m, e0)
	a = m.M
	e1 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eZ
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if e2 == e1 {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	bF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if bF == 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = bF
	a4 = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(a4) {
		goto a6
	}
	e3 = Fn11390(m, a4)
	a = m.M
	ac = e3
a7:
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu + -1
	dY = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if cu != 1 {
		goto a8
	}
	Fn11391(m, ac)
	a = m.M
a8:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dY
	if bF == dY {
		goto a9
	}
a5:
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cv)
	e4 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cv
	e5 = Fn4272(m)
	a = m.M
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if e6 == 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	Fn11404(m, b+124, q+8)
	a = m.M
ba:
	Fn4273(m, e5)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = e4
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if e8 == e7 {
		goto bb
	}
	Fn8563(m)
	a = m.M
bb:
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if e9 != 1 {
		goto G
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if fa != 0 {
		goto G
	}
	m.G0 = q + 16
	cz = b + 120
bc:
	fh = *(*int32)(unsafe.Add(a, uint32(cz)))
	t = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cA + 1
bd:
	ba = 0
	if t == ba {
		w = ba
		goto a
	}
	if n == 0 {
		w = ba
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(fi+84)))
	if cB&67108864 == 0 {
		goto be
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	fj = Fn3721(m, bc, 2)
	a = m.M
	if fj == bb {
		goto bf
	}
	aw = bc + 88
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	fl = *(*int32)(unsafe.Add(a, _consts[93]))
	af = Fn3052(m, 16924155)
	a = m.M
	if af == cC {
		goto n
	}
	Fn4107(m, bc, fl, af)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto n
	}
	Fn2144(m, af)
	a = m.M
n:
	ag = 0
	Fn4119(m, 16924106, ag)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fk
	if ax == ag {
		w = ag
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		w = ag
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		w = ag
		goto a
	}
	Fn2144(m, ax)
	a = m.M
	ay = 0
o:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto H
	}
	Fn2144(m, t)
	a = m.M
H:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto I
	}
	Fn2144(m, n)
	a = m.M
I:
	if ay != 0 {
		goto bg
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(u))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hb
	fu = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = fu
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = he
	cQ = 1
	if b8 == 0 {
		aL = cP
		ai = cQ
		aQ = dZ
		goto g
	}
	c1 = cP
	c2 = cQ
	d1 = dZ
bh:
	bl = b + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if c4 == 0 {
		goto bi
	}
	c5 = c4
	z = c3
bj:
	Fn9357(m, z+16)
	a = m.M
	c6 = z + 56
	fE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fE == -1 {
		goto bk
	}
	Fn9358(m, c6)
	a = m.M
bk:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if fF != -1 {
		goto bl
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z+4)))
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[23]))
	if fG < fH {
		goto bm
	}
	Fn8601(m, aD)
	a = m.M
i:
	c9 = c5 + -1
	if c9 != 0 {
		c5 = c9
		z = z + 72
		goto bj
	}
bi:
	fI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fI == 0 {
		goto bn
	}
	Fn12725(m, c3)
	a = m.M
bn:
	bC = c1
	bD = c2
	bG = d1
	goto l
aQ:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dx = Y + 1
	if ep&1 == 0 {
		Q = s
		R = by
		T = a0
		U = a1
		W = aJ
		X = aK
		Z = dx
		f = Q
		v = R
		S = T
		s = U
		V = W
		H = X
		Y = Z
		goto B
	}
	bz = 0
	if aJ == bz {
		Q = s
		R = bz
		T = a0
		U = a1
		W = bz
		X = aK
		Z = dx
		f = Q
		v = R
		S = T
		s = U
		V = W
		H = X
		Y = Z
		goto B
	}
	goto z
q:
	aJ = V
	by = v
	aK = H
	goto p
bo:
	Fn9637(m, b+16)
	a = m.M
	goto q
bp:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8570(m, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if base.B2i32(b1&255 != ar)&b8 != 0 {
		goto br
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(N) <= uint32(fL-v) {
		goto bs
	}
	aE = b + 4
	fM = m.G0
	A = fM - 16
	m.G0 = A
	bn = N + v
	if uint32(N) <= uint32(bn) {
		goto bt
	}
	db = 0
	Fn8633(m, db, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = fJ
	bm = fK
	da = base.B2i32(o == 0)
	goto K
aR:
	hl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	switch aa {
	case 0:
		goto bu
	default:
	case 2:
		goto bo
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hr
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if s != O {
		aL = o
		ai = aa
		aQ = d0
		goto g
	}
	c1 = o
	c2 = aa
	d1 = d0
	goto bh
aT:
	ca = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ca == 20214160 {
		goto bv
	}
	ey = Fn2627(m, ca, 20214160)
	a = m.M
	if ey == 0 {
		goto L
	}
bv:
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if ez != 1 {
		goto L
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if eA != 20214160 {
		goto r
	}
	eB = Fn4225(m, e)
	a = m.M
	if eB != 0 {
		goto r
	}
	eC = Fn4225(m, o)
	a = m.M
	if eC == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, _consts[12]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+3836)))
	cd = cc + 4
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a3 = e + -8
	*(*int32)(unsafe.Add(a, uint32(ce))) = a3
	cf = e + -4
	eD = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce | eD&3
	cg = cb + 3824
	eE = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eE + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc
	*(*int32)(unsafe.Add(a, uint32(cd))) = a3
r:
	eF = Fn2470(m, e, o)
	a = m.M
	ab = eF
	goto D
L:
	Fn4147(m, 16960608, 3121)
	a = m.M
	ab = -1
	goto D
aV:
	K = b + 96
	av = Fn12722(m, 8)
	a = m.M
	if av != 0 {
		goto bw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn11406(m, J+4)
	a = m.M
	goto E
bw:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(av))) = 19765396
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cm)
	goto aZ
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto m
	}
	Fn2144(m, o)
	a = m.M
	goto m
a3:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ff != 1 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fg != 0 {
		goto J
	}
	cz = b + 120
	goto bc
a1:
	if eq == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(fb) <= uint32(bU) {
		aJ = V
		by = v
		aK = H
		goto p
	}
	a6 = b + 212
	ad = 9
	a7 = Fn12722(m, ad)
	a = m.M
	if a7 == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = ad
	base.MemoryCopy(m, a7, int32(19580460), ad)
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2147483674
	cw = 96
	a8 = b + cw
	ae = b + 200
	fc = m.G0
	r = fc - cw
	m.G0 = r
	a9 = Fn12722(m, 72)
	a = m.M
	if a9 != 0 {
		goto by
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn11405(m, q, q+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10203(m, q+8, 17063712, 20103702, 20103736)
	a = m.M
	goto M
a6:
	a5 = a4 + -8
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ct + 1
	if ct <= -1 {
		goto M
	}
	ac = a5
	goto a7
bx:
	Fn8633(m, 1, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(j))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = g2
	fd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aL = fe
	ai = fd
	aQ = g3
	goto g
by:
	cx = r + 80
	Fn10559(m, cx, l2)
	a = m.M
	cy = r + 8
	Fn10560(m, cy, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = -1
	gV = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(ae)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = gZ
	base.MemoryCopy(m, a9, cy, int32(72))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(a8))) = 4294967296
	m.G0 = r + 96
	goto bz
a:
	ay = w
	goto o
be:
	cK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if fo&64 != 0 {
		goto bA
	}
	ah = t
bB:
	fp = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+84)))
	if -1 < fq {
		goto j
	}
	if -1 < cB {
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	if fr&1073741824 == 0 {
		goto j
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if fs&64 == 0 {
		goto j
	}
	ft = Fn2627(m, ah, n)
	a = m.M
	ay = ft
	goto o
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cH < 1 {
		w = bb
		goto a
	}
	bd = n + 16
	cI = cH
bC:
	fm = *(*int32)(unsafe.Add(a, uint32(bd)))
	fn = Fn4118(m, t, fm)
	a = m.M
	if fn != 0 {
		goto bD
	}
	cJ = cI + -1
	if cJ == 0 {
		w = bb
		goto a
	}
	bd = bd + 4
	cI = cJ
	goto bC
bD:
	ay = 1
	goto o
j:
	w = base.B2i32(ah == n)
	goto a
bA:
	ah = cK
	goto bB
bg:
	az = Fn12723(m, 72)
	a = m.M
	if az == 0 {
		goto bq
	}
	d = b + 312
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR < 0 {
		goto bE
	}
	cS = 3
bF:
	switch cS {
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
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	cX = b + 200
	Fn10560(m, cX, b+312)
	a = m.M
	fz = 0
	hg = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = hi
	hj = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(P))) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	base.MemoryCopy(m, az, cX, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	fA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fA == fz {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == 0 {
		goto bN
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if cY == 0 {
		goto bO
	}
	m.T0[cY].(func(*base.Module, int32))(m, bk)
	a = m.M
bO:
	fB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if fB != 0 {
		Fn12726(m, bk)
		a = m.M
	}
e:
	N = 1
	bm = az
	da = 0
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi
	goto c
N:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8633(m, 4, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cW + 1
	if cW < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj
	goto c
bL:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cV + 1
	if 0 <= cV {
		goto bP
	}
	goto N
bK:
	cT = -1
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fy != cT {
		goto bS
	}
	bg = cU
	bh = cT
O:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	hy = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = hy
	goto c
bI:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aA != 0 {
		goto bT
	}
	be = 4
P:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	hf = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hf
	goto c
bG:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(fv)
	goto c
bE:
	cS = cR ^ -2147483648
	goto bF
bT:
	fx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aB = aA << 2
	aC = Fn12722(m, aB)
	a = m.M
	if aC == 0 {
		goto bR
	}
	if aB == 0 {
		be = aC
		goto P
	}
	base.MemoryCopy(m, aC, fx, aB)
	be = aC
	goto P
bS:
	if y == 0 {
		bg = 1
		bh = 0
		goto O
	}
	bf = Fn12722(m, y)
	a = m.M
	if bf == 0 {
		goto bQ
	}
	if y == 0 {
		goto bU
	}
	base.MemoryCopy(m, bf, cU, y)
bU:
	bg = bf
	bh = y
	goto O
bN:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(fC < fD) {
		Fn8601(m, L)
		a = m.M
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cZ {
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c0
	if c0 != 0 {
		goto e
	}
	Fn2144(m, L)
	a = m.M
	goto e
bl:
	Fn9645(m, z)
	a = m.M
	goto i
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c7 {
		goto i
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8
	if c8 != 0 {
		goto i
	}
	Fn2144(m, aD)
	a = m.M
	goto i
br:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dr == 0 {
		goto bV
	}
	ds = dr
	C = dq
bW:
	Fn9357(m, C+16)
	a = m.M
	dt = C + 56
	f1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if f1 == -1 {
		goto bX
	}
	Fn9358(m, dt)
	a = m.M
bX:
	f2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if f2 != -1 {
		goto bY
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C+4)))
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if f3 < f4 {
		goto bZ
	}
	Fn8601(m, aI)
	a = m.M
k:
	dw = ds + -1
	if dw != 0 {
		ds = dw
		C = C + 72
		goto bW
	}
bV:
	f5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f5 == 0 {
		goto b0
	}
	Fn12725(m, dq)
	a = m.M
b0:
	goto q
Q:
	if da == 0 {
		Fn12726(m, bm)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aJ = aH
	by = aH
	aK = dp
	goto p
R:
	de = 72
	d2 = base.I64_extend_i32_u(Y)
	bt = bm
	bu = bs + br*de
	df = br
	dg = N * de
b1:
	base.MemoryCopy(m, b+200, bt, int32(72))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dh == -1 {
		goto b2
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bv != dh {
		goto S
	}
	fU = m.G0
	B = fU - 16
	m.G0 = B
	bw = 4
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	fV = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dj = di << 1
	if uint32(bw) < uint32(dj) {
		goto b3
	}
	bx = bw
b4:
	Fn8635(m, B+bw, di, fV, bx, 8, 16)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fW != 1 {
		goto b5
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, fX, fY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if N == 0 {
		aH = v
		dp = H
		goto Q
	}
	br = v
	bs = H
	goto R
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = fT
	bs = fS
	goto R
bt:
	bo = 4
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dd = dc << 1
	if uint32(bn) < uint32(dd) {
		goto b7
	}
	bp = bn
b8:
	if uint32(bp) < uint32(bo) {
		goto b9
	}
	bq = bp
ca:
	Fn8635(m, A+bo, dc, fN, bq, 8, 72)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fO != 1 {
		goto cb
	}
	fP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, fP, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	bp = dd
	goto b8
b9:
	bq = bo
	goto ca
cb:
	fR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = fR
	m.G0 = A + 16
	goto b6
cc:
	aH = dn
	dp = bs
	goto Q
T:
	aG = 72
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dl
	dm = b + 96
	base.MemoryCopy(m, dm, b+200, aG)
	base.MemoryCopy(m, bu, dm, aG)
	dn = df + 1
	do = dg + -72
	if do != 0 {
		bt = bt + aG
		bu = bu + aG
		df = dn
		dg = do
		goto b1
	}
	goto cc
b2:
	aF = Fn12723(m, 48)
	a = m.M
	if aF == 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3
	dl = 1
	goto T
S:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dk = f0 + bv<<4
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(dk))) = 2
	dl = bv + 1
	goto T
b3:
	bx = dj
	goto b4
b5:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bx
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fZ
	m.G0 = B + 16
	goto S
bY:
	Fn9645(m, C)
	a = m.M
	goto k
bZ:
	du = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dv
	if dv != 0 {
		goto k
	}
	Fn2144(m, aI)
	a = m.M
	goto k
aF:
	Fn9645(m, D)
	a = m.M
	goto h
aG:
	dC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dC {
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dD
	if dD != 0 {
		goto h
	}
	Fn2144(m, aM)
	a = m.M
	goto h
az:
	Fn9645(m, E)
	a = m.M
	goto f
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dJ {
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dK
	if dK != 0 {
		goto f
	}
	Fn2144(m, aN)
	a = m.M
	goto f
}
func Fn10691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bv, b, bw, at, au, bx, by, bz, ab, I, bA, d, bB, bC, bD, ac int32
	var ad, bE, bF, bG, g, J, ae, bH, bI, q, af, r, bJ, K, ag, h int32
	var L, ah, bK, N, ai, bL, bM, O, bN, av, D, k, aj, bO, s, ak int32
	var bP, bQ, bR, aw, ax, v, bS, ay, az, bT, aA, bU, aB, aC, bV, aD int32
	var aE, aF, bW, E, aG, aH, aI, P, Q, F, bX, bY, aJ, G, bZ, b0 int32
	var b1, b2, w, aK, aL, b3, b4, b5, b6, aM, R, aN, b7, aO, e, b8 int32
	var x, S, aP, t, aQ, aR, i, b9, c, ca, cb, T, cc, aS, aT, al int32
	var cd, am, aU, ce, aV, aW, aX, aY, aZ, an, a0, a1, a2, a3, a4, cf int32
	var cg, a5, ch, ci, cj, n, ck, U, cl, cm, a6, V, cn, co, cp, cq int32
	var y, a7, a8, cr, cs, ct, cu, W, a9, cv, ba, f, cw, z, X, bb int32
	var Y, cx, l, cy, o, bc, bd, be, p, A, bf, cz, cA, cB, cC, bg int32
	var cD, B, bh, cE, bi, bj, bk, bl, cF, C, ao, cG, u, cH, Z, ap int32
	var bm, H, j, aa, aq, bn, bo, cI, cJ, cK, bp, bq int32
	var br, cL, ar, cM, cN, bs float64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, as, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, bt, bu, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz int64
	_, _ = bH, bV
	bv = m.G0
	b = bv - 208
	m.G0 = b
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if at == 2 {
		goto E
	}
	au = at
F:
	if au&1 == 0 {
		goto G
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if bx&255 == 0 {
		goto H
	}
G:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((by+-1)&255) {
		goto I
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bz)
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+136))
	if I == 0 {
		goto b
	}
	bA = m.G0
	d = bA - 64
	m.G0 = d
	Fn10200(m, d+8, l2, l3)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10633(m, d+16, bB, bC)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bD != 1 {
		goto J
	}
	Fn10201(m, d+36, l2, l3)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac == -1 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn10633(m, d+48, ad, bE)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if bF == 0 {
		goto K
	}
	if ac == 0 {
		goto i
	}
	Fn12725(m, ad)
	a = m.M
i:
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto L
	}
	if l3 == 0 {
		ae = 1
		goto j
	}
	J = Fn12722(m, l3)
	a = m.M
	if J == 0 {
		goto M
	}
	if l3 == 0 {
		ae = J
		goto j
	}
	base.MemoryCopy(m, J, l2, l3)
	ae = J
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	bH = 0
	cO = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
N:
	m.G0 = d + 64
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI != -1 {
		goto O
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == 1 {
		goto P
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bs = cM
Q:
	bK = 0
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111])))
	if ai == bK {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112]))) = bM + -1
	D = ai
k:
	Fn2197(m, D)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(D+8))) = bs
	k = D
S:
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aj = b + 84
	bO = m.G0
	s = bO - 16
	m.G0 = s
	ak = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ak == 20193232 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if bP&536870912 != 0 {
		goto c
	}
	bQ = Fn2627(m, ak, 20193232)
	a = m.M
	if bQ != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	F = -1
l:
	m.G0 = s + 16
	if F < 0 {
		goto U
	}
	if F != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	t = 0
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	if F < 0 {
		goto W
	}
	if t == 0 {
		goto o
	}
	i = b + 120
	b9 = m.G0
	c = b9 - 80
	m.G0 = c
	Fn9706(m, c+8, t)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if c5 != 1 {
		goto X
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	al = 1
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	m.G0 = c + 80
	cd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cd == 1 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+120))
	if uint32(aU) <= uint32(am) {
		goto Z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto q
	}
	Fn2144(m, t)
	a = m.M
q:
	aX = ce + am<<2
	if af == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		a2 = an
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if a1 == 0 {
		goto b
	}
	a2 = a1
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
a:
	m.G0 = b + 208
	return
ab:
	Fn8571(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto s
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto s
	}
	Fn2144(m, n)
	a = m.M
s:
	if U != 0 {
		goto ac
	}
	p = b + 48
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bf + 1
ad:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if cz == 3 {
		goto ae
	}
	cA = Fn8991(m, p)
	a = m.M
	bg = cA
af:
	cD = *(*int32)(unsafe.Add(a, uint32(bg)))
	B = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bh + 1
ag:
	cE = Fn4118(m, B, A)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto t
	}
	Fn2144(m, B)
	a = m.M
t:
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto u
	}
	Fn2144(m, A)
	a = m.M
u:
	if cE != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dn = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = du
	cF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF
	goto a
ai:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cy = m.G0
	o = cy - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	bu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bu | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bu | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19575972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	cx = m.G0
	l = cx - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(l))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 88
	bt = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bt)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bt)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 19575988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if -1 < l3 {
		goto ak
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cg, 16907809)
	a = m.M
	n = cf
e:
	if n == 0 {
		goto aj
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = Fn862(m, ck, n)
	a = m.M
	if U == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	bc = 0
	goto r
T:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8571(m, 1, l3)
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
ao:
	Fn8571(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn9637(m, b)
	a = m.M
	goto b
P:
	cN = *(*float64)(unsafe.Add(a, uint32(q)+8))
	bs = cN
	goto Q
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != 0 {
		goto ap
	}
	ag = 1
v:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto an
	}
	if l3 == 0 {
		ah = 1
		goto w
	}
	L = Fn12723(m, l3)
	a = m.M
	if L == 0 {
		goto am
	}
	if l3 == 0 {
		ah = L
		goto w
	}
	base.MemoryCopy(m, L, l2, l3)
	ah = L
w:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
E:
	au = bw
	goto F
M:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto N
J:
	cL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ar = cL
	goto f
K:
	br = *(*float64)(unsafe.Add(a, uint32(d)+56))
	if ac == 0 {
		ar = br
		goto f
	}
	Fn12725(m, ad)
	a = m.M
	ar = br
	goto f
ap:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = Fn12723(m, r)
	a = m.M
	if K == 0 {
		goto ao
	}
	if r == 0 {
		ag = K
		goto v
	}
	base.MemoryCopy(m, K, bJ, r)
	ag = K
	goto v
R:
	O = Fn2372(m, 16)
	a = m.M
	if O == 0 {
		bN = Fn4137(m)
		a = m.M
		k = bN
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 20182860
	av = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < av {
		D = O
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = av + 1
	D = O
	goto k
x:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = G
	goto m
aq:
	x = b + 88
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto ar
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	R = b + 128
	aN = 0
	b7 = m.G0
	aO = 48
	e = b7 - aO
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aN)
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b8)
	Fn11411(m, e+36, e+47)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = cW
	m.G0 = e + aO
	cX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	goto x
V:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = aM
	goto m
U:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = bY + 88
	G = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bX
	if G == 0 {
		goto aq
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b0 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b0 == 2 {
		goto at
	}
	b1 = 0
	b2 = m.G0
	w = b2 - 16
	m.G0 = w
	aK = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = b1
	aL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 207
	b3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b3 != 2 {
		goto au
	}
	Fn4273(m, aL)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = aK
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if b5 == b4 {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = w + 16
at:
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if bZ != b6 {
		goto as
	}
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bR != 20225472 {
		goto av
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aw != -1 {
		aF = aw
		goto z
	}
av:
	ax = Fn2165(m, k)
	a = m.M
	if ax != -1 {
		aF = ax
		goto z
	}
	v = Fn4125(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if bS == ay {
		goto aw
	}
	Fn4105(m, v)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	F = -1
	goto l
z:
	bW = Fn1781(m, I, k, aF, s+12)
	a = m.M
	if bW != -3 {
		goto ax
	}
	P = 0
	Q = -1
h:
	*(*int32)(unsafe.Add(a, uint32(aj))) = P
	F = Q
	goto l
aw:
	az = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if az != 20193232 {
		goto ay
	}
	aB = 17036955
	aC = ay
az:
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = v
	bV = Fn4103(m, aC, aB, s)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
	goto g
ay:
	bT = Fn2627(m, az, 20193232)
	a = m.M
	if bT != 0 {
		goto aA
	}
	aA = 17036996
aB:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = aA
	aC = bU
	goto az
aA:
	aA = 17036955
	goto aB
ax:
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if E == 0 {
		aG = 0
		P = aG
		Q = aG
		goto h
	}
	aH = 1
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		P = E
		Q = aH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 1
	P = E
	Q = aH
	goto h
au:
	Fn11406(m, w+4)
	a = m.M
	goto y
ar:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aP)
	goto x
o:
	if af == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
W:
	Fn8988(m, b+40)
	a = m.M
	goto o
aC:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if !(4294967295 < uint64(as)) {
		*(*uint32)(unsafe.Add(a, uint32(i)+4)) = uint32(as)
		al = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	ca = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if ca != 0 {
		goto aD
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cb
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c9
	T = Fn12722(m, 12)
	a = m.M
	if T == 0 {
		goto aC
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cc
	da = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(T))) = da
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aS)
	al = aT
	goto p
ak:
	if l2 != 0 {
		a5 = 0
		ch = Fn3050(m, l2, l3, 1, a5, a5)
		a = m.M
		n = ch
		goto e
	}
	if l3 == 0 {
		n = 20275416
		goto e
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cj, 16907861)
	a = m.M
	n = ci
	goto e
al:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	a6 = cm + 88
	V = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl
	if V == 0 {
		goto aE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	co = *(*int32)(unsafe.Add(a, _consts[24]))
	if co == 2 {
		goto aF
	}
	cp = 0
	cq = m.G0
	y = cq - 16
	m.G0 = y
	a7 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cp
	a8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 207
	cr = *(*int32)(unsafe.Add(a, _consts[24]))
	if cr != 2 {
		goto aG
	}
	Fn4273(m, a8)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = a7
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ct == cs {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = y + 16
aF:
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	if cn == cu {
		goto ai
	}
	W = b + 168
	a9 = 0
	cv = m.G0
	ba = 48
	f = cv - ba
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a9)
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cw)
	Fn11411(m, f+36, f+47)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = de
	m.G0 = f + ba
aH:
	Y = b + 168
	df = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	bc = 1
	goto r
aE:
	z = b + 168
	X = Fn12722(m, 8)
	a = m.M
	if X != 0 {
		goto aI
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn11406(m, y+4)
	a = m.M
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(X))) = 19765396
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bb)
	goto aH
ah:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto aJ
	}
	ap = 1
B:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483613
	H = b + 120
	j = Fn12722(m, 72)
	a = m.M
	if j == bm {
		goto aK
	}
	if l3 == 0 {
		aq = 1
		goto C
	}
	aa = Fn12722(m, l3)
	a = m.M
	if aa == 0 {
		goto aL
	}
	if l3 == 0 {
		aq = aa
		goto C
	}
	base.MemoryCopy(m, aa, l2, l3)
	aq = aa
C:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	dv = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = dz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if cG == 0 {
		goto a
	}
	if ao == 0 {
		goto aM
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if bo == 0 {
		goto aN
	}
	m.T0[bo].(func(*base.Module, int32))(m, ao)
	a = m.M
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cI == 0 {
		goto a
	}
	Fn12726(m, ao)
	a = m.M
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
D:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cB != 1 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if cC != 0 {
		goto D
	}
	bg = b + 72
	goto af
aJ:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = Fn12723(m, u)
	a = m.M
	if Z == 0 {
		goto ab
	}
	if u == 0 {
		ap = Z
		goto B
	}
	base.MemoryCopy(m, Z, cH, u)
	ap = Z
	goto B
aL:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(cJ < cK) {
		Fn8601(m, C)
		a = m.M
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
}
func Fn10727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ek, b, c, bS, el, em, j, en, bT, eo, ep, eq, bU, bV, er, es int32
	var aX, et, aY, bW, Z, bX, bY, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var bZ, eD, q, b0, aZ, eE, b1, a0, a1, eF, ax, eG, b2, eH, aa, b3 int32
	var b4, ab, ay, b5, b6, b7, a2, b8, eI, eJ, b9, ca, eK, ac, eL, eM int32
	var eN, eO, eP, t, az, cb, cc, cd, ce, d, cf, eQ, eR, k, eS, cg int32
	var eT, eU, eV, ch, ci, eW, eX, a3, eY, a4, cj, ad, ck, cl, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, cm, e8, r, cn, a5, e9, co, a6, a7 int32
	var fa, aA, fb, cp, fc, ae, cq, cr, af, aB, cs, ct, cu, a8, cv, fd int32
	var fe, cw, cx, ff, ag, fg, fh, fi, fj, fk, u, aC, cy, cz, cA, cB int32
	var fl, B, fm, fn, fo, cC, C, cD, fp, fq, fr, fs, cE, ft, D, cF int32
	var fu, cG, cH, cI, cJ, fv, E, fw, fx, fy, cK, F, cL, fz, fA, fB int32
	var fC, cM, fD, G, cN, fE, cO, cP, cQ, cR, fF, fG, l, fH, cS, fI int32
	var fJ, fK, cT, cU, fL, fM, a9, fN, ba, cV, ah, cW, cX, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, H, fX, fY, fZ, cY, I, f0, f1, cZ, bb int32
	var aD, bc, bd, c0, c1, c2, be, c3, f2, c4, bf, bg, f3, f4, c5, J int32
	var f5, f6, c6, aE, ai, f7, f8, f9, c7, K, ga, gb, c8, bh, aF, bi int32
	var bj, c9, da, db, bk, dc, gc, dd, bl, bm, gd, ge, de, L, gf, gg int32
	var df, aG, aj, gh, gi, n, gj, dg, gk, gl, gm, dh, di, gn, gp, bn int32
	var gq, bo, dj, ak, dk, dl, gr, gs, gt, gu, gv, gw, gx, gy, gz, o int32
	var gA, dm, gB, gC, gD, dn, do, gE, gF, bp, gG, bq, dp, al, dq, dr int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, ds, gQ, v, dt, gR, br, aH int32
	var gS, gT, gU, aI, gV, du, gW, bs, aJ, gX, gY, gZ, dv, dw, g0, am int32
	var e, aK, bt, dx, dy, dz, dA, an, w, g1, aL, bu, x, g2, aM, bv int32
	var aN, g3, g4, dB, ao, f, aO, bw, dC, g5, g6, bx, g7, g8, g9, dD int32
	var N, ha, hb, dE, by, aP, bz, bA, dF, dG, dH, bB, dI, hc, dJ, bC int32
	var bD, hd, he, dK, O, hf, hg, dL, aQ, ap, P, hh, hi, y, dM, dN int32
	var hj, Q, hk, g, aR, bE, dO, aS, R, hl, aT, dP, hm, aq, hn, ho int32
	var dQ, hp, ar, as, dR, z, dS, bF, hq, hr, bG, dT, hs, aU, ht, s int32
	var at, bH, hu, dU, bI, dV, dW, hv, au, h, p, dX, hw, hx, dY, dZ int32
	var d0, d1, d2, aV, hy, d3, d4, bJ, A, bK, hz, av, d5, hA, d6, hB int32
	var d7, d8, hC, aw, i, aW, bL, d9, ea, eb, hD, S, hE, T, hF, U int32
	var hG, V, hH, W, hI, X, hJ, Y, bM, ec, hK, hL, hM, ed, ee int32
	var bN, ef, bO, eg, hN, hO, hP, hQ, bP, eh, bQ, ei, bR, ej, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int64
	var iW int64
	ek = m.G0
	b = ek - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
ak:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if el == 3 {
		goto al
	}
	em = m.G0
	j = em - 16
	m.G0 = j
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bT)
	if en != bT {
		goto r
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eo
	eq = Fn4272(m)
	a = m.M
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bU)
	if bU == bV {
		goto am
	}
	Fn4273(m, eq)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ep
	es = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if es == er {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = bN
	aX = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(aX) {
		goto ao
	}
	et = Fn11390(m, aX)
	a = m.M
	Z = et
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX + -1
	ef = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if bX != 1 {
		goto aq
	}
	Fn11391(m, Z)
	a = m.M
aq:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ef
	if bN == ef {
		goto ar
	}
an:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bY)
	eu = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bY
	ev = Fn4272(m)
	a = m.M
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ew == 3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	Fn11404(m, l1+28, j+8)
	a = m.M
as:
	Fn4273(m, ev)
	a = m.M
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eu
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ey == ex {
		goto at
	}
	Fn8563(m)
	a = m.M
at:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ez != 1 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eA != 0 {
		goto s
	}
	m.G0 = j + 16
	bZ = l1 + 24
au:
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	q = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b0 + 1
av:
	aZ = 0
	if q == aZ {
		t = aZ
		goto c
	}
	if c == 0 {
		t = aZ
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(eE+84)))
	if b1&67108864 == 0 {
		goto aw
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	eF = Fn3721(m, a1, 2)
	a = m.M
	if eF == a0 {
		goto ax
	}
	ax = a1 + 88
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	eH = *(*int32)(unsafe.Add(a, _consts[93]))
	aa = Fn3052(m, 16924155)
	a = m.M
	if aa == b2 {
		goto g
	}
	Fn4107(m, a1, eH, aa)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto g
	}
	Fn2144(m, aa)
	a = m.M
g:
	ab = 0
	Fn4119(m, 16924106, ab)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = eG
	if ay == ab {
		t = ab
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b5 {
		t = ab
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b6
	if b6 != 0 {
		t = ab
		goto c
	}
	Fn2144(m, ay)
	a = m.M
	az = 0
h:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto t
	}
	Fn2144(m, q)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	if az != 0 {
		goto ay
	}
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
az:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if eQ == 3 {
		goto aA
	}
	eR = m.G0
	k = eR - 16
	m.G0 = k
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cg)
	if eS != cg {
		goto v
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eT
	eV = Fn4272(m)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ch)
	if ch == ci {
		goto aB
	}
	Fn4273(m, eV)
	a = m.M
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eU
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eX == eW {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = bO
	a3 = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(a3) {
		goto aD
	}
	eY = Fn11390(m, a3)
	a = m.M
	ad = eY
aE:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck + -1
	eg = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if ck != 1 {
		goto aF
	}
	Fn11391(m, ad)
	a = m.M
aF:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eg
	if bO == eg {
		goto aG
	}
aC:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cl)
	eZ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cl
	e0 = Fn4272(m)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if e1 == 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	Fn11404(m, l1+28, k+8)
	a = m.M
aH:
	Fn4273(m, e0)
	a = m.M
	e2 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eZ
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if e3 == e2 {
		goto aI
	}
	Fn8563(m)
	a = m.M
aI:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e4 != 1 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e5 != 0 {
		goto w
	}
	m.G0 = k + 16
	cm = l1 + 24
aJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	r = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cn + 1
aK:
	a5 = 0
	if r == a5 {
		u = a5
		goto d
	}
	if d == 0 {
		u = a5
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	co = *(*int32)(unsafe.Add(a, uint32(e9+84)))
	if co&67108864 == 0 {
		goto aL
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	fa = Fn3721(m, a7, 2)
	a = m.M
	if fa == a6 {
		goto aM
	}
	aA = a7 + 88
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp
	fc = *(*int32)(unsafe.Add(a, _consts[93]))
	ae = Fn3052(m, 16924155)
	a = m.M
	if ae == cp {
		goto i
	}
	Fn4107(m, a7, fc, ae)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto i
	}
	Fn2144(m, ae)
	a = m.M
i:
	af = 0
	Fn4119(m, 16924106, af)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = fb
	if aB == af {
		u = af
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		u = af
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ct
	if ct != 0 {
		u = af
		goto d
	}
	Fn2144(m, aB)
	a = m.M
	aC = 0
j:
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto x
	}
	Fn2144(m, r)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto y
	}
	Fn2144(m, d)
	a = m.M
y:
	if aC != 0 {
		goto aN
	}
	fl = m.G0
	B = fl - 48
	m.G0 = B
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if fm == 3 {
		cC = 20513072
		goto aO
	}
	Fn8579(m, B+8)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if fn != 0 {
		goto aP
	}
	fo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cC = fo
aO:
	C = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cD + 1
aQ:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fp == 3 {
		goto aR
	}
	fq = Fn8991(m, l1)
	a = m.M
	cE = fq
aS:
	ft = *(*int32)(unsafe.Add(a, uint32(cE)))
	D = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cF + 1
aT:
	fu = Fn4118(m, D, C)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto z
	}
	Fn2144(m, D)
	a = m.M
z:
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto A
	}
	Fn2144(m, C)
	a = m.M
A:
	m.G0 = B + 48
	if fu != 0 {
		goto aU
	}
	fv = m.G0
	E = fv - 48
	m.G0 = E
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if fw == 3 {
		cK = 20514416
		goto aV
	}
	Fn8583(m, E+8)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fx != 0 {
		goto aW
	}
	fy = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cK = fy
aV:
	F = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cL + 1
aX:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fz == 3 {
		goto aY
	}
	fA = Fn8991(m, l1)
	a = m.M
	cM = fA
aZ:
	fD = *(*int32)(unsafe.Add(a, uint32(cM)))
	G = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cN + 1
a0:
	fE = Fn4118(m, G, F)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cP
	if cP != 0 {
		goto B
	}
	Fn2144(m, G)
	a = m.M
B:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto C
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cR
	if cR != 0 {
		goto C
	}
	Fn2144(m, F)
	a = m.M
C:
	m.G0 = E + 48
	if fE != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
a:
	m.G0 = b + 256
	return
b:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hJ == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bM == 0 {
		goto a2
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ec == 0 {
		goto a3
	}
	m.T0[ec].(func(*base.Module, int32))(m, bM)
	a = m.M
a3:
	hK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hK == 0 {
		goto a
	}
	Fn12726(m, bM)
	a = m.M
	goto a
a4:
	Fn8594(m, 19765812, 145, 19619256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8571(m, 8, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hI = m.G0
	X = hI - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(X))) = 19580067
	Fn11408(m, b+168)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(X)
	Fn8594(m, 16963262, X+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	hH = m.G0
	W = hH - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(W))) = 19580067
	Fn11408(m, b+168)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(W)
	Fn8594(m, 16963262, W+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn8571(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	hG = m.G0
	V = hG - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(V))) = 19580001
	Fn11408(m, b+168)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(V)
	Fn8594(m, 16963262, V+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	hF = m.G0
	U = hF - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(U))) = 19580001
	Fn11408(m, b+168)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(U)
	Fn8594(m, 16963262, U+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	hE = m.G0
	T = hE - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(T))) = 19580037
	Fn11408(m, b+168)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(T)
	Fn8594(m, 16963262, T+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	hD = m.G0
	S = hD - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(S))) = 19580037
	Fn11408(m, b+168)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(S)
	Fn8594(m, 16963262, S+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eB != 1 {
		goto H
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eC != 0 {
		goto H
	}
	bZ = l1 + 24
	goto au
s:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn11405(m, j, j+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10203(m, j+8, 17063712, 20103702, 20103736)
	a = m.M
	goto I
ao:
	aY = aX + -8
	bW = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bW + 1
	if bW <= -1 {
		goto I
	}
	Z = aY
	goto ap
c:
	az = t
	goto h
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(q+4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ca+87))))
	if eK&64 != 0 {
		goto bf
	}
	ac = q
bg:
	eL = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+84)))
	if -1 < eM {
		goto e
	}
	if -1 < b1 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if eN&1073741824 == 0 {
		goto e
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if eO&64 == 0 {
		goto e
	}
	eP = Fn2627(m, ac, c)
	a = m.M
	az = eP
	goto h
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b7 < 1 {
		t = a0
		goto c
	}
	a2 = c + 16
	b8 = b7
bh:
	eI = *(*int32)(unsafe.Add(a, uint32(a2)))
	eJ = Fn4118(m, q, eI)
	a = m.M
	if eJ != 0 {
		goto bi
	}
	b9 = b8 + -1
	if b9 == 0 {
		t = a0
		goto c
	}
	a2 = a2 + 4
	b8 = b9
	goto bh
bi:
	az = 1
	goto h
e:
	t = base.B2i32(ac == c)
	goto c
bf:
	ac = ca
	goto bg
bj:
	bJ = b + 80
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = 0
	hz = m.G0
	av = hz - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bK
	d5 = Fn3114(m, A, av+12)
	a = m.M
	if d5 == bK {
		goto bk
	}
	hA = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = d5
	d6 = bK
bl:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6
	m.G0 = av + 16
	hB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if hB != 1 {
		goto bm
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto b
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d8
	if d8 != 0 {
		goto b
	}
	Fn2144(m, A)
	a = m.M
	goto b
J:
	aS = *(*int32)(unsafe.Add(a, uint32(bx)))
	R = *(*int32)(unsafe.Add(a, uint32(aS)+44))
	if R != 0 {
		goto bn
	}
	bF = 8
K:
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[23]))
	if hr <= hq {
		goto a4
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dT + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = R
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(hs)
	aU = b + 160
	ht = m.G0
	s = ht - 48
	m.G0 = s
	at = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 29826162 <= uint32(at) {
		goto bp
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if at != 0 {
		goto bq
	}
	d0 = 0
	d1 = 8
br:
	if hu == 0 {
		goto bs
	}
	Fn12725(m, bH)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hy = *(*int32)(unsafe.Add(a, _consts[23]))
	if d2 < hy {
		goto bt
	}
	Fn8601(m, aV)
	a = m.M
k:
	m.G0 = s + 48
	goto b
L:
	Q = b + 120
	hk = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9666(m, Q, hk+40)
	a = m.M
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto bu
	}
	if l3 == 0 {
		bE = 1
		goto M
	}
	aR = Fn12722(m, l3)
	a = m.M
	if aR == 0 {
		goto bv
	}
	if l3 == 0 {
		bE = aR
		goto M
	}
	base.MemoryCopy(m, aR, l2, l3)
	bE = aR
M:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dO
	im = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = im
	in = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = in
	io = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = iq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
N:
	g7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if g8 == 3 {
		dE = 20513488
		goto bw
	}
	g9 = m.G0
	dD = 16
	N = g9 - dD
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	Fn8573(m, b+160, 20513448, 4625, 19580067, 15, N+4)
	a = m.M
	m.G0 = N + dD
	ha = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ha != 0 {
		goto a7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dE = hb
bw:
	by = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dE)))
	if by == aP {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by+172)))
	if bz != 0 {
		goto bx
	}
	bA = by
by:
	if bA != aP {
		goto bz
	}
	bD = 1
O:
	if bD != 0 {
		goto J
	}
	hd = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if hd == 3 {
		dL = 20513488
		goto bA
	}
	he = m.G0
	dK = 16
	O = he - dK
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	Fn8573(m, b+160, 20513448, 4625, 19580067, 15, O+4)
	a = m.M
	m.G0 = O + dK
	hf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hf != 0 {
		goto a6
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dL = hg
bA:
	aQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	ap = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= ap {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ap + 1
	if ap == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, aQ)
	a = m.M
l:
	P = b + 8
	hh = *(*int32)(unsafe.Add(a, uint32(H)))
	hi = m.G0
	y = hi - 48
	m.G0 = y
	dM = Fn2152(m, hh)
	a = m.M
	if dM != 0 {
		goto bB
	}
	Fn8616(m, y+16)
	a = m.M
	id = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ih
	dN = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	m.G0 = y + 48
	hj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hj == 0 {
		goto bj
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bD:
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g5 != 1 {
		goto D
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g6 != 0 {
		goto D
	}
	bx = l1 + 24
	goto N
P:
	dA = 1
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	w = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if w == 0 {
		bu = dA
		goto Q
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(an+40)))
	aL = Fn12723(m, w)
	a = m.M
	if aL == 0 {
		goto ba
	}
	if w == 0 {
		bu = aL
		goto Q
	}
	base.MemoryCopy(m, aL, g1, w)
	bu = aL
Q:
	x = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if x == 0 {
		bv = dA
		goto R
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(an+52)))
	aM = Fn12723(m, x)
	a = m.M
	if aM == 0 {
		goto a9
	}
	if x == 0 {
		bv = aM
		goto R
	}
	base.MemoryCopy(m, aM, g2, x)
	bv = aM
R:
	aN = *(*int32)(unsafe.Add(a, uint32(an)+60))
	if aN == 0 {
		goto S
	}
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if g4 <= g3 {
		goto a8
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483588
	ao = b + 160
	f = Fn12722(m, 72)
	a = m.M
	if f == 0 {
		goto bE
	}
	if l3 == 0 {
		bw = 1
		goto T
	}
	aO = Fn12722(m, l3)
	a = m.M
	if aO == 0 {
		goto bF
	}
	if l3 == 0 {
		bw = aO
		goto T
	}
	base.MemoryCopy(m, aO, l2, l3)
	bw = aO
T:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dC
	h8 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ic
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gV = Fn3114(m, v, b+160)
	a = m.M
	if gV != 0 {
		goto bH
	}
	du = b + 88
	gW = m.G0
	bs = gW - 16
	m.G0 = bs
	aJ = Fn4125(m)
	a = m.M
	if aJ == 0 {
		goto bI
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gY = *(*int32)(unsafe.Add(a, _consts[24]))
	if gY == 2 {
		goto bJ
	}
	Fn8564(m, bs+15)
	a = m.M
bJ:
	gZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if gX == gZ {
		goto bK
	}
	Fn8565(m, du, aJ)
	a = m.M
bL:
	m.G0 = bs + 16
	hV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto b
	}
	Fn2144(m, v)
	a = m.M
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
aN:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gy == 3 {
		goto bM
	}
	gz = m.G0
	o = gz - 16
	m.G0 = o
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dm)
	if gA != dm {
		goto U
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = gB
	gD = Fn4272(m)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(dn)
	if dn == do {
		goto bN
	}
	Fn4273(m, gD)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gC
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gF == gE {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR == 0 {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = bR
	bp = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(bp) {
		goto bP
	}
	gG = Fn11390(m, bp)
	a = m.M
	al = gG
bQ:
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dq + -1
	ej = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if dq != 1 {
		goto bR
	}
	Fn11391(m, al)
	a = m.M
bR:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ej
	if bR == ej {
		goto bS
	}
bO:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dr)
	gH = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dr
	gI = Fn4272(m)
	a = m.M
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gJ == 3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	Fn11404(m, l1+28, o+8)
	a = m.M
bT:
	Fn4273(m, gI)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gH
	gL = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gL == gK {
		goto bU
	}
	Fn8563(m)
	a = m.M
bU:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gM != 1 {
		goto V
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gN != 0 {
		goto V
	}
	m.G0 = o + 16
	ds = l1 + 24
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	v = Fn2152(m, gQ)
	a = m.M
	if v != 0 {
		goto bG
	}
	dt = b + 224
	gR = m.G0
	br = gR - 16
	m.G0 = br
	aH = Fn4125(m)
	a = m.M
	if aH == 0 {
		goto bW
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gT = *(*int32)(unsafe.Add(a, _consts[24]))
	if gT == 2 {
		goto bX
	}
	Fn8564(m, br+15)
	a = m.M
bX:
	gU = *(*int32)(unsafe.Add(a, _consts[25]))
	if gS == gU {
		goto bY
	}
	Fn8565(m, dt, aH)
	a = m.M
bZ:
	m.G0 = br + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aI = b + 224
	hR = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hU
	goto b
ay:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fF == 3 {
		goto b0
	}
	fG = m.G0
	l = fG - 16
	m.G0 = l
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cS)
	if fH != cS {
		goto W
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fI
	fK = Fn4272(m)
	a = m.M
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cT)
	if cT == cU {
		goto b1
	}
	Fn4273(m, fK)
	a = m.M
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fJ
	fM = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fM == fL {
		goto W
	}
	Fn8563(m)
	a = m.M
W:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 0 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = bP
	a9 = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(a9) {
		goto b3
	}
	fN = Fn11390(m, a9)
	a = m.M
	ah = fN
b4:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW + -1
	eh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if cW != 1 {
		goto b5
	}
	Fn11391(m, ah)
	a = m.M
b5:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eh
	if bP == eh {
		goto b6
	}
b2:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cX)
	fO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cX
	fP = Fn4272(m)
	a = m.M
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fQ == 3 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	Fn11404(m, l1+28, l+8)
	a = m.M
b7:
	Fn4273(m, fP)
	a = m.M
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fO
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fS == fR {
		goto b8
	}
	Fn8563(m)
	a = m.M
b8:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fT != 1 {
		goto X
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fU != 0 {
		goto X
	}
	m.G0 = l + 16
	H = l1 + 24
b9:
	fX = *(*int32)(unsafe.Add(a, uint32(H)))
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if fY == 3 {
		cZ = 20514864
		goto ca
	}
	fZ = m.G0
	cY = 16
	I = fZ - cY
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	Fn8573(m, b+160, 20514824, 4603, 19580037, 19, I+4)
	a = m.M
	m.G0 = I + cY
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if f0 != 0 {
		goto be
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cZ = f1
ca:
	bb = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if bb == aD {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb+172)))
	if bc != 0 {
		goto cb
	}
	bd = bb
cc:
	if bd != aD {
		goto cd
	}
	bg = 1
Y:
	if bg != 0 {
		goto P
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if f3 == 3 {
		c6 = 20514864
		goto ce
	}
	f4 = m.G0
	c5 = 16
	J = f4 - c5
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	Fn8573(m, b+160, 20514824, 4603, 19580037, 19, J+4)
	a = m.M
	m.G0 = J + c5
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if f5 != 0 {
		goto bd
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c6 = f6
ce:
	aE = *(*int32)(unsafe.Add(a, uint32(c6)))
	ai = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ai + 1
	if ai == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, aE)
	a = m.M
m:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	f8 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if f8 == 3 {
		c8 = 20513536
		goto cf
	}
	f9 = m.G0
	c7 = 16
	K = f9 - c7
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	Fn8573(m, b+160, 20513496, 4604, 19580001, 18, K+4)
	a = m.M
	m.G0 = K + c7
	ga = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ga != 0 {
		goto bc
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c8 = gb
cf:
	bh = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if bh == aF {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh+172)))
	if bi != 0 {
		goto cg
	}
	bj = bh
ch:
	if bj != aF {
		goto ci
	}
	bm = 1
Z:
	if bm != 0 {
		goto L
	}
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if gd == 3 {
		df = 20513536
		goto cj
	}
	ge = m.G0
	de = 16
	L = ge - de
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	Fn8573(m, b+160, 20513496, 4604, 19580001, 18, L+4)
	a = m.M
	m.G0 = L + de
	gf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gf != 0 {
		goto bb
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	df = gg
cj:
	aG = *(*int32)(unsafe.Add(a, uint32(df)))
	aj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aj + 1
	if aj == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aj
	if aj != 0 {
		goto n
	}
	Fn2144(m, aG)
	a = m.M
n:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gh == 3 {
		goto bD
	}
	gi = m.G0
	n = gi - 16
	m.G0 = n
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dg)
	if gj != dg {
		goto aa
	}
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = gk
	gm = Fn4272(m)
	a = m.M
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(dh)
	if dh == di {
		goto ck
	}
	Fn4273(m, gm)
	a = m.M
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gl
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gp == gn {
		goto aa
	}
	Fn8563(m)
	a = m.M
aa:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bQ == 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = bQ
	bn = *(*int32)(unsafe.Add(a, _consts[92]))
	if 2 < uint32(bn) {
		goto cm
	}
	gq = Fn11390(m, bn)
	a = m.M
	ak = gq
cn:
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk + -1
	ei = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if dk != 1 {
		goto co
	}
	Fn11391(m, ak)
	a = m.M
co:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ei
	if bQ == ei {
		goto cp
	}
cl:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dl)
	gr = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dl
	gs = Fn4272(m)
	a = m.M
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gt == 3 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	Fn11404(m, l1+28, n+8)
	a = m.M
cq:
	Fn4273(m, gs)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gr
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gv == gu {
		goto cr
	}
	Fn8563(m)
	a = m.M
cr:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gw != 1 {
		goto ab
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gx != 0 {
		goto ab
	}
	m.G0 = n + 16
	bx = l1 + 24
	goto N
aA:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e6 != 1 {
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e7 != 0 {
		goto G
	}
	cm = l1 + 24
	goto aJ
w:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn11405(m, k, k+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10203(m, k+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ac
aD:
	a4 = a3 + -8
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cj + 1
	if cj <= -1 {
		goto ac
	}
	ad = a4
	goto aE
d:
	aC = u
	goto j
aL:
	cx = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cx+87))))
	if ff&64 != 0 {
		goto cs
	}
	ag = r
ct:
	fg = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+84)))
	if -1 < fh {
		goto f
	}
	if -1 < co {
		goto f
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ag+84)))
	if fi&1073741824 == 0 {
		goto f
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if fj&64 == 0 {
		goto f
	}
	fk = Fn2627(m, ag, d)
	a = m.M
	aC = fk
	goto j
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cu < 1 {
		u = a6
		goto d
	}
	a8 = d + 16
	cv = cu
cu:
	fd = *(*int32)(unsafe.Add(a, uint32(a8)))
	fe = Fn4118(m, r, fd)
	a = m.M
	if fe != 0 {
		goto cv
	}
	cw = cv + -1
	if cw == 0 {
		u = a6
		goto d
	}
	a8 = a8 + 4
	cv = cw
	goto cu
cv:
	aC = 1
	goto j
f:
	u = base.B2i32(ag == d)
	goto d
cs:
	ag = cx
	goto ct
ad:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8602(m, B+16, 19579989, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fr != 1 {
		goto ad
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fs != 0 {
		goto ad
	}
	cE = l1 + 24
	goto aS
ae:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8602(m, E+16, 19580019, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fB != 1 {
		goto ae
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fC != 0 {
		goto ae
	}
	cM = l1 + 24
	goto aZ
b0:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fV != 1 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fW != 0 {
		goto F
	}
	H = l1 + 24
	goto b9
X:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn11405(m, l, l+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn10203(m, l+8, 17063712, 20103702, 20103736)
	a = m.M
	goto af
b3:
	ba = a9 + -8
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cV + 1
	if cV <= -1 {
		goto af
	}
	ah = ba
	goto b4
o:
	bg = bf
	goto Y
cb:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if c2 < 1 {
		bf = c1
		goto o
	}
	be = bc + 16
	c3 = c2
cw:
	f2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if f2 == aD {
		goto cx
	}
	c4 = c3 + -1
	if c4 == 0 {
		bf = c1
		goto o
	}
	be = be + 4
	c3 = c4
	goto cw
cy:
	bf = base.B2i32(aD == 20217688)
	goto o
cd:
	c0 = *(*int32)(unsafe.Add(a, uint32(bd+128)))
	if c0 != 0 {
		bd = c0
		goto cc
	}
	goto cy
cx:
	bg = 1
	goto Y
p:
	bm = bl
	goto Z
cg:
	da = 0
	db = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	if db < 1 {
		bl = da
		goto p
	}
	bk = bi + 16
	dc = db
cz:
	gc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gc == aF {
		goto cA
	}
	dd = dc + -1
	if dd == 0 {
		bl = da
		goto p
	}
	bk = bk + 4
	dc = dd
	goto cz
cB:
	bl = base.B2i32(aF == 20217688)
	goto p
ci:
	c9 = *(*int32)(unsafe.Add(a, uint32(bj+128)))
	if c9 != 0 {
		bj = c9
		goto ch
	}
	goto cB
cA:
	bm = 1
	goto Z
ab:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ag
cm:
	bo = bn + -8
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj + 1
	if dj <= -1 {
		goto ag
	}
	ak = bo
	goto cn
bM:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gO != 1 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gP != 0 {
		goto E
	}
	ds = l1 + 24
	goto bV
V:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn11405(m, o, o+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn10203(m, o+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ah
bP:
	bq = bp + -8
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	if dp <= -1 {
		goto ah
	}
	al = bq
	goto bQ
bY:
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn8566(m, dt)
	a = m.M
	goto bZ
bH:
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h2
	g0 = Fn10264(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 2147483707
	am = b + 160
	e = Fn12722(m, 72)
	a = m.M
	if e == 0 {
		goto cC
	}
	if l3 == 0 {
		bt = 1
		goto ai
	}
	aK = Fn12722(m, l3)
	a = m.M
	if aK == 0 {
		goto cD
	}
	if l3 == 0 {
		bt = aK
		goto ai
	}
	base.MemoryCopy(m, aK, l2, l3)
	bt = aK
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dx
	h3 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(am)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = h7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
bK:
	Fn8570(m, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn8566(m, du)
	a = m.M
	goto bL
cD:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bD = bC
	goto O
bx:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if dH < 1 {
		bC = dG
		goto q
	}
	bB = bz + 16
	dI = dH
cE:
	hc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if hc == aP {
		goto cF
	}
	dJ = dI + -1
	if dJ == 0 {
		bC = dG
		goto q
	}
	bB = bB + 4
	dI = dJ
	goto cE
cG:
	bC = base.B2i32(aP == 20217688)
	goto q
bz:
	dF = *(*int32)(unsafe.Add(a, uint32(bA+128)))
	if dF != 0 {
		bA = dF
		goto by
	}
	goto cG
cF:
	bD = 1
	goto O
bB:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = dM
	dN = 0
	goto bC
bv:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	hl = *(*int32)(unsafe.Add(a, uint32(aS)+40))
	aT = R * 56
	dP = 8
	hm = m.G0
	aq = hm - 16
	m.G0 = aq
	if uint32(dP) <= uint32(aT) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	hn = Fn12730(m, aq+12, dP, aT)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if hn != 0 {
		goto cI
	}
	dQ = ho
cJ:
	ar = dQ
cK:
	m.G0 = aq + 16
	if ar == 0 {
		goto a5
	}
	as = 0
	dR = R
cL:
	if R*56 == as {
		bF = ar
		goto K
	}
	Fn9659(m, b+160, hl+as)
	a = m.M
	z = ar + as
	ir = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(z))) = ix
	dS = dR + -1
	if dS != 0 {
		as = as + 56
		dR = dS
		goto cL
	}
	bF = ar
	goto K
cH:
	hp = Fn12722(m, aT)
	a = m.M
	ar = hp
	goto cK
cI:
	dQ = 0
	goto cJ
cM:
	Fn8633(m, 8, dU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dU = at * 72
	bI = Fn12722(m, dU)
	a = m.M
	if bI == 0 {
		goto cM
	}
	dV = 56
	dW = at * dV
	hv = base.I32_div_u_s(dW+-56, dV)
	au = s + 8
	h = bI
	p = bH
cN:
	iy = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(au))) = iC
	dX = 40
	hw = *(*int32)(unsafe.Add(a, uint32(p+dX)))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = hw
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	iD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(h+48))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(h+dX))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = iI
	hx = *(*int32)(unsafe.Add(a, uint32(p+52)))
	*(*int32)(unsafe.Add(a, uint32(h+64))) = hx
	dY = 56
	iJ = *(*int64)(unsafe.Add(a, uint32(p+44)))
	*(*int64)(unsafe.Add(a, uint32(h+dY))) = iJ
	dZ = p + dY
	if dZ != bH+dW {
		h = h + 72
		p = dZ
		goto cN
	}
	d0 = hv + 1
	d1 = bI
	goto br
bt:
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d3 {
		goto k
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d4
	if d4 != 0 {
		goto k
	}
	Fn2144(m, aV)
	a = m.M
	goto k
bk:
	Fn8616(m, b+88)
	a = m.M
	d6 = 1
	goto bl
bm:
	iO = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iR
	hC = Fn10264(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 2147483706
	aw = b + 160
	i = Fn12722(m, 72)
	a = m.M
	if i == 0 {
		goto cO
	}
	if l3 == 0 {
		bL = 1
		goto aj
	}
	aW = Fn12722(m, l3)
	a = m.M
	if aW == 0 {
		goto cP
	}
	if l3 == 0 {
		bL = aW
		goto aj
	}
	base.MemoryCopy(m, aW, l2, l3)
	bL = aW
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = -1
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d9
	iS = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(aw)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = iW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto a
	}
	Fn2144(m, A)
	a = m.M
	goto a
cP:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(hL < hM) {
		Fn8601(m, Y)
		a = m.M
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ed {
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ee
	if ee != 0 {
		goto a
	}
	Fn2144(m, Y)
	a = m.M
	goto a
}
func Fn10776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, cZ, b, Y, ay, ba, bb, c0, az, aA, aB, bc, O, bd, n, c1 int32
	var be, Z, k, aa, l, H, P, c2, c3, s, bf, bg, bh, o, bi, c4 int32
	var c, bj, ab, c5, c6, c7, c8, ac, c9, bk, da, p, bl, db, d, bm int32
	var ad, dc, dd, de, df, ae, dg, bn, bo, bp, dh, di, dj, dk, dl, bq int32
	var aC, Q, af, aD, R, ag, S, I, dm, t, br, bs, aE, bt, aF, dn int32
	var do, y, aG, bu, dp, bv, aH, bw, dq, dr, ds, dt, du, aI, bx, J int32
	var dv, dw, ah, dx, z, aJ, by, dy, bz, aK, dz, dA, dB, dC, dD, aL int32
	var i, bA, bB, bC, bD, bE, aM, f, bF, ai, bG, bH, j, bI, q, A int32
	var aN, bJ, dE, bK, bL, dF, dG, dH, aO, dI, dJ, B, aP, bM, dK, bN int32
	var aQ, bO, dL, dM, dN, dO, dP, dQ, bP, T, dR, aj, dS, C, aR, bQ int32
	var aS, bR, dT, bS, aT, aU, dU, dV, dW, dX, dY, dZ, aV, aW, bT, bU int32
	var aX, aY, bV, d0, d1, bW, bX, aZ, d2, D, a0, bY, d3, bZ, a1, d4 int32
	var d5, d6, d7, d8, a2, U, b0, ak, b1, b2, b3, a3, b4, al, am, an int32
	var b5, b6, b7, b8, ao, b9, ca, cb, cc, u, g, v, ap, w, d9, ea int32
	var cd, ce, E, K, L, N, cf, cg, r, ch, eb, e, ci, aq, ec, ed int32
	var ee, ef, ar, eg, eh, as, ei, cj, ck, cl, cm, a4, at, ej, ek, cn int32
	var co, cp, el, em, a5, cq, cr, cs, F, ct, en, eo, au, ep, eq, cu int32
	var cv, cw, er, cx, cy, av, es, et, eu, ev, ew, a6, ex, h, cz, cA int32
	var x, V, ey, ez, cB, cC, a7, cD, cE, cF, G, cG, eA, eB, aw, eC int32
	var eD, cH, cI, cJ, eE, cK, cL, cM, a8, ax, eF, eG, cN, cO, cP, eH int32
	var cQ, cR, cS, W int32
	var X, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, ff, fg, fh, fi, fj, cT, cU, cV, cW, cX, cY, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	_, _ = dv, es
	a9 = 0
	cZ = m.G0
	b = cZ - 256
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ay != 0 {
		goto E
	}
	az = 4
	aA = 0
F:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	if aA == aB {
		cg = a9
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	O = b + 192
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	be = c1 & 1
	Z = b + 240
	k = 0
	aa = az
	l = bc
	X = 0
	H = 8
	P = a9
G:
	if be == 0 {
		goto H
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c3 <= c2 {
		goto I
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bf + 1
J:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+60))
	o = b + 24
	bi = 0
	c4 = m.G0
	c = c4 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	bj = Fn597(m, l2, c+8)
	a = m.M
	if bj < bi {
		goto K
	}
	if bj != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
n:
	m.G0 = c + 96
	bk = 1
	da = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch da {
	case 0:
		bH = bg
		j = s
		bI = bh
		q = bk
		goto o
	default:
		bC = s
		bD = bk
	case 2:
		goto M
	}
N:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fi
	bE = 72
	Fn10400(m, b+112|4, b+bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = Fn12723(m, bE)
	a = m.M
	if f == 0 {
		goto O
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bF {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF + 1
P:
	ai = Fn12723(m, 48)
	a = m.M
	if ai == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	fj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fj
	cT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cX
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = X & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bG
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	x = bC
	V = bD
c:
	if V != 1 {
		goto b
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[23]))
	if ey < ez {
		goto R
	}
	Fn8601(m, x)
	a = m.M
b:
	a7 = b + 12
	cD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cE == 0 {
		goto S
	}
	cF = cE
	G = cD
T:
	Fn9357(m, G+16)
	a = m.M
	cG = G + 56
	eA = *(*int32)(unsafe.Add(a, uint32(cG)))
	if eA == -1 {
		goto U
	}
	Fn9358(m, cG)
	a = m.M
U:
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if eB != -1 {
		goto V
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G+4)))
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[23]))
	if eC < eD {
		goto W
	}
	Fn8601(m, aw)
	a = m.M
d:
	cJ = cF + -1
	if cJ != 0 {
		cF = cJ
		G = G + 72
		goto T
	}
S:
	eE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eE == 0 {
		goto X
	}
	Fn12725(m, cD)
	a = m.M
X:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cL == 0 {
		goto Y
	}
	cM = cL
	a8 = cK
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(a8)))
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[23]))
	if eF < eG {
		goto aa
	}
	Fn8601(m, ax)
	a = m.M
i:
	cP = cM + -1
	if cP != 0 {
		cM = cP
		a8 = a8 + 4
		goto Z
	}
Y:
	eH = *(*int32)(unsafe.Add(a, uint32(b)))
	if eH != 0 {
		Fn12726(m, cK)
		a = m.M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cQ {
		W = b
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cR
	if cR != 0 {
		W = b
		goto e
	}
	cS = b
ab:
	Fn2144(m, l2)
	a = m.M
	W = cS
e:
	m.G0 = W + 256
	return
ac:
	Fn8816(m, b+184)
	a = m.M
	av = Fn12723(m, 10)
	a = m.M
	if av == 0 {
		goto ad
	}
	es = 0
	et = int32(*(*uint16)(unsafe.Add(a, _consts[120])))
	*(*uint16)(unsafe.Add(a, uint32(av)+8)) = uint16(et)
	fz = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(av))) = fz
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto ae
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cz {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cz + 1
af:
	cA = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cA
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ex
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = eu
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ev
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ag:
	Fn8571(m, 4, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ba = ay << 2
	bb = Fn12723(m, ba)
	a = m.M
	if bb == 0 {
		goto ag
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	az = bb
	aA = c0
	goto F
m:
	r = b + 184
	ch = 0
	eb = m.G0
	e = eb - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ch
	ci = Fn597(m, l2, e+8)
	a = m.M
	if ci < ch {
		goto ah
	}
	if ci != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
p:
	m.G0 = e + 96
	eh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if eh != 2 {
		goto ac
	}
	as = l0 + 4
	if cg == 0 {
		goto aj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ei
	fx = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(as))) = fx
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cl == cj {
		goto ak
	}
	cm = cl
	a4 = ck
al:
	at = *(*int32)(unsafe.Add(a, uint32(a4)))
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[23]))
	if ej < ek {
		goto am
	}
	Fn8601(m, at)
	a = m.M
j:
	cp = cm + -1
	if cp != 0 {
		cm = cp
		a4 = a4 + 4
		goto al
	}
ak:
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	if el != 0 {
		Fn12726(m, ck)
		a = m.M
	}
an:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cx {
		W = b
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy
	if cy != 0 {
		W = b
		goto e
	}
	cS = b
	goto ab
ao:
	cg = E
	goto m
a:
	cf = l + 72
	if cf != bc+aA*72 {
		k = E
		aa = K
		l = cf
		X = X + 1
		H = L
		P = N
		goto G
	}
	goto ao
f:
	if ap != 1 {
		E = u
		K = g
		L = v
		N = w
		goto a
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[23]))
	if d9 < ea {
		goto ap
	}
	Fn8601(m, g)
	a = m.M
	E = u
	K = g
	L = v
	N = w
	goto a
aq:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aN = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bJ {
		bK = aN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bJ + 1
	dE = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bK = dE
au:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bK
	dF = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Fn10267(m, b+72, dF+8, b+68, n)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch dG + 1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	ao = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bL
	if ao == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	if ca != 0 {
		goto k
	}
	Fn2144(m, ao)
	a = m.M
k:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		x = j
		V = q
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		x = j
		V = q
		goto c
	}
	Fn2144(m, A)
	a = m.M
	x = j
	V = q
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = b + 184
	I = b + 112
	dm = m.G0
	t = dm - 32
	m.G0 = t
	br = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if 2 < br {
		goto ax
	}
	bs = 44
ay:
	switch bs {
	default:
	case 2, 12:
		goto az
	case 52:
		goto aA
	case 58, 59:
		goto aB
	case 61:
		goto aC
	}
	Fn10753(m, S, I)
	a = m.M
g:
	m.G0 = t + 32
	aE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bt == -1 {
		goto aD
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt
	x = Q
	V = R
	goto c
M:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[23]))
	if dk <= dj {
		goto at
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bq + 1
aE:
	aC = bg
	Q = s
	af = dl
	aD = bh
	R = 1
	ag = s
	goto q
H:
	p = b + 24
	bl = 0
	db = m.G0
	d = db - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	bm = Fn597(m, l2, d+8)
	a = m.M
	if bm < bl {
		goto aF
	}
	if bm != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
r:
	m.G0 = d + 96
	bn = 2
	bo = base.I32_wrap_i64(int64(uint64(X) >> 32))
	bp = base.I32_wrap_i64(X)
	dh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch dh {
	case 0:
		bH = bo
		j = aa
		bI = bp
		q = bn
		goto o
	default:
		bC = aa
		bD = bn
		goto N
	case 2:
		goto aH
	}
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ac = c + 56
	eI = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = eP
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = c9
	goto n
aI:
	Fn8566(m, c+56)
	a = m.M
	goto s
aJ:
	Fn8565(m, c+56, ab)
	a = m.M
	goto s
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto n
K:
	ab = Fn4125(m)
	a = m.M
	if ab == 0 {
		goto aI
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c6 == 2 {
		goto aK
	}
	Fn8564(m, c+95)
	a = m.M
aK:
	c7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c5 != c7 {
		goto aJ
	}
	Fn8570(m, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	ae = d + 56
	eQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = eX
	dg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = dg
	goto r
aL:
	Fn8566(m, d+56)
	a = m.M
	goto t
aM:
	Fn8565(m, d+56, ad)
	a = m.M
	goto t
aG:
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto r
aF:
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		goto aL
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dd = *(*int32)(unsafe.Add(a, _consts[24]))
	if dd == 2 {
		goto aN
	}
	Fn8564(m, d+95)
	a = m.M
aN:
	de = *(*int32)(unsafe.Add(a, _consts[25]))
	if dc != de {
		goto aM
	}
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	di = *(*int32)(unsafe.Add(a, uint32(l)+68))
	aC = bo
	Q = aa
	af = di
	aD = bp
	R = 2
	ag = P
	goto q
aC:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	eY = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = t + 31
	Fn10752(m, S, af+12, t)
	a = m.M
	goto g
aB:
	Fn10750(m, S, I)
	a = m.M
	goto g
aA:
	Fn10751(m, S, af+12, I, n)
	a = m.M
	goto g
az:
	Fn10750(m, S, I)
	a = m.M
	goto g
ax:
	bs = br + -3
	goto ay
aD:
	if aE == 0 {
		goto aO
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != dn {
		goto u
	}
	do = m.G0
	y = do - 16
	m.G0 = y
	aG = 4
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = bu << 1
	if uint32(aG) < uint32(bv) {
		goto aP
	}
	aH = aG
aQ:
	bw = 4
	Fn11412(m, y+aG, bu, dp, aH, bw, bw)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dq != 1 {
		goto aR
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, dr, ds)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	aI = *(*int32)(unsafe.Add(a, uint32(bd)))
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bx + 1
aS:
	J = Fn12723(m, 48)
	a = m.M
	if J == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(J))) = R
	dv = 0
	e4 = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(O))) = e4
	e5 = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = e8
	dw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != dw {
		aL = H
		goto v
	}
	ah = b + 12
	dx = m.G0
	z = dx - 16
	m.G0 = z
	aJ = 4
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	dy = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bz = by << 1
	if uint32(aJ) < uint32(bz) {
		goto aT
	}
	aK = aJ
aU:
	Fn8635(m, z+aJ, by, dy, aK, 8, 72)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dz != 1 {
		goto aV
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, dA, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(du+aF<<2))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF + 1
	u = k
	g = Q
	v = H
	ap = R
	w = ag
	goto f
aP:
	aH = bv
	goto aQ
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	m.G0 = y + 16
	goto u
v:
	i = aL + k*72
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+200))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+192))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = bA
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fe
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fd
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = fc
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fb
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = fa
	bB = k + bA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	E = bB
	K = Q
	L = aL
	N = ag
	goto a
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = dD
	goto v
aT:
	aK = bz
	goto aU
aV:
	dC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = dC
	m.G0 = z + 16
	goto aW
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bL
	if an == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b6
	if b6 != 0 {
		goto l
	}
	Fn2144(m, an)
	a = m.M
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		u = al
		g = j
		v = am
		ap = q
		w = P
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		u = al
		g = j
		v = am
		ap = q
		w = P
		goto f
	}
	Fn2144(m, A)
	a = m.M
	u = al
	g = j
	v = am
	ap = q
	w = P
	goto f
aw:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(T) <= uint32(dR-k) {
		goto aX
	}
	aj = b + 12
	dS = m.G0
	C = dS - 16
	m.G0 = C
	aR = T + k
	if uint32(T) <= uint32(aR) {
		goto aY
	}
	bQ = 0
	Fn8633(m, bQ, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO != dI {
		goto x
	}
	dJ = m.G0
	B = dJ - 16
	m.G0 = B
	aP = 4
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = bM << 1
	if uint32(aP) < uint32(bN) {
		goto aZ
	}
	aQ = aP
a0:
	bO = 4
	Fn11412(m, B+aP, bM, dK, aQ, bO, bO)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dL != 1 {
		goto a1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, dM, dN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dP+aO<<2))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO + 1
	al = k
	am = H
	goto w
aZ:
	aQ = bN
	goto a0
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	m.G0 = B + 16
	goto x
y:
	if dQ != 0 {
		Fn12726(m, bP)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	al = a3
	am = b4
	goto w
z:
	bT = 72
	cY = base.I64_extend_i32_u(bH)<<32 | base.I64_extend_i32_u(bI)
	bU = aV
	aX = bP
	aY = aW + aV*bT
	bV = T * bT
a2:
	base.MemoryCopy(m, b+184, aX, int32(72))
	if be == 0 {
		goto A
	}
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d1 <= d0 {
		goto ar
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bW + 1
A:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bX == -1 {
		goto a3
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aZ != bX {
		goto B
	}
	d2 = m.G0
	D = d2 - 16
	m.G0 = D
	a0 = 4
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bZ = bY << 1
	if uint32(a0) < uint32(bZ) {
		goto a4
	}
	a1 = a0
a5:
	Fn8635(m, D+a0, bY, d3, a1, 8, 16)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if d4 != 1 {
		goto a6
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if T == 0 {
		a3 = k
		b4 = H
		goto y
	}
	aV = k
	aW = H
	goto z
a7:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = dZ
	aW = dY
	goto z
aY:
	aS = 4
	bR = *(*int32)(unsafe.Add(a, uint32(aj)))
	dT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bS = bR << 1
	if uint32(aR) < uint32(bS) {
		goto a8
	}
	aT = aR
a9:
	if uint32(aT) < uint32(aS) {
		goto ba
	}
	aU = aT
bb:
	Fn8635(m, C+aS, bR, dT, aU, 8, 72)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if dU != 1 {
		goto bc
	}
	dV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8633(m, dV, dW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aT = bS
	goto a9
ba:
	aU = aS
	goto bb
bc:
	dX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dX
	m.G0 = C + 16
	goto a7
bd:
	a3 = b2
	b4 = aW
	goto y
C:
	ak = 72
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = b + 112
	base.MemoryCopy(m, b1, b+184, ak)
	base.MemoryCopy(m, aY, b1, ak)
	b2 = bU + 1
	b3 = bV + -72
	if b3 != 0 {
		bU = b2
		aX = aX + ak
		aY = aY + ak
		bV = b3
		goto a2
	}
	goto bd
a3:
	U = Fn12723(m, 48)
	a = m.M
	if U == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 3
	b0 = 1
	goto C
B:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	a2 = d8 + aZ<<4
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(a2))) = q
	b0 = aZ + 1
	goto C
a4:
	a1 = bZ
	goto a5
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = d7
	m.G0 = D + 16
	goto B
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		E = u
		K = g
		L = v
		N = w
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		E = u
		K = g
		L = v
		N = w
		goto a
	}
	Fn2144(m, g)
	a = m.M
	E = u
	K = g
	L = v
	N = w
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	ar = e + 56
	fp = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = fw
	eg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = eg
	goto p
be:
	Fn8566(m, e+56)
	a = m.M
	goto D
bf:
	Fn8565(m, e+56, aq)
	a = m.M
	goto D
ai:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto p
ah:
	aq = Fn4125(m)
	a = m.M
	if aq == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ed = *(*int32)(unsafe.Add(a, _consts[24]))
	if ed == 2 {
		goto bg
	}
	Fn8564(m, e+95)
	a = m.M
bg:
	ee = *(*int32)(unsafe.Add(a, _consts[25]))
	if ec != ee {
		goto bf
	}
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	em = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = em
	fy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(as))) = fy
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a5 = b + 12
	cq = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cr == 0 {
		goto bh
	}
	cs = cr
	F = cq
bi:
	Fn9357(m, F+16)
	a = m.M
	ct = F + 56
	en = *(*int32)(unsafe.Add(a, uint32(ct)))
	if en == -1 {
		goto bj
	}
	Fn9358(m, ct)
	a = m.M
bj:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if eo != -1 {
		goto bk
	}
	au = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[23]))
	if ep < eq {
		goto bl
	}
	Fn8601(m, au)
	a = m.M
h:
	cw = cs + -1
	if cw != 0 {
		cs = cw
		F = F + 72
		goto bi
	}
bh:
	er = *(*int32)(unsafe.Add(a, uint32(a5)))
	if er == 0 {
		goto bm
	}
	Fn12725(m, cq)
	a = m.M
bm:
	goto an
am:
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = co
	if co != 0 {
		goto j
	}
	Fn2144(m, at)
	a = m.M
	goto j
bk:
	Fn9645(m, F)
	a = m.M
	goto h
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cu {
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cv
	if cv != 0 {
		goto h
	}
	Fn2144(m, au)
	a = m.M
	goto h
ae:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
	goto b
V:
	Fn9645(m, G)
	a = m.M
	goto d
W:
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto d
	}
	Fn2144(m, aw)
	a = m.M
	goto d
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cN {
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cO
	if cO != 0 {
		goto i
	}
	Fn2144(m, ax)
	a = m.M
	goto i
}
func Fn10778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cN, b, aR, aS, aT, aU, aV, cO, cP, aW, n, c, I, cQ, aX, J int32
	var aq, x, cR, aY, aZ, ar, cS, a0, K, cT, r, as, a1, cU, a2, at int32
	var cV, cW, cX, cY, cZ, k, a3, a4, au, a5, c0, a6, y, c1, c2, c3 int32
	var a7, c4, c5, c6, H, a8, c7, a9, c8, ba, c9, bb, da, bc, db, bd int32
	var dc, be, dd, bf, de, bg, av, l, df, bh, z, i, dg, bi, dh, L int32
	var bj, bk, bl, bm, di, bn, aw, dj, dk, bo, N, dl, dm, dn, do, A int32
	var bp, bq, dp, dq, dr, ds, O, br, dt, bs, e, du, B, P, bt, Q int32
	var dv, bu, bv, R, bw, ax, bx, s, S, ay, az, by, bz, bA, bB, bC int32
	var dw, bD, T, bE, bF, dx, dy, dz, bG, bH, bI, U, dA, bJ, bK, bL int32
	var V, g, bM, bN, dB, p, W, X, bO, aA, dC, Y, C, aB, dD, dE int32
	var t, aC, bP, dF, bQ, aD, dG, dH, dI, dJ, aE, dK, bR, aF, Z, bS int32
	var aG, dL, u, bT, bU, dM, dN, aa, dO, dP, bV, bW, bX, dQ, dR, d int32
	var bY, dS, bZ, dT, j, b0, aH, dU, dV, dW, b1, b2, dX, ab, dY, dZ int32
	var b3, ac, d0, d1, d2, d3, D, b4, b5, d4, d5, d6, d7, ad, b6, d8 int32
	var b7, f, d9, b8, ae, ea, b9, ca, cb, af, h, cc, cd, eb, q, ag int32
	var ah, ce, aI, ec, ai, E, aJ, ed, ee, v, aK, cf, ef, cg, aL, eg int32
	var eh, ei, ej, aM, ek, ch, aN, aj, ci, aO, el, w, cj, ck, em, en int32
	var ak, eo, ep, cl, cm, cn, eq, er, es, et, co, cp, F, al, cq, cr int32
	var cs, o, ct, eu, ev, cu, ew, ex, ey, ez, eA, cv, cw, cx, cy, aP int32
	var cz, eB, cA, eC, eD, am, eE, aQ, an, eF, eG, eH, eI, eJ, cB, cC int32
	var ao, eK, eL, eM, cD, cE, G, ap, cF, cG, cH, eN, cI, cJ, cK, cL int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, cM, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	cN = m.G0
	b = cN - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR != -2 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9641(m, b+144, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aV == -1 {
		n = aS
		c = aT
		I = aU
		goto p
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eQ
	cO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
a:
	cI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < cI {
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = cJ
	if cJ != 0 {
		goto c
	}
	Fn2144(m, l4)
	a = m.M
c:
	m.G0 = b + 352
	return
d:
	cK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = cL
	if cL != 0 {
		goto c
	}
	Fn2144(m, l4)
	a = m.M
	goto c
K:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cQ {
	default:
	case 1:
		goto L
	case 2:
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX + 1
N:
	if c != 0 {
		goto O
	}
	aq = 1
q:
	x = Fn12723(m, 48)
	a = m.M
	if x == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	eR = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eU
	eV = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eV
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aZ
	if aZ != 0 {
		goto r
	}
	Fn2144(m, l4)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ar != cS {
		goto s
	}
	a0 = 16
	K = l1 + a0
	cT = m.G0
	r = cT - a0
	m.G0 = r
	as = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a2 = a1 << 1
	if uint32(as) < uint32(a2) {
		goto Q
	}
	at = as
R:
	Fn8635(m, r+as, a1, cU, at, 8, 72)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cV != 1 {
		goto S
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, cW, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = aW
	c = cP
	I = aW
	goto p
e:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY == 0 {
		goto T
	}
	Fn10267(m, b+16, bY, b+12, au)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch dS + 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	if d == 0 {
		goto a
	}
W:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[23]))
	if es < et {
		goto X
	}
	Fn8601(m, d)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	Z = b + 56
	bS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dL = base.I32_div_u_s(bS-aG, int32(72))
	if bS == aG {
		goto Y
	}
	u = aG
	bT = dL
Z:
	Fn9357(m, u+16)
	a = m.M
	bU = u + 56
	dM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dM == -1 {
		goto aa
	}
	Fn9358(m, bU)
	a = m.M
aa:
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if dN != -1 {
		goto ab
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[23]))
	if dO < dP {
		goto ac
	}
	Fn8601(m, aa)
	a = m.M
f:
	bX = bT + -1
	if bX != 0 {
		u = u + 72
		bT = bX
		goto Z
	}
Y:
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if dQ == 0 {
		goto ad
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn12725(m, dR)
	a = m.M
ad:
	d = 0
	goto e
ae:
	aF = g + 72
	goto h
af:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 == 0 {
		goto ah
	}
	Fn10267(m, b+16, a5, l3, au)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch c0 + 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
O:
	J = Fn12723(m, c)
	a = m.M
	if J == 0 {
		goto ag
	}
	if c == 0 {
		aq = J
		goto q
	}
	base.MemoryCopy(m, J, I, c)
	aq = J
	goto q
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = cZ + ar*72
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l4
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	eW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = e1
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ar + a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	goto c
Q:
	at = a2
	goto R
S:
	cY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cY
	m.G0 = r + 16
	goto s
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bJ = bI * 72
	bK = U + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	if bI == 0 {
		aF = U
		goto h
	}
	bL = b + 132
	V = l1 + 16
	g = U
	bM = bJ
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if bN == -2 {
		goto ae
	}
	ff = *(*int64)(unsafe.Add(a, uint32(g+60)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = ff
	dB = *(*int32)(unsafe.Add(a, uint32(g+68)))
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	fg = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	p = b + 72
	if c != 0 {
		goto al
	}
	X = 1
t:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if bO == -1 {
		goto am
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if aA != bO {
		goto an
	}
	Fn10260(m, b+128)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aA + 1
	dC = *(*int32)(unsafe.Add(a, uint32(p)+60))
	Y = dC + aA<<4
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
ao:
	base.MemoryCopy(m, b+144, p, int32(72))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aB != dD {
		goto u
	}
	dE = m.G0
	t = dE - 16
	m.G0 = t
	aC = 4
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bQ = bP << 1
	if uint32(aC) < uint32(bQ) {
		goto ap
	}
	aD = aC
aq:
	Fn8635(m, t+aC, bP, dF, aD, 8, 72)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dG != 1 {
		goto ar
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, dH, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if dg&16 != 0 {
		d = z
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
as:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if dh&2 == 0 {
		goto at
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+440)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		bn = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	aw = L
au:
	if aw != 0 {
		goto av
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = dk + 88
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj
	if N == 0 {
		goto aw
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dm = *(*int32)(unsafe.Add(a, _consts[24]))
	if dm == 2 {
		goto ax
	}
	dn = 0
	do = m.G0
	A = do - 16
	m.G0 = A
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dn
	bq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b + 351
	dp = *(*int32)(unsafe.Add(a, _consts[24]))
	if dp != 2 {
		goto ay
	}
	Fn4273(m, bq)
	a = m.M
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bp
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dr == dq {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = A + 16
ax:
	ds = *(*int32)(unsafe.Add(a, _consts[25]))
	if dl == ds {
		goto af
	}
	O = b + 312
	br = 0
	dt = m.G0
	bs = 48
	e = dt - bs
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(br)
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(du)
	Fn11411(m, e+36, e+47)
	a = m.M
	e2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = e5
	m.G0 = e + bs
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = b + 312
	e6 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fd
	dv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dv
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	if dy < dz {
		goto aA
	}
	Fn8601(m, z)
	a = m.M
	goto a
ah:
	if aR != -2 {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= a6 {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
	d = n
	goto e
aB:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if c1&255 == 0 {
		goto aC
	}
	if -1 < y {
		goto aD
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, c3, 16907809)
	a = m.M
	H = c2
j:
	if H != 0 {
		d = H
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if uint32(y+-2) < 62 {
		goto aE
	}
	a8 = Fn3049(m, n, y)
	a = m.M
	if a8 != 0 {
		bh = a8
		goto x
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if n != 0 {
		a7 = 0
		c4 = Fn3050(m, n, y, 1, a7, a7)
		a = m.M
		H = c4
		goto j
	}
	if y == 0 {
		H = 20275416
		goto j
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, c6, 16907861)
	a = m.M
	H = c5
	goto j
aF:
	d = bh
	goto e
aG:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto aF
aE:
	c7 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = c7
	if a9 != 0 {
		l = a9
		goto b
	}
	c8 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = c8
	if ba != 0 {
		l = ba
		goto b
	}
	c9 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = c9
	if bb != 0 {
		l = bb
		goto b
	}
	da = 0
	bc = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = da
	if bc != 0 {
		l = bc
		goto b
	}
	db = 0
	bd = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = db
	if bd != 0 {
		l = bd
		goto b
	}
	dc = 0
	be = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = dc
	if be != 0 {
		l = be
		goto b
	}
	dd = 0
	bf = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = dd
	if bf != 0 {
		l = bf
		goto b
	}
	de = 0
	bg = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = de
	if bg != 0 {
		l = bg
		goto b
	}
	av = Fn12722(m, 40)
	a = m.M
	if av == 0 {
		goto aG
	}
	Fn11346(m, av)
	a = m.M
	l = av
b:
	df = Fn11347(m, l, n, y, 0)
	a = m.M
	Fn11297(m, l)
	a = m.M
	bh = df
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+72)
	R = b + 220
	bw = 16963224
	ax = b + 144
	bx = 1
	if ax&bx == 0 {
		goto aH
	}
	s = int32(uint32(ax) >> 1)
	if s == 0 {
		ay = bx
		goto y
	}
	S = Fn12722(m, s)
	a = m.M
	if S == 0 {
		goto aI
	}
	if s == 0 {
		ay = S
		goto y
	}
	base.MemoryCopy(m, S, bw, s)
	ay = S
y:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(R))) = s
aJ:
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bz
	if bz != 0 {
		goto z
	}
	Fn2144(m, az)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto A
	}
	Fn2144(m, i)
	a = m.M
A:
	bC = 12
	dw = m.G0
	bD = dw - 16
	m.G0 = bD
	T = Fn12722(m, bC)
	a = m.M
	if T != 0 {
		goto aK
	}
	Fn8571(m, 4, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aw = bn
	goto au
at:
	bk = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bl = Fn12692(m, bk, 46)
	a = m.M
	if bl != 0 {
		goto aL
	}
	bm = bk
aM:
	di = Fn3052(m, bm)
	a = m.M
	bn = di
	goto v
aL:
	bm = bl + 1
	goto aM
aw:
	B = b + 312
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto aN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn11406(m, A+4)
	a = m.M
	goto w
aN:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+28)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bt)
	goto az
aI:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8591(m, R, bw, ax)
	a = m.M
	goto aJ
aO:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bF
	dx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dx
	fe = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(T))) = fe
	goto i
aK:
	m.G0 = bD + 16
	goto aO
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
aP:
	aF = bK
	goto h
aQ:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	W = Fn12722(m, c)
	a = m.M
	if W == 0 {
		goto aR
	}
	if c == 0 {
		X = W
		goto t
	}
	base.MemoryCopy(m, W, I, c)
	X = W
	goto t
am:
	C = Fn12722(m, 48)
	a = m.M
	if C == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = 3
	goto ao
u:
	aE = 72
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, dK+aB*aE, b+144, aE)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aB + 1
	bR = bM + -72
	if bR != 0 {
		g = g + aE
		bM = bR
		goto ak
	}
	goto aP
ap:
	aD = bQ
	goto aq
ar:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dJ
	m.G0 = t + 16
	goto u
ab:
	Fn9645(m, u)
	a = m.M
	goto f
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		goto f
	}
	Fn2144(m, aa)
	a = m.M
	goto f
k:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto B
	}
	Fn2144(m, d)
	a = m.M
B:
	if -1 < am {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f3
	eN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eN
	goto a
aT:
	G = b + 272
	ap = Fn12722(m, 8)
	a = m.M
	if ap != 0 {
		goto aU
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ao = b + 240
	fO = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fV
	eK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eK
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[23]))
	if eL < eM {
		goto aW
	}
	Fn8601(m, d)
	a = m.M
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[23]))
	if eI < eJ {
		goto aY
	}
	Fn8601(m, j)
	a = m.M
	goto d
l:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto C
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto C
	}
	Fn2144(m, j)
	a = m.M
C:
	if ab < 0 {
		goto aV
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ct == 20213584 {
		goto aZ
	}
	eu = Fn2627(m, ct, 20213584)
	a = m.M
	if eu == 0 {
		goto a0
	}
aZ:
	ev = Fn2470(m, o, d)
	a = m.M
	am = ev
D:
	if -1 < am {
		goto k
	}
	eE = m.G0
	aQ = eE - 16
	m.G0 = aQ
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		cM = 0
		goto a1
	}
	eF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eG = *(*int32)(unsafe.Add(a, _consts[24]))
	if eG == 2 {
		goto a2
	}
	Fn8564(m, aQ+15)
	a = m.M
a2:
	eH = *(*int32)(unsafe.Add(a, _consts[25]))
	if eF == eH {
		goto a3
	}
	Fn8565(m, b+152, an)
	a = m.M
	cM = 1
a1:
	*(*int64)(unsafe.Add(a, uint32(b+144))) = cM
	m.G0 = aQ + 16
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if fJ != 1 {
		goto aT
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fN
	goto k
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	F = b + 240
	al = Fn12722(m, 8)
	a = m.M
	if al != 0 {
		goto a5
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	b9 = b8 * 72
	ca = ae + b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	if b8 == 0 {
		aN = ae
		goto m
	}
	cb = b + 132
	af = l1 + 16
	h = ae
	cc = b9
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if cd == -2 {
		goto a7
	}
	fw = *(*int64)(unsafe.Add(a, uint32(h+60)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = fw
	eb = *(*int32)(unsafe.Add(a, uint32(h+68)))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	fx = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fD
	q = b + 72
	if c != 0 {
		goto a8
	}
	ah = 1
E:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if ce == -1 {
		goto a9
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if aI != ce {
		goto ba
	}
	Fn10260(m, b+128)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aI + 1
	ec = *(*int32)(unsafe.Add(a, uint32(q)+60))
	ai = ec + aI<<4
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
bb:
	base.MemoryCopy(m, b+144, q, int32(72))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ != ed {
		goto F
	}
	ee = m.G0
	v = ee - 16
	m.G0 = v
	aK = 4
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	ef = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cg = cf << 1
	if uint32(aK) < uint32(cg) {
		goto bc
	}
	aL = aK
bd:
	Fn8635(m, v+aK, cf, ef, aL, 8, 72)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eg != 1 {
		goto be
	}
	eh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, eh, ei)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if d == 0 {
		goto aX
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if dU&32 != 0 {
		goto bf
	}
	if aH == 20193232 {
		goto bg
	}
	dV = Fn2627(m, aH, 20193232)
	a = m.M
	if dV == 0 {
		goto bh
	}
bg:
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dW, 16792923)
	a = m.M
	ab = -1
G:
	if -1 < ab {
		goto l
	}
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = dZ + 88
	ac = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dY
	if ac == 0 {
		goto a4
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d1 == 2 {
		goto bi
	}
	d2 = 0
	d3 = m.G0
	D = d3 - 16
	m.G0 = D
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = d2
	b5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b + 351
	d4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d4 != 2 {
		goto bj
	}
	Fn4273(m, b5)
	a = m.M
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b4
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if d6 == d5 {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = D + 16
bi:
	d7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if d0 == d7 {
		goto K
	}
	ad = b + 240
	b6 = 0
	d8 = m.G0
	b7 = 48
	f = d8 - b7
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(b6)
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(d9)
	Fn11411(m, f+36, f+47)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ad))) = fv
	m.G0 = f + b7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	goto l
U:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = dT
	goto n
T:
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bZ {
		j = l4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bZ + 1
	j = l4
	goto n
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
bk:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b2 + 1
bl:
	dX = Fn1792(m, b0, d, j)
	a = m.M
	ab = dX
	goto G
bh:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ab = -1
	goto G
bj:
	Fn11406(m, D+4)
	a = m.M
	goto H
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aj = b + 56
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	el = base.I32_div_u_s(ci-aO, int32(72))
	if ci == aO {
		goto bm
	}
	w = aO
	cj = el
bn:
	Fn9357(m, w+16)
	a = m.M
	ck = w + 56
	em = *(*int32)(unsafe.Add(a, uint32(ck)))
	if em == -1 {
		goto bo
	}
	Fn9358(m, ck)
	a = m.M
bo:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if en != -1 {
		goto bp
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w+4)))
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[23]))
	if eo < ep {
		goto bq
	}
	Fn8601(m, ak)
	a = m.M
g:
	cn = cj + -1
	if cn != 0 {
		w = w + 72
		cj = cn
		goto bn
	}
bm:
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if eq == 0 {
		goto br
	}
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn12725(m, er)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	if d != 0 {
		goto W
	}
	goto a
a7:
	aN = h + 72
	goto m
bs:
	aN = ca
	goto m
bt:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	ag = Fn12722(m, c)
	a = m.M
	if ag == 0 {
		goto bu
	}
	if c == 0 {
		ah = ag
		goto E
	}
	base.MemoryCopy(m, ag, I, c)
	ah = ag
	goto E
a9:
	E = Fn12722(m, 48)
	a = m.M
	if E == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 3
	goto bb
F:
	aM = 72
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, ek+aJ*aM, b+144, aM)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aJ + 1
	ch = cc + -72
	if ch != 0 {
		h = h + aM
		cc = ch
		goto a6
	}
	goto bs
bc:
	aL = cg
	goto bd
be:
	ej = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ej
	m.G0 = v + 16
	goto F
bp:
	Fn9645(m, w)
	a = m.M
	goto g
bq:
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto g
	}
	Fn2144(m, ak)
	a = m.M
	goto g
X:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(al))) = 19765396
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cq)
	goto l
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cu == 20214160 {
		goto bv
	}
	ew = Fn2627(m, cu, 20214160)
	a = m.M
	if ew == 0 {
		goto I
	}
bv:
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if ex != 1 {
		goto I
	}
	ey = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ey != 20214160 {
		goto o
	}
	ez = Fn4225(m, o)
	a = m.M
	if ez != 0 {
		goto o
	}
	eA = Fn4225(m, d)
	a = m.M
	if eA == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+3836)))
	cx = cw + 4
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aP = o + -8
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP
	cz = o + -4
	eB = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy | eB&3
	cA = cv + 3824
	eC = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eC + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx))) = aP
o:
	eD = Fn2470(m, o, d)
	a = m.M
	am = eD
	goto D
I:
	Fn4147(m, 16960608, 3121)
	a = m.M
	am = -1
	goto D
a3:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
	goto d
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if cE != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19765396
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cF)
	goto k
aS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
}
func Fn11094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, cK, b, g, k, q, cL, w, z, cM, cN, cO, l, Z, p, bf int32
	var bg, aN, x, cP, bh, cQ, bi, cR, bj, cS, cT, cU, cV, cW, cX, bk int32
	var cY, cZ, h, j, aa, n, aj, c0, c1, A, bl, aO, bm, bn, bo, ak int32
	var U, c2, c3, c4, bp, c5, B, bq, c6, C, D, V, br, W, c7, bs int32
	var bt, bu, bv, bw, bx, P, aP, s, aQ, al, by, c8, c9, da, db, dc int32
	var dd, E, bz, de, F, am, an, df, c, bA, dg, G, ao, ap, dh, d int32
	var aq, di, aR, r, ar, ab, aS, dj, dk, bB, bC, dl, o, Q, t, bD int32
	var bE, as, aT, ac, aU, bF, aV, dm, aW, bG, bH, aX, aY, bI, bJ, ad int32
	var aZ, a0, a1, bK, a2, bL, bM, bN, bO, dn, H, at, au, av, aw, ax int32
	var ay, bP, R, S, do, bQ, bR, a3, bS, bT, dp, dq, ae, dr, ds, az int32
	var bU, af, bV, a4, dt, bW, du, aA, aB, bX, X, dv, bY, dw, ag, bZ int32
	var b0, b1, b2, dx, dy, dz, b3, b4, dA, I, b5, dB, J, b6, dC, b7 int32
	var dD, b8, K, b9, a5, a6, dE, L, ca, a7, dF, N, cb, a8, cc, a9 int32
	var cd, Y, y, aC, dG, e, dH, u, i, aD, aE, dI, f int32
	var ba, ah, bb, aF, ce, cf, cg, bc, aG, ch, ci, cj, ck, cl, cm, aH int64
	var cn, co, cp, aI, cq, cr, v, cs, ct, cu, cv, ai, bd, aJ, cw, cx int64
	var be, cy, cz, cA, T, O, cB, cC, cD, cE, aK, cF, cG, cH, aL, cI int64
	var cJ int64
	_ = c0
	aM = 0
	cK = m.G0
	b = cK - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cL = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19623549, 17)
	a = m.M
	if cL != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = w + 2
	ba = 32
	ah = base.I64_extend_i32_u(int32(4637)) << (uint(ba) % 64)
	bb = base.I64_extend_i32_u(b + 20)
	aF = ah | bb
	ce = base.I64_extend_i32_u(int32(4934)) << (uint(ba) % 64)
	cf = base.I64_extend_i32_u(b + 12)
	cg = ce | cf
	bc = base.I64_extend_i32_u(int32(4630)) << (uint(ba) % 64)
	aG = bc | bb
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	ch = bc
	p = 0
	bf = aM
	bg = aM
	aN = aM
u:
	if l != p {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4935))<<32 | base.I64_extend_i32_u(l0+324)
	x = 1
	cP = Fn8682(m, g, k, 17063575, b+24)
	a = m.M
	if cP != 0 {
		i = x
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(bh != 0))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4693))<<32 | bb
	cQ = Fn8682(m, g, k, 17063406, b+24)
	a = m.M
	if cQ != 0 {
		i = x
		goto a
	}
	bi = 24
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+bi)
	cR = Fn11097(m, g, k, 17063524, b+bi)
	a = m.M
	if cR != 0 {
		i = x
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	cS = Fn11097(m, g, k, 17063503, b+24)
	a = m.M
	if cS != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+300)
	cT = Fn11097(m, g, k, 17063444, b+24)
	a = m.M
	if cT != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+304)
	cU = Fn11097(m, g, k, 17063474, b+24)
	a = m.M
	if cU != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+40)
	cV = Fn11097(m, g, k, 17063422, b+24)
	a = m.M
	if cV != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4936))<<32 | base.I64_extend_i32_u(l0+44)
	cW = Fn11097(m, g, k, 17063350, b+24)
	a = m.M
	if cW != 0 {
		i = x
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bh != 0 {
		goto w
	}
	bk = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk + (bj+l)<<2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	cY = Fn11097(m, g, k, 17063543, b+24)
	a = m.M
	if cY != 0 {
		i = x
		goto a
	}
	cZ = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19775651, 2)
	a = m.M
	i = cZ
a:
	m.G0 = b + 48
	return i
y:
	aD = 0
	aE = 19621448
	dI = m.G0
	f = dI - 32
	m.G0 = f
	if uint32(V) < uint32(aD) {
		goto z
	}
	if uint32(V) < uint32(D) {
		goto A
	}
	aL = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aD) <= uint32(D) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aL | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 1
	goto a
C:
	Fn8672(m, 19631636, 43, 19623624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(y)
	dH = m.G0
	u = dH - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19622408
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 24
	cH = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cH)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cH)%64) | base.I64_extend_i32_u(u)
	Fn8594(m, 16780435, u+16, 19623608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aC = 19623640
	dG = m.G0
	e = dG - 32
	m.G0 = e
	if uint32(l) < uint32(y) {
		goto F
	}
	if uint32(l) < uint32(l) {
		goto G
	}
	aK = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(y) <= uint32(l) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = l - p
	j = cO + p<<2
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aa & 255
	aj = p + -1
	c0 = base.B2i32(uint32(Z) <= uint32(aj))
	if uint32(Z) <= uint32(aj) {
		ak = 0
		goto j
	}
	if n != 255 {
		goto I
	}
	if uint32(z) < uint32(h) {
		bm = z
		goto k
	}
	c1 = m.G0
	A = c1 - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	ci = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ci | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ci | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19769968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bk = cX
	goto x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc | cf
	aq = 1
	di = Fn8682(m, g, k, 19623566, b+24)
	a = m.M
	if di != 0 {
		i = aq
		goto a
	}
	aR = 0
	r = aR
	v = ch
	ar = aR
	ab = aR
g:
	switch aP {
	default:
	case 1:
		goto J
	case 2:
		goto K
	}
	if uint32(n) <= uint32(r) {
		goto h
	}
	aS = int32(uint32(r) >> 2)
	if uint32(s) <= uint32(aS) {
		bO = aS
		goto l
	}
	dj = *(*int32)(unsafe.Add(a, uint32(P+aS<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+24|r&3))))
	bB = al
	bC = dk
L:
	dl = *(*int32)(unsafe.Add(a, uint32(bB+r<<2)))
	o = r + 1
	Q = bC
	t = dl
M:
	if ab&1 != 0 {
		goto N
	}
	cs = base.I64_extend_i32_u(Q) & 255
	ct = base.I64_extend_i32_u(t)<<32 | cs
	ai = ct | cs<<8
	bd = ct
	as = Q
O:
	aT = 0
	switch aP {
	default:
	case 1:
		R = o
		T = ai
		O = ai
		S = aT
		goto e
	case 2:
		goto P
	}
	if uint32(n) <= uint32(o) {
		aX = o
		aJ = ai
		goto m
	}
	ac = o
	aU = al + o<<2
	bF = Q
Q:
	aV = int32(uint32(ac) >> 2)
	if uint32(s) <= uint32(aV) {
		bO = aV
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P+aV<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dm
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+24|ac&3))))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if t != bG {
		goto R
	}
	bH = ac + 1
	if n != bH {
		ac = bH
		aU = aU + 4
		bF = aW
		goto Q
	}
	aX = n
	aJ = base.I64_extend_i32_u(aW)&255<<8 + bd
m:
	R = aX
	T = aJ
	O = aJ
	S = aT
e:
	if O&-4294967296 == 4294967296 {
		r = R
		v = T
		ab = S
		goto g
	}
	if ar == 0 {
		goto S
	}
	do = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19774836, 2)
	a = m.M
	if do != 0 {
		i = aq
		goto a
	}
S:
	bQ = ar + 1
	bR = base.I32_wrap_i64(int64(uint64(O) >> 32))
	a3 = base.I32_wrap_i64(O)
	bS = 255
	bT = base.I32_wrap_i64(int64(uint64(O) >> 8))
	if a3&bS == bT&bS {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce | base.I64_extend_i32_u(b+19)
	dp = Fn8682(m, g, k, 16779201, b+24)
	a = m.M
	if dp != 0 {
		i = aq
		goto a
	}
	r = R
	v = T
	ar = bQ
	ab = S
	goto g
U:
	ao = 0
	ap = 19621432
	dh = m.G0
	d = dh - 32
	m.G0 = d
	if uint32(W) < uint32(ao) {
		goto V
	}
	if uint32(W) < uint32(n) {
		goto W
	}
	aI = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ao) <= uint32(n) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bA = 1
	dg = m.G0
	G = dg - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bA
	cp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cp | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cp | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19621384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	am = 0
	an = 19621368
	df = m.G0
	c = df - 32
	m.G0 = c
	if uint32(U) < uint32(am) {
		goto aa
	}
	if uint32(U) < uint32(w) {
		goto ab
	}
	aH = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(am) <= uint32(w) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bz = 1
	de = m.G0
	F = de - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bz
	cm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cm | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cm | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19621352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dd = m.G0
	E = dd - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aO
	cl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cl | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cl | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19769984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	switch aa&255 + -254 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	if 1 < uint32(h) {
		goto ah
	}
	bq = 1
	c6 = m.G0
	C = c6 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bq
	ck = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ck | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ck | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19621416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bn = *(*int32)(unsafe.Add(a, uint32(j+bm<<2)))
	if -1 < bn {
		goto ai
	}
	bo = 1
aj:
	ak = bo
	goto j
I:
	bl = 2
	aO = n + int32(uint32(n)>>(uint(bl)%32)) + base.B2i32(aa&3 != 0) + bl
	if uint32(h) <= uint32(aO) {
		goto ae
	}
	bm = aO
	goto k
ai:
	bo = bn
	goto aj
n:
	if p == 0 {
		goto ak
	}
	by = base.B2i32(p == cN) | base.B2i32(p == cM)
	if uint32(p) <= uint32(Z) {
		goto al
	}
	if by != 0 {
		goto am
	}
	c8 = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776218, 2)
	a = m.M
	if c8 == 0 {
		goto d
	}
	goto b
o:
	bx = bs
	P = bt
	aP = bu
	s = bv
	aQ = bg
	al = bw
	goto n
af:
	if uint32(h) <= 1 {
		goto Y
	}
	if h == 2 {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bx = c4
	P = c3
	aP = 1
	s = bf
	aQ = int32(uint32(aa) >> 8)
	al = aN
	goto n
ag:
	if uint32(h) < 2 {
		goto ad
	}
	U = h + -2
	if uint32(U) < uint32(w) {
		goto Z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = c2
	bt = j + 8
	bu = 2
	bv = w
	bw = aN
	goto o
an:
	bp = 2
	c5 = m.G0
	B = c5 - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bp
	cj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cj | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cj | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19621400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	D = int32(uint32(n)>>2) + base.B2i32(aa&3 != 0)
	V = h + -2
	if uint32(V) < uint32(D) {
		goto y
	}
	br = D + 2
	W = h - br
	if uint32(W) < uint32(n) {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = c7
	bt = j + 8
	bu = 0
	bv = D
	bw = j + br<<2
	goto o
al:
	if by != 0 {
		goto ao
	}
	db = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776220, 2)
	a = m.M
	if db != 0 {
		goto b
	}
	goto d
am:
	da = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19620672, 2)
	a = m.M
	if da == 0 {
		goto d
	}
	goto b
ak:
	c9 = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776216, 2)
	a = m.M
	if c9 == 0 {
		goto d
	}
	goto b
ao:
	dc = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19620674, 2)
	a = m.M
	if dc == 0 {
		goto d
	}
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	co = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = co | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = co | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	cn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cn | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cn | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	cr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cr | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cr | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	cq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cq | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cq | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ae = 1
	dr = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19775650, ae)
	a = m.M
	if dr != 0 {
		i = ae
		goto a
	}
	if uint32(Z) <= uint32(aj) {
		goto p
	}
	ds = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19623587, 18)
	a = m.M
	if ds != 0 {
		i = ae
		goto a
	}
	if ak == 0 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az == 255 {
		af = z
		goto aq
	}
	bU = 2
	af = az + int32(uint32(az)>>(uint(bU)%32)) + base.B2i32(az&3 != 0) + bU
aq:
	if uint32(h) <= uint32(af) {
		b5 = af
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+af<<2)))
	if -1 < bV {
		goto ar
	}
	bW = bV & 2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	du = Fn8682(m, g, k, 16780778, b+24)
	a = m.M
	if du != 0 {
		i = ae
		goto a
	}
	if ak == 1 {
		goto i
	}
	aA = 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aB == 255 {
		X = z
		goto au
	}
	bX = 2
	X = aB + int32(uint32(aB)>>(uint(bX)%32)) + base.B2i32(aB&3 != 0) + bX
au:
	if uint32(h) <= uint32(X) {
		b5 = X
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j+X<<2)))
	if -1 < dv {
		goto av
	}
	bY = 0
	dw = m.G0
	ag = dw - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 19781384
	bZ = 19630168
	Fn9160(m, bY, ag+8, bZ, ag+12, bZ, bY, X, 19769952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = 0
	if ab&1 == bP {
		goto ap
	}
	R = r
	T = v
	O = v
	S = bP
	goto e
f:
	be = 255
	cy = 8
	cz = 32
	cA = base.I64_extend_i32_u(av) & be
	R = at
	T = base.I64_extend_i32_u(aw)<<(uint(cz)%64) | cA<<(uint(cy)%64) | cA
	O = base.I64_extend_i32_u(ay)&be<<(uint(cy)%64) | base.I64_extend_i32_u(ax)&be | base.I64_extend_i32_u(au)<<(uint(cz)%64)
	S = 1
	goto e
aw:
	at = ad + 1
	au = t
	av = ad
	aw = bL
	ax = as
	ay = bK
	goto f
R:
	at = ac + 1
	au = t
	av = aW
	aw = bG
	ax = as
	ay = bF
	goto f
l:
	dn = m.G0
	H = dn - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bO
	cx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cx | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cx | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19620796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if r != 0 {
		goto h
	}
	o = 1
	Q = aQ
	t = P
	goto M
K:
	if uint32(s) <= uint32(r) {
		goto h
	}
	bB = P
	bC = r
	goto L
N:
	bD = base.I32_wrap_i64(v)
	bE = base.I32_wrap_i64(int64(uint64(v) >> 32))
	if t != bE {
		at = o
		au = bE
		av = Q
		aw = t
		ax = bD
		ay = base.I32_wrap_i64(int64(uint64(v) >> 8))
		goto f
	}
	cu = 255
	cv = base.I64_extend_i32_u(t)<<32 | v&cu
	ai = cv | base.I64_extend_i32_u(Q)&cu<<8
	bd = cv
	as = bD
	goto O
ax:
	aY = o + 1
	bI = o << 2
	bJ = *(*int32)(unsafe.Add(a, uint32(P+bI)))
	if t == bJ {
		goto ay
	}
	at = aY
	au = t
	av = o
	aw = bJ
	ax = as
	ay = Q
	goto f
P:
	if uint32(o) < uint32(s) {
		goto ax
	}
	aX = o
	aJ = ai
	goto m
ay:
	if aY == s {
		bN = o
		goto az
	}
	aZ = aY
	a1 = P + 4 + bI
	a2 = o
	ad = aZ
	a0 = a1
	bK = a2
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if t != bL {
		goto aw
	}
	bM = ad + 1
	if s != bM {
		aZ = bM
		a1 = a0 + 4
		a2 = ad
		ad = aZ
		a0 = a1
		bK = a2
		goto aA
	}
	bN = s + -1
az:
	cw = bd | base.I64_extend_i32_u(bN<<8&65280)
	R = s
	T = cw
	O = cw
	S = aT
	goto e
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	dq = Fn8682(m, g, k, 16779204, b+24)
	a = m.M
	if dq != 0 {
		i = aq
		goto a
	}
	r = R
	v = T
	ar = bQ
	ab = S
	goto g
p:
	if p != 0 {
		goto aB
	}
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	dD = Fn8682(m, g, k, 19623514, b+24)
	a = m.M
	if dD != 0 {
		i = b7
		goto a
	}
aB:
	b8 = 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch K + -254 {
	case 0:
		goto aC
	case 1:
		a5 = b8
		a6 = w
		goto r
	default:
	}
	b9 = 2
	a5 = int32(uint32(K)>>(uint(b9)%32)) + base.B2i32(K&3 != 0) + b9
	a6 = K
r:
	if uint32(Z) <= uint32(aj) {
		Y = 0
		goto c
	}
	if K != 255 {
		goto aD
	}
	if uint32(z) < uint32(h) {
		goto aE
	}
	dE = m.G0
	L = dE - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = z
	cD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cD | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cD | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19769968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b6 = 1
	dC = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19775650, b6)
	a = m.M
	if dC != 0 {
		i = b6
		goto a
	}
	goto p
q:
	dB = m.G0
	J = dB - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b5
	cC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cC | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cC | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dA = m.G0
	I = dA - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b4
	cB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cB | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cB | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	a4 = af + 1
	if uint32(h) <= uint32(a4) {
		b4 = a4
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(j+a4<<2)))
	bW = dt
	goto as
av:
	b0 = X + aA
	b1 = b0 + 1
	if !(uint32(b1) < uint32(h)) {
		b4 = b0 + 1
		goto s
	}
	b2 = 2
	dx = *(*int32)(unsafe.Add(a, uint32(j+b1<<(uint(b2)%32))))
	dy = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, 19774836, b2)
	a = m.M
	if dy != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	dz = Fn8682(m, g, k, 16780778, b+24)
	a = m.M
	if dz != 0 {
		i = ae
		goto a
	}
	b3 = aA + 1
	if ak != b3 {
		aA = b3
		goto at
	}
	goto i
aC:
	a5 = b8
	a6 = 1
	goto r
c:
	y = a5 + p + a6 + Y
	if uint32(y) < uint32(p) {
		goto C
	}
	if 2147483646 < uint32(y) {
		goto D
	}
	if uint32(y) <= uint32(l) {
		ch = v
		p = y
		bf = s
		bg = aQ
		aN = al
		goto u
	}
	goto E
t:
	Y = cd + 1
	goto c
aF:
	cc = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(j+a7<<2)))
	if a9 < 0 {
		Y = cc
		goto c
	}
	if a9 == 1 {
		Y = cc
		goto c
	}
	cd = a9
	goto t
aE:
	cb = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(j+z<<2)))
	if a8 < 0 {
		Y = cb
		goto c
	}
	if a8 != 1 {
		cd = a8
		goto t
	}
	Y = cb
	goto c
aD:
	ca = 2
	a7 = K + int32(uint32(K)>>(uint(ca)%32)) + base.B2i32(K&3 != 0) + ca
	if uint32(a7) < uint32(h) {
		goto aF
	}
	dF = m.G0
	N = dF - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a7
	cE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cE | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cE | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19769984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	cG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cG | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cG | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	cF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cF | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cF | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aL | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	cJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cJ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cJ | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	cI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cI | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cI | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var da, b, aM, db, dc, dd, de, af, aN, bn, df, bo, bp, bq, br, bs int32
	var bt, dg, aO, aP, bu, bv, bw, dh, aQ, ag, bx, by, aR, h, di, v int32
	var bz, ah, aS, dj, dk, dl, aT, bA, ai, dm, dn, do, E, bB, dp, e int32
	var bC, dq, dr, ds, aj, dt, bD, bE, du, aU, ak, dv, dw, dx, F, bF int32
	var dy, c, bG, dz, dA, dB, al, dC, bH, dD, G, aV, bI, dE, dF, dG int32
	var bJ, bK, dH, H, bL, dI, d, bM, dJ, dK, dL, am, dM, bN, dN, dO int32
	var aW, i, bO, aX, bP, bQ, dP, p, bR, dQ, bS, dR, an, ao, ap, U int32
	var aq, bT, bU, aY, aZ, dS, a0, bV, dT, V, bW, W, y, I, J, bX int32
	var a1, a2, dU, a3, bY, dV, dW, bZ, dX, a4, b0, b1, dY, b2, l, dZ int32
	var d0, d1, ar, d2, X, d3, K, b3, a5, a6, b4, b5, b6, a7, b7, d4 int32
	var b8, a8, a9, Y, d5, d6, b9, ca, d7, cb, d8, ba, d9, ea, z, bb int32
	var A, bc, s, eb, cc, ec, ed, n, cd, ce, ee, cf, ef, cg, eg, ch int32
	var eh, ci, ei, ej, cj, bd, ck, L, cl, as, cm, Z, ek, el, cn, at int32
	var em, en, eo, ep, N, co, cp, eq, er, es, et, au, cq, eu, cr, j int32
	var ev, ew, q, O, av, cs, B, aw, ex, P, be, ct, ey, aa, ez, cu int32
	var cv, cw, r, t, w, eA, eB, cx, ax, eC, eD, eE, eF, Q, cy, cz int32
	var eG, eH, eI, eJ, ay, cA, eK, cB, k, eL, R, az, cC, aA, aB, u int32
	var cD, eM, f, cE, aC, eN, eO, eP, eQ, aD, eR, cF, cG, cH, eS, o int32
	var C, eT, g, aE, aF, eU, eV, eW, ab, bf, eX, eY, aG, eZ, cI, cJ int32
	var bg, e0, cK, cL, cM, cN, e1, e2, bh, e3, aH, e4, D, cO, e5, cP int32
	var cQ, bi, e6, e7, e8, e9, fa, cR, cS, aI, cT, fb, x, fc, cU, fd int32
	var bj, aJ, bk, cV, ac, fe, ff, fg, fh, cW, cX, cY, S, ad, aK, fi int32
	var fj, cZ, aL, c0, c1, fk, fl, fm, T, ae, bl, fn, fo int32
	var bm, c2, c3, fp, c4, c5, fq, fr, fs, ft, fu, c6, c7, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var c8, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, c9, gn, gp, gq, gr int64
	_, _ = df, fn
	da = m.G0
	b = da - 384
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, _consts[23]))
	if aM <= -1 {
		goto N
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = aM + 1
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dc == db {
		goto O
	}
	dd = 0
	de = m.G0
	af = de - 16
	m.G0 = af
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aN == 1 {
		goto P
	}
	bn = aN
Q:
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(bn)
	if aN != 1 {
		goto e
	}
	df = 0
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	bp = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(bo)
	if bo == bp {
		goto R
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	if br == bq {
		goto S
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[33]))
	dg = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[32])) = bs
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(bs)
	aO = bq
T:
	aP = *(*int32)(unsafe.Add(a, uint32(bt+aO)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv
	if bv != 0 {
		goto s
	}
	Fn2144(m, aP)
	a = m.M
s:
	bw = aO + 4
	if br<<2 != bw {
		aO = bw
		goto T
	}
	if dg == 0 {
		goto e
	}
	Fn12725(m, bt)
	a = m.M
e:
	m.G0 = af + 16
O:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l1 == aQ {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		aR = aQ
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if ag == 1 {
		aR = bx
		goto t
	}
	by = b + 80
	Fn8612(m, by, 19760052, ag)
	a = m.M
	l = by
a:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = dZ
	ad = d0
	aK = d1
f:
	if aK != 1 {
		goto V
	}
	if ad != 0 {
		goto W
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	cZ = fj + 88
	aL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = S
	if aL == fi {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c0 {
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c1
	if c1 != 0 {
		goto g
	}
	Fn2144(m, aL)
	a = m.M
g:
	bl = 0
u:
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fo + -1
	m.G0 = b + 384
	return bl
X:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bk
	bl = ae
	goto u
Y:
	Fn8599(m, b+256, 20217688, l0)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fh != 1 {
		goto X
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bk == 0 {
		S = cW
		ad = cX
		aK = cY
		goto f
	}
	Fn12726(m, aJ)
	a = m.M
	S = cW
	ad = cX
	aK = cY
	goto f
h:
	fe = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	S = fe
	ad = ff
	aK = fg
	goto f
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c9
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11247(m, b+256, aJ, bj)
	a = m.M
	bk = base.I32_wrap_i64(c9)
	gn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if gn != 1 {
		goto Y
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	cV = b + 48
	if bk == 0 {
		ac = cV
		goto h
	}
	Fn12726(m, aJ)
	a = m.M
	ac = cV
	goto h
d:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gm
	Fn8641(m, b+16, 19760039, 3, b+256)
	a = m.M
	ac = b + 24
	goto h
v:
	if cU == 0 {
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn12726(m, fd)
	a = m.M
	goto d
Z:
	fb = m.G0
	x = fb - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19759420
	fc = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn11145(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if d2&8 != 0 {
		goto aa
	}
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < X {
		K = ar
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = X + 1
	if X == 1073741823 {
		K = ar
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = X
	if X != 0 {
		K = ar
		goto i
	}
	Fn2144(m, 20154224)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = d3
i:
	if K == 20152128 {
		goto x
	}
	b3 = 20152128
	a5 = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if a5 != 0 {
		goto ab
	}
	a6 = K
ac:
	if a6 != b3 {
		goto ad
	}
	a9 = 1
y:
	if a9 != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, _consts[140]))
	if 1073741823 < Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = Y + 1
	if Y == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = Y
	if Y != 0 {
		goto j
	}
	Fn2144(m, 20152128)
	a = m.M
j:
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+87)))
	if d6&16 != 0 {
		goto ae
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(i+4)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ca+87))))
	if d7&32 != 0 {
		ba = b9
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca+52)))
	if cb == 0 {
		ba = b9
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	ba = base.B2i32(d8 != 0)
z:
	if ba != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19759549
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 19759534
	d9 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 383
	if d9 != 2 {
		goto ag
	}
	cj = 20539712
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ck {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ck + 1
ai:
	L = b + 136
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cl + 1
aj:
	as = Fn12722(m, 8)
	a = m.M
	if as != 0 {
		goto ak
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if i == 0 {
		goto Z
	}
	goto w
A:
	if bO != 0 {
		goto al
	}
	if i != 0 {
		goto w
	}
	aX = b + 176
	bP = 19760052
	bQ = 4
	dP = m.G0
	p = dP - 16
	m.G0 = p
	bR = *(*int32)(unsafe.Add(a, _consts[141]))
	dQ = *(*int32)(unsafe.Add(a, _consts[142]))
	bS = dQ << 3
	dR = *(*int32)(unsafe.Add(a, _consts[143]))
	an = b + bQ
	ao = dR
	ap = bQ
	U = bR
	aq = bS
B:
	if ao == 0 {
		goto k
	}
	if aq == 0 {
		goto k
	}
	if ap == 0 {
		goto k
	}
	bT = aq + -8
	bU = ap + -4
	aY = U + 8
	aZ = ao + -1
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	a0 = an + 4
	if dS != 0 {
		an = a0
		ao = aZ
		ap = bU
		U = aY
		aq = bT
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if bV == 0 {
		an = a0
		ao = aZ
		ap = bU
		U = aY
		aq = bT
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = Fn12722(m, 32)
	a = m.M
	if V == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 4
	W = aZ
	y = aY
	I = bW
	J = a0
	bX = V
l:
	if W == 0 {
		goto m
	}
	if y == bR+bS {
		goto m
	}
	if J == b+8 {
		goto m
	}
	a1 = y + 8
	a2 = W + -1
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	a3 = J + 4
	if dU != 0 {
		W = a2
		y = a1
		J = a3
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if bY == 0 {
		W = a2
		y = a1
		J = a3
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I != dW {
		a4 = bX
		goto an
	}
	bZ = 4
	Fn11437(m, p+bZ, I, 1, bZ, 8)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = dX
an:
	b0 = a4 + I<<3
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(b0))) = bY
	b1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b1
	W = a2
	y = a1
	I = b1
	J = a3
	bX = a4
	goto l
N:
	dO = m.G0
	aW = dO - 16
	m.G0 = aW
	if aM != -1 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, aW+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bn = dd
	goto Q
S:
	dh = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(dh)
	goto e
R:
	Fn10203(m, af+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8544(m, 19764928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if l2 == 0 {
		i = aR
		bO = ag
		goto A
	}
	h = b + 136
	di = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	v = b + 264
	bz = l2
	ah = aR
ap:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aS
	dj = Fn1785(m, bz, b+120, b+248, b+208, aS)
	a = m.M
	if dj == 0 {
		goto aq
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk + -1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bA
	ai = Fn3114(m, aT, b+248)
	a = m.M
	if ai == bA {
		goto ar
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dm != 3 {
		goto C
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	if (dn^24946|(do^119))&65535 != 0 {
		goto C
	}
	if ah == 0 {
		goto as
	}
	E = b + 136
	bB = 19760052
	dp = m.G0
	e = dp - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	bC = *(*int32)(unsafe.Add(a, _consts[144]))
	if bC == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bC
	dq = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dq
	bm = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bm | base.I64_extend_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bm | base.I64_extend_i32_u(e+40)
	Fn8591(m, e+16, 17040216, e+48)
	a = m.M
	c3 = bm
au:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = c3 | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(e+16)
	Fn8591(m, e+28, 17051118, e+48)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dr == 0 {
		goto av
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, ds)
	a = m.M
av:
	aj = Fn12722(m, 12)
	a = m.M
	if aj != 0 {
		goto aw
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bz = dN
	ah = dl
	goto ap
C:
	H = b + 264
	bL = 19760052
	dI = m.G0
	d = dI - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT
	bM = *(*int32)(unsafe.Add(a, _consts[144]))
	if bM == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bM
	dJ = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ
	c6 = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c6 | base.I64_extend_i32_u(bL)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c6 | base.I64_extend_i32_u(d+40)
	Fn8591(m, d+16, 17040216, d+48)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 12
	c7 = 32
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(c7)%64) | base.I64_extend_i32_u(d+40)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(c7)%64) | base.I64_extend_i32_u(d+16)
	Fn8591(m, d+28, 17051159, d+48)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dK == 0 {
		goto az
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, dL)
	a = m.M
az:
	am = Fn12722(m, 12)
	a = m.M
	if am != 0 {
		goto aA
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = ah
	bO = dH
	goto A
ar:
	bE = b + 216
	du = m.G0
	aU = du - 16
	m.G0 = aU
	ak = Fn4125(m)
	a = m.M
	if ak == 0 {
		goto aB
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dw = *(*int32)(unsafe.Add(a, _consts[24]))
	if dw == 2 {
		goto aC
	}
	Fn8564(m, aU+15)
	a = m.M
aC:
	dx = *(*int32)(unsafe.Add(a, _consts[25]))
	if dv == dx {
		goto aD
	}
	Fn8565(m, bE, ak)
	a = m.M
aE:
	m.G0 = aU + 16
	F = b + 264
	bF = 19760052
	dy = m.G0
	c = dy - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	bG = *(*int32)(unsafe.Add(a, _consts[144]))
	if bG == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bG
	dz = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dz
	c4 = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = c4 | base.I64_extend_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c4 | base.I64_extend_i32_u(c+40)
	Fn8591(m, c+16, 17040216, c+48)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 12
	c5 = 32
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(c5)%64) | base.I64_extend_i32_u(c+40)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(c5)%64) | base.I64_extend_i32_u(c+16)
	Fn8591(m, c+28, 17051159, c+48)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dA == 0 {
		goto aH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12725(m, dB)
	a = m.M
aH:
	al = Fn12722(m, 12)
	a = m.M
	if al != 0 {
		goto aI
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	l = h
	goto a
at:
	c2 = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = c2 | base.I64_extend_i32_u(bB)
	Fn8591(m, e+16, 17040219, e+48)
	a = m.M
	c3 = c2
	goto au
aw:
	dt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = dt
	fp = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(aj))) = fp
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bD)
	m.G0 = e + 64
	goto aJ
aD:
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8566(m, bE)
	a = m.M
	goto aE
aK:
	fr = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(h))) = fu
	dD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dD == 0 {
		l = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aV == 0 {
		goto aL
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if bI == 0 {
		goto aM
	}
	m.T0[bI].(func(*base.Module, int32))(m, aV)
	a = m.M
aM:
	dE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dE == 0 {
		l = h
		goto a
	}
	Fn12726(m, aV)
	a = m.M
	l = h
	goto a
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bF)
	Fn8591(m, c+16, 17040219, c+48)
	a = m.M
	goto aG
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = dC
	fq = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(al))) = fq
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bH)
	m.G0 = c + 64
	goto aK
aL:
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(dF < dG) {
		Fn8601(m, G)
		a = m.M
		l = h
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		l = h
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		l = h
		goto a
	}
	Fn2144(m, G)
	a = m.M
	l = h
	goto a
aN:
	fw = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(h))) = fz
	l = h
	goto a
ax:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bL)
	Fn8591(m, d+16, 17040219, d+48)
	a = m.M
	goto ay
aA:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = dM
	fv = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(am))) = fv
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bN)
	m.G0 = d + 64
	goto aN
ao:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	l = aX
	goto a
am:
	Fn8633(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = p + 16
	goto aO
m:
	dY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn11452(m, aX, bP, 19764915, 10, b2, I)
	a = m.M
	if dY == 0 {
		goto n
	}
	Fn12725(m, b2)
	a = m.M
	goto n
k:
	Fn11452(m, aX, bP, 19764915, 10, 4, 0)
	a = m.M
	goto n
aP:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8571(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8571(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8571(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aI = Fn12723(m, 8)
	a = m.M
	if aI == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(aI))) = 19761020
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 19760836
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(cT)
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	w = Fn571(m, i)
	a = m.M
	if w != 0 {
		goto aV
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = eB + 88
	ax = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = eA
	if ax == 0 {
		goto aW
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eD = *(*int32)(unsafe.Add(a, _consts[24]))
	if eD == 2 {
		goto aX
	}
	eE = 0
	eF = m.G0
	Q = eF - 16
	m.G0 = Q
	cy = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eE
	cz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 383
	eG = *(*int32)(unsafe.Add(a, _consts[24]))
	if eG != 2 {
		goto aY
	}
	Fn4273(m, cz)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cy
	eI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eI == eH {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = Q + 16
aX:
	eJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if eC == eJ {
		goto aQ
	}
	ay = b + 344
	cA = 0
	eK = m.G0
	cB = 48
	k = eK - cB
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(cA)
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(eL)
	Fn11411(m, k+36, k+47)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = fR
	m.G0 = k + cB
aZ:
	aA = b + 344
	fS = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fV
	cU = r
	goto v
a0:
	if Z != 0 {
		goto a1
	}
	r = 0
	t = 1
	goto b
E:
	B = 1
	aw = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ex == aw {
		r = aw
		t = B
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+328))
	be = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if be == 0 {
		goto a2
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if ct == 0 {
		goto a3
	}
	m.T0[ct].(func(*base.Module, int32))(m, be)
	a = m.M
a3:
	ey = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ey == 0 {
		r = aw
		t = B
		goto b
	}
	Fn12726(m, be)
	a = m.M
	r = aw
	t = B
	goto b
a4:
	O = b + 304
	av = Fn12722(m, 8)
	a = m.M
	if av != 0 {
		goto a5
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fN
	ew = m.G0
	q = ew - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(q))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19759560
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 72
	c8 = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(c8)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(c8)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 19759576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Z = Fn501(m, i)
	a = m.M
	if -1 < Z {
		goto a0
	}
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[3]))
	cn = el + 88
	at = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ek
	if at == 0 {
		goto a4
	}
	em = *(*int32)(unsafe.Add(a, uint32(at)+4))
	en = *(*int32)(unsafe.Add(a, _consts[24]))
	if en == 2 {
		goto a7
	}
	eo = 0
	ep = m.G0
	N = ep - 16
	m.G0 = N
	co = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eo
	cp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b + 383
	eq = *(*int32)(unsafe.Add(a, _consts[24]))
	if eq != 2 {
		goto a8
	}
	Fn4273(m, cp)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = co
	es = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if es == er {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = N + 16
a7:
	et = *(*int32)(unsafe.Add(a, _consts[25]))
	if em == et {
		goto aS
	}
	au = b + 304
	cq = 0
	eu = m.G0
	cr = 48
	j = eu - cr
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cq)
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(ev)
	Fn11411(m, j+36, j+47)
	a = m.M
	fG = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(au))) = fJ
	m.G0 = j + cr
	goto E
ag:
	s = b + 256
	eb = 20539708
	cc = b + 72
	ec = 0
	ed = m.G0
	n = ed - 64
	m.G0 = n
	cd = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ec
	ce = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cd
	fA = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fA
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ee
	cf = 20539712
	ef = *(*int32)(unsafe.Add(a, _consts[27]))
	if ef != 2 {
		goto a9
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cf
	Fn4273(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = cd
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eg == cg {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = n + 64
	ei = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ei != 0 {
		goto a6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cj = ej
	goto ah
aa:
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if A != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	goto c
x:
	ea = *(*int32)(unsafe.Add(a, uint32(i+20)))
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	goto c
p:
	a9 = a8
	goto y
ab:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if b6 < 1 {
		a8 = b5
		goto p
	}
	a7 = a5 + 16
	b7 = b6
bc:
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if d4 == b3 {
		goto bd
	}
	b8 = b7 + -1
	if b8 == 0 {
		a8 = b5
		goto p
	}
	a7 = a7 + 4
	b7 = b8
	goto bc
be:
	a8 = 0
	goto p
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(a6+128)))
	if b4 != 0 {
		a6 = b4
		goto ac
	}
	goto be
bd:
	a9 = 1
	goto y
bb:
	bb = Fn12723(m, z)
	a = m.M
	if bb == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	if z == 0 {
		goto bf
	}
	base.MemoryCopy(m, bb, ea, z)
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	goto c
ba:
	bc = Fn12723(m, A)
	a = m.M
	if bc == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	if A == 0 {
		goto bg
	}
	base.MemoryCopy(m, bc, i+16, A)
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	goto c
a9:
	Fn11273(m, n+24, eb, n)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(n)+24))
	if fB == 1 {
		fC = *(*int64)(unsafe.Add(a, uint32(n)+56))
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(n)+48))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(n)+40))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(n)+32))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = fF
		*(*int32)(unsafe.Add(a, uint32(s))) = 1
		goto o
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	eh = *(*int32)(unsafe.Add(a, _consts[29]))
	if eh != 0 {
		goto bh
	}
	ci = ch
bi:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ci
	goto o
bh:
	ci = cf
	goto bi
ak:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(as))) = i
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cm)
	goto d
a8:
	Fn11406(m, N+4)
	a = m.M
	goto F
a5:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(av))) = 19765396
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+28)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cs)
	goto E
a2:
	aa = 0
	ez = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(aa < ez) {
		Fn8601(m, P)
		a = m.M
		r = aa
		t = B
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		r = aa
		t = B
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		r = aa
		t = B
		goto b
	}
	Fn2144(m, P)
	a = m.M
	r = aa
	t = B
	goto b
a1:
	cw = Fn12723(m, Z)
	a = m.M
	if cw == 0 {
		goto aR
	}
	r = Z
	t = cw
	goto b
aV:
	aB = b + 176
q:
	u = b + 168
	cD = 0
	eM = m.G0
	f = eM - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cD
	cE = Fn597(m, w, f+8)
	a = m.M
	if cE < cD {
		goto bj
	}
	if cE != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
G:
	m.G0 = f + 96
	cF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cF == 2 {
		goto bl
	}
	if cF&1 == 0 {
		goto bm
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f7
r:
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto H
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		goto H
	}
	Fn2144(m, w)
	a = m.M
H:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cU = e1
	goto v
aW:
	R = b + 344
	az = Fn12722(m, 8)
	a = m.M
	if az != 0 {
		goto bn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn11406(m, Q+4)
	a = m.M
	goto D
bn:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(az))) = 19765396
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cC)
	goto aZ
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	aD = f + 56
	fW = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = f3
	eR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = eR
	goto G
bo:
	Fn8566(m, f+56)
	a = m.M
	goto I
bp:
	Fn8565(m, f+56, aC)
	a = m.M
	goto I
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto G
bj:
	aC = Fn4125(m)
	a = m.M
	if aC == 0 {
		goto bo
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eO = *(*int32)(unsafe.Add(a, _consts[24]))
	if eO == 2 {
		goto bq
	}
	Fn8564(m, f+95)
	a = m.M
bq:
	eP = *(*int32)(unsafe.Add(a, _consts[25]))
	if eN != eP {
		goto bp
	}
	Fn8570(m, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bh != e3 {
		goto J
	}
	aH = b + 256
	e4 = m.G0
	D = e4 - 16
	m.G0 = D
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cP = cO << 1
	cQ = 8
	if uint32(cQ) < uint32(cP) {
		goto bs
	}
	bi = cQ
bt:
	Fn11123(m, D+4, cO, e5, bi)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if e6 != 1 {
		goto bu
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, e7, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	o = b + 208
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eT = m.G0
	g = eT - 96
	m.G0 = g
	aE = Fn1654(m, C)
	a = m.M
	if aE != -1 {
		goto bv
	}
	aF = Fn4125(m)
	a = m.M
	if aF != 0 {
		goto bw
	}
	bf = 19642038
K:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = g + 64
	eX = Fn8815(m, g+76, bf, 38)
	a = m.M
	if eX != 0 {
		goto bx
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eY
	gd = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gd
	aG = Fn12722(m, 12)
	a = m.M
	if aG == 0 {
		goto by
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eZ
	ge = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aG))) = ge
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aG
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(cI)
	bg = cJ
L:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bg)
	m.G0 = g + 96
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if e0 != 1 {
		goto br
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gi
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cK {
		goto r
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		goto r
	}
	Fn2144(m, C)
	a = m.M
	goto r
bl:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto M
	}
	Fn2144(m, w)
	a = m.M
M:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = f8
	goto c
by:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8600(m, 20089860, 55, g+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aE)
	bg = 0
	goto L
bA:
	Fn8570(m, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	if 0 <= aE {
		goto bB
	}
	bf = 19642038
	goto K
bw:
	eU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eV = *(*int32)(unsafe.Add(a, _consts[24]))
	if eV == 2 {
		goto bC
	}
	Fn8564(m, g+95)
	a = m.M
bC:
	eW = *(*int32)(unsafe.Add(a, _consts[25]))
	if eU == eW {
		goto bA
	}
	ab = g + 32
	Fn8565(m, ab, aF)
	a = m.M
	f9 = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gc
	bg = 1
	goto L
bB:
	if uint32(aE) <= 255 {
		goto bz
	}
	bf = 19642000
	goto K
J:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*uint8)(unsafe.Add(a, uint32(fa+bh))) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bh + 1
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cS
	if cS != 0 {
		goto q
	}
	Fn2144(m, C)
	a = m.M
	goto q
bs:
	bi = cP
	goto bt
bu:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = e9
	m.G0 = D + 16
	goto J
V:
	fm = m.G0
	T = fm - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(T))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(T)
	Fn8594(m, 16780778, T+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fk = *(*int32)(unsafe.Add(a, uint32(S+4)))
	fl = *(*int32)(unsafe.Add(a, uint32(S+12)))
	Fn8567(m, ad, fk, fl)
	a = m.M
	bl = 0
	goto u
}
func Fn11642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, fJ, b, az, c6, bx, fK, by, bz, z, P, Q, Z, C, aa, ab int32
	var bA, c7, s, c8, c9, bB, i, fL, da, db, dc, ac, fM, dd, fN, fO int32
	var fP, fQ, fR, aA, fS, de, fT, aB, fU, df, dg, dh, ad, fV, di, fW int32
	var R, fX, dj, dk, dl, ae, aC, fY, aD, fZ, A, dm, dn, f0, bC, f1 int32
	var q, af, f2, f3, t, do, bD, dp, f4, aE, aF, f5, F, dq, f6, dr int32
	var bE, f7, f8, f9, ga, gb, bF, aG, gc, ds, aH, dt, gd, aI, aJ, ge int32
	var G, du, gf, dv, bG, gg, gh, gi, gj, gk, bH, aK, dw, j, bI, dx int32
	var dy, aL, dz, gl, H, bJ, dA, dB, gm, dC, dD, bK, bL, gn, gp, gq int32
	var gr, gs, aM, bM, bN, bO, dE, aN, aO, bP, bQ, bR, bS, aP, dF, bT int32
	var gt, I, J, aQ, D, c, ag, ah, bU, dG, dH, gu, g, aR, u, dI int32
	var dJ, dK, gv, k, gw, dL, dM, dN, ai, gx, dO, gy, gz, gA, gB, gC int32
	var aS, gD, dP, gE, aT, gF, dQ, dR, dS, aj, gG, dT, gH, S, gI, dU int32
	var dV, aU, dW, gJ, K, bV, dX, dY, gK, dZ, d0, bW, bX, gL, gM, gN int32
	var gO, gP, gQ, aV, aW, bY, bZ, d1, aX, aY, d2, d3, gR, d4, d5, d6 int32
	var n, ak, d7, b0, o, aZ, a0, a1, d8, gS, gT, b1, gU, b2, d9, ea int32
	var gV, a2, b3, eb, gW, b4, gX, b5, gY, b6, al, a3, gZ, ec, am, g0 int32
	var ed, ee, ef, eg, p, b7, a4, eh, b8, b9, ca, g1, a5, a6, g2, L int32
	var ei, g3, ej, cb, g4, g5, g6, g7, g8, ek, a7, el, a8, em, en, g9 int32
	var a9, ba, ha, N, eo, hb, ep, cc, hc, hd, he, hf, eq, T, hg, er int32
	var cd, ce, cf, cg, ch, ci, es, bb, cj, ck, cl, cm, cn, co, hh, e int32
	var et, hi, eu, ev, ew, an, hj, ex, hk, hl, hm, hn, ho, bc, hp, ey int32
	var hq, bd, hr, ez, eA, eB, ao, hs, eC, ht, U, hu, eD, cp, cq, cr int32
	var cs, ct, cu, hv, eE, cv, cw, cx, cy, cz, cA, l, hw, eF, eG, eH int32
	var ap, hx, eI, hy, hz, hA, hB, hC, be, hD, eJ, hE, bf, hF, eK, eL int32
	var eM, aq, hG, eN, hH, V, bg, cB, cC, cD, cE, cF, cG, bh, hI, eO int32
	var f, hJ, eP, eQ, eR, ar, hK, eS, hL, hM, hN, hO, hP, bi, hQ, eT int32
	var hR, bj, hS, eU, eV, eW, as, hT, eX, hU, W, hV, eY, X, eZ, at int32
	var bk, hW, bl, hX, B, e0, e1, hY, cH, hZ, r, au, h0, h1, v, e2 int32
	var cI, e3, h2, bm, bn, h3, O, e4, h4, e5, cJ, h5, h6, h7, h8, h9 int32
	var bo, ia, e6, cK, w, cL, av, cM, Y, cN, e7, e8, e9, fa, cO, fb int32
	var fc, fd, fe, aw, ff, ax, x, fg, ib, cP, cQ, ic, cR, id, fh, ie int32
	var cS, fi, fj, fk, ig, ih, fl, fm, bp, bq, ii, ij, fn, ik, il, fo int32
	var br, bs, fp, cT, cU, fq, fr, fs, cV, cW, ft, fu, bt, im, fv, in int32
	var fw, io, ip, fx, fy, bu, fz, bv, iq, fA, ir, fB, is, it, h, iu int32
	var fC, bw, iv, iw, ay, ix, fD int32
	var iy, iz, iA, iB, iC, iD, cX, fE, iE, iF, iG, cY, cZ, c0, fF, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, c1, fG, iR, iS, y, d, c2 int64
	var iT, iU, c3, c4, fH, iV, iW, iX, iY, c5, fI, iZ, i0, i1 int64
	E = 0
	fJ = m.G0
	b = fJ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = az + c6*28
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c6 == E {
		cG = E
		bh = az
		goto v
	}
	by = b + 116
	bz = b + 32
	z = 0
	P = az
	Q = 4
	Z = E
	C = E
	aa = E
	ab = E
ad:
	bA = P + 28
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if c7 == -1 {
		cG = z
		bh = bA
		goto v
	}
	iy = *(*int64)(unsafe.Add(a, uint32(P)+20))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(P)+12))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(P)+4))
	*(*int64)(unsafe.Add(a, uint32(bz))) = iA
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	iB = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iB
	s = Fn12723(m, 52)
	a = m.M
	if s == 0 {
		goto ae
	}
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = cX
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c8
	fE = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(s))) = fE
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = cX
	*(*int64)(unsafe.Add(a, uint32(s)+36)) = cX
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = c9
	*(*uint8)(unsafe.Add(a, uint32(s)+50)) = uint8(c9)
	*(*uint16)(unsafe.Add(a, uint32(s)+48)) = uint16(c8)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	iE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iG
	i = b + 28
	Fn11599(m, i)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(i)))
	switch fL {
	default:
	case 1:
		goto af
	case 2:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	}
g:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12726(m, fX)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch dj {
	case 0:
		bR = Z
		bS = C
		goto n
	case 1:
		goto al
	default:
	case 6:
		goto am
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dl = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dl
	cY = *(*int64)(unsafe.Add(a, uint32(b)+20))
	if dk == dl {
		aH = z
		dt = Q
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dk
	ae = b + 112
	aC = b + 144
	fY = m.G0
	aD = fY - 16
	m.G0 = aD
	fZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	A = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(fZ) <= uint32(A) {
		goto an
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if A != 0 {
		goto ao
	}
	Fn12725(m, dm)
	a = m.M
ap:
	t = Fn12722(m, 52)
	a = m.M
	if t == 0 {
		goto aq
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = c0
	do = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = do
	fF = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fF
	*(*int64)(unsafe.Add(a, uint32(t))) = fF
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = c0
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = c0
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = bD
	*(*uint8)(unsafe.Add(a, uint32(t)+50)) = uint8(bD)
	*(*uint16)(unsafe.Add(a, uint32(t)+48)) = uint16(do)
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD
	dp = t
ar:
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = dp
	m.G0 = aD + 16
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != f4 {
		bF = Q
		goto x
	}
	aE = 4
	aF = b + aE
	f5 = m.G0
	F = f5 - 16
	m.G0 = F
	dq = *(*int32)(unsafe.Add(a, uint32(aF)))
	f6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dr = dq << 1
	if uint32(aE) < uint32(dr) {
		goto as
	}
	bE = aE
at:
	Fn12063(m, F+aE, dq, f6, bE, 4, 28)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if f7 != 1 {
		goto au
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, f8, f9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if fK != 0 {
		Fn12726(m, az)
		a = m.M
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eZ == -1 {
		cK = X
		goto y
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eZ
	at = b + 112
	bk = b + 28
	hW = m.G0
	bl = hW - 16
	m.G0 = bl
	hX = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(hX) <= uint32(B) {
		goto av
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if B != 0 {
		goto aw
	}
	Fn12725(m, e0)
	a = m.M
ax:
	v = Fn12722(m, 52)
	a = m.M
	if v == 0 {
		goto ay
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = c4
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e2
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = fH
	*(*int64)(unsafe.Add(a, uint32(v))) = fH
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = c4
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = c4
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = cI
	*(*uint8)(unsafe.Add(a, uint32(v)+50)) = uint8(cI)
	*(*uint16)(unsafe.Add(a, uint32(v)+48)) = uint16(e2)
	*(*int32)(unsafe.Add(a, uint32(at))) = cI
	e3 = v
az:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = e3
	m.G0 = bl + 16
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != h2 {
		goto z
	}
	bm = 4
	bn = b + bm
	h3 = m.G0
	O = h3 - 16
	m.G0 = O
	e4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	e5 = e4 << 1
	if uint32(bm) < uint32(e5) {
		goto aA
	}
	cJ = bm
aB:
	Fn12063(m, O+bm, e4, h4, cJ, 4, 28)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if h5 != 1 {
		goto aC
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, h6, h7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hI = base.I32_div_u_s(bx-bh, int32(28))
	if bx == bh {
		X = cG
		goto o
	}
	eO = hI
	f = bh
aD:
	Fn11599(m, f)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(f)))
	switch hJ {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	}
h:
	hV = *(*int32)(unsafe.Add(a, uint32(f+24)))
	Fn12726(m, hV)
	a = m.M
	eY = eO + -1
	if eY != 0 {
		eO = eY
		f = f + 28
		goto aD
	}
	X = cG
	goto o
p:
	if bA != bx {
		z = bg
		P = bA
		Q = cB
		Z = cC
		C = cD
		aa = cE
		ab = cF
		goto ad
	}
	X = bg
	goto o
A:
	switch eE + -1 {
	case 0, 5:
		bg = cv
		cB = cw
		cC = cx
		cD = cy
		cE = cz
		cF = cA
		goto p
	default:
	}
	l = b + 88
	hw = *(*int32)(unsafe.Add(a, uint32(l)))
	switch hw {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	}
i:
	bg = cv
	cB = cw
	cC = cx
	cD = cy
	cE = cz
	cF = cA
	goto p
q:
	if gt != 0 {
		Fn12726(m, aP)
		a = m.M
	}
	Fn12726(m, bB)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = hv
	cv = cp
	cw = cq
	cx = cr
	cy = cs
	cz = ct
	cA = cu
	goto A
B:
	hh = base.I32_div_u_s(bT-bb, int32(28))
	if bT == bb {
		cp = cj
		cq = ck
		cr = cl
		cs = cm
		ct = cn
		cu = co
		goto q
	}
	e = bb
	et = hh
aQ:
	Fn11599(m, e)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	switch hi {
	default:
	case 1:
		goto aR
	case 2:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 6:
		goto aV
	case 7:
		goto aW
	}
j:
	hu = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Fn12726(m, hu)
	a = m.M
	eD = et + -1
	if eD != 0 {
		e = e + 28
		et = eD
		goto aQ
	}
	cp = cj
	cq = ck
	cr = cl
	cs = cm
	ct = cn
	cu = co
	goto q
ae:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12725(m, R)
	a = m.M
	goto g
aj:
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dg == 0 {
		goto aX
	}
	dh = dg
	ad = df
aY:
	Fn11599(m, ad)
	a = m.M
	Fn12085(m, ad)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	Fn12725(m, fV)
	a = m.M
	di = dh + -1
	if di != 0 {
		dh = di
		ad = ad + 28
		goto aY
	}
aX:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fW == 0 {
		goto g
	}
	R = df
	goto b
ai:
	de = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if de == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if fT == 0 {
		goto C
	}
	Fn12725(m, de)
	a = m.M
C:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn11599(m, aB)
	a = m.M
	Fn12085(m, aB)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	Fn12725(m, fU)
	a = m.M
	R = aB
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn11599(m, aA)
	a = m.M
	Fn12085(m, aA)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	Fn12725(m, fS)
	a = m.M
	R = aA
	goto b
ag:
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fQ == 0 {
		goto g
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = fR
	goto b
af:
	fO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fO == 0 {
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = fP
	goto b
ak:
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if db == 0 {
		goto aZ
	}
	dc = db
	ac = da
a0:
	Fn11599(m, ac)
	a = m.M
	Fn12085(m, ac)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	Fn12725(m, fM)
	a = m.M
	dd = dc + -1
	if dd != 0 {
		dc = dd
		ac = ac + 28
		goto a0
	}
aZ:
	fN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fN == 0 {
		goto g
	}
	R = da
	goto b
a1:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bT = aP + dF*28
	gt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dF == 0 {
		bb = aP
		cj = z
		ck = Q
		cl = Z
		cm = C
		cn = aa
		co = ab
		goto B
	}
	I = z
	J = aP
	aQ = Q
	D = Z
	c = C
	ag = aa
	ah = ab
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if bU == -1 {
		goto a3
	}
	dG = J + 20
	iN = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = iN
	dH = J + 12
	iO = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(J+4)))
	*(*int64)(unsafe.Add(a, uint32(by))) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	iQ = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iQ
	gu = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gu
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	u = Fn12723(m, 52)
	a = m.M
	if u == 0 {
		goto a4
	}
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = c1
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dI
	fG = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fG
	*(*int64)(unsafe.Add(a, uint32(u))) = fG
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = c1
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = c1
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = dJ
	*(*uint8)(unsafe.Add(a, uint32(u)+50)) = uint8(dJ)
	*(*uint16)(unsafe.Add(a, uint32(u)+48)) = uint16(dI)
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	gv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gv
	iR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iR
	k = b + 112
	Fn11599(m, k)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(k)))
	switch gw {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	case 7:
		goto ba
	}
k:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12726(m, gI)
	a = m.M
	if bU != 1 {
		goto bb
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dU != -1 {
		goto bc
	}
	if g != 0 {
		goto bd
	}
	aY = 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d2 = aY
	d3 = g
be:
	if g != 0 {
		Fn12726(m, aR)
		a = m.M
	}
	Fn12726(m, dK)
	a = m.M
	cd = I
	ce = aQ
	cf = d2
	cg = d3
	ch = ag
	ci = ah
bf:
	es = J + 28
	if es != bT {
		I = cd
		J = es
		aQ = ce
		D = cf
		c = cg
		ag = ch
		ah = ci
		goto a2
	}
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	ct = ch
	cu = ci
	goto q
n:
	Fn12726(m, bB)
	a = m.M
	eE = dj
	cv = z
	cw = Q
	cx = bR
	cy = bS
	cz = aa
	cA = ab
	goto A
al:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dx == -1 {
		goto bg
	}
	if uint32(j) <= uint32(dx-C) {
		goto bh
	}
	dy = 16
	aL = b + dy
	dz = 1
	gl = m.G0
	H = gl - dy
	m.G0 = H
	bJ = j + C
	if uint32(j) <= uint32(bJ) {
		goto bi
	}
	dA = 0
	Fn8633(m, dA, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH != gd {
		bH = dt
		goto E
	}
	aI = 4
	aJ = b + aI
	ge = m.G0
	G = ge - 16
	m.G0 = G
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gf = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dv = du << 1
	if uint32(aI) < uint32(dv) {
		goto bj
	}
	bG = aI
bk:
	Fn12063(m, G+aI, du, gf, bG, 4, 28)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if gg != 1 {
		goto bl
	}
	gh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, gh, gi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8838(m, aD+4, bC, A)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	q = Fn12722(m, 52)
	a = m.M
	if q == 0 {
		goto bm
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = cZ
	af = 1
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = cZ
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = cZ
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 0
	f2 = 257
	*(*uint16)(unsafe.Add(a, uint32(q)+49)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	f3 = f1 ^ af
	*(*uint8)(unsafe.Add(a, uint32(q)+48)) = uint8(f3)
	dp = q
	goto ar
an:
	if A == 0 {
		goto ap
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bC = f0
	goto F
ao:
	dn = Fn12728(m, dm, A)
	a = m.M
	if dn != 0 {
		bC = dn
		goto F
	}
	Fn8633(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aG = bF + z*28
	iH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aG))) = iH
	gc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = gc
	iI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = iJ
	ds = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ds
	aH = ds
	dt = bF
	goto w
bn:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = gb
	goto x
as:
	bE = dr
	goto at
au:
	ga = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ga
	m.G0 = F + 16
	goto bn
E:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	iL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aK = bH + aH*28
	iM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(aK))) = iM
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = iL
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = iK
	dw = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	bg = dw
	cB = bH
	cC = base.I32_wrap_i64(cY)
	cD = base.I32_wrap_i64(int64(uint64(cY) >> 32))
	cE = aa
	cF = ab
	goto p
bo:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = gk
	goto E
bj:
	bG = dv
	goto bk
bl:
	gj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = gj
	m.G0 = G + 16
	goto bo
G:
	if j == 0 {
		bR = bP
		bS = bQ
		goto n
	}
	Fn12726(m, bI)
	a = m.M
	bR = bP
	bS = bQ
	goto n
bg:
	if j != 0 {
		goto bp
	}
	aO = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	bP = aO
	bQ = j
	goto G
r:
	dE = bO + j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dE
	bP = bN
	bQ = dE
	goto G
I:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j == 0 {
		bN = bM
		bO = aM
		goto r
	}
	base.MemoryCopy(m, bM+aM, bI, j)
	bN = bM
	bO = aM
	goto r
bh:
	if j == 0 {
		bN = Z
		bO = C
		goto r
	}
	aM = C
	goto I
bq:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = gs
	goto I
bi:
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	gm = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dC = 8
	dD = dB << 1
	if uint32(bJ) < uint32(dD) {
		goto br
	}
	bK = bJ
bs:
	if uint32(bK) < uint32(dC) {
		goto bt
	}
	bL = bK
bu:
	Fn12063(m, H+4, dB, gm, bL, dz, dz)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if gn != 1 {
		goto bv
	}
	gp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, gp, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bK = dD
	goto bs
bt:
	bL = dC
	goto bu
bv:
	gr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bL
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gr
	m.G0 = H + 16
	goto bq
bp:
	aN = Fn12723(m, j)
	a = m.M
	if aN == 0 {
		goto a1
	}
	if j == 0 {
		aO = aN
		goto H
	}
	base.MemoryCopy(m, aN, bI, j)
	aO = aN
	goto H
bw:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a8 != g9 {
		goto K
	}
	a9 = 4
	ba = b + a9
	ha = m.G0
	N = ha - 16
	m.G0 = N
	eo = *(*int32)(unsafe.Add(a, uint32(ba)))
	hb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ep = eo << 1
	if uint32(a9) < uint32(ep) {
		goto bx
	}
	cc = a9
by:
	Fn12063(m, N+a9, eo, hb, cc, 4, 28)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if hc != 1 {
		goto bz
	}
	hd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	he = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, hd, he)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = c2
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = c2
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = c2
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+50)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(p)+49)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(p)+48)) = uint8(eh)
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if I != g1 {
		ek = aQ
		goto M
	}
	a5 = 4
	a6 = b + a5
	g2 = m.G0
	L = g2 - 16
	m.G0 = L
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	g3 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ej = ei << 1
	if uint32(a5) < uint32(ej) {
		goto bA
	}
	cb = a5
bB:
	Fn12063(m, L+a5, ei, g3, cb, 4, 28)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if g4 != 1 {
		goto bC
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, g5, g6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ef = Fn12723(m, 52)
	a = m.M
	if ef == 0 {
		goto bw
	}
	eg = 0
	p = ef
	b7 = eg
	a4 = eg
	eh = 1
	b8 = ag
	b9 = ah
	goto L
bD:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iS
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5
	if d4 == d5 {
		a8 = I
		em = ag
		en = ah
		goto J
	}
	if uint32(d4) <= uint32(c) {
		goto bF
	}
	if c != 0 {
		goto bG
	}
	Fn12726(m, D)
	a = m.M
	goto N
bd:
	aX = Fn12723(m, g)
	a = m.M
	if aX == 0 {
		goto bE
	}
	if g == 0 {
		aY = aX
		goto D
	}
	base.MemoryCopy(m, aX, aR, g)
	aY = aX
	goto D
bc:
	if uint32(g) <= uint32(dU-c) {
		goto bH
	}
	dV = 16
	aU = b + dV
	dW = 1
	gJ = m.G0
	K = gJ - dV
	m.G0 = K
	bV = g + c
	if uint32(g) <= uint32(bV) {
		goto bI
	}
	dX = 0
	Fn8633(m, dX, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bb = J + 28
	cj = I
	ck = aQ
	cl = D
	cm = c
	cn = ag
	co = ah
	goto B
c:
	Fn12725(m, S)
	a = m.M
	goto k
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dR == 0 {
		goto bJ
	}
	dS = dR
	aj = dQ
bK:
	Fn11599(m, aj)
	a = m.M
	Fn12085(m, aj)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	Fn12725(m, gG)
	a = m.M
	dT = dS + -1
	if dT != 0 {
		dS = dT
		aj = aj + 28
		goto bK
	}
bJ:
	gH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gH == 0 {
		goto k
	}
	S = dQ
	goto c
a8:
	dP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dP == 0 {
		goto O
	}
	gE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if gE == 0 {
		goto O
	}
	Fn12725(m, dP)
	a = m.M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn11599(m, aT)
	a = m.M
	Fn12085(m, aT)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	Fn12725(m, gF)
	a = m.M
	S = aT
	goto c
a7:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn11599(m, aS)
	a = m.M
	Fn12085(m, aS)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	Fn12725(m, gD)
	a = m.M
	S = aS
	goto c
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gB == 0 {
		goto k
	}
	gC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	S = gC
	goto c
a5:
	gz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gz == 0 {
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = gA
	goto c
ba:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dM == 0 {
		goto bL
	}
	dN = dM
	ai = dL
bM:
	Fn11599(m, ai)
	a = m.M
	Fn12085(m, ai)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	Fn12725(m, gx)
	a = m.M
	dO = dN + -1
	if dO != 0 {
		dN = dO
		ai = ai + 28
		goto bM
	}
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gy == 0 {
		goto k
	}
	S = dL
	goto c
s:
	d1 = bZ + g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = bY
	d3 = d1
	goto be
P:
	if g == 0 {
		bY = aV
		bZ = aW
		goto s
	}
	base.MemoryCopy(m, aV+aW, aR, g)
	bY = aV
	bZ = aW
	goto s
bH:
	if g == 0 {
		bY = D
		bZ = c
		goto s
	}
	aV = D
	aW = c
	goto P
bN:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = gP
	aW = gQ
	goto P
bI:
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	gK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	dZ = 8
	d0 = dY << 1
	if uint32(bV) < uint32(d0) {
		goto bO
	}
	bW = bV
bP:
	if uint32(bW) < uint32(dZ) {
		goto bQ
	}
	bX = bW
bR:
	Fn12063(m, K+4, dY, gK, bX, dW, dW)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gL != 1 {
		goto bS
	}
	gM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, gM, gN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	bW = d0
	goto bP
bQ:
	bX = dZ
	goto bR
bS:
	gO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gO
	m.G0 = K + 16
	goto bN
Q:
	ak = b + 144
	if c == 0 {
		goto R
	}
	d7 = c + -7
	if uint32(c) < uint32(d7) {
		goto bT
	}
	b0 = d7
bU:
	o = 0
bV:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	a0 = base.I32_extend8_s(aZ)
	if a0 < 0 {
		goto bW
	}
	if ((n+3)&-4-n-o)&3 != 0 {
		goto bX
	}
	if uint32(b0) <= uint32(o) {
		al = o
		goto S
	}
	a1 = o
bY:
	d8 = n + a1
	gS = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(d8)))
	if (gS|gT)&-2139062144 != 0 {
		al = a1
		goto S
	}
	b1 = a1 + 8
	if uint32(b1) < uint32(b0) {
		a1 = b1
		goto bY
	}
	al = b1
S:
	if uint32(c) <= uint32(al) {
		am = al
		goto l
	}
	a3 = al
bZ:
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(n+a3))))
	if gZ < 0 {
		am = a3
		goto l
	}
	ec = a3 + 1
	if c != ec {
		a3 = ec
		goto bZ
	}
R:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
b0:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ed = Fn12723(m, 52)
	a = m.M
	if ed == 0 {
		goto bD
	}
	ee = 1
	p = ed
	b7 = c
	a4 = ee
	eh = g0 ^ ee
	b8 = n
	b9 = c
	goto L
bF:
	if c == 0 {
		goto N
	}
	n = D
	goto Q
bG:
	d6 = Fn12728(m, D, c)
	a = m.M
	if d6 != 0 {
		n = d6
		goto Q
	}
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	b0 = 0
	goto bU
l:
	if uint32(am) < uint32(c) {
		o = am
		goto bV
	}
	goto R
bX:
	am = o + 1
	goto l
bW:
	y = 1103806595072
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[146]))))
	switch gU + -2 {
	case 0:
		goto b1
	case 1:
		goto b2
	case 2:
		goto b3
	default:
		d = y
	}
a:
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = d | base.I64_extend_i32_u(o)
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	goto b0
t:
	am = b6 + 1
	goto l
m:
	b5 = o + 2
	if uint32(c) <= uint32(b5) {
		d = 0
		goto a
	}
	gY = int32(*(*int8)(unsafe.Add(a, uint32(n+b5))))
	if gY <= -65 {
		b6 = b5
		goto t
	}
	d = 2203318222848
	goto a
b4:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(n+ea))))
	switch aZ + -240 {
	case 0:
		goto b5
	default:
	case 4:
		goto b6
	}
	if 2 < uint32((a0+15)&255) {
		d = y
		goto a
	}
	if b3 < -64 {
		goto u
	}
	d = y
	goto a
b7:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(n+d9))))
	switch aZ + -224 {
	case 0:
		goto b8
	default:
	case 13:
		goto b9
	}
	if uint32((a0+31)&255) < 12 {
		goto ca
	}
	if a0&-2 != -18 {
		d = y
		goto a
	}
	if a2 < -64 {
		goto m
	}
	d = y
	goto a
cb:
	gV = int32(*(*int8)(unsafe.Add(a, uint32(n+b2))))
	if -65 < gV {
		d = y
		goto a
	}
	b6 = b2
	goto t
b3:
	ea = o + 1
	if uint32(ea) < uint32(c) {
		goto b4
	}
	d = 0
	goto a
b2:
	d9 = o + 1
	if uint32(d9) < uint32(c) {
		goto b7
	}
	d = 0
	goto a
b1:
	b2 = o + 1
	if uint32(b2) < uint32(c) {
		goto cb
	}
	d = 0
	goto a
b9:
	if -97 < a2 {
		d = y
		goto a
	}
	goto m
b8:
	if a2&-32 == -96 {
		goto m
	}
	d = y
	goto a
ca:
	if a2 < -64 {
		goto m
	}
	d = y
	goto a
u:
	eb = o + 2
	if uint32(eb) < uint32(c) {
		goto cc
	}
	d = 0
	goto a
b6:
	if -113 < b3 {
		d = y
		goto a
	}
	goto u
b5:
	if uint32((b3+112)&255) < 48 {
		goto u
	}
	d = y
	goto a
cc:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(n+eb))))
	if !(gW <= -65) {
		d = 2203318222848
		goto a
	}
	b4 = o + 3
	if uint32(c) <= uint32(b4) {
		d = 0
		goto a
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(n+b4))))
	if gX < -64 {
		b6 = b4
		goto t
	}
	d = 3302829850624
	goto a
M:
	a7 = ek + I*28
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a7))) = a4
	el = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = el
	a8 = el
	em = b8
	en = b9
	goto J
cd:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ek = g8
	goto M
bA:
	cb = ej
	goto bB
bC:
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cb
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = g7
	m.G0 = L + 16
	goto cd
K:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = eq + a8*28
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	iT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = iT
	hg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = hg
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dK
	er = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = er
	cd = er
	ce = eq
	cf = D
	cg = c
	ch = em
	ci = en
	goto bf
bx:
	cc = ep
	goto by
bz:
	hf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cc
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = hf
	m.G0 = N + 16
	goto K
d:
	Fn12725(m, U)
	a = m.M
	goto j
aV:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eA == 0 {
		goto ce
	}
	eB = eA
	ao = ez
cf:
	Fn11599(m, ao)
	a = m.M
	Fn12085(m, ao)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	Fn12725(m, hs)
	a = m.M
	eC = eB + -1
	if eC != 0 {
		eB = eC
		ao = ao + 28
		goto cf
	}
ce:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ht == 0 {
		goto j
	}
	U = ez
	goto d
aU:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ey == 0 {
		goto T
	}
	hq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if hq == 0 {
		goto T
	}
	Fn12725(m, ey)
	a = m.M
T:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn11599(m, bd)
	a = m.M
	Fn12085(m, bd)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	Fn12725(m, hr)
	a = m.M
	U = bd
	goto d
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11599(m, bc)
	a = m.M
	Fn12085(m, bc)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	Fn12725(m, hp)
	a = m.M
	U = bc
	goto d
aS:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hn == 0 {
		goto j
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = ho
	goto d
aR:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hl == 0 {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = hm
	goto d
aW:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ev == 0 {
		goto cg
	}
	ew = ev
	an = eu
ch:
	Fn11599(m, an)
	a = m.M
	Fn12085(m, an)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(an+24)))
	Fn12725(m, hj)
	a = m.M
	ex = ew + -1
	if ex != 0 {
		ew = ex
		an = an + 28
		goto ch
	}
cg:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hk == 0 {
		goto j
	}
	U = eu
	goto d
e:
	Fn12725(m, V)
	a = m.M
	goto i
aO:
	eK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eL == 0 {
		goto ci
	}
	eM = eL
	aq = eK
cj:
	Fn11599(m, aq)
	a = m.M
	Fn12085(m, aq)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	Fn12725(m, hG)
	a = m.M
	eN = eM + -1
	if eN != 0 {
		eM = eN
		aq = aq + 28
		goto cj
	}
ci:
	hH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hH == 0 {
		goto i
	}
	V = eK
	goto e
aN:
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eJ == 0 {
		goto U
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if hE == 0 {
		goto U
	}
	Fn12725(m, eJ)
	a = m.M
U:
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn11599(m, bf)
	a = m.M
	Fn12085(m, bf)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	Fn12725(m, hF)
	a = m.M
	V = bf
	goto e
aM:
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn11599(m, be)
	a = m.M
	Fn12085(m, be)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(be)+24))
	Fn12725(m, hD)
	a = m.M
	V = be
	goto e
aL:
	hB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hB == 0 {
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = hC
	goto e
aK:
	hz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hz == 0 {
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = hA
	goto e
aP:
	eF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eG == 0 {
		goto ck
	}
	eH = eG
	ap = eF
cl:
	Fn11599(m, ap)
	a = m.M
	Fn12085(m, ap)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(ap+24)))
	Fn12725(m, hx)
	a = m.M
	eI = eH + -1
	if eI != 0 {
		eH = eI
		ap = ap + 28
		goto cl
	}
ck:
	hy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hy == 0 {
		goto i
	}
	V = eF
	goto e
f:
	Fn12725(m, W)
	a = m.M
	goto h
aI:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eV == 0 {
		goto cm
	}
	eW = eV
	as = eU
cn:
	Fn11599(m, as)
	a = m.M
	Fn12085(m, as)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(as+24)))
	Fn12725(m, hT)
	a = m.M
	eX = eW + -1
	if eX != 0 {
		eW = eX
		as = as + 28
		goto cn
	}
cm:
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hU == 0 {
		goto h
	}
	W = eU
	goto f
aH:
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eT == 0 {
		goto V
	}
	hR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hR == 0 {
		goto V
	}
	Fn12725(m, eT)
	a = m.M
V:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn11599(m, bj)
	a = m.M
	Fn12085(m, bj)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	Fn12725(m, hS)
	a = m.M
	W = bj
	goto f
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn11599(m, bi)
	a = m.M
	Fn12085(m, bi)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	Fn12725(m, hQ)
	a = m.M
	W = bi
	goto f
aF:
	hO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hO == 0 {
		goto h
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = hP
	goto f
aE:
	hM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hM == 0 {
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = hN
	goto f
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eQ == 0 {
		goto co
	}
	eR = eQ
	ar = eP
cp:
	Fn11599(m, ar)
	a = m.M
	Fn12085(m, ar)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	Fn12725(m, hK)
	a = m.M
	eS = eR + -1
	if eS != 0 {
		eR = eS
		ar = ar + 28
		goto cp
	}
co:
	hL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hL == 0 {
		goto h
	}
	W = eP
	goto f
y:
	switch cK {
	case 0:
		goto cq
	case 1:
		goto cr
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = 0
	cM = cK * 28
	Y = 1
	cN = cL + 24
	e7 = Y
	e8 = Y
	e9 = cM
	fa = av
	cO = av
	fb = Y
	fc = av
	fd = Y
	fe = Y
	aw = av
	ff = Y
	ax = av
cs:
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	fg = 0
	if fb&1 == fg {
		cP = fg
		goto ct
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(x)+48)))
	cP = ib
ct:
	cQ = 0
	if fe&1 == cQ {
		cR = cQ
		goto cu
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(x)+49)))
	cR = ic
cu:
	id = *(*int32)(unsafe.Add(a, uint32(x)+44))
	fh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if e7&1 == 0 {
		cS = cQ
		goto cv
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(x)+50)))
	cS = ie
cv:
	fi = cO + id
	fj = fh + fa
	if fd == 1 {
		goto cw
	}
	bp = 0
	bq = ax
W:
	ii = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ij = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ff&1 != 0 {
		goto cx
	}
	br = aw
	bs = 0
X:
	fp = ii | fc
	if uint32(fi) < uint32(cO) {
		goto cy
	}
	cT = fi
cz:
	if uint32(fj) < uint32(fh) {
		goto cA
	}
	cU = fj
cB:
	fq = ij & e8
	fr = e9 + -28
	if fr != 0 {
		cN = cN + 28
		e7 = cS
		e8 = fq
		e9 = fr
		fa = cU
		cO = cT
		fb = cP
		fc = fp
		fd = bp
		fe = cR
		aw = br
		ff = bs
		ax = bq
		goto cs
	}
	fs = 0
	cV = cM + -28
	cW = cL + 24
	ft = fs
	fu = fs
cC:
	bt = *(*int32)(unsafe.Add(a, uint32(cW)))
	im = *(*int32)(unsafe.Add(a, uint32(bt)+36))
	fv = im | fu
	in = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	fw = in | ft
	io = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if io != 1 {
		goto Y
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if ip != 0 {
		goto Y
	}
	if cV != 0 {
		cV = cV + -28
		cW = cW + 28
		ft = fw
		fu = fv
		goto cC
	}
Y:
	fx = 0
	fy = fx
	bu = cM
	fz = fx
cD:
	bv = *(*int32)(unsafe.Add(a, uint32(cL+-4+bu)))
	iq = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	fA = iq | fy
	ir = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	fB = ir | fz
	is = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if is != 1 {
		goto Z
	}
	it = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if it != 0 {
		goto Z
	}
	if bu != 28 {
		fy = fA
		bu = bu + -28
		fz = fB
		goto cD
	}
Z:
	h = Fn12723(m, 52)
	a = m.M
	if h == 0 {
		goto cE
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+50)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(h)+49)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cT
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = fA
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fv
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = fB
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = fw
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	iY = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iY
	iu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iu
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
aa:
	m.G0 = b + 160
	return
ay:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8838(m, bl+4, cH, B)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	r = Fn12722(m, 52)
	a = m.M
	if r == 0 {
		goto cF
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = c3
	au = 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = c3
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = c3
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 0
	h0 = 257
	*(*uint16)(unsafe.Add(a, uint32(r)+49)) = uint16(h0)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	h1 = hZ ^ au
	*(*uint8)(unsafe.Add(a, uint32(r)+48)) = uint8(h1)
	e3 = r
	goto az
av:
	if B == 0 {
		goto ax
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	cH = hY
	goto ab
aw:
	e1 = Fn12728(m, e0, B)
	a = m.M
	if e1 != 0 {
		cH = e1
		goto ab
	}
	Fn8633(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = h9 + X*28
	iV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(bo))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = iX
	ia = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = ia
	e6 = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e6
	cK = e6
	goto y
aA:
	cJ = e5
	goto aB
aC:
	h8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = h8
	m.G0 = O + 16
	goto z
ac:
	Fn12726(m, fD)
	a = m.M
	goto aa
cr:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iZ = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i1
	ix = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ix
	fD = ay
	goto ac
cG:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = c5
	fC = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = fC
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fI
	*(*int64)(unsafe.Add(a, uint32(w))) = fI
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = c5
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = c5
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = bw
	*(*uint8)(unsafe.Add(a, uint32(w)+50)) = uint8(bw)
	*(*uint16)(unsafe.Add(a, uint32(w)+48)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if iv == bw {
		goto aa
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fD = iw
	goto ac
cq:
	w = Fn12723(m, 52)
	a = m.M
	if w != 0 {
		goto cG
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	fk = 0
	ig = *(*int32)(unsafe.Add(a, uint32(x)))
	if ig == fk {
		bp = fk
		bq = ax
		goto W
	}
	ih = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fl = ax + ih
	if uint32(fl) < uint32(ax) {
		goto cH
	}
	fm = fl
cI:
	bp = 1
	bq = fm
	goto W
cH:
	fm = -1
	goto cI
cx:
	fn = 0
	ik = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ik == fn {
		br = aw
		bs = fn
		goto X
	}
	il = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = il + aw
	br = fo
	bs = base.B2i32(uint32(aw) <= uint32(fo))
	goto X
cy:
	cT = -1
	goto cz
cA:
	cU = -1
	goto cB
cE:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bj, c2, b, k, ac, c3, c4, c5, aj, c6, c7, bk, bl, ad, c8, ae int32
	var aH, aI, aJ, c9, da, db, bm, bn, dc, s, af, bo, dd, de, aK, df int32
	var dg, T, u, bp, dh, bq, br, bs, t, aL, ak, al, am, bt, di, aM int32
	var bu, dj, bv, dk, dl, bw, r, bx, dm, aN, by, dn, bz, l, bA, do int32
	var U, dp, aO, bB, an, ao, dq, c, dr, v, ds, w, dt, x, bC, du int32
	var y, bD, aP, aQ, dv, g, O, V, P, bE, dw, bF, aR, bG, dx, bH int32
	var dy, dz, bI, aS, ap, dA, bJ, aT, dB, aU, bK, dC, z, dD, bL, dE int32
	var dF, dG, A, bM, aq, ar, dH, ag, dI, ah, dJ, dK, bN, bO, dL, B int32
	var dM, bP, as, at, bQ, dN, aV, bR, dO, bS, n, bT, dP, W, dQ, au int32
	var av, dR, d, dS, C, bU, dT, D, bV, aW, aX, dU, h, Q, R, S int32
	var dV, aY, aZ, bW, dW, bX, dX, dY, a0, a1, bY, a2, bZ, dZ, d0, d1 int32
	var a3, b0, d2, b1, o, b2, b3, d3, X, b4, a4, a5, d4, i, aw, ax int32
	var d5, e, d6, E, ai, d7, F, d8, G, b5, d9, H, ea, a6, eb, a7 int32
	var b6, ec, b7, ed, ee, ay, b8, b9, az, ef, a8, ca, eg, eh, ei, a9 int32
	var cb, ej, cc, p, cd, ek, Y, ce, ba, bb, el, j, aA, aB, em, f int32
	var en, I, cf, bc, eo, bd, be, cg, ch, ep, eq, J, ci, er, K, cj int32
	var ck, Z, aa, ab, cl, q, bf, cm, cn, es, et, eu, ev, L, ew, ex int32
	var N int32
	var ey, ez, eA, eB, co, aC, cp, bg, bh, eC, cq, aD, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, aE, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, aF, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aG, cV, cW, cX int64
	var cY, cZ, bi, c0, c1 int64
	bj = 0
	c2 = m.G0
	b = c2 - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(k) < uint32(ac) {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = c3
	aH = c4
	aI = 2
s:
	aJ = aI & 255
	switch aH {
	default:
		af = aJ
	case 1:
		goto t
	case 2:
		goto u
	}
f:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bo) <= uint32(af) {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	de = *(*int32)(unsafe.Add(a, uint32(dd+af<<2)))
	aK = de
w:
	if -1 < aK {
		T = aK
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn11535(m, b+64, b+72, aH, ae, aI)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if df != -1 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T = dg
x:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if u == k {
		goto y
	}
	bp = l1 + 352
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	bq = dh & 31
	br = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = k + -1
	aL = T
	ak = 0
	al = bj
	am = bj
z:
	if uint32(ac) <= uint32(t) {
		goto A
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+t))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bp+bt))))
	aM = aL&134217727 + di
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bu) <= uint32(aM) {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(dj+aM<<2)))
	if bv <= -1 {
		goto C
	}
	bw = 0
	r = bv
D:
	if bw&1 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
a:
	m.G0 = b + 80
	return
v:
	ex = m.G0
	N = ex - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	c1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = c1 | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = c1 | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if q == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bf
	eu = 3
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(eu)
	c0 = 32
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_wrap_i64(int64(uint64(bi)>>(uint(c0)%64)))&-256 | cl&255
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4967))<<(uint(c0)%64) | base.I64_extend_i32_u(b+64)
	ev = m.G0
	L = ev - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 16779917
	ew = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+28)) = uint16(ew)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = L + 12
	Fn11145(m, L+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cl = base.I32_wrap_i64(int64(uint64(bi) >> 32))
	q = Fn12723(m, 12)
	a = m.M
	bf = base.I32_wrap_i64(bi)
	cm = 2
	if uint32(cm) < uint32(bf) {
		goto J
	}
	cn = cm
K:
	switch cn {
	default:
	case 1:
		goto L
	case 2:
		goto I
	}
	if q == 0 {
		goto H
	}
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(es)
M:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	Fn12726(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
r:
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c5+k))))
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	ez = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	eA = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	eB = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if ey|ez|(eA|eB) == 0 {
		goto N
	}
	bk = b + 48
	bl = l1 + 608 + int32(uint32(aj)>>3)&16
	co = *(*int64)(unsafe.Add(a, uint32(bl)))
	aC = *(*int64)(unsafe.Add(a, uint32(bl+8)))
	ad = aj & 127
	if ad&64 == 0 {
		goto O
	}
	bg = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(ad+-64)) % 64))
	bh = 0
g:
	*(*int64)(unsafe.Add(a, uint32(bk))) = bg
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = bh
	eC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if eC&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aj)
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
		goto d
	}
N:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aj)+96)))
	ae = c6
	aH = c7
	aI = c8
	goto s
O:
	if ad == 0 {
		bg = co
		bh = aC
		goto g
	}
	cp = base.I64_extend_i32_u(ad)
	bg = aC<<(uint(base.I64_extend_i32_u(64-ad))%64) | int64(uint64(co)>>(uint(cp)%64))
	bh = int64(uint64(aC) >> (uint(cp) % 64))
	goto g
u:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if c9 == 1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	goto d
t:
	af = aJ + 6
	goto f
P:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	db = *(*int32)(unsafe.Add(a, uint32(da)+348))
	if !(uint32(db) <= uint32(ae)) {
		af = ae*6 + aJ + 12
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	bn = int32(1) << (uint(bm) % 32)
	if !(27 <= uint32(bm&31)) {
		aK = int32(int64(bn) | int64(int32(1073741824)))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(bn)
	dc = m.G0
	s = dc - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(s))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 72
	cq = 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cq)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cq)%64) | base.I64_extend_i32_u(s)
	Fn8594(m, 16780435, s+16, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if k != 0 {
		goto Q
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	aY = dV + 1
	aZ = aY + T&134217727
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bW) <= uint32(aZ) {
		goto R
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bX = *(*int32)(unsafe.Add(a, uint32(dW+aZ<<2)))
	if bX <= -1 {
		goto S
	}
	a0 = bX
	a1 = 0
T:
	if a1&1 == 0 {
		goto U
	}
	bY = Fn12723(m, 12)
	a = m.M
	if bY != 0 {
		cf = 0
		bc = bY
		goto h
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	goto a
V:
	if u != 0 {
		goto W
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	bF = dw + 1
	aR = bF + r&134217727
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bG) <= uint32(aR) {
		goto X
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bH = *(*int32)(unsafe.Add(a, uint32(dx+aR<<2)))
	if bH <= -1 {
		goto Y
	}
	bI = 0
	aS = bH
Z:
	if bI&1 == 0 {
		goto aa
	}
	ap = Fn12722(m, 12)
	a = m.M
	if ap != 0 {
		goto ab
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	goto a
e:
	if u == t {
		goto V
	}
	bE = t + -1
	if uint32(l4) <= uint32(bE) {
		t = bE
		aL = r
		ak = O
		al = V
		am = P
		goto z
	}
	goto ac
ad:
	bD = 0
	aP = 4
	aQ = 19774476
	dv = m.G0
	g = dv - 32
	m.G0 = g
	if uint32(U) < uint32(bD) {
		goto ae
	}
	if uint32(U) < uint32(aP) {
		goto af
	}
	cx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cx | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cx | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bC = 0
	du = m.G0
	y = du - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bC
	cw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cw | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cw | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dt = m.G0
	x = dt - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	cv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cv | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cv | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19774024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ds = m.G0
	w = ds - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aM
	cu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cu | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cu | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn11538(m, b+40, b+72, aL, bt<<8)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = dl
	r = dk
	goto D
E:
	if uint32(r) <= 134217727 {
		O = ak
		V = al
		P = am
		goto e
	}
	if r&134217728 != 0 {
		goto ah
	}
	if r&1073741824 != 0 {
		Q = ak
		R = al
		S = am
		goto b
	}
	if r&536870912 == 0 {
		O = ak
		V = al
		P = am
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
ah:
	bx = 0
	dm = *(*int32)(unsafe.Add(a, uint32(br)+348))
	if dm == 1 {
		aO = bx
		goto i
	}
	aN = int32(uint32(r&134217727) >> (uint(bq) % 32))
	by = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(by) <= uint32(aN) {
		goto ai
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bz = dn + aN<<3
	l = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if l == 0 {
		goto ag
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+8)))
	if do&2 == 0 {
		aO = bx
		goto i
	}
	if uint32(l) < 13 {
		goto aj
	}
	U = l + -13
	if uint32(U) <= 3 {
		goto ad
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bA)+21))
	aO = dp
i:
	bB = 1
	O = bB
	V = aO
	P = t + bB
	goto e
ai:
	dr = m.G0
	v = dr - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aN
	ct = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ct | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ct | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	an = 13
	ao = 19772416
	dq = m.G0
	c = dq - 32
	m.G0 = c
	if uint32(l) < uint32(an) {
		goto ak
	}
	if uint32(l) < uint32(l) {
		goto al
	}
	aD = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(an) <= uint32(l) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	cs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cs | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cs | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	cr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cr | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cr | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	cz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cz | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cz | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	cy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cy | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cy | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = 1
	bQ = 0
	dN = *(*int32)(unsafe.Add(a, uint32(br)+348))
	if dN == at {
		Q = at
		R = bQ
		S = as
		goto b
	}
	aV = int32(uint32(bP&134217727) >> (uint(bq) % 32))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bR) <= uint32(aV) {
		goto an
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bS = dO + aV<<3
	n = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if n == 0 {
		goto ao
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+8)))
	if dP&2 == 0 {
		Q = at
		R = bQ
		S = as
		goto b
	}
	if uint32(n) < 13 {
		goto ap
	}
	W = n + -13
	if uint32(W) <= 3 {
		goto aq
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bT)+21))
	Q = at
	R = dQ
	S = as
	goto b
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+64)
	dL = m.G0
	B = dL - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 16779917
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn11145(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if r&1073741824 != 0 {
		Q = O
		R = V
		S = P
		goto b
	}
	if O&1 == 0 {
		Q = O
		R = V
		S = P
		goto b
	}
	if uint32(P) <= uint32(u) {
		Q = O
		R = V
		S = P
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	goto a
l:
	Fn12726(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
m:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	if 1 < uint32(dJ) {
		goto ar
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bN = ah
	bO = dK
	goto l
n:
	if bM != 1 {
		goto at
	}
	ar = Fn12723(m, 12)
	a = m.M
	if ar == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = u
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(dH)
	bN = ar
	bO = u
	goto l
au:
	bM = 0
	aq = bL
	goto n
X:
	dG = m.G0
	A = dG - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aR
	cB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cB | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cB | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bJ = u + -1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bs+bJ))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bp+aT))))
	aU = r&134217727 + dB
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(aU) < uint32(bK) {
		goto av
	}
	dC = m.G0
	z = dC - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aU
	cA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cA | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cA | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn11538(m, b+24, b+72, r, bF<<16|1)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bI = dz
	aS = dy
	goto Z
aa:
	if aS&134217728 == 0 {
		goto k
	}
	bP = aS
	as = 0
	goto j
aw:
	ah = ap
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 0
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(dA)
	goto aw
av:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(dD+aU<<2)))
	if -1 < bL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn11538(m, b+32, b+72, r, aT<<8)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bM = dF
	aq = dE
	goto n
at:
	if aq&134217728 != 0 {
		bP = aq
		as = u
		goto j
	}
	if aq&536870912 == 0 {
		goto k
	}
	ag = Fn12722(m, 12)
	a = m.M
	if ag != 0 {
		goto ax
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ah = ag
	goto m
ax:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(aT)
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dI)
	goto ay
aq:
	bV = 0
	aW = 4
	aX = 19774476
	dU = m.G0
	h = dU - 32
	m.G0 = h
	if uint32(W) < uint32(bV) {
		goto az
	}
	if uint32(W) < uint32(aW) {
		goto aA
	}
	cG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cG | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cG | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bU = 0
	dT = m.G0
	D = dT - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bU
	cF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cF | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cF | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dS = m.G0
	C = dS - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aV
	cE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cE | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cE | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	au = 13
	av = 19772416
	dR = m.G0
	d = dR - 32
	m.G0 = d
	if uint32(n) < uint32(au) {
		goto aB
	}
	if uint32(n) < uint32(n) {
		goto aC
	}
	aE = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(au) <= uint32(n) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	cD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cD | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	cC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cC | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	cI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cI | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cI | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	cH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cH | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cH | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
o:
	Z = cj
	aa = ck
	ab = 0
	goto c
aE:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ci = 0
	er = m.G0
	K = er - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ci
	cZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cZ | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cZ | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	eq = m.G0
	J = eq - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a7
	cY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cY | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cY | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ep = *(*int32)(unsafe.Add(a, uint32(cg)+21))
	Z = ch
	aa = ep
	ab = 1
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bd
	Fn12726(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
h:
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(eo)
	bd = cf
	be = bc
	goto q
aH:
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ea+ai))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a6)+352)))
	a7 = T&134217727 + eb
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(b6) <= uint32(a7) {
		goto aG
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	b7 = *(*int32)(unsafe.Add(a, uint32(ec+a7<<2)))
	if b7 <= -1 {
		goto aI
	}
	ay = b7
	b8 = 0
aJ:
	if b8&1 == 0 {
		goto aK
	}
	b9 = Fn12723(m, 12)
	a = m.M
	if b9 != 0 {
		cf = k
		bc = b9
		goto h
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	b5 = 0
	d9 = m.G0
	H = d9 - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b5
	cR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cR | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cR | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	d8 = m.G0
	G = d8 - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aZ
	cQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cQ | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cQ | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ai = k + -1
	if uint32(ai) < uint32(ac) {
		goto aH
	}
	d7 = m.G0
	F = d7 - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	cP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cP | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cP | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19774008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn11538(m, b+8, b+72, T, aY<<16|1)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = dX
	a1 = dY
	goto T
U:
	if a0&134217728 == 0 {
		cj = a1
		ck = aY
		goto o
	}
	a2 = 1
	bZ = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+348))
	if d0 == a2 {
		Z = bZ
		aa = 0
		ab = a2
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	a3 = int32(uint32(a0&134217727) >> (uint(d1) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(b0) <= uint32(a3) {
		goto aM
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	b1 = d2 + a3<<3
	o = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if o == 0 {
		goto aL
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if d3&2 == b2 {
		Z = bZ
		aa = b2
		ab = a2
		goto c
	}
	if uint32(o) < 13 {
		goto aN
	}
	X = o + -13
	if 3 < uint32(X) {
		cg = b3
		ch = 0
		goto p
	}
	b4 = 0
	a4 = 4
	a5 = 19774476
	d4 = m.G0
	i = d4 - 32
	m.G0 = i
	if uint32(X) < uint32(b4) {
		goto aO
	}
	if uint32(X) < uint32(a4) {
		goto aP
	}
	cJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cJ | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cJ | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	d6 = m.G0
	E = d6 - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a3
	cO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cO | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cO | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aw = 13
	ax = 19772416
	d5 = m.G0
	e = d5 - 32
	m.G0 = e
	if uint32(o) < uint32(aw) {
		goto aQ
	}
	if uint32(o) < uint32(o) {
		goto aR
	}
	aF = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aw) <= uint32(o) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	cL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cL | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cL | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	cK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cK | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cK | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778741, i+16, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	cN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cN | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cN | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	cM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cM | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cM | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn11538(m, b+16, b+72, T, a6<<8)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = ed
	b8 = ee
	goto aJ
aK:
	if ay&134217728 != 0 {
		goto aT
	}
	if ay&536870912 == 0 {
		cj = k
		ck = ai
		goto o
	}
	az = Fn12723(m, 12)
	a = m.M
	if az == 0 {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(az)+1)) = uint8(a6)
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(ef)
	bd = ai
	be = az
	goto q
aT:
	a8 = 1
	ca = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+348))
	if eh == a8 {
		Z = k
		aa = ca
		ab = a8
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	a9 = int32(uint32(ay&134217727) >> (uint(ei) % 32))
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(cb) <= uint32(a9) {
		goto aU
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	cc = ej + a9<<3
	p = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if p == 0 {
		goto aF
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+8)))
	if ek&2 == 0 {
		Z = k
		aa = ca
		ab = a8
		goto c
	}
	if uint32(p) < 13 {
		goto aV
	}
	Y = p + -13
	if 3 < uint32(Y) {
		cg = cd
		ch = k
		goto p
	}
	ce = 0
	ba = 4
	bb = 19774476
	el = m.G0
	j = el - 32
	m.G0 = j
	if uint32(Y) < uint32(ce) {
		goto aW
	}
	if uint32(Y) < uint32(ba) {
		goto aX
	}
	cS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cS | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cS | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	en = m.G0
	I = en - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a9
	cX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cX | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cX | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	aA = 13
	aB = 19772416
	em = m.G0
	f = em - 32
	m.G0 = f
	if uint32(p) < uint32(aA) {
		goto aY
	}
	if uint32(p) < uint32(p) {
		goto aZ
	}
	aG = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aA) <= uint32(p) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aG | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aG | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	cU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cU | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cU | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	cT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cT | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cT | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778741, j+16, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aG | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aG | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	cW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cW | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cW | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	cV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cV | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cV | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if q == 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(cl)
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(et)
	goto M
J:
	cn = bf + -3
	goto K
}
