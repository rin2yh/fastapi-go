//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p65"
	"unsafe"
)

func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 48729
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 29282
	hP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a4
	}
	dm = a0 + 7868
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	if l2 < 2 {
		goto a6
	}
	dn = 3
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	hQ = m.G16
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, a0+107279, b)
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
	Fn277(m, hD+48715, 464, hD+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3 + 48729
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3 + 29282
	kq = m.G16
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, b3+107279, b+80)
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
	Fn277(m, hd+48715, aP, hd+2009)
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
	hI = Fn411(m, l3, l1+l2<<2, b+128, cc, b+112, l2, b8, hH+48729, cc)
	a = m.M
	if hI < cc {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if de != 0 {
		bD = de
		goto bb
	}
	hJ = m.G14
	df = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < df {
		goto bc
	}
	hK = m.G14
	*(*int32)(unsafe.Add(a, uint32(hK))) = df + 1
bc:
	dg = m.G14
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
	hN = m.G14
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dk {
		goto bi
	}
	hO = m.G14
	*(*int32)(unsafe.Add(a, uint32(hO))) = dk + 1
bi:
	dl = m.G14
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
	dm = a0 + 8549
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
	hZ = m.G26
	if C == hZ {
		goto ac
	}
	h0 = m.G14
	if C == h0 {
		goto ac
	}
	h1 = m.G5
	if C != h1 {
		goto bm
	}
ac:
	h2 = m.G26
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
	h7 = m.G26
	if D == h7 {
		goto ak
	}
	h8 = m.G14
	if D == h8 {
		goto ak
	}
	h9 = m.G5
	if D != h9 {
		goto br
	}
ak:
	ia = m.G26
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
	ik = m.G11
	if dN == ik {
		goto bz
	}
	il = m.G13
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
	ip = m.G11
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
	iu = m.G13
	if d2 == iu {
		goto bF
	}
	iv = m.G11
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
	iL = m.G41
	Y = Fn261(m, iL, b+132, -2147483647, ct)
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
	kl = Fn281(m)
	a = m.M
	if kl != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	km = m.G1
	kn = m.G34
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, km+56102, b+64)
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
	ir = m.G15
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = Fn276(m, dZ, is)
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
	cU = iF + 29282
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
	iz = m.G34
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+107363, b+32)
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
	ec = 29282
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb + ec
	iC = m.G34
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, eb+56102, b+48)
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
	ec = 107899
	goto bV
