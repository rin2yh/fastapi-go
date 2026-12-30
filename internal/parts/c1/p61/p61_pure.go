//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p60"
	"unsafe"
)

func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, hG, b, da, b8, b9, db, ca, dc, cb, dd, cc, hH, hI, de, hJ int32
	var df, hK, dg, bD, hL, cd, hM, bE, dh, ce, cf, di, cg, dj, hN, dk int32
	var hO, dl, a0, hP, dm, dn, hQ, hR, hS, a1, w, k, do, hT, hU, ch int32
	var bF, dp, dq, dr, ds, hV, dt, hW, du, hX, hY, C, dv, hZ, h0, h1 int32
	var h2, dw, dx, dy, dz, dA, h3, dB, h4, dC, h5, h6, D, h7, h8, h9 int32
	var ia, dD, dE, dF, dG, dH, ib, dI, ic, dJ, id, ie, ao, dK, ig, dL int32
	var ih, dM, ii, ij, x, bG, dN, ik, il, dO, dP, dQ, dR, ci, bH, im int32
	var dS, a2, in, cj, bI, bJ, bK, dT, bL, c, a3, a4, n, o, p, q int32
	var r, s, I, io, ip, dU, iq, ck, dV, cl, dW, dX, cm, cn, dY, dZ int32
	var ir, is, it, ap, d0, d1, g, bM, d2, iu, iv, d3, d4, bN, d5, iw int32
	var co, bO, d6, ix, d7, cp, d8, d9, a5, iy, iz, iA, iB, cq, ea, eb int32
	var ec, iC, iD, iE, bP, ed, bQ, ee, cr, ef, eg, eh, ei, cs, a6, a7 int32
	var a8, ej, ek, y, el, em, iF, iG, bR, a9, en, iH, aq, iI, ba, eo int32
	var iJ, iK, ep, eq, er, es, et, eu, d, l, h, ev, ew, ex, ey, ez int32
	var eA, ct, iL, Y, bb, eB, bc, u, cu, iM, eC, eD, eE, j, E, e int32
	var f, eF, iN, iO, iP, eG, eH, eI, iQ, iR, ar, cv, eJ, eK, eL, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, eM, eN, eO, eP, i0, as, i, eQ, eR int32
	var i1, eS, eT, i2, i3, i4, eU, i5, eV, cw, i6, cx, eW, i7, i8, bd int32
	var eX, eY, cy, i9, eZ, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var bS, t, jl, e0, jm, jn, e1, jo, jp, jq, jr, A, Z, e2, js, cz int32
	var jt, be, e3, e4, ju, jv, jw, e5, J, jx, e6, jy, e7, jz, jA, bT int32
	var e8, e9, B, fa, jB, fb, jC, jD, fc, jE, jF, jG, jH, fd, z, fe int32
	var ff, fg, fh, cA, jI, fi, fj, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, bU, fk, jU, bV, cB, fl, G, jV, jW, fm, jX, jY, cC, fn int32
	var fo, fp, fq, bf, fr, fs, ft, fu, fv, fw, fx, v, fy, fz, jZ, cD int32
	var j0, bg, fA, fB, j1, j2, j3, fC, F, fD, j4, cE, j5, bh, fE, fF int32
	var j6, j7, j8, fG, aa, j9, fH, ka, fI, kb, kc, at, kd, ke, cF, cG int32
	var fJ, fK, fL, fM, bi, fN, fO, au, cH, kf, fP, kg, kh, fQ, bj, fR int32
	var fS, fT, fU, fV, fW, fX, fY, ki, kj, kk, bW, fZ, f0, f1, f2, f3 int32
	var f4, f5, bX, cI, cJ, cK, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, cL, cM, cN, cO, cP, cQ, cR, cS, gm, gn int32
	var gp, gq, gr, gs, cT, cU, cV, gt, gu, kl, km, kn, ko, kp, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, av, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, L, N, H, O, P, Q, R, S, T, U, V, W, X, gU int32
	var gV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, gW, gX, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, aK, bu, bv, bw, bx, by, bz, ha int32
	var hb, hc, bY, bZ, bA, aL, aM, aN, aO, aP, aQ, aR, aS, hd, aT, aU int32
	var K, aV, aW, aX, aY, aZ, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, b0, hq, hr, b1, hs, ht, b2, hu, hv, hw, b3, kq, kr, ks int32
	var b4, hx, hy, b5, hz, hA, b6, hB, hC, hD, bB, bC int32
	var kt, ku, kv, kw, hE, hF int64
	var kx, ky float64
	_, _, _, _, _, _ = hP, hS, iB, iE, kp, ks
	b7 = 0
	hG = m.G0
	b = hG - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	da = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ku
	if l3 == b7 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto o
	}
	if b8 == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 43286
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 26280
	hP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a4
	}
	dm = a0 + 7019
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	if l2 < 2 {
		goto a6
	}
	dn = 3
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	hQ = m.G26
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, a0+98397, b)
	a = m.M
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b5 == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
q:
	hD = m.G1
	Fn508(m, hD+43272, 464, hD+2099)
	a = m.M
	bB = 0
	bC = b
h:
	m.G0 = bC + 192
	return bB
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b4 == 0 {
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hx {
		goto g
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hy
	if hy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3 + 43286
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3 + 26280
	kq = m.G26
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, b3+98397, b+80)
	a = m.M
	goto o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < do {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = do + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	ch = 0
	bF = m.Env.PyObject_VectorcallMethod(m, hU, b+128, int32(-2147483645), ch)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	if bF != 0 {
		goto a9
	}
	bY = ch
	bZ = 465
r:
	bA = 0
	aL = bA
	aM = b
	aN = bA
	aO = bY
	aP = bZ
	aQ = bA
	aR = bA
	aS = bA
d:
	hd = m.G1
	Fn508(m, hd+43272, aP, hd+2099)
	a = m.M
	aT = aL
	aU = 0
	K = aM
	aV = aN
	aW = aO
	aX = aQ
	aY = aR
	aZ = aS
Z:
	if aT == 0 {
		goto s
	}
	he = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < he {
		goto s
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hf
	if hf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	if aZ == 0 {
		goto t
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hg {
		goto t
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hh
	if hh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if aY == 0 {
		goto u
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hi {
		goto u
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hj
	if hj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
u:
	if aX == 0 {
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hk {
		goto v
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hl
	if hl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	if aV == 0 {
		goto w
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hm {
		goto w
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hn
	if hn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	if aW == 0 {
		goto x
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ho {
		goto x
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hp
	if hp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)+112))
	if b0 == 0 {
		goto y
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hq {
		goto y
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hr
	if hr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+116))
	if b1 == 0 {
		goto z
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hs {
		goto z
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ht
	if ht != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+120))
	if b2 == 0 {
		bB = aU
		bC = K
		goto h
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hu {
		bB = aU
		bC = K
		goto h
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hv
	if hv != 0 {
		bB = aU
		bC = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bB = aU
	bC = K
	goto h
T:
	switch l2 + -2 {
	case 0:
		ce = b7
		goto aa
	case 1:
		goto ba
	default:
		goto a3
	}
U:
	cc = 0
	hH = m.G1
	hI = Fn641(m, l3, l1+l2<<2, b+128, cc, b+112, l2, b8, hH+43286, cc)
	a = m.M
	if hI < cc {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if de != 0 {
		bD = de
		goto bb
	}
	hJ = m.G34
	df = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < df {
		goto bc
	}
	hK = m.G34
	*(*int32)(unsafe.Add(a, uint32(hK))) = df + 1
bc:
	dg = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	bD = dg
bb:
	if 1 < uint32(l2) {
		a1 = bD
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if hL == 0 {
		hw = l2
		goto X
	}
	cd = l2 + 1
	if cd == 2 {
		a1 = bD
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b+112+cd<<2)))
	if hM == 0 {
		hw = cd
		goto X
	}
	a1 = bD
	goto c
V:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dd + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	goto U
W:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dc + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	goto V
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < db {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = db + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	goto W
aa:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < di {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = di + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dj + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	if ce != 0 {
		a1 = ce
		goto c
	}
	hN = m.G34
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dk {
		goto bi
	}
	hO = m.G34
	*(*int32)(unsafe.Add(a, uint32(hO))) = dk + 1
bi:
	dl = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	a1 = dl
	goto c
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dh {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dh + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	ce = bE
	goto aa
a4:
	dm = a0 + 7679
	goto a5
a6:
	dn = 2
	goto a7
a9:
	dr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dr {
		goto ab
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ds
	if ds != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ab:
	hV = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[3])))
	hW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if du == 0 {
		goto bk
	}
	hX = m.T0[du].(func(*base.Module, int32, int32) int32)(m, k, dt)
	a = m.M
	C = hX
bl:
	dv = 466
	if C == 0 {
		bY = ch
		bZ = dv
		goto r
	}
	hZ = m.G33
	if C == hZ {
		goto ac
	}
	h0 = m.G34
	if C == h0 {
		goto ac
	}
	h1 = m.G5
	if C != h1 {
		goto bm
	}
ac:
	h2 = m.G33
	dy = base.B2i32(C == h2)
bn:
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto ad
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	if dy == 0 {
		goto ae
	}
	h3 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[4])))
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if dC == 0 {
		goto bo
	}
	h5 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, w, dB)
	a = m.M
	D = h5
bp:
	if D != 0 {
		goto bq
	}
	bY = 0
	bZ = dv
	goto r
bk:
	hY = m.Env.PyObject_GetAttr(m, k, dt)
	a = m.M
	C = hY
	goto bl
i:
	ha = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < hb {
		aT = bu
		aU = ha
		K = b
		aV = bv
		aW = bw
		aX = bx
		aY = by
		aZ = bz
		goto Z
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = hb + 1
	aT = bu
	aU = hc
	K = b
	aV = bv
	aW = bw
	aX = bx
	aY = by
	aZ = bz
	goto Z
ae:
	aK = 0
	bu = aK
	bv = aK
	bw = aK
	bx = aK
	by = aK
	bz = aK
	goto i
j:
	if ac == 0 {
		goto A
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gY {
		goto A
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gZ
	if gZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if an == 0 {
		goto B
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g0 {
		goto B
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	if g1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	if am == 0 {
		goto C
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g2 {
		goto C
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g3
	if g3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if al == 0 {
		goto D
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g4 {
		goto D
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g5
	if g5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g6 {
		goto E
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g7
	if g7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	if ae == 0 {
		aL = ab
		aM = b
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		aR = aj
		aS = ak
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g8 {
		aL = ab
		aM = b
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		aR = aj
		aS = ak
		goto d
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g9
	if g9 != 0 {
		aL = ab
		aM = b
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		aR = aj
		aS = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aL = ab
	aM = b
	aN = af
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	goto d
k:
	gW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gW {
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		ai = aD
		aj = aE
		ak = aF
		al = aH
		am = aI
		an = aJ
		goto j
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gX
	if gX != 0 {
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		ai = aD
		aj = aE
		ak = aF
		al = aH
		am = aI
		an = aJ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	ah = aC
	ai = aD
	aj = aE
	ak = aF
	al = aH
	am = aI
	an = aJ
	goto j
af:
	if c6 == 0 {
		ab = cW
		ac = cX
		ad = cY
		ae = cZ
		af = c0
		ag = c1
		ah = c2
		ai = c3
		aj = c4
		ak = c5
		al = c7
		am = c8
		an = c9
		goto j
	}
	aw = cW
	ax = cX
	ay = cY
	az = cZ
	aA = c0
	aB = c1
	aC = c2
	aD = c3
	aE = c4
	aF = c5
	aG = c6
	aH = c7
	aI = c8
	aJ = c9
	goto k
a:
	gU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gU {
		goto ag
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gV
	if gV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	cW = L
	cX = N
	cY = 0
	cZ = 0
	c0 = O
	c1 = P
	c2 = Q
	c3 = R
	c4 = S
	c5 = T
	c6 = U
	c7 = V
	c8 = W
	c9 = X
	goto af
ah:
	L = gI
	N = gJ
	H = gK
	O = gL
	P = gM
	Q = gN
	R = gO
	S = gP
	T = gQ
	U = gR
	V = 0
	W = gS
	X = gT
	goto a
e:
	gH = 0
	gI = bk
	gJ = bl
	gK = bm
	gL = bn
	gM = bo
	gN = bp
	gO = bq
	gP = br
	gQ = bs
	gR = bt
	gS = gH
	gT = gH
	goto ah
ai:
	av = 0
	bk = gD
	bl = av
	bm = gE
	bn = av
	bo = av
	bp = gF
	bq = av
	br = av
	bs = gG
	bt = av
	goto e
aj:
	gD = gB
	gE = gC
	gF = 466
	gG = 0
	goto ai
bm:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dx < dw {
		gB = dw
		gC = C
		goto aj
	}
	dy = dx
	goto bn
bo:
	h6 = m.Env.PyObject_GetAttr(m, w, dB)
	a = m.M
	D = h6
	goto bp
bq:
	h7 = m.G33
	if D == h7 {
		goto ak
	}
	h8 = m.G34
	if D == h8 {
		goto ak
	}
	h9 = m.G5
	if D != h9 {
		goto br
	}
ak:
	ia = m.G33
	dF = base.B2i32(D == ia)
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	if dF == 0 {
		goto ae
	}
	ib = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[5])))
	ic = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dJ == 0 {
		goto bt
	}
	id = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, w, dI)
	a = m.M
	ao = id
bu:
	dK = 0
	if ao != 0 {
		goto bv
	}
	bY = dK
	bZ = 467
	goto r
br:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dE < dD {
		gB = dD
		gC = D
		goto aj
	}
	dF = dE
	goto bs
bt:
	ie = m.Env.PyObject_GetAttr(m, w, dI)
	a = m.M
	ao = ie
	goto bu
bv:
	ig = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[4])))
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if dM == 0 {
		goto bw
	}
	ii = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, w, dL)
	a = m.M
	x = ii
bx:
	if x != 0 {
		goto by
	}
	bG = 0
	aL = ao
	aM = b
	aN = bG
	aO = dK
	aP = 468
	aQ = bG
	aR = bG
	aS = bG
	goto d
bw:
	ij = m.Env.PyObject_GetAttr(m, w, dL)
	a = m.M
	x = ij
	goto bx
by:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ik = m.G22
	if dN == ik {
		goto bz
	}
	il = m.G16
	if dN != il {
		goto bA
	}
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if dO <= 1073741823 {
		goto bB
	}
	bL = 0
	c = x
	a3 = 0
F:
	a4 = 0
	n = ao
	o = a4
	p = a4
	q = a4
	r = a4
	s = a4
	I = bL
G:
	if a3 != 0 {
		goto bC
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G22
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if io != ip {
		goto bD
	}
	if dU <= I {
		goto l
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(iq+I<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if dV < 1073741824 {
		dX = dV
		cm = ck
		goto am
	}
	cn = ck
an:
	g = cn
	bM = I + 1
bE:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iu = m.G16
	if d2 == iu {
		goto bF
	}
	iv = m.G22
	if d2 != iv {
		goto bG
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d3 != 3 {
		a5 = d3
		goto ao
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d5 {
		co = d4
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d5 + 1
	iw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = iw
bH:
	bO = *(*int32)(unsafe.Add(a, uint32(co)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d6 {
		d7 = co
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = d6 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d7 = ix
bI:
	cp = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if d8 <= 1073741823 {
		eg = d8
		eh = bN
		ei = bO
		cs = cp
		goto ap
	}
	a6 = bN
	a7 = bO
	a8 = cp
aq:
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		d = a6
		l = a7
		h = a8
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek == 0 {
		er = g
		es = a6
		et = a7
		eu = a8
		goto ar
	}
	d = a6
	l = a7
	h = a8
m:
	if s == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if r == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ez {
		goto J
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eA
	if eA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	iL = m.G20
	Y = Fn492(m, iL, b+132, -2147483647, ct)
	a = m.M
	if Y != 0 {
		goto bJ
	}
	bb = 0
	aw = n
	ax = bb
	ay = bb
	az = bb
	aA = o
	aB = p
	aC = 469
	aD = h
	aE = l
	aF = d
	aG = c
	aH = ct
	aI = bb
	aJ = bb
	goto k
as:
	if 1073741823 < cj {
		bL = bI
		c = bJ
		a3 = bK
		goto F
	}
	dT = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		bL = bI
		c = bJ
		a3 = bK
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bL = bI
	c = bJ
	a3 = bK
	goto F
bA:
	dR = 468
	ci = 0
	bH = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bH == ci {
		gD = ao
		gE = x
		gF = dR
		gG = ci
		goto ai
	}
	im = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(im)+112))
	if dS != 0 {
		goto bK
	}
	a2 = 0
	bk = ao
	bl = a2
	bm = x
	bn = a2
	bo = a2
	bp = dR
	bq = a2
	br = a2
	bs = ci
	bt = bH
	goto e
bB:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	dQ = 0
	cj = dP
	bI = dQ
	bJ = x
	bK = dQ
	goto as
bK:
	in = *(*int32)(unsafe.Add(a, uint32(x)))
	cj = in
	bI = -1
	bJ = bH
	bK = dS
	goto as
at:
	aw = n
	ax = a9
	ay = gw
	az = 0
	aA = o
	aB = p
	aC = gx
	aD = q
	aE = r
	aF = s
	aG = c
	aH = gy
	aI = gz
	aJ = gA
	goto k
K:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	kl = Fn512(m)
	a = m.M
	if kl != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	km = m.G1
	kn = m.G39
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, km+49410, b+64)
	a = m.M
bL:
	gv = 0
	gw = gv
	gx = 468
	gy = 0
	gz = gv
	gA = cV
	goto at
av:
	gs = 0
	L = gm
	N = gs
	H = gn
	O = gp
	P = gq
	Q = gr
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = gs
	goto a
L:
	cW = cL
	cX = cM
	cY = cN
	cZ = cO
	c0 = cP
	c1 = cQ
	c2 = cR
	c3 = h
	c4 = l
	c5 = d
	c6 = c
	c7 = 0
	c8 = u
	c9 = cS
	goto af
aw:
	gl = 0
	cL = gf
	cM = gg
	cN = gl
	cO = gh
	cP = gi
	cQ = gj
	cR = gk
	cS = gl
	goto L
ax:
	gf = ga
	gg = gb
	gh = 0
	gi = gc
	gj = gd
	gk = ge
	goto aw
ay:
	ga = f6
	gb = 0
	gc = f7
	gd = f8
	ge = f9
	goto ax
M:
	ga = cI
	gb = cJ
	gc = f
	gd = e
	ge = cK
	goto ax
az:
	L = i
	N = 0
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = A
	goto a
n:
	L = i
	N = bX
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = A
	goto a
N:
	gf = i
	gg = k
	gh = 0
	gi = f
	gj = v
	gk = 478
	goto aw
bM:
	f5 = 0
	cL = i
	cM = k
	cN = F
	cO = f5
	cP = f
	cQ = v
	cR = 478
	cS = f5
	goto L
l:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		bu = n
		bv = o
		bw = p
		bx = q
		by = r
		bz = s
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		bu = n
		bv = o
		bw = p
		bx = q
		by = r
		bz = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bu = n
	bv = o
	bw = p
	bx = q
	by = r
	bz = s
	goto i
bC:
	dY = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dY != 0 {
		g = dY
		bM = I
		goto bE
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto l
	}
	ir = m.G37
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = Fn507(m, dZ, is)
	a = m.M
	if it != 0 {
		goto bN
	}
	ap = 0
	aw = n
	ax = ap
	ay = ap
	az = ap
	aA = o
	aB = p
	aC = 468
	aD = q
	aE = r
	aF = s
	aG = c
	aH = ap
	aI = ap
	aJ = ap
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(cm))) = dX + 1
	cn = cm
	goto an
bD:
	if dU <= I {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+16+I<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dW {
		cn = cl
		goto an
	}
	dX = dW
	cm = cl
	goto am
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ar:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	d = es
	l = et
	h = eu
	goto m
bO:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	a9 = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if a9 != 0 {
		goto bP
	}
	en = 0
	cT = en
	cU = iF + 26280
	cV = en
	goto K
aB:
	bk = n
	bl = 0
	bm = g
	bn = o
	bo = p
	bp = 468
	bq = q
	br = r
	bs = s
	bt = c
	goto e
bG:
	y = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if y != 0 {
		goto bO
	}
	goto aB
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = eg + 1
	a6 = eh
	a7 = ei
	a8 = cs
	goto aq
bQ:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ed {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ed + 1
bR:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ee {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ee + 1
bS:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= ef {
		a6 = bP
		a7 = bQ
		a8 = cr
		goto aq
	}
	eg = ef
	eh = bP
	ei = bQ
	cs = cr
	goto ap
ao:
	if a5 < 4 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	iy = m.G1
	iz = m.G39
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+98481, b+32)
	a = m.M
	goto aB
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9 == 3 {
		goto bQ
	}
	a5 = d9
	goto ao
bT:
	cq = 0
	ea = 468
	if a5 < cq {
		bk = n
		bl = cq
		bm = g
		bn = o
		bo = p
		bp = ea
		bq = q
		br = r
		bs = s
		bt = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	eb = m.G1
	if a5 == 1 {
		goto bU
	}
	ec = 26280
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb + ec
	iC = m.G39
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, eb+49410, b+48)
	a = m.M
	bk = n
	bl = cq
	bm = g
	bn = o
	bo = p
	bp = ea
	bq = q
	br = r
	bs = s
	bt = c
	goto e
bU:
	ec = 99017
	goto bV
bP:
	iH = m.G1
	aq = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aq == 0 {
		cT = 1
		cU = iH + 99017
		cV = 0
		goto K
	}
	iI = m.G1
	ba = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ba == 0 {
		cT = 2
		cU = iI + 26280
		cV = aq
		goto K
	}
	eo = 0
	iJ = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	iK = Fn639(m, iJ, 3)
	a = m.M
	if !(eo <= iK) {
		gw = eo
		gx = 468
		gy = y
		gz = ba
		gA = aq
		goto at
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		d = a9
		l = aq
		h = ba
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq != 0 {
		d = a9
		l = aq
		h = ba
		goto m
	}
	er = y
	es = a9
	et = aq
	eu = ba
	goto ar
bJ:
	eB = 469
	bc = 0
	u = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	if u == 0 {
		cu = 0
		L = n
		N = cu
		H = Y
		O = o
		P = p
		Q = eB
		R = h
		S = l
		T = d
		U = c
		V = bc
		W = cu
		X = cu
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iM)+112))
	if eC == 0 {
		gm = n
		gn = Y
		gp = o
		gq = p
		gr = eB
		goto av
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eD {
		goto aC
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eE
	if eE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	j = n
	E = o
	e = p
O:
	f = m.T0[eC].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if f != 0 {
		goto bW
	}
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto aD
	}
	iN = m.G37
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = Fn507(m, eF, iO)
	a = m.M
	if iP != 0 {
		goto bX
	}
	f6 = j
	f7 = E
	f8 = e
	f9 = 469
	goto ay
P:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	i1 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6])))
	if f == eS {
		goto aF
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i2 = m.G11
	if eT != i2 {
		goto bY
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = i3 & 1
aG:
	if cw != 0 {
		goto aF
	}
	i6 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[7])))
	eW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eW {
		bd = cx
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eW + 1
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[7])))
	bd = i8
bZ:
	if e == 0 {
		v = bd
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		v = bd
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eY
	if eY == 0 {
		fx = bd
		goto aH
	}
	v = bd
b:
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fy + 1
b0:
	fz = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[8])))
	cD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[9])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cD, j0)
	a = m.M
	if bg == 0 {
		goto b1
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fA {
		F = bg
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA + 1
	F = bg
aI:
	fD = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[8])))
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[10])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, j4, cE, j5)
	a = m.M
	if bh == 0 {
		goto b2
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fE {
		aa = bh
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fE + 1
	aa = bh
aJ:
	j9 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[11])))
	ka = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if fI == 0 {
		goto b3
	}
	kb = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, w, fH)
	a = m.M
	at = kb
b4:
	if at != 0 {
		goto b5
	}
	cL = i
	cM = k
	cN = F
	cO = aa
	cP = f
	cQ = v
	cR = 479
	cS = 0
	goto L
f:
	if as != 0 {
		i = as
		goto P
	}
	cI = j
	cJ = 0
	cK = 470
	goto M
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eK != 0 {
		goto b7
	}
	eP = eO
b8:
	i0 = m.Env.PyLong_FromLong(m, eP+2)
	a = m.M
	as = i0
	goto f
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		n = j
		o = E
		p = e
		q = h
		r = l
		s = d
		I = bM
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		n = j
		o = E
		p = e
		q = h
		r = l
		s = d
		I = bM
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = j
	o = E
	p = e
	q = h
	r = l
	s = d
	I = bM
	goto G
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bW:
	if E == 0 {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iQ = m.G11
	iR = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[12])))
	if eI != iQ {
		goto b9
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cv&1 == 0 {
		goto ca
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		i = ar
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eJ + 1
	i = ar
	goto P
b9:
	iX = m.G12
	if eI != iX {
		goto cb
	}
	kx = *(*float64)(unsafe.Add(a, uint32(j)+8))
	iY = m.Env.PyFloat_FromDouble(m, base.F64_add(kx, float64(2)))
	a = m.M
	as = iY
	goto f
ca:
	eK = cv & 2
	eL = int32(uint32(cv) >> 3)
	if eL == 1 {
		goto b6
	}
	if eL != 2 {
		goto cc
	}
	kv = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	kw = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	hE = kv<<30 | kw
	if eK != 0 {
		goto cd
	}
	hF = hE
ce:
	iS = m.Env.PyLong_FromLongLong(m, hF+2)
	a = m.M
	as = iS
	goto f
cc:
	iT = m.G11
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+48))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	as = iW
	goto f
cd:
	hF = 0 - hE
	goto ce
cb:
	iZ = m.Env.PyNumber_InPlaceAdd(m, j, ar)
	a = m.M
	as = iZ
	goto f
b7:
	eP = 0 - eO
	goto b8
aH:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = fx
	goto b
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i9 = m.G15
	if cy != i9 {
		goto cf
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eZ {
		t = d
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ + 1
	t = d
aK:
	jl = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[13])))
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if e1 == 0 {
		goto cg
	}
	jo = m.G11
	jp = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, jo, e0)
	a = m.M
	A = jp
ch:
	Z = 474
	if A != 0 {
		goto ci
	}
	gm = i
	gn = t
	gp = f
	gq = e
	gr = Z
	goto av
bY:
	i4 = m.G12
	if eT == i4 {
		ky = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cw = base.F64_eq(ky, float64(0))
		goto aG
	}
	eU = 0
	i5 = m.Env.PyObject_RichCompare(m, f, eS, int32(2))
	a = m.M
	eV = Fn515(m, i5)
	a = m.M
	if eU <= eV {
		cw = eV
		goto aG
	}
	cI = i
	cJ = eU
	cK = 473
	goto M
cf:
	ja = m.G11
	if cy != ja {
		goto cj
	}
	jb = m.G11
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+44))
	jd = m.T0[jc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = jd
aL:
	if bS != 0 {
		t = bS
		goto aK
	}
	cI = i
	cJ = 0
	cK = 474
	goto M
cj:
	je = m.G12
	if cy == je {
		jf = m.G12
		jg = *(*int32)(unsafe.Add(a, uint32(jf)+44))
		jh = m.T0[jg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bS = jh
		goto aL
	}
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[14])))
	jk = m.Env.PyObject_Format(m, d, jj)
	a = m.M
	bS = jk
	goto aL
cg:
	jq = m.G11
	jr = m.Env.PyObject_GetAttr(m, jq, e0)
	a = m.M
	A = jr
	goto ch
ci:
	e2 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[8])))
	cz = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[15])))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, js, cz, jt)
	a = m.M
	if be == 0 {
		goto ck
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e3 {
		J = be
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e3 + 1
	J = be
aM:
	jx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[16])))
	jy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if e7 == 0 {
		goto cl
	}
	jz = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, J, e6)
	a = m.M
	bT = jz
