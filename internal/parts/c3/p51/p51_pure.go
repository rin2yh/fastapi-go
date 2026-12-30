//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p50"
	"unsafe"
)

func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, iV, b, eg, co, eh, c4, ei, c5, ej, c6, ek, iW, el, iX, c7 int32
	var em, c8, en, c9, eo, cp, iY, iZ, i0, i1, ep, i2, eq, er, da, db int32
	var i3, dc, dd, ar, as, i4, i5, i6, i7, es, i8, et, at, eu, de, i9 int32
	var ev, ja, jb, c, ew, jc, by, jd, ex, je, jf, jg, jh, ji, df, ey int32
	var ez, jj, dg, jk, bz, eA, eB, jl, jm, jn, eC, Y, eD, jo, jp, bA int32
	var bB, eE, eF, dh, di, eG, eH, B, Z, cq, cr, eI, au, eJ, eK, eL int32
	var eM, eN, eO, av, eP, eQ, eR, eS, x, eT, jq, jr, d, eU, js, dj int32
	var jt, bC, eV, eW, ju, jv, jw, eX, u, eY, n, eZ, jx, jy, jz, jA int32
	var dk, jB, jC, jD, jE, aw, e0, e1, jF, jG, dl, dm, e2, e3, e4, e5 int32
	var ax, e6, e7, bD, ay, e8, e9, fa, fb, fc, fd, fe, f, C, ff, fg int32
	var aa, cs, o, l, v, az, fh, jH, jI, bE, bF, fi, fj, dn, do, fk int32
	var fl, D, ab, ct, cu, fm, g, fn, fo, fp, fq, fr, fs, ft, fu, jJ int32
	var dp, jK, bG, fv, fw, jL, jM, jN, fx, p, fy, jO, dq, jP, bH, fz int32
	var fA, jQ, jR, jS, fB, ac, fC, bI, fD, fE, jT, jU, dr, ds, fF, fG int32
	var fH, fI, aA, bJ, fJ, fK, h, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var aB, e, fU, fV, fW, fX, fY, fZ, jV, jW, bK, bL, f0, f1, dt, du int32
	var f2, f3, E, ad, cv, cw, f4, i, f5, f6, f7, f8, f9, ga, gb, q int32
	var gc, jX, jY, jZ, j0, dv, j1, j2, j3, j4, ae, gd, ge, gf, gg, gh int32
	var gi, gj, j5, j6, j7, j8, dw, j9, ka, kb, kc, y, gk, kd, dx, ke int32
	var bM, gl, gm, kf, kg, kh, gn, z, ki, kj, dy, dz, gp, gq, gr, gs int32
	var gt, bN, gu, aC, aD, gv, gw, gx, gy, gz, gA, aE, dA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, kk, kl, k, gK, F, gL, r, gM, km, kn int32
	var ko, kp, dB, kq, kr, ks, kt, af, gN, gO, s, dC, gP, gQ, gR, gS int32
	var gT, ku, kv, bO, bP, gU, gV, dD, dE, gW, gX, G, ag, cx, cy, gY int32
	var j, gZ, g0, g1, g2, kw, bQ, kx, g3, ky, kz, kA, kB, kC, dF, g4 int32
	var kD, kE, H, kF, kG, dG, dH, g5, g6, g7, g8, g9, dI, bR, ha, aF int32
	var hb, hc, hd, ah, he, hf, hg, hh, kH, kI, aG, cz, hi, hj, hk, hl int32
	var hm, kJ, kK, I, kL, kM, dJ, dK, hn, ho, hp, hq, bS, hr, dL, hs int32
	var aH, ht, hu, ai, hv, hw, hx, hy, kN, kO, aI, cA, hz, hA, hB, hC int32
	var hD, hE, J, hF, aJ, aK, hG, hH, dM, dN, dO, dP, cB, cC, dQ, dR int32
	var dS, dT, dU, dV, cD, dW, bT, cE, cF, bU, cG, cH, cI, cJ, cK, cL int32
	var cM, hI, hJ, dX, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, hK, hL int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, A, w, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, hM, hN, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, hO, hP, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, hQ, hR, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, hS, ea, eb, ec, ed, ee, cf int32
	var aj, ak, al, am, an, ao, ap, aq, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var cg, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ii, ij, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, X, t, cX, iE, iF, cY, iG, iH, cZ, iI, iJ, ch, c0 int32
	var kP, kQ, kR, c1, iK, iL, c2, iM, iN, c3, iO, iP, iQ, ci, cj int32
	var kS, kT int64
	var kU, kV, kW, iR, ck, kX, iS, cl, kY, iT, cm, kZ, iU, cn, k0, k1 float64
	_, _ = i0, kR
	ef = 0
	iV = m.G0
	b = iV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	eg = m.G1
	kS = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kT
	if l3 == ef {
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto g
	}
	if co == 0 {
		goto aa
	}
	eh = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp + 51828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp + 21920
	iY = m.G12
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, cp+104287, b)
	a = m.M
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c2 == 0 {
		goto t
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iM {
		goto t
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = iN
	if iN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c3 == 0 {
		goto u
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iO {
		goto u
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = iP
	if iP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
u:
	iQ = m.G1
	Fn3622(m, iQ+51814, 625, iQ+2194)
	a = m.M
	ci = 0
	cj = b
i:
	m.G0 = cj + 96
	return ci
g:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c1 == 0 {
		goto h
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iK {
		goto h
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iL
	if iL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0 + 51828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0 + 21920
	kP = m.G12
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, c0+104287, b+32)
	a = m.M
	goto g
bj:
	ch = as + 2
	goto d
bk:
	ch = as + 3
	goto d
bl:
	ch = l2 + db
	goto d
j:
	i8 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	de = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i9 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ev == 0 {
		goto bm
	}
	ja = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, de, et)
	a = m.M
	c = ja
bn:
	if c != 0 {
		goto bo
	}
	ew = m.G1
	Fn3622(m, ew+51814, 641, ew+2194)
	a = m.M
	X = 0
	t = b
k:
	cX = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if cX == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
v:
	cY = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cY == 0 {
		goto w
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iG {
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iH
	if iH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if cZ == 0 {
		ci = X
		cj = t
		goto i
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iI {
		ci = X
		cj = t
		goto i
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iJ
	if iJ != 0 {
		ci = X
		cj = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	ci = X
	cj = t
	goto i
ad:
	eq = 3
	er = l2 & eq
	if er == eq {
		dd = l2
		goto bp
	}
	da = b + 80 + l2<<2
	db = 0
bq:
	i3 = *(*int32)(unsafe.Add(a, uint32(da)))
	if i3 == 0 {
		goto bl
	}
	dc = db + 1
	if er^dc != 3 {
		da = da + 4
		db = dc
		goto bq
	}
	dd = l2 + dc
bp:
	if uint32(l2) < 3 {
		goto j
	}
	ar = b + 80 + dd<<2
	as = dd
br:
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if i4 == 0 {
		ch = as
		goto d
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if i5 != 0 {
		goto bs
	}
	ch = as + 1
	goto d
bg:
	i1 = m.G1
	ep = 0
	i2 = Fn3708(m, l3, eh, b+64, b+80, l2, co, i1+51828, ep)
	a = m.M
	if i2 < ep {
		goto g
	}
	goto ad
aa:
	if l2 != 3 {
		goto bi
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = em + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	en = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < en {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = en + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c9
	goto j
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ek {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ek + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	iW = m.G1
	el = 0
	iX = Fn3708(m, l3, eh, b+64, b+80, l2, co, iW+51828, el)
	a = m.M
	if iX < el {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ad
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ej {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ej + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	goto ab
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ei {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ei + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	goto ac
bs:
	i6 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if i6 == 0 {
		goto bj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if i7 == 0 {
		goto bk
	}
	es = as + 4
	if es != 3 {
		ar = ar + 16
		as = es
		goto br
	}
	goto j
bm:
	jb = m.Env.PyObject_GetAttr(m, de, et)
	a = m.M
	c = jb
	goto bn
bo:
	jc = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[3])))
	jd = m.G5
	if by == jd {
		goto ae
	}
	ex = *(*int32)(unsafe.Add(a, uint32(at)+4))
	je = m.G29
	if ex != je {
		goto bz
	}
	kU = *(*float64)(unsafe.Add(a, uint32(at)+8))
	kV = *(*float64)(unsafe.Add(a, uint32(by)+8))
	if base.F64_le(kU, kV) != 0 {
		goto x
	}
bA:
	eT = 0
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[4])))
	d = Fn3809(m, jr, at, float64(0.5))
	a = m.M
	if d != 0 {
		goto bB
	}
	ec = 645
	ed = 0
	ee = eT
af:
	cf = 0
	aj = ec
	ak = cf
	al = ed
	am = cf
	an = cf
	ao = cf
	ap = cf
	aq = ee
b:
	hT = 0
	hU = aj
	hV = ak
	hW = al
	hX = am
	hY = an
	hZ = ao
	h0 = ap
	h1 = aq
	h2 = hT
	h3 = hT
bC:
	h4 = m.G1
	Fn3622(m, h4+51814, hU, h4+2194)
	a = m.M
	h5 = c
	h6 = b
	h7 = hV
	h8 = hW
	h9 = hX
	ia = hY
	ib = hZ
	ic = h0
	id = h1
	ie = h2
	ig = h3
bD:
	ih = 0
	cg = h5
	bm = ih
	bn = h6
	bo = h7
	bp = h8
	bq = h9
	br = ia
	bs = ib
	bt = ic
	bu = id
	bv = ie
	bw = ig
	bx = ih
ag:
	ii = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ii {
		goto ah
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij
	if ij != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ah:
	if bp == 0 {
		goto y
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ik {
		goto y
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = il
	if il != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	if bu == 0 {
		goto z
	}
	im = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < im {
		goto z
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = in
	if in != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
z:
	if bt == 0 {
		goto A
	}
	io = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < io {
		goto A
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ip
	if ip != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iq {
		goto B
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ir
	if ir != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	if br == 0 {
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < is {
		goto C
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = it
	if it != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	if bq == 0 {
		goto D
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iu {
		goto D
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iv
	if iv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
D:
	if bo == 0 {
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iw {
		goto E
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ix
	if ix != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iy {
		goto F
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iz
	if iz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	if bw == 0 {
		goto G
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iA {
		goto G
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iB
	if iB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
G:
	if bx == 0 {
		X = bm
		t = bn
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iC {
		X = bm
		t = bn
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iD
	if iD != 0 {
		X = bm
		t = bn
		goto k
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	X = bm
	t = bn
	goto k
H:
	ec = ea
	ed = eb
	ee = 0
	goto af
ai:
	ec = 646
	ed = d
	ee = eT
	goto af
c:
	hS = m.G1
	Fn3622(m, hS+51814, be, hS+2194)
	a = m.M
	h5 = ba
	h6 = bb
	h7 = bc
	h8 = bd
	h9 = bf
	ia = bg
	ib = bh
	ic = bi
	id = bj
	ie = bk
	ig = bl
	goto bD
l:
	hQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hQ {
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		be = a1
		bf = a2
		bg = a3
		bh = a4
		bi = a5
		bj = a6
		bk = a7
		bl = a8
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hR
	if hR != 0 {
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		be = a1
		bf = a2
		bg = a3
		bh = a4
		bi = a5
		bj = a6
		bk = a7
		bl = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ba = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = a5
	bj = a6
	bk = a7
	bl = a8
	goto c
m:
	if ce == 0 {
		ba = c
		bb = b
		bc = b4
		bd = b5
		be = b6
		bf = b7
		bg = b8
		bh = b9
		bi = ca
		bj = cb
		bk = cc
		bl = cd
		goto c
	}
	aX = c
	aY = b
	aZ = b4
	a0 = b5
	a1 = b6
	a2 = b7
	a3 = b8
	a4 = b9
	a5 = ca
	a6 = cb
	a7 = cc
	a8 = cd
	a9 = ce
	goto l
n:
	hO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hO {
		b4 = aM
		b5 = aN
		b6 = aO
		b7 = aP
		b8 = aQ
		b9 = aR
		ca = aS
		cb = aT
		cc = aU
		cd = aV
		ce = aW
		goto m
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hP
	if hP != 0 {
		b4 = aM
		b5 = aN
		b6 = aO
		b7 = aP
		b8 = aQ
		b9 = aR
		ca = aS
		cb = aT
		cc = aU
		cd = aV
		ce = aW
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	b4 = aM
	b5 = aN
	b6 = aO
	b7 = aP
	b8 = aQ
	b9 = aR
	ca = aS
	cb = aT
	cc = aU
	cd = aV
	ce = aW
	goto m
aj:
	if dY == 0 {
		b4 = dZ
		b5 = d0
		b6 = d1
		b7 = d2
		b8 = d3
		b9 = d4
		ca = d5
		cb = d6
		cc = d7
		cd = d8
		ce = d9
		goto m
	}
	aL = dY
	aM = dZ
	aN = d0
	aO = d1
	aP = d2
	aQ = d3
	aR = d4
	aS = d5
	aT = d6
	aU = d7
	aV = d8
	aW = d9
	goto n
a:
	hM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hM {
		goto ak
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hN
	if hN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	dY = K
	dZ = L
	d0 = P
	d1 = Q
	d2 = R
	d3 = S
	d4 = T
	d5 = U
	d6 = V
	d7 = W
	d8 = N
	d9 = O
	goto aj
o:
	A = 0
	if bV == A {
		dY = bW
		dZ = A
		d0 = bX
		d1 = bY
		d2 = bZ
		d3 = b0
		d4 = b1
		d5 = b2
		d6 = b3
		d7 = A
		d8 = A
		d9 = A
		goto aj
	}
	w = bV
	K = bW
	L = A
	N = A
	O = A
	P = bX
	Q = bY
	R = bZ
	S = b0
	T = b1
	U = b2
	V = b3
	W = A
	goto a
al:
	hK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hK {
		bV = cN
		bW = cO
		bX = cQ
		bY = cR
		bZ = cS
		b0 = cT
		b1 = cU
		b2 = cV
		b3 = cW
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hL
	if hL != 0 {
		bV = cN
		bW = cO
		bX = cQ
		bY = cR
		bZ = cS
		b0 = cT
		b1 = cU
		b2 = cV
		b3 = cW
		goto o
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	bV = cN
	bW = cO
	bX = cQ
	bY = cR
	bZ = cS
	b0 = cT
	b1 = cU
	b2 = cV
	b3 = cW
	goto o
I:
	hI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hI {
		goto am
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hJ
	if hJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
am:
	dX = 0
	if cF == dX {
		bV = cE
		bW = dX
		bX = cG
		bY = cH
		bZ = cI
		b0 = cJ
		b1 = cK
		b2 = cL
		b3 = cM
		goto o
	}
	cN = cE
	cO = dX
	cP = cF
	cQ = cG
	cR = cH
	cS = cI
	cT = cJ
	cU = cK
	cV = cL
	cW = cM
	goto al
x:
	ez = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[5])))
	dg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[6])))
	jk = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, jj, dg, jk)
	a = m.M
	if bz == 0 {
		goto bE
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eA {
		Y = bz
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eA + 1
	Y = bz
an:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
bF:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jp = m.G21
	if jo == jp {
		goto bG
	}
	B = 0
	Z = c
	cq = b + 68
	cr = -2147483648
J:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	au = Fn3608(m, Z, cq, cr)
	a = m.M
	if B == eI {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto ao
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	if au != 0 {
		goto bH
	}
	eO = 0
bI:
	av = 0
	cE = 0
	cF = eO
	bU = Y
	cG = av
	cH = 643
	cI = av
	cJ = av
	cK = av
	cL = av
	cM = av
	goto I
ap:
	ey = 0
	if ey <= df {
		goto bJ
	}
	ea = 642
	eb = ey
	goto H
ae:
	jh = m.Env.PyObject_RichCompare(m, at, by, int32(1))
	a = m.M
	ji = Fn3714(m, jh)
	a = m.M
	df = ji
	goto ap
bz:
	jf = m.G28
	if ex != jf {
		goto ae
	}
	if at == by {
		goto x
	}
	jg = Fn3780(m, at, by)
	a = m.M
	df = jg
	goto ap
bJ:
	if df == 0 {
		goto bA
	}
	goto x
aq:
	ea = 643
	eb = 0
	goto H
bE:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bK
	}
	jl = m.G16
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, eB, jm)
	a = m.M
	if jn == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	eC = Fn3625(m, dg)
	a = m.M
	if eC == 0 {
		goto aq
	}
	Y = eC
	goto an
bG:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eE {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eE + 1
bL:
	eF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eF + 1
bM:
	dh = 1
	di = b + 64
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		B = bB
		Z = bA
		cq = di
		cr = dh
		goto J
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		B = bB
		Z = bA
		cq = di
		cr = dh
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = bB
	Z = bA
	cq = di
	cr = dh
	goto J
bN:
	eP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eP {
		goto ar
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eQ
	if eQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	eR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	x = 0
	cg = c
	bm = eN
	bn = b
	bo = x
	bp = 0
	bq = x
	br = x
	bs = x
	bt = x
	bu = x
	bv = x
	bw = x
	bx = x
	goto ag
bH:
	eN = Fn3749(m, Y, au, 0)
	a = m.M
	if eN != 0 {
		goto bN
	}
	eO = au
	goto bI
bB:
	eU = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[5])))
	dj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[7])))
	jt = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, js, dj, jt)
	a = m.M
	if bC == 0 {
		goto bO
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eV {
		u = bC
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eV + 1
	u = bC
at:
	eY = 0
	n = Fn3749(m, d, d, eY)
	a = m.M
	if n != 0 {
		goto bP
	}
	dW = 0
au:
	bT = 0
	cE = dW
	cF = eY
	bU = u
	cG = d
	cH = 646
	cI = bT
	cJ = bT
	cK = bT
	cL = bT
	cM = bT
	goto I
bO:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto bQ
	}
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, eW, jv)
	a = m.M
	if jw == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eX = Fn3625(m, dj)
	a = m.M
	if eX == 0 {
		goto ai
	}
	u = eX
	goto at
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jx = m.G29
	jy = m.G1
	if eZ != jx {
		goto bR
	}
	kW = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ck = kW
p:
	jE = m.Env.PyFloat_FromDouble(m, base.F64_add(ck, float64(1)))
	a = m.M
	aw = jE
bS:
	if aw == 0 {
		dW = n
		goto au
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	jF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jG = m.G21
	if jF == jG {
		goto bT
	}
	ax = 0
	e6 = b + 68
	e7 = -2147483647
	bD = u
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = Fn3608(m, bD, e6, e7)
	a = m.M
	if ax == 0 {
		goto L
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e8 {
		goto L
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e9
	if e9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	fc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fc {
		goto ax
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fd
	if fd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ax:
	if ay != 0 {
		goto bV
	}
	ea = 646
	eb = d
	goto H
bR:
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[8])))
	jA = m.G28
	if eZ != jA {
		goto bW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dk&1 != 0 {
		ck = float64(0)
		goto p
	}
	if 15 < uint32(dk) {
		goto bX
	}
	jB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = base.F64_convert_i32_s(jB * (1 - dk&2))
	goto p
bW:
	jD = m.Env.PyNumber_Add(m, jz, n)
	a = m.M
	aw = jD
	goto bS
bX:
	iR = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(iR, float64(-1)) != 0 {
		ck = iR
		goto p
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		ck = float64(-1)
		goto p
	}
	dW = n
	goto au
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < e2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = e2 + 1
bY:
	e3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < e3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = e3 + 1
bZ:
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e4 {
		goto ay
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e5
	if e5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	ax = dm
	e6 = b + 64
	e7 = 2
	bD = dl
	goto bU
bV:
	fe = 0
	f = Fn3720(m, d, ay, fe)
	a = m.M
	if f == 0 {
		C = 0
		aL = ay
		aM = C
		aN = d
		aO = 646
		aP = C
		aQ = C
		aR = C
		aS = C
		aT = C
		aU = C
		aV = C
		aW = fe
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		goto az
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fg
	if fg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	aa = b + 68
	cs = 0
	o = cs
	l = cs
	v = cs
	az = cs
b0:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
b1:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = m.G21
	if jH == jI {
		goto b2
	}
	D = 0
	ab = c
	ct = -2147483648
	cu = aa
M:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	g = Fn3608(m, ab, cu, ct)
	a = m.M
	if D == fm {
		goto N
	}
	fn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fn {
		goto N
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fo
	if fo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aA
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	fr = 0
	if g != 0 {
		goto b3
	}
	aj = 649
	ak = fr
	al = d
	am = l
	an = o
	ao = v
	ap = az
	aq = f
	goto b
aB:
	aj = 650
	ak = fr
	al = d
	am = l
	an = o
	ao = v
	ap = g
	aq = f
	goto b
aC:
	cD = 0
	aL = p
	aM = cD
	aN = d
	aO = 650
	aP = l
	aQ = o
	aR = v
	aS = g
	aT = f
	aU = cD
	aV = cD
	aW = cD
	goto n
O:
	aL = dQ
	aM = dR
	aN = d
	aO = dS
	aP = i
	aQ = e
	aR = h
	aS = g
	aT = f
	aU = dT
	aV = dU
	aW = dV
	goto n
aD:
	cC = 0
	dQ = q
	dR = cC
	dS = 654
	dT = cC
	dU = cC
	dV = cC
	goto O
P:
	cB = 0
	w = dN
	K = cB
	L = dO
	N = cB
	O = cB
	P = d
	Q = dP
	R = i
	S = e
	T = h
	U = g
	V = f
	W = cB
	goto a
aE:
	dM = 0
	ba = c
	bb = b
	bc = dM
	bd = d
	be = hH
	bf = i
	bg = e
	bh = h
	bi = g
	bj = f
	bk = dM
	bl = dM
	goto c
aF:
	hH = 654
	goto aE
aG:
	dN = y
	dO = 0
	dP = 654
	goto P
b4:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[8])))
	k = Fn3809(m, kl, f, float64(1))
	a = m.M
	if k != 0 {
		goto b5
	}
	hH = 657
	goto aE
b2:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fi {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fi + 1
b6:
	fj = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fj {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fj + 1
b7:
	dn = 1
	do = b + 64
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		D = bF
		ab = bE
		ct = dn
		cu = do
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		D = bF
		ab = bE
		ct = dn
		cu = do
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = bF
	ab = bE
	ct = dn
	cu = do
	goto M
b3:
	if az == 0 {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fs {
		goto Q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	fu = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[5])))
	dp = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[9])))
	jK = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, dp, jK)
	a = m.M
	if bG == 0 {
		goto b8
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fv {
		p = bG
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fv + 1
	p = bG
aH:
	fy = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[5])))
	dq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[10])))
	jP = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, jO, dq, jP)
	a = m.M
	if bH == 0 {
		goto b9
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fz {
		ac = bH
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fz + 1
	ac = bH
aI:
	fC = 0
	bI = Fn3749(m, ac, g, fC)
	a = m.M
	if bI != 0 {
		goto ca
	}
	cN = fC
	cO = p
	cP = ac
	cQ = d
	cR = 650
	cS = l
	cT = o
	cU = v
	cV = g
	cW = f
	goto al
b8:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cb
	}
	jL = m.G16
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, fw, jM)
	a = m.M
	if jN == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fx = Fn3625(m, dp)
	a = m.M
	if fx == 0 {
		goto aB
	}
	p = fx
	goto aH
b9:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cc
	}
	jQ = m.G16
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, fA, jR)
	a = m.M
	if jS == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fB = Fn3625(m, dq)
	a = m.M
	if fB == 0 {
		goto aC
	}
	ac = fB
	goto aI
ca:
	fD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	jT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jU = m.G21
	if jT == jU {
		goto cd
	}
	aA = 0
	bJ = p
	fJ = -2147483647
	fK = aa
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	h = Fn3608(m, bJ, fK, fJ)
	a = m.M
	if aA == 0 {
		goto R
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fL {
		goto R
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fM
	if fM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aK:
	fP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fP {
		goto aL
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ
	if fQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aL:
	if h != 0 {
		goto cf
	}
	aj = 650
	ak = 0
	al = d
	am = l
	an = o
	ao = v
	ap = g
	aq = f
	goto b
cd:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fF + 1
cg:
	fG = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fG + 1
ch:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fH {
		goto aM
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	if fI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aM:
	aA = ds
	bJ = dr
	fJ = 2
	fK = b + 64
	goto ce
cf:
	if v == 0 {
		goto S
	}
	fR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	fT = 0
	aB = Fn3720(m, f, h, fT)
	a = m.M
	if aB == 0 {
		aj = 652
		ak = fT
		al = d
		am = l
		an = o
		ao = h
		ap = g
		aq = f
		goto b
	}
	e = m.Env.PyNumber_TrueDivide(m, h, aB)
	a = m.M
	if e == 0 {
		fU = 0
		cE = fU
		cF = fU
		bU = aB
		cG = d
		cH = 652
		cI = l
		cJ = o
		cK = h
		cL = g
		cM = f
		goto I
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fV {
		goto aN
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	if fW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	if o == 0 {
		goto T
	}
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto T
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ + 1
ci:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = m.G21
	if jV == jW {
		goto cj
	}
	E = 0
	ad = c
	cv = -2147483648
	cw = aa
U:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	i = Fn3608(m, ad, cw, cv)
	a = m.M
	if E == f4 {
		goto V
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f5 {
		goto V
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f6
	if f6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aO
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aO:
	if i != 0 {
		goto ck
	}
	aj = 653
	ak = 0
	al = d
	am = l
	an = e
	ao = h
	ap = g
	aq = f
	goto b
cj:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = f0 + 1
cl:
	f1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f1 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f1 + 1
cm:
	dt = 1
	du = b + 64
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		E = bL
		ad = bK
		cv = dt
		cw = du
		goto U
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		E = bL
		ad = bK
		cv = dt
		cw = du
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = bL
	ad = bK
	cv = dt
	cw = du
	goto U
ck:
	if l == 0 {
		goto W
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f9 {
		goto W
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ga
	if ga != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	gb = 0
	q = Fn3749(m, e, e, gb)
	a = m.M
	if q == 0 {
		aj = 654
		ak = gb
		al = d
		am = i
		an = e
		ao = h
		ap = g
		aq = f
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jX = m.G29
	jY = m.G1
	if gc != jX {
		goto cn
	}
	kX = *(*float64)(unsafe.Add(a, uint32(q)+8))
	cl = kX
q:
	j4 = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), cl))
	a = m.M
	ae = j4
co:
	if ae == 0 {
		goto aD
	}
	gd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gd {
		goto aP
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ge
	if ge != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	gf = 0
	gg = Fn3763(m, i, ae)
	a = m.M
	if gf <= gg {
		goto cp
	}
	dN = ae
	dO = gf
	dP = 654
	goto P
cn:
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[8])))
	j0 = m.G28
	if gc != j0 {
		goto cq
	}
	dv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dv&1 == 0 {
		goto cr
	}
	cl = float64(0)
	goto q
cs:
	cl = float64(-1)
	goto q
cq:
	j3 = m.Env.PyNumber_Subtract(m, jZ, q)
	a = m.M
	ae = j3
	goto co
cr:
	if !(15 < uint32(dv)) {
		j1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
		cl = base.F64_convert_i32_s(j1 * (1 - dv&2))
		goto q
	}
	iS = m.Env.PyLong_AsDouble(m, q)
	a = m.M
	if base.F64_ne(iS, float64(-1)) != 0 {
		cl = iS
		goto q
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto cs
	}
	goto aD
cp:
	gh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gh {
		goto aQ
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gi
	if gi != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	if gg != 0 {
		goto aR
	}
	gj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G29
	j6 = m.G1
	if gj != j5 {
		goto ct
	}
	kY = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cm = kY
r:
	kc = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), cm))
	a = m.M
	y = kc
cu:
	if y == 0 {
		goto aF
	}
	gk = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[5])))
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[11])))
	ke = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, kd, dx, ke)
	a = m.M
	if bM == 0 {
		goto cv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gl {
		z = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gl + 1
	z = bM
aS:
	ki = *(*int32)(unsafe.Add(a, uint32(z)+4))
	kj = m.G21
	if ki == kj {
		goto cw
	}
	gt = -2147483647
	bN = z
	gu = aa
	aC = 0
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = Fn3608(m, bN, gu, gt)
	a = m.M
	if aC == 0 {
		goto X
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gv {
		goto X
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gw
	if gw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	gx = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gx {
		goto aT
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gy
	if gy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aT:
	gz = 654
	if aD != 0 {
		goto cy
	}
	dN = y
	dO = 0
	dP = gz
	goto P
aR:
	goto b4
ct:
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[8])))
	j8 = m.G28
	if gj != j8 {
		goto cz
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw&1 == 0 {
		goto cA
	}
	cm = float64(0)
	goto r
cB:
	cm = float64(-1)
	goto r
cz:
	kb = m.Env.PyNumber_Subtract(m, j7, e)
	a = m.M
	y = kb
	goto cu
cA:
	if !(15 < uint32(dw)) {
		j9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		cm = base.F64_convert_i32_s(j9 * (1 - dw&2))
		goto r
	}
	iT = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(iT, float64(-1)) != 0 {
		cm = iT
		goto r
	}
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto cB
	}
	goto aF
cv:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto cC
	}
	kf = m.G16
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gm, kg)
	a = m.M
	if kh == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	gn = Fn3625(m, dx)
	a = m.M
	if gn == 0 {
		goto aG
	}
	z = gn
	goto aS
cw:
	dy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = gp + 1
cD:
	gq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gq + 1
cE:
	gr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gr {
		goto aU
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gs
	if gs != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	gt = 2
	bN = dy
	gu = b + 64
	aC = dz
	goto cx
cy:
	gA = 0
	aE = Fn3749(m, y, aD, gA)
	a = m.M
	if aE == 0 {
		dA = 0
		w = y
		K = aD
		L = gA
		N = dA
		O = dA
		P = d
		Q = gz
		R = i
		S = e
		T = h
		U = g
		V = f
		W = dA
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	gD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aW:
	gF = 0
	gG = Fn3799(m, i, aE)
	a = m.M
	if !(gF <= gG) {
		gH = 0
		aX = c
		aY = b
		aZ = gF
		a0 = d
		a1 = 654
		a2 = i
		a3 = e
		a4 = h
		a5 = g
		a6 = f
		a7 = gH
		a8 = gH
		a9 = aE
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gI {
		goto aX
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gJ
	if gJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aX:
	if gG == 0 {
		o = e
		l = i
		v = h
		az = g
		goto b0
	}
	goto aR
b5:
	gK = 0
	F = Fn3720(m, k, h, gK)
	a = m.M
	if F == 0 {
		ba = c
		bb = b
		bc = k
		bd = d
		be = 658
		bf = i
		bg = e
		bh = h
		bi = g
		bj = f
		bk = gK
		bl = 0
		goto c
	}
	gL = 0
	r = Fn3749(m, k, h, gL)
	a = m.M
	if r == 0 {
		aX = c
		aY = b
		aZ = k
		a0 = d
		a1 = 658
		a2 = i
		a3 = e
		a4 = h
		a5 = g
		a6 = f
		a7 = gL
		a8 = 0
		a9 = F
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	km = m.G29
	kn = m.G1
	if gM != km {
		goto cF
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(r)+8))
	cn = kZ
s:
	kt = m.Env.PyFloat_FromDouble(m, base.F64_add(cn, float64(1)))
	a = m.M
	af = kt
cG:
	if af == 0 {
		goto aY
	}
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		goto aZ
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	s = m.Env.PyNumber_TrueDivide(m, F, af)
	a = m.M
	if s != 0 {
		goto cH
	}
	dC = 0
	w = af
	K = dC
	L = k
	N = dC
	O = F
	P = d
	Q = 658
	R = i
	S = e
	T = h
	U = g
	V = f
	W = dC
	goto a
aY:
	hG = 0
	dQ = r
	dR = k
	dS = 658
	dT = hG
	dU = hG
	dV = F
	goto O
cF:
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[8])))
	kp = m.G28
	if gM != kp {
		goto cI
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dB&1 != 0 {
		cn = float64(0)
		goto s
	}
	if 15 < uint32(dB) {
		goto cJ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = base.F64_convert_i32_s(kq * (1 - dB&2))
	goto s
cI:
	ks = m.Env.PyNumber_Add(m, ko, r)
	a = m.M
	af = ks
	goto cG
cJ:
	iU = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		cn = iU
		goto s
	}
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr == 0 {
		cn = float64(-1)
		goto s
	}
	goto aY
cH:
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gP {
		goto a0
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gQ
	if gQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	gR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gR {
		goto a1
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	if gS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a1:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gT + 1
cK:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = m.G21
	if ku == kv {
		goto cL
	}
	G = 0
	ag = c
	cx = -2147483648
	cy = aa
Y:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	j = Fn3608(m, ag, cy, cx)
	a = m.M
	if G == gY {
		goto Z
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gZ {
		goto Z
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g0
	if g0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g1 {
		goto a2
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g2
	if g2 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	if j != 0 {
		goto cM
	}
	aJ = 659
	aK = 0
e:
	hU = aJ
	hV = k
	hW = d
	hX = i
	hY = e
	hZ = h
	h0 = g
	h1 = f
	h2 = s
	h3 = aK
	goto bC
cL:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gU + 1
cN:
	gV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gV {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gV + 1
cO:
	dD = 1
	dE = b + 64
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		G = bP
		ag = bO
		cx = dD
		cy = dE
		goto Y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		G = bP
		ag = bO
		cx = dD
		cy = dE
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = bP
	ag = bO
	cx = dD
	cy = dE
	goto Y
cM:
	kw = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[4])))
	kx = m.G5
	if bQ == kx {
		goto a3
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ky = m.G29
	if g3 != ky {
		goto cP
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	k1 = *(*float64)(unsafe.Add(a, uint32(bQ)+8))
	if base.F64_gt(k0, k1) != 0 {
		goto a4
	}
a5:
	hm = 663
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[12])))
	I = Fn3607(m, kK)
	a = m.M
	if I == 0 {
		aJ = hm
		aK = j
		goto e
	}
	kL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kM = m.G21
	if kL == kM {
		goto cQ
	}
	bS = I
	hr = -2147483647
	dL = 0
	hs = aa
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	aH = Fn3608(m, bS, hs, hr)
	a = m.M
	Fn3595(m, dL)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ht {
		goto a6
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hu
	if hu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a6:
	if aH == 0 {
		aJ = hm
		aK = j
		goto e
	}
	ai = Fn3750(m, eu, aH)
	a = m.M
	if ai != 0 {
		goto cS
	}
	aX = c
	aY = b
	aZ = k
	a0 = d
	a1 = 663
	a2 = i
	a3 = e
	a4 = h
	a5 = g
	a6 = f
	a7 = s
	a8 = j
	a9 = aH
	goto l
f:
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hF {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hF + 1
cT:
	cg = c
	bm = J
	bn = b
	bo = k
	bp = d
	bq = i
	br = e
	bs = h
	bt = g
	bu = f
	bv = s
	bw = j
	bx = J
	goto ag
a7:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	J = hD
	goto f
a4:
	g4 = 661
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[12])))
	H = Fn3607(m, kE)
	a = m.M
	if H == 0 {
		aJ = g4
		aK = j
		goto e
	}
	kF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kG = m.G21
	if kF == kG {
		goto cU
	}
	g9 = -2147483647
	dI = 0
	bR = H
	ha = aa
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	aF = Fn3608(m, bR, ha, g9)
	a = m.M
	Fn3595(m, dI)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hb {
		goto a8
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hc
	if hc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a8:
	if aF == 0 {
		aJ = g4
		aK = j
		goto e
	}
	hd = 0
	ah = Fn3720(m, eu, aF, hd)
	a = m.M
	if ah != 0 {
		goto cW
	}
	dQ = aF
	dR = k
	dS = 661
	dT = s
	dU = j
	dV = hd
	goto O
a9:
	if 0 <= dF {
		goto cX
	}
	aJ = 660
	aK = j
	goto e
a3:
	kB = m.Env.PyObject_RichCompare(m, j, bQ, int32(4))
	a = m.M
	kC = Fn3714(m, kB)
	a = m.M
	dF = kC
	goto a9
cP:
	kz = m.G28
	if g3 != kz {
		goto a3
	}
	if j == bQ {
		goto a5
	}
	kA = Fn3792(m, j, bQ)
	a = m.M
	dF = kA
	goto a9
cX:
	if dF == 0 {
		goto a5
	}
	goto a4
cU:
	dG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < g5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = g5 + 1
cY:
	g6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < g6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = g6 + 1
cZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g7 {
		goto ba
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g8
	if g8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	g9 = 2
	dI = dH
	bR = dG
	ha = b + 64
	goto cV
cW:
	he = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < he {
		goto bb
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hf
	if hf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	hg = 661
	hh = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[6])))
	aG = Fn3607(m, kI)
	a = m.M
	if aG == 0 {
		w = ah
		K = 0
		L = k
		N = j
		O = hh
		P = d
		Q = hg
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	cz = m.Env.PyNumber_Remainder(m, ah, aG)
	a = m.M
	if cz == 0 {
		w = ah
		K = aG
		L = k
		N = j
		O = hh
		P = d
		Q = hg
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hi {
		goto bc
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hj
	if hj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bc:
	hk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hk {
		J = cz
		goto f
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hl
	if hl == 0 {
		hD = cz
		hE = aG
		goto a7
	}
	J = cz
	goto f
cQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < hn {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = hn + 1
c0:
	ho = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ho {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ho + 1
c1:
	hp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hp {
		goto bd
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hq
	if hq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	bS = dJ
	hr = 2
	dL = dK
	hs = b + 64
	goto cR
cS:
	hv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hv {
		goto be
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hw
	if hw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
be:
	hx = 663
	hy = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[6])))
	aI = Fn3607(m, kO)
	a = m.M
	if aI == 0 {
		w = ai
		K = hy
		L = k
		N = j
		O = 0
		P = d
		Q = hx
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	cA = m.Env.PyNumber_Remainder(m, ai, aI)
	a = m.M
	if cA == 0 {
		w = ai
		K = hy
		L = k
		N = j
		O = aI
		P = d
		Q = hx
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	hB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hB {
		J = cA
		goto f
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hC
	if hC != 0 {
		J = cA
		goto f
	}
	hD = cA
	hE = aI
	goto a7
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dK, i3, b, dL, bj, dM, cq, dN, cr, dO, cs, dP, i4, i5, ct, dQ int32
	var cu, dR, cv, dS, bk, i6, i7, i8, i9, ja, dT, dU, cw, cx, jb, cy int32
	var cz, az, aA, jc, jd, je, jf, dV, q, v, aR, aS, jg, cA, ae, jh int32
	var dW, cB, dX, cC, dY, ji, af, r, s, dZ, d0, jj, cD, jk, aT, d1 int32
	var d2, jl, jm, jn, d3, P, jo, d4, jp, d5, jq, jr, G, d6, d7, js int32
	var jt, bl, bm, d8, d9, ea, eb, aB, aU, ec, ed, i, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, bn, cE, eq, aV, bo, er, es, H int32
	var et, bp, eu, ev, ew, ex, ey, bq, ez, eA, br, eB, ju, eC, ag, Y int32
	var jv, eD, jw, jx, jy, jz, jA, cF, eE, cG, eF, jB, eG, cH, eH, jC int32
	var jD, cI, bs, eI, t, cJ, eJ, cK, jE, jF, jG, jH, eK, aC, jI, eL int32
	var jJ, eM, jK, jL, ah, eN, eO, eP, eQ, eR, eS, eT, jM, eU, jN, eV int32
	var jO, jP, k, aD, bt, eW, jQ, jR, eX, cL, jS, eY, eZ, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, e0, e1, j1, c, e2, e3, j2, j3, j4, e4, cM int32
	var cN, e5, e6, e7, e8, j5, j6, j7, j8, j9, ka, e9, cO, fa, kb, aE int32
	var kc, cP, fb, fc, bu, cQ, fd, fe, cR, ff, fg, cS, aW, cT, fh, fi int32
	var fj, bv, fk, kd, cU, cV, I, fl, aX, fm, ke, fn, kf, fo, kg, kh int32
	var l, bw, fp, ki, kj, fq, cW, kk, fr, fs, kl, km, kn, ko, kp, kq int32
	var kr, ks, ft, fu, kt, C, fv, fw, J, fx, fy, bx, aF, fz, fA, fB int32
	var fC, cX, cY, fD, fE, fF, by, ku, cZ, n, fG, aY, fH, fI, c0, kv int32
	var fJ, aZ, kw, aG, fK, fL, Q, bz, kx, fM, ky, fN, kz, kA, kB, kC int32
	var kD, kE, fO, kF, ai, aH, fP, fQ, aI, fR, fS, fT, g, kG, kH, kI int32
	var fU, fV, kJ, fW, fX, kK, kL, kM, fY, kN, fZ, f0, kO, kP, kQ, kR int32
	var u, f1, f2, f3, c1, kS, f4, a0, kT, aJ, f5, f6, f7, f8, c2, f9 int32
	var ga, gb, gc, gd, ge, c3, c4, aK, gf, kU, kV, kW, kX, kY, gg, gh int32
	var bA, K, L, c5, aL, c6, Z, kZ, gi, gj, gk, c7, gl, gm, gn, gp int32
	var k0, k1, gq, c8, k2, k3, d, c9, da, bB, bC, k4, k5, f, aj, gr int32
	var k6, k7, k8, gs, k9, la, db, aM, lb, lc, D, gt, gu, gv, gw, dc int32
	var dd, ld, le, gx, gy, gz, de, lf, bD, df, gA, j, gB, lg, lh, aN int32
	var dg, gC, gD, gE, li, lj, lk, ll, lm, ln, lo, lp, gF, gG, lq, aO int32
	var dh, di, dj, dk, e, gH, gI, gJ, a1, lr, ls, h, gK, gL, a2, lt int32
	var gM, lu, gN, lv, lw, R, dl, lx, gO, ly, gP, lz, lA, o, gQ, gR int32
	var dm, lB, gS, gT, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, bE int32
	var gU, dn, lN, bF, do, gV, p, dp, lO, gW, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, bG, w, dq, l4, gX, l5, l6, l7, l8, l9, ma int32
	var mb, mc, md, me, mf, bH, E, mg, mh, dr, aP, mi, mj, aa, gY, gZ int32
	var a3, mk, ml, mm, mn, mo, g0, mp, mq, mr, ms, g1, bI, bJ, bK, bL int32
	var g2, g3, a4, g4, g5, g6, g7, g8, g9, ha, hb, ds, hc, hd, dt, he int32
	var hf, du, hg, hh, hi, hj, hk, bM, hl, hm, hn, ho, bN, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, bO, S, x, y, T, U, V, W, z, A, B, a5, bP, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, X, dv, mt, hU, hV, dw, hW int32
	var a6, hX, dx, hY, a7, a8, hZ, h0, h1, h2, bQ, h3, h4, h5, h6, h7 int32
	var h8, aQ, bR, bS, mu, mv, bT, h9, ia, ib, ic, id, ie, dy, dz, bU int32
	var bV, bW, bX, bY, ig, bZ, ih, ii, ij, ik, dA, il, im, N, O, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dB, dC, dD, b8, dE, in, dF, dG, b9 int32
	var io, ip, ca, iq, ir, cb, is, it, iu, mw, cc, cd, ce, cf, cg, dH int32
	var dI, ch, ci, iv, a9, ba, bb, bc, bd, be, bf, ak, al, am, an, ao int32
	var ap, aq, ar, iw, ix, as, at, au, av, aw, ax, ay, iy, iz, iA, iB int32
	var iC, iD, ab, ac, F, ad, iE, iF, iG, iH, cj, iI, iJ, ck, iK, iL int32
	var cl, iM, iN, bg, cm, mx, my, mz, cn, iO, iP, co, iQ, iR, cp, iS int32
	var iT, iU, bh, bi int32
	var mA, mB, mC, mD, iV, iW, mE, mF, iX, dJ, iY, mG, mH, iZ, i0, mI int64
	var mJ, i1, i2 int64
	var mK, mL, mM float64
	_, _, _, _, _ = i8, kE, kY, mv, mz
	dK = 0
	i3 = m.G0
	b = i3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	dL = m.G1
	mA = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mB
	if l3 == dK {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto k
	}
	if bj == 0 {
		goto ap
	}
	dM = l1 + l2<<2
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 7284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 21920
	i6 = m.G12
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bk+104287, b+32)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if co == 0 {
		goto t
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iQ {
		goto t
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iR
	if iR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iS {
		goto u
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iT
	if iT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
u:
	iU = m.G1
	Fn3858(m, iU+7271, 183, iU+2595)
	a = m.M
	bh = b
	bi = 0
m:
	m.G0 = bh + 176
	return bi
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cn == 0 {
		goto l
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iO {
		goto l
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iP
	if iP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 7284
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 21920
	mx = m.G12
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, cm+104287, b+64)
	a = m.M
	goto k
bx:
	bg = aA + 2
	goto g
by:
	bg = aA + 3
	goto g
bz:
	bg = l2 + cx
	goto g
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cA = jg
bA:
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	if ae == 0 {
		goto bB
	}
	jh = m.G5
	if ae != jh {
		goto bC
	}
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if dW != 0 {
		cA = dW
		goto bA
	}
	cB = 0
	af = cB
	r = cB
	s = cB
bD:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[15])))
	cD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[16])))
	jk = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jj, cD, jk)
	a = m.M
	if aT == dZ {
		goto bE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		P = aT
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1 + 1
	P = aT
as:
	jo = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[17])))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d5 == 0 {
		goto bF
	}
	jq = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, P, d4)
	a = m.M
	G = jq
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	if G == 0 {
		H = P
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	js = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jt = m.G21
	if js == jt {
		goto bH
	}
	aB = 0
	aU = G
	ec = b + 116
	ed = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	i = Fn3857(m, aU, ec, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	if aB == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
au:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ei
	if i == ei {
		goto bJ
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ej
	if r == ej {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto w
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bn = 200
	cE = 0
	eq = m.Env.PyObject_Size(m, i)
	a = m.M
	if eq != -1 {
		goto bK
	}
	N = cE
	O = bn
b:
	b0 = 0
	b1 = N
	b2 = b0
	b3 = i
	b4 = b0
	b5 = O
	b6 = b0
	b7 = b0
z:
	dB = b1
	dC = 0
	dD = b2
	b8 = b3
	dE = b4
	in = b5
	dF = b6
	dG = b7
bL:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b9 == 0 {
		goto A
	}
	io = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < io {
		goto A
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ip
	if ip != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ca == 0 {
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iq {
		goto B
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ir
	if ir != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
B:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cb == 0 {
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < is {
		goto C
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = it
	if it != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
C:
	iu = m.G1
	Fn3858(m, iu+7271, in, iu+2595)
	a = m.M
	if b8 != 0 {
		goto bM
	}
	a9 = dB
	ba = dC
	bb = dD
	bc = dE
	bd = 0
	be = dF
	bf = dG
D:
	if a9 == 0 {
		as = ba
		at = bb
		au = b
		av = bc
		aw = bd
		ax = be
		ay = bf
		goto E
	}
	ak = a9
	al = ba
	am = bb
	an = b
	ao = bc
	ap = bd
	aq = be
	ar = bf
o:
	iw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iw {
		as = al
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		goto E
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ix
	if ix != 0 {
		as = al
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	as = al
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
E:
	if av == 0 {
		goto F
	}
	iy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iy {
		goto F
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iz
	if iz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if ay == 0 {
		goto G
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto G
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iB
	if iB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	if ax == 0 {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iC {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iD
	if iD != 0 {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = as
	ac = at
	F = au
	ad = aw
p:
	if ac == 0 {
		goto H
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iE {
		goto H
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if iF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	if ab == 0 {
		goto I
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto I
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if cj == 0 {
		goto J
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iI {
		goto J
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iJ
	if iJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
J:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if ck == 0 {
		goto K
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iK {
		goto K
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iL
	if iL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
K:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if cl == 0 {
		bh = F
		bi = ad
		goto m
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iM {
		bh = F
		bi = ad
		goto m
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iN
	if iN != 0 {
		bh = F
		bi = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bh = F
	bi = ad
	goto m
av:
	dT = 3
	dU = l2 & dT
	if dU == dT {
		cz = l2
		goto bN
	}
	cw = b + 88 + l2<<2
	cx = 0
bO:
	jb = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jb == 0 {
		goto bz
	}
	cy = cx + 1
	if dU^cy != 3 {
		cw = cw + 4
		cx = cy
		goto bO
	}
	cz = l2 + cy
bN:
	if uint32(l2) < 3 {
		goto n
	}
	az = b + 88 + cz<<2
	aA = cz
bP:
	jc = *(*int32)(unsafe.Add(a, uint32(az)))
	if jc == 0 {
		bg = aA
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if jd != 0 {
		goto bQ
	}
	bg = aA + 1
	goto g
bu:
	i9 = m.G1
	ja = Fn3913(m, l3, dM, b+112, b+88, l2, bj, i9+7284)
	a = m.M
	if ja < 0 {
		goto k
	}
	goto av
ap:
	if l2 != 3 {
		goto bw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dQ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dQ + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dR {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dR + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dS + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto n
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dP + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	i4 = m.G1
	i5 = Fn3913(m, l3, dM, b+112, b+88, l2, bj, i4+7284)
	a = m.M
	if i5 < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto av
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dO + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	goto aq
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	goto ar
bQ:
	je = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if je == 0 {
		goto bx
	}
	jf = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if jf == 0 {
		goto by
	}
	dV = aA + 4
	if dV != 3 {
		az = az + 16
		aA = dV
		goto bP
	}
	goto n
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dX + 1
bX:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dY + 1
bY:
	ji = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	r = cC
	s = ji
	goto bD
aw:
	if 1073741823 < dI {
		a9 = cc
		ba = cd
		bb = ce
		bc = cf
		bd = cg
		be = ch
		bf = ci
		goto D
	}
	iv = dI + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iv
	if iv != 0 {
		a9 = cc
		ba = cd
		bb = ce
		bc = cf
		bd = cg
		be = ch
		bf = ci
		goto D
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	a9 = cc
	ba = cd
	bb = ce
	bc = cf
	bd = cg
	be = ch
	bf = ci
	goto D
L:
	ig = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = af
	if bZ == 0 {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ih {
		goto M
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ii
	if ii != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ij {
		goto N
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ik
	if ik != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	dA = 0
	if s == dA {
		goto O
	}
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < il {
		goto O
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = im
	if im != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b1 = bU
	b2 = 0
	b3 = dA
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	goto z
P:
	dz = 0
	bU = dz
	bV = dz
	bW = eC
	bX = br
	bY = dz
	goto L
c:
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	if z == bP {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hJ {
		goto Q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hK
	if hK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if x == 0 {
		goto R
	}
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hL {
		goto R
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hM
	if hM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if A == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto S
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if B == 0 {
		goto T
	}
	hP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hP {
		goto T
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hQ
	if hQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto U
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	hT = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	X = *(*int32)(unsafe.Add(a, uint32(hT)))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(hT))) = dv
	if X == dv {
		goto bZ
	}
	mt = m.G5
	if X != mt {
		goto b0
	}
bZ:
	if X == 0 {
		goto V
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto V
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	hY = 0
	a7 = hY
	a8 = hY
	hZ = dv
b1:
	Fn3922(m, a5, b+160, b+108, b+104)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h0 {
		goto ax
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h1
	if h1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = hZ
	if bQ == 0 {
		goto W
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h3 {
		goto W
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h4
	if h4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
W:
	if a8 == 0 {
		goto X
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	if a7 == 0 {
		goto Y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h7 {
		goto Y
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8
	if h8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == 0 {
		goto ay
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if mu == aQ {
		goto ay
	}
	mv = m.Env.PyException_SetTraceback(m, bS, aQ)
	a = m.M
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = bS
	if bT == 0 {
		goto Z
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h9 {
		goto Z
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ia
	if ia != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Z:
	if bR == 0 {
		goto aa
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aa
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	if aQ == 0 {
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < id {
		goto ab
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ie
	if ie != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	bU = S
	bV = T
	bW = U
	bX = V
	bY = W
	goto L
az:
	bO = 0
	S = bO
	x = hD
	y = hE
	T = bO
	U = hF
	V = bO
	W = bO
	z = hG
	A = hH
	B = hI
	goto c
b2:
	bC = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[18])))
	f = Fn3851(m, k5, bC, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	if f != 0 {
		goto b3
	}
	aj = 0
	S = d
	x = bC
	y = aj
	T = aj
	U = gq
	V = aj
	W = aj
	z = aj
	A = aj
	B = aj
	goto c
ac:
	bB = 0
	hD = bB
	hE = bB
	hF = c9
	hG = da
	hH = bB
	hI = bB
	goto az
aA:
	gq = 190
	c8 = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[19])))
	d = Fn3851(m, k3, c8, c8)
	a = m.M
	if d != 0 {
		goto b2
	}
	c9 = gq
	da = c8
	goto ac
ad:
	kZ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[20])))
	if gi != Z {
		goto b4
	}
	gl = 0
b5:
	gm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gm {
		goto aB
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn
	if gn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	if gl == 0 {
		goto aA
	}
	gp = 0
	k0 = m.G40
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	Fn3942(m, k1, gp)
	a = m.M
	c9 = 187
	da = gp
	goto ac
bK:
	aC = m.Env.PyLong_FromSsize_t(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	if aC == 0 {
		N = cE
		O = bn
		goto b
	}
	jI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[21])))
	jJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if eM == 0 {
		goto b6
	}
	jK = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	ah = jK
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	if ah == 0 {
		N = cE
		O = bn
		goto b
	}
	eN = 0
	eO = Fn3953(m, aC, ah)
	a = m.M
	if eO < eN {
		N = eN
		O = bn
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aC:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eS {
		goto aD
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eT
	if eT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if eO != 0 {
		goto b8
	}
	c3 = 0
	c4 = eR
	aK = i
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if gf <= 1073741823 {
		goto ca
	}
	ab = c3
	ac = c4
	F = b
	ad = aK
	goto p
d:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = et
	bp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bp == et {
		goto ae
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if H == ew {
		goto af
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto af
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bq == 0 {
		goto ag
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ez {
		goto ag
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eA
	if eA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ag:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	eB = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	ju = m.G22
	eC = 185
	if eB == br {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(ju)))
	if ag == Y {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if eD&67108864 == 0 {
		goto cb
	}
	jw = Fn3947(m, ag, Y)
	a = m.M
	cI = jw
aE:
	bs = 0
	if cI == bs {
		bU = bs
		bV = bs
		bW = eC
		bX = br
		bY = bs
		goto L
	}
ah:
	eI = m.G1
	Fn3858(m, eI+7271, 185, eI+2595)
	a = m.M
	Fn3922(m, aS, b+172, b+164, b+168)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		cK = cJ
		goto cc
	}
	eJ = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eJ
	cK = eJ
cc:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[22])))
	if jF == 0 {
		goto aA
	}
	jG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jH = m.G27
	if jG != jH {
		goto cd
	}
	if 1073741823 < cK {
		Z = t
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cK + 1
	Z = t
	goto ad
bE:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aF
	}
	jl = m.G16
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, d2, jm)
	a = m.M
	if jn != 0 {
		goto ce
	}
	H = 0
	goto d
aF:
	d3 = Fn3865(m, cD)
	a = m.M
	if d3 != 0 {
		P = d3
		goto as
	}
	H = 0
	goto d
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bF:
	jr = m.Env.PyObject_GetAttr(m, P, d4)
	a = m.M
	G = jr
	goto bG
bH:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d8 + 1
cf:
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d9 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = d9 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	aB = bl
	aU = bm
	ec = b + 112
	ed = 2
	goto bI
bJ:
	aV = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bo == aV {
		H = aV
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < er {
		H = aV
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = es
	if es != 0 {
		H = aV
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	H = aV
	goto d
cb:
	jx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+84))
	if -1 < jy {
		goto q
	}
	if -1 < eD {
		goto q
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if jz&1073741824 == 0 {
		goto q
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if jA&64 == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cF == 0 {
		goto ch
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if eE < 1 {
		goto P
	}
	cG = cF + 16
	eF = eE
ci:
	jB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jB == Y {
		goto ah
	}
	eG = eF + -1
	if eG == 0 {
		goto P
	}
	cG = cG + 4
	eF = eG
	goto ci
q:
	jD = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	cI = jD
	goto aE
ch:
	cH = ag
cj:
	if cH == 0 {
		goto ck
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if eH != Y {
		cH = eH
		goto cj
	}
	goto ah
ck:
	jC = m.G18
	cI = base.B2i32(Y == jC)
	goto aE
cd:
	eK = m.Env.PyObject_Str(m, t)
	a = m.M
	if eK != 0 {
		Z = eK
		goto ad
	}
	c9 = 187
	da = 0
	goto ac
b6:
	jL = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	ah = jL
	goto b7
f:
	c6 = 0
	b1 = aL
	b2 = I
	b3 = i
	b4 = c6
	b5 = 202
	b6 = c6
	b7 = c6
	goto z
a:
	c5 = 0
	dB = K
	dC = n
	dD = I
	b8 = i
	dE = c5
	in = L
	dF = c5
	dG = c5
	goto bL
ca:
	gh = gf + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh
	bA = 0
	cc = bA
	cd = c3
	ce = c4
	cf = bA
	cg = aK
	dH = aK
	dI = gh
	ch = bA
	ci = bA
	goto aw
aH:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gg
	K = gg
	L = Q
	goto a
aI:
	kU = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kU
	kV = m.G1
	kW = m.G12
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, kV+61493, b+16)
	a = m.M
	goto aH
b8:
	jM = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[21])))
	jN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eV == 0 {
		goto cl
	}
	jO = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, v, eU)
	a = m.M
	k = jO
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	aD = 201
	bt = 0
	if k == bt {
		N = bt
		O = aD
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jQ = m.G28
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[23])))
	if eW != jQ {
		goto cn
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cL&1 == 0 {
		goto co
	}
	jS = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	c = jS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c == 0 {
		N = bt
		O = aD
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aJ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = m.G28
	j4 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[24])))
	if j2 != j3 {
		goto cp
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM&1 == 0 {
		goto cq
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		e6 = cN
		goto cr
	}
	e5 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	e6 = e5
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	cP = e6
	fb = c
cs:
	if 1073741823 < cP {
		goto aK
	}
	fc = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	cQ = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cQ
	if cQ == bu {
		N = bu
		O = aD
		goto b
	}
	fd = 0
	fe = Fn3965(m, fb, cQ)
	a = m.M
	if fe < fd {
		N = fd
		O = aD
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ff = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aL:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	if fe == cS {
		goto ct
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cT {
		fi = cT
		goto cu
	}
	fh = cT + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fh
	fi = fh
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW
	cU = fi
	cV = aW
	I = aW
cv:
	if 1073741823 < cU {
		goto aM
	}
	fl = cU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	if aX == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	ke = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[21])))
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fo == fm {
		goto cw
	}
	kg = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, v, fn)
	a = m.M
	l = kg
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	bw = 0
	if l == bw {
		aL = bw
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ki = m.G28
	kj = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[23])))
	if fp != ki {
		goto cy
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cW&1 == 0 {
		goto cz
	}
	kk = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	C = kk
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	if C == 0 {
		aL = bw
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	J = Fn3943(m, C, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	if J == 0 {
		aL = bw
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	aF = m.Env.PyLong_FromLong(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	if aF == bx {
		aL = bx
		goto f
	}
	fz = 0
	fA = Fn3965(m, J, aF)
	a = m.M
	if fA < fz {
		aL = fz
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	if fA == cX {
		goto cA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		fE = cY
		goto cB
	}
	fD = cY + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	fE = fD
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	cZ = fE
	n = J
cC:
	if 1073741823 < cZ {
		goto aQ
	}
	fG = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	if aY == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+56))
	if c0 == fH {
		goto aR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if kv == 0 {
		goto aR
	}
	fJ = m.G5
	aZ = m.Env.PySlice_New(m, fJ, I, fJ)
	a = m.M
	if aZ == 0 {
		goto aS
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	aG = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, i, aZ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	Q = 203
	bz = 0
	if aG == bz {
		K = bz
		L = Q
		goto a
	}
	kx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[25])))
	ky = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if fN == 0 {
		goto cD
	}
	kz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, v, fM)
	a = m.M
	ai = kz
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	if ai == 0 {
		K = bz
		L = Q
		goto a
	}
	aH = Fn3954(m, aG, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	if aH == 0 {
		K = bz
		L = Q
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aI
	fR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fR {
		goto aV
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fS
	if fS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = m.Env.PyObject_Size(m, i)
	a = m.M
	if fT == -1 {
		K = aI
		L = Q
		goto a
	}
	g = m.Env.PyLong_FromSsize_t(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	if g == 0 {
		K = aI
		L = Q
		goto a
	}
	kG = m.G5
	if g == kG {
		goto cF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kI = m.G28
	if kH != kI {
		goto ak
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fU) {
		goto cG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(fV) {
		goto aW
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fW = kJ * (1 - fV&3)
	if fW != 0 {
		goto cH
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fX + 1
	u = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	if u == 0 {
		K = aI
		L = Q
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f3)+56))
	if c1 == 0 {
		goto aI
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if kS == 0 {
		goto aI
	}
	f4 = m.G5
	a0 = m.Env.PySlice_New(m, u, f4, f4)
	a = m.M
	if a0 == 0 {
		goto aH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f5 {
		goto aY
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f6
	if f6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	if aJ == 0 {
		K = aI
		L = Q
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto aZ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	c2 = Fn3954(m, aH, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	if c2 == 0 {
		K = aI
		L = Q
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f9 {
		goto a0
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ga
	if ga != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gb {
		goto a1
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gc
	if gc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gd {
		goto a2
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ge
	if ge != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	c3 = n
	c4 = I
	aK = c2
	goto b9
cl:
	jP = m.Env.PyObject_GetAttr(m, v, eU)
	a = m.M
	k = jP
	goto cm
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eY != 0 {
		goto cJ
	}
	e1 = e0
cK:
	j1 = m.Env.PyLong_FromLong(m, e1+-3)
	a = m.M
	c = j1
	goto h
cn:
	jY = m.G29
	if eW != jY {
		goto cL
	}
	mK = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(mK, float64(-3)))
	a = m.M
	c = jZ
	goto h
co:
	eY = cL & 2
	eZ = int32(uint32(cL) >> 3)
	if eZ == 1 {
		goto cI
	}
	if eZ != 2 {
		goto cM
	}
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	iV = mC<<30 | mD
	if eY != 0 {
		goto cN
	}
	iW = iV
cO:
	jT = m.Env.PyLong_FromLongLong(m, iW+-3)
	a = m.M
	c = jT
	goto h
cM:
	jU = m.G28
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, k, eX)
	a = m.M
	c = jX
	goto h
cN:
	iW = 0 - iV
	goto cO
cL:
	j0 = m.Env.PyNumber_Subtract(m, k, eX)
	a = m.M
	c = j0
	goto h
cJ:
	e1 = 0 - e0
	goto cK
r:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	if aE == 0 {
		N = bt
		O = aD
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = kc
	fb = aE
	goto cs
cP:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e7 != 0 {
		goto cQ
	}
	cO = e9
cR:
	fa = base.I32_div_s(cO, int32(2))
	kb = m.Env.PyLong_FromLong(m, fa-base.B2i32(cO < fa<<1))
	a = m.M
	aE = kb
	goto r
cp:
	ka = m.Env.PyNumber_FloorDivide(m, c, e4)
	a = m.M
	aE = ka
	goto r
cq:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto cP
	}
	if e8 != 2 {
		goto cS
	}
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	iX = mE<<30 | mF
	if e7 != 0 {
		goto cT
	}
	dJ = iX
cU:
	iY = base.I64_div_s(dJ, int64(2))
	j5 = m.Env.PyLong_FromLongLong(m, iY-base.I64_extend_i32_u(base.B2i32(dJ < iY<<1)))
	a = m.M
	aE = j5
	goto r
cS:
	j6 = m.G28
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+48))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+116))
	j9 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	aE = j9
	goto r
cT:
	dJ = 0 - iX
	goto cU
cQ:
	cO = 0 - e9
	goto cR
ct:
	fj = 0
	bv = m.Env.PyLong_FromLong(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if bv == fj {
		N = cS
		O = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	fk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kd = *(*int32)(unsafe.Add(a, uint32(fk)))
	cU = kd
	cV = fk
	I = bv
	goto cv
cw:
	kh = m.Env.PyObject_GetAttr(m, v, fn)
	a = m.M
	l = kh
	goto cx
cV:
	ft = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fr != 0 {
		goto cW
	}
	fu = ft
cX:
	kt = m.Env.PyLong_FromLong(m, fu+-3)
	a = m.M
	C = kt
	goto i
cy:
	kq = m.G29
	if fp != kq {
		goto cY
	}
	mL = *(*float64)(unsafe.Add(a, uint32(l)+8))
	kr = m.Env.PyFloat_FromDouble(m, base.F64_add(mL, float64(-3)))
	a = m.M
	C = kr
	goto i
cz:
	fr = cW & 2
	fs = int32(uint32(cW) >> 3)
	if fs == 1 {
		goto cV
	}
	if fs != 2 {
		goto cZ
	}
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iZ = mG<<30 | mH
	if fr != 0 {
		goto c0
	}
	i0 = iZ
c1:
	kl = m.Env.PyLong_FromLongLong(m, i0+-3)
	a = m.M
	C = kl
	goto i
cZ:
	km = m.G28
	kn = *(*int32)(unsafe.Add(a, uint32(km)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	kp = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, l, fq)
	a = m.M
	C = kp
	goto i
c0:
	i0 = 0 - iZ
	goto c1
cY:
	ks = m.Env.PyNumber_Subtract(m, l, fq)
	a = m.M
	C = ks
	goto i
cW:
	fu = 0 - ft
	goto cX
cA:
	fF = 0
	by = m.Env.PyLong_FromLong(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	if by == fF {
		aL = cX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	ku = *(*int32)(unsafe.Add(a, uint32(J)))
	cZ = ku
	n = by
	goto cC
cD:
	kF = m.Env.PyObject_GetAttr(m, v, fM)
	a = m.M
	ai = kF
	goto cE
aS:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	K = fO
	L = 203
	goto a
aR:
	kA = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kA
	kB = m.G1
	kC = m.G12
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+61493, b)
	a = m.M
	goto aS
cF:
	kQ = m.G5
	kR = m.Env.PyNumber_Subtract(m, kQ, n)
	a = m.M
	u = kR
	goto e
ak:
	kP = Fn3946(m, g, n)
	a = m.M
	u = kP
	goto e
aW:
	kN = m.G28
	fZ = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	if fZ == 0 {
		goto ak
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	if f0 == 0 {
		goto ak
	}
	kO = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	u = kO
	goto e
cG:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if kM&1 == 0 {
		goto aW
	}
	fY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fY {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fY + 1
	u = g
	goto e
cH:
	kK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kL = m.Env.PyLong_FromSsize_t(m, kK*(1-fU&3)-fW)
	a = m.M
	u = kL
	goto e
b4:
	gj = 0
	gk = m.Env.PyUnicode_Contains(m, Z, gi)
	a = m.M
	if !(gk < gj) {
		gl = base.B2i32(gk != 1)
		goto b5
	}
	c7 = 0
	hD = c7
	hE = Z
	hF = 187
	hG = gj
	hH = c7
	hI = c7
	goto az
b3:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gr + 1
c2:
	k6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k7 = m.G28
	if k6 != k7 {
		goto c3
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if k8&2 != 0 {
		goto c4
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		aM = q
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gs + 1
	aM = q
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	D = m.Env.PyObject_VectorcallMethod(m, lc, b+112, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gv {
		goto a5
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gw
	if gw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	dc = 194
	dd = 0
	if D != 0 {
		goto c5
	}
	dh = 0
	di = dc
	dj = dd
a6:
	dk = 0
	hw = dh
	hx = dk
	hy = di
	hz = dj
	hA = dk
	hB = dk
c6:
	hC = 0
	S = d
	x = hw
	y = hx
	T = f
	U = hy
	V = hC
	W = hC
	z = hz
	A = hA
	B = hB
	goto c
al:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ + 1
c7:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	h = m.Env.PyObject_VectorcallMethod(m, ls, b+112, int32(-2147483647), a1)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gK {
		goto a8
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gL
	if gL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	if h != 0 {
		goto c8
	}
	a2 = 0
	S = d
	x = a2
	y = a2
	T = f
	U = 197
	V = a2
	W = e
	z = a1
	A = a2
	B = a2
	goto c
a9:
	if db != 0 {
		aM = db
		goto a3
	}
	dh = bC
	di = 194
	dj = d
	goto a6
c3:
	la = m.Env.PyNumber_Absolute(m, q)
	a = m.M
	db = la
	goto a9
c4:
	k9 = Fn3967(m, q)
	a = m.M
	db = k9
	goto a9
c5:
	ld = *(*int32)(unsafe.Add(a, uint32(D)+4))
	le = m.G28
	if ld != le {
		goto c9
	}
	gx = *(*int32)(unsafe.Add(a, uint32(D)))
	if gx <= 1073741823 {
		goto da
	}
	j = D
am:
	gB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lg = m.G28
	lh = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[28])))
	if gB != lg {
		goto db
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dg&1 == 0 {
		goto dc
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gC {
		e = aN
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gC + 1
	e = aN
	goto al
ba:
	if 1073741823 < df {
		j = bD
		goto am
	}
	gA = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gA
	if gA != 0 {
		j = bD
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = bD
	goto am
c9:
	gz = m.Env.PyNumber_Long(m, D)
	a = m.M
	if gz != 0 {
		goto dd
	}
	de = 0
	hw = de
	hx = D
	hy = dc
	hz = dd
	hA = de
	hB = de
	goto c6
da:
	gy = gx + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = gy
	bD = D
	df = gy
	goto ba
dd:
	lf = *(*int32)(unsafe.Add(a, uint32(D)))
	bD = gz
	df = lf
	goto ba
j:
	if aO != 0 {
		e = aO
		goto al
	}
	dh = j
	di = dc
	dj = dd
	goto a6
de:
	gF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gD != 0 {
		goto df
	}
	gG = gF
dg:
	lq = m.Env.PyLong_FromLong(m, gG+1)
	a = m.M
	aO = lq
	goto j
db:
	ln = m.G29
	if gB != ln {
		goto dh
	}
	mM = *(*float64)(unsafe.Add(a, uint32(j)+8))
	lo = m.Env.PyFloat_FromDouble(m, base.F64_add(mM, float64(1)))
	a = m.M
	aO = lo
	goto j
dc:
	gD = dg & 2
	gE = int32(uint32(dg) >> 3)
	if gE == 1 {
		goto de
	}
	if gE != 2 {
		goto di
	}
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	i1 = mI<<30 | mJ
	if gD != 0 {
		goto dj
	}
	i2 = i1
dk:
	li = m.Env.PyLong_FromLongLong(m, i2+1)
	a = m.M
	aO = li
	goto j
di:
	lj = m.G28
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+48))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, aN, j)
	a = m.M
	aO = lm
	goto j
dj:
	i2 = 0 - i1
	goto dk
dh:
	lp = m.Env.PyNumber_Add(m, aN, j)
	a = m.M
	aO = lp
	goto j
df:
	gG = 0 - gF
	goto dg
c8:
	lt = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[29])))
	lu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gN == 0 {
		goto dl
	}
	lv = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, q, gM)
	a = m.M
	R = lv
dm:
	dl = 198
	if R != 0 {
		goto dn
	}
	gU = 0
do:
	dn = 0
	S = d
	x = gU
	y = dn
	T = f
	U = dl
	V = h
	W = e
	z = a1
	A = dn
	B = dn
	goto c
dl:
	lw = m.Env.PyObject_GetAttr(m, q, gM)
	a = m.M
	R = lw
	goto dm
bb:
	hv = 0
	S = d
	x = hs
	y = ht
	T = f
	U = hu
	V = h
	W = e
	z = a1
	A = hv
	B = hv
	goto c
bc:
	hs = 0
	ht = hr
	hu = dl
	goto bb
s:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lO = m.G27
	if dp != lO {
		goto dp
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		w = e
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	w = e
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l4 = m.G27
	if dq != l4 {
		goto dq
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		E = h
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gX + 1
	E = h
be:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dr
	aP = Fn3857(m, mh, b+116, -2147483647)
	a = m.M
	if aP != 0 {
		goto dr
	}
	S = d
	x = w
	y = p
	T = f
	U = 199
	V = h
	W = e
	z = E
	A = 0
	B = dr
	goto c
bf:
	if 1073741823 < do {
		p = bF
		goto s
	}
	gV = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		p = bF
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = bF
	goto s
ds:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = bE
	do = lN
	goto bf
dn:
	lx = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[31])))
	ly = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if gP == 0 {
		goto dt
	}
	lz = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, R, gO)
	a = m.M
	o = lz
du:
	if o == 0 {
		hr = R
		goto bc
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G27
	if dm != lB {
		goto dv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(o)))
	if gS <= 1073741823 {
		goto dw
	}
	p = o
	goto s
dt:
	lA = m.Env.PyObject_GetAttr(m, R, gO)
	a = m.M
	o = lA
	goto du
dv:
	lC = m.G28
	if dm != lC {
		goto dx
	}
	lD = m.G28
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bE = lF
bh:
	if bE != 0 {
		goto ds
	}
	gU = o
	goto do
dw:
	gT = gS + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gT
	bF = o
	do = gT
	goto bf
dx:
	lG = m.G29
	if dm == lG {
		lH = m.G29
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bE = lJ
		goto bh
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[32])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	bE = lM
	goto bh
dp:
	lP = m.G28
	if dp != lP {
		goto dy
	}
	lQ = m.G28
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+44))
	lS = m.T0[lR].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bG = lS
bi:
	if bG == 0 {
		hr = p
		goto bc
	}
	w = bG
	goto bd
dy:
	lT = m.G29
	if dp == lT {
		lU = m.G29
		lV = *(*int32)(unsafe.Add(a, uint32(lU)+44))
		lW = m.T0[lV].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bG = lW
		goto bi
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[32])))
	lZ = m.Env.PyObject_Format(m, e, lY)
	a = m.M
	bG = lZ
	goto bi
dq:
	l5 = m.G28
	if dq != l5 {
		goto dz
	}
	l6 = m.G28
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	l8 = m.T0[l7].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bH = l8
bj:
	if bH != 0 {
		E = bH
		goto be
	}
	hs = w
	ht = p
	hu = 199
	goto bb
dz:
	l9 = m.G29
	if dq == l9 {
		ma = m.G29
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+44))
		mc = m.T0[mb].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bH = mc
		goto bj
	}
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[32])))
	mf = m.Env.PyObject_Format(m, h, me)
	a = m.M
	bH = mf
	goto bj
dr:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[33])))
	aa = m.Env.PyObject_Format(m, aP, mj)
	a = m.M
	if aa == 0 {
		S = d
		x = w
		y = p
		T = f
		U = 199
		V = h
		W = e
		z = E
		A = aP
		B = dr
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto bk
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	a3 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mo
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	mp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bI = 25
	bJ = 31
	bK = 2
	bL = 7
	g2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a4 = Fn3941(m, b+112, 9, mp+mq+mr+ms+50, g1<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g1)>>(uint(bK)%32))&bL|(g0<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g0)>>(uint(bK)%32))&bL)|(g2<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g2)>>(uint(bK)%32))&bL)|(g3<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g3)>>(uint(bK)%32))&bL))
	a = m.M
	if a4 == 0 {
		S = d
		x = w
		y = p
		T = f
		U = dl
		V = h
		W = e
		z = E
		A = 0
		B = aa
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bl:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g6 {
		goto bm
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g7
	if g7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bm:
	g8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g8 {
		goto bn
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g9
	if g9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto bo
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hc {
		goto bp
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hd
	if hd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	he = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < he {
		goto bq
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = hf
	if hf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hg = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hg {
		goto br
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hh
	if hh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		goto bs
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bs:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = af
	if bM == 0 {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
an:
	if r == 0 {
		goto ao
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hn {
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ho
	if ho != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	bN = 0
	if s == 0 {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(hp <= 1073741823) {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ak = d
	al = 0
	am = bN
	an = b
	ao = f
	ap = a4
	aq = h
	ar = e
	goto o
b0:
	dw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hW {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hW + 1
dA:
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a6 != 0 {
		goto dB
	}
	dx = 0
bt:
	a7 = dx
	a8 = dw
	hZ = X
	goto b1
dB:
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		dx = a6
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hX + 1
	dx = a6
	goto bt
O:
	b1 = bU
	b2 = 0
	b3 = dA
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	goto z
bM:
	mw = *(*int32)(unsafe.Add(a, uint32(b8)))
	cc = dB
	cd = dC
	ce = dD
	cf = dE
	cg = 0
	dH = b8
	dI = mw
	ch = dF
	ci = dG
	goto aw
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iV, b, dd, iW, bj, de, b8, df, b9, dg, iX, dh, iY, ca, di, cb int32
	var dj, bk, iZ, i0, i1, i2, dk, i3, dl, cc, cd, dm, i4, dn, do, ce int32
	var am, an, i5, i6, i7, i8, dp, o, p, q, bl, dq, bm, i9, cf, V int32
	var ja, dr, cg, ds, ch, dt, jb, ao, v, w, du, dv, jc, jd, W, dw int32
	var dx, dy, dz, je, jf, r, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, jg, ci, jh, aQ, dL, dM, ji, jj, jk, dN, cj, E, jl, jm, ap int32
	var aq, dO, dP, ck, cl, dQ, dR, F, bn, X, bo, dS, x, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, jn, cm, d2, jo, jp, d3, c, h, ar, jq int32
	var cn, Y, jr, d4, co, d5, cp, d6, js, Z, i, j, d7, d8, jt, cq int32
	var ju, aR, d9, ea, jv, jw, jx, cr, aa, jy, eb, jz, ec, jA, jB, s int32
	var ed, ee, jC, jD, bp, bq, ef, eg, eh, ei, aS, ab, ej, ek, jE, G int32
	var el, em, en, eo, ep, eq, er, es, jF, aT, et, eu, ev, br, ew, ex int32
	var f, ey, ez, jG, cs, eA, jH, jI, jJ, jK, eB, eC, bs, eD, eE, eF int32
	var bt, eG, eH, aU, eI, eJ, jL, bu, ac, H, jM, eK, jN, jO, jP, jQ int32
	var jR, ct, eL, cu, eM, jS, eN, cv, eO, jT, jU, cw, eP, g, eQ, jV int32
	var eR, jW, eS, jX, jY, I, eT, jZ, eU, j0, eV, j1, j2, eW, cx, eX int32
	var eY, j3, eZ, j4, e0, j5, j6, J, e1, j7, e2, j8, e3, j9, ka, e4 int32
	var as, e5, e6, kb, e7, kc, e8, kd, ke, ad, aV, e9, kf, cy, kg, aW int32
	var fa, fb, kh, ki, kj, fc, y, kk, fd, kl, fe, km, kn, ae, ff, fg int32
	var fh, fi, fj, fk, fl, fm, cz, ko, kp, fn, fo, kq, kr, ks, fp, kt int32
	var fq, cA, fr, fs, ku, cB, kv, aX, ft, fu, kw, kx, ky, fv, z, kz int32
	var fw, kA, fx, kB, kC, n, fy, at, fz, fA, fB, kD, cC, kE, aY, fC int32
	var fD, kF, kG, kH, fE, A, kI, fF, kJ, fG, kK, kL, au, fH, fI, kM int32
	var kN, av, aZ, fJ, fK, cD, cE, fL, fM, af, bv, bw, bx, kO, kP, fN int32
	var t, by, fO, fP, fQ, fR, fS, fT, cF, kQ, fU, fV, kR, kS, kT, fW int32
	var kU, fX, bz, fY, fZ, a0, kV, kW, K, kX, kY, a1, a2, f0, f1, cG int32
	var cH, f2, f3, ag, a3, bA, bB, a4, f4, f5, f6, aw, f7, f8, bC, d int32
	var e, f9, ga, gb, L, a5, N, O, a6, ah, gc, gd, ge, gf, gg, gh int32
	var bD, gi, gj, gk, B, kZ, cI, k0, gl, gm, cJ, gn, a7, gp, cK, gq int32
	var cL, ax, ay, gr, gs, gt, bE, gu, gv, gw, gx, gy, gz, az, bF, bG int32
	var k1, k2, bH, gA, gB, gC, gD, gE, gF, aA, cM, k3, k4, cN, aB, gG int32
	var k5, k6, k7, k8, gH, aC, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cO, gS, bI, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, k9, cP, la int32
	var a8, g3, g4, lb, lc, ld, cQ, g5, P, le, lf, aD, a9, g6, g7, cR int32
	var cS, g8, g9, Q, bJ, ai, bK, cT, aE, ha, hb, hc, hd, he, hf, cU int32
	var hg, hh, hi, hj, k, u, l, hk, bL, hl, hm, hn, ho, hp, hq, aF int32
	var cV, hr, lg, aj, R, lh, hs, li, lj, lk, ll, lm, cW, ht, cX, hu int32
	var ln, hv, cY, hw, lo, lp, cZ, hx, aG, hy, hz, lq, c0, lr, ba, hA int32
	var hB, ls, lt, lu, hC, C, lv, lw, bb, bc, hD, hE, c1, c2, hF, hG int32
	var ak, S, bM, bN, hH, lx, hI, hJ, hK, hL, bd, c3, hM, hN, be, hO int32
	var D, bO, ly, hP, hQ, c4, hR, bf, hS, c5, hT, aH, aI, c6, hU, hV int32
	var hW, bP, hX, hY, hZ, h0, h1, h2, aJ, bQ, bR, lz, lA, bS, h3, h4 int32
	var h5, h6, h7, h8, aK, al, h9, bT, ia, ib, ic, id, ie, ig, ih, T int32
	var ii, ij, ik, il, im, in, c7, c8, c9, da, db, dc, bU, bV, bW, bX int32
	var bY, bZ, io, ip, iq, ir, is, it, iu, b0, iv, iw, b1, ix, iy, b2 int32
	var iz, iA, iB, aL, aM, aN, U, aO, aP, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, b3, iM, iN, b4, iO, iP, bg, b5, lB, lC, lD, b6, iQ int32
	var iR, b7, iS, iT, iU, bh, bi int32
	var lE int64
	var lF, lG, lH, lI float64
	_, _, _, _ = i1, k2, lA, lD
	iV = m.G0
	b = iV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dd = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iW
	lE = *(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lE
	if l3 == 0 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto ax
	}
	de = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto ay
	case 2:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk + 61966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk + 21920
	iZ = m.G12
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bk+104287, b)
	a = m.M
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 == 0 {
		goto p
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iS {
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iT
	if iT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
p:
	iU = m.G1
	Fn4346(m, iU+61959, 137, iU+2225)
	a = m.M
	bh = b
	bi = 0
g:
	m.G0 = bh + 128
	return bi
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 0 {
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iQ {
		goto f
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iR
	if iR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5 + 61966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5 + 21920
	lB = m.G12
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, b5+104287, b+32)
	a = m.M
	goto e
br:
	bg = am + 2
	goto c
bs:
	bg = am + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bl = b + 68
	dq = b + 64 | 4
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	cf = i9
bt:
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	if V == 0 {
		goto bu
	}
	ja = m.G5
	if V != ja {
		goto bv
	}
bu:
	dr = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dr != 0 {
		cf = dr
		goto bt
	}
	cg = 0
	ao = cg
	v = cg
	w = cg
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = du + 1
bx:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = m.Env.PyObject_VectorcallMethod(m, jd, b+64, int32(-2147483647), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	if W != 0 {
		goto by
	}
	aF = 145
bz:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	lg = m.G16
	if hr == cV {
		al = aF
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	R = *(*int32)(unsafe.Add(a, uint32(lg)))
	if aj == R {
		goto q
	}
	lh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if hs&67108864 == 0 {
		goto bA
	}
	li = Fn4368(m, aj, R)
	a = m.M
	cZ = li
aA:
	if cZ == 0 {
		al = aF
		goto i
	}
q:
	hx = m.G1
	Fn4346(m, hx+61959, aF, hx+2225)
	a = m.M
	Fn4347(m, bm, b+124, b+120, b+116)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = hy + 1
bB:
	hz = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[42])))
	c0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[43])))
	lr = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c0, lr)
	a = m.M
	if ba == 0 {
		goto bC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hA {
		C = ba
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hA + 1
	C = ba
aB:
	lv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lw = m.G21
	if lv == lw {
		goto bD
	}
	ak = C
	S = 0
	bM = bl
	bN = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	hH = 0
	lx = Fn4371(m, ak, bM, bN, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lx
	if S == hH {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	hK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	c3 = 0
	Fn4400(m, bd, c3, c3, c3)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hM {
		goto d
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hN
	if hN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
d:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(be)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hO)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(hO))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if D == bO {
		goto bE
	}
	ly = m.G5
	if D != ly {
		goto bF
	}
bE:
	if D == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	hT = 0
	aH = hT
	aI = hT
	c6 = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn4347(m, be, b+108, b+104, b+100)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hU {
		goto aD
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hV
	if hV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	hW = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c6
	if bP == 0 {
		goto u
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto u
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hY
	if hY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hZ {
		goto v
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h0
	if h0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h1 {
		goto w
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h2
	if h2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == 0 {
		goto aE
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if lz == aJ {
		goto aE
	}
	lA = m.Env.PyException_SetTraceback(m, bR, aJ)
	a = m.M
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = bR
	if bS == 0 {
		goto x
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h3 {
		goto x
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h4
	if h4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bQ == 0 {
		goto y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h6
	if h6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h8
	if h8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	al = 148
i:
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ao
	if bT == 0 {
		goto A
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ia {
		goto A
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib
	if ib != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	ic = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ic {
		goto B
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = id
	if id != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ie = 0
	if w == ie {
		goto aF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ig {
		goto aF
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ih
	T = 0
	if ih != 0 {
		bU = T
		bV = T
		bW = T
		bX = al
		bY = T
		goto C
	}
	ii = T
	ij = T
	ik = w
	il = al
	im = T
	in = T
bH:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	c7 = ii
	c8 = ij
	c9 = il
	da = im
	db = in
aG:
	bU = db
	bV = c8
	bW = c7
	bX = c9
	bY = da
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ == 0 {
		goto D
	}
	io = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < io {
		goto D
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ip
	if ip != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	iq = bU
	ir = bW
	is = bV
	it = bX
	iu = bY
bI:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == 0 {
		goto E
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iv {
		goto E
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iw
	if iw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b1 == 0 {
		goto F
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ix {
		goto F
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iy
	if iy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 == 0 {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	iB = m.G1
	Fn4346(m, iB+61959, it, iB+2225)
	a = m.M
	aL = iq
	aM = ir
	aN = is
	U = b
	aO = 0
	aP = iu
aH:
	if W == 0 {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iC {
		goto H
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iD
	if iD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if aP == 0 {
		goto I
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto I
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
I:
	if aL == 0 {
		goto J
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iG {
		goto J
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iH
	if iH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iI {
		goto K
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iJ
	if iJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aN == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if b3 == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if b4 == 0 {
		bh = U
		bi = aO
		goto g
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iO {
		bh = U
		bi = aO
		goto g
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iP
	if iP != 0 {
		bh = U
		bi = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bh = U
	bi = aO
	goto g
aI:
	dl = (2 - l2) & 3
	if dl == 0 {
		ce = l2
		goto bJ
	}
	cc = l2
	cd = b + 56 + l2<<2
	dm = dl
bK:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if i4 == 0 {
		bg = cc
		goto c
	}
	dn = cc + 1
	do = dm + -1
	if do != 0 {
		cc = dn
		cd = cd + 4
		dm = do
		goto bK
	}
	ce = dn
bJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	am = ce
	an = b + 56 + ce<<2
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if i5 == 0 {
		bg = am
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if i6 != 0 {
		goto bM
	}
	bg = am + 1
	goto c
bo:
	i2 = m.G1
	dk = 0
	i3 = Fn4490(m, l3, de, b+64, b+56, l2, bj, i2+61966, dk)
	a = m.M
	if i3 < dk {
		goto e
	}
	goto aI
ax:
	if l2 != 2 {
		goto bq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dj {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dj + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	goto h
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dg {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dg + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	iX = m.G1
	dh = 0
	iY = Fn4490(m, l3, de, b+64, b+56, l2, bj, iX+61966, dh)
	a = m.M
	if iY < dh {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto aI
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto ay
bM:
	i7 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if i7 == 0 {
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if i8 == 0 {
		goto bs
	}
	dp = am + 4
	if dp != 2 {
		am = dp
		an = an + 16
		goto bL
	}
	goto h
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ds + 1
bR:
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dt {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt + 1
bS:
	jb = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	ao = V
	v = ch
	w = jb
	goto bw
aF:
	dc = 0
	bU = dc
	bV = dc
	bW = dc
	bX = al
	bY = ie
	goto C
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dy + 1
bT:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	r = m.Env.PyObject_VectorcallMethod(m, jf, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto aJ
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if r == 0 {
		aF = 146
		goto bz
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dC
	if v == dC {
		goto N
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if ao == 0 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	if w == 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto P
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[42])))
	ci = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[44])))
	jh = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jg, ci, jh)
	a = m.M
	if aQ == dJ {
		goto bU
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	E = aQ
bW:
	jl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jm = m.G21
	if jl == jm {
		goto bX
	}
	F = 0
	bn = bl
	X = E
	bo = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dS = 0
	x = Fn4371(m, X, bn, bo, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if F == dS {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto aK
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if x != 0 {
		goto bY
	}
	dY = dV
bZ:
	dZ = dY
	d0 = 150
b0:
	d1 = 0
	iq = dZ
	ir = d1
	is = d1
	it = d0
	iu = r
	goto bI
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[45])))
	d2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d2 {
		d3 = cm
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d2 + 1
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[45])))
	d3 = jp
b1:
	c = d3
	h = 0
j:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cn = jq
b2:
	Y = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Y == 0 {
		goto b3
	}
	jr = m.G5
	if Y != jr {
		goto b4
	}
b3:
	d4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if d4 != 0 {
		cn = d4
		goto b2
	}
	co = 0
	Z = co
	i = co
	j = co
b5:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	d8 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[42])))
	cq = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[46])))
	ju = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cq, ju)
	a = m.M
	if aR == d7 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d9 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	aa = aR
b8:
	jy = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[47])))
	jz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if ec == 0 {
		goto b9
	}
	jA = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aa, eb)
	a = m.M
	s = jA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	jC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jD = m.G21
	if jC == jD {
		goto cb
	}
	aS = s
	ab = 0
	ej = -2147483645
	ek = dq
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	jE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if G == 0 {
		aT = ab
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = el + 1
ce:
	em = m.Env.PyObject_Vectorcall(m, aS, ek, ej, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if ab == 0 {
		goto S
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto aM
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eq
	if eq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < er {
		goto aN
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = es
	if es != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if em != 0 {
		goto cf
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aT = jF
cd:
	if aT == 0 {
		goto k
	}
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < et {
		goto k
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu
	if eu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == ev {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
l:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == eC {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eF
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt == eF {
		goto U
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
U:
	aU = ar + 92
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	jL = m.G55
	bu = 154
	if eJ == eI {
		k = h
		u = aU
		l = bu
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	H = *(*int32)(unsafe.Add(a, uint32(jL)))
	if ac == H {
		goto V
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if eK&67108864 == 0 {
		goto cg
	}
	jN = Fn4368(m, ac, H)
	a = m.M
	cw = jN
aO:
	if cw == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
V:
	eP = m.G1
	Fn4346(m, eP+61959, 154, eP+2225)
	a = m.M
	Fn4347(m, ar, b+116, b+120, b+112)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eQ + 1
ch:
	jV = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[49])))
	jW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if eS == 0 {
		goto ci
	}
	jX = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, p, eR)
	a = m.M
	I = jX
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	eT = 157
	if I == 0 {
		f6 = eT
		goto aP
	}
	jZ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[50])))
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if eV == 0 {
		goto ck
	}
	j1 = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, g, eU, I)
	a = m.M
	eW = j1
cl:
	cx = 0
	if eW < cx {
		d = eT
		e = cx
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aQ
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	j3 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[49])))
	j4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e0 == 0 {
		goto cm
	}
	j5 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, o, eZ)
	a = m.M
	J = j5
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	e1 = 158
	if J == 0 {
		d = e1
		e = cx
		goto a
	}
	j7 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[51])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if e3 == 0 {
		goto co
	}
	j9 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, g, e2, J)
	a = m.M
	e4 = j9
cp:
	as = 0
	if e4 < as {
		d = e1
		e = as
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e5 {
		goto aR
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e6
	if e6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	kb = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[52])))
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if e8 == 0 {
		goto cq
	}
	kd = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, g, e7)
	a = m.M
	ad = kd
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	aV = 160
	if ad == 0 {
		d = aV
		e = as
		goto a
	}
	e9 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[42])))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[52])))
	kg = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cy, kg)
	a = m.M
	if aW == 0 {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		y = aW
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
	y = aW
aS:
	kk = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[53])))
	kl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fe == 0 {
		goto ct
	}
	km = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, y, fd)
	a = m.M
	ae = km
cu:
	if ae == 0 {
		f9 = y
		ga = aV
		gb = as
		goto aT
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aU
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	fh = 0
	fi = Fn4491(m, ad, ae)
	a = m.M
	if fh <= fi {
		goto cv
	}
	L = 0
	a5 = aV
	N = ae
	O = fh
m:
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if N == ah {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if L == 0 {
		goto X
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gg {
		goto Y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gh
	if gh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD == 0 {
		goto Z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gi {
		goto Z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gj
	if gj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	gk = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gk)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gk))) = kZ
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	if B == cI {
		goto cw
	}
	k0 = m.G5
	if B != k0 {
		goto cx
	}
cw:
	if B == 0 {
		goto aa
	}
	gl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gl {
		goto aa
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gm
	if gm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	gq = 0
	cL = cI
	ax = gq
	ay = gq
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	Fn4347(m, a6, b+88, b+92, b+96)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto aV
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gs
	if gs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	gt = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cL
	if bE == 0 {
		goto ab
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto ab
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ab:
	if ay == 0 {
		goto ac
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gw {
		goto ac
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gx
	if gx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	if ax == 0 {
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG == 0 {
		goto aW
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if k1 == az {
		goto aW
	}
	k2 = m.Env.PyException_SetTraceback(m, bG, az)
	a = m.M
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	*(*int32)(unsafe.Add(a, uint32(a6)+88)) = bG
	if bH == 0 {
		goto ae
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gA {
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gB
	if gB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	if bF == 0 {
		goto af
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gC {
		goto af
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gD
	if gD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
af:
	if az == 0 {
		goto ag
	}
	gE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gE {
		goto ag
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gF
	if gF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ag:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	k = h
	u = aU
	l = a5
b:
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = Z
	if bL == 0 {
		goto ah
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hl {
		goto ah
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hm
	if hm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ah:
	if j == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if i == 0 {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq != 0 {
		bU = x
		bV = k
		bW = c
		bX = l
		bY = r
		goto C
	}
	ii = c
	ij = k
	ik = i
	il = l
	im = r
	in = x
	goto bH
bU:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aX
	}
	ji = m.G16
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dM, jj)
	a = m.M
	if jk != 0 {
		goto cz
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	dY = dN
	goto bZ
aX:
	cj = Fn4370(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if cj != 0 {
		E = cj
		goto bW
	}
	dZ = 0
	d0 = 150
	goto b0
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bX:
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
cA:
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	ck = 2
	cl = b + 64
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dR
	if dR != 0 {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	F = ap
	bn = cl
	X = aq
	bo = ck
	goto Q
aY:
	k = f
	u = hi
	l = hj
	goto b
aZ:
	le = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lf = m.G21
	if le == lf {
		goto cC
	}
	Q = 0
	bJ = bl
	ai = P
	bK = -2147483648
aj:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	aE = Fn4371(m, ai, bJ, bK, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	if Q == cT {
		goto ak
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ha {
		goto ak
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hb
	if hb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = he
	hf = 174
	if aE == he {
		hi = aB
		hj = hf
		goto aY
	}
	cU = 0
	Fn4400(m, aE, cU, cU, cU)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hg {
		goto a1
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hh
	if hh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = f
	u = aB
	l = hf
	goto b
cD:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = g0 + 1
	aL = x
	aM = c
	aN = f
	U = b
	aO = g5
	aP = r
	goto aH
a2:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	g2 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[42])))
	cP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[43])))
	la = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cP, la)
	a = m.M
	if a8 == g1 {
		goto cE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	P = a8
	goto aZ
cG:
	if cO != 0 {
		goto a2
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = Z
	if bI == 0 {
		goto al
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gT {
		goto al
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gU
	if gU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
al:
	if j == 0 {
		goto am
	}
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if i == 0 {
		goto an
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto an
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	gZ = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 <= 1073741823 {
		goto cD
	}
	aL = x
	aM = c
	aN = f
	U = b
	aO = gZ
	aP = r
	goto aH
b4:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5 + 1
cH:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d6 + 1
cI:
	js = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	i = js
	j = cp
	goto b5
ao:
	goto cG
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a3:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gL
	if j == gL {
		goto ap
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if Z == 0 {
		goto aq
	}
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if i == 0 {
		c = aC
		h = f
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gQ {
		c = aC
		h = f
		goto j
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gR
	if gR != 0 {
		c = aC
		h = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = aC
	h = f
	goto j
a4:
	hi = ar + 92
	hj = gI
	goto aY
cK:
	aC = Fn4510(m, c, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC != 0 {
		goto cJ
	}
	gI = 176
	goto a4
a5:
	aB = ar + 92
	if c == cN {
		goto a2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k5 = m.G28
	if gG != k5 {
		goto cL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = k6 & 1
	goto ao
ar:
	if cM == 0 {
		goto cK
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[45])))
	cN = k4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto l
b6:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cM
	}
	jv = m.G16
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ea, jw)
	a = m.M
	if jx == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	cr = Fn4370(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	if cr == 0 {
		goto a6
	}
	aa = cr
	goto b8
b9:
	jB = m.Env.PyObject_GetAttr(m, aa, eb)
	a = m.M
	s = jB
	goto ca
cf:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto as
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jG = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[45])))
	if f == cs {
		cN = cs
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jH = m.G28
	if eA != jH {
		goto cN
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cM = jI & 1
	goto ar
cb:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ef {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ef + 1
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eg {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eg + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto a7
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	aS = bq
	ab = bp
	ej = 4
	ek = b + 64
	goto cc
cN:
	jJ = m.G29
	if eA == jJ {
		lF = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cM = base.F64_eq(lF, float64(0))
		goto ar
	}
	jK = m.Env.PyObject_RichCompare(m, f, cs, int32(2))
	a = m.M
	eB = Fn4488(m, jK)
	a = m.M
	if 0 <= eB {
		cM = eB
		goto ar
	}
	gI = 169
	goto a4
cg:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+84))
	if -1 < jP {
		goto n
	}
	if -1 < eK {
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if jQ&1073741824 == 0 {
		goto n
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if jR&64 == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if eL < 1 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = ct + 16
	eM = eL
cR:
	jS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if jS == H {
		goto V
	}
	eN = eM + -1
	if eN == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = cu + 4
	eM = eN
	goto cR
n:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ac, H)
	a = m.M
	cw = jU
	goto aO
cQ:
	cv = ac
cS:
	if cv == 0 {
		goto cT
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if eO != H {
		cv = eO
		goto cS
	}
	goto V
cT:
	jT = m.G18
	cw = base.B2i32(H == jT)
	goto aO
ci:
	jY = m.Env.PyObject_GetAttr(m, p, eR)
	a = m.M
	I = jY
	goto cj
aT:
	L = f9
	a5 = ga
	N = 0
	O = gb
	goto m
a:
	f9 = 0
	ga = d
	gb = e
	goto aT
a8:
	bC = 0
	Fn4400(m, g, bC, bC, bC)
	a = m.M
	d = 167
	e = bC
	goto a
a9:
	d = 164
	e = 0
	goto a
cU:
	aw = 0
	Fn4400(m, a4, aw, aw, aw)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f7 {
		d = a0
		e = aw
		goto a
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f8
	if f8 != 0 {
		d = a0
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a0
	e = aw
	goto a
aP:
	d = f6
	e = 0
	goto a
ck:
	j2 = m.Env.PyObject_SetAttr(m, g, eU, I)
	a = m.M
	eW = j2
	goto cl
cm:
	j6 = m.Env.PyObject_GetAttr(m, o, eZ)
	a = m.M
	J = j6
	goto cn
co:
	ka = m.Env.PyObject_SetAttr(m, g, e2, J)
	a = m.M
	e4 = ka
	goto cp
cq:
	ke = m.Env.PyObject_GetAttr(m, g, e7)
	a = m.M
	ad = ke
	goto cr
cs:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto cV
	}
	kh = m.G16
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, fb, ki)
	a = m.M
	if kj == 0 {
		d = aV
		e = as
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	fc = Fn4370(m, cy)
	a = m.M
	if fc == 0 {
		d = aV
		e = as
		goto a
	}
	y = fc
	goto aS
ct:
	kn = m.Env.PyObject_GetAttr(m, y, fd)
	a = m.M
	ae = kn
	goto cu
cv:
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fj {
		goto ba
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk
	if fk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fl {
		goto bb
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fm
	if fm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	if fi != 0 {
		cz = 0
		ko = m.G5
		Fn4400(m, g, cz, cz, ko)
		a = m.M
		d = 161
		e = cz
		goto a
	}
	kp = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[45])))
	if c == fn {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kq = m.G28
	if fo != kq {
		goto cX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = kr & 1
bc:
	if cA == 0 {
		goto a8
	}
cW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fr
	fs = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[42])))
	cB = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[46])))
	kv = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cB, kv)
	a = m.M
	if aX == fr {
		goto cY
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		z = aX
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft + 1
	z = aX
bd:
	kz = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[54])))
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fx == 0 {
		goto cZ
	}
	kB = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, z, fw)
	a = m.M
	n = kB
c0:
	fy = 0
	at = 164
	if n != 0 {
		goto c1
	}
	L = z
	a5 = at
	N = fy
	O = 0
	goto m
cX:
	ks = m.G29
	if fo == ks {
		lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cA = base.F64_eq(lG, float64(0))
		goto bc
	}
	fp = 0
	kt = m.Env.PyObject_RichCompare(m, c, fn, int32(2))
	a = m.M
	fq = Fn4488(m, kt)
	a = m.M
	if fp <= fq {
		cA = fq
		goto bc
	}
	d = 164
	e = fp
	goto a
cY:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto c2
	}
	kw = m.G16
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, fu, kx)
	a = m.M
	if ky == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fv = Fn4370(m, cB)
	a = m.M
	if fv == 0 {
		goto a9
	}
	z = fv
	goto bd
cZ:
	kC = m.Env.PyObject_GetAttr(m, z, fw)
	a = m.M
	n = kC
	goto c0
c1:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto be
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	fB = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[42])))
	cC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[46])))
	kE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cC, kE)
	a = m.M
	if aY == 0 {
		goto c3
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fC {
		A = aY
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fC + 1
	A = aY
bf:
	kI = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[55])))
	kJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if fG == 0 {
		goto c4
	}
	kK = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	au = kK
c5:
	if au == 0 {
		L = A
		a5 = at
		N = fy
		O = n
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto bg
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kN = m.G21
	if kM == kN {
		goto c6
	}
	af = n
	bv = -2147483645
	bw = dq
	bx = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kP
	fN = 0
	t = Fn4371(m, af, bw, bv, fN)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == fN {
		goto au
	}
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		goto au
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fQ {
		goto bh
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fR
	if fR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fS {
		goto bi
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fT
	if fT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bi:
	cF = 0
	if t == cF {
		d = at
		e = cF
		goto a
	}
	kQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[45])))
	if t != fU {
		goto c7
	}
	bz = 1
av:
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto bj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fZ
	if fZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	if bz == 0 {
		goto a8
	}
	a0 = 165
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[43])))
	K = Fn4350(m, kW)
	a = m.M
	if K == 0 {
		d = a0
		e = cF
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kY = m.G21
	if kX == kY {
		goto c8
	}
	ag = K
	a3 = 0
	bA = bl
	bB = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = Fn4371(m, ag, bA, bB, 0)
	a = m.M
	Fn4328(m, a3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto bk
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f5
	if f5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	if a4 != 0 {
		goto cU
	}
	f6 = a0
	goto aP
c3:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c9
	}
	kF = m.G16
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, fD, kG)
	a = m.M
	if kH == 0 {
		d = at
		e = n
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fE = Fn4370(m, cC)
	a = m.M
	if fE == 0 {
		d = at
		e = n
		goto a
	}
	A = fE
	goto bf
c4:
	kL = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	au = kL
	goto c5
c6:
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fJ + 1
da:
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK + 1
db:
	cD = 4
	cE = b + 64
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	af = aZ
	bv = cD
	bw = cE
	bx = av
	goto at
c7:
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G28
	if fV == kR {
		kS = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bz = kS & 1
		goto av
	}
	kT = m.G29
	if fV == kT {
		lH = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bz = base.F64_eq(lH, float64(0))
		goto av
	}
	fW = 0
	kU = m.Env.PyObject_RichCompare(m, t, fU, int32(2))
	a = m.M
	fX = Fn4488(m, kU)
	a = m.M
	if fW <= fX {
		bz = fX
		goto av
	}
	L = fW
	a5 = at
	N = t
	O = 0
	goto m
c8:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0 + 1
dc:
	f1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1 + 1
dd:
	cG = 2
	cH = b + 64
	f2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f2 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f3
	if f3 != 0 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ag = a1
	a3 = a2
	bA = cH
	bB = cG
	goto aw
cx:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
de:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a7 != 0 {
		goto df
	}
	cK = 0
bl:
	cL = B
	ax = cK
	ay = cJ
	goto cy
df:
	gp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gp {
		cK = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp + 1
	cK = a7
	goto bl
cL:
	k7 = m.G29
	if gG == k7 {
		lI = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cO = base.F64_eq(lI, float64(0))
		goto ao
	}
	k8 = m.Env.PyObject_RichCompare(m, c, cN, int32(2))
	a = m.M
	gH = Fn4488(m, k8)
	a = m.M
	if 0 <= gH {
		cO = gH
		goto ao
	}
	k = f
	u = aB
	l = 173
	goto b
cE:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto bm
	}
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, g4, lc)
	a = m.M
	if ld != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = f
	u = aB
	l = 174
	goto b
bm:
	cQ = Fn4370(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	if cQ != 0 {
		P = cQ
		goto aZ
	}
	k = f
	u = aB
	l = 174
	goto b
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
cC:
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < g6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = g6 + 1
dh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7 + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	cR = 1
	cS = b + 64
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = a9
	bJ = cS
	ai = aD
	bK = cR
	goto aj
bA:
	lj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+84))
	if -1 < lk {
		goto o
	}
	if -1 < hs {
		goto o
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if ll&1073741824 == 0 {
		goto o
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if lm&64 == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cW == 0 {
		goto dj
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if ht < 1 {
		al = aF
		goto i
	}
	cX = cW + 16
	hu = ht
dk:
	ln = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ln == R {
		goto q
	}
	hv = hu + -1
	if hv == 0 {
		al = aF
		goto i
	}
	cX = cX + 4
	hu = hv
	goto dk
o:
	lp = m.Env.PyErr_GivenExceptionMatches(m, aj, R)
	a = m.M
	cZ = lp
	goto aA
dj:
	cY = aj
dl:
	if cY == 0 {
		goto dm
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if hw != R {
		cY = hw
		goto dl
	}
	goto q
dm:
	lo = m.G18
	cZ = base.B2i32(R == lo)
	goto aA
bC:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dn
	}
	ls = m.G16
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, hB, lt)
	a = m.M
	if lu == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hC = Fn4370(m, c0)
	a = m.M
	if hC == 0 {
		goto d
	}
	C = hC
	goto aB
bD:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE + 1
dp:
	c1 = 2
	c2 = b + 64
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = bb
	S = bc
	bM = c2
	bN = c1
	goto r
bF:
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hR {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hR + 1
dq:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bf != 0 {
		goto dr
	}
	c5 = 0
bn:
	aH = c5
	aI = c4
	c6 = D
	goto bG
dr:
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		c5 = bf
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hS + 1
	c5 = bf
	goto bn
}
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, iG, b, cM, bM, bN, cN, bO, cO, iH, cP, iI, cQ, iJ, cR, iK int32
	var cS, ba, iL, bP, iM, bQ, cT, bR, cU, iN, cV, iO, cW, bb, iP, iQ int32
	var iR, ay, iS, cX, u, cY, aO, iT, bS, T, iU, cZ, bT, c0, bU, c1 int32
	var iV, U, h, i, c2, c3, iW, bV, iX, aP, c4, c5, iY, iZ, i0, c6 int32
	var bW, V, i1, c7, i2, c8, i3, i4, v, c9, da, i5, i6, bc, bd, db int32
	var dc, dd, de, az, aA, df, dg, i7, L, dh, di, dj, dk, dl, dm, dn int32
	var do, aB, d, dp, dq, dr, ds, dt, du, dv, dw, i8, i9, dx, dy, dz int32
	var dA, dB, o, dC, be, dD, dE, dF, bf, dG, dH, dI, dJ, dK, dL, dM int32
	var ja, bg, W, N, jb, dN, jc, jd, je, jf, jg, bX, dO, dP, bY, jh int32
	var dQ, bZ, dR, ji, jj, b0, dS, e, dT, jk, dU, jl, dV, jm, jn, l int32
	var X, dW, jo, b1, jp, aQ, dX, dY, jq, jr, js, dZ, z, jt, d0, ju int32
	var d1, jv, jw, Y, d2, d3, b2, d4, d5, d6, d7, jx, b3, jy, aR, d8 int32
	var d9, jz, jA, jB, ea, A, jC, eb, jD, ec, jE, jF, Z, ed, ee, b4 int32
	var ef, eg, eh, ei, jG, b5, jH, aS, ej, ek, jI, jJ, jK, el, B, jL int32
	var em, jM, en, jN, jO, aa, eo, ep, eq, er, es, et, eu, ev, b6, jP int32
	var jQ, jR, b7, ew, ex, jS, ey, jT, b8, ez, eA, b9, eB, eC, eD, ca int32
	var eE, eF, eG, eH, bh, eI, eJ, eK, eL, jU, eM, jV, eN, eO, bi, eP int32
	var eQ, jW, eR, eS, eT, ab, ac, ad, bj, ae, jX, eU, eV, jY, jZ, j0 int32
	var j1, j2, j3, aC, af, eW, bk, eX, eY, eZ, e0, e1, e2, e3, ag, e4 int32
	var cb, cc, bl, e5, C, w, O, ah, j4, j5, e6, j6, cd, e7, ce, e8 int32
	var e9, cf, bm, cg, fa, j7, j8, j9, fb, fc, fd, fe, ff, P, fg, fh int32
	var fi, aT, ka, ch, ai, kb, fj, ci, fk, cj, fl, kc, aj, n, j, fm int32
	var fn, kd, ck, ke, aU, fo, fp, kf, kg, kh, cl, ak, ki, fq, kj, fr int32
	var kk, kl, D, fs, ft, km, kn, bn, cm, fu, fv, fw, fx, fy, aD, fz int32
	var fA, ko, aV, fB, kp, bo, fC, fD, cn, fE, fF, fG, fH, E, fI, fJ int32
	var fK, fL, fM, kq, co, kr, aW, fN, fO, ks, kt, ku, cp, al, kv, fP int32
	var kw, fQ, kx, ky, x, fR, fS, kz, kA, bp, cq, fT, fU, fV, fW, aX int32
	var am, fX, fY, kB, Q, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, aY int32
	var aZ, a0, f9, ga, cr, gb, gc, gd, ge, gf, gg, gh, gi, gj, aE, aF int32
	var bq, gk, gl, F, aG, gm, br, gn, gp, gq, bs, gr, gs, gt, gu, kC int32
	var an, R, kD, gv, kE, kF, kG, kH, kI, cs, gw, gx, ct, kJ, gy, cu int32
	var gz, kK, kL, cv, gA, f, gB, kM, gC, kN, gD, kO, kP, c, g, gE int32
	var gF, kQ, cw, kR, a1, gG, gH, kS, kT, kU, gI, G, kV, gJ, kW, gK int32
	var kX, kY, ao, gL, gM, cx, gN, gO, gP, gQ, kZ, cy, k0, a2, gR, gS int32
	var k1, k2, k3, gT, H, k4, gU, k5, gV, k6, k7, ap, gW, gX, cz, gY int32
	var gZ, g0, g1, k8, cA, k9, a3, g2, g3, la, lb, lc, g4, I, ld, g5 int32
	var le, g6, lf, lg, aq, g7, g8, cB, g9, ha, hb, hc, lh, cC, li, a4 int32
	var hd, he, lj, lk, ll, hf, J, lm, hg, ln, hh, lo, lp, ar, hi, hj int32
	var cD, hk, hl, hm, hn, lq, cE, lr, a5, ho, hp, ls, lt, lu, hq, K int32
	var lv, hr, lw, hs, lx, ly, as, ht, hu, hv, hw, hx, hy, hz, hA, lz int32
	var lA, lB, a6, hB, hC, hD, hE, bt, hF, hG, hH, hI, hJ, bu, hK, hL int32
	var hM, bv, hN, hO, hP, hQ, hR, hS, hT, hU, a7, cF, lC, at, bw, bx int32
	var by, p, q, r, s, bz, aH, hV, hW, lD, lE, lF, lG, lH, lI, aI int32
	var S, hX, bA, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cG, cH int32
	var cI, cJ, cK, au, t, av, aw, ax, bB, h9, ia, bC, ib, ic, bD, id int32
	var ie, bE, ig, ih, ii, aJ, aK, aL, aM, aN, ij, ik, il, im, in, io int32
	var ip, iq, ir, y, k, bF, is, it, bG, iu, iv, bH, iw, ix, iy, bI int32
	var lJ, lK, lL, bJ, iz, iA, bK, iB, iC, bL, iD, iE, iF, a8, a9 int32
	var lM, lN int64
	_, _ = iR, lL
	cL = 0
	iG = m.G0
	b = iG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cM = m.G1
	lM = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lN
	if l3 == cL {
		goto an
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto u
	}
	if bM == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 21937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb + 21920
	iP = m.G12
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, bb+104287, b)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bK == 0 {
		goto v
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iB {
		goto v
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iC
	if iC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bL == 0 {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
w:
	iF = m.G1
	Fn4346(m, iF+21930, 382, iF+2225)
	a = m.M
	a8 = 0
	a9 = b
k:
	m.G0 = a9 + 144
	return a8
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bJ == 0 {
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iz {
		goto j
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iA
	if iA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 21937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI + 21920
	lJ = m.G12
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, bI+104287, b+32)
	a = m.M
	goto u
l:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	cY = b + 80 | 4
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bS = iT
bs:
	T = *(*int32)(unsafe.Add(a, uint32(bS)))
	if T == 0 {
		goto bt
	}
	iU = m.G5
	if T != iU {
		goto bu
	}
bt:
	cZ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if cZ != 0 {
		bS = cZ
		goto bs
	}
	bT = 0
	U = bT
	h = bT
	i = bT
bv:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[42])))
	bV = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	iX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bV, iX)
	a = m.M
	if aP == c2 {
		goto bw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c4 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	V = aP
by:
	i1 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[58])))
	i2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if c8 == 0 {
		goto bz
	}
	i3 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, V, c7)
	a = m.M
	v = i3
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	if v != 0 {
		goto bB
	}
	o = 0
b:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dC
	be = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if be == dC {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dF
	bf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bf == dF {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	if o == dI {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	ja = m.G55
	bg = 392
	if dM == dL {
		af = bg
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ja)))
	if W == N {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jb)+84))
	if dN&67108864 == 0 {
		goto bC
	}
	jc = Fn4368(m, W, N)
	a = m.M
	b0 = jc
ar:
	if b0 == 0 {
		af = bg
		goto m
	}
A:
	dS = m.G1
	Fn4346(m, dS+21930, 392, dS+2225)
	a = m.M
	Fn4347(m, aO, b+140, b+128, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
bD:
	jk = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[52])))
	jl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if dV == 0 {
		goto bE
	}
	jm = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, e, dU)
	a = m.M
	l = jm
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	X = 394
	if l == 0 {
		goto c
	}
	dW = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[42])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[52])))
	jp = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jo, b1, jp)
	a = m.M
	if aQ == 0 {
		goto bG
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dX {
		z = aQ
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dX + 1
	z = aQ
as:
	jt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[59])))
	ju = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if d1 == 0 {
		goto bH
	}
	jv = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, z, d0)
	a = m.M
	Y = jv
bI:
	if Y != 0 {
		goto bJ
	}
	ab = 0
	ac = z
	ad = X
e:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn4328(m, ac)
	a = m.M
	Fn4328(m, ab)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4328(m, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn4496(m, bj, b+112, b+108, b+104)
	a = m.M
	Fn4347(m, bj, b+124, b+120, b+116)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto at
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4348(m, bj, jY, jZ, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4391(m, bj, j1, j2, j3)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	af = ad
m:
	eW = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = U
	if bk == 0 {
		goto B
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eX {
		goto B
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eY
	if eY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eZ {
		goto C
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e0
	if e0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	e1 = 0
	if i == e1 {
		goto au
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e3
	ag = 0
	if e3 == ag {
		h4 = ag
		h5 = i
		h6 = ag
		h7 = ag
		h8 = af
		goto av
	}
	au = ag
	t = b
	av = ag
	aw = ag
	ax = af
f:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+140))
	if bB == 0 {
		goto D
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h9 {
		goto D
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ia
	if ia != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+136))
	if bC == 0 {
		goto E
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ib {
		goto E
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ic
	if ic != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
E:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if bD == 0 {
		goto F
	}
	id = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < id {
		goto F
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ie
	if ie != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if bE == 0 {
		goto G
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ig {
		goto G
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ih
	if ih != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	ii = m.G1
	Fn4346(m, ii+21930, ax, ii+2225)
	a = m.M
	aJ = 0
	aK = au
	aL = t
	aM = av
	aN = aw
aw:
	if aN == 0 {
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ij {
		goto H
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ik
	if ik != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if aK == 0 {
		goto I
	}
	il = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < il {
		goto I
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = im
	if im != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if aM == 0 {
		y = aJ
		k = aL
		goto g
	}
	in = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < in {
		y = aJ
		k = aL
		goto g
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = io
	if io != 0 {
		y = aJ
		k = aL
		goto g
	}
	ip = aJ
	iq = aL
	ir = aM
bK:
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
	y = ip
	k = iq
g:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if bF == 0 {
		goto J
	}
	is = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < is {
		goto J
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = it
	if it != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if bG == 0 {
		goto K
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iu {
		goto K
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iv
	if iv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if bH == 0 {
		a8 = y
		a9 = k
		goto k
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iw {
		a8 = y
		a9 = k
		goto k
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ix
	if ix != 0 {
		a8 = y
		a9 = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a8 = y
	a9 = k
	goto k
an:
	if l2 != 2 {
		goto br
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cT {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cT + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	iN = m.G9
	cV = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < cV {
		goto bN
	}
	iO = m.G9
	*(*int32)(unsafe.Add(a, uint32(iO))) = cV + 1
bN:
	cW = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	ay = cW
	goto l
ao:
	iH = m.G1
	cP = 0
	iI = Fn4490(m, l3, l1+l2<<2, b+80, b+64, l2, bM, iH+21937, cP)
	a = m.M
	if iI < cP {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cQ != 0 {
		ba = cQ
		goto bO
	}
	iJ = m.G9
	cR = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < cR {
		goto bP
	}
	iK = m.G9
	*(*int32)(unsafe.Add(a, uint32(iK))) = cR + 1
bP:
	cS = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	ba = cS
bO:
	if 1 < uint32(l2) {
		ay = ba
		goto l
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if iL == 0 {
		iy = l2
		goto aq
	}
	bP = l2 + 1
	if bP == 2 {
		ay = ba
		goto l
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b+64+bP<<2)))
	if iM == 0 {
		iy = bP
		goto aq
	}
	ay = ba
	goto l
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cO {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cO + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	goto ao
bq:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cN {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	goto ap
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
bS:
	bU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c1 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c1 + 1
bT:
	iV = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	h = bU
	i = iV
	goto bv
L:
	au = cH
	t = cG
	av = cI
	aw = cJ
	ax = cK
	goto f
av:
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	cG = b
	cH = h4
	cI = h6
	cJ = h7
	cK = h8
	goto L
M:
	e5 = 0
	C = cb
	w = e5
	O = e5
	ah = cc
bU:
	if bl != 0 {
		goto bV
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j5 = m.G32
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if j4 != j5 {
		goto bW
	}
	if e6 <= ah {
		goto n
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(j6+ah<<2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if e7 < 1073741824 {
		e9 = e7
		cf = cd
		goto ax
	}
	bm = cd
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	P = bm
	fg = ah + 1
bX:
	if O == 0 {
		goto N
	}
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto N
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	ch = ka
bY:
	ai = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ai == 0 {
		goto bZ
	}
	kb = m.G5
	if ai != kb {
		goto b0
	}
bZ:
	fj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if fj != 0 {
		ch = fj
		goto bY
	}
	ci = 0
	aj = ci
	n = ci
	j = ci
b1:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fm
	fn = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[42])))
	ck = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[46])))
	ke = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kd, ck, ke)
	a = m.M
	if aU == fm {
		goto b2
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fo {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ak = aU
b4:
	ki = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[60])))
	kj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fr == 0 {
		goto b5
	}
	kk = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, ak, fq)
	a = m.M
	D = kk
b6:
	if D == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fs {
		goto az
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ft
	if ft != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	km = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kn = m.G21
	if km == kn {
		goto b7
	}
	fy = 0
	aD = D
	fz = cY
	fA = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fy
	ko = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	if aV == 0 {
		fI = aD
		goto b9
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fB {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB + 1
ca:
	kp = m.Env.PyObject_Vectorcall(m, aD, fz, fA, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kp
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fE {
		goto aA
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fF
	if fF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E != 0 {
		goto cb
	}
	fI = 0
b9:
	aY = fI
	aZ = w
	a0 = 399
cc:
	if aY == 0 {
		aE = aZ
		aF = a0
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f9 {
		aE = aZ
		aF = a0
		goto h
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ga
	if ga != 0 {
		aE = aZ
		aF = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aE = aZ
	aF = a0
h:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq == 0 {
		goto Q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gk {
		goto Q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gl
	if gl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Q:
	F = aE
	aG = aF
cd:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gm
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if br == gm {
		goto R
	}
	gn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gn {
		goto R
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gp
	if gp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
R:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gq
	bs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs == gq {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
S:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	kC = m.G55
	if gu == gt {
		S = aG
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	R = *(*int32)(unsafe.Add(a, uint32(kC)))
	if an == R {
		goto T
	}
	kD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(kD)+84))
	if gv&67108864 == 0 {
		goto ce
	}
	kE = Fn4368(m, an, R)
	a = m.M
	cv = kE
aC:
	if cv == 0 {
		S = aG
		goto o
	}
T:
	gA = m.G1
	Fn4346(m, gA+21930, aG, gA+2225)
	a = m.M
	Fn4347(m, aT, b+128, b+140, b+136)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gB + 1
cf:
	kM = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[52])))
	kN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if gD == 0 {
		goto cg
	}
	kO = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, f, gC)
	a = m.M
	c = kO
ch:
	g = 402
	if c != 0 {
		goto ci
	}
	gE = 0
	bw = gE
	bx = gE
	by = g
U:
	p = bw
	q = 0
	r = bx
	s = by
a:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	Fn4328(m, q)
	a = m.M
	Fn4328(m, r)
	a = m.M
	Fn4328(m, p)
	a = m.M
	Fn4496(m, bz, b+116, b+120, b+124)
	a = m.M
	Fn4347(m, bz, b+104, b+108, b+112)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto aD
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hW
	if hW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4348(m, bz, lD, lE, lF)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4391(m, bz, lG, lH, lI)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	S = s
o:
	hX = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = aj
	if bA == 0 {
		goto V
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hY {
		goto V
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ
	if hZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
V:
	if j == 0 {
		goto W
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h0 {
		goto W
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if h1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	if n == 0 {
		cG = b
		cH = P
		cI = F
		cJ = d
		cK = S
		goto L
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h2 {
		cG = b
		cH = P
		cI = F
		cJ = d
		cK = S
		goto L
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h3
	if h3 != 0 {
		au = P
		t = b
		av = F
		aw = d
		ax = S
		goto f
	}
	h4 = P
	h5 = n
	h6 = F
	h7 = d
	h8 = S
	goto av
aE:
	ab = eS
	ac = 0
	ad = eT
	goto e
c:
	eS = 0
	eT = X
	goto aE
cj:
	bi = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	eP = 0
	eQ = 397
	if bi != 0 {
		goto ck
	}
	au = 0
	t = b
	av = eP
	aw = d
	ax = eQ
	goto f
bw:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aF
	}
	iY = m.G16
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c5, iZ)
	a = m.M
	if i0 != 0 {
		goto cl
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	o = c6
	goto b
aF:
	bW = Fn4370(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	if bW != 0 {
		V = bW
		goto by
	}
	o = 0
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bz:
	i4 = m.Env.PyObject_GetAttr(m, V, c7)
	a = m.M
	v = i4
	goto bA
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto aG
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	i5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i6 = m.G21
	if i5 == i6 {
		goto cm
	}
	az = v
	aA = 0
	df = b + 84
	dg = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	i7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	if L == 0 {
		o = az
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dh + 1
co:
	di = m.Env.PyObject_Vectorcall(m, az, df, dg, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	if aA == 0 {
		goto X
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dj {
		goto X
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	if dk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto aH
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto aI
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if di == aB {
		goto cp
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	if h == dp {
		goto Y
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	if U == 0 {
		goto Z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto aa
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i8 = m.G32
	if dw == i8 {
		goto cq
	}
	i9 = m.G31
	if dw != i9 {
		goto cj
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	dx = 0
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		cb = d
		cc = dx
		bl = dx
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
	dz = 0
	cb = d
	cc = dz
	bl = dz
	goto M
cm:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < db {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = db + 1
cr:
	dc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dc {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dc + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto aJ
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	az = bd
	aA = bc
	df = b + 80
	dg = 2
	goto cn
cp:
	if d == 0 {
		o = aB
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		o = aB
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		o = aB
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = aB
	goto b
bC:
	jd = *(*int32)(unsafe.Add(a, uint32(W)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < je {
		goto p
	}
	if -1 < dN {
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if jf&1073741824 == 0 {
		goto p
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if jg&64 == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bX == 0 {
		goto ct
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dO < 1 {
		af = bg
		goto m
	}
	dP = dO
	bY = bX + 16
cu:
	jh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if jh == N {
		goto A
	}
	dQ = dP + -1
	if dQ == 0 {
		af = bg
		goto m
	}
	dP = dQ
	bY = bY + 4
	goto cu
p:
	jj = m.Env.PyErr_GivenExceptionMatches(m, W, N)
	a = m.M
	b0 = jj
	goto ar
ct:
	bZ = W
cv:
	if bZ == 0 {
		goto cw
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if dR != N {
		bZ = dR
		goto cv
	}
	goto A
cw:
	ji = m.G18
	b0 = base.B2i32(N == ji)
	goto ar
bE:
	jn = m.Env.PyObject_GetAttr(m, e, dU)
	a = m.M
	l = jn
	goto bF
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cx
	}
	jq = m.G16
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, dY, jr)
	a = m.M
	if js == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	dZ = Fn4370(m, b1)
	a = m.M
	if dZ == 0 {
		goto c
	}
	z = dZ
	goto as
bH:
	jw = m.Env.PyObject_GetAttr(m, z, d0)
	a = m.M
	Y = jw
	goto bI
bJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d2 {
		goto aK
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d3
	if d3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	b2 = 0
	d4 = Fn4531(m, l, Y)
	a = m.M
	if d4 < b2 {
		ab = Y
		ac = b2
		ad = X
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto aL
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	if d4 == 0 {
		goto aM
	}
	d7 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[42])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[52])))
	jy = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jx, b3, jy)
	a = m.M
	if aR == 0 {
		goto cy
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d8 {
		A = aR
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d8 + 1
	A = aR
aN:
	jC = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[62])))
	jD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if ec == 0 {
		goto cz
	}
	jE = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, A, eb)
	a = m.M
	Z = jE
cA:
	if Z == 0 {
		ab = A
		ac = b2
		ad = X
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto aO
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	b4 = 0
	ef = Fn4531(m, l, Z)
	a = m.M
	if b4 <= ef {
		goto cB
	}
	ab = b4
	ac = Z
	ad = X
	goto e
q:
	jS = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < ey {
		goto cC
	}
	jT = m.G5
	*(*int32)(unsafe.Add(a, uint32(jT))) = ey + 1
cC:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ez = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ez {
		goto aP
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eA
	if eA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eB {
		goto aQ
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC
	if eC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eD {
		goto ab
	}
	ca = eD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		eF = ca
		goto cD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE
cD:
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	eH = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = U
	if bh == 0 {
		goto ac
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eI {
		goto ac
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eJ
	if eJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ac:
	if h == 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eK {
		goto ad
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eL
	if eL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	jU = m.G5
	if i == 0 {
		y = jU
		k = b
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	jV = m.G5
	if 1073741823 < eM {
		y = jV
		k = b
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	eO = m.G5
	if eN == 0 {
		ip = eO
		iq = b
		ir = i
		goto bK
	}
	y = eO
	k = b
	goto g
aM:
	ew = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ew {
		goto q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ex
	if ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto q
cy:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cE
	}
	jz = m.G16
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, d9, jA)
	a = m.M
	if jB == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ea = Fn4370(m, b3)
	a = m.M
	if ea == 0 {
		goto c
	}
	A = ea
	goto aN
cz:
	jF = m.Env.PyObject_GetAttr(m, A, eb)
	a = m.M
	Z = jF
	goto cA
cB:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	if ef == 0 {
		goto aM
	}
	ei = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[42])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[52])))
	jH = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jG, b5, jH)
	a = m.M
	if aS == 0 {
		goto cF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ej {
		B = aS
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej + 1
	B = aS
aS:
	jL = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[63])))
	jM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if en == 0 {
		goto cG
	}
	jN = m.T0[en].(func(*base.Module, int32, int32) int32)(m, B, em)
	a = m.M
	aa = jN
cH:
	if aa == 0 {
		ab = b4
		ac = B
		ad = X
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eo {
		goto aT
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ep
	if ep != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	eq = 0
	er = Fn4531(m, l, aa)
	a = m.M
	if eq <= er {
		goto cI
	}
	ab = aa
	ac = eq
	ad = X
	goto e
cF:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto cJ
	}
	jI = m.G16
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, ek, jJ)
	a = m.M
	if jK == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	el = Fn4370(m, b5)
	a = m.M
	if el == 0 {
		goto c
	}
	B = el
	goto aS
cG:
	jO = m.Env.PyObject_GetAttr(m, B, em)
	a = m.M
	aa = jO
	goto cH
cI:
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aU:
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto aV
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ev
	if ev != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if er == b6 {
		goto q
	}
	jP = m.Env.PyThreadState_Get(m)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4391(m, jP, jQ, e, jR)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	eS = b6
	eT = 395
	goto aE
ck:
	jW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jW)+112))
	if eR != 0 {
		cb = bi
		cc = -1
		bl = eR
		goto M
	}
	au = 0
	t = b
	av = eP
	aw = d
	ax = eQ
	goto f
au:
	e4 = 0
	au = e4
	t = b
	av = e4
	aw = e1
	ax = af
	goto f
d:
	bw = 0
	bx = c
	by = at
	goto U
aW:
	at = 403
	goto d
cK:
	bw = 0
	bx = c
	by = 403
	goto U
n:
	fb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fb {
		goto aX
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fc
	if fc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aJ = fd
		aK = O
		aL = b
		aM = w
		aN = d
		goto aw
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aJ = ff
	aK = O
	aL = b
	aM = w
	aN = d
	goto aw
bV:
	cg = m.T0[bl].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	if cg != 0 {
		P = cg
		fg = ah
		goto bX
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto n
	}
	j7 = m.G23
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = Fn4390(m, fa, j8)
	a = m.M
	if j9 != 0 {
		goto cL
	}
	au = O
	t = b
	av = w
	aw = d
	ax = 397
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(cf))) = e9 + 1
	bm = cf
	goto ay
bW:
	if e6 <= ah {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C+ah<<2+16)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e8 {
		bm = ce
		goto ay
	}
	e9 = e8
	cf = ce
	goto ax
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
b0:
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fk + 1
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fl {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fl + 1
cN:
	kc = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	n = kc
	j = cj
	goto b1
aY:
	goto cK
ae:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	C = lC
	w = cF
	O = P
	ah = fg
	goto bU
i:
	cF = a7
	goto ae
aZ:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a7 = hU
	goto i
O:
	aE = w
	aF = 399
	goto h
b2:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto a0
	}
	kf = m.G16
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, fp, kg)
	a = m.M
	if kh != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto O
a0:
	cl = Fn4370(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	if cl == 0 {
		goto O
	}
	ak = cl
	goto b4
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
b5:
	kl = m.Env.PyObject_GetAttr(m, ak, fq)
	a = m.M
	D = kl
	goto b6
b7:
	bn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fu {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fu + 1
cP:
	fv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fv {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fv + 1
cQ:
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto a1
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fx
	if fx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	fy = bn
	aD = cm
	fz = b + 80
	fA = 3
	goto b8
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a2:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gd
	if j == gd {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if aj == 0 {
		goto ag
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gg {
		goto ag
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gh
	if gh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	if n == 0 {
		a7 = E
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gi {
		a7 = E
		goto i
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gj
	if gj == 0 {
		hU = E
		goto aZ
	}
	cF = E
	goto ae
cb:
	if w == 0 {
		goto ah
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		goto ah
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	if fK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fL
	fM = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[42])))
	co = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[46])))
	kr = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kq, co, kr)
	a = m.M
	if aW == fL {
		goto cS
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fN + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	al = aW
cU:
	kv = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[64])))
	kw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if fQ == 0 {
		goto cV
	}
	kx = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, al, fP)
	a = m.M
	x = kx
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	if x != 0 {
		goto cX
	}
	F = E
	aG = 400
	goto cd
cS:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a3
	}
	ks = m.G16
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, fO, kt)
	a = m.M
	if ku != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
cZ:
	aE = E
	aF = 400
	goto h
a3:
	cp = Fn4370(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	if cp != 0 {
		al = cp
		goto cU
	}
	goto cZ
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cV:
	ky = m.Env.PyObject_GetAttr(m, al, fP)
	a = m.M
	x = ky
	goto cW
cX:
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto a4
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a4:
	kz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kA = m.G21
	if kz == kA {
		goto c0
	}
	aX = x
	am = 0
	fX = -2147483645
	fY = cY
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	kB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q == 0 {
		f8 = am
		goto c2
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ + 1
c3:
	f0 = m.Env.PyObject_Vectorcall(m, aX, fY, fX, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f0
	if am == 0 {
		goto ai
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f1 {
		goto ai
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f2
	if f2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	f3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f3 {
		goto a5
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4
	if f4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a6:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f7
	if f0 != 0 {
		goto cR
	}
	f8 = f7
c2:
	aY = f8
	aZ = E
	a0 = 400
	goto cc
c0:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
c4:
	fU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fU {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fV {
		goto a7
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fW
	if fW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	aX = bp
	am = cq
	fX = 4
	fY = b + 80
	goto c1
ce:
	kF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+84))
	if -1 < kG {
		goto r
	}
	if -1 < gv {
		goto r
	}
	kH = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if kH&1073741824 == 0 {
		goto r
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if kI&64 == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(an)+172))
	if cs == 0 {
		goto c6
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if gw < 1 {
		S = aG
		goto o
	}
	gx = gw
	ct = cs + 16
c7:
	kJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if kJ == R {
		goto T
	}
	gy = gx + -1
	if gy == 0 {
		S = aG
		goto o
	}
	gx = gy
	ct = ct + 4
	goto c7
r:
	kL = m.Env.PyErr_GivenExceptionMatches(m, an, R)
	a = m.M
	cv = kL
	goto aC
c6:
	cu = an
c8:
	if cu == 0 {
		goto c9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if gz != R {
		cu = gz
		goto c8
	}
	goto T
c9:
	kK = m.G18
	cv = base.B2i32(R == kK)
	goto aC
cg:
	kP = m.Env.PyObject_GetAttr(m, f, gC)
	a = m.M
	c = kP
	goto ch
ci:
	gF = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[42])))
	cw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[52])))
	kR = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cw, kR)
	a = m.M
	if a1 == 0 {
		goto da
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		G = a1
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gG + 1
	G = a1
a8:
	kV = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[65])))
	kW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if gK == 0 {
		goto db
	}
	kX = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, G, gJ)
	a = m.M
	ao = kX
dc:
	if ao != 0 {
		goto dd
	}
	p = 0
	q = G
	r = c
	s = g
	goto a
da:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto de
	}
	kS = m.G16
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, gH, kT)
	a = m.M
	if kU == 0 {
		at = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gI = Fn4370(m, cw)
	a = m.M
	if gI == 0 {
		at = g
		goto d
	}
	G = gI
	goto a8
db:
	kY = m.Env.PyObject_GetAttr(m, G, gJ)
	a = m.M
	ao = kY
	goto dc
dd:
	gL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	cx = 0
	gN = Fn4531(m, c, ao)
	a = m.M
	if gN < cx {
		p = ao
		q = cx
		r = c
		s = g
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gO {
		goto ba
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gP
	if gP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ba:
	if gN == 0 {
		goto s
	}
	gQ = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[42])))
	cy = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[52])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cy, k0)
	a = m.M
	if a2 == 0 {
		goto df
	}
	gR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gR {
		H = a2
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gR + 1
	H = a2
bb:
	k4 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[59])))
	k5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if gV == 0 {
		goto dg
	}
	k6 = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, H, gU)
	a = m.M
	ap = k6
dh:
	if ap == 0 {
		p = H
		q = cx
		r = c
		s = g
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gW {
		goto bc
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gX
	if gX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	cz = 0
	gY = Fn4531(m, c, ap)
	a = m.M
	if cz <= gY {
		goto di
	}
	p = cz
	q = ap
	r = c
	s = g
	goto a
t:
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hD {
		goto bd
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hE
	if hE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bt == 0 {
		goto aj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hF {
		goto aj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hG
	if hG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto be
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hI
	if hI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
be:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hJ
	bu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bu == hJ {
		goto ak
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hK {
		goto ak
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hL
	if hL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ak:
	hM = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = aj
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hN
	if bv == hN {
		goto al
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hO {
		goto al
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hP
	if hP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
al:
	if j == 0 {
		goto am
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hQ {
		goto am
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hR
	if hR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if n == 0 {
		a7 = F
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hS {
		a7 = F
		goto i
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hT
	if hT != 0 {
		cF = F
		goto ae
	}
	hU = F
	goto aZ
s:
	hB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hB {
		goto t
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hC
	if hC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto t
df:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dj
	}
	k1 = m.G16
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gS, k2)
	a = m.M
	if k3 == 0 {
		at = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gT = Fn4370(m, cy)
	a = m.M
	if gT == 0 {
		at = g
		goto d
	}
	H = gT
	goto bb
dg:
	k7 = m.Env.PyObject_GetAttr(m, H, gU)
	a = m.M
	ap = k7
	goto dh
di:
	gZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	if gY == 0 {
		goto s
	}
	g1 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[42])))
	cA = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[52])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cA, k9)
	a = m.M
	if a3 == 0 {
		goto dk
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g2 {
		I = a3
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = g2 + 1
	I = a3
bg:
	ld = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[62])))
	le = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if g6 == 0 {
		goto dl
	}
	lf = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, I, g5)
	a = m.M
	aq = lf
dm:
	if aq == 0 {
		p = cz
		q = I
		r = c
		s = g
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g7 {
		goto bh
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g8
	if g8 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bh:
	cB = 0
	g9 = Fn4531(m, c, aq)
	a = m.M
	if cB <= g9 {
		goto dn
	}
	p = aq
	q = cB
	r = c
	s = g
	goto a
dk:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto do
	}
	la = m.G16
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, g3, lb)
	a = m.M
	if lc == 0 {
		at = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	g4 = Fn4370(m, cA)
	a = m.M
	if g4 == 0 {
		at = g
		goto d
	}
	I = g4
	goto bg
dl:
	lg = m.Env.PyObject_GetAttr(m, I, g5)
	a = m.M
	aq = lg
	goto dm
dn:
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto bi
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	if g9 == 0 {
		goto s
	}
	hc = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[42])))
	cC = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[52])))
	li = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cC, li)
	a = m.M
	if a4 == 0 {
		goto dp
	}
	hd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hd {
		J = a4
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd + 1
	J = a4
bj:
	lm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[63])))
	ln = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if hh == 0 {
		goto dq
	}
	lo = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, J, hg)
	a = m.M
	ar = lo
dr:
	if ar != 0 {
		goto ds
	}
	p = J
	q = cB
	r = c
	s = 403
	goto a
dp:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dt
	}
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, he, lk)
	a = m.M
	if ll == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	hf = Fn4370(m, cC)
	a = m.M
	if hf == 0 {
		goto aW
	}
	J = hf
	goto bj
dq:
	lp = m.Env.PyObject_GetAttr(m, J, hg)
	a = m.M
	ar = lp
	goto dr
ds:
	hi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hi {
		goto bk
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hj
	if hj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	cD = 0
	hk = Fn4531(m, c, ar)
	a = m.M
	if !(cD <= hk) {
		p = cD
		q = ar
		r = c
		s = g
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hl {
		goto bl
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hm
	if hm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	if hk == 0 {
		goto s
	}
	hn = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[42])))
	cE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[52])))
	lr = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cE, lr)
	a = m.M
	if a5 == 0 {
		goto du
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ho {
		K = a5
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ho + 1
	K = a5
bm:
	lv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[66])))
	lw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if hs == 0 {
		goto dv
	}
	lx = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, K, hr)
	a = m.M
	as = lx
dw:
	if as != 0 {
		goto dx
	}
	p = cD
	q = K
	r = c
	s = 403
	goto a
du:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dy
	}
	ls = m.G16
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, hp, lt)
	a = m.M
	if lu == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	hq = Fn4370(m, cE)
	a = m.M
	if hq == 0 {
		goto aY
	}
	K = hq
	goto bm
dv:
	ly = m.Env.PyObject_GetAttr(m, K, hr)
	a = m.M
	as = ly
	goto dw
dx:
	ht = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ht {
		goto bn
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hu
	if hu != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	hv = 0
	hw = Fn4531(m, c, as)
	a = m.M
	if !(hv <= hw) {
		p = as
		q = hv
		r = c
		s = g
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hx {
		goto bo
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hy
	if hy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	hz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hz {
		goto bp
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hA
	if hA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	if hw == 0 {
		goto t
	}
	lz = m.Env.PyThreadState_Get(m)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4391(m, lz, lA, f, lB)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	bw = a6
	bx = a6
	by = 404
	goto U
}
func Fn9615(m *base.Module, l0 int32) int32 {
	a := m.M
	var be, iI, b, da, iJ, b0, iK, aG, db, dc, iL, iM, iN, bf, b1, b2 int32
	var z, iO, iP, iQ, iR, dd, de, df, dg, dh, di, iS, dj, iT, b3, iU int32
	var aH, dk, dl, iV, iW, iX, dm, b4, iY, b5, iZ, aI, dn, do, i0, i1 int32
	var i2, dp, b6, D, i3, dq, dr, P, i4, ds, dt, i5, i6, du, g, dv int32
	var i7, dw, dx, Q, dy, dz, dA, bg, i8, R, dB, i9, bh, bi, dC, dD int32
	var dE, dF, aJ, dG, dH, ap, dI, aK, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bj, ja, b7, S, jb, dS, b8, dT, b9, dU, jc, T, w, x, dV int32
	var jd, ca, je, aL, cb, dW, dX, jf, jg, jh, bk, ji, aM, bl, dY, jj int32
	var dZ, d0, jk, cc, jl, aN, d1, d2, jm, jn, jo, cd, jp, jq, ce, cf int32
	var d3, d4, E, jr, js, aq, ar, d5, d6, cg, ch, d7, d8, U, F, bm int32
	var bn, d9, aO, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, jt int32
	var em, ju, en, jv, jw, jx, eo, jy, jz, jA, jB, as, ep, eq, ci, er int32
	var es, et, eu, bo, bp, ev, ew, bq, ex, ey, br, ez, eA, eB, cj, ck int32
	var cl, V, jC, eC, jD, jE, jF, eD, jG, jH, jI, jJ, u, eE, eF, eG int32
	var eH, eI, jK, jL, jM, jN, jO, cm, eJ, eK, jP, cn, eL, bs, eM, eN int32
	var eO, eP, aP, bt, eQ, eR, co, bu, W, jQ, eS, jR, eT, jS, jT, q int32
	var bv, aQ, eU, eV, eW, eX, jU, cp, jV, aR, eY, eZ, jW, jX, jY, e0 int32
	var cq, X, jZ, e1, j0, e2, j1, j2, at, e3, e4, e5, j3, j4, c, e6 int32
	var e7, e8, e9, fa, fb, Y, fc, fd, j5, cr, j6, aS, fe, ff, j7, j8 int32
	var j9, fg, A, ka, fh, kb, fi, kc, kd, r, cs, bw, fj, fk, fl, fm int32
	var ke, ct, kf, aT, fn, fo, kg, kh, ki, fp, B, kj, fq, kk, fr, kl int32
	var km, Z, fs, ft, kn, ko, d, fu, fv, fw, fx, cu, fy, fz, fA, kp int32
	var cv, kq, aU, fB, fC, kr, ks, kt, fD, cw, aa, fE, ku, kv, fF, kw int32
	var kx, ky, ab, fG, fH, cx, fI, fJ, fK, fL, fM, kz, cy, kA, aV, fN int32
	var fO, kB, kC, kD, fP, cz, ac, fQ, kE, kF, fR, kG, kH, kI, ad, fS int32
	var fT, cA, fU, fV, fW, fX, fY, kJ, cB, kK, aW, fZ, f0, kL, kM, kN int32
	var f1, cC, G, kO, f2, f3, ae, kP, f4, f5, kQ, kR, f6, h, f7, kS int32
	var f8, f9, af, ga, gb, gc, bx, kT, ag, gd, kU, by, bz, ge, gf, gg int32
	var gh, aX, gi, au, gj, gk, aY, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var bA, kV, cD, ah, kW, gv, cE, gw, cF, gx, kX, ai, s, t, gy, kY int32
	var kZ, k0, k1, gz, gA, k2, cG, k3, aZ, gB, gC, k4, k5, k6, cH, k7 int32
	var k8, cI, cJ, gD, gE, H, k9, la, av, aw, gF, gG, cK, cL, gH, gI int32
	var I, aj, bB, bC, gJ, a0, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, lb, gY, lc, gZ, ld, bD, bE, g0, g1, ak, bF, g2 int32
	var g3, g4, ax, ay, az, al, le, g5, lf, lg, lh, g6, li, lj, lk, ll int32
	var v, g7, g8, g9, ha, hb, lm, ln, lo, lp, lq, cM, hc, hd, lr, cN int32
	var he, bG, hf, hg, hh, hi, bH, bI, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, bJ, hs, ht, hu, hv, hw, hx, hy, hz, hA, ls, lt, hB, lu, lv int32
	var lw, lx, aA, hC, hD, hE, hF, e, f, ly, hG, i, cO, hH, hI, lz int32
	var hJ, hK, a1, cP, hL, y, hM, hN, hO, cQ, hP, lA, cR, lB, a2, hQ int32
	var hR, lC, lD, lE, hS, cS, am, lF, hT, lG, hU, lH, lI, C, cT, hV int32
	var hW, hX, lJ, lK, aB, a3, hY, hZ, cU, cV, h0, h1, an, bK, bL, bM int32
	var lL, bN, h2, h3, h4, h5, cW, J, h6, bO, h7, lM, lN, h8, h9, ia int32
	var bP, lO, lP, cX, cY, ib, ic, id, ie, lQ, cZ, lR, a4, ig, ih, lS int32
	var lT, lU, ii, c0, c1, c2, K, L, N, O, ij, ik, l, n, o, p int32
	var il, im, in, a5, a6, a7, io, a8, a9, ba, bb, bc, bd, j, k, bQ int32
	var c3, c4, c5, c6, c7, c8, bR, ip, iq, ao, bS, bT, bU, bV, bW, bX int32
	var ir, is, bY, it, iu, bZ, iv, iw, ix, iy, iz, c9, aC, aD, aE, aF int32
	var iA, iB, iC, iD, iE, iF, iG, iH int32
	be = 0
	iI = m.G0
	b = iI - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	da = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[67])))
	b0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[68])))
	iK = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, b0, iK)
	a = m.M
	if aG == be {
		goto bs
	}
	db = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = db + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	z = aG
bu:
	iO = m.G9
	if z == iO {
		goto ac
	}
	iP = m.G10
	if z == iP {
		goto ac
	}
	iQ = m.G5
	if z != iQ {
		goto bv
	}
ac:
	iR = m.G9
	df = base.B2i32(z == iR)
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = di
	iS = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[67])))
	if df == di {
		goto bx
	}
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[69])))
	iU = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, dj, b3, iU)
	a = m.M
	if aH == 0 {
		goto by
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	W = aH
bA:
	jQ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[70])))
	jR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if eT == 0 {
		goto bB
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, W, eS)
	a = m.M
	q = jS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bv = 0
	aQ = 608
	if q == bv {
		j = bv
		k = aQ
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eW + 1
bD:
	eX = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[67])))
	cp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[71])))
	jV = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cp, jV)
	a = m.M
	if aR == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eY + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	X = aR
bG:
	jZ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[72])))
	j0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e2 == 0 {
		goto bH
	}
	j1 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, X, e1)
	a = m.M
	at = j1
bI:
	if at == 0 {
		j = bv
		k = aQ
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = m.Env.PyObject_VectorcallMethod(m, j4, b+4, int32(-2147483646), e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		goto ag
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e7
	if e7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e8 {
		goto ah
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e9
	if e9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fa {
		goto ai
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fb
	if fb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if c == Y {
		c3 = Y
		c4 = Y
		c5 = aQ
		c6 = Y
		c7 = Y
		c8 = Y
		goto aj
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	fd = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[67])))
	cr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[69])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cr, j6)
	a = m.M
	if aS == fc {
		goto bJ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		A = aS
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fe + 1
	A = aS
ak:
	ka = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[70])))
	kb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fi == 0 {
		goto bK
	}
	kc = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, A, fh)
	a = m.M
	r = kc
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	cs = 0
	bw = 609
	if r == cs {
		a5 = A
		a6 = bw
		a7 = cs
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto al
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fl + 1
bM:
	fm = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[67])))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[71])))
	kf = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ke, ct, kf)
	a = m.M
	if aT == 0 {
		goto bN
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		B = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fn + 1
	B = aT
am:
	kj = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[74])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fr == 0 {
		goto bO
	}
	kl = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, B, fq)
	a = m.M
	Z = kl
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if Z == 0 {
		a5 = B
		a6 = bw
		a7 = cs
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = m.Env.PyObject_VectorcallMethod(m, ko, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fu {
		goto ao
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	if fv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		goto aq
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if d != 0 {
		goto bQ
	}
	a5 = cu
	a6 = bw
	a7 = 0
f:
	io = 0
	a8 = a5
	a9 = io
	ba = c
	bb = a6
	bc = io
	bd = a7
g:
	c3 = a8
	c4 = a9
	c5 = bb
	c6 = bc
	c7 = bd
	c8 = ba
aj:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bR == 0 {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ip {
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iq
	if iq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
j:
	ao = c3
	bS = c4
	bT = c8
	bU = c5
	bV = c6
	bW = c7
k:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX == 0 {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ir {
		goto l
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = is
	if is != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
l:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto m
	}
	it = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < it {
		goto m
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iu
	if iu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bZ == 0 {
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iv {
		goto n
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iw
	if iw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ix {
		goto o
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iy
	if iy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	iz = m.G1
	Fn9503(m, iz+15245, bU, iz+2801)
	a = m.M
	c9 = 0
	aC = bS
	aD = bT
	aE = bV
	aF = bW
ar:
	if aD == 0 {
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iA {
		goto p
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iB
	if iB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	if aE == 0 {
		goto q
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iC {
		goto q
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iD
	if iD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	if aC == 0 {
		goto r
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iE {
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iF
	if iF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if aF == 0 {
		goto s
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iG {
		goto s
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iH
	if iH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	m.G0 = b + 32
	return c9
a:
	bQ = 0
	c3 = j
	c4 = bQ
	c5 = k
	c6 = bQ
	c7 = bQ
	c8 = bQ
	goto aj
as:
	in = 0
	a5 = in
	a6 = 609
	a7 = in
	goto f
at:
	im = 0
	a5 = im
	a6 = bw
	a7 = im
	goto f
b:
	il = 0
	a8 = l
	a9 = il
	ba = n
	bb = o
	bc = p
	bd = il
	goto g
au:
	l = ik
	n = c
	o = 610
	p = d
	goto b
d:
	ij = 0
	ao = ij
	bS = K
	bT = L
	bU = N
	bV = O
	bW = ij
	goto k
bs:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto av
	}
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, dc, iM)
	a = m.M
	if iN != 0 {
		goto bR
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	K = bf
	L = bf
	N = 606
	O = bf
	goto d
av:
	b1 = Fn9505(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	if b1 != 0 {
		z = b1
		goto bu
	}
	b2 = 0
	K = b2
	L = b2
	N = 606
	O = b2
	goto d
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bv:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dd <= de {
		df = de
		goto bw
	}
	j = dd
	k = 606
	goto a
t:
	l = 0
	n = c
	o = 611
	p = d
	goto b
c:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ly == 0 {
		goto bS
	}
	hG = 0
	i = m.Env.PyList_New(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i != 0 {
		goto bT
	}
	l = hG
	n = e
	o = 625
	p = f
	goto b
bx:
	iY = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[75])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dj, b5, iZ)
	a = m.M
	if aI == 0 {
		goto bU
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	D = aI
bW:
	i3 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[76])))
	P = m.Env.X_PyType_Lookup(m, dq, dr)
	a = m.M
	if P == 0 {
		goto bX
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(i4)+136))
	if ds != 0 {
		goto bY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		g = P
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dt + 1
	g = P
aw:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dv
	i7 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[77])))
	Q = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if Q == dv {
		goto bZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto b0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = Q
	dB = dy
b2:
	i9 = m.G21
	if dB == i9 {
		goto b3
	}
	aJ = R
	dG = b + 8
	dH = -2147483648
	ap = 0
b4:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aK = Fn9495(m, aJ, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	if ap == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dL {
		goto ax
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	if dM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	if aK == dN {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto az
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b7 = ja
b5:
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	if S == 0 {
		goto b6
	}
	jb = m.G5
	if S != jb {
		goto b7
	}
b6:
	dS = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dS != 0 {
		b7 = dS
		goto b5
	}
	b8 = 0
	T = b8
	w = b8
	x = b8
b8:
	dV = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[67])))
	ca = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[78])))
	je = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jd, ca, je)
	a = m.M
	if aL == 0 {
		goto b9
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cb {
		aM = aL
		bl = cb
		goto aA
	}
	dW = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dW
	aM = aL
	bl = dW
aA:
	if 1073741823 < bl {
		goto aB
	}
	dY = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	jj = m.G5
	if aM != jj {
		goto aC
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[67])))
	cc = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[79])))
	jl = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jk, cc, jl)
	a = m.M
	if aN == dZ {
		goto ca
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d1 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	E = aN
cc:
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	js = m.G21
	if jr == js {
		goto cd
	}
	U = E
	F = 0
	bm = b + 8
	bn = -2147483648
w:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	aO = Fn9495(m, U, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	if F == d9 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if aO != 0 {
		goto ce
	}
	bo = 622
y:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bp == 0 {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bq == 0 {
		goto A
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ex {
		goto A
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ey
	if ey != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if br == 0 {
		goto B
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto B
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eA
	if eA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
B:
	eB = m.G1
	Fn9503(m, eB+15245, bo, eB+2801)
	a = m.M
	Fn9575(m, bj, b+24, b+20, b+16)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	V = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V == 0 {
		goto C
	}
	jC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jC)+64))
	if eC != 0 {
		goto cf
	}
	jD = m.Env.PyObject_Call(m, g, V, int32(0))
	a = m.M
	u = jD
aE:
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	if u == eI {
		goto C
	}
	jK = m.G9
	if u == jK {
		goto aH
	}
	jL = m.G10
	if u == jL {
		goto aH
	}
	jM = m.G5
	if u != jM {
		goto cg
	}
aH:
	jN = m.G9
	cm = base.B2i32(u == jN)
ch:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	if cm < 0 {
		goto C
	}
	if cm != 0 {
		goto ci
	}
	jP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9568(m, jP, cj, ck, cl)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cn
C:
	eL = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = T
	if bs == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aP = 0
	bt = 616
	if w == aP {
		j = aP
		k = bt
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eQ {
		j = aP
		k = bt
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eR
	if eR != 0 {
		j = aP
		k = bt
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = aP
	k = bt
	goto a
by:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto aJ
	}
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dl, iW)
	a = m.M
	if iX != 0 {
		goto cj
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	j = dm
	k = 608
	goto a
aJ:
	b4 = Fn9505(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	if b4 != 0 {
		W = b4
		goto bA
	}
	j = 0
	k = 608
	goto a
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
h:
	j = 0
	k = 616
	goto a
bU:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto aK
	}
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, do, i1)
	a = m.M
	if i2 != 0 {
		goto ck
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dp
	j = dp
	k = 616
	goto a
aK:
	b6 = Fn9505(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	if b6 == 0 {
		goto h
	}
	D = b6
	goto bW
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
bY:
	du = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, P, D, dq)
	a = m.M
	if du == 0 {
		goto h
	}
	g = du
	goto aw
bX:
	i5 = m.G4
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetObject(m, i6, dr)
	a = m.M
	goto h
i:
	e = 0
	f = bu
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	bo = eu
	goto y
aC:
	if x == 0 {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if T == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	jt = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[80])))
	ju = *(*int32)(unsafe.Add(a, uint32(g)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ju)+64))
	if en != 0 {
		goto cl
	}
	jv = m.Env.PyObject_Call(m, g, em, int32(0))
	a = m.M
	as = jv
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto aN
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	if as == 0 {
		goto h
	}
	ci = 0
	er = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < er {
		bu = ci
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = es
	if es != 0 {
		bu = ci
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bu = ci
	goto i
v:
	ce = 0
	cf = 616
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		j = ce
		k = cf
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		j = ce
		k = cf
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = ce
	k = cf
	goto a
bZ:
	jp = m.G4
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	m.Env.PyErr_SetObject(m, jq, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto v
b0:
	bg = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, Q, D, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	if bg == 0 {
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	R = bg
	dB = i8
	goto b2
b3:
	bh = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dC + 1
cm:
	dD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dD + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	dE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aO:
	aJ = bi
	dG = b + 4
	dH = 1
	ap = bh
	goto b4
b7:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dT + 1
co:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dU {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dU + 1
cp:
	jc = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	w = jc
	x = b9
	goto b8
b9:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aP
	}
	jf = m.G16
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dX, jg)
	a = m.M
	if jh != 0 {
		goto cq
	}
	et = b + 24
	eu = 621
	goto aL
aP:
	bk = Fn9505(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	if bk != 0 {
		goto cr
	}
	bo = 621
	goto y
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cr:
	ji = *(*int32)(unsafe.Add(a, uint32(bk)))
	aM = bk
	bl = ji
	goto aA
ca:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aQ
	}
	jm = m.G16
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, d2, jn)
	a = m.M
	if jo != 0 {
		goto cs
	}
	et = b + 20
	eu = 622
	goto aL
aQ:
	cd = Fn9505(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	if cd != 0 {
		E = cd
		goto cc
	}
	bo = 622
	goto y
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cd:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d5 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5 + 1
ct:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d6 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	cg = 1
	ch = b + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		U = ar
		F = aq
		bm = ch
		bn = cg
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		U = ar
		F = aq
		bm = ch
		bn = cg
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	U = ar
	F = aq
	bm = ch
	bn = cg
	goto w
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto aR
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ef
	if ef != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto aC
cl:
	jw = m.G1
	jx = m.Env.Py_EnterRecursiveCall(m, jw+11065)
	a = m.M
	if jx != 0 {
		goto aS
	}
	eo = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, g, em, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eo != 0 {
		as = eo
		goto aM
	}
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy != 0 {
		goto aS
	}
	jz = m.G1
	jA = m.G19
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+43629)
	a = m.M
aS:
	as = 0
	goto aM
ci:
	Fn9480(m, cj)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	Fn9480(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	Fn9480(m, cl)
	a = m.M
	Fn9569(m, bj, x, T, w)
	a = m.M
	bu = co
	goto i
cf:
	jE = m.G1
	jF = m.Env.Py_EnterRecursiveCall(m, jE+11065)
	a = m.M
	if jF != 0 {
		goto aT
	}
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, g, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eD != 0 {
		u = eD
		goto aE
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG != 0 {
		goto aT
	}
	jH = m.G1
	jI = m.G19
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	m.Env.PyErr_SetString(m, jJ, jH+43629)
	a = m.M
aT:
	u = 0
	goto aE
cg:
	jO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cm = jO
	goto ch
bB:
	jT = m.Env.PyObject_GetAttr(m, W, eS)
	a = m.M
	q = jT
	goto bC
bE:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aU
	}
	jW = m.G16
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, eZ, jX)
	a = m.M
	if jY != 0 {
		goto cv
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	j = e0
	k = aQ
	goto a
aU:
	cq = Fn9505(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	if cq == 0 {
		j = bv
		k = aQ
		goto a
	}
	X = cq
	goto bG
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
bH:
	j2 = m.Env.PyObject_GetAttr(m, X, e1)
	a = m.M
	at = j2
	goto bI
bJ:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cw
	}
	j7 = m.G16
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ff, j8)
	a = m.M
	if j9 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fg = Fn9505(m, cr)
	a = m.M
	if fg == 0 {
		goto as
	}
	A = fg
	goto ak
bK:
	kd = m.Env.PyObject_GetAttr(m, A, fh)
	a = m.M
	r = kd
	goto bL
bN:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto cx
	}
	kg = m.G16
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, fo, kh)
	a = m.M
	if ki == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fp = Fn9505(m, ct)
	a = m.M
	if fp == 0 {
		goto at
	}
	B = fp
	goto am
bO:
	km = m.Env.PyObject_GetAttr(m, B, fq)
	a = m.M
	Z = km
	goto bP
bQ:
	fA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[67])))
	cv = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[78])))
	kq = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cv, kq)
	a = m.M
	if aU == 0 {
		goto cy
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fB {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fB + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	aa = aU
cA:
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ku = m.G11
	kv = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[72])))
	if fE == ku {
		goto cB
	}
	kw = m.G33
	if fE != kw {
		goto cC
	}
cB:
	kx = Fn9493(m, aa, fF)
	a = m.M
	ab = kx
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if ab == 0 {
		ik = cu
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	fI = 610
	fJ = Fn9587(m, ab, c)
	a = m.M
	if fJ < cx {
		K = cx
		L = c
		N = fI
		O = d
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aW
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if fJ != 0 {
		goto aX
	}
	fM = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[67])))
	cy = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[78])))
	kA = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kz, cy, kA)
	a = m.M
	if aV == 0 {
		goto cE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fN {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	ac = aV
cG:
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kE = m.G11
	kF = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[74])))
	if fQ == kE {
		goto cH
	}
	kG = m.G33
	if fQ != kG {
		goto cI
	}
cH:
	kH = Fn9493(m, ac, fR)
	a = m.M
	ad = kH
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	if ad != 0 {
		goto cK
	}
	K = 0
	L = c
	N = fI
	O = d
	goto d
cy:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto aY
	}
	kr = m.G16
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, fC, ks)
	a = m.M
	if kt != 0 {
		goto cL
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fD
	K = fD
	L = c
	N = 610
	O = d
	goto d
aY:
	cw = Fn9505(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	if cw != 0 {
		aa = cw
		goto cA
	}
	K = 0
	L = c
	N = 610
	O = d
	goto d
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cC:
	ky = m.Env.PyObject_GetItem(m, aa, fF)
	a = m.M
	ab = ky
	goto cD
aX:
	fY = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[67])))
	cB = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[75])))
	kK = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cB, kK)
	a = m.M
	if aW == 0 {
		goto cM
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fZ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fZ + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	G = aW
cO:
	kO = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[76])))
	ae = m.Env.X_PyType_Lookup(m, f2, f3)
	a = m.M
	if ae == 0 {
		goto cP
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kP)+136))
	if f4 != 0 {
		goto cQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		h = ae
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f5 + 1
	h = ae
aZ:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f7
	kS = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[77])))
	af = m.Env.X_PyType_Lookup(m, f8, f9)
	a = m.M
	if af == f7 {
		goto cR
	}
	ga = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+136))
	if gb != 0 {
		goto cS
	}
	gc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gc {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gc + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = af
	gd = ga
cU:
	kU = m.G21
	if gd == kU {
		goto cV
	}
	aX = ag
	gi = b + 8
	au = 0
	gj = -2147483648
cW:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	aY = Fn9495(m, aX, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	if au == gk {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gl {
		goto I
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gm
	if gm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gn {
		goto a0
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gp
	if gp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq
	if aY == gq {
		goto J
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gt {
		goto a2
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gu
	if gu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	cD = kV
cX:
	ah = *(*int32)(unsafe.Add(a, uint32(cD)))
	if ah == 0 {
		goto cY
	}
	kW = m.G5
	if ah != kW {
		goto cZ
	}
cY:
	gv = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if gv != 0 {
		cD = gv
		goto cX
	}
	cE = 0
	ai = cE
	s = cE
	t = cE
c0:
	gy = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[67])))
	kZ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[68])))
	k0 = m.G10
	k1 = m.Env.PyDict_SetItem(m, kY, kZ, k0)
	a = m.M
	if 0 <= k1 {
		goto c1
	}
	ak = 612
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF == 0 {
		goto K
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g2 {
		goto K
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g3
	if g3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
K:
	g4 = m.G1
	Fn9503(m, g4+15245, ak, g4+2801)
	a = m.M
	Fn9575(m, bA, b+28, b+16, b+24)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	al = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if al == 0 {
		goto L
	}
	le = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(le)+64))
	if g5 != 0 {
		goto c2
	}
	lf = m.Env.PyObject_Call(m, h, al, int32(0))
	a = m.M
	v = lf
a3:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g7 {
		goto a4
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g8
	if g8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto a5
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	if v == hb {
		goto L
	}
	lm = m.G9
	if v == lm {
		goto a6
	}
	ln = m.G10
	if v == ln {
		goto a6
	}
	lo = m.G5
	if v != lo {
		goto c3
	}
a6:
	lp = m.G9
	cM = base.B2i32(v == lp)
c4:
	hc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hc {
		goto a7
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hd
	if hd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	if cM < 0 {
		goto L
	}
	if cM != 0 {
		goto c5
	}
	lr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9568(m, lr, ax, ay, az)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
L:
	he = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ai
	if bG == 0 {
		goto M
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hf {
		goto M
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hg
	if hg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		goto N
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hi
	if hi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bH = 0
	bI = 611
	if t != 0 {
		goto c6
	}
	l = bH
	n = c
	o = bI
	p = d
	goto b
cE:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a8
	}
	kB = m.G16
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, fO, kC)
	a = m.M
	if kD != 0 {
		goto c7
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fP
	l = fP
	n = c
	o = 610
	p = d
	goto b
a8:
	cz = Fn9505(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	if cz != 0 {
		ac = cz
		goto cG
	}
	l = 0
	n = c
	o = 610
	p = d
	goto b
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cI:
	kI = m.Env.PyObject_GetItem(m, ac, fR)
	a = m.M
	ad = kI
	goto cJ
cK:
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto a9
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cA
	fU = Fn9587(m, ad, d)
	a = m.M
	if fU < cA {
		ik = cA
		goto au
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto ba
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fX
	if fU == fX {
		e = c
		f = d
		goto c
	}
	goto aX
cM:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto bb
	}
	kL = m.G16
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, f0, kM)
	a = m.M
	if kN != 0 {
		goto c8
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f1
	K = f1
	L = c
	N = 611
	O = d
	goto d
bb:
	cC = Fn9505(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	if cC != 0 {
		G = cC
		goto cO
	}
	K = 0
	L = c
	N = 611
	O = d
	goto d
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cQ:
	f6 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, ae, G, f2)
	a = m.M
	if f6 == 0 {
		goto t
	}
	h = f6
	goto aZ
cP:
	kQ = m.G4
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	m.Env.PyErr_SetObject(m, kR, f3)
	a = m.M
	goto t
O:
	hC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bc:
	if aA == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hE {
		e = c
		f = d
		goto c
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hF
	if hF != 0 {
		e = c
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = c
	f = d
	goto c
c9:
	ls = m.G1
	lt = m.Env.Py_EnterRecursiveCall(m, ls+11065)
	a = m.M
	if lt != 0 {
		goto bd
	}
	hB = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, h, gY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hB != 0 {
		aA = hB
		goto O
	}
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu != 0 {
		goto bd
	}
	lv = m.G1
	lw = m.G19
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+43629)
	a = m.M
bd:
	aA = 0
	goto O
be:
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	la = m.G21
	if k9 == la {
		goto da
	}
	I = 0
	aj = H
	bB = b + 8
	bC = -2147483648
P:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	a0 = Fn9495(m, aj, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if I == gJ {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gM {
		goto bf
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN
	if gN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bf:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gO
	if a0 == gO {
		goto db
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gP {
		goto bg
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gQ
	if gQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bg:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gR
	if s == gR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if ai == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	lb = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[80])))
	lc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lc)+64))
	if gZ != 0 {
		goto c9
	}
	ld = m.Env.PyObject_Call(m, h, gY, int32(0))
	a = m.M
	aA = ld
	goto O
J:
	cI = 0
	cJ = 611
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		l = cI
		n = c
		o = cJ
		p = d
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		l = cI
		n = c
		o = cJ
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = cI
	n = c
	o = cJ
	p = d
	goto b
cR:
	k7 = m.G4
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.Env.PyErr_SetObject(m, k8, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto J
cS:
	bx = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, af, G, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	if bx == 0 {
		goto J
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ag = bx
	gd = kT
	goto cU
cV:
	by = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ge + 1
dc:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gf + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	gg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gg {
		goto bh
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gh
	if gh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	aX = bz
	gi = b + 4
	au = by
	gj = 1
	goto cW
cZ:
	gw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gw {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gw + 1
de:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gx {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gx + 1
df:
	kX = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	s = cF
	t = kX
	goto c0
c1:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[67])))
	cG = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[79])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cG, k3)
	a = m.M
	if aZ == gz {
		goto dg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gB {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gB + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	H = aZ
	goto be
dg:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto bi
	}
	k4 = m.G16
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, gC, k5)
	a = m.M
	if k6 != 0 {
		goto di
	}
	ak = 613
	goto e
bi:
	cH = Fn9505(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	if cH != 0 {
		H = cH
		goto be
	}
	ak = 613
	goto e
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
da:
	av = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gF {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gF + 1
dj:
	gG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gG + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	cK = 1
	cL = b + 4
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		I = av
		aj = aw
		bB = cL
		bC = cK
		goto P
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		I = av
		aj = aw
		bB = cL
		bC = cK
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = av
	aj = aw
	bB = cL
	bC = cK
	goto P
db:
	bD = 613
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 0 {
		ak = bD
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g0 {
		ak = bD
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g1
	if g1 != 0 {
		ak = bD
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	ak = bD
	goto e
c6:
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hz {
		l = bH
		n = c
		o = bI
		p = d
		goto b
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hA
	if hA != 0 {
		l = bH
		n = c
		o = bI
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = bH
	n = c
	o = bI
	p = d
	goto b
c5:
	if ax == 0 {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto U
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hk
	if hk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hl
	if ay == hl {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ho
	if az == ho {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	hr = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ai
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	if bJ == hs {
		goto X
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ht {
		goto X
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hu
	if hu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		e = c
		f = d
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hx {
		e = c
		f = d
		goto c
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hy
	if hy != 0 {
		e = c
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = c
	f = d
	goto c
c2:
	lg = m.G1
	lh = m.Env.Py_EnterRecursiveCall(m, lg+11065)
	a = m.M
	if lh != 0 {
		goto bj
	}
	g6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, h, al, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g6 != 0 {
		v = g6
		goto a3
	}
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li != 0 {
		goto bj
	}
	lj = m.G1
	lk = m.G19
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	m.Env.PyErr_SetString(m, ll, lj+43629)
	a = m.M
bj:
	v = 0
	goto a3
c3:
	lq = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cM = lq
	goto c4
bS:
	ie = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[67])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[78])))
	lR = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, cZ, lR)
	a = m.M
	if a4 == 0 {
		goto dl
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ig {
		c1 = a4
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ig + 1
	c1 = a4
bk:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c9 = c1
	aC = c2
	aD = e
	aE = f
	aF = c2
	goto ar
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cO {
		hI = cO
		goto dm
	}
	hH = cO + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	hI = hH
dm:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= lz {
		goto dn
	}
	cX = l0
	cY = hI
	ib = 0
do:
	if 1073741823 < cY {
		goto bl
	}
	ic = cY + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ic
	if ic != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < id {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = id + 1
dp:
	c9 = i
	aC = i
	aD = e
	aE = f
	aF = ib
	goto ar
dn:
	hJ = 0
	hK = l0
	a1 = hJ
	cP = 16
	hL = hJ
dq:
	y = *(*int32)(unsafe.Add(a, uint32(hK+cP)))
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hM + 1
dr:
	if a1 == 0 {
		goto Z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hN {
		goto Z
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hO
	if hO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ
	hP = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[67])))
	cR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[78])))
	lB = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cR, lB)
	a = m.M
	if a2 == cQ {
		goto ds
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hQ + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	am = a2
du:
	lF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[81])))
	lG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hU == 0 {
		goto dv
	}
	lH = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, am, hT)
	a = m.M
	C = lH
dw:
	cT = 627
	if C != 0 {
		goto dx
	}
	a8 = 0
	a9 = i
	ba = e
	bb = cT
	bc = f
	bd = y
	goto g
dy:
	lP = *(*int32)(unsafe.Add(a, uint32(bP)))
	cX = bP
	cY = lP
	ib = y
	goto do
ds:
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR == 0 {
		goto bm
	}
	lC = m.G16
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, hR, lD)
	a = m.M
	if lE != 0 {
		goto dz
	}
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hS
	ao = hS
	bS = i
	bT = e
	bU = 627
	bV = f
	bW = y
	goto k
bm:
	cS = Fn9505(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	if cS != 0 {
		am = cS
		goto du
	}
	ao = 0
	bS = i
	bT = e
	bU = 627
	bV = f
	bW = y
	goto k
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dv:
	lI = m.Env.PyObject_GetAttr(m, am, hT)
	a = m.M
	C = lI
	goto dw
dx:
	hV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hV {
		goto bn
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hW
	if hW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bn:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX
	lJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lK = m.G21
	if lJ == lK {
		goto dA
	}
	an = C
	bK = hX
	bL = -2147483647
	bM = b + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	lL = Fn9495(m, an, bM, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lL
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bN == 0 {
		goto ab
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h2 {
		goto ab
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h3
	if h3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h4 {
		goto bo
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h5
	if h5 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bo:
	cW = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == cW {
		a8 = cW
		a9 = i
		ba = e
		bb = cT
		bc = f
		bd = y
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h6 <= bO {
		goto bp
	}
	if bO <= h6>>1 {
		goto bp
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h7 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h7 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bO + 1
	lM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(lM+bO<<2))) = J
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h8 {
		goto bq
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h9
	if h9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ia = hL + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if ia < lO {
		hK = bP
		a1 = y
		cP = cP + 4
		hL = ia
		goto dq
	}
	goto dy
dA:
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hY {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hY + 1
dD:
	hZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hZ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hZ + 1
dE:
	cU = 2
	cV = b + 4
	h0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h0 {
		an = a3
		bK = aB
		bL = cU
		bM = cV
		goto aa
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h1
	if h1 != 0 {
		an = a3
		bK = aB
		bL = cU
		bM = cV
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = a3
	bK = aB
	bL = cU
	bM = cV
	goto aa
bp:
	lN = m.Env.PyList_Append(m, i, J)
	a = m.M
	if lN == -1 {
		a8 = cW
		a9 = i
		ba = e
		bb = cT
		bc = f
		bd = y
		goto g
	}
	goto dC
dl:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto br
	}
	lS = m.G16
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, ih, lT)
	a = m.M
	if lU != 0 {
		goto dF
	}
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ii
	l = ii
	n = e
	o = 630
	p = f
	goto b
br:
	c0 = Fn9505(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c0
	if c0 != 0 {
		c1 = c0
		goto bk
	}
	l = 0
	n = e
	o = 630
	p = f
	goto b
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
}
func Fn10345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, jl, b, dB, jm, cy, jn, a3, dC, dD, jo, jp, jq, dE, cz, H int32
	var jr, js, bC, bD, dF, dG, dH, dI, a4, ay, dJ, dK, dL, az, dM, dN int32
	var dO, dP, dQ, dR, cA, cB, bE, aA, dS, jt, ju, jv, dT, dU, e, dV int32
	var I, a5, jw, cC, ac, jx, dW, cD, dX, cE, dY, jy, ad, h, i, dZ int32
	var jz, cF, jA, a6, d0, d1, jB, jC, jD, cG, r, d2, d3, jE, cH, jF int32
	var a7, d4, d5, jG, jH, jI, cI, J, jJ, jK, aB, aC, d6, d7, cJ, cK int32
	var d8, d9, K, ae, bF, bG, ea, L, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, jL, jM, jN, jO, N, ek, el, em, en, cL, eo, ep, eq, er, es int32
	var et, eu, ev, ew, bH, ex, ey, ez, bI, eA, eB, eC, bJ, eD, eE, eF int32
	var eG, jP, bK, af, O, jQ, eH, jR, jS, jT, jU, jV, cM, eI, cN, eJ int32
	var jW, eK, cO, eL, jX, jY, cP, bL, jZ, cQ, j0, a8, eM, eN, j1, j2 int32
	var j3, eO, A, j4, j5, a9, ba, eP, eQ, cR, cS, eR, eS, ag, P, bM int32
	var bN, eT, j6, eU, eV, eW, eX, bb, eY, bO, eZ, e0, e1, bP, e2, e3 int32
	var e4, bQ, e5, e6, e7, bR, e8, e9, fa, fb, fc, fd, fe, bc, ff, bS int32
	var fg, fh, fi, fj, fk, fl, fm, cT, fn, d, bT, fo, j7, j8, j9, fp int32
	var ka, cU, kb, bd, fq, fr, kc, kd, ke, fs, cV, ft, fu, fv, fw, fx int32
	var fy, fz, fA, Q, kf, fB, fC, ah, kg, fD, fE, kh, ki, fF, g, fG int32
	var kj, fH, fI, ai, fJ, fK, fL, bU, kk, aj, fM, kl, bV, bW, fN, fO int32
	var fP, fQ, be, aD, fR, fS, fT, bf, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, bX, km, cW, ak, kn, f3, cX, f4, cY, f5, ko, bY, u, v, f6 int32
	var f7, kp, cZ, kq, bg, f8, f9, kr, ks, kt, ga, c0, ku, kv, c1, c2 int32
	var gb, gc, aE, aF, gd, R, kw, kx, aG, aH, ge, gf, c3, c4, gg, gh int32
	var S, bZ, al, b0, gi, aI, gj, gk, c5, gl, gm, gn, c6, c7, gp, f int32
	var c8, gq, gr, gs, gt, ky, c9, kz, bh, gu, gv, kA, kB, kC, gw, da int32
	var gx, w, kD, b1, kE, b2, kF, kG, kH, kI, kJ, kK, kL, kM, kN, db int32
	var am, gy, gz, gA, kO, kP, kQ, b3, gB, gC, gD, b4, gE, dc, kR, kS int32
	var kT, gF, gG, kU, kV, kW, j, gH, gI, gJ, gK, gL, bi, dd, de, gM int32
	var gN, bj, df, s, dg, c, dh, gO, gP, gQ, gR, kX, di, kY, bk, gS int32
	var gT, kZ, k0, k1, dj, gU, gV, k2, k3, bl, gW, gX, gY, gZ, T, k4 int32
	var k5, b5, b6, g0, g1, g2, g3, g4, bm, aJ, g5, g6, an, g7, g8, g9 int32
	var ha, hb, hc, hd, he, k6, U, hf, k7, k8, bn, hg, hh, hi, hj, hk int32
	var hl, hm, k9, bo, hn, dk, B, C, b7, la, ho, hp, dl, lb, lc, V int32
	var dm, ld, hq, le, hr, lf, lg, x, hs, ht, lh, li, aK, aL, hu, hv int32
	var dn, do, hw, hx, ao, b8, b9, bp, hy, bq, hz, hA, hB, hC, hD, dp int32
	var lj, lk, W, dq, ll, hE, lm, hF, ln, lo, y, hG, hH, lp, lq, aM int32
	var aN, hI, hJ, dr, ds, hK, hL, ap, ca, cb, br, hM, bs, hN, hO, hP int32
	var hQ, hR, dt, lr, ls, X, du, lt, hS, lu, hT, lv, lw, z, hU, hV int32
	var lx, ly, aO, aP, hW, hX, dv, dw, hY, hZ, aq, cc, cd, bt, bu, h0 int32
	var h1, h2, h3, h4, h5, lz, lA, lB, lC, aQ, h6, h7, h8, lD, lE, lF int32
	var lG, ce, h9, ia, ib, ic, D, Y, Z, aa, cf, cg, ch, ci, id, cj int32
	var ck, cl, cm, cn, ie, ig, aR, aS, aT, aU, co, ih, ii, E, F, ij int32
	var G, cp, ik, il, cq, im, in, io, aV, aW, aX, ar, lH, ip, lI, lJ int32
	var lK, iq, lL, lM, lN, lO, t, ir, is, it, iu, iv, lP, lQ, lR, lS int32
	var lT, dx, iw, ix, lU, dy, iy, cr, iz, iA, iB, iC, cs, iD, iE, k int32
	var l, n, o, p, q, ct, iF, iG, ab, bv, bw, bx, by, bz, bA, cu int32
	var iH, iI, cv, iJ, iK, cw, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, cx, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, as, at int32
	var au, av, aw, ax, i8, i9, ja, dz, aY, aZ, dA, a0, a1, a2, jb, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk int32
	bB = 0
	jl = m.G0
	b = jl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	dB = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[82])))
	cy = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[83])))
	jn = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cy, jn)
	a = m.M
	if a3 == bB {
		goto bp
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dC {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dC + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	H = a3
br:
	jr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	js = m.G21
	if jr == js {
		goto bs
	}
	a4 = H
	ay = 0
	dJ = -2147483648
	dK = b + 24
bt:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = Fn10092(m, a4, dK, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	if ay == dL {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto o
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	dR = 1741
	if az != 0 {
		goto bu
	}
	cA = dO
	cB = dR
aq:
	bE = 0
	k = bE
	l = cA
	n = cB
	o = bE
	p = bE
	q = bE
b:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ct == 0 {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iF {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iG
	if iG != 0 {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	ab = b
	bv = k
	bw = l
	bx = n
	by = o
	bz = p
	bA = q
k:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cu == 0 {
		goto p
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iH {
		goto p
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iI
	if iI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
p:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cv == 0 {
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iJ {
		goto q
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iK
	if iK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
q:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cw == 0 {
		goto r
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iL {
		goto r
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iM
	if iM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
r:
	iN = m.G1
	Fn10080(m, iN+44386, bx, iN+2360)
	a = m.M
	dz = ab
	aY = bv
	aZ = bw
	dA = 0
	a0 = by
	a1 = bz
	a2 = bA
ar:
	if a1 == 0 {
		goto s
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jb {
		goto s
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jc
	if jc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	if a0 == 0 {
		goto t
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jd {
		goto t
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = je
	if je != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jf {
		goto u
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jg
	if jg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if aY == 0 {
		goto v
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jh {
		goto v
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ji
	if ji != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	if aZ == 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jj {
		goto w
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jk
	if jk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	m.G0 = dz + 32
	return dA
e:
	i8 = m.G5
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < i9 {
		dz = as
		aY = at
		aZ = au
		dA = i8
		a0 = av
		a1 = aw
		a2 = ax
		goto ar
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = i9 + 1
	dz = as
	aY = at
	aZ = au
	dA = ja
	a0 = av
	a1 = aw
	a2 = ax
	goto ar
as:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	as = b
	at = i4
	au = i5
	av = d
	aw = e
	ax = i6
	goto e
bv:
	if aV == 0 {
		goto x
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iO {
		goto x
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iP
	if iP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	if aW == iQ {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iT
	if aX == iT {
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iU {
		goto z
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	iW = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = bY
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iX
	if cx == iX {
		goto A
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iY {
		goto A
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iZ
	if iZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i0 {
		goto B
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i1
	if i1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if u == 0 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i2 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i3
	if i3 != 0 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i4 = E
	i5 = F
	i6 = G
	i7 = u
	goto as
bu:
	aA = 0
	dS = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[82])))
	ju = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[84])))
	jv = m.Env.PyDict_SetItem(m, jt, ju, az)
	a = m.M
	if jv < aA {
		k = aA
		l = aA
		n = dR
		o = aA
		p = aA
		q = aA
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto bw
	}
	dV = 0
	ft = 1744
	fu = dV
	fv = dV
bx:
	fw = ft
	fx = fu
	fy = fv
	fz = 0
by:
	fA = 0
	ab = b
	bv = fA
	bw = fA
	bx = fw
	by = fx
	bz = fy
	bA = fz
	goto k
bp:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto au
	}
	jo = m.G16
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dD, jp)
	a = m.M
	if jq != 0 {
		goto bz
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	cA = dE
	cB = 1741
	goto aq
au:
	cz = Fn10099(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if cz != 0 {
		H = cz
		goto br
	}
	cA = 0
	cB = 1741
	goto aq
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bs:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dF {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dF + 1
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dG + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	a4 = bD
	ay = bC
	dJ = 1
	dK = b + 20
	goto bt
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cp == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ik {
		goto C
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = il
	if il != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq == 0 {
		goto D
	}
	im = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < im {
		goto D
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = in
	if in != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
D:
	io = m.G1
	Fn10080(m, io+44386, ij, io+2360)
	a = m.M
	Fn10081(m, bX, b+12, b+8, b+4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	ar = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(lH)+64))
	if ip != 0 {
		goto bC
	}
	lI = m.Env.PyObject_Call(m, g, ar, int32(0))
	a = m.M
	t = lI
ax:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		goto ay
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	it = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < it {
		goto az
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iu
	if iu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	if t == iv {
		goto E
	}
	lP = m.G9
	if t == lP {
		goto aA
	}
	lQ = m.G10
	if t == lQ {
		goto aA
	}
	lR = m.G5
	if t != lR {
		goto bD
	}
aA:
	lS = m.G9
	dx = base.B2i32(t == lS)
bE:
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto aB
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	if dx < 0 {
		goto E
	}
	if dx != 0 {
		goto bv
	}
	lU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, lU, aV, aW, aX)
	a = m.M
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
E:
	iy = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bY
	if cr == 0 {
		goto F
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iz {
		goto F
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iA
	if iA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	if v == 0 {
		goto G
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iB {
		goto G
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iC
	if iC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	cs = 1756
	if u == 0 {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iD {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iE
	if iE != 0 {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = E
	l = F
	n = cs
	o = d
	p = e
	q = G
	goto b
f:
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co == 0 {
		goto H
	}
	ih = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ih {
		goto H
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ii
	if ii != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
H:
	E = aR
	F = aS
	ij = aT
	G = aU
	goto aw
aC:
	ie = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ie {
		aR = cj
		aS = ck
		aT = cl
		aU = cn
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ig
	if ig != 0 {
		aR = cj
		aS = ck
		aT = cl
		aU = cn
		goto f
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	aR = cj
	aS = ck
	aT = cl
	aU = cn
	goto f
I:
	id = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if id == 0 {
		aR = cf
		aS = cg
		aT = ch
		aU = ci
		goto f
	}
	cj = cf
	ck = cg
	cl = ch
	cm = id
	cn = ci
	goto aC
bF:
	f = m.Env.PySet_New(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c8 = 0
	if f == c8 {
		cf = c8
		cg = c5
		ch = gn
		ci = c8
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gq {
		goto aD
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gr
	if gr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gs
	gt = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[82])))
	c9 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[85])))
	kz = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, ky, c9, kz)
	a = m.M
	if bh == gs {
		goto bG
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	w = bh
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	kD = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[86])))
	if b1 == 0 {
		goto bJ
	}
	kE = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[87])))
	switch b2 + -128 {
	case 0:
		goto bK
	case 1:
		db = b2
		goto J
	case 2:
		goto bL
	default:
	}
	if b2 != 8 {
		db = b2
		goto J
	}
	kF = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	j = kF
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j != 0 {
		goto bM
	}
aE:
	gH = 0
	aR = gH
	aS = gH
	aT = 1760
	aU = f
	goto f
K:
	gp = 0
	cf = gp
	cg = c6
	ch = c7
	ci = gp
	goto I
aF:
	kw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kx = m.G21
	if kw == kx {
		goto bN
	}
	S = 0
	bZ = -2147483648
	al = R
	b0 = I
L:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	aI = Fn10092(m, al, b0, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	if S == gi {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	gl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gl {
		goto aG
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gm
	if gm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gn = 1759
	if aI != 0 {
		goto bF
	}
	c6 = c5
	c7 = gn
	goto K
g:
	gd = 0
	k = gd
	l = aE
	n = aF
	o = d
	p = e
	q = gd
	goto b
aH:
	kf = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[88])))
	ah = m.Env.X_PyType_Lookup(m, fB, fC)
	a = m.M
	if ah == 0 {
		goto bO
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(kg)+136))
	if fD != 0 {
		goto bP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fE {
		g = ah
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fE + 1
	g = ah
aI:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	kj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[89])))
	ai = m.Env.X_PyType_Lookup(m, fH, fI)
	a = m.M
	if ai == fG {
		goto bQ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+136))
	if fK != 0 {
		goto bR
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fL {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fL + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = ai
	fM = fJ
bT:
	kl = m.G21
	if fM == kl {
		goto bU
	}
	be = aj
	aD = 0
	fR = -2147483648
	fS = I
bV:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	bf = Fn10092(m, be, fS, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if aD == fT {
		goto N
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fU {
		goto N
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fV
	if fV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aJ:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	if bf == fY {
		goto O
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fZ {
		goto aK
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f0
	if f0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aK:
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cW = km
bW:
	ak = *(*int32)(unsafe.Add(a, uint32(cW)))
	if ak == 0 {
		goto bX
	}
	kn = m.G5
	if ak != kn {
		goto bY
	}
bX:
	f3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if f3 != 0 {
		cW = f3
		goto bW
	}
	cX = 0
	bY = cX
	u = cX
	v = cX
bZ:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f6
	f7 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[82])))
	cZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[90])))
	kq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cZ, kq)
	a = m.M
	if bg == f6 {
		goto b0
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	R = bg
	goto aF
bw:
	I = b + 24
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cC = jw
b2:
	ac = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ac == 0 {
		goto b3
	}
	jx = m.G5
	if ac != jx {
		goto b4
	}
b3:
	dW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if dW != 0 {
		cC = dW
		goto b2
	}
	cD = 0
	ad = cD
	h = cD
	i = cD
b5:
	dZ = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[82])))
	cF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[91])))
	jA = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cF, jA)
	a = m.M
	if a6 == 0 {
		goto b6
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = d0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	r = a6
b8:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[82])))
	cH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[92])))
	jF = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cH, jF)
	a = m.M
	if a7 == d2 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d4 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d4 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	J = a7
cb:
	jJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jK = m.G21
	if jJ == jK {
		goto cc
	}
	K = 0
	ae = J
	bF = I
	bG = -2147483648
P:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	L = Fn10092(m, ae, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if K == ea {
		goto Q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	if L == ef {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+56))
	if ei == 0 {
		goto aN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto aN
	}
	jL = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, r, L)
	a = m.M
	N = jL
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto aP
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto aQ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aQ:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if h == cL {
		goto R
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto R
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	if ad == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	if i == 0 {
		d = N
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		d = N
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		d = N
		goto h
	}
	fn = N
cd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = fn
h:
	bT = 0
	fo = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[82])))
	j8 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[93])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, d)
	a = m.M
	if bT <= j9 {
		goto ce
	}
	aE = bT
	aF = 1754
	goto g
b4:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX + 1
cf:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dY {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dY + 1
cg:
	jy = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	ad = ac
	h = cE
	i = jy
	goto b5
i:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH == ew {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bI == ez {
		goto U
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eA {
		goto U
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eB
	if eB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ == eC {
		goto V
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eD {
		goto V
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
V:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	jP = m.G34
	bK = 1747
	if eG == eF {
		bc = bK
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	O = *(*int32)(unsafe.Add(a, uint32(jP)))
	if af == O {
		goto W
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jQ)+84))
	if eH&67108864 == 0 {
		goto ch
	}
	jR = Fn10097(m, af, O)
	a = m.M
	cP = jR
aR:
	if cP == 0 {
		bc = bK
		goto j
	}
W:
	bL = m.G1
	Fn10080(m, bL+44386, 1747, bL+2360)
	a = m.M
	Fn10081(m, a5, b, b+4, b+12)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[82])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[94])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cQ, j0)
	a = m.M
	if a8 == 0 {
		goto ci
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		A = a8
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eM + 1
	A = a8
aS:
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j5 = m.G21
	if j4 == j5 {
		goto cj
	}
	ag = A
	P = 0
	bM = -2147483648
	bN = I
X:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	j6 = Fn10092(m, ag, bN, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j6
	if P == eT {
		goto Y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto Y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bb == 0 {
		goto Z
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if bO == eY {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bP == e1 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e2 {
		goto ab
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3
	if e3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ab:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e4
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ == e4 {
		goto ac
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ad
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	if bR == e8 {
		goto ad
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e9 {
		goto ad
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fa
	if fa != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ad:
	if h == 0 {
		goto ae
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if i == 0 {
		d = bb
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fd {
		d = bb
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	if fe == 0 {
		fn = bb
		goto cd
	}
	d = bb
	goto h
b6:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ck
	}
	jB = m.G16
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, d1, jC)
	a = m.M
	if jD == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	cG = Fn10099(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	if cG == 0 {
		goto i
	}
	r = cG
	goto b8
l:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto i
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
b9:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto aU
	}
	jG = m.G16
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, d5, jH)
	a = m.M
	if jI != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto l
aU:
	cI = Fn10099(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI == 0 {
		goto l
	}
	J = cI
	goto cb
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cc:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6 + 1
cm:
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7 + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	cJ = 1
	cK = b + 20
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		K = aB
		ae = aC
		bF = cK
		bG = cJ
		goto P
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	if d9 != 0 {
		K = aB
		ae = aC
		bF = cK
		bG = cJ
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = aB
	ae = aC
	bF = cK
	bG = cJ
	goto P
aN:
	if eh == 0 {
		goto co
	}
	jM = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if jM != 0 {
		jN = Fn10186(m, r, L)
		a = m.M
		N = jN
		goto aO
	}
co:
	jO = Fn10187(m, r, L)
	a = m.M
	N = jO
	goto aO
j:
	ff = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ad
	if bS == 0 {
		goto af
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	if h == 0 {
		goto ag
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fk = 0
	if i == fk {
		goto ah
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	cT = 0
	k = cT
	l = fk
	n = bc
	o = cT
	p = e
	q = cT
	goto b
ch:
	jS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+84))
	if -1 < jT {
		goto m
	}
	if -1 < eH {
		goto m
	}
	jU = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jU&1073741824 == 0 {
		goto m
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if jV&64 == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if cM == 0 {
		goto cp
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if eI < 1 {
		bc = bK
		goto j
	}
	cN = cM + 16
	eJ = eI
cq:
	jW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if jW == O {
		goto W
	}
	eK = eJ + -1
	if eK == 0 {
		bc = bK
		goto j
	}
	cN = cN + 4
	eJ = eK
	goto cq
m:
	jY = m.Env.PyErr_GivenExceptionMatches(m, af, O)
	a = m.M
	cP = jY
	goto aR
cp:
	cO = af
cr:
	if cO == 0 {
		goto cs
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	if eL != O {
		cO = eL
		goto cr
	}
	goto W
cs:
	jX = m.G18
	cP = base.B2i32(O == jX)
	goto aR
Z:
	bc = 1752
	goto j
ci:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto ct
	}
	j1 = m.G16
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, eN, j2)
	a = m.M
	if j3 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eO = Fn10099(m, cQ)
	a = m.M
	if eO == 0 {
		goto Z
	}
	A = eO
	goto aS
cj:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eP {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eP + 1
cu:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ + 1
cv:
	cR = 1
	cS = b + 20
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		ag = a9
		P = ba
		bM = cR
		bN = cS
		goto X
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		ag = a9
		P = ba
		bM = cR
		bN = cS
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ag = a9
	P = ba
	bM = cR
	bN = cS
	goto X
ce:
	fp = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[82])))
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[84])))
	kb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cU, kb)
	a = m.M
	if bd == 0 {
		goto cw
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fq {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fq + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	Q = bd
	goto aH
cw:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto aV
	}
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, fr, kd)
	a = m.M
	if ke != 0 {
		goto cy
	}
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs
	fw = 1756
	fx = d
	fy = e
	fz = fs
	goto by
aV:
	cV = Fn10099(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	if cV != 0 {
		Q = cV
		goto aH
	}
	ft = 1756
	fu = d
	fv = e
	goto bx
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
bP:
	fF = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, ah, Q, fB)
	a = m.M
	if fF != 0 {
		g = fF
		goto aI
	}
	aE = bT
	aF = 1756
	goto g
bO:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, fC)
	a = m.M
	aE = bT
	aF = 1756
	goto g
O:
	c1 = 0
	c2 = 1756
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		aE = c1
		aF = c2
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		aE = c1
		aF = c2
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = c1
	aF = c2
	goto g
bQ:
	ku = m.G4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetObject(m, kv, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto O
bR:
	bU = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, ai, Q, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	if bU == 0 {
		goto O
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aj = bU
	fM = kk
	goto bT
bU:
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fN {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fN + 1
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fO + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	fP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fP {
		goto aW
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fQ
	if fQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	be = bW
	aD = bV
	fR = 1
	fS = b + 20
	goto bV
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4 + 1
cB:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f5 + 1
cC:
	ko = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	bY = ak
	u = ko
	v = cY
	goto bZ
b0:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aX
	}
	kr = m.G16
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, f9, ks)
	a = m.M
	if kt != 0 {
		goto cD
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ga
	c6 = ga
	c7 = 1759
	goto K
aX:
	c0 = Fn10099(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	if c0 != 0 {
		R = c0
		goto aF
	}
	c6 = 0
	c7 = 1759
	goto K
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bN:
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ge {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ge + 1
cE:
	gf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	c3 = 1
	c4 = b + 20
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		S = aG
		bZ = c3
		al = aH
		b0 = c4
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		S = aG
		bZ = c3
		al = aH
		b0 = c4
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = aG
	bZ = c3
	al = aH
	b0 = c4
	goto L
c:
	cf = Y
	cg = Z
	ch = aa
	ci = f
	goto I
bG:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto aY
	}
	kA = m.G16
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, gv, kB)
	a = m.M
	if kC != 0 {
		goto cG
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gx = gw
cH:
	Y = 0
	Z = gx
	aa = 1760
	goto c
aY:
	da = Fn10099(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	if da != 0 {
		w = da
		goto bI
	}
	gx = 0
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
bM:
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a0:
	bi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if bi != 0 {
		goto cI
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	E = dd
	F = dd
	ij = 1761
	G = f
	goto aw
bK:
	kW = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, f, b+16, 1)
	a = m.M
	j = kW
	goto d
ai:
	gD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gE = b + 24
	dc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[96])))
	if dc != kR {
		goto cJ
	}
	gF = 24
cK:
	gG = *(*int32)(unsafe.Add(a, uint32(b4+gF)))
	if gG == 0 {
		goto a1
	}
	kU = m.T0[gG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b4, gE, -2147483646, 0)
	a = m.M
	j = kU
	goto d
J:
	if db&1 == 0 {
		goto ai
	}
	am = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if am == 0 {
		goto aE
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gy + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = w
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[86])))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[87]))))
	if kO&2 == 0 {
		goto cM
	}
	kP = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, f, am, 0)
	a = m.M
	b3 = kP
cN:
	gB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gB {
		j = b3
		goto d
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gC
	if gC != 0 {
		j = b3
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	j = b3
	goto d
bJ:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[95])))
	if kI != 0 {
		goto ai
	}
	kJ = Fn10346(m)
	a = m.M
	if kJ < 0 {
		goto aE
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[86])))
	if kL == 0 {
		goto ai
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[87])))
	db = kN
	goto J
bL:
	kG = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+16, 1, 0)
	a = m.M
	j = kG
	goto d
cM:
	kQ = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	b3 = kQ
	goto cN
a1:
	kV = m.Env.PyObject_VectorcallDict(m, b4, gE, int32(-2147483646), int32(0))
	a = m.M
	j = kV
	goto d
cJ:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+85)))
	if kS&8 == 0 {
		goto a1
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dc)+28))
	gF = kT
	goto cK
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	de = m.Env.PyIter_Next(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	if de != 0 {
		goto cO
	}
	gM = 0
	B = gM
	C = gM
	b7 = bi
cP:
	la = Fn10215(m)
	a = m.M
	if la == 0 {
		goto cQ
	}
	Y = B
	Z = C
	aa = 1761
	goto c
cO:
	gN = 0
	df = gN
	dg = gN
	dh = de
	bj = df
	s = dg
	c = dh
cR:
	if bj == 0 {
		goto aj
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto aj
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if c != d {
		goto cS
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[82])))
	di = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[92])))
	kY = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kX, di, kY)
	a = m.M
	if bk == gQ {
		goto cT
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gS + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	T = bk
cV:
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k5 = m.G21
	if k4 == k5 {
		goto cW
	}
	g4 = -2147483648
	bm = T
	aJ = 0
	g5 = I
cX:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	an = Fn10092(m, bm, g5, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if aJ == g6 {
		goto ak
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g7 {
		goto ak
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g8
	if g8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a2:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = hb
	if an == hb {
		goto a3
	}
	if s == 0 {
		goto al
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto al
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = he + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k6 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if U == 0 {
		goto cZ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hf + 1
c0:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[98])))
	bn = m.Env.PyObject_VectorcallMethod(m, k8, b+20, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hg {
		goto a4
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hh
	if hh != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		goto a5
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if bn != 0 {
		goto c1
	}
cZ:
	Y = c
	Z = an
	aa = 1767
	goto c
a3:
	Y = c
	Z = s
	aa = 1766
	goto c
c2:
	Y = c
	Z = an
	aa = 1768
	goto c
n:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dk = m.Env.PyIter_Next(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if dk == 0 {
		B = c
		C = bo
		b7 = hn
		goto cP
	}
	df = c
	dg = bo
	dh = dk
	bj = df
	s = dg
	c = dh
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gU + 1
c3:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gV
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, k3, b+20, int32(-2147483647), gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto a6
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if bl != 0 {
		goto c4
	}
	Y = c
	Z = s
	aa = 1771
	goto c
cT:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a7
	}
	kZ = m.G16
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, gT, k0)
	a = m.M
	if k1 != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Y = c
	Z = s
	aa = 1766
	goto c
a7:
	dj = Fn10099(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	if dj != 0 {
		T = dj
		goto cV
	}
	goto a3
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c4:
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gY {
		bo = s
		goto n
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gZ
	if gZ != 0 {
		bo = s
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	bo = s
	goto n
cW:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = g0 + 1
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g1 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	g2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g2 {
		goto a8
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g3
	if g3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a8:
	g4 = 1
	bm = b6
	aJ = b5
	g5 = b + 20
	goto cX
c1:
	hk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hk {
		goto a9
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hl
	if hl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a9:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	k9 = m.Env.PyDict_SetItem(m, e, an, c)
	a = m.M
	if k9 < hm {
		goto c2
	}
	bo = an
	goto n
cQ:
	ho = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ba:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[99])))
	V = Fn10084(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	dm = 1773
	if V == dl {
		D = dm
		goto a
	}
	ld = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[100])))
	le = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if hr == 0 {
		goto c8
	}
	lf = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, V, hq)
	a = m.M
	x = lf
c9:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		D = dm
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	li = m.G21
	if lh == li {
		goto da
	}
	ao = x
	b8 = -2147483648
	b9 = I
	bp = 0
am:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = Fn10092(m, ao, b9, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	Fn10064(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hz {
		goto bc
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hA
	if hA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bc:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = hB
	if bq == hB {
		D = dm
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hC {
		goto bd
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hD
	if hD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bd:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[91])))
	W = Fn10084(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	dq = 1774
	if W == dp {
		D = dq
		goto a
	}
	ll = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[100])))
	lm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if hF == 0 {
		goto db
	}
	ln = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, W, hE)
	a = m.M
	y = ln
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if y == 0 {
		D = dq
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto be
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lq = m.G21
	if lp == lq {
		goto dd
	}
	ap = y
	ca = -2147483648
	cb = I
	br = 0
an:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = Fn10092(m, ap, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	Fn10064(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hN {
		goto bf
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hO
	if hO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hP
	if bs == hP {
		D = dq
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hQ {
		goto bg
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hR
	if hR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bg:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[91])))
	X = Fn10084(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	du = 1775
	if X == dt {
		D = du
		goto a
	}
	lt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[101])))
	lu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if hT == 0 {
		goto de
	}
	lv = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, X, hS)
	a = m.M
	z = lv
df:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if z == 0 {
		D = du
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto bh
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ly = m.G21
	if lx == ly {
		goto dg
	}
	aq = z
	cc = -2147483647
	cd = I
	bt = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bu = Fn10092(m, aq, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	Fn10064(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h0 {
		goto bi
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h1
	if h1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h2
	if bu == h2 {
		D = du
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h3 {
		goto bj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h4
	if h4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bj:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h5
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[102])))
	if lA == h5 {
		goto bk
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[91])))
	aQ = Fn10084(m, lC)
	a = m.M
	if aQ == 0 {
		goto bl
	}
	h6 = m.Env.PyObject_Size(m, aQ)
	a = m.M
	if h6 != -1 {
		goto dh
	}
	cj = B
	ck = C
	cl = 1776
	cm = aQ
	cn = f
	goto aC
a:
	Y = B
	Z = C
	aa = D
	goto c
c8:
	lg = m.Env.PyObject_GetAttr(m, V, hq)
	a = m.M
	x = lg
	goto c9
da:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hu {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hu + 1
di:
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hv {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hv + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	dn = 1
	do = b + 20
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hw {
		ao = aL
		b8 = dn
		b9 = do
		bp = aK
		goto am
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hx
	if hx != 0 {
		ao = aL
		b8 = dn
		b9 = do
		bp = aK
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = aL
	b8 = dn
	b9 = do
	bp = aK
	goto am
db:
	lo = m.Env.PyObject_GetAttr(m, W, hE)
	a = m.M
	y = lo
	goto dc
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hI {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hI + 1
dk:
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hJ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hJ + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	dr = 1
	ds = b + 20
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		ap = aN
		ca = dr
		cb = ds
		br = aM
		goto an
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		ap = aN
		ca = dr
		cb = ds
		br = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ap = aN
	ca = dr
	cb = ds
	br = aM
	goto an
de:
	lw = m.Env.PyObject_GetAttr(m, X, hS)
	a = m.M
	z = lw
	goto df
dg:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hW {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hW + 1
dm:
	hX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hX + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	dv = 2
	dw = b + 20
	hY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hY {
		aq = aP
		cc = dv
		cd = dw
		bt = aO
		goto ao
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hZ
	if hZ != 0 {
		aq = aP
		cc = dv
		cd = dw
		bt = aO
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aq = aP
	cc = dv
	cd = dw
	bt = aO
	goto ao
bl:
	aR = B
	aS = C
	aT = 1776
	aU = f
	goto f
bk:
	Fn10064(m, v)
	a = m.M
	Fn10064(m, bY)
	a = m.M
	Fn10064(m, u)
	a = m.M
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[103])))
	ce = Fn10093(m, g, lG, 0)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h9 {
		goto bm
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ia
	if ia != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bm:
	if ce != 0 {
		goto do
	}
	k = B
	l = C
	n = 1756
	o = d
	p = e
	q = f
	goto b
dh:
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		goto bn
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if h6 == 1 {
		goto bk
	}
	lD = m.G40
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	Fn10206(m, lE, 0)
	a = m.M
	goto bl
do:
	ib = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ib {
		as = b
		at = B
		au = C
		av = d
		aw = e
		ax = f
		goto e
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic
	if ic != 0 {
		as = b
		at = B
		au = C
		av = d
		aw = e
		ax = f
		goto e
	}
	i4 = B
	i5 = C
	i6 = f
	i7 = ce
	goto as
bC:
	lJ = m.G1
	lK = m.Env.Py_EnterRecursiveCall(m, lJ+11065)
	a = m.M
	if lK != 0 {
		goto bo
	}
	iq = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, g, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iq != 0 {
		t = iq
		goto ax
	}
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL != 0 {
		goto bo
	}
	lM = m.G1
	lN = m.G19
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+43629)
	a = m.M
bo:
	t = 0
	goto ax
bD:
	lT = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	dx = lT
	goto bE
}