bP:
	iH = m.G1
	aq = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aq == 0 {
		cT = 1
		cU = iH + 107899
		cV = 0
		goto K
	}
	iI = m.G1
	ba = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ba == 0 {
		cT = 2
		cU = iI + 29282
		cV = aq
		goto K
	}
	eo = 0
	iJ = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	iK = Fn409(m, iJ, 3)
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
	iN = m.G15
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = Fn276(m, eF, iO)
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
	i2 = m.G27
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
	iQ = m.G27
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
	iX = m.G25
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
	iT = m.G27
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
	i9 = m.G33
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
	jm = m.G27
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if e1 == 0 {
		goto cg
	}
	jo = m.G27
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
	i4 = m.G25
	if eT == i4 {
		ky = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cw = base.F64_eq(ky, float64(0))
		goto aG
	}
	eU = 0
	i5 = m.Env.PyObject_RichCompare(m, f, eS, int32(2))
	a = m.M
	eV = Fn284(m, i5)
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
	ja = m.G27
	if cy != ja {
		goto cj
	}
	jb = m.G27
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
	je = m.G25
	if cy == je {
		jf = m.G25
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
	jq = m.G27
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
	ju = m.G20
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e4, jv)
	a = m.M
	if jw == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	e5 = Fn278(m, cz)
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
	jD = m.Env.Py_EnterRecursiveCall(m, jC+14230)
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
	jG = m.G24
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	m.Env.PyErr_SetString(m, jH, jF+53532)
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
	jI = m.G33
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
	bf = Fn462(m, b+180, 3, jX+jY+cC, fn<<(uint(fo)%32)>>(uint(fp)%32)+int32(uint32(fn)>>(uint(cC)%32))&fq|(fm<<(uint(fo)%32)>>(uint(fp)%32)+int32(uint32(fm)>>(uint(cC)%32))&fq))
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
	jJ = m.G27
	if cA != jJ {
		goto cu
	}
	jK = m.G27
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
	jN = m.G25
	if cA == jN {
		jO = m.G25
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
	j1 = m.G20
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fB, j2)
	a = m.M
	if j3 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fC = Fn278(m, cD)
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
	j6 = m.G20
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fF, j7)
	a = m.M
	if j8 == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fG = Fn278(m, cE)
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
	kf = m.G14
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
	bj = Fn261(m, bi, fO, fN, fQ)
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
	ki = m.G14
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
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hM, b, dk, hN, cm, cn, dl, co, dm, cp, hO, hP, dn, hQ, bk, do int32
	var cq, hR, bl, hS, hT, hU, bm, dp, dq, bn, dr, cr, cs, ds, hV, bo int32
	var dt, p, du, hW, hX, ct, hY, an, dv, T, hZ, dw, dx, dy, h0, h1 int32
	var h2, bp, dz, dA, dB, dC, h3, h4, h5, dD, w, h6, h7, cu, cv, dE int32
	var dF, dG, dH, U, dI, ao, dJ, dK, V, dL, dM, dN, dO, H, s, dP int32
	var dQ, dR, c, W, dS, h8, h9, dT, dU, dV, bq, ap, ia, dW, B, k int32
	var br, cw, bs, g, h, i, x, j, ib, ic, dX, id, cx, dY, cy, dZ int32
	var cz, d0, cA, d1, d2, ie, ig, ih, bt, d3, d4, q, d5, d6, ii, aq int32
	var d7, d8, C, l, ij, cB, d9, ik, il, bu, n, ea, eb, im, ec, ed int32
	var ee, ar, in, ef, bv, d, cC, as, cD, at, cE, cF, cG, eg, cH, io int32
	var D, eh, ei, ej, ek, el, em, en, ip, iq, X, cI, eo, ep, eq, ir int32
	var is, it, iu, iv, iw, ix, iy, er, es, iz, Y, Z, et, eu, ev, iA int32
	var iB, aa, cJ, ew, ex, ey, iC, iD, iE, iF, iG, iH, iI, iJ, ez, eA int32
	var iK, ab, I, iL, eB, eC, eD, iM, bw, au, av, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, iN, iO, eN, eO, bx, iP, eP, aw, eQ, r, cK, y int32
	var z, iQ, iR, eR, iS, cL, eS, cM, eT, eU, cN, cO, eV, eW, iT, iU int32
	var iV, by, eX, eY, eZ, bz, e, e0, e1, iW, e2, iX, e3, iY, iZ, J int32
	var K, e4, e5, i0, e6, i1, e7, i2, i3, e8, e9, fa, fb, i4, fc, i5 int32
	var fd, i6, i7, L, fe, cP, N, ff, fg, i8, fh, i9, fi, ja, jb, fj int32
	var fk, fl, fm, jc, fn, jd, fo, je, jf, O, P, fp, fq, jg, fr, jh int32
	var fs, ji, jj, ft, fu, fv, fw, cQ, cR, cS, cT, cU, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, ac, ax, ad, ae, ay, fH, cV, f, bA, fI int32
	var jk, jl, fJ, fK, bB, fL, jm, cW, bC, fM, jn, cX, bD, fN, jo, cY int32
	var bE, fO, jp, fP, cZ, fQ, fR, az, jq, jr, js, jt, c0, fS, fT, fU int32
	var ju, jv, jw, bF, fV, bG, fW, bH, fX, bI, fY, c1, fZ, f0, f1, f2 int32
	var f3, f4, c2, aA, aB, aC, aD, aE, f5, f6, o, f7, f8, jx, jy, af int32
	var E, bJ, jz, c3, F, f9, jA, Q, jB, ag, jC, aF, jD, jE, ga, gb int32
	var gc, gd, ge, gf, gg, gh, t, u, R, v, A, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, jF, jG, bK, gu, gv, bL, gw, gx, gy, jH int32
	var jI, bM, gz, gA, gB, gC, gD, jJ, jK, bN, gE, gF, gG, gH, gI, c4 int32
	var ah, aG, ai, aj, aH, gJ, gK, jL, jM, jN, jO, jP, c5, gL, gM, gN int32
	var gO, gP, gQ, gR, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, gS, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, c6, c7, c8, bY int32
	var ak, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gT, gU, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, aV, aW, al, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, am, dj, gV, gW, gX, gY, gZ, g0, aX, g1, g2 int32
	var g3, g4, aY, g5, g6, g7, g8, aZ, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, G, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var hn, a9, ba, bb, S, bc, bd, be, bf, bg, bh, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, ck, hE, hF, cl, hG int32
	var hH, bi, bj int32
	var jQ, jR, jS, hI, hJ, jT, jU, hK, hL int64
	var jV, jW float64
	_, _, _, _, _, _ = hU, hZ, h2, jt, jw, jP
	hM = m.G0
	b = hM - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hN
	jQ = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jQ
	if l3 == 0 {
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm < 0 {
		goto m
	}
	if cm == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 46824
	hZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	dw = T + 7868
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	if l2 < 1 {
		goto aW
	}
	dx = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	if l2 < 1 {
		goto aY
	}
	dy = T + 29282
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	h0 = m.G16
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, T+107279, b)
	a = m.M
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bp == 0 {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	dB = m.G1
	Fn277(m, dB+46820, 862, dB+2009)
	a = m.M
	bi = 0
	bj = b
f:
	m.G0 = bj + 128
	return bi
X:
	if bf == 0 {
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ho {
		goto o
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hp
	if hp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
o:
	if bb == 0 {
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hq {
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hr
	if hr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	if bg == 0 {
		goto q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto q
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	if be == 0 {
		goto r
	}
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hu {
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hv
	if hv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
r:
	if bd == 0 {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hw {
		goto s
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hx
	if hx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	if bc == 0 {
		goto t
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hy {
		goto t
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hz
	if hz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	if a9 == 0 {
		goto u
	}
	hA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hA {
		goto u
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hB
	if hB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	if bh == 0 {
		goto v
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hC {
		goto v
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hD
	if hD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(S)+120))
	if ck == 0 {
		goto w
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hE {
		goto w
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hF
	if hF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
w:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+124))
	if cl == 0 {
		bi = ba
		bj = S
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hG {
		bi = ba
		bj = S
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hH
	if hH != 0 {
		bi = ba
		bj = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bi = ba
	bj = S
	goto f
a:
	hn = m.G1
	Fn277(m, hn+46820, a6, hn+2009)
	a = m.M
	a9 = a0
	ba = 0
	bb = a1
	S = b
	bc = a2
	bd = a3
	be = a4
	bf = a5
	bg = a7
	bh = a8
	goto X
x:
	G = 0
	a0 = G
	a1 = G
	a2 = G
	a3 = G
	a4 = G
	a5 = G
	a6 = 863
	a7 = G
	a8 = G
	goto a
y:
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h7 = m.G32
	if h6 == h7 {
		goto a0
	}
	U = 0
	dI = b + 108
	ao = w
	dJ = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	dK = 0
	V = Fn261(m, ao, dI, dJ, dK)
	a = m.M
	if U == dK {
		goto z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dL {
		goto z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dM
	if dM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	if V == 0 {
		goto x
	}
	H = m.Env.PySet_New(m, V)
	a = m.M
	if H != 0 {
		goto a2
	}
	s = 0
	bY = s
	ak = V
	bZ = s
	b0 = s
	b1 = s
	b2 = s
	b3 = 863
	b4 = s
	b5 = s
	b6 = s
	b7 = s
	b8 = s
A:
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	b9 = bY
	ca = bZ
	cb = b0
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	cj = b8
aa:
	aV = 0
	if b9 == aV {
		aX = ca
		g1 = cb
		g2 = cc
		g3 = cd
		g4 = ce
		aY = cf
		g5 = cg
		g6 = ch
		g7 = ci
		g8 = cj
		aZ = aV
		goto a3
	}
	aW = b9
	al = aV
	c9 = cg
	da = ca
	db = cb
	dc = cc
	dd = cd
	de = ce
	df = cf
	dg = ch
	dh = ci
	di = cj
	am = aV
	dj = aV
ab:
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gV {
		goto ac
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW
	if gW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	if am == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gZ {
		goto C
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g0
	if g0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	aX = da
	g1 = db
	g2 = dc
	g3 = dd
	g4 = de
	aY = df
	g5 = c9
	g6 = dg
	g7 = dh
	g8 = di
	aZ = dj
a3:
	if aX == 0 {
		goto D
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g9 {
		goto D
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ha
	if ha != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aY == 0 {
		goto E
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hb {
		goto E
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hc
	if hc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hd {
		goto F
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he
	if he != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	hf = g7
	hg = g1
	hh = g2
	hi = g3
	hj = g4
	hk = g5
	hl = g6
	hm = g8
a4:
	a0 = hf
	a1 = hk
	a2 = hg
	a3 = hh
	a4 = hi
	a5 = H
	a6 = hj
	a7 = hl
	a8 = hm
	goto a
a5:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto a6
	}
	h3 = m.G20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, dC, h4)
	a = m.M
	if h5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	dD = Fn278(m, ct)
	a = m.M
	if dD == 0 {
		goto x
	}
	w = dD
	goto y
g:
	du = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[8])))
	ct = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
	hY = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hX, ct, hY)
	a = m.M
	if an == 0 {
		goto a5
	}
	dv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dv {
		w = an
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dv + 1
	w = an
	goto y
U:
	switch l2 + -1 {
	case 0:
		cr = 0
		goto ad
	case 1:
		goto a7
	default:
		goto aT
	}
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dq
	if dq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto e
V:
	cp = 0
	hO = m.G1
	hP = Fn411(m, l3, l1+l2<<2, b+104, cp, b+120, l2, cm, hO+46824, cp)
	a = m.M
	if hP < cp {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dn != 0 {
		cq = dn
		goto a8
	}
	hQ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[21])))
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < do {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = do + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	cq = bk
a8:
	if l2 != 0 {
		p = cq
		goto g
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hR != 0 {
		p = cq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl + 46824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl + 107899
	hS = m.G16
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, bl+107279, b+80)
	a = m.M
	goto m
W:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dm + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	goto V
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dl {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dl + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	goto W
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ds {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ds + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	if cr != 0 {
		p = cr
		goto g
	}
	hV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[21])))
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dt {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dt + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	p = bo
	goto g
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dr {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dr + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	cr = bn
	goto ad
aU:
	dw = T + 8549
	goto aV
aW:
	dx = 1
	goto aX
aY:
	dy = T + 107899
	goto aZ
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dE + 1
bf:
	dF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dF + 1
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto ae
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	U = cv
	dI = b + 104
	ao = cu
	dJ = 2
	goto a1
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto af
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	dR = 0
	c = m.Env.PySet_New(m, H)
	a = m.M
	if c == 0 {
		W = 0
		a0 = W
		a1 = W
		a2 = W
		a3 = W
		a4 = W
		a5 = H
		a6 = 864
		a7 = W
		a8 = dR
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h8 = m.G11
	if dS == h8 {
		goto bh
	}
	h9 = m.G13
	if dS != h9 {
		goto bi
	}
bh:
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		k = p
		br = dT
		cw = dT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dU + 1
	dV = 0
	k = p
	br = dV
	cw = dV
ag:
	bs = 0
	g = bs
	h = bs
	i = bs
	x = cw
	j = bs
G:
	if br != 0 {
		goto bj
	}
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ib != ic {
		goto bk
	}
	if dX <= x {
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(id+x<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if dY < 1073741824 {
		cz = cx
		d0 = dY
		goto ah
	}
	cA = cx
ai:
	f = cA
	bA = x + 1
bl:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jk = m.G13
	if fI == jk {
		goto bm
	}
	jl = m.G11
	if fI != jl {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fJ != 5 {
		az = fJ
		goto aj
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fL {
		cW = fK
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fL + 1
	jm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = jm
bo:
	bC = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		cX = cW
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fM + 1
	jn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cX = jn
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fN {
		cY = cX
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fN + 1
	jo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cY = jo
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fO {
		fP = cY
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fO + 1
	jp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fP = jp
br:
	cZ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fQ <= 1073741823 {
		f0 = fQ
		f1 = bB
		f2 = bC
		f3 = bE
		f4 = bD
		c2 = cZ
		goto ak
	}
	aA = bB
	aB = bC
	aC = bE
	aD = bD
	aE = cZ
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		t = aA
		u = aB
		R = aC
		v = aD
		A = aE
		goto i
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 == 0 {
		gc = f
		gd = aA
		ge = aB
		gf = aC
		gg = aD
		gh = aE
		goto am
	}
	t = aA
	u = aB
	R = aC
	v = aD
	A = aE
i:
	if j == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gk {
		goto I
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gl
	if gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto K
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bK = m.Env.PyObject_VectorcallMethod(m, jG, b+104, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto ao
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if bK != 0 {
		goto bt
	}
	bL = 0
	bO = k
	bP = bL
	bQ = bL
	bR = A
	bS = v
	bT = u
	bU = 866
	bV = bL
	bW = t
	bX = bL
L:
	gS = 0
	aI = bO
	aJ = bP
	aK = c
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = bU
	aQ = bV
	aR = bW
	aS = gS
	aT = gS
	aU = bX
j:
	aW = aI
	al = aJ
	c9 = aK
	da = aL
	db = aM
	dc = aN
	dd = aO
	de = aP
	df = aQ
	dg = aR
	dh = aS
	di = aT
	am = aU
	dj = 0
	goto ab
M:
	c8 = 0
	bY = k
	ak = f
	bZ = c6
	b0 = g
	b1 = h
	b2 = i
	b3 = c7
	b4 = c8
	b5 = c
	b6 = j
	b7 = c8
	b8 = c8
	goto A
bi:
	bq = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bq == 0 {
		ap = 0
		a0 = ap
		a1 = c
		a2 = ap
		a3 = ap
		a4 = ap
		a5 = H
		a6 = 865
		a7 = ap
		a8 = dR
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	if dW != 0 {
		k = bq
		br = dW
		cw = -1
		goto ag
	}
	B = 0
	bO = bq
	bP = B
	bQ = B
	bR = B
	bS = B
	bT = B
	bU = 865
	bV = B
	bW = B
	bX = B
	goto L
bu:
	bO = k
	bP = aj
	bQ = ah
	bR = g
	bS = h
	bT = i
	bU = 865
	bV = c5
	bW = j
	bX = ai
	goto L
ap:
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto aq
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aW = k
	al = gO
	c9 = c
	da = gL
	db = g
	dc = h
	dd = i
	de = 865
	df = gM
	dg = j
	dh = 0
	di = 0
	am = gN
	dj = gP
	goto ab
b:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	jL = Fn281(m)
	a = m.M
	if jL != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	jM = m.G1
	jN = m.G34
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, jM+56102, b+64)
	a = m.M
bv:
	c5 = 0
	if E == c5 {
		goto bu
	}
	gL = ah
	gM = c5
	gN = ai
	gO = aj
	gP = 0
	goto ap
bw:
	c4 = 0
	b9 = k
	ca = 0
	cb = A
	cc = v
	cd = u
	ce = gI
	cf = c4
	cg = c
	ch = t
	ci = c4
	cj = c4
	goto aa
h:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	q = m.Env.PySequence_List(m, c)
	a = m.M
	if q != 0 {
		goto bx
	}
	d5 = 0
	a0 = d5
	a1 = c
	a2 = g
	a3 = h
	a4 = i
	a5 = H
	a6 = 869
	a7 = j
	a8 = d5
	goto a
bj:
	d1 = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if d1 != 0 {
		f = d1
		bA = x
		goto bl
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto h
	}
	ie = m.G15
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn276(m, d2, ig)
	a = m.M
	if ih != 0 {
		goto by
	}
	bt = 0
	bO = k
	bP = bt
	bQ = bt
	bR = g
	bS = h
	bT = i
	bU = 865
	bV = bt
	bW = j
	bX = bt
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(cz))) = d0 + 1
	cA = cz
	goto ai
bk:
	if dX <= x {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k+16+x<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dZ {
		cA = cy
		goto ai
	}
	cz = cy
	d0 = dZ
	goto ah
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bx:
	d6 = 0
	ii = m.Env.PyList_Sort(m, q)
	a = m.M
	if !(d6 <= ii) {
		aq = 0
		aI = q
		aJ = aq
		aK = c
		aL = aq
		aM = g
		aN = h
		aO = i
		aP = 869
		aQ = aq
		aR = j
		aS = aq
		aT = aq
		aU = d6
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	C = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == C {
		ac = C
		ax = C
		ad = C
		ae = C
		ay = C
		goto k
	}
	ij = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[6])))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		bu = cB
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[6])))
	bu = il
bz:
	n = m.Env.PySequence_List(m, q)
	a = m.M
	if n != 0 {
		goto bA
	}
	ea = 0
	ec = ea
	ed = ea
bB:
	ee = 0
	ac = bu
	ax = ee
	ad = ec
	ae = ed
	ay = ee
k:
	Fn236(m, ax)
	a = m.M
	Fn236(m, ay)
	a = m.M
	fH = 870
	cV = 0
	if ac == cV {
		b9 = l
		ca = ad
		cb = g
		cc = h
		cd = i
		ce = fH
		cf = ae
		cg = q
		ch = j
		ci = C
		cj = cV
		goto aa
	}
	bY = l
	ak = ac
	bZ = ad
	b0 = g
	b1 = h
	b2 = i
	b3 = fH
	b4 = ae
	b5 = q
	b6 = j
	b7 = C
	b8 = cV
	goto A
bC:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
	if ar == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	in = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= in {
		goto bD
	}
	ef = 0
	bw = bu
	au = ef
	av = ef
bE:
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eE {
		goto au
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	if eF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	eG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eG {
		goto av
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eH
	if eH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
av:
	if au == 0 {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if av == 0 {
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eK {
		goto P
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eL
	if eL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iN = m.G11
	if eM == iN {
		goto bF
	}
	iO = m.G13
	if eM != iO {
		goto bG
	}
bF:
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		eO = 0
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eN + 1
	eO = 0
bH:
	eQ = 0
	r = p
	cK = eO
bI:
	y = eQ
	z = 0
Q:
	if cK != 0 {
		goto bJ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iR = m.G11
	eR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if iQ != iR {
		goto bK
	}
	if eR <= y {
		goto l
	}
	iS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(iS+y<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if eS < 1073741824 {
		eU = eS
		cN = cL
		goto aw
	}
	cO = cL
ax:
	bz = y + 1
	e = cO
bL:
	if z == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	iW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[23])))
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e3 == 0 {
		goto bM
	}
	iY = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, e, e2)
	a = m.M
	J = iY
bN:
	if J != 0 {
		goto bO
	}
	cT = 872
	cU = 0
ay:
	fx = 0
	fy = fx
	fz = fx
	fA = cT
	fB = cU
bP:
	aI = r
	aJ = fy
	aK = q
	aL = fz
	aM = g
	aN = h
	aO = i
	aP = fA
	aQ = 0
	aR = j
	aS = l
	aT = e
	aU = fB
	goto j
bA:
	eb = 0
	im = m.Env.PyList_Sort(m, n)
	a = m.M
	if eb <= im {
		goto bC
	}
	ec = eb
	ed = n
	goto bB
bD:
	bv = 0
	cC = bu
	cD = bv
	cE = bv
	cG = bv
	cH = bv
	d = cC
	as = cD
	at = cE
	cF = cG
	eg = cH
bQ:
	io = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = *(*int32)(unsafe.Add(a, uint32(io+cF)))
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eh + 1
bR:
	if at == 0 {
		goto S
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bS:
	if as == 0 {
		goto T
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ip = m.G27
	iq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[24])))
	if en != ip {
		goto bT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI&1 == 0 {
		goto bU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eo {
		Z = X
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eo + 1
	Z = X
az:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = m.G27
	iB = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[24])))
	if ev != iA {
		goto bV
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cJ&1 == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		I = aa
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew + 1
	I = aa
aB:
	iL = m.Env.PyDict_SetItem(m, l, D, I)
	a = m.M
	if iL == 0 {
		goto bX
	}
	ac = Z
	ax = d
	ad = n
	ae = I
	ay = D
	goto k
bY:
	bw = Z
	au = d
	av = D
	goto bE
c:
	if Y != 0 {
		Z = Y
		goto az
	}
	ac = d
	ax = d
	ad = n
	ae = 0
	ay = D
	goto k
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ep != 0 {
		goto b0
	}
	es = er
b1:
	iz = m.Env.PyLong_FromLong(m, es+1)
	a = m.M
	Y = iz
	goto c
bT:
	iw = m.G25
	if en != iw {
		goto b2
	}
	jV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ix = m.Env.PyFloat_FromDouble(m, base.F64_add(jV, float64(1)))
	a = m.M
	Y = ix
	goto c
bU:
	ep = cI & 2
	eq = int32(uint32(cI) >> 3)
	if eq == 1 {
		goto bZ
	}
	if eq != 2 {
		goto b3
	}
	jR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hI = jR<<30 | jS
	if ep != 0 {
		goto b4
	}
	hJ = hI
b5:
	ir = m.Env.PyLong_FromLongLong(m, hJ+1)
	a = m.M
	Y = ir
	goto c
b3:
	is = m.G27
	it = *(*int32)(unsafe.Add(a, uint32(is)+48))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	Y = iv
	goto c
b4:
	hJ = 0 - hI
	goto b5
b2:
	iy = m.Env.PyNumber_Add(m, d, X)
	a = m.M
	Y = iy
	goto c
b0:
	es = 0 - er
	goto b1
d:
	if ab != 0 {
		I = ab
		goto aB
	}
	ac = Z
	ax = d
	ad = n
	ae = 0
	ay = D
	goto k
b6:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ex != 0 {
		goto b7
	}
	eA = ez
b8:
	iK = m.Env.PyLong_FromLong(m, eA+1)
	a = m.M
	ab = iK
	goto d
bV:
	iH = m.G25
	if ev != iH {
		goto b9
	}
	jW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	iI = m.Env.PyFloat_FromDouble(m, base.F64_add(jW, float64(1)))
	a = m.M
	ab = iI
	goto d
bW:
	ex = cJ & 2
	ey = int32(uint32(cJ) >> 3)
	if ey == 1 {
		goto b6
	}
	if ey != 2 {
		goto ca
	}
	jT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hK = jT<<30 | jU
	if ex != 0 {
		goto cb
	}
	hL = hK
cc:
	iC = m.Env.PyLong_FromLongLong(m, hL+1)
	a = m.M
	ab = iC
	goto d
ca:
	iD = m.G27
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+48))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	ab = iG
	goto d
cb:
	hL = 0 - hK
	goto cc
b9:
	iJ = m.Env.PyNumber_Add(m, d, aa)
	a = m.M
	ab = iJ
	goto d
b7:
	eA = 0 - ez
	goto b8
bX:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	eD = eg + 1
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eD < iM {
		cC = Z
		cD = d
		cE = D
		cG = cF + 4
		cH = eD
		d = cC
		as = cD
		at = cE
		cF = cG
		eg = cH
		goto bQ
	}
	goto bY
bG:
	bx = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bx == 0 {
		hf = l
		hg = g
		hh = h
		hi = i
		hj = 871
		hk = q
		hl = j
		hm = 0
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	if eP != 0 {
		eQ = -1
		r = bx
		cK = eP
		goto bI
	}
	aw = 0
	aI = bx
	aJ = aw
	aK = q
	aL = aw
	aM = g
	aN = h
	aO = i
	aP = 871
	aQ = aw
	aR = j
	aS = l
	aT = aw
	aU = aw
	goto j
aD:
	bY = r
	ak = fE
	bZ = fF
	b0 = g
	b1 = h
	b2 = i
	b3 = fG
	b4 = 0
	b5 = q
	b6 = j
	b7 = l
	b8 = e
	goto A
aE:
	fE = fC
	fF = 0
	fG = fD
	goto aD
cd:
	fy = 0
	fz = cQ
	fA = cR
	fB = cS
	goto bP
l:
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aF:
	eZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eZ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eZ + 1
ce:
	a9 = l
	ba = l
	bb = q
	S = b
	bc = g
	bd = h
	be = i
	bf = H
	bg = j
	bh = z
	goto X
bJ:
	eV = m.T0[cK].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eV != 0 {
		bz = y
		e = eV
		goto bL
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	iT = m.G15
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn276(m, eW, iU)
	a = m.M
	if iV != 0 {
		goto cf
	}
	by = 0
	aI = r
	aJ = by
	aK = q
	aL = by
	aM = g
	aN = h
	aO = i
	aP = 871
	aQ = by
	aR = j
	aS = l
	aT = z
	aU = by
	goto j
aw:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	cO = cN
	goto ax
bK:
	if eR <= y {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r+16+y<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eT {
		cO = cM
		goto ax
	}
	eU = eT
	cN = cM
	goto aw
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bM:
	iZ = m.Env.PyObject_GetAttr(m, e, e2)
	a = m.M
	J = iZ
	goto bN
bO:
	K = Fn260(m, l, J)
	a = m.M
	if K == 0 {
		fC = J
		fD = 872
		goto aE
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto aG
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	i0 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[25])))
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(i1)+76))
	if e7 == 0 {
		goto cg
	}
	i2 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, e, e6, K)
	a = m.M
	e8 = i2
ch:
	e9 = 0
	if e9 <= e8 {
		goto ci
	}
	cQ = K
	cR = 872
	cS = e9
aH:
	goto cd
cg:
	i3 = m.Env.PyObject_SetAttr(m, e, e6, K)
	a = m.M
	e8 = i3
	goto ch
ci:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	i4 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[26])))
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if fd == 0 {
		goto cj
	}
	i6 = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, e, fc)
	a = m.M
	L = i6
ck:
	fe = 873
	cP = 0
	if L == cP {
		cT = fe
		cU = cP
		goto ay
	}
	N = Fn260(m, l, L)
	a = m.M
	if N == 0 {
		cQ = L
		cR = fe
		cS = cP
		goto aH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aJ:
	i8 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[27])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(i9)+76))
	if fi == 0 {
		goto cl
	}
	ja = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, e, fh, N)
	a = m.M
	fj = ja
cm:
	fk = 0
	if fk <= fj {
		goto cn
	}
	fE = N
	fF = fk
	fG = 873
	goto aD
cj:
	i7 = m.Env.PyObject_GetAttr(m, e, fc)
	a = m.M
	L = i7
	goto ck
cl:
	jb = m.Env.PyObject_SetAttr(m, e, fh, N)
	a = m.M
	fj = jb
	goto cm
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aK
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	jc = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[28])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fo == 0 {
		goto co
	}
	je = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, e, fn)
	a = m.M
	O = je
cp:
	if O != 0 {
		goto cq
	}
	cT = 874
	cU = 0
	goto ay
co:
	jf = m.Env.PyObject_GetAttr(m, e, fn)
	a = m.M
	O = jf
	goto cp
cq:
	P = Fn260(m, l, O)
	a = m.M
	if P == 0 {
		fC = O
		fD = 874
		goto aE
	}
	fp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fp {
		goto aL
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fq
	if fq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	jg = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[29])))
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jh)+76))
	if fs == 0 {
		goto cr
	}
	ji = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, e, fr, P)
	a = m.M
	ft = ji
cs:
	fu = 0
	if fu <= ft {
		goto ct
	}
	cQ = P
	cR = 874
	cS = fu
	goto aH
cr:
	jj = m.Env.PyObject_SetAttr(m, e, fr, P)
	a = m.M
	ft = jj
	goto cs
ct:
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		y = bz
		z = e
		goto Q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw != 0 {
		y = bz
		z = e
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = bz
	z = e
	goto Q
am:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	t = gd
	u = ge
	R = gf
	v = gg
	A = gh
	goto i
cu:
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(jy)+112))
	E = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E != 0 {
		goto cv
	}
	bJ = 0
	ah = bJ
	aG = jx + 29282
	ai = bJ
	aj = bJ
	aH = bJ
	goto b
aN:
	c6 = 0
	c7 = 865
	goto M
bn:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o != 0 {
		goto cu
	}
	goto aN
ak:
	*(*int32)(unsafe.Add(a, uint32(c2))) = f0 + 1
	aA = f1
	aB = f2
	aC = f3
	aD = f4
	aE = c2
	goto al
cw:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fV {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fV + 1
cx:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fW + 1
cy:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fX + 1
cz:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fY + 1
cA:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= fZ {
		aA = bF
		aB = bG
		aC = bI
		aD = bH
		aE = c1
		goto al
	}
	f0 = fZ
	f1 = bF
	f2 = bG
	f3 = bI
	f4 = bH
	c2 = c1
	goto ak
aj:
	if az < 6 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	jq = m.G1
	jr = m.G34
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+107363, b+32)
	a = m.M
	goto aN
bm:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fR == 5 {
		goto cw
	}
	az = fR
	goto aj
cB:
	c0 = 0
	fS = 865
	if az < c0 {
		c6 = c0
		c7 = fS
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	fT = m.G1
	if az == 1 {
		goto cC
	}
	fU = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT + fU
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fT+56102, b+48)
	a = m.M
	c6 = c0
	c7 = fS
	goto M
cC:
	fU = 107899
	goto cD
cv:
	jz = m.G1
	c3 = 0
	F = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if F == 0 {
		f9 = 0
		ah = c3
		aG = jz + 107899
		ai = f9
		aj = f9
		aH = 1
		goto b
	}
	jA = m.G1
	Q = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		ah = c3
		aG = jA + 29282
		ai = F
		aj = 0
		aH = 2
		goto b
	}
	jB = m.G1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ag == 0 {
		ah = c3
		aG = jB + 29282
		ai = F
		aj = Q
		aH = 3
		goto b
	}
	jC = m.G1
	aF = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aF == 0 {
		ah = ag
		aG = jC + 29282
		ai = F
		aj = Q
		aH = 4
		goto b
	}
	jD = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jE = Fn409(m, jD, 5)
	a = m.M
	if !(0 <= jE) {
		gL = ag
		gM = aF
		gN = F
		gO = Q
		gP = o
		goto ap
	}
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ga {
		t = E
		u = F
		R = ag
		v = Q
		A = aF
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gb
	if gb != 0 {
		t = E
		u = F
		R = ag
		v = Q
		A = aF
		goto i
	}
	gc = o
	gd = E
	ge = F
	gf = ag
	gg = Q
	gh = aF
	goto am
bt:
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aO
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aO:
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bM = m.Env.PyObject_VectorcallMethod(m, jI, b+104, int32(-2147483646), int32(0))
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto aP
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	if bM != 0 {
		goto cF
	}
	gI = 867
cG:
	goto bw
cF:
	gB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aQ:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gD + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bN = m.Env.PyObject_VectorcallMethod(m, jK, b+104, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	if bN == 0 {
		gI = 868
		goto cG
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gG {
		g = A
		h = v
		i = u
		x = bA
		j = t
		goto G
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gH
	if gH != 0 {
		g = A
		h = v
		i = u
		x = bA
		j = t
		goto G
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	g = A
	h = v
	i = u
	x = bA
	j = t
	goto G
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jE = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 50855
	gN = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gN
	if -1 < l2 {
		goto aJ
	}
	cE = as + 8549
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	if -1 < l2 {
		goto aL
	}
	cF = as + 29282
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, as+107279, b)
	a = m.M
d:
	gI = m.G1
	Fn277(m, gI+50786, 1146, gI+2009)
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[31])))
	cK = 0
	p = Fn255(m, gS, cK, cK)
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
	Fn277(m, gr+50786, aA, gr+2009)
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
	gM = Fn411(m, l3, l1+l2<<2, b+48, b2, b+44, l2, b0, gL+50855, b2)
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
	cE = as + 7868
	goto aK
aL:
	cF = as + 107899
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[32])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[33])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[34])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[35])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[36])))
	g3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[37])))
	g4 = m.Env.PyDict_SetItem(m, y, g2, g3)
	a = m.M
	if g4 < at {
		l = at
		n = g
		o = Y
		goto a
	}
	g5 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[38])))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if cU == 0 {
		goto aZ
	}
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+14230)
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
	hb = m.G24
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+53532)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[33])))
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
	hh = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
	hi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[35])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[36])))
	hl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[39])))
	hm = m.Env.PyDict_SetItem(m, z, hk, hl)
	a = m.M
	if hm < b8 {
		v = b8
		w = i
		x = au
		goto b
	}
	hn = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[40])))
	ho = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ho)+64))
	if c9 == 0 {
		goto a2
	}
	hp = m.G1
	hq = m.Env.Py_EnterRecursiveCall(m, hp+14230)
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
	dh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[33])))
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
	ht = m.G24
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+53532)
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
	hz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[34])))
	hA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[36])))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[41])))
	hE = m.Env.PyDict_SetItem(m, A, hC, hD)
	a = m.M
	if hE < av {
		l = av
		n = h
		o = Z
		goto a
	}
	hF = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[42])))
	hG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hG)+64))
	if dn == 0 {
		goto a8
	}
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+14230)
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
	hL = m.G24
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+53532)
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
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[33])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[35])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[36])))
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[43])))
	hW = m.Env.PyDict_SetItem(m, O, hU, hV)
	a = m.M
	if hW < cc {
		v = cc
		w = t
		x = aD
		goto b
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[44])))
	aE = Fn269(m, t, hY, O)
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
	hZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[48])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[33])))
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
	P = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[49])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[50])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[45])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[47])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[51])))
	ed = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ed {
		aI = ce
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ed + 1
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[51])))
	aI = is