cm:
	if bT == 0 {
		bX = J
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto aN
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B != 0 {
		goto cn
	}
	L = i
	N = 0
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bT
	W = u
	X = A
	goto a
ck:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto co
	}
	ju = m.G8
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e4, jv)
	a = m.M
	if jw == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	e5 = Fn509(m, cz)
	a = m.M
	if e5 == 0 {
		goto az
	}
	J = e5
	goto aM
cl:
	jA = m.Env.PyObject_GetAttr(m, J, e6)
	a = m.M
	bT = jA
	goto cm
cn:
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fa + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = h
	jB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jB)+64))
	if fb == 0 {
		goto cq
	}
	jC = m.G1
	jD = m.Env.Py_EnterRecursiveCall(m, jC+12836)
	a = m.M
	if jD != 0 {
		bX = B
		goto n
	}
	fc = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, A, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fc != 0 {
		z = fc
		goto aO
	}
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE != 0 {
		bX = B
		goto n
	}
	jF = m.G1
	jG = m.G28
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	m.Env.PyErr_SetString(m, jH, jF+47128)
	a = m.M
	bX = B
	goto n
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fe {
		goto aP
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	if ff != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto aQ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jI = m.G15
	if cA != jI {
		goto cr
	}
	fi = *(*int32)(unsafe.Add(a, uint32(z)))
	if fi <= 1073741823 {
		goto cs
	}
	G = z
R:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	fm = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	jX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cC = 2
	fn = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fo = 25
	fp = 31
	fq = 7
	bf = Fn692(m, b+180, 3, jX+jY+cC, fn<<(uint(fo)%32)>>(uint(fp)%32)+int32(uint32(fn)>>(uint(cC)%32))&fq|(fm<<(uint(fo)%32)>>(uint(fp)%32)+int32(uint32(fm)>>(uint(cC)%32))&fq))
	a = m.M
	if bf != 0 {
		goto ct
	}
	L = i
	N = G
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = 0
	goto a
cq:
	fd = m.Env.PyObject_Call(m, A, B, int32(0))
	a = m.M
	if fd != 0 {
		z = fd
		goto aO
	}
	gI = i
	gJ = B
	gK = t
	gL = f
	gM = e
	gN = Z
	gO = h
	gP = l
	gQ = d
	gR = c
	gS = u
	gT = A
	goto ah
aR:
	if 1073741823 < cB {
		G = bV
		goto R
	}
	fl = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		G = bV
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	G = bV
	goto R
cr:
	jJ = m.G11
	if cA != jJ {
		goto cu
	}
	jK = m.G11
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	bU = jM
aS:
	if bU != 0 {
		goto cv
	}
	fk = 0
	L = i
	N = fk
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = z
	W = u
	X = fk
	goto a
cs:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fj
	bV = z
	cB = fj
	goto aR
cu:
	jN = m.G12
	if cA == jN {
		jO = m.G12
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bU = jQ
		goto aS
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[14])))
	jT = m.Env.PyObject_Format(m, z, jS)
	a = m.M
	bU = jT
	goto aS
cv:
	jU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = bU
	cB = jU
	goto aR
ct:
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto aT
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ft {
		goto aU
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	if fu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	if e == 0 {
		v = bf
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		v = bf
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fw
	if fw != 0 {
		v = bf
		goto b
	}
	fx = bf
	goto aH
b1:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto cw
	}
	j1 = m.G8
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fB, j2)
	a = m.M
	if j3 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fC = Fn509(m, cD)
	a = m.M
	if fC == 0 {
		goto N
	}
	F = fC
	goto aI
aV:
	goto bM
b2:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto cx
	}
	j6 = m.G8
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fF, j7)
	a = m.M
	if j8 == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fG = Fn509(m, cE)
	a = m.M
	if fG == 0 {
		goto aV
	}
	aa = fG
	goto aJ
b3:
	kc = m.Env.PyObject_GetAttr(m, w, fH)
	a = m.M
	at = kc
	goto b4
b5:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ke = m.G32
	if kd == ke {
		goto cy
	}
	bi = F
	fN = -2147483637
	fO = b + 128 | 4
	au = 0
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cH
	kf = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	fP = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kh
	fQ = 0
	bj = Fn492(m, bi, fO, fN, fQ)
	a = m.M
	if au == fQ {
		goto S
	}
	fR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fT {
		goto aW
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fU
	if fU != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aX
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	fX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fX {
		goto aY
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY
	if fY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aY:
	if bj == 0 {
		goto N
	}
	ki = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	bW = m.Env.PyObject_VectorcallMethod(m, kk, b+128, int32(-2147483645), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f1 {
		goto a0
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f2
	if f2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a0:
	if bW != 0 {
		goto cA
	}
	f6 = i
	f7 = f
	f8 = v
	f9 = 477
	goto ay
cy:
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fJ + 1
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fK + 1
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fL {
		goto a1
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fM
	if fM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	bi = cF
	fN = 12
	fO = b + 128
	au = cG
	goto cz
cA:
	f3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f3 {
		j = i
		E = f
		e = v
		goto O
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = f4
	if f4 != 0 {
		j = i
		E = f
		e = v
		goto O
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	j = i
	E = f
	e = v
	goto O
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, gJ, b, gK, b0, b1, cB, b2, gL, gM, ar, b3, cC, b4, cD, as int32
	var gN, cE, cF, gO, gP, gQ, cG, cH, b5, cI, a5, b6, aC, f, X, cJ int32
	var gR, gS, cK, p, cL, a6, gT, gU, c, cM, cN, gV, cO, gW, cP, gX int32
	var gY, g, y, Y, cQ, cR, gZ, g0, g1, at, cS, g2, g3, g4, g5, cT int32
	var g6, cU, g7, g8, cV, g9, ha, hb, hc, cW, a7, cX, cY, cZ, c0, c1 int32
	var c2, hd, c3, he, c4, hf, hg, i, au, b7, z, c5, c6, hh, hi, hj int32
	var b8, c7, hk, hl, hm, hn, c8, ho, c9, hp, hq, b9, hr, hs, ht, hu int32
	var da, ca, a8, db, dc, dd, de, df, dg, hv, dh, hw, di, hx, hy, h int32
	var A, Z, dj, dk, hz, hA, hB, av, dl, hC, hD, hE, hF, dm, hG, dn int32
	var hH, hI, do, hJ, hK, hL, hM, dp, a9, dq, dr, ds, dt, du, dv, hN int32
	var dw, hO, dx, hP, hQ, t, aD, cb, O, dy, dz, hR, hS, hT, cc, dA int32
	var hU, hV, hW, hX, hY, aE, dB, dC, dD, dE, dF, dG, dH, ba, hZ, h0 int32
	var h1, aa, dI, h2, h3, aF, dJ, dK, dL, dM, dN, dO, dP, h4, P, dQ int32
	var h5, h6, d, dR, dS, dT, dU, dV, dW, dX, dY, h7, dZ, h8, d0, h9 int32
	var ia, e, ib, d1, ic, id, ie, ig, aG, cd, d2, d3, ih, d4, ii, ij int32
	var ik, il, im, d5, in, d6, io, aH, d7, d8, ip, d9, ab, bb, ea, eb int32
	var ec, iq, ce, ed, ir, is, aI, cf, cg, it, iu, Q, iv, ee, iw, ef int32
	var ix, iy, B, eg, eh, iz, ei, iA, ej, iB, iC, r, ek, el, em, en int32
	var iD, iE, ch, eo, ci, ep, eq, er, es, et, iF, eu, iG, ev, iH, iI int32
	var j, ew, iJ, ex, iK, ey, iL, iM, ac, ez, cj, eA, iN, iO, s, eB int32
	var eC, eD, bc, aJ, iP, iQ, q, iR, iS, C, iT, iU, bd, ck, eE, eF int32
	var eG, eH, aK, cl, eI, eJ, eK, k, eL, eM, eN, eO, eP, be, eQ, eR int32
	var iV, iW, cm, eS, eT, eU, cn, aw, co, aL, D, eV, eW, eX, eY, iX int32
	var iY, iZ, i0, i1, cp, eZ, e0, i2, bf, bg, i3, i4, i5, ax, aM, i6 int32
	var i7, i8, i9, ja, aN, e1, e2, e3, e4, E, F, R, bh, e5, jb, jc int32
	var G, e6, e7, aO, jd, je, jf, e8, jg, jh, ji, cq, jj, jk, H, e9 int32
	var jl, fa, jm, fb, jn, jo, u, jp, fc, jq, fd, jr, js, I, cr, jt int32
	var fe, ju, ff, jv, jw, S, fg, fh, jx, fi, jy, fj, jz, jA, ad, jB int32
	var jC, bi, bj, fk, fl, fm, fn, aP, bk, fo, fp, jD, ae, fq, aQ, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, ay, fD, fE, fF, fG int32
	var fH, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, fI, fJ, fK, fL, fM int32
	var fN, cs, fO, fP, fQ, fR, fS, fT, v, w, x, fU, fV, fW, fX, fY int32
	var aR, T, U, V, W, ct, cu, cv, cw, cx, fZ, aS, aT, aU, aV, aW int32
	var aX, aY, cy, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, l int32
	var n, o, aZ, a0, a1, a2, a3, az, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, gc, gd, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, af int32
	var ag, ah, J, aA, ai, aj, K, L, N, ak, bQ, ge, gf, gg, gh, bR int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, cz, bS, bT, bU, bV, bW, bX int32
	var bY, gs, gt, aB, al, am, an, ao, ap, aq, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, bZ, gG, gH, gI, a4 int32
	var jE int64
	_, _ = gQ, ji
	cA = 0
	gJ = m.G0
	b = gJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	gK = m.G1
	jE = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jE
	if l3 == cA {
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 <= -1 {
		goto d
	}
	if b0 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 45269
	gN = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gN
	if -1 < l2 {
		goto aJ
	}
	cE = as + 7679
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	if -1 < l2 {
		goto aL
	}
	cF = as + 26280
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	gO = m.G26
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, as+98397, b)
	a = m.M
d:
	gI = m.G1
	Fn508(m, gI+45200, 1146, gI+2099)
	a = m.M
	a4 = 0
g:
	m.G0 = b + 96
	return a4
F:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ + 1
aN:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[19])))
	cK = 0
	p = Fn486(m, gS, cK, cK)
	a = m.M
	if p != 0 {
		goto aO
	}
	T = f
	U = X
	V = 0
	W = 1147
c:
	ct = T
	cu = U
	cv = V
	cw = W
	cx = 0
G:
	fZ = 0
	aS = ct
	aT = cu
	aU = cv
	aV = cw
	aW = cx
	aX = fZ
	aY = fZ
h:
	cy = 0
	f0 = aS
	f1 = aT
	f2 = aU
	f3 = aV
	f4 = aW
	f5 = cy
	f6 = cy
	f7 = cy
	f8 = aX
	f9 = aY
aP:
	af = f0
	ag = f1
	ah = f2
	J = 0
	aA = f3
	ai = f4
	aj = f5
	K = f6
	L = f7
	N = f8
	ak = f9
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
n:
	if K == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if L == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gp {
		goto q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gq
	if gq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	gr = m.G1
	Fn508(m, gr+45200, aA, gr+2099)
	a = m.M
	cz = 0
	if p == cz {
		aB = af
		al = ag
		am = ah
		an = cz
		ao = ai
		ap = aj
		aq = ak
		goto r
	}
	bS = af
	bT = ag
	bU = ah
	bV = cz
	bW = ai
	bX = aj
	bY = ak
aQ:
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		aB = bS
		al = bT
		am = bU
		an = bV
		ao = bW
		ap = bX
		aq = bY
		goto r
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt != 0 {
		aB = bS
		al = bT
		am = bU
		an = bV
		ao = bW
		ap = bX
		aq = bY
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aB = bS
	al = bT
	am = bU
	an = bV
	ao = bW
	ap = bX
	aq = bY
r:
	if al == 0 {
		goto s
	}
	gu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gu {
		goto s
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gv
	if gv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gw {
		goto t
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gx
	if gx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if ao == 0 {
		goto u
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gy {
		goto u
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gz
	if gz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if aq == 0 {
		goto v
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gA {
		goto v
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gB
	if gB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if ap == 0 {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	gE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gE {
		goto H
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gF
	if gF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bZ == 0 {
		a4 = an
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gG {
		a4 = an
		goto g
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gH
	if gH != 0 {
		a4 = an
		goto g
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a4 = an
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	f = aC
	goto F
x:
	*(*int32)(unsafe.Add(a, uint32(a5))) = b6 + 1
	aC = a5
	goto i
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741824 <= cI {
		aC = b5
		goto i
	}
	a5 = b5
	b6 = cI
	goto x
aS:
	if ar == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
D:
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto aR
	default:
		goto aI
	}
E:
	b2 = 0
	gL = m.G1
	gM = Fn641(m, l3, l1+l2<<2, b+48, b2, b+44, l2, b0, gL+45269, b2)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gM < b2 {
		goto aS
	}
	if ar != 0 {
		f = ar
		goto F
	}
	b3 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(b3)))
	if cC < 1073741824 {
		a5 = b3
		b6 = cC
		goto x
	}
	aC = b3
	goto i
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cB + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	goto E
aT:
	b4 = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if cD < 1073741824 {
		a5 = b4
		b6 = cD
		goto x
	}
	aC = b4
	goto i
aJ:
	cE = as + 7019
	goto aK
aL:
	cF = as + 99017
	goto aM
j:
	af = bL
	ag = c
	ah = bG
	J = bH
	aA = bI
	ai = bJ
	aj = bK
	K = bM
	L = bN
	N = bO
	ak = bP
	goto e
I:
	gc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gc {
		bG = bv
		bH = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		goto j
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gd
	if gd != 0 {
		bG = bv
		bH = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bG = bv
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	bL = bB
	bM = bC
	bN = bD
	bO = bE
	bP = bF
	goto j
f:
	az = 0
	bv = aZ
	bw = a0
	bx = az
	by = a1
	bz = a2
	bA = az
	bB = a3
	bC = az
	bD = az
	bE = az
	bF = az
	goto I
a:
	aZ = l
	a0 = n
	a1 = o
	a2 = 0
	a3 = f
	goto f
J:
	l = 0
	n = ga
	o = gb
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cL + 1
aV:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	c = m.Env.PyObject_VectorcallMethod(m, gU, b+48, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c == 0 {
		T = f
		U = 0
		V = a6
		W = 1149
		goto c
	}
	gV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[21])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cP == 0 {
		goto aW
	}
	gX = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	g = gX
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aY
	}
	T = f
	U = c
	V = a6
	W = 1150
	goto c
aW:
	gY = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	g = gY
	goto aX
aY:
	y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	Y = 1150
	if y == 0 {
		ga = g
		gb = Y
		goto J
	}
	cQ = 0
	cR = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[22])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[23])))
	g1 = m.Env.PyDict_SetItem(m, y, gZ, g0)
	a = m.M
	if g1 < cQ {
		l = cQ
		n = g
		o = Y
		goto a
	}
	at = 0
	cS = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[24])))
	g3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[25])))
	g4 = m.Env.PyDict_SetItem(m, y, g2, g3)
	a = m.M
	if g4 < at {
		l = at
		n = g
		o = Y
		goto a
	}
	g5 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[26])))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if cU == 0 {
		goto aZ
	}
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+12836)
	a = m.M
	if g8 != 0 {
		l = at
		n = g
		o = Y
		goto a
	}
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, g, cT, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV != 0 {
		a7 = cV
		goto L
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		l = at
		n = g
		o = Y
		goto a
	}
	ha = m.G1
	hb = m.G28
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+47128)
	a = m.M
	l = at
	n = g
	o = Y
	goto a
L:
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto N
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
O:
	hd = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[21])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if c4 == 0 {
		goto a0
	}
	hf = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	i = hf
a1:
	au = 1152
	b7 = 0
	if i == b7 {
		T = f
		U = c
		V = b7
		W = au
		goto c
	}
	z = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z == 0 {
		v = b7
		w = i
		x = au
		goto b
	}
	c5 = 0
	c6 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[22])))
	hi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[23])))
	hj = m.Env.PyDict_SetItem(m, z, hh, hi)
	a = m.M
	if hj < c5 {
		v = c5
		w = i
		x = au
		goto b
	}
	b8 = 0
	c7 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	hl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[27])))
	hm = m.Env.PyDict_SetItem(m, z, hk, hl)
	a = m.M
	if hm < b8 {
		v = b8
		w = i
		x = au
		goto b
	}
	hn = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[28])))
	ho = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ho)+64))
	if c9 == 0 {
		goto a2
	}
	hp = m.G1
	hq = m.Env.Py_EnterRecursiveCall(m, hp+12836)
	a = m.M
	if hq != 0 {
		goto y
	}
	b9 = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, i, c8, z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9
	a8 = b9
a4:
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
R:
	hv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[21])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if di == 0 {
		goto a5
	}
	hx = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	h = hx
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h != 0 {
		goto a7
	}
	T = f
	U = c
	V = 0
	W = 1154
	goto c
aZ:
	cW = m.Env.PyObject_Call(m, g, cT, y)
	a = m.M
	if cW == 0 {
		l = at
		n = g
		o = Y
		goto a
	}
	a7 = cW
	goto L
a0:
	hg = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	i = hg
	goto a1
S:
	aR = 0
	af = fU
	ag = c
	ah = fV
	J = fW
	aA = fX
	ai = fY
	aj = aR
	K = aR
	L = aR
	N = aR
	ak = aR
	goto e
b:
	fU = f
	fV = v
	fW = w
	fX = x
	fY = 0
	goto S
a2:
	ca = m.Env.PyObject_Call(m, i, c8, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	if ca == 0 {
		v = b8
		w = i
		x = au
		goto b
	}
	a8 = ca
	goto a4
y:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	v = da
	w = i
	x = au
	goto b
a3:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr != 0 {
		goto y
	}
	hs = m.G1
	ht = m.G28
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+47128)
	a = m.M
	goto y
a5:
	hy = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	h = hy
	goto a6
a7:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	Z = 1154
	if A == 0 {
		ga = h
		gb = Z
		goto J
	}
	dj = 0
	dk = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[22])))
	hA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[23])))
	hB = m.Env.PyDict_SetItem(m, A, hz, hA)
	a = m.M
	if hB < dj {
		l = dj
		n = h
		o = Z
		goto a
	}
	av = 0
	dl = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[29])))
	hE = m.Env.PyDict_SetItem(m, A, hC, hD)
	a = m.M
	if hE < av {
		l = av
		n = h
		o = Z
		goto a
	}
	hF = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[30])))
	hG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hG)+64))
	if dn == 0 {
		goto a8
	}
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12836)
	a = m.M
	if hI != 0 {
		l = av
		n = h
		o = Z
		goto a
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, h, dm, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		a9 = do
		goto T
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		l = av
		n = h
		o = Z
		goto a
	}
	hK = m.G1
	hL = m.G28
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+47128)
	a = m.M
	l = av
	n = h
	o = Z
	goto a
T:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < du {
		goto W
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
W:
	hN = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[21])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if dx == 0 {
		goto a9
	}
	hP = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	t = hP
ba:
	aD = 1156
	cb = 0
	if t == cb {
		T = f
		U = c
		V = cb
		W = aD
		goto c
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if O == 0 {
		v = cb
		w = t
		x = aD
		goto b
	}
	dy = 0
	dz = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[22])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[23])))
	hT = m.Env.PyDict_SetItem(m, O, hR, hS)
	a = m.M
	if hT < dy {
		v = dy
		w = t
		x = aD
		goto b
	}
	cc = 0
	dA = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[31])))
	hW = m.Env.PyDict_SetItem(m, O, hU, hV)
	a = m.M
	if hW < cc {
		v = cc
		w = t
		x = aD
		goto b
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[32])))
	aE = Fn500(m, t, hY, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE == 0 {
		v = cc
		w = t
		x = aD
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ba = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
	if aa == 0 {
		goto bc
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dI + 1
bd:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[21])))
	aF = m.Env.PyObject_VectorcallMethod(m, h3, b+48, int32(-2147483646), aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto ab
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	if aF != 0 {
		goto be
	}
bc:
	T = f
	U = c
	V = 0
	W = 1158
	goto c
a8:
	dp = m.Env.PyObject_Call(m, h, dm, A)
	a = m.M
	if dp == 0 {
		l = av
		n = h
		o = Z
		goto a
	}
	a9 = dp
	goto T
a9:
	hQ = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	t = hQ
	goto ba
be:
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	h4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if P == 0 {
		dW = c
		goto bg
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ + 1
bh:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[38])))
	d = m.Env.PyObject_VectorcallMethod(m, h6, b+48, int32(-2147483647), P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto ad
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if d != 0 {
		goto bi
	}
	dW = dV
bg:
	v = 0
	w = dW
	x = 1159
	goto b
bi:
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	h7 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[33])))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if d0 == 0 {
		goto bj
	}
	h9 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	e = h9
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e != 0 {
		goto bl
	}
	fT = 1160