bp:
	cf = 1162
	cg = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[15])))
	Q = Fn259(m, iu)
	a = m.M
	if Q == cg {
		goto ah
	}
	iv = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[52])))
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
	ie = m.G33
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
	d9 = Fn284(m, ip)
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
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[53])))
	H = Fn259(m, jk)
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
	fc = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[54])))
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
	Fn236(m, cn)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	Fn236(m, aw)
	a = m.M
	Fn236(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	jd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	je = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn420(m, be, jd, je, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	e8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8 + 74521
	jg = m.G43
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, e8+10711, b+32)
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
	jb = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[56])))
	G = Fn261(m, jc, b+48|4, -2147483645, bh)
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
	eu = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[45])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[57])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[58])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[45])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	s = Fn261(m, iO, b+52, -2147483646, cj)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[61])))
	q = Fn536(m, s, iQ)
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[62])))
	C = Fn536(m, s, iS)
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
	k = Fn261(m, aK, eI, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	Fn236(m, cl)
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
	Fn418(m, be, b+80, b+76, b+72)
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[58])))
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
	Fn277(m, eU+50786, 1166, eU+2009)
	a = m.M
	Fn423(m, be, b+84, b+92, b+88)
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
	D = Fn269(m, q, aL, 0)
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
	iX = m.G26
	if D == iX {
		goto av
	}
	iY = m.G14
	if D == iY {
		goto av
	}
	iZ = m.G5
	if D != iZ {
		goto b7
	}
av:
	i0 = m.G26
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
	Fn306(m, i2, cn, aw, co)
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
	Fn420(m, be, i3, i4, i5)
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
	Fn236(m, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn236(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn236(m, i8)
	a = m.M
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[63])))
	aN = Fn269(m, q, ja, aM)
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
	fe = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[64])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[65])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[66])))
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
	Fn236(m, bk)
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
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iU = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV + 54268
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV + 107899
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, aV+107279, b+128)
	a = m.M
b:
	fR = m.G1
	Fn780(m, fR+54241, 2087, fR+2244)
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
	Fn780(m, fI+54241, be, fI+2244)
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
	Fn780(m, fs+54241, g, fs+2244)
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[70])))
	y = Fn769(m, ge)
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
	Fn780(m, ch+54241, 2090, ch+2244)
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
	d = Fn772(m, ad, b8, b9)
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
	f9 = m.G26
	if c == f9 {
		goto M
	}
	ga = m.G14
	if c == ga {
		goto M
	}
	gb = m.G5
	if c != gb {
		goto aV
	}
M:
	gc = m.G26
	ci = base.B2i32(c == gc)
	goto K
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, b2, f5)
	a = m.M
	if f6 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn783(m, bn)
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
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[68])))
	bn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[69])))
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
	fV = Fn927(m, l3, l1+l2<<2, b+184, bm, b+180, l2, bk, fU+54268, bm)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT + 54268
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT + 107899
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aT+107279, b+160)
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
	j = Fn948(m, c, bt, bt)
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
	cj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[71])))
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
	S = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[72])))
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[73])))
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
	gm = m.G33
	if cr == gm {
		goto a9
	}
	gn = m.G5
	if z != gn {
		cs = m.G1
		gp = *(*int32)(unsafe.Add(a, uint32(cr)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cs + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
		gq = m.G16
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, cs+29047, b)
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
	af = Fn772(m, ae, cy, cz)
	a = m.M
	Fn746(m, bs)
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
	Fn815(m, af, cE, cE)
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
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[74])))
	if j == cI {
		aX = cH
		goto y
	}
	gw = m.G5
	if j == gw {
		goto T
	}
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gy = m.G33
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[70])))
	A = Fn769(m, gK)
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
	cP = Fn963(m, gI)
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
	g0 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[68])))
	by = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[75])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[76])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if dk == 0 {
		goto bu
	}
	bz = 2098
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+14230)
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
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[71])))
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
	T = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[77])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cW + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[73])))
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
	gS = m.G33
	if c0 == gS {
		goto bA
	}
	gT = m.G5
	if B != gT {
		c1 = m.G1
		gU = *(*int32)(unsafe.Add(a, uint32(c0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
		gV = m.G16
		gW = *(*int32)(unsafe.Add(a, uint32(gV)))
		gX = m.Env.PyErr_Format(m, gW, c1+29047, b+112)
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
	ak = Fn772(m, aj, c6, c7)
	a = m.M
	Fn746(m, bx)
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
	Fn815(m, ak, dc, dc)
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
	g2 = m.G20
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dh, g3)
	a = m.M
	if g4 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	di = Fn783(m, by)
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
	he = m.G11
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
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+72199, b+16)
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
	hb = m.G24
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+53532)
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[78])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[79])))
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
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[68])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[80])))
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
	l = Fn772(m, ao, dL, dM)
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
	hs = m.G20
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, dF, ht)
	a = m.M
	if hu == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dG = Fn783(m, bC)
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
	hx = m.G13
	if dR == hx {
		goto bR
	}
	hy = m.G11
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
	hL = m.G11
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
	hQ = m.G26
	if e == hQ {
		goto au
	}
	hR = m.G14
	if e == hR {
		goto au
	}
	hS = m.G5
	if e != hS {
		goto bW
	}
au:
	hT = m.G26
	em = base.B2i32(e == hT)
bX:
	if em == 0 {
		goto bY
	}
	at = 0
	k = Fn948(m, e, at, at)
	a = m.M
	if k == at {
		goto av
	}
	hU = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[81])))
	if k == en {
		a5 = at
		goto A
	}
	hV = m.G5
	if k == hV {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hX = m.G33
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
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[70])))
	C = Fn769(m, h9)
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
	iQ = Fn1035(m)
	a = m.M
	if iQ != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = m.G1
	if F != 0 {
		goto b8
	}
	fk = 29282
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fj + fk
	iR = m.G34
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, fj+56102, b+96)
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
	hB = m.G34
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+107363, b+64)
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
	d0 = 29282
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ + d0
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dZ+56102, b+80)
	a = m.M
	bS = bG
	bT = dY
	goto B
cf:
	d0 = 107899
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
	hJ = Fn1038(m, hI, 2)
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
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[78])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[68])))
	bO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[75])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[82])))
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+64))
	if eZ == 0 {
		goto ci
	}
	bP = 2106
	ix = m.G1
	iy = m.Env.Py_EnterRecursiveCall(m, ix+14230)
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
	eu = Fn963(m, h7)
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
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[71])))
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
	V = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[83])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eC + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[73])))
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
	ii = m.G33
	if eF == ii {
		goto cv
	}
	ij = m.G5
	if D != ij {
		eG = m.G1
		ik = *(*int32)(unsafe.Add(a, uint32(eF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = ik
		il = m.G16
		im = *(*int32)(unsafe.Add(a, uint32(il)))
		in = m.Env.PyErr_Format(m, im, eG+29047, b+32)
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
	ax = Fn772(m, aw, eL, eM)
	a = m.M
	Fn746(m, bN)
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
	Fn815(m, ax, eR, eR)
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
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, eW, it)
	a = m.M
	if iu == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eX = Fn783(m, bO)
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
	iE = m.G11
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
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, iK+72199, b+48)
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
	iB = m.G24
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	m.Env.PyErr_SetString(m, iC, iA+53532)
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
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[78])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[79])))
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
	fk = 107899
	goto b9
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, P, fr, ar, aP, aQ, bH, aR, bI, aS, bJ, aT, bK, aU, bL int32
	var aV, bM, aW, bN, aX, bO, aY, bP, aZ, bQ, a0, fs, ft, bR, fu, as int32
	var bS, Q, bT, fv, bU, fw, bV, R, bW, fx, bX, fy, bY, S, bZ, fz int32
	var b0, fA, b1, T, b2, fB, b3, fC, b4, U, b5, fD, b6, fE, b7, V int32
	var fF, a1, fG, a2, fH, a3, fI, a4, b8, a5, b9, a6, ca, a7, cb, a8 int32
	var cc, a9, cd, ba, ce, bb, cf, bc, cg, bd, ch, ci, fJ, at, cj, be int32
	var ck, fK, cl, fL, cm, bf, cn, fM, co, fN, cp, bg, cq, fO, cr, fP int32
	var cs, bh, ct, fQ, cu, fR, cv, bi, cw, fS, cx, fT, cy, Z, fU, cz int32
	var cA, fV, fW, fX, d, C, D, E, F, G, fY, fZ, h, c, cB, cC int32
	var f0, bj, f1, aa, cD, cE, f2, f3, f4, cF, n, f5, f6, bk, bl, cG int32
	var cH, cI, cJ, ab, W, cK, cL, au, cM, cN, cO, cP, cQ, cR, f7, ac int32
	var f8, f9, bm, ga, gb, gc, gd, cS, o, ge, gf, gg, gh, gi, bn, cT int32
	var cU, cV, cW, gj, bo, gk, ad, cX, cY, gl, gm, gn, cZ, gp, ae, gq int32
	var gr, bp, gs, gt, gu, gv, c0, p, gw, gx, gy, gz, gA, bq, c1, c2 int32
	var c3, c4, gB, br, gC, af, c5, c6, gD, gE, gF, c7, gG, ag, gH, gI int32
	var bs, gJ, gK, gL, gM, c8, q, gN, gO, gP, gQ, gR, bt, c9, da, db int32
	var dc, dd, gS, gT, av, de, df, dg, dh, bu, di, aw, gU, ah, gV, gW int32
	var bv, gX, gY, gZ, g0, dj, r, g1, g2, g3, g4, g5, bw, dk, dl, dm int32
	var g6, g7, g8, dn, do, dp, ai, dq, g9, dr, ha, ds, hb, hc, i, hd int32
	var dt, he, du, bx, hf, hg, dv, hh, hi, hj, hk, dw, ax, dx, dy, dz int32
	var dA, s, t, dB, dC, u, hl, dD, hm, dE, hn, ho, v, dF, dG, hp int32
	var hq, by, bz, dH, dI, dJ, dK, X, H, dL, dM, hr, dN, hs, I, dO int32
	var k, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, ht, hu int32
	var ay, d2, d3, d4, d5, w, hv, d6, hw, d7, hx, hy, j, d8, d9, hz int32
	var ea, hA, eb, hB, hC, x, hD, ec, hE, ed, hF, hG, y, ee, ef, hH int32
	var hI, az, J, eg, eh, ei, ej, hJ, ek, bA, hK, el, em, K, aj, ak int32
	var en, eo, l, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, hL int32
	var hM, aA, eB, eC, eD, eE, aB, aC, g, eF, hN, hO, aD, eG, eH, eI int32
	var eJ, hP, hQ, hR, eK, hS, bB, hT, al, eL, eM, hU, hV, hW, eN, z int32
	var hX, hY, bC, bD, eO, eP, eQ, eR, Y, eS, am, eT, aE, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aF, an, ao, aG, e7, e8 int32
	var aH, aI, aJ, L, N, O, e9, fa, A, B, fb, fc, fd, fe, e, f int32
	var ff, ap, bE, fg, fh, bF, aK, fi, fj, fk, aL, aM, hZ, h0, h1, aN int32
	var bG, aO, fl, fm, fn, fo, fp int32
	var aq, h2, h3, h4, h5, h6 int64
	_, _, _ = fU, fX, h1
	fq = m.G0
	b = fq - 160
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	h2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == 0 {
		goto A
	}
	ar = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < ar {
		aN = ar
		goto m
	}
	if aP == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 10156
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 29282
	fU = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aP
	}
	cz = Z + 7868
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if l2 < 4 {
		goto aR
	}
	cA = 10
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, Z+107279, b)
	a = m.M
	aN = 0
m:
	bG = aN
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(b+112+bG)))
	if aO == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	fn = bG + 4
	if fn != 40 {
		bG = fn
		goto aT
	}
	fo = m.G1
	Fn1659(m, fo+10135, 220, fo+2352)
	a = m.M
	fp = 0
aU:
	m.G0 = b + 160
	return fp
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 10156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 29282
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, aM+107279, b+32)
	a = m.M
	aN = ar
	goto m
c:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[91])))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[92])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if aa == 0 {
		goto aW
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		n = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
	n = aa
L:
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aX
	}
	ab = n
	W = 0
	cK = b + 64 | 4
	cL = -2147483644
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	au = Fn1658(m, ab, cK, cL)
	a = m.M
	if W == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	if au != 0 {
		goto aZ
	}
	e = c
	f = 223
a:
	ff = m.G1
	Fn1659(m, ff+10135, f, ff+2352)
	a = m.M
	ap = e
	bE = 0
N:
	fg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	bF = 0
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(b+112+bF)))
	if aK == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	fk = bF + 4
	if fk != 40 {
		bF = fk
		goto a0
	}
	fp = bE
	goto aU
A:
	switch l2 + -4 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto a1
	default:
		goto aO
	}
B:
	a0 = 0
	fs = m.G1
	ft = Fn1705(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aP, fs+10156, a0)
	a = m.M
	if ft < a0 {
		aN = ar
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bR != 0 {
		Q = bR
		goto a2
	}
	fu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[90])))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	Q = as
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bT != 0 {
		R = bT
		goto a4
	}
	fv = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bU {
		goto a5
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bU + 1
a5:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	R = bV
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		S = bW
		goto a6
	}
	fx = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < bX {
		goto a7
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = bX + 1
a7:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	S = bY
a6:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		T = bZ
		goto a8
	}
	fz = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b0 {
		goto a9
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b0 + 1
a9:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	T = b1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		U = b2
		goto ba
	}
	fB = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b3 {
		goto bb
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b3 + 1
bb:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b4
	U = b4
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b5 != 0 {
		V = b5
		goto bc
	}
	fD = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b6 {
		goto bd
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = b6 + 1
bd:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	V = b7
bc:
	if 3 < uint32(l2) {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fF != 0 {
		goto be
	}
	aL = l2
	goto f
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto B
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	goto C
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	goto D
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	goto E
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto F
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto G
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto H
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto J
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	goto K
be:
	a1 = l2 + 1
	if a1 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+112+a1<<2)))
	if fG == 0 {
		aL = a1
		goto f
	}
	a2 = l2 + 2
	if a2 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b+112+a2<<2)))
	if fH == 0 {
		aL = a2
		goto f
	}
	a3 = l2 + 3
	if a3 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b+112+a3<<2)))
	if fI == 0 {
		aL = a3
		goto f
	}
	d = Q
	C = V
	D = R
	E = S
	F = T
	G = U
	goto c
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ch {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		be = ci
		goto bt
	}
	fJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[90])))
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	be = at
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ck != 0 {
		bf = ck
		goto bv
	}
	fK = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cl {
		goto bw
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cl + 1
bw:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	bf = cm
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cn != 0 {
		bg = cn
		goto bx
	}
	fM = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < co {
		goto by
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = co + 1
by:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	bg = cp
bx:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq != 0 {
		bh = cq
		goto bz
	}
	fO = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cr {
		goto bA
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cr + 1
bA:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	bh = cs
bz:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ct != 0 {
		bi = ct
		goto bB
	}
	fQ = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cu {
		goto bC
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cu + 1
bC:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	bi = cv
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cw != 0 {
		d = be
		C = cw
		D = bf
		E = bg
		F = bh
		G = bi
		goto c
	}
	fS = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cx {
		goto bD
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cx + 1
bD:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cy
	d = be
	C = cy
	D = bf
	E = bg
	F = bh
	G = bi
	goto c
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	goto P
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	goto Q
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cb {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cb + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	goto R
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ca {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ca + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	goto S
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b9 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	goto T
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	goto U
aP:
	cz = Z + 8549
	goto aQ
aR:
	cA = 4
	goto aS
aW:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto V
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cE, f3)
	a = m.M
	if f4 != 0 {
		goto bK
	}
	e = c
	f = 223
	goto a
V:
	cF = Fn1665(m, bj)
	a = m.M
	if cF != 0 {
		n = cF
		goto L
	}
	e = c
	f = 223
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aX:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cG + 1
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cH + 1
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ab = bk
	W = bl
	cK = b + 64
	cL = 5
	goto aY
aZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[90])))
	f8 = m.G5
	if ac != f8 {
		goto bN
	}
	f9 = m.G5
	if d != f9 {
		goto g
	}
q:
	cW = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[91])))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[93])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ad == 0 {
		goto bO
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		w = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
	w = ad
Y:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[94])))
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bP
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	j = hx
bQ:
	if j != 0 {
		goto bR
	}
	e5 = w
	e6 = 0
bS:
	aF = e5
	an = 225
	ao = e6
bT:
	aG = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	if ao != 0 {
		L = aG
		N = an
		O = ao
		goto e
	}
	A = aG
	B = an
h:
	if A == 0 {
		e = c
		f = B
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		e = c
		f = B
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		e = c
		f = B
		goto a
	}
	fd = A
	fe = B
bU:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	e = c
	f = fe
	goto a
e:
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		A = L
		B = N
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fa
	if fa != 0 {
		A = L
		B = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = L
	B = N
	goto h
r:
	if aJ == 0 {
		A = aH
		B = aI
		goto h
	}
	L = aH
	N = aI
	O = aJ
	goto e
s:
	e = g
	f = 239
	goto a
bV:
	L = y
	N = 225
	O = j
	goto e
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = y
	N = 225
	O = az
	goto e
b:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aD = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if aD != 0 {
		goto bY
	}
	e = g
	f = 237
	goto a
i:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	g = aC
	goto b
bZ:
	gp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[96])))
	gq = m.G5
	if ae != gq {
		goto b0
	}
	gr = m.G5
	if d != gr {
		goto j
	}
t:
	c4 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[93])))
	gC = *(*int32)(unsafe.Add(a, uint32(br)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gB, br, gC)
	a = m.M
	if af == 0 {
		goto b1
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c5 {
		u = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c5 + 1
	u = af
ab:
	hl = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[97])))
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dE == 0 {
		goto b2
	}
	hn = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, u, dD)
	a = m.M
	v = hn
b3:
	if v != 0 {
		goto b4
	}
	aF = u
	an = 231
	ao = 0
	goto bT
ac:
	if cV == 0 {
		goto bZ
	}
	goto q
g:
	cS = 224
	o = m.Env.PyObject_RichCompare(m, d, ac, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = cS
		goto a
	}
	ge = m.G26
	if o == ge {
		goto ad
	}
	gf = m.G14
	if o == gf {
		goto ad
	}
	gg = m.G5
	if o != gg {
		goto b5
	}
ad:
	gh = m.G26
	bn = base.B2i32(o == gh)
b6:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	if bn < 0 {
		e = c
		f = cS
		goto a
	}
	cV = bn
	goto ac
bN:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G25
	if bm == ga {
		goto g
	}
	gb = m.G27
	if bm != gb {
		goto b7
	}
	if d == ac {
		goto q
	}
	goto g
b7:
	gc = m.G33
	if bm != gc {
		goto g
	}
	if d == ac {
		goto q
	}
	gd = m.Env.PyUnicode_Equal(m, d, ac)
	a = m.M
	cV = base.B2i32(gd != 0)
	goto ac
b5:
	gi = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bn = gi
	goto b6
bO:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cY, gm)
	a = m.M
	if gn != 0 {
		goto b8
	}
	e = c
	f = 225
	goto a
af:
	cZ = Fn1665(m, bo)
	a = m.M
	if cZ != 0 {
		w = cZ
		goto Y
	}
	e = c
	f = 225
	goto a
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
b9:
	gG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[98])))
	gH = m.G5
	if ag != gH {
		goto ca
	}
	gI = m.G5
	if d != gI {
		goto k
	}
u:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cb:
	dd = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gT, b+64, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if av != 0 {
		goto cc
	}
	e = c
	f = 234
	goto a
ah:
	if c3 == 0 {
		goto b9
	}
	goto t
j:
	c0 = 227
	p = m.Env.PyObject_RichCompare(m, d, ae, int32(2))
	a = m.M
	if p == 0 {
		e = c
		f = c0
		goto a
	}
	gw = m.G26
	if p == gw {
		goto ai
	}
	gx = m.G14
	if p == gx {
		goto ai
	}
	gy = m.G5
	if p != gy {
		goto cd
	}
ai:
	gz = m.G26
	bq = base.B2i32(p == gz)
ce:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	if bq < 0 {
		e = c
		f = c0
		goto a
	}
	c3 = bq
	goto ah
b0:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G25
	if bp == gs {
		goto j
	}
	gt = m.G27
	if bp != gt {
		goto cf
	}
	if d == ae {
		goto t
	}
	goto j
cf:
	gu = m.G33
	if bp != gu {
		goto j
	}
	if d == ae {
		goto t
	}
	gv = m.Env.PyUnicode_Equal(m, d, ae)
	a = m.M
	c3 = base.B2i32(gv != 0)
	goto ah
cd:
	gA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bq = gA
	goto ce
b1:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ak
	}
	gD = m.G20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c6, gE)
	a = m.M
	if gF != 0 {
		goto cg
	}
	e = c
	f = 231
	goto a
ak:
	c7 = Fn1665(m, br)
	a = m.M
	if c7 != 0 {
		u = c7
		goto ab
	}
	e = c
	f = 231
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ch:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		aw = bu
		goto ci
	}
	di = bu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	aw = di
ci:
	gU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[101])))
	gV = m.G5
	if ah != gV {
		goto cj
	}
	gW = m.G5
	if d != gW {
		goto l
	}
	ai = aw
v:
	if 1073741823 < ai {
		goto w
	}
	dq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g9 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[100])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if ds == 0 {
		goto ck
	}
	hb = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, c, dr)
	a = m.M
	i = hb