bm:
	T = d
	U = c
	V = 0
	W = fT
	goto c
bj:
	ia = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	e = ia
	goto bk
bl:
	ib = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[35])))
	if e != d1 {
		goto bn
	}
	bb = 1
z:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto ag
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	if bb == ec {
		goto bo
	}
	iq = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[39])))
	ed = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ed {
		aI = ce
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ed + 1
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[39])))
	aI = is
bp:
	cf = 1162
	cg = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[15])))
	Q = Fn490(m, iu)
	a = m.M
	if Q == cg {
		goto ah
	}
	iv = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[40])))
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if ef == 0 {
		goto bq
	}
	ix = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, Q, ee)
	a = m.M
	B = ix
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	if B != 0 {
		goto bs
	}
	fU = d
	fV = aI
	fW = Q
	fX = cf
	fY = cg
	goto S
ah:
	ct = d
	cu = c
	cv = aI
	cw = cf
	cx = cg
	goto G
ai:
	aS = d
	aT = c
	aU = fO
	aV = fP
	aW = fQ
	aX = fR
	aY = fS
	goto h
aj:
	cs = 0
	f0 = d
	f1 = c
	f2 = E
	f3 = e9
	f4 = F
	f5 = G
	f6 = cs
	f7 = cs
	f8 = cs
	f9 = R
	goto aP
bt:
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		fN = fK
		goto bu
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	fN = fM
bu:
	bS = d
	bT = c
	bU = E
	bV = fN
	bW = F
	bX = G
	bY = R
	goto aQ
A:
	if bm == 0 {
		bG = bl
		bH = bn
		bI = bo
		bJ = bp
		bK = bq
		bL = d
		bM = br
		bN = bs
		bO = bt
		bP = bu
		goto j
	}
	bv = bl
	bw = bm
	bx = bn
	by = bo
	bz = bp
	bA = bq
	bB = d
	bC = br
	bD = bs
	bE = bt
	bF = bu
	goto I
bn:
	ic = m.G5
	if e == ic {
		bb = 0
		goto z
	}
	id = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ie = m.G15
	if id != ie {
		goto bv
	}
	ig = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ig != 1 {
		goto bw
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cd = aG & 32
	d2 = int32(uint32(aG)>>2) & 7
	if d2 == 1 {
		goto bx
	}
	if d2 != 2 {
		goto by
	}
	if cd == 0 {
		goto bz
	}
	if aG&64 != 0 {
		goto bA
	}
	d3 = 28
bB:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(e+d3))))
	aH = ih
k:
	if aH == 45 {
		d7 = 1
		goto bC
	}
bw:
	d7 = 0
bC:
	bb = d7
	goto z
bv:
	d8 = 0
	ip = m.Env.PyObject_RichCompare(m, e, d1, int32(2))
	a = m.M
	d9 = Fn515(m, ip)
	a = m.M
	if d8 <= d9 {
		bb = d9
		goto z
	}
	ab = 0
	bl = ab
	bm = e
	bn = d8
	bo = 1160
	bp = ab
	bq = ab
	br = ab
	bs = ab
	bt = ab
	bu = ab
	goto A
by:
	if cd == 0 {
		goto bD
	}
	if aG&64 != 0 {
		goto bE
	}
	d5 = 28
bF:
	d6 = e + d5
bG:
	io = *(*int32)(unsafe.Add(a, uint32(d6)))
	aH = io
	goto k
bz:
	il = *(*int32)(unsafe.Add(a, uint32(e)+28))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	aH = im
	goto k
bx:
	if cd == 0 {
		goto bH
	}
	if aG&64 != 0 {
		goto bI
	}
	d4 = 28
bJ:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(e+d4))))
	aH = ii
	goto k
bA:
	d3 = 20
	goto bB
bH:
	ij = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	aH = ik
	goto k
bI:
	d4 = 20
	goto bJ
bD:
	in = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d6 = in
	goto bG
bE:
	d5 = 20
	goto bF
bK:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[41])))
	H = Fn490(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	e9 = 1168
	if H == cq {
		goto aj
	}
	jl = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[3])))
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fb == 0 {
		goto bL
	}
	jn = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	u = jn
bM:
	if u == 0 {
		goto aj
	}
	jp = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[42])))
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fd == 0 {
		goto bN
	}
	jr = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, d, fc)
	a = m.M
	I = jr
bO:
	if I != 0 {
		goto bP
	}
	cr = 0
	af = d
	ag = c
	ah = E
	J = u
	aA = e9
	ai = F
	aj = G
	K = cr
	L = cr
	N = cr
	ak = R
	goto e
bQ:
	Fn467(m, cn)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	Fn467(m, aw)
	a = m.M
	Fn467(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	jd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	je = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn650(m, be, jd, je, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	e8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8 + 65258
	jg = m.G50
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, e8+9653, b+32)
	a = m.M
	aS = d
	aT = c
	aU = j
	aV = 1167
	aW = aO
	aX = aO
	aY = k
	goto h
al:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		aZ = j
		a0 = s
		a1 = bc
		a2 = aJ
		a3 = d
		goto f
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e7
	if e7 != 0 {
		aZ = j
		a0 = s
		a1 = bc
		a2 = aJ
		a3 = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aZ = j
	a0 = s
	a1 = bc
	a2 = aJ
	a3 = d
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	e5 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[44])))
	G = Fn492(m, jc, b+48|4, -2147483645, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G != 0 {
		goto bK
	}
	fO = E
	fP = 1167
	fQ = F
	fR = bh
	fS = R
	goto ai
bo:
	iF = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[33])))
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if ev == 0 {
		goto bR
	}
	iH = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	j = iH
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto bT
	}
	fT = 1164
	goto bm
bq:
	iy = m.Env.PyObject_GetAttr(m, Q, ee)
	a = m.M
	B = iy
	goto br
bs:
	eg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	iz = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[45])))
	iA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if ej == 0 {
		goto bU
	}
	iB = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, B, ei)
	a = m.M
	r = iB
bV:
	if r == 0 {
		goto ah
	}
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ao
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < em {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = em + 1
bW:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ch = m.Env.PyObject_VectorcallMethod(m, iE, b+48, int32(-2147483647), en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if eo < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
B:
	es = 0
	if ch != 0 {
		E = aI
		F = ch
		R = es
		goto am
	}
	et = 0
	aS = d
	aT = c
	aU = aI
	aV = cf
	aW = et
	aX = et
	aY = es
	goto h
bU:
	iC = m.Env.PyObject_GetAttr(m, B, ei)
	a = m.M
	r = iC
	goto bV
bX:
	ci = eo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eq = ci
bZ:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bY:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep
	goto bZ
bR:
	iI = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	j = iI
	goto bS
bT:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ew
	iJ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[33])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if ey == ew {
		goto b0
	}
	iL = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, d, ex)
	a = m.M
	ac = iL
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	ez = 1165
	if ac != 0 {
		goto b2
	}
	ct = d
	cu = c
	cv = j
	cw = ez
	cx = 0
	goto G
b0:
	iM = m.Env.PyObject_GetAttr(m, d, ex)
	a = m.M
	ac = iM
	goto b1
b2:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	eA = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	s = Fn492(m, iO, b+52, -2147483646, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	eB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if s == 0 {
		eD = 0
		aS = d
		aT = c
		aU = j
		aV = ez
		aW = eD
		aX = cj
		aY = eD
		goto h
	}
	bc = 1165
	aJ = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[49])))
	q = Fn766(m, s, iQ)
	a = m.M
	if q == aJ {
		aZ = j
		a0 = s
		a1 = bc
		a2 = aJ
		a3 = d
		goto f
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[50])))
	C = Fn766(m, s, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	if C == 0 {
		goto al
	}
	iT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iU = m.G32
	if iT == iU {
		goto b3
	}
	aK = C
	cl = 0
	eI = b + 52
	eJ = -2147483648
b4:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	k = Fn492(m, aK, eI, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	Fn467(m, cl)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eL {
		goto aq
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM
	if eM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aq:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eN
	if k == eN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn648(m, be, b+80, b+76, b+72)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ + 1
b5:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	cm = m.Env.PyObject_VectorcallMethod(m, iW, b+48, int32(-2147483647), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto as
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if cm != 0 {
		goto b6
	}
	eU = m.G1
	Fn508(m, eU+45200, 1166, eU+2099)
	a = m.M
	Fn653(m, be, b+84, b+92, b+88)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aL == 0 {
		bg = aw
		goto C
	}
	D = Fn500(m, q, aL, 0)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto at
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto au
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	if D == 0 {
		bg = aw
		goto C
	}
	iX = m.G33
	if D == iX {
		goto av
	}
	iY = m.G34
	if D == iY {
		goto av
	}
	iZ = m.G5
	if D != iZ {
		goto b7
	}
av:
	i0 = m.G33
	cp = base.B2i32(D == i0)
b8:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eZ {
		goto aw
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e0
	if e0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	if cp < 0 {
		bg = aw
		goto C
	}
	if cp != 0 {
		goto bQ
	}
	i2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn537(m, i2, cn, aw, co)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = bf
C:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn650(m, be, i3, i4, i5)
	a = m.M
	ax = 0
	bl = j
	bm = bg
	bn = ax
	bo = 1165
	bp = ax
	bq = ax
	br = ax
	bs = ax
	bt = ax
	bu = k
	goto A
b3:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eE + 1
b9:
	eF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eF + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	aK = bd
	cl = ck
	eI = b + 48
	eJ = 1
	goto b4
b6:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn467(m, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn467(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn467(m, i8)
	a = m.M
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[51])))
	aN = Fn500(m, q, ja, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto ay
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	if aN != 0 {
		goto cb
	}
	fO = j
	fP = 1165
	fQ = cm
	fR = aM
	fS = k
	goto ai
b7:
	i1 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	cp = i1
	goto b8
cb:
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto az
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	E = j
	F = cm
	R = k
	goto am
bL:
	jo = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	u = jo
	goto bM
bN:
	js = m.Env.PyObject_GetAttr(m, d, fc)
	a = m.M
	I = js
	goto bO
bP:
	jt = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[52])))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if ff == 0 {
		goto cc
	}
	jv = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, fe)
	a = m.M
	S = jv
cd:
	fg = 1169
	if S != 0 {
		goto ce
	}
	fh = 0
	af = d
	ag = c
	ah = E
	J = u
	aA = fg
	ai = F
	aj = G
	K = I
	L = fh
	N = fh
	ak = R
	goto e
cc:
	jw = m.Env.PyObject_GetAttr(m, d, fe)
	a = m.M
	S = jw
	goto cd
ce:
	jx = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[53])))
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fj == 0 {
		goto cf
	}
	jz = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, d, fi)
	a = m.M
	ad = jz
cg:
	if ad != 0 {
		goto ch
	}
	af = d
	ag = c
	ah = E
	J = u
	aA = fg
	ai = F
	aj = G
	K = I
	L = S
	N = 0
	ak = R
	goto e
cf:
	jA = m.Env.PyObject_GetAttr(m, d, fi)
	a = m.M
	ad = jA
	goto cg
ch:
	jB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jC = m.G32
	if jB == jC {
		goto ci
	}
	aP = H
	bk = 0
	fo = b + 48 | 4
	fp = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	jD = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[54])))
	if ae == 0 {
		fD = bk
		fE = u
		fF = I
		fG = S
		fH = ad
		goto ck
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fq + 1
cl:
	aQ = m.Env.PyObject_Vectorcall(m, aP, fo, fp, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn467(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		goto aA
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fv {
		goto aC
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fw
	if fw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto aD
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto aF
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	if aQ != 0 {
		goto bt
	}
	fD = ay
	fE = ay
	fF = ay
	fG = ay
	fH = ay
ck:
	bl = E
	bm = fD
	bn = fE
	bo = 1168
	bp = F
	bq = G
	br = fF
	bs = fG
	bt = fH
	bu = R
	goto A
ci:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fk {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk + 1
cm:
	fl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fl {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fl + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto aG
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	aP = bj
	bk = bi
	fo = b + 48
	fp = 2
	goto cj
}
func Fn1050(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G34
	d = m.G33
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, fS, b, fT, bk, bl, bV, bm, fU, fV, E, aT, fW, fX, fY, aU int32
	var bW, c, bX, bY, fZ, bn, f0, ac, bZ, aV, f1, f2, f3, b0, b1, b2 int32
	var f4, f5, f6, b3, v, f7, f8, bo, bp, b4, b5, b6, b7, b8, ad, R int32
	var b9, ca, d, cb, cc, cd, ce, f9, ga, gb, gc, cf, cg, ch, ci, gd int32
	var ge, y, gf, cj, gg, ck, gh, gi, p, cl, cm, gj, S, cn, gk, gl int32
	var co, z, cp, cq, cr, gm, gn, cs, gp, gq, gr, gs, ct, gt, gu, bq int32
	var br, cu, cv, cw, cx, bs, cy, cz, ae, af, cA, cB, cC, cD, aW, ag int32
	var cE, cF, cG, bt, j, cH, gv, cI, gw, gx, gy, gz, ah, bu, cJ, cK int32
	var gA, cL, gB, gC, gD, gE, gF, cM, gG, cN, gH, ai, cO, gI, cP, aX int32
	var cQ, cR, gJ, gK, A, gL, cS, gM, cT, gN, gO, q, cU, cV, gP, T int32
	var cW, gQ, gR, cX, B, cY, cZ, c0, gS, gT, c1, gU, gV, gW, gX, gY int32
	var gZ, bv, bw, c2, c3, c4, c5, aj, bx, c6, c7, ak, c8, c9, da, db int32
	var aY, al, dc, dd, de, df, g0, by, g1, am, dg, dh, g2, g3, g4, di int32
	var n, g5, dj, g6, dk, bz, g7, g8, bA, dl, g9, ha, hb, hc, dm, dn int32
	var s, do, dp, hd, he, dq, aZ, dr, hf, ds, hg, hh, hi, bB, a0, dt int32
	var du, dv, dw, dx, dy, dz, hj, hk, hl, hm, hn, dA, ho, hp, t, dB int32
	var dC, dD, hq, bC, hr, an, dE, dF, hs, ht, hu, dG, w, hv, hw, bD int32
	var bE, dH, dI, dJ, dK, dL, ao, U, dM, l, dN, dO, dP, dQ, dR, hx int32
	var hy, dS, dT, a1, dU, hz, dV, bF, dW, dX, ap, hA, hB, hC, hD, bG int32
	var dY, dZ, d0, hE, hF, hG, a2, d1, bH, d2, bI, d3, d4, aq, ar, d5 int32
	var d6, o, d7, d8, hH, bJ, F, as, hI, hJ, d9, ea, eb, ec, ed, e int32
	var f, ee, ef, hK, hL, eg, a3, eh, hM, hN, hO, hP, ei, a4, ej, ek int32
	var hQ, hR, hS, hT, el, em, at, k, hU, en, hV, hW, hX, hY, au, bK int32
	var eo, ep, hZ, eq, h0, h1, h2, h3, h4, er, h5, es, h6, av, et, h7 int32
	var eu, a5, ev, ew, h8, h9, C, ia, ex, ib, ey, ic, id, r, ez, eA int32
	var eB, ie, V, eC, ig, ih, D, eD, eE, eF, ii, ij, eG, ik, il, im int32
	var in, io, ip, bL, bM, eH, eI, eJ, eK, bN, eL, eM, aw, ax, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, iq, bO, ir, ay, eV, eW, is, it, iu, eX int32
	var x, iv, eY, iw, eZ, bP, ix, iy, bQ, e0, iz, iA, iB, iC, e1, e2 int32
	var u, e3, e4, iD, iE, e5, a6, e6, iF, iG, iH, iI, e7, a7, e8, e9 int32
	var fa, fb, fc, fd, fe, iJ, iK, iL, iM, iN, iO, iP, bR, a8, ff, a9 int32
	var ba, fg, fh, fi, iQ, fj, fk, iR, iS, iT, bS, bT, fl, az, aA, aB int32
	var bb, fm, fn, fo, fp, fq, fr, g, h, i, fs, ft, fu, fv, fw, fx int32
	var aC, aD, aE, aF, aG, aH, fy, fz, fA, fB, aI, aJ, aK, aL, aM, aN int32
	var fC, fD, W, X, Y, Z, aa, G, H, I, J, K, fE, fF, aO, aP int32
	var aQ, aR, L, N, O, P, fG, fH, bc, bd, be, fI, bf, bg, ab, fJ int32
	var fK, fL, fM, bh, bi, fN, fO, Q, bj, fP, fQ, fR, aS int32
	var iU int64
	_, _, _, _, _, _, _, _, _, _ = fY, f3, gs, gX, hn, hD, hG, in, iN, iT
	bU = 0
	fS = m.G0
	b = fS - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bU
	fT = m.G1
	iU = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	if l3 == bU {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto b
	}
	if bk == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV + 47849
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV + 99017
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, aV+98397, b+128)
	a = m.M
b:
	fR = m.G1
	Fn1009(m, fR+47822, 2087, fR+2354)
	a = m.M
	aS = 0
g:
	m.G0 = b + 192
	return aS
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == 0 {
		aS = Q
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fP {
		aS = Q
		goto g
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fQ
	if fQ != 0 {
		aS = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aS = Q
	goto g
G:
	fN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fN {
		Q = bh
		goto h
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fO
	if fO != 0 {
		Q = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	Q = bh
	goto h
r:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if ab == 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fL {
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fM
	if fM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if bg == 0 {
		Q = bf
		goto h
	}
	bh = bf
	bi = bg
	goto G
i:
	fI = m.G1
	Fn1009(m, fI+47822, be, fI+2354)
	a = m.M
	bf = 0
	bg = bc
	ab = bd
	goto r
c:
	fG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fG {
		bc = L
		bd = N
		be = P
		goto i
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fH
	if fH != 0 {
		bc = L
		bd = N
		be = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bc = L
	bd = N
	be = P
	goto i
j:
	if aQ == 0 {
		bc = aO
		bd = aP
		be = aR
		goto i
	}
	L = aO
	N = aP
	O = aQ
	P = aR
	goto c
d:
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		aO = H
		aP = I
		aQ = J
		aR = K
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		aO = H
		aP = I
		aQ = J
		aR = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aO = H
	aP = I
	aQ = J
	aR = K
	goto j
e:
	if W == 0 {
		aO = X
		aP = Y
		aQ = Z
		aR = aa
		goto j
	}
	G = W
	H = X
	I = Y
	J = Z
	K = aa
	goto d
t:
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		W = aI
		X = aJ
		Y = aL
		Z = aM
		aa = aN
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fD
	if fD != 0 {
		W = aI
		X = aJ
		Y = aL
		Z = aM
		aa = aN
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	W = aI
	X = aJ
	Y = aL
	Z = aM
	aa = aN
	goto e
I:
	fB = 0
	aI = fB
	aJ = c
	aK = fy
	aL = fB
	aM = fz
	aN = fA
	goto t
k:
	if aE == 0 {
		W = aC
		X = aD
		Y = aF
		Z = aG
		aa = aH
		goto e
	}
	aI = aC
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	goto t
J:
	aC = ft
	aD = fu
	aE = fv
	aF = fw
	aG = 0
	aH = fx
	goto k
a:
	fs = m.G1
	Fn1009(m, fs+47822, g, fs+2354)
	a = m.M
	bf = 0
	bg = h
	ab = i
	goto r
K:
	if ci != 0 {
		goto aR
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[58])))
	y = Fn998(m, ge)
	a = m.M
	if y != 0 {
		goto aS
	}
	g = 2092
	h = c
	i = 0
	goto a
u:
	ch = m.G1
	Fn1009(m, ch+47822, 2090, ch+2354)
	a = m.M
	bh = 0
	bi = c
	goto G
v:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f8 = m.G32
	if f7 == f8 {
		goto aT
	}
	b8 = b + 188
	ad = v
	R = 0
	b9 = -2147483648
aU:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = R
	d = Fn1001(m, ad, b8, b9)
	a = m.M
	if R == ca {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto w
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	if d == 0 {
		goto u
	}
	f9 = m.G33
	if c == f9 {
		goto M
	}
	ga = m.G34
	if c == ga {
		goto M
	}
	gb = m.G5
	if c != gb {
		goto aV
	}
M:
	gc = m.G33
	ci = base.B2i32(c == gc)
	goto K
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	f4 = m.G8
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, b2, f5)
	a = m.M
	if f6 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn1012(m, bn)
	a = m.M
	if b3 == 0 {
		goto u
	}
	v = b3
	goto v
aY:
	if E == 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aZ:
	bY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[57])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bn, f0)
	a = m.M
	if ac == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		v = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ + 1
	v = ac
	goto v
E:
	if l2 != 1 {
		goto aQ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bW + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	c = aU
	goto x
F:
	bm = 0
	fU = m.G1
	fV = Fn1155(m, l3, l1+l2<<2, b+184, bm, b+180, l2, bk, fU+47849, bm)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fV < bm {
		goto aY
	}
	if l2 != 0 {
		c = E
		goto x
	}
	if E != 0 {
		c = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT + 47849
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT + 99017
	fW = m.G26
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aT+98397, b+160)
	a = m.M
	goto b
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bV + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	goto F
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
a2:
	b5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b5 + 1
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	b8 = b + 184
	ad = bo
	R = bp
	b9 = 1
	goto aU
aV:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cf <= cg {
		ci = cg
		goto K
	}
	g = 2091
	h = c
	i = cf
	goto a
aR:
	bt = 0
	j = Fn1176(m, c, bt, bt)
	a = m.M
	if j != 0 {
		goto a4
	}
	g = 2094
	h = c
	i = bt
	goto a
aS:
	gf = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[59])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if ck == 0 {
		goto a5
	}
	gh = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, y, cj)
	a = m.M
	p = gh
a6:
	if p != 0 {
		goto a7
	}
	fy = y
	fz = 0
	fA = 2092
	goto I
a5:
	gi = m.Env.PyObject_GetAttr(m, y, cj)
	a = m.M
	p = gi
	goto a6
a7:
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	gj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[60])))
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S
	co = 0
	z = m.Env.PyObject_VectorcallMethod(m, gl, b+184, int32(-2147483646), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if z == 0 {
		L = c
		N = co
		O = p
		P = 2093
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gm = m.G15
	if cr == gm {
		goto a9
	}
	gn = m.G5
	if z != gn {
		cs = m.G1
		gp = *(*int32)(unsafe.Add(a, uint32(cr)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cs + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
		gq = m.G26
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, cs+26051, b)
		a = m.M
		ct = 0
		aC = ct
		aD = c
		aE = z
		aF = ct
		aG = p
		aH = 2093
		goto k
	}
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gu = m.G32
	if gt == gu {
		goto ba
	}
	bs = 0
	cy = b + 188
	cz = -2147483647
	ae = p
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	af = Fn1001(m, ae, cy, cz)
	a = m.M
	Fn975(m, bs)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto Q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	aW = 2092
	ag = 0
	if af == ag {
		g = aW
		h = c
		i = ag
		goto a
	}
	cE = 0
	Fn1044(m, af, cE, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		g = aW
		h = c
		i = ag
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		g = aW
		h = c
		i = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = aW
	h = c
	i = ag
	goto a
ba:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cv + 1
bd:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bs = br
	cy = b + 184
	cz = 2
	ae = bq
	goto bb
a4:
	cH = 0
	gv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[62])))
	if j == cI {
		aX = cH
		goto y
	}
	gw = m.G5
	if j == gw {
		goto T
	}
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gy = m.G15
	if gx != gy {
		goto be
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gz != 1 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = ah & 32
	cJ = int32(uint32(ah)>>2) & 7
	if cJ == 1 {
		goto bf
	}
	if cJ != 2 {
		goto bg
	}
	if bu == 0 {
		goto bh
	}
	if ah&64 != 0 {
		goto bi
	}
	cK = 28
bj:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(j+cK))))
	ai = gA
l:
	if ai == 91 {
		aX = cH
		goto y
	}
T:
	aX = 1
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if aX == 0 {
		goto bk
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[58])))
	A = Fn998(m, gK)
	a = m.M
	if A != 0 {
		goto bl
	}
	g = 2095
	h = c
	i = 0
	goto a
V:
	g = 2098
	h = c
	i = 0
	goto a
W:
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto X
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	aC = 0
	aD = fn
	aE = fm
	aF = 0
	aG = fo
	aH = fp
	goto k
f:
	bb = az
	fm = aA
	fn = c
	fo = 0
	fp = aB
	goto W
be:
	cO = 0
	gI = m.Env.PyObject_RichCompare(m, j, cI, int32(3))
	a = m.M
	cP = Fn1191(m, gI)
	a = m.M
	if cO <= cP {
		aX = cP
		goto y
	}
	az = j
	aA = cO
	aB = 2094
	goto f
bg:
	if bu == 0 {
		goto bm
	}
	if ah&64 != 0 {
		goto bn
	}
	cM = 28
bo:
	cN = j + cM
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(cN)))
	ai = gH
	goto l
bh:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	ai = gF
	goto l
bf:
	if bu == 0 {
		goto bq
	}
	if ah&64 != 0 {
		goto br
	}
	cL = 28
bs:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(j+cL))))
	ai = gB
	goto l