cl:
	if i != 0 {
		goto cm
	}
	e = c
	f = 236
	goto a
al:
	if db == 0 {
		goto ch
	}
	goto u
k:
	c8 = 233
	q = m.Env.PyObject_RichCompare(m, d, ag, int32(2))
	a = m.M
	if q == 0 {
		e = c
		f = c8
		goto a
	}
	gN = m.G26
	if q == gN {
		goto am
	}
	gO = m.G14
	if q == gO {
		goto am
	}
	gP = m.G5
	if q != gP {
		goto cn
	}
am:
	gQ = m.G26
	bt = base.B2i32(q == gQ)
co:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if bt < 0 {
		e = c
		f = c8
		goto a
	}
	db = bt
	goto al
ca:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gJ = m.G25
	if bs == gJ {
		goto k
	}
	gK = m.G27
	if bs != gK {
		goto cp
	}
	if d == ag {
		goto u
	}
	goto k
cp:
	gL = m.G33
	if bs != gL {
		goto k
	}
	if d == ag {
		goto u
	}
	gM = m.Env.PyUnicode_Equal(m, d, ag)
	a = m.M
	db = base.B2i32(gM != 0)
	goto al
cn:
	gR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bt = gR
	goto co
cc:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		g = av
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh == 0 {
		aB = c
		aC = av
		goto i
	}
	g = av
	goto b
d:
	dB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dB {
		e = c
		f = t
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dC
	if dC == 0 {
		fd = s
		fe = t
		goto bU
	}
	e = c
	f = t
	goto a
ao:
	if dm == 0 {
		goto cq
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = g6
	goto v
l:
	dj = 235
	r = m.Env.PyObject_RichCompare(m, d, ah, int32(2))
	a = m.M
	if r != 0 {
		goto cr
	}
	s = d
	t = dj
	goto d
cj:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G25
	if bv == gX {
		goto l
	}
	gY = m.G27
	if bv != gY {
		goto cs
	}
	if d == ah {
		ai = aw
		goto v
	}
	goto l
cs:
	gZ = m.G33
	if bv != gZ {
		goto l
	}
	if d == ah {
		ai = aw
		goto v
	}
	g0 = m.Env.PyUnicode_Equal(m, d, ah)
	a = m.M
	dm = base.B2i32(g0 != 0)
	goto ao
cr:
	g1 = m.G26
	if r == g1 {
		goto ap
	}
	g2 = m.G14
	if r == g2 {
		goto ap
	}
	g3 = m.G5
	if r != g3 {
		goto ct
	}
ap:
	g4 = m.G26
	bw = base.B2i32(r == g4)
cu:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	if 0 <= bw {
		dm = bw
		goto ao
	}
	s = d
	t = dj
	goto d
ct:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = g5
	goto cu
cq:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[102])))
	dn = Fn1724(m, d, g8)
	a = m.M
	if !(0 <= dn) {
		s = d
		t = 235
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	if dn != 0 {
		goto w
	}
	g = c
	goto b
ck:
	hc = m.Env.PyObject_GetAttr(m, c, dr)
	a = m.M
	i = hc
	goto cl
cm:
	hd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[103])))
	he = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if du == 0 {
		goto cv
	}
	bx = 236
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+14230)
	a = m.M
	if hg != 0 {
		s = i
		t = bx
		goto d
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		ax = dv
		goto as
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		s = i
		t = bx
		goto d
	}
	hi = m.G1
	hj = m.G24
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+53532)
	a = m.M
	s = i
	t = bx
	goto d
as:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		g = ax
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		g = ax
		goto b
	}
	aB = c
	aC = ax
	goto i
cv:
	dw = m.Env.PyObject_Call(m, i, dt, int32(0))
	a = m.M
	if dw != 0 {
		ax = dw
		goto as
	}
	s = i
	t = 236
	goto d
b2:
	ho = m.Env.PyObject_GetAttr(m, u, dD)
	a = m.M
	v = ho
	goto b3
b4:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	hp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hq = m.G32
	if hp == hq {
		goto cw
	}
	X = v
	H = 0
	dL = b + 64 | 4
	dM = -2147483647
cx:
	hr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hr
	dN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	hs = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[104])))
	if I == 0 {
		dW = X
		dX = H
		goto cy
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
cz:
	k = m.Env.PyObject_Vectorcall(m, X, dL, dM, I)
	a = m.M
	if H == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if k != 0 {
		goto cA
	}
	dV = 0
	dW = dV
	dX = dV
cy:
	aH = dW
	aI = 231
	aJ = dX
	goto r
cw:
	by = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dH {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dH + 1
cB:
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dI {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dI + 1
cC:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	X = by
	H = bz
	dL = b + 64
	dM = 2
	goto cx
cA:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 + 1
cD:
	d1 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ay = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if ay == 0 {
		e = k
		f = 232
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		g = ay
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 == 0 {
		aB = k
		aC = ay
		goto i
	}
	g = ay
	goto b
bP:
	hy = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	j = hy
	goto bQ
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aA
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hz = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[105])))
	hA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eb == 0 {
		goto cE
	}
	hB = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	x = hB
cF:
	if x != 0 {
		goto cG
	}
	L = 0
	N = 225
	O = j
	goto e
cE:
	hC = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	x = hC
	goto cF
cG:
	hD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[106])))
	hE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ed == 0 {
		goto cH
	}
	hF = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, x, ec)
	a = m.M
	y = hF
cI:
	if y == 0 {
		e5 = x
		e6 = j
		goto bS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	hH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hI = m.G32
	if hH != hI {
		goto cJ
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eg + 1
cK:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eh + 1
cL:
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto aC
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ej
	if ej != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	hJ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[107])))
	if ek == 0 {
		goto bW
	}
	em = b + 64
	K = ek
	aj = az
	ak = J
	en = 2
cM:
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eo {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eo + 1
cN:
	l = m.Env.PyObject_Vectorcall(m, aj, em, en, K)
	a = m.M
	if ak == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aE
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto aF
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	if l != 0 {
		goto cO
	}
	e = c
	f = 225
	goto a
cH:
	hG = m.Env.PyObject_GetAttr(m, x, ec)
	a = m.M
	y = hG
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[107])))
	if el == bA {
		goto bV
	}
	em = b + 68
	K = el
	aj = j
	ak = bA
	en = -2147483647
	goto cM
cO:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ez + 1
cP:
	eA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aA = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto aH
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	if aA == 0 {
		e = l
		f = 226
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		g = aA
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		g = aA
		goto b
	}
	aB = l
	aC = aA
	goto i
bY:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[108])))
	hR = m.Env.PyObject_SetItem(m, h, hQ, d)
	a = m.M
	if !(0 <= hR) {
		e = g
		f = 238
		goto a
	}
	eK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[91])))
	bB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[109])))
	hT = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bB, hT)
	a = m.M
	if al == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		z = al
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eL + 1
	z = al
aJ:
	hX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hY = m.G32
	if hX == hY {
		goto cR
	}
	Y = 0
	eS = b + 64 | 4
	am = z
	eT = -2147483643
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aE = Fn1658(m, am, eS, eT)
	a = m.M
	if Y == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto aK
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aK:
	if aE == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aL:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 <= 1073741823 {
		goto cT
	}
	ap = g
	bE = e0
	goto N
cQ:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto cU
	}
	hU = m.G20
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eM, hV)
	a = m.M
	if hW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eN = Fn1665(m, bB)
	a = m.M
	if eN == 0 {
		goto s
	}
	z = eN
	goto aJ
cR:
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eO + 1
cV:
	eP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eP {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eP + 1
cW:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto aM
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	Y = bD
	eS = b + 64
	am = bC
	eT = 6
	goto cS
cT:
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ap = g
	bE = e2
	goto N
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, ej, b, ek, j, ae, af, aX, ag, aY, ah, aZ, ai, el, em, en int32
	var aj, a0, eo, ep, a1, eq, er, es, et, a2, eu, ev, ew, ex, a3, ey int32
	var ez, eA, eB, a4, eC, eD, eE, eF, a5, eG, eH, eI, eJ, ak, a6, eK int32
	var eL, a7, eM, eN, eO, eP, a8, eQ, eR, eS, eT, a9, eU, eV, eW, eX int32
	var ba, eY, eZ, e0, e1, bb, e2, e3, e4, e5, bc, e6, e7, e8, e9, bd int32
	var fa, fb, fc, fd, be, fe, ff, fg, fh, bf, fi, fj, fk, fl, bg, fm int32
	var fn, fo, fp, bh, fq, fr, fs, ft, bi, fu, fv, fw, al, bj, fx, fy int32
	var bk, fz, fA, fB, fC, bl, fD, fE, fF, fG, bm, fH, fI, fJ, am, bn int32
	var bo, T, bp, z, bq, fK, br, fL, bs, A, bt, fM, bu, fN, bv, B int32
	var fO, an, fP, ao, fQ, ap, bw, aq, bx, ar, by, fR, as, bz, fS, fT int32
	var bA, fU, fV, fW, fX, bB, fY, fZ, f0, f1, bC, f2, f3, f4, f5, bD int32
	var f6, f7, f8, f9, bE, ga, gb, gc, gd, at, bF, ge, gf, bG, gg, gh int32
	var gi, gj, bH, gk, gl, gm, gn, bI, gp, gq, gr, gs, bJ, gt, gu, gv int32
	var gw, bK, gx, gy, gz, gA, bL, gB, gC, gD, gE, bM, gF, gG, gH, gI int32
	var bN, gJ, gK, gL, gM, bO, gN, gO, gP, gQ, bP, gR, gS, gT, gU, bQ int32
	var gV, gW, gX, gY, bR, gZ, g0, g1, au, bS, g2, g3, bT, g4, g5, g6 int32
	var g7, bU, g8, g9, ha, hb, bV, hc, hd, he, av, bW, bX, U, bY, aw int32
	var bZ, hf, b0, hg, b1, ax, b2, hh, b3, hi, b4, V, hj, hk, hl, q int32
	var r, k, b5, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, d, hM, ay int32
	var hN, C, b6, b7, hO, hP, hQ, b8, i, hR, hS, az, aA, b9, ca, cb int32
	var cc, D, cd, s, ce, cf, l, cg, ch, ci, cj, hT, ck, hU, cl, hV int32
	var hW, cm, cn, co, cp, hX, aB, hY, E, cq, cr, hZ, h0, h1, cs, f int32
	var ct, h2, aC, h3, F, cu, cv, h4, h5, h6, cw, g, cx, h7, aD, h8 int32
	var G, cy, cz, h9, ia, ib, cA, t, ic, id, aE, aF, cB, cC, cD, cE int32
	var H, cF, u, cG, cH, v, cI, cJ, cK, cL, cM, cN, ie, ig, aG, aH int32
	var cO, cP, cQ, cR, w, cS, n, cT, ih, o, cU, W, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, ii, aI, ij, I, c6, c7, ik, il, im int32
	var c8, e, c9, in, aJ, io, J, da, db, ip, iq, ir, dc, h, dd, de int32
	var is, it, K, df, dg, dh, iu, iv, aK, aL, di, dj, dk, dl, L, x int32
	var dm, dn, do, N, dp, dq, dr, ds, dt, du, iw, ix, aM, aN, dv, dw int32
	var dx, dy, O, dz, y, dA, dB, p, dC, dD, dE, dF, dG, dH, iy, dI int32
	var iz, dJ, iA, iB, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var aO, X, aP, P, Q, dW, dX, dY, dZ, d0, d1, aQ, aR, Y, R, S int32
	var d2, d3, d4, d5, Z, aa, d6, d7, d8, d9, c, ea, aS, aT, ab, eb int32
	var ec, ed, aU, ac, iC, iD, iE, aV, ad, ee, ef, eg, eh, ei int32
	_, _ = hl, iE
	aW = 0
	ej = m.G0
	b = ej - 320
	m.G0 = b
	base.MemoryFill(m, b+192, aW, int32(120))
	ek = m.G1
	base.MemoryCopy(m, b+64, ek+821216, int32(124))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aW {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 29282
	hj = m.G16
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, V+107279, b)
	a = m.M
c:
	aV = 0
af:
	ad = *(*int32)(unsafe.Add(a, uint32(b+192+aV)))
	if ad == 0 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto d
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
d:
	eg = aV + 4
	if eg != 120 {
		aV = eg
		goto af
	}
	eh = m.G1
	Fn6255(m, eh+86600, 1292, eh+2714)
	a = m.M
	ei = 0
ag:
	m.G0 = b + 320
	return ei
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 29282
	iC = m.G16
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, ac+107279, b+32)
	a = m.M
	goto c
b:
	b5 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	d = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[111])))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[112])))
	hN = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, hM, ay, hN)
	a = m.M
	if C == 0 {
		goto ah
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		i = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b6 + 1
	i = C
u:
	hR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hS = m.G32
	if hR == hS {
		goto ai
	}
	D = i
	cd = b + 68
	s = 0
	ce = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cf = 0
	l = Fn6235(m, D, cd, ce, cf)
	a = m.M
	if s == cf {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if l != 0 {
		goto ak
	}
	c = 1326
a:
	ea = m.G1
	Fn6255(m, ea+86600, c, ea+2714)
	a = m.M
	aS = 0
w:
	aT = 0
al:
	ab = *(*int32)(unsafe.Add(a, uint32(b+192+aT)))
	if ab == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto g
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
g:
	ed = aT + 4
	if ed != 120 {
		aT = ed
		goto al
	}
	ei = aS
	goto ag
q:
	if l2 != 3 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bw + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = by + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ar
	fR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fR != 0 {
		goto ap
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bz + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = as
ap:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if fS != 0 {
		goto ar
	}
	fT = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < bA {
		goto as
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = bA + 1
as:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fV
ar:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if fW != 0 {
		goto at
	}
	fX = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bB {
		goto au
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = bB + 1
au:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fZ
at:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if f0 != 0 {
		goto av
	}
	f1 = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < bC {
		goto aw
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = bC + 1
aw:
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f3
av:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if f4 != 0 {
		goto ax
	}
	f5 = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < bD {
		goto ay
	}
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f6))) = bD + 1
ay:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f7
ax:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if f8 != 0 {
		goto az
	}
	f9 = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < bE {
		goto aA
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = bE + 1
aA:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gb
az:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gc != 0 {
		goto aB
	}
	gd = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[110])))
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = at
aB:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ge != 0 {
		goto aD
	}
	gf = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < bG {
		goto aE
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = bG + 1
aE:
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gh
aD:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if gi != 0 {
		goto aF
	}
	gj = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < bH {
		goto aG
	}
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(gk))) = bH + 1
aG:
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gl
aF:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gm != 0 {
		goto aH
	}
	gn = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < bI {
		goto aI
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = bI + 1
aI:
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gq
aH:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gr != 0 {
		goto aJ
	}
	gs = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < bJ {
		goto aK
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = bJ + 1
aK:
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gu
aJ:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if gv != 0 {
		goto aL
	}
	gw = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < bK {
		goto aM
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = bK + 1
aM:
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gy
aL:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gz != 0 {
		goto aN
	}
	gA = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < bL {
		goto aO
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = bL + 1
aO:
	gC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gC
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if gD != 0 {
		goto aP
	}
	gE = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < bM {
		goto aQ
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = bM + 1
aQ:
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gG
aP:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if gH != 0 {
		goto aR
	}
	gI = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < bN {
		goto aS
	}
	gJ = m.G26
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bN + 1
aS:
	gK = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gK
aR:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if gL != 0 {
		goto aT
	}
	gM = m.G14
	bO = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < bO {
		goto aU
	}
	gN = m.G14
	*(*int32)(unsafe.Add(a, uint32(gN))) = bO + 1
aU:
	gO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gO
aT:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if gP != 0 {
		goto aV
	}
	gQ = m.G14
	bP = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < bP {
		goto aW
	}
	gR = m.G14
	*(*int32)(unsafe.Add(a, uint32(gR))) = bP + 1
aW:
	gS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gS
aV:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if gT != 0 {
		goto aX
	}
	gU = m.G14
	bQ = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < bQ {
		goto aY
	}
	gV = m.G14
	*(*int32)(unsafe.Add(a, uint32(gV))) = bQ + 1
aY:
	gW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gW
aX:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if gX != 0 {
		goto aZ
	}
	gY = m.G26
	bR = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < bR {
		goto a0
	}
	gZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bR + 1
a0:
	g0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = g0
aZ:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if g1 != 0 {
		goto a1
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bS + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = au
a1:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if g2 != 0 {
		goto a3
	}
	g3 = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < bT {
		goto a4
	}
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g4))) = bT + 1
a4:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g5
a3:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if g6 != 0 {
		goto a5
	}
	g7 = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < bU {
		goto a6
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = bU + 1
a6:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
a5:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ha != 0 {
		goto a7
	}
	hb = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < bV {
		goto a8
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = bV + 1
a8:
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hd
a7:
	he = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if he != 0 {
		goto a9
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bW {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bW + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = av
a9:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bX != 0 {
		aw = bX
		goto bb
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = U
	aw = U
bb:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bZ != 0 {
		ax = bZ
		goto bd
	}
	hf = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < b0 {
		goto be
	}
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(hg))) = b0 + 1
be:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b1
	ax = b1
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if b2 != 0 {
		q = b2
		r = aw
		k = ax
		goto b
	}
	hh = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < b3 {
		goto bf
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = b3 + 1
bf:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b4
	q = b4
	r = aw
	k = ax
	goto b
r:
	ai = 0
	el = m.G1
	em = Fn6687(m, l3, l1+l2<<2, b+64, ai, b+192, l2, ae, el+87756, ai)
	a = m.M
	if em < ai {
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if en != 0 {
		goto bg
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aj
bg:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if eo != 0 {
		goto bi
	}
	ep = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < a1 {
		goto bj
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = a1 + 1
bj:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
bi:
	es = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if es != 0 {
		goto bk
	}
	et = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < a2 {
		goto bl
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = a2 + 1
bl:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ev
bk:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ew != 0 {
		goto bm
	}
	ex = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < a3 {
		goto bn
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = a3 + 1
bn:
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ez
bm:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if eA != 0 {
		goto bo
	}
	eB = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < a4 {
		goto bp
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = a4 + 1
bp:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
bo:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eE != 0 {
		goto bq
	}
	eF = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < a5 {
		goto br
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = a5 + 1
br:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eH
bq:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eI != 0 {
		goto bs
	}
	eJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ak
bs:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eK != 0 {
		goto bu
	}
	eL = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < a7 {
		goto bv
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = a7 + 1
bv:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eN
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if eO != 0 {
		goto bw
	}
	eP = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < a8 {
		goto bx
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = a8 + 1
bx:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eR
bw:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eS != 0 {
		goto by
	}
	eT = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < a9 {
		goto bz
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = a9 + 1
bz:
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eV
by:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eW != 0 {
		goto bA
	}
	eX = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ba {
		goto bB
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = ba + 1
bB:
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eZ
bA:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if e0 != 0 {
		goto bC
	}
	e1 = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < bb {
		goto bD
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = bb + 1
bD:
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e3
bC:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if e4 != 0 {
		goto bE
	}
	e5 = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < bc {
		goto bF
	}
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e6))) = bc + 1
bF:
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e7
bE:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if e8 != 0 {
		goto bG
	}
	e9 = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < bd {
		goto bH
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = bd + 1
bH:
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
bG:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fc != 0 {
		goto bI
	}
	fd = m.G26
	be = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < be {
		goto bJ
	}
	fe = m.G26
	*(*int32)(unsafe.Add(a, uint32(fe))) = be + 1
bJ:
	ff = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
bI:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if fg != 0 {
		goto bK
	}
	fh = m.G14
	bf = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < bf {
		goto bL
	}
	fi = m.G14
	*(*int32)(unsafe.Add(a, uint32(fi))) = bf + 1
bL:
	fj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fj
bK:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if fk != 0 {
		goto bM
	}
	fl = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < bg {
		goto bN
	}
	fm = m.G14
	*(*int32)(unsafe.Add(a, uint32(fm))) = bg + 1
bN:
	fn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fn
bM:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if fo != 0 {
		goto bO
	}
	fp = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < bh {
		goto bP
	}
	fq = m.G14
	*(*int32)(unsafe.Add(a, uint32(fq))) = bh + 1
bP:
	fr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fr
bO:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if fs != 0 {
		goto bQ
	}
	ft = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < bi {
		goto bR
	}
	fu = m.G26
	*(*int32)(unsafe.Add(a, uint32(fu))) = bi + 1
bR:
	fv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fv
bQ:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if fw != 0 {
		goto bS
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = al
bS:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fx != 0 {
		goto bU
	}
	fy = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bk {
		goto bV
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bk + 1
bV:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fA
bU:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fB != 0 {
		goto bW
	}
	fC = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < bl {
		goto bX
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = bl + 1
bX:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
bW:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if fF != 0 {
		goto bY
	}
	fG = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < bm {
		goto bZ
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = bm + 1
bZ:
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fI
bY:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if fJ != 0 {
		goto b0
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bn {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bn + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = am
b0:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bo != 0 {
		z = bo
		goto b2
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bp + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = T
	z = T
b2:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bq != 0 {
		A = bq
		goto b4
	}
	fK = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < br {
		goto b5
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = br + 1
b5:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bs
	A = bs
b4:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bt != 0 {
		B = bt
		goto b6
	}
	fM = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < bu {
		goto b7
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = bu + 1
b7:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
	B = bv
b6:
	if 2 < uint32(l2) {
		q = B
		r = z
		k = A
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if fO != 0 {
		goto b8
	}
	aU = l2
	goto e
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aZ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aZ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ah
	goto r
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	goto s
ad:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
	goto t
b8:
	an = l2 + 1
	if an == 3 {
		q = B
		r = z
		k = A
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+192+an<<2)))
	if fP == 0 {
		aU = an
		goto e
	}
	ao = l2 + 2
	if ao == 3 {
		q = B
		r = z
		k = A
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+192+ao<<2)))
	if fQ == 0 {
		aU = ao
		goto e
	}
	q = B
	r = z
	k = A
	goto b
ah:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto x
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, b7, hP)
	a = m.M
	if hQ != 0 {
		goto cc
	}
	c = 1326
	goto a
x:
	b8 = Fn6258(m, ay)
	a = m.M
	if b8 != 0 {
		i = b8
		goto u
	}
	c = 1326
	goto a
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ai:
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
cd:
	ca = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ca {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ca + 1
ce:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	D = az
	cd = b + 64
	s = aA
	ce = 2
	goto aj
ak:
	hT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[113])))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if cl == 0 {
		goto cf
	}
	hV = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, d, ck, l)
	a = m.M
	cm = hV
cg:
	if 0 <= cm {
		goto ch
	}
	Z = l
	aa = 1326
ci:
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d6 {
		c = aa
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7
	if d7 != 0 {
		c = aa
		goto a
	}
	d8 = Z
	d9 = aa
cj:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	c = d9
	goto a
cf:
	hW = m.Env.PyObject_SetAttr(m, d, ck, l)
	a = m.M
	cm = hW
	goto cg
ch:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	cp = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[111])))
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[114])))
	hY = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, hX, aB, hY)
	a = m.M
	if E == 0 {
		goto ck
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		f = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cq + 1
	f = E
A:
	ct = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[111])))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[115])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, h2, aC, h3)
	a = m.M
	if F == 0 {
		goto cl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		g = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cu + 1
	g = F
B:
	cx = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111])))
	aD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[116])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, h7, aD, h8)
	a = m.M
	if G == 0 {
		goto cm
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		t = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cy + 1
	t = G
C:
	ic = *(*int32)(unsafe.Add(a, uint32(g)+4))
	id = m.G32
	if ic == id {
		goto cn
	}
	H = g
	cF = b + 68
	u = 0
	cG = -2147483646
co:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cH = 0
	v = Fn6235(m, H, cF, cG, cH)
	a = m.M
	if u == cH {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cM {
		goto E
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cN
	if cN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if v == 0 {
		goto i
	}
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ig = m.G32
	if ie == ig {
		goto cp
	}
	w = f
	cS = b + 64 | 4
	n = 0
	cT = -2147483645
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ih = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[117])))
	if o == 0 {
		goto cr
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cU + 1
cs:
	W = m.Env.PyObject_Vectorcall(m, w, cS, cT, o)
	a = m.M
	if n == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto G
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if W != 0 {
		goto ct
	}
	c = 1327
	goto a
ck:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto I
	}
	hZ = m.G20
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cr, h0)
	a = m.M
	if h1 != 0 {
		goto cu
	}
	c = 1327
	goto a
I:
	cs = Fn6258(m, aB)
	a = m.M
	if cs != 0 {
		f = cs
		goto A
	}
	c = 1327
	goto a
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	if R == 0 {
		c = S
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		c = S
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		c = S
		goto a
	}
	d8 = R
	d9 = S
	goto cj
k:
	Y = aQ
	R = 0
	S = aR
	goto J
L:
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	if Q == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if aO == 0 {
		c = aP
		goto a
	}
	aQ = aO
	aR = aP
	goto k
N:
	aO = 0
	X = dS
	aP = dT
	P = dU
	Q = dV
	goto L
i:
	dR = 0
	dS = f
	dT = 1328
	dU = dR
	dV = dR
	goto N
cl:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto cv
	}
	h4 = m.G20
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, cv, h5)
	a = m.M
	if h6 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	cw = Fn6258(m, aC)
	a = m.M
	if cw == 0 {
		goto i
	}
	g = cw
	goto B
O:
	dQ = 0
	aO = g
	X = f
	aP = 1328
	P = dQ
	Q = dQ
	goto L
cm:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto cw
	}
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, cz, ia)
	a = m.M
	if ib == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	cA = Fn6258(m, aD)
	a = m.M
	if cA == 0 {
		goto O
	}
	t = cA
	goto C
cn:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cB {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB + 1
cx:
	cC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cC {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cC + 1
cy:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	H = aE
	cF = b + 64
	u = aF
	cG = 3
	goto co
cp:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cO {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cO + 1
cz:
	cP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cP {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cP + 1
cA:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	w = aG
	cS = b + 64
	n = aH
	cT = 4
	goto cq
n:
	c9 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[111])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[118])))
	io = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, in, aJ, io)
	a = m.M
	if J == 0 {
		goto cB
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		h = J
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = da + 1
	h = J
R:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
cC:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = m.Env.PyObject_VectorcallMethod(m, it, b+64, int32(-2147483647), de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto S
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	dh = 1359
	if K == 0 {
		Y = e
		R = h
		S = dh
		goto J
	}
	iu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iv = m.G32
	if iu == iv {
		goto cD
	}
	L = h
	x = 0
	dm = b + 68
	dn = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	do = 0
	N = Fn6235(m, L, dm, dn, do)
	a = m.M
	if x == do {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto T
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	dt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dt {
		goto U
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = du
	if du != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	if N == 0 {
		aQ = e
		aR = dh
		goto k
	}
	iw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ix = m.G32
	if iw == ix {
		goto cF
	}
	O = e
	dz = b + 68
	y = 0
	dA = -2147483646
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dB = 0
	p = Fn6235(m, O, dz, dA, dB)
	a = m.M
	if y == dB {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dC {
		goto p
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dD
	if dD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	if p != 0 {
		goto cH
	}
	c = 1358
	goto a
cr:
	dS = w
	dT = 1327
	dU = v
	dV = n
	goto N
ct:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c3 {
		goto X
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c4
	if c4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	c5 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[111])))
	aI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[120])))
	ij = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ii, aI, ij)
	a = m.M
	if I == 0 {
		goto cI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		e = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 + 1
	e = I
	goto n
cI:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto Y
	}
	ik = m.G20
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, c7, il)
	a = m.M
	if im != 0 {
		goto cJ
	}
	c = 1358
	goto a
Y:
	c8 = Fn6258(m, aI)
	a = m.M
	if c8 != 0 {
		e = c8
		goto n
	}
	c = 1358
	goto a
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
Z:
	aQ = e
	aR = 1359
	goto k
cB:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cK
	}
	ip = m.G20
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, db, iq)
	a = m.M
	if ir == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	dc = Fn6258(m, aJ)
	a = m.M
	if dc == 0 {
		goto Z
	}
	h = dc
	goto R
cD:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	di = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < di {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = di + 1
cL:
	dj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dj {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dj + 1
cM:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	L = aK
	x = aL
	dm = b + 64
	dn = 2
	goto cE
cF:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dv {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dv + 1
cN:
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dw + 1
cO:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	O = aM
	dz = b + 64
	y = aN
	dA = 3
	goto cG
cH:
	iy = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[121])))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(iz)+76))
	if dJ == 0 {
		goto cP
	}
	iA = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, d, dI, p)
	a = m.M
	dK = iA
cQ:
	if 0 <= dK {
		goto cR
	}
	Z = p
	aa = 1358
	goto ci
cP:
	iB = m.Env.PyObject_SetAttr(m, d, dI, p)
	a = m.M
	dK = iB
	goto cQ