bi:
	cK = 20
	goto bj
bq:
	gC = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	ai = gD
	goto l
br:
	cL = 20
	goto bs
bm:
	gG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cN = gG
	goto bp
bn:
	cM = 20
	goto bo
bk:
	df = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[56])))
	by = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[63])))
	g1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g0, by, g1)
	a = m.M
	if am == 0 {
		goto bt
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		n = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dg + 1
	n = am
Y:
	g5 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[64])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if dk == 0 {
		goto bu
	}
	bz = 2098
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+12836)
	a = m.M
	if g8 == 0 {
		goto bv
	}
	az = n
	aA = 0
	aB = bz
	goto f
bl:
	gL = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[59])))
	gM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if cT == 0 {
		goto bw
	}
	gN = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, A, cS)
	a = m.M
	q = gN
bx:
	if q != 0 {
		goto by
	}
	fy = A
	fz = 0
	fA = 2095
	goto I
bw:
	gO = m.Env.PyObject_GetAttr(m, A, cS)
	a = m.M
	q = gO
	goto bx
by:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gP = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[65])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cW + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T
	cX = 0
	B = m.Env.PyObject_VectorcallMethod(m, gR, b+184, int32(-2147483646), cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if B == 0 {
		G = q
		H = c
		I = cX
		J = 0
		K = 2097
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gS = m.G15
	if c0 == gS {
		goto bA
	}
	gT = m.G5
	if B != gT {
		c1 = m.G1
		gU = *(*int32)(unsafe.Add(a, uint32(c0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
		gV = m.G26
		gW = *(*int32)(unsafe.Add(a, uint32(gV)))
		gX = m.Env.PyErr_Format(m, gW, c1+26051, b+112)
		a = m.M
		ft = q
		fu = c
		fv = B
		fw = 0
		fx = 2097
		goto J
	}
bA:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gZ = m.G32
	if gY == gZ {
		goto bB
	}
	aj = q
	bx = 0
	c6 = b + 188
	c7 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	ak = Fn1001(m, aj, c6, c7)
	a = m.M
	Fn975(m, bx)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	aY = 2095
	al = 0
	if ak == al {
		g = aY
		h = c
		i = al
		goto a
	}
	dc = 0
	Fn1044(m, ak, dc, dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		g = aY
		h = c
		i = al
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		g = aY
		h = c
		i = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = aY
	h = c
	i = al
	goto a
bB:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c2 + 1
bD:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c3 + 1
bE:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	aj = bv
	bx = bw
	c6 = b + 184
	c7 = 2
	goto bC
bt:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto bF
	}
	g2 = m.G8
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dh, g3)
	a = m.M
	if g4 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	di = Fn1012(m, by)
	a = m.M
	if di == 0 {
		goto V
	}
	n = di
	goto Y
ae:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = m.G22
	if hd != he {
		goto bG
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dq <= aZ {
		goto ag
	}
	if aZ <= dq>>1 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dr + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	hf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hf+aZ<<2))) = s
m:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	if dy == 0 {
		goto bI
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz != 0 {
		goto bJ
	}
bI:
	hj = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hj
	hk = m.G1
	hl = m.G26
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+62991, b+16)
	a = m.M
	g = 2099
	h = c
	i = 0
	goto a
bu:
	dm = 0
	dn = m.Env.PyObject_Call(m, n, dj, dm)
	a = m.M
	if dn != 0 {
		s = dn
		goto ae
	}
	az = n
	aA = dm
	aB = 2098
	goto f
bv:
	bA = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, n, dj, bA)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		s = dl
		goto ae
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		az = n
		aA = bA
		aB = bz
		goto f
	}
	ha = m.G1
	hb = m.G28
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+47128)
	a = m.M
	az = n
	aA = bA
	aB = bz
	goto f
ai:
	G = s
	H = c
	I = fl
	J = 0
	K = 2098
	goto d
bG:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	bB = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, hi, b+184, int32(-2147483646), bB)
	a = m.M
	if a0 == bB {
		fl = bB
		goto ai
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dt {
		goto m
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = du
	if du != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto m
ag:
	ds = 0
	hg = m.Env.PyList_Append(m, d, s)
	a = m.M
	if ds <= hg {
		goto m
	}
	fl = ds
	goto ai
bJ:
	dA = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[67])))
	t = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	if t == 0 {
		g = 2099
		h = c
		i = dA
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dD = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[56])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[68])))
	hr = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bC, hr)
	a = m.M
	if an == 0 {
		goto bK
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		w = an
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dE + 1
	w = an
ak:
	hv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hw = m.G32
	if hv == hw {
		goto bL
	}
	dL = b + 188
	ao = w
	U = 0
	dM = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	l = Fn1001(m, ao, dL, dM)
	a = m.M
	if U == 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dO
	if dO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	if l != 0 {
		goto bN
	}
	g = 2100
	h = t
	i = 0
	goto a
am:
	g = 2100
	h = t
	i = dA
	goto a
bK:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bO
	}
	hs = m.G8
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, dF, ht)
	a = m.M
	if hu == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dG = Fn1012(m, bC)
	a = m.M
	if dG == 0 {
		goto am
	}
	w = dG
	goto ak
bL:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH + 1
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dI {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dI + 1
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dL = b + 184
	ao = bD
	U = bE
	dM = 2
	goto bM
bN:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hx = m.G16
	if dR == hx {
		goto bR
	}
	hy = m.G22
	if dR != hy {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dS != 2 {
		ap = dS
		goto ao
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dU {
		dV = dT
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dU + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = hz
bT:
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dW <= 1073741823 {
		bI = bF
		d3 = dW
		d4 = a1
		goto ap
	}
	aq = bF
	ar = a1
aq:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		e = aq
		f = ar
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 == 0 {
		eb = l
		ec = aq
		ed = ar
		goto ar
	}
	e = aq
	f = ar
n:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hL = m.G22
	if hK != hL {
		goto bU
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eg <= a3 {
		goto at
	}
	if a3 <= eg>>1 {
		goto at
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eh + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	hM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hM+a3<<2))) = f
o:
	hQ = m.G33
	if e == hQ {
		goto au
	}
	hR = m.G34
	if e == hR {
		goto au
	}
	hS = m.G5
	if e != hS {
		goto bW
	}
au:
	hT = m.G33
	em = base.B2i32(e == hT)
bX:
	if em == 0 {
		goto bY
	}
	at = 0
	k = Fn1176(m, e, at, at)
	a = m.M
	if k == at {
		goto av
	}
	hU = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[69])))
	if k == en {
		a5 = at
		goto A
	}
	hV = m.G5
	if k == hV {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hX = m.G15
	if hW != hX {
		goto bZ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hY != 1 {
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bK = au & 32
	eo = int32(uint32(au)>>2) & 7
	if eo == 1 {
		goto b0
	}
	if eo != 2 {
		goto b1
	}
	if bK == 0 {
		goto b2
	}
	if au&64 != 0 {
		goto b3
	}
	ep = 28
b4:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(k+ep))))
	av = hZ
p:
	if av == 93 {
		a5 = at
		goto A
	}
aw:
	a5 = 1
A:
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		goto ax
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ew
	if ew != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	if a5 == 0 {
		goto b5
	}
bY:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[58])))
	C = Fn998(m, h9)
	a = m.M
	if C != 0 {
		goto b6
	}
	g = 2103
	h = e
	i = f
	goto a
B:
	G = l
	H = t
	I = bS
	J = 0
	K = bT
	goto d
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fh {
		goto az
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fi
	if fi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	iQ = Fn1263(m)
	a = m.M
	if iQ != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = m.G1
	if F != 0 {
		goto b8
	}
	fk = 26280
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fj + fk
	iR = m.G39
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, fj+49410, b+96)
	a = m.M
b7:
	ft = 0
	fu = t
	fv = F
	fw = 0
	fx = 2100
	goto J
ar:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	e = ec
	f = ed
	goto n
ca:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto aA
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	F = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if F != 0 {
		goto cb
	}
	fg = 0
	goto ay
aB:
	bS = 0
	bT = 2100
	goto B
bS:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if o != 0 {
		goto ca
	}
	goto aB
ap:
	*(*int32)(unsafe.Add(a, uint32(bI))) = d3 + 1
	aq = bI
	ar = d4
	goto aq
cc:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d1 + 1
cd:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= d2 {
		aq = bH
		ar = a2
		goto aq
	}
	bI = bH
	d3 = d2
	d4 = a2
	goto ap
ao:
	if ap < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hA = m.G1
	hB = m.G39
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+98481, b+64)
	a = m.M
	goto aB
bR:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dX == 2 {
		goto cc
	}
	ap = dX
	goto ao
ce:
	bG = 0
	dY = 2100
	if ap < bG {
		bS = bG
		bT = dY
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	dZ = m.G1
	if ap == 1 {
		goto cf
	}
	d0 = 26280
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ + d0
	hE = m.G39
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dZ+49410, b+80)
	a = m.M
	bS = bG
	bT = dY
	goto B
cf:
	d0 = 99017
	goto cg
cb:
	as = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if as == 0 {
		fg = 1
		goto ay
	}
	hI = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hJ = Fn1266(m, hI, 2)
	a = m.M
	if !(0 <= hJ) {
		bb = as
		fm = F
		fn = t
		fo = o
		fp = 2100
		goto W
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		e = as
		f = F
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		e = as
		f = F
		goto n
	}
	eb = o
	ec = as
	ed = F
	goto ar
aC:
	g = 2101
	h = e
	i = f
	goto a
bU:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	ei = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, hP, b+184, int32(-2147483646), ei)
	a = m.M
	if a4 == ei {
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto o
at:
	hN = m.Env.PyList_Append(m, d, f)
	a = m.M
	if 0 <= hN {
		goto o
	}
	goto aC
b5:
	eU = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[56])))
	bO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[63])))
	ir = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bO, ir)
	a = m.M
	if ay == 0 {
		goto ch
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eV {
		x = ay
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eV + 1
	x = ay
aD:
	iv = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[70])))
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+64))
	if eZ == 0 {
		goto ci
	}
	bP = 2106
	ix = m.G1
	iy = m.Env.Py_EnterRecursiveCall(m, ix+12836)
	a = m.M
	if iy == 0 {
		goto cj
	}
	a9 = 0
	ba = bP
C:
	G = x
	H = e
	I = f
	J = a9
	K = ba
	goto d
bZ:
	et = 0
	h7 = m.Env.PyObject_RichCompare(m, k, en, int32(3))
	a = m.M
	eu = Fn1191(m, h7)
	a = m.M
	if et <= eu {
		a5 = eu
		goto A
	}
	W = k
	X = e
	Y = f
	Z = et
	aa = 2102
	goto e
b1:
	if bK == 0 {
		goto ck
	}
	if au&64 != 0 {
		goto cl
	}
	er = 28
cm:
	es = k + er
cn:
	h6 = *(*int32)(unsafe.Add(a, uint32(es)))
	av = h6
	goto p
b2:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(h3))))
	av = h4
	goto p
b0:
	if bK == 0 {
		goto co
	}
	if au&64 != 0 {
		goto cp
	}
	eq = 28
cq:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+eq))))
	av = h0
	goto p
av:
	g = 2102
	h = e
	i = f
	goto a
bW:
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if el < 0 {
		goto av
	}
	em = el
	goto bX
b3:
	ep = 20
	goto b4
co:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	av = h2
	goto p
cp:
	eq = 20
	goto cq
ck:
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	es = h5
	goto cn
cl:
	er = 20
	goto cm
b6:
	ia = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[59])))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if ey == 0 {
		goto cr
	}
	ic = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, C, ex)
	a = m.M
	r = ic
cs:
	if r != 0 {
		goto ct
	}
	ez = 0
	aI = ez
	aJ = e
	aK = C
	aL = f
	aM = ez
	aN = 2103
	goto t
cr:
	id = m.Env.PyObject_GetAttr(m, C, ex)
	a = m.M
	r = id
	goto cs
ct:
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	ie = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[71])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eC + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	D = m.Env.PyObject_VectorcallMethod(m, ih, b+184, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto aF
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	if D == 0 {
		L = e
		N = f
		O = r
		P = 2105
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ii = m.G15
	if eF == ii {
		goto cv
	}
	ij = m.G5
	if D != ij {
		eG = m.G1
		ik = *(*int32)(unsafe.Add(a, uint32(eF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = ik
		il = m.G26
		im = *(*int32)(unsafe.Add(a, uint32(il)))
		in = m.Env.PyErr_Format(m, im, eG+26051, b+32)
		a = m.M
		aC = 0
		aD = e
		aE = D
		aF = f
		aG = r
		aH = 2105
		goto k
	}
cv:
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ip = m.G32
	if io == ip {
		goto cw
	}
	bN = 0
	eL = b + 188
	eM = -2147483647
	aw = r
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	ax = Fn1001(m, aw, eL, eM)
	a = m.M
	Fn975(m, bN)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aG
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eP {
		goto aH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	if eQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if ax == 0 {
		goto D
	}
	eR = 0
	Fn1044(m, ax, eR, eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eS {
		goto D
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eT
	if eT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	g = 2103
	h = e
	i = f
	goto a
cw:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eH {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eH + 1
cy:
	eI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eI + 1
cz:
	eJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	bN = bM
	eL = b + 184
	eM = 2
	aw = bL
	goto cx
aJ:
	g = 2106
	h = e
	i = f
	goto a
ch:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto cA
	}
	is = m.G8
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, eW, it)
	a = m.M
	if iu == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eX = Fn1012(m, bO)
	a = m.M
	if eX == 0 {
		goto aJ
	}
	x = eX
	goto aD
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto aL
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iE = m.G22
	if iD != iE {
		goto cB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e5 <= a6 {
		goto aM
	}
	if a6 <= e5>>1 {
		goto aM
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e6 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	iF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+a6<<2))) = u
q:
	fa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+56))
	if fd == 0 {
		goto cD
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if fe != 0 {
		goto cE
	}
cD:
	iJ = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iJ
	iK = m.G1
	iL = m.G26
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, iK+62991, b+48)
	a = m.M
cF:
	g = 2107
	h = e
	i = f
	goto a
ci:
	e1 = 0
	e2 = m.Env.PyObject_Call(m, x, eY, e1)
	a = m.M
	if e2 != 0 {
		u = e2
		goto aK
	}
	a9 = e1
	ba = 2106
	goto C
cj:
	bQ = 0
	e0 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, x, eY, bQ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e0 != 0 {
		u = e0
		goto aK
	}
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz != 0 {
		a9 = bQ
		ba = bP
		goto C
	}
	iA = m.G1
	iB = m.G28
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	m.Env.PyErr_SetString(m, iC, iA+47128)
	a = m.M
	a9 = bQ
	ba = bP
	goto C
aO:
	L = e
	N = f
	O = u
	P = 2106
	goto c
cB:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	e7 = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, iI, b+184, int32(-2147483646), e7)
	a = m.M
	if a7 == e7 {
		goto aO
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto q
aM:
	iG = m.Env.PyList_Append(m, d, u)
	a = m.M
	if 0 <= iG {
		goto q
	}
	goto aO
cG:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 != 0 {
		goto cH
	}
	L = e
	N = f
	O = bR
	P = 2107
	goto c
cE:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[67])))
	bR = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, e, iP)
	a = m.M
	if bR != 0 {
		goto cG
	}
	goto cF
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ff + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = d
	bf = a8
	bg = e
	ab = f
	goto r
b8:
	fk = 99017
	goto b9
}
func Fn1365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 55181
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 99017
	gX = m.G26
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98397, b+160)
	a = m.M
b:
	gN = m.G1
	Fn1009(m, gN+55154, 2420, gN+2354)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn1009(m, gE+55154, ae, gE+2354)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn1009(m, gD+55154, bw, gD+2354)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2432
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2435
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn1263(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 26280
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G39
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+49410, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2435
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2436
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2440
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2437
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G33
	if c == hI {
		goto Y
	}
	hJ = m.G34
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G33
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn1176(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[56])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[73])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2432
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2429
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn1176(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[56])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[74])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2429
	goto P
y:
	cG = m.G1
	Fn1009(m, cG+55154, 2428, cG+2354)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn1001(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G33
	if e == g5 {
		goto ah
	}
	g6 = m.G34
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G33
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G8
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn1012(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[56])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[72])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn1155(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+55181, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 55181
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 99017
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+98397, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2429
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G8
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn1012(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[56])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[75])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G32
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn1001(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G16
	if c6 == hl {
		goto bD
	}
	hm = m.G22
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G22
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2430
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G8
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn1012(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn1263(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 26280
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G39
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+49410, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2430
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2430
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G39
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+98481, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2430
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 26280
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G39
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+49410, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 99017
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn1266(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2430
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2431
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 99017
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G22
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G33
	if g == iz {
		goto aC
	}
	iA = m.G34
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G33
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn1176(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[56])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[74])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2437
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[56])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[76])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G32
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn1001(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G16
	if ev == ig {
		goto b5
	}
	ih = m.G22
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G8
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn1012(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2432
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[58])))
	z = Fn998(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2433
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[59])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2433
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[77])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2434
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G15
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G26
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+26051, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2434
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G32
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn1001(m, ar, d8, d9)
	a = m.M
	Fn975(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2433
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn1044(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G8
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn1012(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2435
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G39
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+98481, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2435
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 26280
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G39
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+49410, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 99017
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn1266(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2435
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2437
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G8
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn1012(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[56])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[75])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G32
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn1001(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G16
	if fv == iP {
		goto cw
	}
	iQ = m.G22
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G22
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2438
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G8
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn1012(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn1263(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 26280
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G39
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+49410, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2438
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2438
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G39
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+98481, b)
	a = m.M
	bm = 2438
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2438
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 26280
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G39
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+49410, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 99017
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn1266(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2438
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2439
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 99017
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 99017
	goto bg
}
func Fn3047(m *base.Module, l0 int32) int32 {
	a := m.M
	var e9, c, fa, bz, fb, fc, fd, bA, bB, aF, aW, bC, bD, bE, bF, bG int32
	var bH, aX, fe, ff, fg, fh, aY, bI, aZ, bJ, fi, bK, a0, fj, bL, fk int32
	var bM, bN, bO, bP, bQ, bR, bS, a1, u, an, bT, bU, a2, fl, fm, Z int32
	var aG, N, fn, fo, bV, bW, fp, bX, bY, a3, ao, fq, fr, a4, aH, a5 int32
	var a6, aI, aJ, a7, a8, aK, a9, fs, ft, bZ, b0, aL, fu, aM, b1, b2 int32
	var fv, b3, b4, ba, aN, b5, fw, b6, b7, bb, bc, b8, b9, ca, cb, cc int32
	var bd, cd, ce, fx, fy, fz, cf, fA, cg, fB, ch, ap, ci, cj, ck, cl int32
	var fC, fD, cm, fE, fF, fG, fH, be, fI, fJ, fK, fL, bf, fM, fN, cn int32
	var fO, fP, y, bg, fQ, fR, fS, H, fT, aa, fU, fV, fW, fX, fY, fZ int32
	var ab, bh, co, f0, f1, f2, cp, cq, cr, f3, w, cs, ct, aO, cu, ac int32
	var cv, f4, f5, f6, cw, cx, ad, cy, f7, f8, f9, cz, cA, cB, cC, bi int32
	var ga, gb, gc, x, cD, cE, aP, cF, ae, cG, gd, ge, gf, cH, cI, af int32
	var cJ, gg, gh, gi, cK, cL, cM, cN, cO, gj, gk, O, cP, gl, cQ, ag int32
	var cR, gm, gn, gp, cS, cT, cU, cV, cW, bj, gq, cX, gr, j, aQ, aq int32
	var gs, gt, gu, gv, v, gw, bk, gx, gy, cY, gz, gA, cZ, gB, gC, gD int32
	var gE, gF, c0, gG, gH, c1, c2, c3, c4, c5, ar, gI, gJ, gK, gL, z int32
	var gM, gN, bl, c6, gO, gP, gQ, c7, gR, gS, c8, c9, da, db, dc, as int32
	var gT, gU, gV, gW, A, gX, gY, bm, dd, gZ, g0, g1, de, g2, g3, df int32
	var dg, dh, di, dj, g4, g5, dk, g6, P, g7, dl, dm, g8, g9, ha, dn int32
	var do, dp, dq, hb, hc, ah, bn, dr, o, ds, dt, du, p, dv, dw, s int32
	var aR, dx, dy, hd, l, he, hf, dz, dA, at, hg, hh, hi, hj, B, hk int32
	var hl, bo, dB, hm, hn, ho, dC, hp, hq, dD, dE, dF, au, hr, hs, ht int32
	var hu, C, hv, hw, bp, dG, hx, hy, hz, dH, hA, hB, dI, dJ, dK, hC int32
	var hD, Q, hE, dL, hF, hG, hH, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var bq, hI, dV, hJ, k, av, hK, hL, hM, hN, I, hO, hP, hQ, hR, dW int32
	var hS, hT, dX, dY, dZ, d0, aw, hU, hV, hW, hX, D, hY, hZ, br, d1 int32
	var h0, h1, h2, d2, h3, h4, d3, d4, d5, d6, ax, h5, h6, h7, h8, E int32
	var h9, ia, bs, d7, ib, ic, id, d8, ie, ig, d9, ea, eb, ec, ed, ih int32
	var ii, ij, R, ik, ee, ef, il, im, in, eg, eh, ei, ej, io, ip, ai int32
	var q, ek, el, em, aS, r, en, eo, ep, t, eq, er, iq, n, ir, is int32
	var es, et, ay, it, iu, iv, iw, F, ix, iy, bt, eu, iz, iA, iB, ev int32
	var iC, iD, ew, ex, ey, az, iE, iF, iG, iH, G, iI, iJ, bu, ez, iK int32
	var iL, iM, eA, iN, iO, eB, eC, eD, iP, iQ, S, iR, eE, iS, iT, iU int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, aj, eN, iV, iW, iX, eO, eP, T int32
	var U, ak, al, am, eQ, b, d, e, f, g, eR, eS, V, W, X, Y int32
	var eT, eU, aA, aB, aC, J, K, L, eV, eW, aD, aE, aT, aU, eX, eY int32
	var eZ, iY, iZ, i0, bv, bw, e0, e1, e2, e3, h, i, i1, e4, i2, i3 int32
	var bx, e5, aV, i4, e6, e7, i5, i6, i7, i8, i9, ja, e8, by int32
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, gw, gM, gX, g7, hk, hv, hE, hO, hY, h9, ik, ix, iI, iR
	e9 = m.G0
	c = e9 - 256
	m.G0 = c
	fa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[78])))
	if bz == 0 {
		goto ad
	}
	if bz != l0 {
		goto ae
	}
	by = 0
k:
	m.G0 = c + 256
	return by
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
af:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79]))) = aF
	aW = 0
	if aF != 0 {
		goto ag
	}
	h = aW
	i = 1
a:
	i1 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[78])))
	if e4 == 0 {
		goto ah
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[79])))
	if h^1|base.B2i32(i3 == 0) != 0 {
		aV = e4
		goto ai
	}
	bx = m.G1
	Fn3063(m, bx+37731, i, bx+2391)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	if e5 == 0 {
		goto c
	}
	aV = e5
ai:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[78]))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[78])))
	if ja != 0 {
		goto aj
	}
	e8 = -1
ak:
	by = e8
	goto k