cR:
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dL {
		goto ac
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dM
	if dM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	dN = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < dO {
		aS = dN
		goto w
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO + 1
	aS = dP
	goto w
}
func Fn8952(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, d, i, x, y, j, z, e, k, A, B, l, C, f, n int32
	var D, E, o, F, g, p, G, H, q, I, h, r, J, K, s, c int32
	var L, t, N, O, u, v int32
	b = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		o = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	o = E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, uint32(F)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		q = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	q = H
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(I)+24))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		s = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	s = K
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	L = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < t {
		goto g
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = t + 1
g:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	return c
a:
	Fn8912(m, b)
	a = m.M
	u = 0
	Fn8912(m, u)
	a = m.M
	v = m.G1
	Fn8953(m, v+88461, 522, v+1770)
	a = m.M
	return u
}
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, gm, b, cr, a8, cs, bR, ct, bS, cu, bT, cv, gn, gp, bU, cw int32
	var bV, cx, bW, cy, a9, gq, gr, gs, gt, gu, cz, cA, bX, bY, gv, bZ int32
	var b0, P, Q, gw, gx, gy, gz, cB, f, cC, s, gA, b1, gB, gC, gD int32
	var gE, gF, cD, b2, gG, cE, gH, gI, B, gJ, cF, ba, gK, gL, gM, cG int32
	var R, cH, cI, gN, gO, ag, ah, cJ, cK, gP, gQ, ai, cL, cM, bb, cN int32
	var cO, cP, cQ, gR, b3, gS, aj, cR, cS, gT, gU, gV, cT, t, gW, gX int32
	var b4, b5, cU, cV, cW, cX, ak, cY, S, cZ, e, c0, c1, c2, c3, c4 int32
	var gY, b6, gZ, al, c5, c6, g0, g1, g2, c7, u, g3, g4, b7, b8, c8 int32
	var c9, da, db, am, dc, T, dd, q, de, df, dg, dh, di, g5, g6, g7 int32
	var g8, dj, dk, dl, dm, dn, do, b9, g9, dp, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, bc, dq, hl, hm, an, ao, dr, ds, ca, cb, dt int32
	var du, bd, w, C, be, dv, c, dw, dx, dy, dz, dA, hn, ho, ap, aq int32
	var dB, dC, cc, cd, dD, dE, x, D, bf, bg, dF, d, dG, dH, dI, dJ int32
	var ce, dK, hp, cf, hq, ar, dL, dM, hr, hs, ht, dN, p, dO, hu, cg int32
	var hv, as, dP, dQ, hw, hx, hy, dR, v, hz, dS, hA, dT, hB, hC, U int32
	var dU, dV, dW, hD, hE, ch, ci, dX, dY, dZ, d0, at, V, d1, d2, h int32
	var d3, d4, d5, d6, d7, d8, d9, ea, W, eb, ec, ed, ee, hF, hG, au int32
	var av, ef, eg, cj, ck, eh, ei, y, bh, bi, E, r, ej, ek, el, em int32
	var en, eo, ep, hH, hI, bj, eq, cl, er, es, et, eu, ev, o, ew, ex int32
	var hJ, hK, g, ey, ez, eA, eB, eC, eD, eE, hL, cm, hM, aw, eF, eG int32
	var hN, hO, hP, eH, X, hQ, hR, ax, eI, eJ, eK, eL, hS, hT, bk, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, hU, hV, ay, hW, hX, az, eV, eW int32
	var eX, eY, eZ, hY, hZ, bl, e0, e1, e2, e3, e4, e5, e6, h0, h1, bm int32
	var e7, e8, e9, fa, fb, fc, fd, h2, h3, aA, fe, ff, h4, h5, bn, fg int32
	var fh, fi, fj, fk, fl, fm, fn, h6, h7, fo, fp, fq, aB, bo, bp, bq int32
	var br, bs, fr, fs, F, h8, h9, aC, aD, bt, bu, bv, aE, bw, bx, by int32
	var bz, ft, fu, fv, fw, fx, ia, ib, aF, fy, fz, fA, cn, fB, fC, bA int32
	var fD, fE, fF, fG, fH, fI, G, H, fJ, i, j, k, l, n, fK, z int32
	var fL, fM, fN, fO, fP, fQ, fR, co, aG, aH, aI, Y, aJ, aK, aL, aM int32
	var aN, fS, fT, bB, bC, bD, bE, bF, bG, bH, bI, fU, fV, Z, aa, ab int32
	var ac, ad, ae, af, aO, aP, aQ, aR, aS, aT, aU, fW, fX, aV, aW, aX int32
	var aY, aZ, bJ, fY, cp, a0, a1, a2, a3, a4, a5, fZ, f0, I, J, K int32
	var L, N, f1, f2, f3, f4, f5, f6, O, A, f7, f8, bK, f9, ga, bL int32
	var gb, gc, bM, gd, ge, a6, bN, ic, id, ie, bO, gf, gg, bP, gh, gi int32
	var bQ, gj, gk, gl, a7 int32
	var ig, ih int64
	_, _ = gs, ie
	cq = 0
	gm = m.G0
	b = gm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cr = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ih
	if l3 == cq {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto f
	}
	if a8 == 0 {
		goto I
	}
	cs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 + 56285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9 + 29282
	gq = m.G16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a9+107279, b)
	a = m.M
g:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bP == 0 {
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gh {
		goto o
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gi
	if gi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == 0 {
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gj {
		goto p
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk
	if gk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
p:
	gl = m.G1
	Fn9793(m, gl+56280, 276, gl+3039)
	a = m.M
	a7 = 0
h:
	m.G0 = b + 96
	return a7
f:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bO == 0 {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gg
	if gg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 56285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN + 29282
	ic = m.G16
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bN+107279, b+32)
	a = m.M
	goto f
aW:
	a6 = Q + 2
	goto d
aX:
	a6 = Q + 3
	goto d
aY:
	a6 = l2 + bY
	goto d
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
aZ:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	gC = m.G38
	if b1 == gC {
		goto q
	}
	if gB&134217728 != 0 {
		goto q
	}
	gD = m.G38
	gE = m.Env.PyType_IsSubtype(m, b1, gD)
	a = m.M
	if gE != 0 {
		goto q
	}
	gF = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[124])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cE == 0 {
		goto a0
	}
	gH = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, b2, cD)
	a = m.M
	B = gH
a1:
	if B != 0 {
		goto a2
	}
	z = 279
b:
	fL = m.G1
	Fn9793(m, fL+56280, z, fL+3039)
	a = m.M
	O = f
	A = 0
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto L
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bK == 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f9 {
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ga
	if ga != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bL == 0 {
		goto s
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gb {
		goto s
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gc
	if gc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bM == 0 {
		a7 = A
		goto h
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gd {
		a7 = A
		goto h
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ge
	if ge != 0 {
		a7 = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	a7 = A
	goto h
M:
	cz = 3
	cA = l2 & cz
	if cA == cz {
		b0 = l2
		goto a3
	}
	bX = b + 80 + l2<<2
	bY = 0
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gv == 0 {
		goto aY
	}
	bZ = bY + 1
	if cA^bZ != 3 {
		bX = bX + 4
		bY = bZ
		goto a4
	}
	b0 = l2 + bZ
a3:
	if uint32(l2) < 3 {
		goto i
	}
	P = b + 80 + b0<<2
	Q = b0
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(P)))
	if gw == 0 {
		a6 = Q
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if gx != 0 {
		goto a6
	}
	a6 = Q + 1
	goto d
aT:
	gt = m.G1
	gu = Fn9895(m, l3, cs, b+64, b+80, l2, a8, gt+56285)
	a = m.M
	if gu < 0 {
		goto f
	}
	goto M
I:
	if l2 != 3 {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cw + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cx + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	goto i
J:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cv + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	gn = m.G1
	gp = Fn9895(m, l3, cs, b+64, b+80, l2, a8, gn+56285)
	a = m.M
	if gp < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	goto J
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ct {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ct + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	goto K
a6:
	gy = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gy == 0 {
		goto aW
	}
	gz = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if gz == 0 {
		goto aX
	}
	cB = Q + 4
	if cB != 3 {
		P = P + 16
		Q = cB
		goto a5
	}
	goto i
k:
	if I == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto u
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f4
	if f4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if N == 0 {
		O = J
		A = K
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		O = J
		A = K
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		O = J
		A = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = J
	A = K
	goto j
v:
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fZ {
		I = a0
		J = a1
		K = a3
		L = a4
		N = a5
		goto k
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0
	if f0 != 0 {
		I = a0
		J = a1
		K = a3
		L = a4
		N = a5
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	I = a0
	J = a1
	K = a3
	L = a4
	N = a5
	goto k
l:
	fY = m.G1
	Fn9793(m, fY+56280, bJ, fY+3039)
	a = m.M
	cp = 0
	if aX == cp {
		I = aV
		J = aW
		K = cp
		L = aY
		N = aZ
		goto k
	}
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = cp
	a4 = aY
	a5 = aZ
	goto v
w:
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fW {
		aV = aO
		aW = aP
		aX = aQ
		aY = aR
		aZ = aS
		bJ = aT
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fX
	if fX != 0 {
		aV = aO
		aW = aP
		aX = aQ
		aY = aR
		aZ = aS
		bJ = aT
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
	bJ = aT
	goto l
e:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		bJ = ae
		goto l
	}
	aO = Z
	aP = aa
	aQ = ab
	aR = ac
	aS = ad
	aT = ae
	aU = af
	goto w
N:
	fU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fU {
		Z = bB
		aa = bC
		ab = bD
		ac = bF
		ad = bG
		ae = bH
		af = bI
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fV
	if fV != 0 {
		Z = bB
		aa = bC
		ab = bD
		ac = bF
		ad = bG
		ae = bH
		af = bI
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	Z = bB
	aa = bC
	ab = bD
	ac = bF
	ad = bG
	ae = bH
	af = bI
	goto e
m:
	fS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fS {
		goto O
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fT
	if fT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if aJ == 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto e
	}
	bB = aG
	bC = aH
	bD = aI
	bE = aJ
	bF = aK
	bG = aL
	bH = aM
	bI = aN
	goto N
P:
	co = 0
	aG = fN
	aH = f
	aI = fO
	Y = fP
	aJ = co
	aK = fQ
	aL = co
	aM = fR
	aN = co
	goto m
Q:
	fM = 0
	fN = fM
	fO = cF
	fP = B
	fQ = fM
	fR = 279
	goto P
q:
	cQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[125])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[126])))
	gS = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gR, b3, gS)
	a = m.M
	if aj == 0 {
		goto bd
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		t = aj
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	t = aj
R:
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gX = m.G32
	if gW == gX {
		goto be
	}
	ak = t
	cY = b + 68
	S = 0
	cZ = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	e = Fn9798(m, ak, cY, cZ)
	a = m.M
	if S == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
S:
	if e != 0 {
		goto bg
	}
	z = 280
	goto b
a0:
	gI = m.Env.PyObject_GetAttr(m, b2, cD)
	a = m.M
	B = gI
	goto a1
a2:
	gJ = m.G1
	cF = 0
	ba = m.Env.PyObject_Repr(m, B)
	a = m.M
	if ba == cF {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[127])))
	gL = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gM = m.G33
	if gL == gM {
		R = ba
		goto bh
	}
	cG = Fn9907(m, ba, gK)
	a = m.M
	if cG == 0 {
		goto Q
	}
	R = cG
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[128])))
	ag = m.Env.PyUnicode_Concat(m, gO, R)
	a = m.M
	if ag == 0 {
		ah = 0
		bB = ah
		bC = f
		bD = ah
		bE = R
		bF = ah
		bG = ah
		bH = 278
		bI = ah
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	gP = m.G16
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ai = Fn9798(m, gQ, b+68, -2147483647)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	bb = 278
	if ai == 0 {
		z = bb
		goto b
	}
	cN = 0
	Fn9839(m, ai, cN, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		z = bb
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		z = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	z = bb
	goto b
bd:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto W
	}
	gT = m.G20
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cS, gU)
	a = m.M
	if gV != 0 {
		goto bi
	}
	z = 280
	goto b
W:
	cT = Fn9805(m, b3)
	a = m.M
	if cT != 0 {
		t = cT
		goto R
	}
	z = 280
	goto b
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = cU + 1
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cV + 1
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ak = b4
	cY = b + 64
	S = b5
	cZ = 2
	goto bf
bg:
	c4 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[125])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[129])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gY, b6, gZ)
	a = m.M
	if al == 0 {
		goto bl
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		u = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c5 + 1
	u = al
Y:
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bm
	}
	am = u
	dc = b + 68
	T = 0
	dd = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn9798(m, am, dc, dd)
	a = m.M
	if T == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto Z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	di = 0
	if q != 0 {
		goto bo
	}
	G = di
	H = 281
c:
	fJ = 0
	i = G
	j = f
	k = fJ
	l = fJ
	n = H
a:
	fK = m.G1
	Fn9793(m, fK+56280, n, fK+3039)
	a = m.M
	a0 = i
	a1 = j
	a2 = e
	a3 = 0
	a4 = k
	a5 = l
	goto v
aa:
	G = 0
	H = 281
	goto c
bl:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, c6, g1)
	a = m.M
	if g2 == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn9805(m, b6)
	a = m.M
	if c7 == 0 {
		goto aa
	}
	u = c7
	goto Y
bm:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto ab
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	am = b7
	dc = b + 64
	T = b8
	dd = 2
	goto bn
bo:
	g5 = m.G26
	if q == g5 {
		goto ac
	}
	g6 = m.G14
	if q == g6 {
		goto ac
	}
	g7 = m.G5
	if q != g7 {
		goto bs
	}
ac:
	g8 = m.G26
	dm = base.B2i32(q == g8)
bt:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	if do != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	if dm == 0 {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g9 = m.G33
	if b9 != g9 {
		goto bv
	}
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		F = s
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dp + 1
	F = s
ae:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[130])))
	aC = m.Env.PyUnicode_Concat(m, h9, F)
	a = m.M
	if aC != 0 {
		goto bw
	}
	aD = 0
	bt = aD
	bu = f
	bv = aD
	aE = F
	bw = aD
	bx = aD
	by = 282
	bz = aD
af:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ft {
		goto ag
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fu
	if fu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ag:
	if bv == 0 {
		Z = bt
		aa = bu
		ab = e
		ac = bw
		ad = bx
		ae = by
		af = bz
		goto e
	}
	aG = bt
	aH = bu
	aI = e
	Y = bv
	aJ = 0
	aK = bw
	aL = bx
	aM = by
	aN = bz
	goto m
ah:
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	i = fE
	j = f
	k = fG
	l = fH
	n = fI
	goto a
bw:
	fv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fv {
		goto ai
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fw
	if fw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	ia = m.G34
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	aF = Fn9798(m, ib, b+68, -2147483647)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto aj
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fz
	if fz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	fA = 282
	if aF == 0 {
		G = fx
		H = fA
		goto c
	}
	cn = 0
	Fn9839(m, aF, cn, cn)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fB {
		G = cn
		H = fA
		goto c
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fC
	bA = 0
	fD = 282
	if fC != 0 {
		G = bA
		H = fD
		goto c
	}
	fE = bA
	fF = aF
	fG = bA
	fH = bA
	fI = fD
	goto ah
ak:
	fr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fr {
		i = bo
		j = f
		k = bq
		l = br
		n = bs
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fs
	if fs == 0 {
		fE = bo
		fF = bp
		fG = bq
		fH = br
		fI = bs
		goto ah
	}
	i = bo
	j = f
	k = bq
	l = br
	n = bs
	goto a
bs:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dj <= dk {
		dm = dk
		goto bt
	}
	dl = 0
	bo = dl
	bp = q
	bq = dj
	br = dl
	bs = 281
	goto ak
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bx:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hm = m.G32
	if hl == hm {
		goto by
	}
	bd = b + 68
	w = 0
	C = e
	be = -2147483648
z:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	c = Fn9798(m, C, bd, be)
	a = m.M
	if w == dv {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto al
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dz
	if dz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if c != 0 {
		goto bz
	}
	G = 0
	H = 283
	goto c
bv:
	ha = m.G27
	if b9 != ha {
		goto bA
	}
	hb = m.G27
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
	hd = m.T0[hc].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bc = hd
am:
	if bc != 0 {
		F = bc
		goto ae
	}
	G = di
	H = 282
	goto c
bA:
	he = m.G25
	if b9 == he {
		hf = m.G25
		hg = *(*int32)(unsafe.Add(a, uint32(hf)+44))
		hh = m.T0[hg].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bc = hh
		goto am
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[127])))
	hk = m.Env.PyObject_Format(m, s, hj)
	a = m.M
	bc = hk
	goto am
by:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dr + 1
bB:
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ds + 1
bC:
	ca = 1
	cb = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		bd = cb
		w = ao
		C = an
		be = ca
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		bd = cb
		w = ao
		C = an
		be = ca
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bd = cb
	w = ao
	C = an
	be = ca
	goto z
bz:
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dA + 1
bD:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = m.G32
	if hn == ho {
		goto bE
	}
	x = 0
	D = e
	bf = b + 68
	bg = -2147483648
B:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	d = Fn9798(m, D, bf, bg)
	a = m.M
	if x == dF {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	ce = 0
	if d != 0 {
		goto bF
	}
	i = c
	j = f
	k = 0
	l = ce
	n = 284
	goto a
bE:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB + 1
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC + 1
bH:
	cc = 1
	cd = b + 64
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		x = aq
		D = ap
		bf = cd
		bg = cc
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE != 0 {
		x = aq
		D = ap
		bf = cd
		bg = cc
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	x = aq
	D = ap
	bf = cd
	bg = cc
	goto B
bF:
	dK = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[125])))
	cf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[131])))
	hq = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hp, cf, hq)
	a = m.M
	if ar == 0 {
		goto bI
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		p = ar
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	p = ar
ao:
	dO = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[125])))
	cg = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[132])))
	hv = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hu, cg, hv)
	a = m.M
	if as == 0 {
		goto bJ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dP {
		v = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dP + 1
	v = as
ap:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[133])))
	hA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dT == 0 {
		goto bK
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, v, dS)
	a = m.M
	U = hB
bL:
	if U != 0 {
		goto bM
	}
	dU = 0
	bt = c
	bu = f
	bv = p
	aE = v
	bw = d
	bx = dU
	by = 285
	bz = dU
	goto af
bI:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aq
	}
	hr = m.G20
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dM, hs)
	a = m.M
	if ht != 0 {
		goto bN
	}
	i = c
	j = f
	k = d
	l = ce
	n = 285
	goto a
aq:
	dN = Fn9805(m, cf)
	a = m.M
	if dN != 0 {
		p = dN
		goto ao
	}
	i = c
	j = f
	k = d
	l = ce
	n = 285
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	fN = c
	fO = e
	fP = p
	fQ = d
	fR = 285
	goto P
bJ:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bO
	}
	hw = m.G20
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dQ, hx)
	a = m.M
	if hy == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dR = Fn9805(m, cg)
	a = m.M
	if dR == 0 {
		goto ar
	}
	v = dR
	goto ap
bK:
	hC = m.Env.PyObject_GetAttr(m, v, dS)
	a = m.M
	U = hC
	goto bL
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto as
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G32
	if hD == hE {
		goto bP
	}
	at = p
	V = 0
	d1 = b + 68
	d2 = -2147483646
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	h = Fn9798(m, at, d1, d2)
	a = m.M
	if V == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	d5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d7 {
		goto au
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d8
	if d8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	if h != 0 {
		goto bR
	}
	i = c
	j = f
	k = d
	l = 0
	n = 285
	goto a
bP:
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dX + 1
bS:
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dY + 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	at = ch
	V = ci
	d1 = b + 64
	d2 = 3
	goto bQ
bR:
	d9 = 286
	ea = m.Env.PyObject_Size(m, f)
	a = m.M
	if ea == -1 {
		i = c
		j = f
		k = d
		l = h
		n = d9
		goto a
	}
	W = m.Env.PyLong_FromSsize_t(m, ea)
	a = m.M
	if W == 0 {
		i = c
		j = f
		k = d
		l = h
		n = d9
		goto a
	}
	eb = Fn9912(m, W, h)
	a = m.M
	if !(0 <= eb) {
		bo = c
		bp = W
		bq = d
		br = h
		bs = 286
		goto ak
	}
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	if eb != 0 {
		goto bU
	}
	o = f
E:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ex = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483645), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto ax
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ez
	if ez != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	if g != 0 {
		goto bW
	}
	i = c
	j = o
	k = d
	l = h
	n = 288
	goto a
bU:
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ee + 1
bX:
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = m.G32
	if hF == hG {
		goto bY
	}
	y = 0
	bh = b + 68
	bi = -2147483647
	E = e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn9798(m, E, bh, bi)
	a = m.M
	if y == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto ay
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	en = 287
	if r == 0 {
		i = c
		j = f
		k = d
		l = h
		n = en
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eo + 1
bZ:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto H
	}
	cl = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		es = cl
		goto b0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto H
	}
	es = er
b0:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if bj == 0 {
		i = c
		j = f
		k = d
		l = h
		n = en
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		o = bj
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		o = bj
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = bj
	goto E
bY:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ef + 1
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eg {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eg + 1
b2:
	cj = 2
	ck = b + 64
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		y = av
		bh = ck
		bi = cj
		E = au
		goto F
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ei
	if ei != 0 {
		y = av
		bh = ck
		bi = cj
		E = au
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = av
	bh = ck
	bi = cj
	E = au
	goto F
bW:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
b3:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eD + 1
b4:
	eE = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[125])))
	cm = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[137])))
	hM = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hL, cm, hM)
	a = m.M
	if aw == 0 {
		goto b5
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		X = aw
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eF + 1
	X = aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto aB
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aC
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	if ax != 0 {
		goto b6
	}
	aO = c
	aP = g
	aQ = e
	aR = d
	aS = h
	aT = 289
	aU = c
	goto w
aD:
	bt = c
	bu = g
	bv = 0
	aE = g
	bw = d
	bx = h
	by = 289
	bz = c
	goto af
b5:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b7
	}
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, eG, hO)
	a = m.M
	if hP == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eH = Fn9805(m, cm)
	a = m.M
	if eH == 0 {
		goto aD
	}
	X = eH
	goto aA
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, hT, b+64, int32(-2147483646), int32(0))
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if bk != 0 {
		goto b8
	}
	aB = 289
n:
	i = c
	j = g
	k = d
	l = h
	n = aB
	goto a
b8:
	eQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
b9:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + 1
ca:
	eU = 290
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[140])))
	ay = Fn9791(m, hV)
	a = m.M
	if ay == 0 {
		aG = c
		aH = g
		aI = e
		Y = d
		aJ = g
		aK = d
		aL = h
		aM = eU
		aN = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	az = m.Env.PyObject_VectorcallMethod(m, hX, b+64, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	if az == 0 {
		eZ = 0
		aG = c
		aH = g
		aI = e
		Y = d
		aJ = eZ
		aK = d
		aL = h
		aM = eU
		aN = eZ
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bl = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto aK
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	if bl == 0 {
		aB = 290
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e4 {
		goto aL
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5
	if e5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto aM
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if bm == 0 {
		aB = 291
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e9 {
		goto aN
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fa
	if fa != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aN:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fb + 1
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fc + 1
cd:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), fd)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto aO
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	if aA == 0 {
		aO = c
		aP = g
		aQ = e
		aR = d
		aS = h
		aT = 292
		aU = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bn = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto aP
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fh
	if fh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		goto aQ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fj
	if fj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	if bn == 0 {
		aB = 292
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fm + 1
ce:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fo = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483647), fn)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto aS
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	if fo != 0 {
		a0 = c
		a1 = g
		a2 = e
		a3 = fo
		a4 = d
		a5 = h
		goto v
	}
	aB = 293
	goto n
}
func Fn12198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	kI = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[142])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 88143
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 29282
	ha = m.G16
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bb+107279, b+48)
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
	Fn11890(m, g5+88090, 613, g5+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW + 88143
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW + 29282
	kF = m.G16
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bW+107279, b+80)
	a = m.M
	goto f
aW:
	a8 = ab + 2
	goto b
aX:
	a8 = ab + 3
	goto b
i:
	hk = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hk == F {
		goto Q
	}
	hl = m.G14
	if F == hl {
		goto Q
	}
	hm = m.G5
	if F != hm {
		goto aY
	}
Q:
	hn = m.G26
	di = base.B2i32(F == hn)
aZ:
	if di == 0 {
		goto a0
	}
	aF = 0
	dj = 1
	u = Fn12172(m, F, -1, dj)
	a = m.M
	if u == aF {
		dn = aF
		goto R
	}
	ho = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[143])))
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
	hr = m.G33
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
	hD = m.G33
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
	Fn11890(m, gI+88090, q, gI+1278)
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
	he = Fn12076(m, l3, c6, b+112, b+104, l2, ba, hd+88143)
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
	g9 = Fn12076(m, l3, c6, b+112, b+104, l2, ba, g8+88143)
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
	hE = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[144])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[145])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[144])))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[145])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[146])))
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
	ds = Fn12105(m, hB)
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[147])))
	y = Fn11877(m, hO, ca, ca)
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
	hH = m.G20
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dB, hI)
	a = m.M
	if hJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	b8 = Fn11897(m, b7)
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
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[149])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[144])))
	hS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[145])))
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
	hW = m.G20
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
	dP = Fn11897(m, cb)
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
	c = Fn11883(m, aM, dY, dZ)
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
	h5 = m.G26
	if c == h5 {
		goto ai
	}
	h6 = m.G14
	if c == h6 {
		goto ai
	}
	h7 = m.G5
	if c != h7 {
		goto bI
	}
ai:
	h8 = m.G26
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
	m.Env.PyErr_SetString(m, ib, h9+53379)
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[150])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[151])))
	cf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[152])))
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
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[153])))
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
	im = m.G13
	if eo == im {
		goto bX
	}
	in = m.G11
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
	eR = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[154])))
	if g == eR {
		goto ar
	}
	iE = m.G5
	if g == iE {
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = m.G33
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
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[155])))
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
	i7 = m.G33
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
	fn = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[156])))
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
	js = m.G26
	if d == js {
		goto at
	}
	jt = m.G14
	if d == jt {
		goto at
	}
	ju = m.G5
	if d != ju {
		goto cn
	}
at:
	jv = m.G26
	fu = base.B2i32(d == jv)
co:
	if fu != 0 {
		goto cp
	}
	B = w
K:
	jA = m.G26
	if e == jA {
		goto au
	}
	jB = m.G14
	if e == jB {
		goto au
	}
	jC = m.G5
	if e != jC {
		goto cq
	}
au:
	jD = m.G26
	fD = base.B2i32(e == jD)
cr:
	if fD != 0 {
		goto cs
	}
	k = B
L:
	jG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jH = m.G27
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
	jI = m.G33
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
	jU = m.G33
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
	j6 = m.G33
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
	ki = m.G33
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[157])))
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
	ak = Fn12120(m, b+112, 5, kw+kx+ky+kz+1, fO<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fO)>>(uint(bv)%32))&bw|(fN<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fN)>>(uint(bv)%32))&bw)|(fP<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fP)>>(uint(bv)%32))&bw)|(fQ<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fQ)>>(uint(bv)%32))&bw))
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
	kA = Fn12151(m)
	a = m.M
	if kA != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	kB = m.G1
	kC = m.G34
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+56102, b+32)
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
	cG = ix + 29282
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
	ir = m.G34
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, iq+107363, b)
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
	ey = 29282
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex + ey
	iu = m.G34
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, ex+56102, b+16)
	a = m.M
	cN = ck
	cO = ew
	goto E
cH:
	ey = 107899
	goto cI
cC:
	iz = m.G1
	ah = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ah == 0 {
		cF = 0
		cG = iz + 107899
		cH = 1
		goto M
	}
	iA = m.G1
	aR = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		cF = ah
		cG = iA + 29282
		cH = 2
		goto M
	}
	eK = 0
	iB = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	iC = Fn12152(m, iB, 3)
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
	fp = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[156])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[158])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[155])))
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
	eY = Fn12105(m, iQ)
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[159])))
	e3 = Fn12109(m, Y, iY, 4)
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
	cp = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[155])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		bj = cp
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e6 + 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[155])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[160])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e9 {
		bk = cq
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e9 + 1
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[160])))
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
	fl = Fn12105(m, jh)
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[159])))
	bm = Fn12166(m, aa, jr, 4)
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[159])))
	ai = Fn12166(m, w, jx, 4)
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
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[161])))
	aj = Fn11888(m, ai, jz, fv)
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
	bn = Fn12118(m, w, aj, 1)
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
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[162])))
	bo = Fn12099(m, B, jF, 2, 1)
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
	jJ = m.G27
	if cu != jJ {
		goto c6
	}
	jK = m.G27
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
	jN = m.G25
	if cu == jN {
		jO = m.G25
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bp = jQ
		goto aP
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[163])))
	jT = m.Env.PyObject_Format(m, e, jS)
	a = m.M
	bp = jT
	goto aP
cv:
	jV = m.G27
	if cv != jV {
		goto c7
	}
	jW = m.G27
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
	jZ = m.G25
	if cv == jZ {
		j0 = m.G25
		j1 = *(*int32)(unsafe.Add(a, uint32(j0)+44))
		j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bq = j2
		goto aQ
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[163])))
	j5 = m.Env.PyObject_Format(m, k, j4)
	a = m.M
	bq = j5
	goto aQ
cw:
	j7 = m.G27
	if cw != j7 {
		goto c8
	}
	j8 = m.G27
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
	kb = m.G25
	if cw == kb {
		kc = m.G25
		kd = *(*int32)(unsafe.Add(a, uint32(kc)+44))
		ke = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		br = ke
		goto aR
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[163])))
	kh = m.Env.PyObject_Format(m, d, kg)
	a = m.M
	br = kh
	goto aR
cx:
	kj = m.G27
	if cD != kj {
		goto c9
	}
	kk = m.G27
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
	kn = m.G25
	if cD == kn {
		ko = m.G25
		kp = *(*int32)(unsafe.Add(a, uint32(ko)+44))
		kq = m.T0[kp].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bs = kq
		goto aS
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[163])))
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