ae:
	fb = m.G1
	fc = m.G6
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+94798)
	a = m.M
	by = -1
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bC + 1
al:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[80]))) = bE
	if bE == 0 {
		h = aW
		i = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81]))) = bG
	if bG == 0 {
		h = aW
		i = 1
		goto a
	}
	bH = 0
	aX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[78])))
	ff = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[80])))
	fg = m.Env.PyObject_SetAttrString(m, fe, aX+79331, ff)
	a = m.M
	if !(bH <= fg) {
		h = bH
		i = 1
		goto a
	}
	fh = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if aY&-65536 == 51314688 {
		goto am
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aY)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ + 37736
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ + 50919
	bJ = c + 48
	fi = m.Env.PyOS_snprintf(m, bJ, int32(200), aZ+70480, c+bI)
	a = m.M
	bK = 1
	a0 = 0
	fj = m.Env.PyErr_WarnEx(m, a0, bJ, bK)
	a = m.M
	if fj < a0 {
		h = a0
		i = bK
		goto a
	}
am:
	bL = 0
	fk = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[82]))) = bM
	if bM == 0 {
		h = bL
		i = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+99017, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[83]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+99017, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[84]))) = bS
	if bS == 0 {
		h = bQ
		i = 1
		goto a
	}
	a1 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, a1, int32(1075))
	a = m.M
	if u == a1 {
		h = a1
		i = 1
		goto a
	}
	an = u + 16
	bT = 0
	bU = bT
	a2 = bT
an:
	fl = m.G1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+254880+a2))))
	Z = bU
	aG = fm | 65280
	N = a2 + 1
ao:
	if aG&1 == 0 {
		goto ap
	}
	fn = m.G1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+254880+N))))
	*(*uint8)(unsafe.Add(a, uint32(an+Z))) = uint8(fo)
	bV = 1
	aI = Z + bV
	aJ = N + bV
aq:
	if 1075 <= uint32(aI) {
		goto ar
	}
	if aG&512 == 0 {
		bU = aI
		a2 = aJ
		goto an
	}
	Z = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ao
ar:
	if aJ != 783 {
		goto as
	}
	a7 = 0
	a8 = a7
	aK = a7
	a9 = a7
at:
	fs = m.G1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+254528+aK))))
	bZ = ft & 31
	b0 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, an+a8, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if aL == b0 {
		aM = aL
		goto l
	}
	if uint32(a9) < 7 {
		aM = aL
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = fu
l:
	if aM != 0 {
		goto au
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	h = 0
	i = 1
	goto a
ap:
	bW = N + 2
	fp = m.G1
	bX = fp + 254880 + N
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	a3 = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto av
	}
	a4 = bW
	aH = ao
	a5 = a3
n:
	a6 = aH + 3
	if a6 == 0 {
		goto aw
	}
	base.MemoryCopy(m, an+Z, an+(Z-(a5+aH))+-3, a6)
aw:
	aI = a6 + Z
	aJ = a4
	goto aq
av:
	if !(base.I32_extend8_s(ao) < 0) {
		a4 = bW
		aH = ao & 31
		a5 = ao<<2&384 + a3
		goto n
	}
	fq = m.G1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+254880+N+2))))
	a4 = N + 3
	aH = fr
	a5 = ao<<7&16256 + a3
	goto n
o:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = e2
	i = e3
	goto a
as:
	iY = m.G1
	iZ = m.G6
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+69012)
	a = m.M
	bv = 0
	bw = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		h = bv
		i = bw
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 != 0 {
		h = bv
		i = bw
		goto a
	}
	e2 = bv
	e3 = bw
	goto o
ax:
	ba = b3
	aN = -40
ay:
	b5 = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b5+254832+aN+40))))
	b6 = fw & 127
	b7 = m.Env.PyBytes_FromStringAndSize(m, an+ba, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5+903060+aN+504))) = b7
	if b7 != 0 {
		goto az
	}
	bb = 0
	bc = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		h = bb
		i = bc
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		e2 = bb
		e3 = bc
		goto o
	}
	h = bb
	i = bc
	goto a
au:
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(fv+903060+aK+160))) = aM
	b3 = a8 + bZ
	b4 = a9 + 1
	if b4 != 76 {
		a8 = b3
		aK = aK + 4
		a9 = b4
		goto at
	}
	goto ax
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bd = 160
aB:
	cd = 0
	ce = 1
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx+903060+bd)))
	fz = m.Env.PyObject_Hash(m, fy)
	a = m.M
	if fz == -1 {
		h = cd
		i = ce
		goto a
	}
	cf = bd + 4
	if cf != 504 {
		bd = cf
		goto aB
	}
	fA = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[85]))) = cg
	if cg == 0 {
		h = cd
		i = ce
		goto a
	}
	fB = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	ch = 1
	ap = m.Env.PyTuple_Pack(m, ch, c)
	a = m.M
	if ap == 0 {
		goto aC
	}
	ci = m.G1
	cj = Fn3048(m, 0, ci+731808, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[86]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		cm = cj
		goto aD
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[86])))
	cm = fD
aD:
	if cm != 0 {
		goto q
	}
aC:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto q
	}
	h = 1
	i = ch
	goto a
az:
	ca = aN + 4
	if ca != 0 {
		ba = ba + b6
		aN = ca
		goto ay
	}
	goto aA
q:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[87])))
	if fH == 0 {
		goto aF
	}
	be = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[88])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	fL = m.Env.PyObject_SetAttr(m, fI, fJ, fK)
	a = m.M
	if fL < 0 {
		goto d
	}
aF:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto d
	}
	fM = m.G1
	fN = m.Env.PyDict_GetItemString(m, bf, fM+37736)
	a = m.M
	if fN != 0 {
		goto aG
	}
	cn = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[78])))
	fP = m.Env.PyDict_SetItemString(m, bf, cn+37736, fO)
	a = m.M
	if fP < 0 {
		goto d
	}
aG:
	y = m.G1
	bg = m.G23
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93]))) = y + 903520
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94]))) = y + 903496
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95]))) = y + 903468
	fQ = Fn3049(m)
	a = m.M
	if fQ < 0 {
		goto d
	}
	fR = Fn3050(m)
	a = m.M
	if fR < 0 {
		goto d
	}
	fS = Fn3051(m)
	a = m.M
	if fS < 0 {
		goto d
	}
	H = 1
	fT = Fn3052(m)
	a = m.M
	if 0 <= fT {
		goto aH
	}
	h = H
	i = 1
	goto a
d:
	eZ = 1
	h = eZ
	i = eZ
	goto a
aH:
	aa = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fZ
	ab = Fn3053(m, c+48, 6)
	a = m.M
	if ab == 0 {
		h = H
		i = 7
		goto a
	}
	bh = 0
	co = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[79])))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	f2 = m.Env.PyDict_SetItem(m, f0, f1, ab)
	a = m.M
	if bh <= f2 {
		goto aI
	}
	ak = ab
	al = 7
	am = bh
f:
	eQ = 0
	b = ak
	d = al
	e = eQ
	f = am
	g = eQ
b:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aA = d
		aB = f
		aC = g
		goto i
	}
	V = d
	W = e
	X = f
	Y = g
h:
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = V
	aB = X
	aC = Y
i:
	if aC == 0 {
		aD = aA
		aE = aB
		goto j
	}
	J = aA
	K = aB
	L = aC
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aD = J
		aE = K
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aD = J
		aE = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aD = J
	aE = K
j:
	if aE == 0 {
		h = H
		i = aD
		goto a
	}
	aT = aD
	aU = aE
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		h = H
		i = aT
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		h = H
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = H
	i = aT
	goto a
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	cr = m.G1
	jb = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jb
	f3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[104])))
	w = Fn3054(m, f3, c+48, 2)
	a = m.M
	if w == 0 {
		h = H
		i = 10
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[105])))
	aO = 10
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[103])))
	ac = Fn3055(m, w, cu)
	a = m.M
	if ac == 0 {
		ak = w
		al = aO
		am = bh
		goto f
	}
	cv = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[79])))
	f6 = m.Env.PyDict_SetItem(m, f5, cu, ac)
	a = m.M
	if !(cv <= f6) {
		b = w
		d = aO
		e = ac
		f = cv
		g = 0
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = Fn3055(m, w, ct)
	a = m.M
	if ad == 0 {
		T = w
		U = aO
		goto e
	}
	cy = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[79])))
	f9 = m.Env.PyDict_SetItem(m, f8, ct, ad)
	a = m.M
	if cy <= f9 {
		goto aK
	}
	b = w
	d = aO
	e = ad
	f = cy
	g = 0
	goto b
e:
	ak = T
	al = U
	am = 0
	goto f
aK:
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bi = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[106])))
	x = Fn3054(m, gc, c+48, 2)
	a = m.M
	if x == 0 {
		h = H
		i = 12
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[101])))
	aP = 12
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[100])))
	ae = Fn3055(m, x, cF)
	a = m.M
	if ae == 0 {
		T = x
		U = aP
		goto e
	}
	cG = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[79])))
	gf = m.Env.PyDict_SetItem(m, ge, cF, ae)
	a = m.M
	if !(cG <= gf) {
		b = x
		d = aP
		e = ae
		f = cG
		g = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	af = Fn3055(m, x, cE)
	a = m.M
	if af == 0 {
		T = x
		U = aP
		goto e
	}
	cJ = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[79])))
	gi = m.Env.PyDict_SetItem(m, gh, cE, af)
	a = m.M
	if !(cJ <= gi) {
		b = x
		d = aP
		e = af
		f = cJ
		g = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	cO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[108])))
	O = Fn3054(m, gk, c+48, 1)
	a = m.M
	if O == 0 {
		h = 1
		i = 13
		goto a
	}
	cP = 13
	gl = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[107])))
	ag = Fn3055(m, O, cQ)
	a = m.M
	if ag == 0 {
		T = O
		U = cP
		goto e
	}
	cR = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[79])))
	gp = m.Env.PyDict_SetItem(m, gn, cQ, ag)
	a = m.M
	if !(cR <= gp) {
		b = O
		d = cP
		e = ag
		f = cR
		g = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto A
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	cW = 0
	bj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[109])))
	j = Fn3056(m, cW, gq, cX, cX, gr)
	a = m.M
	if j == 0 {
		h = 1
		i = 16
		goto a
	}
	aQ = 17
	aq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	gt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[109])))
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[79])))
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[111])))
	v = Fn3057(m, aq+731648, gs, gt, gu, gv)
	a = m.M
	if v == 0 {
		ak = j
		al = aQ
		am = cW
		goto f
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bk = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[112])))
	cY = m.Env.PyObject_CallObject(m, gy, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = cY
	if cY == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[107])))
	cZ = Fn3058(m, gA)
	a = m.M
	if cZ == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = cZ
	gC = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = gC + 1531
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gE = m.G23
	gF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[113])))
	if gD != gE {
		goto aL
	}
	gG = m.Env.PyDict_SetItem(m, j, c0, v)
	a = m.M
	c1 = gG
aM:
	c2 = 0
	if c2 <= c1 {
		goto aN
	}
	b = j
	d = aQ
	e = v
	f = c2
	g = 0
	goto b
aL:
	gH = m.Env.PyObject_SetItem(m, j, c0, v)
	a = m.M
	c1 = gH
	goto aM
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	c5 = 41
	ar = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79])))
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	z = Fn3057(m, ar+731664, gI, gJ, gK, gL)
	a = m.M
	if z == 0 {
		T = j
		U = c5
		goto e
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bl
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c6 + 1
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = m.G23
	gQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[117])))
	if gO != gP {
		goto aP
	}
	gR = m.Env.PyDict_SetItem(m, j, c7, z)
	a = m.M
	c8 = gR
aQ:
	c9 = 0
	if c9 <= c8 {
		goto aR
	}
	b = j
	d = c5
	e = z
	f = c9
	g = 0
	goto b
aP:
	gS = m.Env.PyObject_SetItem(m, j, c7, z)
	a = m.M
	c8 = gS
	goto aQ
aR:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	dc = 56
	as = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[118])))
	gU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	gV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	gW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[119])))
	A = Fn3057(m, as+731680, gT, gU, gV, gW)
	a = m.M
	if A == 0 {
		T = j
		U = dc
		goto e
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bm
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
aS:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = m.G23
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[120])))
	if gZ != g0 {
		goto aT
	}
	g2 = m.Env.PyDict_SetItem(m, j, de, A)
	a = m.M
	df = g2
aU:
	dg = 0
	if dg <= df {
		goto aV
	}
	b = j
	d = dc
	e = A
	f = dg
	g = 0
	goto b
aT:
	g3 = m.Env.PyObject_SetItem(m, j, de, A)
	a = m.M
	df = g3
	goto aU
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[82])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[96])))
	dk = 16
	g6 = m.G10
	P = Fn3060(m, g6, g5, g4, j)
	a = m.M
	if P == 0 {
		T = j
		U = dk
		goto e
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dl = 0
	dm = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[79])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[96])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, P)
	a = m.M
	if !(dl <= ha) {
		b = j
		d = dk
		e = P
		f = dl
		g = 0
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[96])))
	ah = Fn3058(m, hc)
	a = m.M
	if ah == 0 {
		h = 1
		i = 67
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	bn = 0
	dr = 67
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == bn {
		ak = ah
		al = dr
		am = bn
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
aW:
	p = Fn3061(m, o)
	a = m.M
	if p == 0 {
		b = o
		d = dr
		e = o
		f = bn
		g = 0
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	s = Fn3062(m, p)
	a = m.M
	if s == 0 {
		V = 67
		W = o
		X = 0
		Y = p
		goto h
	}
	aR = 67
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[97])))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[109])))
	l = Fn3056(m, s, p, dy, dy, hd)
	a = m.M
	if l == 0 {
		b = s
		d = aR
		e = o
		f = 0
		g = p
		goto b
	}
	if p == o {
		goto aX
	}
	he = m.G1
	hf = m.Env.PyDict_SetItemString(m, l, he+79663, o)
	a = m.M
	if hf < 0 {
		b = s
		d = aR
		e = o
		f = l
		g = p
		goto b
	}
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	at = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	hh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	hi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79])))
	hj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[122])))
	B = Fn3057(m, at+731696, hg, hh, hi, hj)
	a = m.M
	if B == 0 {
		b = s
		d = 68
		e = 0
		f = l
		g = p
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hl = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bo
	dB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dB + 1
aY:
	hm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hn = m.G23
	ho = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[117])))
	if hm != hn {
		goto aZ
	}
	hp = m.Env.PyDict_SetItem(m, l, dC, B)
	a = m.M
	dD = hp
a0:
	if 0 <= dD {
		goto a1
	}
	b = s
	d = 68
	e = B
	f = l
	g = p
	goto b
aZ:
	hq = m.Env.PyObject_SetItem(m, l, dC, B)
	a = m.M
	dD = hq
	goto a0
a1:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	au = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[124])))
	hs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[109])))
	ht = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[79])))
	hu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[125])))
	C = Fn3057(m, au+731712, hr, hs, ht, hu)
	a = m.M
	if C == 0 {
		b = s
		d = 71
		e = 0
		f = l
		g = p
		goto b
	}
	hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	hw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bp
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dG + 1
a2:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hy = m.G23
	hz = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[120])))
	if hx != hy {
		goto a3
	}
	hA = m.Env.PyDict_SetItem(m, l, dH, C)
	a = m.M
	dI = hA
a4:
	if 0 <= dI {
		goto a5
	}
	b = s
	d = 71
	e = C
	f = l
	g = p
	goto b
a3:
	hB = m.Env.PyObject_SetItem(m, l, dH, C)
	a = m.M
	dI = hB
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[97])))
	Q = Fn3060(m, s, hD, p, l)
	a = m.M
	if Q == 0 {
		b = s
		d = aR
		e = 0
		f = l
		g = p
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[79])))
	hG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[97])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, Q)
	a = m.M
	if hH < 0 {
		b = s
		d = aR
		e = Q
		f = l
		g = p
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	dU = 0
	bq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[109])))
	k = Fn3056(m, dU, hI, dV, dV, hJ)
	a = m.M
	if k == 0 {
		h = 1
		i = 75
		goto a
	}
	av = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[126])))
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[109])))
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[79])))
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[127])))
	I = Fn3057(m, av+731728, hK, hL, hM, hN)
	a = m.M
	if I == 0 {
		J = 77
		K = dU
		L = k
		goto g
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = m.G23
	hR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[113])))
	if hP != hQ {
		goto a6
	}
	hS = m.Env.PyDict_SetItem(m, k, dW, I)
	a = m.M
	dX = hS
a7:
	dY = 0
	if dY <= dX {
		goto a8
	}
	b = I
	d = 77
	e = 0
	f = dY
	g = k
	goto b
a6:
	hT = m.Env.PyObject_SetItem(m, k, dW, I)
	a = m.M
	dX = hT
	goto a7
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	aw = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[128])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[109])))
	hW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	hX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	D = Fn3057(m, aw+731744, hU, hV, hW, hX)
	a = m.M
	if D == 0 {
		J = 95
		K = 0
		L = k
		goto g
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = br
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
a9:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h1 = m.G23
	h2 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[117])))
	if h0 != h1 {
		goto ba
	}
	h3 = m.Env.PyDict_SetItem(m, k, d2, D)
	a = m.M
	d3 = h3
bb:
	d4 = 0
	if d4 <= d3 {
		goto bc
	}
	b = D
	d = 95
	e = 0
	f = d4
	g = k
	goto b
ba:
	h4 = m.Env.PyObject_SetItem(m, k, d2, D)
	a = m.M
	d3 = h4
	goto bb
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ax = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[130])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[109])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[131])))
	E = Fn3057(m, ax+731760, h5, h6, h7, h8)
	a = m.M
	if E == 0 {
		J = 110
		K = 0
		L = k
		goto g
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ia = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bs
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d7 + 1
bd:
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G23
	id = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[132])))
	if ib != ic {
		goto be
	}
	ie = m.Env.PyDict_SetItem(m, k, d8, E)
	a = m.M
	d9 = ie
bf:
	ea = 0
	if ea <= d9 {
		goto bg
	}
	b = E
	d = 110
	e = 0
	f = ea
	g = k
	goto b
be:
	ig = m.Env.PyObject_SetItem(m, k, d8, E)
	a = m.M
	d9 = ig
	goto bf
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ed = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[82])))
	ii = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[98])))
	ij = m.G10
	R = Fn3060(m, ij, ii, ih, k)
	a = m.M
	if R == 0 {
		J = 75
		K = 0
		L = k
		goto g
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ee = 0
	ef = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[79])))
	im = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[98])))
	in = m.Env.PyDict_SetItem(m, il, im, R)
	a = m.M
	if !(ee <= in) {
		b = R
		d = 75
		e = 0
		f = ee
		g = k
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto S
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[98])))
	ai = Fn3058(m, ip)
	a = m.M
	if ai == 0 {
		h = 1
		i = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	q = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if q == 0 {
		J = 122
		K = 0
		L = ai
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = em + 1
bh:
	aS = 122
	r = Fn3061(m, q)
	a = m.M
	if r == 0 {
		en = 0
		b = q
		d = aS
		e = en
		f = en
		g = q
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	t = Fn3062(m, r)
	a = m.M
	if t == 0 {
		ak = q
		al = aS
		am = r
		goto f
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[99])))
	iq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[109])))
	n = Fn3056(m, t, r, er, er, iq)
	a = m.M
	if n == 0 {
		b = q
		d = aS
		e = 0
		f = r
		g = t
		goto b
	}
	if r == q {
		goto bi
	}
	ir = m.G1
	is = m.Env.PyDict_SetItemString(m, n, ir+79663, q)
	a = m.M
	if is < 0 {
		b = q
		d = aS
		e = n
		f = r
		g = t
		goto b
	}
bi:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	ay = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[133])))
	iu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[109])))
	iv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	iw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	F = Fn3057(m, ay+731776, it, iu, iv, iw)
	a = m.M
	if F == 0 {
		V = 123
		W = n
		X = r
		Y = t
		goto h
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	iy = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bt
	eu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu + 1
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iA = m.G23
	iB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[117])))
	if iz != iA {
		goto bk
	}
	iC = m.Env.PyDict_SetItem(m, n, ev, F)
	a = m.M
	ew = iC
bl:
	if 0 <= ew {
		goto bm
	}
	b = F
	d = 123
	e = n
	f = r
	g = t
	goto b
bk:
	iD = m.Env.PyObject_SetItem(m, n, ev, F)
	a = m.M
	ew = iD
	goto bl
bm:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	az = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[135])))
	iF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[109])))
	iG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	iH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[136])))
	G = Fn3057(m, az+731792, iE, iF, iG, iH)
	a = m.M
	if G == 0 {
		V = 126
		W = n
		X = r
		Y = t
		goto h
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = bu
	ez = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ez {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ez + 1
bn:
	iK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iL = m.G23
	iM = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[132])))
	if iK != iL {
		goto bo
	}
	iN = m.Env.PyDict_SetItem(m, n, eA, G)
	a = m.M
	eB = iN
bp:
	if 0 <= eB {
		goto bq
	}
	b = G
	d = 126
	e = n
	f = r
	g = t
	goto b
bo:
	iO = m.Env.PyObject_SetItem(m, n, eA, G)
	a = m.M
	eB = iO
	goto bp
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[99])))
	S = Fn3060(m, t, iQ, r, n)
	a = m.M
	if S == 0 {
		V = 122
		W = n
		X = r
		Y = t
		goto h
	}
	iR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eE = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[79])))
	iT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[99])))
	iU = m.Env.PyDict_SetItem(m, iS, iT, S)
	a = m.M
	if !(0 <= iU) {
		b = S
		d = 122
		e = n
		f = r
		g = t
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto ac
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eN = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[79])))
	iW = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[137])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aj)
	a = m.M
	if !(0 <= iX) {
		aT = 1
		aU = aj
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	if eP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
ah:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto c
	}
	i6 = m.G1
	i7 = m.G3
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+37731)
	a = m.M
	goto c
aj:
	e8 = 0
	goto ak
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, gb, b, gc, bj, bk, bY, gd, ge, J, aR, gf, gg, gh, aS, bZ int32
	var c, K, b0, gi, bl, gj, al, b1, aT, gk, gl, gm, b2, b3, b4, gn int32
	var gp, gq, b5, l, gr, gs, aU, bm, b6, b7, b8, b9, ca, cb, am, cc int32
	var gt, aV, cd, ce, cf, cg, ch, i, ci, gu, gv, gw, cj, bn, gx, ck int32
	var d, cl, aW, cm, gy, gz, gA, cn, gB, L, an, gC, bo, N, gD, co int32
	var bp, cp, bq, cq, gE, br, n, o, gF, cr, gG, aX, gH, j, cs, ct int32
	var gI, gJ, gK, cu, bs, cv, cw, gL, gM, gN, cx, bt, O, gO, cy, gP int32
	var cz, gQ, gR, e, X, cA, cB, C, gS, P, cC, bu, p, cD, gT, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, q, cQ, cR, cS int32
	var cT, cU, gU, bv, gV, ao, cV, cW, gW, gX, gY, cX, r, gZ, cY, g0 int32
	var cZ, g1, g2, h, bw, c0, c1, c2, g3, bx, g4, ap, c3, c4, g5, g6 int32
	var g7, c5, s, g8, c6, g9, c7, ha, hb, t, c8, c9, da, hc, hd, by int32
	var bz, db, dc, dd, de, df, Q, dg, Y, he, R, dh, aq, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, hf, hg, bA, bB, ds, dt, du, dv, Z int32
	var dw, dx, ar, hh, dy, dz, dA, dB, dC, dD, as, hi, bC, aa, hj, hk int32
	var dE, dF, at, hl, dG, hm, hn, bD, ho, hp, hq, hr, dH, bE, dI, dJ int32
	var dK, dL, dM, dN, dO, bF, au, aY, av, aw, ax, ay, az, S, hs, dP int32
	var ht, dQ, hu, hv, u, D, dR, dS, dT, E, hw, T, dU, bG, v, dV int32
	var dW, hx, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, g, bH int32
	var k, d9, ea, hy, eb, hz, hA, ec, hB, hC, hD, hE, aZ, a0, ed, ee int32
	var bI, ef, a1, eg, eh, bJ, ei, ej, aA, aB, aC, ek, el, em, en, eo int32
	var ep, eq, a2, a3, er, es, a4, et, eu, ev, ew, ex, ey, F, G, aD int32
	var ab, ac, ad, U, ae, af, ag, a5, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, a6, eM, eN, eO, eP, eQ, a7, eR, eS, eT, eU int32
	var hF, V, H, hG, eV, hH, hI, hJ, hK, hL, bK, eW, bL, eX, hM, eY int32
	var bM, eZ, hN, hO, bN, e0, ah, e1, hP, hQ, e2, e3, e4, W, hR, hS int32
	var aE, e5, e6, e7, hT, hU, aF, e8, e9, aG, fa, fb, w, aH, a8, fc int32
	var fd, fe, x, ff, hV, fg, fh, fi, bO, fj, aI, fk, bP, fl, aJ, aK int32
	var fm, fn, fo, fp, a9, fq, fr, fs, ft, fu, fv, ai, ba, bb, hW, hX int32
	var bc, fw, fx, fy, fz, fA, fB, bQ, I, fC, bd, fD, fE, fF, fG, fH int32
	var fI, aL, hY, hZ, aj, h0, fJ, fK, fL, fM, bR, h1, h2, ak, fN, fO int32
	var bS, h3, be, fP, fQ, h4, bT, bU, bV, bW, y, z, A, B, bf, fR int32
	var fS, fT, fU, fV, fW, bg, fX, fY, bh, fZ, f0, f1, aM, aN, aO, aP int32
	var f2, f3, f4, f5, f6, f7, bi, f8, f9, ga, aQ int32
	var h5 int64
	_, _, _, _ = gh, gm, gA, hX
	bX = 0
	gb = m.G0
	b = gb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	gc = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(gc)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == bX {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 60577
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 99017
	gk = m.G26
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aT+98397, b+16)
	a = m.M
e:
	ga = m.G1
	Fn3282(m, ga+60565, 315, ga+1950)
	a = m.M
	aQ = 0
i:
	m.G0 = b + 112
	return aQ
Z:
	if aM == 0 {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f2 {
		goto o
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f3
	if f3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	if aN == 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if aO == 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f6 {
		goto q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f7
	if f7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aQ = aP
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f8 {
		aQ = aP
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f9
	if f9 != 0 {
		aQ = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aQ = aP
	goto i
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bh == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
s:
	f1 = m.G1
	Fn3282(m, f1+60565, fW, f1+1950)
	a = m.M
	aM = fT
	aN = fU
	aO = fV
	aP = 0
	goto Z
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
t:
	fT = A
	fU = y
	fV = z
	fW = B
	goto aa
ab:
	bW = 0
	y = bW
	z = bW
	A = bW
	B = 316
	goto a
u:
	gr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gs = m.G32
	if gr == gs {
		goto aQ
	}
	ca = b + 84
	cb = 0
	am = l
	cc = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	gt = Fn3280(m, am, ca, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gt
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i != 0 {
		goto aS
	}
	bT = cf
	bU = 0
	bV = 316
ad:
	fT = bT
	fU = bU
	fV = 0
	fW = bV
	goto aa
aT:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aU
	}
	gn = m.G8
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, b4, gp)
	a = m.M
	if gq == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b5 = Fn3285(m, bl)
	a = m.M
	if b5 == 0 {
		goto ab
	}
	l = b5
	goto u
aV:
	if J == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
w:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	b0 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[139])))
	bl = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	gj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bl, gj)
	a = m.M
	if al == K {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b1 {
		l = al
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b1 + 1
	l = al
	goto u
X:
	if l2 != 1 {
		goto aP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	c = aS
	goto w
Y:
	gd = m.G1
	ge = Fn3370(m, l3, l1+l2<<2, b+80, b+76, l2, bj, gd+60577)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ge < 0 {
		goto aV
	}
	if l2 != 0 {
		c = J
		goto w
	}
	if J != 0 {
		c = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 60577
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 99017
	gf = m.G26
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aR+98397, b+48)
	a = m.M
	goto e
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto Y
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6 + 1
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = b + 80
	cb = aU
	am = bm
	cc = 2
	goto aR
aS:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	gu = m.G5
	if i != gu {
		goto a0
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G15
	if gv != gw {
		goto a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aL = c
a3:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[141])))
	aj = m.Env.PyUnicode_Format(m, hZ, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	h0 = m.G5
	fJ = 318
	if aj != 0 {
		goto a4
	}
	fK = 0
	y = fK
	z = fK
	A = h0
	B = fJ
	goto a
a0:
	d = m.Env.PySequence_List(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto a5
	}
	bT = i
	bU = ci
	bV = 319
	goto ad
a1:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	gx = m.G5
	if bn != 0 {
		aL = bn
		goto a3
	}
	ck = 0
	y = ck
	z = ck
	A = gx
	B = 318
	goto a
a5:
	cl = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(cl < aW) {
		*(*int32)(unsafe.Add(a, uint32(b))) = aW
		cm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 26280
		gy = m.G39
		gz = *(*int32)(unsafe.Add(a, uint32(gy)))
		gA = m.Env.PyErr_Format(m, gz, cm+49410, b)
		a = m.M
		y = 0
		z = cl
		A = i
		B = 319
		goto a
	}
	cn = b + 84
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(gB+aW<<2+-4)))
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bo = gC
a6:
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	if N == 0 {
		goto a7
	}
	gD = m.G5
	if N != gD {
		goto a8
	}
a7:
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if co != 0 {
		bo = co
		goto a6
	}
	bp = 0
	br = bp
	n = bp
	o = bp
a9:
	gF = m.G5
	cr = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[139])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[142])))
	gH = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gG, aX, gH)
	a = m.M
	if L != gF {
		goto ba
	}
	if j == 0 {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cs + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	S = j
bd:
	hs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[142])))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dQ == 0 {
		goto be
	}
	hu = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, S, dP)
	a = m.M
	u = hu
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = 322
	if u != 0 {
		goto bg
	}
	dR = D
bh:
	F = 0
	G = dR
b:
	aD = 0
	ab = aD
	ac = aD
	ad = F
	U = G
	ae = aD
	af = aD
	ag = aD
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ez {
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eA
	if eA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	if ab == eB {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto B
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eK {
		goto C
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eL
	if eL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ae == eO {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a7 == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
F:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(an)+88))
	hF = m.G35
	if eU == eT {
		I = U
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	H = *(*int32)(unsafe.Add(a, uint32(hF)))
	if V == H {
		goto G
	}
	hG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if eV&67108864 == 0 {
		goto bi
	}
	hH = Fn3371(m, V, H)
	a = m.M
	bN = hH
ag:
	if bN == 0 {
		I = U
		goto j
	}
G:
	e0 = m.G1
	Fn3282(m, e0+60565, U, e0+1950)
	a = m.M
	Fn3380(m, an, b+104, b+100, b+108)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e1 + 1
bj:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = m.G15
	if hP != hQ {
		goto bk
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		W = c
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
	W = c
ah:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[141])))
	aE = m.Env.PyUnicode_Format(m, hS, W)
	a = m.M
	if aE != 0 {
		goto bl
	}
	w = W
f:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	if w == a8 {
		goto H
	}
	fc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fc {
		goto H
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fd
	if fd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	if x == ff {
		goto bm
	}
	hV = m.G5
	if x != hV {
		goto bn
	}
bm:
	fg = 0
	if x == fg {
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto I
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	fl = 0
	aJ = fl
	aK = fl
	fm = fg
bo:
	Fn3380(m, aH, b+96, b+92, b+88)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fm
	if a9 == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bb == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if hW == ai {
		goto aj
	}
	hX = m.Env.PyException_SetTraceback(m, bb, ai)
	a = m.M
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bb
	if bc == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if ba == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	if ai == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	I = 326
j:
	fC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = br
	if bd == 0 {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fE
	if fE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	if n == 0 {
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto Q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fG
	if fG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if o == 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fH {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fI
	if fI != 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	y = d
	z = L
	A = i
	B = I
	goto a
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cp + 1
bp:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cq + 1
bq:
	gE = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	br = N
	n = bq
	o = gE
	goto a9
k:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = er
	es = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = br
	if a4 == er {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	if n == 0 {
		goto S
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		goto S
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	if ew != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	aM = i
	aN = d
	aO = L
	aP = a3
	goto Z
ak:
	eq = 0
	ab = eq
	ac = el
	ad = em
	U = en
	ae = eo
	af = ep
	ag = eq
	goto af
g:
	ek = 0
	el = ek
	em = aA
	en = aB
	eo = aC
	ep = ek
	goto ak
al:
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = b + 100
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		a2 = bJ
		a3 = a1
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		a2 = bJ
		a3 = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a2 = bJ
	a3 = a1
	goto k
br:
	ee = 0
	bI = m.Env.PyObject_Call(m, u, k, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI != 0 {
		a1 = bI
		goto al
	}
	ef = 0
	el = ef
	em = ef
	en = D
	eo = k
	ep = ee
	goto ak
l:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	aA = ed
	aB = aZ
	aC = a0
	goto g
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < E {
		goto bs
	}
	hw = m.Env.PyList_New(m, int32(0))
	a = m.M
	g = hw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	bH = 0
	if g == bH {
		F = bH
		G = D
		goto b
	}
	k = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if k == 0 {
		F = bH
		G = D
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hy)+64))
	if eb == 0 {
		goto br
	}
	hz = m.G1
	hA = m.Env.Py_EnterRecursiveCall(m, hz+12836)
	a = m.M
	if hA != 0 {
		aZ = D
		a0 = k
		goto l
	}
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, u, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ec != 0 {
		a1 = ec
		goto al
	}
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		aZ = D
		a0 = k
		goto l
	}
	hC = m.G1
	hD = m.G28
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetString(m, hE, hC+47128)
	a = m.M
	aZ = D
	a0 = k
	goto l
ba:
	if j == 0 {
		goto bt
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	O = j
bv:
	gO = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[142])))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cz == 0 {
		goto bw
	}
	gQ = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, O, cy)
	a = m.M
	e = gQ
bx:
	X = 323
	if e == 0 {
		dR = X
		goto bh
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < C {
		goto by
	}
	gS = m.Env.PyList_New(m, int32(0))
	a = m.M
	f = gS
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	q = 0
	if f == q {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cQ = m.Env.PySequence_Tuple(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	if cQ == 0 {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	if cT == 0 {
		au = q
		goto h
	}
	cU = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[139])))
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[142])))
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bv, gV)
	a = m.M
	if ao == 0 {
		goto bz
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		r = ao
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV + 1
	r = ao
ar:
	gZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[143])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cZ == 0 {
		goto bA
	}
	g1 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, r, cY)
	a = m.M
	h = g1
bB:
	if h != 0 {
		goto bC
	}
	bw = 0
	av = r
	aw = bw
	ax = q
	ay = bw
	az = bw
m:
	ab = av
	ac = aw
	ad = ax
	U = 324
	ae = e
	af = ay
	ag = az
	goto af
bb:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gI = m.G8
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, ct, gJ)
	a = m.M
	if gK != 0 {
		goto bD
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	F = cu
	G = 322
	goto b
as:
	bs = Fn3285(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if bs != 0 {
		S = bs
		goto bd
	}
	F = 0
	G = 322
	goto b
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto at
	}
	gL = m.G8
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cw, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	F = cx
	G = 323
	goto b
at:
	bt = Fn3285(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	if bt != 0 {
		O = bt
		goto bv
	}
	F = 0
	G = 323
	goto b
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bw:
	gR = m.Env.PyObject_GetAttr(m, O, cy)
	a = m.M
	e = gR
	goto bx
by:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = 6
	if C < cC {
		goto bF
	}
	bu = cC
bG:
	p = m.Env.PyList_New(m, bu)
	a = m.M
	if p == 0 {
		aZ = X
		a0 = e
		goto l
	}
	cD = bu << 2
	if cD == 0 {
		goto bH
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, gT, P, cD)
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF + 1
bI:
	if C == 1 {
		f = p
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH + 1
bJ:
	if C == 2 {
		f = p
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ + 1
bK:
	if C == 3 {
		f = p
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL + 1
bL:
	if C == 4 {
		f = p
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN + 1
bM:
	if C == 5 {
		f = p
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP + 1
	f = p
	goto d
bF:
	bu = C
	goto bG
h:
	aY = 0
	av = aY
	aw = aY
	ax = au
	ay = aY
	az = aY
	goto m
bz:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	gW = m.G8
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cW, gX)
	a = m.M
	if gY == 0 {
		au = q
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cX = Fn3285(m, bv)
	a = m.M
	if cX == 0 {
		au = q
		goto h
	}
	r = cX
	goto ar
bA:
	g2 = m.Env.PyObject_GetAttr(m, r, cY)
	a = m.M
	h = g2
	goto bB
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	c2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[139])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[142])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ap == 0 {
		goto bO
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		s = ap
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3 + 1
	s = ap
av:
	g8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[144])))
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c7 == 0 {
		goto bP
	}
	ha = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, s, c6)
	a = m.M
	t = ha
bQ:
	if t != 0 {
		goto bR
	}
	c8 = 0
	av = c8
	aw = s
	ax = q
	ay = c8
	az = h
	goto m
aw:
	bF = 0
	av = bF
	aw = bF
	ax = q
	ay = bF
	az = h
	goto m
bO:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bS
	}
	g5 = m.G8
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, c4, g6)
	a = m.M
	if g7 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c5 = Fn3285(m, bx)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	s = c5
	goto av
bP:
	hb = m.Env.PyObject_GetAttr(m, s, c6)
	a = m.M
	t = hb
	goto bQ
bR:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto ax
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hd = m.G32
	if hc == hd {
		goto bT
	}
	df = -2147483648
	Q = 0
	dg = cn
	Y = t
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	he = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[145])))
	if R == 0 {
		dp = Q
		dq = Y
		goto bV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dh + 1
bW:
	aq = m.Env.PyObject_Vectorcall(m, Y, dg, df, R)
	a = m.M
	if Q == 0 {
		goto U
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto az
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if aq != 0 {
		goto bX
	}
	do = 0
	dp = do
	dq = do
bV:
	dr = 0
	av = dr
	aw = dr
	ax = dp
	ay = dq
	az = h
	goto m
bT:
	by = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < db {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = db + 1
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
bZ:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aA
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	df = 1
	Q = bz
	dg = b + 80
	Y = by
	goto bU
bX:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hg = m.G32
	if hf == hg {
		goto b0
	}
	Z = 0
	dw = -2147483647
	dx = cn
	ar = h
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	hh = Fn3280(m, ar, dx, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hh
	if Z == 0 {
		goto V
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto aC
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		goto b2
	}
	au = 0
	goto h
b0:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ds {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ds + 1
b3:
	dt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dt {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dt + 1
b4:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	Z = bB
	dw = 2
	dx = b + 80
	ar = bA
	goto b1
b2:
	hi = m.G1
	bC = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[146])))
	hk = m.Env.PyDict_SetItem(m, aa, hj, as)
	a = m.M
	if hk < bC {
		au = bC
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto aE
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hl)+64))
	if dG == 0 {
		goto b5
	}
	hm = m.G1
	hn = m.Env.Py_EnterRecursiveCall(m, hm+12836)
	a = m.M
	if hn != 0 {
		goto W
	}
	bD = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, e, at, aa)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	dI = bD
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto aG
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aH
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a2 = b + 104
	a3 = dI
	goto k
b5:
	bE = m.Env.PyObject_Call(m, e, at, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	if bE == 0 {
		aA = bC
		aB = X
		aC = e
		goto g
	}
	dI = bE
	goto b7
W:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	aA = dH
	aB = X
	aC = e
	goto g
b6:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto W
	}
	hp = m.G1
	hq = m.G28
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.Env.PyErr_SetString(m, hr, hp+47128)
	a = m.M
	goto W
be:
	hv = m.Env.PyObject_GetAttr(m, S, dP)
	a = m.M
	u = hv
	goto bf
bs:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = 6
	if E < dU {
		goto b8
	}
	bG = dU
b9:
	v = m.Env.PyList_New(m, bG)
	a = m.M
	if v == 0 {
		dV = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
		F = dV
		G = D
		goto b
	}
	dW = bG << 2
	if dW == 0 {
		goto ca
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, hx, T, dW)
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY + 1
cb:
	if E == 1 {
		g = v
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + 1
cc:
	if E == 2 {
		g = v
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 + 1
cd:
	if E == 3 {
		g = v
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4 + 1
ce:
	if E == 4 {
		g = v
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + 1
cf:
	if E == 5 {
		g = v
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < d8 {
		g = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8 + 1
	g = v
	goto c
b8:
	bG = E
	goto b9
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	if -1 < hJ {
		goto n
	}
	if -1 < eV {
		goto n
	}
	hK = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hK&1073741824 == 0 {
		goto n
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if hL&64 == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if bK == 0 {
		goto cg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if eW < 1 {
		I = U
		goto j
	}
	bL = bK + 16
	eX = eW
ch:
	hM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hM == H {
		goto G
	}
	eY = eX + -1
	if eY == 0 {
		I = U
		goto j
	}
	bL = bL + 4
	eX = eY
	goto ch
n:
	hO = m.Env.PyErr_GivenExceptionMatches(m, V, H)
	a = m.M
	bN = hO
	goto ag
cg:
	bM = V
ci:
	if bM == 0 {
		goto cj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if eZ != H {
		bM = eZ
		goto ci
	}
	goto G
cj:
	hN = m.G30
	bN = base.B2i32(H == hN)
	goto ag
bk:
	e3 = 0
	e4 = m.Env.PyObject_Str(m, c)
	a = m.M
	if e4 == e3 {
		w = e3
		goto f
	}
	W = e4
	goto ah
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	hT = m.G39
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	aF = Fn3280(m, hU, b+84, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	if aF == 0 {
		w = e7
		goto f
	}
	aG = 0
	Fn3315(m, aF, aG, aG, ah)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fa {
		w = aG
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fb
	if fb != 0 {
		w = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aG
	goto f
bn:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fj {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fj + 1
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto cl
	}
	bP = 0
aK:
	aJ = bP
	aK = bO
	fm = x
	goto bo
cl:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fk {
		bP = aI
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk + 1
	bP = aI
	goto aK
a4:
	fL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	h1 = m.G39
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ak = Fn3280(m, h2, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	fN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	h3 = m.G5
	if ak == bS {
		y = bS
		z = bR
		A = h3
		B = fJ
		goto a
	}
	be = 0
	Fn3315(m, ak, be, be, be)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h4 = m.G5
	bT = h4
	bU = be
	bV = 318
	goto ad
}
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, fv, b, c, fw, fx, by, fy, fz, fA, fB, a2, y, fC, bz, U int32
	var bA, aj, bB, fD, bC, a3, a4, fE, p, bD, fF, fG, fH, bE, l, bF int32
	var fI, fJ, fK, F, bG, fL, fM, fN, fO, fP, fQ, bH, bI, fR, fS, ak int32
	var fT, bJ, fU, bK, fV, fW, G, fX, fY, fZ, bL, bM, f0, f1, al, f2 int32
	var bN, f3, bO, f4, f5, H, f6, f7, bP, f8, f9, P, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, a5, b0, b1, am, b2, b3, b4, ga, gb, V int32
	var b5, b6, an, b7, b8, ao, b9, ca, a6, gc, gd, ge, gf, cb, cc, cd int32
	var ce, cf, ap, cg, ch, ci, cj, gg, aq, I, z, gh, ck, gi, gj, gk int32
	var gl, gm, a7, cl, cm, a8, gn, cn, a9, co, gp, gq, ba, cp, bb, cq int32
	var gr, J, cr, gs, gt, gu, cs, ar, gv, gw, q, ct, cu, W, gx, gy int32
	var gz, gA, cv, cw, cx, cy, gB, K, cz, gC, gD, gE, cA, cB, gF, gG int32
	var r, cC, cD, gH, gI, gJ, gK, cE, cF, cG, cH, cI, gL, cJ, gM, bc int32
	var gN, cK, gO, gP, f, L, bd, gQ, cL, cM, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, as, g2, be, at, cN, d, N, bf, g3, cO, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, X, e, cP, cQ, cR int32
	var Y, hg, hh, bg, cS, cT, cU, cV, cW, cX, bh, hi, n, O, cY, cZ int32
	var hj, au, av, bi, s, bj, c0, hk, c1, c2, bk, hl, Z, bl, c3, hm int32
	var c4, c5, hn, c6, aw, ax, bm, c7, ho, c8, c9, hp, da, hq, hr, hs int32
	var db, dc, dd, de, df, dg, dh, ay, di, dj, bn, dk, g, o, h, Q int32
	var az, dl, dm, dn, do, dp, t, bo, ht, dq, dr, bp, ds, aa, dt, bq int32
	var du, ab, ac, dv, br, dw, dx, dy, dz, aA, dA, dB, dC, dD, dE, dF int32
	var R, aB, aC, hu, hv, aD, dG, dH, dI, dJ, dK, dL, bs, ad, A, dM int32
	var aE, hw, aF, aG, dN, dO, dP, dQ, dR, dS, i, aH, aI, dT, dU, dV int32
	var aJ, dW, dX, dY, aK, dZ, d0, d1, u, bt, hx, d2, d3, d4, bu, d5 int32
	var ae, d6, bv, d7, v, bw, w, hy, hz, B, d8, d9, hA, hB, af, ea int32
	var eb, ec, ed, hC, hD, C, ee, ef, hE, hF, ag, eg, eh, ei, ej, ek int32
	var aL, el, em, en, eo, ep, eq, er, S, aM, aN, hG, hH, aO, es, et int32
	var eu, ev, ew, ex, ey, ez, hI, hJ, hK, hL, T, eA, aP, eB, eC, eD int32
	var eE, eF, eG, aQ, eH, eI, aR, eJ, eK, aS, eL, eM, bx, eN, eO, eP int32
	var aT, eQ, eR, eS, aU, eT, eU, eV, aV, eW, eX, eY, aW, hM, eZ, aX int32
	var aY, e0, e1, e2, e3, e4, e5, e6, hN, D, e7, hO, hP, hQ, e8, e9 int32
	var hR, hS, ah, fa, fb, fc, fd, hT, E, fe, hU, hV, hW, ff, fg, hX int32
	var hY, ai, fh, fi, fj, fk, fl, fm, hZ, j, k, aZ, fn, fo, a0, fp int32
	var fq, a1, fr, fs, h0, ft, h1, fu int32
	_, _, _, _, _, _, _, _, _ = fH, gf, gu, gE, hv, hH, hL, hQ, hW
	x = 0
	fv = m.G0
	b = fv - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fw {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		fu = x
	}
aV:
	m.G0 = b + 176
	return fu
af:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fu = h1
	goto aV
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7282(m, l0)
	a = m.M
	goto af
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fr {
		goto n
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fs
	if fs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if h0 == 0 {
		goto g
	}
	ft = m.G1
	Fn7449(m)
	a = m.M
	Fn7271(m, ft+45269, k, ft+1091)
	a = m.M
	goto g
d:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(hN)+24))
	if D != 0 {
		goto aW
	}
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e7 + 4722
	hO = m.G9
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, e7+59457, b+32)
	a = m.M
	j = l1
	k = 212
	goto a
ag:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	goto d
e:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == cf {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = m.G8
	aq = 207
	if cj == ci {
		ad = l1
		A = aq
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	z = *(*int32)(unsafe.Add(a, uint32(gg)))
	if I == z {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if ck&67108864 == 0 {
		goto aX
	}
	gi = Fn7433(m, I, z)
	a = m.M
	ba = gi
ah:
	if ba == 0 {
		ad = l1
		A = aq
		goto h
	}
p:
	cp = m.G1
	Fn7271(m, cp+45237, 207, cp+1091)
	a = m.M
	Fn7434(m, l1, b+156, b+148, b+152)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	if J != 0 {
		goto aZ
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr + 4903
	gs = m.G9
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, cr+59457, b+16)
	a = m.M
	bn = 209
ai:
	dk = 0
	g = dk
	o = bn
	h = dk
b:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	if h == az {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto r
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	t = *(*int32)(unsafe.Add(a, uint32(dp)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(dp))) = bo
	if t == bo {
		goto a0
	}
	ht = m.G5
	if t != ht {
		goto a1
	}
a0:
	if t == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	du = 0
	ab = du
	ac = du
	dv = bo
a2:
	Fn7434(m, Q, b+144, b+140, b+136)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aj:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dv
	if aA == dy {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ac == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto v
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aC == 0 {
		goto ak
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if hu == R {
		goto ak
	}
	hv = m.Env.PyException_SetTraceback(m, aC, R)
	a = m.M
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = aC
	if aD == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aB == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	ad = Q
	A = o
h:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dM)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(dM))) = hw
	aF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto A
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aI == aH {
		goto C
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU
	if dU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == dV {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dW {
		goto D
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dX
	if dX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dY
	aK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aK == dY {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	u = *(*int32)(unsafe.Add(a, uint32(d1)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(d1))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	if u == bt {
		goto a3
	}
	hx = m.G5
	if u != hx {
		goto a4
	}
a3:
	d2 = 0
	if u == d2 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	d7 = 0
	v = d7
	bw = d2
	w = d7
a5:
	Fn7434(m, i, b+160, b+164, b+168)
	a = m.M
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(hz)+24))
	if B != 0 {
		goto a6
	}
	ey = hy + 4722
	ez = 212
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hI = m.G1
	hJ = m.G9
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, hI+59457, b)
	a = m.M
	T = ez
al:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bw
	if aP == 0 {
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto G
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aQ == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aS == 0 {
		j = i
		k = T
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eL {
		j = i
		k = T
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eM
	if eM != 0 {
		j = i
		k = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	j = i
	k = T
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if l == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	gc = m.G1
	gd = m.G9
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+59457, b+96)
	a = m.M
	goto c
an:
	if V == 0 {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	if ca != 0 {
		goto d
	}
	e6 = ao
	goto ag
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto e
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ga
	if l2 != 0 {
		V = b4
		goto an
	}
	goto O
aT:
	fx = m.G5
	if l2 == fx {
		goto a8
	}
	by = 204
	if l2 == 0 {
		j = l1
		k = by
		goto a
	}
	fy = m.G1
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+60006)
	a = m.M
	j = l1
	k = by
	goto a
a8:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = fB
a9:
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	if y == 0 {
		goto ba
	}
	fC = m.G5
	if y != fC {
		goto bb
	}
ba:
	bz = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bz != 0 {
		a2 = bz
		goto a9
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	bC = U
	a3 = U
	a4 = U
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(fE)+28))
	if p != 0 {
		goto bd
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD + 52513
	fF = m.G9
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, bD+59457, b+80)
	a = m.M
	goto O
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bA + 1
be:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
bf:
	fD = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	bC = y
	a3 = aj
	a4 = fD
	goto bc
bd:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
bg:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	if l == 0 {
		goto c
	}
	bF = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[147])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[148])))
	fK = m.Env.PyDict_SetItem(m, l, fI, fJ)
	a = m.M
	if fK < 0 {
		goto c
	}
	F = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	if F == 0 {
		goto c
	}
	bG = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[149])))
	fM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[150])))
	fN = m.Env.PyDict_SetItem(m, F, fL, fM)
	a = m.M
	if fN < 0 {
		goto c
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[151])))
	fQ = m.Env.PyDict_SetItem(m, l, fP, F)
	a = m.M
	if fQ < 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto ao
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(fS)+28))
	if ak == 0 {
		a6 = fR + 52513
		goto L
	}
	fT = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[152])))
	fU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if bK == 0 {
		goto bh
	}
	fV = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ak, bJ)
	a = m.M
	G = fV
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	if G == 0 {
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[152])))
	fZ = m.Env.PyDict_SetItem(m, l, fY, G)
	a = m.M
	if fZ < 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		goto ap
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	if al != 0 {
		goto bj
	}
	a6 = f0 + 4903
	goto L
bh:
	fW = m.Env.PyObject_GetAttr(m, ak, bJ)
	a = m.M
	G = fW
	goto bi
bj:
	f2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[153])))
	f3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bO == 0 {
		goto bk
	}
	f4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, al, bN)
	a = m.M
	H = f4
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		goto c
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f7)+32))
	if bP != 0 {
		goto bm
	}
	a6 = f6 + 66751
	goto L
bk:
	f5 = m.Env.PyObject_GetAttr(m, al, bN)
	a = m.M
	H = f5
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	P = m.Env.PyObject_VectorcallMethod(m, f9, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto aq
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto ar
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto as
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	if P == bW {
		goto O
	}
	bX = Fn7448(m, l0, P, b+172)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto at
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bX == 1 {
		goto bn
	}
	if bX != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto au
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = b1
	if b1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	V = a3
	goto an
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto af
f:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
av:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eP
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aT == eP {
		goto Q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto Q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eR
	if eR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	aU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aU == eS {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aV == eV {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eY)))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(eY))) = hM
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eZ
	aX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aW == eZ {
		goto T
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
T:
	if aY == 0 {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	if aX == 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e4 {
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e5
	if e5 != 0 {
		goto d
	}
	e6 = aX
	goto ag
aX:
	gj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto i
	}
	if -1 < ck {
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gl&1073741824 == 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if gm&64 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if a7 == 0 {
		goto bo
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cl < 1 {
		ad = l1
		A = aq
		goto h
	}
	cm = cl
	a8 = a7 + 16
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gn == z {
		goto p
	}
	cn = cm + -1
	if cn == 0 {
		ad = l1
		A = aq
		goto h
	}
	cm = cn
	a8 = a8 + 4
	goto bp
i:
	gq = m.Env.PyErr_GivenExceptionMatches(m, I, z)
	a = m.M
	ba = gq
	goto ah
bo:
	a9 = I
bq:
	if a9 == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if co != z {
		a9 = co
		goto bq
	}
	goto p
br:
	gp = m.G30
	ba = base.B2i32(z == gp)
	goto ah
aZ:
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bs:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	q = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), ar)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto aw
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	W = 209
	if q == 0 {
		g = 0
		o = W
		h = ar
		goto b
	}
	gx = m.G33
	if q == gx {
		goto ax
	}
	gy = m.G34
	if q == gy {
		goto ax
	}
	gz = m.G5
	if q != gz {
		goto bt
	}
ax:
	gA = m.G33
	cw = base.B2i32(q == gA)
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto ay
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	if cw == 0 {
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(gB)+24))
	if K != 0 {
		goto bv
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz + 4722
	gC = m.G9
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, cz+59457, b+64)
	a = m.M
	g = 0
	o = W
	h = ar
	goto b
bt:
	cv = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cv {
		cw = cv
		goto bu
	}
	g = q
	o = W
	h = 0
	goto b
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cA + 1
bw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	r = m.Env.PyObject_VectorcallMethod(m, gG, b+112, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		goto az
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	if cD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	if r == 0 {
		bn = W
		goto ai
	}
	gH = m.G33
	if r == gH {
		goto aA
	}
	gI = m.G34
	if r == gI {
		goto aA
	}
	gJ = m.G5
	if r != gJ {
		goto bx
	}
aA:
	gK = m.G33
	cG = base.B2i32(r == gK)
by:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto aB
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	if cG != 0 {
		goto f
	}
	gL = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[157])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cK == 0 {
		goto bz
	}
	gO = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, bc, cJ)
	a = m.M
	f = gO
bA:
	L = 210
	if f == 0 {
		bn = L
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gQ = m.G15
	if bd != gQ {
		goto bB
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if cL <= 1073741823 {
		goto bC
	}
	d = f
V:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g3 = m.G15
	if bf != g3 {
		goto bD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		e = N
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cO + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = g4
W:
	if X != 0 {
		e = X
		goto aC
	}
	g = 0
	o = L
	h = d
	goto b
bx:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cF < cE {
		g = r
		o = W
		h = cE
		goto b
	}
	cG = cF
	goto by
bz:
	gP = m.Env.PyObject_GetAttr(m, bc, cJ)
	a = m.M
	f = gP
	goto bA
aD:
	if 1073741823 < be {
		d = at
		goto V
	}
	cN = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		d = at
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = at
	goto V
bB:
	gR = m.G11
	if bd != gR {
		goto bE
	}
	gS = m.G11
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+44))
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	as = gU
aE:
	if as != 0 {
		goto bF
	}
	g = f
	o = L
	h = 0
	goto b
bC:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	be = cM
	at = f
	goto aD
bE:
	gV = m.G12
	if bd == gV {
		gW = m.G12
		gX = *(*int32)(unsafe.Add(a, uint32(gW)+44))
		gY = m.T0[gX].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		as = gY
		goto aE
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[158])))
	g1 = m.Env.PyObject_Format(m, f, g0)
	a = m.M
	as = g1
	goto aE
bF:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)))
	be = g2
	at = as
	goto aD
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[159])))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = 2
	cS = hg + hh + bg
	cT = 25
	cU = 31
	cV = 7
	cW = cQ<<(uint(cT)%32)>>(uint(cU)%32) + int32(uint32(cQ)>>(uint(bg)%32))&cV | (cP<<(uint(cT)%32)>>(uint(cU)%32) + int32(uint32(cP)>>(uint(bg)%32))&cV)
	cX = 4
	if cW < cX {
		goto bG
	}
	bh = cX
bH:
	hi = *(*int32)(unsafe.Add(a, uint32(cR+391552+bh<<2)))
	n = m.Env.PyUnicode_New(m, cS, hi)
	a = m.M
	if n == 0 {
		g = e
		o = L
		h = d
		goto b
	}
	O = bh >> 1
	cY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cY&32 == 0 {
		goto bI
	}
	if cY&64 != 0 {
		goto bJ
	}
	cZ = 28
bK:
	au = n + cZ
bL:
	av = int32(base.Ui32(int32(2147483647)) >> (uint(O) % 32))
	if av < cS {
		goto j
	}
	bi = int32(1) << (uint(O) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto X
	}
	if av < s {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bj&32 == 0 {
		goto bM
	}
	if bj&64 != 0 {
		goto bN
	}
	c0 = 28
bO:
	c1 = d + c0
bP:
	if int32(uint32(bj)>>2)&7 != bi {
		goto bQ
	}
	c2 = s << (uint(O) % 32)
	if c2 == 0 {
		goto X
	}
	base.MemoryCopy(m, au, c1, c2)
X:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == 0 {
		aw = s
		goto aF
	}
	if av-Z < s {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bl&32 == 0 {
		goto bR
	}
	if bl&64 != 0 {
		goto bS
	}
	c3 = 28
bT:
	c4 = Y + c3
bU:
	if int32(uint32(bl)>>2)&7 == bi {
		goto bV
	}
	c5 = 0
	hn = m.Env.PyUnicode_CopyCharacters(m, n, s, Y, c5, Z)
	a = m.M
	if c5 <= hn {
		goto Y
	}
Z:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		g = e
		o = L
		h = d
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		g = e
		o = L
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	o = L
	h = d
	goto b
bD:
	g5 = m.G11
	if bf == g5 {
		g6 = m.G11
		g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
		g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		X = g8
		goto W
	}
	g9 = m.G12
	if bf == g9 {
		ha = m.G12
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		X = hc
		goto W
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[158])))
	hf = m.Env.PyObject_Format(m, N, he)
	a = m.M
	X = hf
	goto W
bG:
	bh = cW
	goto bH
bI:
	hj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = hj
	goto bL
bJ:
	cZ = 20
	goto bK
k:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto aG
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto aH
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = n
	if ay == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < di {
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dj
	if dj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
j:
	hq = m.G1
	hr = m.G35
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+51833)
	a = m.M
	goto Z
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = hk
	goto bP
bN:
	c0 = 20
	goto bO
bQ:
	bk = 0
	hl = m.Env.PyUnicode_CopyCharacters(m, n, bk, d, bk, s)
	a = m.M
	if hl < bk {
		goto Z
	}
	goto X
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == 0 {
		goto k
	}
	if av-ax < aw {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bm&32 == 0 {
		goto bW
	}
	if bm&64 != 0 {
		goto bX
	}
	c7 = 28
bY:
	c8 = e + c7
bZ:
	if int32(uint32(bm)>>2)&7 == bi {
		goto b0
	}
	c9 = 0
	hp = m.Env.PyUnicode_CopyCharacters(m, n, aw, e, c9, ax)
	a = m.M
	if hp < c9 {
		goto Z
	}
	goto k
bR:
	hm = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	c4 = hm
	goto bU
bS:
	c3 = 20
	goto bT
Y:
	aw = Z + s
	goto aF
bV:
	c6 = Z << (uint(O) % 32)
	if c6 == 0 {
		goto Y
	}
	base.MemoryCopy(m, int32(int64(au)+int64(s<<(uint(O)%32))), c4, c6)
	goto Y
bW:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c8 = ho
	goto bZ
bX:
	c7 = 20
	goto bY
b0:
	da = ax << (uint(O) % 32)
	if da == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(au)+int64(aw<<(uint(O)%32))), c8, da)
	goto k
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ds + 1
b1:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aa != 0 {
		goto b2
	}
	bq = 0
aI:
	ab = bq
	ac = bp
	dv = t
	goto a2
b2:
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		bq = aa
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dt + 1
	bq = aa
	goto aI
a4:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d5 + 1
b3:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ae != 0 {
		goto b4
	}
	bv = 0
aJ:
	v = bv
	bw = u
	w = bu
	goto a5
b4:
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d6 {
		bv = ae
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = d6 + 1
	bv = ae
	goto aJ
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d8 + 1
b5:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	af = m.Env.PyObject_VectorcallMethod(m, hB, b+112, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto aK
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if af == 0 {
		T = 212
		goto al
	}
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if C == 0 {
		ey = hC + 69978
		ez = 213
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	ee = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ee {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ee + 1
b6:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ag = m.Env.PyObject_VectorcallMethod(m, hF, b+112, int32(-2147483647), ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ag == 0 {
		T = 213
		goto al
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ei {
		goto aN
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ej
	if ej != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aN:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = el
	if aL == el {
		goto aa
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto aa
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	if w == 0 {
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if v == 0 {
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eq {
		goto ac
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = er
	if er != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aN == 0 {
		goto aO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if hG == S {
		goto aO
	}
	hH = m.Env.PyException_SetTraceback(m, aN, S)
	a = m.M
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aN
	if aO == 0 {
		goto ad
	}
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto ad
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ad:
	if aM == 0 {
		goto ae
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ae:
	if S == 0 {
		j = i
		k = A
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		j = i
		k = A
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		j = i
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	j = i
	k = A
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D
	e8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = e8 + 1
b7:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e9
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	ah = m.Env.PyObject_VectorcallMethod(m, hS, b+112, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	fa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fa {
		goto aP
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fb
	if fb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ah == 0 {
		j = l1
		k = 212
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fc {
		goto aQ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fd
	if fd != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	if E == 0 {
		fe = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 69978
		hU = m.G9
		hV = *(*int32)(unsafe.Add(a, uint32(hU)))
		hW = m.Env.PyErr_Format(m, hV, fe+59457, b+48)
		a = m.M
		j = l1
		k = 213
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ff + 1
b8:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fg
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ai = m.Env.PyObject_VectorcallMethod(m, hY, b+112, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ai
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ai == 0 {
		j = l1
		k = 213
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fj {
		goto aS
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fk
	if fk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aS:
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		goto g
	}
	hZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hZ))) = fm + 1
	goto g
}
func Fn11171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, c5, g7, ba, c6, bZ, c7, b0, c8, g8, g9, b1, c9, b2, da int32
	var bb, ha, hb, hc, hd, he, db, b3, b4, dc, hf, dd, de, b5, ab, ac int32
	var hg, hh, hi, hj, df, hk, i, F, hl, hm, hn, dg, dh, di, aF, dj int32
	var u, ho, dk, hp, hq, hr, hs, aG, b6, dl, dm, ht, dn, do, hu, hv int32
	var hw, hx, hy, dp, hz, dq, hA, aH, dr, hB, ds, dt, aI, du, dv, hC int32
	var hD, dw, dx, dy, hE, b7, hF, aJ, dz, hG, dA, dB, hH, hI, hJ, b8 int32
	var hK, aK, b9, dC, hL, hM, ca, hN, hO, y, dD, dE, hP, hQ, dF, ad int32
	var dG, dH, dI, dJ, hR, hS, hT, U, dK, dL, f, dM, hU, cb, hV, aL int32
	var dN, dO, hW, hX, hY, dP, G, hZ, dQ, h0, dR, h1, h2, H, V, dS int32
	var dT, h3, h4, cc, cd, dU, dV, dW, dX, dY, aM, ae, dZ, c, d0, d1 int32
	var d2, d3, ce, h5, h6, h7, h8, d4, d5, d6, W, h9, ia, ib, d7, d8 int32
	var d9, bc, cf, ic, id, ie, ea, eb, ig, ih, z, ec, ed, ee, ef, ii int32
	var ij, cg, eg, eh, ch, ei, ej, ek, X, el, af, ik, il, t, em, en int32
	var eo, im, in, ep, eq, bd, er, io, ci, be, es, ip, et, cj, eu, ev int32
	var aN, iq, ir, is, it, ck, ew, ex, ey, iu, iv, iw, bf, ez, bg, eA int32
	var cl, eB, eC, eD, cm, eE, aO, aP, aQ, eF, eG, v, eH, eI, ix, iy int32
	var bh, ag, eJ, iz, ah, iA, aR, eK, iB, iC, bi, eL, eM, eN, eO, eP int32
	var eQ, d, g, e, iD, eR, iE, iF, iG, iH, aS, cn, eS, eT, iI, eU int32
	var iJ, iK, iL, iM, iN, eV, iO, eW, iP, aT, eX, iQ, eY, iR, iS, co int32
	var eZ, iT, e0, iU, e1, iV, iW, Y, e2, iX, iY, e3, e4, e5, iZ, cp int32
	var e6, i0, i1, bj, e7, e8, i2, cq, e9, i3, i4, bk, fa, fb, fc, j int32
	var i5, fd, fe, i6, i7, i8, aU, cr, ff, fg, i9, fh, ja, jb, jc, jd int32
	var je, fi, jf, fj, jg, aV, fk, jh, fl, fm, bl, ji, fn, jj, fo, jk int32
	var jl, cs, Z, jm, fp, jn, fq, jo, jp, aa, jq, jr, bm, fr, fs, w int32
	var h, js, jt, ju, jv, ft, fu, jw, jx, ai, fv, jy, jz, aj, fw, fx int32
	var bn, ct, fy, fz, fA, fB, B, jA, jB, jC, jD, fC, fD, jE, jF, bo int32
	var fE, fF, k, jG, jH, fG, fH, C, cu, jI, fI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bp, A, cv, jU, fJ, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, bq, fK, D, cw, j6, fL, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, br, cx, cy, cz, cA, cB, cC, I, cD int32
	var ki, fM, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, bs, J, ku int32
	var kv, fN, fO, kw, kx, ky, kz, bt, bu, bv, bw, fP, fQ, ak, fR, fS int32
	var fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, cE, f9, ga, gb, gc, gd, ge, gf, cF, cG, cH, gg, gh, kA, kB int32
	var kC, kD, kE, cI, cJ, cK, cL, cM, x, cN, cO, al, cP, cQ, gi, gj int32
	var gk, gl, cR, gm, gn, gp, gq, cS, am, by, E, gr, gs, aW, an, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, gt, gu, bz, bA, bB, ao, bC int32
	var bD, bE, bF, bG, bH, bI, gv, gw, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, gx, gy, ap, aq int32
	var ar, as, at, L, au, av, aw, gz, gA, ax, a7, ay, az, aA, aB, aC int32
	var aD, aE, gB, gC, gD, gE, c3, c4, gF, gG, gH, bT, l, n, o, p int32
	var q, r, s, gI, N, O, P, Q, R, S, T, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, K, bU, gX, gY, bV, gZ, g0 int32
	var a8, bW, kF, kG, kH, bX, g1, g2, bY, g3, g4, g5, a9 int32
	var kI int64
	_, _, _, _, _ = hc, it, iw, kE, kH
	g6 = m.G0
	b = g6 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	c5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	kI = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto f
	}
	if ba == 0 {
		goto O
	}
	c6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto P
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 78428
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 26280
	ha = m.G26
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bb+98397, b+48)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	g5 = m.G1
	Fn10864(m, g5+78375, 613, g5+1359)
	a = m.M
	a9 = 0
h:
	m.G0 = b + 144
	return a9
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX == 0 {
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		goto g
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g2
	if g2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW + 78428
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW + 26280
	kF = m.G26
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bW+98397, b+80)
	a = m.M
	goto f
aW:
	a8 = ab + 2
	goto b
aX:
	a8 = ab + 3
	goto b
i:
	hk = m.G33
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hk == F {
		goto Q
	}
	hl = m.G34
	if F == hl {
		goto Q
	}
	hm = m.G5
	if F != hm {
		goto aY
	}
Q:
	hn = m.G33
	di = base.B2i32(F == hn)
aZ:
	if di == 0 {
		goto a0
	}
	aF = 0
	dj = 1
	u = Fn11145(m, F, -1, dj)
	a = m.M
	if u == aF {
		dn = aF
		goto R
	}
	ho = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[163])))
	if u == dk {
		aI = dj
		goto j
	}
	hp = m.G5
	if u == hp {
		aI = 0
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hr = m.G15
	if hq != hr {
		goto a1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hs != 1 {
		goto a2
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b6 = aG & 32
	dl = int32(uint32(aG)>>2) & 7
	if dl == 1 {
		goto a3
	}
	if dl != 2 {
		goto a4
	}
	if b6 == 0 {
		goto a5
	}
	if aG&64 != 0 {
		goto a6
	}
	dm = 28
a7:
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(u+dm))))
	aH = ht
k:
	if aH == 115 {
		aI = 1
		goto j
	}
a2:
	aI = 0
j:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aI == 0 {
		goto a8
	}
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G15
	if hC != hD {
		goto a9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dw + 1
ba:
	am = i
bb:
	by = m.Env.PyObject_Format(m, am, F)
	a = m.M
	if by != 0 {
		goto bc
	}
	E = 0
	aW = E
	an = am
	aX = E
	aY = E
	aZ = E
	a0 = 628
	a1 = E
	a2 = E
	a3 = E
	a4 = E
	a5 = E
	a6 = E
r:
	gt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if aZ == 0 {
		cT = a5
		cU = aX
		cV = aW
		cW = aY
		cX = a4
		cY = a0
		cZ = a1
		c0 = a2
		c1 = a6
		c2 = a3
		goto bd
	}
	bz = aW
	bA = aX
	bB = aY
	ao = aZ
	bC = a0
	bD = a1
	bE = a2
	bF = a3
	bG = a4
	bH = a5
	bI = a6
s:
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	cT = bH
	cU = bA
	cV = bz
	cW = bB
	cX = bG
	cY = bC
	cZ = bD
	c0 = bE
	c1 = bI
	c2 = bF
bd:
	if cW == 0 {
		ap = cT
		aq = cU
		ar = cV
		as = cX
		at = cY
		L = cZ
		au = c0
		av = c1
		aw = c2
		goto l
	}
	bJ = cT
	bK = cU
	bL = cV
	bM = cW
	bN = cX
	bO = cY
	bP = cZ
	bQ = c0
	bR = c1
	bS = c2
be:
	gx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gx {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gy
	if gy != 0 {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ap = bJ
	aq = bK
	ar = bL
	as = bN
	at = bO
	L = bP
	au = bQ
	av = bR
	aw = bS
l:
	if L == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if aq != 0 {
		goto bf
	}
	l = ap
	n = ar
	o = aw
	p = as
	q = at
	r = au
	s = av
a:
	gI = m.G1
	Fn10864(m, gI+78375, q, gI+1359)
	a = m.M
	N = l
	O = 0
	P = n
	Q = o
	R = p
	S = r
	T = s
m:
	if S == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if T == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gN {
		goto w
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gO
	if gO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gP {
		goto x
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gQ
	if gQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gR {
		goto y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gS
	if gS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		K = O
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gT {
		K = O
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU
	if gU != 0 {
		K = O
		goto c
	}
	gV = O
	gW = Q
bg:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	K = gV
c:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU == 0 {
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gX {
		goto z
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gY
	if gY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV == 0 {
		a9 = K
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gZ {
		a9 = K
		goto h
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g0
	if g0 != 0 {
		a9 = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	a9 = K
	goto h
V:
	db = (2 - l2) & 3
	if db == 0 {
		b5 = l2
		goto bh
	}
	b3 = l2
	b4 = b + 104 + l2<<2
	dc = db
bi:
	hf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hf == 0 {
		a8 = b3
		goto b
	}
	dd = b3 + 1
	de = dc + -1
	if de != 0 {
		b3 = dd
		b4 = b4 + 4
		dc = de
		goto bi
	}
	b5 = dd
bh:
	if uint32(l2+1) < 3 {
		goto i
	}
	ab = b5
	ac = b + 104 + b5<<2
bj:
	hg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hg == 0 {
		a8 = ab
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hh != 0 {
		goto bk
	}
	a8 = ab + 1
	goto b
aT:
	hd = m.G1
	he = Fn11049(m, l3, c6, b+112, b+104, l2, ba, hd+78428)
	a = m.M
	if he < 0 {
		goto f
	}
	goto V
O:
	if l2 != 2 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = da + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto i
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	g8 = m.G1
	g9 = Fn11049(m, l3, c6, b+112, b+104, l2, ba, g8+78428)
	a = m.M
	if g9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto V
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c7 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c7 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	goto P
bk:
	hi = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hi == 0 {
		goto aW
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hj == 0 {
		goto aX
	}
	df = ab + 4
	if df != 2 {
		ab = df
		ac = ac + 16
		goto bj
	}
	goto i
W:
	bT = 0
	l = bT
	n = bT
	o = gF
	p = gG
	q = gH
	r = bT
	s = bT
	goto a
A:
	gF = c3
	gG = 0
	gH = c4
	goto W
B:
	gB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if aD == 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gD {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gE
	if gE != 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	l = ax
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aE
	goto a
Y:
	c3 = aF
	c4 = 632
	goto A
Z:
	cS = 0
	l = cS
	n = cS
	o = gm
	p = gn
	q = gp
	r = gq
	s = cS
	goto a
C:
	gm = cR
	gn = 0
	gp = 636
	gq = f
	goto Z
aa:
	gl = 0
	l = gl
	n = c
	o = gi
	p = gj
	q = gk
	r = f
	s = gl
	goto a
D:
	gi = cP
	gj = 0
	gk = cQ
	goto aa
E:
	al = 0
	bz = c
	bA = al
	bB = cN
	ao = t
	bC = cO
	bD = al
	bE = f
	bF = al
	bG = al
	bH = al
	bI = al
	goto s
ab:
	x = 0
	if cJ == x {
		ap = x
		aq = x
		ar = cI
		as = x
		at = cK
		L = cL
		au = cM
		av = x
		aw = x
		goto l
	}
	aW = cI
	an = cJ
	aX = x
	aY = x
	aZ = x
	a0 = cK
	a1 = cL
	a2 = cM
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	goto r
a8:
	dy = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[164])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[165])))
	hF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hE, b7, hF)
	a = m.M
	if aJ == 0 {
		goto bp
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dz < 1073741824 {
		goto bq
	}
	hG = m.G5
	if aJ == hG {
		goto F
	}
	f = 0
d:
	dM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[164])))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[165])))
	hV = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cb, hV)
	a = m.M
	if aL == 0 {
		goto br
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dN {
		G = aL
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN + 1
	G = aL
ac:
	hZ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[166])))
	h0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dR == 0 {
		goto bs
	}
	h1 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, G, dQ)
	a = m.M
	H = h1
bt:
	if H != 0 {
		goto bu
	}
	V = 0
	bJ = V
	bK = V
	bL = V
	bM = G
	bN = V
	bO = 636
	bP = V
	bQ = f
	bR = V
	bS = V
	goto be
a1:
	dr = 0
	hB = m.Env.PyObject_RichCompare(m, u, dk, int32(2))
	a = m.M
	ds = Fn11078(m, hB)
	a = m.M
	if dr <= ds {
		aI = ds
		goto j
	}
	dt = 0
	cI = dt
	cJ = u
	cK = 627
	cL = dr
	cM = dt
	goto ab
a4:
	if b6 == 0 {
		goto bv
	}
	if aG&64 != 0 {
		goto bw
	}
	dp = 28
bx:
	dq = u + dp
by:
	hA = *(*int32)(unsafe.Add(a, uint32(dq)))
	aH = hA
	goto k
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	aH = hy
	goto k
a3:
	if b6 == 0 {
		goto bz
	}
	if aG&64 != 0 {
		goto bA
	}
	do = 28
bB:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(u+do))))
	aH = hu
	goto k
R:
	c3 = dn
	c4 = 627
	goto A
aY:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dh < dg {
		dn = dg
		goto R
	}
	di = dh
	goto aZ
a6:
	dm = 20
	goto a7
bz:
	hv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	aH = hw
	goto k
bA:
	do = 20
	goto bB
bv:
	hz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dq = hz
	goto by
bw:
	dp = 20
	goto bx
a9:
	dx = m.Env.PyObject_Str(m, i)
	a = m.M
	if dx != 0 {
		am = dx
		goto bb
	}
	c3 = 0
	c4 = 628
	goto A
F:
	ca = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[167])))
	y = Fn10851(m, hO, ca, ca)
	a = m.M
	if y != 0 {
		goto bC
	}
	gF = 0
	gG = ca
	gH = 633
	goto W
ad:
	if 1073741823 < b9 {
		goto ae
	}
	dC = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	hL = m.G5
	if aK == hL {
		goto F
	}
	f = 0
	goto d
bp:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bD
	}
	hH = m.G8
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dB, hI)
	a = m.M
	if hJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	b8 = Fn10871(m, b7)
	a = m.M
	if b8 == 0 {
		goto Y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b8)))
	aK = b8
	b9 = hK
	goto ad
bq:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dA
	aK = aJ
	b9 = dA
	goto ad
ae:
	hM = m.G5
	if aK == hM {
		goto F
	}
	f = 0
	goto d
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dD + 1
bE:
	dE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	dF = 0
	ad = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if ad == 0 {
		gm = 0
		gn = dF
		gp = 634
		gq = y
		goto Z
	}
	dI = 0
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[164])))
	hS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[165])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, ad)
	a = m.M
	if !(dI <= hT) {
		U = 0
		bz = U
		bA = U
		bB = dI
		ao = ad
		bC = 634
		bD = U
		bE = y
		bF = U
		bG = U
		bH = U
		bI = U
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dK {
		f = y
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dL
	if dL != 0 {
		f = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = y
	goto d
br:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bF
	}
	hW = m.G8
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dO, hX)
	a = m.M
	if hY == 0 {
		cR = aF
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dP = Fn10871(m, cb)
	a = m.M
	if dP == 0 {
		cR = aF
		goto C
	}
	G = dP
	goto ac
bs:
	h2 = m.Env.PyObject_GetAttr(m, G, dQ)
	a = m.M
	H = h2
	goto bt
bu:
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto ag
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bG
	}
	dY = b + 116
	aM = H
	ae = 0
	dZ = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	c = Fn10857(m, aM, dY, dZ)
	a = m.M
	if ae == 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	ce = 0
	if c == ce {
		cR = ce
		goto C
	}
	h5 = m.G33
	if c == h5 {
		goto ai
	}
	h6 = m.G34
	if c == h6 {
		goto ai
	}
	h7 = m.G5
	if c != h7 {
		goto bI
	}
ai:
	h8 = m.G33
	d6 = base.B2i32(c == h8)
bJ:
	if d6 != 0 {
		goto bK
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto bL
	}
	h9 = m.G1
	ia = m.G6
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+46945)
	a = m.M
	cP = ce
	cQ = 638
	goto D
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dU + 1
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dV + 1
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	dY = b + 112
	aM = cc
	ae = cd
	dZ = 2
	goto bH
bI:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bJ
	}
	gi = 0
	gj = d4
	gk = 637
	goto aa
bK:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bO:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	t = m.Env.PyObject_VectorcallMethod(m, il, b+112, int32(-2147483647), af)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if t != 0 {
		goto bP
	}
	cP = af
	cQ = 640
	goto D
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	d8 = b + 116
	d9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[171])))
	cf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[172])))
	if cf != ic {
		goto bR
	}
	ea = 24
bS:
	eb = *(*int32)(unsafe.Add(a, uint32(bc+ea)))
	if eb == 0 {
		goto al
	}
	ig = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, d8, -2147483646, 0)
	a = m.M
	z = ig
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	ee = 638
	if z != 0 {
		goto bU
	}
	cP = 0
	cQ = ee
	goto D
al:
	ih = m.Env.PyObject_VectorcallDict(m, bc, d8, int32(-2147483646), int32(0))
	a = m.M
	z = ih
	goto bT
bR:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+85)))
	if id&8 == 0 {
		goto al
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	ea = ie
	goto bS
bU:
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ef + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	cg = 0
	eg = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), cg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto H
	}
	ch = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		ej = ch
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei
bW:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	X = 0
	if eg == X {
		l = X
		n = c
		o = cg
		p = X
		q = ee
		r = f
		s = X
		goto a
	}
	N = X
	O = eg
	P = c
	Q = cg
	R = X
	S = f
	T = X
	goto m
bP:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	im = m.G16
	if eo == im {
		goto bX
	}
	in = m.G22
	if eo != in {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ep != 3 {
		aN = ep
		goto an
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		ci = eq
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = er + 1
	io = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = io
bZ:
	be = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	es = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < es {
		et = ci
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = es + 1
	ip = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = ip
b0:
	cj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if eu <= 1073741823 {
		eC = be
		eD = eu
		cm = cj
		eE = bd
		goto ao
	}
	aO = be
	aP = cj
	aQ = bd
ap:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		d = aO
		g = aP
		e = aQ
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG == 0 {
		eN = aO
		eO = t
		eP = aP
		eQ = aQ
		goto aq
	}
	d = aO
	g = aP
	e = aQ
n:
	iD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[174])))
	if g == eR {
		goto ar
	}
	iE = m.G5
	if g == iE {
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = m.G15
	if iF != iG {
		goto b2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iH != 1 {
		goto b3
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cn = aS & 32
	eS = int32(uint32(aS)>>2) & 7
	if eS == 1 {
		goto b4
	}
	if eS != 2 {
		goto b5
	}
	if cn == 0 {
		goto b6
	}
	if aS&64 != 0 {
		goto b7
	}
	eT = 28
b8:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(g+eT))))
	aT = iI
o:
	if aT == 110 {
		eX = 2
		goto b9
	}
b3:
	eX = 3
b9:
	eZ = base.B2i32(2 == eX)
ca:
	if eZ != 0 {
		goto ar
	}
	j = g
e:
	i5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[175])))
	if j == fd {
		bl = j
		goto as
	}
	fe = m.G5
	if j == fe {
		Z = fe
		goto I
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i7 = m.G15
	if i6 != i7 {
		goto cb
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i8 != 1 {
		goto cc
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cr = aU & 32
	ff = int32(uint32(aU)>>2) & 7
	if ff == 1 {
		goto cd
	}
	if ff != 2 {
		goto ce
	}
	if cr == 0 {
		goto cf
	}
	if aU&64 != 0 {
		goto cg
	}
	fg = 28
ch:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(j+fg))))
	aV = i9
p:
	if aV == 98 {
		fk = 2
		goto ci
	}
cc:
	fk = 3
ci:
	fm = base.B2i32(2 == fk)
cj:
	if fm == 0 {
		Z = j
		goto I
	}
	bl = j
as:
	ji = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[176])))
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fo == 0 {
		goto ck
	}
	jk = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, i, fn)
	a = m.M
	cs = jk
cl:
	if cs == 0 {
		goto cm
	}
	w = cs
	h = bl
J:
	js = m.G33
	if d == js {
		goto at
	}
	jt = m.G34
	if d == jt {
		goto at
	}
	ju = m.G5
	if d != ju {
		goto cn
	}
at:
	jv = m.G33
	fu = base.B2i32(d == jv)
co:
	if fu != 0 {
		goto cp
	}
	B = w
K:
	jA = m.G33
	if e == jA {
		goto au
	}
	jB = m.G34
	if e == jB {
		goto au
	}
	jC = m.G5
	if e != jC {
		goto cq
	}
au:
	jD = m.G33
	fD = base.B2i32(e == jD)
cr:
	if fD != 0 {
		goto cs
	}
	k = B
L:
	jG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jH = m.G11
	if jG != jH {
		goto ct
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fG {
		C = i
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fG + 1
	C = i
av:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jI = m.G15
	if cu != jI {
		goto cu
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fI {
		A = e
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fI + 1
	A = e
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jU = m.G15
	if cv != jU {
		goto cv
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		D = k
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fJ + 1
	D = k
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = m.G15
	if cw != j6 {
		goto cw
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		I = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fL + 1
	I = d
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ki = m.G15
	if cD != ki {
		goto cx
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		J = h
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fM + 1
	J = h
az:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	fN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	fO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	kw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bt = 25
	bu = 31
	bv = 2
	bw = 7
	fP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn11093(m, b+112, 5, kw+kx+ky+kz+1, fO<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fO)>>(uint(bv)%32))&bw|(fN<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fN)>>(uint(bv)%32))&bw)|(fP<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fP)>>(uint(bv)%32))&bw)|(fQ<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fQ)>>(uint(bv)%32))&bw))
	a = m.M
	if ak == 0 {
		f0 = J
		goto aA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	bx = m.Env.PyObject_Format(m, C, ak)
	a = m.M
	if bx != 0 {
		goto cy
	}
	fZ = ak
cz:
	ax = d
	a7 = C
	ay = c
	az = k
	aA = h
	aB = 660
	aC = f
	aD = fZ
	aE = e
	goto B
M:
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		goto aF
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	kA = Fn11124(m)
	a = m.M
	if kA != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	kB = m.G1
	kC = m.G39
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+49410, b+32)
	a = m.M
cA:
	cI = c
	cJ = ag
	cK = 640
	cL = cF
	cM = f
	goto ab
aq:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	d = eN
	g = eP
	e = eQ
	goto n
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eH {
		goto aG
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(iy)+112))
	ag = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ag != 0 {
		goto cC
	}
	eJ = 0
	cF = eJ
	cG = ix + 26280
	cH = eJ
	goto M
aH:
	cN = 0
	cO = 640
	goto E
bY:
	v = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if v != 0 {
		goto cB
	}
	goto aH
ao:
	*(*int32)(unsafe.Add(a, uint32(cm))) = eD + 1
	aO = eC
	aP = cm
	aQ = eE
	goto ap
cD:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ez {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ez + 1
cE:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eA {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA + 1
cF:
	cl = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= eB {
		aO = bg
		aP = cl
		aQ = bf
		goto ap
	}
	eC = bg
	eD = eB
	cm = cl
	eE = bf
	goto ao
an:
	if aN < 4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iq = m.G1
	ir = m.G39
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, iq+98481, b)
	a = m.M
	goto aH
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ev == 3 {
		goto cD
	}
	aN = ev
	goto an
cG:
	ck = 0
	ew = 640
	if aN < ck {
		cN = ck
		cO = ew
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	ex = m.G1
	if aN == 1 {
		goto cH
	}
	ey = 26280
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex + ey
	iu = m.G39
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, ex+49410, b+16)
	a = m.M
	cN = ck
	cO = ew
	goto E
cH:
	ey = 99017
	goto cI
cC:
	iz = m.G1
	ah = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ah == 0 {
		cF = 0
		cG = iz + 99017
		cH = 1
		goto M
	}
	iA = m.G1
	aR = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		cF = ah
		cG = iA + 26280
		cH = 2
		goto M
	}
	eK = 0
	iB = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	iC = Fn11125(m, iB, 3)
	a = m.M
	if !(eK <= iC) {
		bi = 0
		aW = c
		an = ag
		aX = aR
		aY = v
		aZ = bi
		a0 = 640
		a1 = ah
		a2 = f
		a3 = bi
		a4 = bi
		a5 = bi
		a6 = eK
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eN = ah
	eO = v
	eP = aR
	eQ = ag
	goto aq
aI:
	bz = c
	bA = f9
	bB = ga
	ao = gb
	bC = gd
	bD = ge
	bE = f
	bF = gf
	bG = gc
	bH = d
	bI = e
	goto s
aJ:
	cE = 0
	f9 = cE
	ga = f5
	gb = f6
	gc = f7
	gd = f8
	ge = cE
	gf = cE
	goto aI
I:
	jm = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[176])))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if fq == 0 {
		goto cJ
	}
	jo = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, i, fp)
	a = m.M
	aa = jo
cK:
	if aa != 0 {
		goto cL
	}
	l = d
	n = c
	o = af
	p = Z
	q = 652
	r = f
	s = e
	goto a
ar:
	iT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[178])))
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if e1 == 0 {
		goto cM
	}
	iV = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = iV
cN:
	if Y != 0 {
		goto cO
	}
	l = d
	n = c
	o = af
	p = g
	q = 644
	r = f
	s = e
	goto a
b1:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[175])))
	co = m.G5
	if iS == co {
		bl = co
		goto as
	}
	Z = co
	goto I
b2:
	iQ = m.Env.PyObject_RichCompare(m, g, eR, int32(2))
	a = m.M
	eY = Fn11078(m, iQ)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto ca
	}
	l = d
	n = c
	o = 0
	p = g
	q = 643
	r = f
	s = e
	goto a
b5:
	if cn == 0 {
		goto cP
	}
	if aS&64 != 0 {
		goto cQ
	}
	eV = 28
cR:
	eW = g + eV
cS:
	iP = *(*int32)(unsafe.Add(a, uint32(eW)))
	aT = iP
	goto o
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	aT = iN
	goto o
b4:
	if cn == 0 {
		goto cT
	}
	if aS&64 != 0 {
		goto cU
	}
	eU = 28
cV:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+eU))))
	aT = iJ
	goto o
b7:
	eT = 20
	goto b8
cT:
	iK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	aT = iL
	goto o
cU:
	eU = 20
	goto cV
cP:
	iO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = iO
	goto cS
cQ:
	eV = 20
	goto cR
cM:
	iW = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = iW
	goto cN
cO:
	e2 = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[179])))
	e3 = Fn11082(m, Y, iY, 4)
	a = m.M
	if !(e2 <= e3) {
		f5 = e2
		f6 = Y
		f7 = g
		f8 = 644
		goto aJ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	if e3 == 0 {
		goto cW
	}
	iZ = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[175])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		bj = cp
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e6 + 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[175])))
	bj = i1
cX:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e7 {
		j = bj
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 == 0 {
		fc = bj
		goto aL
	}
	j = bj
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = fc
	goto e
cW:
	i2 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[180])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e9 {
		bk = cq
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e9 + 1
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[180])))
	bk = i4
cY:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		j = bk
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fb
	if fb != 0 {
		j = bk
		goto e
	}
	fc = bk
	goto aL
cb:
	jh = m.Env.PyObject_RichCompare(m, j, fd, int32(2))
	a = m.M
	fl = Fn11078(m, jh)
	a = m.M
	if 0 <= fl {
		fm = fl
		goto cj
	}
	l = d
	n = c
	o = 0
	p = j
	q = 649
	r = f
	s = e
	goto a
ce:
	if cr == 0 {
		goto cZ
	}
	if aU&64 != 0 {
		goto c0
	}
	fi = 28
c1:
	fj = j + fi
c2:
	jg = *(*int32)(unsafe.Add(a, uint32(fj)))
	aV = jg
	goto p
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd))))
	aV = je
	goto p
cd:
	if cr == 0 {
		goto c3
	}
	if aU&64 != 0 {
		goto c4
	}
	fh = 28
c5:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(j+fh))))
	aV = ja
	goto p
cg:
	fg = 20
	goto ch
c3:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	aV = jc
	goto p
c4:
	fh = 20
	goto c5
cZ:
	jf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fj = jf
	goto c2
c0:
	fi = 20
	goto c1
ck:
	jl = m.Env.PyObject_GetAttr(m, i, fn)
	a = m.M
	cs = jl
	goto cl
cm:
	l = d
	n = c
	o = af
	p = bl
	q = 650
	r = f
	s = e
	goto a
cJ:
	jp = m.Env.PyObject_GetAttr(m, i, fp)
	a = m.M
	aa = jp
	goto cK
cL:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[179])))
	bm = Fn11139(m, aa, jr, 4)
	a = m.M
	if bm == 0 {
		f5 = 0
		f6 = aa
		f7 = Z
		f8 = 652
		goto aJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		w = bm
		h = Z
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fs
	if fs != 0 {
		w = bm
		h = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = bm
	h = Z
	goto J
cn:
	ft = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ft {
		fu = ft
		goto co
	}
	l = d
	n = c
	o = w
	p = h
	q = 654
	r = f
	s = e
	goto a
cy:
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f3 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4
	if f4 != 0 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = d
	O = bx
	P = c
	Q = k
	R = h
	S = f
	T = e
	goto m
aA:
	aW = c
	an = I
	aX = C
	aY = f0
	aZ = A
	a0 = 660
	a1 = D
	a2 = f
	a3 = k
	a4 = h
	a5 = d
	a6 = e
	goto r
N:
	f9 = cy
	ga = cz
	gb = cA
	gc = h
	gd = cB
	ge = cC
	gf = cx
	goto aI
cp:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[179])))
	ai = Fn11139(m, w, jx, 4)
	a = m.M
	if ai == 0 {
		l = d
		n = c
		o = w
		p = h
		q = 655
		r = f
		s = e
		goto a
	}
	fv = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[181])))
	aj = Fn10862(m, ai, jz, fv)
	a = m.M
	if aj == 0 {
		ax = d
		a7 = ai
		ay = c
		az = w
		aA = h
		aB = 655
		aC = f
		aD = fv
		aE = e
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	bn = Fn11091(m, w, aj, 1)
	a = m.M
	if bn == 0 {
		ct = 0
		cx = w
		cy = ct
		cz = ct
		cA = aj
		cB = 655
		cC = ct
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fy {
		goto aO
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fz
	if fz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aO:
	fA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fA {
		B = bn
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fB
	if fB != 0 {
		B = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = bn
	goto K
cq:
	fC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cr
	}
	l = d
	n = c
	o = B
	p = h
	q = 657
	r = f
	s = e
	goto a
cs:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[182])))
	bo = Fn11072(m, B, jF, 2, 1)
	a = m.M
	if bo == 0 {
		l = d
		n = c
		o = B
		p = h
		q = 658
		r = f
		s = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		k = bo
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fF
	if fF != 0 {
		k = bo
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = bo
	goto L
ct:
	fH = m.Env.PyNumber_Long(m, i)
	a = m.M
	if fH != 0 {
		C = fH
		goto av
	}
	l = d
	n = c
	o = k
	p = h
	q = 660
	r = f
	s = e
	goto a
cu:
	jJ = m.G11
	if cu != jJ {
		goto c6
	}
	jK = m.G11
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bp = jM
aP:
	if bp != 0 {
		A = bp
		goto aw
	}
	fZ = 0
	goto cz
c6:
	jN = m.G12
	if cu == jN {
		jO = m.G12
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bp = jQ
		goto aP
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[183])))
	jT = m.Env.PyObject_Format(m, e, jS)
	a = m.M
	bp = jT
	goto aP
cv:
	jV = m.G11
	if cv != jV {
		goto c7
	}
	jW = m.G11
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+44))
	jY = m.T0[jX].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bq = jY
aQ:
	if bq != 0 {
		D = bq
		goto ax
	}
	fK = 0
	cx = k
	cy = C
	cz = fK
	cA = A
	cB = 660
	cC = fK
	goto N
c7:
	jZ = m.G12
	if cv == jZ {
		j0 = m.G12
		j1 = *(*int32)(unsafe.Add(a, uint32(j0)+44))
		j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bq = j2
		goto aQ
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[183])))
	j5 = m.Env.PyObject_Format(m, k, j4)
	a = m.M
	bq = j5
	goto aQ
cw:
	j7 = m.G11
	if cw != j7 {
		goto c8
	}
	j8 = m.G11
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
	ka = m.T0[j9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	br = ka
aR:
	if br != 0 {
		I = br
		goto ay
	}
	cx = k
	cy = C
	cz = 0
	cA = A
	cB = 660
	cC = D
	goto N
c8:
	kb = m.G12
	if cw == kb {
		kc = m.G12
		kd = *(*int32)(unsafe.Add(a, uint32(kc)+44))
		ke = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		br = ke
		goto aR
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[183])))
	kh = m.Env.PyObject_Format(m, d, kg)
	a = m.M
	br = kh
	goto aR
cx:
	kj = m.G11
	if cD != kj {
		goto c9
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+44))
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bs = km
aS:
	if bs != 0 {
		J = bs
		goto az
	}
	f0 = 0
	goto aA
c9:
	kn = m.G12
	if cD == kn {
		ko = m.G12
		kp = *(*int32)(unsafe.Add(a, uint32(ko)+44))
		kq = m.T0[kp].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bs = kq
		goto aS
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[183])))
	kt = m.Env.PyObject_Format(m, h, ks)
	a = m.M
	bs = kt
	goto aS
bc:
	gr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gr {
		K = by
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gs
	if gs == 0 {
		gV = by
		gW = am
		goto bg
	}
	K = by
	goto c
bf:
	ax = ap
	a7 = aq
	ay = ar
	az = aw
	aA = as
	aB = at
	aC = au
	aD = 0
	aE = av
	goto B
}
